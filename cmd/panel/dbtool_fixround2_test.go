package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice B1, second fix round after the second independent review (30
// November 2026). Test values only: no real cookie, pass or proof appears
// here.

// Point 3: the check for a Node.js site recorded on 1924 that cannot be read
// (a busy database at the start) never ends in a bind: it is a conflict of
// its own, said as such, and Try again asks again.
func TestDBToolsDoorNeverBindsOnAnUnreadSiteCheck(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	f := newDoorFixture(t)
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error {
		_ = listener.Close()
		return http.ErrServerClosed
	})
	db := f.panel.db.GetDB()
	if _, err := db.Exec(`ALTER TABLE sites RENAME TO sites_unread`); err != nil {
		t.Fatal(err)
	}
	l := &f.panel.dbTools.listener
	l.started, l.state, l.names = false, "", nil
	f.panel.startDBToolsDoor(doorTLSConfig(t), true)
	if view := f.panel.dbToolsListenerView(); bound != 0 || view.State != dbToolsStateConflict || view.Cause != dbToolsCauseUnchecked {
		t.Fatalf("at the start: bound %d times, %+v", bound, view)
	}
	lines := f.panel.dbToolsProblems([]serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}, true)
	if len(lines) != 1 || lines[0].Kind != "dbtools_port_unchecked" || lines[0].Action.Kind != "retry_dbtools_port" || lines[0].Actor != "administrator" {
		t.Fatalf("the Problems now line: %+v", lines)
	}
	// A pass request (its own Try again) asks again and still does not bind.
	l.tried = time.Time{}
	if recorder, _ := f.mint(t, doorAdminID, "phpmyadmin"); bound != 0 || recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), `"reason":"unchecked"`) {
		t.Fatalf("at a pass request: bound %d times, %d %s", bound, recorder.Code, recorder.Body.String())
	}
	// The check reads again: Try again opens the door.
	if _, err := db.Exec(`ALTER TABLE sites_unread RENAME TO sites`); err != nil {
		t.Fatal(err)
	}
	l.tried = time.Time{}
	if view := f.panel.bindDBToolsDoor(); bound != 1 || view.State != dbToolsStateListening {
		t.Fatalf("Try again after the check reads: bound %d times, %+v", bound, view)
	}
}

