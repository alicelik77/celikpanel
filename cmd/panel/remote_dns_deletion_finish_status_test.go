package main

import (
	"testing"
	"time"
)

// 13 Dec 2026 (review S1/M2): on a joined server, a deletion whose DNS
// removal the main server confirmed, and whose last attempt to finish here
// failed, is said as a known failure with its next attempt; before any failed
// attempt it is the calm "finishing" answer.
func TestJoinedServerFailedFinishingIsSaidWithItsNextAttempt(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	p := &Panel{remoteDNSDeletionsState: &remoteDNSDeletionScheduler{
		entries: map[int]*remoteDNSDeletionEntry{}, now: func() time.Time { return now }, wake: make(chan struct{}, 1),
	}}
	confirmed := remoteDomainDeletionDNS{Reached: true, Done: true}

	calm := p.remoteDomainDeletionStatus(7, confirmed)
	if calm.Reason != remoteDNSDeletionFinishingReason || calm.FinishFailed || calm.NextCheckAt != "" ||
		calm.Message != remoteDNSDeletionFinishingEnglish {
		t.Fatalf("before any failed attempt: %+v", calm)
	}

	// The main server was still confirming: not a finishing failure.
	p.remoteDNSDeletions().record(7, remoteDNSDeletionConfirmingReason)
	if answer := p.remoteDomainDeletionStatus(7, confirmed); answer.FinishFailed {
		t.Fatalf("an earlier confirming answer was said as a failed finishing: %+v", answer)
	}

	p.remoteDNSDeletions().forget(7)
	p.remoteDNSDeletions().record(7, remoteDNSDeletionFinishingReason)
	failed := p.remoteDomainDeletionStatus(7, confirmed)
	if failed.Reason != remoteDNSDeletionFinishingReason || !failed.FinishFailed ||
		failed.Message != remoteDNSDeletionFinishRetryEnglish {
		t.Fatalf("after a failed finishing attempt: %+v", failed)
	}
	if want := now.Add(remoteDNSDeletionFirstDelay).Format(time.RFC3339); failed.NextCheckAt != want {
		t.Fatalf("next attempt %q, want %q", failed.NextCheckAt, want)
	}
}
