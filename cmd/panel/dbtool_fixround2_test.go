package main

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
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
