package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// Slice S2b, part A: the door's listener on 1925, the port's reservation and
// the panel's own policy (design B.1, B.8).

func swapDBManagerInstalled(t *testing.T, read func(*Panel, context.Context) (bool, error)) {
	t.Helper()
	old := dbManagerInstalledRead
	dbManagerInstalledRead = read
	t.Cleanup(func() { dbManagerInstalledRead = old })
}

func swapDBManagerScreens(t *testing.T, screens *fstest.MapFS) {
	t.Helper()
	old := dbManagerScreens
	if screens == nil {
		dbManagerScreens = nil
	} else {
		dbManagerScreens = *screens
	}
	t.Cleanup(func() { dbManagerScreens = old })
}

var dbmStandInScreens = &fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>screens</title>")}}

func TestDBManagerListenerBindsOnlyWhileTheToolIsInstalled(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	config := doorTLSConfig(t)
	asked := 0
	installed, readErr := true, error(nil)
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { asked++; return installed, readErr })
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error {
		_ = listener.Close()
		return http.ErrServerClosed
	})

	// A build without the screens: never bound, the Agent is not asked.
	swapDBManagerScreens(t, nil)
	p := &Panel{}
	startDBMDoorAndWait(t, p, config, true)
	if view := p.dbManagerListenerView(); bound != 0 || asked != 0 || view.State != dbmListenerOff || view.Code != "DBM_NO_SCREENS" {
		t.Fatalf("without screens: bound %d asked %d %+v", bound, asked, view)
	}
	if view := p.ensureDBManagerDoor(); bound != 0 || view.State == dbmListenerListening {
		t.Fatalf("ensure without screens: %+v", view)
	}

	swapDBManagerScreens(t, dbmStandInScreens)
	// Without HTTPS: never bound.
	p = &Panel{}
	startDBMDoorAndWait(t, p, config, false)
	if view := p.dbManagerListenerView(); bound != 0 || asked != 0 || view.Code != "DBM_NOT_HTTPS" {
		t.Fatalf("without HTTPS: %+v", view)
	}
	// The tool is not installed, or its state cannot be read: not bound.
	installed = false
	p = &Panel{}
	startDBMDoorAndWait(t, p, config, true)
	if view := p.dbManagerListenerView(); bound != 0 || view.State != dbmListenerClosed || view.Code != "DBM_OFF" {
		t.Fatalf("not installed: %+v", view)
	}
	// Fix round 1: after "not installed" only the timer's rebind (which reads
	// the installation and stops every instance first) can bind; a plain
	// ensure does not.
	installed = true
	p.dbManager.listener.tried = p.dbManager.listener.tried.Add(-dbmRebindEvery)
	if view := p.ensureDBManagerDoor(); bound != 0 || view.Code != "DBM_OFF" {
		t.Fatalf("ensure after not installed: %+v", view)
	}
	readErr = errors.New("unreadable")
	if view := p.dbmRebind(time.Now()); bound != 0 || view.Code != "DBM_STATE_UNKNOWN" {
		t.Fatalf("unreadable: %+v", view)
	}
	// The panel itself on 1925: not bound.
	readErr = nil
	t.Setenv("CELIKPANEL_LISTEN", ":1925")
	if view := p.dbmRebind(time.Now()); bound != 0 || view.Code != "DBM_PORT_IN_USE" {
		t.Fatalf("the panel's own port: %+v", view)
	}
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	// Installed: bound.
	p.dbManager.listener.tried = p.dbManager.listener.tried.Add(-dbmRebindEvery)
	if view := p.ensureDBManagerDoor(); bound != 1 || view.State != dbmListenerListening {
		t.Fatalf("installed: bound %d %+v", bound, view)
	}
	// A panic while binding never reaches the panel.
	swapDBToolsListener(t, func(string) (net.Listener, error) { panic("bind exploded") }, nil)
	q := &Panel{}
	startDBMDoorAndWait(t, q, config, true)
	if view := q.dbManagerListenerView(); view.State == dbmListenerListening {
		t.Fatalf("a panic while binding: %+v", view)
	}
}

