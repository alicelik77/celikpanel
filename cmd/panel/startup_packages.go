package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A start whose recovery failed while the server's package manager still holds
// an installation that was cut off (real-system re-try, 27 December 2026).
//
// The power went inside the DNS server's own package. At its start the panel
// has to prove that the interrupted DNS change was undone, and the Agent cannot
// answer that while the package is unfinished. The panel closed every component
// change, "Finish" among them, so the one button that ends this state was
// refused, a restart gave the same answer, and after the owner's own command
// the changes stayed closed until yet another restart.
//
// Two things follow here, and no proof is weakened for them:
//
//   - "Finish", and nothing else, passes this closed state, and only when the
//     Agent lists unfinished packages at that moment (packageFinishAdmitted).
//   - The panel asks the Agent, by reading only, whether something is still
//     unfinished. Once nothing is, it runs the very reconciliation a restart
//     would run, and only one that ran to its end opens the changes. This is a
//     bounded background question; no page's read ever starts it.
//
// A recovery that failed after a privileged step (recoveryAfterSyncError) is
// never run again here, and a failure without unfinished packages keeps the
// answer it always had.
//
// Paket kurulumu yarıda kalmışken başarısız olan açılış kurtarması: yalnız
// "Tamamla" bu kapıdan geçer; paketler tamamlanınca panel, yeniden başlatmanın
// yapacağı uzlaştırmayı kendisi yapar. Hiçbir kanıt gevşetilmez.

// subsystemReasonUnfinishedPackages is the refusal's reason while the changes
// wait for unfinished packages (err.SUBSYSTEM_DEGRADED.unfinished_packages).
const subsystemReasonUnfinishedPackages = "unfinished_packages"

var (
	// The question is asked at most startupPackagesBound long; "Finish" asks
	// it again after that. The pause grows from the first to the longest.
	startupPackagesBound        = newTunableDuration(24 * time.Hour)
	startupPackagesFirstPause   = newTunableDuration(3 * time.Second)
	startupPackagesLongestPause = newTunableDuration(20 * time.Second)
)

// startupPackagesAttempts: how often a reconciliation that fails although
// nothing is unfinished any more is run before the ordinary closed state.
const startupPackagesAttempts = 5

// startupPackages is the one background question of this process.
type startupPackages struct {
	mu      sync.Mutex
	ctx     context.Context
	wake    chan struct{}
	running bool
	// known: rowID is the operation row the failed start left.
	known bool
	rowID string
	// seen: the Agent named unfinished packages, or a package manager at work,
	// since this start failed.
	seen bool
}

// startupRepeatKey carries the id of the row the failed start left. Management
// is open by then: another row belongs to work that began after the start and
// is never settled by the repeated reconciliation. "Finish"'s own row is the
// exception; settling it only reads.
type startupRepeatKey struct{}

func startupRepeatAdmitsRow(ctx context.Context, op *serviceOperation) error {
	expected, repeated := ctx.Value(startupRepeatKey{}).(string)
	if !repeated || op == nil || op.ID == expected || op.Kind == serviceOperationKindPackageFinish {
		return nil
	}
	return &recoveryHostLeaseHeldError{message: "service operation " + op.ID + " began after this start"}
}

// startupRecoveryClosed reports whether the component changes are closed by a
// start-up recovery that failed, not by its wait for the Agent.
func (p *Panel) startupRecoveryClosed() (degradedSubsystem, bool) {
	entry, held := p.subsystemDegraded(degradedSubsystemServiceOperations)
	return entry, held && (entry.Code == errCodeStartupRecoveryFailed || entry.Code == errCodeStartupRecoveryPackages)
}

// serviceOperationsWaitForPackages: closed until the unfinished packages are
// finished; it ends by itself.
func (p *Panel) serviceOperationsWaitForPackages() bool {
	entry, held := p.startupRecoveryClosed()
	return held && entry.Code == errCodeStartupRecoveryPackages
}

