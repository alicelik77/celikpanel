//go:build linux

package licensing

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
	"github.com/alicelik/celikpanel/internal/operatorsign"
)

// countingTransport counts every request to the licence service; unless
// allowed, a request fails the test.
type countingTransport struct {
	t       *testing.T
	count   atomic.Int64
	allowed atomic.Bool
}

func (c *countingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.count.Add(1)
	if !c.allowed.Load() {
		c.t.Errorf("the licence service was contacted while it must not be")
	}
	return nil, errors.New("no network in this test")
}

type operatorEnv struct {
	t                *testing.T
	m                *Manager
	opFile, licFile  string
	opPub            ed25519.PublicKey
	opPriv           ed25519.PrivateKey
	svcPub           ed25519.PublicKey
	svcPriv          ed25519.PrivateKey
	receipt          Claims
	server           string
	now              atomic.Int64
	transport        *countingTransport
	issued, expires  int64
	defaultHolderTxt string
}

func newOperatorEnv(t *testing.T) *operatorEnv {
	t.Helper()
	svcPub, svcPriv, receipt, _ := fixture(t)
	opPub, opPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	o := &operatorEnv{t: t, opFile: filepath.Join(dir, "operator-license.json"), licFile: filepath.Join(dir, "license.json"),
		opPub: opPub, opPriv: opPriv, svcPub: svcPub, svcPriv: svcPriv, receipt: receipt, server: receipt.ServerID,
		transport: &countingTransport{t: t}, defaultHolderTxt: "CelikPanel Frankfurt"}
	o.now.Store(receipt.IssuedAt + 3600)
	o.issued, o.expires = o.now.Load()-60, o.now.Load()+300*86400
	m, err := New(o.licFile, svcPub, o.server)
	if err != nil {
		t.Fatal(err)
	}
	m.operatorFile, m.operatorKey, m.operatorUID = o.opFile, opPub, uint32(os.Getuid())
	m.endpoint = "https://licence-service.invalid/account/"
	m.client = &http.Client{Transport: o.transport}
	m.clock = func() time.Time { return time.Unix(o.now.Load(), 0) }
	m.wait = 50 * time.Millisecond
	o.m = m
	return o
}

func (o *operatorEnv) claims() operatorlicense.Claims {
	return operatorlicense.Claims{Format: operatorlicense.Format, Product: operatorlicense.Product,
		LicenseID: strings.Repeat("1f", 16), ServerID: o.server, Holder: o.defaultHolderTxt, IssuedAt: o.issued, ExpiresAt: o.expires}
}

func (o *operatorEnv) signed(c operatorlicense.Claims) []byte {
	o.t.Helper()
	file, err := operatorlicense.Sign(o.opPriv, c)
	if err != nil {
		o.t.Fatal(err)
	}
	return file
}

// rawSigned signs any payload over the operator domain with priv.
func rawSigned(priv ed25519.PrivateKey, payload []byte) []byte {
	b, _ := json.Marshal(operatorlicense.Envelope{Payload: base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, operatorlicense.SignedMessage(payload)))})
	return b
}

func (o *operatorEnv) place(data []byte, mode os.FileMode) {
	o.t.Helper()
	_ = os.Remove(o.opFile)
	if err := os.WriteFile(o.opFile, data, 0o600); err != nil {
		o.t.Fatal(err)
	}
	if err := os.Chmod(o.opFile, mode); err != nil {
		o.t.Fatal(err)
	}
}

// receiptAt writes a service receipt issued at the given time as license.json.
func (o *operatorEnv) receiptAt(issued int64) []byte {
	o.t.Helper()
	c := o.receipt
	c.IssuedAt, c.ActivatedAt, c.RefreshAfter, c.OfflineUntil = issued, issued, issued+3600, issued+7*86400
	e := sign(o.t, c, o.svcPriv)
	b, _ := json.Marshal(e)
	if err := os.WriteFile(o.licFile, b, 0o600); err != nil {
		o.t.Fatal(err)
	}
	return b
}

