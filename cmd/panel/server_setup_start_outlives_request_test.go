package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 18 December 2026, first-setup check on a 2 GB Ubuntu 26.04 machine: the
// fresh plan of the start took 18.7 s, the page stopped waiting at 20 s, the
// request's context was cancelled, the panel logged "context canceled" and no
// operation was written. A start that reached the panel now ends with its
// operation even when the browser stops waiting, and it stays one start.

func readSetupOperationForTest(t *testing.T, f serviceOperationTestFixture, requestID string) string {
	t.Helper()
	w := httptest.NewRecorder()
	f.panel.handleServerSetupOperation(w, serviceOperationAdminRequest(t, http.MethodGet, "/api/v1/setup/operation?request_id="+requestID, "", f.userID))
	if w.Code != http.StatusOK {
		t.Fatalf("operation read: %d %s", w.Code, w.Body.String())
	}
	return strings.TrimSpace(w.Body.String())
}

func countSetupExecutionsForTest(t *testing.T, f serviceOperationTestFixture) int {
	t.Helper()
	var count int
	if err := f.database.GetDB().QueryRow(`SELECT COUNT(*) FROM server_setup_executions`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func setupStartRequestForTest(t *testing.T, f serviceOperationTestFixture, planID, requestID string) *http.Request {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"plan_id": planID, "request_id": requestID, "confirmed": true, "package_updates_digest": storedPlanDigestForTest(t, f, planID)})
	return serviceOperationAdminRequest(t, http.MethodPost, "/api/v1/setup/start", string(body), f.userID)
}

func TestServerSetupStartWhoseRequestIsCancelledDuringThePlanStillWritesItsOperation(t *testing.T) {
	f, state := setupOperationFixture(t)
	serverSetupRunners.Store(f.panel, true)
	t.Cleanup(func() { serverSetupRunners.Delete(f.panel) })
	f.panel.serverSetupInstallPreview = func(context.Context, transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		return transport.ServiceInstallPreviewResponse{State: "known"}, nil
	}
	plan := saveSetupPlanForTest(t, f, state)
	requestID := strings.Repeat("d", 32)
	if got := readSetupOperationForTest(t, f, requestID); got != "null" {
		t.Fatalf("before the start the read answered %s", got)
	}
	request := setupStartRequestForTest(t, f, plan.ID, requestID)
	ctx, cancelRequest := context.WithCancel(request.Context())
	defer cancelRequest()
	var during string
	f.panel.serverSetupInstallPreview = func(previewCtx context.Context, _ transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		// The fresh plan is being made: the browser stops waiting now.
		cancelRequest()
		during = readSetupOperationForTest(t, f, requestID)
		if previewCtx.Err() != nil {
			return transport.ServiceInstallPreviewResponse{}, previewCtx.Err()
		}
		return transport.ServiceInstallPreviewResponse{State: "known"}, nil
	}
	w := httptest.NewRecorder()
	f.panel.handleServerSetupStart(w, request.WithContext(ctx))
	if during != `{"start_received":true}` {
		t.Fatalf("while the plan was made the read answered %q (start: %d %s)", during, w.Code, w.Body.String())
	}
	if w.Code != http.StatusAccepted {
		t.Fatalf("the start died with its request: %d %s", w.Code, w.Body.String())
	}
	if count := countSetupExecutionsForTest(t, f); count != 1 {
		t.Fatalf("operations written: %d", count)
	}
	var execution serverSetupExecution
	if err := json.Unmarshal([]byte(readSetupOperationForTest(t, f, requestID)), &execution); err != nil || execution.RequestID != requestID || execution.PlanID != plan.ID {
		t.Fatalf("the page's read does not find the operation: %+v %v", execution, err)
	}
	if f.panel.serverSetupStartReceived(requestID) {
		t.Fatal("the start's mark outlived its answer")
	}
}

func TestServerSetupStartsRacingCreateOneOperation(t *testing.T) {
	f, state := setupOperationFixture(t)
	serverSetupRunners.Store(f.panel, true)
	t.Cleanup(func() { serverSetupRunners.Delete(f.panel) })
	f.panel.serverSetupInstallPreview = func(context.Context, transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		return transport.ServiceInstallPreviewResponse{State: "known"}, nil
	}
	plan := saveSetupPlanForTest(t, f, state)
	requestID := strings.Repeat("d", 32)
	other := strings.Repeat("e", 32)
	waiting := func(id string) int {
		serverSetupStartsReceived.mu.Lock()
		defer serverSetupStartsReceived.mu.Unlock()
		return serverSetupStartsReceived.ids[serverSetupStartKey{f.panel, id}]
	}
	var once sync.Once
	inPlan := make(chan struct{})
	f.panel.serverSetupInstallPreview = func(context.Context, transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		// The first start holds its plan until the press again of the same
		// start and a start of another identity both arrived.
		once.Do(func() {
			close(inPlan)
			deadline := time.Now().Add(10 * time.Second)
			for (waiting(requestID) < 2 || waiting(other) < 1) && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
		})
		return transport.ServiceInstallPreviewResponse{State: "known"}, nil
	}
	codes := make([]int, 3)
	bodies := make([]string, 3)
	var wg sync.WaitGroup
	for i, id := range []string{requestID, requestID, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i > 0 {
				<-inPlan
			}
			w := httptest.NewRecorder()
			f.panel.handleServerSetupStart(w, setupStartRequestForTest(t, f, plan.ID, id))
			codes[i], bodies[i] = w.Code, w.Body.String()
		}()
	}
	wg.Wait()
	if codes[0] != http.StatusAccepted || codes[1] != http.StatusAccepted {
		t.Fatalf("the same start pressed twice: %d %s / %d %s", codes[0], bodies[0], codes[1], bodies[1])
	}
	var first, second serverSetupExecution
	if json.Unmarshal([]byte(bodies[0]), &first) != nil || json.Unmarshal([]byte(bodies[1]), &second) != nil || first.ID != second.ID || first.RequestID != requestID {
		t.Fatalf("two answers of one start differ: %s / %s", bodies[0], bodies[1])
	}
	if codes[2] != http.StatusConflict {
		t.Fatalf("a start of another identity was not refused: %d %s", codes[2], bodies[2])
	}
	if count := countSetupExecutionsForTest(t, f); count != 1 {
		t.Fatalf("operations written: %d", count)
	}
}
