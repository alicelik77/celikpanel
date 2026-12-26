package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
)

func fakeHostAnswers(t *testing.T, answers ...error) (*int, *time.Time) {
	t.Helper()
	asked, clock := 0, time.Date(2026, 12, 25, 20, 0, 0, 0, time.UTC)
	oldDetect, oldWait := detectHostPlatform, hostProfileChangeWait
	t.Cleanup(func() { detectHostPlatform, hostProfileChangeWait = oldDetect, oldWait })
	detectHostPlatform = func() (hostplatform.Profile, error) {
		err := answers[min(asked, len(answers)-1)]
		asked++
		clock = clock.Add(30 * time.Second)
		return hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT}, err
	}
	hostProfileChangeWait.now = func() time.Time { return clock }
	hostProfileChangeWait.sleep = func(_ context.Context, pause time.Duration) { clock = clock.Add(pause) }
	return &asked, &clock
}

// 25 December 2026: setup installed the spam filter, one question to a busy
// systemd had no answer in 3 s and the whole setup stopped. A change that has
// not begun waits for the answer; nothing is lost by it.
func TestAChangeWaitsForASystemdThatGivesNoAnswer(t *testing.T) {
	asked, _ := fakeHostAnswers(t, hostplatform.ErrNoAnswer, hostplatform.ErrNoAnswer, nil)
	if _, err := hostFamilyProfileForChange(context.Background(), "apt"); err != nil || *asked != 3 {
		t.Fatalf("the change stopped after %d questions: %v", *asked, err)
	}
}

func TestAChangeEndsItsWaitAndNamesSystemd(t *testing.T) {
	_, clock := fakeHostAnswers(t, hostplatform.ErrNoAnswer)
	started := *clock
	var resp InstallServiceResponse
	if err := new(Agent).installServiceWith(context.Background(), &InstallServiceRequest{ID: "rspamd"}, core.GetManagedServiceByID("rspamd"), nil, "", "", &resp); err != nil {
		t.Fatal(err)
	}
	if !hostplatform.SaysNoAnswer(resp.Error) {
		t.Fatalf("the install stopped with %q", resp.Error)
	}
	if waited := clock.Sub(started); waited < 10*time.Minute || waited > 12*time.Minute {
		t.Fatalf("the install waited %s", waited)
	}
}

func TestAnAnsweredRefusalOrACancelledChangeDoesNotWait(t *testing.T) {
	asked, _ := fakeHostAnswers(t, errors.New("no supported package manager"))
	if _, err := hostProfileForChange(context.Background()); err == nil || *asked != 1 {
		t.Fatalf("an answered refusal was asked %d times: %v", *asked, err)
	}
	asked, _ = fakeHostAnswers(t, hostplatform.ErrNoAnswer)
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := hostProfileForChange(ended); err == nil || *asked != 1 {
		t.Fatalf("a cancelled change was asked %d times: %v", *asked, err)
	}
}

// The update check says that systemd did not answer; never that this server
// cannot be updated.
func TestUpdateCheckNamesASystemdThatGaveNoAnswer(t *testing.T) {
	fakeHostAnswers(t, hostplatform.ErrNoAnswer)
	if err := verifySystemUpdateHostPolicy(); !hostplatform.SaysNoAnswer(sanitizedSystemUpdateError(err)) {
		t.Fatalf("the check said %v", err)
	}
}
