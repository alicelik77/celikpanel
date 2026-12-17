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
// manager), so nothing of it began and it is run again unchanged.
func dnsEngineFollowUpRefusedBusy(result dnsEnginePostCommitResult) bool {
	if !result.failed() {
		return false
	}
	for _, err := range []error{result.NormalizationErr, result.FirewallErr, result.ScanErr} {
		if err != nil && !hostMutationRefusedAsBusy(err) {
			return false
		}
	}
	return true
}

// noteDNSEngineFollowUpResult records the outcome of every follow-up run
// (reconcileDNSEnginePostCommitLocked). A busy-only failure arms the automatic
// re-check (a person's run after the attempts ended starts a new episode); any
// other failure disarms it, since repeating would not change it; success
// forgets it.
func (p *Panel) noteDNSEngineFollowUpResult(result dnsEnginePostCommitResult) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !result.failed() {
		s.followUpArmed, s.followUpBusy = false, false
		s.followUpAttempts, s.followUpNextAt = 0, time.Time{}
		return
	}
	s.followUpBusy = dnsEngineFollowUpRefusedBusy(result)
	if !s.followUpBusy {
		s.followUpArmed = false
		return
	}
	if !s.followUpArmed {
		s.followUpArmed, s.followUpAttempts = true, 0
	}
	s.followUpNextAt = s.now().Add(s.backoff(s.followUpAttempts))
}

func (p *Panel) forgetDNSEngineFollowUp() {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	s.followUpArmed, s.followUpBusy = false, false
	s.followUpAttempts, s.followUpNextAt = 0, time.Time{}
	s.mu.Unlock()
}

// dnsEngineFollowUpWaiting reports whether the last run of the pending
// follow-up was refused only because the host was busy, and when the next
// automatic attempt is due (zero when none is due any more).
func (p *Panel) dnsEngineFollowUpWaiting() (busy bool, nextAt time.Time) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.followUpArmed {
		nextAt = s.followUpNextAt
	}
	return s.followUpBusy, nextAt
}

// resumeDNSEngineFollowUpOnce is the reconciler's step: when an automatic
// attempt is due and no other change holds the host lock, it runs the pending
// follow-up once. Another change running is not an attempt.
func (p *Panel) resumeDNSEngineFollowUpOnce(ctx context.Context) {
	s := p.dnsPendingPublications()
	s.mu.Lock()
	due := s.followUpArmed && !s.now().Before(s.followUpNextAt)
	if due && s.followUpAttempts >= dnsEngineFollowUpMaxAttempts {
		s.followUpArmed, due = false, false
		log.Printf("DNS server change follow-up: %d automatic attempts found the server busy; it now waits for Refresh state on the DNS server card or the next panel start", s.followUpAttempts)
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
		s.followUpAttempts--
		s.followUpNextAt = s.now().Add(dnsPendingPublicationScanInterval)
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
		"(opening DNS in the firewall and checking the components) waits because another change or " +
		"the package manager is still running on the server, so a new DNS server change cannot start yet. " +
		"Nobody needs to act now: CelikPanel finishes that step by itself once the server is free " +
		"(Refresh state on the Authoritative DNS server card tries it at once); then start the new change again."
	dnsEngineFollowUpPendingMessage = "The earlier DNS server change is done, but its last step " +
		"(the firewall and the component check) has not finished, so a new DNS server change cannot start yet. " +
		"The server's administrator presses Refresh state on the Authoritative DNS server card, which runs that step again; " +
		"once it has finished, start the new change again. If it stays, Components shows what is wrong."
)

// writeDNSEngineFollowUpPending refuses a new DNS server change while the
// earlier change's follow-up is pending: the reason, who acts, the next step
// and how work resumes (D-024). Nothing was started.
func (p *Panel) writeDNSEngineFollowUpPending(w http.ResponseWriter) {
	busy, _ := p.dnsEngineFollowUpWaiting()
	body := apiErrorBody{
		Error: dnsEngineFollowUpPendingMessage, Code: errCodeDNSEngineFollowUpPending,
	}
	if busy {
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
	busy, nextAt := p.dnsEngineFollowUpWaiting()
	view := &dnsEngineFollowUpView{WaitsForServer: busy}
	if busy && !nextAt.IsZero() {
		view.NextCheckAt = nextAt.UTC().Format(time.RFC3339)
	}
	return view, nil
}
