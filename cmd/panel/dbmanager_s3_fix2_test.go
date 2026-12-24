package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S3, fix round 2 (13 December 2026), decision 1: the panel never lets
// port 1925 in without a person's action, and never applies its rules over
// the owner's changes to CelikPanel's firewall. Test values only; no test
// prints a body that could carry a secret.

// dbmStepSeams swaps the door's step seams: the server is quiet when quiet
// says so, the lease is taken when begin says so, and each take-out is
// counted (the real one runs unless fail is set).
type dbmStepSeams struct {
	quiet, begin, fail atomic.Bool
	takeOuts           atomic.Int32
}

func swapDBMStep(t *testing.T) *dbmStepSeams {
	t.Helper()
	s := &dbmStepSeams{}
	s.quiet.Store(true)
	s.begin.Store(true)
	quiet, begin, takeOut := dbmFirewallQuiet, dbmFirewallBegin, dbmFirewallTakeOut
	t.Cleanup(func() { dbmFirewallQuiet, dbmFirewallBegin, dbmFirewallTakeOut = quiet, begin, takeOut })
	dbmFirewallQuiet = func(*Panel, context.Context) bool { return s.quiet.Load() }
	dbmFirewallBegin = func(*Panel, context.Context) (func(), bool) { return func() {}, s.begin.Load() }
	dbmFirewallTakeOut = func(p *Panel, ctx context.Context) (string, error) {
		s.takeOuts.Add(1)
		if s.fail.Load() {
			return "", errors.New("the firewall could not be applied")
		}
		return p.dbmFirewallTakeOutLocked(ctx)
	}
	return s
}

// dbmStepPanel is a panel with the firewall test Agent (the tool installed,
// CelikPanel's firewall on with SSH and the panel's port), whose door
// started ten minutes before start.
func dbmStepPanel(t *testing.T) (*Panel, *firewallSyncTestAgent, time.Time) {
	t.Helper()
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	agent := &firewallSyncTestAgent{
		status:    FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, 1923}, SSHPorts: []int{22}},
		installed: []string{core.DBManagerServiceID},
	}
	panel := &Panel{}
	attachFirewallSyncTestAgent(t, panel, agent)
	swapDBManagerScreens(t, &fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>screens</title>")}})
	installedRead := dbManagerInstalledRead
	t.Cleanup(func() { dbManagerInstalledRead = installedRead })
	dbManagerInstalledRead = func(*Panel, context.Context) (bool, error) { return true, nil }
	start := time.Now()
	panel.dbManager.fwFollow.started = start.Add(-10 * time.Minute)
	return panel, agent, start
}

func dbmApplies(agent *firewallSyncTestAgent) [][]int {
	agent.mu.Lock()
	defer agent.mu.Unlock()
	out := [][]int{}
	for _, request := range agent.applyRequests {
		out = append(out, append([]int(nil), request.TCPPorts...))
	}
	return out
}

func dbmSetApplied(agent *firewallSyncTestAgent, tcp ...int) {
	agent.mu.Lock()
	defer agent.mu.Unlock()
	agent.status.TCPPorts = append([]int(nil), tcp...)
}

// The door binds later with the rule absent: no step, no apply, however many
// beats follow; the administrator's note says what is seen and offers "Let
// port 1925 in". A starting door and a tool never installed cause nothing.
func TestDBManagerDoorStepNeverLetsThePortIn(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeStarting), "")
	dbmBeat(panel, start)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeOff), "")
	dbmBeat(panel, start)
	dbmSetListener(panel, dbmListenerListening, "", "")
	for i := 0; i < 12; i++ {
		dbmBeat(panel, start.Add(time.Duration(i)*time.Minute))
	}
	if seams.takeOuts.Load() != 0 || len(dbmApplies(agent)) != 0 {
		t.Fatalf("the door's step touched the firewall: %d take-outs, applies %v", seams.takeOuts.Load(), dbmApplies(agent))
	}
	note, action := panel.dbmFirewallNote(context.Background(), true, true)
	if note == nil || !sameWords(note, dbmFirewallLetInWords) || action != dbmFirewallActionLetIn {
		t.Fatalf("the note beside ready: %+v %q (the reading %q, the door %+v)", note, action, dbmFirewallObserved(panel, context.Background()), panel.dbManagerListenerView())
	}
	if !strings.Contains(dbmFirewallLetInWords["en"], "Press 'Let port 1925 in'.") || !strings.Contains(dbmFirewallLetInWords["tr"], "'1925 portuna izin ver' düğmesine basın.") {
		t.Fatal("the note does not name its action")
	}
	if note, action := panel.dbmFirewallNote(context.Background(), false, true); note != nil || action != "" {
		t.Fatal("a reader who is not the administrator reads the note")
	}
	// A person's sync (the plain sync the action and an install make) lets
	// it in, and the note goes at once: the sync's own reading.
	if err := panel.syncFirewall(context.Background()); err != nil {
		t.Fatal(err)
	}
	applies := dbmApplies(agent)
	if len(applies) != 1 || !slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("the person's sync: %v", applies)
	}
	if note, action := panel.dbmFirewallNote(context.Background(), true, true); note != nil || action != "" {
		t.Fatalf("the note stayed after the sync: %+v %q", note, action)
	}
}

