package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fourth fix round (3 Dec 2026): what the fourth review found. Seams
// only: nothing starts a real PHP-FPM or unit.

// placeUnitLink makes `name` inside the folder `wants` of the fake unit
// folder: a symbolic link to target, or a regular file when target is "".
func placeUnitLink(t *testing.T, h *perSitePHPHost, wants, name, target string) string {
	t.Helper()
	dir := filepath.Join(h.units, wants)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if target == "" {
		if err := os.WriteFile(path, []byte("[Unit]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	return path
}

// linkGone says whether nothing is at path (not even a dangling link).
func linkGone(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

// SF-1: Apply removes only CelikPanel's own stale link of the unit (a link
// to its own file in another PHP version's .wants folder), before its one
// daemon-reload, then enables and starts; never reenable, whose disable
// removes every link to the unit. An owner's add-wants link, a link in
// another target, the present version's link, a regular file or a link to
// something else at that name, and another site's link all stay. Without the
// change Apply ran reenable (the owner's links gone) and removed nothing
// itself.
func TestApplyRemovesOnlyItsOwnStaleVersionLink(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	own := h.unitFile()
	stale := placeUnitLink(t, h, "php8.3-fpm.service.wants", "celikphp-12.service", own)
	staleRelative := placeUnitLink(t, h, "php8.2-fpm.service.wants", "celikphp-12.service", "../celikphp-12.service")
	kept := []string{
		placeUnitLink(t, h, "php8.4-fpm.service.wants", "celikphp-12.service", own),
		placeUnitLink(t, h, "multi-user.target.wants", "celikphp-12.service", own),
		placeUnitLink(t, h, "nginx.service.wants", "celikphp-12.service", own),
		placeUnitLink(t, h, "php8.1-fpm.service.wants", "celikphp-12.service", ""),
		placeUnitLink(t, h, "php8.0-fpm.service.wants", "celikphp-12.service", "/lib/systemd/system/other.service"),
		placeUnitLink(t, h, "php8.3-fpm.service.wants", "celikphp-13.service", filepath.Join(h.units, "celikphp-13.service")),
	}
	systemctl := appUnitSystemctl
	reloadsWithStaleLinks := 0
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" && (!linkGone(stale) || !linkGone(staleRelative)) {
			reloadsWithStaleLinks++
		}
		return systemctl(args...)
	}
	if result, err := perSitePHPApplyAgain(h); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("apply: %+v %v", result, err)
	}
	if !linkGone(stale) || !linkGone(staleRelative) {
		t.Fatal("CelikPanel's own stale link in another version's .wants folder was left")
	}
	if reloadsWithStaleLinks != 0 {
		t.Fatal("daemon-reload ran before the stale link was removed")
	}
	for _, path := range kept {
		if linkGone(path) {
			t.Fatalf("%s was removed", path)
		}
	}
	if hasCall(h.calls, "reenable") || hasCall(h.calls, "disable") {
		t.Fatalf("Apply removed links through systemctl: %q", h.calls)
	}
	reloads, enable, start := 0, -1, -1
	for i, call := range h.calls {
		switch call {
		case "daemon-reload":
			reloads++
		case "enable celikphp-12.service":
			enable = i
		case "start celikphp-12.service":
			start = i
		}
	}
	if reloads != 1 || enable < 0 || start < enable {
		t.Fatalf("systemctl %q", h.calls)
	}
	onlyThisSite(t, h.calls)
}

// SF-1: a version switch of an enabled service removes the link of the
// version it leaves (CelikPanel's own, to its own file) before its
// daemon-reload, enables the unit under its new install section, and leaves
// the owner's links; never reenable. Without the change the owner's
// add-wants link was removed by reenable.
func TestAVersionSwitchKeepsTheOwnersLinks(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	own := h.unitFile()
	leaving := placeUnitLink(t, h, "php8.4-fpm.service.wants", "celikphp-12.service", own)
	owner := placeUnitLink(t, h, "nginx.service.wants", "celikphp-12.service", own)
	target := placeUnitLink(t, h, "multi-user.target.wants", "celikphp-12.service", own)
	systemctl := appUnitSystemctl
	reloadsWithTheLeavingLink := 0
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" && !linkGone(leaving) {
			reloadsWithTheLeavingLink++
		}
		return systemctl(args...)
	}
	request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	request.NewPHPVersion = "8.3"
	if result, err := applyPerSitePHPPool(request); err != nil || !perSitePHPApplied(result.Outcome) {
		t.Fatalf("switch: %+v %v", result, err)
	}
	if !linkGone(leaving) || reloadsWithTheLeavingLink != 0 {
		t.Fatalf("the link of the version left is still there at the reload (%d) or after", reloadsWithTheLeavingLink)
	}
	if linkGone(owner) || linkGone(target) {
		t.Fatal("an owner's link, or the unit's link in another target, was removed")
	}
	if hasCall(h.calls, "reenable") || !hasCall(h.calls, "enable celikphp-12.service") {
		t.Fatalf("systemctl %q", h.calls)
	}
	unit, _ := os.ReadFile(h.unitFile())
	if !strings.Contains(string(unit), "\nWantedBy=multi-user.target php8.3-fpm.service\n") {
		t.Fatal("the unit's install section does not name PHP 8.3's service")
	}
	onlyThisSite(t, h.calls)
}

