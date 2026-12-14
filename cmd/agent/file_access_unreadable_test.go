package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Review SF4 (14 December 2026): an account list the server cannot read is
// never "no account". The state read says the account's existence is not
// known (typed), and every change is refused with its own reason, which the
// transfer treats as an unknown result, never as done.
func TestAnAccountListThatCannotBeReadIsNeverNoAccount(t *testing.T) {
	installFileAccessViewFake(t)
	if response := fileAccessApply(t, transport.ApplyFileAccessRequest{Site: exampleSite, Enabled: true}); !response.Applied {
		t.Fatalf("open %+v", response)
	}
	previous := fileAccessLookupAccount
	fileAccessLookupAccount = func(name string) (fileAccessAccount, error) {
		if name == exampleSite.Username {
			return fileAccessAccount{}, errors.New("read the account list: input/output error")
		}
		return previous(name)
	}
	t.Cleanup(func() { fileAccessLookupAccount = previous })

	state := fileAccessState(t)
	if state.Account.Exists || !state.Account.Unreadable || !strings.Contains(state.Error, "input/output") {
		t.Fatalf("state %+v error %q", state.Account, state.Error)
	}
	for name, request := range map[string]transport.ApplyFileAccessRequest{
		"close":  {Site: exampleSite, Enabled: false},
		"revoke": {Site: exampleSite, Enabled: false, RevokeCredentials: true},
	} {
		response := fileAccessApply(t, request)
		if response.Applied || response.Refusal != transport.FileAccessRefusedAccountUnreadable {
			t.Fatalf("%s: %+v", name, response)
		}
	}
}

// The same shape in a site's deletion: an account that cannot be read is
// never taken as gone, so its home is not removed.
func TestADeletionKeepsTheHomeOfAnAccountItCannotRead(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, failures: map[string]error{"lookup-user": errors.New("nss unavailable")}}
	var keyed []string
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps = accountProofOps(fake, &keyed)
	resp := &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.Success || strings.Contains(strings.Join(fake.calls, ","), "remove-all") {
		t.Fatalf("resp=%#v calls=%v", resp, fake.calls)
	}
}
