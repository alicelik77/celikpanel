package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), first part: the native files a site's own PHP
// service starts from.

// L-B1 / A-M7: under the Agent's UMask=0027 the configurations' folder is
// still made root:root 0711, a root folder with another mode is repaired, and
// a folder that is not root's or not a folder is refused.
func TestTheConfigurationFolderIsPassableUnderTheAgentsUmask(t *testing.T) {
	old := syscall.Umask(0o027)
	defer syscall.Umask(old)
	parent := t.TempDir()
	dir := filepath.Join(parent, "celikpanel-php")
	defer services.SetPerSitePHPConfigDirForTest(dir)()
	oldOwner := perSitePHPConfigDirOwner
	defer func() { perSitePHPConfigDirOwner = oldOwner }()
	perSitePHPConfigDirOwner = [2]int{os.Getuid(), os.Getgid()}

	mode := func() os.FileMode {
		info, err := os.Lstat(dir)
		if err != nil {
			t.Fatal(err)
		}
		return info.Mode().Perm()
	}
	if err := ensurePerSitePHPConfigDir(); err != nil {
		t.Fatalf("a new folder was refused: %v", err)
	}
	if got := mode(); got != 0o711 {
		t.Fatalf("a new folder is %o under umask 0027, want 0711", got)
	}
	// What the earlier MkdirAll(0755) made under that umask: repaired.
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := ensurePerSitePHPConfigDir(); err != nil || mode() != 0o711 {
		t.Fatalf("a root folder of mode 0750 was not repaired: %v %o", err, mode())
	}
	// Not root's: refused, nothing changed.
	perSitePHPConfigDirOwner = [2]int{os.Getuid() + 1, os.Getgid()}
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := ensurePerSitePHPConfigDir(); err == nil || !strings.Contains(err.Error(), "does not belong to root") || mode() != 0o750 {
		t.Fatalf("a folder that is not root's was taken: %v %o", err, mode())
	}
	// A link in its place: refused, the link's target untouched.
	perSitePHPConfigDirOwner = [2]int{os.Getuid(), os.Getgid()}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(parent, "elsewhere")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, dir); err != nil {
		t.Fatal(err)
	}
	if err := ensurePerSitePHPConfigDir(); err == nil {
		t.Fatal("a link in place of the folder was taken")
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o700 {
		t.Fatalf("the link's target was changed to %o", info.Mode().Perm())
	}
}

