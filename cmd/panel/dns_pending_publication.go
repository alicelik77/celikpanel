package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Self-recovery of pending zone-sync V3 publications (2026-10-30).
//
// On a DNS pair a publication whose backup did not catch up within the Agent's
// propagation check is left pending: the change is in effect on this server,
// the Agent keeps the exact accepted operation (request and owner identity,
// immutable host receipt) and refuses every later DNS change until that
// operation is completed. Before this file nothing re-checked it until the
// same zone was published again or the Panel restarted.
//
// The Panel now re-checks every pending publication by itself when its cause
// is transient, and only through the existing exact recovery path
// (reconcileDNSZoneEngineLease -> recoverPendingDNSZoneV3 ->
// Agent.RecoverDNSZoneV3). That path resumes the same accepted operation: the
// same request and owner identity, resumed only from the Agent's exact pending
// ledger receipt, re-verifying the already committed host receipt. It never
// prepares a new plan, advances a serial or re-applies records, so it is not a
// second mutation. Single flight: every attempt holds serviceMutationMu and
// dnsPublicationMu (the same order as every publication) and the Agent admits
// one resume of one exact pending job at a time.
//
// The causes that stop the automatic re-checks (dnsPeerPendingRetriesAutomatically:
// an unresolved check record, an owner edit of this server's DNS) are never
// retried in a loop; the administrators get one notification and the guidance
// stays until a person retries or the cause changes. Every other reviewed
// cause is re-checked (alpha.133 round 5). Repeated failures that are not a
// reviewed pending result end automatic attempts (RESILIENCE-CONTRACT
// invariant 4).
//
// A transient cause that comes back the same way dnsPendingPublicationStuckAfter
// times in a row (about a quarter of an hour) is no longer reported as
// waiting: the entry is stuck, the administrators get one notification that
// names the reason, who acts and the next step (kind dns_publication_stuck,
// one per operation), and a press of "Retry this deletion" is a real retry
// again. The re-checks continue at the slow rate; a resolved or changed
// cause clears the state and marks that notification seen (alpha.133,
// incident of 12 Nov 2026: a deletion re-checked every 5 minutes for hours
// with nobody told).
//
// Bekleyen V3 yayını, nedeni geçiciyse panel tarafından aynı kabul edilmiş
// işlemle, sınırlı aralıklarla kendiliğinden yeniden denetlenir; kişi gerektiren
// nedenler döngüde denenmez.

// Variables only so tests can shorten them.
var (
	dnsPendingPublicationFirstDelay   = 15 * time.Second
	dnsPendingPublicationMaxDelay     = 5 * time.Minute
	dnsPendingPublicationScanInterval = 5 * time.Second
	dnsPendingPublicationOwnerRecheck = time.Minute
	dnsPendingPublicationHeldDebounce = 10 * time.Second
	// dnsPendingPublicationAttemptLimit: how long one automatic re-check
	// waits for its exact recovery. The Agent's recovery runs the
	// propagation wave (dnsPairProofLimit, 15 s) and then at most one native
	// proof (dnsPeerProofSteps, 60 s in all): 75 s, so the re-check waits
	// panelMutationRecoveryTimeout (90 s). It heartbeats the Agent's 20 s
	// lease while it waits; until alpha.133 it gave up at 45 s, the
	// heartbeats stopped and the lease expiry cancelled a proof still
	// within its own bound about 20 s later.
	dnsPendingPublicationAttemptLimit  = 90 * time.Second
	dnsPendingPublicationHeldAttempt   = 25 * time.Second
	dnsPendingPublicationFailureLimit  = 6
	dnsPendingPublicationRepublishWait = 30 * time.Second
	// dnsPendingPublicationStuckAfter: automatic re-checks that ended with
	// the same reviewed pending code, in a row, before the state is stuck.
	// With the backoff (15 s, 30 s, ... 5 min) the sixth comes about 13
	// minutes after the first.
	dnsPendingPublicationStuckAfter = 6
)

type dnsPendingPublicationEntry struct {
	Lease dnsZoneEngineLease
	// Code is the last reviewed pending code read from the exact Agent job;
	// "" while unknown or unclassified.
	Code      string
	Observed  bool // the exact job's status was read at least once
	Automatic bool
	// Stopped: automatic attempts ended after repeated failures that were
	// not a reviewed pending result. Cleared when the observed code changes.
	Stopped     bool
	Attempts    int
	Failures    int
	NextAt      time.Time
	LastAttempt time.Time
	// LastPending: the last attempt ended with the same exact operation still
	// pending (as opposed to an error or no attempt yet).
	LastPending bool
	// Repeats: automatic attempts in a row that ended pending, whatever
	// their code (alpha.133 round 5 review: a backup whose reason alternated
	// faster than the threshold was never reported). Stuck: Repeats reached
	// dnsPendingPublicationStuckAfter. Noticed: the notification of this
	// episode was raised; NoticeCode: the code it describes. A change of code
	// keeps all four; the notice is brought up to date only when its text
	// really changes (notifyDNSPublicationAdministrators). A failed attempt
	// resets Repeats; a person's resolved cause starts a new episode.
	Repeats    int
	Stuck      bool
	Noticed    bool
	NoticeCode string
}

type dnsPendingPublicationScheduler struct {
	mu      sync.Mutex
	entries map[string]*dnsPendingPublicationEntry // by lease request ID
	// republishArmed is set when a pending publication was resolved (or a
	// change was held behind one): zones saved while held are then published
	// by the same reconciler once no exact publication is pending.
	republishArmed    bool
	republishNextAt   time.Time
	republishAttempts int
	// republishSkipped keeps zones whose republication failed with a
	// non-publication error at the desired generation that failed, so a
	// deterministic error is not repeated until the zone changes.
	republishSkipped map[string]int64
	// busyReasons keeps, by zone, the Agent's typed reason of the last
	// publication it refused because the host was busy (for example
	// package_manager_active), so a deletion waiting for it names what it
	// waits for. Memory only: after a restart the reason is not known and
	// the waiting is said without it.
	busyReasons map[string]string
	// followUp*: the pending follow-up of a committed DNS server change
	// (dns_engine_follow_up.go). Memory only: after a restart the panel's
	// start-up recovery runs the follow-up once and sets them again.
	// followUpSwitchID is the change whose last run of the follow-up ended
	// still pending; the card's notice is shown only for that change.
	followUpArmed    bool
	followUpBusy     bool
	followUpAttempts int
	followUpNextAt   time.Time
	followUpSwitchID string
	now              func() time.Time
	jitter           func(time.Duration) time.Duration
	wake             chan struct{}
}

func newDNSPendingPublicationScheduler() *dnsPendingPublicationScheduler {
	return &dnsPendingPublicationScheduler{
		entries:          make(map[string]*dnsPendingPublicationEntry),
		republishSkipped: make(map[string]int64),
		busyReasons:      make(map[string]string),
		now:              time.Now,
		jitter: func(d time.Duration) time.Duration {
			// ±20 % so several panels (or zones) do not re-check in step.
			spread := int64(d) / 5
			if spread <= 0 {
				return d
			}
			return d - time.Duration(spread) + time.Duration(rand.Int63n(2*spread+1))
		},
		wake: make(chan struct{}, 1),
	}
}

func (p *Panel) dnsPendingPublications() *dnsPendingPublicationScheduler {
	p.dnsPendingPublicationsOnce.Do(func() {
		if p.dnsPendingPublicationsState == nil {
			p.dnsPendingPublicationsState = newDNSPendingPublicationScheduler()
		}
	})
	return p.dnsPendingPublicationsState
}

// backoff is the wait after the given number of attempts: the first re-check
// comes 15 s after the publication went pending, then 30 s, 60 s, ... up to
// 5 min, with jitter.
func (s *dnsPendingPublicationScheduler) backoff(attempts int) time.Duration {
	delay := dnsPendingPublicationFirstDelay
	for i := 0; i < attempts && delay < dnsPendingPublicationMaxDelay; i++ {
		delay *= 2
	}
	if delay > dnsPendingPublicationMaxDelay {
		delay = dnsPendingPublicationMaxDelay
	}
	return s.jitter(delay)
}

