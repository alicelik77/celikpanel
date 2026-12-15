package main

import (
	"errors"
	"testing"
)

// TestADeletionClosesSignInBeforeEverySlowerStep (lab fix round, 15 December
// 2026, F16: a new SFTP session was accepted 0.66 s after a deletion began,
// as the account was locked only after the web server, the programs, the PHP
// service, the limits and the tasks): sign-in is closed right after the proof
// and the tool steps' lock, before every slower step and before the account's
// processes are ended; sign-in that cannot be closed stops the deletion before
// anything of the site is removed.
func TestADeletionClosesSignInBeforeEverySlowerStep(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	run := func(failures map[string]error) *fakeSiteLifecycle {
		fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, userExists: true, mark: &siteHomeMark{DomainID: 11, Creation: testCreationID}, failures: failures}
		agent := lifecycleTestAgent(t, fake)
		agent.siteOps.closeToolSteps = func(int) (func(), error) { return func() {}, fake.call("close-tools") }
		agent.siteOps.removePerSitePHP = func(int, string, string) ([]string, error) { return nil, fake.call("remove-php-service") }
		agent.siteOps.removeSiteSlice = func(int) ([]string, error) { return nil, fake.call("remove-slice") }
		agent.siteOps.removeSiteTasks = func(int) ([]string, error) { return nil, fake.call("remove-tasks") }
		agent.siteOps.removeCrontab = func(string) error { return fake.call("remove-crontab") }
		resp := &DeleteSiteResponse{}
		if err := agent.DeleteSite(&req, resp); err != nil {
			t.Fatal(err)
		}
		return fake
	}
	fake := run(map[string]error{})
	signIn := callIndex(fake.calls, "close-sign-in")
	if signIn < 0 || callIndex(fake.calls, "close-tools") > signIn || callIndex(fake.calls, "read-mark") > signIn {
		t.Fatalf("sign-in is not closed right after the proof and the tool steps: %v", fake.calls)
	}
	for _, later := range []string{"remove-vhost", "remove-app-unit", "remove-php-service", "remove-slice", "remove-tasks", "delete-pool", "remove-crontab", "kill-user", "delete-user"} {
		if i := callIndex(fake.calls, later); i < signIn {
			t.Errorf("%s at %d, sign-in closed at %d: %v", later, i, signIn, fake.calls)
		}
	}
	fake = run(map[string]error{"close-sign-in": errors.New("usermod failed")})
	for _, never := range []string{"remove-vhost", "remove-app-unit", "remove-php-service", "remove-slice", "remove-tasks", "delete-pool", "kill-user", "delete-user", "remove-all"} {
		if callIndex(fake.calls, never) >= 0 {
			t.Fatalf("%s ran although sign-in could not be closed: %v", never, fake.calls)
		}
	}
}
