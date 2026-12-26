package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Another connection writes between a timed job's first read and its first
// write. The jobs read before they wrote, and SQLite does not wait in that
// case: the round ended with "database is locked" at once. They take the
// write lock first now, so they wait for the other writer to end.
func TestTimedJobsWaitForAnotherWriter(t *testing.T) {
	f := newUsageFixture(t)
	pool := f.panel.db.GetDB()
	var domainID int
	if err := pool.QueryRow(`SELECT id FROM domains ORDER BY id LIMIT 1`).Scan(&domainID); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	for name, job := range map[string]func(context.Context) error{
		"alerts": func(ctx context.Context) error {
			return applyAlertProblems(ctx, pool, problemsWith(diskProblem), alertSettings{DelayMinutes: 5}, now, func() (float64, bool) { return 0, false })
		},
		"traffic": func(ctx context.Context) error {
			return f.panel.commitTrafficBatches(ctx, "", 0, transport.TrafficCollectResponse{Epoch: "e1",
				Batches: []transport.TrafficBatch{{Seq: 1, Items: []transport.TrafficDayBytes{{DomainID: domainID, Day: "2026-12-26", BytesOut: 1}}}}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			holder, err := beginWriteTx(ctx, pool)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- job(ctx) }()
			// While the other writer holds the lock the job neither fails nor ends.
			select {
			case err := <-done:
				_ = holder.Rollback()
				t.Fatalf("the job did not wait for the other writer: %v", err)
			case <-time.After(300 * time.Millisecond):
			}
			if err := holder.Commit(); err != nil && !errors.Is(err, sql.ErrTxDone) {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatalf("the job failed after the other writer had ended: %v", err)
			}
		})
	}
}

// The slow server of 25 December 2026: a writer held the lock longer than the
// 5 s every connection waits by itself. The load sample, the VPN rights and
// webmail's record lost their round, and one single statement could not have
// waited longer either. They are asked together; the holder's own end is the
// only thing that lets them go on.
func TestTimedJobsWaitLongerThanOneConnectionDoes(t *testing.T) {
	f := newUsageFixture(t)
	pool := f.panel.db.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	holder, err := beginWriteTx(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	type ended struct {
		name string
		err  error
	}
	done := make(chan ended, 3)
	for name, job := range map[string]func() error{
		"load sample": func() error { return insertMetricsSample(ctx, pool, metricsRow{at: time.Now()}) },
		"VPN rights":  func() error { return f.panel.reconcileVPNEntitlements(ctx) },
		"webmail":     func() error { return f.panel.saveWebmailAutoRecord(ctx, webmailAutoRecord{}) },
	} {
		go func() { done <- ended{name, job()} }()
	}
	select {
	case job := <-done:
		_ = holder.Rollback()
		t.Fatalf("%s did not wait for the other writer: %v", job.name, job.err)
	case <-time.After(6500 * time.Millisecond):
	}
	if err := holder.Commit(); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		// The VPN job goes on to the Agent, which this fixture does not have;
		// its own writes before that are what is asked here.
		if job := <-done; sqliteBusy(job.err) || job.err != nil && job.name != "VPN rights" {
			t.Errorf("%s failed after the other writer had ended: %v", job.name, job.err)
		}
	}
}
