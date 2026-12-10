package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The lab's W1: Redis and Memcached are named as the shared cache, never
// with SSH's sentence. The cache ports are of the closed ports the server's
// owner may open to one site; the only other such port is SSH's.
func TestReachCachePortsAreOwnerOpenable(t *testing.T) {
	var others []int
	for _, port := range sitesandbox.ReachOwnerOpenablePorts {
		if !reachCachePorts[port] {
			others = append(others, port)
		}
	}
	if len(others) != 1 || others[0] != 22 || len(reachCachePorts) != len(sitesandbox.ReachOwnerOpenablePorts)-1 {
		t.Fatalf("owner-openable ports that are not a cache: %v; cache ports %v", others, reachCachePorts)
	}
	state := &transport.ReachState{State: transport.ReachInPlace, OwnerFile: "/etc/celikpanel-reach/allow.nft", CheckedAt: "2026-12-10T10:00:00Z"}
	for port, want := range map[int]string{6379: "closed_cache", 11211: "closed_cache", 22: "closed", 8891: "closed_never"} {
		for _, way := range []string{transport.ReachSeenRefused, transport.ReachSeenDropped} {
			state.Seen = []transport.ReachSeen{{Account: "shop_test", UID: 1012, Ports: []transport.ReachSeenPort{{Port: port, Way: way, Kind: transport.ReachPortNothing}}}}
			// An unproven site's dropped answer on a closed port stays the closed kind.
			state.Unproven = []transport.ReachUnproven{{Domain: "shop.test", Account: "shop_test"}}
			// The unproven site's own line is beside it; only the port's line is read here.
			var got []monitoringProblem
			for _, problem := range reachProblems(state, reachStepEnded, nil) {
				if problem.Kind == "reach_seen" {
					got = append(got, problem)
				}
			}
			if len(got) != 1 || got[0].Reason != want {
				t.Fatalf("port %d %s: %+v", port, way, got)
			}
		}
	}
}

// R4a fix round 9 (10 December 2026): the re-check's items and the lab's
// findings that belong to this round. Nothing of the reach table, its guard,
// its rules or the mail table changes.