func (s *dnsPendingPublicationScheduler) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *dnsPendingPublicationScheduler) armRepublish() {
	s.mu.Lock()
	s.republishArmed = true
	s.mu.Unlock()
}

// noteBusyRefusal arms the republication of a zone whose publication the
// Agent refused because the host was busy, and keeps the typed reason.
func (s *dnsPendingPublicationScheduler) noteBusyRefusal(zone, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.republishArmed = true
	if s.busyReasons == nil {
		s.busyReasons = make(map[string]string)
	}
	s.busyReasons[zone] = reason
}

// busyReason is the typed reason of the zone's last busy refusal, or "".
func (s *dnsPendingPublicationScheduler) busyReason(zone string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.busyReasons[zone]
}

func (s *dnsPendingPublicationScheduler) forgetBusyRefusal(zone string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.busyReasons, zone)
}

// syncLeases makes the entries exactly the durable leases. A lease that
// disappeared was completed (by this reconciler, the owner's retry, startup or
// a later publication of the same zone): zones held behind it may now be
// published.
func (s *dnsPendingPublicationScheduler) syncLeases(leases []dnsZoneEngineLease) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	present := make(map[string]bool, len(leases))
	for _, lease := range leases {
		present[lease.RequestID] = true
		if entry, ok := s.entries[lease.RequestID]; ok && entry.Lease == lease {
			continue
		}
		s.entries[lease.RequestID] = &dnsPendingPublicationEntry{
			Lease: lease, Automatic: true,
			NextAt: now.Add(s.jitter(dnsPendingPublicationFirstDelay)),
		}
	}
	for requestID := range s.entries {
		if !present[requestID] {
			delete(s.entries, requestID)
			s.republishArmed = true
		}
	}
}

func (s *dnsPendingPublicationScheduler) entry(requestID string) (dnsPendingPublicationEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[requestID]
	if !ok {
		return dnsPendingPublicationEntry{}, false
	}
	return *entry, true
}

// observeCode records the code read from the exact pending Agent job.
func (s *dnsPendingPublicationScheduler) observeCode(lease dnsZoneEngineLease, code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[lease.RequestID]
	if entry == nil {
		entry = &dnsPendingPublicationEntry{Lease: lease, NextAt: s.now().Add(s.jitter(dnsPendingPublicationFirstDelay))}
		s.entries[lease.RequestID] = entry
	}
	if entry.Code != code {
		entry.Stopped = false
		entry.Failures = 0
	}
	entry.Observed = true
	entry.Code = code
	entry.Automatic = dnsPeerPendingRetriesAutomatically(code) && !entry.Stopped
}

// dnsPendingPublicationOutcome classifies one exact recovery attempt.
type dnsPendingPublicationOutcome int

const (
	dnsPendingPublicationResolved dnsPendingPublicationOutcome = iota
	dnsPendingPublicationStillPending
	dnsPendingPublicationFailed
	// dnsPendingPublicationInFlight: the Panel stopped waiting while the
	// exact recovery was still running on the Agent. Its result is unknown:
	// neither a repeat of the earlier cause nor a failure.
	dnsPendingPublicationInFlight
)

func classifyDNSPendingPublicationAttempt(err error) (dnsPendingPublicationOutcome, string, bool) {
	if err == nil {
		return dnsPendingPublicationResolved, "", false
	}
	if errors.Is(err, errDNSZoneV3RecoveryStillRunning) {
		return dnsPendingPublicationInFlight, "", false
	}
	if errors.Is(err, errDNSZoneV3PropagationDeferred) {
		var pending *dnsZoneV3PropagationPendingError
		if errors.As(err, &pending) && pending.Exact {
			return dnsPendingPublicationStillPending, pending.Code, true
		}
		return dnsPendingPublicationStillPending, "", false
	}
	return dnsPendingPublicationFailed, "", false
}

func (s *dnsPendingPublicationScheduler) recordAttempt(
	lease dnsZoneEngineLease,
	outcome dnsPendingPublicationOutcome,
	code string,
	codeKnown bool,
) dnsPendingPublicationEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	entry := s.entries[lease.RequestID]
	if outcome == dnsPendingPublicationResolved {
		delete(s.entries, lease.RequestID)
		s.republishArmed = true
		return dnsPendingPublicationEntry{Lease: lease}
	}
	if entry == nil {
		entry = &dnsPendingPublicationEntry{Lease: lease, Automatic: true}
		s.entries[lease.RequestID] = entry
	}
	if outcome == dnsPendingPublicationInFlight {
		// Nothing is counted; its result is read again shortly.
		entry.NextAt = now.Add(s.jitter(dnsPendingPublicationFirstDelay))
		return *entry
	}
	entry.Attempts++
	entry.LastAttempt = now
	switch outcome {
	case dnsPendingPublicationStillPending:
		entry.LastPending = true
		entry.Failures = 0
		if codeKnown {
			if entry.Code != code {
				entry.Stopped = false
			}
			entry.Code = code
		}
		entry.Repeats++
		if entry.Repeats >= dnsPendingPublicationStuckAfter {
			entry.Stuck = true
		}
		entry.Automatic = dnsPeerPendingRetriesAutomatically(entry.Code) && !entry.Stopped
	default:
		entry.LastPending = false
		entry.Repeats = 0
		entry.Failures++
		if entry.Failures >= dnsPendingPublicationFailureLimit {
			entry.Stopped = true
			entry.Automatic = false
		}
	}
	if entry.Automatic {
		entry.NextAt = now.Add(s.backoff(entry.Attempts))
	} else {
		entry.NextAt = now.Add(dnsPendingPublicationOwnerRecheck)
	}
	return *entry
}

// takeStuckNotice reports that the notification of a stuck entry is due:
// first (loud: shown and mailed) once per episode, then again only when the
// code it describes changed (quiet: brought up to date in place). It marks it
// raised for the current code.
func (s *dnsPendingPublicationScheduler) takeStuckNotice(requestID string) (entry dnsPendingPublicationEntry, due, loud bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.entries[requestID]
	if current == nil || !current.Stuck || (current.Noticed && current.NoticeCode == current.Code) {
		return dnsPendingPublicationEntry{}, false, false
	}
	loud = !current.Noticed
	current.Noticed, current.NoticeCode = true, current.Code
	return *current, true, loud
}

// resetNotice starts a new episode after a person's cause was resolved: the
// next stuck state is counted and told afresh.
func (s *dnsPendingPublicationScheduler) resetNotice(requestID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry := s.entries[requestID]; entry != nil {
		entry.Repeats, entry.Stuck, entry.Noticed, entry.NoticeCode = 0, false, false, ""
	}
}

// takePersonNotice reports, once per entry, that the administrators must be
// told about a cause that needs a person and that only a notification can
// bring to them: every code that stops the automatic re-checks
// (transport.DNSPeerPendingStopsAutomaticRechecks: an unresolved check record,
// or an owner edit of this server's DNS; alpha.133). It marks it raised.
func (s *dnsPendingPublicationScheduler) takePersonNotice(requestID string) (dnsPendingPublicationEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[requestID]
	if entry == nil || (entry.Noticed && entry.NoticeCode == entry.Code) {
		return dnsPendingPublicationEntry{}, false
	}
	if !transport.DNSPeerPendingStopsAutomaticRechecks(entry.Code) {
		return dnsPendingPublicationEntry{}, false
	}
	entry.Noticed, entry.NoticeCode = true, entry.Code
	return *entry, true
}

func (s *dnsPendingPublicationScheduler) markObserved(requestID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry := s.entries[requestID]; entry != nil {
		entry.Observed = true
	}
}

func (s *dnsPendingPublicationScheduler) postpone(requestID string, delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry := s.entries[requestID]; entry != nil {
		entry.NextAt = s.now().Add(delay)
	}
}