func TestOperatorLicenceOpensThePanelWithoutTheService(t *testing.T) {
	o := newOperatorEnv(t)
	o.place(o.signed(o.claims()), 0o640)
	// Also with a stale service receipt beside it that is long due for a check.
	before := o.receiptAt(o.now.Load() - 6*86400)
	beforeInfo, _ := os.Stat(o.licFile)
	ctx := context.Background()
	for range 1000 {
		s := o.m.AccessStatus(ctx)
		if s.State != "active" || !s.CanProvision || s.Kind != KindOperator || s.Holder != "CelikPanel Frankfurt" ||
			s.ExpiresAt != o.expires || s.OfflineUntil != o.expires || s.Observation != ObservationKnown || s.OperatorFile != "" || s.Check != "" {
			t.Fatalf("status %+v", s)
		}
		if !o.m.CanProvision(ctx) {
			t.Fatal("CanProvision false")
		}
	}
	if err := o.m.Refresh(ctx, true); err != nil {
		t.Fatalf("Check again: %v", err)
	}
	if err := o.m.Activate(ctx, "CPK-"+strings.Repeat("a", 64), "host"); !errors.Is(err, errOperatorLicenseActive) {
		t.Fatalf("Activate: %v", err)
	}
	if err := o.m.request(ctx, "refresh", map[string]string{}); !errors.Is(err, errOperatorLicenseActive) {
		t.Fatalf("request: %v", err)
	}
	if s := o.m.Status(); s.State != "active" || s.Kind != KindOperator {
		t.Fatalf("Status %+v", s)
	}
	o.m.flightMu.Lock()
	flight := o.m.flight
	o.m.flightMu.Unlock()
	if n := o.transport.count.Load(); n != 0 || flight != nil || o.m.retryAt.Load() != 0 {
		t.Fatalf("%d requests, flight %v, retry %d", n, flight, o.m.retryAt.Load())
	}
	after, _ := os.ReadFile(o.licFile)
	afterInfo, _ := os.Stat(o.licFile)
	if !bytes.Equal(before, after) || !afterInfo.ModTime().Equal(beforeInfo.ModTime()) {
		t.Fatal("license.json was written")
	}
	// No license.json at all: the same, and none is created.
	_ = os.Remove(o.licFile)
	if s := o.m.AccessStatus(ctx); !s.CanProvision || s.Kind != KindOperator {
		t.Fatalf("without license.json: %+v", s)
	}
	_ = o.m.Refresh(ctx, true)
	if _, err := os.Lstat(o.licFile); !os.IsNotExist(err) {
		t.Fatal("license.json was created")
	}
	if n := o.transport.count.Load(); n != 0 {
		t.Fatalf("%d requests", n)
	}
}

func TestOperatorLicenceEndsToTheSecond(t *testing.T) {
	o := newOperatorEnv(t)
	o.place(o.signed(o.claims()), 0o640)
	o.now.Store(o.expires - 1)
	if s := o.m.AccessStatus(context.Background()); s.State != "active" || !s.CanProvision || s.OfflineForSeconds != 1 {
		t.Fatalf("a second before the end: %+v", s)
	}
	o.now.Store(o.expires)
	s := o.m.AccessStatus(context.Background())
	if s.State != "expired" || s.CanProvision || s.Kind != KindOperator || s.Observation != ObservationKnown || s.ExpiresAt != o.expires {
		t.Fatalf("at the end: %+v", s)
	}
	// Entering a licence key works as today: the request goes out.
	o.transport.allowed.Store(true)
	if err := o.m.Activate(context.Background(), "CPK-"+strings.Repeat("a", 64), "host"); err == nil || errors.Is(err, errOperatorLicenseActive) {
		t.Fatalf("Activate after the end: %v", err)
	}
	if o.transport.count.Load() != 1 {
		t.Fatalf("activation made %d requests", o.transport.count.Load())
	}
	// A service receipt that opens the panel decides once the operator licence ended.
	o.receiptAt(o.now.Load() - 60)
	if s := o.m.Status(); s.State != "active" || !s.CanProvision || s.Kind != "" || s.LicenseID != o.receipt.LicenseID {
		t.Fatalf("ended operator licence with a valid receipt: %+v", s)
	}
}

