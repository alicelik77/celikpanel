package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a, part 3 (pg_peer_audit.go): the read-only check of existing pairs of a
// site's account and another subscription's PostgreSQL user.

// The audit lists a site whose account is another subscription's recorded
// PostgreSQL user, once, for the administrator; it is silent on a clean
// server, without PostgreSQL, for the site's own subscription's user and for
// a role CelikPanel does not record; roles it cannot read are "not checked".
// Nothing is written.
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
	if problems, unknown := p.pgPeerProblems(); problems != nil || unknown != nil {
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
	if problems, unknown := p.pgPeerProblems(); len(problems) != 0 || unknown != nil {
		t.Fatalf("clean server: %+v %+v", problems, unknown)
	}
	// Planted: bob's site (made before this check) runs as alice's
	// recorded PostgreSQL user; an owner-made role and a site's own
	// subscription's user are not listed.
	server := pgPeerServer(t, p, "postgresql", "localhost", 5432)
	db := p.db.GetDB()
	for _, stmt := range []string{
		`INSERT INTO domains(id,subscription_id,name) VALUES (40,3,'shop-com-main.user')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (40,'/srv/a','static')`,
		`INSERT INTO domains(id,subscription_id,name) VALUES (41,3,'owner-made.test')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (41,'/srv/b','static')`,
		`INSERT INTO domains(id,subscription_id,name) VALUES (42,3,'bob-own.x')`,
		`INSERT INTO sites(domain_id,document_root,project_type) VALUES (42,'/srv/c','static')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	pgPeerUser(t, p, server, 2, "shop_com_main_user")
	pgPeerUser(t, p, server, 3, "bob_own_x")
	roles["shop_com_main_user"], roles["owner_made_test"], roles["bob_own_x"] = true, true, true
	p.runPGPeerAudit(ctx)
	if after := settings(); after != before {
		t.Fatalf("the check wrote settings: %d -> %d", before, after)
	}
	problems, unknown := p.pgPeerProblems()
	if unknown != nil || len(problems) != 1 {
		t.Fatalf("planted: %+v %+v", problems, unknown)
	}
	line := problems[0]
	if line.Kind != "postgresql_role_account" || line.Key != "postgresql_role_account:40" || line.Subject != "shop-com-main.user" ||
		line.Name != "shop_com_main_user" || line.Severity != "critical" || line.Actor != "administrator" || line.Action.To != "/databases" {
		t.Fatalf("line = %+v", line)
	}
	if _, ordered := problemKindOrder[line.Kind]; !ordered || problemSource[line.Kind] != "database_roles" {
		t.Fatal("the kind is not ordered or has no source")
	}
	report := p.collectMonitoringProblems(ctx, time.Now())
	found := false
	for _, problem := range report.Problems {
		found = found || problem.Key == line.Key
	}
	if !found {
		t.Fatalf("Problems now does not show it: %+v", report.Problems)
	}
	before = settings()
	// Roles that cannot be read: "not checked", never fine.
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, errors.New("no answer")
	})
	if p.runPGPeerAudit(ctx) {
		t.Fatal("an unread read was reported complete")
	}
	if _, unknown := p.pgPeerProblems(); unknown == nil || unknown.Source != "database_roles" || unknown.Reason != "unreadable" {
		t.Fatalf("unread: %+v", unknown)
	}
	// No PostgreSQL on the server: silent.
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, nil
	})
	p.runPGPeerAudit(ctx)
	if problems, unknown := p.pgPeerProblems(); len(problems) != 0 || unknown != nil {
		t.Fatalf("without PostgreSQL: %+v %+v", problems, unknown)
	}
	if after := settings(); after != before {
		t.Fatalf("the check wrote settings: %d -> %d", before, after)
	}
}

// This slice reads roles and refuses names; it never changes or removes a
// role and never touches PostgreSQL's access file.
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