// A Node.js site recorded on 1925 keeps it: the door stays closed with its
// code and never binds.
func TestDBManagerDoorNeverTakesASitesPort(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	f := newDoorFixture(t)
	swapDBManagerScreens(t, dbmStandInScreens)
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { return true, nil })
	bound := 0
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		bound++
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error {
		_ = listener.Close()
		return http.ErrServerClosed
	})
	db := f.panel.db.GetDB()
	if _, err := db.Exec(`INSERT INTO domains (id, subscription_id, name, status) VALUES (9933, 9822, 'node-1925.example.test', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO sites (domain_id, document_root, project_type, app_port) VALUES (9933, '/srv/node', 'node', 1925)`); err != nil {
		t.Fatal(err)
	}
	startDBMDoorAndWait(t, f.panel, doorTLSConfig(t), true)
	if view := f.panel.dbManagerListenerView(); bound != 0 || view.Code != "DBM_PORT_SITE" || view.Site != "node-1925.example.test" {
		t.Fatalf("a site on 1925: bound %d %+v", bound, view)
	}
	// An existing site on 1925 keeps its vhost and limits.
	if refusal := sitesandbox.NodePortRefusal(panellisten.DBManagerPort, panelPort()); refusal != "" {
		t.Fatalf("an existing site on 1925 is refused: %s", refusal)
	}
	if _, ok := panellisten.ServerPort(panellisten.DBManagerPort); ok {
		t.Fatal("1925 is in the list that refuses rendering an existing site")
	}
	// The owner moved the site: the door binds.
	if _, err := db.Exec(`UPDATE sites SET app_port = 3002 WHERE domain_id = 9933`); err != nil {
		t.Fatal(err)
	}
	f.panel.dbManager.listener.tried = f.panel.dbManager.listener.tried.Add(-dbmRebindEvery)
	if view := f.panel.ensureDBManagerDoor(); bound != 1 || view.State != dbmListenerListening {
		t.Fatalf("after the site moved: bound %d %+v", bound, view)
	}
}

// The door serves TLS with the panel's certificate and its own handler.
func TestDBManagerDoorServesTLS(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, dbmStandInScreens)
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) { return true, nil })
	var bound net.Listener
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		bound = listener
		return listener, err
	}, func(server *http.Server, listener net.Listener) error { return server.ServeTLS(listener, "", "") })
	p := &Panel{}
	startDBMDoorAndWait(t, p, doorTLSConfig(t), true)
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening {
		t.Fatalf("not listening: %+v", view)
	}
	t.Cleanup(func() { p.closeDBManagerDoor(context.Background()) })
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: doorHost}}}
	request, _ := http.NewRequest(http.MethodGet, "https://"+bound.Addr().String()+"/", nil)
	request.Host = doorHost + ":1925"
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || response.TLS == nil || !strings.Contains(string(body), "screens") {
		t.Fatalf("the served door: %d tls=%v", response.StatusCode, response.TLS != nil)
	}
	// No plain HTTP on the door's port.
	plain, err := http.Get("http://" + bound.Addr().String() + "/")
	if err == nil {
		_, _ = io.Copy(io.Discard, plain.Body)
		plain.Body.Close()
		if plain.StatusCode == http.StatusOK {
			t.Fatal("the door answered plain HTTP")
		}
	}
	// The panel's stop closes it, and nothing binds it again.
	p.closeDBManagerDoor(context.Background())
	p.dbManager.listener.tried = p.dbManager.listener.tried.Add(-dbmRebindEvery)
	swapDBToolsListener(t, func(string) (net.Listener, error) { t.Fatal("bound while stopping"); return nil, nil }, nil)
	p.ensureDBManagerDoor()
}