// The door closes (a lost port: a reason a running door really has) while
// 1925 is the one difference: exactly one apply, with every other port as it
// was. When another rule differs too, nothing is applied and the note names
// the Firewall page. A door that listens again ends the change without a
// step.
func TestDBManagerDoorStepTakesOutOnlyTheOnePort(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	dbmBeat(panel, start.Add(30*time.Second))
	dbmBeat(panel, start.Add(time.Minute))
	applies := dbmApplies(agent)
	if seams.takeOuts.Load() != 1 || len(applies) != 1 || !slices.Equal(applies[0], []int{1923}) {
		t.Fatalf("a closed door with 1925 the one difference: %d take-outs, applies %v", seams.takeOuts.Load(), applies)
	}
	if note, action := panel.dbmFirewallNote(context.Background(), true, true); note != nil || action != "" {
		t.Fatalf("a note after 1925 left: %+v %q", note, action)
	}
	// Listening again (the rule absent), then the owner adds 8080 and lets
	// 1925 in by hand; the door closes once more.
	dbmSetApplied(agent, 22, 1923)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start.Add(2*time.Minute))
	dbmSetApplied(agent, 22, 1923, 8080, panellisten.DBManagerPort)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	for i := 3; i < 30; i++ {
		dbmBeat(panel, start.Add(time.Duration(i)*time.Minute))
	}
	if seams.takeOuts.Load() != 2 || len(dbmApplies(agent)) != 1 {
		t.Fatalf("another rule differing: %d take-outs, applies %v", seams.takeOuts.Load(), dbmApplies(agent))
	}
	note, action := panel.dbmFirewallNote(context.Background(), true, true)
	if note == nil || !sameWords(note, dbmFirewallLeftInWords) || action != dbmFirewallActionPage {
		t.Fatalf("the note for a closed door with 1925 left in: %+v %q", note, action)
	}
	if !strings.Contains(note["en"], "Firewall page") || !strings.Contains(note["tr"], "Güvenlik duvarı sayfasında") {
		t.Fatal("the note does not name the Firewall page")
	}
	// A starting door is not "closed": no note.
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeStarting), "")
	if note, _ := panel.dbmFirewallNote(context.Background(), true, true); note != nil {
		t.Fatal("a note while the door gets ready")
	}
}

