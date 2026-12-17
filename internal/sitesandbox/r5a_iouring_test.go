package sitesandbox

import (
	"strings"
	"testing"
)

// (R5a) The refused calls and the answer, written out here: the step's filter
// (internal/sandboxbind) refuses the same names by number and answers EPERM.
func TestTheIOURingLineIsWrittenOut(t *testing.T) {
	if NoIOURingLine != "SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register" {
		t.Fatalf("the line %q", NoIOURingLine)
	}
	if DeniedCallErrorNumber != "EPERM" {
		t.Fatalf("the answer %q", DeniedCallErrorNumber)
	}
}

// (R5a) Every kind that runs a site's code, in the unit file and in the
// transient form (a build, an install, a tool step), on every supported
// systemd, carries the io_uring line once, right after the family's call deny
// line and before SystemCallErrorNumber=EPERM; the database tool's instance
// keeps its own lines without it.
func TestEveryKindThatRunsASiteRefusesIOURing(t *testing.T) {
	deny := "SystemCallFilter=" + SyscallDeny
	check := func(name string, lines []string, want bool) {
		t.Helper()
		at, count := -1, 0
		for i, l := range lines {
			if l == NoIOURingLine {
				at, count = i, count+1
			}
			if strings.Contains(l, "io_uring") && l != NoIOURingLine {
				t.Errorf("%s: another io_uring line %q", name, l)
			}
		}
		if !want {
			if count != 0 {
				t.Errorf("%s: the database tool's instance was given the io_uring line", name)
			}
			return
		}
		if count != 1 || at < 1 || lines[at-1] != deny || at+1 >= len(lines) || lines[at+1] != "SystemCallErrorNumber=EPERM" {
			t.Errorf("%s: the io_uring line %d times at %d in %q", name, count, at, lines)
		}
	}
	for _, version := range []int{249, 252, 255, 257, 262} {
		for _, bpf := range []bool{false, true} {
			c := Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: true}
			for name, p := range siteKindProfiles() {
				p.Level = Assess(c).Level
				for _, transient := range []bool{false, true} {
					lines, err := render(p, c, transient)
					if err != nil {
						t.Fatalf("%s %d: %v", name, version, err)
					}
					check(name, lines, true)
				}
			}
			lines, err := ToolDirectives(toolStepFor(c), c)
			if err != nil {
				t.Fatalf("tool %d: %v", version, err)
			}
			check("tool step", lines, true)
		}
	}
	for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
		check("dbmanager", dbmLines(t, Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}, n), false)
	}
}

// (R5a) A unit a build of this branch wrote (the view already in place, no
// io_uring line) gets the one line right after the deny line and nothing
// else; a second pass changes nothing.
func TestTheSiteViewFormAddsTheIOURingLineToAViewedUnit(t *testing.T) {
	for _, php := range []bool{false, true} {
		viewed, _, err := SiteViewForm(alpha170Body(php))
		if err != nil {
			t.Fatal(err)
		}
		before := strings.Replace(viewed, NoIOURingLine+"\n", "", 1)
		if before == viewed {
			t.Fatalf("php=%v: the view form has no io_uring line", php)
		}
		next, changed, err := SiteViewForm(before)
		if err != nil || !changed || next != viewed {
			t.Fatalf("php=%v: %v %v\n%s\n--- want\n%s", php, changed, err, next, viewed)
		}
		if again, changed, err := SiteViewForm(next); err != nil || changed || again != next {
			t.Fatalf("php=%v: a second pass changed it: %v %v", php, changed, err)
		}
	}
}
