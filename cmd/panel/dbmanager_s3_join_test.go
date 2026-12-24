package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/languages"
)

// Slice S3, the two sides joined (13 December 2026): the planner's decisions
// where the Go and the web meet. Test values only.

// (c) can_turn_on is one rule for the card's tool and the Components block;
// and the administrator who cannot turn the tool on here reads why.
func TestDBManagerJoinCanTurnOnIsOneRule(t *testing.T) {
	b := newDBMPartB(t)
	off := false
	block := func() *dbmComponentBlock {
		t.Helper()
		services := b.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &off}})
		return services[0].DBManager
	}
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	b.setListener(dbmListenerClosed, string(dbmCodeOff), "")
	_, admin := b.cardList(t, doorAdminID)
	if !admin.Tool.CanTurnOn || !block().CanTurnOn {
		t.Fatalf("off, carried, an engine: card %v block %v", admin.Tool.CanTurnOn, block().CanTurnOn)
	}
	raw, _ := json.Marshal(block())
	if !strings.Contains(string(raw), `"can_turn_on":true`) {
		t.Fatalf("the block does not carry can_turn_on: %s", raw)
	}
	// Listening: nothing to turn on.
	b.setListener(dbmListenerListening, "", "")
	if _, admin = b.cardList(t, doorAdminID); admin.Tool.CanTurnOn || block().CanTurnOn {
		t.Fatal("can_turn_on while the door listens")
	}
	// Being turned off.
	b.setListener(dbmListenerClosed, string(dbmCodeOff), "")
	b.panel.dbManager.beginRemoving()
	cardTurning, blockTurning := false, false
	_, admin = b.cardList(t, doorAdminID)
	cardTurning, blockTurning = admin.Tool.CanTurnOn, block().CanTurnOn
	b.panel.dbManager.mu.Lock()
	b.panel.dbManager.removing--
	b.panel.dbManager.mu.Unlock()
	if cardTurning || blockTurning {
		t.Fatal("can_turn_on while the tool is being turned off")
	}
	// No database engine: neither offers it, and the administrator reads
	// why with its fix; a customer still reads that the tool is off.
	swapS3(t, true, map[string]bool{"nginx": true}, dbToolsFirewallApplied)
	_, admin = b.cardList(t, doorAdminID)
	_, customer := b.cardList(t, doorCustomerID)
	if admin.Tool.CanTurnOn || block().CanTurnOn {
		t.Fatal("can_turn_on without an engine")
	}
	if admin.Tool.State == nil || admin.Tool.State.Code != string(dbmCodeNoEngine) || admin.Tool.State.Next != "install_engine" {
		t.Fatalf("the administrator's state without an engine: %+v", admin.Tool.State)
	}
	if state := block().State; state == nil || state.Code != string(dbmCodeNoEngine) {
		t.Fatalf("the block's state without an engine: %+v", state)
	}
	if customer.Tool.State == nil || customer.Tool.State.Code != string(dbmCodeOff) || customer.Tool.State.Next != "none" {
		t.Fatalf("the customer's state without an engine: %+v", customer.Tool.State)
	}
	// No carried program.
	swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	if _, admin = b.cardList(t, doorAdminID); admin.Tool.CanTurnOn || block().CanTurnOn ||
		admin.Tool.State == nil || admin.Tool.State.Code != string(dbmCodeNotCarried) {
		t.Fatalf("no program: %+v", admin.Tool)
	}
}

// (e) "It comes with the panel" is said once: by the entry's description,
// never again by the block.
func TestDBManagerJoinComesWithPanelSaidOnce(t *testing.T) {
	f := newDBMFixture(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	installed := true
	services := f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &installed}})
	raw, err := json.Marshal(services[0].DBManager)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "comes_with_panel") || strings.Contains(strings.ToLower(string(raw)), "comes with the panel") {
		t.Fatalf("the block says it again: %s", raw)
	}
	if !strings.Contains(core.DBManagerComponent.Description, "comes with the panel") {
		t.Fatal("the entry's description no longer says it")
	}
}

