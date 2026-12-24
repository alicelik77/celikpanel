package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/nodesite"
	"github.com/alicelik/celikpanel/internal/transport"
)

// doorAgent is the server's side of the switch: it does what the last sync
// named.
type doorAgent struct {
	mu      sync.Mutex
	syncs   [][]string
	allowed map[string]bool
	own     bool
	// byOwner: the account stands on a line of the server's owner.
	byOwner bool
	// asked runs before a question for the state is answered.
	asked    func()
	refusal  string
	silent   bool
	restarts []string
	restart  error
}

func useDoorAgent(t *testing.T) *doorAgent {
	t.Helper()
	d := &doorAgent{allowed: map[string]bool{}}
	call, state, restart := virusDoorSyncCall, virusDoorStateCall, virusDoorRestart
	t.Cleanup(func() { virusDoorSyncCall, virusDoorStateCall, virusDoorRestart = call, state, restart })
	virusDoorSyncCall = func(_ *Panel, _ context.Context, programs []transport.VirusDoorProgram) (transport.VirusDoorSyncResponse, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		units := []string{}
		for _, p := range programs {
			units = append(units, p.Unit)
		}
		d.syncs = append(d.syncs, units)
		if d.silent {
			return transport.VirusDoorSyncResponse{}, errors.New("no answer")
		}
		if d.refusal == "" || strings.HasPrefix(d.refusal, "other") {
			d.allowed = map[string]bool{}
			for _, unit := range units {
				d.allowed[unit] = true
			}
		}
		return transport.VirusDoorSyncResponse{Error: d.refusal}, nil
	}
	virusDoorStateCall = func(_ *Panel, _ context.Context, p transport.VirusDoorProgram) (transport.VirusDoorState, error) {
		if d.asked != nil {
			d.asked()
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.silent {
			return transport.VirusDoorState{}, errors.New("no answer")
		}
		return transport.VirusDoorState{Socket: "/run/door.sock", Variable: "CLAMD_SOCKET", Allowed: d.allowed[p.Unit] || d.byOwner, AllowedByOwner: d.byOwner, Given: d.allowed[p.Unit],
			OwnVariable: d.own, Door: transport.VirusDoorOpen, Scanner: transport.MailVirusScanning, Program: "ClamAV"}, nil
	}
	virusDoorRestart = func(_ *Panel, _ context.Context, p siteProgram) (bool, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.restarts = append(d.restarts, p.Unit)
		return d.restart == nil, d.restart
	}
	return d
}

func (d *doorAgent) last() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.syncs) == 0 {
		return nil
	}
	return d.syncs[len(d.syncs)-1]
}

const programScanPath = "/api/v1/domains/9902/program/virus-scan"

func (f serviceAppFixture) programScan(t *testing.T) programVirusScanView {
	t.Helper()
	rec := f.as(t, 9703, http.MethodGet, programScanPath, "")
	wantStatus(t, rec, http.StatusOK, "")
	var view programVirusScanView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	return view
}

func (f serviceAppFixture) node(t *testing.T) string {
	t.Helper()
	f.exec(t, `UPDATE sites SET project_type = 'node' WHERE id = 9940`)
	return nodesite.UnitName(9940)
}

