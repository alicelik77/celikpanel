package main

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 4: every change of a site whose PHP runs in a service of its own
// reloads or restarts that site's service alone, gracefully; the shared
// PHP-FPM service and other sites are never named. Seams only: nothing starts
// a real PHP-FPM or unit (the harness is fakePerSitePHPHost).

// perSitePHPChangeHost is the harness with the fixture site's service written
// and its account's home known.
func perSitePHPChangeHost(t *testing.T, active string) *perSitePHPHost {
	t.Helper()
	h := fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	h.calls, h.order, h.active = nil, nil, active
	return h
}

// perSitePHPEnabledHost is that harness with the unit enabled, as the writer
// left it (R3a fix round, L-S1: an undo disables only what its own call
// enabled, so the harness says what systemd would).
func perSitePHPEnabledHost(t *testing.T, active string) *perSitePHPHost {
	t.Helper()
	h := perSitePHPChangeHost(t, active)
	h.unitFileState = "enabled"
	return h
}

func perSitePHPChangeRequest(operation string) transport.SitePoolRequest {
	fixture := perSitePHPFixtureRequest()
	return transport.SitePoolRequest{
		SiteID: fixture.SiteID, Username: fixture.Username, PHPVersion: fixture.Version,
		Operation: operation, PHPForm: transport.SitePHPFormPerSite, Slice: fixture.Slice,
		// R3a fix round (A-S2), D-053: the fixture's home is the one named
		// after shop.example.com.
		SubscriptionID: 3, DomainID: 7, Domain: "shop.example.com",
	}
}

// onlyThisSite fails when a systemctl call names anything but the fixture
// site's own unit (or is not a daemon-reload).
func onlyThisSite(t *testing.T, calls []string) {
	t.Helper()
	for _, call := range calls {
		if call != "daemon-reload" && !strings.HasSuffix(call, " celikphp-12.service") {
			t.Errorf("a change of site 12 called systemctl %s", call)
		}
		if strings.Contains(call, "-fpm") {
			t.Errorf("a change of site 12 named the shared PHP-FPM service: %s", call)
		}
	}
}

func TestEveryChangeOfASiteWithItsOwnPHPReloadsOnlyThatService(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")

	// The pool page's save: its values in the site's own configuration,
	// checked by the version's program, one reload of that service.
	save := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	save.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 7}
	result, err := applyPerSitePHPPool(save)
	if err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("save: %+v %v", result, err)
	}
	config, _ := os.ReadFile(h.configFile())
	if !strings.Contains(string(config), "\npm.max_children = 7\n") {
		t.Fatalf("the save is not in the configuration:\n%s", config)
	}
	if want := []string{"reload celikphp-12.service"}; !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("save: systemctl %q, want %q", h.calls, want)
	}
	if want := []string{"check php-fpm8.4", "systemctl reload celikphp-12.service"}; !reflect.DeepEqual(h.order, want) {
		t.Fatalf("save: order %q, want %q", h.order, want)
	}

	// The plan's re-render with the subscription's disk full: the uploads
	// line, the save's values kept, one reload.
	h.calls, h.order = nil, nil
	full := perSitePHPChangeRequest(transport.SitePoolOperationApply)
	full.Uploads = transport.SitePoolUploadsFor(true)
	if result, err := applyPerSitePHPPool(full); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("disk full: %+v %v", result, err)
	}
	config, _ = os.ReadFile(h.configFile())
	if !strings.Contains(string(config), "\nphp_admin_flag[file_uploads] = off\n") || !strings.Contains(string(config), "\npm.max_children = 7\n") {
		t.Fatalf("disk full:\n%s", config)
	}
	if want := []string{"reload celikphp-12.service"}; !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("disk full: systemctl %q, want %q", h.calls, want)
	}

	// A stopped service (the emergency, its owner) is written and left
	// stopped: it reads the file when it next starts.
	h.calls, h.active = nil, "inactive"
	back := perSitePHPChangeRequest(transport.SitePoolOperationApply)
	back.Uploads = transport.SitePoolUploadsFor(false)
	if result, err := applyPerSitePHPPool(back); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("stopped: %+v %v", result, err)
	}
	if len(h.calls) != 0 {
		t.Fatalf("a stopped service was started or reloaded: %q", h.calls)
	}

	// A configuration its own program refuses is put back; nothing reloads.
	h.calls, h.active, h.testFails = nil, "active", true
	before, _ := os.ReadFile(h.configFile())
	bad := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	bad.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 9}
	if result, _ := applyPerSitePHPPool(bad); perSitePHPApplied(result.Outcome) {
		t.Fatalf("a refused configuration was applied: %+v", result)
	}
	after, _ := os.ReadFile(h.configFile())
	if string(after) != string(before) || len(h.calls) != 0 {
		t.Fatalf("a refused configuration changed the file or reloaded: %q", h.calls)
	}
	onlyThisSite(t, h.calls)
}

func perSitePHPApplied(outcome string) bool {
	return outcome == transport.SiteFileOutcomeWritten || outcome == transport.SiteFileOutcomeUnchanged
}

