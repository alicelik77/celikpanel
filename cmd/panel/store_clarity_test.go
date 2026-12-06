package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Clarity corrections after alpha.160 (6 Dec 2026): what the server answers
// so the screens can say it once, in the interface's language.
// alpha.160 sonrası açıklık düzeltmeleri: ekranların bir kez ve arayüzün
// dilinde söyleyebilmesi için sunucunun yanıtı.

// B7: the Python line is worded by the screens from the server's code; the
// Agent's English detail is no longer the only reason the Panel passes on.
func TestPythonViewPassesTheReasonCode(t *testing.T) {
	limits := siteruntime.DefaultLimits(siteruntime.KindPython)
	cases := []struct {
		name string
		py   *transport.RuntimePythonResponse
		want string
	}{
		{"no answer", nil, siteruntime.PythonWhyUnread},
		{"the Agent could not read", &transport.RuntimePythonResponse{Error: "probe failed"}, siteruntime.PythonWhyUnread},
		{"an earlier Agent without a code", &transport.RuntimePythonResponse{Detail: "Python 3 is not installed"}, siteruntime.PythonWhyUnread},
		{"no venv module", &transport.RuntimePythonResponse{Minor: "3.12", Expected: "3.12", Code: siteruntime.PythonWhyVenv}, siteruntime.PythonWhyVenv},
		{"another Python", &transport.RuntimePythonResponse{Minor: "3.13", Expected: "3.12", Code: siteruntime.PythonWhyOther}, siteruntime.PythonWhyOther},
		{"ready", &transport.RuntimePythonResponse{Minor: "3.12", Expected: "3.12", Ready: true}, ""},
	}
	for _, c := range cases {
		v := pythonView(c.py, limits, false)
		if v.Code != c.want {
			t.Errorf("%s: code %q, want %q", c.name, v.Code, c.want)
		}
		if c.py != nil && v.Expected != c.py.Expected {
			t.Errorf("%s: expected %q not passed on", c.name, v.Expected)
		}
	}
	raw, err := json.Marshal(pythonView(&transport.RuntimePythonResponse{Minor: "3.12", Code: siteruntime.PythonWhyVenv}, limits, false))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"code":"venv_module"`) {
		t.Fatalf("the view does not carry the code: %s", raw)
	}
}

// C10 (the lab's D2): Save while the kind is not offered on the server. Only
// the administrator acts, so the answer carries no "See my plan" action and
// no "choose one that is offered", and names the kind's item so the screen
// says its name in the interface's language. A plan's own refusal keeps its
// action.
func TestRuntimeSaveWhileNotOfferedOnTheServerNamesOnlyTheAdministrator(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	f.create(t)
	f.exec(t, `UPDATE runtime_offerings SET risk_digest = ? WHERE offering_id = ?`, alpha158ProgramDigest(), siteruntime.OfferingProgram)
	rec := f.as(t, 9703, http.MethodPut, runtimePath+"/settings", `{"entry":"server","health_path":"/up"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != errCodeNotOffered || body.Reason != notOfferedOnServer {
		t.Fatalf("code %q reason %q, want %q %q", body.Code, body.Reason, errCodeNotOffered, notOfferedOnServer)
	}
	if body.Action != "" {
		t.Fatalf("the administrator's refusal carries an action for the customer: %q", body.Action)
	}
	if body.Vars["item"] != siteruntime.OfferingProgram || body.Vars["name"] != "uploaded programs" {
		t.Fatalf("vars: %+v", body.Vars)
	}
	if strings.Contains(body.Error, "Choose one") || !strings.Contains(body.Error, "Only the server's administrator") {
		t.Fatalf("the sentence: %q", body.Error)
	}

	// Another layer keeps the plan's way: "choose one" and its page.
	recorder := httptest.NewRecorder()
	writeNotOffered(recorder, &effectiveRights{}, "php:8.3", "PHP 8.3", rightsLayerSubscription)
	var plan apiErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	if plan.Action != myPlanPagePath || plan.Reason != rightsLayerSubscription {
		t.Fatalf("a plan's refusal lost its action: %+v", plan)
	}
}
