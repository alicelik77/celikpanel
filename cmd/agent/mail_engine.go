package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Remote copies of mailboxes, the Agent's half (23 Dec 2026, design "Mail
// backup", slice 3).
//
// A backup engine sends the newest finished nightly copy, never the living
// mailbox, to a store at the owner's remote place; one mailbox is one store.
// The engine is one role with one place (D-056): mailBackupEngine below. Only
// mail_engine_restic*.go names today's program; another engine is another
// implementation and a line in installedMailBackupEngine.
//
// A run belongs to one mailbox. It is started by the Panel, answered at once
// and followed by reading it; it lives in memory only. When the Agent stops,
// what the engine did not finish is found and finished by the next run: the
// store stays usable at every moment.
//
// Uzak posta kopyaları: yedek programı bitmiş gecelik kopyayı gönderir,
// yaşayan kutuya dokunmaz. Programın adı yalnız mail_engine_restic*.go'dadır.

// mailEngineRun is what the engine is given.
type mailEngineRun struct {
	id         string
	socket     string
	passphrase string
	server     string
	cache      string
	progress   func(done, total int64)
}

// mailEngineEntry is one file of a copy in the store.
type mailEngineEntry struct {
	path string // begins with "/", as in the copy
	size int64
}

type mailBackupEngine interface {
	// The names are the engine's own: the guard on raw child processes
	// (service_mutation_process_escape_contract_test.go) follows calls by
	// name, and no durable operation leads here.

	// state says whether it is there and may be used here.
	state(ctx context.Context) transport.MailEngineState
	// install brings it from the system's own packages.
	install(ctx context.Context) error
	// createStore makes an empty store.
	createStore(ctx context.Context, run mailEngineRun) error
	// sendCopy adds the finished copy in dir; at and kind come with it.
	sendCopy(ctx context.Context, run mailEngineRun, dir string, at time.Time, kind string) (transport.MailEngineCopy, error)
	// storeCopies lists this server's copies in the store, newest first.
	storeCopies(ctx context.Context, run mailEngineRun) ([]transport.MailEngineCopy, error)
	// keepCopies checks the whole store and takes away what neither number holds;
	// the newest copy always stays, and must be the one named. A copy that is
	// not known was sent by somebody else: nothing is taken away then.
	keepCopies(ctx context.Context, run mailEngineRun, newest string, known []string, daily, weekly int) (removed int, err error)
	// checkStore checks the store and reads one part of so many of its content.
	// Part 0 reads none of it, but everything else anew from the place, and
	// not from what this server remembers of it.
	checkStore(ctx context.Context, run mailEngineRun, part, parts int) error
	// readCopyFile reads one small file of a copy.
	readCopyFile(ctx context.Context, run mailEngineRun, copy, path string, most int) ([]byte, error)
	// listCopyFiles visits every file of a copy.
	listCopyFiles(ctx context.Context, run mailEngineRun, copy string, visit func(mailEngineEntry) error) error
	// fetchCopyFiles puts the named files, or whole folders, of a copy into dir. It may
	// bring more than was named, never less without an error.
	fetchCopyFiles(ctx context.Context, run mailEngineRun, copy string, paths []string, dir string) error
	// endOldRuns ends what an earlier Agent left running.
	endOldRuns()
}

// mailBackupEngineFor is the engine of this server (a seam for tests).
var mailBackupEngineFor = installedMailBackupEngine

const (
	mailEngineRunsMost  = 8  // at one time
	mailEngineEndedMost = 64 // ended ones still to be read
	mailEngineKeepEnded = time.Hour
	mailEngineCacheIdle = 10 * 24 * time.Hour // longer than a week, and than any run
)

// What the engine keeps of the stores on this server's disk is written as the
// remote place sends it, so it has bounds of its own (seams for tests). A
// mailbox of half a million messages needs some 300 MB.
var (
	mailEngineCacheMost    int64 = 2 << 30 // of one store
	mailEngineCachesMost   int64 = 4 << 30 // of the stores nothing works on
	mailEngineCacheLook          = 2 * time.Second
	mailEngineCacheMeasure       = 5 // every so many looks its size is counted
)

