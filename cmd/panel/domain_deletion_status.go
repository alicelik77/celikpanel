package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

type domainDeletionStatusSnapshot struct {
	domain       string
	marked       bool
	inconsistent bool
	candidate    bool
	lease        dnsZoneEngineLease
	state        dnsZoneSyncState
	engine       dnsEngineDBState
	// failure is the last verified stage failure kept with the marker.
	failure domainDeletionFailureRecord
	failed  bool
	// dnsRemoved: the zone's removal was published and verified (its
	// deletion marker retired, no zone, no publication pending), for example
	// by the automatic re-check after the backup caught up; the rest of the
	// deletion is finished by reconcileLocalDNSDeletionsOnce (alpha.128).
	dnsRemoved bool
	// ahead (alpha.129): the zone's exact pending publication is an earlier
	// change of the same zone (for example its creation) that the saved
	// removal waits for; lease, state and engine are then that publication's.
	ahead bool
	// dnsWaiting: the removal is saved and held behind another zone's
	// exact publication; dnsFailed: the removal ended with an error that is
	// not a hold (domain_deletion_pending_dns.go).
	dnsWaiting bool
	dnsFailed  bool
	// parentZone: the DNS step is a subdomain's removal from its parent's
	// zone (domain_deletion_parent_zone.go).
	parentZone bool
	// dnsHeldAlone: the removal is saved and held with no other publication
	// pending (the backup's zone-list wait; domainDeletionPairWaitStatus).
	dnsHeldAlone bool
	// dnsHostBusy: the removal is saved; the Agent refused its publication
	// because the server was busy (its package manager or another change),
	// and no other publication is pending (domainDeletionHostBusyStatus).
	dnsHostBusy bool
	// remote: a joined server's deletion (the zone is on the main DNS
	// server); remoteDNS is what its saved records say.
	remote    bool
	remoteDNS remoteDomainDeletionDNS
}

// domainDeletionDNSStageDone is the stage of a deletion whose DNS removal is
// complete while its later stages have not run yet.
const domainDeletionDNSStageDone = "dns_removed"

// domainDeletionDNSRemovalConfirmedReason names that state for the screen.
const domainDeletionDNSRemovalConfirmedReason = "dns_removal_confirmed"

const domainDeletionDNSRemovedEnglish = "The DNS removal of this domain is complete and verified (on the backup DNS server too, when this server has one). This server finishes the rest of the deletion by itself within a minute; nobody needs to do anything. If this message stays for more than ten minutes, use “Retry this deletion”."

// domainDeletionDNSRemovalConfirmed reports a zone whose deletion was applied
// exactly: no zone row, no publication lease of either version, and an
// applied deletion in its sync state (a domain that never had a zone is not
// reported as removed). Read only.
func domainDeletionDNSRemovalConfirmed(ctx context.Context, tx *sql.Tx, zone string) (bool, error) {
	var zones, leases int
	if err := tx.QueryRowContext(ctx, `
		SELECT (SELECT count(*) FROM pdns_domains WHERE name = ?),
		       (SELECT count(*) FROM dns_zone_engine_leases WHERE zone_name = ?)`,
		zone, zone).Scan(&zones, &leases); err != nil {
		return false, err
	}
	if zones != 0 || leases != 0 {
		return false, nil
	}
	state, err := readDNSZoneSyncState(ctx, tx, zone)
	if errors.Is(err, sql.ErrNoRows) {
		// Retiring the deletion marker also removes the applied tombstone
		// (migration 032); the active engine's application row keeps the
		// applied deletion.
		var applied int
		if err := tx.QueryRowContext(ctx, `
			SELECT count(*) FROM dns_zone_engine_applications a
			JOIN dns_engine_state e ON e.singleton_id = 1
			WHERE a.zone_name = ? AND a.applied_action = 'delete'
			  AND a.engine = e.active_engine`, zone).Scan(&applied); err != nil {
			return false, err
		}
		return applied == 1, nil
	}
	if err != nil {
		return false, err
	}
	return !state.hasLease() && state.DesiredAction == "delete" && state.Status == "applied" &&
		state.AppliedGeneration == state.DesiredGeneration, nil
}

