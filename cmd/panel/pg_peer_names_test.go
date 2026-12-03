package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a, part 2 (pg_peer_names.go): PostgreSQL's peer rule lets a system
// account X sign in over the local socket as the PostgreSQL user X without a
// password, so a site's account and a database user never share a name: both
// are refused before anything is written.

// holdDatabaseRoleReads: no test asks a real Agent which names are
// PostgreSQL roles; the answer is "no PostgreSQL" unless a test installs its
// own (TestMain).
func holdDatabaseRoleReads() {
	claimDatabaseRoles = func(*Panel, context.Context, []string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, nil
	}
}

// withDatabaseRoles installs an answer for one test.
func withDatabaseRoles(t *testing.T, answer func(names []string) (transport.PostgreSQLRoleNamesResponse, error)) {
	t.Helper()
	saved := claimDatabaseRoles
	claimDatabaseRoles = func(_ *Panel, _ context.Context, names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		return answer(names)
	}
	t.Cleanup(func() { claimDatabaseRoles = saved })
}

// pgPeerServer records a PostgreSQL engine (host) and returns its id.
func pgPeerServer(t *testing.T, p *Panel, engine, host string, port int) int {
	t.Helper()
	db := p.db.GetDB()
	var typeID int
	if err := db.QueryRow(`SELECT id FROM database_server_types WHERE name = ?`, engine).Scan(&typeID); err != nil {
		t.Fatalf("type %s: %v", engine, err)
	}
	result, err := db.Exec(`INSERT INTO database_servers (subscription_id, type_id, name, host, port) VALUES (1, ?, ?, ?, ?)`,
		typeID, engine+"-"+host, host, port)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	return int(id)
}

// pgPeerUser records a database user of subscription on serverID.
func pgPeerUser(t *testing.T, p *Panel, serverID, subscription int, name string) {
	t.Helper()
	if _, err := p.db.GetDB().Exec(`INSERT INTO database_users (server_id, subscription_id, username, password) VALUES (?, ?, ?, 'sealed')`,
		serverID, subscription, name); err != nil {
		t.Fatal(err)
	}
}

