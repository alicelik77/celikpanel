package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/panellisten"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S3 (13 December 2026): turning the database tool on and the Open.
// Test values only; no test prints a body that could carry a secret.

// ---- helpers ----

// cardRequest reads the card's states through the panel's API (the real
// dispatcher and authentication).
func (b *dbmPartB) cardRequest(user int, method, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "https://"+doorHost+":1923"+path, nil)
	request.RemoteAddr = doorClient
	request.AddCookie(panelCookie(b.tokens[user]))
	recorder := httptest.NewRecorder()
	b.api.ServeHTTP(recorder, request)
	return recorder
}

func (b *dbmPartB) cardList(t *testing.T, user int) (*httptest.ResponseRecorder, dbmCardList) {
	t.Helper()
	recorder := b.cardRequest(user, http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/databases/tool-state", dbmTDomain))
	var list dbmCardList
	if recorder.Code == http.StatusOK {
		if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return recorder, list
}

func dbmCardRowOf(list dbmCardList, id int64) (dbmCardRow, bool) {
	for _, row := range list.Databases {
		if row.DatabaseID == id {
			return row, true
		}
	}
	return dbmCardRow{}, false
}

func (b *dbmPartB) setListener(state, code, site string) {
	dbmSetListener(b.panel, state, code, site)
}

// dbmSetListener sets the door's state the way the bind and the close do:
// the state under the lock and the listening flag the policy and the card
// read.
func dbmSetListener(p *Panel, state, code, site string) {
	l := &p.dbManager.listener
	l.mu.Lock()
	l.state, l.code, l.site = state, code, site
	l.listening.Store(state == dbmListenerListening)
	l.mu.Unlock()
}

// swapS3 swaps the S3 seams for a test.
func swapS3(t *testing.T, carried bool, installed map[string]bool, firewall string) {
	t.Helper()
	pin, cached, observed, active := dbmCarriedPin, dbmCachedInstalled, dbmFirewallObserved, dbmActiveToolOperation
	dbmCarriedPin = func() (dbmanagerpin.Carried, bool) {
		if !carried {
			return dbmanagerpin.Carried{}, false
		}
		return dbmanagerpin.Carried{ProgramSHA256: strings.Repeat("a", 64), MemoryMaxMiB: 256, LargeAnswers: 2}, true
	}
	dbmCachedInstalled = func(*Panel, context.Context) map[string]bool { return installed }
	dbmFirewallObserved = func(*Panel, context.Context) string { return firewall }
	t.Cleanup(func() {
		dbmCarriedPin, dbmCachedInstalled, dbmFirewallObserved, dbmActiveToolOperation = pin, cached, observed, active
	})
}

// ---- item 4: the card's states ----

// Every reader as the pass route's rights: the customer, the reseller of the
// customer and the administrator read the rows; another reseller, a team
// member and an API token do not; a subscription without the databases
// right is refused; no read prepares, starts or asks the Agent anything.
func TestDBManagerCardStateRights(t *testing.T) {
	type row struct {
		name   string
		user   int
		setup  func(t *testing.T, b *dbmPartB)
		status int
		rows   bool
	}
	rows := []row{
		{"customer, own", doorCustomerID, nil, http.StatusOK, true},
		{"reseller, own customer", doorResellerID, nil, http.StatusOK, true},
		{"administrator", doorAdminID, nil, http.StatusOK, true},
		{"another reseller", dbmTReseller2, nil, 0, false},
		{"team member", doorMemberID, nil, 0, false},
		{"another customer", 9728, func(t *testing.T, b *dbmPartB) {
			db := b.panel.db.GetDB()
			if _, err := db.Exec(`INSERT INTO users (id, username, password_hash, email, role, parent_id, status)
				VALUES (9728, 'door-customer2', 'x', 'door-customer2@example.test', 'customer', NULL, 'active')`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO subscriptions (id, owner_id, name, status) VALUES (9828, 9728, 'other', 'active')`); err != nil {
				t.Fatal(err)
			}
			token, err := b.panel.sessions.Create(context.Background(), 9728)
			if err != nil {
				t.Fatal(err)
			}
			b.tokens[9728] = token
		}, 0, false},
		{"no databases right", doorCustomerID, func(t *testing.T, b *dbmPartB) {
			db := b.panel.db.GetDB()
			if _, err := db.Exec(`UPDATE subscriptions SET plan_id = NULL WHERE id = 9822`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO rights_sets (owner_kind, owner_id, all_permissions, all_software) VALUES ('subscription', 9822, 0, 1)`); err != nil {
				t.Fatal(err)
			}
		}, 0, false},
	}
	for _, x := range rows {
		t.Run(x.name, func(t *testing.T) {
			b := newDBMPartB(t)
			if x.setup != nil {
				x.setup(t, b)
			}
			recorder, list := b.cardList(t, x.user)
			if x.status != 0 && recorder.Code != x.status || x.status == 0 && recorder.Code == http.StatusOK {
				t.Fatalf("status %d", recorder.Code)
			}
			if x.rows {
				maria, ok := dbmCardRowOf(list, dbmTMaria)
				if !ok || !maria.Open || maria.State != nil || maria.Engine != "mariadb" || maria.User != "cust_maria" || maria.DatabaseUserID != dbmTMariaUser {
					t.Fatalf("the MariaDB row %+v", maria)
				}
				if recorder.Header().Get("Cache-Control") != "no-store" {
					t.Fatal("the states may be kept by a cache")
				}
				// A crafted first grant is not listed at all.
				if _, listed := dbmCardRowOf(list, dbmTCrossUser); listed {
					t.Fatal("a database whose first grant is another subscription's user is listed")
				}
				if x.user != doorAdminID && list.Tool.CanTurnOn {
					t.Fatal("can_turn_on for someone else than the administrator")
				}
			}
			if calls := len(b.agent.calls); calls != 0 {
				t.Fatalf("a read called the Agent %d times", calls)
			}
		})
	}
	t.Run("suspended subscription", func(t *testing.T) {
		b := newDBMPartB(t)
		if _, err := b.panel.db.GetDB().Exec(`UPDATE subscriptions SET status = 'suspended' WHERE id = 9822`); err != nil {
			t.Fatal(err)
		}
		recorder, list := b.cardList(t, doorAdminID)
		if recorder.Code == http.StatusOK {
			for _, row := range list.Databases {
				if row.Open {
					t.Fatalf("an Open on a suspended subscription: %+v", row)
				}
			}
			if maria, ok := dbmCardRowOf(list, dbmTMaria); ok && (maria.State == nil || maria.State.Code != dbmRefuseSuspended) {
				t.Fatalf("the suspended row %+v", maria)
			}
		}
	})
	t.Run("API token and the team member by the route's own check", func(t *testing.T) {
		b := newDBMPartB(t)
		for name, caller := range map[string]*Caller{
			"api token":   {ID: doorCustomerID, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: doorCustomerID, APIToken: &apiTokenUse{ID: 1}},
			"team member": dbmTestMember(),
		} {
			request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("https://%s:1923/api/v1/domains/%d/databases/tool-state", doorHost, dbmTDomain), nil)
			request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
			if name == "team member" {
				request = withSessionToken(request, b.tokens[doorMemberID])
			}
			recorder := httptest.NewRecorder()
			b.panel.handleDBManagerToolStates(recorder, request, dbmTDomain, false)
			want := errCodeDBToolsBrowserOnly
			if name == "team member" {
				want = errCodeAdditionalUserScope
			}
			if recorder.Code != http.StatusForbidden || dbmPassCode(recorder) != want {
				t.Fatalf("%s: %d %s", name, recorder.Code, dbmPassCode(recorder))
			}
		}
	})
	t.Run("GET only", func(t *testing.T) {
		b := newDBMPartB(t)
		if got := b.cardRequest(doorCustomerID, http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/databases/tool-state", dbmTDomain)); got.Code == http.StatusOK {
			t.Fatal("a POST read the states")
		}
	})
}

// The row form, and every row state's shape for this reader.
func TestDBManagerCardStateShapes(t *testing.T) {
	b := newDBMPartB(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	b.setListener(dbmListenerListening, "", "")
	one := b.cardRequest(doorCustomerID, http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/databases/%d/tool-state", dbmTDomain, dbmTNoPass))
	var row dbmCardOne
	if one.Code != http.StatusOK || json.Unmarshal(one.Body.Bytes(), &row) != nil {
		t.Fatalf("row: %d", one.Code)
	}
	state := row.Database.State
	// Since 13 December 2026 (design G.3): "Enter current password" first;
	// the card draws "set a new password" with its warning under it.
	if row.Database.Open || state == nil || state.Code != dbmRefuseNoPassword || state.Next != dbmNextEnterCurrentPassword || state.Who != dbmWhoPerson ||
		!strings.Contains(state.Words["en"], "Enter the user's current password") || !strings.Contains(state.Words["tr"], "şu anki parolasını girin") {
		t.Fatalf("no password: %+v", row.Database)
	}
	if !row.Tool.Offered || !row.Tool.Listening || row.Tool.State != nil || row.Tool.Turning != "" {
		t.Fatalf("tool %+v", row.Tool)
	}
	// Not this server's database.
	_, list := b.cardList(t, doorCustomerID)
	if far, ok := dbmCardRowOf(list, dbmTFar); !ok || far.Open || far.State == nil || far.State.Code != dbmRefuseNotLocal {
		t.Fatalf("far: %+v", far)
	}
	// Another subscription's database in the row form: refused, not described.
	if got := b.cardRequest(doorCustomerID, http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/databases/%d/tool-state", dbmTDomain, dbmTCrossUser)); got.Code != http.StatusForbidden ||
		dbmPassCode(got) != dbmRefuseNotYours {
		t.Fatalf("crafted row: %d %s", got.Code, dbmPassCode(got))
	}
	// A kept refusal a new click cannot fix closes Open; one a new click may
	// clear is not a state of the row (the next press says it again).
	session := dbToolsHash(b.tokens[doorCustomerID])
	target, err := b.panel.dbmTargetRead(context.Background(), dbmTestCaller(doorCustomerID, roleCustomer), dbmTDomain, dbmTMaria)
	if err != nil {
		t.Fatal(err)
	}
	b.panel.dbManager.keepEnterRefusal(session, dbmTMaria, dbmEnterRefusal{Code: string(dbmCodeDatabaseNotListed), Rights: []string{"global"}, At: time.Now(),
		fingerprint: dbmTargetFingerprint(target)})
	_, list = b.cardList(t, doorCustomerID)
	if maria, _ := dbmCardRowOf(list, dbmTMaria); maria.Open || maria.State == nil || maria.State.Code != string(dbmCodeDatabaseNotListed) ||
		!strings.Contains(maria.State.Words["en"], "across the whole database server") {
		t.Fatalf("not listed: %+v", maria)
	}
	b.panel.dbManager.keepEnterRefusal(session, dbmTMaria, dbmEnterRefusal{Code: string(dbmCodeCapAll), At: time.Now(), fingerprint: dbmTargetFingerprint(target)})
	_, list = b.cardList(t, doorCustomerID)
	if maria, _ := dbmCardRowOf(list, dbmTMaria); !maria.Open || maria.State != nil {
		t.Fatalf("a passing refusal: %+v", maria)
	}
}

// The tool's state first: closed for a reason, every row says it and no row
// opens; the customer is never given the administrator's action.
func TestDBManagerCardToolStateByReader(t *testing.T) {
	b := newDBMPartB(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	b.setListener(dbmListenerClosed, string(dbmCodeOff), "")
	_, customer := b.cardList(t, doorCustomerID)
	if customer.Tool.Listening || customer.Tool.State == nil || customer.Tool.State.Code != string(dbmCodeOff) ||
		customer.Tool.State.Next != "none" || customer.Tool.CanTurnOn || customer.Tool.FirewallNote != nil {
		t.Fatalf("customer tool %+v", customer.Tool)
	}
	for _, row := range customer.Databases {
		if row.Open || row.State == nil || row.State.Code != string(dbmCodeOff) {
			t.Fatalf("customer row %+v", row)
		}
	}
	_, admin := b.cardList(t, doorAdminID)
	if admin.Tool.State == nil || admin.Tool.State.Next != "turn_on" || !admin.Tool.CanTurnOn ||
		!strings.Contains(admin.Tool.State.Words["en"], "Turn it on here") {
		t.Fatalf("admin tool %+v", admin.Tool)
	}
	// No engine, or no program: the administrator cannot turn it on here.
	swapS3(t, true, map[string]bool{"nginx": true}, dbToolsFirewallApplied)
	if _, admin = b.cardList(t, doorAdminID); admin.Tool.CanTurnOn {
		t.Fatal("can_turn_on without an engine")
	}
	swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	if _, admin = b.cardList(t, doorAdminID); admin.Tool.CanTurnOn {
		t.Fatal("can_turn_on without a carried program")
	}
	// A site on 1925: the administrator reads the site's name, the customer
	// does not.
	b.setListener(dbmListenerClosed, string(dbmCodePortSite), "node.example.test")
	_, admin = b.cardList(t, doorAdminID)
	_, customer = b.cardList(t, doorCustomerID)
	if admin.Tool.State == nil || !strings.Contains(admin.Tool.State.Words["en"], "node.example.test") || admin.Tool.State.Next != "move_site" {
		t.Fatalf("admin port site %+v", admin.Tool.State)
	}
	if customer.Tool.State == nil || strings.Contains(customer.Tool.State.Words["en"], "node.example.test") || customer.Tool.State.Next != "none" {
		t.Fatalf("customer port site %+v", customer.Tool.State)
	}
	// Being turned off: the removal's mark.
	b.setListener(dbmListenerListening, "", "")
	b.panel.dbManager.beginRemoving()
	_, customer = b.cardList(t, doorCustomerID)
	b.panel.dbManager.mu.Lock()
	b.panel.dbManager.removing--
	b.panel.dbManager.mu.Unlock()
	if customer.Tool.Turning != dbmTurningOff || customer.Tool.State == nil || customer.Tool.State.Code != string(dbmCodeRemoving) {
		t.Fatalf("turning off %+v", customer.Tool)
	}
	// The firewall note: the administrator's only, while the tool is
	// installed and CelikPanel's firewall is off; never a state.
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallOff)
	_, admin = b.cardList(t, doorAdminID)
	_, customer = b.cardList(t, doorCustomerID)
	if admin.Tool.FirewallNote == nil || customer.Tool.FirewallNote != nil || admin.Tool.State != nil {
		t.Fatalf("firewall note: admin %+v customer %+v", admin.Tool.FirewallNote, customer.Tool.FirewallNote)
	}
	if maria, _ := dbmCardRowOf(admin, dbmTMaria); !maria.Open {
		t.Fatal("the firewall note closed Open")
	}
	if calls := len(b.agent.calls); calls != 0 {
		t.Fatalf("a read called the Agent %d times", calls)
	}
}

// ---- the pass's language and its refusal state (decision 3) ----

func TestDBManagerPassLanguage(t *testing.T) {
	b := newDBMPartB(t)
	recorder := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, `{"language":"tr"}`)
	var answer dbmPassAnswer
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
		t.Fatalf("pass: %d %s", recorder.Code, dbmPassCode(recorder))
	}
	s := &b.panel.dbManager
	s.mu.Lock()
	kept := s.passes[dbToolsHash(answer.Pass)]
	s.mu.Unlock()
	if kept.language != "tr" {
		t.Fatalf("language kept %q", kept.language)
	}
	// Used at enter, over the browser's own header; fallback to the header.
	request := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1925"+dbmEnterPath, nil)
	request.Header.Set("Accept-Language", "en-US")
	if got := dbmPassLanguage(kept, request); got != "tr" {
		t.Fatalf("enter used %q", got)
	}
	if got := dbmPassLanguage(dbmPass{}, request); got != "en" {
		t.Fatalf("fallback %q", got)
	}
	for _, body := range []string{`{"language":"xx"}`, `{"language":"en","database":9863}`, `{"language":1}`, `not json`, `[]`, `{"language":"` + strings.Repeat("e", 2000) + `"}`} {
		got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, body)
		if got.Code != http.StatusBadRequest || dbmPassCode(got) != errCodeDBMBadLanguage {
			t.Fatalf("%.30s: %d %s", body, got.Code, dbmPassCode(got))
		}
	}
	if got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, `{}`); got.Code != http.StatusOK {
		t.Fatalf("empty object: %d %s", got.Code, dbmPassCode(got))
	}
}