// Point 2: CelikPanel's firewall lets 1924 in only while the tools' door can
// use it. With a site (or another program, or an unread site check, or no
// HTTPS) on the port, the desired set has no 1924, the same sync takes it
// out, and the automatic step neither syncs nor claims its row; Problems now
// says on the conflict's own line when the firewall still lets it in. With
// the door listening, as before.
func TestDBToolsFirewallLetsThePortInOnlyWhileTheDoorCanUseIt(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: []string{"nginx", "phpmyadmin"}}
	panel := &Panel{}
	attachFirewallSyncTestAgent(t, panel, agent)
	l := &panel.dbTools.listener
	desired := func(name string) bool {
		t.Helper()
		tcp, _, err := panel.desiredFirewallPorts()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return slices.Contains(tcp, panellisten.DBToolsPort)
	}
	l.started, l.state = true, dbToolsStateListening
	if !desired("the door listening") {
		t.Fatal("the door listens and a tool is installed, yet 1924 is not in the desired set")
	}
	for _, cause := range []string{dbToolsCauseSite, dbToolsCauseOther, dbToolsCauseUnchecked} {
		l.state, l.cause, l.site = dbToolsStateConflict, cause, "node.example.test"
		if desired(cause) {
			t.Fatalf("a conflict (%s): 1924 is in the desired set", cause)
		}
	}
	// The same sync (an install's, the Firewall page's, the line's action)
	// takes it out.
	l.state, l.cause = dbToolsStateConflict, dbToolsCauseSite
	if err := panel.syncFirewall(context.Background()); err != nil {
		t.Fatal(err)
	}
	agent.mu.Lock()
	requests := agent.applyRequests
	agent.mu.Unlock()
	if len(requests) != 1 || slices.Contains(requests[0].TCPPorts, panellisten.DBToolsPort) || !slices.Contains(requests[0].TCPPorts, 1923) {
		t.Fatalf("the sync with a site on 1924: %+v", requests)
	}
	// No HTTPS on the panel: no door.
	l.state, l.cause, l.off = "", "", true
	if desired("off") {
		t.Fatal("without HTTPS 1924 is in the desired set")
	}
	// Before the door's start, a site recorded on 1924.
	f := newDoorFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO domains (id, subscription_id, name, status) VALUES (9933, 9822, 'held.example.test', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO sites (domain_id, document_root, project_type, app_port) VALUES (9933, '/srv/node', 'node', 1924)`); err != nil {
		t.Fatal(err)
	}
	panel.db = f.panel.db
	l.started, l.off = false, false
	if desired("starting with a site on 1924") {
		t.Fatal("before the start, with a site on 1924, 1924 is in the desired set")
	}

	// The automatic step.
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	saved := []any{dbToolsFirewallQuiet, dbToolsFirewallBegin, dbToolsFirewallStatus, dbToolsFirewallSyncLocked, readInstalledServices, dbToolsFirewallDesired}
	t.Cleanup(func() {
		dbToolsFirewallQuiet = saved[0].(func(*Panel, context.Context) bool)
		dbToolsFirewallBegin = saved[1].(func(*Panel, context.Context) (func(), bool))
		dbToolsFirewallStatus = saved[2].(func(*Panel, context.Context) (transport.FirewallStatusResponse, error))
		dbToolsFirewallSyncLocked = saved[3].(func(*Panel, context.Context) error)
		readInstalledServices = saved[4].(func(*Panel, context.Context) ([]string, error))
		dbToolsFirewallDesired = saved[5].(func(*Panel, context.Context) ([]int, []int, error))
	})
	var status transport.FirewallStatusResponse
	syncs := 0
	dbToolsFirewallQuiet = func(*Panel, context.Context) bool { return true }
	dbToolsFirewallBegin = func(*Panel, context.Context) (func(), bool) { return func() {}, true }
	dbToolsFirewallStatus = func(*Panel, context.Context) (transport.FirewallStatusResponse, error) { return status, nil }
	dbToolsFirewallSyncLocked = func(*Panel, context.Context) error { syncs++; return nil }
	readInstalledServices = func(*Panel, context.Context) ([]string, error) { return []string{"nginx", "phpmyadmin"}, nil }
	dbToolsFirewallDesired = func(*Panel, context.Context) ([]int, []int, error) { return []int{80, 443, 1923, 1924}, nil, nil }
	onlyMissing := transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{22, 80, 443, 1923}, SSHPorts: []int{22}}
	applied := transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{22, 80, 443, 1923, 1924}, SSHPorts: []int{22}}
	row := func() bool {
		t.Helper()
		opened, err := dbToolsFirewallOpenedBefore(&Panel{db: database}, context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return opened
	}
	stepper := &Panel{db: database}
	sl := &stepper.dbTools.listener
	sl.started, sl.state, sl.cause, sl.site = true, dbToolsStateConflict, dbToolsCauseSite, "node.example.test"
	for _, x := range []struct {
		name   string
		status transport.FirewallStatusResponse
	}{{"1924 missing", onlyMissing}, {"1924 let in", applied}} {
		status = x.status
		if done := stepper.dbToolsFirewallStepOnce(context.Background(), time.Now().Add(-dbToolsFirewallFirstWait-time.Second)); done || syncs != 0 || row() {
			t.Fatalf("a site on 1924, %s: done=%v synced %d times, row %v", x.name, done, syncs, row())
		}
	}
	// Problems now: the firewall still lets 1924 in - said on the site's own
	// line, with the firewall action; no "not let in" line beside it.
	installed := []serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}
	stepper.dbTools.firewall.set(dbToolsFirewallFailed, time.Now())
	status = applied
	lines := stepper.dbToolsProblems(installed, true)
	if len(lines) != 1 || lines[0].Kind != "dbtools_port_site" || lines[0].Reason != dbToolsFirewallOpenReason {
		t.Fatalf("a site on 1924 with the port let in: %+v", lines)
	}
	status = onlyMissing
	stepper.dbTools.firewall.set("", time.Now())
	if lines := stepper.dbToolsProblems(installed, true); len(lines) != 1 || lines[0].Reason != "" {
		t.Fatalf("a site on 1924 with the port closed: %+v", lines)
	}
	// The panel's own port is let in for the panel: nothing to close.
	sl.cause = dbToolsCausePanel
	status = applied
	stepper.dbTools.firewall.set("", time.Now())
	if lines := stepper.dbToolsProblems(installed, true); len(lines) != 1 || lines[0].Kind != "dbtools_port_panel" || lines[0].Reason != "" {
		t.Fatalf("the panel's own port: %+v", lines)
	}
	// The door listening: as before - synced once, the row claimed.
	sl.state, sl.cause, sl.site = dbToolsStateListening, "", ""
	status = onlyMissing
	if done := stepper.dbToolsFirewallStepOnce(context.Background(), time.Now().Add(-dbToolsFirewallFirstWait-time.Second)); !done || syncs != 1 || !row() {
		t.Fatalf("the door listening: done=%v synced %d times, row %v", done, syncs, row())
	}
}

// Point 4a: the "not let in" line goes when its cause goes - whenever a read
// of the firewall (Problems now's own, the tools card's, the Firewall
// page's) shows 1924 applied, whoever let it in.
func TestDBToolsFirewallLineGoesWhenThePortIsLetIn(t *testing.T) {
	saved := dbToolsFirewallStatus
	t.Cleanup(func() { dbToolsFirewallStatus = saved })
	status := transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{22, 80, 443, 1923}, SSHPorts: []int{22}}
	dbToolsFirewallStatus = func(*Panel, context.Context) (transport.FirewallStatusResponse, error) { return status, nil }
	p := &Panel{}
	p.dbTools.listener.started, p.dbTools.listener.state = true, dbToolsStateListening
	installed := []serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}
	f := &p.dbTools.firewall
	f.set(dbToolsFirewallNotOpened, time.Now())
	if lines := p.dbToolsProblems(installed, true); len(lines) != 1 || lines[0].Kind != "dbtools_firewall" || lines[0].Reason != dbToolsFirewallNotOpened {
		t.Fatalf("1924 not let in: %+v", lines)
	}
	// 1924 let in another way (a tool's installation sync, the Firewall
	// page): Problems now's next read (at most once a minute) ends the line.
	status.TCPPorts = append(status.TCPPorts, 1924)
	f.mu.Lock()
	f.observedAt = time.Now().Add(-2 * dbToolsFirewallViewFresh)
	f.mu.Unlock()
	if lines := p.dbToolsProblems(installed, true); len(lines) != 0 {
		t.Fatalf("1924 let in, yet the line stays: %+v", lines)
	}
	// A failed sync's line, through the tools card's read.
	f.set(dbToolsFirewallFailed, time.Now())
	if view := p.dbToolsFirewallView(context.Background()); view != dbToolsFirewallApplied {
		t.Fatalf("the card after 1924 was let in: %s", view)
	}
	if shown, _, reason := f.failure(); shown {
		t.Fatalf("the card's read left the line (%s)", reason)
	}
	// The Firewall page's read.
	f.set(dbToolsFirewallNotOpened, time.Now())
	agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, 1923, 1924}}}
	attachFirewallSyncTestAgent(t, p, agent)
	if _, err := p.readFirewallStatus(); err != nil {
		t.Fatal(err)
	}
	if shown, _, reason := f.failure(); shown {
		t.Fatalf("the Firewall page's read left the line (%s)", reason)
	}
}

// Point 5: one account cannot push other people's tool sign-ins out (a
// cap of jars per account, its own oldest first; the total limit stays);
// an answer that only deletes creates and evicts no jar; Max-Age > 0 wins
// over a past Expires (RFC 6265 5.3); Set-Cookie2 never reaches the browser.
func TestDBToolsCookieJarKeepsOtherAccountsAndHonoursMaxAge(t *testing.T) {
	var jars dbToolsJars
	now := time.Now()
	keep := func(key dbToolsJarKey, at time.Time) {
		jars.store(key, []*http.Cookie{{Name: "pmaUser-1", Value: "test-value"}}, "/dbtool/phpmyadmin/", at)
	}
	others := make([]dbToolsJarKey, 0, 20)
	for i := 0; i < 20; i++ {
		key := dbToolsJarKey{session: fmt.Sprintf("other%d", i), tool: "phpmyadmin", account: 1000 + i}
		others = append(others, key)
		keep(key, now.Add(-time.Hour))
	}
	// One account signs in again and again (its jars are the newest).
	var own []dbToolsJarKey
	for i := 0; i < dbToolsJarsPerAccountMax+5; i++ {
		key := dbToolsJarKey{session: fmt.Sprintf("own%d", i), tool: "phpmyadmin", account: 7}
		own = append(own, key)
		keep(key, now.Add(time.Duration(i)*time.Millisecond))
	}
	for _, key := range others {
		if jars.count(key) == 0 {
			t.Fatalf("another account's jar %s was pushed out", key.session)
		}
	}
	for i, key := range own {
		if gone := jars.count(key) == 0; gone != (i < 5) {
			t.Fatalf("the account's jar %d: gone=%v (its own oldest go first, %d kept)", i, gone, dbToolsJarsPerAccountMax)
		}
	}
	// An answer that only deletes: no jar made, nothing pushed out.
	jars.mu.Lock()
	before := len(jars.jars)
	jars.mu.Unlock()
	deletes := dbToolsJarKey{session: "deletes", tool: "phpmyadmin", account: 8}
	jars.store(deletes, []*http.Cookie{{Name: "pmaUser-1", Value: "deleted", MaxAge: -1}, {Name: "pma_lang", Value: ""}}, "/", now)
	jars.mu.Lock()
	after, made := len(jars.jars), jars.jars[deletes] != nil
	jars.mu.Unlock()
	if made || after != before {
		t.Fatalf("an answer of deletions made a jar (%v) or changed the count %d -> %d", made, before, after)
	}
	// Max-Age > 0 wins over an Expires in the past; Max-Age=0 deletes
	// whatever Expires says.
	key := dbToolsJarKey{session: "max-age", tool: "phpmyadmin", account: 9}
	jars.store(key, []*http.Cookie{{Name: "phpMyAdmin", Value: "test-session", MaxAge: 3600, Expires: now.Add(-time.Hour)}}, "/", now)
	if got := jars.header(key, "/", now); got != "phpMyAdmin=test-session" {
		t.Fatalf("Max-Age 3600 with a past Expires: %q", got)
	}
	jars.store(key, []*http.Cookie{{Name: "phpMyAdmin", Value: "test-session", MaxAge: -1, Expires: now.Add(time.Hour)}}, "/", now)
	if got := jars.header(key, "/", now); got != "" {
		t.Fatalf("Max-Age=0 with a future Expires: %q", got)
	}
	// Set-Cookie2 is removed outward like Set-Cookie.
	header := http.Header{"Set-Cookie": {"a=1"}, "Set-Cookie2": {`b="2"; Version="1"`}}
	filterToolResponseHeader(header)
	if len(header.Values("Set-Cookie")) != 0 || len(header.Values("Set-Cookie2")) != 0 {
		t.Fatalf("a tool's cookie header reached the browser: %v", header)
	}
}
