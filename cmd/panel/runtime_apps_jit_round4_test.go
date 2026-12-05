package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Round 4 of D-049's "compiles code while it runs": the resume at the render,
// the operation gate's own read failure, and the actors the third review
// named as untested.

// A deploy resumed at "render" after the right was closed renders the unit
// with the setting on and is not refused: the right is checked at validate
// (and build), the record cannot change while the operation runs, and the
// check passed at validate on that same record. A refusal at the render could
// only leave a written unit without the line for Start, or a stopped program.
func TestRuntimeJITResumeAtTheRenderAfterTheRightClosedRendersWithTheSetting(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-80"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-80"); op.State != "succeeded" {
		t.Fatalf("deploy: %+v", op)
	}
	a, _, err := f.panel.runtimeAppForDomain(ctx, 9902)
	if err != nil {
		t.Fatal(err)
	}
	closeJIT(t, f)
	f.rt.mu.Lock()
	renders := len(f.rt.renderSpecs)
	f.rt.proofSpecs = nil
	f.rt.mu.Unlock()

	f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step, actor_id) VALUES ('op-jit-81', ?, 'deploy', 'render', 9703)`, a.ID)
	if err := f.panel.runRuntimeAppOperation(ctx, "op-jit-81"); err != nil {
		t.Fatal(err)
	}
	if op := f.waitRuntimeOperation(t, "op-jit-81"); op.State != "succeeded" {
		t.Fatalf("a deploy resumed at the render was refused after the right closed: %+v", op)
	}
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	if len(f.rt.renderSpecs) != renders+1 || !f.rt.renderSpecs[len(f.rt.renderSpecs)-1].WriteExecute {
		t.Fatalf("the resumed render did not render the unit with the setting on: renders %d → %d, %+v", renders, len(f.rt.renderSpecs), f.rt.renderSpecs)
	}
	if len(f.rt.proofSpecs) == 0 || !f.rt.proofSpecs[len(f.rt.proofSpecs)-1].WriteExecute {
		t.Fatalf("the resumed proof lost the setting: %+v", f.rt.proofSpecs)
	}
}

// The operation's own gate could not read CelikPanel's records (here the
// rights tables are out of reach): the operation ends as an unknown result
// with its own reason (gate_unread), not as the server failing to answer;
// nothing on the server changed; and once the records can be read, pressing
// Deploy again goes through.
func TestRuntimeJITGateThatCannotReadTheRecordsSaysSoAndChangesNothing(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	a, _, err := f.panel.runtimeAppForDomain(ctx, 9902)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `ALTER TABLE rights_sets RENAME TO rights_sets_away`)
	before := runtimeCallCount(f)
	f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step, actor_id) VALUES ('op-jit-85', ?, 'deploy', 'validate', 9703)`, a.ID)
	if err := f.panel.runRuntimeAppOperation(ctx, "op-jit-85"); err != nil {
		t.Fatal(err)
	}
	op := f.waitRuntimeOperation(t, "op-jit-85")
	if op.State != "failed" || op.Reason != runtimeJITGateUnread || op.Class != transport.RuntimeAppUnknown || op.Step != "validate" ||
		!strings.Contains(op.Message, "CelikPanel could not read") || strings.Contains(op.Message, "did not answer") {
		t.Fatalf("the gate's read failure is not its own unknown result: %+v", op)
	}
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the gate that could not read changed the server: %v", calls)
	}
	f.exec(t, `ALTER TABLE rights_sets_away RENAME TO rights_sets`)
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-86"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-86"); op.State != "succeeded" {
		t.Fatalf("Deploy pressed again after the records could be read: %+v", op)
	}
}

// The actors the third review named: an operation recorded for an
// administrator account that is now suspended is limited by the
// subscription's rights. A team member (an additional user) cannot reach a
// domain's Programs tab today (team-member grants are not wired to resource
// scopes, so the domain is not visible to one), so no deploy of theirs is
// recorded. Were one recorded, its actor_id would be the member's own user id
// (callerID: Caller.ID is the member's own id, EffectiveIdentity.UserID),
// whose effective role is additional_user, never administrator: limited.
func TestRuntimeJITOperationGateLimitsASuspendedAdministratorAndATeamMember(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	a, _, err := f.panel.runtimeAppForDomain(ctx, 9902)
	if err != nil {
		t.Fatal(err)
	}
	closeJIT(t, f)
	f.exec(t, `INSERT INTO users (id, username, password_hash, email, role, parent_id, status) VALUES
		(9762, 'matrix-admin-suspended', 'x', 'matrix-admin-suspended@example.test', 'admin', NULL, 'suspended')`)
	resume := func(id string, actor int) runtimeAppOperation {
		t.Helper()
		f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step, actor_id) VALUES (?, ?, 'deploy', 'validate', ?)`, id, a.ID, actor)
		if err := f.panel.runRuntimeAppOperation(ctx, id); err != nil {
			t.Fatal(err)
		}
		return f.waitRuntimeOperation(t, id)
	}
	before := runtimeCallCount(f)
	wantJITOperationRefusal(t, resume("op-jit-90", 9762), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the refused operation of a suspended administrator changed the server: %v", calls)
	}

	rec := f.as(t, authzMatrixAdditionalUserID, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-91"}`)
	if rec.Code/100 == 2 {
		t.Fatalf("a team member's deploy was accepted: %d %s", rec.Code, rec.Body.String())
	}
	if n := f.count(t, `SELECT COUNT(*) FROM runtime_app_operations WHERE id = 'op-jit-91'`); n != 0 {
		t.Fatalf("a team member's deploy recorded an operation")
	}
	before = runtimeCallCount(f)
	wantJITOperationRefusal(t, resume("op-jit-92", authzMatrixAdditionalUserID), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the refused operation recorded for a team member changed the server: %v", calls)
	}
}
