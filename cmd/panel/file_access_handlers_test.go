package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

type fileAccessPanelAgent struct {
	verifiedAPTAgentRPCFixture

	mu           sync.Mutex
	capabilities []string
	enabled      bool
	// alpha.118: the jail tools the host lacks; sshOn: the account has SSH.
	jailMissing []string
	sshOn       bool
	// startDir is the start folder the Agent reports (13 December 2026: the
	// screen's only source of it).
	startDir string
	// ftpConfig is the FTP card's state of vsftpd.conf before a save.
	ftpConfig string
	answer    transport.ApplyFileAccessResponse
	// preview, when set, is the review's answer.
	preview  *transport.ApplyFileAccessResponse
	applies  []transport.ApplyFileAccessRequest
	previews []transport.FileAccessPreviewRequest
}

func (a *fileAccessPanelAgent) Version(_ *transport.Empty, response *transport.AgentVersionResponse) error {
	response.Capabilities = append([]string(nil), a.capabilities...)
	return nil
}

func (a *fileAccessPanelAgent) FileAccessStateV1(request *transport.FileAccessStateRequest, response *transport.FileAccessStateResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	response.Account = transport.FileAccessAccount{Username: request.Site.Username, Exists: true, HomeMatches: true, Enabled: a.enabled, SSH: a.sshOn,
		StartDir: a.startDir, ChrootDir: "/var/www/celikpanel/access/" + request.Site.Username}
	response.Server = transport.FileAccessServer{SSHDPresent: true, SSHPorts: []int{2222}, FTPCertificate: transport.FileAccessCertMailHost, FTPCertificateName: "mail.example.com",
		JailChecked: true, JailMissing: a.jailMissing, FTPConfig: a.ftpConfig}
	return nil
}

func (a *fileAccessPanelAgent) FileAccessPreviewV1(request *transport.FileAccessPreviewRequest, response *transport.ApplyFileAccessResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.previews = append(a.previews, *request)
	if a.preview != nil {
		*response = *a.preview
		return nil
	}
	*response = transport.ApplyFileAccessResponse{Changes: []transport.FileAccessChange{{Kind: "file", Target: "x", Action: "create"}}}
	return nil
}

func (a *fileAccessPanelAgent) ApplyFileAccessV1(request *transport.ApplyFileAccessRequest, response *transport.ApplyFileAccessResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.applies = append(a.applies, *request)
	*response = a.answer
	return nil
}

func (a *fileAccessPanelAgent) GetAccessLogs(request transport.GetLogsRequest, response *transport.GetLogsResponse) error {
	*response = transport.GetLogsResponse{Success: true, Lines: []string{"GET / 200"}, Total: 1}
	return nil
}

func (a *fileAccessPanelAgent) applied() []transport.ApplyFileAccessRequest {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]transport.ApplyFileAccessRequest(nil), a.applies...)
}

