package sitesandbox

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// Fix round 1 of part D of the database tool's join (11 December 2026).

// TestEgressAnswerKeepsThreeAnswersApart: "holds", "cannot" (no unified
// hierarchy, or nft ran and refused the table, or nft is not installed) and
// "unknown" (the check gave no answer) are three answers; EgressEnforced is
// unchanged by the new field.
func TestEgressAnswerKeepsThreeAnswersApart(t *testing.T) {
	for _, c := range []struct {
		caps   Caps
		answer string
	}{
		{Caps{CgroupV2: true, NFTSocketCgroup: true}, EgressHolds},
		{Caps{CgroupV2: true, NFTSocketCgroup: true, NFTCheckUnanswered: "stale"}, EgressHolds},
		{Caps{NFTSocketCgroup: true}, EgressCannot},
		{Caps{NFTCheckUnanswered: "signal: killed"}, EgressCannot},
		{Caps{CgroupV2: true}, EgressCannot},
		{Caps{CgroupV2: true, NFTCheckUnanswered: "signal: killed"}, EgressUnknown},
	} {
		answer, reason := c.caps.EgressAnswer()
		if answer != c.answer || (answer == EgressHolds) != (reason == "") {
			t.Fatalf("%+v: %s %q", c.caps, answer, reason)
		}
		if c.caps.EgressEnforced() != (answer == EgressHolds) {
			t.Fatalf("%+v: EgressEnforced changed", c.caps)
		}
	}
}

// answerRunner answers nft --check with a given error.
type answerRunner struct {
	fakeRunner
	err error
}

func (r *answerRunner) Run(ctx context.Context, stdin, name string, args ...string) ([]byte, error) {
	if name == NFT {
		return nil, r.err
	}
	return r.fakeRunner.Run(ctx, stdin, name, args...)
}

// TestProbeTellsARefusalFromNoAnswer: nft that ran and exited with a status
// of its own is "cannot"; nft that could not be started, was killed or ran
// out of time gave no answer.
func TestProbeTellsARefusalFromNoAnswer(t *testing.T) {
	refused := exec.Command("sh", "-c", "exit 1").Run()
	killed := exec.Command("sh", "-c", "kill -9 $$").Run()
	files := map[string]bool{CgroupControllers: true, NFT: true}
	for _, c := range []struct {
		name   string
		err    error
		cancel bool
		answer string
	}{
		{"refused", refused, false, EgressCannot},
		{"killed", killed, false, EgressUnknown},
		{"not started", errors.New("fork/exec /usr/sbin/nft: resource temporarily unavailable"), false, EgressUnknown},
		{"out of time", refused, true, EgressUnknown},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		if c.cancel {
			cancel()
		}
		r := &answerRunner{fakeRunner: fakeRunner{version: "systemd 257 (257.8-1~deb13u2)\n+PAM +BPF_FRAMEWORK\n", files: files}, err: c.err}
		caps := Probe(ctx, r)
		cancel()
		if answer, _ := caps.EgressAnswer(); answer != c.answer || caps.NFTSocketCgroup {
			t.Fatalf("%s: %s %+v", c.name, answer, caps)
		}
	}
}

// TestDBManagerMissingBlockLinesCloseOpenUnlessTheOwnersFile: where the
// lines are expected, an instance that lacks either of them with no file of
// the owner's to explain it closes Open (DBM_UNITS_DIFFER, blocking); a
// drop-in of the owner's that resets only ExecStopPost= is named as reduced
// protection and closes nothing (review B minor 4).
func TestDBManagerMissingBlockLinesCloseOpenUnlessTheOwnersFile(t *testing.T) {
	template := "/etc/systemd/system/" + DBManagerServiceTemplate
	drop := "/etc/systemd/system/celikpanel-dbmanager@.service.d/stop.conf"
	render, err := DBManagerServiceText(fullCaps(257), 2, dbmTestMemory, dbmPGRulesEnforce)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ExecStartPre", "ExecStopPost"} {
		show, e := dbmShow(t, fullCaps(257), dbmPGRulesEnforce, 7)
		show[key] = ""
		got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template, TemplateText: render})
		if dbmCodes(got) != DBMUnitsDiffer+":"+key+"@" || !got[0].Breaking() {
			t.Fatalf("%s missing, unexplained: %s %+v", key, dbmCodes(got), got)
		}
	}
	show, e := dbmShow(t, fullCaps(257), dbmPGRulesEnforce, 7)
	show["ExecStopPost"] = ""
	got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template, TemplateText: render,
		DropIns: map[string]string{drop: "[Service]\nExecStopPost=\n"}})
	if dbmCodes(got) != DBMReducedByOwner+":ExecStopPost@"+drop || got[0].Breaking() {
		t.Fatalf("the owner's ExecStopPost= reset: %s", dbmCodes(got))
	}
	// Without the lines expected (MariaDB only), nothing is compared.
	show, e = dbmShow(t, fullCaps(257), DBManagerNetwork{}, 7)
	show["ExecStartPre"] = ""
	if got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e, Template: template}); len(got) != 0 {
		t.Fatalf("MariaDB only: %s", dbmCodes(got))
	}
}

// TestEgressGuardGoesOnAfterAMisplacedInstance (review A minor 3, review B
// minor 4): a misplaced instance listed BEFORE a site's unit in its own place
// fails the run, and the site's unit is still added in the same run.
func TestEgressGuardGoesOnAfterAMisplacedInstance(t *testing.T) {
	units := []string{"celikpanel-dbmanager@8.service", "celikrt-6.service"}
	places := map[string]string{
		"celikpanel-dbmanager@8.service": "/system.slice/celikpanel-dbmanager@8.service",
		"celikrt-6.service":              "/system.slice/celikrt-6.service",
	}
	err, out, added := runGuard(t, guardToolSystemctl(units, places), "")
	if err == nil {
		t.Fatalf("a misplaced instance did not fail the run:\n%s", out)
	}
	if !strings.Contains(out, "celikpanel-dbmanager@8.service runs in /system.slice/celikpanel-dbmanager@8.service") {
		t.Fatalf("the misplaced instance is not named:\n%s", out)
	}
	if !strings.Contains(added, `add element inet celikpanel_egress smtp_blocked { "system.slice/celikrt-6.service" }`) || strings.Count(added, "add element") != 1 {
		t.Fatalf("the site's unit after it was not added:\n%s\n%s", added, out)
	}
}