func listDNSZoneEngineLeases(ctx context.Context, db *sql.DB) ([]dnsZoneEngineLease, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT zone_name, engine, engine_epoch, request_id, owner_id,
		       desired_generation, desired_action, desired_zone_type,
		       qualifier, expires_at
		FROM dns_zone_engine_leases ORDER BY zone_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var leases []dnsZoneEngineLease
	for rows.Next() {
		var lease dnsZoneEngineLease
		if err := rows.Scan(
			&lease.ZoneName, &lease.Engine, &lease.EngineEpoch,
			&lease.RequestID, &lease.OwnerID, &lease.DesiredGeneration,
			&lease.DesiredAction, &lease.DesiredZoneType,
			&lease.Qualifier, &lease.ExpiresAt,
		); err != nil {
			return nil, err
		}
		leases = append(leases, lease)
	}
	return leases, rows.Err()
}

// readPendingDNSPublicationCode is a read-only look at the exact Agent job of
// a lease: its reviewed pending code when the job is the exact pending one.
func (p *Panel) readPendingDNSPublicationCode(
	ctx context.Context,
	lease dnsZoneEngineLease,
) (code string, pending bool, err error) {
	code, pending, _, err = p.readPendingDNSPublicationStatus(ctx, lease)
	return code, pending, err
}

// readPendingDNSPublicationStatus also reports an exact job that is running
// (a recovery attempt already in flight, for example the owner's retry).
func (p *Panel) readPendingDNSPublicationStatus(
	ctx context.Context,
	lease dnsZoneEngineLease,
) (code string, pending bool, active bool, err error) {
	statusCtx, cancel := context.WithTimeout(ctx, panelMutationFinishTimeout)
	defer cancel()
	job, err := p.statusAgentMutation(statusCtx, lease.RequestID)
	if err != nil {
		return "", false, false, err
	}
	if job != nil && agentMutationActive(job.Status) &&
		validateAgentMutationIdentity(job, lease.identity()) == nil {
		return "", false, true, nil
	}
	if job == nil || validateDNSZoneSyncV3PendingJob(job, lease.identity()) != nil {
		return "", false, false, nil
	}
	return dnsZoneV3PendingCodeFromJob(job), true, false, nil
}

// exactDNSPublicationSucceeded is a read-only look: the exact Agent job of the
// lease has a verified terminal success receipt.
func (p *Panel) exactDNSPublicationSucceeded(
	ctx context.Context,
	lease dnsZoneEngineLease,
) (bool, error) {
	statusCtx, cancel := context.WithTimeout(ctx, panelMutationFinishTimeout)
	defer cancel()
	job, err := p.statusAgentMutation(statusCtx, lease.RequestID)
	if err != nil || job == nil || job.Status != agentMutationSucceeded {
		return false, err
	}
	identity := lease.identity()
	if validateAgentMutationIdentity(job, identity) != nil ||
		validateAgentMutationSucceededReceipt(job, identity) != nil {
		return false, nil
	}
	return true, nil
}

// resumePendingDNSPublicationLocked makes one exact recovery attempt of the
// lease. The caller holds serviceMutationMu and dnsPublicationMu. A lease that
// changed since it was read is not touched.
func (p *Panel) resumePendingDNSPublicationLocked(
	ctx context.Context,
	lease dnsZoneEngineLease,
	waitActive bool,
) (done bool, stale bool, err error) {
	current, readErr := readDNSZoneEngineLease(ctx, p.db.GetDB(), lease.ZoneName)
	if errors.Is(readErr, sql.ErrNoRows) {
		return false, true, nil
	}
	if readErr != nil {
		return false, false, fmt.Errorf("re-read pending DNS publication lease: %w", readErr)
	}
	if current != lease {
		return false, true, nil
	}
	done, err = p.reconcileDNSZoneEngineLease(ctx, lease, waitActive)
	return done, false, err
}

// reconcilePendingDNSPublicationsOnce is one pass of the background
// reconciler: it re-checks every due pending publication whose cause is
// transient, then publishes zones held behind a completed one.
func (p *Panel) reconcilePendingDNSPublicationsOnce(ctx context.Context) {
	scheduler := p.dnsPendingPublications()
	leases, err := listDNSZoneEngineLeases(ctx, p.db.GetDB())
	if err != nil {
		log.Printf("pending DNS publications: list exact leases: %v", err)
		return
	}
	scheduler.syncLeases(leases)
	p.clearEndedDNSPublicationStuckNotices(ctx, leases)
	for _, lease := range leases {
		entry, ok := scheduler.entry(lease.RequestID)
		if ok && !entry.Observed {
			// Read only, once at discovery: the DNS card names the reason
			// before the first re-check is due.
			if code, pending, err := p.readPendingDNSPublicationCode(ctx, lease); err == nil && pending {
				scheduler.observeCode(lease, code)
			} else {
				scheduler.markObserved(lease.RequestID)
			}
			entry, ok = scheduler.entry(lease.RequestID)
		}
		if !ok || scheduler.now().Before(entry.NextAt) {
			continue
		}
		code, pending, statusErr := p.readPendingDNSPublicationCode(ctx, lease)
		if statusErr != nil {
			// The Agent could not be asked: nothing is attempted and this is
			// not a failure of the operation; it is asked about again later.
			scheduler.postpone(lease.RequestID, scheduler.backoff(entry.Attempts+1))
			log.Printf("pending DNS publication %s: read exact status: %v", lease.ZoneName, statusErr)
			continue
		}
		if pending {
			scheduler.observeCode(lease, code)
		}
		if refreshed, _ := scheduler.entry(lease.RequestID); !refreshed.Automatic {
			if succeeded, err := p.exactDNSPublicationSucceeded(ctx, lease); err == nil && succeeded {
				// The Agent itself finished this exact operation (for example
				// its startup recovery after the owner restarted it). Recording
				// that receipt starts nothing on the server.
				// Agent bu islemi kendisi bitirdi; makbuzu kaydetmek sunucuda
				// hicbir sey baslatmaz.
				p.attemptPendingDNSPublication(ctx, lease)
				continue
			}
			// A person must act (or automatic attempts ended): keep the
			// guidance, look again later for a changed cause. A cause only
			// the administrators can resolve is also sent to them once.
			p.raiseDNSPublicationPersonNotice(ctx, lease)
			scheduler.postpone(lease.RequestID, dnsPendingPublicationOwnerRecheck)
			continue
		}
		// Not the exact pending job (succeeded, failed, never begun or still
		// active): the same exact reconciliation finalizes it.
		p.attemptPendingDNSPublication(ctx, lease)
	}
	p.republishHeldDNSZones(ctx)
}