// 1925 is refused as the panel's port, a Node.js site's new port and a
// program's port, as 1924 is; an existing site on it keeps it.
func TestDBManagerPortIsReserved(t *testing.T) {
	if panellisten.DBManagerPort != 1925 {
		t.Fatalf("DBManagerPort = %d", panellisten.DBManagerPort)
	}
	if code, _ := panellisten.ChoiceRefusal(panellisten.DBManagerPort, nil); code != "PANEL_PORT_RESERVED" {
		t.Fatalf("panel port 1925: %s", code)
	}
	if code, _ := panellisten.ChoiceRefusal(panellisten.DBManagerPort, panelPortReservedByServices()); code != "PANEL_PORT_RESERVED" {
		t.Fatalf("panel port 1925 with the services' ports: %s", code)
	}
	if nodeSitePortChoiceRefusal(panellisten.DBManagerPort) == "" {
		t.Fatal("1925 is accepted as a Node.js site's new port")
	}
	// Programs' ports are chosen in their own range, which 1925 is not in.
	if panellisten.DBManagerPort >= sitesandbox.PortMin && panellisten.DBManagerPort <= sitesandbox.PortMax {
		t.Fatal("1925 is inside the programs' port range")
	}
	found := false
	for _, port := range panellisten.NamedPorts() {
		if port == panellisten.DBManagerPort {
			found = true
		}
	}
	if !found {
		t.Fatal("1925 is not among the named ports")
	}
	// A new choice of 1925 for a site is refused before anything is written,
	// and the owner's save of a site that holds it moves it.
	panel, domainID := newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "static")
	agent := &hostingTestAgent{}
	attachHostingTestAgent(t, panel, agent)
	request := nodeHostingRequest()
	request.AppPort = panellisten.DBManagerPort
	if _, err := panel.transitionHosting(context.Background(), domainID, request); err == nil {
		t.Fatal("a new choice of 1925 was accepted")
	}
	panel, domainID = newDomainAliasFixture(t)
	resetHostingTestState(t, panel, domainID, "node")
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET app_port = ? WHERE domain_id = ?`, panellisten.DBManagerPort, domainID); err != nil {
		t.Fatal(err)
	}
	attachHostingTestAgent(t, panel, &hostingTestAgent{})
	request = nodeHostingRequest()
	request.AppPort = 0
	if _, err := panel.transitionHosting(context.Background(), domainID, request); err != nil {
		t.Fatalf("the save of a site on 1925: %v", err)
	}
	var port int
	if err := panel.db.GetDB().QueryRow(`SELECT app_port FROM sites WHERE domain_id = ?`, domainID).Scan(&port); err != nil || port == panellisten.DBManagerPort {
		t.Fatalf("after the save the site's port is %d (%v)", port, err)
	}
}

// B.8: the panel's form-action and connect-src gain exactly the door's
// origin while the door listens; otherwise they are unchanged (S2a fix round
// 1: the page policy follows the door, not the build; the real door's
// condition is held by TestDBManagerPanelPolicyNamesTheDoorOnlyWhileItListens).
func TestDBManagerPanelPolicy(t *testing.T) {
	policyWith := func(handler func(http.Handler) http.Handler) string {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1923/", nil)
		handler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(recorder, request)
		return recorder.Header().Get("Content-Security-Policy")
	}
	listening := false
	policy := func() string {
		return policyWith(func(next http.Handler) http.Handler {
			return securityHeadersWithDoor(true, func() bool { return listening }, next)
		})
	}
	swapDBManagerScreens(t, dbmStandInScreens)
	for name, got := range map[string]string{
		"the door closed": policy(),
		"no door given":   policyWith(func(next http.Handler) http.Handler { return securityHeaders(true, next) }),
	} {
		if got != panelContentSecurityPolicy(dbToolsOriginOf(doorHost)) || strings.Contains(got, ":1925") {
			t.Fatalf("%s: %s", name, got)
		}
	}
	listening = true
	with := policy()
	origin := "https://" + doorHost + ":1925"
	if !strings.Contains(with, "form-action 'self' "+origin+";") && !strings.HasSuffix(with, "form-action 'self' "+origin) {
		t.Fatalf("form-action: %s", with)
	}
	if !strings.Contains(with, "connect-src 'self' "+dbToolsOriginOf(doorHost)+" "+origin+";") {
		t.Fatalf("connect-src: %s", with)
	}
	if strings.Count(with, origin) != 2 {
		t.Fatalf("the door's origin elsewhere: %s", with)
	}
}
