package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S3, fix round 1 (13 December 2026). Test values only; no test prints
// a body that could carry a secret.

// ---- decision 1: port 1925 follows the door ----

// dbmBeat is one beat of the door's timer, waiting for the background work
// it started.
func dbmBeat(p *Panel, now time.Time) {
	p.dbmTick(now)
	p.dbManager.run.work.Wait()
}

// (Fix round 2 of S3: the door's step never lets 1925 in; its tests are in
// dbmanager_s3_fix2_test.go.)

// The firewall note reads only what the door's timer last read: a read that
// failed is kept for its minute; nothing is read while the door has not
// started.
func TestDBManagerFirewallNoteReadsTheTimersReading(t *testing.T) {
	p := &Panel{}
	swapDBManagerScreens(t, &fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>screens</title>")}})
	firewallRead := dbmFirewallRead
	t.Cleanup(func() { dbmFirewallRead = firewallRead })
	var reads atomic.Int32
	status := FirewallStatusResp{Enabled: false}
	var readErr error
	dbmFirewallRead = func(*Panel, context.Context) (FirewallStatusResp, error) {
		reads.Add(1)
		return status, readErr
	}
	dbmSetListener(p, dbmListenerListening, "", "")
	now := time.Now()
	p.dbmFirewallRefresh(now)
	if reads.Load() != 0 {
		t.Fatal("a door that never started read the firewall")
	}
	p.dbManager.fwFollow.started = now.Add(-time.Hour)
	p.dbmFirewallRefresh(now)
	if reads.Load() != 1 || dbmFirewallObserved(p, context.Background()) != dbToolsFirewallOff {
		t.Fatalf("the first read: %d reads, %q", reads.Load(), dbmFirewallObserved(p, context.Background()))
	}
	if note, action := p.dbmFirewallNote(context.Background(), true, true); note == nil || note["en"] != dbmFirewallOffWords["en"] || action != "" {
		t.Fatal("the firewall is off, yet no note")
	}
	p.dbmFirewallRefresh(now.Add(30 * time.Second))
	if reads.Load() != 1 {
		t.Fatal("read twice within the minute")
	}
	readErr = errors.New("the Agent did not answer")
	p.dbmFirewallRefresh(now.Add(time.Minute))
	if reads.Load() != 2 || dbmFirewallObserved(p, context.Background()) != dbToolsFirewallUnknown {
		t.Fatal("a failed read was not kept")
	}
	p.dbmFirewallRefresh(now.Add(90 * time.Second))
	if reads.Load() != 2 {
		t.Fatal("a failed read was not kept for its minute")
	}
	for i := 0; i < 5; i++ {
		_, _ = p.dbmFirewallNote(context.Background(), true, true)
	}
	if reads.Load() != 2 {
		t.Fatal("the note read the firewall")
	}
}

// ---- decision 5: reads stay reads ----

// A read of the card computes a subscription's rights once and reads
// "being turned on or off" once; Components reads it once; neither calls the
// Agent.
func TestDBManagerReadsComputeOnce(t *testing.T) {
	b := newDBMPartB(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	b.setListener(dbmListenerListening, "", "")
	var turning, rights atomic.Int32
	active, effective := dbmActiveToolOperation, dbmEffectiveRights
	t.Cleanup(func() { dbmActiveToolOperation, dbmEffectiveRights = active, effective })
	dbmActiveToolOperation = func(p *Panel, ctx context.Context) (bool, error) {
		turning.Add(1)
		return active(p, ctx)
	}
	dbmEffectiveRights = func(p *Panel, ctx context.Context, subscription int64) (*effectiveRights, error) {
		rights.Add(1)
		return effective(p, ctx, subscription)
	}
	calls := len(b.agent.calls)
	_, list := b.cardList(t, doorCustomerID)
	if len(list.Databases) < 2 {
		t.Fatalf("the fixture lists %d rows", len(list.Databases))
	}
	if turning.Load() != 1 || rights.Load() != 1 {
		t.Fatalf("one read of %d rows: %d turning reads, %d rights reads", len(list.Databases), turning.Load(), rights.Load())
	}
	turning.Store(0)
	installed := true
	b.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &installed}})
	if turning.Load() != 1 {
		t.Fatalf("Components read turning %d times", turning.Load())
	}
	if len(b.agent.calls) != calls {
		t.Fatal("a read called the Agent")
	}
}

