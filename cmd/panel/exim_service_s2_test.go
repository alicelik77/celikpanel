package main

import (
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 slice S2: the commands an Exim action's answer names, and Exim's
// line in monitoring.

func TestEximServiceActionCommands(t *testing.T) {
	for _, test := range []struct {
		action string
		reply  transport.ServiceActionResult
		want   string
	}{
		{"start", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "check"}, "sudo exim4 -bV"},
		{"reload", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "check"}, "sudo exim4 -bV"},
		{"start", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "verify"}, "sudo tail -n 20 /var/log/exim4/mainlog"},
		{"start", transport.ServiceActionResult{Outcome: transport.ServiceActionUnknown, Stage: "verify"}, "sudo systemctl status exim4"},
		{"start", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "start"}, "sudo systemctl status exim4"},
		{"reload", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "reload"}, "sudo systemctl status exim4"},
		{"reload", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: transport.ServiceActionStageNotRunning}, "sudo systemctl status exim4"},
		{"stop", transport.ServiceActionResult{Outcome: transport.ServiceActionFailed, Stage: "stop"}, "sudo systemctl status exim4"},
	} {
		reply := test.reply
		if got := serviceActionCommand("exim4", test.action, &reply); got != test.want {
			t.Fatalf("%s %+v: %q, want %q", test.action, test.reply, got, test.want)
		}
	}
	// Arch's unit keeps the generic command.
	if got := serviceActionCommand("exim", "start", &transport.ServiceActionResult{Stage: "check"}); got != "sudo systemctl status exim" {
		t.Fatalf("arch: %q", got)
	}
}

func TestAStoppedUnmanagedEximIsNotAProblem(t *testing.T) {
	now := time.Now()
	host := core.ManagedServiceHostProfile{PackageFamily: "apt"}
	observations := []serviceObservation{
		{ID: "exim", IsInstalled: true, Status: "inactive (dead)", Unit: "exim4"},
	}
	// The row is closed: an Exim that came with Debian is not the panel's.
	if problems, _ := serviceProblems(observations, host, now, nil, now); len(problems) != 0 {
		t.Fatalf("unmanaged Exim: %+v", problems)
	}
	// A stopped Postfix keeps its line.
	postfix := []serviceObservation{{ID: "postfix", IsInstalled: true, Status: "inactive (dead)", Unit: "postfix"}}
	if problems, _ := serviceProblems(postfix, host, now, nil, now); len(problems) != 1 || problems[0].Subject != "postfix" {
		t.Fatalf("postfix: %+v", problems)
	}
	// Once Exim can be installed and managed here, a stopped Exim holding
	// the seat is a problem line like any other service (fix round 1, S5: a
	// copy of the entry, never the catalogue itself).
	opened := *core.GetManagedServiceByID("exim")
	opened.InstallDisabledReason = ""
	if unmanagedExim(&opened, host) {
		t.Fatal("an Exim the panel can install and manage read as unmanaged")
	}
	if !unmanagedExim(core.GetManagedServiceByID("exim"), host) {
		t.Fatal("the closed Exim row read as managed")
	}
	// S6: the rule is Exim's alone. A Postfix on a family where its row is
	// closed (a preview family) keeps its line.
	closedPostfix := *core.GetManagedServiceByID("postfix")
	closedPostfix.InstallDisabledReason = "closed here"
	if unmanagedExim(&closedPostfix, host) {
		t.Fatal("the rule reached Postfix")
	}
	if unmanagedExim(nil, host) {
		t.Fatal("no entry read as an unmanaged Exim")
	}
}

func TestEximRemovalFactsInTheDialog(t *testing.T) {
	exim := core.GetManagedServiceByID("exim")
	agent := transport.ServiceRemovalPreviewResponse{MailServerRemoval: &transport.MailServerRemovalFacts{
		Server: "exim", Packages: []string{"exim4-base", "exim4-config", "exim4-daemon-light"}, ConfigDir: "/etc/exim4",
		KeptFilesDir: "/var/backups/celikpanel/kept", QueueDir: "/var/spool/exim4", QueueKnown: true, QueuedMessages: 3,
	}}
	if got := eximRemovalFacts(exim, "apt", "", agent, nil); got == nil || got.QueuedMessages != 3 || !got.QueueKnown || len(got.Packages) != 3 {
		t.Fatalf("the Agent's reading: %+v", got)
	}
	// The Agent could not be asked: the last scan's daemon package names the
	// packages and the queue is unknown, never zero.
	light := []serviceObservation{{ID: "exim", IsInstalled: true, PackageVersions: []transport.InstalledPackageVersion{{Package: "exim4-daemon-light", Version: "4.98.2-1+deb13u7"}}}}
	got := eximRemovalFacts(exim, "apt", "", transport.ServiceRemovalPreviewResponse{}, light)
	if got == nil || got.QueueKnown || got.QueueUnread == "" || strings.Join(got.Packages, " ") != "exim4 exim4-base exim4-config exim4-daemon-light" || got.ConfigDir != "/etc/exim4" {
		t.Fatalf("fallback with light: %+v", got)
	}
	if got := eximRemovalFacts(exim, "apt", "", transport.ServiceRemovalPreviewResponse{}, nil); got == nil || strings.Join(got.Packages, " ") != "exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy" {
		t.Fatalf("fallback with nothing known: %+v", got)
	}
	if eximRemovalFacts(exim, "pacman", "", agent, nil) != nil || eximRemovalFacts(core.GetManagedServiceByID("postfix"), "apt", "", agent, nil) != nil {
		t.Fatal("the Exim facts reached another removal")
	}
}
