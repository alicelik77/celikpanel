package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice B1: the tools' listener, its firewall step and port 1924's
// reservation (dbtool_listener.go, dbtool_firewall.go).

// doorTLSConfig is a self-signed certificate for doorHost and 192.0.2.10.
func doorTLSConfig(t *testing.T) *tls.Config {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: doorHost},
		DNSNames: []string{doorHost}, IPAddresses: []net.IP{net.ParseIP("192.0.2.10")},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
}

func swapDBToolsListener(t *testing.T, listen func(string) (net.Listener, error), serve func(*http.Server, net.Listener) error) {
	t.Helper()
	oldListen, oldServe := dbToolsListen, dbToolsServe
	dbToolsListen, dbToolsServe = listen, serve
	t.Cleanup(func() { dbToolsListen, dbToolsServe = oldListen, oldServe })
}

// serveUntilTestEnds is a stand-in for a door's server that keeps serving
// until the test is over (or the door's server is shut down), then lets the
// port go and ends as a closed server does. A stand-in that ended at once
// raced the door's own serve goroutine: it could mark the door stopped
// before the test read the state it meant to read.
func serveUntilTestEnds(t *testing.T) func(*http.Server, net.Listener) error {
	t.Helper()
	over := make(chan struct{})
	t.Cleanup(func() { close(over) })
	return func(server *http.Server, listener net.Listener) error {
		shut := make(chan struct{})
		var once sync.Once
		server.RegisterOnShutdown(func() { once.Do(func() { close(shut) }) })
		select {
		case <-over:
		case <-shut:
		}
		_ = listener.Close()
		return http.ErrServerClosed
	}
}

func addressInUse(string) (net.Listener, error) {
	return nil, &net.OpError{Op: "listen", Net: "tcp", Err: os.NewSyscallError("bind", syscall.EADDRINUSE)}
}

