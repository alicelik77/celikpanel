package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
			g := result.Guidance
			if result.OK || g == nil || g.Code != errCodeRemoteDestinationNotAllowed || g.Result != remoteFailurePrerequisite ||
				g.WhoActs != "destination_owner" || !strings.Contains(g.NextAction, "public address") {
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
		view := f.panel.remoteOperationViewFor(ctx, op)
		if view.Guidance.WhoActs != "destination_owner" || !strings.Contains(view.Guidance.NextAction, "public address") ||
			!strings.Contains(view.Guidance.Reason, "nothing was sent") {
			t.Fatalf("%s guidance: %+v", endpoint, view.Guidance)
		}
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
	for _, want := range []string{"storage.lan.example", "on this server or its private network, or points there",
		"public address of another machine", "nothing was sent"} {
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
	} {
		refusal := checkProxyTarget(context.Background(), target, lookup, nil)
		if refusal == nil || refusal.Reason != proxyTargetReasonInternal {
			t.Errorf("%s: %+v", target, refusal)
		}
	}
	for _, target := range []string{"http://[2002:cb00:720a::1]", "http://[::ffff:0:203.0.114.10]"} {
		if refusal := checkProxyTarget(context.Background(), target, lookup, nil); refusal != nil {
			t.Errorf("%s refused: %s", target, refusal.Reason)
		}
	}
}
