package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053: the site files of a subscription are the sum over the homes of the
// sites the Panel named. A home that is not there is named in Unknown, never
// counted as 0; a name that cannot name a folder is not measured at all.
func TestSubscriptionDiskCountsEachNamedHomeAndNamesAMissingOne(t *testing.T) {
	oldWalk, oldLstat, oldAccess := diskUsageWalk, diskUsageLstat, diskUsageAccessStorage
	t.Cleanup(func() { diskUsageWalk, diskUsageLstat, diskUsageAccessStorage = oldWalk, oldLstat, oldAccess })
	diskUsageAccessStorage = func(string, string) (int64, error) { return 0, nil }
	shop, _ := hostingpath.SiteHome("shop.example.test")
	blog, _ := hostingpath.SiteHome("blog.example.test")
	var walked []string
	diskUsageLstat = func(path string) (os.FileInfo, error) {
		if path == shop || path == blog {
			return nil, nil
		}
		return nil, os.ErrNotExist
	}
	diskUsageWalk = func(_ context.Context, path string) (int64, error) {
		walked = append(walked, path)
		switch path {
		case shop:
			return 300, nil
		case blog:
			return 40, nil
		}
		return 0, nil
	}
	var resp transport.SubscriptionDiskUsageResponse
	if err := (&Agent{}).SubscriptionDiskUsageV1(&transport.SubscriptionDiskUsageRequest{SubscriptionID: 3,
		Sites: []string{"shop.example.test", "blog.example.test", "gone.example.test", "Shop.Example.test", "../etc"}}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.WebBytes != 340 {
		t.Fatalf("web bytes %d, want 340", resp.WebBytes)
	}
	unknown := strings.Join(resp.Unknown, "|")
	if !strings.Contains(unknown, transport.DiskUnknownSiteFolderMissing+"gone.example.test") || len(resp.Unknown) != 3 {
		t.Fatalf("unknown %q: the missing home and the two names that name no folder must be listed", unknown)
	}
	// Review A-M5: a home that is there but cannot be read is not said to be
	// missing.
	diskUsageLstat = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }
	resp = transport.SubscriptionDiskUsageResponse{}
	if err := (&Agent{}).SubscriptionDiskUsageV1(&transport.SubscriptionDiskUsageRequest{SubscriptionID: 3,
		Sites: []string{"shop.example.test"}}, &resp); err != nil {
		t.Fatal(err)
	}
	if strings.Join(resp.Unknown, "|") != "site files of shop.example.test" {
		t.Fatalf("unknown %q: an unreadable home is not a missing one", resp.Unknown)
	}
	if strings.Join(walked, ",") != shop+","+blog {
		t.Fatalf("walked %v: only the named homes that are there", walked)
	}
}

// Review A-S1: what a site's account stores in its file access root (the
// jail's temporary folder) counts in the subscription's site files; a root
// that cannot be measured is named, never counted as 0.
func TestSubscriptionDiskCountsWhatTheAccountStoresInItsAccessRoot(t *testing.T) {
	oldWalk, oldLstat, oldAccess := diskUsageWalk, diskUsageLstat, diskUsageAccessStorage
	t.Cleanup(func() { diskUsageWalk, diskUsageLstat, diskUsageAccessStorage = oldWalk, oldLstat, oldAccess })
	diskUsageLstat = func(string) (os.FileInfo, error) { return nil, nil }
	diskUsageWalk = func(context.Context, string) (int64, error) { return 100, nil }
	var asked []string
	diskUsageAccessStorage = func(account, domain string) (int64, error) {
		asked = append(asked, account+"@"+domain)
		if domain == "blog.example.test" {
			return 0, os.ErrPermission
		}
		return 7000, nil
	}
	var resp transport.SubscriptionDiskUsageResponse
	if err := (&Agent{}).SubscriptionDiskUsageV1(&transport.SubscriptionDiskUsageRequest{SubscriptionID: 3,
		Sites: []string{"shop.example.test", "blog.example.test"}}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.WebBytes != 100+7000+100 {
		t.Fatalf("web bytes %d, want the two homes and the shop account's stored files", resp.WebBytes)
	}
	if strings.Join(asked, ",") != "shop_example_test@shop.example.test,blog_example_test@blog.example.test" {
		t.Fatalf("asked %v: each site's own account and folder", asked)
	}
	if strings.Join(resp.Unknown, "|") != "file access storage of blog.example.test" {
		t.Fatalf("unknown %q: the root that could not be measured is named", resp.Unknown)
	}
}
