package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Second review B1: CelikPanel's own PostgreSQL account (celikpanel_admin,
// made LOGIN CREATEDB CREATEROLE) can be made AFTER a site whose system
// account has that name: a server without PostgreSQL, a customer adds
// celikpanel.admin, PostgreSQL is installed later, and the site's code then
// signs in by "peer" as an account that can make and change every
// customer's database users. So the name is never a site's account,
// PostgreSQL installed or not, and the account is not made while a system
// account of that name exists.

// The panel alone: the site is refused without PostgreSQL (nothing to
// compare against, so the role check could not have caught it) and before
// anything else is read; the Agent is never asked to make it. A customer's
// answer has exactly the shape of an ordinary name refusal; the
// administrator reads the reason.
func TestPGPeerKeptNameIsNeverASitesAccountWithoutPostgreSQL(t *testing.T) {
	p, agent := nameRuleFixture(t)
	asked := 0
	withDatabaseRoles(t, func([]string) (transport.PostgreSQLRoleNamesResponse, error) {
		asked++
		return transport.PostgreSQLRoleNamesResponse{}, nil // no PostgreSQL
	})
	const kept = "celikpanel.admin"
	if services.SiteUsername(kept) != transport.DatabaseAdminAccountName || !transport.PostgreSQLRoleNameKept(services.SiteUsername(kept)) {
		t.Fatalf("%s is not the kept account", kept)
	}

	w := nameRuleCreate(t, p, nameRuleBob, 3, kept)
	nameRuleRefused(t, w, "bob's "+kept)
	customer := w.Body.String()

	w = nameRuleCreate(t, p, nameRuleAdmin, 1, kept)
	answer := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || answer.Reason != hostnameClaimAccountKept || answer.Vars["account"] != transport.DatabaseAdminAccountName ||
		!strings.Contains(answer.Error, "kept for CelikPanel's own PostgreSQL account") || !strings.Contains(answer.Error, "without a password") ||
		!strings.HasSuffix(answer.Error, "Nothing was changed. Choose another name for the site.") {
		t.Fatalf("the administrator's answer: %d %+v", w.Code, answer)
	}
	if asked != 0 {
		t.Fatalf("the PostgreSQL roles were asked %d times for the kept name", asked)
	}

	// An ordinary refusal of another name (alice holds it), with the name
	// put in its place: byte for byte the same answer.
	if w := nameRuleCreate(t, p, nameRuleAlice, 2, "victim.test"); w.Code != http.StatusOK {
		t.Fatalf("alice's own domain: %d %s", w.Code, w.Body.String())
	}
	ordinary := nameRuleCreate(t, p, nameRuleBob, 3, "victim.test")
	nameRuleRefused(t, ordinary, "bob's victim.test")
	if want := strings.ReplaceAll(ordinary.Body.String(), "victim.test", kept); customer != want {
		t.Fatalf("the customer's answer differs from an ordinary refusal:\n%s\n%s", customer, want)
	}
	if got := strings.Join(agent.createdNames(), ","); got != "victim.test" {
		t.Fatalf("sites made on the server: %s", got)
	}
	var count int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = ?`, kept).Scan(&count); err != nil || count != 0 {
		t.Fatalf("the kept name was recorded: %d %v", count, err)
	}
	// Nothing else is kept: a name next to it is an ordinary name.
	if w := nameRuleCreate(t, p, nameRuleBob, 3, "celikpanel.admins"); w.Code != http.StatusOK {
		t.Fatalf("a neighbouring name: %d %s", w.Code, w.Body.String())
	}
}

// The Agent's own refusal of the kept name reaches the person as the name
// rule's answer, and the domain is not kept.
func TestPGPeerKeptNameAgentRefusalIsTheNameRulesAnswer(t *testing.T) {
	p, agent := nameRuleFixture(t)
	// The Panel's own check already refuses the kept name, so the Agent's
	// code is seen here through another domain.
	agent.refuseCode = transport.SiteAccountNameKept
	w := nameRuleCreate(t, p, nameRuleBob, 3, "late.test")
	nameRuleRefused(t, w, "the Agent's refusal")
	if answer := decodeClaimAnswer(t, w.Body.String()); answer.Reason != "" || len(answer.Vars) != 1 {
		t.Fatalf("customer: %+v", answer)
	}
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "late.test")
	if answer := decodeClaimAnswer(t, w.Body.String()); w.Code != http.StatusConflict || answer.Reason != hostnameClaimAccountKept || answer.Vars["account"] != "late_test" {
		t.Fatalf("administrator: %d %+v", w.Code, answer)
	}
	var kept int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'late.test'`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("the refused domain was kept: %d %v", kept, err)
	}
	refusal, ok := siteAccountRoleRefusal(errors.Join(&services.SiteAccountRoleError{Kept: true}, nil), "celikpanel.admin")
	if !ok || refusal.Reason != hostnameClaimAccountKept || refusal.Other != transport.DatabaseAdminAccountName || refusal.Holder != "" {
		t.Fatalf("refusal = %+v %v", refusal, ok)
	}
	for _, admin := range []bool{false, true} {
		reason, message, vars := hostnameClaimMessage(refusal, admin)
		if admin != (reason == hostnameClaimAccountKept) || admin != strings.Contains(message, "celikpanel_admin") || admin != (vars["account"] != "") {
			t.Fatalf("admin=%v: %q %q %v", admin, reason, message, vars)
		}
	}
}

