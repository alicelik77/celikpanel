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

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The small last round of the database tool lane (14 December 2026), item 1:
// a caller who leaves once the Agent was asked ends neither the check, its
// turn nor its count. The requests go through the real chain (sign-in, the
// request identity guard, the domain dispatcher) WITHOUT the identity header,
// so the handler runs on the connection's own context, as a hand-made request
// does. The Agent is a stand-in that, like the real call, gives up when the
// context it was given ends. Test values only.

// heldPasswordAgent answers each call when the test says so, or gives up when
// the context the panel gave it ends.
type heldPasswordAgent struct {
	mu      sync.Mutex
	calls   int
	called  chan int
	answers []chan string
}

func newHeldPasswordAgent() *heldPasswordAgent {
	a := &heldPasswordAgent{called: make(chan int, 16)}
	for i := 0; i < 16; i++ {
		a.answers = append(a.answers, make(chan string, 1))
	}
	return a
}

func (a *heldPasswordAgent) check(ctx context.Context, _ transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
	a.mu.Lock()
	n := a.calls
	a.calls++
	a.mu.Unlock()
	a.called <- n
	select {
	case outcome := <-a.answers[n]:
		return transport.CheckDatabaseUserPasswordResponse{Outcome: outcome}, nil
	case <-ctx.Done():
		return transport.CheckDatabaseUserPasswordResponse{}, ctx.Err()
	}
}

func (a *heldPasswordAgent) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

// waitCalled waits for the Agent's call number n.
func (a *heldPasswordAgent) waitCalled(t *testing.T, n int) {
	t.Helper()
	select {
	case got := <-a.called:
		if got != n {
			t.Fatalf("the Agent's call %d came, %d was awaited", got, n)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the Agent was not asked (call %d)", n)
	}
}

// currentPasswordChain is the panel's request chain for the domain routes:
// sign-in, then the request identity guard, then the dispatcher.
func currentPasswordChain(f currentPasswordFixture) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/domains/", f.panel.handleDomainSubroute)
	return provingAuth(f.panel, newRequestIdentityGuard(f.panel.db.GetDB()).wrap(mux))
}

// sendOn sends one current password on ctx through handler, without the
// identity header; done is closed when the panel's handler has returned.
func sendOn(ctx context.Context, f currentPasswordFixture, handler http.Handler, password string) (*httptest.ResponseRecorder, <-chan struct{}) {
	body, _ := json.Marshal(map[string]string{"password": password})
	req := httptest.NewRequest(http.MethodPost, currentPasswordPath, strings.NewReader(string(body))).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: f.tokens[authzMatrixCustomerID]})
	got := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(got, req)
	}()
	return got, done
}

func waitDone(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the panel's handler did not return")
	}
}

// (a) Refused passwords of callers who left right after the Agent was asked
// are counted: the sixth attempt is refused by the database user's limit
// without asking the database, and every attempt left its audit row.
func TestCurrentPasswordALeavingCallerIsStillCounted(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	agent := newHeldPasswordAgent()
	f.panel.dbManager.currentPassword.check = agent.check
	chain := currentPasswordChain(f)
	for i := 0; i < dbmCurrentPasswordUserLimit; i++ {
		ctx, leave := context.WithCancel(context.Background())
		_, done := sendOn(ctx, f, chain, currentPasswordWrong)
		agent.waitCalled(t, i)
		leave()
		time.Sleep(50 * time.Millisecond)
		agent.answers[i] <- transport.PasswordCheckRefused
		waitDone(t, done)
	}
	if rows := f.audit(t, "database_user_password_refused:cust_user"); len(rows) != dbmCurrentPasswordUserLimit {
		t.Fatalf("refused rows of callers who left: %q", f.audit(t, "database_user_password_"))
	}
	sixth, done := sendOn(context.Background(), f, chain, currentPasswordRight)
	waitDone(t, done)
	if sixth.Code != http.StatusTooManyRequests || refusalOf(t, sixth).Code != string(dbmCodePasswordTries) || agent.count() != dbmCurrentPasswordUserLimit {
		t.Fatalf("the sixth attempt: %d %s, the Agent asked %d times", sixth.Code, sixth.Body.String(), agent.count())
	}
	if rows := f.audit(t, "database_user_password_limited:cust_user"); len(rows) != 1 || !strings.Contains(rows[0], `"limit":"user"`) {
		t.Fatalf("limited rows %q", rows)
	}
	if f.stored(t, 9941) != "" {
		t.Fatal("a password was kept")
	}
}

