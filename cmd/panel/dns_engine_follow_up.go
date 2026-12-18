package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// The follow-up of a committed DNS server change (firewall sync, or the
// normalization of an adopted PowerDNS, and the component scan) used to run
// again only on a replay of the same request, on the DNS card's Refresh, at
// panel start or in first setup's own loop. Lab of 17 December 2026 (Debian
// 13): PowerDNS installed from Server -> DNS while the fresh image's
// unattended-upgrades held dpkg; the switch committed, the firewall step was
// refused as busy, and port 53 stayed closed after apt ended until a reboot. A
// new switch request then answered 500 ("another DNS engine post-commit
// operation is pending").
//
// Now: a follow-up whose only failure was the busy host is run again by
// itself, from the same reconciler that publishes held DNS changes once the
// server is free (dns_pending_publication.go): one attempt at a time, only
// when serviceMutationMu is free (TryLock), under the same lock order as every
// engine path, with the same backoff (15 s doubling to 5 min) and at most
// dnsEngineFollowUpMaxAttempts attempts. It runs exactly the path the card's
// Refresh runs (recoverDNSEngineSwitchWithPostCommitLocksLocked): it can only
// sync the firewall, normalize, scan and clear the marker by CAS, never start
// a switch. A new switch request first runs the pending follow-up and goes on
// when it finished, otherwise it is refused with a coded sentence (409).
//
// Tamamlanmış DNS sunucusu değişikliğinin son adımı yalnız sunucu meşgul diye
// kaldıysa, sunucu boşalınca kendiliğinden yeniden çalışır (sınırlı, tek tek,
// aynı kilitle; asla ikinci bir geçiş başlatmaz). Yeni bir geçiş isteği önce
// bu adımı bitirir, bitmezse gerekçeli 409 ile reddedilir.

// Variables only so tests can shorten them.
var (
	dnsEngineFollowUpMaxAttempts  = 24
	dnsEngineFollowUpAttemptLimit = 2 * time.Minute
)

// dnsEngineFollowUpRefusedBusy: the follow-up failed, and every part that
// failed was refused because the host was busy (another change or the package
// manager) and nothing else, so nothing of it began and it is run again
// unchanged. The same strict rule as the publication waiter
// (dnsPublicationRefusedBusy): a joined error that carries a busy refusal
// beside another failure is not a busy refusal.
func dnsEngineFollowUpRefusedBusy(result dnsEnginePostCommitResult) bool {
	if !result.failed() {
		return false
	}
	for _, err := range []error{result.NormalizationErr, result.FirewallErr, result.ScanErr} {
		if err != nil && !dnsPublicationRefusedBusy(err) {
			return false
		}
	}
	return true
}

// noteDNSEngineFollowUpResult records the outcome of every follow-up run
// (reconcileDNSEnginePostCommitLocked) for the change it ran for (switchID).
// A busy-only failure arms the automatic re-check (a person's run after the
// attempts ended, or a run for another change, starts a new episode); when
// the last allowed attempt was refused as busy too, none is due any more and
// the waiter is disarmed at once, so the card and the 409 stop saying that
// it finishes by itself (review of PR #489, C1). Any other failure disarms
// it, since repeating would not change it; success forgets it.
//
// The change's identity is kept so that the card shows its notice only after
// a run of the last step has ENDED still pending for that exact change (C2):
// between the commit of a change and the end of its first run nothing is
// noted for it, and the card says nothing.
func (p *Panel) noteDNSEngineFollowUpResult(switchID string, result dnsEnginePostCommitResult) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !result.failed() {
		s.forgetFollowUpLocked()
		return
	}
	if s.followUpSwitchID != switchID {
		s.followUpArmed, s.followUpAttempts, s.followUpNextAt = false, 0, time.Time{}
	}
	s.followUpSwitchID = switchID
	s.followUpBusy = dnsEngineFollowUpRefusedBusy(result)
	if !s.followUpBusy {
		s.followUpArmed, s.followUpNextAt = false, time.Time{}
		return
	}
	if !s.followUpArmed {
		s.followUpArmed, s.followUpAttempts = true, 0
	}
	if s.followUpAttempts >= dnsEngineFollowUpMaxAttempts {
		s.disarmExhaustedFollowUpLocked()
		return
	}
	s.followUpNextAt = s.now().Add(s.backoff(s.followUpAttempts))
}

