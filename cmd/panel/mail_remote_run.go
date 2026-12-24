package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/enginebridge"
	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/transport"
)

// One run of the backup program (mail_remote.go): the Panel opens a socket
// for it, asks the Agent to start it and answers its requests from the place
// until it ends.
//
// Yedek programının bir çalışması: panel bir soket açar, Agent programı
// başlatır, panel uzak yer adına yanıt verir.

// mailRemoteLocks are the locks this server put into a store. Each is written
// down before it is stored, so one that a cut-off run left is known. One that
// was taken away stays written down for a while ("name@when"): a place that
// loses its power can lose the deletion, and the lock is there again.
type mailRemoteLocks struct {
	p     *Panel
	store int64
	mu    sync.Mutex
	names []string
	taken map[string]string // a lock that was taken away, and when
}

const (
	mailRemoteLockKept  = 24 * time.Hour
	mailRemoteLocksMost = 1000
)

func (p *Panel) mailRemoteLocksOf(s *mailRemoteStore) *mailRemoteLocks {
	l := &mailRemoteLocks{p: p, store: s.ID, taken: map[string]string{}}
	for _, one := range strings.Fields(s.Locks) {
		if name, at, gone := strings.Cut(one, "@"); gone {
			l.taken[name] = at
		} else {
			l.names = append(l.names, name)
		}
	}
	return l
}

