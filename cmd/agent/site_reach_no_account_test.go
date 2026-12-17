package main

import (
	"errors"
	"fmt"
	"os/user"
	"runtime"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestReachNoAccountExpected (17 December 2026, a real Ubuntu 26.04 machine:
// a domain kept with DNS only was named "not in the reach table" at every
// pass). A domain the Panel's records give no account (DNS only, or being
// deleted) whose account does not exist is no line and nothing in the table;
// an account found for such a domain is a member with its ports, as any
// site's (the mark never takes an account out); any other failure is still
// named; a hosted site whose account is missing is still named.
func TestReachNoAccountExpected(t *testing.T) {
	h := newReachHost(t)
	fake := reachLookupName
	reachLookupName = func(name string) (reachAccount, error) {
		switch {
		case name == "broken_test":
			return reachAccount{}, errors.New("the account broken_test could not be read: the user database did not answer")
		case h.names[name] == 0:
			return reachAccount{}, fmt.Errorf("the account %s could not be read: %w", name, user.UnknownUserError(name))
		}
		return fake(name)
	}
	req := reachRecords()
	// blog.test (uid 1014) and shop.test (uid 1012, port 3001) are marked:
	// their accounts exist, so they stay members, shop.test with its port.
	req.Sites[0].NoAccountExpected = true
	req.Sites[2].NoAccountExpected = true
	req.Sites = append(req.Sites,
		transport.ReachSiteRecord{SubscriptionID: 2, DomainID: 30, Domain: "dnsonly.test", NoAccountExpected: true},
		transport.ReachSiteRecord{SubscriptionID: 2, DomainID: 31, Domain: "broken.test", NoAccountExpected: true},
		transport.ReachSiteRecord{SubscriptionID: 2, DomainID: 32, Domain: "gone.test"},
	)
	state := syncReach(req)
	if got := strings.Join(state.Unresolved, ","); got != "broken.test,gone.test" {
		t.Fatalf("named outside the table: %q", got)
	}
	if read := readReachState(); strings.Join(read.Unresolved, ",") != "broken.test,gone.test" {
		t.Fatalf("the read: %+v", read.Unresolved)
	}
	for _, uid := range []string{"1012", "1013", "1014"} {
		if !h.loadedUIDs[uid] {
			t.Fatalf("an account that exists left the table (%s): %v", uid, h.loadedUIDs)
		}
	}
	if !h.loadedOwn["1012 . 3001"] || !h.loadedOwn["1013 . 21000"] {
		t.Fatalf("a member lost its programs' ports: %v", h.loadedOwn)
	}
	model, err := loadReachModel()
	if err != nil {
		t.Fatal(err)
	}
	if model.site("dnsonly_test") != nil || len(model.Sites) != 3 {
		t.Fatalf("the record: %+v", model.Sites)
	}
}

// TestReachLookupNameKeepsUnknownUser: the host's account lookup keeps the
// "unknown user" kind, which TestReachNoAccountExpected's rule reads (the
// tests' common setup replaces the seam, so the host's function is read).
func TestReachLookupNameKeepsUnknownUser(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the system account database is Linux's")
	}
	_, err := reachLookupNameOnHost("celikpanel_no_such_account_x")
	var unknown user.UnknownUserError
	if err == nil || !errors.As(err, &unknown) {
		t.Fatalf("%v", err)
	}
}