func TestOperatorLicenceClock(t *testing.T) {
	o := newOperatorEnv(t)
	skew := int64(ClockSkew / time.Second)
	c := o.claims()
	c.IssuedAt = o.now.Load() + skew + 1
	o.place(o.signed(c), 0o640)
	s := o.m.Status()
	if s.State != "verification_unavailable" || s.Reason != ReasonClockBehind || s.CanProvision || s.Kind != KindOperator ||
		s.Observation != ObservationUnavailable || s.OperatorFile != "" {
		t.Fatalf("issued in the future: %+v", s)
	}
	c.IssuedAt = o.now.Load() + skew
	o.place(o.signed(c), 0o640)
	if s := o.m.Status(); s.State != "active" || !s.CanProvision {
		t.Fatalf("issued within the skew: %+v", s)
	}
	// The clock set back while the panel runs, under a licence issued an hour
	// earlier (so only the set-back detection can see it).
	c.IssuedAt = o.now.Load() - 3600
	o.place(o.signed(c), 0o640)
	if s := o.m.Status(); !s.CanProvision {
		t.Fatalf("issued an hour ago: %+v", s)
	}
	o.now.Add(-2 * skew)
	if s := o.m.Status(); s.Reason != ReasonClockBehind || s.CanProvision {
		t.Fatalf("clock set back: %+v", s)
	}
	o.now.Add(2 * skew)
	if s := o.m.Status(); !s.CanProvision {
		t.Fatalf("clock restored: %+v", s)
	}
	if o.transport.count.Load() != 0 {
		t.Fatal("requests made")
	}
}

// A panel started while its clock ran ahead, whose clock was then corrected,
// is closed by the set-back mark alone. Ordinary requests leave it closed;
// "Check again" (the forced check) opens it without a restart. A clock that is
// really before issued_at (less the skew) stays closed and keeps the mark. The
// licence service is never contacted.
func TestOperatorLicenceCheckAgainAfterTheClockIsCorrected(t *testing.T) {
	o := newOperatorEnv(t)
	ctx := context.Background()
	skew := int64(ClockSkew / time.Second)
	o.place(o.signed(o.claims()), 0o640)
	right := o.now.Load()
	issued := o.issued
	// The panel starts while the clock runs an hour ahead.
	o.now.Store(right + 3600)
	if s := o.m.AccessStatus(ctx); !s.CanProvision || s.Kind != KindOperator {
		t.Fatalf("clock ahead: %+v", s)
	}
	// Time synchronisation corrects it.
	o.now.Store(right)
	closed := func(label string) {
		t.Helper()
		s := o.m.Status()
		if s.State != "verification_unavailable" || s.Reason != ReasonClockBehind || s.CanProvision || s.Kind != KindOperator {
			t.Fatalf("%s: %+v", label, s)
		}
	}
	closed("clock corrected")
	for range 20 {
		if s := o.m.AccessStatus(ctx); s.CanProvision {
			t.Fatalf("an ordinary request cleared the mark: %+v", s)
		}
	}
	_ = o.m.Refresh(ctx, false)
	closed("ordinary refresh")
	// A clock still more than the skew before issued_at: "Check again" keeps
	// the panel closed and the mark as it was.
	o.now.Store(issued - skew - 1)
	_ = o.m.Refresh(ctx, true)
	closed("Check again, clock before issued_at")
	o.now.Store(issued - skew)
	closed("mark kept after a refused Check again")
	// At issued_at less the skew, "Check again" opens it.
	if err := o.m.Refresh(ctx, true); err != nil {
		t.Fatalf("Check again: %v", err)
	}
	if s := o.m.Status(); s.State != "active" || !s.CanProvision || s.Kind != KindOperator || s.Reason != "" {
		t.Fatalf("after Check again: %+v", s)
	}
	o.now.Store(right)
	if s := o.m.AccessStatus(ctx); !s.CanProvision || s.Kind != KindOperator {
		t.Fatalf("clock moving on: %+v", s)
	}
	// The protection stays: a clock set back again closes it again.
	o.now.Store(right - 2*skew)
	closed("set back again")
	if n := o.transport.count.Load(); n != 0 {
		t.Fatalf("%d requests", n)
	}
}