// Part 2a: a new site whose account is a PostgreSQL user CelikPanel records
// on this server is refused before anything is made; the customer reads the
// one name rule's answer, the administrator reads why.
func TestPGPeerNamesSiteWhoseAccountIsARecordedDatabaseUserIsRefused(t *testing.T) {
	p, agent := nameRuleFixture(t)
	server := pgPeerServer(t, p, "postgresql", "localhost", 5432)
	pgPeerUser(t, p, server, 2, "shop_com_main_user")
	const domain = "shop-com-main.user"

	w := nameRuleCreate(t, p, nameRuleBob, 3, domain)
	nameRuleRefused(t, w, "bob's "+domain)
	answer := decodeClaimAnswer(t, w.Body.String())
	if answer.Reason != "" || len(answer.Vars) != 1 || answer.Vars["name"] != domain {
		t.Fatalf("the customer's answer says more than the name: %+v", answer)
	}
	for _, leak := range []string{"shop_com_main_user", "alice", "PostgreSQL", "database user"} {
		if strings.Contains(w.Body.String(), leak) {
			t.Fatalf("the customer's answer names %q: %s", leak, w.Body.String())
		}
	}

	w = nameRuleCreate(t, p, nameRuleAdmin, 1, domain)
	answer = decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRole || answer.Vars["account"] != "shop_com_main_user" ||
		answer.Vars["where"] != "PostgreSQL, port 5432" || !strings.Contains(answer.Error, "without a password") ||
		!strings.HasSuffix(answer.Error, "Nothing was changed. Choose another name for the site.") || strings.Contains(strings.ToLower(answer.Error), "remove") {
		t.Fatalf("the administrator's answer: %d %+v", w.Code, answer)
	}
	// Review S2: when the recorded user belongs to a domain (a database of
	// that domain), the administrator reads which; still one action.
	db := p.db.GetDB()
	for _, stmt := range []string{
		`INSERT INTO domains(id,subscription_id,name) VALUES (60,2,'shop.com')`,
		`INSERT INTO databases_v2(id,server_id,subscription_id,domain_id,name) VALUES (61,` + strconv.Itoa(server) + `,2,60,'shop_com_main')`,
		`INSERT INTO database_user_grants(database_id,user_id) SELECT 61, id FROM database_users WHERE username = 'shop_com_main_user'`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, domain)
	answer = decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRole+"_domain" || answer.Vars["owner"] != "shop.com" ||
		!strings.Contains(answer.Error, "belongs to the domain shop.com") || strings.Contains(strings.ToLower(answer.Error), "remove") {
		t.Fatalf("the administrator's answer with the domain: %d %+v", w.Code, answer)
	}
	w = nameRuleCreate(t, p, nameRuleBob, 3, domain)
	if answer := decodeClaimAnswer(t, w.Body.String()); answer.Reason != "" || len(answer.Vars) != 1 || strings.Contains(w.Body.String(), "shop.com") {
		t.Fatalf("the customer's answer names the domain: %s", w.Body.String())
	}
	if names := agent.createdNames(); len(names) != 0 {
		t.Fatalf("sites made on the server: %v", names)
	}
	var count int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = ?`, domain).Scan(&count); err != nil || count != 0 {
		t.Fatalf("domain recorded: %d %v", count, err)
	}
	// A remote PostgreSQL's user is not this server's: no refusal for it.
	remote := pgPeerServer(t, p, "postgresql", "db.example.test", 5432)
	pgPeerUser(t, p, remote, 2, "other_com_x_user")
	if w := nameRuleCreate(t, p, nameRuleBob, 3, "other-com-x.user"); w.Code != http.StatusOK {
		t.Fatalf("a remote engine's user refused a site: %d %s", w.Code, w.Body.String())
	}
}

// Part 2a: a role of any cluster the Agent reads (an owner-made one included)
// refuses the site; the administrator reads which cluster.
func TestPGPeerNamesSiteWhoseAccountIsARoleOfAClusterIsRefused(t *testing.T) {
	p, agent := nameRuleFixture(t)
	var asked []string
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		asked = append(asked, names...)
		resp := transport.PostgreSQLRoleNamesResponse{Installed: true}
		for _, name := range names {
			if name == "reports" {
				resp.Found = append(resp.Found, transport.PostgreSQLRoleNameFound{Name: name, Cluster: "PostgreSQL 16/second", Port: 5433, Login: true})
			}
		}
		return resp, nil
	})
	// "reports" is a domain's account only through a name with no dot; the
	// one name rule asks for the account of what is added.
	refusal, err := p.siteAccountDatabaseRoleClaim(context.Background(), "reports.test", "reports")
	if err != nil || refusal == nil || refusal.Reason != hostnameClaimDatabaseRole || refusal.Holder != "PostgreSQL 16/second" {
		t.Fatalf("refusal = %+v, %v", refusal, err)
	}
	w := nameRuleCreate(t, p, nameRuleAdmin, 1, "sales.test")
	if w.Code != http.StatusOK || len(asked) == 0 || asked[len(asked)-1] != "sales_test" {
		t.Fatalf("an unrelated name: %d %s (asked %v)", w.Code, w.Body.String(), asked)
	}
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{Installed: true, Found: []transport.PostgreSQLRoleNameFound{{Name: names[0], Cluster: "PostgreSQL 17/main", Port: 5432}}}, nil
	})
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "owner-made.test")
	answer := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRole || answer.Vars["where"] != "PostgreSQL 17/main" {
		t.Fatalf("a cluster's role: %d %+v", w.Code, answer)
	}
	if got := strings.Join(agent.createdNames(), ","); got != "sales.test" {
		t.Fatalf("sites made on the server: %s", got)
	}
}

// Part 2a: roles that cannot be read refuse the site with a true reason and
// a way to try again; a server without PostgreSQL has no roles.
func TestPGPeerNamesUnreadRolesRefuseTheSiteWithTryAgain(t *testing.T) {
	p, agent := nameRuleFixture(t)
	for _, tc := range []struct {
		what   string
		answer func([]string) (transport.PostgreSQLRoleNamesResponse, error)
		why    string
	}{
		{"the Agent does not answer", func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
			return transport.PostgreSQLRoleNamesResponse{}, errors.New("connection refused")
		}, "did not answer"},
		{"the Agent's own error", func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
			return transport.PostgreSQLRoleNamesResponse{Installed: true, Error: "the PostgreSQL clusters could not be listed"}, nil
		}, "could not be listed"},
		{"a cluster that cannot be read", func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
			return transport.PostgreSQLRoleNamesResponse{Installed: true, Unread: []transport.PostgreSQLRoleNamesUnread{{Cluster: "PostgreSQL 15/main", Port: 5432, Reason: "its files cannot be read"}}}, nil
		}, "PostgreSQL 15/main: its files cannot be read"},
	} {
		withDatabaseRoles(t, tc.answer)
		w := nameRuleCreate(t, p, nameRuleBob, 3, "blocked.test")
		answer := decodeClaimAnswer(t, w.Body.String())
		if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRolesUnread || len(answer.Vars) != 1 ||
			!strings.Contains(answer.Error, "Try again") || strings.Contains(answer.Error, tc.why) {
			t.Fatalf("%s, customer: %d %+v", tc.what, w.Code, answer)
		}
		w = nameRuleCreate(t, p, nameRuleAdmin, 1, "blocked.test")
		answer = decodeClaimAnswer(t, w.Body.String())
		if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRolesUnread+"_admin" ||
			answer.Vars["account"] != "blocked_test" || !strings.Contains(answer.Vars["why"], tc.why) || !strings.Contains(answer.Error, "try again") {
			t.Fatalf("%s, administrator: %d %+v", tc.what, w.Code, answer)
		}
	}
	if names := agent.createdNames(); len(names) != 0 {
		t.Fatalf("sites made while the roles were unread: %v", names)
	}
	// No PostgreSQL installed: nothing to meet.
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, nil
	})
	if w := nameRuleCreate(t, p, nameRuleBob, 3, "blocked.test"); w.Code != http.StatusOK {
		t.Fatalf("without PostgreSQL: %d %s", w.Code, w.Body.String())
	}
}

// Part 2a: the Agent's own refusal (it checks again) reaches the person as
// the one name rule's answer, and the domain is not kept.
func TestPGPeerNamesAgentRefusalIsTheNameRulesAnswer(t *testing.T) {
	p, agent := nameRuleFixture(t)
	agent.refuseCode, agent.refuseDetail = transport.SiteAccountDatabaseRole, "PostgreSQL 16/main"
	w := nameRuleCreate(t, p, nameRuleBob, 3, "late.test")
	nameRuleRefused(t, w, "the Agent's refusal")
	if answer := decodeClaimAnswer(t, w.Body.String()); answer.Reason != "" || len(answer.Vars) != 1 || strings.Contains(w.Body.String(), "PostgreSQL") {
		t.Fatalf("customer: %+v", answer)
	}
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "late.test")
	if answer := decodeClaimAnswer(t, w.Body.String()); w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRole || answer.Vars["where"] != "PostgreSQL 16/main" {
		t.Fatalf("administrator: %d %+v", w.Code, answer)
	}
	agent.refuseCode, agent.refuseDetail = transport.SiteAccountDatabaseRolesUnread, "PostgreSQL 16/main: it did not answer"
	w = nameRuleCreate(t, p, nameRuleBob, 3, "late.test")
	if answer := decodeClaimAnswer(t, w.Body.String()); w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRolesUnread || !strings.Contains(answer.Error, "Try again") {
		t.Fatalf("unread, customer: %d %+v", w.Code, answer)
	}
	var kept int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'late.test'`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("the refused domain was kept: %d %v", kept, err)
	}

	err := errors.Join(&services.SiteAccountRoleError{Detail: "PostgreSQL 16/main"}, nil)
	refusal, ok := siteAccountRoleRefusal(err, "shop-com-main.user")
	if !ok || refusal.Reason != hostnameClaimDatabaseRole || refusal.Other != "shop_com_main_user" || refusal.Holder != "PostgreSQL 16/main" {
		t.Fatalf("refusal = %+v %v", refusal, ok)
	}
	refusal, ok = siteAccountRoleRefusal(&services.SiteAccountRoleError{Unread: true, Detail: "PostgreSQL 16/main: stopped"}, "x.test")
	if !ok || refusal.Reason != hostnameClaimDatabaseRolesUnread {
		t.Fatalf("unread refusal = %+v %v", refusal, ok)
	}
	if _, ok := siteAccountRoleRefusal(errors.New("other"), "x.test"); ok {
		t.Fatal("another error became a name refusal")
	}
	for _, admin := range []bool{false, true} {
		_, message, vars := hostnameClaimMessage(&hostnameClaimRefusal{Reason: hostnameClaimDatabaseRole, Name: "x.test", Other: "x_test", Holder: "PostgreSQL 16/main"}, admin)
		if admin != strings.Contains(message, "PostgreSQL 16/main") || admin != (vars["where"] != "") {
			t.Fatalf("admin=%v: %q %v", admin, message, vars)
		}
	}
}