// ---- decision 6: no literal placeholder ----

// Every code, both readers, both languages, no values given: no "{" and no
// "not named" in the sentence, on the card's state and on the door's own
// answer; values given are named.
func TestDBManagerNoPlaceholderLeft(t *testing.T) {
	codes := map[dbmCode]bool{}
	for code := range dbmStates {
		codes[code] = true
	}
	for code := range dbmWords {
		codes[code] = true
	}
	for code := range dbmAgentAdminWords {
		codes[code] = true
	}
	for code := range dbmCardAdminWords {
		codes[code] = true
	}
	check := func(what string, code dbmCode, words ...string) {
		t.Helper()
		for _, w := range words {
			if strings.Contains(w, "{") || strings.Contains(w, "}") || strings.Contains(w, "not named") || strings.Contains(w, "adı verilmedi") || w == "" {
				t.Fatalf("%s %s: %q", what, code, w)
			}
		}
	}
	for code := range codes {
		for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
			state := dbmStateOf(code, reader, 0, 0)
			check("state", code, state.Words["en"], state.Words["tr"])
			for _, admin := range []bool{false, true} {
				recorder := httptest.NewRecorder()
				writeDBManagerErrorJSON(recorder, http.StatusConflict, code, 0, admin, 0)
				var body dbmErrorBody
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				check("door answer", code, body.Error.Message, body.Error.MessageTR)
			}
		}
	}
	// Values given are named, in both languages.
	state := dbmStateOf(dbmCodeTemplateChanged, dbmReaderAdmin, 0, 0, "file", "/etc/systemd/system/celikpanel-dbmanager@.service")
	if !strings.Contains(state.Words["en"], "/etc/systemd/system/celikpanel-dbmanager@.service") || !strings.Contains(state.Words["tr"], "/etc/systemd/system/celikpanel-dbmanager@.service") {
		t.Fatalf("the file is not named: %q", state.Words["en"])
	}
	state = dbmStateOf(dbmCodePortSite, dbmReaderAdmin, 0, 0, "site", "node.example.test")
	if !strings.Contains(state.Words["en"], "node.example.test") || !strings.Contains(state.Words["tr"], "node.example.test") {
		t.Fatalf("the site is not named: %q", state.Words["en"])
	}
	state = dbmStateOf(dbmCodeReducedByOwner, dbmReaderAdmin, 0, 0, "setting", "PrivateNetwork=no", "file", "/etc/systemd/system/celikpanel-dbmanager@.service.d/x.conf")
	if !strings.Contains(state.Words["en"], "PrivateNetwork=no") || !strings.Contains(state.Words["tr"], "x.conf") {
		t.Fatalf("the setting is not named: %q", state.Words["en"])
	}
	if len(dbmUnnamedWords) == 0 {
		t.Fatal("no unnamed sentences")
	}
	for code, words := range dbmUnnamedWords {
		check("unnamed", code, words["en"], words["tr"])
	}
}

// ---- decision 2: partly installed and an unreadable record ----

