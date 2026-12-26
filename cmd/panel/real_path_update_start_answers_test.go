package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.150 fourth fix round (review findings 2-4): the start's answers given
// after it looked the request id up, or because the agent could not be
// verified, as the page receives them from the panel's real handler (kept in
// web/tests/fixtures/real-path/panel-update-start-answers.json; the web tests
// feed the page exactly that JSON). CELIKPANEL_WRITE_REAL_PATH=1 writes it.
func TestTheUpdatesStartAnswersAfterTheLookupOnTheRealPath(t *testing.T) {
	withSystemUpdateBuild(t)
	sameTarget := func(status, summary string) transport.SystemUpdateStatusResponse {
		return transport.SystemUpdateStatusResponse{
			Found: true, RequestID: updateTestRequestID, Status: status,
			TargetVersion: updateTestTargetVersion, TargetCommit: updateTestTargetCommit,
			TargetSequence: "14", TargetOS: "linux", TargetArch: "amd64",
			TargetArchiveSHA256: updateTestTargetSHA, TargetArchiveSize: "1048576",
			CreatedAt: "2026-11-28T12:00:00Z", UpdatedAt: "2026-11-28T12:01:00Z", Error: summary,
		}
	}
	cases := []struct {
		name, code string
		status     int
		setup      func(a *systemUpdateTestAgent)
	}{
		{"status_unavailable", "PANEL_UPDATE_STATUS_UNAVAILABLE", http.StatusServiceUnavailable, func(a *systemUpdateTestAgent) {
			a.status = transport.SystemUpdateStatusResponse{Error: "multiple active system update requests are ambiguous"}
		}},
		{"request_conflict", "PANEL_UPDATE_REQUEST_CONFLICT", http.StatusConflict, func(a *systemUpdateTestAgent) {
			other := sameTarget("queued", "")
			other.TargetCommit = strings.Repeat("e", 40)
			a.status = other
		}},
		{"start_refused_found_failed", "PANEL_UPDATE_START_REFUSED", http.StatusConflict, func(a *systemUpdateTestAgent) {
			a.status = sameTarget("failed", "the worker stopped")
		}},
		{"unavailable_build_pair", "PANEL_UPDATE_UNAVAILABLE", http.StatusServiceUnavailable, func(a *systemUpdateTestAgent) {
			a.version.Commit = strings.Repeat("f", 40)
		}},
		{"agent_unavailable", "PANEL_UPDATE_AGENT_UNAVAILABLE", http.StatusBadGateway, func(a *systemUpdateTestAgent) {
			a.statusErr = errors.New("the agent's store could not be opened")
		}},
		{"invalid_confirmation_build", "PANEL_UPDATE_INVALID_CONFIRMATION", http.StatusBadRequest, nil},
	}
	pages := map[string]any{}
	for _, c := range cases {
		fixture := newSystemUpdateTestFixture(t)
		body := systemUpdateStartBody(updateTestTargetVersion)
		if c.setup != nil {
			c.setup(fixture.agent)
		} else {
			// Not found, then the page's current build is not this panel's (line after the lookup).
			body = strings.Replace(body, updateTestCurrentCommit, strings.Repeat("a", 40), 1)
		}
		recorder := httptest.NewRecorder()
		fixture.panel.handlePanelUpdateStart(recorder, systemUpdateRequest(http.MethodPost, panelUpdateStartPath, body, roleAdmin))
		var answer map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status || answer["code"] != c.code || fixture.agent.startCalls != 0 {
			t.Fatalf("%s: %d %s (starts %d)", c.name, recorder.Code, recorder.Body.String(), fixture.agent.startCalls)
		}
		pages[c.name] = map[string]any{"status": recorder.Code, "body": answer}
	}
	panelRealPathFixture(t, "panel-update-start-answers.json", pages)
}

// updateStartAnswerFuncs are the functions whose answers the update's start
// can give: the handler and the helpers it calls to answer.
var updateStartAnswerFuncs = map[string]bool{
	"handlePanelUpdateStart": true, "requirePanelUpdateAdmin": true, "writePanelUpdateUnavailable": true,
	"writePanelUpdateAgentFailure": true, "refusePanelUpdateForSiteMove": true,
	"writePanelUpdateSiteMoveRunning": true, "writePanelUpdateSiteAutoMoveRunning": true,
	"writePanelUpdateStartHostBusy": true,
	// alpha.151 fix round (review finding 8): in panel_update_host_starting.go,
	// so its code is added below.
	"writePanelUpdateHostStarting": true,
}

// TestEveryCodeTheUpdatesStartCanAnswer (alpha.150 fourth fix round, review
// finding 4): the codes the update's start can answer, read from the
// handler's source, are kept in panel-update-start-codes.json; the web test
// (update-start-words-a150.test.mjs) checks that each has a sentence in both
// languages. A new helper that answers, or a new code, fails here until the
// list and the words follow. Besides the literals: HOST_MUTATION_BUSY with the
// package manager's reason (writePanelUpdateStartHostBusy, through
// classifyHostMutationError), and the sign-in check in front of every
// request (requireAuth: AUTH_REQUIRED, AUTH_STATUS_UNAVAILABLE). Answers
// without a code (405, the same-origin 403, the startup gate's 503) are
// worded by the page from their status.
func TestEveryCodeTheUpdatesStartCanAnswer(t *testing.T) {
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, "system_update_handlers.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{
		transport.HostMutationBusy: true, errCodeAuthRequired: true, errCodeAuthStatusUnavailable: true,
		// alpha.151 fix round: writePanelUpdateHostStarting (another file).
		panelUpdateHostStartingCode: true,
	}
	codePattern := regexp.MustCompile(`^"[A-Z][A-Z0-9_]+"$`)
	for _, decl := range parsed.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !updateStartAnswerFuncs[fn.Name.Name] {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING && codePattern.MatchString(n.Value) {
					codes[strings.Trim(n.Value, `"`)] = true
				}
			case *ast.CallExpr:
				// Every call that writes an answer is one of the listed helpers.
				name := ""
				switch callee := n.Fun.(type) {
				case *ast.Ident:
					name = callee.Name
				case *ast.SelectorExpr:
					name = callee.Sel.Name
				}
				if fn.Name.Name == "handlePanelUpdateStart" && (strings.HasPrefix(name, "write") || strings.HasPrefix(name, "refuse")) &&
					!updateStartAnswerFuncs[name] && name != "writeCodedError" && name != "WriteHeader" && name != "Write" {
					t.Errorf("the start answers through %s, which this test does not read", name)
				}
			}
			return true
		})
	}
	if transport.HostMutationBusy != "HOST_MUTATION_BUSY" {
		t.Fatalf("the host's busy code is %q", transport.HostMutationBusy)
	}
	list := make([]string, 0, len(codes))
	for code := range codes {
		list = append(list, code)
	}
	sort.Strings(list)
	panelRealPathFixture(t, "panel-update-start-codes.json", map[string]any{
		"codes":   list,
		"refined": map[string][]string{transport.HostMutationBusy: {transport.HostMutationReasonPackageManager}, panelUpdateHostStartingCode: {panelUpdateReasonHostBootCycle, hostStartingReasonNoAnswer}},
	})
}