// The site's own customer switches it: record, server, restart, audit; and
// nobody of another account can.
func TestProgramVirusScanSwitch(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	if view := f.programScan(t); view.Program || view.Allowed {
		t.Fatalf("a site without a program: %+v", view)
	}
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusConflict, "PROGRAM_VIRUS_SCAN")
	unit := f.node(t)
	f.exec(t, `UPDATE sites SET project_type = 'node' WHERE id = 9941`)
	if view := f.programScan(t); !view.Program || view.Allowed || !view.Applied || !view.MayChange || len(d.syncs) != 0 {
		t.Fatalf("reading: %+v, %d syncs", view, len(d.syncs))
	}
	for _, body := range []string{``, `{}`, `{"allowed":"yes"}`} {
		wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, body), http.StatusBadRequest, "PROGRAM_VIRUS_SCAN")
	}
	if rec := f.as(t, 9703, http.MethodPut, "/api/v1/domains/9903/program/virus-scan", `{"allowed":true}`); rec.Code == http.StatusOK || len(d.syncs) != 0 {
		t.Fatalf("another account's site: %d", rec.Code)
	}
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusOK, "")
	if !slices.Equal(d.last(), []string{unit}) || !slices.Equal(d.restarts, []string{unit}) {
		t.Fatalf("on: %q, restarted %q", d.last(), d.restarts)
	}
	if view := f.programScan(t); !view.Allowed || !view.Applied || view.Socket != "/run/door.sock" || view.Variable != "CLAMD_SOCKET" {
		t.Fatalf("%+v", view)
	}
	// Saved again: nothing to restart, no second audit entry.
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusOK, "")
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":false}`), http.StatusOK, "")
	if len(d.last()) != 0 || len(d.restarts) != 2 {
		t.Fatalf("off: %q, restarted %q", d.last(), d.restarts)
	}
	var audits int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'domain.program.virus_scan'`).Scan(&audits); err != nil || audits != 2 {
		t.Fatalf("%d audit entries: %v", audits, err)
	}
}

// A program with a value of its own needs no restart.
func TestProgramVirusScanLeavesAnOwnVariable(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	f.node(t)
	d.own = true
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusOK, "")
	if len(d.restarts) != 0 || !f.programScan(t).OwnVariable {
		t.Fatalf("restarted %q", d.restarts)
	}
}

// The choice is kept when the server does not follow; the page says so, and
// the same save again finishes it. Another site's trouble is not this one's.
func TestProgramVirusScanServerTrouble(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	unit := f.node(t)
	reason := func(rec interface{ Result() *http.Response }) string {
		var body apiErrorBody
		_ = json.NewDecoder(rec.Result().Body).Decode(&body)
		if body.Error != "" {
			t.Errorf("a customer read the server's own words: %q", body.Error)
		}
		return body.Reason
	}
	d.silent = true
	if got := reason(f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`)); got != "server_unknown" {
		t.Fatalf("no answer: %q", got)
	}
	if view := f.programScan(t); !view.Allowed || view.Known || view.Applied {
		t.Fatalf("%+v", view)
	}
	d.silent, d.refusal = false, "disk full"
	if got := reason(f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`)); got != "server_refused" {
		t.Fatalf("refused: %q", got)
	}
	if view := f.programScan(t); !view.Allowed || !view.Known || view.Applied {
		t.Fatalf("%+v", view)
	}
	d.refusal, d.restart = "other.example.test: no account", errors.New("no restart")
	if got := reason(f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`)); got != "restart" || !slices.Equal(d.restarts, []string{unit}) {
		t.Fatalf("restart: %q %q", got, d.restarts)
	}
	if view := f.programScan(t); !view.Applied {
		t.Fatalf("%+v", view)
	}
}

// The right counts before the program starts, never keeps it from starting,
// is taken back when the program goes, and waits for the next one.
func TestProgramVirusScanFollowsTheProgram(t *testing.T) {
	f := newRuntimeFixture(t)
	d := useDoorAgent(t)
	if f.offerRuntime(t, "").StatusCode != http.StatusOK {
		t.Fatal("offer")
	}
	f.create(t)
	a, _, err := f.panel.runtimeAppForDomain(context.Background(), 9902)
	if err != nil {
		t.Fatal(err)
	}
	unit := "celikrt-" + featureNum(a.ID) + ".service"
	f.exec(t, `INSERT INTO program_virus_scan (site_id) VALUES (9940)`)
	d.silent = true
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-virusscan-01"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-virusscan-01"); op.State != "succeeded" {
		t.Fatalf("the door kept the program from starting: %+v", op)
	}
	if !slices.Equal(d.last(), []string{unit}) {
		t.Fatalf("before the start: %q", d.last())
	}
	d.silent = false
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/remove", `{"operation_id":"op-virusscan-02"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-virusscan-02"); op.State != "succeeded" {
		t.Fatalf("%+v", op)
	}
	if len(d.last()) != 0 {
		t.Fatalf("after the removal: %q", d.last())
	}
	if view := f.programScan(t); view.Program || !view.Allowed {
		t.Fatalf("%+v", view)
	}
}