// A row's state is null exactly when its Open is pressable, in a build
// without the screens too (the web reads any other answer as a broken
// contract and would show "could not be read").
func TestDBManagerJoinRowStateNullExactlyWhenOpen(t *testing.T) {
	b := newDBMPartB(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	check := func(name string, list dbmCardList) {
		t.Helper()
		if len(list.Databases) == 0 {
			t.Fatalf("%s: no rows", name)
		}
		for _, row := range list.Databases {
			if row.Open != (row.State == nil) {
				t.Fatalf("%s: row %+v", name, row)
			}
		}
	}
	b.setListener(dbmListenerListening, "", "")
	_, list := b.cardList(t, doorCustomerID)
	check("listening", list)
	screens := dbManagerScreens
	dbManagerScreens = nil
	t.Cleanup(func() { dbManagerScreens = screens })
	b.setListener(dbmListenerClosed, string(dbmCodeNoScreens), "")
	for _, user := range []int{doorCustomerID, doorAdminID} {
		_, list = b.cardList(t, user)
		// S3 fix round 1 (decision 4): a customer reads the one general code.
		want := string(dbmCodeNoScreens)
		if user == doorCustomerID {
			want = string(dbmCodeNotAvailable)
		}
		if list.Tool.Offered || list.Tool.CanTurnOn || list.Tool.State == nil || list.Tool.State.Code != want {
			t.Fatalf("no screens, tool %+v", list.Tool)
		}
		check("no screens", list)
	}
}

// (a) and (b): "turn on" is never "aç" in Turkish, and no sentence sends the
// reader to a "Services" page; where no screen shows what is meant, the
// administrator's words name the server's log with its command.
func TestDBManagerJoinWordsNamePlacesThatExist(t *testing.T) {
	turnOnAsOpen := []string{"Aç çalış", "Aç birazdan çalış", "açılıyor ya da kapatılıyor", "aracı açın", "Buradan açın", "Buradan yeniden açın",
		"aracı açarsınız", "yeniden açarsınız", "Açılıp açılmayacağına", "açılıp açılmayacağına", "kısmen açık", "aracı açmak"}
	saw := map[string]bool{}
	check := func(code string, words [2]string) {
		t.Helper()
		if strings.Contains(words[0], "Services") || strings.Contains(words[1], "Hizmetler") {
			t.Fatalf("%s sends the reader to Services: %q", code, words[0])
		}
		for _, wrong := range turnOnAsOpen {
			if strings.Contains(words[1], wrong) {
				t.Fatalf("%s: %q reads as Open: %q", code, wrong, words[1])
			}
		}
		for i, sentence := range words {
			if strings.Contains(sentence, "journalctl") {
				saw[code] = true
				if !strings.Contains(sentence, "sudo journalctl -u celikpanel-agent") && !strings.Contains(sentence, "sudo journalctl -u {unit}") &&
					!strings.Contains(sentence, "sudo journalctl -u celikpanel-panel") &&
					!strings.Contains(sentence, "sudo journalctl -u celikpanel-dbmanager") && !strings.Contains(sentence, "sudo journalctl -u 'celikpanel-dbmanager*'") {
					t.Fatalf("%s (%d): the log is named without its command: %q", code, i, sentence)
				}
			}
		}
	}
	for code := range dbmStates {
		for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
			state := dbmStateOf(code, reader, 0, 0)
			check(string(code), [2]string{state.Words["en"], state.Words["tr"]})
		}
	}
	for code, words := range dbmWords {
		check(string(code), bothWords(words))
	}
	for code, words := range dbmAdminWords {
		check(string(code), bothWords(words))
	}
	for work := range dbmOwedWords {
		state := dbmOwedState(work)
		check("owed "+work, [2]string{state.Words["en"], state.Words["tr"]})
	}
	check("removal note", [2]string{dbmRemovalNote["en"], dbmRemovalNote["tr"]})
	check("firewall note", [2]string{dbmFirewallOffWords["en"], dbmFirewallOffWords["tr"]})
	// S3 fix round 2 (decision 1): the door's firewall notes beside "ready" and beside a closed door.
	for _, words := range []languages.Words{dbmFirewallLetInWords, dbmFirewallLeftInWords, dbmFirewallLeftInTriedWords} {
		check("firewall note", [2]string{words["en"], words["tr"]})
	}
	// Fix round 2 (decision 2): the refused turn-off's sentences.
	for code, words := range dbmTurnOffWords {
		check("turn off "+string(code), [2]string{words["en"], words["tr"]})
	}
	check("turn off", [2]string{dbmTurnOffGeneralWords["en"], dbmTurnOffGeneralWords["tr"]})
	if !saw["firewall note"] {
		t.Fatalf("the firewall note after the tries no longer names the panel's log")
	}
	for _, code := range []dbmCode{dbmCodeStopFailed, dbmCodeAgentAway, dbmCodeRecordUnread, dbmCodeUnitFailed} {
		if !saw[string(code)] {
			t.Fatalf("%s no longer names the server's log", code)
		}
	}
	// Where the unit is known, its own log; the stop the owner runs.
	unit := dbmStateOf(dbmCodeUnitFailed, dbmReaderAdmin, 0, 0, "unit", "celikpanel-dbmanager@7.service")
	if !strings.Contains(unit.Words["en"], "sudo journalctl -u celikpanel-dbmanager@7.service") || !strings.Contains(unit.Words["tr"], "sudo journalctl -u celikpanel-dbmanager@7.service") {
		t.Fatalf("the unit's log: %+v", unit.Words)
	}
	// The engine that is stopped is started where the card's link opens:
	// its page under Components.
	engine := dbmStateOf(dbmCodeEngineDown, dbmReaderCustomer, 0, 0)
	if !strings.Contains(engine.Words["en"], "Components") || !strings.Contains(engine.Words["tr"], "Bileşenler") {
		t.Fatalf("the stopped engine: %+v", engine.Words)
	}
}
