package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/serviceapps"
)

// The ready plans (migration 089, beta.8): until its first save a ready plan
// gives what the administrator offers, except a closed list, at every place
// that reads a plan. The fixture is the rights one: customer 9703
// (subscription 9802) of reseller 9702, customer 9704 (subscription 9803) of
// the administrator.

func (f rightsFixture) readyID(t *testing.T, table, name string) int {
	t.Helper()
	var id int
	if err := f.panel.db.GetDB().QueryRow(`SELECT id FROM `+table+` WHERE name = ?`, readyPlanNameHead+name).Scan(&id); err != nil {
		t.Fatalf("%s %q: %v", table, name, err)
	}
	return id
}

func (f rightsFixture) installed(items ...string) {
	f.panel.rightsInstalledOfferings = func(context.Context) ([]string, error) { return items, nil }
}

func (f rightsFixture) bindPlan(t *testing.T, userID, plan int) {
	t.Helper()
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, "/api/v1/users/"+itoa(userID)+"/plan", `{"plan_id":`+itoa(plan)+`}`), http.StatusOK, "")
}

func (f rightsFixture) bindResellerPlan(t *testing.T, plan int) {
	t.Helper()
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, "/api/v1/users/9702/rights", `{"state":"plan","plan_id":`+itoa(plan)+`,"confirm":true}`), http.StatusOK, "")
}

func (f rightsFixture) subOffers(t *testing.T, sub int, item string) bool {
	t.Helper()
	ok, err := f.panel.subscriptionOffers(context.Background(), int64(sub), item)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

const readyStarterNumbers = `"max_domains":1,"max_databases":2,"max_email_accounts":10,"disk_quota_mb":5120,"bandwidth_quota_mb":0`

// "Offered later": the plans are there before PHP; what is installed and
// offered afterwards reaches a customer on an unedited plan everywhere.
func TestReadyPlanGivesWhatIsInstalledAndOfferedLater(t *testing.T) {
	f := newRightsFixture(t)
	f.installed()
	f.bindPlan(t, authzMatrixCustomerID, f.readyID(t, "service_plans", "Starter"))
	view := func(token string) string {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/rights/catalog", nil)
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		recorder := httptest.NewRecorder()
		f.rights.ServeHTTP(recorder, request)
		wantStatus(t, recorder, http.StatusOK, "")
		return recorder.Body.String()
	}
	if body := view(f.tokens[authzMatrixCustomerID]); strings.Contains(body, "php-fpm:8.4") {
		t.Fatalf("PHP before it is installed: %s", body)
	}
	f.installed("component:php-fpm:8.4", "component:mariadb")
	logInAs, err := f.panel.sessions.CreateImpersonation(context.Background(), authzMatrixCustomerID, authzMatrixAdminID)
	if err != nil {
		t.Fatal(err)
	}
	for who, token := range map[string]string{"the customer": f.tokens[authzMatrixCustomerID], "a Log in as session": logInAs} {
		body := view(token)
		for _, want := range []string{`"id":"component:php-fpm:8.4","granted":true`, `"id":"component:mariadb","granted":true`,
			`"id":"mail","name":"Mail","granted":true`, `"id":"cron","name":"Scheduled tasks","granted":true`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %s in %s", who, want, body)
			}
		}
		for _, closed := range []string{"ssh", "vpn"} {
			if _, rest, ok := strings.Cut(body, `{"id":"`+closed+`"`); !ok || !strings.Contains(rest[:strings.Index(rest, "}")], `"granted":false`) {
				t.Errorf("%s: %s is not shown as closed in %s", who, closed, body)
			}
		}
	}
	if !f.subOffers(t, 9802, "component:php-fpm:8.4") {
		t.Fatal("the site gate refuses the version installed later")
	}
	// Hidden by the administrator afterwards, it closes here as well.
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, offeredVersionsPath, `{"offering_id":"component:php-fpm:8.4","offered":false}`), http.StatusOK, "")
	if f.subOffers(t, 9802, "component:php-fpm:8.4") {
		t.Fatal("a version the administrator does not offer reached the customer")
	}
	// A permission the administrator must offer first follows it too.
	if ok, _ := f.panel.subscriptionHasRight(context.Background(), 9802, rightNginxDirectives); ok {
		t.Fatal("own web server lines without the administrator's offer")
	}
	// The security emergency names the plan among those that offer PHP.
	sets, err := emergencyOfferingSets(context.Background(), f.panel.db.GetDB(), "php", "8.4")
	if err != nil || !slices.Contains(sets, "Plan: Ready plan: Starter") || !slices.Contains(sets, "Reseller plan: Ready plan: Reseller Pro") {
		t.Fatalf("emergency offering sets = %v, %v", sets, err)
	}
}