// packageFinishAdmitted is requireSubsystemOperational for "Finish" alone. An
// Agent job or another operation still refuses it afterwards, like any change.
func (p *Panel) packageFinishAdmitted(w http.ResponseWriter, r *http.Request) bool {
	if _, closed := p.startupRecoveryClosed(); closed {
		answer, err := readUnfinishedPackagesFromAgent(p, r.Context())
		if err == nil && answer.State == transport.UnfinishedPackagesFound {
			p.askStartupPackages(true)
			return true
		}
		if err != nil {
			log.Printf("package finish: reading what is unfinished before it is admitted: %v", err)
		}
	}
	return p.requireSubsystemOperational(w, degradedSubsystemServiceOperations)
}

// startStartupPackages begins the question after a start-up recovery that
// failed. It ends at once when nothing is unfinished.
func (p *Panel) startStartupPackages(ctx context.Context) {
	p.startupPackages.mu.Lock()
	p.startupPackages.ctx = ctx
	p.startupPackages.mu.Unlock()
	p.askStartupPackages(false)
}

// askStartupPackages asks now: it wakes the question that runs, or begins it.
// seen: the Agent has just named unfinished packages.
func (p *Panel) askStartupPackages(seen bool) {
	entry, closed := p.startupRecoveryClosed()
	if !closed || entry.afterSync {
		return
	}
	s := &p.startupPackages
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = s.seen || seen
	if s.wake == nil {
		s.wake = make(chan struct{}, 1)
	}
	if s.running {
		select {
		case s.wake <- struct{}{}:
		default:
		}
		return
	}
	if s.ctx == nil {
		s.ctx = context.Background()
	}
	if s.ctx.Err() != nil {
		return
	}
	if !s.known {
		ctx, cancel := context.WithTimeout(s.ctx, panelMutationFinishTimeout)
		op, err := p.activeServiceOperation(ctx)
		cancel()
		if err != nil {
			log.Printf("startup: reading the interrupted operation: %v", err)
		} else if op != nil {
			s.rowID = op.ID
		}
		s.known = err == nil
	}
	s.running = true
	go p.runStartupPackages(s.ctx, s.wake, s.rowID)
}

func (p *Panel) startupPackagesSeen(now bool) bool {
	s := &p.startupPackages
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = s.seen || now
	return s.seen
}

func (p *Panel) runStartupPackages(ctx context.Context, wake <-chan struct{}, rowID string) {
	defer func() {
		p.startupPackages.mu.Lock()
		p.startupPackages.running = false
		p.startupPackages.mu.Unlock()
	}()
	// An Agent job that began after the start is never cancelled here
	// (undecidedRetryAdmitsJob): no job of the failed start is active any more.
	attemptCtx := context.WithValue(context.WithValue(ctx, undecidedRetryKey{}, ""), startupRepeatKey{}, rowID)
	deadline := time.Now().Add(startupPackagesBound.get())
	pause, failed := startupPackagesFirstPause.get(), 0
	for {
		if _, closed := p.startupRecoveryClosed(); !closed || ctx.Err() != nil {
			return
		}
		answer, err := readUnfinishedPackagesFromAgent(p, ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			// Not known: asked again.
		case answer.State == transport.UnfinishedPackagesUnsupported:
			return
		case answer.State == transport.UnfinishedPackagesFound:
			failed = 0
			p.startupPackagesSeen(true)
			if p.relabelStartupRecovery(errCodeStartupRecoveryPackages, unfinishedPackagesRepair(answer).Command()) {
				log.Printf("startup: the interrupted change cannot be checked while a package installation on this server is unfinished; " +
					"the server owner presses Finish in the panel or runs the shown command; the panel then checks the change by itself, without a restart")
			}
		case answer.State == transport.UnfinishedPackagesBusy:
			// A package manager at work right after the start may be what kept
			// the change from being checked, and may finish the packages itself.
			p.startupPackagesSeen(true)
		case answer.State == transport.UnfinishedPackagesNone && !p.startupPackagesSeen(false):
			// Another cause: closed as before, a restart checks again.
			return
		case answer.State == transport.UnfinishedPackagesNone:
			recovered, err := p.recoverInterruptedServiceOperations(attemptCtx)
			if ctx.Err() != nil {
				return
			}
			if err == nil {
				clearServiceOperationSettle(rowID)
				p.clearSubsystemDegraded(degradedSubsystemServiceOperations)
				log.Printf("startup: no package installation is unfinished any more; the interrupted change was reconciled (%d ended) and component changes are open again", recovered)
				return
			}
			var afterSync *recoveryAfterSyncError
			if errors.As(err, &afterSync) {
				p.closeStartupRecovery(err)
				return
			}
			if !errors.Is(err, errRecoveryHostLeaseHeld) {
				if failed++; failed >= startupPackagesAttempts {
					p.closeStartupRecovery(err)
					return
				}
			}
		}
		if !time.Now().Before(deadline) {
			if p.relabelStartupRecovery(errCodeStartupRecoveryFailed, "") {
				log.Printf("startup: packages stayed unfinished for %s; the panel stops asking by itself; Finish asks again", startupPackagesBound.get())
			}
			return
		}
		timer := time.NewTimer(pause)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-wake:
			timer.Stop()
			pause = startupPackagesFirstPause.get()
		case <-timer.C:
			pause = min(2*pause, startupPackagesLongestPause.get())
		}
	}
}