// The lab's H1: the route's reasons are the screen's. Every
// err.NODE_ENV_REFUSED.<reason> key of the web's word files (the screen
// parts and the Node.js tools' own words, both languages) is a reason the
// route answers, and every reason the route answers has a sentence.
func TestNodeEnvReasonsAreTheScreens(t *testing.T) {
	key := regexp.MustCompile(`'err\.NODE_ENV_REFUSED\.([a-z0-9_]+)'\s*:`)
	for _, language := range []string{"en", "tr"} {
		files, err := filepath.Glob(filepath.Join("..", "..", "web", "src", "i18n", "screens", "*", language+".ts"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no word files (%v)", language, err)
		}
		files = append(files, filepath.Join("..", "..", "web", "src", "i18n", "webSettings", language+".ts"))
		found := map[string]bool{}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range key.FindAllStringSubmatch(string(raw), -1) {
				found[m[1]] = true
			}
		}
		var missing, extra []string
		for reason := range found {
			if !nodeEnvRefusalReasons[reason] {
				extra = append(extra, reason)
			}
		}
		for reason := range nodeEnvRefusalReasons {
			if !found[reason] {
				missing = append(missing, reason)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		if len(missing) > 0 || len(extra) > 0 {
			t.Fatalf("%s: reasons without a sentence: %v; sentences for no reason of the route: %v", language, missing, extra)
		}
	}
}

// The lab's H1, per role: a refusal before the save (a name given twice, as
// the lab's customer read it) and a refusal of the Agent carry their reason
// and the person's own name for everyone; the server's English only for the
// administrator.
func TestNodeEnvRefusalsAreWordedForEveryRole(t *testing.T) {
	f := newServiceAppFixture(t)
	f.exec(t, `UPDATE sites SET project_type = 'node', app_port = 3001 WHERE id = 9940`)
	savedEnv, savedUnit, savedRestart := nodeSiteEnvCall, nodeSiteEnvRenderUnit, nodeSiteEnvRestart
	t.Cleanup(func() { nodeSiteEnvCall, nodeSiteEnvRenderUnit, nodeSiteEnvRestart = savedEnv, savedUnit, savedRestart })
	nodeSiteEnvRenderUnit = func(*Panel, context.Context, int) error { return nil }
	nodeSiteEnvRestart = func(*Panel, context.Context, int) (bool, error) { return true, nil }
	many := make([]string, 0, 65)
	for i := 0; i < 65; i++ {
		many = append(many, fmt.Sprintf(`{"key":"K%d","value":"v"}`, i))
	}
	for _, c := range []struct {
		name, body, reason, english string
		vars                        map[string]string
		agent                       *transport.RuntimeAppStepResponse
		agentErr                    error
	}{
		{name: "a name given twice", body: `{"entries":[{"key":"GREETING","value":"a"},{"key":"GREETING","value":"b"}]}`,
			reason: "env_twice", english: "GREETING is given twice", vars: map[string]string{"name": "GREETING"}},
		{name: "a name of the wrong shape", body: `{"entries":[{"key":"greeting","value":"a"}]}`,
			reason: "env_name", english: "upper-case letters", vars: map[string]string{"name": "greeting"}},
		{name: "a name CelikPanel sets", body: `{"entries":[{"key":"PATH","value":"/x"}]}`,
			reason: "env_reserved", english: "PATH is set by CelikPanel", vars: map[string]string{"name": "PATH"}},
		{name: "a short secret", body: `{"entries":[{"key":"API_KEY","value":"short","secret":true}]}`,
			reason: "env_secret_short", english: "at least 8 characters", vars: map[string]string{"name": "API_KEY", "min": "8"}},
		{name: "a new secret without a value", body: `{"entries":[{"key":"API_KEY","value":"","secret":true}]}`,
			reason: "env_secret_new", english: "needs a value the first time", vars: map[string]string{"name": "API_KEY"}},
		{name: "a value of two lines", body: `{"entries":[{"key":"API_URL","value":"a\nb"}]}`,
			reason: "env_value", english: "is not one line of text", vars: map[string]string{"name": "API_URL"}},
		{name: "too many values", body: `{"entries":[` + strings.Join(many, ",") + `]}`,
			reason: "env_too_many", english: "at most 64", vars: map[string]string{"max": "64"}},
		{name: "a body that is not JSON", body: `{`, reason: "invalid_request", english: "invalid request body"},
		{name: "the Agent: keys it did not write", body: `{"entries":[{"key":"API_URL","value":"https://x.example"}]}`,
			reason: "env_edited", english: "has keys CelikPanel did not write (OLD_KEY)",
			agent: &transport.RuntimeAppStepResponse{Class: transport.RuntimeAppPrerequisite, Reason: "env_edited",
				Error: "the environment file /etc/x has keys CelikPanel did not write (OLD_KEY); nothing was changed"}},
		{name: "the Agent did not answer", body: `{"entries":[{"key":"API_URL","value":"https://x.example"}]}`,
			reason: "agent_unreachable", english: "The server did not answer", agentErr: errors.New("connection refused")},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !nodeEnvRefusalReasons[c.reason] {
				t.Fatalf("%s is not a reason of the route", c.reason)
			}
			nodeSiteEnvCall = func(*Panel, context.Context, *transport.NodeSiteEnvRequest) (transport.RuntimeAppStepResponse, error) {
				if c.agent != nil {
					return *c.agent, nil
				}
				return transport.RuntimeAppStepResponse{Done: true}, c.agentErr
			}
			for _, who := range []struct {
				name  string
				id    int
				admin bool
			}{{"customer", 9703, false}, {"reseller", 9702, false}, {"administrator", 9701, true}} {
				rec := f.as(t, who.id, http.MethodPost, "/api/v1/domains/9902/app/env", c.body)
				var body apiErrorBody
				_ = json.Unmarshal(rec.Body.Bytes(), &body)
				if rec.Code < 400 || body.Code != "NODE_ENV_REFUSED" || body.Reason != c.reason {
					t.Fatalf("%s: %d %s", who.name, rec.Code, rec.Body.String())
				}
				for name, value := range c.vars {
					if body.Vars[name] != value {
						t.Fatalf("%s: var %s = %q, want %q: %s", who.name, name, body.Vars[name], value, rec.Body.String())
					}
				}
				if who.admin && !strings.Contains(body.Error, c.english) {
					t.Fatalf("%s: the server's answer %q lacks %q", who.name, body.Error, c.english)
				}
				if !who.admin && (body.Error != "" || strings.Contains(rec.Body.String(), c.english)) {
					t.Fatalf("%s: English reached a person who is not the administrator: %s", who.name, rec.Body.String())
				}
			}
		})
	}
	// A site that is not a Node.js site: its own reason, no English either.
	f.exec(t, `UPDATE sites SET project_type = 'php' WHERE id = 9940`)
	rec := f.as(t, 9703, http.MethodGet, "/api/v1/domains/9902/app/env", "")
	var body apiErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Reason != "not_node" || body.Error != "" {
		t.Fatalf("not a Node.js site, customer: %d %s", rec.Code, rec.Body.String())
	}
}

