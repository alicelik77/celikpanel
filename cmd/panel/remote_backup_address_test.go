package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/remotebackup"
)

// The address of a remote backup destination owned by an account (9
// December 2026, security correction): only a public address of another
// machine. The administrator's destinations keep the free choice.

const errCodeRemoteDestinationNotAllowed = "REMOTE_DESTINATION_NOT_ALLOWED"

func withRemoteDestinationSeams(t *testing.T, records map[string][]string, interfaces []string) {
	t.Helper()
	oldLookup, oldInterfaces := remoteDestinationLookup, proxyTargetInterfaceAddrs
	remoteDestinationLookup = fakeProxyLookup(records)
	proxyTargetInterfaceAddrs = func() ([]net.Addr, error) {
		var out []net.Addr
		for _, value := range interfaces {
			out = append(out, &net.IPNet{IP: net.ParseIP(value), Mask: net.CIDRMask(24, 32)})
		}
		return out, nil
	}
	t.Cleanup(func() { remoteDestinationLookup, proxyTargetInterfaceAddrs = oldLookup, oldInterfaces })
}

// fakeRemoteProbe replaces the SFTP key probe and records whether it was
// guarded; it never connects.
func fakeRemoteProbe(t *testing.T) *[]bool {
	t.Helper()
	var probed []bool
	old := probeRemoteHostKey
	probeRemoteHostKey = func(_ context.Context, _ string, _ int, guard *netguard.Guard) (remotebackup.SFTPHostKey, error) {
		probed = append(probed, guard != nil)
		return remotebackup.SFTPHostKey{Key: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl", Fingerprint: "SHA256:presented"}, nil
	}
	t.Cleanup(func() { probeRemoteHostKey = old })
	return &probed
}

func remoteRouteRequest(method, path, body string, caller *Caller) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	return r.WithContext(context.WithValue(r.Context(), callerKey, caller))
}