func (p *Panel) attemptPendingDNSPublication(ctx context.Context, lease dnsZoneEngineLease) {
	scheduler := p.dnsPendingPublications()
	if !p.serviceMutationMu.TryLock() {
		// Another host mutation runs; this is not an attempt.
		scheduler.postpone(lease.RequestID, dnsPendingPublicationScanInterval)
		return
	}
	defer p.serviceMutationMu.Unlock()
	dnsPublicationMu.Lock()
	defer dnsPublicationMu.Unlock()
	attemptCtx, cancel := context.WithTimeout(context.WithValue(ctx, dnsPendingReconcilerAttemptKey{}, true), dnsPendingPublicationAttemptLimit)
	defer cancel()
	done, stale, err := p.resumePendingDNSPublicationLocked(attemptCtx, lease, true)
	if stale {
		scheduler.recordAttempt(lease, dnsPendingPublicationResolved, "", false)
		p.clearDNSPublicationStuckNotice(ctx, lease)
		return
	}
	outcome, code, known := classifyDNSPendingPublicationAttempt(err)
	entry := scheduler.recordAttempt(lease, outcome, code, known)
	switch outcome {
	case dnsPendingPublicationResolved:
		log.Printf("pending DNS publication %s completed by its automatic re-check (exact=%t)", lease.ZoneName, done)
		p.clearDNSPublicationStuckNotice(ctx, lease)
		published := false
		if !done {
			// The exact operation is complete; the zone's desired state
			// moved on while it was pending (or the operation never began).
			publishCtx, cancelPublish := context.WithTimeout(ctx, dnsPendingPublicationAttemptLimit)
			published = p.publishZoneAfterPendingLocked(publishCtx, lease)
			cancelPublish()
		}
		// alpha.145 (review of PR #357, finding 3): alias records that
		// waited behind this zone's pending publication are settled now by
		// the hourly round's own step (a fresh publication of the zone's
		// current ledger), not an hour later. When the follow-up above just
		// published that ledger under the same locks, it is not published
		// again (second review, finding 5).
		if published {
			p.clearAliasZoneWait(ctx, lease.ZoneName)
		} else if p.aliasZoneWaiting(ctx, lease.ZoneName) {
			settleCtx, cancelSettle := context.WithTimeout(ctx, dnsPendingPublicationAttemptLimit)
			p.settleAliasZoneWait(settleCtx, strings.ToLower(lease.ZoneName), p.syncZoneToDNSLocked)
			cancelSettle()
		}
	case dnsPendingPublicationInFlight:
		log.Printf("pending DNS publication %s: its re-check is still running on the Agent; its result is read again in %s",
			lease.ZoneName, entry.NextAt.Sub(scheduler.now()).Round(time.Second))
	case dnsPendingPublicationStillPending:
		if !entry.Automatic {
			// alpha.133 round 5: this line said "next automatic re-check"
			// for every reason, also for one that is not re-checked; what
			// follows is only a read of its status (it starts nothing).
			log.Printf("pending DNS publication %s still waits (reason=%s, %d in a row); not re-checked automatically: it waits for the server administrator; its status is read again in %s",
				lease.ZoneName, dnsPendingReasonForLog(entry.Code), entry.Repeats, entry.NextAt.Sub(scheduler.now()).Round(time.Second))
			p.raiseDNSPublicationPersonNotice(ctx, lease)
			break
		}
		log.Printf("pending DNS publication %s still waits (reason=%s, %d in a row); next automatic re-check in %s",
			lease.ZoneName, dnsPendingReasonForLog(entry.Code), entry.Repeats, entry.NextAt.Sub(scheduler.now()).Round(time.Second))
		p.raiseDNSPublicationStuckNotice(ctx, lease)
	default:
		log.Printf("pending DNS publication %s: automatic re-check failed (%d in a row): %v",
			lease.ZoneName, entry.Failures, err)
	}
}

// dnsPendingReconcilerAttemptKey marks the context of the reconciler's own
// attempt (attemptPendingDNSPublication), as opposed to a person's press.
type dnsPendingReconcilerAttemptKey struct{}

func dnsPendingReconcilerAttempt(ctx context.Context) bool {
	automatic, _ := ctx.Value(dnsPendingReconcilerAttemptKey{}).(bool)
	return automatic
}

func dnsPendingReasonForLog(code string) string {
	if code == "" {
		return "unclassified"
	}
	return code
}

// publishZoneAfterPendingLocked publishes a zone whose exact pending
// operation completed while its desired state had advanced. A verified
// failure or a new pending result stays recorded by the publication itself.
// It reports whether it published the zone's current ledger.
func (p *Panel) publishZoneAfterPendingLocked(ctx context.Context, lease dnsZoneEngineLease) bool {
	state, err := readDNSZoneSyncState(ctx, p.db.GetDB(), lease.ZoneName)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		log.Printf("pending DNS publication %s: read follow-up state: %v", lease.ZoneName, err)
		return false
	}
	if state.Status != "pending" {
		return false
	}
	deleted := state.DesiredAction == "delete"
	if err := p.syncZoneToDNSLocked(ctx, lease.ZoneName, deleted); err != nil {
		log.Printf("pending DNS publication %s: follow-up publication: %v", lease.ZoneName, err)
		return false
	}
	return !deleted
}

// dnsPublicationRefusedBusy: a publication the Agent refused at admission
// because the host was busy (another change or the package manager), and
// nothing else: the refusal is the whole error chain, so the change never
// began and is published again unchanged (final alpha.113 run 5, D10).
// Yalnız meşgul reddi: değişiklik başlamadı, aynen yeniden yayımlanır.
func dnsPublicationRefusedBusy(err error) bool {
	return hostMutationRefusedAsBusy(err) && isPureWrappedError(err, errHostMutationBusy)
}

// dnsZoneSyncStateRefusedBusy: the zone's last publication was refused that
// way (the exact text the publication recorded for it) and no lease is held.
func dnsZoneSyncStateRefusedBusy(state dnsZoneSyncState) bool {
	return state.Status == "error" && !state.hasLease() &&
		state.LastError.Valid && state.LastError.String == errHostMutationBusy.Error()
}

// heldDNSZonesForRepublish lists zones saved but not published because an
// earlier publication was pending or the host was busy: no lease of either
// version, status pending (or an Agent refusal recorded as error), unchanged
// for a short while so an in-flight request publishes its own change.
func (p *Panel) heldDNSZonesForRepublish(ctx context.Context) ([]dnsZoneSyncState, error) {
	settle := int(dnsPendingPublicationRepublishWait / time.Second)
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT zone_name FROM dns_zone_sync_state s
		WHERE s.lease_request_id IS NULL
		  AND NOT EXISTS (SELECT 1 FROM dns_zone_engine_leases l WHERE l.zone_name = s.zone_name)
		  AND (s.status = 'pending'
		       OR (s.status = 'error' AND (s.last_error LIKE ? OR s.last_error = ?)))
		  AND s.updated_at <= datetime('now', ?)
		ORDER BY s.zone_name`,
		"%"+dnsAgentPendingRecoveryRefusal+"%", errHostMutationBusy.Error(), fmt.Sprintf("-%d seconds", settle),
	)
	if err != nil {
		return nil, err
	}
	var zones []string
	for rows.Next() {
		var zone string
		if err := rows.Scan(&zone); err != nil {
			rows.Close()
			return nil, err
		}
		zones = append(zones, zone)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	states := make([]dnsZoneSyncState, 0, len(zones))
	for _, zone := range zones {
		state, err := readDNSZoneSyncState(ctx, p.db.GetDB(), zone)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return states, nil
}

// republishHeldDNSZones publishes zones held behind a pending publication once
// none is pending any more. It runs only after a pending publication was
// resolved or a change was held, and only while the publisher is ready; a
// zone's own verified failure or new pending result stays recorded.
func (p *Panel) republishHeldDNSZones(ctx context.Context) {
	scheduler := p.dnsPendingPublications()
	scheduler.mu.Lock()
	armed := scheduler.republishArmed
	due := !scheduler.now().Before(scheduler.republishNextAt)
	pending := len(scheduler.entries)
	scheduler.mu.Unlock()
	if !armed || !due || pending != 0 {
		return
	}
	retryLater := func() {
		scheduler.mu.Lock()
		scheduler.republishAttempts++
		scheduler.republishNextAt = scheduler.now().Add(scheduler.backoff(scheduler.republishAttempts))
		scheduler.mu.Unlock()
	}
	zones, err := p.heldDNSZonesForRepublish(ctx)
	if err != nil {
		log.Printf("held DNS publications: list: %v", err)
		retryLater()
		return
	}
	scheduler.mu.Lock()
	var candidates []dnsZoneSyncState
	for _, state := range zones {
		if generation, skipped := scheduler.republishSkipped[state.ZoneName]; skipped && generation == state.DesiredGeneration {
			continue
		}
		candidates = append(candidates, state)
	}
	scheduler.mu.Unlock()
	if len(candidates) == 0 {
		// Nothing held (or only zones that changed too recently): stay armed
		// while a recent change may still settle, otherwise disarm.
		recent, recentErr := p.recentlyChangedPendingDNSZones(ctx)
		scheduler.mu.Lock()
		if recentErr == nil && !recent {
			scheduler.republishArmed = false
			scheduler.republishAttempts = 0
		} else {
			scheduler.republishNextAt = scheduler.now().Add(dnsPendingPublicationFirstDelay)
		}
		scheduler.mu.Unlock()
		return
	}
	if _, ready, readyErr := p.activeDNSPublisher(ctx); readyErr != nil || !ready {
		retryLater()
		return
	}
	if !p.serviceMutationMu.TryLock() {
		return
	}
	defer p.serviceMutationMu.Unlock()
	dnsPublicationMu.Lock()
	defer dnsPublicationMu.Unlock()
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ZoneName < candidates[j].ZoneName })
	for _, state := range candidates {
		if leases, err := listDNSZoneEngineLeases(ctx, p.db.GetDB()); err != nil || len(leases) != 0 {
			// A publication became pending again: the exact re-check above
			// owns it; held zones wait for it.
			retryLater()
			return
		}
		publishCtx, cancel := context.WithTimeout(ctx, dnsPendingPublicationAttemptLimit)
		err := p.syncZoneToDNSLocked(publishCtx, state.ZoneName, state.DesiredAction == "delete")
		cancel()
		if err == nil {
			scheduler.forgetBusyRefusal(state.ZoneName)
			log.Printf("held DNS change for %s published after the earlier publication completed or the server became free", state.ZoneName)
			// alpha.145 (alpha.144 lab O1): the alias records it carried
			// stop waiting now.
			p.clearAliasZoneWait(ctx, state.ZoneName)
			continue
		}
		var publicationErr *dnsAgentPublicationError
		if errors.As(err, &publicationErr) {
			// Recorded by the publication itself (verified failure, pending,
			// or held again): nothing to repeat here.
			log.Printf("held DNS change for %s: publication did not complete: %v", state.ZoneName, err)
			if errors.Is(err, errDNSZoneV3PropagationDeferred) || dnsPublicationRefusedBusy(err) {
				// Still busy: tried again after the growing pause.
				retryLater()
				return
			}
			continue
		}
		if sqliteBusy(err) {
			// The panel database was busy (lab E3): transient, not a
			// deterministic failure of this zone; tried again after the pause.
			log.Printf("held DNS change for %s waits for the panel database: %v", state.ZoneName, err)
			retryLater()
			return
		}
		log.Printf("held DNS change for %s: not republished automatically: %v", state.ZoneName, err)
		scheduler.mu.Lock()
		scheduler.republishSkipped[state.ZoneName] = state.DesiredGeneration
		scheduler.mu.Unlock()
	}
	scheduler.mu.Lock()
	scheduler.republishAttempts = 0
	scheduler.mu.Unlock()
}

// dnsBusyRefusedZonesRemain reports (read only) whether a zone's last
// publication was refused because the host was busy and is not retried yet.
func (p *Panel) dnsBusyRefusedZonesRemain(ctx context.Context) bool {
	var count int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT count(*) FROM dns_zone_sync_state
		WHERE status = 'error' AND last_error = ? AND lease_request_id IS NULL`,
		errHostMutationBusy.Error(),
	).Scan(&count)
	return err == nil && count > 0
}

