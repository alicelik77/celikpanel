package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

// D-053: a subscription's site files are the sum over the homes of its sites
// (<sites>/<domain>), named by the Panel from its own rows. A site whose
// home is not there is a part that could not be counted: the measurement is
// partial, and a partial measurement under the limit lifts nothing (D-044:
// read-only is never silently lifted).

func TestDiskRequestNamesTheSubscriptionsOwnSitesFromTheDatabase(t *testing.T) {
	f := newUsageFixture(t)
	ctx := context.Background()
	req, err := diskMeasurementRequest(ctx, f.panel.db.GetDB(), 9802)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	if err := f.panel.db.GetDB().QueryRow(`SELECT name FROM domains WHERE id = 9902`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if strings.Join(req.Sites, ",") != name {
		t.Fatalf("sites %v, want only %s (the subscription's own site, by its stored name)", req.Sites, name)
	}
	// A domain without a site (no document root) names no folder.
	f.exec(t, `UPDATE sites SET document_root = '' WHERE domain_id = 9902`)
	if req, err := diskMeasurementRequest(ctx, f.panel.db.GetDB(), 9802); err != nil || len(req.Sites) != 0 {
		t.Fatalf("sites %v %v", req.Sites, err)
	}
}

func TestDiskPartialMeasurementUnderTheLimitLiftsNothing(t *testing.T) {
	f := newUsageFixture(t)
	ctx := context.Background()
	disk := &fakeDiskMeasurer{bytes: map[int]int64{9802: 3 * mib}}
	f.panel.diskMeasurer = disk
	f.exec(t, `UPDATE subscriptions SET disk_quota_mb = 2 WHERE id = 9802`)
	f.panel.runUsageRound(ctx)
	if blocked, _ := subscriptionUploadsBlocked(ctx, f.panel.db.GetDB(), 9802); !blocked {
		t.Fatal("uploads are not blocked on a full disk")
	}

	// A site's home is missing: what is counted is under the limit, but it
	// is only a lower bound. Nothing is lifted.
	disk.bytes[9802] = 1 * mib
	disk.unknown = []string{"site files of customer.matrix.test"}
	f.now = f.now.Add(diskMeasureInterval + time.Hour)
	f.panel.runUsageRound(ctx)
	view, err := loadSubscriptionDiskView(ctx, f.panel.db.GetDB(), 9802)
	if err != nil || view.State != "partial" || !strings.Contains(view.Detail, "site files of customer.matrix.test") {
		t.Fatalf("view = %+v, %v", view, err)
	}
	if blocked, _ := subscriptionUploadsBlocked(ctx, f.panel.db.GetDB(), 9802); !blocked {
		t.Fatal("a partial measurement lifted read-only")
	}

	// A whole measurement under the limit lifts it.
	disk.unknown = nil
	f.now = f.now.Add(diskMeasureInterval + time.Hour)
	f.panel.runUsageRound(ctx)
	if blocked, _ := subscriptionUploadsBlocked(ctx, f.panel.db.GetDB(), 9802); blocked {
		t.Fatal("a whole measurement under the limit did not lift read-only")
	}
}