// Review S2: no customer reads a path, a command, an account or a cluster
// name that is not theirs - in every refusal of this slice a customer can
// receive - and the lines and alerts that name them are the
// administrator's alone (admin-only API paths; alert mail goes to
// administrators only).
func TestPGPeerNamesCustomerReadsNothingThatIsNotTheirs(t *testing.T) {
	foreign := []string{"victim_user", "victim.example", "PostgreSQL", "16/main", "/var/lib", "global/1260", "pg_lsclusters", "psql", "celikpanel_admin", "port 5432"}
	holder := "PostgreSQL 16/main: it does not run and its role file could not be read (open /var/lib/postgresql/16/main/global/1260: permission denied); pg_lsclusters"
	for _, reason := range []string{hostnameClaimDatabaseRole, hostnameClaimDatabaseRolesUnread, hostnameClaimDatabaseNameBusy, hostnameClaimAccountTaken, hostnameClaimAccountKept} {
		refusal := &hostnameClaimRefusal{Reason: reason, Name: "mine.test", Other: "victim_user", Holder: holder, OwnerDomain: "victim.example"}
		_, message, vars := hostnameClaimMessage(refusal, false)
		for key, value := range vars {
			if key != "name" || value != "mine.test" {
				t.Fatalf("%s: the customer's answer carries %s=%q", reason, key, value)
			}
		}
		for _, word := range foreign {
			if strings.Contains(message, word) {
				t.Fatalf("%s: the customer reads %q: %s", reason, word, message)
			}
		}
		// The administrator does read why (the same refusal).
		if _, adminMessage, _ := hostnameClaimMessage(refusal, true); !strings.Contains(adminMessage, "victim_user") {
			t.Fatalf("%s: the administrator's answer does not say why: %s", reason, adminMessage)
		}
	}
	customer := httptest.NewRequest(http.MethodPost, "/", nil)
	customer = customer.WithContext(context.WithValue(customer.Context(), callerKey, nameRuleBob))
	for name, write := range map[string]func(http.ResponseWriter, *http.Request, string){
		"reserved": writeDatabaseUserNameReserved, "busy": writeDatabaseUserNameBusy,
	} {
		w := httptest.NewRecorder()
		write(w, customer, "s3_mine")
		answer := decodeClaimAnswer(t, w.Body.String())
		if answer.Reason != "" || len(answer.Vars) != 1 || answer.Vars["name"] != "s3_mine" {
			t.Fatalf("%s: %s", name, w.Body.String())
		}
		for _, word := range append(foreign, "site", "system account") {
			if strings.Contains(w.Body.String(), word) {
				t.Fatalf("%s: the customer reads %q: %s", name, word, w.Body.String())
			}
		}
	}
	// Problems now and its alerts are the administrator's; alert mail goes
	// to administrators only.
	for _, path := range []string{"/api/v1/metrics/problems", "/api/v1/metrics/alerts"} {
		if !isAdminOnlyPath(path) {
			t.Fatalf("%s is not the administrator's alone", path)
		}
	}
}

