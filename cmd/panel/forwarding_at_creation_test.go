package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 19 December 2026 (owner: "ekleme formuna yönlendirme seçeneğini koy"): Add
// domain creates a forwarding domain in one request. These tests pin that the
// result is the state "add as a website, then change to Forwarding" leaves,
// that nothing forwards through an empty site in between, and that creation
// and the hosting page refuse the same targets with the same answer.

// forwardingAgent records the creations and the web server files it is asked
// for.
type forwardingAgent struct {
	nameRuleAgent
	verifiedAPTAgentRPCFixture
	vhostMu sync.Mutex
	vhosts  []transport.ApplyVhostRequest
}

func (a *forwardingAgent) ApplyVhost(req *transport.ApplyVhostRequest, resp *transport.ApplyVhostResponse) error {
	a.vhostMu.Lock()
	a.vhosts = append(a.vhosts, *req)
	a.vhostMu.Unlock()
	resp.Config = "ok"
	return nil
}

func forwardingFixture(t *testing.T, installed []string) (*Panel, *forwardingAgent) {
	t.Helper()
	p := newDNSPanelForTest(t)
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO users(id,username,password_hash,email,role) VALUES (1,'admin','hash','admin@example.test','admin')`,
		`INSERT INTO users(id,username,password_hash,email,role) VALUES (2,'alice','hash','alice@example.test','customer')`,
		`INSERT INTO subscriptions(id,owner_id,name) VALUES (1,1,'admin')`,
		`INSERT INTO subscriptions(id,owner_id,name) VALUES (2,2,'alice')`,
	} {
		if _, err := p.db.GetDB().Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.saveSetupDNSManagementMode(ctx, setupDNSModeExternal); err != nil {
		t.Fatal(err)
	}
	agent := &forwardingAgent{nameRuleAgent: nameRuleAgent{setupDNSHostingAgent: setupDNSHostingAgent{hostingCapabilitiesTestAgent: hostingCapabilitiesTestAgent{installed: installed}}}}
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		a, b := net.Pipe()
		go server.ServeConn(a)
		return rpc.NewClient(b), nil
	}
	client, err := connector(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	p.pkgFamilyVal = "apt"
	p.agentClient = transport.NewReconnectingClientWithContextConnector(client, connector)
	p.orchestrator = services.NewSiteOrchestrator(p.db.GetDB(), p.agentClient)
	return p, agent
}

func forwardingCreate(t *testing.T, p *Panel, caller *Caller, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/domains/create", strings.NewReader(body))
	r = r.WithContext(context.WithValue(r.Context(), callerKey, caller))
	w := httptest.NewRecorder()
	p.handleCreateDomain(w, r)
	return w
}

func forwardingHostingChange(t *testing.T, p *Panel, caller *Caller, domainID int, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/domains/%d/hosting", domainID), strings.NewReader(body))
	r = r.WithContext(context.WithValue(r.Context(), callerKey, caller))
	w := httptest.NewRecorder()
	p.handleUpdateHosting(w, r, domainID)
	return w
}

func domainIDNamed(t *testing.T, p *Panel, name string) int {
	t.Helper()
	var id int
	if err := p.db.GetDB().QueryRow(`SELECT id FROM domains WHERE name = ?`, name).Scan(&id); err != nil {
		t.Fatalf("domain %s: %v", name, err)
	}
	return id
}

// rowOf reads every column of one row, with the values that name the domain
// written as "<name>" so that two domains' rows compare. Identities and
// times are left out: they differ between any two rows.
func rowOf(t *testing.T, p *Panel, table, where string, arg any, name string) map[string]any {
	t.Helper()
	rows, err := p.db.GetDB().Query(`SELECT * FROM `+table+` WHERE `+where+` = ?`, arg)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if !rows.Next() {
		t.Fatalf("no %s row for %v", table, arg)
	}
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	if err := rows.Scan(pointers...); err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		t.Fatalf("more than one %s row for %v", table, arg)
	}
	row := map[string]any{}
	for i, column := range columns {
		switch column {
		case "id", "domain_id", "created_at", "updated_at":
			continue
		}
		value := values[i]
		if raw, ok := value.([]byte); ok {
			value = string(raw)
		}
		if text, ok := value.(string); ok {
			value = strings.ReplaceAll(text, name, "<name>")
		}
		row[column] = value
	}
	return row
}

func TestForwardingAtCreationIsTheStateOfWebsiteThenForwarding(t *testing.T) {
	p, agent := forwardingFixture(t, []string{"nginx"})

	// The two-step way: a website, then Forwarding on the hosting page.
	if w := forwardingCreate(t, p, nameRuleAdmin, `{"domain":"two.test","project_type":"static"}`); w.Code != http.StatusOK {
		t.Fatalf("website: %d %s", w.Code, w.Body.String())
	}
	twoID := domainIDNamed(t, p, "two.test")
	if w := forwardingHostingChange(t, p, nameRuleAdmin, twoID, `{"project_type":"forwarding","forward_to":"https://target.example/shop","forward_code":302}`); w.Code != http.StatusOK {
		t.Fatalf("change to Forwarding: %d %s", w.Code, w.Body.String())
	}
	agent.vhostMu.Lock()
	twoVhosts := append([]transport.ApplyVhostRequest(nil), agent.vhosts...)
	agent.vhosts = nil
	agent.vhostMu.Unlock()
	if len(twoVhosts) != 1 || twoVhosts[0].ProjectType != "forwarding" {
		t.Fatalf("two-step web server files: %#v", twoVhosts)
	}

	// The one-step way.
	w := forwardingCreate(t, p, nameRuleAdmin, `{"domain":"one.test","project_type":"forwarding","forward_to":"https://target.example/shop","forward_code":302}`)
	if w.Code != http.StatusOK {
		t.Fatalf("forwarding: %d %s", w.Code, w.Body.String())
	}
	oneID := domainIDNamed(t, p, "one.test")

	// Rows: the site and the domain are the same, column by column.
	two, one := rowOf(t, p, "sites", "domain_id", twoID, "two.test"), rowOf(t, p, "sites", "domain_id", oneID, "one.test")
	if !reflect.DeepEqual(one, two) {
		t.Fatalf("site rows differ:\none-step %v\ntwo-step %v", one, two)
	}
	if one["project_type"] != "forwarding" || one["forward_to"] != "https://target.example/shop" || fmt.Sprint(one["forward_code"]) != "302" {
		t.Fatalf("one-step site row %v", one)
	}
	if d1, d2 := rowOf(t, p, "domains", "id", oneID, "one.test"), rowOf(t, p, "domains", "id", twoID, "two.test"); !reflect.DeepEqual(d1, d2) {
		t.Fatalf("domain rows differ:\n%v\n%v", d1, d2)
	}

	// Account and folder: the Agent is asked for the same site, by its
	// name, with the target and kind added. No other file is written, so no
	// moment serves an empty site.
	agent.mu.Lock()
	created := append([]transport.CreateSiteRequest(nil), agent.created...)
	agent.mu.Unlock()
	if len(created) != 2 {
		t.Fatalf("creations: %d", len(created))
	}
	staticReq, forwardReq := created[0], created[1]
	if forwardReq.ProjectType != "forwarding" || forwardReq.ForwardTo != "https://target.example/shop" || forwardReq.ForwardCode != 302 {
		t.Fatalf("the creation was not asked forwarding: %#v", forwardReq)
	}
	if staticReq.ProjectType != "static" || staticReq.ForwardTo != "" || staticReq.ForwardCode != 0 {
		t.Fatalf("the website creation carried a target: %#v", staticReq)
	}
	same := func(r transport.CreateSiteRequest, name string) transport.CreateSiteRequest {
		r.SiteID, r.DomainID, r.Password, r.CreationID = 0, 0, "", ""
		r.ProjectType, r.ForwardTo, r.ForwardCode = "", "", 0
		r.Domain = strings.ReplaceAll(r.Domain, name, "<name>")
		r.DocumentRoot = strings.ReplaceAll(r.DocumentRoot, name, "<name>")
		r.Username = strings.ReplaceAll(r.Username, strings.ReplaceAll(name, ".", "_"), "<name>")
		for i := range r.ServerNames {
			r.ServerNames[i] = strings.ReplaceAll(r.ServerNames[i], name, "<name>")
		}
		r.Slice = nil
		return r
	}
	if a, b := same(forwardReq, "one.test"), same(staticReq, "two.test"); !reflect.DeepEqual(a, b) {
		t.Fatalf("the creations differ beyond the type:\n%#v\n%#v", a, b)
	}
	agent.vhostMu.Lock()
	extra := len(agent.vhosts)
	agent.vhostMu.Unlock()
	if extra != 0 {
		t.Fatalf("the one-step creation wrote %d more web server files", extra)
	}
	// The web server file the two-step way ends with forwards as the
	// creation's request does.
	if twoVhosts[0].ForwardTo != forwardReq.ForwardTo || twoVhosts[0].ForwardCode != forwardReq.ForwardCode {
		t.Fatalf("forwarding differs: %#v vs %#v", twoVhosts[0], forwardReq)
	}

	// The hosting page turns the one-step domain into a website, and back.
	if w := forwardingHostingChange(t, p, nameRuleAdmin, oneID, `{"project_type":"static"}`); w.Code != http.StatusOK {
		t.Fatalf("to website: %d %s", w.Code, w.Body.String())
	}
	if w := forwardingHostingChange(t, p, nameRuleAdmin, oneID, `{"project_type":"forwarding","forward_to":"https://target.example/shop","forward_code":302}`); w.Code != http.StatusOK {
		t.Fatalf("back to Forwarding: %d %s", w.Code, w.Body.String())
	}
	if again := rowOf(t, p, "sites", "domain_id", oneID, "one.test"); !reflect.DeepEqual(again, two) {
		t.Fatalf("after website and back: %v", again)
	}
}

func refusedForwarding(t *testing.T, w *httptest.ResponseRecorder, reason string) {
	t.Helper()
	var body apiErrorBody
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != http.StatusBadRequest || body.Code != errCodeForwardTargetInvalid || body.Reason != reason || body.Error == "" {
		t.Fatalf("want %s/%s, got %d %s", errCodeForwardTargetInvalid, reason, w.Code, w.Body.String())
	}
}

func TestForwardingAtCreationRefusesWhatTheHostingPageRefusesBeforeAnythingIsMade(t *testing.T) {
	p, agent := forwardingFixture(t, []string{"nginx"})
	if w := forwardingCreate(t, p, nameRuleAlice, `{"domain":"site.test","project_type":"static"}`); w.Code != http.StatusOK {
		t.Fatalf("website: %d %s", w.Code, w.Body.String())
	}
	siteID := domainIDNamed(t, p, "site.test")
	cases := []struct{ target, reason string }{
		{"", "scheme"},
		{"target.example", "scheme"},
		{"ftp://target.example/", "scheme"},
		{" https://target.example/", "scheme"},
		{"https://target.example/a b", "address"},
		{"https://target.example/;return 200", "address"},
		{"https://target.example/{x}", "address"},
		{"https://target.example/$host", "address"},
		{`https://target.example/"x`, "address"},
		{"https://target.example/'x", "address"},
		{`https://target.example/\x`, "address"},
		{"https://target.example/`x", "address"},
		{"https://target.example/\u0000x", "address"},
		{"https://user@target.example/", "address"},
		{"https://target.example/#part", "address"},
		{"https://", "address"},
	}
	for _, c := range cases {
		encoded, _ := json.Marshal(c.target)
		w := forwardingCreate(t, p, nameRuleAlice, `{"domain":"fwd.test","project_type":"forwarding","forward_to":`+string(encoded)+`}`)
		refusedForwarding(t, w, c.reason)
		hosting := forwardingHostingChange(t, p, nameRuleAlice, siteID, `{"project_type":"forwarding","forward_to":`+string(encoded)+`}`)
		refusedForwarding(t, hosting, c.reason)
		if body := w.Body.String(); body != hosting.Body.String() {
			t.Fatalf("%q: creation and hosting page answer differently:\n%s\n%s", c.target, body, hosting.Body.String())
		}
	}
	var domains int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'fwd.test'`).Scan(&domains); err != nil || domains != 0 {
		t.Fatalf("a refused creation left %d domains (%v)", domains, err)
	}
	if names := agent.createdNames(); len(names) != 1 {
		t.Fatalf("the Agent was asked for %v", names)
	}
	agent.vhostMu.Lock()
	defer agent.vhostMu.Unlock()
	if len(agent.vhosts) != 0 {
		t.Fatalf("a refused change wrote a web server file: %#v", agent.vhosts)
	}
}

func TestForwardingAtCreationKindAndOtherTypes(t *testing.T) {
	p, agent := forwardingFixture(t, []string{"nginx"})
	// A kind other than 302 is 301, as on the hosting page; the target is
	// stored without surrounding space.
	if w := forwardingCreate(t, p, nameRuleAlice, `{"domain":"kind.test","project_type":"forwarding","forward_to":"https://target.example/ ","forward_code":999}`); w.Code != http.StatusOK {
		t.Fatalf("forwarding: %d %s", w.Code, w.Body.String())
	}
	var to string
	var code int
	if err := p.db.GetDB().QueryRow(`SELECT forward_to, forward_code FROM sites WHERE domain_id = ?`, domainIDNamed(t, p, "kind.test")).Scan(&to, &code); err != nil || to != "https://target.example/" || code != 301 {
		t.Fatalf("stored %q %d (%v)", to, code, err)
	}
	// A website never carries a target sent with it.
	if w := forwardingCreate(t, p, nameRuleAlice, `{"domain":"web.test","project_type":"static","forward_to":"https://target.example/","forward_code":302}`); w.Code != http.StatusOK {
		t.Fatalf("website: %d %s", w.Code, w.Body.String())
	}
	var storedTo sql.NullString
	var storedCode sql.NullInt64
	if err := p.db.GetDB().QueryRow(`SELECT forward_to, forward_code FROM sites WHERE domain_id = ?`, domainIDNamed(t, p, "web.test")).Scan(&storedTo, &storedCode); err != nil || storedTo.Valid || storedCode.Valid {
		t.Fatalf("a website stored %v %v (%v)", storedTo, storedCode, err)
	}
	agent.mu.Lock()
	defer agent.mu.Unlock()
	if last := agent.created[len(agent.created)-1]; last.ForwardTo != "" || last.ForwardCode != 0 {
		t.Fatalf("a website's creation carried a target: %#v", last)
	}
}

func TestForwardingAtCreationNeedsAWebServer(t *testing.T) {
	p, agent := forwardingFixture(t, nil)
	w := forwardingCreate(t, p, nameRuleAlice, `{"domain":"fwd.test","project_type":"forwarding","forward_to":"https://target.example/"}`)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeWebServerRequired) {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if names := agent.createdNames(); len(names) != 0 {
		t.Fatalf("created %v", names)
	}
}

func TestCheckForwardingSettingsIsTheAgentsTargetRuleAndApachesToo(t *testing.T) {
	for _, c := range []struct {
		to, web, reason string
		code, want      int
	}{
		{"https://target.example/", "", "", 302, 302},
		{"http://target.example:8080/a?b=1", "nginx", "", 0, 301},
		{"https://target.example/a?b=1", "apache", "apache", 301, 0},
		{"https://target.example/%41", "apache", "apache", 301, 0},
		{"https://target.example/a", "apache", "", 301, 301},
		{"HTTPS://target.example/", "", "scheme", 301, 0},
	} {
		settings, reason := checkForwardingSettings(c.to, c.code, c.web)
		if reason != c.reason || (reason == "" && settings.Code != c.want) {
			t.Fatalf("%q on %q: %#v %q", c.to, c.web, settings, reason)
		}
	}
}