// dbmRunningDoor is a door that started (its configuration held) and listens.
func dbmRunningDoor(t *testing.T) *Panel {
	t.Helper()
	p := &Panel{}
	swapDBManagerScreens(t, &fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>screens</title>")}})
	l := &p.dbManager.listener
	l.mu.Lock()
	l.started, l.stopped, l.config = true, true, &tls.Config{}
	l.mu.Unlock()
	dbmSetListener(p, dbmListenerListening, "", "")
	return p
}

// A listening door and a reading of a tool partly installed: the timer closes
// the door with that code, 1925 leaves the firewall's set, Components offers
// both Turn on and Turn off, and the administrator reads the partly installed
// words; the door stays closed with the code while the reading stays.
func TestDBManagerPartlyInstalledClosesTheDoor(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	p := dbmRunningDoor(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	installedRead := dbManagerInstalledRead
	t.Cleanup(func() { dbManagerInstalledRead = installedRead })
	dbManagerInstalledRead = func(*Panel, context.Context) (bool, error) {
		return false, &dbmInstallStateError{code: string(dbmCodePartlyInstalled)}
	}
	if p.dbmDoorCannotUsePort(nil) {
		t.Fatal("a listening door cannot use 1925")
	}
	dbmBeat(p, time.Now())
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening || p.dbmDoorListening() || view.Code != string(dbmCodePartlyInstalled) {
		t.Fatalf("the door after a partly installed reading: %+v", view)
	}
	if !p.dbmDoorCannotUsePort(nil) {
		t.Fatal("1925 stays in the set for a partly installed tool")
	}
	// The next beat reads it again (rebind) and keeps the code.
	dbmBeat(p, time.Now().Add(time.Minute))
	if view = p.dbManagerListenerView(); view.Code != string(dbmCodePartlyInstalled) || view.State == dbmListenerListening {
		t.Fatalf("the rebind changed the code: %+v", view)
	}
	block := p.dbmComponentBlockFor(context.Background(), false)
	if !block.CanTurnOn || !block.CanTurnOff || block.State == nil || block.State.Code != string(dbmCodePartlyInstalled) ||
		block.State.Words["en"] != dbmCardAdminWords[dbmCodePartlyInstalled]["en"] || block.State.Words["tr"] != dbmCardAdminWords[dbmCodePartlyInstalled]["tr"] {
		t.Fatalf("Components for a partly installed tool: %+v", block)
	}
	// Nothing to turn off on a tool that is off.
	dbmSetListener(p, dbmListenerClosed, string(dbmCodeOff), "")
	if block = p.dbmComponentBlockFor(context.Background(), false); block.CanTurnOff || !block.CanTurnOn {
		t.Fatalf("Components for a tool that is off: %+v", block)
	}
	// While it is being turned on, the reading from before is "turning on".
	dbmSetListener(p, dbmListenerClosed, string(dbmCodePartlyInstalled), "")
	p.dbManager.turned.mark(time.Now().Add(time.Minute))
	if got := p.dbmTurning(context.Background(), time.Now()); got != dbmTurningOn {
		t.Fatalf("turning %q on the reading from before", got)
	}
	if p.dbmDoorSettled() {
		t.Fatal("the reading from before settled the install's wait")
	}
}

// An unreadable record fails closed: the door closes with the code, no Turn
// on is offered, and the administrator reads the record's words.
func TestDBManagerUnreadableRecordFailsClosed(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	p := dbmRunningDoor(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	installedRead := dbManagerInstalledRead
	t.Cleanup(func() { dbManagerInstalledRead = installedRead })
	dbManagerInstalledRead = func(*Panel, context.Context) (bool, error) {
		return false, &dbmInstallStateError{code: string(dbmCodeRecordUnread)}
	}
	dbmBeat(p, time.Now())
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening || view.Code != string(dbmCodeRecordUnread) || !p.dbmDoorCannotUsePort(nil) {
		t.Fatalf("the door after an unreadable record: %+v", view)
	}
	block := p.dbmComponentBlockFor(context.Background(), false)
	if block.CanTurnOn || block.CanTurnOff || block.State == nil || block.State.Code != string(dbmCodeRecordUnread) ||
		block.State.Words["en"] != dbmAgentAdminWords[dbmCodeRecordUnread]["en"] {
		t.Fatalf("Components for an unreadable record: %+v", block)
	}
	admin := p.dbmToolStateFor(context.Background(), dbmReaderAdmin, p.dbmTurning(context.Background(), time.Now()))
	if admin == nil || admin.Code != string(dbmCodeRecordUnread) {
		t.Fatalf("the card's state: %+v", admin)
	}
	// A read that failed keeps the door listening (it is not a reading).
	dbmSetListener(p, dbmListenerListening, "", "")
	dbManagerInstalledRead = func(*Panel, context.Context) (bool, error) { return false, errors.New("the Agent did not answer") }
	dbmBeat(p, time.Now())
	if !p.dbmDoorListening() {
		t.Fatal("a failed read closed the door")
	}
}

// Decision 3: with an unreadable record the Agent's scan answers every other
// service and does not name the tool: CelikPanel's firewall set has no 1925
// and keeps every other rule; the Components entry shows the unreadable
// state and no Turn on.
func TestDBManagerUnreadableRecordInTheScan(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, &fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>screens</title>")}})
	swapS3(t, true, map[string]bool{"mariadb": true, "nginx": true}, dbToolsFirewallApplied)
	agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: []string{"nginx", "mariadb"}}
	panel := &Panel{}
	attachFirewallSyncTestAgent(t, panel, agent)
	dbmSetListener(panel, dbmListenerClosed, string(dbmCodeRecordUnread), "")
	tcp, _, err := panel.desiredFirewallPorts()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(tcp, panellisten.DBManagerPort) || !slices.Contains(tcp, 443) || !slices.Contains(tcp, 80) || !slices.Contains(tcp, 1923) {
		t.Fatalf("the firewall's set with an unreadable record: %v", tcp)
	}
	off := false
	services := panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &off}})
	block := services[0].DBManager
	if services[0].NotOffered || block == nil || block.CanTurnOn || block.CanTurnOff || block.State == nil || block.State.Code != string(dbmCodeRecordUnread) {
		t.Fatalf("Components with an unreadable record: %+v %+v", services[0], block)
	}
}

