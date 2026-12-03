package sitesandbox

import (
	"strings"
	"testing"
)

// R3a second fix round (N-B1, item 8): the sandbox proof of a site's own PHP
// service expects the unit's new lines - the publish step after the start and
// the unpublish step at every stop - and asks systemd for the properties
// that hold them (the first fix round's step after the start was expected
// but never asked for). alpha.157 seventh fix round (the lab's finding, 4 Dec
// 2026): the unit has no RuntimeDirectory= any more; the proof expects the
// site's socket folder as the one writable path (ReadWritePaths=, with the
// "-" in either printed form: the lab confirms which one systemd 255 and 257
// show) and the prepare step before the start, beside the mail block's step.
func TestTheProofOfASitesOwnPHPServiceExpectsThePublishingLines(t *testing.T) {
	shown := map[string]bool{}
	for _, name := range ShowProperties() {
		shown[name] = true
	}
	for _, name := range []string{"ExecStartPre", "ExecStartPost", "ExecStopPost", "ReadWritePaths"} {
		if !shown[name] {
			t.Errorf("the proof does not ask systemd for %s", name)
		}
	}
	if shown["RuntimeDirectory"] {
		t.Error("the proof still asks for RuntimeDirectory, which the unit no longer has")
	}
	prepare := "argv[]=" + SiteHelperPath + " php-socket-prepare --site=12"
	unpublish := "argv[]=" + SiteHelperPath + " php-socket-unpublish --site=12"
	for _, egress := range []bool{true, false} {
		caps := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: egress}
		p := Profile{Kind: KindPHP, Unit: "celikphp-12.service", User: "shop_example_com", Group: "shop_example_com",
			AppDir: "/var/www/celikpanel/subscriptions/3/sites/7", SiteID: 12, InSlice: true, Level: Assess(caps).Level}
		e := Expected(p, caps, p.Unit)
		if _, ok := e["RuntimeDirectory"]; ok {
			t.Fatalf("egress %v: RuntimeDirectory is still expected", egress)
		}
		if got := e["ReadWritePaths"]; strings.Join(got.Either, " ") != "-/run/celikphp/12 /run/celikphp/12" || got.Contains {
			t.Fatalf("egress %v: ReadWritePaths %+v", egress, got)
		}
		for name, want := range map[string]string{"ExecStopPost": unpublish, "ExecStartPre": prepare} {
			got := e[name]
			parts := append([]string{got.Value}, got.Also...)
			if !got.Contains || !strings.Contains(strings.Join(parts, "\n"), want) {
				t.Fatalf("egress %v: %s %+v", egress, name, got)
			}
		}
		if egress {
			stop, start := e["ExecStopPost"], e["ExecStartPre"]
			if !strings.Contains(strings.Join(append([]string{stop.Value}, stop.Also...), "\n"), "egress-remove --unit=celikphp-12.service") ||
				!strings.Contains(strings.Join(append([]string{start.Value}, start.Also...), "\n"), "egress-add --unit=celikphp-12.service") {
				t.Fatalf("the egress lines' expectations were replaced: %+v %+v", stop, start)
			}
		}
		// A show of the unit as rendered: every value, both Exec lines.
		show := func(change map[string]string) string {
			text := ""
			for name, want := range e {
				if name == "ControlGroup" {
					continue
				}
				value := want.Value
				switch {
				case len(want.Either) > 0:
					value = want.Either[0]
				case want.Contains:
					value = "{ path=/x ; " + strings.Join(append([]string{want.Value}, want.Also...), " ; } { path=/x ; ") + " ; }"
				}
				if changed, ok := change[name]; ok {
					value = changed
				}
				text += name + "=" + value + "\n"
			}
			return text + "ControlGroup=" + AllowedControlGroups(12, p.Unit)[0] + "\n"
		}
		prove := func(change map[string]string) ProofResult {
			return Prove(ProofInput{Unit: p.Unit, Profile: p, Caps: caps, Show: show(change),
				SetElements: []string{strings.TrimPrefix(AllowedControlGroups(12, p.Unit)[0], "/")},
				OutputChain: "chain output {\n\ttcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter reject\n}\n"})
		}
		// Both printed forms of the "-" pass (the lab confirms which one).
		for _, form := range []string{"-/run/celikphp/12", "/run/celikphp/12"} {
			if r := prove(map[string]string{"ReadWritePaths": form}); !r.OK {
				t.Fatalf("egress %v: ReadWritePaths=%s refused: %+v", egress, form, r)
			}
		}
		// Refused: a unit without the unpublish line, without the prepare
		// step, without the writable folder, or with another or a wider one.
		for _, c := range []struct {
			name, property, value string
		}{
			{"no unpublish line", "ExecStopPost", "{ path=/x ; argv[]=/x ; }"},
			{"no prepare step", "ExecStartPre", "{ path=/x ; argv[]=/x ; }"},
			{"no writable folder", "ReadWritePaths", ""},
			{"another site's folder", "ReadWritePaths", "-/run/celikphp/13"},
			{"a wider writable folder", "ReadWritePaths", "-/run/celikphp"},
			{"a second writable path", "ReadWritePaths", "-/run/celikphp/12 /var/www"},
		} {
			if r := prove(map[string]string{c.property: c.value}); r.OK || !strings.Contains(r.Detail, c.property) {
				t.Fatalf("egress %v: %s was not refused at %s: %+v", egress, c.name, c.property, r)
			}
		}
	}
	if PHPSocketFolder(12) != "/run/celikphp/12" || len(PHPSocketPrepareArgs(12)) != 2 || len(PHPSocketUnpublishArgs(12)) != 2 {
		t.Fatal("names moved")
	}
}