// A refused pass carries the state for its reader; not listening says the
// listener's reason and state.
func TestDBManagerPassRefusalCarriesTheState(t *testing.T) {
	b := newDBMPartB(t)
	got := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTNoPass, "")
	var body dbmRefusalBody
	if json.Unmarshal(got.Body.Bytes(), &body) != nil || body.Code != dbmRefuseNoPassword || body.State == nil || body.State.Next != dbmNextEnterCurrentPassword {
		t.Fatalf("no password: %d %+v", got.Code, body.State)
	}
	b.setListener(dbmListenerClosed, string(dbmCodeOff), "")
	got = b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	body = dbmRefusalBody{}
	if got.Code != http.StatusConflict || json.Unmarshal(got.Body.Bytes(), &body) != nil || body.Code != string(dbmCodeNotAvailable) ||
		body.Reason != "" || body.State == nil || body.State.Code != string(dbmCodeOff) || body.State.Next != "none" {
		t.Fatalf("not listening: %d %+v", got.Code, body)
	}
	// Fix round 1 (decision 4): the reason is the administrator's alone; a
	// customer never reads a cause only the administrator reads.
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	for _, code := range []dbmCode{dbmCodePortSite, dbmCodePortInUse, dbmCodePortUnchecked, dbmCodeStopFailed, dbmCodeRecordUnread, dbmCodePartlyInstalled} {
		b.setListener(dbmListenerClosed, string(code), "node.example.test")
		got = b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
		raw := got.Body.String()
		body = dbmRefusalBody{}
		if json.Unmarshal(got.Body.Bytes(), &body) != nil || body.Code != string(dbmCodeNotAvailable) || body.Reason != "" || body.State == nil ||
			body.State.Code != string(dbmCodeNotAvailable) || body.State.Next != "none" || strings.Contains(raw, string(code)) || strings.Contains(raw, "node.example.test") {
			t.Fatalf("%s for a customer: %d %+v", code, got.Code, body)
		}
		_, customer := b.cardList(t, doorCustomerID)
		if customer.Tool.State == nil || customer.Tool.State.Code != string(dbmCodeNotAvailable) {
			t.Fatalf("%s on a customer's card: %+v", code, customer.Tool.State)
		}
		for _, row := range customer.Databases {
			if row.State != nil && row.State.Code != string(dbmCodeNotAvailable) {
				t.Fatalf("%s on a customer's row: %+v", code, row.State)
			}
		}
		got = b.passRequest(doorAdminID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
		body = dbmRefusalBody{}
		if json.Unmarshal(got.Body.Bytes(), &body) != nil || body.Reason != string(code) || body.State == nil || body.State.Code != string(code) {
			t.Fatalf("%s for the administrator: %+v", code, body)
		}
	}
	// The door's own pages and answers for a reader who is not the
	// administrator.
	recorder := httptest.NewRecorder()
	writeDBManagerErrorJSON(recorder, http.StatusConflict, dbmCodeTemplateChanged, 0, false, 0)
	if raw := recorder.Body.String(); strings.Contains(raw, string(dbmCodeTemplateChanged)) || !strings.Contains(raw, string(dbmCodeNotAvailable)) || strings.Contains(raw, "install_release") {
		t.Fatalf("the door's answer for a customer: %s", raw)
	}
	recorder = httptest.NewRecorder()
	writeDBManagerPageAs(recorder, http.StatusConflict, dbmCodePortSite, 0, false, 0)
	if raw := recorder.Body.String(); strings.Contains(raw, string(dbmCodePortSite)) || !strings.Contains(raw, string(dbmCodeNotAvailable)) || strings.Contains(raw, "move_site") {
		t.Fatalf("the door's page for a customer: %s", raw)
	}
	recorder = httptest.NewRecorder()
	writeDBManagerErrorJSON(recorder, http.StatusConflict, dbmCodeTemplateChanged, 0, true, 0)
	if raw := recorder.Body.String(); !strings.Contains(raw, string(dbmCodeTemplateChanged)) {
		t.Fatalf("the door's answer for the administrator: %s", raw)
	}
}