// stateShow makes the fake host answer the state read's one show for the
// fixture site with the given active state and drop-ins.
func stateShow(h *perSitePHPHost, active, dropIns string) {
	systemctl := appUnitSystemctl
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "show" && len(args) > 2 && strings.HasPrefix(args[len(args)-1], "--property=Id,") {
			return []byte("Id=celikphp-12.service\nActiveState=" + active + "\nUnitFileState=enabled\nUser=shop_example_com\nGroup=shop_example_com\nDropInPaths=" + dropIns + "\n"), nil
		}
		return systemctl(args...)
	}
}

func proved(order []string) bool {
	for _, step := range order {
		if step == "prove" {
			return true
		}
	}
	return false
}

// Minor 4: the owner's drop-ins are what systemd loaded for the unit
// (DropInPaths), wherever they are; an empty celikphp-<id>.service.d folder is
// nothing. Apply on a stopped service the proof refuses: with only an empty
// folder it stops what it started (no owner's file), and the state read names
// nothing; with drop-ins that are not beside the unit (the prefix folder
// celikphp-.service.d, set-property's system.control, a top-level service.d
// under /run) it keeps the service running and names each. Without the change
// the empty folder counted as the owner's and the others were missed.
func TestADropInIsWhatSystemdLoadsNotAnEmptyFolder(t *testing.T) {
	h := perSitePHPEnabledHost(t, "inactive")
	if err := os.Mkdir(h.unitFile()+".d", 0o755); err != nil {
		t.Fatal(err)
	}
	h.proofFails = true
	result, err := perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != PerSitePHPProofFailed {
		t.Fatalf("apply with an empty drop-in folder: %+v %v", result, err)
	}
	if !hasCall(h.calls, "stop celikphp-12.service") && !hasCall(h.calls, "disable --now celikphp-12.service") {
		t.Fatalf("what Apply started was not stopped: %q", h.calls)
	}
	stateShow(h, "active", "")
	if states, err := readPerSitePHPServiceStates(); err != nil || len(states) != 1 || len(states[0].OwnerFiles) != 0 {
		t.Fatalf("an empty folder was named: %+v %v", states, err)
	}

	elsewhere := []string{
		"/etc/systemd/system/celikphp-.service.d/limits.conf",
		"/etc/systemd/system.control/celikphp-12.service.d/50-MemoryMax.conf",
		"/run/systemd/system/service.d/zz-owner.conf",
	}
	h = perSitePHPEnabledHost(t, "inactive")
	h.proofFails, h.dropIns = true, strings.Join(elsewhere, " ")
	result, err = perSitePHPApplyAgain(h)
	if err != nil || result.Outcome != transport.SiteFileOutcomeUnchanged || result.Reason != transport.SiteFileReasonPerSitePHPDropIn {
		t.Fatalf("apply with drop-ins elsewhere: %+v %v", result, err)
	}
	for _, path := range elsewhere {
		if !strings.Contains(result.Detail, path) {
			t.Fatalf("the answer does not name %s: %s", path, result.Detail)
		}
	}
	if hasCall(h.calls, "stop") || hasCall(h.calls, "disable") {
		t.Fatalf("the service was stopped for the owner's drop-ins: %q", h.calls)
	}
}