// The door's bind keeps the Agent's code.
func TestDBManagerBindKeepsTheAgentsCode(t *testing.T) {
	for _, code := range []dbmCode{dbmCodePartlyInstalled, dbmCodeRecordUnread, dbmCodeNotCarried} {
		if got := dbmNotInstalledCode(&dbmInstallStateError{code: string(code)}); got != string(code) {
			t.Fatalf("%s: %s", code, got)
		}
		if !dbmRebindCodes[string(code)] {
			t.Fatalf("%s is not read again by the timer", code)
		}
	}
	if dbmNotInstalledCode(nil) != string(dbmCodeOff) || dbmNotInstalledCode(&dbmInstallStateError{code: "DBM_SOMETHING"}) != string(dbmCodeOff) {
		t.Fatal("not installed is not DBM_OFF")
	}
}

// The install's wait settles only on a door that listens or a reason that
// does not pass by itself within it.
func TestDBManagerDoorSettledLeavesPassingStatesOut(t *testing.T) {
	p := &Panel{}
	for _, code := range []dbmCode{dbmCodeOff, dbmCodeStarting, dbmCodeStateUnknown, dbmCodeStopFailed, dbmCodePartlyInstalled, dbmCodeRecordUnread, dbmCodeNotCarried, ""} {
		dbmSetListener(p, dbmListenerClosed, string(code), "")
		if p.dbmDoorSettled() {
			t.Fatalf("%q counts as settled", code)
		}
	}
	for _, code := range []dbmCode{dbmCodePortSite, dbmCodePortInUse, dbmCodeNotHTTPS, dbmCodePlatformRefused} {
		dbmSetListener(p, dbmListenerClosed, string(code), "")
		if !p.dbmDoorSettled() {
			t.Fatalf("%q does not count as settled", code)
		}
	}
	dbmSetListener(p, dbmListenerListening, "", "")
	if !p.dbmDoorSettled() {
		t.Fatal("a door that listens is not settled")
	}
}

// ---- decision 8: "by itself" is said only where it is true ----

