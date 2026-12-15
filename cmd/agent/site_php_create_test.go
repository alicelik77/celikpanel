package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 3: a new PHP site is created with a PHP service of its own, written
// and proven before its vhost names the socket; a host that cannot hold one
// keeps the shared form; any other refusal or failure leaves no half-made
// site; a deletion removes the service before the site's account. The
// lifecycle's steps are the fake's (site_lifecycle_atomicity_test.go); the
// writer and the removal are seams here (their own tests are
// site_php_service_test.go).

type perSitePHPLifecycle struct {
	fake      *fakeSiteLifecycle
	agent     *Agent
	host      string // the host check's code
	writeErr  error
	removeErr error
	written   []perSitePHPRequest
	// removed: the account and home each removal was given (alpha.157
	// thirteenth fix round); remove, when set, is the removal itself.
	removed []string
	remove  func(siteID int, username, home string) ([]string, error)
}

func newPerSitePHPLifecycle(t *testing.T) *perSitePHPLifecycle {
	t.Helper()
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	l := &perSitePHPLifecycle{fake: &fakeSiteLifecycle{home: home, failures: map[string]error{}, expectedSocket: services.PHPFPMSocketPath("8.3", "site13")}}
	l.agent = lifecycleTestAgent(t, l.fake)
	l.agent.siteOps.perSitePHPHost = func(string) (string, string) {
		l.fake.calls = append(l.fake.calls, "php-service-host")
		return l.host, "the reason"
	}
	l.agent.siteOps.writePerSitePHP = func(request perSitePHPRequest) error {
		l.fake.calls = append(l.fake.calls, "write-php-service")
		l.written = append(l.written, request)
		return l.writeErr
	}
	l.agent.siteOps.removePerSitePHP = func(siteID int, username, home string) ([]string, error) {
		l.fake.calls = append(l.fake.calls, "remove-php-service")
		l.removed = append(l.removed, username+" "+home)
		if l.remove != nil {
			return l.remove(siteID, username, home)
		}
		return nil, l.removeErr
	}
	return l
}

func (l *perSitePHPLifecycle) create(t *testing.T) *transport.CreateSiteResponse {
	t.Helper()
	req := validLifecycleCreateRequest(t)
	req.Slice = &transport.SiteSlice{SiteID: req.SiteID, Domain: req.Domain, MemoryMB: 512, Tasks: 128, CPUPercent: 100}
	reply := &transport.CreateSiteResponse{}
	if err := l.agent.CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	return reply
}

func callIndex(calls []string, name string) int {
	for i, call := range calls {
		if call == name {
			return i
		}
	}
	return -1
}

func TestANewPHPSiteGetsItsOwnPHPServiceBeforeItsVhostNamesIt(t *testing.T) {
	l := newPerSitePHPLifecycle(t)
	reply := l.create(t)
	if !reply.Success || reply.PHPSocket != "/run/celikphp/13/php.sock" {
		t.Fatalf("reply %+v", reply)
	}
	if !strings.Contains(reply.NginxConfig, "unix:/run/celikphp/13/php.sock") || strings.Contains(reply.NginxConfig, "/run/php/") {
		t.Fatalf("the vhost does not name the site's own socket:\n%s", reply.NginxConfig)
	}
	calls := l.fake.calls
	if callIndex(calls, "create-pool") >= 0 {
		t.Fatalf("a shared pool was written: %v", calls)
	}
	host, layout, write, vhost := callIndex(calls, "php-service-host"), callIndex(calls, "apply-layout"), callIndex(calls, "write-php-service"), callIndex(calls, "apply-vhost")
	if host < 0 || host > callIndex(calls, "mkdir-all") || layout < 0 || write < layout || vhost < write {
		t.Fatalf("order: %v", calls)
	}
	if len(l.written) != 1 || l.written[0].SiteID != 13 || l.written[0].Version != "8.3" || l.written[0].Username != "example_test" ||
		l.written[0].Home != l.fake.home || l.written[0].Slice == nil || l.written[0].Slice.SiteID != 13 {
		t.Fatalf("written %+v", l.written)
	}
}

// A host that cannot hold a site's limits at all keeps the shared form, as
// every site of it has had; a static site is never asked.
func TestAHostThatCannotHoldASitesLimitsKeepsTheSharedForm(t *testing.T) {
	l := newPerSitePHPLifecycle(t)
	l.host = PerSitePHPHostCannot
	reply := l.create(t)
	if !reply.Success || reply.PHPSocket != services.PHPFPMSocketPath("8.3", "site13") || callIndex(l.fake.calls, "create-pool") < 0 || len(l.written) != 0 {
		t.Fatalf("reply %+v calls %v", reply, l.fake.calls)
	}

	static := newPerSitePHPLifecycle(t)
	req := validLifecycleCreateRequest(t)
	req.ProjectType, req.PHPVersion = "static", ""
	reply = &transport.CreateSiteResponse{}
	if err := static.agent.CreateSite(req, reply); err != nil || !reply.Success || reply.PHPSocket != "" {
		t.Fatalf("static: %v %+v", err, reply)
	}
	if callIndex(static.fake.calls, "php-service-host") >= 0 || len(static.written) != 0 {
		t.Fatalf("a static site was given a PHP service: %v", static.fake.calls)
	}
}

