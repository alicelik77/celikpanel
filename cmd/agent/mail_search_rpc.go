package main

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Search inside messages (21 Dec 2026): the Agent's five calls. None of them
// names the mail store's program; that is mail_store_search.go's.
//
//   - MailSearchStatusV1 reads what the server holds (read only).
//   - MailSearchPackageV1 installs the index's package when it is missing and
//     writes CelikPanel's settings in their off form at once.
//   - MailSearchStatusV1 also says how much the disk that keeps the mail has
//     free and whether a mailbox is being worked on now.
//   - MailSearchApplyV1 writes the settings for on or off and reloads.
//   - MailSearchMailboxV1 indexes one mailbox's existing mail (or deletes its
//     index) and answers when it ended. One mailbox at a time on the whole
//     server: a second call while one runs is refused as busy, so a Panel that
//     restarted and asks again never starts a second run of the same mailbox.
//     The run dies with the Agent; asking again continues where the index
//     stops (the mail store indexes only what it has not indexed yet).
//   - MailSearchStopV1 stops the mailbox being indexed now.
//
// Ajanın ileti içinde arama çağrıları; programın adı yalnız posta deposunun
// tek yerindedir. Bir anda tek kutu dizinlenir.

var (
	// mailSearchWatchEvery is how often a run looks at the free space.
	mailSearchWatchEvery = 10 * time.Second
	// mailSearchRunLimit is one mailbox's upper time.
	mailSearchRunLimit = 6 * time.Hour
)

var (
	// mailSearchMu serialises the package and settings steps.
	mailSearchMu sync.Mutex
	// mailSearchRun is the one mailbox run of the server.
	mailSearchRun = struct {
		sync.Mutex
		cancel  context.CancelFunc
		stopped bool
	}{}
)

