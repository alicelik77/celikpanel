package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Migration 89 (23 December 2026): the six ready plans. One column with a
// default and new rows; no existing plan, account or right changes. A
// release before it refuses a ledger that carries it; going back is the
// pre-update snapshot restore (D-025).
const readyPlansMigrationVersion = 89

func TestOlderReleaseRefusesALedgerWithTheReadyPlansEntry(t *testing.T) {
	database, err := openMigratedTestCopy(t)
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	older := make([]embeddedMigration, 0, len(embedded))
	for _, migration := range embedded {
		if migration.version < readyPlansMigrationVersion {
			older = append(older, migration)
		}
	}
	requireMigrationsFrom(t, embedded, older, readyPlansMigrationVersion)
	err = database.verifyMigrationLedgerCoverage(t.Context(), older)
	database.Close()
	if err == nil || !strings.Contains(err.Error(), "no matching embedded migration") {
		t.Fatalf("an older release accepted the newer ledger: %v", err)
	}
}

// planRows lists every plan with its numbers, its rights and its ceilings.
func planRows(t *testing.T, db *sql.DB, where string) []string {
	t.Helper()
	rows, err := db.Query(`
		SELECT * FROM (
			SELECT 'plan ' || id || ' ' || name || ' owner=' || COALESCE(owner_id, 'none') || ' ' || max_domains || '/' || max_databases || '/' ||
			       max_email_accounts || '/' || disk_quota_mb || '/' || bandwidth_quota_mb || ' ' || overuse_policy || ' ' || notify_percent_disk || ' ' || notify_percent_traffic AS line,
			       'plan' AS kind, id, name FROM service_plans
			UNION ALL
			SELECT 'reseller ' || id || ' ' || name || ' ' || max_customers || '/' || max_domains || '/' || max_databases || '/' ||
			       max_email_accounts || '/' || disk_quota_mb || '/' || traffic_quota_mb || ' ' || overselling, 'reseller_plan', id, name FROM reseller_plans
		) p WHERE ` + where + ` ORDER BY kind, id`)
	if err != nil {
		t.Fatal(err)
	}
	type plan struct {
		line, kind string
		id         int
	}
	plans := []plan{}
	for rows.Next() {
		var p plan
		var name string
		if err := rows.Scan(&p.line, &p.kind, &p.id, &name); err != nil {
			t.Fatal(err)
		}
		plans = append(plans, p)
	}
	rows.Close()
	out := []string{}
	for _, p := range plans {
		var rights, ceilings string
		if err := db.QueryRow(`SELECT COALESCE((SELECT all_permissions || all_software || ready_rule || ' items=' || (SELECT COUNT(*) FROM rights_set_items i WHERE i.set_id = rs.id)
			FROM rights_sets rs WHERE rs.owner_kind = ? AND rs.owner_id = ?), 'no set'),
			(SELECT COALESCE(GROUP_CONCAT(key || '=' || value, ' '), '') FROM (SELECT key, value FROM setting_ceilings WHERE owner_kind = ? AND owner_id = ? ORDER BY key))`,
			p.kind, p.id, p.kind, p.id).Scan(&rights, &ceilings); err != nil {
			t.Fatal(err)
		}
		// The id is left out: it follows what the server already had.
		line := strings.Replace(p.line, fmt.Sprintf(" %d ", p.id), " ", 1)
		out = append(out, line+" | "+rights+" | "+ceilings)
	}
	return out
}

func wantReadyPlans() []string {
	mail := " | 001 items=0 | mail.outgoing.domain=200 mail.outgoing.mailbox=100 mail.outgoing.subscription=500"
	return []string{
		"plan Ready plan: Starter owner=none 1/2/10/5120/0 close 80 80" + mail,
		"plan Ready plan: Standard owner=none 5/10/50/20480/0 close 80 80" + mail,
		"plan Ready plan: Pro owner=none 20/40/200/51200/0 close 80 80" + mail,
		"reseller Ready plan: Reseller Starter 10/20/40/100/51200/0 allowed" + mail,
		"reseller Ready plan: Reseller Standard 25/50/100/250/102400/0 allowed" + mail,
		"reseller Ready plan: Reseller Pro 50/100/200/500/204800/0 allowed" + mail,
	}
}

