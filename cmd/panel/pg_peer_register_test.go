package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Review S3 (pg_peer_names.go, pgNamesInCreation): an account-level
// PostgreSQL user is checked and made by the panel alone, outside the Agent's
// lock. The register of names being made keeps it apart from a new site of
// the same account name, in both orders, and is emptied on every return.

// pgNamesInCreationHeld counts the names in the register now.
func pgNamesInCreationHeld() int {
	pgNamesInCreation.Lock()
	defer pgNamesInCreation.Unlock()
	return len(pgNamesInCreation.sites) + len(pgNamesInCreation.users)
}

func requirePGNamesInCreationEmpty(t *testing.T, after string) {
	t.Helper()
	if held := pgNamesInCreationHeld(); held != 0 {
		t.Fatalf("after %s the register still holds %d name(s): %v %v", after, held, pgNamesInCreation.sites, pgNamesInCreation.users)
	}
}

// The register itself: each side refuses the other side's name, the same
// name twice on one side is neither refused nor a deadlock, and a release
// takes the name out once however often it is called.
func TestPGNamesInCreationRegister(t *testing.T) {
	requirePGNamesInCreationEmpty(t, "the start")
	siteOne, free := beginNewSiteAccount("shop_com_main_user")
	if !free {
		t.Fatal("a free name was refused")
	}
	siteTwo, free := beginNewSiteAccount("shop_com_main_user")
	if !free {
		t.Fatal("the same name twice on the site side was refused")
	}
	if _, free := beginNewPGUserName("shop_com_main_user"); free {
		t.Fatal("a user was let in while a site of that account was being made")
	}
	if release, free := beginNewPGUserName("other_name"); !free {
		t.Fatal("an unrelated user name was refused")
	} else {
		release()
	}
	siteOne()
	siteOne() // once only
	if _, free := beginNewPGUserName("shop_com_main_user"); free {
		t.Fatal("one release let the user in while the second site still runs")
	}
	siteTwo()
	user, free := beginNewPGUserName("shop_com_main_user")
	if !free {
		t.Fatal("the name was not freed")
	}
	again, free := beginNewPGUserName("shop_com_main_user")
	if !free {
		t.Fatal("the same name twice on the user side was refused")
	}
	if _, free := beginNewSiteAccount("shop_com_main_user"); free {
		t.Fatal("a site was let in while a user of that name was being made")
	}
	user()
	again()
	requirePGNamesInCreationEmpty(t, "every release")
}

