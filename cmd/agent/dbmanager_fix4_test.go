package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestDBManagerFailedSocketNamesTheResultAlone: systemd counts no restarts
// for a socket, so a failed socket's words name its result alone, never
// "after - restarts"; a service's words keep the count systemd gives (fix
// round 4, after the real-system step of 12 December 2026).
func TestDBManagerFailedSocketNamesTheResultAlone(t *testing.T) {
	const svc, web, control = "celikpanel-dbmanager@7.service", "celikpanel-dbmanager-http@7.socket", "celikpanel-dbmanager-control@7.socket"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "failed/failed/start-limit-hit"
	f.states[web] = "failed/failed/service-start-limit-hit"
	f.states[control] = "failed/failed/service-start-limit-hit"
	f.restarts[svc] = "1"

	got := map[string]string{}
	for _, finding := range f.sys.State(context.Background(), 7).Findings {
		if finding.Code == dbmUnitFailed {
			got[finding.Unit] = finding.Got
		}
	}
	want := map[string]string{
		svc:     "failed with result start-limit-hit after 1 restart",
		web:     "failed with result service-start-limit-hit",
		control: "failed with result service-start-limit-hit",
	}
	for unit, words := range want {
		if got[unit] != words {
			t.Fatalf("%s: %q, want %q", unit, got[unit], words)
		}
	}
	f.restarts[svc] = "15"
	got = map[string]string{}
	for _, finding := range f.sys.Prepare(context.Background(), 7).Findings {
		if finding.Code == dbmUnitFailed {
			got[finding.Unit] = finding.Got
		}
	}
	want = map[string]string{
		svc:     "was failed with result start-limit-hit after 15 restarts when this Open came",
		web:     "was failed with result service-start-limit-hit when this Open came",
		control: "was failed with result service-start-limit-hit when this Open came",
	}
	for unit, words := range want {
		if got[unit] != words {
			t.Fatalf("Prepare %s: %q, want %q", unit, got[unit], words)
		}
	}
	if dbmRestartsWords("") != "" || dbmRestartsWords("0") != " after 0 restarts" || dbmRestartsWords("2") != " after 2 restarts" {
		t.Fatal("restart words")
	}
}

// TestDBManagerEarlierTemplateIsReplacedAtTheNextRender: a service template
// an earlier release wrote (without the kind's own system-call deny line) is
// CelikPanel's own text: the next Render rewrites it with this release's
// text, owes and does the reload and the instances' stop, and names no owner
// change; a return to the earlier release rewrites it back, again naming no
// owner change (§D.6, fix round 4).
func TestDBManagerEarlierTemplateIsReplacedAtTheNextRender(t *testing.T) {
	const svc = "celikpanel-dbmanager@7.service"
	ctx := context.Background()
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	pin, _ := f.sys.carried()
	files, _, err := f.sys.texts(f.sys.caps(ctx), false, pin, dbmMariaDB, f.record())
	if err != nil {
		t.Fatal(err)
	}
	current := files[0]
	if current.Path != f.sys.path(sitesandbox.DBManagerServiceTemplate) {
		t.Fatalf("first file %s", current.Path)
	}
	line := "SystemCallFilter=" + sitesandbox.DBManagerSyscallDeny + "\n"
	if strings.Count(current.Body, line) != 1 {
		t.Fatalf("this release's template does not carry the line once:\n%s", current.Body)
	}
	if raw, _ := os.ReadFile(current.Path); string(raw) != current.sealedText() {
		t.Fatal("the installed template is not this release's text")
	}
	earlier := dbManagerFile{Path: current.Path, Body: strings.Replace(current.Body, line, "", 1)}
	states, err := applyDBManagerFiles(f.sys.recordPath, []dbManagerFile{earlier}, "earlier", "t1", false)
	if err != nil || states[0].Outcome != "written" {
		t.Fatalf("the earlier release's text: %+v %v", states, err)
	}
	// The earlier release's agent did its reload and stops.
	if _, err := updateDBManagerRecord(f.sys.recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		r.Pending = sitesandbox.DBManagerPending{}
		return true
	}); err != nil {
		t.Fatal(err)
	}
	f.states[svc] = "active/running/success"
	f.calls = nil

	resp := f.sys.Render(ctx, true)
	if !resp.OK {
		t.Fatalf("render: %+v", resp)
	}
	for _, file := range resp.Files {
		if file.State == "owner" || file.Outcome == "kept" {
			t.Fatalf("the earlier release's text was named an owner change: %+v", file)
		}
		if file.Path == current.Path && file.Outcome != "written" {
			t.Fatalf("the earlier template was not replaced: %+v", file)
		}
	}
	for _, finding := range resp.Findings {
		if finding.Code == dbmOwnerFile {
			t.Fatalf("owner named: %+v", finding)
		}
	}
	if raw, _ := os.ReadFile(current.Path); string(raw) != current.sealedText() {
		t.Fatal("the template on disk is not this release's text")
	}
	if len(f.called("daemon-reload")) != 1 || strings.Join(f.called("stop"), "|") != "stop celikpanel-dbmanager@*.service" {
		t.Fatalf("calls %q", f.calls)
	}
	if f.states[svc] == "active/running/success" {
		t.Fatal("the instance still runs under the earlier template")
	}
	if p := f.record().Pending; p.Any() {
		t.Fatalf("work still owed: %+v", p)
	}

	// A return to the earlier release: its text is written back over this
	// release's sealed text, and no owner change is named.
	states, err = applyDBManagerFiles(f.sys.recordPath, []dbManagerFile{earlier}, "earlier", "t2", false)
	if err != nil || states[0].Outcome != "written" || states[0].State == "owner" {
		t.Fatalf("the return: %+v %v", states, err)
	}
	if raw, _ := os.ReadFile(current.Path); string(raw) != earlier.sealedText() {
		t.Fatal("the earlier release's text is not back")
	}
}
