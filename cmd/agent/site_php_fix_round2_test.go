package main

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), second part: the writer and the operations of
// a site's own PHP service.

// A-S2: a change of a site with its own PHP service proves, from the site's
// subscription and domain, that the account it names is this site's: two
// domain names that derive the same account name never reach each other's
// service, and a request without the identity is refused, never taken by the
// name alone.
func TestAChangeOfASitesOwnPHPServiceProvesTheAccountFromTheSitesIdentity(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")
	home := perSitePHPFixtureRequest().Home // sites/shop.example.com
	serviceAppLookupAccountByName = func(name, want string) (serviceAppAccount, error) {
		if want != home {
			return serviceAppAccount{}, errors.New("the account " + name + " does not belong to this site")
		}
		return serviceAppAccount{Name: name, Group: name, UID: 1005, GID: 1005, Home: home}, nil
	}
	before, _ := os.ReadFile(h.configFile())

	// Site 13 (shop-example.com, domain 8) whose name derives the same account
	// as site 12: refused, nothing written, nothing called.
	other := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	other.SiteID, other.DomainID, other.Domain, other.NewPHPVersion = 13, 8, "shop-example.com", "8.4"
	missing := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	missing.SubscriptionID, missing.DomainID, missing.Domain = 0, 0, ""
	missing.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	for name, request := range map[string]transport.SitePoolRequest{"another site's account": other, "no identity sent": missing} {
		h.calls, h.order = nil, nil
		result, err := applyPerSitePHPPool(request)
		if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPIdentity || result.Detail == "" {
			t.Fatalf("%s: %+v %v, want the identity refusal", name, result, err)
		}
		if len(h.calls) != 0 || len(h.order) != 0 {
			t.Fatalf("%s: something ran: %q %q", name, h.calls, h.order)
		}
		if _, err := os.Stat(h.units + "/celikphp-13.service"); !os.IsNotExist(err) {
			t.Fatalf("%s: a unit was written for site 13", name)
		}
	}
	if after, _ := os.ReadFile(h.configFile()); string(after) != string(before) {
		t.Fatal("site 12's configuration was changed by a refused request")
	}

	// The site's own identity: taken.
	h.calls, h.order = nil, nil
	own := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	own.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	if result, err := applyPerSitePHPPool(own); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("the site's own change: %+v %v", result, err)
	}
}

func perSitePHPApplyAgain(h *perSitePHPHost) (transport.SiteFileResult, error) {
	h.calls, h.order = nil, nil
	choose := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	choose.NewPHPVersion = choose.PHPVersion
	return applyPerSitePHPPool(choose)
}

func hasCall(calls []string, prefix string) bool {
	for _, call := range calls {
		if strings.HasPrefix(call, prefix) {
			return true
		}
	}
	return false
}

// L-S1: a failed Apply takes back only what it did. A service that was
// enabled (stopped by its owner, or failed) is started by Apply; when that
// Apply fails the service is stopped again but stays enabled, a file it
// replaced gets its previous bytes back, and the answer names the state left.
func TestAFailedApplyTakesBackOnlyWhatItDid(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	h.pingFails = true
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != PerSitePHPPingFailed {
		t.Fatalf("apply with a failed ping: %+v %v", result, err)
	}
	if !hasCall(h.calls, "stop celikphp-12.service") || hasCall(h.calls, "disable") {
		t.Fatalf("the undo did not stop only what it started: %q", h.calls)
	}
	if !strings.Contains(result.Detail, "is left inactive and enabled") {
		t.Fatalf("the answer does not name the state left: %q", result.Detail)
	}
	if _, err := os.Stat(h.unitFile()); err != nil {
		t.Fatalf("the unit the call did not create was removed: %v", err)
	}

	// A configuration this call replaced (other limits) gets its previous
	// bytes back; a running service is not stopped, only reloaded back.
	before, _ := os.ReadFile(h.configFile())
	h.active = "active"
	h.calls, h.order = nil, nil
	choose := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	choose.NewPHPVersion = choose.PHPVersion
	choose.PHPLimits = transport.SitePHPLimits{Known: true, Processes: 2}
	result, err = applyPerSitePHPPool(choose)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed {
		t.Fatalf("apply with other limits and a failed ping: %+v %v", result, err)
	}
	if after, _ := os.ReadFile(h.configFile()); string(after) != string(before) {
		t.Fatalf("the replaced configuration was not put back:\n%s", after)
	}
	if hasCall(h.calls, "stop") || hasCall(h.calls, "disable") {
		t.Fatalf("a running service was stopped by the undo: %q", h.calls)
	}
	onlyThisSite(t, h.calls)
}

// L-M7: Apply of a service stopped by its start limit clears its failed
// state first, then starts it.
func TestApplyClearsTheFailedStateBeforeItStartsTheService(t *testing.T) {
	h := perSitePHPEnabledHost(t, "failed")
	if result, err := perSitePHPApplyAgain(h); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("apply: %+v %v", result, err)
	}
	want := []string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "start celikphp-12.service"}
	if !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("systemctl %q, want %q", h.calls, want)
	}
}

