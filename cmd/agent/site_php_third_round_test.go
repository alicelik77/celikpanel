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

// R3a third fix round (3 Dec 2026): what the two reviews of the second fix
// round found. Seams only: nothing starts a real PHP-FPM or unit.

// S3 with SF-2: Apply on a running service whose published socket fails the
// check restarts it (never a reload: only a new start publishes the socket
// after the step's check) and checks it again; the answer says it was
// restarted. Pressed again with the socket in place, it restarts and reloads
// nothing.
func TestApplyRestartsARunningServiceWhoseSocketFailsTheCheck(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	h.socketUnsafe = "/run/celikphp/12/php.sock is not published (no such file or directory)"
	systemctl := appUnitSystemctl
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		out, err := systemctl(args...)
		if args[0] == "restart" && err == nil {
			// A new start publishes the socket again after the step's check.
			h.socketUnsafe = ""
		}
		return out, err
	}
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeWritten || result.Reason != transport.SiteFileReasonPerSitePHPRestarted ||
		!strings.Contains(result.Detail, "is not published") {
		t.Fatalf("apply on a running service whose socket fails: %+v %v", result, err)
	}
	if !hasCall(h.calls, "restart celikphp-12.service") || hasCall(h.calls, "reload") {
		t.Fatalf("not restarted, or reloaded: %q", h.calls)
	}
	checks := 0
	for _, step := range h.order {
		if step == "socket check" {
			checks++
		}
	}
	if checks < 2 || h.order[len(h.order)-1] != "ping /run/celikphp/12/php.sock /celikpanel-fpm-ping" {
		t.Fatalf("the socket was not checked again after the restart: %q", h.order)
	}
	onlyThisSite(t, h.calls)

	// A second press: the socket passes, nothing is restarted or reloaded.
	result, err = perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeWritten || result.Reason != "" {
		t.Fatalf("the second press: %+v %v", result, err)
	}
	if hasCall(h.calls, "restart") || hasCall(h.calls, "reload") || hasCall(h.calls, "stop") {
		t.Fatalf("the second press restarted or reloaded: %q", h.calls)
	}
}

