package main

import (
	"context"
	"errors"
	"net"
	"net/rpc"
	"path/filepath"
	"testing"

	paneldb "github.com/alicelik/celikpanel/internal/db"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053 (reviews A-S2, B-B2): the Panel's creation and its compensation run
// against the Agent's own CreateSite and DeleteSite, through a transport that
// loses the creation's answer. The compensation carries the creation's
// identity, and the Agent takes back only what that request made.

// lostAnswerAgent is the Agent behind a connection that loses CreateSite's
// answer: the Agent did its work, the Panel reads a failure.
type lostAnswerAgent struct {
	agent *Agent
	fake  *fakeSiteLifecycle
}

func (l *lostAnswerAgent) CreateSite(req transport.CreateSiteRequest, reply *transport.CreateSiteResponse) error {
	if err := l.agent.CreateSite(req, reply); err != nil {
		return err
	}
	if reply.Success && len(l.fake.markWritten) == 1 {
		// What this request made is on the server now.
		l.fake.folderLeft = true
		l.fake.mark = &l.fake.markWritten[0]
	}
	return errors.New("the connection was lost before the answer")
}

func (l *lostAnswerAgent) DeleteSite(req *DeleteSiteRequest, resp *DeleteSiteResponse) error {
	return l.agent.DeleteSite(req, resp)
}

func lostAnswerFixture(t *testing.T, fake *fakeSiteLifecycle) (*services.SiteOrchestrator, *paneldb.SQLiteDB, int) {
	t.Helper()
	withLifecycleTestBuild(t)
	database, err := paneldb.NewSQLiteDB(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	result, err := database.GetDB().Exec("INSERT INTO users (username, password_hash, email, role) VALUES ('owner', 'unused', 'owner@example.test', 'customer')")
	if err != nil {
		t.Fatal(err)
	}
	ownerID, _ := result.LastInsertId()
	result, err = database.GetDB().Exec("INSERT INTO subscriptions (owner_id, name, status) VALUES (?, 'Lost answer', 'active')", ownerID)
	if err != nil {
		t.Fatal(err)
	}
	subscriptionID, _ := result.LastInsertId()
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", &lostAnswerAgent{agent: lifecycleTestAgent(t, fake), fake: fake}); err != nil {
		t.Fatal(err)
	}
	client := transport.NewReconnectingClientWithContextConnector(nil, func(context.Context) (*rpc.Client, error) {
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), nil
	})
	return services.NewSiteOrchestrator(database.GetDB(), client, "lifecycle-test"), database, int(subscriptionID)
}

func lostAnswerCreate(t *testing.T, orchestrator *services.SiteOrchestrator, subscriptionID int) error {
	t.Helper()
	_, err := orchestrator.CreateSite(context.Background(), &services.CreateSiteRequest{
		SubscriptionID: subscriptionID, Domain: "example.test", ProjectType: "php", PHPVersion: "8.3", SSLType: "none",
	})
	return err
}

// The folder of an earlier site of the name is on the server: the Agent
// refused the creation, the answer was lost, and the compensation leaves the
// folder, its account and its vhost (only the Panel's records go).
func TestALostAnswerNeverCostsAnEarlierSitesFolder(t *testing.T) {
	home := "/var/www/celikpanel/sites/example.test"
	earlier := &siteHomeMark{DomainID: 4, Creation: "fedcba9876543210fedcba9876543210"}
	fake := &fakeSiteLifecycle{home: home, folderLeft: true, userExists: true, mark: earlier, failures: map[string]error{}}
	orchestrator, database, subscriptionID := lostAnswerFixture(t, fake)
	if err := lostAnswerCreate(t, orchestrator, subscriptionID); err == nil {
		t.Fatal("a lost answer was read as a creation")
	}
	for _, never := range []string{"mkdir-all", "mark-home", "remove-all", "remove-vhost", "delete-user", "kill-user", "close-sign-in"} {
		if callIndex(fake.calls, never) >= 0 {
			t.Fatalf("%s ran: the earlier site's folder was touched: %v", never, fake.calls)
		}
	}
	if callIndex(fake.calls, "read-mark") < 0 {
		t.Fatalf("the compensation did not prove the folder: %v", fake.calls)
	}
	var domains int
	if err := database.GetDB().QueryRow("SELECT COUNT(*) FROM domains").Scan(&domains); err != nil || domains != 0 {
		t.Fatalf("the Panel's records: %d %v", domains, err)
	}

	// The same with the owner's own folder without a mark.
	fake = &fakeSiteLifecycle{home: home, folderLeft: true, failures: map[string]error{}}
	orchestrator, _, subscriptionID = lostAnswerFixture(t, fake)
	if err := lostAnswerCreate(t, orchestrator, subscriptionID); err == nil {
		t.Fatal("a lost answer was read as a creation")
	}
	if callIndex(fake.calls, "remove-all") >= 0 || callIndex(fake.calls, "remove-vhost") >= 0 {
		t.Fatalf("the owner's folder was touched: %v", fake.calls)
	}
}

// The creation went through and its answer was lost: the compensation finds
// the home with this request's mark and takes back what it made.
func TestALostAnswerTakesBackWhatThatRequestMade(t *testing.T) {
	fake := &fakeSiteLifecycle{home: "/var/www/celikpanel/sites/example.test", failures: map[string]error{}, expectedSocket: "/var/run/php/php8.3-fpm-site1.sock"}
	orchestrator, database, subscriptionID := lostAnswerFixture(t, fake)
	if err := lostAnswerCreate(t, orchestrator, subscriptionID); err == nil {
		t.Fatal("a lost answer was read as a creation")
	}
	if len(fake.markWritten) != 1 {
		t.Fatalf("the creation did not run: %v", fake.calls)
	}
	created := callIndex(fake.calls, "mark-home")
	for _, step := range []string{"remove-vhost", "remove-all"} {
		if i := callIndex(fake.calls[created:], step); i < 0 {
			t.Fatalf("%s did not run in the compensation: %v", step, fake.calls)
		}
	}
	var domains int
	if err := database.GetDB().QueryRow("SELECT COUNT(*) FROM domains").Scan(&domains); err != nil || domains != 0 {
		t.Fatalf("the Panel's records: %d %v", domains, err)
	}
}