// L-B1 through the writer: a new site's service, written under the Agent's
// umask, leaves the folder passable (its -t check and its master open the
// file by name as the site's account).
func TestANewSitesPHPServiceIsWrittenUnderTheAgentsUmask(t *testing.T) {
	old := syscall.Umask(0o027)
	defer syscall.Umask(old)
	h := fakePerSitePHPHost(t)
	if err := os.Chmod(h.configs, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(h.configs)
	if err != nil || info.Mode().Perm() != 0o711 {
		t.Fatalf("the configurations' folder is %v after the writer (%v), want 0711", info.Mode(), err)
	}
}

// A-B1: every root reader checks the socket folder before it connects; a
// failed check is its own cause and nothing connects.
func TestNothingConnectsToASocketFolderThatIsNotAsTheServiceMadeIt(t *testing.T) {
	h := fakePerSitePHPHost(t)
	h.socketUnsafe = "/run/celikphp/12/php.sock is not a socket of the site's account"
	err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
	var failed *perSitePHPError
	if !errors.As(err, &failed) || failed.Code != PerSitePHPSocketUnsafe {
		t.Fatalf("got %v, want %s", err, PerSitePHPSocketUnsafe)
	}
	for _, step := range h.order {
		if strings.HasPrefix(step, "ping ") {
			t.Fatalf("the ping connected after a refused check: %q", h.order)
		}
	}
	if !containsString(h.calls, "disable --now celikphp-12.service") {
		t.Fatalf("the service this call started was not taken back: %q", h.calls)
	}
	// The minute read gives the Problems line's cause for a running one.
	h.active = "active"
	if _, ok := sandboxbind.AsPHPSocketRefusal(perSitePHPSocketCheck(12, 1005)); !ok {
		t.Fatal("the read's check did not refuse")
	}
}

// A-B1, L-M2: one systemctl show for every site's own service, and the
// socket check for each running one.
func TestTheStateReadIsOneShowAndChecksEachRunningSocket(t *testing.T) {
	h := fakePerSitePHPHost(t)
	for _, id := range []string{"12", "13", "14"} {
		if err := os.WriteFile(filepath.Join(h.units, "celikphp-"+id+".service"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	shows := 0
	checked := []int{}
	oldUID := perSitePHPAccountUID
	defer func() { perSitePHPAccountUID = oldUID }()
	perSitePHPAccountUID = func(string) int { return 1005 }
	perSitePHPSocketCheck = func(siteID, uid int) error {
		checked = append(checked, siteID)
		if siteID == 14 {
			return &sandboxbind.PHPSocketRefusal{Reason: "holds 2 entries"}
		}
		return nil
	}
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		shows++
		if args[0] != "show" || len(args) != 5 {
			t.Fatalf("not one show for three units: %q", args)
		}
		return []byte("Id=celikphp-12.service\nActiveState=active\nUnitFileState=enabled\nUser=a\n\n" +
			"Id=celikphp-13.service\nActiveState=failed\nUnitFileState=enabled\nUser=b\n\n" +
			"Id=celikphp-14.service\nActiveState=active\nUnitFileState=enabled\nUser=c\n"), nil
	}
	states, err := readPerSitePHPServiceStates()
	if err != nil || shows != 1 || len(states) != 3 {
		t.Fatalf("%d shows, %d states, %v", shows, len(states), err)
	}
	if states[1].ActiveState != "failed" || states[2].SocketUnsafe == "" || states[0].SocketUnsafe != "" {
		t.Fatalf("states: %+v", states)
	}
	if len(checked) != 2 || checked[0] != 12 || checked[1] != 14 {
		t.Fatalf("checked %v, want the two running ones", checked)
	}
}

// L-S4: a version switch of an enabled service enables it again under its
// new install section (the link to the previous version's shared service
// goes); a disabled one stays disabled.
func TestAVersionSwitchMovesTheLinkToTheNewVersionsSharedService(t *testing.T) {
	for _, state := range []string{"enabled", "disabled"} {
		t.Run(state, func(t *testing.T) {
			h := perSitePHPChangeHost(t, "active")
			h.unitFileState = state
			request := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
			request.NewPHPVersion = "8.3"
			if result, err := applyPerSitePHPPool(request); err != nil || !perSitePHPApplied(result.Outcome) {
				t.Fatalf("the switch failed: %+v %v", result, err)
			}
			// R3a fourth fix round (SF-1): enable, never reenable.
			enabled := containsString(h.calls, "enable celikphp-12.service")
			if enabled != (state == "enabled") || hasCall(h.calls, "reenable") {
				t.Fatalf("%s: enable %v, calls %q", state, enabled, h.calls)
			}
			unit, _ := os.ReadFile(h.unitFile())
			if !strings.Contains(string(unit), "\nWantedBy=multi-user.target php8.3-fpm.service\n") {
				t.Fatalf("the unit's install section does not name PHP 8.3's service")
			}
		})
	}
}

// A-B1 in the proof: what systemd loaded must carry the root step.
func TestTheProofExpectsTheSocketStep(t *testing.T) {
	service := services.PerSitePHPService{SiteID: 12, Version: "8.4", User: "shop_example_com", Group: "shop_example_com",
		Home: "/var/www/celikpanel/subscriptions/3/sites/7", Caps: sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}}
	want := sitesandbox.Expected(service.Profile(), service.Caps, services.PerSitePHPUnit(12))["ExecStartPost"]
	if want.Value != "argv[]="+sitesandbox.SiteHelperPath+" php-socket-lock --site=12" || !want.Contains {
		t.Fatalf("the proof expects %+v", want)
	}
}