// S1: every restart CelikPanel itself makes of a site's own PHP service, and
// its restart of a version's shared PHP-FPM service (which restarts them
// through PartOf=), clears their failed state and start count just before;
// any other action, service or version clears nothing.
func TestTheProductsOwnRestartsClearTheStartCountFirst(t *testing.T) {
	clearedJustBefore := func(t *testing.T, calls []string, unit string) {
		t.Helper()
		restarts := 0
		for i, call := range calls {
			if call != "restart "+unit {
				continue
			}
			restarts++
			if i == 0 || calls[i-1] != "reset-failed "+unit {
				t.Fatalf("restart %d of %s without its start count cleared just before: %q", restarts, unit, calls)
			}
		}
		if restarts == 0 {
			t.Fatalf("%s was not restarted: %q", unit, calls)
		}
	}

	t.Run("Apply restarts a running service whose socket fails", func(t *testing.T) {
		h := perSitePHPEnabledHost(t, "active")
		h.socketUnsafe = "/run/celikphp/12/php.sock is not published"
		systemctl := appUnitSystemctl
		appUnitSystemctl = func(args ...string) ([]byte, error) {
			out, err := systemctl(args...)
			if args[0] == "restart" && err == nil {
				h.socketUnsafe = ""
			}
			return out, err
		}
		if result, err := perSitePHPApplyAgain(h); err != nil || result.Reason != transport.SiteFileReasonPerSitePHPRestarted {
			t.Fatalf("apply: %+v %v", result, err)
		}
		clearedJustBefore(t, h.calls, "celikphp-12.service")
		onlyThisSite(t, h.calls)
	})

	t.Run("a version switch restarts the running service", func(t *testing.T) {
		h := perSitePHPChangeHost(t, "active")
		request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
		request.NewPHPVersion = "8.3"
		if result, err := applyPerSitePHPPool(request); err != nil || !perSitePHPApplied(result.Outcome) {
			t.Fatalf("switch: %+v %v", result, err)
		}
		clearedJustBefore(t, h.calls, "celikphp-12.service")
		onlyThisSite(t, h.calls)
	})

	oldUnits, oldSystemctl, oldVersion := perSitePHPVersionUnits, appUnitSystemctl, perSitePHPUnversionedVersion
	t.Cleanup(func() {
		perSitePHPVersionUnits, appUnitSystemctl, perSitePHPUnversionedVersion = oldUnits, oldSystemctl, oldVersion
	})
	perSitePHPVersionUnits = func(version string) []string {
		return map[string][]string{"8.4": {"celikphp-11", "celikphp-12"}, "8.2": {"celikphp-30"}}[version]
	}
	var calls []string
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "show" {
			return []byte("active\n"), nil
		}
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "reload" {
			return []byte("Job failed"), errors.New("exit status 1")
		}
		return nil, nil
	}

	t.Run("a refused reload after a server change restarts once", func(t *testing.T) {
		calls = nil
		perSitePHPVersionUnits = func(string) []string { return []string{"celikphp-12"} }
		reloadPerSitePHPServicesOfVersion("8.4")
		if want := []string{"reload celikphp-12.service", "reset-failed celikphp-12.service", "restart celikphp-12.service"}; !reflect.DeepEqual(calls, want) {
			t.Fatalf("systemctl %q, want %q", calls, want)
		}
		perSitePHPVersionUnits = func(version string) []string {
			return map[string][]string{"8.4": {"celikphp-11", "celikphp-12"}, "8.2": {"celikphp-30"}}[version]
		}
	})

	t.Run("a restart of a version's shared service", func(t *testing.T) {
		perSitePHPUnversionedVersion = func() string { return "8.2" }
		for _, c := range []struct {
			name, action string
			want         []string
		}{
			{"php8.4-fpm", "restart", []string{"reset-failed celikphp-11.service", "reset-failed celikphp-12.service"}},
			{"php-fpm", "restart", []string{"reset-failed celikphp-30.service"}},
			{"php8.4-fpm", "start", nil},
			{"php8.4-fpm", "stop", nil},
			{"php8.4-fpm", "reload", nil},
			{"php8.3-fpm", "restart", nil},
			{"nginx", "restart", nil},
			{"php8.4-fpm.service", "restart", nil}, // the action's name is the unit's, without .service
		} {
			calls = nil
			beforeSharedPHPRestart(c.name, c.action)
			if !reflect.DeepEqual(calls, c.want) {
				t.Fatalf("%s %s: systemctl %q, want %q", c.action, c.name, calls, c.want)
			}
		}
		perSitePHPUnversionedVersion = func() string { return "" }
		calls = nil
		if beforeSharedPHPRestart("php-fpm", "restart"); calls != nil {
			t.Fatalf("an unknown unversioned version: systemctl %q", calls)
		}
	})
}

// S4: the owner's drop-in folder beside the unit is the owner's file like an
// edited unit. Apply on a stopped service the proof refuses with it starts the
// service and does not stop it again; the answer names the folder and says the
// limits are not confirmed, and the state read lists it as the owner's.
// Without the folder the same refusal stops what Apply started.
func TestApplyKeepsAServiceWithTheOwnersDropInRunningAndNamesIt(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	dropIn := h.unitFile() + ".d"
	if err := os.Mkdir(dropIn, 0o755); err != nil {
		t.Fatal(err)
	}
	h.proofFails = true
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeUnchanged || result.Reason != transport.SiteFileReasonPerSitePHPDropIn ||
		!strings.Contains(result.Detail, dropIn) || !strings.Contains(result.Detail, "a property differs") {
		t.Fatalf("apply with the owner's drop-in: %+v %v", result, err)
	}
	if !hasCall(h.calls, "start celikphp-12.service") || hasCall(h.calls, "stop") || hasCall(h.calls, "disable") {
		t.Fatalf("not started, or stopped again: %q", h.calls)
	}
	if _, err := os.Stat(dropIn); err != nil {
		t.Fatalf("the drop-in folder was touched: %v", err)
	}
	onlyThisSite(t, h.calls)

	systemctl := appUnitSystemctl
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "show" && len(args) > 2 && strings.HasPrefix(args[len(args)-1], "--property=Id,") {
			return []byte("Id=celikphp-12.service\nActiveState=active\nUnitFileState=enabled\nUser=shop_example_com\n"), nil
		}
		return systemctl(args...)
	}
	states, err := readPerSitePHPServiceStates()
	if err != nil || len(states) != 1 || !reflect.DeepEqual(states[0].OwnerFiles, []string{dropIn}) {
		t.Fatalf("the state read of a service with the owner's drop-in: %+v %v", states, err)
	}
	appUnitSystemctl = systemctl

	// No drop-in folder: the same refusal stops what Apply started.
	if err := os.Remove(dropIn); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	result, err = perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != PerSitePHPProofFailed {
		t.Fatalf("apply refused by the proof: %+v %v", result, err)
	}
	if !hasCall(h.calls, "stop celikphp-12.service") && !hasCall(h.calls, "disable --now celikphp-12.service") {
		t.Fatalf("what Apply started was not stopped: %q", h.calls)
	}
}

