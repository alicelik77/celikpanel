package main

import (
	"errors"
	"os"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (3 Dec 2026), second part: the writer and the operations of
// a site's own PHP service.

// A-S2: a change of a site with its own PHP service proves, from the site's
// subscription and domain, that the account it names is this site's: two
// domain names that derive the same account name never reach each other's
// service, and a request without the identity is refused, never taken by the
// name alone.
func TestAChangeOfASitesOwnPHPServiceProvesTheAccountFromTheSitesIdentity(t *testing.T) {
	h := perSitePHPChangeHost(t, "active")
	home := perSitePHPFixtureRequest().Home // subscription 3, site 7
	serviceAppLookupAccountByName = func(name, want string) (serviceAppAccount, error) {
		if want != home {
			return serviceAppAccount{}, errors.New("the account " + name + " does not belong to this site")
		}
		return serviceAppAccount{Name: name, Group: name, UID: 1005, GID: 1005, Home: home}, nil
	}
	before, _ := os.ReadFile(h.configFile())

	// Site 13 (subscription 3, domain 8) whose name derives the same account
	// as site 12: refused, nothing written, nothing called.
	other := perSitePHPChangeRequest(transport.SitePoolOperationSwitch)
	other.SiteID, other.DomainID, other.NewPHPVersion = 13, 8, "8.4"
	missing := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	missing.SubscriptionID, missing.DomainID = 0, 0
	missing.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	for name, request := range map[string]transport.SitePoolRequest{"another site's account": other, "no identity sent": missing} {
		h.calls, h.order = nil, nil
		result, err := applyPerSitePHPPool(request)
		if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHPIdentity || result.Detail == "" {
			t.Fatalf("%s: %+v %v, want the identity refusal", name, result, err)
		}
		if len(h.calls) != 0 || len(h.order) != 0 {
			t.Fatalf("%s: something ran: %q %q", name, h.calls, h.order)
		}
		if _, err := os.Stat(h.units + "/celikphp-13.service"); !os.IsNotExist(err) {
			t.Fatalf("%s: a unit was written for site 13", name)
		}
	}
	if after, _ := os.ReadFile(h.configFile()); string(after) != string(before) {
		t.Fatal("site 12's configuration was changed by a refused request")
	}

	// The site's own identity: taken.
	h.calls, h.order = nil, nil
	own := perSitePHPChangeRequest(transport.SitePoolOperationSave)
	own.Values = &transport.SitePoolValues{PM: "ondemand", PMMaxChildren: 3}
	if result, err := applyPerSitePHPPool(own); err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("the site's own change: %+v %v", result, err)
	}
}