func (p *Panel) readDomainDeletionStatusSnapshot(ctx context.Context, domainID int) (domainDeletionStatusSnapshot, error) {
	var snapshot domainDeletionStatusSnapshot
	tx, err := p.db.GetDB().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return snapshot, err
	}
	defer tx.Rollback()

	var status, mode string
	var parent sql.NullInt64
	err = tx.QueryRowContext(ctx, `
        SELECT d.name, d.status, d.dns_management, d.parent_domain_id
        FROM domains d
        JOIN domain_deletion_operations op ON op.domain_id = d.id
        WHERE d.id = ?`, domainID).Scan(&snapshot.domain, &status, &mode, &parent)
	if errors.Is(err, sql.ErrNoRows) {
		return snapshot, nil
	}
	if err != nil {
		return snapshot, err
	}
	snapshot.marked = true
	if status != domainDeletionLedgerStatus {
		snapshot.inconsistent = true
		return snapshot, nil
	}
	snapshot.failure, snapshot.failed, err = readDomainDeletionFailure(ctx, tx, domainID, snapshot.domain)
	if err != nil {
		return snapshot, err
	}
	if snapshot.failed {
		// The latest attempt stopped at a recorded stage; the DNS stage was
		// not reached in that attempt, so no DNS evidence supersedes it.
		return snapshot, nil
	}
	if mode == setupDNSModeExisting {
		snapshot.remote = true
		snapshot.remoteDNS, err = readRemoteDomainDeletionDNS(ctx, tx, domainID, snapshot.domain)
		return snapshot, err
	}
	if mode == setupDNSModeLocal && parent.Valid {
		// A subdomain's records live in its parent's zone (beta lab A.11).
		err = readLocalSubdomainDeletionDNS(ctx, tx, &snapshot, domainID, parent.Int64)
		return snapshot, err
	}
	if mode != setupDNSModeLocal {
		return snapshot, nil
	}

	var markerType string
	err = tx.QueryRowContext(ctx, `SELECT zone_type FROM dns_zone_deletion_markers WHERE zone_name = ?`, snapshot.domain).Scan(&markerType)
	if errors.Is(err, sql.ErrNoRows) {
		snapshot.dnsRemoved, err = domainDeletionDNSRemovalConfirmed(ctx, tx, snapshot.domain)
		return snapshot, err
	}
	if err != nil {
		return snapshot, err
	}
	state, err := readDNSZoneSyncState(ctx, tx, snapshot.domain)
	if errors.Is(err, sql.ErrNoRows) {
		return snapshot, nil
	}
	if err != nil {
		return snapshot, err
	}
	lease, err := readDNSZoneEngineLease(ctx, tx, snapshot.domain)
	if errors.Is(err, sql.ErrNoRows) {
		// The saved removal's state (alpha.140): which exact generation the
		// held-zone reconciler would publish.
		snapshot.state = state
		snapshot.dnsWaiting, snapshot.dnsHeldAlone, snapshot.dnsHostBusy, snapshot.dnsFailed, err = domainDeletionDNSWithoutLease(ctx, tx, state)
		return snapshot, err
	}
	if err != nil {
		return snapshot, err
	}
	engineState, err := readDNSEngineDBState(ctx, tx)
	if err != nil {
		return snapshot, err
	}
	if state.ZoneName == snapshot.domain && state.Status == "pending" &&
		engineState.CurrentSwitchID == "" &&
		engineState.ActiveEngine == lease.Engine && engineState.EngineEpoch == lease.EngineEpoch &&
		state.DesiredAction == "delete" && !state.SourceDomainID.Valid &&
		state.DesiredGeneration > state.AppliedGeneration &&
		state.DesiredZoneType == markerType &&
		lease.valid() && lease.ZoneName == snapshot.domain &&
		// Either managed primary engine can hold a zone-sync V3 deletion
		// pending on its peer proof (a PowerDNS primary uses the same
		// typed codes); the lease must still name the active engine.
		(lease.Engine == transport.DNSEngineBIND || lease.Engine == transport.DNSEnginePowerDNS) &&
		lease.DesiredAction == "delete" &&
		lease.DesiredGeneration == state.DesiredGeneration &&
		lease.DesiredZoneType == markerType {
		snapshot.candidate = true
		snapshot.lease = lease
		snapshot.state = state
		snapshot.engine = engineState
	} else if domainDeletionAheadLease(snapshot.domain, state, lease, engineState) {
		snapshot.ahead = true
		snapshot.lease = lease
		snapshot.state = state
		snapshot.engine = engineState
	}
	return snapshot, nil
}