// Every item of the closed list is refused although the administrator offers
// it, to the customer of a ready service plan and below a ready reseller plan.
func TestReadyPlanNeverGivesTheClosedList(t *testing.T) {
	f := newRightsFixture(t)
	ctx := context.Background()
	closed := readyRuleClosedList()
	for _, want := range []string{"permission:ssh", "permission:vpn", "permission:site_proxy", "permission:python_apps",
		"permission:service_apps", "permission:program_apps", "permission:program_jit"} {
		if !slices.Contains(closed, want) {
			t.Errorf("%s is not in the closed list", want)
		}
	}
	software := 0
	for _, item := range closed {
		if !strings.HasPrefix(item, permissionItemHead) {
			software++
		}
	}
	if software != len(serviceapps.Catalog())+1 {
		t.Errorf("closed software = %d of %v", software, closed)
	}
	f.installed(append(slices.Clone(closed), "component:node:22")...)
	service, reseller := f.readyID(t, "service_plans", "Pro"), f.readyID(t, "reseller_plans", "Reseller Pro")
	// The layer itself: closed whatever the administrator offers.
	for kind, id := range map[string]int{rightsOwnerPlan: service, rightsOwnerResellerPlan: reseller} {
		set, found, err := loadRightsSet(ctx, f.panel.db.GetDB(), kind, id)
		if err != nil || !found || !set.Ready {
			t.Fatalf("%s %d = %+v, %v", kind, id, set, err)
		}
		for _, item := range closed {
			permission, isPermission := strings.CutPrefix(item, permissionItemHead)
			if (isPermission && set.permits(permission)) || (!isPermission && (set.offers(item) || set.offersAnyVersion(item))) {
				t.Errorf("%s gives %s", kind, item)
			}
		}
	}
	// The gates. The administrator offers every permission of the list but
	// the ones it must offer first, and none of the applications.
	f.bindPlan(t, 9704, service)
	f.bindResellerPlan(t, reseller)
	f.exec(t, `UPDATE subscriptions SET plan_id = NULL WHERE id = 9802`)
	f.exec(t, `DELETE FROM rights_sets WHERE owner_kind = 'subscription' AND owner_id = 9802`)
	f.setCustom(t, 9802, allOfferedRightsSet())
	for sub, layer := range map[int]string{9803: rightsLayerSubscription, 9802: rightsLayerReseller} {
		rights := mustEffective(t, f.panel, sub)
		for _, item := range closed {
			var got string
			if id, ok := strings.CutPrefix(item, permissionItemHead); ok {
				got = rights.permissionRefusal(id)
				if has, err := f.panel.subscriptionHasRight(ctx, int64(sub), id); has || err != nil {
					t.Errorf("subscription %d has %s (%v)", sub, item, err)
				}
			} else {
				got = rights.offeringRefusal(item)
				if f.subOffers(t, sub, item) {
					t.Errorf("subscription %d is offered %s", sub, item)
				}
			}
			if got != layer && got != rightsLayerAdministrator {
				t.Errorf("subscription %d, %s: refused by %q, want %q", sub, item, got, layer)
			}
		}
		for _, id := range []string{rightSSH, rightVPN, rightSiteProxy, rightPythonApps} {
			if got := rights.permissionRefusal(id); got != layer {
				t.Errorf("subscription %d, %s, which the administrator offers: refused by %q, want %q", sub, id, got, layer)
			}
		}
		if !f.subOffers(t, sub, "component:node:22") || rights.permissionRefusal(rightMail) != "" {
			t.Errorf("subscription %d lost what the plan does give", sub)
		}
	}
}