func s3DestinationBody(t *testing.T, endpoint string, virtualHosted bool) string {
	t.Helper()
	raw, err := json.Marshal(remoteDestinationBody{
		Name: "mine", Kind: remoteDestinationKindS3,
		Config:     remoteDestinationConfig{Endpoint: endpoint, Bucket: "b", AccessKeyID: "AKIDTESTKEY1234", VirtualHosted: virtualHosted},
		Secret:     remoteDestinationSecret{SecretAccessKey: "very-secret-storage-key-123"},
		Passphrase: "Correct horse battery staple",
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func sftpDestinationBody(t *testing.T, host string) string {
	t.Helper()
	raw, err := json.Marshal(remoteDestinationBody{
		Name: "mine", Kind: remoteDestinationKindSFTP,
		Config:     remoteDestinationConfig{Host: host, Port: 22, User: "u", Path: "/b"},
		Secret:     remoteDestinationSecret{Password: "pw-123456"},
		Passphrase: "Correct horse battery staple",
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func countRemoteDestinations(t *testing.T, f remoteFixture) int {
	t.Helper()
	var n int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM remote_backup_destinations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The test and the save of a customer's or reseller's own destination are
// refused for an address inside, before anything is opened or saved; the
// administrator's destination at a private address still works.
func TestRemoteDestinationAddressRuleByRoleOnTestAndSave(t *testing.T) {
	f := newRemoteFixture(t)
	probed := fakeRemoteProbe(t)
	ctx := context.Background()
	customer := &Caller{ID: f.customerID, Role: roleCustomer}
	reseller := &Caller{ID: f.resellerID, Role: roleReseller}
	admin := &Caller{ID: f.adminID, Role: roleAdmin}
	for _, c := range []*Caller{customer, reseller} {
		if refusal, err := f.panel.ownDestinationRefusal(ctx, c); err != nil || refusal != "" {
			t.Fatalf("%s may not add an own destination in the fixture: %q %v", c.Role, refusal, err)
		}
	}

	inside := map[string]string{
		"loopback":            s3DestinationBody(t, "https://127.0.0.1:9000", false),
		"loopback name":       s3DestinationBody(t, "https://localhost:9000", false),
		"private":             s3DestinationBody(t, "https://10.0.0.5", false),
		"metadata":            s3DestinationBody(t, "https://169.254.169.254", false),
		"mapped loopback":     s3DestinationBody(t, "https://[::ffff:127.0.0.1]:9000", false),
		"ipv6 loopback":       s3DestinationBody(t, "https://[::1]:9000", false),
		"name to private":     s3DestinationBody(t, "https://rebind.example", false),
		"virtual-hosted name": s3DestinationBody(t, "https://lan.example", true), // dialled as b.lan.example
		"this server":         s3DestinationBody(t, "https://198.51.101.9:1923", false),
		"decimal spelling":    s3DestinationBody(t, "https://2130706433", false),
		"sftp loopback":       sftpDestinationBody(t, "127.0.0.1"),
		"sftp name inside":    sftpDestinationBody(t, "storage.lan.example"),
		"sftp this server":    sftpDestinationBody(t, "198.51.101.9"),
	}
	// The virtual-hosted host is the bucket under the endpoint's host.
	oldLookup := remoteDestinationLookup
	remoteDestinationLookup = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		if host == "b.lan.example" {
			return []net.IPAddr{{IP: net.ParseIP("172.16.5.5")}}, nil
		}
		return oldLookup(ctx, host)
	}

	before := countRemoteDestinations(t, f)
	for _, c := range []*Caller{customer, reseller} {
		for name, body := range inside {
			w := httptest.NewRecorder()
			f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", body, c))
			var result remoteTestResult
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK {
				t.Fatalf("%s %s test: %d %s", c.Role, name, w.Code, w.Body.String())
			}
			// The screen says the code in the reader's language; the server's
			// English is the administrator's only.
			g := result.Guidance
			if result.OK || g == nil || g.Code != errCodeRemoteDestinationNotAllowed || g.Result != remoteFailurePrerequisite ||
				g.WhoActs != "destination_owner" || g.NextAction != "" || g.Reason != "" || g.Resumes != "" {
				t.Fatalf("%s %s test: %s", c.Role, name, w.Body.String())
			}
			if len(result.Steps) != 1 || result.Steps[0].Step != "connect" || result.Steps[0].OK {
				t.Fatalf("%s %s steps: %+v", c.Role, name, result.Steps)
			}

			w = httptest.NewRecorder()
			f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations", body, c))
			if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"saved":false`) ||
				!strings.Contains(w.Body.String(), errCodeRemoteDestinationNotAllowed) {
				t.Fatalf("%s %s save: %d %s", c.Role, name, w.Code, w.Body.String())
			}
		}
	}
	if got := countRemoteDestinations(t, f); got != before {
		t.Fatalf("a refused destination was saved: %d -> %d", before, got)
	}
	if len(f.store.opened) != 0 || len(*probed) != 0 || f.store.puts != 0 {
		t.Fatalf("a refused destination was opened %v, probed %v, written %d", f.store.opened, *probed, f.store.puts)
	}

	// A public address: tested and saved, and the store is opened guarded.
	for _, c := range []*Caller{customer, reseller} {
		w := httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations", s3DestinationBody(t, "https://s3.example", false), c))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"saved":true`) {
			t.Fatalf("%s public save: %d %s", c.Role, w.Code, w.Body.String())
		}
		var owner int
		if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(owner_user_id, 0) FROM remote_backup_destinations ORDER BY id DESC LIMIT 1`).Scan(&owner); err != nil || owner != c.ID {
			t.Fatalf("%s public save owner %d %v", c.Role, owner, err)
		}
		if last := f.store.opened[len(f.store.opened)-1]; !last {
			t.Fatalf("%s: an account's destination was opened without the guard", c.Role)
		}
	}
	// An account's SFTP destination at a public address: probed guarded.
	w := httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", sftpDestinationBody(t, "backup.example"), customer))
	if !strings.Contains(w.Body.String(), "REMOTE_HOST_KEY_CONFIRM") || len(*probed) != 1 || !(*probed)[0] {
		t.Fatalf("customer's public SFTP: %s %v", w.Body.String(), *probed)
	}

	// The administrator's destination on the private network keeps working,
	// opened and probed without the guard.
	opened := len(f.store.opened)
	for name, body := range map[string]string{
		"private":  s3DestinationBody(t, "https://10.0.0.5", false),
		"name":     s3DestinationBody(t, "https://storage.lan.example", false),
		"loopback": s3DestinationBody(t, "https://127.0.0.1:9000", false),
	} {
		w := httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", body, admin))
		if !strings.Contains(w.Body.String(), `"ok":true`) {
			t.Fatalf("administrator %s test: %d %s", name, w.Code, w.Body.String())
		}
		w = httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations", body, admin))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"saved":true`) {
			t.Fatalf("administrator %s save: %d %s", name, w.Code, w.Body.String())
		}
	}
	for _, guarded := range f.store.opened[opened:] {
		if guarded {
			t.Fatal("the administrator's destination was opened with the guard")
		}
	}
	w = httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", sftpDestinationBody(t, "10.0.0.5"), admin))
	if !strings.Contains(w.Body.String(), "REMOTE_HOST_KEY_CONFIRM") || len(*probed) != 2 || (*probed)[1] {
		t.Fatalf("administrator's private SFTP: %s %v", w.Body.String(), *probed)
	}

	// A saved destination of an account changed to an address inside: the
	// change is refused and the stored settings stay.
	var ownID int64
	f.panel.db.GetDB().QueryRow(`SELECT id FROM remote_backup_destinations WHERE owner_user_id = ? ORDER BY id DESC LIMIT 1`, f.customerID).Scan(&ownID)
	change, _ := json.Marshal(map[string]any{"name": "mine", "config": remoteDestinationConfig{Endpoint: "https://10.9.9.9", Bucket: "b", AccessKeyID: "AKIDTESTKEY1234"}, "secret": map[string]string{}})
	w = httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPut, "/api/v1/remote-backup/destinations/"+strconv.FormatInt(ownID, 10), string(change), customer))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeRemoteDestinationNotAllowed) {
		t.Fatalf("change to an inside address: %d %s", w.Code, w.Body.String())
	}
	stored, _ := f.panel.loadRemoteDestination(ctx, ownID)
	if stored.Config.Endpoint != "https://s3.example" {
		t.Fatalf("the refused change was stored: %+v", stored.Config)
	}
}

// A destination saved before this correction that points inside is not
// changed or removed; its next run is refused before any connection, with
// words of its own, and is not retried by itself.
func TestRemoteDestinationSavedEarlierIsRefusedAtItsNextRun(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	db := f.panel.db.GetDB()
	for _, endpoint := range []string{"https://10.1.2.3", "https://rebind.example", "https://169.254.169.254"} {
		cfg, _ := json.Marshal(remoteDestinationConfig{Endpoint: endpoint, Bucket: "b", AccessKeyID: "AKIDTESTKEY1234"})
		if _, err := db.Exec(`UPDATE remote_backup_destinations SET config_json = ? WHERE id = ?`, string(cfg), f.ownDest); err != nil {
			t.Fatal(err)
		}
		id, created, err := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.ownDest,
			Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.customerID)})
		if err != nil || !created {
			t.Fatalf("%s: queue %v", endpoint, err)
		}
		f.panel.runRemoteBackupQueue(ctx)
		op, _ := f.panel.loadRemoteOperation(ctx, id)
		if op.State != remoteOpFailed || op.FailureClass != remoteFailurePrerequisite || op.FailureCode != errCodeRemoteDestinationNotAllowed || op.Attempts > 1 {
			t.Fatalf("%s: %+v", endpoint, op)
		}
		view := f.panel.remoteOperationViewFor(ctx, op, true)
		if view.Guidance.WhoActs != "destination_owner" || !strings.Contains(view.Guidance.NextAction, "public address") ||
			!strings.Contains(view.Guidance.Reason, "nothing was sent") {
			t.Fatalf("%s guidance: %+v", endpoint, view.Guidance)
		}
		// The destination's owner sees it on their destinations screen too.
		var lastResult, lastAt string
		if err := db.QueryRow(`SELECT last_test_result, COALESCE(last_test_at, '') FROM remote_backup_destinations WHERE id = ?`, f.ownDest).
			Scan(&lastResult, &lastAt); err != nil || lastResult != errCodeRemoteDestinationNotAllowed || lastAt == "" {
			t.Fatalf("%s: the destination's last check %q at %q (%v)", endpoint, lastResult, lastAt, err)
		}
		db.Exec(`UPDATE remote_backup_destinations SET last_test_result = 'ok' WHERE id = ?`, f.ownDest)
		d, err := f.panel.loadRemoteDestination(ctx, f.ownDest)
		if err != nil || d.Config.Endpoint != endpoint {
			t.Fatalf("%s: the earlier destination was changed: %+v %v", endpoint, d.Config, err)
		}
	}
	if len(f.store.opened) != 0 || f.store.puts != 0 {
		t.Fatalf("an earlier inside destination was opened %v or written %d", f.store.opened, f.store.puts)
	}

	// A scheduled run makes no local copy for a destination it cannot use.
	if _, err := db.Exec(`INSERT INTO remote_backup_policies (destination_id, domain_id, frequency, backup_type, keep_daily, keep_weekly, created_by)
		VALUES (?, ?, 'daily', 'full', 2, 0, ?)`, f.ownDest, f.domainID, f.customerID); err != nil {
		t.Fatal(err)
	}
	f.panel.queueDueRemotePolicies(ctx, time.Now())
	f.panel.runRemoteBackupQueue(ctx)
	var code string
	db.QueryRow(`SELECT failure_code FROM remote_backup_operations WHERE policy_id IS NOT NULL AND policy_id > 0 ORDER BY created_at DESC LIMIT 1`).Scan(&code)
	if code != errCodeRemoteDestinationNotAllowed || len(f.agent.creates) != 0 {
		t.Fatalf("scheduled run: code %q, local copies %d", code, len(f.agent.creates))
	}

	// Listing the site's copies there is refused the same way.
	w := httptest.NewRecorder()
	r := remoteRouteRequest(http.MethodGet, "/api/v1/domains/x/backups/remote/objects?destination_id="+strconv.FormatInt(f.ownDest, 10), "", &Caller{ID: f.customerID, Role: roleCustomer})
	f.panel.handleDomainRemoteBackup(w, r, f.domainID, "backup-remote-objects")
	if !strings.Contains(w.Body.String(), errCodeRemoteDestinationNotAllowed) || len(f.store.opened) != 0 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}

	// The administrator's server-wide destination on the private network
	// still runs, opened without the guard.
	cfg, _ := json.Marshal(remoteDestinationConfig{Endpoint: "https://10.1.2.3", Bucket: "b", AccessKeyID: "AKIDTESTKEY1234"})
	db.Exec(`UPDATE remote_backup_destinations SET config_json = ? WHERE id = ?`, string(cfg), f.serverDest)
	id, _, _ := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.serverDest,
		Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.adminID)})
	f.panel.runRemoteBackupQueue(ctx)
	op, _ := f.panel.loadRemoteOperation(ctx, id)
	if op.State != remoteOpSucceeded || f.store.puts == 0 || len(f.store.opened) != 1 || f.store.opened[0] {
		t.Fatalf("administrator's private destination: %+v puts %d opened %v", op, f.store.puts, f.store.opened)
	}
}