// ---- the opening page (decision 5) ----

func TestDBManagerOpeningPage(t *testing.T) {
	b := newDBMPartB(t)
	b.setListener(dbmListenerListening, "", "")
	mux := http.NewServeMux()
	mux.HandleFunc(dbmOpeningPath, b.panel.handleDBManagerOpening)
	handler := securityHeadersWithDoor(true, b.panel.dbmDoorListening, provingAuth(b.panel, mux))
	open := func(user int, method string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "https://"+doorHost+":1923"+dbmOpeningPath, nil)
		request.RemoteAddr = doorClient
		if user != 0 {
			request.AddCookie(panelCookie(b.tokens[user]))
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	got := open(doorCustomerID, http.MethodGet)
	page := got.Body.String()
	policy := got.Header().Get("Content-Security-Policy")
	if got.Code != http.StatusOK || !strings.HasPrefix(got.Header().Get("Content-Type"), "text/html") || got.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(page, `id="dbm-opening"`) || strings.Contains(strings.ToLower(page), "<script") || strings.Contains(page, "door-customer") {
		t.Fatalf("the page: %d %q", got.Code, got.Header().Get("Content-Type"))
	}
	if !strings.Contains(policy, "form-action 'self' https://"+doorHost+":1925") || got.Header().Get("X-Frame-Options") == "" {
		t.Fatalf("policy with the door listening: %q", policy)
	}
	b.setListener(dbmListenerClosed, string(dbmCodeOff), "")
	got = open(doorCustomerID, http.MethodGet)
	if policy = got.Header().Get("Content-Security-Policy"); strings.Contains(policy, ":1925") {
		t.Fatalf("policy with the door closed: %q", policy)
	}
	if head := open(doorCustomerID, http.MethodHead); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD: %d", head.Code)
	}
	if post := open(doorCustomerID, http.MethodPost); post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", post.Code)
	}
	// Fix round 4 of S3 (13 December 2026): the page is the same for a
	// browser without a sign-in (dbmanager_s3_fix4_test.go drives the
	// session cases through the real chain without the proof).
	if anonymous := open(0, http.MethodGet); anonymous.Code != http.StatusOK || anonymous.Body.String() != page {
		t.Fatalf("the page without a sign-in: %d", anonymous.Code)
	}
}