func sameDomainDeletionStatusSnapshot(a, b domainDeletionStatusSnapshot) bool {
	return a.marked && b.marked && a.candidate == b.candidate && a.ahead == b.ahead &&
		(a.candidate || a.ahead) &&
		a.domain == b.domain && a.lease == b.lease &&
		a.state == b.state && a.engine == b.engine
}

type domainDeletionStatusResponse struct {
	Status string `json:"status"`
	Stage  string `json:"stage"`
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Step: while this server's request runs (stage "running"), the stage
	// it is at now, for the progress window's live step. Read only.
	Step string `json:"step,omitempty"`
	// ErrorLine is the bounded first line of a verified stage failure.
	ErrorLine string `json:"error_line,omitempty"`
	Message   string `json:"message"`
	// FollowUp and NextCheckAt (alpha.133): for a DNS step pending on a
	// reviewed peer reason, what happens next, from the reconciler's state
	// of that exact publication (domainDeletionDNSFollowUp). The screen says
	// "nobody needs to do anything" only for "automatic".
	FollowUp    string `json:"follow_up,omitempty"`
	NextCheckAt string `json:"next_check_at,omitempty"`
	// Databases (alpha.134): the accepted plan's choice for the domain's
	// databases, "keep" or "delete"; absent when no plan is saved.
	Databases string `json:"databases,omitempty"`
	// FinishFailed (13 Dec 2026): the removal from DNS is confirmed and the
	// last attempt to finish the rest of the deletion did not succeed; the
	// server tries again by itself at NextCheckAt. A known failure that is
	// being retried, never "finishes within a minute" (D-024). Read from what
	// the server already keeps: this server's finishing record, or a joined
	// server's scheduler. FinishFailures is how many attempts failed in a row,
	// where the server counts them (this server's own finishing).
	FinishFailed   bool `json:"finish_failed,omitempty"`
	FinishFailures int  `json:"finish_failures,omitempty"`
}

