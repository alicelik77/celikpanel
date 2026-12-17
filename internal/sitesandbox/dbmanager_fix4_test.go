package sitesandbox

import (
	"reflect"
	"strings"
	"testing"
)

// Fix round 4 of the database tool's door (12 December 2026, after the
// second real-system step): the dbmanager kind denies @privileged,
// @resources and @clock as the tool's release does in its own unit; no other
// kind changes (docs/DBMANAGER-JOIN-DESIGN.md §D.2).

// filterLines are a render's SystemCallFilter= lines, in order.
func filterLines(lines []string) []string {
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "SystemCallFilter=") {
			out = append(out, line)
		}
	}
	return out
}

func TestOnlyTheDBManagerKindDeniesTheReleasesGroups(t *testing.T) {
	family := []string{"SystemCallFilter=@system-service", "SystemCallFilter=" + SyscallDeny}
	for _, version := range transientSystemdVersions {
		for _, caps := range []Caps{fullCaps(version), {SystemdVersion: version, CgroupV2: true, NFTSocketCgroup: true}} {
			// Every other kind, in both forms, keeps exactly the family's two
			// lines and names none of the three groups. R5a (17 December
			// 2026): a site's kinds add the io_uring line after them.
			for _, kind := range []Kind{KindServiceApp, KindPython, KindProgram, KindNode, KindPHP} {
				p := setgidKindProfile(kind, caps)
				for form, render := range map[string]func(Profile, Caps) ([]string, error){"unit": Directives, "transient": TransientDirectives} {
					lines, err := render(p, caps)
					if err != nil {
						t.Fatalf("%d %s %s: %v", version, kind, form, err)
					}
					if got := filterLines(lines); !reflect.DeepEqual(got, append(append([]string{}, family...), NoIOURingLine)) {
						t.Fatalf("%d %s %s: the filter lines changed: %q", version, kind, form, got)
					}
					for _, line := range lines {
						for _, group := range []string{"@privileged", "@resources", "@clock"} {
							if strings.Contains(line, group) {
								t.Fatalf("%d %s %s: %q names %s", version, kind, form, line, group)
							}
						}
					}
				}
			}
			// The dbmanager kind: the family's two lines, then its own, for
			// every engine set; and the rest of the render is what it was
			// before (the render without the one line has the family's
			// filter only).
			for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
				lines := dbmLines(t, caps, n)
				own := "SystemCallFilter=" + DBManagerSyscallDeny
				if got := filterLines(lines); !reflect.DeepEqual(got, append(append([]string{}, family...), own)) {
					t.Fatalf("%d %+v: the tool's filter lines: %q", version, n, got)
				}
				at := -1
				for i, line := range lines {
					if line == own {
						at = i
					}
				}
				if at < 1 || lines[at-1] != family[1] || lines[at+1] != "SystemCallErrorNumber=EPERM" {
					t.Fatalf("%d %+v: the tool's own line is not right after the family's: %q", version, n, lines)
				}
			}
		}
	}
	if DBManagerSyscallDeny != "~@privileged @resources @clock" {
		t.Fatalf("the tool's deny line: %q", DBManagerSyscallDeny)
	}
}

// The service template carries the line once, among the generated lines, and
// the socket templates and the slice carry none.
func TestTheToolsTemplateCarriesTheLineOnce(t *testing.T) {
	text, err := DBManagerServiceText(fullCaps(257), 2, dbmTestMemory, dbmPGRulesEnforce)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(text, "SystemCallFilter=~@privileged @resources @clock\n") != 1 {
		t.Fatalf("the service template:\n%s", text)
	}
	generated := strings.Index(text, "# --- generated:")
	if generated < 0 || strings.Index(text, "SystemCallFilter=~@privileged") < generated {
		t.Fatal("the line is not among the generated lines")
	}
	for _, which := range []string{"http", "control"} {
		socket, err := DBManagerSocketText(which)
		if err != nil || strings.Contains(socket, "SystemCallFilter") {
			t.Fatalf("%s socket: %v", which, err)
		}
	}
	slice, err := DBManagerSliceText(2048, 256)
	if err != nil || strings.Contains(slice, "SystemCallFilter") {
		t.Fatalf("slice: %v", err)
	}
}