// "Check again" on an operator licence that ended, or is refused for the
// clock, with no license.json: no error, and the status says which. The
// licence service is not contacted.
func TestOperatorLicenceCheckAgainWithoutLicenseJSONTellsTheState(t *testing.T) {
	o := newOperatorEnv(t)
	ctx := context.Background()
	o.place(o.signed(o.claims()), 0o640)
	o.now.Store(o.expires)
	if err := o.m.Refresh(ctx, true); err != nil {
		t.Fatalf("Check again after the end: %v", err)
	}
	if s := o.m.Status(); s.State != "expired" || s.CanProvision || s.Kind != KindOperator || s.Reason != "" {
		t.Fatalf("after the end: %+v", s)
	}
	o = newOperatorEnv(t)
	c := o.claims()
	c.IssuedAt = o.now.Load() + int64(ClockSkew/time.Second) + 60
	o.place(o.signed(c), 0o640)
	if err := o.m.Refresh(ctx, true); err != nil {
		t.Fatalf("Check again with the clock before issued_at: %v", err)
	}
	if s := o.m.Status(); s.State != "verification_unavailable" || s.Reason != ReasonClockBehind || s.CanProvision || s.Kind != KindOperator {
		t.Fatalf("clock before issued_at: %+v", s)
	}
	if _, err := os.Lstat(o.licFile); !os.IsNotExist(err) {
		t.Fatal("license.json was created")
	}
	if n := o.transport.count.Load(); n != 0 {
		t.Fatalf("%d requests", n)
	}
}

