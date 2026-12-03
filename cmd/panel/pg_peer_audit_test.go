package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a, part 3 (pg_peer_audit.go): the read-only check of existing pairs of a
// site's account and another subscription's PostgreSQL user.

// The audit lists, once per site and for the administrator, a site whose
// account is another subscription's recorded PostgreSQL user, CelikPanel's
// own database account, or a role CelikPanel does not record (review S1);
// it is silent on a clean server, without PostgreSQL and for the site's own
// subscription's user; roles it cannot read are "not checked". Nothing is
// written.
func TestPGPeerAuditListsAPlantedCollisionAndNothingElse(t *testing.T) {
	p, _ := nameRuleFixture(t)
	ctx := context.Background()
	t.Cleanup(func() {
		pgPeerAudits.Lock()
		delete(pgPeerAudits.last, p)
		pgPeerAudits.Unlock()
	})
	settings := func() int {
		var n int
		if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM panel_settings`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	roles := map[string]bool{}
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		resp := transport.PostgreSQLRoleNamesResponse{Installed: true}
		for _, name := range names {
			if roles[name] {
				resp.Found = append(resp.Found, transport.PostgreSQLRoleNameFound{Name: name, Cluster: "PostgreSQL 16/main", Port: 5432, Login: true})
			}
		}
		return resp, nil
	})
	if problems, unknown := p.pgPeerProblems(false); problems != nil || unknown != nil {
		t.Fatalf("a process that did not start the check: %+v %+v", problems, unknown)
	}
	// A clean server: sites, no role of their names.
	if w := nameRuleCreate(t, p, nameRuleAlice, 2, "alice.test"); w.Code != http.StatusOK {
		t.Fatalf("alice: %d %s", w.Code, w.Body.String())
	}
	before := settings()
	if !p.runPGPeerAudit(ctx) {
		t.Fatal("a clean read was not complete")
	}
	if problems, unknown := p.pgPeerProblems(false); len(problems) != 0 || unknown != nil {
		t.Fatalf("clean server: %+v %+v", problems, unknown)
	}
	// Planted, all made before this check: bob's site runs as alice's
	// recorded PostgreSQL user (other_customer); bob's site celikpanel.admin
	// runs as CelikPanel's own database account (engine); bob's site runs
	// as a role CelikPanel has no record of, made on the server or left
	// from an earlier removal (unrecorded); a site's own subscription's user
	// is not listed (review S1).
	server := pgPeerServer(t, p, "postgresql", "localhost", 5432)
	db := p.db.GetDB()
	for _, stmt := range []string{
		`INSERT INTO domains(id,subscription_id,name) VALUES (40,3,'shop-com-main.user')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (40,'/srv/a','static')`,
		`INSERT INTO domains(id,subscription_id,name) VALUES (41,3,'owner-made.test')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (41,'/srv/b','static')`,
		`INSERT INTO domains(id,subscription_id,name) VALUES (42,3,'bob-own.x')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (42,'/srv/c','static')`,
		`INSERT INTO domains(id,subscription_id,name) VALUES (43,3,'celikpanel.admin')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (43,'/srv/d','static')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	pgPeerUser(t, p, server, 2, "shop_com_main_user")
	pgPeerUser(t, p, server, 3, "bob_own_x")
	roles["shop_com_main_user"], roles["owner_made_test"], roles["bob_own_x"], roles[transport.DatabaseAdminAccountName] = true, true, true, true
	p.runPGPeerAudit(ctx)
	if after := settings(); after != before {
		t.Fatalf("the check wrote settings: %d -> %d", before, after)
	}
	problems, unknown := p.pgPeerProblems(false)
	if unknown != nil || len(problems) != 3 {
		t.Fatalf("planted: %+v %+v", problems, unknown)
	}
	byKey := map[string]monitoringProblem{}
	for _, line := range problems {
		if line.Kind != "postgresql_role_account" || line.Actor != "administrator" {
			t.Fatalf("line = %+v", line)
		}
		byKey[line.Key] = line
	}
	for _, want := range []struct {
		key, subject, name, kind, severity, to string
	}{
		{"postgresql_role_account:40", "shop-com-main.user", "shop_com_main_user", pgPeerOtherCustomer, "critical", "/databases"},
		// Second review m5: the site leaves, from the Domains list (its own
		// page cannot remove it).
		{"postgresql_role_account:43", "celikpanel.admin", "celikpanel_admin", pgPeerEngine, "critical", "/domains"},
		{"postgresql_role_account:41", "owner-made.test", "owner_made_test", pgPeerUnrecorded, "warning", "/domains"},
	} {
		line, ok := byKey[want.key]
		if !ok || line.Subject != want.subject || line.Name != want.name || line.Reason != want.kind || line.Severity != want.severity || line.Action.To != want.to {
			t.Fatalf("%s: %+v (want %+v)", want.key, line, want)
		}
	}
	if _, ordered := problemKindOrder["postgresql_role_account"]; !ordered || problemSource["postgresql_role_account"] != "database_roles" {
		t.Fatal("the kind is not ordered or has no source")
	}
	report := p.collectMonitoringProblems(ctx, time.Now())
	shown := map[string]string{}
	for _, problem := range report.Problems {
		shown[problem.Key] = problem.Severity
	}
	if shown["postgresql_role_account:40"] != "critical" || shown["postgresql_role_account:43"] != "critical" || shown["postgresql_role_account:41"] != "warning" {
		t.Fatalf("Problems now does not show them: %+v", report.Problems)
	}
	// The alert check is given the critical lines only: alert mail follows
	// the lines it is given, not their severity, so the unrecorded warning
	// is never mailed by itself.
	alerting := map[string]bool{}
	for _, problem := range p.collectMonitoringProblemsFor(ctx, time.Now(), true).Problems {
		alerting[problem.Key] = true
	}
	if !alerting["postgresql_role_account:40"] || !alerting["postgresql_role_account:43"] || alerting["postgresql_role_account:41"] {
		t.Fatalf("the alert check's lines: %v", alerting)
	}
	// The mail's words: CelikPanel's own account says the site must leave.
	engine, engineTR := alertLine(pendingAlertMail{kind: "postgresql_role_account", subject: "celikpanel.admin", name: "celikpanel_admin"})
	other, _ := alertLine(pendingAlertMail{kind: "postgresql_role_account", subject: "shop-com-main.user", name: "shop_com_main_user"})
	if !strings.Contains(engine, "CelikPanel's own PostgreSQL account") || !strings.Contains(engine, "site is what must leave") ||
		!strings.Contains(engineTR, "CelikPanel'in kendi PostgreSQL hesabı") || !strings.Contains(other, "another customer's PostgreSQL user") {
		t.Fatalf("alert words: %q / %q", engine, other)
	}
	before = settings()
	// Roles that cannot be read: "not checked", never fine.
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, errors.New("no answer")
	})
	if p.runPGPeerAudit(ctx) {
		t.Fatal("an unread read was reported complete")
	}
	if _, unknown := p.pgPeerProblems(false); unknown == nil || unknown.Source != "database_roles" || unknown.Reason != "unreadable" {
		t.Fatalf("unread: %+v", unknown)
	}
	// No PostgreSQL on the server: silent.
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, nil
	})
	p.runPGPeerAudit(ctx)
	if problems, unknown := p.pgPeerProblems(false); len(problems) != 0 || unknown != nil {
		t.Fatalf("without PostgreSQL: %+v %+v", problems, unknown)
	}
	if after := settings(); after != before {
		t.Fatalf("the check wrote settings: %d -> %d", before, after)
	}
}