func TestDBToolsListenerNeverStopsThePanel(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	config := doorTLSConfig(t)
	installed := []serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}

	// Another program holds 1924: the start returns, the state says it, and
	// Problems now has its one line with Try again.
	swapDBToolsListener(t, addressInUse, func(*http.Server, net.Listener) error { t.Fatal("served without a listener"); return nil })
	f := newDoorFixture(t)
	p := &Panel{db: f.panel.db}
	p.startDBToolsDoor(config, true)
	if view := p.dbToolsListenerView(); view.State != dbToolsStateConflict || view.Cause != dbToolsCauseOther {
		t.Fatalf("another program: %+v", view)
	}
	if names := p.dbTools.listener.certificateNames(); !slices.Contains(names, doorHost) || !slices.Contains(names, "192.0.2.10") {
		t.Fatalf("certificate names = %v", names)
	}
	problems := p.dbToolsProblems(installed, true)
	if len(problems) != 1 || problems[0].Kind != "dbtools_port_other" || problems[0].Action.Kind != "retry_dbtools_port" || problems[0].Actor != "server_owner" {
		t.Fatalf("another program's line: %+v", problems)
	}
	if lines := p.dbToolsProblems([]serviceObservation{{ID: "phpmyadmin", IsInstalled: false}}, true); len(lines) != 0 {
		t.Fatalf("lines without a tool installed: %+v", lines)
	}

	// A Node.js site holds it: named, its domain opened.
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO domains (id, subscription_id, name, status) VALUES (9931, 9822, 'node.example.test', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.panel.db.GetDB().Exec(`INSERT INTO sites (domain_id, document_root, project_type, app_port) VALUES (9931, '/srv/node', 'node', 1924)`); err != nil {
		t.Fatal(err)
	}
	p.dbTools.listener.tried = time.Time{}
	if view := p.bindDBToolsDoor(); view.State != dbToolsStateConflict || view.Cause != dbToolsCauseSite || view.Site != "node.example.test" {
		t.Fatalf("a site: %+v", view)
	}
	problems = p.dbToolsProblems(installed, true)
	if len(problems) != 1 || problems[0].Kind != "dbtools_port_site" || problems[0].Action.To != "/domains/node.example.test" {
		t.Fatalf("a site's line: %+v", problems)
	}
	// One line per conflict: the site's port is not also a "server port"
	// line (second fix round, point 1: the site keeps being rendered).
	if names, err := f.panel.namespaceProblems(context.Background()); err != nil {
		t.Fatal(err)
	} else {
		for _, line := range names {
			if line.Kind == "node_port_reserved" && line.Subject == "node.example.test" {
				t.Fatalf("a site on 1924 is also a server-port line: %+v", line)
			}
		}
	}

	// The panel itself was moved to 1924 before the reservation: no bind.
	t.Setenv("CELIKPANEL_LISTEN", ":1924")
	swapDBToolsListener(t, func(string) (net.Listener, error) { t.Fatal("bound the panel's own port"); return nil, nil }, nil)
	p.dbTools.listener.tried = time.Time{}
	if view := p.bindDBToolsDoor(); view.State != dbToolsStateConflict || view.Cause != dbToolsCausePanel {
		t.Fatalf("the panel's own port: %+v", view)
	}
	if lines := p.dbToolsProblems(installed, true); len(lines) != 1 || lines[0].Kind != "dbtools_port_panel" || lines[0].Action.To != "/settings?section=panel" {
		t.Fatalf("the panel's line: %+v", lines)
	}
	t.Setenv("CELIKPANEL_LISTEN", ":1923")

	// A panic while binding or serving never reaches the panel.
	swapDBToolsListener(t, func(string) (net.Listener, error) { panic("bind exploded") }, nil)
	q := &Panel{}
	q.startDBToolsDoor(config, true)
	if view := q.dbToolsListenerView(); view.State == dbToolsStateListening {
		t.Fatalf("a panic while binding: %+v", view)
	}
	// The same through Try again (a request of the panel, not the start).
	q.dbTools.listener.tried = time.Time{}
	if view := q.bindDBToolsDoor(); view.State == dbToolsStateListening {
		t.Fatalf("a panic while binding again: %+v", view)
	}
	served := make(chan struct{})
	swapDBToolsListener(t, func(string) (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") },
		func(*http.Server, net.Listener) error { defer close(served); panic("serve exploded") })
	q.dbTools.listener.tried = time.Time{}
	q.bindDBToolsDoor()
	<-served
	deadline := time.Now().Add(5 * time.Second)
	for q.dbToolsListenerView().State == dbToolsStateListening && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if view := q.dbToolsListenerView(); view.State != dbToolsStateConflict {
		t.Fatalf("after a panic while serving: %+v", view)
	}

	// Try again binds again in this process, and the door then serves TLS
	// with the panel's certificate and its own handler.
	var bound net.Listener
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		bound = listener
		return listener, err
	}, func(server *http.Server, listener net.Listener) error { return server.ServeTLS(listener, "", "") })
	if view := q.bindDBToolsDoor(); view.State != dbToolsStateListening {
		t.Fatalf("Try again: %+v", view)
	}
	t.Cleanup(func() { q.closeDBToolsDoor(context.Background()) })
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: doorHost}}}
	request, _ := http.NewRequest(http.MethodGet, "https://"+bound.Addr().String()+"/api/v1/auth/me", nil)
	request.Host = doorHost + ":1924"
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound || response.TLS == nil {
		t.Fatalf("the served door: %d tls=%v", response.StatusCode, response.TLS != nil)
	}

	// Without HTTPS there is no door at all.
	swapDBToolsListener(t, func(string) (net.Listener, error) { t.Fatal("bound without HTTPS"); return nil, nil }, nil)
	r := &Panel{}
	r.startDBToolsDoor(config, false)
	if view := r.dbToolsListenerView(); view.State != dbToolsStateOff {
		t.Fatalf("without HTTPS: %+v", view)
	}
}

