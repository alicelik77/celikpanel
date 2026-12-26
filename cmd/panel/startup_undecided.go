package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

// A start after a power cut while the Agent has not decided the interrupted
// job yet (real-system check of 26 December 2026, finding 1).
//
// The server lost power inside a package installation. Panel and Agent
// started together; systemd was still "starting", so the Agent put its own
// decision about the interrupted job off (cmd/agent/host_boot_recovery.go: it
// asks every few seconds, at most five minutes). In that same second the
// Panel's startup recovery asked it to cancel the job, was refused, and gave
// up for the life of the process. The Agent decided a few seconds later;
// nobody asked it again, so the Components page went on saying "installing"
// and every component change stayed refused until a person restarted the
// Panel on the command line.
//
// The Agent now names that state by its own code, and the Panel asks again by
// itself, in the background, for the Agent's own bound and a margin. Nothing
// is changed while it waits, and the component changes stay closed the whole
// time: the mark is taken away only by a reconciliation that ran to its end.
// Any other error keeps the answer it always had.
//
// Elektrik kesintisinden sonra Agent yarım kalan işe henüz karar vermediyse,
// panel arka planda kendiliğinden yeniden sorar. Beklerken hiçbir şey
// değişmez ve bileşen değişiklikleri kapalı kalır.

const (
	// The row's phase as shown while the Panel waits (presentation only) and
	// the reason a refused change names meanwhile.
	serviceOperationStartupDecidingPhase      = "startup_deciding"
	serviceOperationBusyReasonStartupDeciding = "startup_deciding"
)

var (
	// startupUndecidedBound: the Agent's own window (five minutes) and a
	// margin for its decision and one more question.
	startupUndecidedBound = newTunableDuration(7 * time.Minute)
	startupUndecidedPause = newTunableDuration(3 * time.Second)
)

// undecidedAgentMutationError: the Agent has not decided the job a restart
// interrupted. It carries the job's request identity.
type undecidedAgentMutationError struct{ requestID string }

func undecidedAgentMutation(job *agentMutationJob) error {
	if job == nil {
		return &undecidedAgentMutationError{}
	}
	return &undecidedAgentMutationError{requestID: job.RequestID}
}

func (e *undecidedAgentMutationError) Error() string {
	return fmt.Sprintf("the agent has not decided the interrupted mutation %s yet", e.requestID)
}

// Is: a running panel settling one row asks again too (D1); nothing was
// changed.
func (e *undecidedAgentMutationError) Is(target error) bool {
	return target == errRecoveryHostLeaseHeld
}

func agentMutationUndecided(err error) (*undecidedAgentMutationError, bool) {
	var undecided *undecidedAgentMutationError
	return undecided, errors.As(err, &undecided)
}

// undecidedRetryKey carries the identity of the job a retried reconciliation
// is about. Management is open by then, so another job that holds the Agent
// belongs to work that began after the start and is never cancelled here.
type undecidedRetryKey struct{}

func undecidedRetryAdmitsJob(ctx context.Context, job *agentMutationJob) error {
	expected, retry := ctx.Value(undecidedRetryKey{}).(string)
	if !retry || job == nil || !agentMutationActive(job.Status) || job.RequestID == expected {
		return nil
	}
	return &recoveryHostLeaseHeldError{message: fmt.Sprintf(
		"agent mutation %s began after this start and holds the host", job.RequestID,
	)}
}

// holdServiceOperationsForAgentDecision closes the component changes and
// shows the interrupted row as waiting for the Agent. It reports whether err
// was that state; any other error is the caller's, as before.
func (p *Panel) holdServiceOperationsForAgentDecision(err error) bool {
	undecided, ok := agentMutationUndecided(err)
	if !ok {
		return false
	}
	p.replaceSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryWaiting, undecided)
	ctx, cancel := context.WithTimeout(context.Background(), panelMutationFinishTimeout)
	defer cancel()
	if op, readErr := p.activeServiceOperation(ctx); readErr == nil && op != nil {
		noteServiceOperationSettle(*op, serviceOperationStartupDecidingPhase)
	}
	log.Printf(
		"startup: the Agent waits for this server to finish starting before it decides the interrupted change %s; "+
			"component changes stay closed and the Panel asks again by itself for up to %s; nobody needs to act",
		undecided.requestID, startupUndecidedBound.get(),
	)
	return true
}

// startUndecidedStartupRecovery starts the background wait when, and only
// when, this start left the interrupted change to the Agent's decision.
func (p *Panel) startUndecidedStartupRecovery(ctx context.Context) bool {
	entry, held := p.subsystemDegraded(degradedSubsystemServiceOperations)
	if !held || entry.Code != errCodeStartupRecoveryWaiting {
		return false
	}
	go func() {
		p.runUndecidedStartupRecovery(ctx, entry.requestID)
		// Decided, but not provable yet: startup_packages.go goes on.
		p.startStartupPackages(ctx)
	}()
	return true
}