// (b) While the first check is still at the Agent after its caller left, a
// second request for the same database user waits for the turn and does not
// reach the Agent; it goes on once the first answered.
func TestCurrentPasswordALeavingCallerKeepsTheTurn(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	agent := newHeldPasswordAgent()
	f.panel.dbManager.currentPassword.check = agent.check
	chain := currentPasswordChain(f)
	ctx, leave := context.WithCancel(context.Background())
	_, firstDone := sendOn(ctx, f, chain, currentPasswordWrong)
	agent.waitCalled(t, 0)
	leave()
	second, secondDone := sendOn(context.Background(), f, chain, currentPasswordWrong)
	select {
	case n := <-agent.called:
		t.Fatalf("call %d reached the Agent while the first check of the user still ran", n)
	case <-time.After(400 * time.Millisecond):
	}
	agent.answers[0] <- transport.PasswordCheckRefused
	waitDone(t, firstDone)
	agent.waitCalled(t, 1)
	agent.answers[1] <- transport.PasswordCheckRefused
	waitDone(t, secondDone)
	if second.Code != http.StatusConflict || refusalOf(t, second).Code != string(dbmCodePasswordNotAccepted) {
		t.Fatalf("the second request: %d %s", second.Code, second.Body.String())
	}
	if rows := f.audit(t, "database_user_password_refused:cust_user"); len(rows) != 2 {
		t.Fatalf("refused rows %q", f.audit(t, "database_user_password_"))
	}
}

// (c) An accepted password of a caller who left is kept, sealed, with its
// audit row, although nobody reads the answer.
func TestCurrentPasswordALeavingCallersAcceptedPasswordIsKept(t *testing.T) {
	f := newCurrentPasswordFixture(t)
	agent := newHeldPasswordAgent()
	f.panel.dbManager.currentPassword.check = agent.check
	chain := currentPasswordChain(f)
	ctx, leave := context.WithCancel(context.Background())
	_, done := sendOn(ctx, f, chain, currentPasswordRight)
	agent.waitCalled(t, 0)
	leave()
	time.Sleep(50 * time.Millisecond)
	agent.answers[0] <- transport.PasswordCheckAccepted
	waitDone(t, done)
	if f.stored(t, 9941) != currentPasswordRight {
		t.Fatal("the accepted password of a caller who left was not kept")
	}
	if rows := f.audit(t, "database_user_password_stored:cust_user"); len(rows) != 1 || !strings.Contains(rows[0], `"owner"`) {
		t.Fatalf("stored rows %q", f.audit(t, "database_user_password_"))
	}
}

// Item 7: a person's removal of the tool whose audit row still waits in the
// audit queue (the panel's database was busy) counts as a decision, so a
// setup's tool step does not turn the tool on again; a waiting row of
// another action does not count.
func TestS4ARemovalStillInTheAuditQueueIsADecision(t *testing.T) {
	bundleToolCarried(t)
	own := strings.Repeat("e", 32)
	for _, c := range []struct {
		action  string
		decided bool
	}{
		{"service.uninstall:" + core.DBManagerServiceID, true},
		{"service.uninstall.partial:" + core.DBManagerServiceID + " — the firewall was not updated", true},
		{"service.uninstall.failed:" + core.DBManagerServiceID + " — the agent did not answer", true},
		{"service.uninstall:" + core.DBManagerServiceID + "x", false},
		{"service.uninstall.failed:" + core.DBManagerServiceID + "x — another component", false},
		{"service.install:" + core.DBManagerServiceID, false},
	} {
		f, _ := setupOperationFixture(t)
		s4OldToolStep(t, f, "1", serviceOperationFailed, "service_install_failed")
		// The row waits in the queue; no drainer runs in this test.
		q := &f.panel.auditPending
		q.mu.Lock()
		q.loaded = true
		q.entries = append(q.entries, auditPendingEntry{Record: auditRecord{EventID: newAuditEventID(), Action: c.action, CreatedAt: "2026-12-14 02:00:00"}})
		q.mu.Unlock()
		decided, _, err := serverSetupDatabaseToolDecided(f.panel, context.Background(), own)
		if err != nil || decided != c.decided {
			t.Fatalf("%s waiting in the queue: decided %v, want %v (%v)", c.action, decided, c.decided, err)
		}
		var rows int
		if err := f.database.GetDB().QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = ?`, c.action).Scan(&rows); err != nil || rows != 0 {
			t.Fatalf("the row is in the table already: %d %v", rows, err)
		}
	}
}
