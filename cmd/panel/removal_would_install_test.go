package main

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A removal whose package manager would INSTALL packages (the fix of 19
// December 2026, the beta.3 check's F-2): the Agent's refusal is carried as an
// install, naming what would be installed, never as packages it "would also
// remove"; the dialog's answer keeps for which installed packages, and the
// owner's command names what the button names.
// Kuracak bir kaldırma kurulum diye taşınır.

func TestUninstallRefusalOfAnInstallNamesOnlyWhatWouldBeInstalled(t *testing.T) {
	code, details, ok := uninstallRefusalCode(transport.UninstallServiceResponse{
		Error:     "removing exim4, exim4-base would make the package manager install postfix, ssl-cert to keep mailutils, which needs what is removed; a removal never installs anything, and it would also remove packages it did not name: s-nail; nothing was changed",
		ErrorCode: errCodeRemovalWouldInstall,
		Collateral: []transport.PackageRemovalCollateral{
			{Package: "s-nail", Reason: "reverse_dependency"},
			{Package: "postfix", Reason: "would_install", NeededBy: []string{"mailutils"}},
			{Package: "ssl-cert", Reason: "would_install", NeededBy: []string{"mailutils"}},
		},
	})
	if !ok || code != errCodeRemovalWouldInstall || !slices.Equal(details, []string{"postfix", "ssl-cert"}) {
		t.Fatalf("install refusal = %q %v %v", code, details, ok)
	}
	if errCodeRemovalWouldInstall != "REMOVAL_WOULD_INSTALL" {
		t.Fatal("the code the Agent sends changed")
	}
}

func TestRemovalSimulationKeepsWhatAnInstallIsFor(t *testing.T) {
	preview := transport.ServiceRemovalPreviewResponse{
		State:  "checked",
		Remove: []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-light", "bsd-mailx"},
		Collateral: []transport.PackageRemovalCollateral{
			{Package: "bsd-mailx", Reason: "reverse_dependency"},
			{Package: "postfix", Reason: "would_install", NeededBy: []string{"mailutils"}},
		},
		ConfirmRemovals: []string{"bsd-mailx"},
	}
	simulation := removalSimulationFrom("exim", preview, nil)
	// bsd-mailx goes on the confirmation; the install still refuses it.
	if !simulation.Refuses || !simulation.RefusesConfirmed || !reflect.DeepEqual(simulation.ConfirmRemovals, []string{"bsd-mailx"}) {
		t.Fatalf("simulation %+v", simulation)
	}
	raw, err := json.Marshal(simulation)
	if err != nil {
		t.Fatal(err)
	}
	var back struct {
		Collateral []struct {
			Package  string   `json:"package"`
			Reason   string   `json:"reason"`
			NeededBy []string `json:"needed_by"`
		} `json:"collateral"`
	}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Collateral) != 2 || back.Collateral[1].Reason != "would_install" || !reflect.DeepEqual(back.Collateral[1].NeededBy, []string{"mailutils"}) || back.Collateral[0].NeededBy != nil {
		t.Fatalf("answer %s", raw)
	}
	// Without an install, the confirmed removal goes ahead.
	preview.Collateral = preview.Collateral[:1]
	if simulation := removalSimulationFrom("exim", preview, nil); !simulation.Refuses || simulation.RefusesConfirmed {
		t.Fatalf("simulation %+v", simulation)
	}
}

func TestTheSetupsTerminalCommandForEximNamesTheButtonsPackages(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	if got := core.OwnerRemovalCommand(exim, "apt"); got != "apt-get purge exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy bsd-mailx" {
		t.Fatalf("command %q", got)
	}
	if got := core.OwnerRemovalDeletes(exim, "apt"); got != "/etc/exim4" {
		t.Fatalf("deletes %q", got)
	}
}
