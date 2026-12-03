package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fifth fix round (3 Dec 2026): what the fifth review found. Seams only:
// nothing starts, enables or loads a real unit.

// unitLinks plays what systemd does to the links of a unit in the fake unit
// folder: `disable` removes every symbolic link to the unit's file in every
// <name>.wants and <name>.requires folder (the owner's too); `enable` makes
// only the links of the unit's own [Install] section.
type unitLinks struct {
	dir string
}

func (l unitLinks) disable(t *testing.T, unit string) {
	t.Helper()
	file := filepath.Join(l.dir, unit)
	folders, _ := filepath.Glob(filepath.Join(l.dir, "*"))
	for _, folder := range folders {
		if !strings.HasSuffix(folder, ".wants") && !strings.HasSuffix(folder, ".requires") {
			continue
		}
		link := filepath.Join(folder, unit)
		info, err := os.Lstat(link)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			continue
		}
		target, _ := os.Readlink(link)
		if !filepath.IsAbs(target) {
			target = filepath.Join(folder, target)
		}
		if filepath.Clean(target) == file {
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// enable makes the unit's own links: WantedBy= of the unit file on disk.
func (l unitLinks) enable(t *testing.T, unit string) {
	t.Helper()
	file := filepath.Join(l.dir, unit)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		value, ok := strings.CutPrefix(line, "WantedBy=")
		if !ok {
			continue
		}
		for _, target := range strings.Fields(value) {
			folder := filepath.Join(l.dir, target+".wants")
			if err := os.MkdirAll(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(filepath.Join(folder, unit)); err == nil {
				continue
			}
			if err := os.Symlink(file, filepath.Join(folder, unit)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// linkTo says whether path is a symbolic link to target.
func linkTo(path, target string) bool {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return false
	}
	got, _ := os.Readlink(path)
	if !filepath.IsAbs(got) {
		got = filepath.Join(filepath.Dir(path), got)
	}
	return filepath.Clean(got) == target
}

// ownerLinksHost is the emergency's fake host over a fake unit folder holding
// site 12's unit file (PHP 8.4), whose systemctl moves the unit's links as
// systemd does.
func ownerLinksHost(t *testing.T) (*emergencyHost, unitLinks, *[]string) {
	t.Helper()
	dir := t.TempDir()
	oldDir, oldLedger := perSitePHPUnitDir, sandboxLedgerPath
	t.Cleanup(func() { perSitePHPUnitDir, sandboxLedgerPath = oldDir, oldLedger })
	perSitePHPUnitDir = dir
	sandboxLedgerPath = filepath.Join(t.TempDir(), "sandbox", "native-files.json")
	unitText := "[Unit]\nPartOf=php8.4-fpm.service\n[Service]\nExecStart=/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/12.conf\n[Install]\nWantedBy=multi-user.target php8.4-fpm.service\n"
	for _, unit := range []string{"celikphp-12.service", "celikphp-13.service"} {
		if err := os.WriteFile(filepath.Join(dir, unit), []byte(unitText), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := unitLinks{dir: dir}
	links.enable(t, "celikphp-12.service")
	return ownerLinksHostOver(t, links)
}

// SF-a: a lock and its end keep the links the server's owner made by hand
// (systemctl add-wants custom.target celikphp-12.service, add-requires
// backup.target …): the lock records them before its disable removes them,
// the unlock puts them back after its enable, then one daemon-reload. A
// second lock (the owner had enabled the unit by hand meanwhile: its own links
// only) finds them already gone and does not empty the record. Another site's
// link and a regular file with the unit's name are neither recorded nor
// touched; CelikPanel's own stale link in another PHP version's .wants folder
// (SF-1) is not the owner's and does not come back. Without the change the
// owner's links were gone after the unlock.
func TestALockAndItsEndKeepTheOwnersLinks(t *testing.T) {
	host, links, calls := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	custom := placeLink(t, dir, "custom.target.wants", "celikphp-12.service", own)
	backup := placeLink(t, dir, "backup.target.requires", "celikphp-12.service", "../celikphp-12.service")
	other := placeLink(t, dir, "custom.target.wants", "celikphp-13.service", filepath.Join(dir, "celikphp-13.service"))
	regular := placeLink(t, dir, "other.target.wants", "celikphp-12.service", "")
	stale := placeLink(t, dir, "php8.3-fpm.service.wants", "celikphp-12.service", own)

	before := host.inspect(t)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" || resp.OwnerLinks != "" {
		t.Fatalf("lock %+v", resp)
	}
	if !linkGone(custom) || !linkGone(backup) || !linkGone(stale) {
		t.Fatal("the fake disable left a link to the unit")
	}
	// The owner enables it by hand during the lock and the lock is taken
	// again: its disable finds no owner's link this time.
	host.units["celikphp-12"].enabled = true
	links.enable(t, "celikphp-12.service")
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("second lock %+v", resp)
	}

	*calls = nil
	resp := emergencyLockPHP84(t, false, before)
	if !resp.Applied || resp.Error != "" || resp.OwnerLinks != "" {
		t.Fatalf("unlock %+v", resp)
	}
	if !linkTo(custom, own) || !linkTo(backup, own) {
		t.Fatalf("the owner's links are not back: %v %v", linkTo(custom, own), linkTo(backup, own))
	}
	if !linkGone(stale) {
		t.Fatal("CelikPanel's own stale link of another PHP version came back as the owner's")
	}
	if !linkTo(other, filepath.Join(dir, "celikphp-13.service")) {
		t.Fatal("another site's link was touched")
	}
	if info, err := os.Lstat(regular); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("the regular file with the unit's name was touched: %v", err)
	}
	enable, reloads, reloadAt := -1, 0, -1
	for i, call := range *calls {
		switch call {
		case "enable celikphp-12.service":
			enable = i
		case "daemon-reload":
			reloads, reloadAt = reloads+1, i
		}
	}
	if enable < 0 || reloads != 1 || reloadAt < enable {
		t.Fatalf("the unlock's systemctl calls %q: one daemon-reload after the enable", *calls)
	}
	// The record is gone once the links are back: a later unlock or enable
	// puts nothing back again.
	if made, note := perSitePHPPutBackOwnerLinks(12); made || note != "" {
		t.Fatalf("a second put-back made %v %q", made, note)
	}
}

// placeLink makes name in the folder `folder` of dir: a symbolic link to
// target, or a regular file when target is "".
func placeLink(t *testing.T, dir, folder, name, target string) string {
	t.Helper()
	return placeUnitLink(t, &perSitePHPHost{units: dir}, folder, name, target)
}

// SF-a: a recorded link whose folder is gone, or has become a symbolic link,
// is not created (no folder is made, none is followed): the unlock's answer
// names it with the command the server's owner runs. Without the change it
// was lost without a word.
func TestAnOwnersLinkThatCannotBePutBackIsNamed(t *testing.T) {
	host, links, _ := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	custom := placeLink(t, dir, "custom.target.wants", "celikphp-12.service", own)
	backup := placeLink(t, dir, "backup.target.requires", "celikphp-12.service", own)
	before := host.inspect(t)
	if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
		t.Fatalf("lock %+v", resp)
	}
	if err := os.Remove(filepath.Dir(custom)); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	if err := os.Remove(filepath.Dir(backup)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Dir(backup)); err != nil {
		t.Fatal(err)
	}
	resp := emergencyLockPHP84(t, false, before)
	if !resp.Applied || resp.Error != "" {
		t.Fatalf("unlock %+v", resp)
	}
	for _, command := range []string{"sudo systemctl add-wants custom.target celikphp-12.service", "sudo systemctl add-requires backup.target celikphp-12.service"} {
		if !strings.Contains(resp.OwnerLinks, command) {
			t.Fatalf("the unlock's answer does not name %q: %q", command, resp.OwnerLinks)
		}
	}
	if _, err := os.Lstat(filepath.Dir(custom)); !os.IsNotExist(err) {
		t.Fatal("a folder that was gone was made")
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Fatal("a link was made through a folder that is a symbolic link")
	}
}

// SF-a with SF-2: a locked version's one-press move to another version puts
// the owner's links back at its successful end; a move that fails and is put
// back (stopped and disabled again, as the lock left it) loses none of them:
// the lock's end puts them back. Without the change the owner's link was gone
// after either.
func TestTheOnePressMoveKeepsTheOwnersLinks(t *testing.T) {
	for _, c := range []struct {
		name  string
		fails bool
	}{{"the move succeeds", false}, {"the move is put back", true}} {
		t.Run(c.name, func(t *testing.T) {
			h := perSitePHPChangeHost(t, "inactive")
			links := unitLinks{dir: h.units}
			links.enable(t, "celikphp-12.service")
			own := h.unitFile()
			custom := placeLink(t, h.units, "custom.target.wants", "celikphp-12.service", own)
			host, _, _ := ownerLinksHostOver(t, links)
			before := host.inspect(t)
			if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" || !linkGone(custom) {
				t.Fatalf("lock %+v", resp)
			}
			inner := appUnitSystemctl
			appUnitSystemctl = func(args ...string) ([]byte, error) {
				out, err := inner(args...)
				if err == nil && args[len(args)-1] == "celikphp-12.service" {
					switch args[0] {
					case "disable":
						links.disable(t, "celikphp-12.service")
					case "enable":
						links.enable(t, "celikphp-12.service")
					}
				}
				return out, err
			}
			h.pingFails = c.fails
			move := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
			move.NewPHPVersion = "8.3"
			move.OwnServiceEnable, move.OwnServiceStart = true, true
			result, _ := applyPerSitePHPPool(move)
			if !c.fails {
				if !perSitePHPApplied(result.Outcome) || !linkTo(custom, own) {
					t.Fatalf("the move: %+v; the owner's link back %v", result, linkTo(custom, own))
				}
				return
			}
			if result.Outcome != transport.SiteFileOutcomeFailed || !hasCall(h.calls, "disable --now celikphp-12.service") || !linkGone(custom) {
				t.Fatalf("the failed move: %+v (calls %q)", result, h.calls)
			}
			// The lock's end enables it again on PHP 8.4: the link is back.
			host.units["celikphp-12"].enabled = false
			if resp := emergencyLockPHP84(t, false, before); !resp.Applied || resp.Error != "" || !linkTo(custom, own) {
				t.Fatalf("unlock after the put-back %+v; the owner's link back %v", resp, linkTo(custom, own))
			}
		})
	}
}

// ownerLinksHostOver is the emergency's fake host whose systemctl moves site
// 12's links in the unit folder of `links` as systemd does (every call but a
// read is recorded).
func ownerLinksHostOver(t *testing.T, links unitLinks) (*emergencyHost, unitLinks, *[]string) {
	t.Helper()
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	host := &emergencyHost{units: map[string]*emergencyHostUnit{
		"php8.4-fpm":  {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
	}}
	var all []string
	emergencySystemctl = func(args ...string) ([]byte, error) {
		if args[0] == "daemon-reload" {
			all = append(all, "daemon-reload")
			return nil, nil
		}
		out, err := host.systemctl(args...)
		if args[0] != "show" {
			all = append(all, strings.Join(args, " "))
		}
		if err == nil && args[len(args)-1] == "celikphp-12.service" {
			switch args[0] {
			case "disable":
				links.disable(t, "celikphp-12.service")
			case "enable":
				links.enable(t, "celikphp-12.service")
			}
		}
		return out, err
	}
	emergencyUnitCandidates = func(string, string) ([]string, error) { return []string{"php8.4-fpm", "celikphp-12"}, nil }
	return host, links, &all
}