// TestDBManagerByItselfWordsAreTrue: owed work and a reload the service
// manager did not take are done the next time the tool is opened or turned
// on (cmd/agent dbmOwedWork), not by themselves; DBM_STARTING does not say
// the panel started (a turn-on has it too); a difference of the units is read
// again at the next Open; an instance that runs without its template is the
// server owner's to stop.
func TestDBManagerByItselfWordsAreTrue(t *testing.T) {
	const whenEN, whenTR = "the next time the tool is opened or turned on", "bir sonraki kez açıldığında ya da çalıştırıldığında"
	owed := [][2]string{bothWords(dbmAgentAdminWords[dbmCodeReloadFailed])}
	for _, work := range []string{"reload", "stop_sockets", "stop_instances", "something else"} {
		state := dbmOwedState(work)
		owed = append(owed, [2]string{state.Words["en"], state.Words["tr"]})
		if state.Who != dbmWhoNobody {
			t.Fatalf("%s: who %q", work, state.Who)
		}
	}
	for _, words := range owed {
		if !strings.Contains(words[0], whenEN) || !strings.Contains(words[1], whenTR) ||
			strings.Contains(words[0], "by itself") || strings.Contains(words[1], "kendiliğinden") {
			t.Fatalf("owed words: %q / %q", words[0], words[1])
		}
	}
	for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
		for _, words := range [][2]string{bothWords(dbmCardWordsOf(dbmCodeStarting, reader, 0, 0)), bothWords(dbmWordsOf(dbmCodeStarting, 0, reader == dbmReaderAdmin, 0))} {
			if !strings.Contains(words[0], "is getting ready") || strings.Contains(words[0], "panel started") ||
				!strings.Contains(words[1], "hazırlanıyor") || strings.Contains(words[1], "başladıktan") {
				t.Fatalf("starting (%d): %q / %q", reader, words[0], words[1])
			}
		}
	}
	for _, words := range [][2]string{bothWords(dbmAgentAdminWords[dbmCodeUnitsDiffer]), bothWords(dbmUnnamedWords[dbmCodeUnitsDiffer])} {
		if !strings.Contains(words[0], "the next Open reads it again") || !strings.Contains(words[1], "bir sonraki Aç onu yeniden okur") {
			t.Fatalf("units differ: %q / %q", words[0], words[1])
		}
	}
	if row := dbmStateFor(dbmCodeRunsNoTemplate); row.Who != dbmWhoOwner {
		t.Fatalf("runs without its template: who %q", row.Who)
	}
	if state := dbmStateOf(dbmCodeRunsNoTemplate, dbmReaderAdmin, 0, 0, "unit", "celikpanel-dbmanager@4.service"); state.Who != dbmWhoOwner ||
		!strings.Contains(state.Words["en"], "The server's owner stops it") {
		t.Fatalf("%+v", state)
	}
}

// ---- decision 9: a refused turn-off speaks the interface language ----

