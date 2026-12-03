package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/services"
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
	for _, tc := range []struct{ domain, role string }{
		{"shop-com-main.user", user},
		{"shop-com-main.rw", access},
		{"s5.app", accountLevel},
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
	// An account is cut at 32 characters: a longer domain with a real
	// top-level name meets any role of 32 characters that starts like it.
	long := "abcdefghij-abcdefghij-abcdefghij.example"
	if got := services.SiteUsername(long); got != "abcdefghij_abcdefghij_abcdefghij" {
		t.Fatalf("cut account: %s", got)
	}
}
