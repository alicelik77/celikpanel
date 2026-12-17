package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// The lab of 15 December 2026: a customer's disk notice ("disk full ...
// suspended on <date>") stayed on the customer's and the administrator's
// screens after the limit had been lifted. A disk notice belongs to its
// episode; when the limit is lifted or raised, or a measurement is under it,
// the next read no longer lists it, with nothing run in between.

func (f *usageFixture) listedUsageKinds(t *testing.T, userID int) (usageList, notificationList []string) {
	t.Helper()
	rec := f.as(t, userID, http.MethodGet, usageNoticesPath, "")
	wantStatus(t, rec, http.StatusOK, "")
	var usage struct {
		Notices []usageNoticeView `json:"notices"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &usage); err != nil {
		t.Fatal(err)
	}
	for _, n := range usage.Notices {
		usageList = append(usageList, n.Kind)
	}
	rec = f.as(t, userID, http.MethodGet, notificationsPath, "")
	wantStatus(t, rec, http.StatusOK, "")
	var report notificationsReport
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	for _, item := range report.Items {
		if item.Source == "usage" {
			notificationList = append(notificationList, item.Kind)
		}
	}
	return usageList, notificationList
}

func hasKind(kinds []string, kind string) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

func newUsageNoticeReadFixture(t *testing.T) (*usageFixture, *fakeDiskMeasurer) {
	t.Helper()
	f := newUsageFixture(t)
	disk := &fakeDiskMeasurer{bytes: map[int]int64{9802: 3 * mib}}
	f.panel.diskMeasurer = disk
	mux := http.NewServeMux()
	mux.HandleFunc(usageNoticesPath, f.panel.handleUsageNotices)
	mux.HandleFunc(usageNoticesPath+"/", f.panel.handleUsageNotices)
	mux.HandleFunc(notificationsPath, f.panel.handleNotifications)
	f.handler = provingAuth(f.panel, mux)
	f.exec(t, `UPDATE subscriptions SET disk_quota_mb = 2 WHERE id = 9802`)
	f.panel.runUsageRound(context.Background())
	for _, user := range []int{9703, 9701} {
		usage, list := f.listedUsageKinds(t, user)
		if !hasKind(usage, noticeDisk100) || !hasKind(list, noticeDisk100) {
			t.Fatalf("user %d: a full disk is not listed: %v / %v", user, usage, list)
		}
	}
	return f, disk
}

func TestDiskNoticeLeavesAtTheNextReadWhenTheLimitIsLifted(t *testing.T) {
	f, _ := newUsageNoticeReadFixture(t)
	// The countdown too, so both kinds that name a suspension date are seen.
	f.now = f.now.Add(5*24*time.Hour + time.Hour)
	f.panel.runUsageRound(context.Background())
	if usage, _ := f.listedUsageKinds(t, 9703); !hasKind(usage, noticeDiskCountdown) {
		t.Fatalf("no countdown listed: %v", usage)
	}

	// The limit is lifted; nothing runs before the next read.
	f.exec(t, `UPDATE subscriptions SET disk_quota_mb = 0 WHERE id = 9802`)
	for _, user := range []int{9703, 9702, 9701} {
		usage, list := f.listedUsageKinds(t, user)
		for _, kind := range []string{noticeDisk100, noticeDiskCountdown} {
			if hasKind(usage, kind) || hasKind(list, kind) {
				t.Fatalf("user %d: %s still listed after the limit was lifted: %v / %v", user, kind, usage, list)
			}
		}
	}
	// Nothing was marked as seen: the read only reads.
	var seen int
	if err := f.panel.db.GetDB().QueryRow(`SELECT COUNT(*) FROM usage_notices WHERE seen_at IS NOT NULL`).Scan(&seen); err != nil || seen != 0 {
		t.Fatalf("seen = %d, %v", seen, err)
	}
}

func TestDiskNoticeLeavesWhenTheLimitIsRaisedOrUsageFalls(t *testing.T) {
	t.Run("raised above the usage", func(t *testing.T) {
		f, _ := newUsageNoticeReadFixture(t)
		f.exec(t, `UPDATE subscriptions SET disk_quota_mb = 10 WHERE id = 9802`)
		if usage, list := f.listedUsageKinds(t, 9703); hasKind(usage, noticeDisk100) || hasKind(list, noticeDisk100) {
			t.Fatalf("still listed after the limit was raised: %v / %v", usage, list)
		}
	})
	t.Run("usage falls under the limit", func(t *testing.T) {
		f, disk := newUsageNoticeReadFixture(t)
		disk.bytes[9802] = mib / 2
		f.panel.requestDiskMeasurement(context.Background(), 9802)
		f.now = f.now.Add(time.Minute)
		f.panel.runUsageRound(context.Background())
		if usage, list := f.listedUsageKinds(t, 9703); hasKind(usage, noticeDisk100) || hasKind(list, noticeDisk100) {
			t.Fatalf("still listed under the limit: %v / %v", usage, list)
		}
	})
	t.Run("still over: still listed", func(t *testing.T) {
		f, _ := newUsageNoticeReadFixture(t)
		f.exec(t, `UPDATE subscriptions SET disk_quota_mb = 1 WHERE id = 9802`)
		if usage, list := f.listedUsageKinds(t, 9703); !hasKind(usage, noticeDisk100) || !hasKind(list, noticeDisk100) {
			t.Fatalf("a full disk under a lowered limit is not listed: %v / %v", usage, list)
		}
	})
}