var (
	// mailEngineTimes bound a run. A first copy over a slow line takes several
	// turns, so that one large mailbox does not hold up the others: the next
	// turn goes on from what the engine has noted at the place, about every ten
	// minutes (measured, 23 Dec 2026).
	mailEngineTimes = map[string]time.Duration{
		transport.MailEngineCreate: 10 * time.Minute, transport.MailEngineSend: 4 * time.Hour,
		transport.MailEngineKeep: 6 * time.Hour, transport.MailEngineCheck: 6 * time.Hour,
		transport.MailEngineFetch: 12 * time.Hour,
	}
	// mailEngineCacheDir holds what the engine remembers about each store so
	// that a day needs few requests. It is encrypted as the store is and can
	// be deleted at any time.
	mailEngineCacheDir = "/var/cache/celikpanel-mail-engine"
	// mailEngineSocketRoot is the Panel's data folder with the sockets.
	mailEngineSocketRoot = "/var/lib/celikpanel/" + transport.MailEngineSocketDir
	mailEngineCleared    sync.Once
)

type mailEngineJob struct {
	mu     sync.Mutex
	state  transport.MailEngineRunState
	ended  time.Time
	stop   bool
	cancel context.CancelFunc
	store  int64
}

func (j *mailEngineJob) set(change func(*transport.MailEngineRunState)) {
	j.mu.Lock()
	change(&j.state)
	j.mu.Unlock()
}

var mailEngineBook = struct {
	sync.Mutex
	runs map[string]*mailEngineJob
}{runs: map[string]*mailEngineJob{}}

func mailEngineRefusal(err error) transport.MailBackAnswer {
	f := mailEngineFailureOf(err)
	return transport.MailBackAnswer{Code: f.code, Class: transport.MailEngineClassOf(f.code), Detail: f.detail}
}

func mailEngineFailureOf(err error) *mailNightFailure {
	var f *mailNightFailure
	switch {
	case errors.As(err, &f):
		return f
	case errors.Is(err, context.DeadlineExceeded):
		return mailNightFail(transport.MailEngineCodeTimeLimit, "it did not finish in the time one run may take; the next run goes on from what is stored")
	}
	return mailNightFail(transport.MailEngineCodeFailed, boundedNativeDetail(err.Error()))
}