// The words of the refusal: what happened, nothing saved or sent, who acts,
// what to do; never retried; the same for the worker and the test.
func TestRemoteDestinationNotAllowedWords(t *testing.T) {
	err := remotebackup.AddressRefused("connect", "storage.lan.example")
	f := classifyRemoteError(err)
	if f.class != remoteFailurePrerequisite || f.code != errCodeRemoteDestinationNotAllowed || f.retry {
		t.Fatalf("classified as %+v", f)
	}
	for _, want := range []string{"storage.lan.example", "does not lead to a public address of another machine", "nothing was sent"} {
		if !strings.Contains(f.detail, want) {
			t.Errorf("detail %q lacks %q", f.detail, want)
		}
	}
	next := remoteNextAction(errCodeRemoteDestinationNotAllowed)
	for _, want := range []string{"public address", "save again", "administrator", "offered to accounts"} {
		if !strings.Contains(next, want) {
			t.Errorf("next action %q lacks %q", next, want)
		}
	}
	if stored := auditReason(f.detail); !strings.HasSuffix(stored, "another machine") {
		t.Fatalf("the stored detail is cut: %q", stored)
	}
	// A host of 100 characters (a virtual-hosted bucket under a long
	// endpoint): the stored detail keeps the whole sentence.
	long := strings.Repeat("b", 40) + ".s3." + strings.Repeat("e", 40) + ".storage.example"
	long += strings.Repeat("x", 100-len(long))
	for _, op := range []string{"connect", "probe", "put", "get", "list", "stat", "delete"} {
		stored := auditReason(classifyRemoteError(remotebackup.AddressRefused(op, long)).detail)
		if strings.Contains(stored, "…") || !strings.HasSuffix(stored, "does not lead to a public address of another machine") {
			t.Fatalf("%s: the stored detail is cut: %q", op, stored)
		}
		if !strings.HasPrefix(stored, op+": nothing was sent: "+long+" ") {
			t.Fatalf("%s: the stored detail lost the host: %q", op, stored)
		}
	}
	if who := remoteFailureWho(errCodeRemoteDestinationNotAllowed, false); who != "destination_owner" {
		t.Fatalf("who acts: %q", who)
	}
	if remotebackup.Transient(err) {
		t.Fatal("an address refusal is retried")
	}
}