func (p *Panel) closeStartupRecovery(cause error) {
	p.replaceSubsystemDegraded(degradedSubsystemServiceOperations, errCodeStartupRecoveryFailed, cause)
	log.Printf("DEGRADED %s: nothing is unfinished in the package manager any more, but the interrupted service operations could not be recovered: %v; restarting celikpanel-panel asks again",
		degradedSubsystemServiceOperations, cause)
}

// relabelStartupRecovery says what the closed state waits for, and the owner's
// command for it; the diagnosis and its time stay. True when the code changed.
func (p *Panel) relabelStartupRecovery(code, repairCommand string) bool {
	p.degradedMu.Lock()
	defer p.degradedMu.Unlock()
	entry, held := p.degraded[degradedSubsystemServiceOperations]
	if !held || (entry.Code != errCodeStartupRecoveryFailed && entry.Code != errCodeStartupRecoveryPackages) {
		return false
	}
	changed := entry.Code != code
	entry.Code, entry.repairCommand = code, repairCommand
	p.degraded[degradedSubsystemServiceOperations] = entry
	return changed
}

// dnsEngineSwitchUnsettled reports whether an interrupted DNS server change
// still has to be settled.
func (p *Panel) dnsEngineSwitchUnsettled(ctx context.Context) (bool, error) {
	state, err := readDNSEngineDBState(ctx, p.db.GetDB())
	if err != nil {
		return false, err
	}
	marker, err := readDNSEngineOperationMarker(ctx, p.db.GetDB())
	if err != nil {
		return false, err
	}
	return state.CurrentSwitchID != "" || marker != nil, nil
}

// settleInterruptedFinishLocked ends the row of a "Finish" the panel lost sight
// of, by the ordinary reconciliation, which only reads for this kind. Where
// that goes on in its own goroutine it is waited for, so the caller goes on
// under the process lock it holds. lockLeft: the wait ran out; the lock is
// released when that goroutine ends.
func (p *Panel) settleInterruptedFinishLocked(ctx, recoveryCtx context.Context, op *serviceOperation) (settled int64, lockLeft bool, err error) {
	ended := make(chan struct{})
	settled, resumed, err := p.reconcileInterruptedServiceOperationLocked(ctx, recoveryCtx, op, func() { close(ended) }, false)
	if err != nil || !resumed {
		return settled, false, err
	}
	select {
	case <-ended:
		return 1, false, nil
	case <-recoveryCtx.Done():
		go func() {
			<-ended
			p.serviceMutationMu.Unlock()
		}()
		return 0, true, &recoveryHostLeaseHeldError{message: "the interrupted package finish " + op.ID + " is still being read"}
	}
}
