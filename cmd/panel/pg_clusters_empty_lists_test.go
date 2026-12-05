package main

import (
	"bytes"
	"context"
	"encoding/gob"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.159: a running cluster with no database besides the system's. The
// Agent builds an empty list for it, but its answer reaches the Panel in
// net/rpc's gob encoding, which carries no empty list; the Panel wrote
// "databases":null and the page refused the whole answer ("the clusters could
// not be read"). The Panel now writes every such list as [].
// Sistem veritabanından başka veritabanı olmayan küme: liste [] yazılır.

// pgOverGob sends a value through gob as net/rpc does between the Agent and
// the Panel.
func pgOverGob[T any](t *testing.T, value T) T {
	t.Helper()
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(value); err != nil {
		t.Fatal(err)
	}
	var out T
	if err := gob.NewDecoder(&buffer).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPGClustersEmptyListsAreWrittenAsListsNotNull(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	sent := transport.PostgreSQLClustersResponse{Supported: true, Clusters: []transport.PostgreSQLCluster{
		{Version: "16", Name: "main", Port: 5432, Status: "online", Online: true, Owner: "postgres", Databases: []string{"shop"}, DatabasesKnown: true},
		{Version: "16", Name: "lab2", Port: 5433, Status: "online", Online: true, Owner: "postgres", Databases: []string{}, DatabasesKnown: true},
	}, Offers: []transport.PostgreSQLMajorOffer{}, UsedPorts: []int{}}
	received := pgOverGob(t, sent)
	if received.Clusters[1].Databases != nil || received.Offers != nil || received.UsedPorts != nil {
		t.Fatalf("gob is expected to drop empty lists; the test's premise no longer holds: %+v", received)
	}
	pgStubAgent(t, &received)
	recorder := pgCall(t, panel, http.MethodGet, pgClustersAPIPath, "", userID)
	body := recorder.Body.String()
	if recorder.Code != http.StatusOK || !strings.Contains(body, `"state":"read"`) {
		t.Fatalf("view: %d %s", recorder.Code, body)
	}
	if strings.Contains(body, "null") {
		t.Fatalf("a list was written as null: %s", body)
	}
	for _, want := range []string{`"name":"lab2","port":5433`, `"databases":[],"databases_known":true`, `"offers":[]`, `"used_ports":[]`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	// The caller's answer is not changed by the view.
	if received.Clusters[1].Databases != nil {
		t.Fatal("the view changed the Agent's answer it was given")
	}

	// The port preview of a cluster with no session: the same rule.
	restore := readPGPortPreviewFromAgent
	t.Cleanup(func() { readPGPortPreviewFromAgent = restore })
	readPGPortPreviewFromAgent = func(*Panel, context.Context, transport.PostgreSQLPortPreviewRequest) (transport.PostgreSQLPortPreviewResponse, error) {
		return pgOverGob(t, transport.PostgreSQLPortPreviewResponse{From: 5433, To: 5440, Sessions: []transport.PostgreSQLSession{}, SessionsOK: true}), nil
	}
	recorder = pgCall(t, panel, http.MethodGet, pgClustersAPIPath+"/port-preview?version=16&name=lab2&port=5440", "", userID)
	if body := recorder.Body.String(); recorder.Code != http.StatusOK || !strings.Contains(body, `"sessions":[]`) {
		t.Fatalf("port preview: %d %s", recorder.Code, body)
	}
}