// MailSearchStatusV1 reads what the server holds. Read only.
func (a *Agent) MailSearchStatusV1(_ *transport.Empty, resp *transport.MailSearchStatus) error {
	if resp == nil {
		return errors.New("search status response is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	*resp = readMailSearchStatus(ctx)
	return nil
}

func readMailSearchStatus(ctx context.Context) transport.MailSearchStatus {
	searcher, err := mailStoreSearcherFor()
	if err != nil {
		f := mailSearchFailureOf(err, transport.MailSearchCodeUnreadable)
		state := transport.MailSearchUnsupported
		if f.code == transport.MailSearchCodeUnreadable {
			state = transport.MailSearchUnknown
		}
		return transport.MailSearchStatus{State: state, Code: f.code, Detail: f.detail}
	}
	status := searcher.status(ctx)
	mailSearchRun.Lock()
	status.Running = mailSearchRun.cancel != nil
	mailSearchRun.Unlock()
	return status
}

func mailSearchAnswer(resp *transport.MailSearchApplyResponse, err error) {
	f := mailSearchFailureOf(err, transport.MailSearchCodeInstallFailed)
	resp.Code, resp.Error, resp.Class = f.code, f.detail, transport.MailSearchClassOf(f.code)
}

// MailSearchPackageV1 installs the index's package when it is missing.
func (a *Agent) MailSearchPackageV1(req *transport.MailSearchPackageRequest, resp *transport.MailSearchApplyResponse) error {
	if req == nil || resp == nil {
		return errors.New("search package request and response are required")
	}
	*resp = transport.MailSearchApplyResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "installing the search index"); err != nil {
		mailSearchAnswer(resp, mailSearchFail(transport.MailSearchCodeInvalid, err.Error()))
		return nil
	}
	if !mailSearchMu.TryLock() {
		mailSearchAnswer(resp, mailSearchFail(transport.MailSearchCodeBusy, "another change of the search index is running; nothing was changed"))
		return nil
	}
	defer mailSearchMu.Unlock()
	searcher, err := mailStoreSearcherFor()
	if err != nil {
		mailSearchAnswer(resp, err)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Minute)
	defer cancel()
	// The package's own settings file turns the index on by itself, and
	// installing it may restart the mail store at once: CelikPanel's off form
	// is on disk first (the Panel's On writes it before this call; this is the
	// same rule for any other caller), under the mail lock as by every writer
	// of the mail store's settings.
	mailMutex.Lock()
	settled, steps, err := searcher.settleOff(ctx)
	mailMutex.Unlock()
	resp.Changed = settled
	resp.Steps = append(resp.Steps, steps...)
	if err != nil {
		mailSearchAnswer(resp, err)
		return nil
	}
	changed, err := searcher.ensurePackage(ctx)
	resp.Changed = resp.Changed || changed
	if changed {
		resp.Steps = append(resp.Steps, "the search index's package was installed")
	}
	if err != nil {
		mailSearchAnswer(resp, err)
		return nil
	}
	if changed {
		resp.Steps = append(resp.Steps, "the mail store's settings passed its check and it is running")
	} else {
		resp.Steps = append(resp.Steps, "the search index's package was already installed")
	}
	resp.Applied = true
	return nil
}

// MailSearchApplyV1 writes the settings for on or off and reloads.
func (a *Agent) MailSearchApplyV1(req *transport.MailSearchApplyRequest, resp *transport.MailSearchApplyResponse) error {
	if req == nil || resp == nil {
		return errors.New("search apply request and response are required")
	}
	*resp = transport.MailSearchApplyResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "changing the search index"); err != nil {
		mailSearchAnswer(resp, mailSearchFail(transport.MailSearchCodeInvalid, err.Error()))
		return nil
	}
	if !mailSearchMu.TryLock() {
		mailSearchAnswer(resp, mailSearchFail(transport.MailSearchCodeBusy, "another change of the search index is running; nothing was changed"))
		return nil
	}
	defer mailSearchMu.Unlock()
	// The mail store's settings are written under the mail lock, as by every
	// other writer of them.
	if !mailMutex.TryLock() {
		mailSearchAnswer(resp, mailSearchFail(transport.MailSearchCodeBusy, "another mail change is running; nothing was changed"))
		return nil
	}
	defer mailMutex.Unlock()
	searcher, err := mailStoreSearcherFor()
	if err != nil {
		mailSearchAnswer(resp, err)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	changed, steps, err := searcher.apply(ctx, req.Enabled)
	resp.Changed, resp.Steps = changed, steps
	if err != nil {
		mailSearchAnswer(resp, err)
		resp.State = searcher.status(ctx).State
		return nil
	}
	resp.Applied = true
	resp.State = searcher.status(ctx).State
	return nil
}

// MailSearchMailboxV1 indexes one mailbox (or deletes its index) and answers
// when it ended.
func (a *Agent) MailSearchMailboxV1(req *transport.MailSearchMailboxRequest, resp *transport.MailSearchMailboxResponse) error {
	if req == nil || resp == nil {
		return errors.New("search mailbox request and response are required")
	}
	*resp = transport.MailSearchMailboxResponse{}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "indexing a mailbox"); err != nil {
		return err
	}
	address, err := transport.CanonicalMailAddress(req.Address)
	if err != nil || address != req.Address {
		// A coded answer, so the Panel's pass counts the mailbox as not
		// indexed and goes on to the next one.
		resp.Code, resp.Detail = transport.MailSearchCodeMailboxUnknown, "the mailbox's address is not one the mail store can be asked about"
		resp.Class = transport.MailSearchClassOf(resp.Code)
		return nil
	}
	defer func() {
		if v := recover(); v != nil {
			log.Printf("search index: a mailbox run ended by an internal error: %v", v)
			*resp = transport.MailSearchMailboxResponse{Code: transport.MailSearchCodeIndexFailed, Detail: "an internal error ended it"}
			resp.Class = transport.MailSearchClassOf(resp.Code)
		}
	}()
	runMailSearchMailbox(address, req.Remove, resp)
	resp.Class = transport.MailSearchClassOf(resp.Code)
	return nil
}

