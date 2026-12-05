package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-049 (5 Dec 2026): "compiles code while it runs", one setting per uploaded
// program, gated by the permission program_jit on new use only. The record
// travels in the spec to the render and to the proof; a right closed later
// refuses a deploy with the grantor named and never stops or re-renders what
// runs; Start, Stop and the rest stay open.

// closeJIT gives the customer's subscription an explicit set without
// program_jit (uploaded programs themselves stay granted); openJIT adds it.
func closeJIT(t *testing.T, f runtimeFixture) {
	t.Helper()
	set := newRightsSet(false, true, permissionItemHead+rightProgramApps)
	if err := saveRightsSet(context.Background(), f.panel.db.GetDB(), rightsOwnerSubscription, 9802, set); err != nil {
		t.Fatal(err)
	}
}

func openJIT(t *testing.T, f runtimeFixture) {
	t.Helper()
	set := newRightsSet(false, true, permissionItemHead+rightProgramApps, permissionItemHead+rightProgramJIT)
	if err := saveRightsSet(context.Background(), f.panel.db.GetDB(), rightsOwnerSubscription, 9802, set); err != nil {
		t.Fatal(err)
	}
}

func wantJITRefusal(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	wantStatus(t, rec, http.StatusForbidden, errCodeRuntimeApp)
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Reason != "jit_not_granted" || body.Vars["grantor"] == "" || body.Vars["right"] != rightProgramJIT || !strings.Contains(body.Error, "Ask ") {
		t.Fatalf("the refusal does not name the reason and the grantor: %s", rec.Body.String())
	}
}

func TestRuntimeJITIsAKnownPermissionOpenForUnlimited(t *testing.T) {
	if !knownPermission(rightProgramJIT) || rightPermissionNames[rightProgramJIT] != "Uploaded programs that compile code while they run" {
		t.Fatal("program_jit is not a named permission")
	}
	n := 0
	for _, id := range rightPermissionIDs {
		if id == rightProgramJIT {
			n++
		}
	}
	if n != 1 || optInPermissions[rightProgramJIT] {
		t.Fatalf("program_jit listed %d times or opt-in", n)
	}
	if !newRightsSet(true, false).permits(rightProgramJIT) || newRightsSet(false, false, permissionItemHead+rightProgramApps).permits(rightProgramJIT) {
		t.Fatal("an Unlimited set does not take program_jit by itself, or an explicit set takes it without the item")
	}
}