// Minor 5: the state read names the owner's drop-ins only while the sandbox
// proof does NOT confirm the site's limits with them; drop-ins whose limits
// prove fine are named nowhere, and a service that does not run is not
// proven (its own line says it is stopped). The proof runs only for a running
// unit that has drop-ins. Without the change every drop-in folder was named
// for as long as it was there.
func TestTheDropInLineIsShownOnlyWhileTheProofFails(t *testing.T) {
	h := perSitePHPEnabledHost(t, "active")
	dropIn := "/etc/systemd/system/celikphp-12.service.d/override.conf"
	for _, c := range []struct {
		name, active, dropIns string
		proofFails, named     bool
		proves                bool
	}{
		{"drop-ins whose limits prove fine", "active", dropIn, false, false, true},
		{"drop-ins whose limits do not prove", "active", dropIn, true, true, true},
		{"a stopped service with drop-ins", "inactive", dropIn, true, false, false},
		{"no drop-ins", "active", "", true, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			systemctl := appUnitSystemctl
			defer func() { appUnitSystemctl = systemctl }()
			stateShow(h, c.active, c.dropIns)
			h.proofFails, h.order, h.calls = c.proofFails, nil, nil
			states, err := readPerSitePHPServiceStates()
			if err != nil || len(states) != 1 {
				t.Fatalf("states %+v %v", states, err)
			}
			var want []string
			if c.named {
				want = []string{dropIn}
			}
			if !reflect.DeepEqual(states[0].OwnerFiles, want) {
				t.Fatalf("owner's files %q, want %q", states[0].OwnerFiles, want)
			}
			if proved(h.order) != c.proves {
				t.Fatalf("proved %v, want %v: %q", proved(h.order), c.proves, h.order)
			}
			if len(h.calls) != 0 {
				t.Fatalf("the read changed something: %q", h.calls)
			}
		})
	}
}

// Minor 5: a version switch (and the emergency's move, the same path) whose
// service the sandbox proof refuses while it runs with the owner's drop-ins
// gets Apply's treatment: it keeps running on the new version, nothing is put
// back, and the answer names the drop-ins with the proof's reason; a put-back
// after a failed restart that meets them is a put-back that worked, not an
// incomplete rollback. Without the change the switch was put back (and its
// put-back failed the same proof: "rollback incomplete").
func TestASwitchWithTheOwnersDropInsKeepsTheServiceRunning(t *testing.T) {
	dropIn := "/etc/systemd/system/celikphp-12.service.d/override.conf"
	switchTo := func(to string, start bool) (transport.SiteFileResult, error) {
		request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
		request.NewPHPVersion = to
		request.OwnServiceEnable, request.OwnServiceStart = start, start
		return applyPerSitePHPPool(request)
	}
	unitNames := func(h *perSitePHPHost, program string) bool {
		unit, _ := os.ReadFile(h.unitFile())
		return strings.Contains(string(unit), "\nExecStart=/usr/sbin/"+program+" -F -O -y ")
	}
	for _, c := range []struct {
		name   string
		active string
		start  bool
	}{
		{"a running service", "active", false},
		{"the emergency's move of a locked service", "inactive", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := perSitePHPEnabledHost(t, c.active)
			h.proofFails, h.dropIns = true, dropIn
			result, err := switchTo("8.3", c.start)
			if err != nil || !perSitePHPApplied(result.Outcome) || result.Reason != transport.SiteFileReasonPerSitePHPDropIn ||
				!strings.Contains(result.Detail, dropIn) || !strings.Contains(result.Detail, "a property differs") {
				t.Fatalf("switch with the owner's drop-ins: %+v %v", result, err)
			}
			if !unitNames(h, "php-fpm8.3") {
				t.Fatal("the switch was put back")
			}
			if hasCall(h.calls, "stop") || hasCall(h.calls, "disable") {
				t.Fatalf("the service was stopped: %q", h.calls)
			}
			restarts := 0
			for _, call := range h.calls {
				if call == "restart celikphp-12.service" {
					restarts++
				}
			}
			if restarts != 1 {
				t.Fatalf("restarts %d: %q", restarts, h.calls)
			}
			onlyThisSite(t, h.calls)
		})
	}

	// The restart on the new version fails; the put-back meets the drop-ins.
	h := perSitePHPEnabledHost(t, "active")
	h.proofFails, h.dropIns = true, dropIn
	inner := appUnitSystemctl
	failed := false
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "restart" && !failed {
			failed = true
			return []byte("Job failed"), errors.New("exit status 1")
		}
		return inner(args...)
	}
	result, err := switchTo("8.3", false)
	if err != nil || result.Outcome != transport.SiteFileOutcomeFailed || result.Restore != transport.SiteFileRestoreConfirmed {
		t.Fatalf("a put-back with the owner's drop-ins: %+v %v", result, err)
	}
	if !unitNames(h, "php-fpm8.4") {
		t.Fatal("the previous version's unit is not back")
	}
}