// Review M5: the Agent refuses a whole request with a name it does not
// answer for, or with more names than it takes. The audit leaves such names
// out and asks in parts, so a server with more sites than one request takes
// is still checked (small parts here: the database's own rules make planting
// 20,000 sites take minutes), and one odd name does not refuse the read;
// adding a site with such a name is still refused as "could not be checked".
func TestPGPeerAuditAsksInPartsAndLeavesOutNamesItCannotAsk(t *testing.T) {
	if pgPeerAskPart != transport.PostgreSQLRoleNamesAskedMax || transport.PostgreSQLRoleNamesAskedMax != 20000 {
		t.Fatalf("the panel's part is %d, the Agent's limit %d", pgPeerAskPart, transport.PostgreSQLRoleNamesAskedMax)
	}
	p, _ := nameRuleFixture(t)
	ctx := context.Background()
	savedPart := pgPeerAskPart
	pgPeerAskPart = 3
	t.Cleanup(func() {
		pgPeerAskPart = savedPart
		pgPeerAudits.Lock()
		delete(pgPeerAudits.last, p)
		pgPeerAudits.Unlock()
	})
	askable := regexp.MustCompile(transport.PostgreSQLRoleNameAsked)
	var parts [][]string
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		// The Agent's own rule (cmd/agent/pg_role_names.go), with the
		// test's part as its limit.
		if len(names) > 3 {
			return transport.PostgreSQLRoleNamesResponse{Error: "too many names"}, nil
		}
		for _, name := range names {
			if !askable.MatchString(name) {
				return transport.PostgreSQLRoleNamesResponse{Error: "a name CelikPanel never makes"}, nil
			}
		}
		parts = append(parts, names)
		resp := transport.PostgreSQLRoleNamesResponse{Installed: true}
		for _, name := range names {
			if name == "bulk_1_test" || name == "bulk_6_test" {
				resp.Found = append(resp.Found, transport.PostgreSQLRoleNameFound{Name: name, Cluster: "PostgreSQL 16/main", Port: 5432, Login: true})
			}
		}
		return resp, nil
	})
	db := p.db.GetDB()
	for i := 0; i < 7; i++ {
		id := 500 + i
		if _, err := db.Exec(`INSERT INTO domains(id,subscription_id,name) VALUES (?,3,?)`, id, "bulk-"+strconv.Itoa(i)+".test"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO sites(domain_id,document_root,project_type) VALUES (?,'/srv/bulk','static')`, id); err != nil {
			t.Fatal(err)
		}
	}
	server := pgPeerServer(t, p, "postgresql", "localhost", 5432)
	pgPeerUser(t, p, server, 2, "bulk_1_test")
	if !p.runPGPeerAudit(ctx) {
		t.Fatal("the audit stayed not checked")
	}
	if len(parts) != 3 || len(parts[0]) != 3 || len(parts[1]) != 3 || len(parts[2]) != 1 {
		t.Fatalf("parts asked: %v", parts)
	}
	problems, unknown := p.pgPeerProblems(false)
	if unknown != nil || len(problems) != 2 {
		t.Fatalf("problems: %+v %+v", problems, unknown)
	}
	kinds := map[string]string{}
	for _, line := range problems {
		kinds[line.Name] = line.Reason
	}
	if kinds["bulk_1_test"] != pgPeerOtherCustomer || kinds["bulk_6_test"] != pgPeerUnrecorded {
		t.Fatalf("found in the first and the last part: %v", kinds)
	}
	// A name the Agent does not answer for is left out, not sent: the read
	// of the others is made (the database refuses such a domain, so it is
	// given here directly).
	parts = nil
	read, err := p.askPGRoleNamesInParts(ctx, []string{"bulk_1_test", "çiçek_test", "bad-name", ""})
	if err != nil || read.Error != "" || len(read.Found) != 1 || len(parts) != 1 || len(parts[0]) != 1 || parts[0][0] != "bulk_1_test" {
		t.Fatalf("odd names: %+v %v, asked %v", read, err, parts)
	}
	// A part refused, or not answered, makes the whole read not checked.
	saved := claimDatabaseRoles
	calls := 0
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		if calls++; calls == 2 {
			return transport.PostgreSQLRoleNamesResponse{}, errors.New("no answer")
		}
		return transport.PostgreSQLRoleNamesResponse{Installed: true}, nil
	})
	if p.runPGPeerAudit(ctx) {
		t.Fatal("a part without an answer was reported complete")
	}
	if _, unknown := p.pgPeerProblems(false); unknown == nil || unknown.Reason != "unreadable" {
		t.Fatalf("unread part: %+v", unknown)
	}
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{Installed: true, Unread: []transport.PostgreSQLRoleNamesUnread{{Cluster: "PostgreSQL 15/old", Reason: "stopped"}}}, nil
	})
	if p.runPGPeerAudit(ctx) {
		t.Fatal("a cluster not read was reported complete")
	}
	claimDatabaseRoles = saved
	// A site whose account cannot be asked is still refused when added.
	refusal, err := p.siteAccountDatabaseRoleClaim(ctx, "odd.test", "çiçek_test")
	if err != nil || refusal == nil || refusal.Reason != hostnameClaimDatabaseRolesUnread {
		t.Fatalf("the single-name claim: %+v %v", refusal, err)
	}
}

// This slice reads roles and refuses names; it never changes or removes a
// role and never touches PostgreSQL's access file. This is a search of the
// words; the guarantee itself is pinned by the Agent's
// TestPGRoleNamesRunsOnlyItsOneConstantStatement (review M4): the Agent sends
// one constant SELECT with no name put into it, and opens the role file
// read-only.
func TestPGPeerNamesSliceNeverChangesARole(t *testing.T) {
	for _, path := range []string{"pg_peer_names.go", "pg_peer_audit.go", "../agent/pg_role_names.go"} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// The code, not its comments (which explain pg_hba.conf's rule).
		var code []string
		for _, line := range strings.Split(string(source), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "//") {
				code = append(code, line)
			}
		}
		upper := strings.ToUpper(strings.Join(code, "\n"))
		if !strings.Contains(upper, "PG_ROLES") && !strings.Contains(upper, "CLAIMDATABASEROLES") && !strings.Contains(upper, "PGPEERPROBLEMS") {
			t.Fatalf("%s is not the slice's code", path)
		}
		for _, statement := range []string{"ALTER ROLE", "DROP ROLE", "ALTER USER", "DROP USER", "CREATE ROLE", "REASSIGN OWNED", "PG_HBA"} {
			if strings.Contains(upper, statement) {
				t.Fatalf("%s contains %s", path, statement)
			}
		}
	}
}