// recentlyChangedPendingDNSZones reports a held zone (the same rows
// heldDNSZonesForRepublish lists) that changed within the settle wait, so the
// reconciler stays armed until it is old enough to be published.
//
// 16 December 2026 (lab of 15 December, item 9): this counted only zones
// whose status is 'pending'. A publication the Agent refused because the host
// was busy is recorded as 'error' with the busy refusal's text, so the pass
// that ran a few seconds after the refusal found nothing old enough, nothing
// "recent", and disarmed the reconciler: the saved removal of a deleted
// domain was then never published by itself (it stayed "Deletion pending"
// for 47 minutes after the system's package run had ended).
func (p *Panel) recentlyChangedPendingDNSZones(ctx context.Context) (bool, error) {
	settle := int(dnsPendingPublicationRepublishWait / time.Second)
	var count int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT count(*) FROM dns_zone_sync_state
		WHERE (status = 'pending'
		       OR (status = 'error' AND lease_request_id IS NULL AND (last_error LIKE ? OR last_error = ?)))
		  AND updated_at > datetime('now', ?)`,
		"%"+dnsAgentPendingRecoveryRefusal+"%", errHostMutationBusy.Error(), fmt.Sprintf("-%d seconds", settle),
	).Scan(&count)
	return count > 0, err
}

// startDNSPendingPublicationReconciler runs the reconciler until ctx ends.
// It starts after startup recovery and only reads until a lease is due.
func (p *Panel) startDNSPendingPublicationReconciler(ctx context.Context) {
	scheduler := p.dnsPendingPublications()
	if p.dnsBusyRefusedZonesRemain(ctx) {
		// A change refused because the host was busy before this start is
		// still saved and unpublished: it is published again by itself (D10).
		scheduler.armRepublish()
	}
	go func() {
		timer := time.NewTimer(dnsPendingPublicationScanInterval)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			case <-scheduler.wake:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			}
			p.reconcilePendingDNSPublicationsOnce(ctx)
			p.resumeDNSEngineFollowUpOnce(ctx)
			timer.Reset(dnsPendingPublicationScanInterval)
		}
	}()
}

// dnsPublicationHeldError: a publication was not started because an earlier
// exact publication is pending (or, on a paired main, the backup has not yet
// confirmed this server's current zone list). The change is saved; it is
// published by the reconciler once the earlier one completes.
type dnsPublicationHeldError struct {
	Zone      string // zone of the earlier pending publication; "" for the pair wait alone
	Code      string // its reviewed pending code; "" unknown
	Automatic bool
}

func (e *dnsPublicationHeldError) Error() string {
	if e.Zone == "" {
		return "DNS publication is held until the backup DNS server confirms the current zone list"
	}
	return "DNS publication is held behind the pending publication of " + e.Zone
}

// heldReason is the reviewed reason token sent with DNS_PUBLICATION_HELD.
func (e *dnsPublicationHeldError) heldReason() string {
	if e.Zone == "" {
		return transport.DNSPeerPendingCatchingUp
	}
	if reason, _, ok := transport.SplitDNSPeerPendingCode(e.Code); ok {
		return reason
	}
	if e.Automatic {
		return dnsPublicationHeldPendingVerification
	}
	return ""
}

// dnsPublicationHeldPendingVerification names an earlier publication whose
// result is not classified yet but which is re-checked automatically.
const dnsPublicationHeldPendingVerification = "pending_verification"

func (e *dnsPublicationHeldError) englishMessage() string {
	earlier := "an earlier DNS change"
	if e.Zone != "" {
		earlier = "an earlier DNS change to " + e.Zone
	}
	switch {
	case e.Zone == "" || e.heldReason() == transport.DNSPeerPendingCatchingUp:
		return "The change is saved on this server but not published yet: " + earlier + " is waiting for the backup DNS server to catch up, and DNS changes are published one at a time. Nobody needs to do anything: CelikPanel re-checks the earlier change by itself and then publishes this one too; Server → DNS and peer servers shows the next check. DNS keeps answering with the published records meanwhile. If this lasts, the server administrator checks that the backup DNS server is running and reachable from this server on TCP port 53."
	case e.Automatic:
		return "The change is saved on this server but not published yet: " + earlier + " is still being verified on the backup DNS server, and DNS changes are published one at a time. Nobody needs to do anything now: CelikPanel re-checks the earlier change by itself and then publishes this one too; Server → DNS and peer servers shows the next check, and that domain's page says more if it lasts. DNS keeps answering with the published records meanwhile."
	default:
		return dnsPublicationHeldMessage
	}
}

func (e *dnsPublicationHeldError) apiBody() apiErrorBody {
	body := apiErrorBody{
		Error: e.englishMessage(), Code: errCodeDNSPublicationHeld,
		Action: "/dns-infrastructure", Reason: e.heldReason(),
	}
	if e.Zone != "" {
		body.Vars = map[string]string{"zone": e.Zone}
	}
	return body
}

// settleOtherPendingDNSPublicationsLocked runs before a zone is published. The
// Agent publishes one exact DNS change at a time; when another zone's
// publication is pending, one bounded attempt completes it first (the same
// exact recovery as the reconciler, at most once per short interval and never
// for a cause that needs a person). If it stays pending, the new change is
// held: saved, published by the reconciler later. Caller holds
// serviceMutationMu and dnsPublicationMu.
func (p *Panel) settleOtherPendingDNSPublicationsLocked(ctx context.Context, zone string) error {
	leases, err := listDNSZoneEngineLeases(ctx, p.db.GetDB())
	if err != nil {
		return fmt.Errorf("list pending DNS publications: %w", err)
	}
	scheduler := p.dnsPendingPublications()
	for _, lease := range leases {
		if lease.ZoneName == zone {
			continue
		}
		if held := p.attemptHeldPendingPublicationLocked(ctx, scheduler, lease); held != nil {
			scheduler.armRepublish()
			return &dnsAgentPublicationError{Err: held}
		}
	}
	return nil
}

func (p *Panel) attemptHeldPendingPublicationLocked(
	ctx context.Context,
	scheduler *dnsPendingPublicationScheduler,
	lease dnsZoneEngineLease,
) *dnsPublicationHeldError {
	heldFrom := func(entry dnsPendingPublicationEntry) *dnsPublicationHeldError {
		automatic := entry.Automatic
		if entry.Lease.RequestID == "" {
			// Not scheduled yet (just after a restart): the reconciler
			// picks it up by itself.
			automatic = true
		}
		return &dnsPublicationHeldError{
			Zone: lease.ZoneName, Code: entry.Code, Automatic: automatic,
		}
	}
	code, pending, active, statusErr := p.readPendingDNSPublicationStatus(ctx, lease)
	if statusErr != nil || active {
		// Unreadable, or its exact recovery is already running: hold without
		// starting another attempt.
		entry, _ := scheduler.entry(lease.RequestID)
		return heldFrom(entry)
	}
	if pending {
		scheduler.observeCode(lease, code)
		entry, _ := scheduler.entry(lease.RequestID)
		if !entry.Automatic {
			return heldFrom(entry)
		}
		if entry.LastPending && !entry.LastAttempt.IsZero() &&
			scheduler.now().Sub(entry.LastAttempt) < dnsPendingPublicationHeldDebounce {
			// Just re-checked and still pending: do not re-check again for
			// every change that arrives (single flight with a short memory).
			return heldFrom(entry)
		}
	}
	attemptCtx, cancel := context.WithTimeout(ctx, dnsPendingPublicationHeldAttempt)
	defer cancel()
	_, stale, err := p.resumePendingDNSPublicationLocked(attemptCtx, lease, false)
	if stale {
		scheduler.recordAttempt(lease, dnsPendingPublicationResolved, "", false)
		return nil
	}
	outcome, observed, known := classifyDNSPendingPublicationAttempt(err)
	entry := scheduler.recordAttempt(lease, outcome, observed, known)
	if outcome == dnsPendingPublicationResolved {
		// Completed. Its own newer desired state (if any) is published by the
		// reconciler; the change that arrived proceeds now.
		log.Printf("pending DNS publication %s completed before a held change", lease.ZoneName)
		p.clearDNSPublicationStuckNotice(ctx, lease)
		return nil
	}
	if outcome == dnsPendingPublicationStillPending {
		p.raiseDNSPublicationStuckNotice(ctx, lease)
	}
	log.Printf("DNS change held behind pending publication %s: %v", lease.ZoneName, err)
	return heldFrom(entry)
}

// dnsPendingPublicationView is the pending state the DNS engine card shows:
// which zone waits, the reviewed reason, whether CelikPanel re-checks it by
// itself and when next.
type dnsPendingPublicationView struct {
	Zone        string `json:"zone"`
	Reason      string `json:"reason,omitempty"`
	Detail      string `json:"detail,omitempty"`
	Automatic   bool   `json:"automatic"`
	NextCheckAt string `json:"next_check_at,omitempty"`
}

const dnsPendingPublicationViewLimit = 5

func (p *Panel) dnsPendingPublicationViews(ctx context.Context) ([]dnsPendingPublicationView, error) {
	leases, err := listDNSZoneEngineLeases(ctx, p.db.GetDB())
	if err != nil || len(leases) == 0 {
		return nil, err
	}
	scheduler := p.dnsPendingPublications()
	views := make([]dnsPendingPublicationView, 0, len(leases))
	for _, lease := range leases {
		if len(views) == dnsPendingPublicationViewLimit {
			break
		}
		view := dnsPendingPublicationView{Zone: lease.ZoneName, Automatic: true}
		if entry, ok := scheduler.entry(lease.RequestID); ok {
			if reason, detail, ok := transport.SplitDNSPeerPendingCode(entry.Code); ok {
				view.Reason, view.Detail = reason, detail
			}
			view.Automatic = entry.Automatic
			if entry.Automatic && !entry.NextAt.IsZero() {
				view.NextCheckAt = entry.NextAt.UTC().Format(time.RFC3339)
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// dnsHeldStatusIsPairWait reports a primary publisher that is not ready only
// because its backup has not confirmed the current zone list.
func dnsHeldStatusIsPairWait(publisher dnsPublisherIdentity, ready bool) bool {
	return !ready && publisher.PairRole == transport.DNSPairRolePrimary &&
		transport.ValidDNSEngine(publisher.Engine) && publisher.Epoch >= 1
}

// noticeDNSPublicationStuck: one notification per stuck pending publication
// (subject: the zone; period: the exact operation's request ID), for the
// administrators only: they are the ones who act.
const noticeDNSPublicationStuck = "dns_publication_stuck"

func init() {
	registerAccountNoticeKind(noticeDNSPublicationStuck, accountNoticeKind{
		Group: notifyGroupMonitoring,
		Words: dnsPublicationStuckNoticeWords,
	})
}

// raiseDNSPublicationStuckNotice tells the administrators once that the
// exact pending publication of lease is stuck. Errors are logged only.
func (p *Panel) raiseDNSPublicationStuckNotice(ctx context.Context, lease dnsZoneEngineLease) {
	entry, due, loud := p.dnsPendingPublications().takeStuckNotice(lease.RequestID)
	if !due {
		return
	}
	p.notifyDNSPublicationAdministrators(ctx, lease, entry, loud)
	log.Printf("pending DNS publication %s is stuck (reason=%s, %d checks in a row); the administrators were notified",
		lease.ZoneName, dnsPendingReasonForLog(entry.Code), entry.Repeats)
}

// raiseDNSPublicationPersonNotice tells the administrators once that the
// exact pending publication of lease waits for them (takePersonNotice).
func (p *Panel) raiseDNSPublicationPersonNotice(ctx context.Context, lease dnsZoneEngineLease) {
	entry, due := p.dnsPendingPublications().takePersonNotice(lease.RequestID)
	if !due {
		return
	}
	// A person must act now: shown and mailed again if its text changed.
	p.notifyDNSPublicationAdministrators(ctx, lease, entry, true)
	log.Printf("pending DNS publication %s waits for the server administrator (reason=%s); the administrators were notified",
		lease.ZoneName, dnsPendingReasonForLog(entry.Code))
}

// notifyDNSPublicationAdministrators raises the one dns_publication_stuck
// notification of entry's exact publication. Errors are logged only.
//
// alpha.133 round 5 review: a stored notice whose words would not change is
// left as it is (a reason that alternates between codes with the same text,
// or a panel restart, never shows or mails it again). When the words change,
// a loud notice (the first of an episode, or a person must act now) is shown
// and mailed again; a quiet one (the stuck cause changed) only takes the new
// words in place.
func (p *Panel) notifyDNSPublicationAdministrators(ctx context.Context, lease dnsZoneEngineLease, entry dnsPendingPublicationEntry, loud bool) {
	db := p.db.GetDB()
	ids, err := administratorIDs(ctx, db)
	if err != nil {
		log.Printf("pending DNS publication %s: notification recipients: %v", lease.ZoneName, err)
		return
	}
	recipients := make([]usageRecipient, 0, len(ids))
	for _, id := range ids {
		recipients = append(recipients, usageRecipient{id, audienceAdministrator})
	}
	reason, detail, _ := transport.SplitDNSPeerPendingCode(entry.Code)
	body := map[string]any{
		"zone": lease.ZoneName, "reason": reason, "detail": detail,
		"delete": lease.DesiredAction == "delete", "checks": entry.Repeats,
	}
	var stored string
	switch err := db.QueryRowContext(ctx, `SELECT body FROM account_notices WHERE kind = ? AND period = ? LIMIT 1`,
		noticeDNSPublicationStuck, lease.RequestID).Scan(&stored); {
	case err == nil:
		var previous map[string]any
		if json.Unmarshal([]byte(stored), &previous) == nil &&
			dnsPublicationStuckNoticeWords(audienceAdministrator, previous) == dnsPublicationStuckNoticeWords(audienceAdministrator, body) {
			return
		}
		if !loud {
			raw, err := json.Marshal(body)
			if err == nil {
				_, err = db.ExecContext(ctx, `UPDATE account_notices SET body = ? WHERE kind = ? AND period = ?`,
					string(raw), noticeDNSPublicationStuck, lease.RequestID)
			}
			if err != nil {
				log.Printf("pending DNS publication %s: update its notification: %v", lease.ZoneName, err)
			}
			return
		}
	case !errors.Is(err, sql.ErrNoRows):
		log.Printf("pending DNS publication %s: read its notification: %v", lease.ZoneName, err)
		return
	}
	// One notification per exact publication; when it must be told again
	// (a person must act now) the same notification says the new state and
	// is shown again, so the earlier text never stays readable beside it.
	p.reviseAccountNotice(ctx, db, recipients, noticeDNSPublicationStuck, true,
		"dns_publication:"+lease.ZoneName, lease.RequestID, body, dnsPublicationNoticeFixPath(lease.DesiredAction == "delete"))
}

// dnsPublicationNoticeCode joins a notice body's reason and detail back into
// the pending code.
func dnsPublicationNoticeCode(reason, detail string) string {
	if detail == "" {
		return reason
	}
	return reason + ":" + detail
}

// dnsPublicationNoticeFixPath is the page the notification's button opens:
// the page its text sends the reader to (alpha.133 round 5: a deletion's
// notification said "On Domains, open Details …" while its button opened
// Server → DNS and peer servers). A deletion's waiting notice with its next
// step is on Domains; any other DNS change's state is on the DNS page.
func dnsPublicationNoticeFixPath(deletion bool) string {
	if deletion {
		return "/domains"
	}
	return "/dns-infrastructure"
}

// clearDNSPublicationStuckNotice marks the notification of a publication
// that completed as seen: it no longer describes the server.
func (p *Panel) clearDNSPublicationStuckNotice(ctx context.Context, lease dnsZoneEngineLease) {
	if _, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE account_notices SET seen_at = datetime('now')
		WHERE kind = ? AND period = ? AND seen_at IS NULL`,
		noticeDNSPublicationStuck, lease.RequestID); err != nil {
		log.Printf("pending DNS publication %s: clear its notification: %v", lease.ZoneName, err)
	}
}