func newFileAccessPanel(t *testing.T, agent *fileAccessPanelAgent) *Panel {
	t.Helper()
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(database.Close)
	if _, err := database.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role)
		VALUES (7101, 'files-admin', 'x', 'files-admin@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name, status)
		VALUES (7102, 7101, 'Files', 'active'), (7110, 7101, 'Suspended', 'suspended');
		INSERT INTO domains (id, subscription_id, name, status) VALUES
			(7103, 7102, 'example.com', 'active'),
			(7104, 7102, 'shop.example.com', 'active'),
			(7105, 7102, 'dns-only.test', 'active'),
			(7111, 7110, 'paused.test', 'active');
		INSERT INTO sites (id, domain_id, document_root, project_type) VALUES
			(7201, 7103, '/var/www/celikpanel/sites/example.com/public_html', 'php'),
			(7202, 7104, '/var/www/celikpanel/sites/shop.example.com/public_html', 'static'),
			(7203, 7105, '', 'dnsonly'),
			(7211, 7111, '/var/www/celikpanel/sites/paused.test/public_html', 'php');
	`); err != nil {
		t.Fatalf("seed fixture: %v", err)
	}
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), nil
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &Panel{db: database, pkgFamilyVal: "apt", agentClient: transport.NewReconnectingClientWithContextConnector(client, connector)}
}

func fileAccessRequest(panel *Panel, method string, domainID int, preview bool, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/v1/domains/x/access", strings.NewReader(body))
	request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: 7101, Role: roleAdmin, AccountType: core.AccountTypeAccount}))
	response := httptest.NewRecorder()
	panel.handleDomainFileAccess(response, request, domainID, preview)
	return response
}

func decodeCode(t *testing.T, response *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", response.Body.String(), err)
	}
	return body
}

func TestFileAccessEnableSendsTheSiteAccountAndReconcilesTheSubscription(t *testing.T) {
	agent := &fileAccessPanelAgent{
		capabilities: []string{transport.AgentCapabilityFileAccessV1},
		answer:       transport.ApplyFileAccessResponse{Applied: true, State: transport.FileAccessStateResponse{Account: transport.FileAccessAccount{Enabled: true}}},
	}
	panel := newFileAccessPanel(t, agent)
	previous := buildCommit
	buildCommit = "file-access-test"
	t.Cleanup(func() { buildCommit = previous })

	response := fileAccessRequest(panel, http.MethodPut, 7103, false, `{"enabled":true,"ssh":true,"password":"Correct horse battery"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	calls := agent.applied()
	if len(calls) != 1 {
		t.Fatalf("applies %+v", calls)
	}
	call := calls[0]
	if call.ExpectedBuildCommit != "file-access-test" || call.Site.Username != "example_com" || call.Site.SubscriptionID != 7102 ||
		call.Site.DomainID != 7103 || !call.Enabled || !call.SSH || call.Password != "Correct horse battery" {
		t.Fatalf("apply %+v", call)
	}
	// The subscription's other site is reconciled; the DNS-only domain has
	// no account and the other subscription is never named.
	if len(call.Reconcile) != 1 || call.Reconcile[0].Username != "shop_example_com" || call.Reconcile[0].DomainID != 7104 {
		t.Fatalf("reconcile %+v", call.Reconcile)
	}
	if strings.Contains(response.Body.String(), "Correct horse") {
		t.Fatal("the password came back")
	}
	var action string
	if err := panel.db.GetDB().QueryRow(`SELECT action FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&action); err != nil || action != "file_access.enable" {
		t.Fatalf("audit %q %v", action, err)
	}
	var details string
	_ = panel.db.GetDB().QueryRow(`SELECT COALESCE(details, '') FROM audit_logs ORDER BY id DESC LIMIT 1`).Scan(&details)
	if strings.Contains(details, "Correct horse") {
		t.Fatal("the audit trail carries the password")
	}
}

func TestFileAccessGetShowsConnectionByTheCertificateName(t *testing.T) {
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}, startDir: "/example.com"}
	panel := newFileAccessPanel(t, agent)
	response := fileAccessRequest(panel, http.MethodGet, 7103, false, "")
	var view fileAccessView
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if !view.Available || view.State == nil || view.Connection.FTPHost != "mail.example.com" || view.Connection.SFTPHost != "example.com" ||
		view.Connection.SFTPPort != 2222 || view.Connection.StartDir != "/example.com" || view.Connection.Username != "example_com" ||
		!view.Rights.FileAccess {
		t.Fatalf("view %+v (%s)", view, response.Body.String())
	}
}

// The start folder is the Agent's own answer (13 December 2026,
// docs/FILE-ACCESS-VIEW.md): the Panel never builds it from the site's
// number, and it sends the domain's name so the Agent can name the folder.
func TestFileAccessStartFolderComesFromTheAgent(t *testing.T) {
	// An Agent that reports none: the Panel shows none rather than guessing.
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}}
	panel := newFileAccessPanel(t, agent)
	var view fileAccessView
	if err := json.Unmarshal(fileAccessRequest(panel, http.MethodGet, 7103, false, "").Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Connection.StartDir != "" {
		t.Fatalf("start folder %q without the Agent's answer", view.Connection.StartDir)
	}
	// What the Panel sends names the domain.
	agent.answer = transport.ApplyFileAccessResponse{Applied: true, State: transport.FileAccessStateResponse{Account: transport.FileAccessAccount{Enabled: true}}}
	previous := buildCommit
	buildCommit = "file-access-test"
	t.Cleanup(func() { buildCommit = previous })
	if response := fileAccessRequest(panel, http.MethodPut, 7103, false, `{"enabled":true,"password":"Correct horse battery"}`); response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	applies := agent.applied()
	if len(applies) != 1 || applies[0].Site.Domain != "example.com" {
		t.Fatalf("apply %+v", applies)
	}
	for _, other := range applies[0].Reconcile {
		if other.Domain == "" {
			t.Fatalf("reconcile without the domain: %+v", other)
		}
	}
}

func TestFileAccessRefusals(t *testing.T) {
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}}
	panel := newFileAccessPanel(t, agent)
	cases := []struct {
		name     string
		domainID int
		body     string
		status   int
		code     string
	}{
		{"suspended subscription", 7111, `{"enabled":true}`, http.StatusConflict, errCodeFileAccessSubscriptionInactive},
		{"dns-only domain", 7105, `{"enabled":true}`, http.StatusConflict, errCodeFileAccessUnavailable},
		{"short password", 7103, `{"enabled":true,"password":"short"}`, http.StatusBadRequest, errCodePasswordWeak},
		{"bad key", 7103, `{"enabled":true,"add_keys":["not a key"]}`, http.StatusBadRequest, errCodeFileAccessInvalid},
		{"password while off", 7103, `{"enabled":false,"password":"Long enough pw"}`, http.StatusBadRequest, errCodeFileAccessInvalid},
		{"unknown field", 7103, `{"enabled":true,"shell":"/bin/sh"}`, http.StatusBadRequest, errCodeFileAccessInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := fileAccessRequest(panel, http.MethodPut, c.domainID, false, c.body)
			if response.Code != c.status || decodeCode(t, response).Code != c.code {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
		})
	}
	if len(agent.applied()) != 0 {
		t.Fatalf("a refused change reached the Agent: %+v", agent.applied())
	}
	// Closing access stays possible on a suspended subscription.
	agent.answer = transport.ApplyFileAccessResponse{Applied: true}
	if response := fileAccessRequest(panel, http.MethodPut, 7111, false, `{"enabled":false}`); response.Code != http.StatusOK {
		t.Fatalf("disable on suspended: %d %s", response.Code, response.Body.String())
	}
}

func TestFileAccessOldAgentIsAnUpgradeNotARefusal(t *testing.T) {
	agent := &fileAccessPanelAgent{}
	panel := newFileAccessPanel(t, agent)
	response := fileAccessRequest(panel, http.MethodPut, 7103, false, `{"enabled":true}`)
	if response.Code != http.StatusConflict || decodeCode(t, response).Code != errCodeFileAccessAgentUpgrade {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	get := fileAccessRequest(panel, http.MethodGet, 7103, false, "")
	var view fileAccessView
	if err := json.Unmarshal(get.Body.Bytes(), &view); err != nil || view.StateError != "agent_upgrade_required" || view.State != nil {
		t.Fatalf("view %+v %v", view, err)
	}
}

func TestFileAccessAgentRefusalIsCoded(t *testing.T) {
	agent := &fileAccessPanelAgent{
		capabilities: []string{transport.AgentCapabilityFileAccessV1},
		answer:       transport.ApplyFileAccessResponse{Refusal: transport.FileAccessRefusedSSHDOwner, Detail: "kept"},
	}
	panel := newFileAccessPanel(t, agent)
	response := fileAccessRequest(panel, http.MethodPut, 7103, false, `{"enabled":true}`)
	body := decodeCode(t, response)
	if response.Code != http.StatusConflict || body.Code != errCodeFileAccessRefused || body.Reason != transport.FileAccessRefusedSSHDOwner {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestFileAccessPreviewNeverCarriesThePassword(t *testing.T) {
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}}
	panel := newFileAccessPanel(t, agent)
	response := fileAccessRequest(panel, http.MethodPost, 7103, true, `{"enabled":true,"password":"Correct horse battery"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	agent.mu.Lock()
	defer agent.mu.Unlock()
	if len(agent.previews) != 1 || agent.previews[0].Change.Password != "" || len(agent.applies) != 0 {
		t.Fatalf("previews %+v applies %+v", agent.previews, agent.applies)
	}
}

func TestFileAccessRoutesAreOwnerOnly(t *testing.T) {
	for _, path := range []string{"/api/v1/domains/5/access", "/api/v1/domains/5/access/preview"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		match, ok := matchDomainSubroute(request)
		if !ok || !strings.HasPrefix(match.kind, "file-access") {
			t.Fatalf("%s: %+v %v", path, match, ok)
		}
		for _, method := range match.methods {
			if _, mapped := teamMemberDomainRequirementFor(match.kind, method); mapped {
				t.Fatalf("%s %s is open to additional users", method, path)
			}
		}
	}
}

// alpha.127: a plan or suspension notice opens the subscription account's
// rights for the administrator or reseller who manages it; the account
// itself, and anyone else, is never told an owner.
func TestFileAccessNamesTheOwnerOnlyToWhoManagesIt(t *testing.T) {
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}}
	panel := newFileAccessPanel(t, agent)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (7120, 'files-customer', 'x', 'c@example.test', 'customer');
		UPDATE subscriptions SET owner_id = 7120 WHERE id = 7102;`); err != nil {
		t.Fatal(err)
	}
	owner := func(caller *Caller) string {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/domains/x/access", nil)
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		response := httptest.NewRecorder()
		panel.handleDomainFileAccess(response, request, 7103, false)
		var view fileAccessView
		if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
			t.Fatal(err)
		}
		return view.Owner
	}
	if got := owner(&Caller{ID: 7101, Role: roleAdmin, AccountType: core.AccountTypeAccount}); got != "files-customer" {
		t.Fatalf("administrator: owner = %q", got)
	}
	if got := owner(&Caller{ID: 7120, Role: roleCustomer, AccountType: core.AccountTypeAccount}); got != "" {
		t.Fatalf("the account itself: owner = %q", got)
	}
}

// Review B-S4 (14 December 2026): the site's hosting settings and its logs
// name the folder and the log file on the server to the administrator only;
// everyone else gets the document root as the site's logins see it.
func TestHostingAndLogsAnswersNameServerPathsOnlyToTheAdministrator(t *testing.T) {
	agent := &fileAccessPanelAgent{capabilities: []string{transport.AgentCapabilityFileAccessV1}}
	panel := newFileAccessPanel(t, agent)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES
			(7120, 'files-customer', 'x', 'c@example.test', 'customer'),
			(7130, 'files-reseller', 'x', 'r@example.test', 'reseller');`); err != nil {
		t.Fatal(err)
	}
	for role, caller := range map[string]*Caller{
		"admin":    {ID: 7101, Role: roleAdmin, AccountType: core.AccountTypeAccount},
		"reseller": {ID: 7130, Role: roleReseller, AccountType: core.AccountTypeAccount},
		"customer": {ID: 7120, Role: roleCustomer, AccountType: core.AccountTypeAccount},
	} {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/domains/x/hosting", nil)
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		response := httptest.NewRecorder()
		panel.handleDomainHosting(response, request, 7103)
		var hosting hostingSettings
		if err := json.Unmarshal(response.Body.Bytes(), &hosting); err != nil || response.Code != http.StatusOK {
			t.Fatalf("%s: hosting %d %s %v", role, response.Code, response.Body.String(), err)
		}
		want := "/example.com/public_html"
		if role == "admin" {
			want = "/var/www/celikpanel/sites/example.com/public_html"
		}
		if hosting.DocumentRoot != want {
			t.Fatalf("%s: document root %q, want %q", role, hosting.DocumentRoot, want)
		}
		logs := httptest.NewRequest(http.MethodGet, "/api/v1/domains/x/logs/access", nil)
		logs = logs.WithContext(context.WithValue(logs.Context(), callerKey, caller))
		logged := httptest.NewRecorder()
		panel.handleGetLogs(logged, logs, 7103, "access")
		if logged.Code != http.StatusOK || strings.Contains(logged.Body.String(), "/var/log") != (role == "admin") {
			t.Fatalf("%s: logs %d %s", role, logged.Code, logged.Body.String())
		}
	}
	for _, c := range []struct{ host, want string }{
		{"/var/www/celikpanel/sites/example.com/public_html", "/example.com/public_html"},
		{"/var/www/celikpanel/sites/example.com", "/example.com"},
		{"/var/www/celikpanel/sites/example.com/../shop.example.com/public_html", ""},
		{"/var/www/celikpanel/sites/example.comx/public_html", ""},
		{"/srv/other", ""},
		{"", ""},
	} {
		if got := siteFolderAsLoginsSee("example.com", c.host); got != c.want {
			t.Fatalf("siteFolderAsLoginsSee(%q) = %q, want %q", c.host, got, c.want)
		}
	}
}