// ---- decision 4: connections for both engines ----

func TestDBManagerRegistrationConnectionsBothEngines(t *testing.T) {
	k := make([]byte, 32)
	for _, engine := range []string{"mariadb", "postgresql"} {
		reg := dbmRegistration{Target: dbmTarget{Engine: engine, Database: "shop", User: "u", Socket: "/s", Port: 5432}, Binding: "b", Language: "en"}
		body := dbmRegistrationBody(k, reg, "fake", []string{"shop"})
		var decoded map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil || decoded["connections"] != float64(2) {
			t.Fatalf("%s: connections %v", engine, decoded["connections"])
		}
	}
}

// ---- item 6: words for every code, both languages, both readers ----

func TestDBManagerEveryStateHasWordsForEveryReader(t *testing.T) {
	// Integration of S3, decision (b): a command (the server's log, a stop)
	// is in the administrator's words only, never a customer's.
	forbidden := []string{"DBM_", "celikpanel-dbmanager", ".service", ".socket", "/etc/", "/run/", "/opt/", "{", "journalctl", "systemctl", "sudo "}
	codes := []dbmCode{}
	for code := range dbmStates {
		codes = append(codes, code)
	}
	for _, code := range codes {
		for _, reader := range []dbmReader{dbmReaderCustomer, dbmReaderAdmin} {
			// Fix round 1 (decision 4): the code a customer receives is the
			// state's own, or DBM_NOT_AVAILABLE for a cause only the
			// administrator reads (with the general sentence).
			want := code
			if reader == dbmReaderCustomer && dbmAdminOnly[code] {
				want = dbmCodeNotAvailable
			}
			row := dbmStateFor(want)
			state := dbmStateOf(code, reader, 0, 0, "site", "", "file", "", "setting", "", "unit", "")
			if state.Words["en"] == "" || state.Words["tr"] == "" || state.Kind != row.Kind || state.Who != row.Who || state.Code != string(want) {
				t.Fatalf("%s for %d: %+v", code, reader, state)
			}
			if want == dbmCodeNotAvailable && reader == dbmReaderCustomer && (state.Words["en"] != dbmCannotOpenNow["en"] || state.Words["tr"] != dbmCannotOpenNow["tr"]) {
				t.Fatalf("%s: a customer's not-available words %q", code, state.Words["en"])
			}
			if reader == dbmReaderCustomer {
				if dbmAdminActs[row.Who] && state.Next != "none" {
					t.Fatalf("%s: a customer is given %q", code, state.Next)
				}
				for _, word := range forbidden {
					if strings.Contains(state.Words["en"], word) || strings.Contains(state.Words["tr"], word) {
						t.Fatalf("%s: the customer's words hold %q", code, word)
					}
				}
			}
			if strings.Contains(state.Words["en"], "{") || strings.Contains(state.Words["tr"], "{") {
				t.Fatalf("%s: a placeholder left: %q", code, state.Words["en"])
			}
		}
	}
	// Every rights word the tool names has its own words.
	for _, word := range []string{"global", "role", "proxy", "other", "unread", "schema", "table", "column", "routine", "shown_database"} {
		state := dbmNotListedState(dbmReaderCustomer, []string{word})
		if state.Words["en"] == dbmStateOf(dbmCodeDatabaseNotListed, dbmReaderCustomer, 0, 0).Words["en"] {
			t.Fatalf("%s: the generic words", word)
		}
	}
	// The firewall note and the Components words in both languages.
	for _, words := range []languages.Words{dbmFirewallOffWords, dbmFirewallLetInWords, dbmFirewallLeftInWords, dbmFirewallLeftInTriedWords, dbmRemovalNote, dbmListeningLine} {
		if words["en"] == "" || words["tr"] == "" {
			t.Fatalf("%+v", words)
		}
	}
	for _, work := range []string{"reload", "stop_sockets", "stop_instances", "other"} {
		if state := dbmOwedState(work); state.Words["en"] == "" || state.Words["tr"] == "" || state.Next != "wait" {
			t.Fatalf("%s: %+v", work, state)
		}
	}
}

