package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053 (14 December 2026, review S4): the Agent's record of a change can
// name the clean-up of an account of another subscription (one that is gone,
// or one the server still has). A customer and a reseller read only the
// changes of their own subscription's accounts, decided from the Panel's rows
// (the site accounts and the additional FTP logins); the administrator reads
// all. The clean-up itself is the Agent's and still happens.
func TestFileAccessAnswersNameOnlyTheSubscriptionsOwnAccountsToACustomerOrReseller(t *testing.T) {
	agentChanges := []transport.FileAccessChange{
		{Kind: "account", Target: "example_com", Action: "set", Detail: "group celikpanel-sites"},
		{Kind: "file", Target: fileaccess.VsftpdUserConfDir + "/example-up", Action: "create", Detail: "FTP login example-up"},
		{Kind: "account", Target: "paused_test", Action: "set", Detail: "login shell " + fileaccess.NoLoginShell},
		{Kind: "account", Target: "gone_test", Action: "remove"},
		{Kind: "view", Target: "/var/www/celikpanel/access/gone_test", Action: "remove"},
		{Kind: "file", Target: fileaccess.KeysDir + "/gone_test", Action: "remove"},
		{Kind: "service", Target: "ssh.service", Action: "reload"},
	}
	agent := &fileAccessPanelAgent{
		capabilities: []string{transport.AgentCapabilityFileAccessV1},
		preview:      &transport.ApplyFileAccessResponse{Changes: agentChanges},
		answer: transport.ApplyFileAccessResponse{Applied: true, Changes: agentChanges,
			State: transport.FileAccessStateResponse{Account: transport.FileAccessAccount{Enabled: true}}},
	}
	panel := newFileAccessPanel(t, agent)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES
			(7120, 'files-customer', 'x', 'c@example.test', 'customer'),
			(7130, 'files-reseller', 'x', 'r@example.test', 'reseller');
		INSERT INTO ftp_logins (domain_id, login, folder) VALUES (7104, 'example-up', '/uploads');`); err != nil {
		t.Fatal(err)
	}
	previous := buildCommit
	buildCommit = "file-access-test"
	t.Cleanup(func() { buildCommit = previous })
	callers := map[string]*Caller{
		"admin":    {ID: 7101, Role: roleAdmin, AccountType: core.AccountTypeAccount},
		"reseller": {ID: 7130, Role: roleReseller, AccountType: core.AccountTypeAccount},
		"customer": {ID: 7120, Role: roleCustomer, AccountType: core.AccountTypeAccount},
	}
	as := func(caller *Caller, preview bool) *httptest.ResponseRecorder {
		method := http.MethodPut
		if preview {
			method = http.MethodPost
		}
		request := httptest.NewRequest(method, "/api/v1/domains/x/access", strings.NewReader(`{"enabled":true}`))
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		response := httptest.NewRecorder()
		panel.handleDomainFileAccess(response, request, 7103, preview)
		return response
	}
	for role, caller := range callers {
		admin := role == "admin"
		before := len(agent.applied())
		for _, preview := range []bool{true, false} {
			response := as(caller, preview)
			if response.Code != http.StatusOK {
				t.Fatalf("%s (preview %v): %d %s", role, preview, response.Code, response.Body.String())
			}
			var said struct {
				Changes []fileAccessChangeView `json:"changes"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &said); err != nil {
				t.Fatalf("%s: %s %v", role, response.Body.String(), err)
			}
			var says []string
			for _, change := range said.Changes {
				says = append(says, change.Say+":"+change.Vars["name"])
			}
			want := "group:example_com ftpLogin:example-up sshReload:"
			if admin {
				want = "group:example_com ftpLogin:example-up shellClosed:paused_test accountGone:gone_test viewRemoved:gone_test keysRemoved:gone_test sshReload:"
			}
			if got := strings.Join(says, " "); got != want {
				t.Fatalf("%s (preview %v): changes %q, want %q", role, preview, got, want)
			}
			if body := response.Body.String(); !admin && (strings.Contains(body, "gone_test") || strings.Contains(body, "paused_test")) {
				t.Fatalf("%s (preview %v) reads another subscription's account: %s", role, preview, body)
			}
		}
		// The change itself reached the Agent, whoever asked: the clean-up is
		// not the screen's to skip.
		if len(agent.applied()) != before+1 {
			t.Fatalf("%s: the change did not reach the Agent", role)
		}
	}
}
