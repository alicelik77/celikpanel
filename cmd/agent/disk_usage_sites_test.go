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
	oldWalk, oldLstat := diskUsageWalk, diskUsageLstat
	t.Cleanup(func() { diskUsageWalk, diskUsageLstat = oldWalk, oldLstat })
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
	if !strings.Contains(unknown, "site files of gone.example.test") || len(resp.Unknown) != 3 {
		t.Fatalf("unknown %q: the missing home and the two names that name no folder must be listed", unknown)
	}
	if strings.Join(walked, ",") != shop+","+blog {
		t.Fatalf("walked %v: only the named homes that are there", walked)
	}
}
