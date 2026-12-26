//go:build linux

package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// 26 December 2026: a renewal question that ran out of time was reported as
// "not ready", so a slow server's owner was sent to repair a certificate that
// needed nothing.
func TestSetupRenewalWithoutAnAnswerIsNotKnown(t *testing.T) {
	ended, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if ready, err := setupRenewalScheduleReady(ended, "panel.example.test", "standalone"); ready || !errors.Is(err, errSetupRenewalNotAnswered) {
		t.Fatalf("ready %v, error %v", ready, err)
	}
	// An answered "no" stays an answer.
	if ready, err := setupRenewalScheduleReady(context.Background(), "panel.example.test", "manual"); ready || err != nil {
		t.Fatalf("ready %v, error %v", ready, err)
	}
}