// Every permission of the product is decided for the ready plans by name. A
// permission added later is on neither list and fails here: put it on the one
// that is meant, and a refused one also in readyPlanClosedPermissions.
func TestReadyPlansDecideEveryPermission(t *testing.T) {
	given := []string{
		rightDNSEdit, rightDNSSEC, rightMail, rightDatabases, rightCron, rightFileManager,
		// Mail and backups together open the nightly and the remote mail copies.
		rightBackups, rightRemoteBackupDestinations,
		rightSSLACME, rightSSLCustom, rightSiteProtect, rightAppInstaller, rightTeamMembers, rightFileAccess,
		rightPHPSettings, rightPHPVersion, rightWordPressTools, rightMalwareScan, rightRemoteAPI,
		// Given only once the administrator offers them (optInPermissions).
		rightNginxDirectives, rightDatabaseRemote,
	}
	notGiven := []string{
		rightSSH, rightVPN, rightSiteProxy, rightPythonApps, rightServiceApps, rightProgramApps, rightProgramJIT,
	}
	decided := map[string]bool{}
	for _, list := range []struct {
		name  string
		ids   []string
		gives bool
	}{{"given", given, true}, {"not given", notGiven, false}} {
		for _, id := range list.ids {
			if _, twice := decided[id]; twice {
				t.Errorf("%s is decided twice", id)
			}
			decided[id] = list.gives
			if !slices.Contains(rightPermissionIDs, id) {
				t.Errorf("%s is on the list %q but is no permission of the product", id, list.name)
			}
			if got := (rightsSet{Ready: true}).permits(id); got != list.gives {
				t.Errorf("%s: a ready plan gives it = %v, the list %q says otherwise", id, got, list.name)
			}
		}
	}
	for _, id := range rightPermissionIDs {
		if _, ok := decided[id]; !ok {
			t.Errorf("nobody decided whether a ready plan gives %q (%s): add it to \"given\" or \"not given\" here", id, rightPermissionNames[id])
		}
	}
}

// The reseller only narrows; a ready plan below it gives no more than it has.
func TestReadyPlanBelowANarrowerReseller(t *testing.T) {
	f := newRightsFixture(t)
	f.bindPlan(t, authzMatrixCustomerID, f.readyID(t, "service_plans", "Pro"))
	f.setReseller(t, 9702, newRightsSet(false, false, "permission:mail", "component:php-fpm:8.3"))
	rights := mustEffective(t, f.panel, 9802)
	for item, want := range map[string]string{"component:php-fpm:8.3": "", "component:php-fpm:8.5": rightsLayerReseller, "component:mariadb": rightsLayerReseller} {
		if got := rights.offeringRefusal(item); got != want {
			t.Errorf("%s refused by %q, want %q", item, got, want)
		}
	}
	if rights.permissionRefusal(rightMail) != "" || rights.permissionRefusal(rightCron) != rightsLayerReseller {
		t.Error("the reseller's permissions do not narrow the ready plan")
	}
}

