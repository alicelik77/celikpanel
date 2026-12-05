package main

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// "Outside connections could not be read right now" (5 Dec 2026): the view's
// refusals leave a line in the Panel's log that says which database and which
// step, so the administrator can find the cause; the "not found" answer, which
// left nothing, writes one line with numbers only (no names, no addresses).
// Görünümün yanıtları günlükte hangi veritabanı ve hangi adım olduğunu söyler.

func captureDatabaseRemoteLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	flags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		log.SetFlags(flags)
	})
	return &buf
}

func TestDatabaseRemoteViewNotFoundLeavesOneNumberedLogLine(t *testing.T) {
	p := newDatabaseRemotePanel(t)
	logged := captureDatabaseRemoteLog(t)
	// Customer A asks for customer B's database: the same 404 as before.
	got := dbrCall(p, dbrCaller(dbrCustomerA, roleCustomer), http.MethodGet, "/api/v1/database-remote/databases/7531", "")
	if got.Code != http.StatusNotFound || dbrCode(t, got) != errCodeDatabaseRemoteNotFound {
		t.Fatalf("another account's database: %d %s", got.Code, got.Body.String())
	}
	if strings.Contains(got.Body.String(), "7502") || strings.Contains(got.Body.String(), "b_shop") {
		t.Fatalf("the answer says more than before: %s", got.Body.String())
	}
	lines := strings.Split(strings.TrimSpace(logged.String()), "\n")
	if len(lines) != 1 || lines[0] != "[404][database-remote] database 7531: not found for account 7502" {
		t.Fatalf("the not-found answer must leave exactly one numbered line, got %q", logged.String())
	}
	if strings.Contains(logged.String(), "b_shop") || strings.Contains(logged.String(), "dbr-") {
		t.Fatalf("the line names a database or an account: %q", logged.String())
	}
}

func TestDatabaseRemoteViewServerErrorNamesTheDatabaseAndTheStep(t *testing.T) {
	p := newDatabaseRemotePanel(t)
	dbrOffer(t, p, true)
	if _, err := p.db.GetDB().Exec(`DROP TABLE database_remote_rules`); err != nil {
		t.Fatal(err)
	}
	logged := captureDatabaseRemoteLog(t)
	got := dbrCall(p, dbrCaller(dbrCustomerA, roleCustomer), http.MethodGet, "/api/v1/database-remote/databases/7530", "")
	if got.Code != http.StatusInternalServerError || dbrCode(t, got) != errCodeInternal {
		t.Fatalf("a failed read: %d %s", got.Code, got.Body.String())
	}
	if strings.Contains(got.Body.String(), "database_remote_rules") {
		t.Fatalf("the customer was shown the server's error: %s", got.Body.String())
	}
	line := regexp.MustCompile(`(?m)^\[500\] database remote view: database 7530: (read [a-z' ]+): .*no such table`).FindStringSubmatch(logged.String())
	if line == nil {
		t.Fatalf("the log line names neither the view, the database nor the step: %q", logged.String())
	}
	if strings.Contains(logged.String(), "a_shop") {
		t.Fatalf("the line names the database: %q", logged.String())
	}
}
