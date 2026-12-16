package sitesandbox

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hiddenLine is the one InaccessiblePaths= line of rendered lines ("" when
// there is none; a second one fails the test).
func hiddenLine(t *testing.T, name string, lines []string) string {
	t.Helper()
	found := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "InaccessiblePaths=") {
			if found != "" {
				t.Fatalf("%s: two InaccessiblePaths= lines", name)
			}
			found = l
		}
	}
	return found
}

// siteKindProfiles are a profile of every kind that runs a site's code with
// the site's account: an uploaded program, a Python app, a service app, a
// Node.js site and a site's own PHP service.
func siteKindProfiles() map[string]Profile {
	out := map[string]Profile{"program": programProfile(), "php": phpKindProfile()}
	for _, kind := range []Kind{KindPython, KindServiceApp, KindNode} {
		p := programProfile()
		p.Kind = kind
		if kind == KindNode {
			p.Port = 3000
		}
		out[string(kind)] = p
	}
	return out
}

// TestEveryKindThatRunsASiteHidesTheLoginsFolders (13 Dec 2026): every kind
// that runs a site's code or a step with the site's account, in the unit file
// and in the transient form (a build, an install, a tool step), on every
// supported systemd, with and without the BPF framework and cgroup v2, hides
// the additional logins' closed-in folders as the LAST word of its one
// InaccessiblePaths= line, with the "-" of a path that may be missing; the
// proof expects it.
func TestEveryKindThatRunsASiteHidesTheLoginsFolders(t *testing.T) {
	want := " -" + LoginJailsHidden
	for _, version := range []int{249, 252, 255, 256, 257, 258, 262} {
		for _, bpf := range []bool{false, true} {
			for _, cgroup := range []bool{false, true} {
				c := Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: cgroup, NFTSocketCgroup: true}
				for name, p := range siteKindProfiles() {
					p.Level = Assess(c).Level
					for _, transient := range []bool{false, true} {
						lines, err := render(p, c, transient)
						if err != nil {
							t.Fatalf("%s %d: %v", name, version, err)
						}
						line := hiddenLine(t, name, lines)
						if !strings.HasSuffix(line, want) || strings.Count(line, LoginJailsHidden) != 1 {
							t.Errorf("%s %d bpf=%v cgroup=%v transient=%v: %q does not end with %q", name, version, bpf, cgroup, transient, line, want)
						}
					}
					e, ok := Expected(p, c, p.Unit)["InaccessiblePaths"]
					if !ok || !e.Contains || e.Value != LoginJailsHidden {
						t.Errorf("%s %d: the proof does not expect the logins' folders hidden: %+v", name, version, e)
					}
				}
				s := toolStepFor(c)
				lines, err := ToolDirectives(s, c)
				if err != nil {
					t.Fatalf("tool step %d: %v", version, err)
				}
				if line := hiddenLine(t, "tool step", lines); !strings.HasSuffix(line, want) {
					t.Errorf("tool step %d: %q", version, line)
				}
			}
		}
	}
	// The PHP kind's line is the one list of every site kind (R4b): the
	// family's, the names' places (the bus among them), then the logins' folders.
	lines, _ := Directives(phpKindProfile(), fullCaps(257))
	if got := hiddenLine(t, "php", lines); got != "InaccessiblePaths="+withOptional(InaccessiblePaths)+" "+withOptional(NameHiddenPaths)+want {
		t.Errorf("php: %q", got)
	}
	// The family's list itself is unchanged: the database tool's list is
	// built from it and must not change with this round.
	for _, p := range InaccessiblePaths {
		if p == LoginJailsHidden {
			t.Fatal("LoginJailsHidden is in the family's list, so the database tool's kind would get it")
		}
	}
}

// familyRender is how one unit of a family of ValidUnitName is rendered: a
// kind's unit file or transient form, a tool step, or a scheduled task.
type familyRender struct {
	kind      Kind
	transient bool
	tool      bool
	task      bool
}

// unitFamilyRenders names, for every family of units that runs a site's code
// or a step with the site's account, how its sandbox lines are rendered.
// TestEveryUnitFamilyThatRunsASitesCodeHidesTheLoginsFolders refuses a family
// of ValidUnitName or a kind of this package missing here.
var unitFamilyRenders = map[string][]familyRender{
	"celiksvc":     {{kind: KindServiceApp}},
	"celiksvcinst": {{kind: KindServiceApp, transient: true}},
	"celikrt":      {{kind: KindProgram}, {kind: KindPython}},
	"celikrtbuild": {{kind: KindPython, transient: true}},
	"celikapp":     {{kind: KindNode}},
	"celikappinst": {{kind: KindNode, transient: true}},
	"celikgit":     {{kind: KindNode, transient: true}},
	"celikphp":     {{kind: KindPHP}},
	"celiktool":    {{tool: true}},
	"celikcron":    {{task: true}},
}

