package main

import (
	"context"
	"net"
	"net/rpc"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// sitePHPMailTestAgent says the site's pool is due until it was written.
type sitePHPMailTestAgent struct {
	*perSitePHPTestAgent
}

func (a *sitePHPMailTestAgent) SitePHPSettingsV1(req *transport.SitePHPSettingsRequest, resp *transport.SitePHPSettingsResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, site := range req.Sites {
		resp.Sites = append(resp.Sites, transport.SitePHPSettingsState{SiteID: site.SiteID, MailLineDue: len(a.ownWrites) == 0 || a.ownAnswer != nil})
	}
	return nil
}

func serveTestAgent(t *testing.T, panel *Panel, agent any) {
	t.Helper()
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), ctx.Err()
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	panel.agentClient = transport.NewReconnectingClientWithContextConnector(client, connector)
	t.Cleanup(func() { _ = client.Close() })
}

func sitePHPMailFixture(t *testing.T) (*Panel, *sitePHPMailTestAgent, *bool) {
	t.Helper()
	panel, _, _, base := perSitePHPFixture(t)
	agent := &sitePHPMailTestAgent{base}
	serveTestAgent(t, panel, agent)
	quiet := true
	gate, sleep := sitePHPMailGate, sitePHPMailSleep
	t.Cleanup(func() { sitePHPMailGate, sitePHPMailSleep = gate, sleep })
	sitePHPMailGate = func(*Panel, context.Context) (func(), bool) { return func() {}, quiet }
	sitePHPMailSleep = func(time.Duration) {}
	return panel, agent, &quiet
}

func TestExistingSitesGetTheMailLineByThemselvesOnce(t *testing.T) {
	panel, agent, quiet := sitePHPMailFixture(t)
	failed := map[int]time.Time{}
	// An update or another change runs: nothing is written, asked again soon.
	*quiet = false
	if panel.sitePHPMailPass(context.Background(), failed) || len(agent.ownWrites) != 0 {
		t.Fatalf("written on a busy server: %#v", agent.ownWrites)
	}
	*quiet = true
	if !panel.sitePHPMailPass(context.Background(), failed) || len(agent.ownWrites) != 1 ||
		agent.ownWrites[0].Operation != transport.SitePoolOperationApply || agent.ownWrites[0].PHPForm != transport.SitePHPFormPerSite {
		t.Fatalf("writes %#v", agent.ownWrites)
	}
	if !panel.sitePHPMailPass(context.Background(), failed) || len(agent.ownWrites) != 1 {
		t.Fatalf("written again: %#v", agent.ownWrites)
	}
}

func TestASiteWhosePoolWasPutBackIsNotWrittenEveryHour(t *testing.T) {
	panel, agent, _ := sitePHPMailFixture(t)
	agent.ownAnswer = func(file *transport.SiteFileResult) {
		file.Outcome, file.Reason, file.Restore = transport.SiteFileOutcomeFailed, transport.SiteFileReasonConfigRefused, transport.SiteFileRestoreConfirmed
	}
	failed := map[int]time.Time{}
	for range 2 {
		if !panel.sitePHPMailPass(context.Background(), failed) {
			t.Fatal("a failed site is not a busy server")
		}
	}
	if len(agent.ownWrites) != 1 || len(failed) != 1 {
		t.Fatalf("writes %d failed %v", len(agent.ownWrites), failed)
	}
	for id := range failed {
		failed[id] = time.Now().Add(-sitePHPMailFailedWait)
	}
	panel.sitePHPMailPass(context.Background(), failed)
	if len(agent.ownWrites) != 2 {
		t.Fatalf("not tried again a day later: %d", len(agent.ownWrites))
	}
}
