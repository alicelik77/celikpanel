package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/services"
)

// Lab, 1 Dec 2026: MariaDB answered and refused the address the panel
// connected from (ERROR 1130 inside the client's TLS ERROR 2002), and the
// panel answered 409 DATABASE_ENGINE_UNREACHABLE, "Nothing answered ... Start
// the engine". The client's own words from that server:
const labHostRefusedOutput = "ERROR 2002 (HY000): Received error packet before completion of TLS handshake. The authenticity of the following error cannot be verified: 1130 - Host '::1' is not allowed to connect to this MariaDB server\n"

func labHostRefusal() error {
	return services.WrapDatabaseEngineFailure(errors.New("MariaDB command failed: exit status 1"), []byte(labHostRefusedOutput))
}

// The answer names the refused address, with the engine's name; the
// administrator is told it is theirs to fix and is sent to no page, because
// no page of CelikPanel allows an address on the engine; anybody else is told
// to ask the administrator (the words are the web's err.DATABASE_ENGINE_HOST_REFUSED).
func TestDatabaseEngineHostRefusalIsNotNoAnswer(t *testing.T) {
	server := &core.DatabaseServer{TypeName: "mariadb"}
	for _, c := range []struct {
		name   string
		r      *http.Request
		reason any
	}{
		{"administrator", requestAs(http.MethodPost, "/", &Caller{ID: authzMatrixAdminID, Role: roleAdmin}, ""), "administrator"},
		{"anybody else", httptest.NewRequest(http.MethodPost, "/", nil), nil},
	} {
		rec := httptest.NewRecorder()
		writeDatabaseEngineErrorFor(rec, c.r, server, labHostRefusal())
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: %v: %s", c.name, err, rec.Body.String())
		}
		vars, _ := body["vars"].(map[string]any)
		if rec.Code != http.StatusConflict || body["code"] != "DATABASE_ENGINE_HOST_REFUSED" || vars["engine"] != "MariaDB" {
			t.Fatalf("%s: %d %s", c.name, rec.Code, rec.Body.String())
		}
		if body["reason"] != c.reason || body["action"] != nil {
			t.Fatalf("%s: reason/action %v %v", c.name, body["reason"], body["action"])
		}
	}
}

// The other readers of the same refusal: no statement ran (the engine refused
// before any), a connection limit was refused by the server, and the grant
// forms block keeps the reason the lab's form always had there.
func TestDatabaseEngineHostRefusalReadersElsewhere(t *testing.T) {
	err := labHostRefusal()
	if !databaseEngineFailedBeforeStatement(err) {
		t.Error("a refused address is not counted as failing before any statement")
	}
	if state, reason := dbLimitClassOf(err); state != dbLimitConnection || reason != dbReasonConnection {
		t.Errorf("connection limit class = %s/%s, want %s/%s", state, reason, dbLimitConnection, dbReasonConnection)
	}
	if state, reason := grantFormsEngineReason(err); state != grantFormsBlocked || reason != grantFormsReasonUnreachable {
		t.Errorf("grant forms = %s/%s, want %s/%s", state, reason, grantFormsBlocked, grantFormsReasonUnreachable)
	}
}
