package main

import (
	"context"
	"testing"
	"time"
)

// Real-system re-try, 27 December 2026: saving the setup plan answered
// "database is locked" at once, because it read first and wrote after, and
// SQLite does not wait at that step. Each of these runs from an owner's click
// while another writer holds the database for a moment, and waits for it.
func TestSetupWritesWaitForAnotherWriter(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(context.Context, *Panel, serverSetupState) error
	}{
		{"the setup plan is saved", func(ctx context.Context, p *Panel, state serverSetupState) error {
			_, err := p.saveServerSetupDraft(ctx, state.Revision, state.Draft)
			return err
		}},
		{"a connection to another server is prepared", func(ctx context.Context, p *Panel, _ serverSetupState) error {
			_, err := p.prepareRemoteDNSConnection(ctx, "https://panel.example.test:1923", "code", "label")
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f, state := setupOperationFixture(t)
			ctx := context.Background()
			holder, err := beginDNSWriteTx(ctx, f.database.GetDB())
			if err != nil {
				t.Fatal(err)
			}
			released := make(chan error, 1)
			go func() {
				time.Sleep(300 * time.Millisecond)
				released <- holder.Commit()
			}()
			if err := test.run(ctx, f.panel, state); err != nil {
				t.Errorf("not saved while another writer held the database for a moment: %v", err)
			}
			if err := <-released; err != nil {
				t.Fatal(err)
			}
		})
	}
}