// An existing server: the owner's plans (one even with a ready plan's name),
// the reseller's own plan and every account stay exactly as they were.
func TestReadyPlansArriveBesideTheOwnersPlansAndChangeNothingElse(t *testing.T) {
	embedded, err := loadEmbeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=foreign_keys(1)", filepath.Join(t.TempDir(), "panel88.sqlite")))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	var step *embeddedMigration
	for i := range embedded {
		if embedded[i].version == readyPlansMigrationVersion {
			step = &embedded[i]
		} else if embedded[i].version < readyPlansMigrationVersion {
			if _, err := raw.Exec(string(embedded[i].content)); err != nil {
				t.Fatalf("apply %s: %v", embedded[i].filename, err)
			}
		}
	}
	if step == nil || step.filename != "089_ready_plans.sql" {
		t.Fatal("migration 89 is not embedded under its name")
	}
	if _, err := raw.Exec(`
		INSERT INTO users (id, username, email, password_hash, role) VALUES (20, 'res', 'res@example.test', 'x', 'reseller');
		INSERT INTO users (id, username, email, password_hash, role, parent_id) VALUES (21, 'cust', 'cust@example.test', 'x', 'customer', 20);
		INSERT INTO service_plans (id, owner_id, name, max_domains) VALUES (40, NULL, 'Starter', 3), (41, 20, 'Pro', 4), (42, NULL, 'Ready plan: Starter', 7);
		INSERT INTO reseller_plans (id, name, max_domains) VALUES (9, 'Gold', 30);
		INSERT INTO rights_sets (owner_kind, owner_id, all_permissions, all_software) VALUES ('plan', 40, 1, 1), ('plan', 41, 0, 1), ('plan', 42, 1, 0), ('reseller_plan', 9, 1, 1);
		INSERT INTO reseller_plan_bindings (reseller_id, reseller_plan_id) VALUES (20, 9);
		INSERT INTO subscriptions (id, owner_id, name, plan_id) VALUES (330, 21, 'Pro', 41);`); err != nil {
		t.Fatal(err)
	}
	accounts := func() string {
		var text string
		if err := raw.QueryRow(`SELECT (SELECT GROUP_CONCAT(id || ':' || COALESCE(plan_id, 0) || ':' || name || ':' || COALESCE(max_domains, 0), ',') FROM subscriptions) || ' / ' ||
			(SELECT GROUP_CONCAT(reseller_id || ':' || reseller_plan_id, ',') FROM reseller_plan_bindings) || ' / ' || (SELECT COUNT(*) FROM users) || ' / ' ||
			(SELECT GROUP_CONCAT(id || ':' || name || ':' || max_domains, ',') FROM service_plans WHERE id <= 42) || ' / ' ||
			(SELECT GROUP_CONCAT(owner_kind || owner_id || ':' || all_permissions || all_software, ',') FROM rights_sets WHERE owner_id <= 42)`).Scan(&text); err != nil {
			t.Fatal(err)
		}
		return text
	}
	raw.Exec(`DELETE FROM sqlite_sequence WHERE name = 'reseller_plans'`) // ids need not follow the owner's
	raw.Exec(`INSERT INTO sqlite_sequence (name, seq) VALUES ('reseller_plans', 60)`)
	before := accounts()
	if _, err := raw.Exec(string(step.content)); err != nil {
		t.Fatalf("apply migration 89: %v", err)
	}
	if after := accounts(); after != before {
		t.Fatalf("existing rows changed:\n%s\n%s", before, after)
	}
	if got := planRows(t, raw, `NOT (kind = 'plan' AND id <= 42) AND NOT (kind = 'reseller_plan' AND id = 9)`); !slices.Equal(got, wantReadyPlans()) {
		t.Fatalf("ready plans:\n%s", strings.Join(got, "\n"))
	}
	var rule int
	if err := raw.QueryRow(`SELECT COUNT(*) FROM rights_sets WHERE ready_rule = 1 AND owner_id IN (9, 40, 41, 42)`).Scan(&rule); err != nil || rule != 0 {
		t.Fatalf("an existing plan got the rule: %d %v", rule, err)
	}
	if _, err := raw.Exec(`UPDATE rights_sets SET ready_rule = 2`); err == nil {
		t.Fatal("ready_rule took a value outside 0 and 1")
	}
}

// A new server has the six; a deleted one, a renamed one and an edited one
// stay as they are at every later start (the ledger writes them once).
func TestReadyPlansAreWrittenOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.sqlite")
	database, err := NewSQLiteDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := planRows(t, database.GetDB(), `1 = 1`); !slices.Equal(got, wantReadyPlans()) {
		t.Fatalf("a new server's plans:\n%s", strings.Join(got, "\n"))
	}
	for _, query := range []string{
		`DELETE FROM service_plans WHERE name = 'Ready plan: Starter'`,
		`DELETE FROM reseller_plans`,
		`UPDATE service_plans SET name = 'Mine', max_domains = 6 WHERE name = 'Ready plan: Standard'`,
	} {
		if _, err := database.GetDB().Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	want := planRows(t, database.GetDB(), `1 = 1`)
	database.Close()
	for start := 0; start < 2; start++ {
		again, err := NewSQLiteDB(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := planRows(t, again.GetDB(), `1 = 1`); !slices.Equal(got, want) || len(got) != 2 {
			t.Fatalf("after a start:\n%s", strings.Join(got, "\n"))
		}
		again.Close()
	}
	// Its rights and limits went with a deleted plan.
	again, err := NewSQLiteDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	var sets, ceilings int
	if err := again.GetDB().QueryRow(`SELECT (SELECT COUNT(*) FROM rights_sets), (SELECT COUNT(*) FROM setting_ceilings)`).Scan(&sets, &ceilings); err != nil || sets != 2 || ceilings != 6 {
		t.Fatalf("left behind: %d sets, %d ceilings, %v", sets, ceilings, err)
	}
}