// TestDBManagerTurnOffRefusalCarriesTheState: the removal route answers the
// Agent's refusal of the tool's turn-off like the install's refusal, with
// the code's state for the administrator in both languages; a turn-off that
// went through names the owner's files it kept, and (decision 11) ends with
// the door's kick: the turning mark goes and the door's beat is asked for.
func TestDBManagerTurnOffRefusalCarriesTheState(t *testing.T) {
	f := newServiceOperationTestFixture(t)
	f.agent.installed["mariadb"] = true
	f.agent.installed[core.DBManagerServiceID] = true
	f.agent.uninstallAnswer = func(id string, resp *transport.UninstallServiceResponse) {
		if id == core.DBManagerServiceID {
			resp.Error, resp.ErrorCode = "the lease could not be confirmed", string(dbmCodeLeaseUnknown)
		}
	}
	recorder := postServiceUninstall(t, f, `{"service_id":"`+core.DBManagerServiceID+`"}`)
	var body struct {
		Error string       `json:"error"`
		Code  string       `json:"code"`
		State *dbmStateOut `json:"state"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict {
		t.Fatalf("refused: %d %v", recorder.Code, err)
	}
	// Fix round 2 (decision 2): a code Remove does not answer today reads the general turn-off sentence.
	want := dbmStateOf(dbmCodeLeaseUnknown, dbmReaderAdmin, 0, 0)
	want.Words = dbmTurnOffGeneralWords
	if body.Code != string(dbmCodeLeaseUnknown) || body.State == nil || !sameWords(*body.State, want) || body.Error != want.Words["en"] || want.Words["tr"] == "" {
		t.Fatalf("refused: %+v", body)
	}
	// Each code the Agent's Remove answers speaks of turning off, in both languages (fix round 2, decision 2).
	turnOff := map[dbmCode][2][]string{
		dbmCodeStopFailed: {{"was not turned off", "did not stop", "may still be running", "sudo journalctl -u celikpanel-panel", "turn the tool off again"},
			{"kapatılmadı", "durmadı", "hâlâ çalışıyor olabilir", "sudo journalctl -u celikpanel-panel", "yeniden kapatın"}},
		dbmCodeStopUnknown: {{"was not turned off", "could not be read", "Turn the tool off again", "sudo journalctl -u celikpanel-panel"},
			{"kapatılmadı", "okunamadı", "Aracı yeniden kapatın", "sudo journalctl -u celikpanel-panel"}},
		dbmCodeRecordUnread: {{"programs were stopped", "not turned off completely", "cannot read the tool's own record", "sudo journalctl -u celikpanel-panel", "turn the tool off again"},
			{"programları durduruldu", "tamamen kapatılmadı", "kendi kaydını okuyamıyor", "sudo journalctl -u celikpanel-panel", "yeniden kapatın"}},
		dbmCodeWriteFailed: {{"programs were stopped", "not turned off completely", "could be removed", "sudo journalctl -u celikpanel-panel", "Turn the tool off again; that completes it."},
			{"programları durduruldu", "tamamen kapatılmadı", "kaldırılamadı", "sudo journalctl -u celikpanel-panel", "Aracı yeniden kapatın; bu işi tamamlar."}},
		dbmCodeReloadFailed: {{"programs were stopped and its files removed", "not completely off", "Turn the tool off again", "sudo journalctl -u celikpanel-panel"},
			{"programları durduruldu ve dosyaları kaldırıldı", "tamamen kapalı değil", "Aracı yeniden kapatın", "sudo journalctl -u celikpanel-panel"}},
	}
	for code, phrases := range turnOff {
		f.agent.uninstallAnswer = func(id string, resp *transport.UninstallServiceResponse) {
			if id == core.DBManagerServiceID {
				resp.Error, resp.ErrorCode = "the Agent's message", string(code)
			}
		}
		recorder := postServiceUninstall(t, f, `{"service_id":"`+core.DBManagerServiceID+`"}`)
		body.State = nil
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusConflict || body.State == nil || body.Code != string(code) {
			t.Fatalf("%s: %d %v %+v", code, recorder.Code, err, body)
		}
		for i, sentence := range []string{body.State.Words["en"], body.State.Words["tr"]} {
			for _, phrase := range phrases[i] {
				if !strings.Contains(sentence, phrase) {
					t.Fatalf("%s (%d): %q lacks %q", code, i, sentence, phrase)
				}
			}
			for _, open := range []string{"Open", "Aç'a", "Aç’a", "açıldığında"} {
				if strings.Contains(sentence, open) {
					t.Fatalf("%s (%d): a turn-off sentence speaks of opening: %q", code, i, sentence)
				}
			}
		}
		if body.Error != body.State.Words["en"] {
			t.Fatalf("%s: error %q", code, body.Error)
		}
	}
	for _, words := range []languages.Words{dbmTurnOffGeneralWords} {
		if !strings.Contains(words["en"], "was not turned off") || !strings.Contains(words["tr"], "kapatılmadı") || strings.Contains(words["en"], "Open") {
			t.Fatalf("general: %+v", words)
		}
	}
	// Another component's refusal keeps its own answer.
	if dbmWriteRemovalRefusal(httptest.NewRecorder(), "mariadb", "", string(dbmCodeLeaseUnknown), "") ||
		dbmWriteRemovalRefusal(httptest.NewRecorder(), core.DBManagerServiceID, "", "INSTALL_REFUSED", "") {
		t.Fatal("a refusal that is not the tool's was answered as the tool's")
	}

	// Went through, with a file of the owner's kept.
	const kept = "/etc/systemd/system/celikpanel-dbmanager@.service"
	f.agent.uninstallAnswer = func(id string, resp *transport.UninstallServiceResponse) {
		resp.OwnerFilesKept = []string{kept}
	}
	f.panel.dbManager.turned.mark(time.Now().Add(time.Minute))
	select {
	case <-f.panel.dbManager.kickChan():
	default:
	}
	recorder = postServiceUninstall(t, f, `{"service_id":"`+core.DBManagerServiceID+`"}`)
	var done struct {
		Removed bool     `json:"removed"`
		Kept    []string `json:"owner_files_kept"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &done); err != nil || recorder.Code != http.StatusOK || !done.Removed || !slices.Equal(done.Kept, []string{kept}) {
		t.Fatalf("turned off: %d %+v %v", recorder.Code, done, err)
	}
	if f.panel.dbManager.turned.active(time.Now()) {
		t.Fatal("the turning mark outlived the turn-off")
	}
	select {
	case <-f.panel.dbManager.kickChan():
	default:
		t.Fatal("the turn-off did not ask the door for a beat")
	}
}

// ---- decision 11: the enter path's language; installs come only from an administrator ----

