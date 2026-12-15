package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 14 Dec 2026 (the small last round of the applications lane): the
// requirements on an application's card and the removal's answer carry fixed
// codes the web says in the reader's language. The server's English
// sentences, which can carry an error's own text or name the database
// program, go to the administrator only. Each reader goes through the domain
// dispatcher (ownership and rights checks included), as the browser does.
//
// Gereksinimler ve kaldırma yanıtı sabit kodlar taşır; sunucunun İngilizce
// cümleleri yalnız yöneticiye gider.

const (
	appWordsResellerID = 7811
	appWordsCustomerID = 7812
)

type appWordsReader struct {
	name   string
	caller *Caller
	admin  bool
}

func appWordsReaders() []appWordsReader {
	return []appWordsReader{
		{"administrator", &Caller{ID: wordpressAdminID, Role: roleAdmin}, true},
		{"reseller", &Caller{ID: appWordsResellerID, Role: roleReseller}, false},
		{"customer", &Caller{ID: appWordsCustomerID, Role: roleCustomer}, false},
	}
}

// The WordPress fixture's subscription belongs to a customer of a reseller,
// and this server offers MariaDB (so a refusal names the layer that left it
// out).
func newAppWordsFixture(t *testing.T) (wordpressInstallFixture, *catalogAgent) {
	t.Helper()
	f, agent := newCatalogFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role)
		VALUES (7811, 'apps-reseller', 'x', 'apps-reseller@example.test', 'reseller');
		INSERT INTO users (id, username, password_hash, email, role, parent_id)
		VALUES (7812, 'apps-customer', 'x', 'apps-customer@example.test', 'customer', 7811);
		UPDATE subscriptions SET owner_id = 7812 WHERE id = 7802;
	`); err != nil {
		t.Fatal(err)
	}
	f.panel.rightsInstalledOfferings = func(context.Context) ([]string, error) {
		return []string{"component:php-fpm:8.3", "component:mariadb"}, nil
	}
	return f, agent
}

func appWordsRequest(t *testing.T, f wordpressInstallFixture, caller *Caller, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	f.panel.handleDomainSubroute(recorder, requestAs(method, path, caller, body))
	return recorder
}

// The requirements of one card as the reader receives them (absent fields
// stay absent).
func appWordsCard(t *testing.T, f wordpressInstallFixture, caller *Caller, appID string) map[string]any {
	t.Helper()
	recorder := appWordsRequest(t, f, caller, http.MethodGet, "/api/v1/domains/7803/apps", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("%s: catalog %d %s", caller.Role, recorder.Code, recorder.Body.String())
	}
	var answer struct {
		Apps []struct {
			ID           string         `json:"id"`
			Requirements map[string]any `json:"requirements"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	for _, app := range answer.Apps {
		if app.ID == appID {
			if app.Requirements == nil {
				t.Fatalf("%s: %s has no requirements: %s", caller.Role, appID, recorder.Body.String())
			}
			return app.Requirements
		}
	}
	t.Fatalf("%s: no %s card: %s", caller.Role, appID, recorder.Body.String())
	return nil
}

func saveAppWordsRights(t *testing.T, f wordpressInstallFixture, ownerKind string, ownerID int, set rightsSet) {
	t.Helper()
	if err := saveRightsSet(context.Background(), f.panel.db.GetDB(), ownerKind, ownerID, set); err != nil {
		t.Fatal(err)
	}
}

// No reader but the administrator receives the server's sentences or numbers.
func requireAppWordsOnlyForAdministrator(t *testing.T, reader appWordsReader, req map[string]any, fields ...string) {
	t.Helper()
	for _, field := range fields {
		_, present := req[field]
		if present != reader.admin {
			t.Fatalf("%s: %s present=%v in %v", reader.name, field, present, req)
		}
	}
}

func TestAppDatabaseNotOfferedIsACodeWithWhoIncludesIt(t *testing.T) {
	for _, tc := range []struct {
		name      string
		layer     string
		ownerKind string
		ownerID   int
		// The fixed word each reader receives ("" for the administrator,
		// whom databases are never refused on a card).
		customer, reseller string
	}{
		{"the subscription leaves them out", rightsLayerSubscription, rightsOwnerSubscription, wordpressSubscription, "reseller", "you"},
		{"the reseller's own set leaves them out", rightsLayerReseller, rightsOwnerReseller, appWordsResellerID, "administrator", "administrator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, _ := newAppWordsFixture(t)
			saveAppWordsRights(t, f, tc.ownerKind, tc.ownerID, newRightsSet(true, false, "app:drupal"))
			for _, reader := range appWordsReaders() {
				req := appWordsCard(t, f, reader.caller, "drupal")
				want := map[string]string{"customer": tc.customer, "reseller": tc.reseller}[reader.name]
				if reader.admin {
					if req["database_ok"] != true || req["database_reason_code"] != nil {
						t.Fatalf("administrator: %v", req)
					}
					continue
				}
				if req["database_ok"] != false || req["database_reason_code"] != "not_offered" || req["database_grantor"] != want {
					t.Fatalf("%s: %v, want not_offered by %s", reader.name, req, want)
				}
				if name, _ := req["database_grantor_name"].(string); (want == "reseller") != (name == "apps-reseller") {
					t.Fatalf("%s: grantor name %q", reader.name, name)
				}
				requireAppWordsOnlyForAdministrator(t, reader, req, "database_reason")
			}
		})
	}
}

