package main

import (
	"net/http"
	"testing"
	"time"
)

// Slice C1, second fix round, point 3: from another address a live tools
// cookie is told only that the address is not the one. Test values only.

// From another address, a live tools cookie - alone or with its panel
// cookie, for a tool request and for the activity report - is answered with
// the address words whatever state its session is in (opened for the other
// tool, idle, past its life): nothing else is told, the session is not ended,
// no clock moves, no record is written, the cookie is not removed. From its
// own address the same session is then still there and still checked: the
// other tool's words, the idle words, the end of its life.
func TestDBToolsAnotherAddressIsToldOnlyTheAddress(t *testing.T) {
	const elsewhere = "198.51.100.7:5000"
	for _, c := range []struct {
		name  string
		path  string // the tool request's path
		state func(t *testing.T, f *doorFixture, tools *http.Cookie)
		own   dbToolsReason // what its own address is told afterwards
		mins  int
	}{
		{"opened for the other tool", "/dbtool/phppgadmin/", func(*testing.T, *doorFixture, *http.Cookie) {}, dbToolsReasonOtherTool, 0},
		{"idle", "/dbtool/phpmyadmin/", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			setDoorIdle(t, f, 15)
			ageDoorSession(t, f, doorCustomerID, 16)
		}, dbToolsReasonEndedIdle, 15},
		{"past its life", "/dbtool/phpmyadmin/", func(t *testing.T, f *doorFixture, tools *http.Cookie) {
			f.panel.dbTools.mu.Lock()
			f.panel.dbTools.sessions[dbToolsHash(tools.Value)].created = time.Now().Add(-dbToolsSessionLife - time.Minute)
			f.panel.dbTools.mu.Unlock()
		}, dbToolsReasonSignedOut, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDoorFixture(t)
			tools := f.open(t, doorCustomerID, "phpmyadmin")
			c.state(t, f, tools)
			lastSeen, lastUse := doorLastSeen(t, f, doorCustomerID), doorToolsLastUse(f, tools)
			f.panel.dbTools.mu.Lock()
			ended := len(f.panel.dbTools.ended)
			f.panel.dbTools.mu.Unlock()
			for _, request := range []struct {
				name    string
				path    string
				method  string
				cookies []*http.Cookie
				headers map[string]string
			}{
				{"the tools cookie alone", c.path, http.MethodGet, []*http.Cookie{tools}, nil},
				{"both cookies", c.path, http.MethodGet, []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}, nil},
				{"the report, the tools cookie alone", dbToolsActivityPath, http.MethodPost, []*http.Cookie{tools}, activityReport},
				{"the report, both cookies", dbToolsActivityPath, http.MethodPost, []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}, activityReport},
			} {
				recorder := f.send(t, request.path, doorRequest{method: request.method, cookies: request.cookies, headers: request.headers, remote: elsewhere})
				if recorder.Code != http.StatusForbidden || f.reached != 0 {
					t.Fatalf("%s, %s: %d, tool reached %d", c.name, request.name, recorder.Code, f.reached)
				}
				saysCause(t, recorder, dbToolsReasonAddress, 0)
				if cookieNamed(recorder, dbToolsCookieName) != nil {
					t.Fatalf("%s, %s: the answer touched the tools cookie", c.name, request.name)
				}
				if _, live := f.panel.dbTools.session(tools.Value); !live {
					t.Fatalf("%s, %s: a request from another address ended the session", c.name, request.name)
				}
				f.panel.dbTools.mu.Lock()
				recorded := len(f.panel.dbTools.ended) != ended
				f.panel.dbTools.mu.Unlock()
				if recorded || !doorLastSeen(t, f, doorCustomerID).Equal(lastSeen) || !doorToolsLastUse(f, tools).Equal(lastUse) {
					t.Fatalf("%s, %s: a request from another address wrote a record (%v) or moved a clock", c.name, request.name, recorded)
				}
			}
			// Its own address: the session is still there and still checked.
			recorder := f.send(t, c.path, doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}})
			saysCause(t, recorder, c.own, c.mins)
			if f.reached != 0 {
				t.Fatalf("%s: its own address reached the tool", c.name)
			}
		})
	}
}