// L-M5: a running service is reloaded only when Apply changed its
// configuration; Apply that changes nothing reloads nothing.
func TestApplyReloadsARunningServiceOnlyWhenItsConfigurationChanged(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	if result, err := perSitePHPApplyAgain(h); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("apply unchanged: %+v %v", result, err)
	}
	if hasCall(h.calls, "reload celikphp") || hasCall(h.calls, "restart") {
		t.Fatalf("an unchanged Apply reloaded the service: %q", h.calls)
	}
	h.calls, h.order = nil, nil
	choose := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	choose.NewPHPVersion = choose.PHPVersion
	choose.PHPLimits = transport.SitePHPLimits{Known: true, Processes: 2}
	if result, err := applyPerSitePHPPool(choose); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("apply changed: %+v %v", result, err)
	}
	reloads := 0
	for _, call := range h.calls {
		if call == "reload celikphp-12.service" {
			reloads++
		}
	}
	if reloads != 1 || hasCall(h.calls, "restart") || hasCall(h.calls, "stop") {
		t.Fatalf("a changed Apply: systemctl %q, want one reload", h.calls)
	}
}

// L-S2: Apply keeps a file the owner changed and runs the service from it;
// the answer says so. When the proof cannot confirm the site's limits on a
// service run from an owner's file, it is not stopped: the answer says that.
func TestApplyKeepsTheOwnersFileAndSaysSo(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	config, _ := os.ReadFile(h.configFile())
	owners := string(config) + "; the owner's line\n"
	if err := os.WriteFile(h.configFile(), []byte(owners), 0o640); err != nil {
		t.Fatal(err)
	}
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeUnchanged || result.Reason != transport.SiteFileReasonPerSitePHPKept ||
		!strings.Contains(result.Detail, h.configFile()) {
		t.Fatalf("apply with the owner's configuration: %+v %v", result, err)
	}
	if after, _ := os.ReadFile(h.configFile()); string(after) != owners {
		t.Fatal("the owner's configuration was overwritten")
	}
	if !hasCall(h.calls, "start celikphp-12.service") {
		t.Fatalf("the service was not started from the owner's file: %q", h.calls)
	}

	// The owner's unit, and the proof cannot confirm the limits: the service
	// keeps running, the answer says the limits are not confirmed.
	unit, _ := os.ReadFile(h.unitFile())
	if err := os.WriteFile(h.unitFile(), append(unit, []byte("# the owner's line\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	h.proofFails = true
	result, err = perSitePHPApplyAgain(h)
	if err != nil || result.Reason != transport.SiteFileReasonPerSitePHPLimitsUnconfirmed || !strings.Contains(result.Detail, "a property differs") {
		t.Fatalf("apply with the owner's unit and a failed proof: %+v %v", result, err)
	}
	if hasCall(h.calls, "stop") || hasCall(h.calls, "disable") {
		t.Fatalf("a service run from the owner's files was stopped: %q", h.calls)
	}

	// Without an owner's file a failed proof still fails and stops what it
	// started.
	if err := os.WriteFile(h.unitFile(), unit, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.configFile(), config, 0o640); err != nil {
		t.Fatal(err)
	}
	result, err = perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != PerSitePHPProofFailed {
		t.Fatalf("apply with a failed proof: %+v %v", result, err)
	}
}

// L-S2: the state read names the files kept as the owner changed them (the
// ones with CelikPanel's own text beside them), for the administrator's line.
func TestTheStateReadNamesTheFilesKeptAsTheOwnerChangedThem(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		return []byte("Id=celikphp-12.service\nActiveState=inactive\nUnitFileState=enabled\nUser=shop_example_com\n"), nil
	}
	states, err := readPerSitePHPServiceStates()
	if err != nil || len(states) != 1 || len(states[0].OwnerFiles) != 0 {
		t.Fatalf("no owner's file: %+v %v", states, err)
	}
	if err := os.WriteFile(h.configFile()+services.SiteFilePendingSuffix, []byte("CelikPanel's text"), 0o600); err != nil {
		t.Fatal(err)
	}
	states, err = readPerSitePHPServiceStates()
	if err != nil || len(states) != 1 || !reflect.DeepEqual(states[0].OwnerFiles, []string{h.configFile()}) {
		t.Fatalf("the owner's configuration: %+v %v", states, err)
	}
}

// L-M6: another version chosen for a service that was not running moves it
// and leaves it stopped; the answer says it is not running.
func TestASwitchOfAStoppedServiceSaysItStaysStopped(t *testing.T) {
	h := perSitePHPChangeHost(t, "inactive")
	h.unitFileState = "disabled"
	request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	request.NewPHPVersion = "8.3"
	result, err := applyPerSitePHPPool(request)
	if err != nil || !perSitePHPApplied(result.Outcome) || result.ServiceActive != transport.SiteFileServiceActiveFalse {
		t.Fatalf("switch of a stopped service: %+v %v", result, err)
	}
	if hasCall(h.calls, "start") || hasCall(h.calls, "restart") || hasCall(h.calls, "enable") {
		t.Fatalf("a stopped service was started: %q", h.calls)
	}
}