func TestOperatorLicenceNotAcceptedOpensNothingAndChangesNothing(t *testing.T) {
	o := newOperatorEnv(t)
	good := o.claims()
	payload, _ := json.Marshal(good)
	with := func(edit func(map[string]any)) []byte {
		m := map[string]any{}
		_ = json.Unmarshal(payload, &m)
		edit(m)
		b, _ := json.Marshal(m)
		return rawSigned(o.opPriv, b)
	}
	goodFile := o.signed(good)
	var e operatorlicense.Envelope
	_ = json.Unmarshal(goodFile, &e)
	sig, _ := base64.StdEncoding.DecodeString(e.Signature)
	sig[5] ^= 0x40
	flipped, _ := json.Marshal(operatorlicense.Envelope{Payload: e.Payload, Signature: base64.StdEncoding.EncodeToString(sig)})
	// A licence service receipt placed as the operator file.
	receiptFile, _ := json.Marshal(sign(t, o.receipt, o.svcPriv))
	receiptNoToken := bytes.Replace(receiptFile, []byte(`,"activation_token":"`+strings.Repeat("c", 64)+`"`), nil, 1)
	other := good
	other.ServerID = strings.Repeat("d", 64)

	type fileCase struct {
		name   string
		data   []byte
		mode   os.FileMode
		reason string
	}
	cases := []fileCase{
		{"bad signature", flipped, 0o640, operatorlicense.ReasonBadSignature},
		{"signed by the service key", rawSigned(o.svcPriv, payload), 0o640, operatorlicense.ReasonBadSignature},
		{"service receipt as the operator file", receiptFile, 0o640, operatorlicense.ReasonMalformed},
		{"service receipt without its token", receiptNoToken, 0o640, operatorlicense.ReasonUnknownFormat},
		{"another server", o.signed(other), 0o640, operatorlicense.ReasonOtherServer},
		{"unknown claim", with(func(m map[string]any) { m["offline_until"] = o.expires }), 0o640, operatorlicense.ReasonMalformed},
		{"unknown format", with(func(m map[string]any) { m["format"] = "celikpanel-operator-license-v2" }), 0o640, operatorlicense.ReasonUnknownFormat},
		{"unknown envelope field", bytes.Replace(goodFile, []byte(`{"payload"`), []byte(`{"seen_at":1,"payload"`), 1), 0o640, operatorlicense.ReasonMalformed},
		{"trailing data", append(bytes.Clone(bytes.TrimSpace(goodFile)), []byte(`{}`)...), 0o640, operatorlicense.ReasonMalformed},
		{"non-strict base64", bytes.Replace(goodFile, []byte(`","signature"`), []byte(`\r\n","signature"`), 1), 0o640, operatorlicense.ReasonMalformed},
		{"over the size limit", append(bytes.Clone(bytes.TrimSpace(goodFile)), bytes.Repeat([]byte(" "), operatorlicense.MaxFileSize)...), 0o640, operatorlicense.ReasonTooLarge},
		{"end before start", with(func(m map[string]any) { m["expires_at"] = o.issued - 1 }), 0o640, operatorlicense.ReasonMalformed},
		{"more than 366 days", with(func(m map[string]any) { m["expires_at"] = o.issued + 366*86400 + 1 }), 0o640, operatorlicense.ReasonMalformed},
		{"group-writable", goodFile, 0o660, operatorlicense.ReasonWritable},
		{"other-writable", goodFile, 0o642, operatorlicense.ReasonWritable},
	}
	check := func(label, reason string, wantReceipt Status) {
		t.Helper()
		s := o.m.AccessStatus(context.Background())
		if s.OperatorFile != reason || s.Kind != "" || s.Holder != "" {
			t.Fatalf("%s: %+v, want reason %s", label, s, reason)
		}
		s.OperatorFile = ""
		wantReceipt.VerifiedSecondsAgo, s.VerifiedSecondsAgo = 0, 0
		if s != wantReceipt {
			t.Fatalf("%s: the operator file changed what license.json gives:\n got %+v\nwant %+v", label, s, wantReceipt)
		}
	}
	for _, receipt := range []string{"missing", "active"} {
		_ = os.Remove(o.licFile)
		_ = os.Remove(o.opFile)
		if receipt == "active" {
			o.receiptAt(o.now.Load() - 60)
		}
		want := o.m.Status()
		if want.State != receipt {
			t.Fatalf("control: %+v", want)
		}
		for _, tc := range cases {
			o.place(tc.data, tc.mode)
			check(receipt+": "+tc.name, tc.reason, want)
		}
		// Not owned by the expected owner (root on a server).
		o.place(goodFile, 0o640)
		o.m.operatorUID = uint32(os.Getuid()) + 1
		check(receipt+": not root-owned", operatorlicense.ReasonNotRootOwned, want)
		o.m.operatorUID = uint32(os.Getuid())
		// A symbolic link to a good file, a directory and a pipe.
		target := o.opFile + ".target"
		_ = os.WriteFile(target, goodFile, 0o640)
		_ = os.Remove(o.opFile)
		if err := os.Symlink(target, o.opFile); err != nil {
			t.Fatal(err)
		}
		check(receipt+": link", operatorlicense.ReasonNotRegular, want)
		_ = os.Remove(o.opFile)
		if err := os.Mkdir(o.opFile, 0o750); err != nil {
			t.Fatal(err)
		}
		check(receipt+": directory", operatorlicense.ReasonNotRegular, want)
		_ = os.Remove(o.opFile)
		if err := syscall.Mkfifo(o.opFile, 0o640); err != nil {
			t.Fatal(err)
		}
		check(receipt+": pipe", operatorlicense.ReasonNotRegular, want)
		_ = os.Remove(o.opFile)
		// No usable pin in this build: nothing verifies.
		o.place(goodFile, 0o640)
		o.m.operatorKey = nil
		check(receipt+": no pinned key", operatorlicense.ReasonNoKey, want)
		o.m.operatorKey, _ = operatorKeyFrom("")
		check(receipt+": empty pin", operatorlicense.ReasonNoKey, want)
		o.m.operatorKey = o.opPub
		// Control: the good file opens the panel.
		if s := o.m.Status(); s.Kind != KindOperator || !s.CanProvision {
			t.Fatalf("control file: %+v", s)
		}
	}
	if o.transport.count.Load() != 0 {
		t.Fatalf("%d requests", o.transport.count.Load())
	}
}

