//go:build linux

package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/mailrenewalkit"
	"github.com/alicelik/celikpanel/internal/recoveryruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

type mailEnrollmentPreviewProof interface {
	Revalidate() error
	Close()
}
type mailEnrollmentRPCPreview struct {
	proof      mailEnrollmentPreviewProof
	mode       recoveryruntime.MailRenewalHookMode
	generation string
	timer      mailrenewalkit.TimerState
}

// Setup's review asks this once. On a server with a quarter of a processor (25
// December 2026) it was not answered within the 15 s it had, the review said
// the renewal could not be checked, and the next review passed. One try reads
// two units and two programs from the disk; it has 45 s, and what could not be
// read is asked once more. It only reads. The Panel waits longer than both
// tries (agentRPCMailEnrollmentPreviewTimeout).
const (
	mailEnrollmentPreviewTryLimit = 45 * time.Second
	mailEnrollmentPreviewPause    = 5 * time.Second
	// One unit question has 10 s of its own (runMailEnrollmentSystemctl); the
	// 5 s that the wait for a busy service gives would cut it short.
	mailEnrollmentPreviewUnitLimit = 12 * time.Second
)

func (a *Agent) MailEnrollmentPreviewV1(req *transport.MailEnrollmentSourceRequest, resp *transport.MailEnrollmentPreviewResponse) error {
	return askMailEnrollmentPreviewTwice(resp, func(ctx context.Context) (cause, err error) {
		note := func(err error) {
			if err != nil {
				cause = err
			}
		}
		err = previewMailEnrollmentRPC(ctx, req, resp, buildCommit, func() (mailEnrollmentRPCInspection, error) {
			proof, err := inspectRunningAgentMailHelper()
			note(err)
			return proof, err
		}, func(ctx context.Context) (mailEnrollmentRPCPreview, error) {
			var asked error
			p, err := recoveryruntime.InspectMailEnrollmentPreview(ctx, func(ctx context.Context, unit string) ([]byte, error) {
				raw, err := observeSettledMailEnrollmentUnit(ctx, unit, mailEnrollmentPreviewUnitLimit, 100*time.Millisecond, func(ctx context.Context, unit string) ([]byte, error) {
					return runMailEnrollmentSystemctl(ctx, "show", unit)
				})
				asked = err
				return raw, err
			})
			if err != nil {
				note(err)
				note(asked) // The unit question's own error says more than the shared one.
				return mailEnrollmentRPCPreview{}, err
			}
			return mailEnrollmentRPCPreview{p, p.Mode, p.Generation, p.Timer}, nil
		})
		return cause, err
	})
}

// askMailEnrollmentPreviewTwice asks again, once, only while the answer is
// unknown. A verified answer, a running renewal and a refused request (another
// build) are answers. Each unread try leaves its reason in the Agent's log; the
// Panel gets only the code, as before.
func askMailEnrollmentPreviewTwice(resp *transport.MailEnrollmentPreviewResponse, ask func(context.Context) (cause, err error)) error {
	const tries = 2
	for try := 1; ; try++ {
		ctx, cancel := context.WithTimeout(context.Background(), mailEnrollmentPreviewTryLimit)
		started := time.Now()
		cause, err := ask(ctx)
		ended := ctx.Err()
		cancel()
		if resp == nil || err == nil && resp.State != "unknown" || err != nil && ended == nil {
			return err
		}
		if ended != nil {
			cause = errors.Join(ended, cause)
		}
		reason := "no further detail"
		if cause != nil {
			reason = strings.Join(strings.Fields(cause.Error()), " ")
		}
		log.Printf("setup review: mail certificate renewal could not be checked (try %d of %d, %s): %s: %.400s", try, tries, time.Since(started).Round(100*time.Millisecond), resp.Reason, reason)
		if try == tries {
			return err
		}
		time.Sleep(mailEnrollmentPreviewPause)
	}
}
func previewMailEnrollmentRPC(ctx context.Context, req *transport.MailEnrollmentSourceRequest, resp *transport.MailEnrollmentPreviewResponse, commit string, source func() (mailEnrollmentRPCInspection, error), native func(context.Context) (mailEnrollmentRPCPreview, error)) error {
	if resp == nil {
		return errors.New("mail enrollment preview response is required")
	}
	*resp = transport.MailEnrollmentPreviewResponse{MailEnrollmentSourceResponse: transport.MailEnrollmentSourceResponse{State: "unknown", Reason: "mail_enrollment_native_unverified"}}
	if ctx == nil || req == nil || native == nil || source == nil {
		return errors.New("mail enrollment preview request is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	preview, err := native(ctx)
	if preview.proof != nil {
		defer preview.proof.Close()
	}
	if errors.Is(err, mailrenewalkit.ErrScheduleBusy) {
		resp.State, resp.Reason = "waiting", "mail_enrollment_native_busy"
		return nil
	}
	if err != nil || preview.proof == nil {
		return nil
	}
	switch preview.mode {
	case recoveryruntime.MailRenewalHookAbsent, recoveryruntime.MailRenewalHookLegacy:
		if preview.generation != "" || preview.timer != (mailrenewalkit.TimerState{Enablement: "absent", Activity: "inactive"}) {
			return nil
		}
	case recoveryruntime.MailRenewalHookIndependent:
		if !recoveryruntime.ValidDigest(preview.generation) || (preview.timer.Enablement != "enabled" && preview.timer.Enablement != "disabled") || (preview.timer.Activity != "active" && preview.timer.Activity != "inactive") {
			return nil
		}
	default:
		return nil
	}
	var observed transport.MailEnrollmentSourceResponse
	if err := inspectMailEnrollmentSourceRPC(ctx, req, &observed, commit, source); err != nil {
		return err
	}
	if observed.State != "verified" {
		resp.Reason = observed.Reason
		return nil
	}
	if preview.proof.Revalidate() != nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	*resp = transport.MailEnrollmentPreviewResponse{MailEnrollmentSourceResponse: observed, NativeMode: string(preview.mode), ExistingGeneration: preview.generation, TimerEnablement: preview.timer.Enablement, TimerActivity: preview.timer.Activity}
	resp.ObservedAt = time.Now().UTC()
	return nil
}