func TestRuntimeJITCreateAndSettingsNeedTheRight(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	closeJIT(t, f)
	wantJITRefusal(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`))
	if _, has, _ := f.panel.runtimeAppForDomain(context.Background(), 9902); has {
		t.Fatal("a refused create stored a program")
	}
	f.create(t)
	wantJITRefusal(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":true}`))
	if a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902); a.JIT {
		t.Fatal("a refused setting was stored")
	}
	v := f.view(t, 9703)
	if jv := v.Kinds[0].runtimeJITView; jv.Granted || jv.RefusedBy != rightsLayerSubscription || jv.Grantor == "" {
		t.Fatalf("the view does not say the right is closed: %+v", v.Kinds[0].runtimeJITView)
	}
	openJIT(t, f)
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":true}`), http.StatusOK, "")
	a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902)
	if !a.JIT {
		t.Fatal("the setting was not stored")
	}
	// A screen from before the setting keeps it as it is.
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","args":["-v"]}`), http.StatusOK, "")
	if a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902); !a.JIT {
		t.Fatal("a request without the field cleared the setting")
	}
	v = f.view(t, 9703)
	if !v.Kinds[0].Granted || v.App == nil || !v.App.JIT || v.Kinds[1].Granted {
		t.Fatalf("view: program %+v python %+v app %+v", v.Kinds[0].runtimeJITView, v.Kinds[1].runtimeJITView, v.App)
	}
	var audit string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(GROUP_CONCAT(COALESCE(details, ''), '|'), '') FROM audit_logs WHERE action = 'runtime.settings'`).Scan(&audit); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(audit, `"jit":true`) || !strings.Contains(audit, `"jit_changed":true`) {
		t.Fatalf("the audit does not name the change: %s", audit)
	}
}

func TestRuntimeJITIsRefusedForAPythonApp(t *testing.T) {
	on := true
	e := &effectiveRights{Unrestricted: true}
	rec := httptest.NewRecorder()
	if _, ok := runtimeJITRequest(rec, e, siteruntime.KindPython, false, runtimeAppSettingsRequest{JIT: &on}); ok {
		t.Fatal("a Python app took the setting")
	}
	wantStatus(t, rec, http.StatusBadRequest, errCodeRuntimeApp)
	if !strings.Contains(rec.Body.String(), `"reason":"jit_kind"`) {
		t.Fatalf("%s", rec.Body.String())
	}
	if jit, ok := runtimeJITRequest(httptest.NewRecorder(), e, siteruntime.KindPython, true, runtimeAppSettingsRequest{}); !ok || jit {
		t.Fatal("a Python record kept the setting")
	}
	if jit, ok := runtimeJITRequest(httptest.NewRecorder(), e, siteruntime.KindProgram, false, runtimeAppSettingsRequest{JIT: &on}); !ok || !jit {
		t.Fatal("the program kind refused the setting")
	}
	// The spec never carries it for a Python record.
	if (runtimeApp{Kind: siteruntime.KindPython, JIT: true}).spec(runtimeOffering{}, false).WriteExecute {
		t.Fatal("a Python spec carries the setting")
	}
}

func TestRuntimeJITGoesToTheRenderAndTheProofAndAClosedRightRefusesOnlyTheDeploy(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-01"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-01"); op.State != "succeeded" {
		t.Fatalf("deploy: %+v", op)
	}
	f.rt.mu.Lock()
	renders, proofs := append([]transport.RuntimeAppSpec{}, f.rt.renderSpecs...), append([]transport.RuntimeAppSpec{}, f.rt.proofSpecs...)
	f.rt.mu.Unlock()
	if len(renders) != 1 || !renders[0].WriteExecute || len(proofs) == 0 || !proofs[len(proofs)-1].WriteExecute {
		t.Fatalf("the record did not reach the render and the proof: %+v / %+v", renders, proofs)
	}
	// The status read: the loaded unit follows the record, or not yet.
	f.rt.mu.Lock()
	f.rt.loadedMDWX = "no"
	f.rt.mu.Unlock()
	if v := f.view(t, 9703); v.App.JITApplied != "yes" {
		t.Fatalf("applied: %q", v.App.JITApplied)
	}
	f.rt.mu.Lock()
	f.rt.loadedMDWX = "yes"
	f.rt.mu.Unlock()
	if v := f.view(t, 9703); v.App.JITApplied != "no" {
		t.Fatalf("pending: %q", v.App.JITApplied)
	}

	// The right closes: the deploy is refused, nothing is rendered, and the
	// program can still be started, stopped and restarted.
	closeJIT(t, f)
	wantJITRefusal(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-02"}`))
	if _, err := f.panel.runtimeAppOperationByID(context.Background(), "op-jit-02"); err == nil {
		t.Fatal("a refused deploy left an operation")
	}
	for _, action := range []string{"stop", "start", "restart"} {
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/control", `{"action":"`+action+`"}`), http.StatusOK, "")
	}
	wantStatus(t, f.as(t, 9703, http.MethodGet, runtimePath+"/logs", ""), http.StatusOK, "")
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/env", `{"entries":[{"key":"NODE_ENV","value":"production"}]}`), http.StatusOK, "")
	f.rt.mu.Lock()
	if len(f.rt.renderSpecs) != 1 {
		t.Fatalf("a closed right rendered the unit again: %d renders", len(f.rt.renderSpecs))
	}
	f.rt.mu.Unlock()
	if a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902); !a.JIT || a.State != runtimeAppRunning {
		t.Fatalf("the record or the program changed: %+v", a)
	}

	// The person clears the box and deploys: the restriction comes back.
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":false}`), http.StatusOK, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-03"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-03"); op.State != "succeeded" {
		t.Fatalf("deploy after clearing: %+v", op)
	}
	f.rt.mu.Lock()
	last := f.rt.renderSpecs[len(f.rt.renderSpecs)-1]
	f.rt.mu.Unlock()
	if last.WriteExecute {
		t.Fatal("the cleared setting still reached the render")
	}
}

// alpha158ProgramDigest is the digest uploaded programs were offered with
// before the summary named the setting.
func alpha158ProgramDigest() string {
	r := siteruntime.RiskOf(siteruntime.KindProgram)
	l := siteruntime.DefaultLimits(siteruntime.KindProgram)
	parts := []string{"program", fmt.Sprint(sitesandbox.Generation), fmt.Sprint(l.MemoryMB, l.CPUPercent, l.Tasks),
		strings.Join(r.CanDo, ","), strings.Join(r.Blocked, ","), strings.Join(r.Network, ","),
		"outbound_abuse,mail_apis,cpu_memory_share,reduced_level,customer_code"}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

func TestRuntimeJITRiskLineAsksTheAdministratorAgainAndStartStaysOpen(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	f.create(t)
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-10"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-10"); op.State != "succeeded" {
		t.Fatalf("deploy: %+v", op)
	}
	// The update: the administrator's offer carries alpha.158's digest.
	f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id = ?`, alpha158ProgramDigest(), siteruntime.OfferingProgram)
	var admin struct {
		Kinds []runtimeAdminEntry `json:"kinds"`
	}
	rec := f.as(t, 9701, http.MethodGet, runtimeAppsAdminPath, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &admin); err != nil {
		t.Fatal(err)
	}
	if len(admin.Kinds) == 0 || admin.Kinds[0].Kind != "program" || !admin.Kinds[0].OfferStale || !containsString(admin.Kinds[0].Risk.Remains, "jit_memory") {
		t.Fatalf("the administrator is not asked again: %s", rec.Body.String())
	}
	// Running programs and Start are not affected; a deploy waits for the re-offer.
	for _, action := range []string{"stop", "start", "restart"} {
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/control", `{"action":"`+action+`"}`), http.StatusOK, "")
	}
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-11"}`), http.StatusConflict, errCodeNotOffered)
	if f.offerRuntime(t, "").StatusCode != http.StatusOK {
		t.Fatal("the re-offer")
	}
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-12"}`), http.StatusAccepted, "")
	f.waitRuntimeOperation(t, "op-jit-12")
}