// The outgoing mail limits of a ready plan apply from the service plan and
// from the reseller plan, through the one chain every limit is read from.
func TestReadyPlanLimitsAreRead(t *testing.T) {
	f := newRightsFixture(t)
	ctx, db := context.Background(), f.panel.db.GetDB()
	check := func(sub int) {
		t.Helper()
		limits, err := subscriptionSettingLimits(ctx, db, sub)
		if err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]int{"mail.outgoing.mailbox": 100, "mail.outgoing.domain": 200, "mail.outgoing.subscription": 500} {
			if got := limits.ceilingValue(key); got != want {
				t.Errorf("subscription %d %s = %d, want %d", sub, key, got, want)
			}
		}
	}
	f.bindPlan(t, 9704, f.readyID(t, "service_plans", "Starter"))
	check(9803)
	f.bindResellerPlan(t, f.readyID(t, "reseller_plans", "Reseller Starter"))
	check(9802)
	numbers, err := loadSubscriptionLimits(ctx, db, 9803)
	if err != nil || numbers.Domains != 1 || numbers.Databases != 2 || numbers.Mailboxes != 10 || numbers.DiskMB != 5120 {
		t.Fatalf("numbers = %+v, %v", numbers, err)
	}
}

// planRow reads one plan as the list answers it.
func (f rightsFixture) planRow(t *testing.T, path string, id int) (string, rightsPayload) {
	t.Helper()
	recorder := f.call(t, authzMatrixAdminID, http.MethodGet, path, "")
	wantStatus(t, recorder, http.StatusOK, "")
	var answer struct {
		Plans []struct {
			ID     int           `json:"id"`
			Name   string        `json:"name"`
			Rights rightsPayload `json:"rights"`
		} `json:"plans"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	for _, plan := range answer.Plans {
		if plan.ID == id {
			return plan.Name, plan.Rights
		}
	}
	return "", rightsPayload{}
}

// The first save makes an ordinary plan with what the form showed; from then
// on it no longer follows what is installed later.
func TestReadyPlanFirstSaveMakesAnOrdinaryPlan(t *testing.T) {
	for name, rights := range map[string]string{
		"rights left out":  ``,
		"the rule is sent": `,"rights":{"ready":true,"permissions":[],"software":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newRightsFixture(t)
			f.installed("component:php-fpm:8.3", "component:php-fpm:8.5")
			id := f.readyID(t, "service_plans", "Starter")
			f.bindPlan(t, authzMatrixCustomerID, id)
			if _, payload := f.planRow(t, "/api/v1/plans", id); !payload.Ready || !slices.Equal(payload.Except, readyRuleClosedList()) || payload.AllPermissions || payload.AllSoftware {
				t.Fatalf("a ready plan reads as %+v", payload)
			}
			wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, offeredVersionsPath, `{"offering_id":"component:php-fpm:8.5","offered":false}`), http.StatusOK, "")
			recorder := f.call(t, authzMatrixAdminID, http.MethodPut, "/api/v1/plans/"+itoa(id), `{"name":"Small site",`+readyStarterNumbers+rights+`}`)
			wantStatus(t, recorder, http.StatusOK, "")
			label, payload := f.planRow(t, "/api/v1/plans", id)
			if label != "Small site" || payload.Ready || payload.AllPermissions || payload.AllSoftware || !slices.Equal(payload.Software, []string{"component:php-fpm:8.3"}) {
				t.Fatalf("after the save: %s %+v", label, payload)
			}
			if !slices.Contains(payload.Permissions, rightMail) || slices.Contains(payload.Permissions, rightSSH) || slices.Contains(payload.Permissions, rightNginxDirectives) {
				t.Fatalf("permissions after the save: %v", payload.Permissions)
			}
			f.installed("component:php-fpm:8.3", "component:php-fpm:8.4")
			if f.subOffers(t, 9802, "component:php-fpm:8.4") || !f.subOffers(t, 9802, "component:php-fpm:8.3") {
				t.Fatal("a saved plan still follows the rule")
			}
			// The mail limits stay as they were.
			if n := f.count(t, `SELECT COUNT(*) FROM setting_ceilings WHERE owner_kind = 'plan' AND owner_id = ?`, id); n != 3 {
				t.Fatalf("limits after the save = %d", n)
			}
		})
	}
}