func (s *dnsPendingPublicationScheduler) forgetFollowUpLocked() {
	s.followUpArmed, s.followUpBusy = false, false
	s.followUpAttempts, s.followUpNextAt = 0, time.Time{}
	s.followUpSwitchID = ""
}

// disarmExhaustedFollowUpLocked: every automatic attempt found the server
// busy; nothing is tried by itself any more, so the card and the 409 name
// the administrator and Refresh state (C1).
func (s *dnsPendingPublicationScheduler) disarmExhaustedFollowUpLocked() {
	s.followUpArmed, s.followUpNextAt = false, time.Time{}
	log.Printf("DNS server change follow-up: %d automatic attempts found the server busy; it now waits for Refresh state on the DNS server card or the next panel start", s.followUpAttempts)
}

func (p *Panel) forgetDNSEngineFollowUp() {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	s.forgetFollowUpLocked()
	s.mu.Unlock()
}

// dnsEngineFollowUpWaiting reports the change whose last run of the follow-up
// ended still pending (empty when none did since the panel started), whether
// it waits for the server: refused only because the host was busy AND an
// automatic attempt is still due (C1), and when that attempt is due.
func (p *Panel) dnsEngineFollowUpWaiting() (switchID string, waits bool, nextAt time.Time) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.followUpArmed {
		nextAt = s.followUpNextAt
	}
	return s.followUpSwitchID, s.followUpArmed && s.followUpBusy, nextAt
}

// resumeDNSEngineFollowUpOnce is the reconciler's step: when an automatic
// attempt is due and no other change holds the host lock, it runs the pending
// follow-up once. Another change running is not an attempt.
func (p *Panel) resumeDNSEngineFollowUpOnce(ctx context.Context) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	due := s.followUpArmed && !s.now().Before(s.followUpNextAt)
	if due && s.followUpAttempts >= dnsEngineFollowUpMaxAttempts {
		// The note of the last attempt disarms it already; kept as a guard.
		s.disarmExhaustedFollowUpLocked()
		due = false
	}
	if due {
		s.followUpAttempts++
		s.followUpNextAt = s.now().Add(s.backoff(s.followUpAttempts))
	}
	s.mu.Unlock()
	if !due {
		return
	}
	if !p.serviceMutationMu.TryLock() {
		s.mu.Lock()
		if s.followUpArmed && s.followUpAttempts > 0 {
			s.followUpAttempts--
			s.followUpNextAt = s.now().Add(dnsPendingPublicationScanInterval)
		}
		s.mu.Unlock()
		return
	}
	defer p.serviceMutationMu.Unlock()
	p.dnsTopologyMu.Lock()
	defer p.dnsTopologyMu.Unlock()
	dnsPublicationMu.Lock()
	defer dnsPublicationMu.Unlock()
	attemptCtx, cancel := context.WithTimeout(ctx, dnsEngineFollowUpAttemptLimit)
	defer cancel()
	pending, err := p.finishPendingDNSEngineFollowUpLocked(attemptCtx)
	switch {
	case err != nil:
		log.Printf("DNS server change follow-up: automatic attempt: %v", err)
	case pending:
		log.Printf("DNS server change follow-up still waits for the server to be free; it is tried again by itself")
	default:
		log.Printf("DNS server change follow-up completed by its automatic re-check once the server was free")
	}
}

// finishPendingDNSEngineFollowUpLocked runs a detached pending follow-up once
// (the DNS card's Refresh path) and reports whether it is still pending. With
// no pending follow-up it does nothing. The caller holds serviceMutationMu,
// dnsTopologyMu and dnsPublicationMu in that order.
func (p *Panel) finishPendingDNSEngineFollowUpLocked(ctx context.Context) (bool, error) {
	state, err := readDNSEngineDBState(ctx, p.db.GetDB())
	if err != nil {
		return false, err
	}
	marker, err := readDNSEngineOperationMarker(ctx, p.db.GetDB())
	if err != nil {
		return false, err
	}
	if marker == nil || marker.Phase != dnsEngineOperationPostCommit ||
		state.CurrentSwitchID != "" {
		// Nothing detached is pending (an attached switch has its own
		// recovery, which ends in the same follow-up).
		if marker == nil {
			p.forgetDNSEngineFollowUp()
		}
		return false, nil
	}
	if _, err := p.recoverDNSEngineSwitchWithPostCommitLocksLocked(ctx, nil); err != nil {
		return true, err
	}
	remaining, err := readDNSEngineOperationMarker(ctx, p.db.GetDB())
	if err != nil {
		return true, err
	}
	return remaining != nil && remaining.Phase == dnsEngineOperationPostCommit &&
		remaining.SwitchID == marker.SwitchID && remaining.RequestID == marker.RequestID, nil
}