func (p *Panel) runUndecidedStartupRecovery(ctx context.Context, requestID string) {
	started := time.Now()
	deadline := started.Add(startupUndecidedBound.get())
	attemptCtx := context.WithValue(ctx, undecidedRetryKey{}, requestID)
	for {
		if !waitStartupDeferredRetry(ctx, startupUndecidedPause.get()) {
			// The Panel stops: nothing was changed, the next start asks again.
			return
		}
		recovered, err := p.recoverInterruptedServiceOperations(attemptCtx)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			p.endUndecidedStartupRecovery(nil)
			log.Printf(
				"startup: the interrupted change %s was decided after %s and reconciled (%d ended); component changes are open again",
				requestID, time.Since(started).Round(time.Second), recovered,
			)
			return
		}
		// A reconciliation that failed after a privileged step is never
		// asked again (D1 review, finding 5).
		var afterSync *recoveryAfterSyncError
		if !errors.As(err, &afterSync) && errors.Is(err, errRecoveryHostLeaseHeld) && time.Now().Before(deadline) {
			continue
		}
		p.endUndecidedStartupRecovery(err)
		log.Printf(
			"DEGRADED %s: failed to recover interrupted service operations after waiting %s for the Agent: %v; "+
				"the server administrator checks the Agent (systemctl status celikpanel-agent); restarting celikpanel-panel asks again",
			degradedSubsystemServiceOperations, time.Since(started).Round(time.Second), err,
		)
		return
	}
}

// endUndecidedStartupRecovery opens the component changes after a completed
// reconciliation, or puts the ordinary closed state in place of the wait and
// says of the row that it could not be settled (Problems now names the step).
func (p *Panel) endUndecidedStartupRecovery(cause error) {
	var waiting []string
	serviceOperationSettles.Range(func(key, value any) bool {
		if value.(serviceOperationSettle).Phase == serviceOperationStartupDecidingPhase {
			waiting = append(waiting, key.(string))
		}
		return true
	})
	if cause == nil {
		for _, id := range waiting {
			clearServiceOperationSettle(id)
		}
		p.clearSubsystemDegraded(degradedSubsystemServiceOperations)
		return
	}
	p.replaceSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryFailed, cause)
	for _, id := range waiting {
		if value, ok := serviceOperationSettles.Load(id); ok {
			settle := value.(serviceOperationSettle)
			noteServiceOperationUnsettled(serviceOperation{ID: id, Kind: settle.Kind, ServiceID: settle.ServiceID})
		}
	}
}

// serviceOperationsWaitForAgent: the component changes are closed only until
// the Agent has decided the interrupted change; it ends by itself.
func (p *Panel) serviceOperationsWaitForAgent() bool {
	entry, held := p.subsystemDegraded(degradedSubsystemServiceOperations)
	return held && entry.Code == errCodeStartupRecoveryWaiting
}

// undecidedStartupCertificateDeferral hands the certificate step refused for
// the same undecided job to the bounded retry that already repeats its mail
// part and every pending activation (startup_deferred_mail.go). The rest of
// that step (removing lineages no record names, rewriting every site file)
// must not overlap an owner's change once management is open; like after any
// other refusal it runs at the next Panel start.
func (p *Panel) undecidedStartupCertificateDeferral(ctx context.Context) startupCertificateDeferral {
	deferral := startupCertificateDeferral{deferred: true}
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT sc.domain_id FROM ssl_certificates sc
		JOIN sites s ON s.domain_id = sc.domain_id
		WHERE sc.status = 'active' AND sc.renewal_status IN (?, ?)
		  AND COALESCE(s.project_type, 'php') <> 'dnsonly'
		ORDER BY sc.domain_id LIMIT ?`,
		sslPendingActivation, sslPendingDependents, maxStartupHostedVhosts)
	if err != nil {
		log.Printf("startup: pending certificate activations could not be listed for the later retry: %v", err)
		return deferral
	}
	defer rows.Close()
	for rows.Next() {
		var domainID int
		if err := rows.Scan(&domainID); err != nil {
			log.Printf("startup: pending certificate activations could not be read for the later retry: %v", err)
			return deferral
		}
		deferral.pendingDomains = append(deferral.pendingDomains, domainID)
	}
	if err := rows.Err(); err != nil {
		log.Printf("startup: pending certificate activations could not be read for the later retry: %v", err)
	}
	return deferral
}

// startupStepWaitsForAgent reports, and logs once per step, that a startup
// step was refused only because the Agent has not decided the interrupted
// change; the step's own repetition follows it.
func startupStepWaitsForAgent(step string, err error) bool {
	if _, undecided := agentMutationUndecided(err); !undecided {
		return false
	}
	log.Printf("startup: the %s step waits for the Agent's decision too and is repeated by itself; nothing was changed: %v", step, err)
	return true
}
