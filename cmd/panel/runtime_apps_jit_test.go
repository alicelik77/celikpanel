package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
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
	// Settings have their own words too (fix round 2): the record is off and
	// stays off; the other settings can be saved with the box left as it was.
	settings := wantJITRefusalReason(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":true}`), "jit_settings_not_granted")
	if !strings.Contains(settings.Error, "The other settings can be saved with the box left as it was.") || strings.Contains(settings.Error, "deploy") {
		t.Fatalf("the settings refusal gives the deploy's next action: %s", settings.Error)
	}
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

	// Fix round 2, F3: true for every state, not only for a running program.
	if body := wantJITRefusal(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-02b"}`)); !strings.Contains(body.Error, "A program that is running keeps running.") ||
		strings.Contains(body.Error, "as it is meanwhile") {
		t.Fatalf("the deploy refusal promises a running program: %s", body.Error)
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
// before the summary named the setting (alpha.158 and alpha.159), its lists
// written out as they were.
func alpha158ProgramDigest() string {
	l := siteruntime.DefaultLimits(siteruntime.KindProgram)
	parts := []string{"program", fmt.Sprint(sitesandbox.Generation), fmt.Sprint(l.MemoryMB, l.CPUPercent, l.Tasks),
		"any_code,own_folder,loopback_port,own_outbound",
		"other_sites,panel_files,privileges,mail_ports,metadata,other_ports,system_interpreters",
		"https_only,outbound_open",
		"outbound_abuse,mail_apis,cpu_memory_share,reduced_level,customer_code"}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

// alpha159PythonDigest is the digest Python apps were offered with in
// alpha.159, with or without source builds, its lists written out.
func alpha159PythonDigest(sourceBuilds bool) string {
	l := siteruntime.DefaultLimits(siteruntime.KindPython)
	remains := "outbound_abuse,mail_apis,cpu_memory_share,reduced_level,customer_code,pypi_third_party,interpreter_exec"
	if sourceBuilds {
		remains += ",source_builds"
	}
	parts := []string{"python", fmt.Sprint(sitesandbox.Generation), fmt.Sprint(l.MemoryMB, l.CPUPercent, l.Tasks),
		"any_code,own_folder,loopback_port,own_outbound,pypi_packages",
		"other_sites,panel_files,privileges,mail_ports,metadata,other_ports",
		"https_only,outbound_open", remains}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

// Round 5 (the risk summary says only what is enforced): every offer made
// on alpha.159 is stale after the update, uploaded programs and Python apps
// with and without source builds, so the administrator's notice
// (runtime.admin.offerStale, shown for each kind with offer_stale) asks for
// each again; offering again opens it.
func TestRuntimeEveryAlpha159OfferIsAskedAgain(t *testing.T) {
	f := newRuntimeFixture(t)
	f.rt.mu.Lock()
	f.rt.pyReady = true
	f.rt.mu.Unlock()
	f.offerRuntime(t, "")
	stale := func(sourceBuilds bool) []runtimeAdminEntry {
		t.Helper()
		if f.offerPython(t, sourceBuilds).StatusCode != http.StatusOK {
			t.Fatal("the Python offer")
		}
		f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id = ?`, alpha158ProgramDigest(), siteruntime.OfferingProgram)
		f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id LIKE 'component:python:%'`, alpha159PythonDigest(sourceBuilds))
		var admin struct {
			Kinds []runtimeAdminEntry `json:"kinds"`
		}
		rec := f.as(t, 9701, http.MethodGet, runtimeAppsAdminPath, "")
		if err := json.Unmarshal(rec.Body.Bytes(), &admin); err != nil {
			t.Fatal(err)
		}
		return admin.Kinds
	}
	for _, sourceBuilds := range []bool{false, true} {
		kinds := stale(sourceBuilds)
		if len(kinds) != 2 || kinds[0].Kind != "program" || kinds[1].Kind != "python" {
			t.Fatalf("kinds: %+v", kinds)
		}
		for _, k := range kinds {
			if !k.Offered || !k.OfferStale {
				t.Errorf("source builds %v: the %s offer of alpha.159 is not asked again: offered %v, stale %v", sourceBuilds, k.Kind, k.Offered, k.OfferStale)
			}
		}
		if f.offerRuntime(t, "").StatusCode != http.StatusOK {
			t.Fatal("the program's re-offer")
		}
	}
}

// Round 6 (the review's finding 3): a Python offer made on alpha.159 with
// source builds stays stale (never open), but its entry shows source builds
// as chosen, so the catalog's box starts ticked; offering again as shown
// keeps source builds. An offer made without them shows them not chosen.
func TestRuntimeAlpha159SourceBuildOfferIsStaleAndKeepsTheChoice(t *testing.T) {
	if !slices.Contains(runtimeEarlierSourceBuildDigests, alpha159PythonDigest(true)) || slices.Contains(runtimeEarlierSourceBuildDigests, alpha159PythonDigest(false)) {
		t.Fatalf("the earlier source-build digests are not alpha.159's: %v", runtimeEarlierSourceBuildDigests)
	}
	f := newRuntimeFixture(t)
	f.rt.mu.Lock()
	f.rt.pyReady = true
	f.rt.mu.Unlock()
	python := func() runtimeAdminEntry {
		t.Helper()
		var admin struct {
			Kinds []runtimeAdminEntry `json:"kinds"`
		}
		rec := f.as(t, 9701, http.MethodGet, runtimeAppsAdminPath, "")
		if err := json.Unmarshal(rec.Body.Bytes(), &admin); err != nil {
			t.Fatal(err)
		}
		for _, k := range admin.Kinds {
			if k.Kind == "python" {
				return k
			}
		}
		t.Fatalf("no Python entry: %s", rec.Body.String())
		return runtimeAdminEntry{}
	}
	offering := func() runtimeOffering {
		t.Helper()
		offerings, err := f.panel.loadRuntimeOfferings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for id, o := range offerings {
			if strings.HasPrefix(id, "component:python:") {
				return o
			}
		}
		t.Fatal("no Python offering")
		return runtimeOffering{}
	}
	for _, sourceBuilds := range []bool{false, true} {
		if f.offerPython(t, sourceBuilds).StatusCode != http.StatusOK {
			t.Fatal("the Python offer")
		}
		f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id LIKE 'component:python:%'`, alpha159PythonDigest(sourceBuilds))
		e := python()
		if !e.Offered || !e.OfferStale || e.SourceBuilds != sourceBuilds || e.Python == nil || e.Python.SourceBuilds != sourceBuilds {
			t.Fatalf("source builds %v: the stale entry does not show the choice: %+v", sourceBuilds, e)
		}
		if o := offering(); runtimeOfferOpen(o) || runtimeOfferSourceBuilds(o) || (runtimeApp{Kind: siteruntime.KindPython, Entry: "main:app"}).spec(o, true).Python.SourceBuilds {
			t.Fatalf("source builds %v: the alpha.159 offer was read as open or as allowing source builds: %+v", sourceBuilds, o)
		}
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", pythonCreate), http.StatusConflict, errCodeNotOffered)
		// Offered again as the screen shows it: the box as it starts, the
		// digest of the summary that box selects.
		digest := e.RiskDigest
		if e.SourceBuilds {
			digest = e.RiskDigestSourceBuilds
		}
		body := fmt.Sprintf(`{"risk_digest":%q,"source_builds":%v}`, digest, e.SourceBuilds)
		wantStatus(t, f.as(t, 9701, http.MethodPost, runtimeAppsAdminPath+"/python/offer", body), http.StatusOK, "")
		if o := offering(); !runtimeOfferOpen(o) || runtimeOfferSourceBuilds(o) != sourceBuilds {
			t.Fatalf("source builds %v: offering again as shown did not keep the choice: %+v", sourceBuilds, o)
		}
		if e := python(); e.OfferStale || e.SourceBuilds != sourceBuilds {
			t.Fatalf("source builds %v: the entry after offering again: %+v", sourceBuilds, e)
		}
	}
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

// The lab of 6 Dec 2026 (its D1): after the update the administrator's offer
// is stale until he offers again. The server keeps what runs: Start, Stop and
// Restart of a deployed program go on, while Deploy and Settings are refused
// with the existing reason. The view lets the card name who acts: the
// server-wide offer is refused at the administrator's layer (the
// administrator, also for a reseller's customer), and a plan that leaves
// uploaded programs out is refused at its own layer, naming its grantor.
func TestRuntimeStaleOfferKeepsStartAndTheViewTellsWhoActs(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	f.create(t)
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-stale-1"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-stale-1"); op.State != "succeeded" {
		t.Fatalf("deploy: %+v", op)
	}
	f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id = ?`, alpha158ProgramDigest(), siteruntime.OfferingProgram)
	v := f.view(t, 9703)
	if v.App == nil || !containsString(v.App.States, "not_offered") {
		t.Fatalf("a stale offer is not the not_offered state: %+v", v.App)
	}
	if k := v.Kinds[0]; k.Kind != "program" || k.Offered || k.RefusedBy != rightsLayerAdministrator || k.Grantor != "the administrator" {
		t.Fatalf("the stale offer is not told as the administrator's (a reseller's customer): %+v", k)
	}
	for _, action := range []string{"stop", "start", "restart"} {
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/control", `{"action":"`+action+`"}`), http.StatusOK, "")
	}
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-stale-2"}`), http.StatusConflict, errCodeNotOffered)
	wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","health_path":"/up"}`), http.StatusConflict, errCodeNotOffered)

	// Offered again; then the reseller's plan for this subscription leaves
	// uploaded programs out: its grantor acts, and Start still goes on.
	if f.offerRuntime(t, "").StatusCode != http.StatusOK {
		t.Fatal("the re-offer")
	}
	if err := saveRightsSet(context.Background(), f.panel.db.GetDB(), rightsOwnerSubscription, 9802, newRightsSet(false, true)); err != nil {
		t.Fatal(err)
	}
	v = f.view(t, 9703)
	if v.App == nil || !containsString(v.App.States, "not_offered") {
		t.Fatalf("a plan without uploaded programs is not the not_offered state: %+v", v.App)
	}
	if k := v.Kinds[0]; k.RefusedBy != rightsLayerSubscription || k.Grantor != "your provider (matrix-reseller)" {
		t.Fatalf("the plan's grantor is not named: %+v", k)
	}
	for _, action := range []string{"stop", "start", "restart"} {
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/control", `{"action":"`+action+`"}`), http.StatusOK, "")
	}
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-stale-3"}`), http.StatusForbidden, errCodeRightNotGranted)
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
	wantJITRefusalReason(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","args":["-x"],"jit":true}`), "jit_settings_not_granted")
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
		// Fix round 2, F4: the record is off, the file CelikPanel wrote has
		// the line, and systemd shows none: the owner's own setting turned
		// it off; a deploy with the setting off would not apply, it would
		// fail its proof.
		{off, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no", UnitDeniesWriteExecute: true}, "owner_off"},
		{off, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no"}, "no"},
		{on, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no", UnitDeniesWriteExecute: true}, "yes"},
		{runtimeApp{Kind: siteruntime.KindPython, Deployed: true}, &transport.RuntimeAppStatusResponse{MemoryDenyWriteExecute: "no"}, ""},
	} {
		if got := runtimeJITApplied(c.app, c.status); got != c.want {
			t.Fatalf("record %v, status %+v: %q, want %q", c.app.JIT, c.status, got, c.want)
		}
	}
}

// runtimeCallsSince lists the fake server's mutating calls made after the
// first n calls.
func runtimeCallsSince(f runtimeFixture, n int) []string {
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	var out []string
	for _, c := range f.rt.calls[n:] {
		if c == "render" || strings.HasPrefix(c, "control:") || c == "remove" || c == "site" {
			out = append(out, c)
		}
	}
	return out
}

func runtimeCallCount(f runtimeFixture) int {
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	return len(f.rt.calls)
}

func wantJITOperationRefusal(t *testing.T, op runtimeAppOperation, grantor string) {
	t.Helper()
	if op.State != "failed" || op.Reason != "jit_not_granted" || op.Class != transport.RuntimeAppPrerequisite || op.Step != "validate" ||
		!strings.Contains(op.Message, "Ask "+grantor+" ") || !strings.Contains(op.Message, "A program that is running keeps running.") {
		t.Fatalf("the operation's own gate did not refuse with the grantor %q: %+v", grantor, op)
	}
}

// Fix round 2, F1: the deploy now checks the permission against the record
// it renders, and a late settings save can no longer write the setting
// (nothing is written, and the operation's own gate refuses with nothing
// rendered or stopped).
func TestRuntimeJITStaleSaveWritesNothingAndTheOperationChecksTheRecordItRenders(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	t.Cleanup(func() { runtimeSettingsBeforeWrite, runtimeDeployAfterJITCheck = nil, nil })
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	closeJIT(t, f)

	interleaved := false
	runtimeSettingsBeforeWrite = func() {
		runtimeSettingsBeforeWrite = nil
		interleaved = true
		wantStatus(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":false}`), http.StatusOK, "")
		wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-30"}`), http.StatusAccepted, "")
		if op := f.waitRuntimeOperation(t, "op-jit-30"); op.State != "succeeded" {
			t.Fatalf("deploy with the setting cleared: %+v", op)
		}
	}
	stale := f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","args":["-v"],"jit":true}`)
	if !interleaved {
		t.Fatal("the save did not reach its write")
	}
	wantStatus(t, stale, http.StatusConflict, errCodeRuntimeApp)
	if !strings.Contains(stale.Body.String(), `"reason":"settings_changed"`) || !strings.Contains(stale.Body.String(), "Nothing was saved") ||
		strings.Contains(stale.Body.String(), "Refresh") {
		t.Fatalf("the stale save was not refused as changed meanwhile: %s", stale.Body.String())
	}
	a, _, err := f.panel.runtimeAppForDomain(ctx, 9902)
	if err != nil {
		t.Fatal(err)
	}
	if a.JIT || len(a.Args) != 0 {
		t.Fatalf("the stale save wrote the record: %+v", a)
	}
	f.rt.mu.Lock()
	for _, spec := range f.rt.renderSpecs {
		if spec.WriteExecute {
			f.rt.mu.Unlock()
			t.Fatal("a render left the line out although the right is closed")
		}
	}
	renders := len(f.rt.renderSpecs)
	f.rt.mu.Unlock()

	runtimeDeployAfterJITCheck = func() {
		runtimeDeployAfterJITCheck = nil
		f.exec(t, `UPDATE runtime_apps SET jit = 1 WHERE id = ?`, a.ID)
	}
	before := runtimeCallCount(f)
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-31"}`), http.StatusAccepted, "")
	wantJITOperationRefusal(t, f.waitRuntimeOperation(t, "op-jit-31"), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the refused operation changed the server: %v", calls)
	}
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	if len(f.rt.renderSpecs) != renders || !f.rt.units[a.ID].Active {
		t.Fatalf("the refused operation rendered (%d → %d) or stopped the program (%+v)", renders, len(f.rt.renderSpecs), f.rt.units[a.ID])
	}
}

// A Panel restart in the middle of a deploy, after the right was closed: an
// operation resumed at validate (nothing rendered yet) is refused by its own
// gate; one resumed after the render (restart) is not checked for the right
// again, because the record cannot change while the operation runs and the
// check passed at validate on that same record; a refusal there would leave
// a stopped program. The resume at the render itself is in
// TestRuntimeJITResumeAtTheRenderAfterTheRightClosedRendersWithTheSetting.
func TestRuntimeJITResumeBeforeTheRenderIsRefusedAndAfterItIsNot(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":true}`), http.StatusCreated, "")
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-40"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-40"); op.State != "succeeded" {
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

	before := runtimeCallCount(f)
	f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step) VALUES ('op-jit-41', ?, 'deploy', 'validate')`, a.ID)
	if err := f.panel.runRuntimeAppOperation(ctx, "op-jit-41"); err != nil {
		t.Fatal(err)
	}
	wantJITOperationRefusal(t, f.waitRuntimeOperation(t, "op-jit-41"), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the refused resume changed the server: %v", calls)
	}

	f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step) VALUES ('op-jit-42', ?, 'deploy', 'restart')`, a.ID)
	if err := f.panel.runRuntimeAppOperation(ctx, "op-jit-42"); err != nil {
		t.Fatal(err)
	}
	if op := f.waitRuntimeOperation(t, "op-jit-42"); op.State != "succeeded" {
		t.Fatalf("a resume after the render was refused: %+v", op)
	}
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	if len(f.rt.renderSpecs) != renders || len(f.rt.proofSpecs) == 0 || !f.rt.proofSpecs[len(f.rt.proofSpecs)-1].WriteExecute {
		t.Fatalf("renders %d → %d, proofs %+v", renders, len(f.rt.renderSpecs), f.rt.proofSpecs)
	}
}

// Fix round 2, F2, and fix round 3: an administrator acting on a customer's
// program is not limited by plans, as for every other permission: with the
// permission hidden server-wide the customer cannot turn the setting on, the
// administrator can, and the audit names the administrator. The deploy
// handler and the operation's own gate decide alike (runtimeJITDeployRight),
// so the administrator's deploy of that program passes the gate and
// renders the unit without the line, while the customer's deploy of the
// same program is refused by the handler.
func TestRuntimeJITAdministratorActingIsNotLimitedByPlans(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	ctx := context.Background()
	f.create(t)
	f.exec(t, `INSERT INTO panel_settings(key, value) VALUES(?, ?)`, settingHiddenOfferings, `["permission:program_jit"]`)
	wantJITRefusalReason(t, f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":true}`), "jit_settings_not_granted")
	wantStatus(t, f.as(t, 9701, http.MethodPut, runtimePath+"/settings", `{"entry":"server","jit":true}`), http.StatusOK, "")
	if a, _, _ := f.panel.runtimeAppForDomain(ctx, 9902); !a.JIT {
		t.Fatal("the administrator's setting was not stored")
	}
	var user int
	var details string
	if err := f.panel.db.GetDB().QueryRow(`SELECT COALESCE(user_id, 0), COALESCE(details, '') FROM audit_logs WHERE action = 'runtime.settings' ORDER BY id DESC LIMIT 1`).Scan(&user, &details); err != nil {
		t.Fatal(err)
	}
	if user != 9701 || !strings.Contains(details, `"jit_changed":true`) {
		t.Fatalf("the audit does not name the administrator's change: user %d, %s", user, details)
	}
	// The customer's plan leaves the permission out as well.
	closeJIT(t, f)
	before := runtimeCallCount(f)
	wantJITRefusal(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-49"}`))
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the customer's refused deploy changed the server: %v", calls)
	}
	if _, err := f.panel.runtimeAppOperationByID(ctx, "op-jit-49"); err == nil {
		t.Fatal("the customer's refused deploy recorded an operation")
	}
	wantStatus(t, f.as(t, 9701, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-jit-50"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-jit-50"); op.State != "succeeded" {
		t.Fatalf("the administrator's deploy was refused: %+v", op)
	}
	f.rt.mu.Lock()
	defer f.rt.mu.Unlock()
	if n := len(f.rt.renderSpecs); n == 0 || !f.rt.renderSpecs[n-1].WriteExecute {
		t.Fatalf("the administrator's deploy did not render the unit without the line: %+v", f.rt.renderSpecs)
	}
}

// Fix round 3: the operation's gate reads the operation's recorded actor and
// that account's role at gate time. An operation recorded for the customer,
// or for an account that is no longer an administrator, is limited by the
// subscription's rights; one recorded for an administrator is not.
func TestRuntimeJITOperationGateReadsTheRecordedActorsRoleNow(t *testing.T) {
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
		(9761, 'matrix-admin-two', 'x', 'matrix-admin-two@example.test', 'admin', NULL, 'active')`)
	resume := func(id string, actor any) runtimeAppOperation {
		t.Helper()
		f.exec(t, `INSERT INTO runtime_app_operations (id, app_id, kind, step, actor_id) VALUES (?, ?, 'deploy', 'validate', ?)`, id, a.ID, actor)
		if err := f.panel.runRuntimeAppOperation(ctx, id); err != nil {
			t.Fatal(err)
		}
		return f.waitRuntimeOperation(t, id)
	}
	before := runtimeCallCount(f)
	wantJITOperationRefusal(t, resume("op-jit-60", 9703), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the customer's refused operation changed the server: %v", calls)
	}
	if op := resume("op-jit-61", 9761); op.State != "succeeded" {
		t.Fatalf("an operation recorded for an administrator was refused: %+v", op)
	}
	f.exec(t, `UPDATE users SET role = 'customer' WHERE id = 9761`)
	before = runtimeCallCount(f)
	wantJITOperationRefusal(t, resume("op-jit-62", 9761), "your provider (matrix-reseller)")
	if calls := runtimeCallsSince(f, before); len(calls) != 0 {
		t.Fatalf("the refused operation of a former administrator changed the server: %v", calls)
	}
	wantJITOperationRefusal(t, resume("op-jit-63", 9799), "your provider (matrix-reseller)")
}

// A body whose "jit" is a string or a number is refused with the screen's
// ordinary "bad request" answer, and nothing changes.
func TestRuntimeJITBodyWithAStringOrANumberIsABadRequest(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	f.create(t)
	for _, body := range []string{`{"entry":"server","args":["-v"],"jit":"1"}`, `{"entry":"server","args":["-v"],"jit":1}`, `{"entry":"server","args":["-v"],"jit":"true"}`} {
		rec := f.as(t, 9703, http.MethodPut, runtimePath+"/settings", body)
		wantStatus(t, rec, http.StatusBadRequest, "")
		if !strings.Contains(rec.Body.String(), "invalid request body") {
			t.Fatalf("%s: not the ordinary bad request answer: %s", body, rec.Body.String())
		}
		a, _, err := f.panel.runtimeAppForDomain(context.Background(), 9902)
		if err != nil {
			t.Fatal(err)
		}
		if a.JIT || len(a.Args) != 2 {
			t.Fatalf("%s changed the record: %+v", body, a)
		}
	}
	rec := f.as(t, 9703, http.MethodPost, runtimePath+"/create", `{"kind":"program","entry":"server","jit":1}`)
	wantStatus(t, rec, http.StatusBadRequest, "")
}