// Any other refusal of the host (the systemd version unread just now, the
// version's FPM program absent) refuses the site before anything is made: it
// is never quietly given the shared form.
func TestARefusedHostRefusesTheNewPHPSiteBeforeAnythingIsMade(t *testing.T) {
	for _, code := range []string{PerSitePHPHostUnknown, PerSitePHPProgramAbsent} {
		l := newPerSitePHPLifecycle(t)
		l.host = code
		reply := l.create(t)
		if reply.Success || reply.ErrorCode != transport.SitePHPServiceFailed || !strings.HasPrefix(reply.ErrorDetail, code+": ") {
			t.Fatalf("%s: reply %+v", code, reply)
		}
		// Only readings: whether the site's folder and account are already
		// there (review B-S5: first), then the host's form.
		if strings.Join(l.fake.calls, ",") != "path-exists,lookup-user,php-service-host" {
			t.Fatalf("%s: something was done: %v", code, l.fake.calls)
		}
	}
}

// A failed writer: what it took back itself is not removed again; what it
// could not take back is removed before the account and the home.
func TestAFailedPHPServiceLeavesNoHalfMadeSite(t *testing.T) {
	for _, undone := range []bool{true, false} {
		l := newPerSitePHPLifecycle(t)
		l.writeErr = &perSitePHPError{Code: PerSitePHPPingFailed, Detail: "the socket does not accept a connection", Undone: undone}
		reply := l.create(t)
		if reply.Success || reply.ErrorCode != transport.SitePHPServiceFailed || reply.ErrorDetail != PerSitePHPPingFailed+": the socket does not accept a connection" {
			t.Fatalf("undone %v: reply %+v", undone, reply)
		}
		calls := l.fake.calls
		if callIndex(calls, "apply-vhost") >= 0 {
			t.Fatalf("the vhost was written after a failed PHP service: %v", calls)
		}
		remove, kill, home := callIndex(calls, "remove-php-service"), callIndex(calls, "kill-user"), callIndex(calls, "remove-all")
		if kill < 0 || home < 0 || (undone && remove >= 0) || (!undone && (remove < 0 || remove > kill)) {
			t.Fatalf("undone %v: rollback %v", undone, calls)
		}
	}
	// A removal that fails keeps the account and the home (never removed
	// under a running service): the rollback is reported incomplete.
	l := newPerSitePHPLifecycle(t)
	l.writeErr = &perSitePHPError{Code: PerSitePHPNotStarted, Detail: "x", Undone: false}
	l.removeErr = errors.New("celikphp-13.service is still active")
	reply := l.create(t)
	if !strings.Contains(reply.ErrorMessage, "automatic rollback is incomplete") || callIndex(l.fake.calls, "delete-user") >= 0 || callIndex(l.fake.calls, "remove-all") >= 0 {
		t.Fatalf("reply %+v calls %v", reply, l.fake.calls)
	}
}

// The vhost refused after the service answered: the service is removed with
// the rest, before the account.
func TestARefusedVhostRemovesTheNewSitesPHPService(t *testing.T) {
	l := newPerSitePHPLifecycle(t)
	l.fake.failures["apply-vhost"] = errors.New("nginx refused")
	reply := l.create(t)
	if reply.Success {
		t.Fatal("success")
	}
	calls := l.fake.calls
	remove, kill := callIndex(calls, "remove-php-service"), callIndex(calls, "kill-user")
	if remove < 0 || kill < 0 || remove > kill || callIndex(calls, "delete-pool") >= 0 {
		t.Fatalf("rollback %v", calls)
	}
}

// A deletion removes the site's own PHP service after the vhost and before
// the site's account; while it cannot, the deletion stops there, incomplete,
// and keeps the account and the files.
func TestADeletionRemovesTheSitesOwnPHPServiceBeforeItsAccount(t *testing.T) {
	l := newPerSitePHPLifecycle(t)
	l.fake.userExists = true
	resp := &DeleteSiteResponse{}
	req := validLifecycleDeleteRequest(t)
	if err := l.agent.DeleteSite(&req, resp); err != nil || !resp.Success {
		t.Fatalf("%v %+v", err, resp)
	}
	calls := l.fake.calls
	vhost, remove, user := callIndex(calls, "remove-vhost"), callIndex(calls, "remove-php-service"), callIndex(calls, "delete-user")
	if vhost < 0 || remove < vhost || user < remove {
		t.Fatalf("order %v", calls)
	}

	l = newPerSitePHPLifecycle(t)
	l.fake.userExists = true
	l.removeErr = errors.New("celikphp-13.service is still active; its files are kept until it stops")
	resp = &DeleteSiteResponse{}
	if err := l.agent.DeleteSite(&req, resp); err != nil || resp.Success || !strings.Contains(resp.Error, "PHP service") {
		t.Fatalf("%v %+v", err, resp)
	}
	for _, kept := range []string{"kill-user", "delete-user", "remove-all", "delete-pool"} {
		if callIndex(l.fake.calls, kept) >= 0 {
			t.Fatalf("%s ran under a service that was not removed: %v", kept, l.fake.calls)
		}
	}
}