// The proxy check now shares the rule; the ranges the rule gained are
// refused for a proxy site's upstream too (documentation, discard, protocol
// assignment and segment routing ranges; IPv4-translated and 6to4 forms).
func TestProxyTargetRuleSharedRanges(t *testing.T) {
	lookup := fakeProxyLookup(nil)
	for _, target := range []string{
		"http://192.0.2.10", "http://198.51.100.10", "http://203.0.113.10", "http://192.88.99.1",
		"http://[2001:db8::1]", "http://[3fff::1]", "http://[100::1]", "http://[2001::1]", "http://[5f00::1]",
		"http://[::ffff:0:127.0.0.1]", "http://[2002:7f00:1::1]", "http://[2002:a9fe:a9fe::]",
		"http://168.63.129.16", "http://[64:ff9b::a83f:8110]",
	} {
		refusal := checkProxyTarget(context.Background(), target, lookup, nil)
		if refusal == nil || refusal.Reason != proxyTargetReasonInternal {
			t.Errorf("%s: %+v", target, refusal)
			continue
		}
		// One sentence that is true for every refused range.
		if message := refusal.Message(); !strings.Contains(message, "is not, and does not point to, a public address of another machine") ||
			strings.Contains(message, "local or private network address") {
			t.Errorf("%s: %s", target, message)
		}
	}
	for _, target := range []string{"http://[2002:cb00:720a::1]", "http://[::ffff:0:203.0.114.10]", "http://168.63.129.17"} {
		if refusal := checkProxyTarget(context.Background(), target, lookup, nil); refusal != nil {
			t.Errorf("%s refused: %s", target, refusal.Reason)
		}
	}
	// An IPv6 form that carries this server's own IPv4 address is this server.
	own := []netip.Addr{netip.MustParseAddr("198.51.101.9")}
	for _, target := range []string{"http://[64:ff9b::c633:6509]", "http://[2002:c633:6509::1]", "http://[::ffff:0:198.51.101.9]"} {
		if refusal := checkProxyTarget(context.Background(), target, lookup, own); refusal == nil || refusal.Reason != proxyTargetReasonThisServer {
			t.Errorf("%s: %+v", target, refusal)
		}
	}
}