// handleDomainDeletionStatus only observes the saved domain marker, V3 lease,
// and exact Agent job. It never reconciles a lease or starts deletion work.
func (p *Panel) handleDomainDeletionStatus(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		rejectRouteMethod(w, []string{http.MethodGet})
		return
	}
	snapshot, err := p.readDomainDeletionStatusSnapshot(r.Context(), domainID)
	if err != nil {
		log.Printf("read domain deletion status: %v", err)
		writeServerError(w, errors.New("domain deletion status could not be read"))
		return
	}
	if !snapshot.marked {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// alpha.134: every answer names the accepted plan's choice for the
	// domain's databases, so a retry's question says what it carries out.
	var choice string
	if plan, ok := readDomainDeletionPlan(r.Context(), p.db.GetDB(), domainID, snapshot.domain); ok {
		choice = plan.Databases
	}
	admin := currentCaller(r).hasAccountRole(roleAdmin)
	encode := func(answer domainDeletionStatusResponse) {
		answer.Databases = choice
		// Review minor 9 (14 December 2026): a stage's error line is the
		// server's own and can name its paths or another site's parts; the
		// administrator reads it, anybody else the reason's sentence.
		if !admin {
			answer.ErrorLine = ""
		}
		_ = json.NewEncoder(w).Encode(answer)
	}
	if snapshot.inconsistent {
		encode(domainDeletionStatusResponse{
			Status: domainDeletionPendingStatus, Stage: domainDeletionMarkerCheckStage,
			Reason:  domainDeletionMarkerInconsistentReason,
			Message: domainDeletionMarkerInconsistentEnglish,
		})
		return
	}
	if p.deletionsRunning.isRunning(domainID) {
		// The request is still working and re-checks by itself; what it
		// saved so far is not its outcome (D-024).
		encode(domainDeletionStatusResponse{
			Status: domainDeletionPendingStatus, Stage: domainDeletionRunningStage,
			Reason:  domainDeletionRunningReason,
			Step:    p.deletionsRunning.step(domainID),
			Message: domainDeletionRunningEnglish,
		})
		return
	}
	// Whatever stopped it, a deletion of a domain that has subdomains goes on
	// only once they are gone (domain_subdomains.go).
	if held, ok, err := p.domainDeletionSubdomainsStatus(r.Context(), currentCaller(r), domainID, snapshot.domain); err != nil {
		writeServerError(w, err)
		return
	} else if ok {
		encode(held)
		return
	}
	if snapshot.failed {
		encode(domainDeletionStatusResponse{
			Status: domainDeletionStatusFailed, Stage: snapshot.failure.Stage,
			Reason: snapshot.failure.Reason, ErrorLine: snapshot.failure.ErrorLine,
			Detail:  domainDeletionFailureDetail(r, snapshot.domain, snapshot.failure.Reason),
			Message: domainDeletionFailureEnglish(snapshot.failure.Stage, snapshot.failure.Reason),
		})
		return
	}
	if snapshot.remote {
		encode(p.remoteDomainDeletionStatus(domainID, snapshot.remoteDNS))
		return
	}
	if snapshot.dnsRemoved {
		// A failing finish is said, not hidden; from the third failure with
		// its stage, error line and the person's retry (D-024).
		encode(domainDeletionFinishStatus(
			readDomainDeletionFinishRecord(r.Context(), p.db.GetDB(), domainID, snapshot.domain)))
		return
	}
	if snapshot.dnsFailed {
		reason, message := domainDeletionDNSRemovalFailedReason, domainDeletionDNSRemovalFailedEnglish
		if snapshot.parentZone {
			// A later publication of the parent's zone still finishes it.
			reason, message = domainDeletionDNSParentRemovalFailedReason, domainDeletionDNSParentRemovalFailedEnglish
		}
		encode(domainDeletionStatusResponse{
			Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
			Reason: reason, Message: message,
		})
		return
	}
	if snapshot.dnsWaiting {
		encode(p.domainDeletionDNSWaitingStatus())
		return
	}
	if snapshot.dnsHeldAlone {
		if result, waiting := p.domainDeletionPairWaitStatus(r.Context(), snapshot.state); waiting {
			encode(result)
			return
		}
	}
	if snapshot.dnsHostBusy {
		if result, waiting := p.domainDeletionHostBusyStatus(snapshot.state); waiting {
			encode(result)
			return
		}
	}
	// No running request, no recorded failure and no DNS step waiting on
	// its own: the deletion stopped before it finished (D-024: never an
	// untyped answer; the next action is the same deletion again).
	result := domainDeletionIncompleteStatus()
	if snapshot.candidate {
		statusCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		job, hold, statusErr := p.statusAgentMutationWithHold(statusCtx, snapshot.lease.RequestID)
		cancel()
		if statusErr == nil && hold != "" && job != nil && agentMutationActive(job.Status) &&
			validateAgentMutationIdentity(job, snapshot.lease.identity()) == nil {
			// The exact DNS removal is frozen by the Agent's hold: name it and
			// the owner's next step instead of "unknown" (D-024).
			result.Status = domainDeletionPendingStatus
			result.Stage = "dns_cleanup"
			result.Reason = dnsPublicationAgentHeldReason
			result.Message = dnsPublicationAgentHeldEnglish
			after, rereadErr := p.readDomainDeletionStatusSnapshot(r.Context(), domainID)
			if rereadErr != nil || !sameDomainDeletionStatusSnapshot(snapshot, after) {
				result = domainDeletionChangingStatus()
			}
		} else if recheck, ok := p.domainDeletionRecheckRunningStatus(snapshot.lease); ok && statusErr == nil &&
			job != nil && job.Status == agentMutationRunning &&
			validateAgentMutationIdentity(job, snapshot.lease.identity()) == nil {
			// A re-check of the exact pending DNS removal is running now
			// (the Panel's own, or a person's retry): while it runs the job is
			// running, not pending. alpha.133 lab: every such poll answered
			// "stopped, nothing more happens by itself" between two truthful
			// answers. The reason the reconciler last read stays shown while
			// it is re-checked (D-024: a known state is kept while its outcome
			// is reconciled). A running job the reconciler does not track
			// keeps the conservative answer below.
			result = recheck
			result.FollowUp, result.NextCheckAt = p.domainDeletionDNSFollowUp(snapshot.lease, p.dnsPendingPublicationCode(snapshot.lease))
			after, rereadErr := p.readDomainDeletionStatusSnapshot(r.Context(), domainID)
			if rereadErr != nil || !sameDomainDeletionStatusSnapshot(snapshot, after) {
				result = domainDeletionChangingStatus()
			}
		} else if statusErr == nil && validateDNSZoneSyncV3PendingJob(job, snapshot.lease.identity()) == nil {
			// The exact DNS removal is pending; only a reviewed code of its
			// job names a reason (a raw job error is never shown).
			result = domainDeletionStatusResponse{
				Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
				Message: "The DNS removal of this deletion is still pending. The server administrator should inspect the saved operation before retrying this same deletion.",
			}
			after, rereadErr := p.readDomainDeletionStatusSnapshot(r.Context(), domainID)
			if rereadErr != nil || !sameDomainDeletionStatusSnapshot(snapshot, after) {
				result = domainDeletionChangingStatus()
			} else if reason, detail, message, ok := dnsPeerPendingGuidance(
				dnsZoneV3PendingCodeFromJob(job),
			); ok {
				result.Reason = reason
				result.Detail = detail
				result.Message = p.domainDeletionDNSMessage(snapshot.lease, dnsZoneV3PendingCodeFromJob(job), message)
				result.FollowUp, result.NextCheckAt = p.domainDeletionDNSFollowUp(snapshot.lease, dnsZoneV3PendingCodeFromJob(job))
			}
		} else if statusErr == nil && p.domainDeletionDNSResultIsReadByItself(snapshot.lease, job) {
			// 16 December 2026 (lab of 15 December, item 9): the exact DNS
			// removal has ended on the Agent, but its answer never reached
			// the request that sent it (a lost reply, a restart), so its
			// publication lease is still held. The reconciler reads that
			// exact operation's result at its next pass and records it (a
			// success finishes the deletion by itself; a failure is kept and
			// said with its retry). This read starts nothing; it said
			// "stopped ... nothing more happens by itself" before.
			result = domainDeletionStatusResponse{
				Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
				Reason: domainDeletionDNSResultReadingReason, Message: domainDeletionDNSResultReadingEnglish,
				FollowUp: domainDeletionFollowUpAutomatic,
			}
			after, rereadErr := p.readDomainDeletionStatusSnapshot(r.Context(), domainID)
			if rereadErr != nil || !sameDomainDeletionStatusSnapshot(snapshot, after) {
				result = domainDeletionChangingStatus()
			}
		}
	}
	if snapshot.ahead {
		result = p.domainDeletionAheadStatus(r.Context(), domainID, snapshot)
	}
	encode(result)
}

