package main

import (
	"errors"
	"strings"
	"testing"
)

// Review SF2 (14 December 2026): a home that stays after its account is gone
// is never reachable through a reused uid.

// The home's top folder is made root's (closeHome) after the account's
// processes are ended and its root is taken away, and before the account is
// removed.
func TestADeletionClosesTheHomeBeforeTheAccountGoes(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, userExists: true, failures: map[string]error{}}
	var keyed []string
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps = accountProofOps(fake, &keyed)
	resp := &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success {
		t.Fatalf("resp=%#v", resp)
	}
	calls := "," + strings.Join(fake.calls, ",") + ","
	kill, view, closing, account, files := strings.Index(calls, ",kill-user,"), strings.Index(calls, ",forget-view,"),
		strings.Index(calls, ",close-home,"), strings.Index(calls, ",delete-user,"), strings.Index(calls, ",remove-all,")
	if kill < 0 || view < 0 || closing < 0 || account < 0 || files < 0 ||
		!(kill < closing && view < closing && closing < account && account < files) {
		t.Fatalf("the home was not closed between the end of the account's processes and its removal: %v", fake.calls)
	}
}

// A home that cannot be closed keeps the account: nothing of it is removed,
// and a second deletion goes on from there.
func TestADeletionKeepsTheAccountWhenItsHomeCannotBeClosed(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, userExists: true, failures: map[string]error{"close-home": errors.New("read-only file system")}}
	var keyed []string
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps = accountProofOps(fake, &keyed)
	resp := &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	calls := strings.Join(fake.calls, ",")
	if resp.Success || !strings.Contains(resp.Error, "site folder") || strings.Contains(calls, "delete-user") || strings.Contains(calls, "remove-all") {
		t.Fatalf("resp=%#v calls=%v", resp, fake.calls)
	}
	// The retry: the folder closes now, and the deletion ends complete.
	delete(fake.failures, "close-home")
	fake.calls = nil
	resp = &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success || !strings.Contains(strings.Join(fake.calls, ","), "remove-all") {
		t.Fatalf("the retry: resp=%#v calls=%v", resp, fake.calls)
	}
}

// userdel -r that removed the account and then reported a failure (shadow
// exits 12 for a home it does not own, or cannot remove): the account is read
// again, it is gone, and the home is removed in the same run.
func TestAnAccountRemovalThatFailsAfterTheAccountIsGoneStillRemovesTheHome(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, userExists: true, failures: map[string]error{}}
	var keyed []string
	agent := lifecycleTestAgent(t, fake)
	ops := accountProofOps(fake, &keyed)
	ops.deleteUser = func(string) error {
		fake.calls = append(fake.calls, "delete-user")
		fake.userExists = false
		return errors.New("failed to delete user: userdel: /var/www/celikpanel/sites/example.test not owned by example_test, not removing")
	}
	agent.siteOps = ops
	resp := &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	calls := strings.Join(fake.calls, ",")
	if !resp.Success || !strings.Contains(calls, "remove-all") || strings.Index(calls, "delete-user") > strings.Index(calls, "remove-all") {
		t.Fatalf("resp=%#v calls=%v", resp, fake.calls)
	}
}

// A removal that fails while the account still exists keeps the home (it is
// root's and closed by then) and reports the account.
func TestAnAccountRemovalThatFailsWithTheAccountStillThereKeepsTheHome(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, userExists: true, failures: map[string]error{"delete-user": errors.New("user is currently used by process 4242")}}
	var keyed []string
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps = accountProofOps(fake, &keyed)
	resp := &DeleteSiteResponse{}
	if err := agent.DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	calls := strings.Join(fake.calls, ",")
	if resp.Success || !strings.Contains(resp.Error, "system user") || strings.Contains(calls, "remove-all") || !strings.Contains(calls, "close-home") {
		t.Fatalf("resp=%#v calls=%v", resp, fake.calls)
	}
}