// Another site's sync between this save's record and its question would hide
// that the program runs without the variable.
func TestProgramVirusScanAsksBeforeItSaves(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	unit := f.node(t)
	d.asked = func() {
		if err := f.panel.syncVirusDoor(context.Background(), nil); err != nil {
			t.Error(err)
		}
	}
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusOK, "")
	if !slices.Equal(d.restarts, []string{unit}) {
		t.Fatalf("restarted %q", d.restarts)
	}
}

// An account the server's owner listed by hand passes whatever is saved: the
// answer says so, and not that the choice counts.
func TestProgramVirusScanAllowedByTheOwner(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	f.node(t)
	d.byOwner = true
	wantStatus(t, f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":true}`), http.StatusOK, "")
	rec := f.as(t, 9703, http.MethodPut, programScanPath, `{"allowed":false}`)
	var view programVirusScanView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil || rec.Code != http.StatusOK || view.Applied || !view.AllowedByOwner {
		t.Fatalf("%d %v %+v", rec.Code, err, view)
	}
}

// A program that is starting passes only while its site's switch is on when
// the server is told, not when the start asked.
func TestVirusDoorStartingWithoutARecord(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	program := transport.VirusDoorProgram{Domain: "x.example.test", DomainID: 9902, Unit: nodesite.UnitName(9940)}
	if err := f.panel.syncVirusDoor(context.Background(), &program); err != nil || len(d.last()) != 0 {
		t.Fatalf("switched off meanwhile: %v %q", err, d.last())
	}
	f.exec(t, `INSERT INTO program_virus_scan (site_id) VALUES (9940)`)
	if err := f.panel.syncVirusDoor(context.Background(), &program); err != nil || !slices.Equal(d.last(), []string{program.Unit}) {
		t.Fatalf("%v %q", err, d.last())
	}
}

// Another site's sync while a site becomes a Node.js site takes its right, for
// the record does not name the app yet; it has it again afterwards.
func TestVirusDoorFollowsANodeSitesRecord(t *testing.T) {
	panel, domainID := newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "static")
	d := useDoorAgent(t)
	siteID := hostingTestState(t, panel, domainID).SiteID
	if _, err := panel.db.GetDB().Exec(`INSERT INTO program_virus_scan (site_id) VALUES (?)`, siteID); err != nil {
		t.Fatal(err)
	}
	attachHostingTestAgent(t, panel, &hostingTestAgent{applyApp: func(req *transport.AppApplyRequest, resp *transport.AppApplyResponse) error {
		if !slices.Equal(d.last(), []string{nodesite.UnitName(siteID)}) {
			t.Errorf("before the start: %q", d.last())
		}
		resp.Unit = appUnitNameForHostingTest(req.SiteID)
		return panel.syncVirusDoor(context.Background(), nil)
	}})
	if _, err := panel.transitionHosting(context.Background(), domainID, nodeHostingRequest()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.last(), []string{nodesite.UnitName(siteID)}) {
		t.Fatalf("afterwards: %q", d.last())
	}
}

// A record that cannot be read sends nothing: the door is not closed to
// everyone by a database that did not answer.
func TestVirusDoorSyncSendsNothingItDidNotRead(t *testing.T) {
	f := newServiceAppFixture(t)
	d := useDoorAgent(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := f.panel.syncVirusDoor(ctx, nil); err == nil || len(d.syncs) != 0 {
		t.Fatalf("%v, %d syncs", err, len(d.syncs))
	}
}

// Each reason has its sentence, and no sentence is left without a reason.
func TestProgramVirusScanReasonsAreTheScreens(t *testing.T) {
	key := regexp.MustCompile(`'err\.PROGRAM_VIRUS_SCAN\.([a-z_]+)'\s*:`)
	for _, language := range []string{"en", "tr"} {
		files := []string{filepath.Join("..", "..", "web", "src", "i18n", "programVirusScan", language+".ts")}
		found := map[string]bool{}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range key.FindAllStringSubmatch(string(raw), -1) {
				found[m[1]] = true
				if !programVirusScanRefusals[m[1]] {
					t.Errorf("%s: %s is no reason of the route", language, m[1])
				}
			}
		}
		for reason := range programVirusScanRefusals {
			if !found[reason] {
				t.Errorf("%s: no sentence for %s", language, reason)
			}
		}
	}
}