// clearEndedDNSPublicationStuckNotices marks as seen the notifications of
// publications that are no longer pending (completed by a person's retry, at
// startup or by a later publication). It reads first and writes only when
// such a notification exists.
func (p *Panel) clearEndedDNSPublicationStuckNotices(ctx context.Context, leases []dnsZoneEngineLease) {
	rows, err := p.db.GetDB().QueryContext(ctx,
		`SELECT DISTINCT period, COALESCE(json_extract(body, '$.reason'), ''), COALESCE(json_extract(body, '$.detail'), '') FROM account_notices WHERE kind = ? AND seen_at IS NULL`,
		noticeDNSPublicationStuck)
	if err != nil {
		return
	}
	pending := make(map[string]bool, len(leases))
	for _, lease := range leases {
		pending[lease.RequestID] = true
	}
	scheduler := p.dnsPendingPublications()
	var ended []string
	for rows.Next() {
		var period, reason, detail string
		if rows.Scan(&period, &reason, &detail) != nil {
			continue
		}
		if !pending[period] {
			ended = append(ended, period)
			continue
		}
		// "A person must act" no longer holds once the exact job reports
		// another cause (alpha.133 review): the administrator acted.
		stored := dnsPublicationNoticeCode(reason, detail)
		if transport.DNSPeerPendingStopsAutomaticRechecks(stored) {
			if entry, ok := scheduler.entry(period); ok && entry.Observed && entry.Code != "" && entry.Code != stored {
				if _, _, known := transport.SplitDNSPeerPendingCode(entry.Code); known {
					ended = append(ended, period)
				}
			}
		}
	}
	rows.Close()
	for _, period := range ended {
		p.clearDNSPublicationStuckNotice(ctx, dnsZoneEngineLease{RequestID: period})
		scheduler.resetNotice(period)
	}
}

