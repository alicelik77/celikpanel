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
