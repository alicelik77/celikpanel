package sitesandbox

import (
	"strings"
	"testing"
)

// TestEverySiteUnitHidesTheSandboxRoot (R4c, 17 December 2026): the one
// hidden-paths list names the sandbox helper's root with its "-", so every
// kind that runs a site's code or a step (and a scheduled task) unmounts, in
// its own view at its start, the binds of the other units that run then; a
// unit's own bind source lies below that root, which systemd resolves on the
// host's tree (the R4c2 experiment). The database tool's own list does not
// change.
func TestEverySiteUnitHidesTheSandboxRoot(t *testing.T) {
	if MountRoot != "/run/celikpanel-sandbox" {
		t.Fatalf("the sandbox root moved: %s", MountRoot)
	}
	hidden := func(line string) bool {
		for _, w := range strings.Fields(strings.TrimPrefix(line, "InaccessiblePaths=")) {
			if w == "-"+MountRoot {
				return true
			}
		}
		return false
	}
	if !hidden(SiteHiddenPathsLine()) {
		t.Fatalf("the one list does not hide %s: %s", MountRoot, SiteHiddenPathsLine())
	}
	if words := strings.Fields(SiteHiddenPathsLine()); words[len(words)-1] != "-"+LoginJailsHidden {
		t.Fatalf("the logins' folders are no longer the last word: %s", words[len(words)-1])
	}
	for _, socket := range []bool{false, true} {
		task := TaskDirectives("shop_example_com", socket)
		found := false
		for _, l := range task {
			found = found || (strings.HasPrefix(l, "InaccessiblePaths=") && hidden(l))
		}
		if !found {
			t.Fatalf("a task does not hide %s: %q", MountRoot, task)
		}
	}
	for _, version := range []int{249, 252, 255, 257} {
		c := Caps{SystemdVersion: version, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
		for _, kind := range []Kind{KindProgram, KindPython, KindServiceApp, KindNode, KindPHP} {
			p := programProfile()
			if kind == KindPHP {
				p = phpKindProfile()
			}
			p.Kind = kind
			if kind == KindNode {
				p.Port = 3000
			}
			p.Level = Assess(c).Level
			for _, transient := range []bool{false, true} {
				lines, err := render(p, c, transient)
				if err != nil {
					t.Fatalf("%v %d: %v", kind, version, err)
				}
				bind, hides := "", false
				for _, l := range lines {
					if strings.HasPrefix(l, "BindPaths=") {
						bind = l
					}
					if strings.HasPrefix(l, "InaccessiblePaths=") {
						hides = hidden(l)
					}
				}
				if !hides || !strings.HasPrefix(bind, "BindPaths="+MountRoot+"/") {
					t.Fatalf("%v %d transient=%v: hides the root %v, own bind %q", kind, version, transient, hides, bind)
				}
			}
		}
	}
	for _, l := range dbmLines(t, fullCaps(257), DBManagerNetwork{}) {
		if strings.HasPrefix(l, "InaccessiblePaths=") && hidden(l) {
			t.Fatalf("the database tool's own list changed: %s", l)
		}
	}
}

// TestTheSiteViewStepGivesAlpha170UnitsTheSandboxRoot (R4c): the R4b forms of
// this branch were never published, so the forms the step recognises are
// alpha.170's, unchanged, and (H1) beta.1's and beta.2's, which carry the
// root; what it writes is this release's line with the root.
func TestTheSiteViewStepGivesAlpha170UnitsTheSandboxRoot(t *testing.T) {
	for _, published := range publishedHiddenLines {
		if names := strings.Contains(published.Line, MountRoot); names != (published.Releases[0] != "v0.1.0-alpha.170") {
			t.Fatalf("%v: names the root %v: %s", published.Releases, names, published.Line)
		}
	}
	for _, php := range []bool{false, true} {
		next, changed, err := SiteViewForm(alpha170Body(php))
		if err != nil || !changed || !strings.Contains(next, "\n"+SiteHiddenPathsLine()+"\n") ||
			!strings.Contains(next, "-"+MountRoot+" ") {
			t.Fatalf("php=%v: changed %v err %v:\n%s", php, changed, err, next)
		}
		if again, changed, err := SiteViewForm(next); err != nil || changed || again != next {
			t.Fatalf("php=%v: a second pass changed it (%v, %v)", php, changed, err)
		}
	}
}
