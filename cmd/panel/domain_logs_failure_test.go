package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// domainLogsFailingAgent fails every log read and clearing with a line
// that names this server's files, the way the Agent's own errors can.
type domainLogsFailingAgent struct {
	verifiedAPTAgentRPCFixture
	clearRPCError bool
}

const domainLogsAgentLine = "open /var/log/nginx/example.com-error.log: permission denied"

func (a *domainLogsFailingAgent) GetErrorLogs(_ transport.GetLogsRequest, response *transport.GetLogsResponse) error {
	response.Error = domainLogsAgentLine
	return nil
}

func (a *domainLogsFailingAgent) ClearLogs(_ transport.ClearLogsRequest, response *transport.ClearLogsResponse) error {
	if a.clearRPCError {
		return errors.New("truncate /var/log/nginx/example.com-error.log: input/output error")
	}
	response.Error = domainLogsAgentLine
	return nil
}

// 14 December 2026 (the planner's leftover b): a log that could not be read
// or cleared answers the screen's code, whose sentence says who acts; the
// Agent's own line, which names this server's files, is the
// administrator's only, as details.
func TestDomainLogFailureShowsTheAgentsLineOnlyToTheAdministrator(t *testing.T) {
	agent := &domainLogsFailingAgent{}
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if _, err := database.GetDB().Exec(`
		INSERT INTO users (id, username, password_hash, email, role) VALUES (7501, 'logs-admin', 'x', 'logs@example.test', 'admin');
		INSERT INTO subscriptions (id, owner_id, name, status) VALUES (7502, 7501, 'Logs', 'active');
		INSERT INTO domains (id, subscription_id, name, status) VALUES (7503, 7502, 'example.com', 'active');
	`); err != nil {
		t.Fatal(err)
	}
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), nil
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	panel := &Panel{db: database, pkgFamilyVal: "apt", agentClient: transport.NewReconnectingClientWithContextConnector(client, connector)}

	call := func(caller *Caller, method string) (*httptest.ResponseRecorder, apiErrorBody) {
		request := httptest.NewRequest(method, "/api/v1/domains/7503/logs/error", nil)
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		response := httptest.NewRecorder()
		panel.handleDomainLogs(response, request)
		var body apiErrorBody
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s %s: %s %v", caller.Role, method, response.Body.String(), err)
		}
		return response, body
	}
	for _, caller := range []*Caller{
		{ID: 7501, Role: roleAdmin, AccountType: core.AccountTypeAccount},
		{ID: 7504, Role: roleReseller, AccountType: core.AccountTypeAccount},
		{ID: 7505, Role: roleCustomer, AccountType: core.AccountTypeAccount},
	} {
		admin := caller.Role == roleAdmin
		for _, c := range []struct {
			method, code string
			status       int
			rpcError     bool
		}{
			{http.MethodGet, errCodeDomainLogUnreadable, http.StatusBadGateway, false},
			{http.MethodDelete, errCodeDomainLogNotCleared, http.StatusConflict, false},
			{http.MethodDelete, errCodeDomainLogClearUnknown, http.StatusBadGateway, true},
		} {
			agent.clearRPCError = c.rpcError
			response, body := call(caller, c.method)
			if response.Code != c.status || body.Code != c.code || strings.Contains(body.Error, "/var/log") {
				t.Fatalf("%s %s: %d %s", caller.Role, c.code, response.Code, response.Body.String())
			}
			if admin != strings.Contains(response.Body.String(), "/var/log") || admin != (len(body.Details) == 1) {
				t.Fatalf("%s %s reads: %s", caller.Role, c.code, response.Body.String())
			}
		}
	}
}
