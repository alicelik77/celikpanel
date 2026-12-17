//go:build linux

package main

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// inotifyEvent builds one event as the kernel writes it.
func inotifyEvent(mask uint32, name string) []byte {
	padded := len(name) + 1
	for padded%16 != 0 {
		padded++
	}
	out := make([]byte, unix.SizeofInotifyEvent+padded)
	binary.LittleEndian.PutUint32(out[4:], mask)
	binary.LittleEndian.PutUint32(out[12:], uint32(padded))
	copy(out[unix.SizeofInotifyEvent:], name)
	return out
}

// TestTheWatchMindsOnlyTheFilesUnitsMountOneByOne (R7): passwd and group, and
// the hidden single files directly in /etc (subuid, subgid, cron.allow,
// at.allow), moved or made in /etc, and a lost event, start a pass; their
// temporary files, the shadow files and the views' own folder never do (the
// pass writes there).
func TestTheWatchMindsOnlyTheFilesUnitsMountOneByOne(t *testing.T) {
	for _, name := range []string{"passwd", "group", "subuid", "subgid", "cron.allow", "at.allow"} {
		if !accountViewEventsMatter(inotifyEvent(unix.IN_MOVED_TO, name)) {
			t.Fatalf("%s moved in is not seen", name)
		}
	}
	if !accountViewEventsMatter(inotifyEvent(unix.IN_Q_OVERFLOW, "")) {
		t.Fatal("a lost event is not seen")
	}
	quiet := append(append(append(inotifyEvent(unix.IN_CREATE, "passwd+"), inotifyEvent(unix.IN_MOVED_TO, "shadow")...),
		inotifyEvent(unix.IN_CREATE, "celikpanel-passwd")...), inotifyEvent(unix.IN_MOVED_TO, "hostname")...)
	if accountViewEventsMatter(quiet) {
		t.Fatal("a file no unit mounts by itself starts a pass")
	}
	if !accountViewEventsMatter(append(quiet, inotifyEvent(unix.IN_MOVED_TO, "group")...)) {
		t.Fatal("group after other events is not seen")
	}
}