func TestReadyPlanSavedWithChosenRights(t *testing.T) {
	f := newRightsFixture(t)
	id := f.readyID(t, "reseller_plans", "Reseller Standard")
	f.bindResellerPlan(t, id)
	body := `{"name":"Ready plan: Reseller Standard","max_customers":25,"max_domains":50,"max_databases":100,"max_email_accounts":250,"disk_quota_mb":102400,
		"rights":{"all_permissions":false,"all_software":true,"permissions":["mail","ssh"],"software":[]}}`
	// It narrows what the bound reseller has: asked first, as for any plan.
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, resellerPlansPath+"/"+itoa(id), body), http.StatusConflict, errCodePlanNarrowingConfirm)
	if _, payload := f.planRow(t, resellerPlansPath, id); !payload.Ready {
		t.Fatal("an unconfirmed save turned the rule off")
	}
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, resellerPlansPath+"/"+itoa(id), strings.Replace(body, `{"name"`, `{"confirm_narrowing":true,"name"`, 1)), http.StatusOK, "")
	_, payload := f.planRow(t, resellerPlansPath, id)
	if payload.Ready || !payload.AllSoftware || !slices.Equal(payload.Permissions, []string{"mail", "ssh"}) {
		t.Fatalf("after the save: %+v", payload)
	}
	// The rule cannot be given to another plan.
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPost, resellerPlansPath, `{"name":"Mine","max_customers":1,"max_domains":1,"max_databases":1,"max_email_accounts":1,"disk_quota_mb":1,"rights":{"ready":true}}`), http.StatusBadRequest, errCodeRightsUnknownItem)
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPost, "/api/v1/plans", `{"name":"Mine",`+readyStarterNumbers+`,"rights":{"ready":true}}`), http.StatusBadRequest, errCodeRightsUnknownItem)
}

// When the installed software cannot be read, a save would empty the plan's
// software: it is refused and nothing changes.
func TestReadyPlanSaveNeedsTheInstalledList(t *testing.T) {
	f := newRightsFixture(t)
	f.panel.rightsInstalledOfferings = func(context.Context) ([]string, error) { return nil, errors.New("agent down") }
	service, reseller := f.readyID(t, "service_plans", "Starter"), f.readyID(t, "reseller_plans", "Reseller Starter")
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, "/api/v1/plans/"+itoa(service), `{"name":"X",`+readyStarterNumbers+`}`), http.StatusServiceUnavailable, errCodeRightsInstalledUnk)
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPut, resellerPlansPath+"/"+itoa(reseller), `{"name":"X","max_customers":1,"max_domains":1,"max_databases":1,"max_email_accounts":1,"disk_quota_mb":1}`), http.StatusServiceUnavailable, errCodeRightsInstalledUnk)
	for path, id := range map[string]int{"/api/v1/plans": service, resellerPlansPath: reseller} {
		if name, payload := f.planRow(t, path, id); !strings.HasPrefix(name, readyPlanNameHead) || !payload.Ready {
			t.Fatalf("%s changed: %s %+v", path, name, payload)
		}
	}
}