func (l *mailRemoteLocks) save() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	all := slices.Clone(l.names)
	for name, at := range l.taken {
		all = append(all, name+"@"+at)
	}
	slices.Sort(all[len(l.names):])
	_, err := l.p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_stores SET locks = ? WHERE id = ?`, strings.Join(all, " "), l.store)
	return err
}

func (l *mailRemoteLocks) Noted(name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.names = append(l.names, name)
	return l.save()
}

func (l *mailRemoteLocks) Gone(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.names = slices.DeleteFunc(l.names, func(one string) bool { return one == name })
	l.taken[name] = mailNightStamp(mailRemoteNow())
	if len(l.taken) > mailRemoteLocksMost {
		oldest := name
		for one, at := range l.taken {
			if at < l.taken[oldest] {
				oldest = one
			}
		}
		delete(l.taken, oldest)
	}
	if err := l.save(); err != nil {
		log.Printf("[mail-remote] locks of store #%d: %v", l.store, err)
	}
}

// back names the locks that were taken away and lie there again; there are
// all that lie in the store now. What is not there and was taken away long ago
// is no longer remembered.
func (l *mailRemoteLocks) back(there []string) (again []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	before := len(l.taken)
	for name, at := range l.taken {
		if slices.Contains(there, name) {
			again = append(again, name)
		} else if mailRemoteSince(at, mailRemoteNow(), mailRemoteLockKept) {
			delete(l.taken, name)
		}
	}
	if len(l.taken) != before {
		if err := l.save(); err != nil {
			log.Printf("[mail-remote] locks of store #%d: %v", l.store, err)
		}
	}
	return again
}

func (l *mailRemoteLocks) anyTaken() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.taken) > 0
}

func (l *mailRemoteLocks) Own(name string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Contains(l.names, name)
}

func (l *mailRemoteLocks) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.names)
}

// noteMailEngineRun writes down that a run goes on (or ended), so that a
// panel that restarts ends it before it starts another on the same store.
func (p *Panel) noteMailEngineRun(id string, on bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var err error
	if on {
		_, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_engine SET runs = trim(runs || ' ' || ?) WHERE id = 1`, id)
	} else {
		_, err = p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_engine SET runs = trim(replace(' ' || runs || ' ', ' ' || ? || ' ', ' ')) WHERE id = 1`, id)
	}
	if err != nil {
		log.Printf("[mail-remote] run: %v", err)
	}
}

func (p *Panel) endEarlierMailEngineRuns(ctx context.Context) {
	if entries, err := os.ReadDir(mailRemoteSocketRoot); err == nil {
		for _, entry := range entries {
			_ = os.RemoveAll(filepath.Join(mailRemoteSocketRoot, entry.Name()))
		}
	}
	engine, err := p.readMailRemoteEngine(ctx)
	if err != nil {
		log.Printf("[mail-remote] read: %v", err)
		return
	}
	for _, id := range strings.Fields(engine.Runs) {
		wait, cancel := context.WithTimeout(ctx, mailRemoteLost)
		if err := p.stopMailEngineRun(wait, id); err != nil {
			log.Printf("[mail-remote] a run of the panel before this one: %v", err)
		}
		cancel()
		p.noteMailEngineRun(id, false)
	}
}

// stopMailEngineRun ends a run and waits until it ended.
func (p *Panel) stopMailEngineRun(ctx context.Context, id string) error {
	var answer transport.MailBackAnswer
	for {
		err := mailRemoteAgent(p, ctx, "stop", &transport.MailEngineStopRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunID: id}, &answer)
		if err == nil && !answer.Accepted {
			return nil // the Agent does not know it: it restarted, and ended it
		}
		if err == nil {
			var state transport.MailEngineRunState
			if err = mailRemoteAgent(p, ctx, "run-state", &transport.MailEngineRunRef{RunID: id}, &state); err == nil && (state.Ended || !state.Known) {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(mailRemotePoll):
		}
	}
}

var mailRemoteAllows = map[string]enginebridge.Work{
	transport.MailEngineCreate: {Create: true},
	transport.MailEngineSend:   {Write: true},
	transport.MailEngineKeep:   {Remove: true},
}

// run has the program do one work on the store. The request needs only what
// is the work's own.
func (m *mailRemotePlace) run(ctx context.Context, req transport.MailEngineRunRequest) (transport.MailEngineRunState, error) {
	return m.runFollowed(ctx, req, func(done, total int64) {
		setMailRemoteWork(func(w *mailRemoteDoing) { w.Work, w.Done, w.Total = req.Work, done, total })
	})
}

// newMailRemoteBridge is a seam for tests: they ask the bridge as the program does.
var newMailRemoteBridge = enginebridge.New

func (m *mailRemotePlace) runFollowed(ctx context.Context, req transport.MailEngineRunRequest, progress func(done, total int64)) (transport.MailEngineRunState, error) {
	var state transport.MailEngineRunState
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return state, err
	}
	req.RunID = hex.EncodeToString(random)
	req.ExpectedBuildCommit = strings.TrimSpace(buildCommit)
	req.DomainID, req.StoreNumber, req.Server, req.Passphrase = m.store.DomainID, m.store.ID, m.server, m.passphrase
	req.Mailbox = transport.MailBackMailbox{AccountID: int(m.store.AccountID), Address: m.store.Address, CreatedAt: m.store.AccountMade}

	dir := filepath.Join(mailRemoteSocketRoot, req.RunID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return state, err
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, transport.MailEngineSocketName)
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return state, err
	}
	// The program runs as root without the right to pass over file modes; the
	// folder keeps everybody else out, and the bridge answers only root.
	if err := os.Chmod(socket, 0o666); err != nil {
		listener.Close()
		return state, err
	}
	bridge := newMailRemoteBridge(m.store.Folder, mailRemoteAllows[req.Work], m.locks, func(ctx context.Context) (remotebackup.PartStore, error) {
		conn, _, err := m.open(ctx)
		return conn, err
	})
	serve, end := context.WithCancel(context.WithoutCancel(ctx))
	served := make(chan struct{})
	go func() {
		defer close(served)
		if err := bridge.Serve(serve, listener); err != nil {
			log.Printf("[mail-remote] socket: %v", err)
		}
	}()
	p := m.p
	p.noteMailEngineRun(req.RunID, true)
	// The connection may break now, also with the Panel itself; that it did
	// not is known at the end only. Until then what this run adds or takes
	// away counts as not proven (mailRemoteStore.unproven).
	before := m.store.BrokenAt
	during := cmp.Or(before, mailNightStamp(mailRemoteNow())+mailRemoteProven)
	if mailRemoteAllows[req.Work] != (enginebridge.Work{}) {
		during = strings.TrimSuffix(during, mailRemoteProven)
	}
	broken := func(ctx context.Context, now string) {
		if now != m.store.BrokenAt {
			p.writeMailRemoteStore(ctx, m.store.ID, `broken_at = ?`, now)
			m.store.BrokenAt = now
		}
	}
	broken(ctx, during)
	defer func() {
		after := before
		switch {
		case bridge.Lost():
			after = during
		case before == "" && (!state.Ended || state.Code != "" || bridge.Broken()): // half files may lie there
			after = strings.TrimSuffix(during, mailRemoteProven) + mailRemoteProven
		}
		broken(context.WithoutCancel(ctx), after)
	}()
	defer m.watch(ctx, bridge.Silent)()
	defer func() {
		end()
		<-served
		m.lost = m.lost || bridge.Lost()
		p.noteMailEngineRun(req.RunID, false)
		// A run that ended without taking its lock back.
		if len(m.locks.all()) > 0 {
			clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer cancel()
			err := m.renew(clean)
			if err == nil {
				err = m.unlock(clean)
			}
			if err != nil {
				log.Printf("[mail-remote] a lock of store #%d stays until the next run: %s", m.store.ID, mailRemoteFailureOf(err).code)
			}
		}
	}()

	progress(0, 0)
	var answer transport.MailBackAnswer
	if err := mailRemoteAgent(p, ctx, "run", &req, &answer); err != nil {
		// Whether it runs is not known; it is ended all the same.
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), mailRemoteLost)
		defer cancel()
		_ = p.stopMailEngineRun(stop, req.RunID)
		return state, mailRemoteFailure(transport.MailEngineCodeInterrupted, "the server's own service did not answer")
	}
	req.Passphrase = ""
	if !answer.Accepted {
		return state, mailRemoteFailure(answer.Code, answer.Detail)
	}
	heard := time.Now()
	for !state.Ended {
		stopped := false
		select {
		case <-ctx.Done():
			stopped = true
		case <-bridge.Dead():
			stopped = true
		case <-time.After(mailRemotePoll):
		}
		if stopped {
			stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), mailRemoteLost)
			err := p.stopMailEngineRun(stop, req.RunID)
			cancel()
			if err != nil {
				log.Printf("[mail-remote] stopping a run: %v", err)
			}
			if ctx.Err() != nil {
				return state, ctx.Err()
			}
			return state, bridge.Fault()
		}
		var now transport.MailEngineRunState
		if err := mailRemoteAgent(p, ctx, "run-state", &transport.MailEngineRunRef{RunID: req.RunID}, &now); err != nil {
			if time.Since(heard) > mailRemoteLost {
				return state, mailRemoteFailure(transport.MailEngineCodeInterrupted, "the server's own service did not answer")
			}
			continue
		}
		heard = time.Now()
		if !now.Known {
			return state, mailRemoteFailure(transport.MailEngineCodeInterrupted, "the server's own service was restarted")
		}
		state = now
		progress(state.Done, state.Total)
	}
	if state.Code == "" {
		return state, nil
	}
	// What the place refused says more than what the program made of it.
	if fault := bridge.Fault(); fault != nil {
		return state, fault
	}
	return state, mailRemoteFailure(state.Code, state.Detail)
}

// ----- a place that is gone -----

// Seams for tests: how long nothing may come before the place is asked, how
// long it has for the answer, how often it is looked, and how soon a place
// that answered is asked again.
var (
	mailRemoteSilentAfter = 20 * time.Second
	mailRemoteAskMost     = 12 * time.Second
	mailRemoteSilentLook  = 3 * time.Second
	mailRemoteAskEach     = 30 * time.Second
)

// watch says on the page that the place does not answer, and since when, until
// the returned function is called. silent is when nothing came any more; as a
// slow line does that too, the place is then asked over a connection of its
// own, twice. It only tells: the work itself keeps its patience.
func (m *mailRemotePlace) watch(ctx context.Context, silent func() time.Time) func() {
	if m.store.Removing || mailRemoteWorkNow().Store != m.store.ID {
		return func() {} // nothing of it is on the page
	}
	ctx, stop := context.WithCancel(ctx)
	say := func(since string) {
		setMailRemoteWork(func(w *mailRemoteDoing) {
			if ctx.Err() == nil && w.Store == m.store.ID {
				w.SilentSince = since
			}
		})
	}
	after, most, look, each := mailRemoteSilentAfter, mailRemoteAskMost, mailRemoteSilentLook, mailRemoteAskEach
	go func() {
		missed, answered := 0, time.Time{}
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(look):
			}
			since := silent()
			if since.IsZero() || time.Since(since) < after {
				missed, answered = 0, time.Time{}
				say("")
				continue
			}
			if time.Since(answered) < each {
				continue
			}
			if m.answers(ctx, most) {
				missed, answered = 0, time.Now()
				say("")
			} else if missed++; missed > 1 {
				if since.Before(answered) {
					since = answered
				}
				say(mailNightStamp(since))
			}
		}
	}()
	return func() {
		stop()
		setMailRemoteWork(func(w *mailRemoteDoing) {
			if w.Store == m.store.ID {
				w.SilentSince = ""
			}
		})
	}
}

// answers asks the place for something small. A refusal is an answer, too.
func (m *mailRemotePlace) answers(ctx context.Context, most time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, most)
	defer cancel()
	conn, _, err := m.open(ctx)
	if err == nil {
		defer func() { go conn.Close() }()
		_, err = conn.Stat(ctx, m.store.Folder+"/config")
	}
	return remotebackup.KindOf(err) != remotebackup.KindNetwork
}

// ----- fetching for "Bring mail back" -----

const (
	mailRemoteFetchesAtOnce = 2 // each for another customer
	mailRemoteFetchesWait   = 3 // for one customer and one person
	mailRemoteFetchesMost   = 32
	mailRemoteFetchWindow   = time.Hour
	mailRemoteFetchesWindow = 12 // for one customer and one person
	mailRemoteFetchKept     = 30 * time.Minute
)

// mailRemoteFetch brings the missing messages of one copy, or of each
// mailbox's copy of a domain, to this server, then hands the job over to the
// Agent's comparison under the same id.
type mailRemoteFetch struct {
	job              string
	domainID         int
	destination      int64
	customer, person int
	until            string
	boxes            []transport.MailBackMailbox

	stop    context.CancelFunc
	at      time.Time
	running bool
	over    bool // handed over, failed or stopped
	handed  bool
	ended   time.Time
	address string
	number  int
	done    int64
	total   int64
	failure *remoteFailure
}

var mailRemoteFetches = struct {
	sync.Mutex
	jobs    map[string]*mailRemoteFetch
	started []mailRemoteFetchStart
}{jobs: map[string]*mailRemoteFetch{}}

type mailRemoteFetchStart struct {
	at               time.Time
	customer, person int
}

// startMailRemoteFetch queues a fetch; it answers why not.
func (p *Panel) startMailRemoteFetch(f *mailRemoteFetch) *transport.MailBackAnswer {
	refuse := func(code string) *transport.MailBackAnswer {
		return &transport.MailBackAnswer{Code: code, Class: transport.MailBackClassOf(code)}
	}
	now := time.Now()
	book := &mailRemoteFetches
	book.Lock()
	defer book.Unlock()
	for id, one := range book.jobs {
		if one.over && now.Sub(one.ended) > mailRemoteFetchKept {
			delete(book.jobs, id)
		}
	}
	book.started = slices.DeleteFunc(book.started, func(one mailRemoteFetchStart) bool { return now.Sub(one.at) > mailRemoteFetchWindow })
	open, own, often := 0, 0, 0
	for _, one := range book.jobs {
		if !one.over {
			open++
			if one.customer == f.customer || one.person == f.person {
				own++
			}
		}
	}
	for _, one := range book.started {
		if one.customer == f.customer || one.person == f.person {
			often++
		}
	}
	switch {
	case often >= mailRemoteFetchesWindow:
		return refuse(transport.MailBackCodeTooOften)
	case own >= mailRemoteFetchesWait, open >= mailRemoteFetchesMost:
		return refuse(transport.MailBackCodeBusy)
	}
	ctx, stop := context.WithCancel(context.Background())
	f.stop, f.at = stop, now
	book.jobs[f.job] = f
	book.started = append(book.started, mailRemoteFetchStart{now, f.customer, f.person})
	go p.runMailRemoteFetch(ctx, f)
	return nil
}

// mailRemoteFetchTurn: two fetches run at once, never two of one customer, and
// two from one remote place only while nobody waits for another place. Among
// those that may start the longest waiting does.
func mailRemoteFetchTurn(f *mailRemoteFetch) bool {
	mailRemoteFetches.Lock()
	defer mailRemoteFetches.Unlock()
	running, busy, places := 0, map[int]bool{}, map[int64]bool{}
	for _, one := range mailRemoteFetches.jobs {
		if one.running && !one.over {
			running++
			busy[one.customer], places[one.destination] = true, true
		}
	}
	if running >= mailRemoteFetchesAtOnce || busy[f.customer] {
		return false
	}
	for _, one := range mailRemoteFetches.jobs {
		if one == f || one.running || one.over || busy[one.customer] {
			continue
		}
		if places[one.destination] == places[f.destination] && one.at.Before(f.at) || places[f.destination] && !places[one.destination] {
			return false
		}
	}
	f.running = true
	return true
}

// mailRemoteFetchYield is asked between two mailboxes of a domain: when both
// fetches that run are from one remote place and somebody waits for another,
// the one that began later gives its turn back and waits again.
func mailRemoteFetchYield(f *mailRemoteFetch) bool {
	mailRemoteFetches.Lock()
	defer mailRemoteFetches.Unlock()
	beside, waits := false, false
	busy := map[int]bool{}
	for _, one := range mailRemoteFetches.jobs {
		if one != f && one.running && !one.over {
			beside = beside || one.destination == f.destination && one.at.Before(f.at)
			busy[one.customer] = true
		}
	}
	for _, one := range mailRemoteFetches.jobs {
		waits = waits || !one.running && !one.over && one.destination != f.destination && !busy[one.customer]
	}
	if beside && waits {
		f.running = false
		return true
	}
	return false
}

func (f *mailRemoteFetch) set(change func()) {
	mailRemoteFetches.Lock()
	change()
	mailRemoteFetches.Unlock()
}

func (p *Panel) runMailRemoteFetch(ctx context.Context, f *mailRemoteFetch) {
	defer f.stop()
	err := p.fetchMailRemote(ctx, f)
	f.set(func() {
		f.over, f.ended = true, time.Now()
		if err != nil {
			f.failure = mailRemoteFailureOf(err)
			log.Printf("[mail-remote] fetching a copy of domain #%d: %s", f.domainID, f.failure.code)
		} else {
			f.handed = true
		}
	})
}

func (p *Panel) fetchMailRemote(ctx context.Context, f *mailRemoteFetch) error {
	wait := func() error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(mailRemotePoll):
			return nil
		}
	}
	turn := func() error {
		for !mailRemoteFetchTurn(f) {
			if err := wait(); err != nil {
				return err
			}
		}
		return nil
	}
	if err := turn(); err != nil {
		return err
	}
	fetched := 0
	for i, box := range f.boxes {
		store, copied, err := p.mailRemoteCopyFor(ctx, f.destination, f.domainID, box, f.until)
		if err != nil {
			return err
		}
		if store == nil {
			continue // it has no copy from that time there; the comparison says so
		}
		if fetched > 0 && mailRemoteFetchYield(f) {
			if err := wait(); err != nil {
				return err
			}
			if err := turn(); err != nil {
				return err
			}
		}
		f.set(func() { f.address, f.number, f.done, f.total = box.Address, i+1, 0, 0 })
		if err := p.fetchMailRemoteBox(ctx, f, store.ID, copied, wait); err != nil {
			if len(f.boxes) > 1 {
				if failure := mailRemoteFailureOf(err); failure.code != transport.MailEngineCodeStopped {
					return &remoteFailure{class: failure.class, code: failure.code, detail: box.Address + ": " + failure.detail}
				}
			}
			return err
		}
		fetched++
	}
	if fetched == 0 {
		return &remoteFailure{class: transport.MailNightClassPrerequisite, code: transport.MailBackCodeNoCopy, detail: "there is no copy from that time at the remote place"}
	}
	// The mailboxes as they are now: one that was deleted meanwhile, or made
	// again, is not compared with these copies.
	living, err := p.mailBackBoxes(ctx, f.domainID, 0)
	if err != nil {
		return err
	}
	boxes := slices.DeleteFunc(slices.Clone(f.boxes), func(box transport.MailBackMailbox) bool { return !slices.Contains(living, box) })
	if len(boxes) == 0 {
		return &remoteFailure{class: transport.MailNightClassPrerequisite, code: transport.MailBackCodeOtherBox, detail: "the mailbox was deleted meanwhile"}
	}
	var answer transport.MailBackAnswer
	if err := mailBackAgent(p, ctx, "look", &transport.MailBackLookRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), JobID: f.job,
		DomainID: f.domainID, Mailboxes: boxes, Until: f.until, Customer: f.customer, Person: f.person, Fetched: true}, &answer); err != nil {
		return mailRemoteFailure(transport.MailEngineCodeInterrupted, "the server's own service did not answer")
	}
	if !answer.Accepted {
		return &remoteFailure{class: answer.Class, code: answer.Code, detail: answer.Detail}
	}
	return nil
}

func (p *Panel) fetchMailRemoteBox(ctx context.Context, f *mailRemoteFetch, store int64, copied transport.MailEngineCopy, wait func() error) error {
	for !holdMailRemoteStore(store) {
		if err := wait(); err != nil {
			return err
		}
	}
	defer freeMailRemoteStore(store)
	stores, err := p.mailRemoteStores(ctx, `WHERE s.id = ? AND s.removing = 0`, store) // as it is now
	if err != nil {
		return err
	}
	if len(stores) == 0 {
		return mailRemoteFailure(transport.MailEngineCodeRemoteGone, "the copies are being removed")
	}
	place, err := p.openMailRemotePlace(ctx, &stores[0])
	if err != nil {
		return err
	}
	defer place.close()
	if there, _, err := place.find(ctx); err != nil {
		return err
	} else if !there {
		return mailRemoteFailure(transport.MailEngineCodeStoreMissing, fmt.Sprintf("there is no store in the folder %s", stores[0].Folder))
	}
	_, err = place.runFollowed(ctx, transport.MailEngineRunRequest{Work: transport.MailEngineFetch, Copy: copied.ID, At: copied.At, Kind: copied.Kind, BackJob: f.job},
		func(done, total int64) { f.set(func() { f.done, f.total = done, total }) })
	return err
}

// mailRemoteCopyFor is the newest copy at a place, not newer than until, of
// exactly this mailbox.
func (p *Panel) mailRemoteCopyFor(ctx context.Context, destination int64, domainID int, box transport.MailBackMailbox, until string) (*mailRemoteStore, transport.MailEngineCopy, error) {
	var copied transport.MailEngineCopy
	stores, err := p.mailRemoteStores(ctx, `JOIN mail_remote_copies c ON c.store_id = s.id WHERE s.destination_id = ? AND s.domain_id = ? AND s.account_id = ? AND s.address = ?
		AND s.account_created_at = ? AND s.removing = 0 AND c.at <> '' AND c.at <= ? ORDER BY c.at DESC, s.retired LIMIT 1`,
		destination, domainID, box.AccountID, box.Address, box.CreatedAt, until)
	if err != nil || len(stores) == 0 {
		return nil, copied, err
	}
	err = p.db.GetDB().QueryRowContext(ctx, `SELECT copy_id, at, kind FROM mail_remote_copies WHERE store_id = ? AND at <> '' AND at <= ? ORDER BY at DESC LIMIT 1`, stores[0].ID, until).
		Scan(&copied.ID, &copied.At, &copied.Kind)
	return &stores[0], copied, err
}

// mailRemoteFetchStatus is the job as long as the Agent does not have it.
func (p *Panel) mailRemoteFetchStatus(domainID int, job string) (transport.MailBackStatusResponse, bool) {
	mailRemoteFetches.Lock()
	defer mailRemoteFetches.Unlock()
	f := mailRemoteFetches.jobs[job]
	if f == nil || f.domainID != domainID || f.handed {
		return transport.MailBackStatusResponse{}, false
	}
	status := transport.MailBackStatusResponse{Known: true, State: transport.MailBackWaiting, Current: f.address}
	switch {
	case f.failure != nil:
		status.State, status.Code, status.Class, status.Detail = transport.MailBackStopped, f.failure.code, f.failure.class, f.failure.detail
		if f.failure.code == transport.MailEngineCodeStopped {
			status.Code, status.Class = transport.MailBackCodePerson, transport.MailBackClassOf(transport.MailBackCodePerson)
		}
	case f.running:
		status.State = transport.MailBackFetching
		status.Fetch = &transport.MailBackFetch{Mailbox: f.number, Mailboxes: len(f.boxes), Done: f.done, Total: f.total}
	}
	return status, true
}

func (p *Panel) stopMailRemoteFetch(domainID int, job string) bool {
	mailRemoteFetches.Lock()
	defer mailRemoteFetches.Unlock()
	f := mailRemoteFetches.jobs[job]
	if f == nil || f.domainID != domainID || f.over {
		return false
	}
	f.stop()
	return true
}