// domainDeletionAheadStatus answers for a removal that waits for an earlier
// exact publication of the same zone (alpha.129; alpha.128 lab: a domain
// deleted while its creation still waited for the backup DNS server). Read
// only: one status read of that publication's exact Agent job.
func (p *Panel) domainDeletionAheadStatus(ctx context.Context, domainID int, snapshot domainDeletionStatusSnapshot) domainDeletionStatusResponse {
	statusCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	job, statusErr := p.statusAgentMutation(statusCtx, snapshot.lease.RequestID)
	cancel()
	if statusErr != nil || job == nil || validateAgentMutationIdentity(job, snapshot.lease.identity()) != nil {
		return domainDeletionIncompleteStatus()
	}
	// Its recovery running, or a terminal result the reconciler records
	// next: being worked on now.
	result := domainDeletionChangingStatus()
	if validateDNSZoneSyncV3PendingJob(job, snapshot.lease.identity()) == nil {
		code := dnsZoneV3PendingCodeFromJob(job)
		if reason, detail, message, ok := dnsPeerPendingGuidance(code); ok {
			result = domainDeletionStatusResponse{
				Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
				Reason: reason, Detail: detail,
				Message: "An earlier DNS change of this domain is still waiting, and its removal from DNS is published right after it. " +
					p.domainDeletionDNSMessage(snapshot.lease, code, message),
			}
			result.FollowUp, result.NextCheckAt = p.domainDeletionDNSFollowUp(snapshot.lease, code)
		}
	}
	after, err := p.readDomainDeletionStatusSnapshot(ctx, domainID)
	if err != nil || !sameDomainDeletionStatusSnapshot(snapshot, after) {
		return domainDeletionChangingStatus()
	}
	return result
}