func TestAVersionSwitchOfASitesOwnPHPServiceIsPutBackOnFailure(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")
	switchTo := func(to string) (transport.SiteFileResult, error) {
		request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
		request.NewPHPVersion = to
		return applyPerSitePHPPool(request)
	}
	unitNames := func(program string) bool {
		unit, _ := os.ReadFile(h.unitFile())
		return strings.Contains(string(unit), "\nExecStart=/usr/sbin/"+program+" -F -O -y ")
	}

	// The new version's program refuses the configuration: nothing else
	// is changed and nothing is restarted.
	h.testFails = true
	if result, _ := switchTo("8.3"); perSitePHPApplied(result.Outcome) {
		t.Fatalf("a refused switch was applied: %+v", result)
	}
	if len(h.calls) != 0 || !unitNames("php-fpm8.4") {
		t.Fatalf("a refused switch touched the service: %q", h.calls)
	}

	// The restart on the new program fails once: the previous version's
	// files are put back and the service started again on them.
	h.testFails, h.calls, h.order = false, nil, nil
	inner := appUnitSystemctl
	failed := false
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "restart" && !failed {
			failed = true
			inner(args...)
			return []byte("Job failed"), errors.New("exit status 1")
		}
		return inner(args...)
	}
	result, err := switchTo("8.3")
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Restore != transport.SiteFileRestoreConfirmed {
		t.Fatalf("failed switch: %+v %v", result, err)
	}
	if !unitNames("php-fpm8.4") {
		t.Fatal("the failed switch did not put the previous version's unit back")
	}
	// R3a third fix round (S1): each restart has the start count cleared first.
	want := []string{"daemon-reload", "reset-failed celikphp-12.service", "restart celikphp-12.service",
		"daemon-reload", "reset-failed celikphp-12.service", "restart celikphp-12.service"}
	if !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("failed switch: systemctl %q, want %q", h.calls, want)
	}
	onlyThisSite(t, h.calls)

	// A switch that works: checked by the new program first, then one
	// restart of this service, proven and pinged.
	h.calls, h.order = nil, nil
	if result, err := switchTo("8.3"); err != nil || !perSitePHPApplied(result.Outcome) {
		t.Fatalf("switch: %+v %v", result, err)
	}
	if !unitNames("php-fpm8.3") {
		t.Fatal("the unit does not name the new version's program")
	}
	wantOrder := []string{"check php-fpm8.3", "systemctl daemon-reload", "systemctl reset-failed celikphp-12.service", "systemctl restart celikphp-12.service", "prove", "socket check", "ping /run/celikphp/12/php.sock /celikpanel-fpm-ping"}
	if !reflect.DeepEqual(h.order, wantOrder) {
		t.Fatalf("switch: order %q, want %q", h.order, wantOrder)
	}
	onlyThisSite(t, h.calls)
}

// The version a site has, applied again to a service that runs, never stops
// it: a failed proof or ping is reported and the service keeps running.
func TestApplyingTheVersionAgainNeverStopsARunningService(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	h.pingFails = true
	choose := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	choose.NewPHPVersion = choose.PHPVersion
	result, err := applyPerSitePHPPool(choose)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != PerSitePHPPingFailed {
		t.Fatalf("applied again with a failed ping: %+v %v", result, err)
	}
	for _, call := range h.calls {
		if strings.HasPrefix(call, "disable") || strings.HasPrefix(call, "stop") {
			t.Fatalf("a running service was stopped: %q", h.calls)
		}
	}
	if _, err := os.Stat(h.unitFile()); err != nil {
		t.Fatalf("the unit file was removed: %v", err)
	}
	onlyThisSite(t, h.calls)
}

func TestAGoneServiceIsRefusedForEveryChangeButTheVersionChoice(t *testing.T) {
	h := perSitePHPChangeHost(t, "inactive")
	if err := os.Remove(h.unitFile()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(h.configFile()); err != nil {
		t.Fatal(err)
	}
	save := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	save.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 7}
	result, err := applyPerSitePHPPool(save)
	if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPGone {
		t.Fatalf("save of a gone service: %+v %v", result, err)
	}
	if _, err := os.Stat(h.configFile()); !os.IsNotExist(err) || len(h.calls) != 0 {
		t.Fatalf("a refused save wrote something: %v %q", err, h.calls)
	}

	// The version chosen again sets it up again (the writer: started, proven).
	choose := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	choose.NewPHPVersion = choose.PHPVersion
	if result, err := applyPerSitePHPPool(choose); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("choose again: %+v %v", result, err)
	}
	if want := []string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "start celikphp-12.service"}; !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("choose again: systemctl %q, want %q", h.calls, want)
	}

	// On a host that cannot hold such a service at all the choice is
	// refused "gone" and nothing is written: the Panel gives the site the
	// shared form's pool.
	if err := os.Remove(h.unitFile()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(h.configFile()); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	siteSliceHostSupport = func() string { return "no unified cgroup hierarchy" }
	result, err = applyPerSitePHPPool(choose)
	if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPGone {
		t.Fatalf("choose again on a host that cannot hold it: %+v %v", result, err)
	}
	if _, err := os.Stat(h.unitFile()); !os.IsNotExist(err) || len(h.calls) != 0 {
		t.Fatalf("a refused choice wrote something: %v %q", err, h.calls)
	}
}