const (
	dnsEngineFollowUpReasonHostBusy = "host_busy"

	dnsEngineFollowUpPendingBusyMessage = "The earlier DNS server change is done, but its last step " +
		"(opening DNS in the firewall, or bringing a taken-over PowerDNS's zones in line, then checking " +
		"the components) waits because another change or " +
		"the package manager is still running on the server, so a new DNS server change cannot start yet. " +
		"Nobody needs to act now: CelikPanel finishes that step by itself once the server is free " +
		"(Refresh state on the Authoritative DNS server card tries it at once); then start the new change again."
	dnsEngineFollowUpPendingMessage = "The earlier DNS server change is done, but its last step " +
		"(opening DNS in the firewall, or bringing a taken-over PowerDNS's zones in line, then the component check) " +
		"has not finished, so a new DNS server change cannot start yet. " +
		"The server's administrator presses Refresh state on the Authoritative DNS server card, which runs that step again; " +
		"once it has finished, start the new change again. If it stays, Components shows what is wrong."
)

// writeDNSEngineFollowUpPending refuses a new DNS server change while the
// earlier change's follow-up is pending: the reason, who acts, the next step
// and how work resumes (D-024). Nothing was started.
func (p *Panel) writeDNSEngineFollowUpPending(w http.ResponseWriter) {
	_, waits, _ := p.dnsEngineFollowUpWaiting()
	body := apiErrorBody{
		Error: dnsEngineFollowUpPendingMessage, Code: errCodeDNSEngineFollowUpPending,
	}
	if waits {
		body.Error = dnsEngineFollowUpPendingBusyMessage
		body.Reason = dnsEngineFollowUpReasonHostBusy
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(body)
}

// dnsEngineFollowUpView tells the DNS server card that the committed change's
// last step is still pending, and whether it waits for the server to be free
// (finished by itself) or needs a person.
type dnsEngineFollowUpView struct {
	WaitsForServer bool   `json:"waits_for_server"`
	NextCheckAt    string `json:"next_check_at,omitempty"`
}

// dnsEngineFollowUpViewFor reads the pending follow-up for the card. Read only.
//
// The notice is shown only when a run of the last step has ended still
// pending for exactly the change the marker names (C2). A marker that no run
// has ended on yet is the change's own commit window (the step runs right
// after the commit, for seconds; a status read takes no lock and must not
// call that "did not finish"). After a panel restart memory is empty, but the
// start-up recovery runs the step once before the panel's pages are served
// and notes its result, so the notice is back from the first read. If that
// recovery stopped before it ran the step (a known limit, recorded in
// docs/RESILIENCE-CONTRACT.md), the card shows no notice until a run of the
// step ends: Refresh state runs it.
func (p *Panel) dnsEngineFollowUpViewFor(ctx context.Context, state dnsEngineDBState) (*dnsEngineFollowUpView, error) {
	if state.CurrentSwitchID != "" {
		return nil, nil
	}
	marker, err := readDNSEngineOperationMarker(ctx, p.db.GetDB())
	if err != nil {
		return nil, err
	}
	if marker == nil || marker.Phase != dnsEngineOperationPostCommit {
		return nil, nil
	}
	notedSwitchID, waits, nextAt := p.dnsEngineFollowUpWaiting()
	if notedSwitchID == "" || notedSwitchID != marker.SwitchID {
		return nil, nil
	}
	view := &dnsEngineFollowUpView{WaitsForServer: waits}
	if waits && !nextAt.IsZero() {
		view.NextCheckAt = nextAt.UTC().Format(time.RFC3339)
	}
	return view, nil
}