func TestOperatorPayloadAsLicenseJSONIsNeverActive(t *testing.T) {
	o := newOperatorEnv(t)
	payload, _ := json.Marshal(o.claims())
	token := strings.Repeat("c", 64)
	forms := map[string][]byte{
		// The operator file as it is, under either key.
		"operator file, operator key": o.signed(o.claims()),
		"operator file, service key":  rawSigned(o.svcPriv, payload),
	}
	// The operator payload signed the receipt way (raw payload) by the service
	// key, with an activation token: the closed v1 claims still refuse it.
	raw, _ := json.Marshal(Envelope{Payload: base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(o.svcPriv, payload)), ActivationToken: token})
	forms["operator payload, receipt signature"] = raw
	// A v1 receipt signed with the operator key: the service key does not verify it.
	byOperator, _ := json.Marshal(sign(t, o.receipt, o.opPriv))
	forms["v1 receipt by the operator key"] = byOperator
	o.m.operatorFile = ""
	for name, data := range forms {
		if err := os.WriteFile(o.licFile, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if s := o.m.Status(); s.State != "invalid" || s.CanProvision || s.Kind != "" {
			t.Fatalf("%s as license.json: %+v", name, s)
		}
	}
	// And the operator key never verifies a v1 receipt directly.
	if _, err := Verify(sign(t, o.receipt, o.svcPriv), o.opPub, o.server, time.Unix(o.now.Load(), 0)); err == nil {
		t.Fatal("the operator key verified a licence service receipt")
	}
}

func TestRemovingTheOperatorLicenceRestoresTodaysBehaviour(t *testing.T) {
	o := newOperatorEnv(t)
	o.place(o.signed(o.claims()), 0o640)
	if s := o.m.AccessStatus(context.Background()); s.Kind != KindOperator || !s.CanProvision {
		t.Fatalf("with the file: %+v", s)
	}
	_ = os.Remove(o.opFile)
	if s := o.m.AccessStatus(context.Background()); s.State != "missing" || s.CanProvision || s.Kind != "" || s.OperatorFile != "" {
		t.Fatalf("after removal: %+v", s)
	}
	o.place(o.signed(o.claims()), 0o640)
	o.receiptAt(o.now.Load() - 60)
	_ = os.Remove(o.opFile)
	if s := o.m.Status(); s.State != "active" || s.Kind != "" || s.LicenseID != o.receipt.LicenseID {
		t.Fatalf("after removal, with a receipt: %+v", s)
	}
}

// What the signing tool makes with a key made now, the panel accepts.
func TestTheToolsLicenceOpensThePanel(t *testing.T) {
	o := newOperatorEnv(t)
	dir := t.TempDir()
	passphrase := []byte("a passphrase for this test")
	public, err := operatorsign.NewKey(dir, passphrase, operatorsign.KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1}, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := operatorsign.LoadKey(dir, passphrase)
	if err != nil {
		t.Fatal(err)
	}
	// The panel's server id of a machine id is the tool's.
	machine := "0123456789abcdef0123456789abcdef"
	server, _ := ServerID([]byte(machine))
	o.server, o.m.server = server, server
	l, err := operatorsign.SignLicence(priv, machine, "CelikPanel Boston", 365, time.Unix(o.now.Load(), 0), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if l.Claims.ServerID != server || server != operatorServerIDVector {
		t.Fatalf("tool server id %s, panel %s", l.Claims.ServerID, server)
	}
	key, err := operatorKeyFrom(public)
	if err != nil {
		t.Fatal(err)
	}
	o.m.operatorKey = key
	o.place(l.File, 0o640)
	s := o.m.AccessStatus(context.Background())
	if s.State != "active" || !s.CanProvision || s.Kind != KindOperator || s.Holder != "CelikPanel Boston" ||
		s.ExpiresAt != o.now.Load()-operatorlicense.ClockSkewSeconds+365*86400 {
		t.Fatalf("tool licence: %+v", s)
	}
	if hex.EncodeToString(key) != public || o.transport.count.Load() != 0 {
		t.Fatal("unexpected key or requests")
	}
	// The signing computer's clock runs ahead of the server's: up to twice the
	// skew, the file the tool signs opens the panel at once; beyond it, the
	// panel waits for its own clock (clock_behind), as it would for any file
	// dated after its clock.
	skew := int64(ClockSkew / time.Second)
	for _, c := range []struct {
		ahead int64
		open  bool
	}{{0, true}, {skew, true}, {2 * skew, true}, {2*skew + 1, false}} {
		l, err := operatorsign.SignLicence(priv, machine, "CelikPanel Boston", 365, time.Unix(o.now.Load()+c.ahead, 0), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		o.place(l.File, 0o640)
		s := o.m.Status()
		if s.CanProvision != c.open || s.Kind != KindOperator || !c.open && s.Reason != ReasonClockBehind {
			t.Fatalf("signing clock %d s ahead: %+v", c.ahead, s)
		}
	}
}
