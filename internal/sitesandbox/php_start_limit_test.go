package sitesandbox

import (
	"reflect"
	"strings"
	"testing"
)

// R3a third fix round (S1): a site's own PHP service has its own start limit,
// ten starts in ten minutes, and the sandbox proof asks systemd for it. Every
// other kind keeps UnitDirectives' five in five minutes, and the PHP tool step
// (a transient unit with the PHP service's sandbox) has no start limit line.
func TestASitesOwnPHPServiceHasItsOwnStartLimitAndTheOtherKindsKeepTheirs(t *testing.T) {
	if got := PHPUnitDirectives(); !reflect.DeepEqual(got, []string{"StartLimitIntervalSec=600", "StartLimitBurst=10"}) {
		t.Fatalf("the PHP service's start limit: %q", got)
	}
	if got := UnitDirectives(); !reflect.DeepEqual(got, []string{"StartLimitIntervalSec=300", "StartLimitBurst=5"}) {
		t.Fatalf("the other kinds' start limit moved: %q", got)
	}
	caps := fullCaps(257)
	tool, err := ToolDirectives(toolStepFor(caps), caps)
	if err != nil {
		t.Fatal(err)
	}
	if joined := strings.Join(tool, "\n"); strings.Contains(joined, "StartLimit") {
		t.Fatalf("the tool step took a start limit line:\n%s", joined)
	}

	shown := map[string]bool{}
	for _, name := range ShowProperties() {
		shown[name] = true
	}
	if !shown["StartLimitIntervalUSec"] || !shown["StartLimitBurst"] {
		t.Fatal("the proof does not ask systemd for the start limit")
	}
	php := Profile{Kind: KindPHP, Unit: "celikphp-12.service", User: "shop_example_com", Group: "shop_example_com",
		AppDir: "/var/www/celikpanel/subscriptions/3/sites/7", SiteID: 12, InSlice: true, Level: Assess(caps).Level}
	e := Expected(php, caps, php.Unit)
	if !reflect.DeepEqual(e["StartLimitIntervalUSec"], Expectation{Value: "10min"}) || !reflect.DeepEqual(e["StartLimitBurst"], Expectation{Value: "10"}) {
		t.Fatalf("the proof's start limit: %+v %+v", e["StartLimitIntervalUSec"], e["StartLimitBurst"])
	}
	for _, kind := range []Kind{KindProgram, KindPython, KindServiceApp, KindNode} {
		other := php
		other.Kind, other.Unit = kind, "celikrt-990001.service"
		other.Port = 30990
		for name := range Expected(other, caps, other.Unit) {
			if strings.HasPrefix(name, "StartLimit") {
				t.Fatalf("%s: the proof expects %s", kind, name)
			}
		}
	}

	// A unit written by the earlier text (five in five minutes) is refused at
	// the start limit, the line the proof names.
	show := ""
	for name, want := range e {
		if name == "ControlGroup" {
			continue
		}
		value := want.Value
		if name == "StartLimitIntervalUSec" {
			value = "5min"
		}
		if want.Contains {
			value = strings.Join(append([]string{want.Value}, want.Also...), " ; ")
		}
		if len(want.Either) > 0 {
			// alpha.157 seventh fix round: ReadWritePaths= in one of its
			// accepted printed forms.
			value = want.Either[0]
		}
		show += name + "=" + value + "\n"
	}
	show += "ControlGroup=" + AllowedControlGroups(12, php.Unit)[0] + "\n"
	result := Prove(ProofInput{Unit: php.Unit, Profile: php, Caps: caps, Show: show})
	if result.OK || result.Code != ProofProperty || !strings.Contains(result.Detail, "StartLimitIntervalUSec") {
		t.Fatalf("a unit with the earlier start limit was not refused at it: %+v", result)
	}
}