// dnsDeletionRowDeleteEnabled reports whether a domain's row on Domains
// offers More → Retry this deletion while its deletion waits with this reason. The web
// list disables it while CelikPanel carries the deletion on by itself
// (web lib/domainDeletionPending.ts automaticDeletionReasons; of the peer
// reasons only dns_peer_catching_up). tests/deletion-guide-alpha133.test.mjs
// checks the two lists agree.
func dnsDeletionRowDeleteEnabled(reason string) bool {
	switch reason {
	case transport.DNSPeerPendingCatchingUp:
		return false
	default:
		return true
	}
}

// The notification sentences of dns_peer_journal_unresolved: the same why,
// who, next step and how it continues as the deletion banner's
// (web dnsPublication part, domains.deletionGuide.journalUnresolved.*).
const (
	dnsJournalUnresolvedNoticeEN = "the record this server keeps to confirm that the backup DNS server removed it too is in a state CelikPanel cannot sort out by itself. Who acts: you. On Domains, open Details in this deletion's waiting notice and send the two command outputs it shows to CelikPanel support; do not delete those files yourself. CelikPanel no longer checks this every few minutes; once the record is sorted out, More → Retry this deletion on the domain's row continues this same deletion."
	dnsJournalUnresolvedNoticeTR = "yedek DNS sunucusunun da kaldırdığını doğrulamak için bu sunucunun tuttuğu kayıt, CelikPanel'in kendiliğinden düzeltemeyeceği bir durumda. Kim yapar: siz. Alan Adları sayfasında bu silmenin bekleme kutusundaki Ayrıntılar'ı açın ve gösterdiği iki komutun çıktısını CelikPanel desteğine gönderin; o dosyaları kendiniz silmeyin. CelikPanel bunu artık birkaç dakikada bir denetlemiyor; kayıt düzeltilince bu alan adının satırındaki Diğer → Bu silme işlemini tekrar dene, aynı silmeyi sürdürür."
)

