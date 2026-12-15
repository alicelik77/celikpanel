package main

import (
	"errors"
	"os/user"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Second review B1: CelikPanel's own PostgreSQL account could be made after
// a site whose system account has its name (no PostgreSQL when the site was
// added, so no role to meet). The Agent keeps the name from sites by itself
// and does not make the account while such a system account exists.

// The Agent alone: CreateSite refuses the kept account before anything is
// read or made, with PostgreSQL absent (the role check would pass).
func TestCreateSiteRefusesTheKeptPostgreSQLAccountNameWithoutPostgreSQL(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	req.Domain, req.Username = "celikpanel.admin", services.SiteUsername("celikpanel.admin")
	if req.Username != transport.DatabaseAdminAccountName {
		t.Fatalf("account %s", req.Username)
	}
	// The document root is the one the name gives (D-053), so the refusal
	// met is the kept account name and not the folder.
	documentRoot, err := hostingpath.DocumentRoot(req.Domain)
	if err != nil {
		t.Fatal(err)
	}
	req.DocumentRoot = documentRoot
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{home: home, failures: map[string]error{}}
	agent := lifecycleTestAgent(t, fake)
	asked := false
	agent.siteOps.databaseRoles = func([]string) transport.PostgreSQLRoleNamesResponse {
		asked = true
		return transport.PostgreSQLRoleNamesResponse{} // no PostgreSQL
	}
	reply := &transport.CreateSiteResponse{}
	if err := agent.CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || reply.ErrorCode != transport.SiteAccountNameKept || asked || len(fake.calls) != 0 {
		t.Fatalf("reply = %#v asked %v calls %v", reply, asked, fake.calls)
	}
	// The one list holds only names a site account can equal and that
	// CelikPanel itself makes in PostgreSQL.
	for name, kept := range map[string]bool{transport.DatabaseAdminAccountName: true, "postgres": false, "example_test": false, "celikpanel_admin_x": false} {
		if transport.PostgreSQLRoleNameKept(name) != kept {
			t.Fatalf("%s kept = %v", name, !kept)
		}
	}
}

// The provisioning refuses while a system account has the account's name:
// no statement is sent, the refusal is typed, the lock is released; a free
// name is provisioned as before, and MariaDB (no peer sign-in by name) is
// not concerned.
func TestProvisioningRefusesWhileASystemAccountHasTheAccountsName(t *testing.T) {
	withPGRoleSeams(t)
	recorded := stubEngineStatements(t, nil, nil)
	const password = "generated-by-the-panel"
	planted := true
	pgRoleNameAccountLookup = func(name string) (*user.User, error) {
		if planted && name == transport.DatabaseAdminAccountName {
			return &user.User{Username: name, Uid: "2042"}, nil
		}
		return nil, user.UnknownUserError(name)
	}
	provision := func(engine string) *transport.ProvisionDatabaseAdminAccountResponse {
		t.Helper()
		resp := &transport.ProvisionDatabaseAdminAccountResponse{}
		if err := (&Agent{}).ProvisionDatabaseAdminAccount(transport.ProvisionDatabaseAdminAccountRequest{Engine: engine, Password: password}, resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}

	resp := provision("postgresql")
	if resp.Provisioned || !resp.NameIsSystemAccount || len(*recorded) != 0 ||
		!strings.Contains(resp.Error, "without a password") || !strings.Contains(resp.Error, "nothing was created or changed") || strings.Contains(resp.Error, password) {
		t.Fatalf("planted account: %+v ran %q", resp, *recorded)
	}
	if !accountRoleNamesMu.TryLock() {
		t.Fatal("the account names lock was kept")
	}
	accountRoleNamesMu.Unlock()

	// Accounts that cannot be read: refused too, without the typed reason.
	pgRoleNameAccountLookup = func(string) (*user.User, error) { return nil, errors.New("nsswitch failed") }
	if resp := provision("postgresql"); resp.Provisioned || resp.NameIsSystemAccount || !strings.Contains(resp.Error, "could not be read") || len(*recorded) != 0 {
		t.Fatalf("unreadable accounts: %+v ran %q", resp, *recorded)
	}

	// MariaDB is not concerned by the system account.
	pgRoleNameAccountLookup = func(name string) (*user.User, error) { return &user.User{Username: name}, nil }
	if resp := provision("mariadb"); !resp.Provisioned || len(*recorded) != 1 {
		t.Fatalf("MariaDB: %+v ran %q", resp, *recorded)
	}

	// The name free again: the account is made as before.
	planted = false
	pgRoleNameAccountLookup = func(name string) (*user.User, error) { return nil, user.UnknownUserError(name) }
	*recorded = (*recorded)[:0]
	if resp := provision("postgresql"); !resp.Provisioned || resp.NameIsSystemAccount || len(*recorded) != 2 {
		t.Fatalf("free name: %+v ran %q", resp, *recorded)
	}
}
