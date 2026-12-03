package main

import (
	"errors"
	"os"
	"path/filepath"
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