// dnsPublicationStuckNoticeWords: what is already true, why it is stuck,
// who acts and the next step, by the reviewed reason. No peer output, path
// or credential; the Agent log line is the one command an administrator
// can run.
func dnsPublicationStuckNoticeWords(_ string, body map[string]any) accountNoticeWords {
	zone := bodyString(body, "zone")
	deletion, _ := body["delete"].(bool)
	w := accountNoticeWords{
		TitleEN: "The DNS change of " + zone + " is stuck",
		TitleTR: zone + " DNS değişikliği takıldı",
	}
	doneEN := "The DNS change of " + zone + " is in effect on this server"
	doneTR := zone + " DNS değişikliği bu sunucuda geçerli"
	if deletion {
		w.TitleEN = "The removal of " + zone + " from DNS is stuck"
		w.TitleTR = zone + " alan adının DNS'ten kaldırılması takıldı"
		doneEN = zone + " is removed from DNS on this server"
		doneTR = zone + " bu sunucuda DNS'ten kaldırıldı"
	}
	nextEN := " CelikPanel keeps checking it by itself every 5 minutes, and other DNS changes wait for it."
	nextTR := " CelikPanel bunu 5 dakikada bir kendiliğinden denetlemeyi sürdürür; diğer DNS değişiklikleri onu bekler."
	reason, detail := bodyString(body, "reason"), bodyString(body, "detail")
	if deletion && dnsDeletionRowDeleteEnabled(reason) {
		// The control that exists (alpha.133): the domain's row on Domains,
		// More → Retry this deletion, retries the same deletion at once. Only where that
		// control is enabled for the reason (the notice goes to
		// administrators, who have it).
		nextEN += " On Domains, More → Retry this deletion on this domain's row checks again at once."
		nextTR += " Alan Adları sayfasında bu alan adının satırındaki Diğer → Bu silme işlemini tekrar dene, hemen yeniden denetler."
	}
	if reason == transport.DNSPeerPendingJournalUnresolved {
		// Not re-checked by itself (alpha.133): no "keeps checking" sentence.
		w.TitleEN = "The removal of " + zone + " from DNS waits for the server administrator"
		w.TitleTR = zone + " alan adının DNS'ten kaldırılması sunucu yöneticisini bekliyor"
		if !deletion {
			w.TitleEN = "The DNS change of " + zone + " waits for the server administrator"
			w.TitleTR = zone + " DNS değişikliği sunucu yöneticisini bekliyor"
		}
		w.TextEN = doneEN + ", but " + dnsJournalUnresolvedNoticeEN
		w.TextTR = doneTR + "; ancak " + dnsJournalUnresolvedNoticeTR
		return w
	}
	if transport.DNSPeerPendingStopsAutomaticRechecks(dnsPublicationNoticeCode(reason, detail)) {
		// An owner edit of this server's DNS (alpha.133 round 5): not
		// re-checked by itself; the administrator finishes the change and
		// the row's Delete continues the same deletion.
		w.TitleEN = "The removal of " + zone + " from DNS waits for the server administrator"
		w.TitleTR = zone + " alan adının DNS'ten kaldırılması sunucu yöneticisini bekliyor"
		if !deletion {
			w.TitleEN = "The DNS change of " + zone + " waits for the server administrator"
			w.TitleTR = zone + " DNS değişikliği sunucu yöneticisini bekliyor"
		}
		w.TextEN = doneEN + ", but the DNS of this server changed while it was being confirmed, so CelikPanel does not confirm it and does not check it again by itself: it never acts over a change made by hand. Who acts: you. Finish any change you or someone else is making to this server's DNS. Then on Domains, More → Retry this deletion on this domain's row continues this same deletion."
		w.TextTR = doneTR + "; ancak doğrulanırken bu sunucunun DNS'i değişti, bu yüzden CelikPanel bunu doğrulamıyor ve kendiliğinden yeniden denetlemiyor: elle yapılan bir değişikliğin üzerinden asla iş yapmaz. Kim yapar: siz. Bu sunucunun DNS'inde sizin ya da bir başkasının yaptığı değişikliği tamamlayın. Ardından Alan Adları sayfasında bu alan adının satırındaki Diğer → Bu silme işlemini tekrar dene, aynı silmeyi sürdürür."
		return w
	}
	switch {
	case reason == transport.DNSPeerPendingProofTimeout && detail == transport.DNSPeerProofTimeoutLocalCheck:
		w.TextEN = doneEN + ", but confirming that the backup DNS server removed it too has failed the same way in every check for a quarter of an hour: this server's own part of the check does not finish in time. The backup DNS server is not the cause. Who acts: you. Check whether something keeps this server busy (processor or disk). If it is not busy, send the CelikPanel Agent's lines about this to CelikPanel; on this server run: sudo journalctl -u celikpanel-agent | grep peer." + nextEN
		w.TextTR = doneTR + ", ancak yedek DNS sunucusunun da kaldırdığını doğrulamak çeyrek saattir her denetimde aynı biçimde başarısız oluyor: bu sunucunun kendi denetimi zamanında bitmiyor. Neden yedek DNS sunucusu değil. Kim yapar: siz. Bu sunucuyu sürekli meşgul eden bir şey olup olmadığına bakın (işlemci ya da disk). Meşgul değilse CelikPanel Agent'ın bununla ilgili satırlarını CelikPanel'e gönderin; bu sunucuda şunu çalıştırın: sudo journalctl -u celikpanel-agent | grep peer." + nextTR
	case reason == transport.DNSPeerPendingProofTimeout && detail == transport.DNSPeerProofTimeoutPeerExchange:
		w.TextEN = doneEN + ", but for a quarter of an hour the backup DNS server has not answered this server's check in time. Who acts: you, or whoever runs the backup DNS server. Check that the backup DNS server is switched on and that this server can reach it over SSH (port 22 unless it was changed). Nothing else is needed: the next check continues by itself." + nextEN
		w.TextTR = doneTR + ", ancak yedek DNS sunucusu çeyrek saattir bu sunucunun denetimine zamanında yanıt vermiyor. Kim yapar: siz ya da yedek DNS sunucusunu yöneten kişi. Yedek DNS sunucusunun açık olduğunu ve bu sunucunun ona SSH ile (değiştirilmediyse 22 numaralı bağlantı noktası) erişebildiğini denetleyin. Başka bir şey gerekmez: sonraki denetim kendiliğinden sürer." + nextTR
	case reason == transport.DNSPeerPendingCatchingUp:
		w.TextEN = doneEN + ", but for a quarter of an hour the backup DNS server has not caught up with it. Who acts: you, or whoever runs the backup DNS server. Check that the backup DNS server is switched on and that it reaches this server on TCP port 53. Nothing else is needed: the next check continues by itself." + nextEN
		w.TextTR = doneTR + ", ancak yedek DNS sunucusu çeyrek saattir buna yetişmedi. Kim yapar: siz ya da yedek DNS sunucusunu yöneten kişi. Yedek DNS sunucusunun açık olduğunu ve bu sunucuya TCP 53 numaralı bağlantı noktasından ulaşabildiğini denetleyin. Başka bir şey gerekmez: sonraki denetim kendiliğinden sürer." + nextTR
	case deletion:
		// Every reason of a deletion has its own why, who and next step in
		// the waiting notice on Domains (the page this notification opens).
		w.TextEN = doneEN + ", but its confirmation by the backup DNS server has failed the same way in every check for a quarter of an hour. Who acts: you. On Domains, the waiting notice of this deletion says why and the one thing to do; the CelikPanel Agent's lines on this server name the step that stops: sudo journalctl -u celikpanel-agent | grep peer. Send them to CelikPanel if the notice does not say what to fix." + nextEN
		w.TextTR = doneTR + ", ancak yedek DNS sunucusunun bunu doğrulaması çeyrek saattir her denetimde aynı biçimde başarısız oluyor. Kim yapar: siz. Alan Adları sayfasında bu silmenin bekleme kutusu nedenini ve yapılacak tek şeyi söyler; bu sunucudaki CelikPanel Agent satırları duran adımı söyler: sudo journalctl -u celikpanel-agent | grep peer. Kutu neyin düzeltileceğini söylemiyorsa bu satırları CelikPanel'e gönderin." + nextTR
	default:
		w.TextEN = doneEN + ", but its confirmation by the backup DNS server has failed the same way in every check for a quarter of an hour. Who acts: you. Server → DNS and peer servers shows the reason; the CelikPanel Agent's lines on this server name the step that stops: sudo journalctl -u celikpanel-agent | grep peer. Send them to CelikPanel if the reason does not say what to fix." + nextEN
		w.TextTR = doneTR + ", ancak yedek DNS sunucusunun bunu doğrulaması çeyrek saattir her denetimde aynı biçimde başarısız oluyor. Kim yapar: siz. Sunucu → DNS ve eş sunucular nedeni gösterir; bu sunucudaki CelikPanel Agent satırları duran adımı söyler: sudo journalctl -u celikpanel-agent | grep peer. Neden neyin düzeltileceğini söylemiyorsa bu satırları CelikPanel'e gönderin." + nextTR
	}
	return w
}