// Typed states that replace the former "unknown"/"unknown" answer (alpha.114
// lab run 2, E-new-4; D-024): each names who acts and what happens next.
const (
	domainDeletionIncompleteStage   = "incomplete"
	domainDeletionIncompleteReason  = "deletion_incomplete"
	domainDeletionIncompleteEnglish = "This deletion stopped before it finished, for example because the panel restarted or the server was busy with another change during it. Nothing is lost and nothing more happens by itself. Use “Retry this deletion” on this domain to finish it; the steps already done are skipped."

	domainDeletionChangingReason  = "deletion_state_changing"
	domainDeletionChangingEnglish = "This deletion's saved state changed while it was being read: it is being worked on right now. Nobody needs to do anything; this page checks again by itself."

	domainDeletionMarkerCheckStage          = "marker_check"
	domainDeletionMarkerInconsistentReason  = "deletion_marker_inconsistent"
	domainDeletionMarkerInconsistentEnglish = "The saved deletion of this domain and the domain's own saved state disagree, so CelikPanel does not continue it by itself. Nothing was removed by this check and the domain's services keep running. The server administrator contacts CelikPanel support with this domain's name before deleting it again."
)

// The exact DNS removal ended on the Agent and its result is read and
// recorded by the reconciler (domainDeletionDNSResultIsReadByItself).
const (
	domainDeletionDNSResultReadingReason  = "dns_removal_result_reading"
	domainDeletionDNSResultReadingEnglish = "The removal of this domain from DNS has ended on the server, but its answer did not reach the request that sent it. CelikPanel reads its result by itself at its next check, within a few minutes, and sends nothing again: if it succeeded, the deletion then finishes by itself; if it failed, this page says why and what to do. Nobody needs to do anything now; this page updates by itself."
)

