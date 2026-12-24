//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Remote copies of mailboxes, the Agent's half, with an engine in memory;
// below that, the real engine's one place with a stand-in for systemd-run.

const enginePass = "a long passphrase of the place"

type memoryEngine struct {
	mu     sync.Mutex
	stores map[string]transport.MailEngineCopy
	files  map[string]map[string]string
	// during runs while a copy is sent; wrote after a copy was fetched.
	during  func()
	wrote   func(dir string)
	refuse  error
	entered chan struct{}
	hold    chan struct{}
	asked   []string // what the last fetch named
	dirs    []string // what was sent
	filling int64    // what a check writes into its cache before it waits
}

func (e *memoryEngine) state(context.Context) transport.MailEngineState {
	return transport.MailEngineState{Name: "memory", Installed: true, Version: "1"}
}
func (e *memoryEngine) install(context.Context) error                    { return nil }
func (e *memoryEngine) createStore(context.Context, mailEngineRun) error { return e.refuse }
func (e *memoryEngine) endOldRuns()                                      {}

func (e *memoryEngine) checkStore(ctx context.Context, run mailEngineRun, _, _ int) error {
	if e.filling > 0 {
		if err := os.WriteFile(filepath.Join(run.cache, "list"), make([]byte, e.filling), 0o600); err != nil {
			return err
		}
	}
	if e.hold != nil {
		e.entered <- struct{}{}
		select {
		case <-e.hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return e.refuse
}

func (e *memoryEngine) sendCopy(_ context.Context, _ mailEngineRun, dir string, at time.Time, kind string) (transport.MailEngineCopy, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dirs = append(e.dirs, dir)
	sum := sha256.Sum256([]byte(fmt.Sprint(dir, len(e.stores))))
	copied := transport.MailEngineCopy{ID: hex.EncodeToString(sum[:]), At: at.UTC().Format(time.RFC3339), Kind: kind}
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		files[strings.TrimPrefix(path, dir)] = string(raw)
		copied.Files++
		return err
	})
	if e.during != nil {
		e.during()
	}
	e.stores[copied.ID], e.files[copied.ID] = copied, files
	return copied, errors.Join(err, e.refuse)
}

func (e *memoryEngine) storeCopies(context.Context, mailEngineRun) ([]transport.MailEngineCopy, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []transport.MailEngineCopy{}
	for _, one := range e.stores {
		out = append(out, one)
	}
	slices.SortFunc(out, func(a, b transport.MailEngineCopy) int { return strings.Compare(b.At, a.At) })
	return out, nil
}

func (e *memoryEngine) keepCopies(_ context.Context, _ mailEngineRun, newest string, known []string, _, _ int) (int, error) {
	for id := range e.stores {
		if id != newest && !slices.Contains(known, id) {
			return 0, mailNightFail(transport.MailEngineCodeForeign, "unknown")
		}
	}
	return 0, e.refuse
}

func (e *memoryEngine) readCopyFile(_ context.Context, _ mailEngineRun, copied, path string, _ int) ([]byte, error) {
	return []byte(e.files[copied][path]), nil
}

func (e *memoryEngine) listCopyFiles(_ context.Context, _ mailEngineRun, copied string, visit func(mailEngineEntry) error) error {
	for path, text := range e.files[copied] {
		if err := visit(mailEngineEntry{path: path, size: int64(len(text))}); err != nil {
			return err
		}
	}
	return nil
}

func (e *memoryEngine) fetchCopyFiles(_ context.Context, _ mailEngineRun, copied string, paths []string, dir string) error {
	e.asked = slices.Sorted(slices.Values(paths))
	for path, text := range e.files[copied] {
		if !slices.ContainsFunc(paths, func(one string) bool { return path == one || strings.HasPrefix(path, one+"/") }) {
			continue
		}
		if err := errors.Join(os.MkdirAll(filepath.Join(dir, filepath.Dir(path)), 0o755), os.WriteFile(filepath.Join(dir, path), []byte(text), 0o644)); err != nil {
			return err
		}
	}
	if e.wrote != nil {
		e.wrote(dir)
	}
	return e.refuse
}

func configureEngineTest(t *testing.T) (root, box string, store *backTestStore, engine *memoryEngine) {
	t.Helper()
	root, box, store = configureBackTest(t)
	engine = &memoryEngine{stores: map[string]transport.MailEngineCopy{}, files: map[string]map[string]string{}}
	savedEngine, savedCache, savedSockets := mailBackupEngineFor, mailEngineCacheDir, mailEngineSocketRoot
	mailBackupEngineFor = func() mailBackupEngine { return engine }
	mailEngineCacheDir, mailEngineSocketRoot = t.TempDir(), t.TempDir()
	t.Cleanup(func() {
		endEngineRuns(t) // a run still at work reads what is put back here and below
		mailBackupEngineFor, mailEngineCacheDir, mailEngineSocketRoot = savedEngine, savedCache, savedSockets
		mailEngineBook.Lock()
		clear(mailEngineBook.runs)
		mailEngineBook.Unlock()
		clear(mailFetchLive.jobs)
	})
	return root, box, store, engine
}