// A try that could not run (a busy server, the lease taken, an apply that
// failed) is tried again after five minutes, at most twelve times for one
// change of the door; then it stops and the note says the panel tried. A
// new change of the door starts a new count.
func TestDBManagerDoorStepRetryIsBounded(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, start)
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	seams.quiet.Store(false)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	now := start.Add(time.Minute)
	// Busy: the first try could not run; no beat within five minutes tries.
	dbmBeat(panel, now)
	for i := 1; i < 10; i++ {
		dbmBeat(panel, now.Add(time.Duration(i)*30*time.Second))
	}
	panel.dbManager.fwFollow.mu.Lock()
	tries := panel.dbManager.fwFollow.tries
	panel.dbManager.fwFollow.mu.Unlock()
	if tries != 1 || seams.takeOuts.Load() != 0 {
		t.Fatalf("a busy server: %d tries, %d take-outs", tries, seams.takeOuts.Load())
	}
	// The lease taken, then an apply that fails: each one try, five minutes
	// apart, until twelve.
	seams.quiet.Store(true)
	seams.begin.Store(false)
	dbmBeat(panel, now.Add(5*time.Minute))
	seams.begin.Store(true)
	seams.fail.Store(true)
	for i := 2; i < 40; i++ {
		dbmBeat(panel, now.Add(time.Duration(i)*5*time.Minute))
		dbmBeat(panel, now.Add(time.Duration(i)*5*time.Minute+time.Minute))
	}
	panel.dbManager.fwFollow.mu.Lock()
	tries = panel.dbManager.fwFollow.tries
	panel.dbManager.fwFollow.mu.Unlock()
	if tries != dbmFirewallTries || seams.takeOuts.Load() != int32(dbmFirewallTries-2) || len(dbmApplies(agent)) != 0 {
		t.Fatalf("the bound: %d tries, %d take-outs, applies %v", tries, seams.takeOuts.Load(), dbmApplies(agent))
	}
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	note, action := panel.dbmFirewallNote(context.Background(), true, true)
	if note == nil || !sameWords(note, dbmFirewallLeftInTriedWords) || action != dbmFirewallActionPage {
		t.Fatalf("the note after the tries were used up: %+v %q", note, action)
	}
	// A new change of the door: a new count, and this time it works.
	seams.fail.Store(false)
	dbmSetListener(panel, dbmListenerListening, "", "")
	dbmBeat(panel, now.Add(300*time.Minute))
	panel.dbmFirewallSaw(dbToolsFirewallApplied, time.Now())
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	dbmBeat(panel, now.Add(301*time.Minute))
	applies := dbmApplies(agent)
	if seams.takeOuts.Load() != int32(dbmFirewallTries-1) || len(applies) != 1 || slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("a new change: %d take-outs, applies %v", seams.takeOuts.Load(), applies)
	}
}

// While the panel's start cannot stop the tool's earlier instances, the start
// loop runs the step too: a rule the earlier process left is taken out. A
// panel without HTTPS (a door that never runs) does the same at its own beat.
func TestDBManagerDoorStepRunsWhileTheDoorCannotStart(t *testing.T) {
	panel, agent, start := dbmStepPanel(t)
	seams := swapDBMStep(t)
	dbmSetApplied(agent, 22, 1923, panellisten.DBManagerPort)
	stop := dbmStopInstancesCall
	t.Cleanup(func() { dbmStopInstancesCall = stop })
	dbmStopInstancesCall = func(*Panel, context.Context) (transport.DBManagerResponse, error) {
		return transport.DBManagerResponse{}, errors.New("the Agent did not answer")
	}
	var waits atomic.Int32
	swapDBMVar(t, &dbmWait, func(_ <-chan struct{}, _ time.Duration) bool { return waits.Add(1) < 3 })
	// The stop has failed for three minutes already: DBM_STOP_FAILED.
	if panel.dbmStartLoop(make(chan struct{}), start.Add(-3*time.Minute)) {
		t.Fatal("the start loop says the stop succeeded")
	}
	panel.dbManager.run.work.Wait()
	applies := dbmApplies(agent)
	if view := panel.dbManagerListenerView(); view.Code != string(dbmCodeStopFailed) {
		t.Fatalf("the door's code: %q", view.Code)
	}
	if seams.takeOuts.Load() != 1 || len(applies) != 1 || slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("the start loop's step: %d take-outs, applies %v", seams.takeOuts.Load(), applies)
	}

	// No HTTPS: the door never runs; its own beat runs the step.
	other, otherAgent, _ := dbmStepPanel(t)
	dbmSetApplied(otherAgent, 22, 1923, panellisten.DBManagerPort)
	swapDBMVar(t, &dbmFirewallStartQuiet, 0)
	var beats atomic.Int32
	swapDBMVar(t, &dbmWait, func(quit <-chan struct{}, _ time.Duration) bool {
		select {
		case <-quit:
			return false
		default:
		}
		return beats.Add(1) < 3
	})
	t.Cleanup(other.dbManager.closeRun)
	other.startDBManagerDoor(nil, false)
	waitFor(t, "the step without a door", func() bool { return len(dbmApplies(otherAgent)) == 1 })
	other.dbManager.run.work.Wait()
	if view := other.dbManagerListenerView(); view.Code != string(dbmCodeNotHTTPS) || slices.Contains(dbmApplies(otherAgent)[0], panellisten.DBManagerPort) {
		t.Fatalf("without HTTPS: %q, applies %v", view.Code, dbmApplies(otherAgent))
	}
}