// Part 2b: a new PostgreSQL user of this machine named like a system account
// (a site's account or any account of the server) is refused; a MariaDB or a
// remote engine is not concerned.
func TestPGPeerNamesDatabaseUserNamedLikeAnAccountIsRefused(t *testing.T) {
	p, _ := nameRuleFixture(t)
	ctx := context.Background()
	saved := claimSystemAccountExists
	claimSystemAccountExists = func(name string) bool { return name == "backup_sys" }
	t.Cleanup(func() { claimSystemAccountExists = saved })
	if w := nameRuleCreate(t, p, nameRuleAlice, 2, "shop-com-main.user"); w.Code != http.StatusOK {
		t.Fatalf("alice's site: %d %s", w.Code, w.Body.String())
	}
	local := pgPeerServer(t, p, "postgresql", "127.0.0.1", 5432)
	remote := pgPeerServer(t, p, "postgresql", "db.example.test", 5432)
	maria := pgPeerServer(t, p, "mariadb", "localhost", 3306)
	for _, tc := range []struct {
		server int
		user   string
		want   string
	}{
		{local, "shop_com_main_user", "account"},
		{local, "backup_sys", "account"},
		{local, "shop_com_other_user", ""},
		{remote, "shop_com_main_user", ""},
		{maria, "shop_com_main_user", ""},
		{9999, "shop_com_main_user", ""},
	} {
		got, err := p.databaseNameTakenOnEngine(ctx, tc.server, "somedb", tc.user, false)
		if err != nil || got != tc.want {
			t.Fatalf("server %d user %s: %q %v (want %q)", tc.server, tc.user, got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		caller *Caller
		reason string
		says   string
	}{
		{nameRuleBob, "", "cannot be used for a database user"},
		{nameRuleAdmin, "system_account", "without a password"},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r = r.WithContext(context.WithValue(r.Context(), callerKey, tc.caller))
		w := httptest.NewRecorder()
		writeDatabaseUserNameReserved(w, r, "shop_com_main_user")
		answer := decodeClaimAnswer(t, w.Body.String())
		if w.Code != http.StatusConflict || answer.Code != errCodeDatabaseUserNameReserved || answer.Reason != tc.reason ||
			answer.Vars["name"] != "shop_com_main_user" || !strings.Contains(answer.Error, tc.says) || strings.Contains(answer.Error, "shop-com-main.user") {
			t.Fatalf("%+v: %d %+v", tc.caller, w.Code, answer)
		}
	}
}
