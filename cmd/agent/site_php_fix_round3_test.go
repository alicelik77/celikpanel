package main

import (
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second fix round (3 Dec 2026), M-2: a change of a site's own PHP
// service proves the account from the site's subscription and domain (A-S2)
// AND ties the site number to that account: when the number's unit file is on
// the server, its User= and the home it binds must be the proved account's.
// A request that names site 12's number with another site's subscription,
// domain and account is refused; nothing is written or called.
func TestAChangeNamingAnotherSitesNumberIsRefusedByThatSitesUnitFile(t *testing.T) {
	h := perSitePHPChangeHost(t, "active") // site 12: shop_example_com in subscription 3's site 7
	// Every account lives where the request's subscription and domain say
	// (A-S2's proof passes): the unit file alone tells the sites apart.
	serviceAppLookupAccountByName = func(name, home string) (serviceAppAccount, error) {
		return serviceAppAccount{Name: name, Group: name, UID: 1006, GID: 1006, Home: home}, nil
	}
	beforeConfig, _ := os.ReadFile(h.configFile())
	beforeUnit, _ := os.ReadFile(h.unitFile())

	anotherSite := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	anotherSite.DomainID, anotherSite.Domain, anotherSite.Username = 8, "other.example.com", "other_example_com"
	anotherSite.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	sameNameOtherHome := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	sameNameOtherHome.DomainID, sameNameOtherHome.Domain, sameNameOtherHome.NewPHPVersion = 8, "shop-example.com", "8.3"
	for name, request := range map[string]transport.SitePoolRequest{
		"another site's account and home":       anotherSite,
		"the same account name in another home": sameNameOtherHome,
	} {
		h.calls, h.order = nil, nil
		result, err := applyPerSitePHPPool(request)
		if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPIdentity {
			t.Fatalf("%s: %+v %v, want the identity refusal", name, result, err)
		}
		if !strings.Contains(result.Detail, "does not belong to site 12") || !strings.Contains(result.Detail, "nothing was changed") {
			t.Fatalf("%s: the administrator's line %q", name, result.Detail)
		}
		if len(h.calls) != 0 || len(h.order) != 0 {
			t.Fatalf("%s: something ran: %q %q", name, h.calls, h.order)
		}
	}
	afterConfig, _ := os.ReadFile(h.configFile())
	afterUnit, _ := os.ReadFile(h.unitFile())
	if string(afterConfig) != string(beforeConfig) || string(afterUnit) != string(beforeUnit) {
		t.Fatal("a refused request changed site 12's files")
	}

	// A unit file that is a link proves nothing: refused.
	copied := h.unitFile() + ".copy"
	if err := os.Rename(h.unitFile(), copied); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(copied, h.unitFile()); err != nil {
		t.Fatal(err)
	}
	own := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	own.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	if result, err := applyPerSitePHPPool(own); err != nil || result.Reason != transport.SiteFileReasonPerSitePHPIdentity {
		t.Fatalf("a linked unit file: %+v %v", result, err)
	}
	if err := os.Remove(h.unitFile()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(copied, h.unitFile()); err != nil {
		t.Fatal(err)
	}

	// The site's own number, account and home: taken.
	h.calls, h.order = nil, nil
	if result, err := applyPerSitePHPPool(own); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("the site's own change: %+v %v", result, err)
	}
}