// After a successful turn-on the note is absent: the operation's own sync
// lets 1925 in (the door listens at its end) and is the reading the note
// reads; it also ends the door's change.
func TestDBManagerNoNoteAfterATurnOn(t *testing.T) {
	agent := &firewallSyncTestAgent{
		status:    FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, panelPort()}, SSHPorts: []int{22}},
		installed: []string{core.DBManagerServiceID},
	}
	p, _ := newPanelCertificateSagaTestPanel(t, agent)
	op, err := p.createServiceOperationRequest(context.Background(), serviceOperationKindInstall, core.DBManagerServiceID, "", strings.Repeat("c", 32), serviceOperationActor{})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.markServiceOperationRunning(context.Background(), op.ID, "installed"); err != nil {
		t.Fatal(err)
	}
	op.Status = serviceOperationRunning
	dbmSetListener(p, dbmListenerListening, "", "")
	p.dbManager.fwFollow.observe(p.dbManagerListenerView())
	p.dbmFirewallSaw(dbToolsFirewallNotApplied, time.Now())
	if note, action := p.dbmFirewallNote(context.Background(), true, true); note == nil || action != dbmFirewallActionLetIn {
		t.Fatal("the fixture has no note before the turn-on's sync")
	}
	if err := p.syncFirewallForServiceOperation(context.Background(), op); err != nil {
		t.Fatal(err)
	}
	applies := dbmApplies(agent)
	if len(applies) != 1 || !slices.Contains(applies[0], panellisten.DBManagerPort) {
		t.Fatalf("the turn-on's sync: %v", applies)
	}
	if note, action := p.dbmFirewallNote(context.Background(), true, true); note != nil || action != "" {
		t.Fatalf("a note after a successful turn-on: %+v %q", note, action)
	}
	if left, _ := p.dbManager.fwFollow.leftIn(); left || p.dbManager.fwFollow.generation() > p.dbManager.fwFollow.ended {
		t.Fatal("the turn-on's sync did not end the door's change")
	}
}

// The card and Components: the administrator reads the note with its action;
// a customer and a reseller receive neither note nor action.
func TestDBManagerFirewallNoteAndActionAreTheAdministrators(t *testing.T) {
	b := newDBMPartB(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallNotApplied)
	b.setListener(dbmListenerListening, "", "")
	_, admin := b.cardList(t, doorAdminID)
	if admin.Tool.FirewallNote == nil || !sameWords(admin.Tool.FirewallNote, dbmFirewallLetInWords) || admin.Tool.FirewallAction != dbmFirewallActionLetIn ||
		!admin.Tool.Listening || admin.Tool.State != nil {
		t.Fatalf("the administrator's card: %+v", admin.Tool)
	}
	for _, user := range []int{doorCustomerID, doorResellerID} {
		recorder, other := b.cardList(t, user)
		if recorder.Code == http.StatusOK && (other.Tool.FirewallNote != nil || other.Tool.FirewallAction != "") {
			t.Fatalf("user %d reads the note or its action: %+v", user, other.Tool)
		}
		if strings.Contains(recorder.Body.String(), dbmFirewallActionLetIn) {
			t.Fatalf("user %d's answer names the action", user)
		}
	}
	installed := true
	services := b.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &installed}})
	if block := services[0].DBManager; block == nil || block.FirewallNote == nil || block.FirewallAction != dbmFirewallActionLetIn {
		t.Fatalf("Components: %+v", services[0].DBManager)
	}
}