// The re-check's S1: the move failed and putting it back did not complete.
// Every reader gets reason not_restored (never the "not moved" of a move
// that changed nothing); the server's English is the administrator's only.
func TestAppAccountMoveNotPutBackIsSaidByItsOwnReason(t *testing.T) {
	for _, who := range []struct {
		name  string
		role  string
		admin bool
	}{{"customer", roleCustomer, false}, {"reseller", roleReseller, false}, {"administrator", roleAdmin, true}} {
		t.Run(who.name, func(t *testing.T) {
			panel, _, _, userID := newServiceStateAtomicPanel(t)
			seedNodeSite(t, panel, userID, nil)
			stubAppAccountMove(t, func() error { return errors.New("connection refused") })
			// The site's own unit is written; putting the shared one back fails.
			applyHostingAppForAccount = func(_ *Panel, _ context.Context, state hostingRuntimeState) error {
				if hostingAppAccount(state) == "www-data" {
					return errors.New("apply application unit rejected: injected put-back failure")
				}
				return nil
			}
			request := httptest.NewRequest(http.MethodPost, "/api/v1/domains/9102/app/account", strings.NewReader("{}"))
			request = request.WithContext(context.WithValue(request.Context(), callerKey,
				&Caller{ID: userID, Role: who.role, AccountType: core.AccountTypeAccount}))
			recorder := httptest.NewRecorder()
			panel.handleDomainAppAccount(recorder, request, 9102)
			var failure appAccountFailure
			_ = json.Unmarshal(recorder.Body.Bytes(), &failure)
			if recorder.Code != http.StatusConflict || failure.Code != "APP_ACCOUNT_MOVE_FAILED" || failure.RolledBack || failure.Reason != "not_restored" {
				t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
			}
			if got := strings.Contains(recorder.Body.String(), "putting it back did not complete"); got != who.admin {
				t.Fatalf("the server's English in the answer is %v, want %v: %s", got, who.admin, recorder.Body.String())
			}
		})
	}
	// A move refused before anything moved keeps no reason (the "not moved"
	// sentence is true there).
	panel, _, _, userID := newServiceStateAtomicPanel(t)
	seedNodeSite(t, panel, userID, nil)
	stubAppAccountMove(t, func() error { return nil })
	moveAppFilesOwnerThroughAgent = func(*Panel, context.Context, transport.AppFilesOwnerRequest) (transport.AppFilesOwnerResponse, error) {
		return transport.AppFilesOwnerResponse{}, errors.New("injected refusal")
	}
	recorder := httptest.NewRecorder()
	panel.handleDomainAppAccount(recorder, serviceStateAtomicRequest(http.MethodPost, "/api/v1/domains/9102/app/account", "{}", userID), 9102)
	var failure appAccountFailure
	_ = json.Unmarshal(recorder.Body.Bytes(), &failure)
	if recorder.Code != http.StatusConflict || failure.RolledBack || failure.Reason != "" {
		t.Fatalf("nothing moved: %d %s", recorder.Code, recorder.Body.String())
	}
}

// The lab's D2: a hosting save (the start command changed, the port kept)
// while root holds the site's recorded port. The activation's unit is
// refused by the reach entry, and the restore's unit for the same reason:
// the Agent wrote neither, so the earlier setting is in force and the answer
// is the reach refusal, not "restoration is incomplete". A restore refused
// for another reason stays an unfinished restore.
func TestHostingSaveWhileRootHoldsTheRecordedPortIsTheReachRefusal(t *testing.T) {
	held := transport.NodeSandboxResult{Reason: "reach_entry", Port: 3100, Holder: transport.ReachHolderRoot,
		Detail: "port 3100 is in use by the system administrator's account (root)"}
	for _, c := range []struct {
		name     string
		again    transport.NodeSandboxResult
		restored bool
	}{
		{"the restore refused for the same reason", held, true},
		{"the restore refused for another reason", transport.NodeSandboxResult{Reason: "reach_entry", Detail: reachRefusedSentence}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			panel, domainID := newDomainAliasFixture(t)
			resetHostingTestState(t, panel, domainID, "node")
			calls := 0
			agent := &hostingTestAgent{}
			agent.applyApp = func(req *transport.AppApplyRequest, resp *transport.AppApplyResponse) error {
				calls++
				if calls == 1 {
					return refuseReach(held)(req, resp)
				}
				return refuseReach(c.again)(req, resp)
			}
			attachHostingTestAgent(t, panel, agent)
			request := nodeHostingRequest()
			request.AppPort, request.StartCommand = 0, "node app.js"
			raw, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			panel.handleUpdateHosting(recorder, serviceStateAtomicRequest(http.MethodPut,
				fmt.Sprintf("/api/v1/domains/%d/hosting", domainID), string(raw), 1), domainID)
			var answer apiErrorBody
			_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
			if !c.restored {
				if recorder.Code == http.StatusConflict || answer.Code == errCodeHostingReachEntry {
					t.Fatalf("an unfinished restore was answered as restored: %d %s", recorder.Code, recorder.Body.String())
				}
				return
			}
			if recorder.Code != http.StatusConflict || answer.Code != errCodeHostingReachEntry || answer.Reason != "held_admin" ||
				answer.Vars["port"] != "3100" || answer.Vars["holder"] != transport.ReachHolderRoot {
				t.Fatalf("answer = %d %s", recorder.Code, recorder.Body.String())
			}
			state := hostingTestState(t, panel, domainID)
			if state.ProjectType != "node" || state.AppPort.Int64 != 3100 || state.StartCommand.String != "npm start" {
				t.Fatalf("state after the refusal = %#v, want the earlier setting", state)
			}
			assertHostingCalls(t, agent, []hostingAgentCall{
				{Method: "apply-app"},
				{Method: "apply-app"},
				{Method: "apply-vhost", ProjectType: "node"},
			})
		})
	}
}