// ---- items 1-3: the install's refusals, the mark and the kick ----

func TestDBManagerInstallRefusals(t *testing.T) {
	f := newDBMFixture(t)
	request := func() (*httptest.ResponseRecorder, bool) {
		recorder := httptest.NewRecorder()
		refused := f.panel.refuseDBManagerInstall(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/service/install", nil), core.DBManagerServiceID)
		return recorder, refused
	}
	swapS3(t, true, map[string]bool{"postgresql": true}, dbToolsFirewallApplied)
	if _, refused := request(); refused {
		t.Fatal("refused with screens, a program and an engine")
	}
	if refused := f.panel.refuseDBManagerInstall(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", nil), "nginx"); refused {
		t.Fatal("another component refused")
	}
	// An unread scan refuses nothing here (the Agent refuses itself).
	swapS3(t, true, nil, dbToolsFirewallApplied)
	if _, refused := request(); refused {
		t.Fatal("refused on an unread scan")
	}
	screens := dbManagerScreens
	t.Cleanup(func() { dbManagerScreens = screens })
	for _, x := range []struct {
		name  string
		setup func()
	}{
		{string(dbmCodeNoEngine), func() { swapS3(t, true, map[string]bool{"nginx": true}, dbToolsFirewallApplied) }},
		{string(dbmCodeNotCarried), func() { swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallApplied) }},
		{string(dbmCodeNoScreens), func() {
			swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
			dbManagerScreens = nil
		}},
	} {
		name := x.name
		dbManagerScreens = screens
		x.setup()
		recorder, refused := request()
		var body dbmRefusalBody
		if !refused || recorder.Code != http.StatusConflict || json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body.Code != name ||
			body.State == nil || body.State.Code != name || body.State.Who != dbmWhoAdmin {
			t.Fatalf("%s: %v %d %+v", name, refused, recorder.Code, body)
		}
	}
}