// TestDBManagerEnterRegistersInThePassLanguage (reviewer B's B7): the enter
// path itself registers the tool in the language the panel page sent with
// the pass, over the browser's own header; with none sent, the header's.
func TestDBManagerEnterRegistersInThePassLanguage(t *testing.T) {
	for _, c := range []struct{ body, header, want string }{
		{`{"language":"tr"}`, "en-US,en;q=0.9", "tr"},
		{`{"language":"en"}`, "tr-TR,tr;q=0.9", "en"},
		{`{}`, "tr-TR,tr;q=0.9", "tr"},
	} {
		b := newDBMPartB(t)
		recorder := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, c.body)
		var answer dbmPassAnswer
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
			t.Fatalf("pass: %d %s", recorder.Code, dbmPassCode(recorder))
		}
		dbmStartCodeOf(t, b.enter(answer.Pass, doorCustomerID, nil, map[string]string{"Accept-Language": c.header}))
		got := b.control.received()
		if len(got) != 1 {
			t.Fatalf("%s: the tool received %d requests", c.body, len(got))
		}
		if registration := dbmDecodeRegistration(t, got[0].body); registration.Language != c.want {
			t.Fatalf("%s with %s: registered in %q", c.body, c.header, registration.Language)
		}
	}
}

// dbmPanelCallersOf names the functions of this package's own files (no
// test file) that hold a call matching match ("Recv.Name" for a method).
func dbmPanelCallersOf(t *testing.T, match func(call *ast.CallExpr) bool) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			owner := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) == 1 {
				recv := fn.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				if id, ok := recv.(*ast.Ident); ok {
					owner = id.Name + "." + owner
				}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && match(call) {
					out = append(out, owner)
				}
				return true
			})
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestDBManagerOnlyAnAdministratorsInstallReachesTheAgent (reviewer B's B7):
// the panel asks the Agent to install a catalogue entry in one place,
// runServiceInstall, and only from an operation someone started: the
// Components install (handleServiceInstall, administrator only for the
// tool), its resume after a panel restart (a recorded operation, never a
// new one), an install with what it needs (runInstallTogether), a mail
// profile and the server setup's steps. Since slice S4 the tool is in the two
// database bundles (the administrator's own install of a bundle) and in the
// setup's "database_tool" step, only on a new server whose reviewed setup
// installs a database engine (TestS4SetupTurnsTheToolOnDecisionTable);
// it is in no mail profile and no install takes it along. No panel start and
// no step after an update installs an entry that is not installed:
// connectMailVirusScan (23 Dec 2026) asks for ClamAV by name, and only where
// ClamAV is installed and one package of it is missing. The
// Agent's side is cmd/agent TestDBManagerOnlyItsInstallCallTurnsItOn.
func TestDBManagerOnlyAnAdministratorsInstallReachesTheAgent(t *testing.T) {
	asks := dbmPanelCallersOf(t, func(call *ast.CallExpr) bool {
		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value == `"Agent.InstallService"` {
				return true
			}
		}
		return false
	})
	if !slices.Equal(asks, []string{"Panel.runServiceInstall"}) {
		t.Fatalf("the Agent is asked to install from %v", asks)
	}
	callers := dbmPanelCallersOf(t, func(call *ast.CallExpr) bool {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "runServiceInstall"
	})
	want := []string{"Panel.connectMailVirusScan", "Panel.ensureServerSetupChild", "Panel.handleServiceInstall", "Panel.resumeInterruptedServiceOperationWith", "Panel.runInstallTogether", "Panel.runMailProfileInstall"}
	if !slices.Equal(callers, want) {
		t.Fatalf("runServiceInstall is called from %v", callers)
	}
	// Of these, only the Components install names the tool: no mail profile
	// holds it, and no install takes it along as what another entry needs.
	for _, profile := range mailProfileDefinitions {
		if slices.Contains(profile.Services, core.DBManagerServiceID) {
			t.Fatalf("the mail profile %s installs the tool", profile.ID)
		}
	}
	if core.InstallableTogether(core.DBManagerServiceID) {
		t.Fatal("an install can take the tool along")
	}
}

// ---- decision 10: small things ----

