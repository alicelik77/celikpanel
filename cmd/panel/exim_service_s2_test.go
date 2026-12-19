package main

import (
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
	// the seat is a problem line like any other service.
	exim := core.GetManagedServiceByID("exim")
	reason := exim.InstallDisabledReason
	t.Cleanup(func() { exim.InstallDisabledReason = reason })
	exim.InstallDisabledReason = ""
	if problems, _ := serviceProblems(observations, host, now, nil, now); len(problems) != 1 || problems[0].Unit != "exim4" {
		t.Fatalf("managed Exim: %+v", problems)
	}
}