// "Let port 1925 in" is the administrator's alone: the route refuses every
// other reader before the sync; the administrator's press runs the plain
// sync once, audited.
func TestDBManagerLetPortInIsTheAdministratorsAlone(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	var syncs atomic.Int32
	swapDBMVar(t, &dbToolsFirewallSync, func(*Panel, context.Context) error {
		syncs.Add(1)
		return nil
	})
	handler := provingAuth(fixture.panel, http.HandlerFunc(fixture.panel.handleDBToolsPortAction))
	send := func(user int) int {
		request := httptest.NewRequest(http.MethodPost, dbToolsPortActionPath, strings.NewReader(`{"action":"dbmanager_firewall"}`))
		request.Header.Set("Content-Type", "application/json")
		if user != 0 {
			request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.tokens[user]})
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}
	for _, user := range []int{0, authzMatrixResellerID, authzMatrixCustomerID} {
		if code := send(user); code != http.StatusUnauthorized && code != http.StatusForbidden {
			t.Fatalf("user %d reached the action: %d", user, code)
		}
	}
	if syncs.Load() != 0 {
		t.Fatal("a refused reader started the sync")
	}
	if code := send(authzMatrixAdminID); code != http.StatusOK || syncs.Load() != 1 {
		t.Fatalf("the administrator's press: %d, %d syncs", code, syncs.Load())
	}
	var action string
	if err := fixture.panel.db.GetDB().QueryRow(`SELECT action FROM audit_logs WHERE action LIKE 'dbmanager.firewall.%' ORDER BY id DESC LIMIT 1`).Scan(&action); err != nil || action != "dbmanager.firewall.let_in" {
		t.Fatalf("the audit record: %q %v", action, err)
	}
	swapDBMVar(t, &dbToolsFirewallSync, func(*Panel, context.Context) error { return errors.New("refused") })
	if code := send(authzMatrixAdminID); code != http.StatusBadGateway {
		t.Fatalf("a failed sync: %d", code)
	}
}

// ---- decision 4: a customer cannot tell the causes behind the general code apart ----