// The provisioning's refusal: the administrator reads which site and what to
// do, on the press and on the engine's card; nothing is recorded; the
// automatic path asks once, says why in its log line and does not ask again.
func TestPGPeerKeptNameProvisioningRefusalReachesTheAdministrator(t *testing.T) {
	agent := &databaseAdminAccountAgent{nameTaken: true, services: []core.Service{{Name: "postgresql.service", Version: "17", Status: "running"}}}
	panel, database := newDatabaseAdminAccountFixture(t, agent)
	saved := claimSystemAccountExists
	claimSystemAccountExists = func(name string) bool { return name == transport.DatabaseAdminAccountName }
	t.Cleanup(func() { claimSystemAccountExists = saved })
	db := database.GetDB()
	if _, err := db.Exec(`INSERT INTO domains (subscription_id, name) VALUES (?, 'celikpanel.admin')`, adminAccountSubscriptionID); err != nil {
		t.Fatal(err)
	}
	// Autodiscovery claims the engine and asks once; the refusal does not
	// fail it.
	if err := panel.ensureInstalledDBServers(context.Background(), adminAccountSubscriptionID); err != nil {
		t.Fatal(err)
	}
	servers, err := repositories.NewPostgresDatabaseServerRepository(db).ListByType(context.Background(), adminAccountSubscriptionID, "postgresql")
	if err != nil || len(servers) != 1 || len(agent.provisioned) != 1 {
		t.Fatalf("servers %d (%v), asked %d", len(servers), err, len(agent.provisioned))
	}
	serverID := int64(servers[0].ID)

	request := adminAccountRequest(http.MethodPost, "/api/v1/database-servers/"+strconv.FormatInt(serverID, 10)+"/admin-account")
	response := httptest.NewRecorder()
	panel.handleProvisionDatabaseAdminAccount(response, request)
	var body apiErrorBody
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusConflict || body.Code != errCodeDatabaseAdminAccountNameTaken || body.Reason != "site" ||
		body.Vars["domain"] != "celikpanel.admin" || body.Vars["account"] != transport.DatabaseAdminAccountName {
		t.Fatalf("the press: %d %+v", response.Code, body)
	}
	for _, want := range []string{"is the system account of the site celikpanel.admin", "without a password", "hosted databases and sites keep running",
		"The server's administrator acts: take a backup of celikpanel.admin, remove it, and add it again under another name; then press the button again."} {
		if !strings.Contains(body.Error, want) {
			t.Fatalf("the press does not say %q: %s", want, body.Error)
		}
	}
	server, err := repositories.NewPostgresDatabaseServerRepository(db).GetByID(context.Background(), int(serverID))
	if err != nil || server.AdminUsername != "" || server.AdminPasswordEncrypted != "" {
		t.Fatalf("a refused account was recorded: %+v %v", server, err)
	}

	// The engine's card: the listing says why, for the administrator.
	list := httptest.NewRecorder()
	panel.handleListDatabaseServers(list, adminAccountRequest(http.MethodGet, "/api/v1/database-servers"))
	var entries []struct {
		ID    int    `json:"id"`
		Taken bool   `json:"admin_account_name_taken"`
		Site  string `json:"admin_account_name_site"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &entries); err != nil {
		t.Fatalf("%v: %s", err, list.Body.String())
	}
	found := false
	for _, entry := range entries {
		if entry.ID == int(serverID) {
			found = entry.Taken && entry.Site == "celikpanel.admin"
		}
	}
	if !found {
		t.Fatalf("the card does not say why: %s", list.Body.String())
	}

	// The automatic path: asked once, the reason in its error (the log
	// line), and a listing does not ask again.
	asked := len(agent.provisioned)
	err = panel.provisionDatabaseAdminAccountsFor(context.Background(), adminAccountSubscriptionID, []string{"postgresql"})
	if err == nil || !strings.Contains(err.Error(), "the site celikpanel.admin") || len(agent.provisioned) != asked+1 {
		t.Fatalf("autodiscovery: %v (asked %d)", err, len(agent.provisioned)-asked)
	}
	for attempt := 0; attempt < 3; attempt++ {
		if err := panel.ensureInstalledDBServers(context.Background(), adminAccountSubscriptionID); err != nil {
			t.Fatal(err)
		}
	}
	if len(agent.provisioned) != asked+1 {
		t.Fatalf("the engine was asked again by listings: %d", len(agent.provisioned)-asked)
	}

	// A system account that is no site's: the server's owner acts.
	if _, err := db.Exec(`DELETE FROM domains WHERE name = 'celikpanel.admin'`); err != nil {
		t.Fatal(err)
	}
	reason, message, vars := panel.databaseAdminAccountNameTakenText(context.Background())
	if reason != "" || vars["domain"] != "" || !strings.Contains(message, "not a site's") || !strings.Contains(message, "server's owner removes that system account") {
		t.Fatalf("no site: %q %q %v", reason, message, vars)
	}
}
