package sitesandbox

import (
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
// InaccessiblePaths= line (where the Agent's step adds it to a unit written
// before), with the "-" of a path that may be missing; the proof expects it.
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
	// The PHP kind's line is the family's, the bus, then the logins' folders.
	lines, _ := Directives(phpKindProfile(), fullCaps(257))
	if got := hiddenLine(t, "php", lines); got != "InaccessiblePaths="+withOptional(InaccessiblePaths)+" -"+PHPHiddenBus+want {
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
// name the path is refused by name; with the "-" or without it, it passes; a
// reader that says the unit's file was written without it does not refuse it
// for that.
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
		in.Show = show("-/run/celikpanel -/root")
		in.Caps.UnitWithoutLoginJailsHidden = true
		if got := Prove(in); !got.OK {
			t.Fatalf("%s: a unit read without the path was refused: %+v", name, got)
		}
	}
}

// TestHidesLoginJailsReadsBothForms: the path with or without its "-", as a
// whole word only.
func TestHidesLoginJailsReadsBothForms(t *testing.T) {
	for value, want := range map[string]bool{
		"-/run/celikpanel -/run/celikpanel-ftp": true,
		"/run/celikpanel-ftp":                   true,
		"-/run/celikpanel":                      false,
		"-/run/celikpanel-ftp/x":                false,
		"-/run/celikpanel-ftpx":                 false,
		"":                                      false,
	} {
		if got := HidesLoginJails(value); got != want {
			t.Errorf("%q: %v", value, got)
		}
	}
}