// Fix round 1, point 1: a Node.js site whose recorded port is 1924 keeps it
// while its program does not listen (a server start, its own restart, a
// crash): the door never binds the port - not at the start, not at Try
// again, not at a pass request - and the Problems now line names the site.
func TestDBToolsDoorNeverTakesASitesPort(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	f := newDoorFixture(t)
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, serveUntilTestEnds(t))
	db := f.panel.db.GetDB()
	if _, err := db.Exec(`INSERT INTO domains (id, subscription_id, name, status) VALUES (9932, 9822, 'quiet-node.example.test', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sites (domain_id, document_root, project_type, app_port) VALUES (9932, '/srv/node', 'node', 1924)`); err != nil {
		t.Fatal(err)
	}
	// The start: the port is free (the site's program is stopped), yet the
	// door does not take it.
	l := &f.panel.dbTools.listener
	l.started, l.state, l.names = false, "", nil
	f.panel.startDBToolsDoor(doorTLSConfig(t), true)
	if view := f.panel.dbToolsListenerView(); bound != 0 || view.State != dbToolsStateConflict || view.Cause != dbToolsCauseSite || view.Site != "quiet-node.example.test" {
		t.Fatalf("at the start: bound %d times, %+v", bound, view)
	}
	lines := f.panel.dbToolsProblems([]serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}, true)
	if len(lines) != 1 || lines[0].Kind != "dbtools_port_site" || lines[0].Subject != "quiet-node.example.test" {
		t.Fatalf("the Problems now line: %+v", lines)
	}
	// Try again (the administrator's action of the line).
	l.tried = time.Time{}
	recorder := httptest.NewRecorder()
	f.panel.handleDBToolsPortAction(recorder, httptest.NewRequest(http.MethodPost, dbToolsPortActionPath, strings.NewReader(`{"action":"listen"}`)))
	if bound != 0 || recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"cause":"site"`) {
		t.Fatalf("at Try again: bound %d times, %d %s", bound, recorder.Code, recorder.Body.String())
	}
	// A pass request (its own Try again).
	l.tried = time.Time{}
	if recorder, _ := f.mint(t, doorAdminID, "phpmyadmin"); bound != 0 || recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), `"reason":"site"`) {
		t.Fatalf("at a pass request: bound %d times, %d %s", bound, recorder.Code, recorder.Body.String())
	}
	// The owner moved the site's port: Try again opens the door.
	if _, err := db.Exec(`UPDATE sites SET app_port = 3001 WHERE domain_id = 9932`); err != nil {
		t.Fatal(err)
	}
	l.tried = time.Time{}
	if view := f.panel.bindDBToolsDoor(); bound != 1 || view.State != dbToolsStateListening {
		t.Fatalf("after the port moved: bound %d times, %+v", bound, view)
	}
}

// Fix round 1, point 7: once the panel is stopping, nothing binds the door
// again - a pass request or Try again during the stop finds it stopped.
func TestDBToolsDoorStaysStoppedWhileThePanelStops(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error { return server.ServeTLS(listener, "", "") })
	f := newDoorFixture(t)
	l := &f.panel.dbTools.listener
	l.started, l.state, l.names = false, "", nil
	f.panel.startDBToolsDoor(doorTLSConfig(t), true)
	if view := f.panel.dbToolsListenerView(); bound != 1 || view.State != dbToolsStateListening {
		t.Fatalf("the start: bound %d times, %+v", bound, view)
	}
	f.panel.closeDBToolsDoor(context.Background())
	deadline := time.Now().Add(5 * time.Second)
	for f.panel.dbToolsListenerView().State == dbToolsStateListening && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	// A pass request and Try again during the stop.
	l.tried = time.Time{}
	if recorder, _ := f.mint(t, doorAdminID, "phpmyadmin"); bound != 1 || recorder.Code == http.StatusOK {
		t.Fatalf("a pass request while stopping: bound %d times, %d", bound, recorder.Code)
	}
	l.tried = time.Time{}
	if view := f.panel.bindDBToolsDoor(); bound != 1 || view.State == dbToolsStateListening {
		t.Fatalf("Try again while stopping: bound %d times, %+v", bound, view)
	}
}

// The door opens only in the real start, after the startup gate opened;
// --check-startup-readiness returns long before (it binds nothing and writes
// nothing), and nothing else starts the door or its firewall step.
func TestDBToolsDoorStartsOnlyAfterTheStartupGate(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	// /dbtool/ on the panel's port is answered before any authentication.
	mainSource, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSource), "startupGate := newPanelHTTPStartupGate(dbToolPanelOriginRedirect(applicationHandler))") {
		t.Error("main.go does not answer /dbtool/ with the redirect before the panel's authentication")
	}
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if path == "startup_readiness.go" {
			ast.Inspect(file, func(node ast.Node) bool {
				if ident, ok := node.(*ast.Ident); ok && strings.Contains(strings.ToLower(ident.Name), "dbtools") {
					t.Errorf("startup_readiness.go refers to %s", ident.Name)
				}
				return true
			})
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			var opened token.Pos
			ast.Inspect(fn, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if receiver, ok := selector.X.(*ast.Ident); ok && receiver.Name == "startupGate" && selector.Sel.Name == "Open" {
					opened = call.Pos()
				}
				switch selector.Sel.Name {
				case "startDBToolsDoor", "startDBToolsFirewallStep", "startDBManagerDoor":
					if path != "main.go" || fn.Name.Name != "main" {
						t.Errorf("%s calls %s; only main may", fset.Position(call.Pos()), selector.Sel.Name)
					} else if !opened.IsValid() || call.Pos() < opened {
						t.Errorf("%s calls %s before the startup gate opened", fset.Position(call.Pos()), selector.Sel.Name)
					}
				}
				return true
			})
		}
	}
}

func TestDBToolsFirewallStepWaitsAndSyncsOnce(t *testing.T) {
	type calls struct{ quiet, begin, status, sync int }
	setup := func(t *testing.T, status transport.FirewallStatusResponse, installed []string, quiet bool, syncErr error) (*Panel, *calls, *time.Time) {
		t.Helper()
		c := &calls{}
		now := time.Now()
		old := []any{dbToolsFirewallNow, dbToolsFirewallQuiet, dbToolsFirewallBegin, dbToolsFirewallStatus, dbToolsFirewallSyncLocked, readInstalledServices, dbToolsFirewallDesired}
		t.Cleanup(func() {
			dbToolsFirewallNow = old[0].(func() time.Time)
			dbToolsFirewallQuiet = old[1].(func(*Panel, context.Context) bool)
			dbToolsFirewallBegin = old[2].(func(*Panel, context.Context) (func(), bool))
			dbToolsFirewallStatus = old[3].(func(*Panel, context.Context) (transport.FirewallStatusResponse, error))
			dbToolsFirewallSyncLocked = old[4].(func(*Panel, context.Context) error)
			readInstalledServices = old[5].(func(*Panel, context.Context) ([]string, error))
			dbToolsFirewallDesired = old[6].(func(*Panel, context.Context) ([]int, []int, error))
		})
		// The panel's own rules: the panel port, 80 and 443, and 1924 for a tool.
		dbToolsFirewallDesired = func(*Panel, context.Context) ([]int, []int, error) { return []int{80, 443, 1923, 1924}, nil, nil }
		dbToolsFirewallNow = func() time.Time { return now }
		dbToolsFirewallQuiet = func(*Panel, context.Context) bool { c.quiet++; return quiet }
		dbToolsFirewallBegin = func(*Panel, context.Context) (func(), bool) { c.begin++; return func() {}, true }
		dbToolsFirewallStatus = func(*Panel, context.Context) (transport.FirewallStatusResponse, error) {
			c.status++
			return status, nil
		}
		dbToolsFirewallSyncLocked = func(*Panel, context.Context) error { c.sync++; return syncErr }
		readInstalledServices = func(*Panel, context.Context) ([]string, error) { return installed, nil }
		database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(database.Close)
		return &Panel{db: database}, c, &now
	}
	on := transport.FirewallStatusResponse{Enabled: true, EngineAvailable: true, TCPPorts: []int{22, 80, 443, 1923}, SSHPorts: []int{22}}
	tool := []string{"nginx", "phpmyadmin"}

	// Before three minutes after the start: nothing, not even a read.
	p, c, now := setup(t, on, tool, true, nil)
	started := *now
	*now = started.Add(dbToolsFirewallFirstWait - time.Second)
	if done := p.dbToolsFirewallStepOnce(context.Background(), started); done || *c != (calls{}) {
		t.Fatalf("inside the first three minutes: done=%v calls=%+v", done, *c)
	}
	// A busy server: no read of the firewall, no change.
	p, c, now = setup(t, on, tool, false, nil)
	*now = now.Add(dbToolsFirewallFirstWait)
	if done := p.dbToolsFirewallStepOnce(context.Background(), now.Add(-dbToolsFirewallFirstWait)); done || c.status != 0 || c.sync != 0 {
		t.Fatalf("busy: done=%v calls=%+v", done, *c)
	}
	for _, x := range []struct {
		name      string
		status    transport.FirewallStatusResponse
		installed []string
		sync      int
	}{
		{"firewall off", transport.FirewallStatusResponse{Enabled: false}, tool, 0},
		{"1924 already applied", transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{1923, 1924}}, tool, 0},
		{"no tool installed", on, []string{"nginx"}, 0},
		{"on, not applied, a tool installed", on, tool, 1},
	} {
		p, c, now = setup(t, x.status, x.installed, true, nil)
		if done := p.dbToolsFirewallStepOnce(context.Background(), now.Add(-dbToolsFirewallFirstWait)); !done || c.status != 1 || c.sync != x.sync {
			t.Fatalf("%s: done=%v calls=%+v", x.name, done, *c)
		}
		if shown, _, _ := p.dbTools.firewall.failure(); shown {
			t.Fatalf("%s: a failure was recorded", x.name)
		}
	}
	// A sync that fails: once, then a Problems now line with Open the port.
	p, c, now = setup(t, on, tool, true, errors.New("forced apply failure"))
	if done := p.dbToolsFirewallStepOnce(context.Background(), now.Add(-dbToolsFirewallFirstWait)); !done || c.sync != 1 {
		t.Fatalf("failing sync: done=%v calls=%+v", done, *c)
	}
	p.dbTools.listener.started, p.dbTools.listener.state = true, dbToolsStateListening
	lines := p.dbToolsProblems([]serviceObservation{{ID: "phppgadmin", IsInstalled: true}}, true)
	if len(lines) != 1 || lines[0].Kind != "dbtools_firewall" || lines[0].Action.Kind != "open_dbtools_port" {
		t.Fatalf("the failed sync's line: %+v", lines)
	}
}

// CelikPanel's firewall lets 1924 in exactly while a tool is installed: the
// same sync an install or a removal makes, with the real policy.
func TestDBToolsFirewallPortFollowsTheTools(t *testing.T) {
	for _, id := range []string{"phpmyadmin", "phppgadmin"} {
		service := core.GetManagedServiceByID(id)
		if service == nil || !slices.Contains(service.FirewallPorts, core.FirewallPort{Port: panellisten.DBToolsPort, Proto: "tcp"}) {
			t.Fatalf("%s does not ask the firewall for 1924/tcp", id)
		}
	}
	for i := range core.ManagedServices {
		service := &core.ManagedServices[i]
		if _, tool := dbToolNames[service.ID]; tool {
			continue
		}
		for _, port := range service.FirewallPorts {
			if port.Port == panellisten.DBToolsPort {
				t.Fatalf("%s also asks for 1924", service.ID)
			}
		}
	}
	for _, x := range []struct {
		installed []string
		open      bool
	}{{[]string{"nginx"}, false}, {[]string{"nginx", "phpmyadmin"}, true}, {[]string{"phppgadmin"}, true}} {
		agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: x.installed}
		panel := &Panel{}
		attachFirewallSyncTestAgent(t, panel, agent)
		if err := panel.syncFirewall(context.Background()); err != nil {
			t.Fatal(err)
		}
		agent.mu.Lock()
		requests := agent.applyRequests
		agent.mu.Unlock()
		if len(requests) != 1 || slices.Contains(requests[0].TCPPorts, panellisten.DBToolsPort) != x.open {
			t.Fatalf("installed %v: firewall request %+v, want 1924 open=%v", x.installed, requests, x.open)
		}
	}
}

// 1924 is the panel's from this release where a port is NEWLY chosen: refused
// as the panel port (the panel's and the Agent's rule) and as a Node.js
// site's new port. It is not in the list that decides whether an existing
// site may be rendered (second fix round, point 1:
// TestDBToolsPortKeepsASiteThatHoldsIt).
func TestDBToolsPortIsReserved(t *testing.T) {
	if core.DBToolsBrowserPort != panellisten.DBToolsPort {
		t.Fatalf("core.DBToolsBrowserPort %d != panellisten.DBToolsPort %d", core.DBToolsBrowserPort, panellisten.DBToolsPort)
	}
	if code, reason := panellisten.ChoiceRefusal(panellisten.DBToolsPort, nil); code != "PANEL_PORT_RESERVED" || !strings.Contains(reason, "database web tools") {
		t.Fatalf("panel port 1924: %s %s", code, reason)
	}
	if code, _ := panellisten.ChoiceRefusal(panellisten.DBToolsPort, panelPortReservedByServices()); code != "PANEL_PORT_RESERVED" {
		t.Fatalf("panel port 1924 with the services' ports: %s", code)
	}
	if nodeSitePortChoiceRefusal(panellisten.DBToolsPort) == "" {
		t.Fatal("1924 is accepted as a Node.js site's new port")
	}
}

// Second fix round, point 1: a Node.js site recorded on 1924 (an owner's own
// choice made before the port lists existed) keeps everything it had: its
// vhost, its certificate renewal's rewrite and its limits are accepted (the
// shared rule the Agent applies); only a NEW choice of 1924 is refused, and
// the owner's save of the site's settings moves it to a free port.
func TestDBToolsPortKeepsASiteThatHoldsIt(t *testing.T) {
	if refusal := sitesandbox.NodePortRefusal(panellisten.DBToolsPort, panelPort()); refusal != "" {
		t.Fatalf("an existing site on 1924 is refused its vhost and limits: %s", refusal)
	}
	if _, ok := panellisten.ServerPort(panellisten.DBToolsPort); ok {
		t.Fatal("1924 is in the list that refuses rendering an existing site")
	}
	// A new choice of 1924 for a site is refused before anything is written.
	panel, domainID := newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "static")
	agent := &hostingTestAgent{}
	attachHostingTestAgent(t, panel, agent)
	request := nodeHostingRequest()
	request.AppPort = panellisten.DBToolsPort
	if _, err := panel.transitionHosting(context.Background(), domainID, request); err == nil {
		t.Fatalf("a new choice of 1924 was accepted; agent calls %#v", agent.snapshotCalls())
	}
	for _, call := range agent.snapshotCalls() {
		if call.ProjectType == "node" {
			t.Fatal("a Node.js vhost for a new choice of 1924 was written")
		}
	}
	// The owner's save of a site that holds 1924 is where its port is chosen
	// again: the site gets a free port (the documented way to move it).
	panel, domainID = newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "node")
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET app_port = ? WHERE domain_id = ?`, panellisten.DBToolsPort, domainID); err != nil {
		t.Fatal(err)
	}
	attachHostingTestAgent(t, panel, &hostingTestAgent{})
	request = nodeHostingRequest()
	request.AppPort = 0
	if _, err := panel.transitionHosting(context.Background(), domainID, request); err != nil {
		t.Fatalf("the save of a site on 1924: %v", err)
	}
	var port int
	if err := panel.db.GetDB().QueryRow(`SELECT app_port FROM sites WHERE domain_id = ?`, domainID).Scan(&port); err != nil || port == panellisten.DBToolsPort || nodeSitePortChoiceRefusal(port) != "" {
		t.Fatalf("after the save the site's port is %d (%v)", port, err)
	}
}