// The Panel's real store and key probe functions (not the tests' stand-ins)
// keep the guard: an account's destination whose name only the dial can judge
// ("localhost" resolves to the loopback when it is dialled) is refused at the
// dial with the address refusal, and nothing reaches the listener there.
// Without the guard (the administrator's) the same probe reaches it.
func TestRemoteDestinationRealStoreAndProbeKeepTheGuard(t *testing.T) {
	realOpen, realProbe := openRemoteBackupStore, probeRemoteHostKey
	f := newRemoteFixture(t)
	openRemoteBackupStore, probeRemoteHostKey = realOpen, realProbe
	ctx := context.Background()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var accepted atomic.Int64
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			accepted.Add(1)
			conn.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port

	guard, err := f.panel.remoteDestinationGuard(ctx, int64(f.customerID))
	if err != nil || guard == nil {
		t.Fatalf("an account's destination has no guard: %v", err)
	}
	s3cfg := remoteDestinationConfig{Endpoint: "https://localhost:" + strconv.Itoa(port), Bucket: "site-backups", AccessKeyID: "AKIDTESTKEY1234"}
	store, err := openRemoteBackupStore(ctx, remoteDestinationKindS3, s3cfg, remoteDestinationSecret{SecretAccessKey: "very-secret-storage-key-123"}, "", guard)
	if err != nil {
		t.Fatalf("S3 open: %v", err)
	}
	_, err = store.Put(ctx, "k/test.bin", strings.NewReader("payload"))
	store.Close()
	refused := func(what string, err error) {
		t.Helper()
		if remotebackup.KindOf(err) != remotebackup.KindAddress {
			t.Fatalf("%s: not the address refusal: %v", what, err)
		}
		if f := classifyRemoteError(err); f.code != errCodeRemoteDestinationNotAllowed || f.retry {
			t.Fatalf("%s: classified %+v", what, f)
		}
	}
	refused("S3 put", err)
	sftpCfg := remoteDestinationConfig{Host: "localhost", Port: port, User: "u", Path: "/b"}
	_, err = openRemoteBackupStore(ctx, remoteDestinationKindSFTP, sftpCfg, remoteDestinationSecret{Password: "pw-123456"}, "", guard)
	refused("SFTP store", err)
	_, err = probeRemoteHostKey(ctx, "localhost", port, guard)
	refused("SFTP key probe", err)
	if n := accepted.Load(); n != 0 {
		t.Fatalf("%d connections reached the listener", n)
	}

	// The administrator's destination: the same probe reaches the listener,
	// so the refusal above was the guard's.
	if _, err := probeRemoteHostKey(ctx, "localhost", port, nil); err == nil || remotebackup.KindOf(err) == remotebackup.KindAddress {
		t.Fatalf("unguarded probe: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for accepted.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if accepted.Load() == 0 {
		t.Fatal("the unguarded probe did not reach the listener")
	}
}

// A restore from an account's destination that points inside is refused
// before anything is downloaded: the site is left as it was, the refusal is
// an unmet prerequisite for the destination's owner, and the destination's
// owner reads it on their destinations screen too.
func TestRemoteDestinationRefusedRestoreLeavesTheSite(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	db := f.panel.db.GetDB()
	cfg, _ := json.Marshal(remoteDestinationConfig{Endpoint: "https://10.1.2.3", Bucket: "b", AccessKeyID: "AKIDTESTKEY1234"})
	if _, err := db.Exec(`UPDATE remote_backup_destinations SET config_json = ?, last_test_at = datetime('now', '-1 day'), last_test_result = 'ok' WHERE id = ?`,
		string(cfg), f.ownDest); err != nil {
		t.Fatal(err)
	}
	site := f.site(t)
	key, err := remotebackup.ObjectKey("panel.example", site.Name, site.ID, remotebackup.GroupManual, f.agent.name)
	if err != nil {
		t.Fatal(err)
	}
	id, created, err := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "restore", DestinationID: f.ownDest, Site: site,
		BackupName: f.agent.name, BackupType: "full", ObjectKey: key, RequestedBy: int64(f.customerID)})
	if err != nil || !created {
		t.Fatalf("queue: %v", err)
	}
	f.panel.runRemoteBackupQueue(ctx)
	op, _ := f.panel.loadRemoteOperation(ctx, id)
	if op.State != remoteOpFailed || op.FailureClass != remoteFailurePrerequisite || op.FailureCode != errCodeRemoteDestinationNotAllowed || op.Attempts > 1 {
		t.Fatalf("restore: %+v", op)
	}
	if len(f.store.opened) != 0 || f.agent.imported != nil || len(f.agent.restores) != 0 || f.agent.aborts != 0 {
		t.Fatalf("the refused restore touched something: opened %v, imported %d bytes, restores %v, aborts %d",
			f.store.opened, len(f.agent.imported), f.agent.restores, f.agent.aborts)
	}
	view := f.panel.remoteOperationViewFor(ctx, op, false)
	if view.Kind != "restore" || view.Guidance.WhoActs != "destination_owner" || view.Guidance.Code != errCodeRemoteDestinationNotAllowed {
		t.Fatalf("restore guidance: %+v", view)
	}
	d, _ := f.panel.loadRemoteDestination(ctx, f.ownDest)
	if d.LastTestResult != errCodeRemoteDestinationNotAllowed || d.Config.Endpoint != "https://10.1.2.3" {
		t.Fatalf("the destination after a refused restore: %q %+v", d.LastTestResult, d.Config)
	}
}