// The lab's D5 (the re-check's M1): the table loaded although the Agent's
// record does not say it is in place is said so, with Try again, and the
// per-site lines stay; never "not limited".
func TestReachLoadedButNotRecordedIsSaidTruthfully(t *testing.T) {
	seen := []transport.ReachSeen{{Account: "shop_test", UID: 1012, Ports: []transport.ReachSeenPort{{Port: 6379, Way: transport.ReachSeenRefused, Kind: transport.ReachPortClosed}}}}
	for _, c := range []struct {
		name, why string
	}{{"the step was cut", ""}, {"the record could not be written", "the reach table's record could not be written: permission denied"}} {
		state := &transport.ReachState{State: transport.ReachNotInstalled, Loaded: true, LoadError: c.why, Seen: seen, CheckedAt: reachFix8At(1).Format(time.RFC3339)}
		for _, step := range []reachStep{reachStepRunning, reachStepEnded, reachStepGaveUp} {
			got := reachProblems(state, step, nil)
			if len(got) != 2 || got[0].Kind != "reach_not_installed" || got[0].Name != "loaded" || got[0].Subject != c.why ||
				got[0].Action.Kind != "retry_reach" || got[0].Actor != "administrator" || got[1].Kind != "reach_seen" || got[1].Port != 6379 {
				t.Fatalf("%s, step %d: %+v", c.name, step, got)
			}
		}
		en, tr := alertLine(pendingAlertMail{kind: "reach_not_installed", name: "loaded", subject: c.why})
		if strings.Contains(en, "not yet limited") || !strings.Contains(en, "limits websites") || !strings.Contains(tr, "sınırlıyor") || !strings.Contains(en, c.why) {
			t.Fatalf("%s: alert words %q / %q", c.name, en, tr)
		}
	}
	// Not loaded: the line it always was.
	got := reachProblems(&transport.ReachState{State: transport.ReachNotInstalled, LoadError: "Error: x"}, reachStepEnded, nil)
	if len(got) != 1 || got[0].Name != "" || got[0].Subject != "Error: x" {
		t.Fatalf("not loaded: %+v", got)
	}
}

// The re-check's M2a: an Agent without the step ("can't find method") ends
// the step with no answer; that is reach_not_run until an Agent that has the
// step answers.
func TestReachAgentWithoutTheStepIsALine(t *testing.T) {
	resetPanelReach(t)
	saved := syncReachThroughAgent
	t.Cleanup(func() { syncReachThroughAgent = saved })
	syncReachThroughAgent = func(*Panel, context.Context, bool, bool) (*transport.ReachState, error) {
		return nil, errors.New("rpc: can't find method Agent.SyncReachV1")
	}
	p, ctx := &Panel{}, context.Background()
	if done, state := p.reachSyncHeld(ctx, true, false); !done || state != nil {
		t.Fatalf("an Agent without the step: done %v, %+v", done, state)
	}
	if got := p.reachProblemsNow(ctx); len(got) != 0 {
		t.Fatalf("before the step ended: %+v", got)
	}
	endReachStep()
	for i := 0; i < 2; i++ {
		got := p.reachProblemsNow(ctx)
		if len(got) != 1 || got[0].Kind != "reach_not_run" || got[0].Action.Kind != "retry_reach" || got[0].Actor != "administrator" {
			t.Fatalf("read %d: %+v", i, got)
		}
	}
	// An Agent that has the step answers: the line is the state's.
	keepReachRead(&transport.ReachState{State: transport.ReachInPlace, CheckedAt: reachFix8At(5).Format(time.RFC3339)})
	if got := p.reachProblemsNow(ctx); len(got) != 0 {
		t.Fatalf("after an answer: %+v", got)
	}
}
