package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The button "Finish" for a package installation that was cut off
// (26 December 2026): the reading changes nothing, the confirmation carries
// only its request id, the work is one durable, audited operation, and good,
// not good and not known stay three answers.

func requestPackageFinish(t *testing.T, panel *Panel, method string, userID int, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	panel.handlePackageFinish(recorder, serviceStateAtomicRequest(method, packageFinishPath, body, userID))
	return recorder
}

func stubPackageFinish(t *testing.T, read func() (transport.UnfinishedPackagesResponse, error), finish func(context.Context) (transport.FinishPackagesResponse, error)) {
	t.Helper()
	oldRead, oldFinish := readUnfinishedPackagesFromAgent, finishPackagesThroughAgent
	t.Cleanup(func() { readUnfinishedPackagesFromAgent, finishPackagesThroughAgent = oldRead, oldFinish })
	readUnfinishedPackagesFromAgent = func(*Panel, context.Context) (transport.UnfinishedPackagesResponse, error) { return read() }
	finishPackagesThroughAgent = func(_ *Panel, ctx context.Context) (transport.FinishPackagesResponse, error) {
		if _, err := panelMutationBinding(ctx); err != nil {
			t.Errorf("the work runs without the operation's lease: %v", err)
		}
		return finish(ctx)
	}
}

func neverFinish(t *testing.T) func(context.Context) (transport.FinishPackagesResponse, error) {
	return func(context.Context) (transport.FinishPackagesResponse, error) {
		t.Error("a package run was started")
		return transport.FinishPackagesResponse{}, errors.New("not started")
	}
}

func TestPackageFinishReadingChangesNothing(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	for _, test := range []struct {
		name  string
		state transport.UnfinishedPackagesResponse
		err   error
		want  []string
	}{
		{"unfinished", transport.UnfinishedPackagesResponse{State: "unfinished", Packages: []string{"nginx", "redis-server"}, Reinstall: []string{"redis-server"}}, nil,
			[]string{`"state":"unfinished"`, `"packages":["nginx","redis-server"]`, `"reinstall":["redis-server"]`}},
		{"nothing", transport.UnfinishedPackagesResponse{State: "none"}, nil, []string{`"state":"none"`, `"packages":[]`}},
		{"busy", transport.UnfinishedPackagesResponse{State: "busy", Holder: &transport.PackageManagerHolder{Kind: "list_refresh", Unit: "apt-daily.service", Command: "apt-get", RunningSeconds: 60}}, nil,
			[]string{`"state":"busy"`, `"unit":"apt-daily.service"`}},
		{"not built here", transport.UnfinishedPackagesResponse{State: "unsupported"}, nil, []string{`"state":"unsupported"`}},
		{"no answer", transport.UnfinishedPackagesResponse{}, errors.New("agent unreachable"), []string{`"state":"unknown"`, `"packages":[]`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) { return test.state, test.err }, neverFinish(t))
			got := requestPackageFinish(t, panel, http.MethodGet, userID, "")
			for _, want := range test.want {
				if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), want) {
					t.Fatalf("%d %s, want %s", got.Code, got.Body.String(), want)
				}
			}
		})
	}
}

func TestPackageFinishTakesNoCommandAndNoPackageName(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) {
		return transport.UnfinishedPackagesResponse{}, nil
	}, neverFinish(t))
	id := mustServiceOperationRequestID(t)
	for _, body := range []string{
		`{"request_id":"` + id + `","packages":["nginx"]}`,
		`{"request_id":"` + id + `","package":"nginx"}`,
		`{"request_id":"` + id + `","command":"dpkg --configure -a"}`,
		`{"request_id":"nginx; rm"}`, `{}`, ``,
	} {
		if got := requestPackageFinish(t, panel, http.MethodPost, userID, body); got.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", body, got.Code, got.Body.String())
		}
	}
}