// pgRegisterV2Fixture: the account-level users' fixture with its engine a
// PostgreSQL of this machine (subscription 9201, so a name "x" is s9201_x).
func pgRegisterV2Fixture(t *testing.T) databaseV2SecurityFixture {
	t.Helper()
	fixture := newDatabaseV2SecurityFixture(t)
	if _, err := fixture.sql.Exec(`UPDATE database_servers SET type_id = (SELECT id FROM database_server_types WHERE name = 'postgresql'), port = 5432 WHERE id = ?`, dbSecurityServer); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func pgRegisterV2User(fixture databaseV2SecurityFixture, name string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	fixture.panel.handleCreateDatabaseV2User(w, fixture.requestAsOwner(http.MethodPost,
		fmt.Sprintf(`/api/v1/database-servers/%d/users`, dbSecurityServer), `{"username":"`+name+`","password":"New-secret-pass-1"}`))
	return w
}

// blockingUserDriver holds CreateUser until the test lets it go.
type blockingUserDriver struct {
	*recordingDatabaseDriver
	entered, hold chan struct{}
}

func (d *blockingUserDriver) CreateUser(username, password string) error {
	d.entered <- struct{}{}
	<-d.hold
	return d.recordingDatabaseDriver.CreateUser(username, password)
}

// Site first: while a site of the account s9201_race_test is being made,
// an account-level user of that name is answered "try again in a moment"
// and the engine is not reached; once the site exists, the name is refused
// as a system account's.
func TestPGNamesSiteBeingMadeHoldsOffAUserOfItsAccountName(t *testing.T) {
	p, agent := nameRuleFixture(t)
	fixture := pgRegisterV2Fixture(t)
	driver := useRecordingDatabaseDriver(t)
	// Second review m7: first paused inside the name check (its last read,
	// the PostgreSQL roles: the seam the name check already has), before the
	// site's record is written; the register holds the name there too.
	roleEntered, roleHold := make(chan struct{}), make(chan struct{})
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		roleEntered <- struct{}{}
		<-roleHold
		return transport.PostgreSQLRoleNamesResponse{}, nil
	})
	early := make(chan *httptest.ResponseRecorder)
	go func() { early <- nameRuleCreate(t, p, nameRuleAdmin, 1, "s9201-early.test") }()
	<-roleEntered
	var recorded int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 's9201-early.test'`).Scan(&recorded); err != nil || recorded != 0 {
		t.Fatalf("the pause is not before the record's write: %d %v", recorded, err)
	}
	if w := pgRegisterV2User(fixture, "early_test"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeDatabaseUserNameBusy) {
		t.Fatalf("the user while the site's name is checked: %d %s", w.Code, w.Body.String())
	}
	if driver.factoryCalls != 0 || driver.createUserCalls != 0 {
		t.Fatalf("the engine was reached: %v", driver.events)
	}
	close(roleHold)
	if site := <-early; site.Code != http.StatusOK {
		t.Fatalf("the site: %d %s", site.Code, site.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "the early site was made")
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{}, nil
	})

	// Then paused in the Agent's creation, after the record is written.
	agent.entered, agent.hold = make(chan struct{}), make(chan struct{})
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- nameRuleCreate(t, p, nameRuleAdmin, 1, "s9201-race.test") }()
	<-agent.entered

	w := pgRegisterV2User(fixture, "race_test")
	var answer apiErrorBody
	_ = json.Unmarshal(w.Body.Bytes(), &answer)
	if w.Code != http.StatusConflict || answer.Code != errCodeDatabaseUserNameBusy || answer.Reason != "" ||
		!strings.Contains(answer.Error, "Try again in a moment") || strings.Contains(answer.Error, "site") {
		t.Fatalf("the user while the site is made: %d %s", w.Code, w.Body.String())
	}
	if driver.factoryCalls != 0 || driver.createUserCalls != 0 {
		t.Fatalf("the engine was reached: %v", driver.events)
	}
	close(agent.hold)
	if site := <-done; site.Code != http.StatusOK {
		t.Fatalf("the site: %d %s", site.Code, site.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "the site was made")
	// The site's account now exists on the server: refused as such.
	saved := claimSystemAccountExists
	claimSystemAccountExists = func(name string) bool { return name == "s9201_race_test" }
	t.Cleanup(func() { claimSystemAccountExists = saved })
	if w := pgRegisterV2User(fixture, "race_test"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeDatabaseUserNameReserved) {
		t.Fatalf("the user after the site: %d %s", w.Code, w.Body.String())
	}
	if driver.createUserCalls != 0 {
		t.Fatalf("the engine made the user: %v", driver.events)
	}
	requirePGNamesInCreationEmpty(t, "a refused user")
}

// User first: while an account-level user s9201_race_test is being made, a
// site whose account is that name is answered "try again in a moment" (the
// customer reads nothing of the user) and nothing is made; once the user
// exists, the Agent's read finds it and the site is refused.
func TestPGNamesUserBeingMadeHoldsOffASiteOfThatAccountName(t *testing.T) {
	p, agent := nameRuleFixture(t)
	fixture := pgRegisterV2Fixture(t)
	recording := useRecordingDatabaseDriver(t)
	driver := &blockingUserDriver{recordingDatabaseDriver: recording, entered: make(chan struct{}), hold: make(chan struct{})}
	previous := newDatabaseDriver
	newDatabaseDriver = func(services.DriverConfig) (services.DatabaseDriver, error) { return driver, nil }
	t.Cleanup(func() { newDatabaseDriver = previous })
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- pgRegisterV2User(fixture, "race_test") }()
	<-driver.entered

	w := nameRuleCreate(t, p, nameRuleAdmin, 1, "s9201-race.test")
	answer := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseNameBusy+"_admin" || answer.Vars["account"] != "s9201_race_test" ||
		!strings.Contains(answer.Error, "Try again in a moment") {
		t.Fatalf("administrator: %d %+v", w.Code, answer)
	}
	w = nameRuleCreate(t, p, nameRuleBob, 3, "s9201-race.test")
	answer = decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseNameBusy || len(answer.Vars) != 1 ||
		strings.Contains(w.Body.String(), "s9201_race_test") || strings.Contains(w.Body.String(), "PostgreSQL") || !strings.Contains(answer.Error, "Try again in a moment") {
		t.Fatalf("customer: %d %s", w.Code, w.Body.String())
	}
	if names := agent.createdNames(); len(names) != 0 {
		t.Fatalf("sites made while the user was being made: %v", names)
	}
	close(driver.hold)
	if user := <-done; user.Code >= 300 || recording.createUserCalls != 1 {
		t.Fatalf("the user: %d %s", user.Code, user.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "the user was made")
	withDatabaseRoles(t, func(names []string) (transport.PostgreSQLRoleNamesResponse, error) {
		return transport.PostgreSQLRoleNamesResponse{Installed: true, Found: []transport.PostgreSQLRoleNameFound{{Name: names[0], Cluster: "PostgreSQL 17/main", Login: true}}}, nil
	})
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "s9201-race.test")
	if answer := decodeClaimAnswer(t, w.Body.String()); w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseRole {
		t.Fatalf("the site after the user: %d %+v", w.Code, answer)
	}
	requirePGNamesInCreationEmpty(t, "a refused site")
}

// Every return takes the name out again: refusals before and after the
// Agent, an engine error, a made site and a made user; the import too.
func TestPGNamesInCreationIsReleasedOnEveryReturn(t *testing.T) {
	p, agent := nameRuleFixture(t)
	saved := claimSystemAccountExists
	t.Cleanup(func() { claimSystemAccountExists = saved })
	claimSystemAccountExists = func(name string) bool { return name == "taken_test" }
	for _, tc := range []struct {
		what   string
		domain string
		setup  func()
		code   int
	}{
		{"the one name rule's refusal", "taken.test", func() {}, http.StatusConflict},
		{"the Agent's refusal", "late.test", func() { agent.refuseCode = transport.SiteAccountDatabaseRole }, http.StatusConflict},
		{"a made site", "made.test", func() { agent.refuseCode = "" }, http.StatusOK},
	} {
		tc.setup()
		if w := nameRuleCreate(t, p, nameRuleBob, 3, tc.domain); w.Code != tc.code {
			t.Fatalf("%s: %d %s", tc.what, w.Code, w.Body.String())
		}
		requirePGNamesInCreationEmpty(t, tc.what)
	}

	fixture := pgRegisterV2Fixture(t)
	driver := useRecordingDatabaseDriver(t)
	if _, err := fixture.sql.Exec(`INSERT INTO database_users (id, server_id, subscription_id, username, password) VALUES (9620, 9301, 9202, 's9201_recorded', 'x')`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		what  string
		name  string
		setup func()
		ok    bool
	}{
		{"a name another record has", "recorded", func() {}, false},
		{"an engine error", "engine_err", func() { driver.createUserErr = errors.New("connection refused") }, false},
		{"a made user", "made_user", func() { driver.createUserErr = nil }, true},
	} {
		tc.setup()
		if w := pgRegisterV2User(fixture, tc.name); (w.Code < 300) != tc.ok {
			t.Fatalf("%s: %d %s", tc.what, w.Code, w.Body.String())
		}
		requirePGNamesInCreationEmpty(t, tc.what)
	}
	// A database with a new user: refused by the engine before the user,
	// and made.
	driver.createDatabaseErr = errors.New("disk full")
	w := httptest.NewRecorder()
	fixture.panel.handleCreateDatabaseV2(w, fixture.request(`{"database_name":"shop","new_username":"shopper","new_password":"New-clear-secret1"}`))
	if w.Code < 400 {
		t.Fatalf("an engine refusal: %d %s", w.Code, w.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "a database the engine refused")
	driver.createDatabaseErr = nil
	w = httptest.NewRecorder()
	fixture.panel.handleCreateDatabaseV2(w, fixture.request(`{"database_name":"shop","new_username":"shopper","new_password":"New-clear-secret1"}`))
	if w.Code >= 300 {
		t.Fatalf("a made database: %d %s", w.Code, w.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "a made database and user")
	// The database with a new user is held off like the user alone.
	release, _ := beginNewSiteAccount("s9201_held")
	w = httptest.NewRecorder()
	fixture.panel.handleCreateDatabaseV2(w, fixture.request(`{"database_name":"other","new_username":"held","new_password":"New-clear-secret1"}`))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeDatabaseUserNameBusy) {
		t.Fatalf("a database with a held user name: %d %s", w.Code, w.Body.String())
	}
	release()
	requirePGNamesInCreationEmpty(t, "a held database user")
}

// Second review m2: the site's hold is taken after the caller's access
// check. A customer who may not add a domain to a subscription reads the
// access refusal and never puts a name in the register (before, the hold
// came first: while a user of that name was being made the answer was
// "try again in a moment", and a name could be kept busy by requests the
// caller was not allowed to make).
func TestPGNamesHoldIsTakenAfterTheAccessCheck(t *testing.T) {
	p, agent := nameRuleFixture(t)
	release, free := beginNewPGUserName("held_name_test")
	if !free {
		t.Fatal("the user name could not be put in the register")
	}
	// bob asks under alice's subscription: the access refusal, not "busy".
	if w := nameRuleCreate(t, p, nameRuleBob, 2, "held-name.test"); w.Code != http.StatusForbidden {
		t.Fatalf("a subscription bob may not use: %d %s", w.Code, w.Body.String())
	}
	// A customer with no subscription names none: the hold comes after
	// that answer too (the held user name would otherwise answer "busy").
	nobody := &Caller{ID: 99, Role: roleCustomer}
	if w := nameRuleCreate(t, p, nobody, 0, "held-name.test"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeNoSubscription) {
		t.Fatalf("a customer with no subscription: %d %s", w.Code, w.Body.String())
	}
	pgNamesInCreation.Lock()
	sites := len(pgNamesInCreation.sites)
	pgNamesInCreation.Unlock()
	if sites != 0 {
		t.Fatal("a refused caller holds a site name")
	}
	// The allowed caller still meets the register.
	if w := nameRuleCreate(t, p, nameRuleBob, 3, "held-name.test"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "HOSTNAME_NOT_AVAILABLE") {
		t.Fatalf("bob's own subscription while the user is made: %d %s", w.Code, w.Body.String())
	}
	release()
	requirePGNamesInCreationEmpty(t, "the access refusal")
	if names := agent.createdNames(); len(names) != 0 {
		t.Fatalf("sites made: %v", names)
	}
}

// The cPanel import puts its site's account in the register like Add domain.
func TestPGNamesImportIsHeldOffAndReleases(t *testing.T) {
	panel, agent, userID, subscriptionID, _ := newRequestIdentityHostingFixture(t)
	agent.preview = set2Preview()
	handler := requestIdentityRoutesMux(panel)
	apply := func() *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"path":"%s","subscription_id":%d,"domain":"imported.example","do_files":true}`, set2ImportedPath, subscriptionID)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, requestIdentityTestRequest("/api/v1/import/cpanel/apply", body, "", &Caller{ID: userID, Role: roleAdmin}))
		return w
	}
	release, _ := beginNewPGUserName("imported_example")
	w := apply()
	answer := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimDatabaseNameBusy+"_admin" {
		t.Fatalf("an import while a user of its account is made: %d %s", w.Code, w.Body.String())
	}
	release()
	requirePGNamesInCreationEmpty(t, "a held import")
	// This fixture's Agent stops the import at its next step (an error
	// after the name went in): the name is out again.
	if w := apply(); w.Code != http.StatusInternalServerError {
		t.Fatalf("the import's next step: %d %s", w.Code, w.Body.String())
	}
	requirePGNamesInCreationEmpty(t, "an import that failed after the name went in")
}