// domainDeletionDNSResultIsReadByItself: the exact job of the removal's own
// lease has ended (succeeded or failed) and the pending-publication
// reconciler records its result by itself: its due pass reconciles a lease
// whose exact job succeeded, and one whose job failed while its re-checks are
// automatic (reconcilePendingDNSPublicationsOnce). Memory and the job already
// read; it starts nothing.
func (p *Panel) domainDeletionDNSResultIsReadByItself(lease dnsZoneEngineLease, job *agentMutationJob) bool {
	if job == nil || validateAgentMutationIdentity(job, lease.identity()) != nil {
		return false
	}
	switch job.Status {
	case agentMutationSucceeded:
		return true
	case agentMutationFailed:
		entry, ok := p.dnsPendingPublications().entry(lease.RequestID)
		return !ok || entry.Lease != lease || entry.Automatic
	}
	return false
}

func domainDeletionIncompleteStatus() domainDeletionStatusResponse {
	return domainDeletionStatusResponse{
		Status: domainDeletionPendingStatus, Stage: domainDeletionIncompleteStage,
		Reason: domainDeletionIncompleteReason, Message: domainDeletionIncompleteEnglish,
	}
}

// domainDeletionRecheckRunningStatus is the answer while the reconciler
// re-checks the exact pending DNS removal of lease: the reviewed reason it
// last read from the exact job, with its guidance. ok is false when the
// reconciler has no reviewed reason for it. Memory only; it starts nothing.
func (p *Panel) domainDeletionRecheckRunningStatus(lease dnsZoneEngineLease) (domainDeletionStatusResponse, bool) {
	entry, ok := p.dnsPendingPublications().entry(lease.RequestID)
	if !ok || entry.Lease != lease || entry.Code == "" {
		return domainDeletionStatusResponse{}, false
	}
	reason, detail, message, known := dnsPeerPendingGuidance(entry.Code)
	if !known {
		return domainDeletionStatusResponse{}, false
	}
	message = p.domainDeletionDNSMessage(lease, entry.Code, message)
	return domainDeletionStatusResponse{
		Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
		Reason: reason, Detail: detail, Message: message,
	}, true
}

// After a reviewed pending reason of this server's DNS step, what happens
// next, from the reconciler's state of that exact publication (alpha.133): it
// continues by itself; it is stuck on the same cause and the administrators
// were notified (dns_pending_publication.go); or its automatic checks ended.
const domainDeletionDNSStuckEnglish = "CelikPanel still checks this DNS step by itself every 5 minutes, but it has failed the same way for about a quarter of an hour, so it needs the server administrator, who was notified in the panel with what to check. “Retry this deletion” checks again at once; once the step completes, the deletion finishes by itself."

const domainDeletionDNSChecksEndedEnglish = "CelikPanel's automatic checks of this DNS step ended after repeated failures, so nothing more happens by itself. The server administrator checks Server → DNS and peer servers, then uses “Retry this deletion”."

// domainDeletionDNSMessage completes message, the guidance of the reviewed
// pending code, with that sentence. When the automatic checks ended, a
// reason text that promises them is replaced, so the answer never says both.
// Memory only.
func (p *Panel) domainDeletionDNSMessage(lease dnsZoneEngineLease, code, message string) string {
	if entry, ok := p.dnsPendingPublications().entry(lease.RequestID); ok && entry.Lease == lease {
		switch {
		case entry.Stopped && dnsPeerPendingRetriesAutomatically(code):
			return "This domain is removed from DNS on this server, but the confirmation that the backup DNS server removed it too is not complete. " +
				domainDeletionDNSChecksEndedEnglish
		case entry.Stopped:
			return message + " " + domainDeletionDNSChecksEndedEnglish
		case entry.Stuck:
			return message + " " + domainDeletionDNSStuckEnglish
		}
	}
	if dnsPeerPendingRetriesAutomatically(code) {
		return message + " " + domainDeletionFinishesByItselfEnglish
	}
	return message
}