// TestDBManagerGeneralAnswerIsTheSameForEveryCause: for a reader who is not
// the administrator, every cause the general code stands for is answered with
// one status, the general code in the refusal header and no Retry-After, by
// the door (its pages and JSON, at enter and later) and by the pass route.
// The administrator keeps each cause's own answer; the reader's own limits
// (busy, too many) keep theirs.
func TestDBManagerGeneralAnswerIsTheSameForEveryCause(t *testing.T) {
	p := &Panel{}
	type seen struct {
		status     int
		header, ra string
		passing    bool
	}
	look := func(recorder *httptest.ResponseRecorder) seen {
		return seen{status: recorder.Code, header: recorder.Header().Get("X-CelikPanel-Door-Refusal"), ra: recorder.Header().Get("Retry-After"),
			passing: dbmStatusPassing(recorder.Code, recorder.Header().Get("Retry-After"))}
	}
	want := seen{status: dbmGeneralStatus, header: string(dbmCodeNotAvailable)}
	// The door at enter: a refusal, an unknown result, a build without the tool.
	causes := []error{
		&dbmSeamRefusal{Code: string(dbmCodePortInUse), Status: http.StatusForbidden},
		&dbmSeamRefusal{Code: string(dbmCodeUnitsDiffer)},
		&dbmUnknownResult{Code: string(dbmCodeStopUnknown)},
		&dbmUnknownResult{Code: string(dbmCodeLeaseUnknown)},
		errDBManagerNotBuilt,
	}
	for _, cause := range causes {
		recorder := httptest.NewRecorder()
		p.dbmRefuseSeam(recorder, cause, false, 7)
		if got := look(recorder); got != want || !strings.Contains(recorder.Body.String(), string(dbmCodeNotAvailable)) {
			t.Fatalf("enter, %v: %+v", cause, got)
		}
	}
	// The door's pages and answers later, whatever status the cause had.
	for _, asJSON := range []bool{true, false} {
		for _, c := range []struct {
			code   dbmCode
			status int
		}{{dbmCodeStopUnknown, http.StatusServiceUnavailable}, {dbmCodePortSite, http.StatusForbidden}, {dbmCodeWorkOwed, http.StatusConflict}, {dbmCodeNotAvailable, 0}} {
			recorder := httptest.NewRecorder()
			recorder.Header().Set("Retry-After", "60")
			p.dbmRefuseAs(recorder, c.status, c.code, 0, "", asJSON, false, 7)
			if got := look(recorder); got != want {
				t.Fatalf("door %s json=%v: %+v", c.code, asJSON, got)
			}
		}
	}
	// The administrator keeps each cause's own answer.
	recorder := httptest.NewRecorder()
	p.dbmRefuseSeam(recorder, &dbmUnknownResult{Code: string(dbmCodeStopUnknown)}, true, 7)
	if got := look(recorder); got.header != string(dbmCodeStopUnknown) {
		t.Fatalf("the administrator at enter: %+v", got)
	}
	recorder = httptest.NewRecorder()
	p.dbmRefuseAs(recorder, 0, dbmCodeNotAvailable, 0, "", true, true, 7)
	if got := look(recorder); got.status != http.StatusServiceUnavailable || got.ra == "" {
		t.Fatalf("the administrator's not-built answer: %+v", got)
	}
	recorder = httptest.NewRecorder()
	p.dbmRefuseSeam(recorder, errDBManagerNotBuilt, true, 7)
	if got := look(recorder); got.status != http.StatusServiceUnavailable || got.ra == "" {
		t.Fatalf("the administrator's not-built answer at enter: %+v", got)
	}
	// The reader's own limit keeps its answer.
	recorder = httptest.NewRecorder()
	p.dbmRefuseAs(recorder, 0, dbmCodeTooMany, 0, "", true, false, 7)
	if got := look(recorder); got.status != http.StatusTooManyRequests || got.ra == "" || got.header != "" {
		t.Fatalf("too many: %+v", got)
	}

	// The pass route (the Open button's POST).
	customer := &Caller{ID: 6111, Role: roleCustomer, AccountType: core.AccountTypeAccount}
	admin := &Caller{ID: 6101, Role: roleAdmin, AccountType: core.AccountTypeAccount}
	press := func(caller *Caller, cause error) (seen, string) {
		recorder := httptest.NewRecorder()
		p.dbmWritePassRefusal(recorder, requestAs(http.MethodPost, "/api/v1/domains/1/databases/2/tool-pass", caller, ""), 2, dbmTarget{Subscription: 7}, cause)
		var body dbmRefusalBody
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
		return look(recorder), body.Code
	}
	for _, cause := range causes[:4] {
		got, code := press(customer, cause)
		if got.status != dbmGeneralStatus || got.ra != "" || code != string(dbmCodeNotAvailable) {
			t.Fatalf("pass, customer, %v: %+v %s", cause, got, code)
		}
	}
	if got, code := press(admin, &dbmUnknownResult{Code: string(dbmCodeStopUnknown)}); got.status != http.StatusServiceUnavailable || got.ra == "" || code != string(dbmCodeStopUnknown) {
		t.Fatalf("pass, administrator: %+v %s", got, code)
	}
	if got, code := press(customer, &dbmUnknownResult{Code: string(dbmCodeBusy)}); got.status != http.StatusServiceUnavailable || got.ra == "" || code != string(dbmCodeBusy) {
		t.Fatalf("pass, customer, busy: %+v %s", got, code)
	}
}

// ---- decision 5: what the drop-in reading did not read is said ----