// The install's last step marks "being turned on" and kicks the door, and
// returns as soon as the door listens (not at the timer's 30 seconds); an
// install operation queued or running reads "on"; a crashed one, finished
// as failed by the start's reconciliation, reads nothing.
func TestDBManagerTurnOnMarkAndKick(t *testing.T) {
	f := newDBMFixture(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	l := &f.panel.dbManager.listener
	dbmSetListener(f.panel, dbmListenerClosed, string(dbmCodeOff), "")
	kick := f.panel.dbManager.kickChan()
	go func() {
		<-kick
		time.Sleep(50 * time.Millisecond)
		dbmSetListener(f.panel, dbmListenerListening, "", "")
	}()
	if f.panel.dbmTurning(context.Background(), time.Now()) != "" {
		t.Fatal("turning before the install")
	}
	began := time.Now()
	done := make(chan struct{})
	go func() {
		f.panel.dbmAfterTurnOn(context.Background())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the install waited for the timer")
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Fatalf("took %s", took)
	}
	if got := f.panel.dbmTurning(context.Background(), time.Now()); got != "" {
		t.Fatalf("turning %q after the door listens", got)
	}
	// While the door has not bound yet: "on", bounded.
	dbmSetListener(f.panel, dbmListenerClosed, string(dbmCodeOff), "")
	f.panel.dbManager.turned.mark(time.Now().Add(time.Minute))
	if got := f.panel.dbmTurning(context.Background(), time.Now()); got != dbmTurningOn {
		t.Fatalf("turning %q while the door has not bound", got)
	}
	if got := f.panel.dbmTurning(context.Background(), time.Now().Add(2*time.Minute)); got != "" {
		t.Fatalf("the mark outlived its bound: %q", got)
	}
	// The door settled on a reason: that reason is the state.
	f.panel.dbManager.turned.mark(time.Now().Add(time.Minute))
	l.mu.Lock()
	l.code = string(dbmCodePortInUse)
	l.mu.Unlock()
	if got := f.panel.dbmTurning(context.Background(), time.Now()); got != "" {
		t.Fatalf("turning %q on a settled reason", got)
	}
	// The durable operation.
	f.panel.dbManager.turned.clear()
	db := f.panel.db.GetDB()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`INSERT INTO service_operations (id, kind, service_id, status, phase, started_at, created_at, updated_at)
		VALUES ('op-s3', ?, 'dbmanager', 'running', 'install', ?, ?, ?)`, serviceOperationKindInstall, now, now, now); err != nil {
		t.Fatal(err)
	}
	if got := f.panel.dbmTurning(context.Background(), time.Now()); got != dbmTurningOn {
		t.Fatalf("turning %q with a running install", got)
	}
	if _, err := db.Exec(`UPDATE service_operations SET status = 'failed' WHERE id = 'op-s3'`); err != nil {
		t.Fatal(err)
	}
	if got := f.panel.dbmTurning(context.Background(), time.Now()); got != "" {
		t.Fatalf("turning %q after the operation failed", got)
	}
	// The kick wakes the door's beat at once.
	f.panel.dbmKick()
	f.panel.dbmKick()
	began = time.Now()
	if !dbmWaitBeat(make(chan struct{}), kick, time.Hour) || time.Since(began) > time.Second {
		t.Fatal("the kick did not wake the beat")
	}
}

// ---- item 2: port 1925 in CelikPanel's firewall ----