func TestPackageFinishEndsAreThreeAnswers(t *testing.T) {
	for _, test := range []struct {
		name   string
		answer transport.FinishPackagesResponse
		err    error
		status string
		code   string
		audit  string
		want   string
	}{
		{"finished", transport.FinishPackagesResponse{Outcome: "finished", Packages: []string{"vsftpd"}, Held: []string{"vsftpd"}}, nil, serviceOperationSucceeded, "", "packages.finish", `"held":["vsftpd"]`},
		{"what they were missing", transport.FinishPackagesResponse{Outcome: "finished", Packages: []string{"dovecot-sieve"}, Added: []string{"dovecot-core"}}, nil, serviceOperationSucceeded, "", "packages.finish", `"added":["dovecot-core"]`},
		{"nothing", transport.FinishPackagesResponse{Outcome: "nothing"}, nil, serviceOperationSucceeded, "", "packages.finish", `"outcome":"nothing"`},
		{"still unfinished", transport.FinishPackagesResponse{Outcome: "still_unfinished", Remaining: []string{"nginx"}, Reason: "dpkg: error processing package nginx"}, nil, serviceOperationFailed, errCodePackageFinishUnfinished, "packages.finish.failed — package_finish_unfinished — dpkg: error processing package nginx", `"remaining":["nginx"]`},
		{"more than that", transport.FinishPackagesResponse{Outcome: "needs_more", Removes: []string{"apache2"}}, nil, serviceOperationFailed, errCodePackageFinishNeedsMore, "packages.finish.failed", `"removes":["apache2"]`},
		{"busy", transport.FinishPackagesResponse{Outcome: "busy", Holder: &transport.PackageManagerHolder{Kind: "command", Command: "apt-get", RunningSeconds: 9}}, nil, serviceOperationFailed, errCodePackageFinishBusy, "packages.finish.failed", `"command":"apt-get"`},
		{"not begun", transport.FinishPackagesResponse{Outcome: "not_started", Reason: "no"}, nil, serviceOperationFailed, errCodePackageFinishNotStarted, "packages.finish.failed — package_finish_not_started — no", `"outcome":"not_started"`},
		{"not known", transport.FinishPackagesResponse{Outcome: "unknown"}, nil, serviceOperationFailed, errCodePackageFinishUnknown, "packages.finish.failed", `"outcome":"unknown"`},
		{"the agent restarted in the middle", transport.FinishPackagesResponse{}, errors.New("unexpected EOF"), serviceOperationFailed, errCodePackageFinishUnknown, "packages.finish.failed", `"outcome":"unknown"`},
		{"an answer nobody knows", transport.FinishPackagesResponse{Outcome: "new"}, nil, serviceOperationFailed, errCodePackageFinishUnknown, "packages.finish.failed", `"success":false`},
	} {
		t.Run(test.name, func(t *testing.T) {
			panel, _, database, userID := newServiceStateAtomicPanel(t)
			audited := observeServiceOperationAudits(panel)
			stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) {
				return transport.UnfinishedPackagesResponse{}, nil
			},
				func(context.Context) (transport.FinishPackagesResponse, error) { return test.answer, test.err })
			got := requestPackageFinish(t, panel, http.MethodPost, userID, `{"request_id":"`+mustServiceOperationRequestID(t)+`"}`)
			if got.Code != http.StatusAccepted {
				t.Fatalf("%d %s", got.Code, got.Body.String())
			}
			accepted := decodeServiceOperationEnvelope(t, got)
			if accepted.Kind != serviceOperationKindPackageFinish || accepted.ServiceID != packageFinishTarget || accepted.PackageName != "" {
				t.Fatalf("operation %+v", accepted)
			}
			ended, _ := waitForServiceOperation(t, panel, userID, accepted.ID, test.status)
			waitForServiceOperationAudit(t, audited, test.audit)
			if !strings.Contains(string(ended.Result), test.want) || (test.code == "") != (ended.Error == nil) || (ended.Error != nil && ended.Error.Code != test.code) {
				t.Fatalf("row %+v %s", ended.Error, ended.Result)
			}
			var details string
			var actor int
			if err := database.GetDB().QueryRow(`SELECT user_id, details FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&actor, &details); err != nil || actor != userID || !strings.Contains(details, `"operation":"package_finish"`) {
				t.Fatalf("audit of user %d: %s %v", actor, details, err)
			}
		})
	}
}

func TestPackageFinishPressedTwiceRunsOnce(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	var runs atomic.Int32
	goOn := make(chan struct{})
	stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) {
		return transport.UnfinishedPackagesResponse{State: "busy"}, nil
	}, func(context.Context) (transport.FinishPackagesResponse, error) {
		runs.Add(1)
		<-goOn
		return transport.FinishPackagesResponse{Outcome: "finished"}, nil
	})
	body := `{"request_id":"` + mustServiceOperationRequestID(t) + `"}`
	first := decodeServiceOperationEnvelope(t, requestPackageFinish(t, panel, http.MethodPost, userID, body))
	// The same confirmation again (a lost answer) is the same operation.
	if again := requestPackageFinish(t, panel, http.MethodPost, userID, body); again.Code != http.StatusAccepted || decodeServiceOperationEnvelope(t, again).ID != first.ID {
		t.Fatalf("replay: %d %s", again.Code, again.Body.String())
	}
	// Another press is refused while the first works.
	if other := requestPackageFinish(t, panel, http.MethodPost, userID, `{"request_id":"`+mustServiceOperationRequestID(t)+`"}`); other.Code != http.StatusConflict || !strings.Contains(other.Body.String(), errCodeServiceOperationBusy) {
		t.Fatalf("second press: %d %s", other.Code, other.Body.String())
	}
	// A page opened again finds the running work and follows it.
	if page := requestPackageFinish(t, panel, http.MethodGet, userID, ""); !strings.Contains(page.Body.String(), `"id":"`+first.ID+`"`) {
		t.Fatalf("reading while it works: %s", page.Body.String())
	}
	close(goOn)
	waitForServiceOperation(t, panel, userID, first.ID, serviceOperationSucceeded)
	if n := runs.Load(); n != 1 {
		t.Fatalf("%d runs", n)
	}
}

// A run the panel lost sight of is read, never started again by itself.
func TestAnInterruptedPackageFinishIsReadNotRunAgain(t *testing.T) {
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	for _, test := range []struct {
		name, status, code, want string
		state                    transport.UnfinishedPackagesResponse
		err                      error
	}{
		{"nothing is left", serviceOperationSucceeded, "", `"outcome":"finished"`, transport.UnfinishedPackagesResponse{State: "none"}, nil},
		{"something is left", serviceOperationFailed, errCodePackageFinishUnfinished, `"remaining":["nginx"]`, transport.UnfinishedPackagesResponse{State: "unfinished", Packages: []string{"nginx"}}, nil},
		{"not read", serviceOperationFailed, errCodePackageFinishUnknown, `"outcome":"unknown"`, transport.UnfinishedPackagesResponse{}, errors.New("agent unreachable")},
		{"busy", serviceOperationFailed, errCodePackageFinishUnknown, `"outcome":"unknown"`, transport.UnfinishedPackagesResponse{State: "busy"}, nil},
	} {
		stubPackageFinish(t, func() (transport.UnfinishedPackagesResponse, error) { return test.state, test.err }, neverFinish(t))
		op, err := panel.createServiceOperationRequest(context.Background(), serviceOperationKindPackageFinish, packageFinishTarget, "", mustServiceOperationRequestID(t), serviceOperationActor{UserID: userID})
		if err != nil {
			t.Fatal(err)
		}
		if err := panel.markServiceOperationRunning(context.Background(), op.ID, "finishing"); err != nil {
			t.Fatal(err)
		}
		op.Status = serviceOperationRunning
		panel.serviceMutationMu.Lock()
		if err := panel.resumeInterruptedServiceOperationLocked(op); err != nil {
			panel.serviceMutationMu.Unlock()
			t.Fatalf("%s: %v", test.name, err)
		}
		done, _ := waitForServiceOperation(t, panel, userID, op.ID, test.status)
		var result map[string]any
		if err := json.Unmarshal(done.Result, &result); err != nil || result["recovered"] != true || !strings.Contains(string(done.Result), test.want) ||
			(test.code != "" && (done.Error == nil || done.Error.Code != test.code)) {
			t.Fatalf("%s: %+v %s", test.name, done.Error, done.Result)
		}
		panel.serviceMutationMu.Lock()
		panel.serviceMutationMu.Unlock()
	}
}