// TestEveryUnitFamilyThatRunsASitesCodeHidesTheLoginsFolders (lab fix round,
// 15 December 2026, P9/F8: a site's scheduled task listed its logins' folders,
// while the test above named only the kinds of this package): the families are
// read from the sandbox's own list of unit names (ValidUnitName) and the kinds
// from this package's source, so a family or a kind that is added without
// being named in unitFamilyRenders fails here, and every family's unit, a
// scheduled task's included, ends its one InaccessiblePaths= line with the
// logins' folders.
func TestEveryUnitFamilyThatRunsASitesCodeHidesTheLoginsFolders(t *testing.T) {
	families := map[string]bool{}
	for _, f := range regexp.MustCompile(`celik[a-z]+`).FindAllString(unitNamePattern.String(), -1) {
		families[f] = true
	}
	if len(families) < 10 {
		t.Fatalf("the unit names' families could not be read: %v", families)
	}
	for f := range families {
		if _, ok := unitFamilyRenders[f]; !ok {
			t.Errorf("the family %s- runs a site's code and is not checked for the logins' folders", f)
		}
	}
	named := map[Kind]bool{}
	for f, renders := range unitFamilyRenders {
		if !families[f] {
			t.Errorf("%s is not a family of ValidUnitName", f)
		}
		for _, r := range renders {
			named[r.kind] = true
		}
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	kinds := 0
	constant := regexp.MustCompile(`(?m)^\s*(?:const\s+)?Kind[A-Za-z]*\s+Kind\s*=\s*"([a-z_]+)"`)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range constant.FindAllStringSubmatch(string(raw), -1) {
			kinds++
			if k := Kind(m[1]); k != KindDBManager && !named[k] {
				t.Errorf("the kind %s runs a site's code and no family of it is checked for the logins' folders", k)
			}
		}
	}
	if kinds < 6 {
		t.Fatalf("the kinds could not be read from the source (%d)", kinds)
	}
	want := "-" + LoginJailsHidden
	for _, version := range []int{249, 252, 255, 256, 257, 258, 262} {
		for _, bpf := range []bool{false, true} {
			for _, cgroup := range []bool{false, true} {
				c := Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: cgroup, NFTSocketCgroup: true}
				for f, renders := range unitFamilyRenders {
					for _, r := range renders {
						var lines []string
						var err error
						switch {
						case r.task:
							lines = TaskDirectives("shop_example_test", bpf && cgroup)
						case r.tool:
							lines, err = ToolDirectives(toolStepFor(c), c)
						default:
							p := programProfile()
							if r.kind == KindPHP {
								p = phpKindProfile()
							}
							p.Kind = r.kind
							if r.kind == KindNode {
								p.Port = 3000
							}
							if r.kind != KindPHP {
								p.Unit = f + "-5.service"
							}
							p.Level = Assess(c).Level
							lines, err = render(p, c, r.transient)
						}
						if err != nil {
							t.Fatalf("%s %+v %d: %v", f, r, version, err)
						}
						line := hiddenLine(t, f, lines)
						_, value, _ := strings.Cut(line, "=")
						words := strings.Fields(value)
						if len(words) == 0 || words[len(words)-1] != want || strings.Count(line, LoginJailsHidden) != 1 {
							t.Errorf("%s %+v %d bpf=%v cgroup=%v: %q does not end with %q", f, r, version, bpf, cgroup, line, want)
						}
					}
				}
			}
		}
	}
}

// TestTheDatabaseToolsKindDoesNotHideTheLoginsFoldersItsAccountIsInNoSitesGroup
// (13 Dec 2026): the database tool's instance runs as a dynamic account of its
// own, which is in no site's group, so the logins' closed-in folders (root:<site
// group> 0750) are closed to it anyway; its hidden list is its own (§D.2 of
// docs/DBMANAGER-JOIN-DESIGN.md) and is not changed by this round, nor are the
// properties its reader asks systemd for or the expectations it compares.
func TestTheDatabaseToolsKindDoesNotHideTheLoginsFoldersItsAccountIsInNoSitesGroup(t *testing.T) {
	for _, n := range []DBManagerNetwork{{}, {PostgreSQL: true}, {PostgreSQL: true, AddressRules: true}} {
		lines := dbmLines(t, fullCaps(257), n)
		if line := hiddenLine(t, "dbmanager", lines); strings.Contains(line, LoginJailsHidden) {
			t.Fatalf("the database tool's kind hides the logins' folders: %q", line)
		}
		if _, ok := DBManagerExpected(fullCaps(257), 2, dbmTestMemory, n, 7)["InaccessiblePaths"]; ok {
			t.Fatal("the database tool's proof expects InaccessiblePaths=")
		}
	}
	for _, name := range DBManagerShowProperties() {
		if name == "InaccessiblePaths" {
			t.Fatal("the database tool's reader asks systemd for InaccessiblePaths, which it does not compare")
		}
	}
}

// TestTheProofRefusesARunningUnitWithoutTheLoginsHiddenPath (13 Dec 2026), in
// the manner of the address block: a running unit whose systemd view does not
// name the path is refused by name; with the "-" or without it, it passes.
// No reader relaxes it: every unit this release renders names it.
func TestTheProofRefusesARunningUnitWithoutTheLoginsHiddenPath(t *testing.T) {
	// No SMTP block on this host, so the proof ends with the properties.
	c := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}
	for name, p := range siteKindProfiles() {
		show := func(hidden string) string {
			var out []string
			for prop, want := range Expected(p, c, p.Unit) {
				value := want.Value
				if len(want.Either) > 0 {
					value = want.Either[0]
				}
				if prop == "InaccessiblePaths" {
					value = hidden
				} else if want.Contains {
					value = "x " + value
				}
				for _, also := range want.Also {
					value += " " + also
				}
				out = append(out, prop+"="+value)
			}
			return strings.Join(out, "\n")
		}
		in := ProofInput{Unit: p.Unit, Profile: p, Caps: c, Show: show("-/run/celikpanel -/root")}
		got := Prove(in)
		if got.OK || got.Code != ProofProperty || !strings.Contains(got.Detail, "InaccessiblePaths") {
			t.Fatalf("%s: proof = %+v", name, got)
		}
		for _, form := range []string{"-/run/celikpanel -/run/celikpanel-ftp", "/run/celikpanel /run/celikpanel-ftp"} {
			in.Show = show(form)
			if got := Prove(in); !got.OK {
				t.Fatalf("%s: %q refused: %+v", name, form, got)
			}
		}
	}
}
