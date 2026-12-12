package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2a, fix round 1 (12 December 2026; review B, minor 6): the panel's
// pages name the database tool's door (this host name on port 1925) in their
// content security policy only while the door listens, the condition the
// Open route requires. Test values only.

func TestDBManagerPanelPolicyNamesTheDoorOnlyWhileItListens(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	swapDBManagerScreens(t, dbmStandInScreens)
	var mu sync.Mutex
	installed := false
	swapDBManagerInstalled(t, func(*Panel, context.Context) (bool, error) {
		mu.Lock()
		defer mu.Unlock()
		return installed, nil
	})
	setInstalled := func(value bool) {
		mu.Lock()
		defer mu.Unlock()
		installed = value
	}
	swapDBToolsListener(t, func(string) (net.Listener, error) {
		return net.Listen("tcp", "127.0.0.1:0")
	}, func(server *http.Server, listener net.Listener) error { return server.Serve(listener) })
	p := &Panel{}
	page := securityHeadersWithDoor(true, p.dbmDoorListening, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	policy := func() string {
		recorder := httptest.NewRecorder()
		page.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "https://"+doorHost+":1923/", nil))
		return recorder.Header().Get("Content-Security-Policy")
	}
	origin := "https://" + doorHost + ":1925"
	closedPolicy := panelContentSecurityPolicy(dbToolsOriginOf(doorHost))
	openPolicy := panelContentSecurityPolicyWith(dbToolsOriginOf(doorHost), origin)
	if strings.Count(openPolicy, origin) != 2 || strings.Contains(closedPolicy, ":1925") {
		t.Fatalf("the two policies: %q / %q", closedPolicy, openPolicy)
	}

	// The tool not installed: the door is closed (DBM_OFF), no page names it.
	startDBMDoorAndWait(t, p, doorTLSConfig(t), true)
	t.Cleanup(func() { p.closeDBManagerDoor(context.Background()) })
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" {
		t.Fatalf("not installed at the start: %+v", view)
	}
	if got := policy(); got != closedPolicy {
		t.Fatalf("the door closed, the page policy: %s", got)
	}

	// Installed: the timer stops every instance and binds; the pages name it.
	setInstalled(true)
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening {
		t.Fatalf("installed: %+v", view)
	}
	if got := policy(); got != openPolicy {
		t.Fatalf("the door listening, the page policy: %s", got)
	}

	// Reading the condition takes no lock of the door: with the listener's
	// and the door's locks held (as a request to the door may hold them), a
	// page still gets its policy at once.
	l := &p.dbManager.listener
	l.mu.Lock()
	p.dbManager.mu.Lock()
	answered := make(chan string, 1)
	go func() { answered <- policy() }()
	select {
	case got := <-answered:
		if got != openPolicy {
			t.Errorf("with the door's locks held, the page policy: %s", got)
		}
	case <-time.After(2 * time.Second):
		t.Error("a page waited for the door's locks")
	}
	p.dbManager.mu.Unlock()
	l.mu.Unlock()
	if t.Failed() {
		t.FailNow()
	}

	// The tool removed through the panel: the door closes, the origin goes.
	var resp transport.UninstallServiceResponse
	if err := p.dbmRemovalCall(context.Background(), &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		setInstalled(false)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if view := p.dbManagerListenerView(); view.State == dbmListenerListening || view.Code != "DBM_OFF" {
		t.Fatalf("after the removal: %+v", view)
	}
	if got := policy(); got != closedPolicy {
		t.Fatalf("after the removal, the page policy: %s", got)
	}

	// Installed again, the door binds; then its server ends by itself (as when
	// its listener is lost): the door no longer listens and the origin goes.
	setInstalled(true)
	p.dbmTick(time.Now())
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening {
		t.Fatalf("installed again: %+v", view)
	}
	if got := policy(); got != openPolicy {
		t.Fatalf("the door listening again, the page policy: %s", got)
	}
	l.mu.Lock()
	server := l.server
	l.mu.Unlock()
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); p.dbManagerListenerView().State == dbmListenerListening; {
		if time.Now().After(deadline) {
			t.Fatal("the door's end was not recorded")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := policy(); got != closedPolicy {
		t.Fatalf("after the door's server ended, the page policy: %s", got)
	}

	// A build without the screens never names it, whatever the flag says.
	l.mu.Lock()
	l.listening.Store(true)
	l.mu.Unlock()
	swapDBManagerScreens(t, nil)
	if got := policy(); got != closedPolicy {
		t.Fatalf("without screens, the page policy: %s", got)
	}
	l.mu.Lock()
	l.listening.Store(false)
	l.mu.Unlock()
}