// M2: Apply makes the unit's links exactly its [Install] lines (reenable),
// then starts it; it never uses enable --now, which leaves a link a switch cut
// short left in the earlier version's .wants folder.
func TestApplyReenablesThenStarts(t *testing.T) {
	for _, active := range []string{"inactive", "active"} {
		h := perSitePHPEnabledHost(t, active)
		if result, err := perSitePHPApplyAgain(h); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
			t.Fatalf("%s: apply: %+v %v", active, result, err)
		}
		reenable, start := -1, -1
		for i, call := range h.calls {
			switch call {
			case "reenable celikphp-12.service":
				reenable = i
			case "start celikphp-12.service":
				start = i
			}
		}
		if reenable < 0 || start < reenable || hasCall(h.calls, "enable --now") {
			t.Fatalf("%s: systemctl %q", active, h.calls)
		}
		onlyThisSite(t, h.calls)
	}
}

// MINOR-2: a site's creation whose site number's unit file is already on the
// server, written by CelikPanel for another account and home (a panel
// database restored beside units left on the server), is refused with
// per_site_php_identity before anything is written or started.
func TestACreationRefusesAUnitFileOfAnotherAccount(t *testing.T) {
	h := fakePerSitePHPHost(t)
	other := perSitePHPFixtureRequest()
	other.Username, other.Home = "other_example_com", "/var/www/celikpanel/subscriptions/4/sites/8"
	if err := writePerSitePHPService(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	unit, _ := os.ReadFile(h.unitFile())
	config, _ := os.ReadFile(h.configFile())
	h.calls, h.order = nil, nil
	err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
	var e *perSitePHPError
	if !errors.As(err, &e) || e.Code != "per_site_php_identity" || !e.Undone ||
		!strings.Contains(e.Detail, "other_example_com") {
		t.Fatalf("error = %v", err)
	}
	if len(h.calls) != 0 || len(h.order) != 0 {
		t.Fatalf("something ran: %q %q", h.calls, h.order)
	}
	if after, _ := os.ReadFile(h.unitFile()); string(after) != string(unit) {
		t.Fatal("the other account's unit was changed")
	}
	if after, _ := os.ReadFile(h.configFile()); string(after) != string(config) {
		t.Fatal("the other account's configuration was changed")
	}
	// The same account's unit is no refusal (a repeated write).
	if err := writePerSitePHPService(context.Background(), other); err != nil {
		t.Fatalf("the same account's unit: %v", err)
	}
}

// S3: the state read checks the running service's socket and changes
// nothing: no systemctl call but its one show, whatever the check says.
func TestTheStateReadOfAnUnreachableSocketStartsNothing(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	h.socketUnsafe = "/run/celikphp/12/php.sock is not published"
	var calls []string
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		return []byte("Id=celikphp-12.service\nActiveState=active\nUnitFileState=enabled\nUser=shop_example_com\n"), nil
	}
	states, err := readPerSitePHPServiceStates()
	if err != nil || len(states) != 1 || states[0].SocketUnsafe == "" {
		t.Fatalf("states %+v %v", states, err)
	}
	if len(calls) != 1 || !strings.HasPrefix(calls[0], "show ") {
		t.Fatalf("the read called systemctl %q", calls)
	}
}