// A scheduled run whose address passes the check on the text but is refused
// at the dial (the name pointed inside by then): the local copy made for that
// run is removed, the site's own local backups are untouched, the run is not
// retried, and the destination's last check shows the refusal in place of the
// earlier passed test; nothing else of the destination changes.
func TestRemoteDestinationDialRefusalRemovesTheScheduledLocalCopy(t *testing.T) {
	f := newRemoteFixture(t)
	ctx := context.Background()
	db := f.panel.db.GetDB()
	if _, err := db.Exec(`UPDATE remote_backup_destinations SET last_test_at = '2026-12-01 10:00:00', last_test_result = 'ok' WHERE id = ?`, f.ownDest); err != nil {
		t.Fatal(err)
	}
	before, _ := f.panel.loadRemoteDestination(ctx, f.ownDest)
	if _, err := db.Exec(`INSERT INTO remote_backup_policies (destination_id, domain_id, frequency, backup_type, keep_daily, keep_weekly, created_by)
		VALUES (?, ?, 'daily', 'full', 2, 0, ?)`, f.ownDest, f.domainID, f.customerID); err != nil {
		t.Fatal(err)
	}
	// The dial refuses: what the guard returns from the store's first request.
	f.store.failPut = []error{remotebackup.AddressRefused("put", "s3.example")}
	f.panel.queueDueRemotePolicies(ctx, time.Now())
	f.panel.runRemoteBackupQueue(ctx)

	var id string
	if err := db.QueryRow(`SELECT id FROM remote_backup_operations WHERE policy_id > 0 ORDER BY created_at DESC LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	op, _ := f.panel.loadRemoteOperation(ctx, id)
	if op.State != remoteOpFailed || op.FailureCode != errCodeRemoteDestinationNotAllowed || op.Attempts > 1 {
		t.Fatalf("scheduled run: %+v", op)
	}
	if len(f.store.opened) != 1 || !f.store.opened[0] {
		t.Fatalf("the account's destination was not opened guarded: %v", f.store.opened)
	}
	if len(f.agent.creates) != 1 || len(f.agent.deletes) != 1 || f.agent.deletes[0] != f.agent.name {
		t.Fatalf("the run's local copy: made %d, removed %v", len(f.agent.creates), f.agent.deletes)
	}
	after, _ := f.panel.loadRemoteDestination(ctx, f.ownDest)
	if after.LastTestResult != errCodeRemoteDestinationNotAllowed || after.LastTestAt == "" || after.LastTestAt == before.LastTestAt {
		t.Fatalf("the destination's last check: %q at %q (before %q)", after.LastTestResult, after.LastTestAt, before.LastTestAt)
	}
	after.LastTestAt, after.LastTestResult = before.LastTestAt, before.LastTestResult
	if fmt.Sprintf("%+v", after) != fmt.Sprintf("%+v", before) {
		t.Fatalf("more of the destination changed:\n%+v\n%+v", before, after)
	}
	// Its owner reads it on their destinations screen.
	w := httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodGet, "/api/v1/remote-backup/destinations", "", &Caller{ID: f.customerID, Role: roleCustomer}))
	if !strings.Contains(w.Body.String(), `"last_test_result":"`+errCodeRemoteDestinationNotAllowed+`"`) {
		t.Fatalf("the owner's destinations screen: %s", w.Body.String())
	}
}

// When this server's own addresses cannot be read, an account's destination
// is not dialled: an unmet prerequisite on the server's side, said once in the
// log per cause; the administrator's destinations do not depend on the list.
func TestRemoteDestinationOwnAddressesUnreadable(t *testing.T) {
	f := newRemoteFixture(t)
	probed := fakeRemoteProbe(t)
	ctx := context.Background()
	old := proxyTargetInterfaceAddrs
	proxyTargetInterfaceAddrs = func() ([]net.Addr, error) { return nil, errors.New("netlink: read failed (test)") }
	t.Cleanup(func() { proxyTargetInterfaceAddrs = old })
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	remoteOwnAddressesLogged.Delete("netlink: read failed (test)")

	customer := &Caller{ID: f.customerID, Role: roleCustomer}
	for range 2 {
		w := httptest.NewRecorder()
		f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", s3DestinationBody(t, "https://s3.example", false), customer))
		var result remoteTestResult
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if g := result.Guidance; result.OK || g == nil || g.Code != errCodeRemoteAddressUnchecked || g.Result != remoteFailurePrerequisite || g.WhoActs != "administrator" {
			t.Fatalf("customer's test: %s", w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", sftpDestinationBody(t, "backup.example"), customer))
	if !strings.Contains(w.Body.String(), errCodeRemoteAddressUnchecked) || len(*probed) != 0 {
		t.Fatalf("customer's SFTP test: %s, probed %v", w.Body.String(), *probed)
	}
	// A run: nothing sent, no local copy, not retried by itself.
	id, _, _ := f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.ownDest,
		Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.customerID)})
	f.panel.runRemoteBackupQueue(ctx)
	op, _ := f.panel.loadRemoteOperation(ctx, id)
	if op.State != remoteOpFailed || op.FailureClass != remoteFailurePrerequisite || op.FailureCode != errCodeRemoteAddressUnchecked ||
		remoteFailureWho(op.FailureCode, false) != "administrator" {
		t.Fatalf("run: %+v", op)
	}
	if len(f.store.opened) != 0 || f.store.puts != 0 || len(f.agent.creates) != 0 {
		t.Fatalf("an account's destination was used: opened %v, puts %d, local copies %d", f.store.opened, f.store.puts, len(f.agent.creates))
	}
	if n := strings.Count(logged.String(), "netlink: read failed (test)"); n != 1 {
		t.Fatalf("the cause was logged %d times: %s", n, logged.String())
	}
	if !strings.Contains(logged.String(), "network addresses could not be read") {
		t.Fatalf("log: %s", logged.String())
	}

	// The administrator's destination still works without the list.
	admin := &Caller{ID: f.adminID, Role: roleAdmin}
	w = httptest.NewRecorder()
	f.panel.handleRemoteBackupRoutes(w, remoteRouteRequest(http.MethodPost, "/api/v1/remote-backup/destinations/test", s3DestinationBody(t, "https://10.0.0.5", false), admin))
	if !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatalf("administrator's test: %s", w.Body.String())
	}
	id, _, _ = f.panel.queueRemoteOperation(ctx, remoteOperationRequest{Kind: "upload", DestinationID: f.serverDest,
		Site: f.site(t), BackupName: f.agent.name, RequestedBy: int64(f.adminID)})
	f.panel.runRemoteBackupQueue(ctx)
	if op, _ := f.panel.loadRemoteOperation(ctx, id); op.State != remoteOpSucceeded {
		t.Fatalf("administrator's run: %+v", op)
	}
}