// Reviews A-M1 and B-S4 (14 December 2026): a customer's and a reseller's
// file access answers (the read, the review, the change and its refusal)
// carry no server path, no unit name and none of the Agent's English words;
// each change carries its sentence. The administrator gets everything.
func TestFileAccessAnswersCarryNoServerWordsForACustomerOrReseller(t *testing.T) {
	const root = "/var/www/celikpanel/access/example_com"
	agentChanges := []transport.FileAccessChange{
		{Kind: "file", Target: "/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf", Action: "update"},
		{Kind: "view", Target: root, Action: "create", Detail: "bind /var/www/celikpanel/sites/example.com via celikpanel-files-example_com.service"},
		{Kind: "account", Target: "example_com", Action: "set", Detail: "login shell /usr/sbin/nologin"},
		{Kind: "jail", Target: root, Action: "keep", Detail: "not on this server: nano, vim"},
		{Kind: "service", Target: "ssh.service", Action: "reload"},
	}
	wantSay := []string{"sftpOpen", "viewMade", "shellClosed", "jailMissing", "sshReload"}
	agent := &fileAccessPanelAgent{
		capabilities: []string{transport.AgentCapabilityFileAccessV1},
		preview:      &transport.ApplyFileAccessResponse{Changes: agentChanges, Detail: "planned in " + root, State: transport.FileAccessStateResponse{Error: "read " + root}},
	}
	panel := newFileAccessPanel(t, agent)
	if _, err := panel.db.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES
			(7120, 'files-customer', 'x', 'c@example.test', 'customer'),
			(7130, 'files-reseller', 'x', 'r@example.test', 'reseller');`); err != nil {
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
	serverWords := []string{"/var/www", "/etc/", "/usr/", "celikpanel-files-", ".service", "planned in", "read /"}
	as := func(caller *Caller, method string, preview bool, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, "/api/v1/domains/x/access", strings.NewReader(body))
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		response := httptest.NewRecorder()
		panel.handleDomainFileAccess(response, request, 7103, preview)
		return response
	}
	for role, caller := range callers {
		admin := role == "admin"
		answers := map[string]string{}
		answers["read"] = as(caller, http.MethodGet, false, "").Body.String()
		review := as(caller, http.MethodPost, true, `{"enabled":true}`)
		answers["review"] = review.Body.String()
		agent.answer = transport.ApplyFileAccessResponse{Applied: true, Changes: agentChanges,
			State: transport.FileAccessStateResponse{Account: transport.FileAccessAccount{Enabled: true, ChrootDir: root}}}
		answers["change"] = as(caller, http.MethodPut, false, `{"enabled":true}`).Body.String()
		agent.answer = transport.ApplyFileAccessResponse{Refusal: transport.FileAccessRefusedChrootUnsafe,
			Detail: "/var/www is writable by others, so OpenSSH and vsftpd cannot close accounts into " + root}
		refused := as(caller, http.MethodPut, false, `{"enabled":true}`)
		answers["refusal"] = refused.Body.String()
		if body := decodeCode(t, refused); refused.Code != http.StatusConflict || body.Code != errCodeFileAccessRefused || body.Reason != transport.FileAccessRefusedChrootUnsafe {
			t.Fatalf("%s: refusal %d %s", role, refused.Code, refused.Body.String())
		}
		// D-053 (S3): new sign-ins closed, an open session not ended. Not a
		// refusal: the answer says which closing applies and the state as it
		// is on the server; only the administrator reads the Agent's words.
		agent.answer = transport.ApplyFileAccessResponse{Incomplete: transport.FileAccessIncompleteSessionsOpen,
			IncompleteClosed: transport.FileAccessClosedSignIn, Changes: agentChanges,
			Detail: "an open sign-in session of the account could not be ended: process 4242 in " + root,
			State:  transport.FileAccessStateResponse{Account: transport.FileAccessAccount{Closing: transport.FileAccessClosedSignIn}}}
		incomplete := as(caller, http.MethodPut, false, `{"enabled":false}`)
		answers["incomplete"] = incomplete.Body.String()
		var said struct {
			Success          bool   `json:"success"`
			Incomplete       string `json:"incomplete"`
			IncompleteClosed string `json:"incomplete_closed"`
			Detail           string `json:"detail"`
			State            struct {
				Account struct {
					Closing string `json:"closing"`
				} `json:"account"`
			} `json:"state"`
		}
		if err := json.Unmarshal(incomplete.Body.Bytes(), &said); err != nil || incomplete.Code != http.StatusOK || said.Success ||
			said.Incomplete != "sessions_open" || said.IncompleteClosed != "sign_in" || said.State.Account.Closing != "sign_in" ||
			(said.Detail != "") != admin {
			t.Fatalf("%s: incomplete %d %s %v", role, incomplete.Code, incomplete.Body.String(), err)
		}
		for name, text := range answers {
			for _, word := range serverWords {
				if !admin && strings.Contains(text, word) {
					t.Fatalf("%s's %s answer carries %q: %s", role, name, word, text)
				}
			}
		}
		if admin && (!strings.Contains(answers["read"], root) || !strings.Contains(answers["review"], "planned in "+root) ||
			!strings.Contains(answers["refusal"], "writable by others") || !strings.Contains(answers["change"], "celikpanel-files-example_com.service")) {
			t.Fatalf("the administrator must keep the server's words: %v", answers)
		}
		// Every change carries its sentence, for every caller.
		var reviewed struct {
			Changes []fileAccessChangeView `json:"changes"`
		}
		if err := json.Unmarshal(review.Body.Bytes(), &reviewed); err != nil || len(reviewed.Changes) != len(wantSay) {
			t.Fatalf("%s: review %s %v", role, review.Body.String(), err)
		}
		for i, change := range reviewed.Changes {
			if change.Say != wantSay[i] || (change.Target != "") == !admin {
				t.Fatalf("%s: change %d %+v, want %s", role, i, change, wantSay[i])
			}
		}
		if reviewed.Changes[3].Vars["names"] != "nano, vim" || reviewed.Changes[2].Vars["name"] != "example_com" {
			t.Fatalf("%s: sentence values %+v", role, reviewed.Changes)
		}
	}
}