func TestDBManagerFirewallPort(t *testing.T) {
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: []string{"nginx", "dbmanager"}}
	panel := &Panel{}
	attachFirewallSyncTestAgent(t, panel, agent)
	l := &panel.dbManager.listener
	desired := func() bool {
		t.Helper()
		tcp, _, err := panel.desiredFirewallPorts()
		if err != nil {
			t.Fatal(err)
		}
		return slices.Contains(tcp, panellisten.DBManagerPort)
	}
	l.started, l.state = true, dbmListenerListening
	if !desired() {
		t.Fatal("installed and listening, yet 1925 is not let in")
	}
	// Fix round 1 (decision 1): every closed reason but "starting" leaves
	// it out, the empty code included.
	for _, code := range []dbmCode{dbmCodePortSite, dbmCodePortInUse, dbmCodePortUnchecked, dbmCodeNotHTTPS, dbmCodeNoScreens,
		dbmCodeOff, dbmCodePartlyInstalled, dbmCodeRecordUnread, dbmCodeNotCarried, dbmCodeStateUnknown, dbmCodeStopFailed,
		dbmCodePlatformRefused, ""} {
		l.state, l.code = dbmListenerClosed, string(code)
		if desired() {
			t.Fatalf("%q: 1925 is let in", code)
		}
	}
	// Starting: the rule it had, read from the firewall.
	l.state, l.code = dbmListenerClosed, string(dbmCodeStarting)
	if desired() {
		t.Fatal("starting: 1925 is let in although the firewall does not hold it")
	}
	agent.mu.Lock()
	agent.status.TCPPorts = []int{22, 1923, panellisten.DBManagerPort}
	agent.mu.Unlock()
	if !desired() {
		t.Fatal("starting: the rule the firewall held is taken away")
	}
	site := dbmSiteOnPort
	t.Cleanup(func() { dbmSiteOnPort = site })
	dbmSiteOnPort = func(*Panel) (string, error) { return "node.example.test", nil }
	if desired() {
		t.Fatal("starting with a site on 1925: 1925 is let in")
	}
	dbmSiteOnPort = func(*Panel) (string, error) { return "", fmt.Errorf("the sites could not be read") }
	if desired() {
		t.Fatal("starting with a site check that cannot be read: 1925 is let in")
	}
	dbmSiteOnPort = site
	// The sync itself reads the rule from its own read of the firewall.
	if err := panel.syncFirewall(context.Background()); err != nil {
		t.Fatal(err)
	}
	agent.mu.Lock()
	applied := agent.applyRequests[len(agent.applyRequests)-1].TCPPorts
	agent.mu.Unlock()
	if !slices.Contains(applied, panellisten.DBManagerPort) {
		t.Fatalf("starting: the sync took 1925 away: %v", applied)
	}
	// The panel's own port is 1925: the tool's entry leaves it out, even
	// while the door listens (the panel's own rule lets its port in).
	l.state, l.code = dbmListenerListening, ""
	t.Setenv("CELIKPANEL_LISTEN", ":1925")
	if !panel.dbmDoorCannotUsePort(nil) {
		t.Fatal("the panel's own port is 1925, yet the tool's entry lets it in")
	}
	t.Setenv("CELIKPANEL_LISTEN", ":1923")
	// Not installed (turned off): out.
	l.state, l.code = dbmListenerListening, ""
	agent.mu.Lock()
	agent.installed = []string{"nginx"}
	agent.mu.Unlock()
	if desired() {
		t.Fatal("1925 is let in without the tool")
	}
	// The scan cannot be read: no set at all (the firewall keeps its rules).
	agent.mu.Lock()
	agent.installed, agent.installedErr = nil, fmt.Errorf("the tool's record could not be read")
	agent.mu.Unlock()
	if _, _, err := panel.desiredFirewallPorts(); err == nil {
		t.Fatal("a desired set without the scan")
	}
}

// ---- item 1: listed in Components, out of every bundle and setup step ----

func TestDBManagerEntryIsOutOfBundlesSetupAndOfferings(t *testing.T) {
	// Slice S4 (decision 3): the two database bundles hold the tool after
	// their engine; no other bundle holds it, and none needs it first.
	for _, definition := range bundleDefinitions {
		if slices.Contains(definition.Prerequisites, core.DBManagerServiceID) {
			t.Fatalf("bundle %s needs the tool first", definition.ID)
		}
		holds := slices.Contains(definition.Components, core.DBManagerServiceID)
		switch definition.ID {
		case "db.mariadb", "db.postgresql":
			if !holds || definition.Components[len(definition.Components)-1] != core.DBManagerServiceID {
				t.Fatalf("bundle %s does not end with the tool: %v", definition.ID, definition.Components)
			}
		default:
			if holds {
				t.Fatalf("bundle %s holds the tool", definition.ID)
			}
		}
	}
	if slices.Contains(serverSetupSelectableComponents, core.DBManagerServiceID) || slices.Contains(serverSetupRequiredComponents, core.DBManagerServiceID) {
		t.Fatal("the setup offers the tool")
	}
	host := core.ManagedServiceHostProfile{PackageFamily: "apt", DistroFamily: "debian", ServiceManager: "systemd", DistroID: "debian", VersionID: "13", Architecture: "amd64"}
	catalog := buildServerSetupComponentCatalogFrom(serverSetupCatalogInputs{Host: host, InventoryReady: true, DNSState: &dnsEngineDBState{}})
	for _, choice := range catalog.Components {
		if choice.ID == core.DBManagerServiceID {
			t.Fatal("the setup's catalogue lists the tool")
		}
	}
	if customerOffering("component:" + core.DBManagerServiceID) {
		t.Fatal("a plan or store can offer the tool")
	}
	listed := false
	for _, service := range catalogView(nil, "apt") {
		if service.ID == core.DBManagerServiceID {
			listed = service.InstalledEvidence == core.EvidenceCarried && service.Kind == core.KindTool && len(service.Packages) == 0
		}
	}
	if !listed {
		t.Fatal("Components does not list the tool as carried")
	}
	// Only the administrator installs it.
	request := httptest.NewRequest(http.MethodPost, "/api/v1/service/install", nil)
	request = request.WithContext(context.WithValue(request.Context(), callerKey, dbmTestCaller(doorResellerID, roleReseller)))
	recorder := httptest.NewRecorder()
	if requireAdministratorForComponent(recorder, request, core.DBManagerServiceID) || recorder.Code != http.StatusForbidden {
		t.Fatalf("a reseller passed: %d", recorder.Code)
	}
}

// ---- item 1/5: Components and the removal plan ----

