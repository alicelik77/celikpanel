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

func wantJITRefusal(t *testing.T, rec *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	return wantJITRefusalReason(t, rec, "jit_not_granted")
}

func wantJITRefusalReason(t *testing.T, rec *httptest.ResponseRecorder, reason string) apiErrorBody {
	t.Helper()
	wantStatus(t, rec, http.StatusForbidden, errCodeRuntimeApp)
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Reason != reason || body.Vars["grantor"] == "" || body.Vars["right"] != rightProgramJIT || !strings.Contains(body.Error, "Ask ") {
		t.Fatalf("the refusal does not name the reason %s and the grantor: %s", reason, rec.Body.String())
	}
	return body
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
	// A create has its own words: nothing was made, nothing runs.
	created := wantJITRefusalReason(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), "jit_create_not_granted")
	if !strings.HasPrefix(created.Error, "Nothing was made: ") || strings.Contains(created.Error, "keeps running") || strings.Contains(created.Error, "deploy") {
		t.Fatalf("the create refusal speaks of a program that does not exist: %s", created.Error)
	}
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
	if _, ok := runtimeJITRequest(rec, e, siteruntime.KindPython, false, runtimeAppSettingsRequest{JIT: &on}, runtimeJITStepSettings); ok {
		t.Fatal("a Python app took the setting")
	}
	wantStatus(t, rec, http.StatusBadRequest, errCodeRuntimeApp)
	if !strings.Contains(rec.Body.String(), `"reason":"jit_kind"`) {
		t.Fatalf("%s", rec.Body.String())
	}
	// Not even a Python record that somehow says "on" keeps it.
	rec = httptest.NewRecorder()
	if _, ok := runtimeJITRequest(rec, e, siteruntime.KindPython, true, runtimeAppSettingsRequest{JIT: &on}, runtimeJITStepSettings); ok || !strings.Contains(rec.Body.String(), `"reason":"jit_kind"`) {
		t.Fatalf("a Python app kept the setting: %s", rec.Body.String())
	}
	if jit, ok := runtimeJITRequest(httptest.NewRecorder(), e, siteruntime.KindPython, true, runtimeAppSettingsRequest{}, runtimeJITStepSettings); !ok || jit {
		t.Fatal("a Python record kept the setting")
	}
	if jit, ok := runtimeJITRequest(httptest.NewRecorder(), e, siteruntime.KindProgram, false, runtimeAppSettingsRequest{JIT: &on}, runtimeJITStepCreate); !ok || !jit {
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

// Fix round 1, finding 1: after the right was closed, the screen still sends
// jit:true for a program whose record is on. That keeps the record and saves
// the other fields; only turning the setting on (off to on) is refused.
func TestRuntimeJITSettingsKeepASwitchAlreadyOnAfterTheRightClosed(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	closeJIT(t, f)
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","args":["-v"],"health_path":"/up","jit":true}`), http.StatusOK, "")
	a, _, err := f.panel.runtimeAppForDomain(context.Background(), 9902)
	if err != nil {
		t.Fatal(err)
	}
	if !a.JIT || a.HealthPath != "/up" || len(a.Args) != 1 || a.Args[0] != "-v" {
		t.Fatalf("the other settings were not saved, or the setting changed: %+v", a)
	}
	var audit string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(details, '') FROM audit_logs WHERE action = 'runtime.settings' ORDER BY id DESC LIMIT 1`).Scan(&audit); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(audit, "jit_changed") {
		t.Fatalf("a kept setting was recorded as a change: %s", audit)
	}
	// Clearing is never refused for the right; turning it on again is.
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":false}`), http.StatusOK, "")
	wantJITRefusal(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","args":["-x"],"jit":true}`))
	if a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902); a.JIT || len(a.Args) != 0 {
		t.Fatalf("a refused turn-on changed the record: %+v", a)
	}
}

