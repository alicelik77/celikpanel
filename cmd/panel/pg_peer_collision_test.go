package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a, part 1: the collision exactly. On Debian and Ubuntu every PostgreSQL
// cluster's pg_hba.conf gives local socket connections the "peer" rule
// (pg_createcluster's default; the lab read "local all all peer" on both
// systems), so a system account X signs in over the socket as the PostgreSQL
// user X without a password. A site's account is its domain with "." and "-"
// as "_", cut at 32 characters (services.SiteUsername), and a domain needs no
// known top-level name (hostname.Validate). So a customer can choose a domain
// whose site account is another customer's database user, in each of the
// three ways CelikPanel names PostgreSQL users. The one name rule does not
// stop it: these names use dashes, not subdomains of the other domain. A role
// the server's owner made by hand, or a role of another cluster, is met the
// same way: peer looks only at the name. MariaDB is not concerned: its socket
// sign-in is for root and mysql only (lab, both systems).
//
// Çakışma ürünün kendi adlandırma işlevlerinden kurulur.
func TestPGPeerNamesCollisionIsMadeFromTheProductsOwnNames(t *testing.T) {
	// The database "main" made with shop.com, and its user
	// (domain_database_handlers.go: sanitizeName(domain)_name, then _user).
	database := sanitizeName("shop.com") + "_" + "main"
	user := database + "_user"
	// An added user "rw" of that database (database_access_users_change.go:
	// the database's name, "_", the name asked for).
	access := database + "_" + "rw"
	// A user "app" of subscription 5 (the account-level users).
	accountLevel, err := services.SubscriptionUserName(5, "app")
	if err != nil {
		t.Fatal(err)
	}
	// Review S1: CelikPanel's own database account (made LOGIN CREATEDB
	// CREATEROLE, never recorded as a customer's user) and a role made on the
	// server by hand, or left from an earlier removal, are met the same way.
	for _, tc := range []struct{ domain, role string }{
		{"shop-com-main.user", user},
		{"shop-com-main.rw", access},
		{"s5.app", accountLevel},
		{"celikpanel.admin", transport.DatabaseAdminAccountName},
		{"reports-2024.app", "reports_2024_app"},
	} {
		if err := hostname.Validate(tc.domain); err != nil {
			t.Fatalf("%s is not a domain CelikPanel accepts: %v", tc.domain, err)
		}
		if got := services.SiteUsername(tc.domain); got != tc.role {
			t.Fatalf("the site account of %s is %s, not the database user %s", tc.domain, got, tc.role)
		}
	}
	if user != "shop_com_main_user" || access != "shop_com_main_rw" || accountLevel != "s5_app" {
		t.Fatalf("names: %s %s %s", user, access, accountLevel)
	}
	// Each pair made before the refusal is one kind of Problems now line;
	// only a name every record of which is the site's own subscription's is
	// not listed.
	for _, tc := range []struct {
		account      string
		subscription int
		recorded     []int
		kind         string
	}{
		{user, 3, []int{2}, pgPeerOtherCustomer},
		{transport.DatabaseAdminAccountName, 3, nil, pgPeerEngine},
		{"reports_2024_app", 3, nil, pgPeerUnrecorded},
		{user, 2, []int{2}, ""},
		{user, 2, []int{2, 3}, pgPeerOtherCustomer},
	} {
		if got := pgPeerKind(tc.account, tc.subscription, tc.recorded); got != tc.kind {
			t.Fatalf("%s of subscription %d recorded for %v: %q, want %q", tc.account, tc.subscription, tc.recorded, got, tc.kind)
		}
	}
	// Second review B1: the engine pair can also be made in the other order -
	// the site celikpanel.admin on a server without PostgreSQL (no role to
	// meet), then PostgreSQL installed and CelikPanel's account made. So that
	// name is refused for a site by name alone, PostgreSQL or not, and the
	// account is not made while a system account has its name
	// (pg_peer_kept_name_test.go; cmd/agent/pg_kept_name_test.go).
	if !transport.PostgreSQLRoleNameKept(services.SiteUsername("celikpanel.admin")) {
		t.Fatal("celikpanel.admin's account is not kept from sites")
	}
	for _, domain := range []string{"shop-com-main.user", "s5.app", "reports-2024.app"} {
		if transport.PostgreSQLRoleNameKept(services.SiteUsername(domain)) {
			t.Fatalf("%s's account is kept, but it is an ordinary name", domain)
		}
	}
	// An account is cut at 32 characters: a longer domain with a real
	// top-level name meets any role of 32 characters that starts like it.
	long := "abcdefghij-abcdefghij-abcdefghij.example"
	if got := services.SiteUsername(long); got != "abcdefghij_abcdefghij_abcdefghij" {
		t.Fatalf("cut account: %s", got)
	}
}