func TestDBManagerComponentsEntry(t *testing.T) {
	f := newDBMFixture(t)
	swapS3(t, true, map[string]bool{"mariadb": true}, dbToolsFirewallOff)
	dbmSetListener(f.panel, dbmListenerListening, "", "")
	installed := true
	services := []ManagedServiceResponse{{ID: "nginx"}, {ID: core.DBManagerServiceID, IsInstalled: &installed}}
	// Fix round 1 of S3 (decision 7): the findings as the Agent's tool-wide
	// reading gives them (cmd/agent templateFindings, protectionFinding and
	// runningWithoutTemplate), field for field.
	const template = "/etc/systemd/system/celikpanel-dbmanager@.service"
	const accept = "/run/systemd/system/celikpanel-dbmanager-http@.socket.d/accept.conf"
	const nice = template + ".d/nice.conf"
	f.panel.dbManager.agentState.note(transport.DBManagerResponse{OK: true, Findings: []transport.DBManagerFinding{
		{Code: "DBM_UNIT_FAILED", Unit: "celikpanel-dbmanager@4.service", Setting: "ActiveState", Got: "failed",
			Want: "the server's administrator reads why in its log (journalctl -u celikpanel-dbmanager@4.service); the next Open of the database tool for its subscription resets the failed units (systemctl reset-failed) and starts its sockets again; this read changed nothing"},
		{Code: string(dbmCodeReducedProt), Setting: "IPAddressDeny=any IPAddressAllow=localhost", Want: "enforced on this server",
			Got: "not enforced on this server: the instances can open network connections beyond it"},
		{Code: string(dbmCodeTemplateChanged), File: template,
			Got: "changed on this server: CelikPanel keeps it and does not overwrite it", Want: "the server's owner moves it away, then the tool is turned on again and CelikPanel writes its own text"},
		{Code: string(dbmCodeOwnerSetting), File: nice},
		{Code: string(dbmCodeBreaking), File: accept, Setting: "Accept", Blocking: true},
	}, Owed: []string{"reload"}}, nil, time.Now())
	services = f.panel.dbmDecorateServices(context.Background(), services)
	block := services[1].DBManager
	if services[0].DBManager != nil || block == nil || !block.Carried || !block.Screens || !block.Listening || block.State != nil ||
		block.FirewallNote == nil || block.RemovalNote["en"] == "" || !sameWords(block.ServicesLine, dbmListeningLine) || block.CanTurnOn {
		t.Fatalf("block %+v", block)
	}
	if len(block.Findings) != 4 || block.Protection == nil || block.Protection.Code != string(dbmCodeReducedProt) || len(block.Owed) != 1 {
		t.Fatalf("findings %+v protection %+v owed %+v", block.Findings, block.Protection, block.Owed)
	}
	for i, want := range []struct {
		code dbmCode
		name string
	}{{dbmCodeUnitFailed, "celikpanel-dbmanager@4.service"}, {dbmCodeTemplateChanged, template}, {dbmCodeOwnerSetting, ""}, {dbmCodeBreaking, "Accept in " + accept}} {
		got := block.Findings[i]
		if got.Code != string(want.code) || !strings.Contains(got.Words["en"], want.name) || strings.Contains(got.Words["en"]+got.Words["tr"], "{") ||
			got.Words["tr"] == "" || got.Words["en"] == dbmCannotOpenNowAdmin["en"] {
			t.Fatalf("finding %d: %+v", i, got)
		}
	}
	// Without a carried program: Install is not offered, with the reason.
	swapS3(t, false, map[string]bool{"mariadb": true}, dbToolsFirewallApplied)
	off := false
	services = f.panel.dbmDecorateServices(context.Background(), []ManagedServiceResponse{{ID: core.DBManagerServiceID, IsInstalled: &off}})
	if !services[0].NotOffered || services[0].NotOfferedReason == "" || services[0].DBManager.Carried {
		t.Fatalf("not carried: %+v", services[0])
	}
}

func TestDBManagerRemovalPlanIsCarried(t *testing.T) {
	f := newDBMFixture(t)
	svc := core.GetManagedServiceByID(core.DBManagerServiceID)
	response, err := serviceRemovalImpact(context.Background(), f.panel.db.GetDB(), svc, "apt", map[string]bool{core.DBManagerServiceID: true, "mariadb": true}, removalHostFacts{})
	if err != nil {
		t.Fatal(err)
	}
	if response.Removal != "carried" || response.Packages == nil || len(response.Packages) != 0 {
		t.Fatalf("removal %q packages %v", response.Removal, response.Packages)
	}
	raw, _ := json.Marshal(response)
	if !strings.Contains(string(raw), `"packages":[]`) {
		t.Fatalf("packages not an empty list: %s", raw)
	}
}

// ---- the idle page's minutes ----

func TestDBManagerIdlePageSaysTheWindowsMinutes(t *testing.T) {
	f := newDBMFixture(t)
	w := f.open(t, doorCustomerID, 5, 6, nil)
	s := &f.panel.dbManager
	s.mu.Lock()
	window := *s.windows[w.id]
	s.ended = keepDBToolsEnded(s.ended, "other-key", dbToolsEnded{cause: dbToolsReason(dbmCodeIdle), at: time.Now(), minutes: 7,
		client: dbmEndedClient(window.client, window.setHash)}, time.Now())
	s.mu.Unlock()
	if w.set == nil || w.set.Name != dbmCookieName {
		t.Fatal("no set cookie")
	}
	cookie := w.set.Value
	if got := s.idleEndedMinutes(cookie, window.client, time.Now()); got != 7 {
		t.Fatalf("minutes %d", got)
	}
	if got := s.idleEndedMinutes(cookie, "198.51.100.9", time.Now()); got != 0 {
		t.Fatal("told to another address")
	}
	if got := s.idleEndedMinutes("", window.client, time.Now()); got != 0 {
		t.Fatal("told without the cookie")
	}
}