func runMailSearchMailbox(address string, remove bool, resp *transport.MailSearchMailboxResponse) {
	fail := func(f *mailSearchFailure) { resp.Code, resp.Detail = f.code, f.detail }
	mailSearchRun.Lock()
	if mailSearchRun.cancel != nil {
		mailSearchRun.Unlock()
		fail(mailSearchFail(transport.MailSearchCodeBusy, "another mailbox is being indexed on this server"))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), mailSearchRunLimit)
	mailSearchRun.cancel, mailSearchRun.stopped = cancel, false
	mailSearchRun.Unlock()
	defer func() {
		mailSearchRun.Lock()
		mailSearchRun.cancel = nil
		mailSearchRun.Unlock()
		cancel()
	}()

	searcher, err := mailStoreSearcherFor()
	if err != nil {
		fail(mailSearchFailureOf(err, transport.MailSearchCodeIndexFailed))
		return
	}
	// The command brings its own index settings, so it runs while the
	// server's settings say off or on, but only while they are CelikPanel's
	// own: settings changed by hand decide for themselves.
	if status := searcher.status(ctx); !status.PackageInstalled || !status.Managed {
		fail(mailSearchFail(transport.MailSearchCodeNotManaged, "the server's search settings are not CelikPanel's own (or its package is missing), so no mailbox is indexed"))
		return
	}
	if err := searcher.mailboxUsable(ctx, address); err != nil {
		fail(mailSearchFailureOf(err, transport.MailSearchCodeMailboxUnknown))
		return
	}
	if !remove {
		if stop := mailSearchDiskCheck(ctx, searcher, address); stop != nil {
			fail(stop)
			return
		}
	}

	runCtx, stopRun := context.WithCancel(ctx)
	defer stopRun()
	var watchStop *mailSearchFailure
	var watchMu sync.Mutex
	if !remove {
		// The watch never outlives the run: every return below cancels it and
		// waits for it, so nothing of a finished run reads or writes later. Its
		// interval is read here, not inside it.
		every := mailSearchWatchEvery
		var watch sync.WaitGroup
		watch.Add(1)
		defer func() {
			stopRun()
			watch.Wait()
		}()
		go func() {
			defer watch.Done()
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for {
				select {
				case <-runCtx.Done():
					return
				case <-ticker.C:
				}
				if stop := mailSearchDiskCheck(runCtx, searcher, address); stop != nil && runCtx.Err() == nil {
					watchMu.Lock()
					watchStop = stop
					watchMu.Unlock()
					stopRun()
					return
				}
			}
		}()
	}
	command, err := searcher.mailboxCommand(address, remove)
	if err != nil {
		fail(mailSearchFailureOf(err, transport.MailSearchCodeIndexFailed))
		return
	}
	started := time.Now()
	stderr, runErr := mailSearchExec(runCtx, command)
	resp.Seconds = int64(time.Since(started).Seconds())
	watchMu.Lock()
	stopped := watchStop
	watchMu.Unlock()
	mailSearchRun.Lock()
	byPerson := mailSearchRun.stopped
	mailSearchRun.Unlock()
	switch {
	case stopped != nil:
		fail(stopped)
	case byPerson:
		fail(mailSearchFail(transport.MailSearchCodeStopped, "stopped; what was indexed so far stays and continuing goes on from there"))
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		fail(mailSearchFail(transport.MailSearchCodeTimeLimit, "one mailbox reached the upper time of six hours; continuing goes on from where it stopped"))
	case runErr != nil:
		detail := "the mail store's tool ended with an error"
		if stderr != "" {
			detail += ": " + stderr
		}
		fail(mailSearchFail(transport.MailSearchCodeIndexFailed, detail))
	default:
		resp.Done = true
	}
}

// mailSearchDiskCheck stops a run while the disk still has the copy tool's
// floor free where the mailbox keeps its mail; a free space that cannot be
// read stops it too (an index must never fill the disk).
func mailSearchDiskCheck(ctx context.Context, searcher mailStoreSearcher, address string) *mailSearchFailure {
	free, err := searcher.freeBytes(ctx, address)
	if err != nil {
		return mailSearchFail(transport.MailSearchCodeDiskLow, "the free space of the disk could not be read, so indexing stopped: "+boundedNativeDetail(err.Error()))
	}
	if free <= transport.MailSearchDiskFloorBytes {
		return mailSearchFail(transport.MailSearchCodeDiskLow, "the disk that keeps the mail came near full (2 GB left), so indexing stopped; what was indexed so far stays")
	}
	return nil
}

// MailSearchStopV1 stops the mailbox being indexed now.
func (a *Agent) MailSearchStopV1(req *transport.MailSearchStopRequest, resp *transport.MailSearchStopResponse) error {
	if req == nil || resp == nil {
		return errors.New("search stop request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "stopping the search indexing"); err != nil {
		return err
	}
	*resp = transport.MailSearchStopResponse{}
	mailSearchRun.Lock()
	defer mailSearchRun.Unlock()
	if mailSearchRun.cancel != nil {
		mailSearchRun.stopped = true
		mailSearchRun.cancel()
		resp.Stopped = true
	}
	return nil
}