// Each layer that leaves the permission out is named with its grantor: the
// administrator hiding it server-wide, the administrator's plan without it,
// the administrator narrowing a reseller, and a reseller narrowing its
// customer.
func TestRuntimeJITRefusalNamesTheGrantorOfEachLayer(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	db := f.panel.db.GetDB()
	create := `{"kind":"program","entry":"server","jit":true}`
	want := func(rec *httptest.ResponseRecorder, layer, grantor string) {
		t.Helper()
		body := wantJITRefusalReason(t, rec, "jit_create_not_granted")
		if body.Vars["layer"] != layer || body.Vars["grantor"] != grantor || !strings.Contains(body.Error, "Ask "+grantor+" ") {
			t.Fatalf("want layer %s and grantor %q: %+v", layer, grantor, body)
		}
	}

	// A reseller narrowed its customer's subscription.
	closeJIT(t, f)
	want(f.as(t, 9703, http.MethodPost, runtimePath+"/create", create), rightsLayerSubscription, "your provider (matrix-reseller)")
	if jv := f.view(t, 9703).Kinds[0].runtimeJITView; jv.Granted || jv.RefusedBy != rightsLayerSubscription || jv.Grantor != "your provider (matrix-reseller)" {
		t.Fatalf("view: %+v", jv)
	}
	openJIT(t, f)

	// The administrator narrowed the reseller's own set.
	if err := saveRightsSet(ctx, db, rightsOwnerReseller, 9702, newRightsSet(false, true, permissionItemHead+rightProgramApps)); err != nil {
		t.Fatal(err)
	}
	want(f.as(t, 9703, http.MethodPost, runtimePath+"/create", create), rightsLayerReseller, "the administrator")
	if err := saveRightsSet(ctx, db, rightsOwnerReseller, 9702, allOfferedRightsSet()); err != nil {
		t.Fatal(err)
	}

	// The administrator hid it on the whole server.
	f.exec(t, `INSERT INTO panel_settings(key, value) VALUES(?, ?)`, settingHiddenOfferings, `["permission:program_jit"]`)
	want(f.as(t, 9703, http.MethodPost, runtimePath+"/create", create), rightsLayerAdministrator, "the administrator")
	f.exec(t, `DELETE FROM panel_settings WHERE key = ?`, settingHiddenOfferings)

	// The administrator's plan of the administrator's own customer leaves it out.
	f.exec(t, `INSERT INTO service_plans (id, name, max_domains, max_databases, max_email_accounts, disk_quota_mb, bandwidth_quota_mb) VALUES (9953, 'No JIT', 0, 0, 0, 0, 0)`)
	f.exec(t, `UPDATE subscriptions SET plan_id = 9953 WHERE id = 9803`)
	if err := saveRightsSet(ctx, db, rightsOwnerPlan, 9953, newRightsSet(false, true, permissionItemHead+rightProgramApps)); err != nil {
		t.Fatal(err)
	}
	want(f.as(t, 9704, http.MethodPost, "/api/v1/domains/9903/runtime-apps/create", create), rightsLayerSubscription, "the administrator")

	// Nothing was stored by any refusal; with every layer open it is made.
	if _, has, _ := f.panel.runtimeAppForDomain(ctx, 9902); has {
		t.Fatal("a refused create stored a program")
	}
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", create), http.StatusCreated, "")
}

// A Panel restart in the middle of a deploy: the resumed deploy rebuilds the
// spec from the same record, so the proof still follows the setting, and
// nothing is rendered again.
func TestRuntimeJITResumedDeployCarriesTheFlagToTheProof(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-20"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-20"); op.State != "succeeded" {
		t.Fatalf("deploy: %+v", op)
	}
	a, _, err := f.panel.runtimeAppForDomain(ctx, 9902)
	if err != nil {
		t.Fatal(err)
	}
	f.rt.mu.Lock()
	renders := len(f.rt.renderSpecs)
	f.rt.proofSpecs = nil
	f.rt.mu.Unlock()
	f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step) VALUES ('op-jit-21', ?, 'deploy', 'proof')`, a.ID)
	if err := f.panel.runRuntimeAppOperation(ctx, "op-jit-21"); err != nil {
		t.Fatal(err)
	}
	if op := f.waitRuntimeOperation(t, "op-jit-21"); op.State != "succeeded" {
		t.Fatalf("resumed deploy: %+v", op)
	}
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	if len(f.rt.renderSpecs) != renders || len(f.rt.proofSpecs) == 0 {
		t.Fatalf("renders %d → %d, proofs %d", renders, len(f.rt.renderSpecs), len(f.rt.proofSpecs))
	}
	for _, spec := range f.rt.proofSpecs {
		if !spec.WriteExecute {
			t.Fatalf("the resumed proof lost the setting: %+v", spec)
		}
	}
}

// Fix round 1, finding 3: the record is on, the file CelikPanel wrote leaves
// the line out, and systemd still shows the restriction: the server's owner
// put it back with their own setting. A deploy does not change that, so the
// card does not say "Applies at the next Deploy".
func TestRuntimeJITAppliedTellsTheOwnersOwnSetting(t *testing.T) {
	on := runtimeApp{Kind: siteruntime.KindProgram, Deployed: true, JIT: true}
	off := on
	off.JIT = false
	for _, c := range []struct {
		app    runtimeApp
		status *transport.RuntimeAppStatusResponse
		want   string
	}{
		{on, nil, ""},
		{on, &transport.RuntimeAppStatusResponse{}, ""},
		{on, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no", UnitWriteExecute: true}, "yes"},
		{on, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "yes"}, "no"},
		{on, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "yes", UnitWriteExecute: true}, "owner"},
		{off, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "yes"}, "yes"},
		{off, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no", UnitWriteExecute: true}, "no"},
		{runtimeApp{Kind: siteruntime.KindPython, Deployed: true}, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no"}, ""},
	} {
		if got := runtimeJITApplied(c.app, c.status); got != c.want {
			t.Fatalf("record %v, status %+v: %q, want %q", c.app.JIT, c.status, got, c.want)
		}
	}
}
