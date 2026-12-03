package main

import (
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
