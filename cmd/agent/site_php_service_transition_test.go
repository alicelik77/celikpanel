package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a (B): the removal of one site's own PHP service when the site stops
// being a PHP site is the deletion's step (removePerSitePHPService, proved by
// TestADeletedSiteNeverLeavesItsPHPServiceRunning), for that site only, and
// says when it did not finish.
func TestASiteThatStopsBeingAPHPSiteLosesItsOwnPHPServiceAsADeletionRemovesIt(t *testing.T) {
	old := removeSitePHPServiceForTransition
	t.Cleanup(func() { removeSitePHPServiceForTransition = old })
	var removed []int
	var named []string
	removeSitePHPServiceForTransition = func(siteID int, username, home string) ([]string, error) {
		removed = append(removed, siteID)
		named = append(named, username+" "+home)
		if siteID == 13 {
			return nil, errors.New("celikphp-13.service is still deactivating")
		}
		return []string{"/etc/systemd/system/celikphp-12.service.celikpanel-kept"}, nil
	}
	call := func(req transport.RemoveSitePHPServiceRequest) transport.RemoveSitePHPServiceResponse {
		var resp transport.RemoveSitePHPServiceResponse
		if err := (&Agent{}).RemoveSitePHPServiceV1(&req, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	commit := strings.TrimSpace(buildCommit)
	if resp := call(transport.RemoveSitePHPServiceRequest{ExpectedBuildCommit: commit, SiteID: 12, Username: "shop_example_com", Home: "/var/www/celikpanel/subscriptions/3/sites/7"}); !resp.Removed || len(resp.Aside) != 1 || resp.Error != "" {
		t.Fatalf("removal %+v", resp)
	}
	if resp := call(transport.RemoveSitePHPServiceRequest{ExpectedBuildCommit: commit, SiteID: 13}); resp.Removed || !strings.Contains(resp.Error, "still deactivating") {
		t.Fatalf("a removal that did not finish: %+v", resp)
	}
	if resp := call(transport.RemoveSitePHPServiceRequest{ExpectedBuildCommit: commit, SiteID: 0}); resp.Removed || resp.Error == "" {
		t.Fatalf("no site: %+v", resp)
	}
	if resp := call(transport.RemoveSitePHPServiceRequest{ExpectedBuildCommit: "another-build", SiteID: 14}); resp.Removed || resp.Error == "" {
		t.Fatalf("another build: %+v", resp)
	}
	if len(removed) != 2 || removed[0] != 12 || removed[1] != 13 {
		t.Fatalf("removed %v: only the asked sites, and none on a refused request", removed)
	}
	// alpha.157 thirteenth fix round: the removal is given the account and
	// the home the request names.
	if named[0] != "shop_example_com /var/www/celikpanel/subscriptions/3/sites/7" {
		t.Fatalf("the removal was given %q, not the request's account and home", named[0])
	}
}