// TestDBManagerComponentsSaysWhatTheDropInReadingSkipped: the Agent's two
// findings reach the Components entry with their path in the administrator's
// words, both languages, the server's owner acting; a customer would read
// the general code.
func TestDBManagerComponentsSaysWhatTheDropInReadingSkipped(t *testing.T) {
	const unread, crowded = "/run/systemd/system/celikpanel-dbmanager@.service.d/pipe.conf", "/etc/systemd/system.control/celikpanel-dbmanager@.service.d"
	p := dbmRunningDoor(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	p.dbManager.agentState.note(transport.DBManagerResponse{OK: true, Findings: []transport.DBManagerFinding{
		{Code: string(dbmCodeSettingUnread), File: unread}, {Code: string(dbmCodeSettingsMore), File: crowded},
	}}, nil, time.Now())
	block := p.dbmComponentBlockFor(context.Background(), true)
	if len(block.Findings) != 2 {
		t.Fatalf("findings: %+v", block.Findings)
	}
	for i, path := range []string{unread, crowded} {
		finding := block.Findings[i]
		if finding.Who != dbmWhoOwner || finding.Kind != dbmKindUnknown || !strings.Contains(finding.Words["en"], path) || !strings.Contains(finding.Words["tr"], path) {
			t.Fatalf("%d: %+v", i, finding)
		}
	}
	if !strings.Contains(block.Findings[1].Words["en"], "more settings than the panel reads here") || !strings.Contains(block.Findings[1].Words["tr"], "panelin burada okuduğundan daha çok ayar") {
		t.Fatalf("more: %+v", block.Findings[1].Words)
	}
	for _, code := range []dbmCode{dbmCodeSettingUnread, dbmCodeSettingsMore} {
		if dbmShownCode(code, false) != dbmCodeNotAvailable {
			t.Fatalf("%s reaches a customer", code)
		}
		if unnamed := dbmStateOf(code, dbmReaderAdmin, 0, 0); strings.Contains(unnamed.Words["en"], "{") || strings.Contains(unnamed.Words["tr"], "{") {
			t.Fatalf("%s without its path: %+v", code, unnamed.Words)
		}
	}
}

// ---- decision 3: partly installed, with a file of the owner's in the tool's place ----

// TestDBManagerOwnersFileStandsInTheToolsPlace: a tool partly installed whose
// reading names a file of the server owner's in its place reads that
// sentence (the server's owner acts) on the entry and on the card; Turn on is
// not offered while the file stands, Turn off is; the finding is not said a
// second time. Once the file is gone, Turn on is offered again. A customer
// reads the general sentence, never the file.
func TestDBManagerOwnersFileStandsInTheToolsPlace(t *testing.T) {
	const ownerFile = "/etc/systemd/system/celikpanel-dbmanager@.service"
	p := dbmRunningDoor(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	dbmSetListener(p, dbmListenerClosed, string(dbmCodePartlyInstalled), "")
	partly := transport.DBManagerResponse{Code: string(dbmCodePartlyInstalled), Kind: transport.DBManagerKindPrerequisite}
	withFile := partly
	withFile.Findings = []transport.DBManagerFinding{{Code: string(dbmCodeOwnerFile), File: ownerFile}}
	p.dbManager.agentState.note(withFile, nil, time.Now())
	ctx := context.Background()

	block := p.dbmComponentBlockFor(ctx, false)
	if block.CanTurnOn || !block.CanTurnOff || block.State == nil || block.State.Code != string(dbmCodeOwnerFile) || block.State.Who != dbmWhoOwner ||
		!strings.Contains(block.State.Words["en"], ownerFile) || !strings.Contains(block.State.Words["tr"], ownerFile) {
		t.Fatalf("Components with the owner's file: %+v", block)
	}
	for _, finding := range block.Findings {
		if finding.Code == string(dbmCodeOwnerFile) {
			t.Fatalf("said twice: %+v", block.Findings)
		}
	}
	admin := p.dbmCardToolFor(ctx, dbmReaderAdmin, time.Now())
	if admin.CanTurnOn || admin.State == nil || admin.State.Code != string(dbmCodeOwnerFile) || admin.State.Who != dbmWhoOwner || !sameWords(*admin.State, *block.State) {
		t.Fatalf("the card with the owner's file: %+v", admin)
	}
	customer := p.dbmCardToolFor(ctx, dbmReaderCustomer, time.Now())
	if customer.CanTurnOn || customer.State == nil || customer.State.Code != string(dbmCodeNotAvailable) ||
		strings.Contains(customer.State.Words["en"], ownerFile) {
		t.Fatalf("the customer: %+v", customer)
	}
	// A failed read keeps the known file (D-024).
	p.dbManager.agentState.note(transport.DBManagerResponse{}, errors.New("no answer"), time.Now())
	if block = p.dbmComponentBlockFor(ctx, false); block.CanTurnOn || block.State == nil || block.State.Code != string(dbmCodeOwnerFile) {
		t.Fatalf("after a failed read: %+v", block)
	}
	// The owner moved it away: partly installed again, Turn on and Turn off offered.
	p.dbManager.agentState.note(partly, nil, time.Now())
	block = p.dbmComponentBlockFor(ctx, false)
	if !block.CanTurnOn || !block.CanTurnOff || block.State == nil || block.State.Code != string(dbmCodePartlyInstalled) {
		t.Fatalf("Components without the owner's file: %+v", block)
	}
	if admin = p.dbmCardToolFor(ctx, dbmReaderAdmin, time.Now()); !admin.CanTurnOn || admin.State == nil || admin.State.Code != string(dbmCodePartlyInstalled) {
		t.Fatalf("the card without the owner's file: %+v", admin)
	}
}