// TestDBManagerComponentsKeepsEveryFindingAndSaysAFailedReading: a second
// protection finding is read among the findings (MINOR 2); when the last
// reading failed, the entry says so and the findings known before it stay
// (MINOR 3); the stop-failed words open the tool's door (the planner's nit).
func TestDBManagerComponentsKeepsEveryFindingAndSaysAFailedReading(t *testing.T) {
	f := newDBMFixture(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallOff)
	dbmSetListener(f.panel, dbmListenerListening, "", "")
	const drop = "/etc/systemd/system/celikpanel-dbmanager@.service.d/home.conf"
	f.panel.dbManager.agentState.note(transport.DBManagerResponse{OK: true, Findings: []transport.DBManagerFinding{
		{Code: string(dbmCodeProtUnknown), Setting: "IPAddressDeny=any IPAddressAllow=localhost"},
		{Code: string(dbmCodeReducedProt), Setting: "IPAddressDeny=any IPAddressAllow=localhost"},
		{Code: string(dbmCodeReducedByOwner), Setting: "BindPaths", File: drop},
	}}, nil, time.Now())
	codes := func(states []dbmStateOut) []string {
		out := []string{}
		for _, state := range states {
			out = append(out, state.Code)
		}
		return out
	}
	block := f.panel.dbmComponentBlockFor(context.Background(), true)
	if block.State != nil || block.Protection == nil || block.Protection.Code != string(dbmCodeReducedProt) ||
		!slices.Equal(codes(block.Findings), []string{string(dbmCodeProtUnknown), string(dbmCodeReducedByOwner)}) ||
		!strings.Contains(block.Findings[1].Words["en"], "BindPaths in "+drop) {
		t.Fatalf("protection %+v findings %+v", block.Protection, block.Findings)
	}

	// The next reading fails: the entry says so, and what was known stays.
	f.panel.dbManager.agentState.note(transport.DBManagerResponse{}, errors.New("no answer"), time.Now())
	block = f.panel.dbmComponentBlockFor(context.Background(), true)
	if block.State == nil || block.State.Code != string(dbmCodeAgentAway) || len(block.Findings) != 2 || block.Protection == nil {
		t.Fatalf("failed reading, installed: state %+v findings %+v", block.State, codes(block.Findings))
	}
	// Where the entry already has a state of its own, the failed reading is
	// said among the findings.
	dbmSetListener(f.panel, dbmListenerClosed, string(dbmCodePortInUse), "")
	block = f.panel.dbmComponentBlockFor(context.Background(), true)
	if block.State == nil || block.State.Code != string(dbmCodePortInUse) || !slices.Contains(codes(block.Findings), string(dbmCodeAgentAway)) {
		t.Fatalf("failed reading, a state of its own: state %+v findings %+v", block.State, codes(block.Findings))
	}
	// Not installed: the known findings are said to be from before too.
	dbmSetListener(f.panel, dbmListenerClosed, string(dbmCodeOff), "")
	block = f.panel.dbmComponentBlockFor(context.Background(), false)
	if !slices.Contains(codes(block.Findings), string(dbmCodeAgentAway)) {
		t.Fatalf("failed reading, not installed: state %+v findings %+v", block.State, codes(block.Findings))
	}

	words := dbmCardAdminWords[dbmCodeStopFailed]
	if !strings.Contains(words["en"], "opens the tool's door when that succeeds") || !strings.Contains(words["tr"], "başarınca aracın kapısını açar") {
		t.Fatalf("stop failed: %q", words)
	}
}

// TestDBManagerNotOfferedEntryShowsItsOwnState (MINOR 1): in a build
// without the program or the screens, the entry is still marked not offered
// (Install is closed) and its own state is the reason, in both languages;
// the web draws that state, not the shared label (web test).
func TestDBManagerNotOfferedEntryShowsItsOwnState(t *testing.T) {
	f := newDBMFixture(t)
	swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	dbmSetListener(f.panel, dbmListenerClosed, string(dbmCodeOff), "")
	off := false
	services := f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &off}})
	block := services[0].DBManager
	if !services[0].NotOffered || block == nil || block.State == nil || block.State.Code != string(dbmCodeNotCarried) ||
		block.State.Words["tr"] == "" || strings.Contains(block.State.Words["en"]+block.State.Words["tr"], "package") {
		t.Fatalf("%+v %+v", services[0], block)
	}
}
