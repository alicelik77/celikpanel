package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The R4b correction round's tests of the site view step's restarts (the
// lifecycle review's 2, 3 and 5).

// siteViewFixUnit writes celikrt-5 as alpha.170 wrote it (or, with brought,
// already in this release's form) and answers its path and its sealed text
// in this release's form.
func siteViewFixUnit(t *testing.T, h *siteViewHost, brought bool) (path, formed string) {
	t.Helper()
	old := siteUnitSeal("celikrt-5.service", alpha170UnitBody("celikrt-5.service", "shop_test", false, 3))
	body, _ := siteUnitSealedBody("celikrt-5.service", old)
	next, changed, err := sitesandbox.SiteViewForm(body)
	if err != nil || !changed {
		t.Fatalf("form: %v %v", changed, err)
	}
	formed = siteUnitSeal("celikrt-5.service", next)
	text := old
	if brought {
		text = formed
	}
	return writeAddressBlockUnit(t, h.units, "celikrt-5.service", text), formed
}

func writeSiteViewTestRecord(t *testing.T, record map[string]siteViewEntry) {
	t.Helper()
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(siteViewRestartRecordPath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAnOwedRestartIsFinishedByTheNextCheckAtEveryCut (the lifecycle review's
// 3): a running unit's restart is recorded as owed before its file is written.
// Whichever moment the Agent stops at, or when systemd refuses the reload, the
// next check reads the files again and restarts the unit once.
func TestAnOwedRestartIsFinishedByTheNextCheckAtEveryCut(t *testing.T) {
	// The record is written before the file: an owed entry exists by the time
	// the write happens.
	t.Run("owed before the write", func(t *testing.T) {
		h := newSiteViewHost(t)
		path, formed := siteViewFixUnit(t, h, false)
		h.active["celikrt-5.service"] = true
		var seen map[string]siteViewEntry
		old := siteViewWrite
		t.Cleanup(func() { siteViewWrite = old })
		siteViewWrite = func(file, text string, mode os.FileMode) error {
			if file == path {
				seen = readSiteViewRecord()
			}
			return old(file, text, mode)
		}
		bringSiteViewToUnits()
		if e := seen["celikrt-5.service"]; e.State != siteViewOwed || e.File != sha256Text(formed) || e.FileState != "enabled" {
			t.Fatalf("the record at the write: %+v", seen)
		}
	})
	// Cut after the record, before the file was written: the next check
	// writes it, reloads and restarts it.
	t.Run("stop before the write", func(t *testing.T) {
		h := newSiteViewHost(t)
		_, formed := siteViewFixUnit(t, h, false)
		h.active["celikrt-5.service"] = true
		writeSiteViewTestRecord(t, map[string]siteViewEntry{"celikrt-5.service": {State: siteViewOwed, File: sha256Text(formed), FileState: "enabled"}})
		got := bringSiteViewToUnits()
		if got.Written != 1 || len(h.verbs("daemon-reload")) != 1 || strings.Join(h.verbs("try-restart"), ",") != "try-restart celikrt-5.service" {
			t.Fatalf("state %+v, calls %v", got, h.calls)
		}
	})
	// Cut after the write, before the reload or the restart: the unit is
	// already in the form; the owed restart is done after one reload.
	t.Run("stop after the write", func(t *testing.T) {
		h := newSiteViewHost(t)
		_, formed := siteViewFixUnit(t, h, true)
		h.active["celikrt-5.service"] = true
		writeSiteViewTestRecord(t, map[string]siteViewEntry{"celikrt-5.service": {State: siteViewOwed, File: sha256Text(formed), FileState: "enabled"}})
		got := bringSiteViewToUnits()
		if got.Written != 0 || got.Already != 1 || len(h.verbs("daemon-reload")) != 1 || strings.Join(h.verbs("try-restart"), ",") != "try-restart celikrt-5.service" {
			t.Fatalf("state %+v, calls %v", got, h.calls)
		}
		if len(got.Pending) != 1 || len(got.Units) != 0 {
			t.Fatalf("state %+v", got)
		}
		// The next check sees it running: the record goes, nothing restarts.
		h.calls = nil
		again := bringSiteViewToUnits()
		if len(h.verbs("try-restart")) != 0 || len(h.verbs("daemon-reload")) != 0 || len(again.Pending) != 0 {
			t.Fatalf("again %+v, calls %v", again, h.calls)
		}
		if _, err := os.Stat(siteViewRestartRecordPath()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the record stayed: %v", err)
		}
	})
	// systemd refuses the reload: nothing is restarted (it would start with
	// the old text), the restart stays owed; the next check reloads and
	// restarts.
	t.Run("reload refused", func(t *testing.T) {
		h := newSiteViewHost(t)
		siteViewFixUnit(t, h, false)
		h.active["celikrt-5.service"] = true
		h.reloadErr = true
		got := bringSiteViewToUnits()
		if got.Written != 1 || got.ReloadFailed == "" || len(h.verbs("try-restart")) != 0 || strings.Join(got.Pending, ",") != "celikrt-5.service" {
			t.Fatalf("state %+v, calls %v", got, h.calls)
		}
		if e := readSiteViewRecord()["celikrt-5.service"]; e.State != siteViewOwed {
			t.Fatalf("the restart is not owed: %+v", e)
		}
		h.reloadErr, h.calls = false, nil
		next := bringSiteViewToUnits()
		if next.Already != 1 || len(h.verbs("daemon-reload")) != 1 || strings.Join(h.verbs("try-restart"), ",") != "try-restart celikrt-5.service" || next.ReloadFailed != "" {
			t.Fatalf("next %+v, calls %v", next, h.calls)
		}
	})
	// The unit was stopped before the owed restart: it is not started (it
	// gets the view at its next start) and leaves the record.
	t.Run("stopped meanwhile", func(t *testing.T) {
		h := newSiteViewHost(t)
		_, formed := siteViewFixUnit(t, h, true)
		h.state["celikrt-5.service"] = "inactive"
		writeSiteViewTestRecord(t, map[string]siteViewEntry{"celikrt-5.service": {State: siteViewOwed, File: sha256Text(formed), FileState: "enabled"}})
		got := bringSiteViewToUnits()
		if len(h.verbs("try-restart")) != 0 || len(got.Units) != 0 || len(got.Pending) != 0 {
			t.Fatalf("state %+v, calls %v", got, h.calls)
		}
		if _, err := os.Stat(siteViewRestartRecordPath()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the record stayed: %v", err)
		}
	})
}

// TestARestartedUnitIsConfirmedOnlyByALaterCheck (the lifecycle review's 5):
// a unit still starting after the restart is looked at again and not named
// (no alert); a unit that runs at the first look and has died by the next
// check is named then; one that runs at the next check leaves the record.
func TestARestartedUnitIsConfirmedOnlyByALaterCheck(t *testing.T) {
	h := newSiteViewHost(t)
	siteViewFixUnit(t, h, false)
	h.active["celikrt-5.service"] = true
	inner := appUnitSystemctl
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		if len(args) > 1 && args[0] == "try-restart" {
			h.state[args[1]] = "activating"
		}
		return inner(args...)
	}
	got := bringSiteViewToUnits()
	if len(got.Units) != 0 || strings.Join(got.Pending, ",") != "celikrt-5.service" {
		t.Fatalf("a unit still starting: %+v", got)
	}
	for _, p := range siteViewProblemsForTest(got) {
		if p == transport.SiteViewStartFailed {
			t.Fatal("a unit still starting was named")
		}
	}
	// Still starting at the next check: looked at again, not named.
	again := bringSiteViewToUnits()
	if len(again.Units) != 0 || len(again.Pending) != 1 {
		t.Fatalf("still starting: %+v", again)
	}
	// It ran, then died before the next check: named now.
	h.state["celikrt-5.service"] = "failed"
	died := bringSiteViewToUnits()
	if len(died.Units) != 1 || died.Units[0].Reason != transport.SiteViewStartFailed || len(h.verbs("try-restart")) != 1 {
		t.Fatalf("died: %+v, calls %v", died, h.calls)
	}
	// It runs at the next check: the line and the record go.
	h.state["celikrt-5.service"] = "active"
	ran := bringSiteViewToUnits()
	if len(ran.Units) != 0 || len(ran.Pending) != 0 {
		t.Fatalf("ran: %+v", ran)
	}
	if _, err := os.Stat(siteViewRestartRecordPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record stayed: %v", err)
	}
	// A unit running at the restart's own look stays in the record until a
	// later check (not the same pass).
	h2 := newSiteViewHost(t)
	siteViewFixUnit(t, h2, false)
	h2.active["celikrt-5.service"] = true
	first := bringSiteViewToUnits()
	if strings.Join(first.Pending, ",") != "celikrt-5.service" || readSiteViewRecord()["celikrt-5.service"].State != siteViewRestarted {
		t.Fatalf("confirmed in the same pass: %+v", first)
	}
}

func siteViewProblemsForTest(view *transport.SideDoorsSiteView) []string {
	var out []string
	for _, u := range view.Units {
		out = append(out, u.Reason)
	}
	return out
}

// TestARecordedUnitLeavesWhenItIsGoneRewrittenOrSwitchedOff (the lifecycle
// review's 2): a unit named "did not run again" stops being named when its
// file is gone, systemd does not know it, an operation wrote it again, or it
// was switched off since (an operation's stop disables it); otherwise it stays
// named until it runs.
func TestARecordedUnitLeavesWhenItIsGoneRewrittenOrSwitchedOff(t *testing.T) {
	for name, change := range map[string]func(h *siteViewHost, path string){
		"file removed": func(h *siteViewHost, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		},
		"unknown to systemd": func(h *siteViewHost, path string) { h.load["celikrt-5.service"] = "not-found" },
		"written again by an operation": func(h *siteViewHost, path string) {
			writeAddressBlockUnit(t, h.units, "celikrt-5.service", readAddressBlockUnit(t, path)+"# written again\n")
		},
		"switched off": func(h *siteViewHost, path string) { h.fileState["celikrt-5.service"] = "disabled" },
	} {
		t.Run(name, func(t *testing.T) {
			h := newSiteViewHost(t)
			path, formed := siteViewFixUnit(t, h, true)
			h.state["celikrt-5.service"] = "failed"
			writeSiteViewTestRecord(t, map[string]siteViewEntry{"celikrt-5.service": {State: siteViewNotRunning, File: sha256Text(formed), FileState: "enabled"}})
			named := bringSiteViewToUnits()
			if len(named.Units) != 1 || named.Units[0].Reason != transport.SiteViewStartFailed {
				t.Fatalf("before: %+v", named)
			}
			change(h, path)
			after := bringSiteViewToUnits()
			for _, u := range after.Units {
				if u.Reason == transport.SiteViewStartFailed {
					t.Fatalf("still named: %+v", after)
				}
			}
			if _, ok := readSiteViewRecord()["celikrt-5.service"]; ok {
				t.Fatal("still in the record")
			}
			if len(h.verbs("try-restart")) != 0 {
				t.Fatalf("restarted: %v", h.calls)
			}
		})
	}
}