// What happens next after a reviewed pending reason of a deletion's DNS step
// (domainDeletionStatusResponse.FollowUp).
const (
	// CelikPanel re-checks the same publication by itself and that can
	// finish it; NextCheckAt says when, if the reconciler has scheduled it.
	domainDeletionFollowUpAutomatic = "automatic"
	// The re-checks continue, but the same cause lasted for a quarter of an
	// hour: the administrators were notified (dns_publication_stuck).
	domainDeletionFollowUpStuck = "stuck"
	// The automatic checks ended after repeated failures.
	domainDeletionFollowUpStopped = "stopped"
	// The reason needs a person before anything can continue.
	domainDeletionFollowUpPerson = "person"
)

// domainDeletionDNSFollowUp classifies, from the reconciler's memory only,
// what happens next to the exact pending publication of lease with code.
// It starts nothing.
func (p *Panel) domainDeletionDNSFollowUp(lease dnsZoneEngineLease, code string) (followUp, nextCheckAt string) {
	entry, known := p.dnsPendingPublications().entry(lease.RequestID)
	known = known && entry.Lease == lease
	switch {
	case known && entry.Stopped:
		return domainDeletionFollowUpStopped, ""
	case !dnsPeerPendingRetriesAutomatically(code):
		return domainDeletionFollowUpPerson, ""
	}
	if known && entry.Automatic && !entry.NextAt.IsZero() {
		nextCheckAt = entry.NextAt.UTC().Format(time.RFC3339)
	}
	if known && entry.Stuck {
		return domainDeletionFollowUpStuck, nextCheckAt
	}
	return domainDeletionFollowUpAutomatic, nextCheckAt
}

// dnsPendingPublicationCode is the reviewed code the reconciler last read
// for lease, or "".
func (p *Panel) dnsPendingPublicationCode(lease dnsZoneEngineLease) string {
	if entry, ok := p.dnsPendingPublications().entry(lease.RequestID); ok && entry.Lease == lease {
		return entry.Code
	}
	return ""
}

func domainDeletionChangingStatus() domainDeletionStatusResponse {
	return domainDeletionStatusResponse{
		Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
		Reason: domainDeletionChangingReason, Message: domainDeletionChangingEnglish,
	}
}

// remoteDomainDeletionStatus answers for a joined server's deletion from its
// saved records and this process's last attempt. Read only.
func (p *Panel) remoteDomainDeletionStatus(domainID int, state remoteDomainDeletionDNS) domainDeletionStatusResponse {
	if !state.Reached {
		return domainDeletionIncompleteStatus()
	}
	if state.Done {
		answer := domainDeletionStatusResponse{
			Status: domainDeletionPendingStatus, Stage: domainDeletionDNSStageDone,
			Reason: remoteDNSDeletionFinishingReason, Message: remoteDNSDeletionFinishingEnglish,
		}
		// This process's last attempt to finish did not succeed: said as a
		// known failure with its next attempt, from the scheduler's memory
		// (13 Dec 2026, review M2). How many in a row is not counted there.
		if reason, nextAt, ok := p.remoteDNSDeletions().lastAttempt(domainID); ok && reason == remoteDNSDeletionFinishingReason {
			answer.FinishFailed = true
			answer.Message = remoteDNSDeletionFinishRetryEnglish
			if !nextAt.IsZero() {
				answer.NextCheckAt = nextAt.UTC().Format(time.RFC3339)
			}
		}
		return answer
	}
	reason := p.remoteDNSDeletions().lastReason(domainID)
	switch reason {
	case remoteDNSDeletionUnreachableReason, remoteDNSDeletionRefusedReason:
	default:
		// Before this process's first attempt, or while the main server
		// confirms: the joined server asks again by itself.
		reason = remoteDNSDeletionConfirmingReason
	}
	return domainDeletionStatusResponse{
		Status: domainDeletionPendingStatus, Stage: "dns_cleanup",
		Reason: reason, Message: remoteDNSDeletionEnglish(reason),
	}
}