// endEngineRuns stops every run and waits until the last one is over.
func endEngineRuns(t *testing.T) {
	t.Helper()
	mailEngineBook.Lock()
	jobs := slices.Collect(maps.Values(mailEngineBook.runs))
	mailEngineBook.Unlock()
	for _, job := range jobs {
		job.cancel()
	}
	for _, job := range jobs {
		for i := 0; ; i++ {
			job.mu.Lock()
			over := job.state.Ended
			job.mu.Unlock()
			if over {
				break
			}
			if i > 2000 {
				t.Fatal("a run did not end with its test")
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
}

var engineTestRuns int

func engineRequest(work string) *transport.MailEngineRunRequest {
	engineTestRuns++
	return &transport.MailEngineRunRequest{ExpectedBuildCommit: buildCommit, RunID: fmt.Sprintf("%032x", engineTestRuns), Work: work, DomainID: 7,
		Mailbox: transport.MailBackMailbox{AccountID: 31, Address: nightTestAddress}, StoreNumber: 1, Server: "srv-0a1b2c3d", Passphrase: enginePass, Part: 1}
}

func startEngine(t *testing.T, req *transport.MailEngineRunRequest) transport.MailBackAnswer {
	t.Helper()
	var answer transport.MailBackAnswer
	mustDo(t, (&Agent{}).MailEngineRunV1(req, &answer))
	return answer
}

func engineState(t *testing.T, id string) transport.MailEngineRunState {
	t.Helper()
	var state transport.MailEngineRunState
	mustDo(t, (&Agent{}).MailEngineRunStateV1(&transport.MailEngineRunRef{RunID: id}, &state))
	return state
}

func runEngine(t *testing.T, req *transport.MailEngineRunRequest) transport.MailEngineRunState {
	t.Helper()
	if answer := startEngine(t, req); !answer.Accepted {
		t.Fatalf("%s: %+v", req.Work, answer)
	}
	for range 500 {
		if state := engineState(t, req.RunID); state.Ended {
			return state
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the run did not end")
	return transport.MailEngineRunState{}
}

func TestMailEngineSendsTheFinishedCopyOnly(t *testing.T) {
	root, box, _, engine := configureEngineTest(t)
	send := func() transport.MailEngineRunState { return runEngine(t, engineRequest(transport.MailEngineSend)) }
	if state := send(); state.Code != transport.MailEngineCodeNoCopy {
		t.Fatalf("without a copy: %+v", state)
	}
	nightMessage(t, box, "cur/one:2,S", backMail("one", "One"))
	dir, _ := keptNight(t, root, 7, 31, 14)
	first := send()
	if first.Code != "" || first.Sent == "" || !first.Listed || len(first.Copies) != 1 || !slices.Equal(engine.dirs, []string{dir}) {
		t.Fatalf("sent %+v from %v", first, engine.dirs)
	}
	// An answer that was lost: the same copy is not sent twice.
	if again := send(); again.Sent != first.Sent || len(engine.dirs) != 1 || len(again.Copies) != 1 {
		t.Fatalf("again: %+v", again)
	}
	// The copy was thinned out while it was being sent: that is no proof.
	later := time.Now().Add(24 * time.Hour)
	mailNightClock = func() time.Time { return later }
	nightMessage(t, box, "cur/two:2,S", backMail("two", "Two"))
	dir, _ = keptNight(t, root, 7, 31, 14)
	engine.during = func() { mustDo(t, os.RemoveAll(dir)) }
	if state := send(); state.Code != transport.MailEngineCodeCopyChanged || state.Sent != "" {
		t.Fatalf("a copy that vanished: %+v", state)
	}
	engine.during = nil
	// Another mailbox's store is not added to when this server did not know it.
	engine.stores, engine.files = map[string]transport.MailEngineCopy{}, map[string]map[string]string{}
	other := strings.Repeat("a", 64)
	engine.stores[other] = transport.MailEngineCopy{ID: other, At: "2026-01-01T00:00:00Z"}
	engine.files[other] = map[string]string{"/" + mailNightAccountFile: `{"address":"somebody@example.test"}`}
	req := engineRequest(transport.MailEngineSend)
	req.Adopt = true
	if state := runEngine(t, req); state.Code != transport.MailEngineCodeOtherMailbox || len(engine.stores) != 1 {
		t.Fatalf("another mailbox's store: %+v", state)
	}
}

// What this server sent is known by its nights, also when nothing was written
// down; what another machine sent is not, and then nothing is taken away.
func TestMailEngineTellsItsOwnCopies(t *testing.T) {
	root, box, _, engine := configureEngineTest(t)
	nightMessage(t, box, "cur/one:2,S", backMail("one", "One"))
	keptNight(t, root, 7, 31, 14)
	sent := runEngine(t, engineRequest(transport.MailEngineSend))
	if len(sent.Copies) != 1 || !sent.Copies[0].Here {
		t.Fatalf("its own copy: %+v", sent.Copies)
	}
	other := strings.Repeat("a", 64)
	engine.stores[other] = transport.MailEngineCopy{ID: other, At: "2026-01-01T00:00:00Z", Kind: transport.MailNightKindNight}
	keep := func(known ...string) transport.MailEngineRunState {
		req := engineRequest(transport.MailEngineKeep)
		req.Newest, req.Known, req.KeepDaily = sent.Sent, known, 7
		return runEngine(t, req)
	}
	if state := keep(); state.Code != transport.MailEngineCodeForeign || len(state.Copies) != 2 || state.Copies[1].Here || !state.Copies[0].Here {
		t.Fatalf("a copy of another machine: %+v", state)
	}
	if state := keep(other); state.Code != "" || !state.Listed {
		t.Fatalf("all are known: %+v", state)
	}
	bad := engineRequest(transport.MailEngineKeep)
	bad.Newest, bad.Known, bad.KeepDaily = sent.Sent, []string{"--all"}, 7
	if startEngine(t, bad).Accepted {
		t.Fatal("an option among the known copies")
	}
}

// What the place sends may not fill the disk everybody shares.
func TestMailEngineCacheIsBound(t *testing.T) {
	_, _, _, engine := configureEngineTest(t)
	savedMost, savedAll, savedLook, savedFree := mailEngineCacheMost, mailEngineCachesMost, mailEngineCacheLook, mailEngineFreeBytes
	defer func() {
		mailEngineCacheMost, mailEngineCachesMost, mailEngineCacheLook, mailEngineFreeBytes = savedMost, savedAll, savedLook, savedFree
	}()
	mailEngineCacheMost, mailEngineCachesMost, mailEngineCacheLook = 1000, 2500, 5*time.Millisecond
	var free atomic.Int64
	free.Store(1 << 40)
	mailEngineFreeBytes = func(string) (int64, error) { return free.Load(), nil }
	engine.entered, engine.hold, engine.filling = make(chan struct{}, 9), make(chan struct{}), 2000
	if state := runEngine(t, engineRequest(transport.MailEngineCheck)); state.Code != transport.MailEngineCodeTooLarge || state.Class != transport.MailNightClassFailed {
		t.Fatalf("a store that lists too much: %+v", state)
	}
	if _, err := os.Stat(filepath.Join(mailEngineCacheDir, "s1")); err == nil {
		t.Fatal("what it wrote stays")
	}
	engine.filling = 10
	req := engineRequest(transport.MailEngineCheck)
	if !startEngine(t, req).Accepted {
		t.Fatal("refused")
	}
	<-engine.entered
	<-engine.entered
	free.Store(1 << 30)
	for i := 0; !engineState(t, req.RunID).Ended; i++ {
		if i > 500 {
			t.Fatal("the disk fills")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if state := engineState(t, req.RunID); state.Code != transport.MailEngineCodeDisk {
		t.Fatalf("a full disk: %+v", state)
	}
	if state := runEngine(t, engineRequest(transport.MailEngineCheck)); state.Code != transport.MailEngineCodeDisk {
		t.Fatalf("a full disk before it begins: %+v", state)
	}
	free.Store(1 << 40)
	close(engine.hold)
	mustDo(t, os.RemoveAll(filepath.Join(mailEngineCacheDir, "s1")))
	// The longest unused caches go while all together are too large.
	for i, size := range []int{900, 900, 900} {
		dir := filepath.Join(mailEngineCacheDir, fmt.Sprintf("s%d", i+50))
		at := time.Now().Add(time.Duration(i-9) * time.Hour)
		mustDo(t, errors.Join(os.MkdirAll(dir, 0o700), os.WriteFile(filepath.Join(dir, "x"), make([]byte, size), 0o600), os.Chtimes(dir, at, at)))
	}
	if state := runEngine(t, engineRequest(transport.MailEngineCheck)); state.Code != "" {
		t.Fatalf("an ordinary run: %+v", state)
	}
	left, _ := filepath.Glob(filepath.Join(mailEngineCacheDir, "s5?"))
	if len(left) != 2 || filepath.Base(left[0]) != "s51" {
		t.Fatalf("caches that stay: %v", left)
	}
}

func TestMailEngineRunsAreBoundAndNamed(t *testing.T) {
	_, _, _, engine := configureEngineTest(t)
	engine.entered, engine.hold = make(chan struct{}, 20), make(chan struct{})
	for name, change := range map[string]func(*transport.MailEngineRunRequest){
		"no store":        func(r *transport.MailEngineRunRequest) { r.StoreNumber = 0 },
		"a path as id":    func(r *transport.MailEngineRunRequest) { r.RunID = "../../../../etc" },
		"another work":    func(r *transport.MailEngineRunRequest) { r.Work = "shell" },
		"no address":      func(r *transport.MailEngineRunRequest) { r.Mailbox.Address = "../x" },
		"an option":       func(r *transport.MailEngineRunRequest) { r.Server = "--password-command=x" },
		"no passphrase":   func(r *transport.MailEngineRunRequest) { r.Passphrase = "" },
		"two lines":       func(r *transport.MailEngineRunRequest) { r.Passphrase = enginePass + "\nmore" },
		"part -1":         func(r *transport.MailEngineRunRequest) { r.Part = -1 },
		"keep an option":  func(r *transport.MailEngineRunRequest) { r.Work, r.Newest = transport.MailEngineKeep, "--all" },
		"fetch an option": func(r *transport.MailEngineRunRequest) { r.Work, r.Copy = transport.MailEngineFetch, "latest" },
	} {
		req := engineRequest(transport.MailEngineCheck)
		change(req)
		if answer := startEngine(t, req); answer.Accepted {
			t.Errorf("%s was accepted", name)
		}
	}
	first := engineRequest(transport.MailEngineCheck)
	if !startEngine(t, first).Accepted {
		t.Fatal("refused")
	}
	<-engine.entered
	again := *first
	again.Passphrase = enginePass
	if !startEngine(t, &again).Accepted {
		t.Fatal("the same run asked again")
	}
	if answer := startEngine(t, engineRequest(transport.MailEngineCheck)); answer.Code != transport.MailEngineCodeBusy {
		t.Fatalf("two runs on one store: %+v", answer)
	}
	for i := 2; i <= mailEngineRunsMost; i++ {
		req := engineRequest(transport.MailEngineCheck)
		req.StoreNumber = int64(i)
		if answer := startEngine(t, req); !answer.Accepted {
			t.Fatalf("run %d: %+v", i, answer)
		}
	}
	more := engineRequest(transport.MailEngineCheck)
	more.StoreNumber = 99
	if answer := startEngine(t, more); answer.Code != transport.MailEngineCodeBusy {
		t.Fatalf("more runs than allowed: %+v", answer)
	}
	var answer transport.MailBackAnswer
	mustDo(t, (&Agent{}).MailEngineStopV1(&transport.MailEngineStopRequest{ExpectedBuildCommit: buildCommit, RunID: first.RunID}, &answer))
	for i := 0; !engineState(t, first.RunID).Ended; i++ {
		if i > 500 {
			t.Fatal("the run was not ended")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if state := engineState(t, first.RunID); state.Code != transport.MailEngineCodeStopped {
		t.Fatalf("stopped: %+v", state)
	}
	close(engine.hold)
	mustDo(t, (&Agent{}).MailEngineStopV1(&transport.MailEngineStopRequest{ExpectedBuildCommit: buildCommit, RunID: strings.Repeat("f", 32)}, &answer))
	if answer.Accepted || engineState(t, strings.Repeat("f", 32)).Known {
		t.Fatal("a run nobody started is known")
	}
}

// Bringing back from the place: only what the mailbox lacks is fetched, and
// slice 2's path brings it back.
func TestMailEngineFetchesWhatIsMissing(t *testing.T) {
	root, box, store, engine := configureEngineTest(t)
	nightMessage(t, box, "cur/1700000001.M1.host:2,S", backMail("one", "One"))
	nightMessage(t, box, "cur/1700000002.M2.host:2,S", backMail("two", "Two"))
	nightMessage(t, box, ".Sent/cur/1700000003.M3.host:2,S", backMail("three", "Three"))
	keptNight(t, root, 7, 31, 14)
	sent := runEngine(t, engineRequest(transport.MailEngineSend))
	// This server's nights are lost, and one message was deleted since.
	mustDo(t, os.RemoveAll(filepath.Join(root, mailNightsFolder)))
	mustDo(t, os.Remove(filepath.Join(box, "cur/1700000002.M2.host:2,S")))
	mustDo(t, os.Rename(filepath.Join(box, "cur/1700000001.M1.host:2,S"), filepath.Join(box, "cur/1700000001.M1.host:2,RS")))
	backTestJobs++
	job := fmt.Sprintf("%032x", backTestJobs)
	request := func() *transport.MailEngineRunRequest {
		req := engineRequest(transport.MailEngineFetch)
		req.Copy, req.At, req.Kind, req.BackJob = sent.Sent, sent.SentAt, transport.MailNightKindNight, job
		return req
	}
	folder := filepath.Join(root, mailFetchedFolder, job)
	empty := func(what string) {
		t.Helper()
		if entries, _ := os.ReadDir(filepath.Join(folder, "d7", "m31")); len(entries) != 0 {
			t.Fatalf("%s left %v", what, entries)
		}
	}
	// Not enough disk, more than the mailbox may hold, another mailbox.
	savedFree := mailNightFreeBytes
	mailNightFreeBytes = func(*os.File) (int64, error) { return 1 << 30, nil }
	if state := runEngine(t, request()); state.Code != transport.MailEngineCodeDisk || len(engine.asked) != 0 {
		t.Fatalf("a full disk: %+v, asked %v", state, engine.asked)
	}
	// A fetch leaves more than the floor below which nights go.
	mailNightFreeBytes = func(*os.File) (int64, error) { return transport.MailNightDiskFloorBytes + mailFetchSpare/2, nil }
	if state := runEngine(t, request()); state.Code != transport.MailEngineCodeDisk || len(engine.asked) != 0 {
		t.Fatalf("a fetch that would cost nights: %+v", state)
	}
	mailNightFreeBytes = savedFree
	// The small files beside the messages are looked at before, too.
	account := engine.files[sent.Sent]["/"+mailNightAccountFile]
	engine.files[sent.Sent]["/mail/"+mailStoreKeywordsFile] = strings.Repeat("x", mailNightAccountLimit+1)
	if state := runEngine(t, request()); state.Code != transport.MailEngineCodeFailed || len(engine.asked) != 0 {
		t.Fatalf("a side file without measure: %+v", state)
	}
	delete(engine.files[sent.Sent], "/mail/"+mailStoreKeywordsFile)
	engine.files[sent.Sent]["/"+mailNightAccountFile] = account
	store.limit = 10
	if state := runEngine(t, request()); state.Code != transport.MailBackCodeMailboxFull || len(engine.asked) != 0 {
		t.Fatalf("more than the mailbox: %+v", state)
	}
	store.limit = 0
	stranger := request()
	stranger.Mailbox.Address = "other@example.test"
	if state := runEngine(t, stranger); state.Code != transport.MailEngineCodeOtherMailbox || len(engine.asked) != 0 {
		t.Fatalf("another mailbox: %+v", state)
	}
	empty("a refusal")
	// What lies at the place can be anything: only files and folders stay.
	secret := filepath.Join(t.TempDir(), "secret")
	mustDo(t, os.WriteFile(secret, []byte("secret"), 0o600))
	engine.wrote = func(dir string) {
		mustDo(t, os.Symlink(secret, filepath.Join(dir, "mail", "cur", "1700000009.M9.host:2,")))
	}
	if state := runEngine(t, request()); state.Code != "" {
		t.Fatalf("fetch: %+v", state)
	}
	if want := []string{"/" + mailNightAccountFile, "/mail/cur/1700000002.M2.host:2,S", "/" + mailNightManifestFile}; !slices.Equal(engine.asked, want) {
		t.Fatalf("asked for %v, want %v", engine.asked, want)
	}
	if raw, _ := os.ReadFile(secret); string(raw) != "secret" {
		t.Fatal("a link was followed")
	}
	if info, err := os.Stat(filepath.Join(root, mailFetchedFolder)); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("the fetched folder: %v %v", info, err)
	}
	var answer transport.MailBackAnswer
	mustDo(t, (&Agent{}).MailBackLookV1(&transport.MailBackLookRequest{ExpectedBuildCommit: buildCommit, JobID: job, DomainID: 7, Customer: 7, Person: 7,
		Mailboxes: []transport.MailBackMailbox{{AccountID: 31, Address: nightTestAddress}}, Until: sent.SentAt, Fetched: true}, &answer))
	if !answer.Accepted {
		t.Fatalf("look: %+v", answer)
	}
	status := backStatus(t, 7, job)
	if status.State != transport.MailBackReady || len(status.Parts) != 1 || status.Parts[0].Missing != 1 {
		t.Fatalf("compared: %+v", status)
	}
	mustDo(t, (&Agent{}).MailBackPutV1(&transport.MailBackPutRequest{ExpectedBuildCommit: buildCommit, DomainID: 7, JobID: job,
		Choices: []transport.MailBackChoice{{Part: 0, Folder: 0, All: true}}}, &answer))
	if !answer.Accepted {
		t.Fatalf("put: %+v", answer)
	}
	if status = backStatus(t, 7, job); status.Code != "" || status.Parts[0].Restored != 1 {
		t.Fatalf("brought back: %+v", status)
	}
	if raw, err := os.ReadFile(filepath.Join(box, "cur/1700000002.M2.host:2,S")); err != nil || string(raw) != backMail("two", "Two") {
		t.Fatalf("the message: %q %v", raw, err)
	}
	// Its folder goes with the job.
	mailFetchLive.Lock()
	mailFetchLive.jobs[job] = time.Now().Add(-time.Hour)
	mailFetchLive.Unlock()
	sweepMailFetched()
	if _, err := os.Stat(folder); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the fetched copy stays: %v", err)
	}
	// Something the store should hold did not come.
	engine.wrote = func(dir string) { mustDo(t, os.Remove(filepath.Join(dir, "mail/cur/1700000002.M2.host:2,S"))) }
	mustDo(t, os.Remove(filepath.Join(box, "cur/1700000002.M2.host:2,S")))
	if state := runEngine(t, request()); state.Code != transport.MailEngineCodeFailed {
		t.Fatalf("an incomplete fetch: %+v", state)
	}
	empty("an incomplete fetch")
}

// ----- the real engine's one place -----

type resticTest struct{ dir string }

// configureResticTest puts a stand-in in the place of systemd-run: it notes
// what it is given and answers from <step>.out, .err and .code.
func configureResticTest(t *testing.T) (resticTest, mailEngineRun) {
	t.Helper()
	dir, err := os.MkdirTemp("", "cp-engine") // a socket's name must be short
	mustDo(t, err)
	r := resticTest{dir}
	mustDo(t, os.WriteFile(filepath.Join(dir, "run"), []byte(`#!/bin/sh
cd "`+dir+`" || exit 99
env > env; printf '%s\n' "$@" >> args; cat > stdin
step=none
for one in "$@"; do case "$one" in init|backup|snapshots|forget|check|dump|ls|restore) step=$one ;; --prune) step=prune ;; esac; done
echo "$step" >> steps
[ -f "$step.out" ] && cat "$step.out"
[ -f "$step.err" ] && cat "$step.err" >&2
[ -f "$step.code" ] && exit "$(cat "$step.code")"
exit 0
`), 0o755))
	savedRunner, savedBoxes := resticRunner, resticBoxes
	resticRunner, resticBoxes = filepath.Join(dir, "run"), filepath.Join(dir, "boxes")
	socket, err := net.Listen("unix", filepath.Join(dir, "place.sock"))
	mustDo(t, err)
	t.Cleanup(func() {
		resticRunner, resticBoxes = savedRunner, savedBoxes
		socket.Close()
		os.RemoveAll(dir)
	})
	mustDo(t, os.MkdirAll(filepath.Join(dir, "cache"), 0o700))
	return r, mailEngineRun{id: strings.Repeat("a", 32), socket: filepath.Join(dir, "place.sock"), passphrase: enginePass, server: "srv-0a1b2c3d",
		cache: filepath.Join(dir, "cache"), progress: func(int64, int64) {}}
}

func (r resticTest) says(t *testing.T, step, out, stderr string, code int) {
	t.Helper()
	mustDo(t, errors.Join(os.WriteFile(filepath.Join(r.dir, step+".out"), []byte(out), 0o600), os.WriteFile(filepath.Join(r.dir, step+".err"), []byte(stderr), 0o600),
		os.WriteFile(filepath.Join(r.dir, step+".code"), []byte(fmt.Sprint(code)), 0o600)))
}

func (r resticTest) read(name string) string {
	raw, _ := os.ReadFile(filepath.Join(r.dir, name))
	os.Remove(filepath.Join(r.dir, name))
	return string(raw)
}

func snapshotLine(ids ...string) string {
	list := []string{}
	for i, id := range ids {
		list = append(list, fmt.Sprintf(`{"id":%q,"time":"2026-12-%02dT02:30:00Z","hostname":"srv-0a1b2c3d","tags":["night"],"summary":{"total_files_processed":3}}`, id, 23-i))
	}
	return "[" + strings.Join(list, ",") + "]\n"
}

// The passphrase goes to the program's input and nowhere else, and the box
// has no network.
func TestResticIsBoxedAndThePassphraseIsNotSeen(t *testing.T) {
	r, run := configureResticTest(t)
	id := strings.Repeat("b", 64)
	r.says(t, "backup", `{"message_type":"summary","snapshot_id":"`+id+`","total_files_processed":3,"total_bytes_processed":9}`+"\n", "", 0)
	r.says(t, "snapshots", snapshotLine(id), "", 0)
	sent, err := resticEngine{}.sendCopy(t.Context(), run, "/srv/night/copy", time.Date(2026, 12, 23, 2, 30, 0, 0, time.UTC), transport.MailNightKindNight)
	if err != nil || sent.ID != id || sent.Files != 3 {
		t.Fatalf("sent %+v, %v", sent, err)
	}
	mustDo(t, os.MkdirAll(filepath.Join(r.dir, "into"), 0o700))
	mustDo(t, resticEngine{}.fetchCopyFiles(t.Context(), run, id, []string{"/mail/cur/a#b$c*[d]:2,S", "/account.json"}, filepath.Join(r.dir, "into")))
	args, env := r.read("args"), r.read("env")
	if r.read("stdin") != enginePass+"\n" {
		t.Fatal("the passphrase did not reach the program")
	}
	if strings.Contains(args+env, enginePass) || strings.Contains(args+env, "PASSWORD") {
		t.Fatal("the passphrase is in the arguments or the environment")
	}
	for _, property := range []string{"PrivateNetwork=yes", "RestrictAddressFamilies=AF_UNIX", "NoNewPrivileges=yes", "RootDirectory=" + filepath.Join(r.dir, "boxes", run.id),
		"BindReadOnlyPaths=/srv/night/copy:/copy", "CapabilityBoundingSet=CAP_DAC_READ_SEARCH\n", "MemorySwapMax=0", "IOSchedulingClass=idle"} {
		if !strings.Contains(args, "--property="+property) {
			t.Errorf("%s is missing", property)
		}
	}
	if entries, _ := os.ReadDir(filepath.Join(r.dir, "boxes")); len(entries) != 0 {
		t.Fatalf("a box stays: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(run.cache, "wanted")); err == nil {
		t.Fatal("the names of the messages stay in the cache")
	}
	run.socket += "-gone"
	if f := mailEngineFailureOf(resticEngine{}.createStore(t.Context(), run)); f.code != transport.MailEngineCodeInterrupted {
		t.Fatalf("without the panel: %+v", f)
	}
}

func TestResticEndings(t *testing.T) {
	r, run := configureResticTest(t)
	for _, one := range []struct {
		code           int
		stderr, reason string
	}{
		{1, "Fatal: something", transport.MailEngineCodeFailed},
		{1, "Finished with result: oom-kill", transport.MailEngineCodeMemory},
		{1, "Finished with result: timeout", transport.MailEngineCodeTimeLimit},
		{255, "Finished with result: signal", transport.MailEngineCodeInterrupted},
		{130, "signal interrupt received, cleaning up", transport.MailEngineCodeInterrupted},
		{3, "", transport.MailEngineCodeCopyChanged},
		{10, "", transport.MailEngineCodeStoreMissing},
		{11, "", transport.MailEngineCodeLocked},
		{12, `{"message_type":"exit_error","code":12,"message":"wrong password"}`, transport.MailEngineCodePassphrase},
		{226, "", transport.MailEngineCodeBox},
	} {
		r.says(t, "init", "", one.stderr+"\n", one.code)
		f := mailEngineFailureOf(resticEngine{}.createStore(t.Context(), run))
		if f.code != one.reason || transport.MailEngineClassOf(f.code) == "" || strings.Contains(f.detail, enginePass) {
			t.Errorf("%d %q: %s (%s), want %s", one.code, one.stderr, f.code, f.detail, one.reason)
		}
	}
	// A check that was ended says nothing about the store; one that came to its
	// end and found errors does.
	for code, reason := range map[int]string{130: transport.MailEngineCodeInterrupted, 1: transport.MailEngineCodeDamaged} {
		r.says(t, "check", `{"message_type":"summary","num_errors":1}`+"\n", "", code)
		if f := mailEngineFailureOf(resticEngine{}.checkStore(t.Context(), run, 1, 7)); f == nil || f.code != reason {
			t.Errorf("check ended with %d: %v, want %s", code, f, reason)
		}
	}
	// After a broken connection: everything but the mail, and from the place.
	r.says(t, "check", `{"message_type":"summary","num_errors":0}`+"\n", "", 0)
	r.read("args")
	mustDo(t, resticEngine{}.checkStore(t.Context(), run, 0, 7))
	if args := r.read("args"); !strings.Contains(args, "--no-cache") || strings.Contains(args, "--with-cache") || strings.Contains(args, "--read-data") {
		t.Errorf("part 0 is asked with %s", args)
	}
}

// Nothing is taken away unless the newest is the one sent just now, the store
// is sound, and what would go is known and not everything.
func TestResticKeepsWhenInDoubt(t *testing.T) {
	r, run := configureResticTest(t)
	newest, older, oldest, foreign := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64), strings.Repeat("d", 64)
	removes := func(ids ...string) string {
		list := []string{}
		for _, id := range ids {
			list = append(list, `{"id":"`+id+`"}`)
		}
		return `[{"remove":[` + strings.Join(list, ",") + `]}]` + "\n"
	}
	sound := `{"message_type":"summary","num_errors":0}` + "\n"
	for name, one := range map[string]struct {
		listed, removes, check string
		reason                 string
		removed                int
	}{
		"an ordinary day":        {snapshotLine(newest, older, oldest), removes(oldest), sound, "", 1},
		"nothing to take away":   {snapshotLine(newest, older), removes(), sound, "", 0},
		"another is the newest":  {snapshotLine(older, newest), removes(oldest), sound, transport.MailEngineCodeNotNewest, 0},
		"no copy at all":         {"[]\n", removes(), sound, transport.MailEngineCodeNotNewest, 0},
		"the newest would go":    {snapshotLine(newest, older), removes(newest), sound, transport.MailEngineCodeFailed, 0},
		"somebody else's copy":   {snapshotLine(newest, foreign, older), removes(older), sound, transport.MailEngineCodeForeign, 0},
		"an unknown one":         {snapshotLine(newest, older), removes(oldest), sound, transport.MailEngineCodeFailed, 0},
		"the store is not sound": {snapshotLine(newest, older, oldest), removes(oldest), `{"message_type":"summary","num_errors":2}` + "\n", transport.MailEngineCodeDamaged, 0},
	} {
		r.read("steps")
		r.says(t, "snapshots", one.listed, "", 0)
		r.says(t, "forget", one.removes, "", 0)
		r.says(t, "check", one.check, "", 0)
		removed, err := resticEngine{}.keepCopies(t.Context(), run, newest, []string{older, oldest}, 7, 4)
		reason := ""
		if err != nil {
			reason = mailEngineFailureOf(err).code
		}
		if reason != one.reason || removed != one.removed || strings.Contains(r.read("steps"), "prune") != (one.removed > 0) {
			t.Errorf("%s: removed %d, %v", name, removed, err)
		}
	}
}

func TestResticComesOnlyFromTheSystem(t *testing.T) {
	savedFamily, savedInstalled, savedOffer, savedInstall := resticFamily, resticInstalled, resticAptOffer, resticAptInstall
	defer func() {
		resticFamily, resticInstalled, resticAptOffer, resticAptInstall = savedFamily, savedInstalled, savedOffer, savedInstall
	}()
	for name, one := range map[string]struct {
		family, installed, offer string
		official                 bool
		state, end               string
	}{
		"Debian 13":             {"apt", "", "0.18.0-1+b2", true, transport.MailEngineCodeMissing, ""},
		"installed already":     {"apt", "0.18.1-1", "", false, "", ""},
		"while it starts":       {"", "", "", false, transport.MailEngineCodeBusy, transport.MailEngineCodeBusy},
		"another system":        {"pacman", "", "", false, transport.MailEngineCodeUnsupported, transport.MailEngineCodeUnsupported},
		"an older system":       {"apt", "", "0.14.0-1+b5", true, transport.MailEngineCodeUnsupported, transport.MailEngineCodeUnsupported},
		"an older one is there": {"apt", "0.14.0-1", "0.18.0-1", true, transport.MailEngineCodeUnsupported, transport.MailEngineCodeUnsupported},
		"not offered":           {"apt", "", "", false, transport.MailEngineCodeMissing, transport.MailEngineCodeNoPackage},
		"a foreign source":      {"apt", "", "0.19.0-1", false, transport.MailEngineCodeMissing, transport.MailEngineCodeNoPackage},
	} {
		installed, asked := one.installed, 0
		resticFamily = func() string { return one.family }
		resticInstalled = func(context.Context) string { return installed }
		resticAptOffer = func(context.Context, bool) (string, bool, error) { return one.offer, one.official, nil }
		resticAptInstall = func(_ context.Context, version string) error { asked++; installed = version; return nil }
		if state := (resticEngine{}).state(t.Context()); state.Code != one.state {
			t.Errorf("%s: state %+v", name, state)
		}
		reason := ""
		if err := (resticEngine{}).install(t.Context()); err != nil {
			reason = mailEngineFailureOf(err).code
		}
		if reason != one.end || (asked > 0) != (one.state == transport.MailEngineCodeMissing && one.end == "") {
			t.Errorf("%s: ended with %q, installed %d times", name, reason, asked)
		}
	}
	// The package manager's own reason is told, not the lists before it.
	resticFamily, resticInstalled = func() string { return "apt" }, func(context.Context) string { return "" }
	resticAptOffer = func(context.Context, bool) (string, bool, error) { return "0.18.0-1+b2", true, nil }
	resticAptInstall = func(context.Context, string) error {
		out := strings.Repeat("Reading package lists...\n", 40) + "E: Failed to fetch https://deb.example.test/r.deb  Connection timed out\n"
		return newPackageManagerCommandError([]string{"restic"}, []byte(out), errors.New("exit status 100"))
	}
	if err := (resticEngine{}).install(t.Context()); err == nil || !strings.Contains(mailEngineFailureOf(err).detail, "Connection timed out") {
		t.Errorf("a failed installation says %v", err)
	}
}

func TestAptVersionIsOfficial(t *testing.T) {
	const all = `Package files:
 100 /var/lib/dpkg/status
     release a=now
 500 https://repo.example.test/apt stable/main amd64 Packages
     release o=Somebody,a=stable,n=stable,l=Somebody,c=main,b=amd64
     origin repo.example.test
 500 http://deb.debian.org/debian trixie/main amd64 Packages
     release v=13.2,o=Debian,a=stable,n=trixie,l=Debian,c=main,b=amd64
     origin deb.debian.org
Pinned packages:
`
	const one = `restic:
  Installed: (none)
  Candidate: 0.19.0-1
  Version table:
     0.19.0-1 500
        500 https://repo.example.test/apt stable/main amd64 Packages
     0.18.0-1+b2 500
        500 http://deb.debian.org/debian trixie/main amd64 Packages
`
	if aptVersionIsOfficial(one, all, "0.19.0-1") || !aptVersionIsOfficial(one, all, "0.18.0-1+b2") || aptVersionIsOfficial(one, all, "0.17.0-1") {
		t.Fatal("the source of a version is read wrongly")
	}
}