func TestTheWatcherMakesOnePassPerBurst(t *testing.T) {
	dir := t.TempDir()
	oldOn, oldWith, oldFolder := accountViewRepairOn, accountViewRepairWith, accountViewWatchFolder
	t.Cleanup(func() { accountViewRepairOn, accountViewRepairWith, accountViewWatchFolder = oldOn, oldWith, oldFolder })
	var mu sync.Mutex
	passes := 0
	accountViewRepairOn, accountViewWatchFolder = true, dir
	accountViewRepairWith = func(trigger string) accountViewRepairResult {
		// The pass writes below the folder, as the real one does in
		// /etc/celikpanel-passwd.
		_ = os.MkdirAll(filepath.Join(dir, "celikpanel-passwd", "shop"), 0o700)
		_ = os.WriteFile(filepath.Join(dir, "celikpanel-passwd", "shop", "passwd"), []byte(trigger), 0o644)
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		passes++
		mu.Unlock()
		return accountViewRepairResult{}
	}
	count := func() int {
		mu.Lock()
		defer mu.Unlock()
		return passes
	}
	// Stopped, and its goroutines ended, before the seams above are restored
	// (cleanups run last first).
	t.Cleanup(startAccountViewWatcher())
	replace := func(name string) {
		tmp := filepath.Join(dir, name+"+")
		if err := os.WriteFile(tmp, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	replace("passwd")
	deadline := time.Now().Add(3 * time.Second)
	for count() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if count() == 0 {
		t.Fatal("a replaced passwd made no pass")
	}
	time.Sleep(400 * time.Millisecond)
	settled := count()
	if settled > 2 {
		t.Fatalf("one rename made %d passes: the pass feeds itself", settled)
	}
	for i := 0; i < 20; i++ {
		replace("passwd")
		replace("group")
	}
	time.Sleep(800 * time.Millisecond)
	burst := count() - settled
	if burst < 1 || burst > 4 {
		t.Fatalf("forty renames in a row made %d passes, want one to four", burst)
	}
}

// TestTheUnitListAsksSystemdForEveryCelikPanelUnit: one list of the running
// units named celik*, then one show of all of them; scopes and services alike.
func TestTheUnitListAsksSystemdForEveryCelikPanelUnit(t *testing.T) {
	old := accountViewSystemctl
	t.Cleanup(func() { accountViewSystemctl = old })
	var calls []string
	line := sitesandbox.AccountViewLine("shop")[len("BindReadOnlyPaths="):]
	accountViewSystemctl = func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "list-units" {
			return []byte("celikapp-1.service loaded active running x\ncelikcron-2-1.service loaded activating start x\ncelikphp-3.service loaded active running x\ncelikpanel-agent.service loaded active running x\ncelik-2.slice loaded active active x\n"), nil
		}
		var out []string
		for _, u := range args[3:] {
			binds := line
			if u == "celikpanel-agent.service" {
				binds = ""
			}
			out = append(out, "Id="+u+"\nActiveState=active\nMainPID=77\nControlGroup=/x/"+u+"\nUnitFileState=static\nBindReadOnlyPaths="+binds+"\n")
		}
		return []byte(strings.Join(out, "\n")), nil
	}
	got, err := listAccountViewUnits(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || !strings.Contains(calls[0], "--state=active,activating,deactivating,reloading celik*") ||
		calls[1] != "show --property=Id,ActiveState,MainPID,ControlGroup,UnitFileState,BindReadOnlyPaths,InaccessiblePaths -- celikapp-1.service celikcron-2-1.service celikphp-3.service celikpanel-agent.service" {
		t.Fatalf("calls = %q", calls)
	}
	if len(got) != 3 {
		t.Fatalf("targets = %+v, want the three that carry the view", got)
	}
}

// TestAStepsAccountIsTheSiteAccountNotTheFirstLineWithItsUid (R7 fix round,
// L3): additional FTP and SFTP logins share the site's uid (useradd -o -u),
// and such a line can come before the site's own; the step's account is the
// one the product keeps a view folder for. When none or more than one is,
// the answer says why (the step is never left out without a word).
func TestAStepsAccountIsTheSiteAccountNotTheFirstLineWithItsUid(t *testing.T) {
	base := t.TempDir()
	oldRoot, oldSrc := accountViewRoot, accountViewPasswdSrc
	t.Cleanup(func() { accountViewRoot, accountViewPasswdSrc = oldRoot, oldSrc })
	accountViewRoot = filepath.Join(base, "views")
	accountViewPasswdSrc = filepath.Join(base, "passwd")
	if err := os.WriteFile(accountViewPasswdSrc, []byte("root:x:0:0:root:/root:/bin/bash\n"+
		"shopftp1:x:5001:5001::/var/www/shop:/usr/sbin/nologin\n"+
		"shop:x:5001:5001::/var/www/shop:/bin/sh\n"+
		"other:x:5002:5002::/var/www/other:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(accountViewRoot, "shop"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, why := accountViewAccountOf(5001); got != "shop" {
		t.Fatalf("uid 5001 is %q (%s), want the site's account shop, not the login on the first line", got, why)
	}
	if got, why := accountViewAccountOf(5002); got != "" || !strings.Contains(why, "other") {
		t.Fatalf("an account without a view folder: %q, %q", got, why)
	}
	if got, why := accountViewAccountOf(5009); got != "" || why == "" {
		t.Fatalf("a uid nobody has: %q, %q", got, why)
	}
	if err := os.MkdirAll(filepath.Join(accountViewRoot, "shopftp1"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, why := accountViewAccountOf(5001); got != "" || !strings.Contains(why, "more than one") {
		t.Fatalf("two view folders for one uid: %q, %q", got, why)
	}
}