// An account that leaves a ready plan keeps what it had, now as its own list.
func TestLeavingAReadyPlan(t *testing.T) {
	f := newRightsFixture(t)
	f.installed("component:php-fpm:8.3", "component:mariadb")
	f.bindPlan(t, authzMatrixCustomerID, f.readyID(t, "service_plans", "Standard"))
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodPatch, "/api/v1/subscriptions/9802/rights", `{"revoke":["permission:cron"],"grant":["permission:ssh"],"confirm":true}`), http.StatusOK, "")
	state, err := subscriptionRightsState(context.Background(), f.panel.db.GetDB(), 9802)
	if err != nil || state.State != rightsStateCustom || state.Set.Ready || state.Set.permits(rightCron) || !state.Set.permits(rightSSH) ||
		!state.Set.permits(rightMail) || state.Set.permits(rightVPN) || !slices.Equal(state.Set.softwareList(), []string{"component:mariadb", "component:php-fpm:8.3"}) {
		t.Fatalf("after one change: %+v, %v", state, err)
	}
	// A reseller whose pool alone is changed keeps its rights as they were.
	f.bindResellerPlan(t, f.readyID(t, "reseller_plans", "Reseller Standard"))
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, "/api/v1/users/9702/pool",
		`{"pool":{"max_customers":2,"max_domains":5,"max_databases":0,"max_email_accounts":0,"disk_quota_mb":0}}`), http.StatusOK, "")
	reseller, err := resellerRightsState(context.Background(), f.panel.db.GetDB(), 9702)
	if err != nil || reseller.State != rightsStateCustom || !reseller.Set.permits(rightMail) || reseller.Set.permits(rightSSH) || !reseller.Set.offers("component:php-fpm:8.3") {
		t.Fatalf("the reseller after a pool change: %+v, %v", reseller, err)
	}
}

// The list: the owner's plans first, then the ready ones by size; a ready
// plan is deleted like any other, and one in use is refused like any other.
func TestReadyPlansInTheList(t *testing.T) {
	f := newRightsFixture(t)
	createPlan(t, f.accountsFixture, authzMatrixAdminID, `{"name":"Starter",`+readyStarterNumbers+`}`)
	createPlan(t, f.accountsFixture, authzMatrixResellerID, `{"name":"Alpha","max_domains":1,"max_databases":1,"max_email_accounts":1,"disk_quota_mb":1,"bandwidth_quota_mb":0}`)
	names := func(user int, path string) []string {
		t.Helper()
		var answer struct {
			Plans []struct {
				Name string `json:"name"`
			} `json:"plans"`
		}
		recorder := f.call(t, user, http.MethodGet, path, "")
		wantStatus(t, recorder, http.StatusOK, "")
		if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, plan := range answer.Plans {
			out = append(out, plan.Name)
		}
		return out
	}
	want := []string{"Starter", "Ready plan: Starter", "Ready plan: Standard", "Ready plan: Pro", "Alpha"}
	for _, user := range []int{authzMatrixAdminID, authzMatrixResellerID} {
		if got := names(user, "/api/v1/plans"); !slices.Equal(got, want) {
			t.Fatalf("plans for %d = %v", user, got)
		}
	}
	if got := names(authzMatrixAdminID, resellerPlansPath); !slices.Equal(got, []string{"Ready plan: Reseller Starter", "Ready plan: Reseller Standard", "Ready plan: Reseller Pro"}) {
		t.Fatalf("reseller plans = %v", got)
	}
	starter := f.readyID(t, "service_plans", "Starter")
	// A reseller may put its customer on one but not change it.
	wantStatus(t, f.call(t, authzMatrixResellerID, http.MethodPut, "/api/v1/plans/"+itoa(starter), `{"name":"X",`+readyStarterNumbers+`}`), http.StatusNotFound, "")
	wantStatus(t, f.call(t, authzMatrixResellerID, http.MethodPut, "/api/v1/users/9703/plan", `{"plan_id":`+itoa(starter)+`}`), http.StatusOK, "")
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodDelete, "/api/v1/plans/"+itoa(starter), ""), http.StatusConflict, "")
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodDelete, "/api/v1/plans/"+itoa(f.readyID(t, "service_plans", "Pro")), ""), http.StatusOK, "")
	wantStatus(t, f.call(t, authzMatrixAdminID, http.MethodDelete, resellerPlansPath+"/"+itoa(f.readyID(t, "reseller_plans", "Reseller Pro")), ""), http.StatusOK, "")
	if n := f.count(t, `SELECT COUNT(*) FROM rights_sets WHERE ready_rule = 1`); n != 4 {
		t.Fatalf("rules after two deletions = %d", n)
	}
}