func (a *Agent) MailEngineStateV1(_ *transport.Empty, resp *transport.MailEngineState) error {
	if resp == nil {
		return errors.New("a response is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	*resp = mailBackupEngineFor().state(ctx)
	if resp.Code == transport.MailEngineCodeBusy { // while the server starts: not known, and not "cannot"
		return errors.New(resp.Detail)
	}
	resp.Class = transport.MailEngineClassOf(resp.Code)
	return nil
}

// MailEngineInstallV1 installs the engine from the system's own packages. The
// Panel asks only when a person turned a remote copy on or pressed "Install
// again": a program its owner removed never comes back by itself.
func (a *Agent) MailEngineInstallV1(req *transport.MailEngineInstallRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("engine install request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "installing the backup program of the mail copies"); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Minute)
	defer cancel()
	if err := mailBackupEngineFor().install(ctx); err != nil {
		if f := mailEngineFailureOf(err); f.code == transport.MailEngineCodeBusy { // while the server starts: the Panel asks again
			return err
		}
		*resp = mailEngineRefusal(err)
		return nil
	}
	*resp = transport.MailBackAnswer{Accepted: true}
	return nil
}

var (
	mailEngineServerName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,90}$`)
	mailEngineCopyID     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func validMailEngineRun(req *transport.MailEngineRunRequest) bool {
	if req.StoreNumber < 1 || !transport.ValidMailBackJobID(req.RunID) || mailEngineTimes[req.Work] == 0 {
		return false
	}
	if !validMailBackMailboxes(req.DomainID, []transport.MailBackMailbox{req.Mailbox}) || !mailEngineServerName.MatchString(req.Server) || remotebackup.ValidPassphrase(req.Passphrase) != nil {
		return false
	}
	switch req.Work {
	case transport.MailEngineKeep:
		return mailEngineCopyID.MatchString(req.Newest) && len(req.Known) <= transport.MailEngineKnownMost &&
			!slices.ContainsFunc(req.Known, func(id string) bool { return !mailEngineCopyID.MatchString(id) }) && req.KeepDaily >= 0 && req.KeepDaily <= remotebackup.MaxKeepDaily &&
			req.KeepWeekly >= 0 && req.KeepWeekly <= remotebackup.MaxKeepWeekly
	case transport.MailEngineCheck:
		return req.Part >= 0 && req.Part <= transport.MailEngineCheckParts
	case transport.MailEngineFetch:
		_, err := time.Parse(time.RFC3339, req.At)
		return err == nil && mailEngineCopyID.MatchString(req.Copy) && transport.ValidMailBackJobID(req.BackJob) &&
			(req.Kind == transport.MailNightKindNight || req.Kind == transport.MailNightKindPressed)
	}
	return true
}

// MailEngineRunV1 starts one run and returns at once.
func (a *Agent) MailEngineRunV1(req *transport.MailEngineRunRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("engine run request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "a remote copy of a mailbox"); err != nil {
		return err
	}
	if !validMailEngineRun(req) {
		*resp = mailEngineRefusal(mailNightFail(transport.MailNightCodeInvalid, "the mailbox or the work was not named correctly"))
		return nil
	}
	mailEngineBook.Lock()
	defer mailEngineBook.Unlock()
	if mailEngineBook.runs[req.RunID] != nil {
		*resp = transport.MailBackAnswer{Accepted: true}
		return nil
	}
	running, ended, oldest := 0, 0, ""
	var oldestEnd time.Time
	for id, job := range mailEngineBook.runs {
		job.mu.Lock()
		over, at, store := job.state.Ended, job.ended, job.store
		job.mu.Unlock()
		switch {
		case !over && store == req.StoreNumber:
			*resp = mailEngineRefusal(mailNightFail(transport.MailEngineCodeBusy, "another run works on this store"))
			return nil
		case !over:
			running++
		case time.Since(at) > mailEngineKeepEnded:
			delete(mailEngineBook.runs, id)
		default:
			if ended++; oldest == "" || at.Before(oldestEnd) {
				oldest, oldestEnd = id, at
			}
		}
	}
	if running >= mailEngineRunsMost {
		*resp = mailEngineRefusal(mailNightFail(transport.MailEngineCodeBusy, "the server already works on as many stores as it may"))
		return nil
	}
	if ended >= mailEngineEndedMost {
		delete(mailEngineBook.runs, oldest)
	}
	ctx, cancel := context.WithTimeout(context.Background(), mailEngineTimes[req.Work])
	job := &mailEngineJob{cancel: cancel, store: req.StoreNumber, state: transport.MailEngineRunState{Known: true}}
	mailEngineBook.runs[req.RunID] = job
	work := *req
	req.Passphrase = ""
	go job.runEngineJob(ctx, work)
	*resp = transport.MailBackAnswer{Accepted: true}
	return nil
}

func (j *mailEngineJob) runEngineJob(ctx context.Context, req transport.MailEngineRunRequest) {
	defer j.cancel()
	var err error
	defer func() {
		if v := recover(); v != nil {
			log.Printf("mail engine: a run ended by an internal error: %v", v)
			err = mailNightFail(transport.MailEngineCodeFailed, "an internal error ended it")
		}
		j.mu.Lock()
		defer j.mu.Unlock()
		if err != nil {
			f := mailEngineFailureOf(err)
			if j.stop {
				f = mailNightFail(transport.MailEngineCodeStopped, "stopped")
			}
			j.state.Code, j.state.Class, j.state.Detail = f.code, transport.MailEngineClassOf(f.code), f.detail
		}
		j.state.Ended, j.ended = true, time.Now()
	}()
	engine := mailBackupEngineFor()
	mailEngineCleared.Do(engine.endOldRuns)
	run := mailEngineRun{
		id: req.RunID, passphrase: req.Passphrase, server: req.Server,
		socket: filepath.Join(mailEngineSocketRoot, req.RunID, transport.MailEngineSocketName),
		cache:  filepath.Join(mailEngineCacheDir, fmt.Sprintf("s%d", req.StoreNumber)),
		progress: func(done, total int64) {
			j.set(func(s *transport.MailEngineRunState) { s.Done, s.Total = done, total })
		},
	}
	if state := engine.state(ctx); state.Code != "" {
		err = mailNightFail(state.Code, state.Detail)
		return
	}
	sweepMailEngineCaches(mailEngineBusyCaches())
	if err = os.MkdirAll(run.cache, 0o700); err != nil {
		return
	}
	now := time.Now()
	_ = os.Chtimes(run.cache, now, now)
	if err = mailEngineRoom(); err != nil {
		return
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		watchMailEngineCache(ctx, stop, run.cache)
	}()
	defer func() {
		// Why it was stopped says more than that it was.
		if f := (*mailNightFailure)(nil); errors.As(context.Cause(ctx), &f) {
			err = f
		}
		stop(nil)
		<-watched
		if f := (*mailNightFailure)(nil); errors.As(err, &f) && f.code == transport.MailEngineCodeTooLarge {
			_ = os.RemoveAll(run.cache)
		}
	}()
	switch req.Work {
	case transport.MailEngineCreate:
		err = engine.createStore(ctx, run)
	case transport.MailEngineSend:
		err = j.sendNewest(ctx, engine, run, &req)
	case transport.MailEngineKeep:
		var removed int
		removed, err = engine.keepCopies(ctx, run, req.Newest, req.Known, req.KeepDaily, req.KeepWeekly)
		if f := (*mailNightFailure)(nil); errors.As(err, &f) && f.code == transport.MailEngineCodeForeign {
			err = errors.Join(err, j.readStoreList(ctx, engine, run, &req)) // whose they are is for the Panel to show
		} else if err == nil {
			j.set(func(s *transport.MailEngineRunState) { s.Removed = removed })
			err = j.readStoreList(ctx, engine, run, &req)
		}
	case transport.MailEngineCheck:
		if err = engine.checkStore(ctx, run, req.Part, transport.MailEngineCheckParts); err == nil {
			err = j.readStoreList(ctx, engine, run, &req)
		}
	case transport.MailEngineFetch:
		err = fetchMailCopy(ctx, engine, run, &req)
	}
}

func mailEngineBusyCaches() map[string]bool {
	mailEngineBook.Lock()
	defer mailEngineBook.Unlock()
	busy := map[string]bool{}
	for _, job := range mailEngineBook.runs {
		job.mu.Lock()
		if !job.state.Ended {
			busy[fmt.Sprintf("s%d", job.store)] = true
		}
		job.mu.Unlock()
	}
	return busy
}

// sweepMailEngineCaches removes what the engine remembered about stores it
// has not worked on for a week and a half (turned off, or removed), and the
// longest unused ones while all of them together are too large or the disk is
// short. One that is worked on again is read anew from the place.
func sweepMailEngineCaches(busy map[string]bool) {
	entries, err := os.ReadDir(mailEngineCacheDir)
	if err != nil {
		return
	}
	type idle struct {
		path string
		used time.Time
		size int64
	}
	var all []idle
	sum := int64(0)
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || busy[entry.Name()] {
			continue
		}
		one := idle{path: filepath.Join(mailEngineCacheDir, entry.Name()), used: info.ModTime()}
		one.size = mailEngineCacheSize(one.path)
		all, sum = append(all, one), sum+one.size
	}
	slices.SortFunc(all, func(a, b idle) int { return a.used.Compare(b.used) })
	for _, one := range all {
		if time.Since(one.used) < mailEngineCacheIdle && sum <= mailEngineCachesMost && mailEngineRoom() == nil {
			return
		}
		if err := os.RemoveAll(one.path); err != nil {
			log.Printf("mail engine: an unused cache was not removed: %v", err)
			continue
		}
		sum -= one.size
	}
}

func mailEngineCacheSize(dir string) int64 {
	size := int64(0)
	_ = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if info, err := entry.Info(); err == nil {
				size += info.Size()
			}
		}
		return nil // what vanishes meanwhile takes no room
	})
	return size
}

// mailEngineRoom: nil while the disk of the caches has its floor.
func mailEngineRoom() error {
	free, err := mailEngineFreeBytes(mailEngineCacheDir)
	if err != nil {
		return mailNightFail(transport.MailEngineCodeDisk, "the free space of the disk could not be read: "+boundedNativeDetail(err.Error()))
	}
	if free < transport.MailNightDiskFloorBytes {
		return mailNightFail(transport.MailEngineCodeDisk, "less than 2 GB is free on the disk with "+mailEngineCacheDir)
	}
	return nil
}

// watchMailEngineCache ends a run that would fill the disk everybody shares.
func watchMailEngineCache(ctx context.Context, stop context.CancelCauseFunc, cache string) {
	for look := 1; ; look++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(mailEngineCacheLook):
		}
		if short := mailEngineRoom(); short != nil {
			stop(short)
			return
		}
		if look%mailEngineCacheMeasure == 0 && mailEngineCacheSize(cache) > mailEngineCacheMost {
			stop(mailNightFail(transport.MailEngineCodeTooLarge, fmt.Sprintf("what the store lists about its copies takes more than %d GB", mailEngineCacheMost>>30)))
			return
		}
	}
}

func (j *mailEngineJob) readStoreList(ctx context.Context, engine mailBackupEngine, run mailEngineRun, req *transport.MailEngineRunRequest) error {
	copies, err := engine.storeCopies(ctx, run)
	if err != nil {
		return err
	}
	return j.tell(copies, req)
}

func (j *mailEngineJob) tell(copies []transport.MailEngineCopy, req *transport.MailEngineRunRequest) error {
	if err := markMailCopiesHere(copies, req); err != nil {
		return err
	}
	j.set(func(s *transport.MailEngineRunState) { s.Copies, s.Listed = copies, true })
	return nil
}

func (j *mailEngineJob) sendNewest(ctx context.Context, engine mailBackupEngine, run mailEngineRun, req *transport.MailEngineRunRequest) error {
	copies, err := engine.storeCopies(ctx, run)
	if err != nil {
		return err
	}
	if req.Adopt && len(copies) > 0 {
		if err := mailEngineCopyIsOf(ctx, engine, run, copies[0].ID, req.Mailbox); err != nil {
			return err
		}
	}
	sent, again, err := sendMailCopy(ctx, engine, run, req, copies)
	if err != nil {
		return err
	}
	j.set(func(s *transport.MailEngineRunState) { s.Sent, s.SentAt = sent.ID, sent.At })
	if again {
		return j.tell(copies, req)
	}
	return j.readStoreList(ctx, engine, run, req)
}

func (a *Agent) MailEngineRunStateV1(req *transport.MailEngineRunRef, resp *transport.MailEngineRunState) error {
	if req == nil || resp == nil {
		return errors.New("engine run request and response are required")
	}
	*resp = transport.MailEngineRunState{}
	mailEngineBook.Lock()
	job := mailEngineBook.runs[req.RunID]
	mailEngineBook.Unlock()
	if job != nil {
		job.set(func(s *transport.MailEngineRunState) { *resp = *s })
	}
	return nil
}

// MailEngineStopV1 ends a run. What is stored stays and is used by the next.
func (a *Agent) MailEngineStopV1(req *transport.MailEngineStopRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("engine stop request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "stopping a remote copy"); err != nil {
		return err
	}
	mailEngineBook.Lock()
	job := mailEngineBook.runs[req.RunID]
	mailEngineBook.Unlock()
	if job != nil {
		job.mu.Lock()
		job.stop = true
		job.mu.Unlock()
		job.cancel()
	}
	*resp = transport.MailBackAnswer{Accepted: job != nil}
	return nil
}
