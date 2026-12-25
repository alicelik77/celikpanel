package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// 25 December 2026: a page that needs one component reads the stored records
// alone. They are the rows of the whole answer, whatever the DNS program says,
// and reading them never starts the check of the DNS program.
func TestManagedServiceRecordsAreTheListsRowsWithoutTheDNSCheck(t *testing.T) {
	fixture, agent := newMailProfileTestFixture(t)
	read := func(target string) (managedServiceRecords, map[string]json.RawMessage) {
		t.Helper()
		recorder := httptest.NewRecorder()
		fixture.panel.handleManagedServices(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		var records managedServiceRecords
		var fields map[string]json.RawMessage
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &records) != nil || json.Unmarshal(recorder.Body.Bytes(), &fields) != nil {
			t.Fatalf("GET %s = %d %s", target, recorder.Code, recorder.Body.String())
		}
		return records, fields
	}
	compare := func(when string) {
		t.Helper()
		before := agent.dnsChecks.Load()
		records, fields := read("/api/v1/managed-services?view=records")
		if checks := agent.dnsChecks.Load() - before; checks != 0 {
			t.Fatalf("%s: the records started %d checks of the DNS program", when, checks)
		}
		if len(fields) != 3 {
			t.Fatalf("%s: the records say more than the scan: %v", when, reflect.ValueOf(fields).MapKeys())
		}
		whole, _ := read("/api/v1/managed-services")
		if len(records.Services) == 0 || !reflect.DeepEqual(records.Services, whole.Services) || !reflect.DeepEqual(records.ScannedAt, whole.ScannedAt) {
			t.Fatalf("%s: the records differ from the list's rows", when)
		}
	}
	compare("before the first scan")
	if _, err := fixture.panel.scanManagedServices(context.Background()); err != nil {
		t.Fatal(err)
	}
	before := agent.dnsChecks.Load()
	read("/api/v1/managed-services")
	if agent.dnsChecks.Load() == before {
		t.Fatal("this fixture does not see the check the whole list makes")
	}
	compare("with DNS ready")
	clearMailProfileDNSIdentity(t, fixture)
	compare("with DNS not ready")

	// A record that cannot be verified is refused in both views.
	if _, err := fixture.panel.db.GetDB().Exec(`UPDATE service_scan_cache SET data='{' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	fixture.panel.handleManagedServices(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/managed-services?view=records", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("unverifiable record = %d %s", recorder.Code, recorder.Body.String())
	}
}