func TestAppDatabaseLimitIsACodeAndTheSentenceTheAdministratorsOnly(t *testing.T) {
	f, _ := newAppWordsFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`UPDATE subscriptions SET max_databases = 1 WHERE id = 7802;
		INSERT INTO databases_v2 (server_id, subscription_id, name) VALUES (7805, 7802, 'apps_limit_db');`); err != nil {
		t.Fatal(err)
	}
	for _, reader := range appWordsReaders() {
		req := appWordsCard(t, f, reader.caller, "drupal")
		if req["database_ok"] != false || req["database_reason_code"] != "limit" || req["database_grantor"] != nil {
			t.Fatalf("%s: %v", reader.name, req)
		}
		requireAppWordsOnlyForAdministrator(t, reader, req, "database_reason")
		if reader.admin && !strings.Contains(req["database_reason"].(string), "subscription limit reached") {
			t.Fatalf("administrator: %v", req)
		}
	}
}

func TestAppDiskReasonsAreCodesAndTheNumbersTheAdministratorsOnly(t *testing.T) {
	// The subscription's disk limit.
	f, _ := newAppWordsFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`UPDATE subscriptions SET disk_quota_mb = 1 WHERE id = 7802`); err != nil {
		t.Fatal(err)
	}
	for _, reader := range appWordsReaders() {
		req := appWordsCard(t, f, reader.caller, "drupal")
		if req["disk_ok"] != false || req["disk_reason_code"] != "subscription" || req["free_mb"] != nil || req["needed_mb"] != nil {
			t.Fatalf("subscription, %s: %v", reader.name, req)
		}
		requireAppWordsOnlyForAdministrator(t, reader, req, "disk_reason")
	}
	// Not enough room on the server where sites live.
	f, agent := newAppWordsFixture(t)
	agent.prereq.FreeDiskMB = 10
	for _, reader := range appWordsReaders() {
		req := appWordsCard(t, f, reader.caller, "drupal")
		if req["disk_ok"] != false || req["disk_reason_code"] != "server" {
			t.Fatalf("server, %s: %v", reader.name, req)
		}
		requireAppWordsOnlyForAdministrator(t, reader, req, "disk_reason", "free_mb", "needed_mb")
		if reader.admin && (req["free_mb"] != float64(10) || req["needed_mb"].(float64) <= 10) {
			t.Fatalf("administrator numbers: %v", req)
		}
		if raw, _ := json.Marshal(req); strings.Contains(string(raw), "MB") != reader.admin {
			t.Fatalf("%s: %s", reader.name, raw)
		}
	}
}

// A database whose removal failed: everyone receives the flag, only the
// administrator the server's note with the error's own text; the stored
// status note keeps it.
func TestAppRemovalSaysAFailedDatabaseByAFlag(t *testing.T) {
	for _, reader := range appWordsReaders() {
		t.Run(reader.name, func(t *testing.T) {
			f, agent := newAppWordsFixture(t)
			if recorder := installCatalogApp(t, f, "mediawiki"); recorder.Code != http.StatusOK {
				t.Fatalf("install: %d %s", recorder.Code, recorder.Body.String())
			}
			op, _ := latestCatalogOperation(t, f)
			agent.deleteResponse = transport.DeleteDatabaseResponse{Error: "injected: /run/mysqld/mysqld.sock refused"}
			recorder := appWordsRequest(t, f, reader.caller, http.MethodDelete, "/api/v1/domains/7803/apps/"+op,
				`{"confirm":"wordpress.example","remove_database":true}`)
			if recorder.Code != http.StatusOK {
				t.Fatalf("remove: %d %s", recorder.Code, recorder.Body.String())
			}
			var answer map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
				t.Fatal(err)
			}
			note, _ := answer["database_note"].(string)
			if answer["success"] != true || answer["database_remove_failed"] != true || answer["database_removed"] != false {
				t.Fatalf("%v", answer)
			}
			if reader.admin != strings.Contains(note, "injected") || strings.Contains(recorder.Body.String(), "injected") != reader.admin {
				t.Fatalf("the note reached %s: %s", reader.name, recorder.Body.String())
			}
			var stored string
			if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(last_error, '') FROM app_catalog_operations WHERE operation_id = ?`, op).Scan(&stored); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stored, "injected") {
				t.Fatalf("the stored note changed: %q", stored)
			}
		})
	}
	// A removal whose database went: the flag is false for everyone.
	f, _ := newAppWordsFixture(t)
	if recorder := installCatalogApp(t, f, "mediawiki"); recorder.Code != http.StatusOK {
		t.Fatalf("install: %d %s", recorder.Code, recorder.Body.String())
	}
	op, _ := latestCatalogOperation(t, f)
	recorder := appWordsRequest(t, f, &Caller{ID: appWordsCustomerID, Role: roleCustomer}, http.MethodDelete, "/api/v1/domains/7803/apps/"+op,
		`{"confirm":"wordpress.example","remove_database":true}`)
	if !strings.Contains(recorder.Body.String(), `"database_remove_failed":false`) || !strings.Contains(recorder.Body.String(), `"database_removed":true`) {
		t.Fatalf("remove: %d %s", recorder.Code, recorder.Body.String())
	}
}
