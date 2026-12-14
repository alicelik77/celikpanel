//go:build linux

package sandboxbind

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheHiddenLoginJailsAreTheLoginsRoot (13 Dec 2026): the path every
// sandboxed unit hides is the folder the FTP helper makes the logins' closed-in
// folders in, and the production bind step makes that very folder.
func TestTheHiddenLoginJailsAreTheLoginsRoot(t *testing.T) {
	if sitesandbox.LoginJailsHidden != fileaccess.LoginJailRoot {
		t.Fatalf("the sandbox hides %s, the logins are closed into %s", sitesandbox.LoginJailsHidden, fileaccess.LoginJailRoot)
	}
	if got := ProductionHelper(nil).LoginJailRoot; got != fileaccess.LoginJailRoot {
		t.Fatalf("the bind step makes %q, the logins' folder is %s", got, fileaccess.LoginJailRoot)
	}
	if got := ProductionFTPHelper(nil).JailRoot; got != fileaccess.LoginJailRoot {
		t.Fatalf("the FTP helper's root is %q", got)
	}
}

// TestTheBindStepMakesTheLoginsFolderBeforeTheUnitStarts (13 Dec 2026): the
// bind unit's start makes the logins' folder (root's, 0711, as the FTP helper
// makes it) before the unit's view is built, so the hidden path is never
// skipped as missing; an existing one keeps working and its mode is put back;
// a link or a file in its place is refused and nothing is bound (the unit does
// not start).
func TestTheBindStepMakesTheLoginsFolderBeforeTheUnitStarts(t *testing.T) {
	tr := newTree(t)
	logins := filepath.Join(t.TempDir(), "celikpanel-ftp")
	h := tr.helper(tr.uid)
	h.LoginJailRoot = logins
	if err := h.Start(startReq()); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(logins)
	if err != nil || !fi.IsDir() || fi.Mode().Perm() != LoginJailRootMode {
		t.Fatalf("the logins' folder: %v %v", fi, err)
	}
	target := filepath.Join(tr.mountRoot, "celiksvc-4.service", "app")
	if tr.mounter.bound[target] != tr.app {
		t.Fatalf("not bound: %v", tr.mounter.bound)
	}
	// A login's folder made meanwhile is left as it is; the mode comes back.
	if err := os.Mkdir(filepath.Join(logins, "anna-uploads"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(logins, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(startReq()); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(logins); fi.Mode().Perm() != LoginJailRootMode {
		t.Fatalf("mode %v", fi.Mode())
	}
	if _, err := os.Lstat(filepath.Join(logins, "anna-uploads")); err != nil {
		t.Fatalf("a login's folder was touched: %v", err)
	}
	// The FTP helper accepts the folder the bind step made (and the other way
	// round: either may come first).
	ftp := FTPHelper{JailRoot: logins, RootUID: tr.uid}
	if err := ftp.jailDir(logins, LoginJailRootMode, uint32(os.Getgid())); err != nil {
		t.Fatalf("the FTP helper refuses the bind step's folder: %v", err)
	}

	for name, put := range map[string]func(string) error{
		"link": func(p string) error { return os.Symlink(tr.app, p) },
		"file": func(p string) error { return os.WriteFile(p, nil, 0o600) },
	} {
		tr := newTree(t)
		h := tr.helper(tr.uid)
		h.LoginJailRoot = filepath.Join(t.TempDir(), "celikpanel-ftp")
		if err := put(h.LoginJailRoot); err != nil {
			t.Fatal(err)
		}
		err := h.Start(startReq())
		if err == nil {
			t.Fatalf("%s: the unit was let start with something else in the logins' folder's place", name)
		}
		// Review A-M9: the refusal is typed, so the unit's journal says the
		// reason and the administrator's action.
		if r, ok := AsRefusal(err); !ok || r.Code != CodeLoginsFolder || r.Path != h.LoginJailRoot {
			t.Fatalf("%s: refusal %v is not the logins' folder's", name, err)
		}
		if len(tr.mounter.bound) != 0 {
			t.Fatalf("%s: bound %v", name, tr.mounter.bound)
		}
	}

	// The last files fix round: the journal's action says what is true. The
	// administrator removes what is in the folder's place; starting a unit
	// makes the folder; every site's units that did not start are started
	// again (not only this one), and the one command that lists them is named.
	// English and Turkish.
	words := strings.Join(refusalGuidance(CodeLoginsFolder), "\n")
	for _, want := range []string{
		"the administrator removes what is in the place of that folder",
		"starting a unit again makes the folder",
		"no sandboxed unit of any site starts, not only this one",
		"every unit that did not start is started again",
		"systemctl list-units --failed 'celikpanel-sandbox@*' 'celikpanel-sitebind@*'",
		"systemctl start <the name after @>.service",
		"yönetici o klasörün yerinde duranı",
		"bir birimi yeniden başlatmak klasörü yeniden yapar",
		"yalnız bu birim değil, hiçbir sitenin korumalı birimi başlamaz",
		"sonra başlamayan her birim yeniden başlatılır",
		"systemctl start <@ işaretinden sonraki ad>.service",
	} {
		if !strings.Contains(words, want) {
			t.Errorf("the logins' folder's journal words lack %q:\n%s", want, words)
		}
	}
	for _, untrue := range []string{"the logins' units make the folder again", "Then start this unit again", "girişlerin birimleri klasörü yeniden yapar"} {
		if strings.Contains(words, untrue) {
			t.Errorf("the journal words still say %q", untrue)
		}
	}
	if strings.Count(words, "systemctl list-units --failed") != 2 {
		t.Errorf("the command that lists the units that did not start is not in both languages:\n%s", words)
	}

	// Without a path (tests, a caller that does not set it) nothing is made.
	tr2 := newTree(t)
	if err := tr2.helper(tr2.uid).Start(startReq()); err != nil {
		t.Fatal(err)
	}
}
