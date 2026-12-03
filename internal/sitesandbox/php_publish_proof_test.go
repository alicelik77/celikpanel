package sitesandbox

import (
	"strings"
	"testing"
)

// R3a second fix round (N-B1, item 8): the sandbox proof of a site's own PHP
// service expects the unit's new lines - the account's runtime folder below
// root's, the publish step after the start and the unpublish step at every
// stop - and asks systemd for the properties that hold them (the first fix
// round's step after the start was expected but never asked for).
func TestTheProofOfASitesOwnPHPServiceExpectsThePublishingLines(t *testing.T) {
	shown := map[string]bool{}
	for _, name := range ShowProperties() {
		shown[name] = true
	}
	for _, name := range []string{"ExecStartPost", "ExecStopPost", "RuntimeDirectory"} {
		if !shown[name] {
			t.Errorf("the proof does not ask systemd for %s", name)
		}
	}
	unpublish := "argv[]=" + SiteHelperPath + " php-socket-unpublish --site=12"
	for _, egress := range []bool{true, false} {
		caps := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: egress}
		p := Profile{Kind: KindPHP, Unit: "celikphp-12.service", User: "shop_example_com", Group: "shop_example_com",
			AppDir: "/var/www/celikpanel/subscriptions/3/sites/7", SiteID: 12, InSlice: true, Level: Assess(caps).Level}
		e := Expected(p, caps, p.Unit)
		if got := e["RuntimeDirectory"]; got.Value != "celikphp/12/fpm" || got.Contains {
			t.Fatalf("egress %v: RuntimeDirectory %+v", egress, got)
		}
		stop := e["ExecStopPost"]
		parts := append([]string{stop.Value}, stop.Also...)
		if !stop.Contains || !strings.Contains(strings.Join(parts, "\n"), unpublish) {
			t.Fatalf("egress %v: ExecStopPost %+v", egress, stop)
		}
		if egress && !strings.Contains(strings.Join(parts, "\n"), "egress-remove --unit=celikphp-12.service") {
			t.Fatalf("the egress line's expectation was replaced: %+v", stop)
		}
		// Prove refuses a unit without the unpublish line.
		show := ""
		for name, want := range e {
			if name == "ControlGroup" {
				continue
			}
			value := want.Value
			if name == "ExecStopPost" {
				value = "{ path=/x ; argv[]=/x ; }"
			}
			show += name + "=" + value + "\n"
		}
		show += "ControlGroup=" + AllowedControlGroups(12, p.Unit)[0] + "\n"
		result := Prove(ProofInput{Unit: p.Unit, Profile: p, Caps: caps, Show: show})
		if result.OK || !strings.Contains(result.Detail, "ExecStopPost") {
			t.Fatalf("egress %v: a unit without the unpublish line was not refused at it: %+v", egress, result)
		}
	}
	if PHPRuntimeDirectory(12) != "celikphp/12/"+PHPListenFolder || len(PHPSocketUnpublishArgs(12)) != 2 {
		t.Fatal("names moved")
	}
}
