package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash/maphash"
	"io"
	"log"
	"mime"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"golang.org/x/text/encoding/htmlindex"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Bringing mail back from the nightly copies (23 Dec 2026, design "Mail
// backup", slice 2; the calls are described in
// internal/transport/mail_back_contracts.go).
//
// One job compares one mailbox, or every mailbox of a domain one after the
// other, with a copy, keeps the list of what is missing in memory while
// somebody chooses, and brings the chosen messages back. The copy is only
// read. The chosen messages are given a second name in a folder of the job's
// own, and the mail store takes them from there (mail_store_back.go).
//
// Bounds, so that nobody's mailbox can hold up the server: two comparisons
// and two returns at a time, one comparison for each domain (a new one ends
// the earlier), a time limit for each, a number of remembered messages for
// all jobs together, and a list that is dropped when nobody reads it.
//
// Gecelik kopyalardan posta geri getirme: işler bellektedir; kopya yalnız
// okunur, seçilen iletiler işin kendi klasöründe ikinci bir ad alır.

const (
	mailBackIdle           = 20 * time.Minute
	mailBackKeepEnded      = 6 * time.Hour
	mailBackLooks          = 2
	mailBackPuts           = 2
	mailBackReadyPerDomain = 3
	mailBackJobsMost       = 64
	mailBackBatchBytes     = 256 << 20
	mailBackHeaderLimit    = 128 << 10
	mailBackFieldLimit     = 8 << 10
	mailBackTextRunes      = 200
)

// Seams for tests.
var (
	mailBackLookTime      = 20 * time.Minute
	mailBackPutTime       = 6 * time.Hour
	mailBackBatchMessages = 200
	// mailBackRowsMost is how many missing messages one job lists.
	mailBackRowsMost = 200_000
	// mailBackEntriesMost bounds what all jobs remember together: some 40
	// bytes for each entry, three entries for each message of a mailbox.
	mailBackEntriesMost int64 = 6_000_000
)

var mailBackEntries atomic.Int64

// mailBackRow is one missing message of a copy.
type mailBackRow struct {
	name     string
	fresh    bool // lies in new/: nobody has seen it yet
	size, at int64
	inode    uint64
	identity uint64
	same     int32 // the earlier folder that holds the very same file; -1
}

type mailBackFolder struct {
	dir, title string
	rows       []mailBackRow
}

type mailBackPart struct {
	accountID    int
	address      string
	copy         mailNightCopy
	folders      []mailBackFolder
	present      *mailBackPresent
	missing      int
	chosen       int
	restored     int
	skipped      int
	needed, room int64
	code, detail string
}

func (p *mailBackPart) fail(f *mailNightFailure) { p.code, p.detail = f.code, f.detail }

type mailBackJob struct {
	id       string
	domainID int
	until    time.Time
	entries  atomic.Int64
	cancel   context.CancelFunc

	mu      sync.Mutex
	state   string
	stop    bool
	parts   []*mailBackPart
	done    int
	total   int
	rows    int
	current string
	more    bool
	code    string
	detail  string
	used    time.Time
}

var mailBackBook = struct {
	sync.Mutex
	jobs    map[string]*mailBackJob
	watched bool
	looks   chan struct{}
	puts    chan struct{}
}{jobs: map[string]*mailBackJob{}, looks: make(chan struct{}, mailBackLooks), puts: make(chan struct{}, mailBackPuts)}

func (j *mailBackJob) set(change func()) {
	j.mu.Lock()
	change()
	j.mu.Unlock()
}

// grow counts what the job remembers.
func (j *mailBackJob) grow() error {
	j.entries.Add(1)
	if mailBackEntries.Add(1) > mailBackEntriesMost {
		return mailNightFail(transport.MailBackCodeBusy, "the comparisons of this server together hold the most messages they may")
	}
	return nil
}

// forget gives back what the job remembers; its summary stays.
func (j *mailBackJob) forget() {
	for _, part := range j.parts {
		part.folders, part.present = nil, nil
	}
	mailBackEntries.Add(-j.entries.Swap(0))
}

// mailBackForget drops lists nobody reads and jobs that ended long ago. The
// book is locked by the caller. While something is kept it looks again by
// itself.
func mailBackForget() {
	kept := false
	for id, job := range mailBackBook.jobs {
		job.mu.Lock()
		idle := time.Since(job.used)
		if (job.state == transport.MailBackReady && idle > mailBackIdle) || (job.ended() && idle > mailBackKeepEnded) {
			job.forget()
			delete(mailBackBook.jobs, id)
		} else {
			kept = true
		}
		job.mu.Unlock()
	}
	if kept && !mailBackBook.watched {
		mailBackBook.watched = true
		time.AfterFunc(5*time.Minute, func() {
			mailBackBook.Lock()
			defer mailBackBook.Unlock()
			mailBackBook.watched = false
			mailBackForget()
		})
	}
}

func (j *mailBackJob) ended() bool {
	return j.state == transport.MailBackDone || j.state == transport.MailBackStopped
}

// mailBackJobOf finds a job by its id and its domain.
func mailBackJobOf(domainID int, id string) *mailBackJob {
	mailBackBook.Lock()
	defer mailBackBook.Unlock()
	mailBackForget()
	if job := mailBackBook.jobs[id]; job != nil && job.domainID == domainID {
		return job
	}
	return nil
}

func mailBackRefusal(err error) transport.MailBackAnswer {
	f := mailNightFailureOf(err)
	return transport.MailBackAnswer{Code: f.code, Class: transport.MailBackClassOf(f.code), Detail: f.detail}
}

func validMailBackMailboxes(domainID int, mailboxes []transport.MailBackMailbox) bool {
	if domainID < 1 || len(mailboxes) == 0 || len(mailboxes) > transport.MailBackMailboxMost {
		return false
	}
	for _, one := range mailboxes {
		email, _, _, err := canonicalAgentMailbox(one.Address)
		if err != nil || email != one.Address || one.AccountID < 1 {
			return false
		}
	}
	return true
}

// MailBackCopiesV1 lists the copies to choose from. It only reads.
func (a *Agent) MailBackCopiesV1(req *transport.MailBackCopiesRequest, resp *transport.MailBackCopiesResponse) error {
	if req == nil || resp == nil || !validMailBackMailboxes(req.DomainID, req.Mailboxes) {
		return errors.New("the mailboxes were not named correctly")
	}
	*resp = transport.MailBackCopiesResponse{Copies: []transport.MailBackCopy{}}
	refuse := func(err error) {
		f := mailNightFailureOf(err)
		resp.Code, resp.Class, resp.Detail = f.code, transport.MailBackClassOf(f.code), f.detail
	}
	if _, err := mailStoreReturnerFor(); err != nil {
		refuse(err)
		return nil
	}
	mailBackBook.Lock()
	for id, job := range mailBackBook.jobs {
		job.mu.Lock()
		if job.domainID == req.DomainID && job.state == transport.MailBackPutting {
			resp.Running = id
		}
		job.mu.Unlock()
	}
	mailBackBook.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	copies, err := mailBackCopies(ctx, req.DomainID, req.Mailboxes)
	if err != nil {
		refuse(err)
		return nil
	}
	resp.Copies = copies
	return nil
}

// MailBackLookV1 starts a comparison and returns at once.
func (a *Agent) MailBackLookV1(req *transport.MailBackLookRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("mail look request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "comparing a mailbox with its copy"); err != nil {
		return err
	}
	until, err := time.Parse(time.RFC3339, req.Until)
	if err != nil || !transport.ValidMailBackJobID(req.JobID) || !validMailBackMailboxes(req.DomainID, req.Mailboxes) {
		*resp = mailBackRefusal(mailNightFail(transport.MailNightCodeInvalid, "the mailbox or the copy was not named correctly"))
		return nil
	}
	if _, err := mailStoreReturnerFor(); err != nil {
		*resp = mailBackRefusal(err)
		return nil
	}
	job := &mailBackJob{id: req.JobID, domainID: req.DomainID, until: until, state: transport.MailBackWaiting, used: time.Now()}
	for _, one := range req.Mailboxes {
		job.parts = append(job.parts, &mailBackPart{accountID: one.AccountID, address: one.Address})
	}
	mailBackBook.Lock()
	defer mailBackBook.Unlock()
	mailBackForget()
	if existing := mailBackBook.jobs[job.id]; existing != nil {
		*resp = transport.MailBackAnswer{Accepted: existing.domainID == job.domainID}
		return nil
	}
	if !mailBackMakeWay(job.domainID) {
		*resp = mailBackRefusal(mailNightFail(transport.MailBackCodeBusy, "the server already works on as many mailboxes as it may"))
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	job.cancel = cancel
	mailBackBook.jobs[job.id] = job
	go job.look(ctx)
	*resp = transport.MailBackAnswer{Accepted: true}
	return nil
}

// mailBackMakeWay ends the domain's earlier comparison and drops the oldest
// lists when there are too many. The book is locked by the caller.
func mailBackMakeWay(domainID int) bool {
	type list struct {
		id     string
		used   time.Time
		domain bool
	}
	var lists []list
	mine := 0
	for id, job := range mailBackBook.jobs {
		job.mu.Lock()
		switch job.state {
		case transport.MailBackWaiting, transport.MailBackComparing:
			if job.domainID == domainID {
				job.stop = true
				job.cancel()
			}
		case transport.MailBackPutting:
		default:
			own := job.domainID == domainID && job.state == transport.MailBackReady
			if own {
				mine++
			}
			lists = append(lists, list{id, job.used, own})
		}
		job.mu.Unlock()
	}
	sort.Slice(lists, func(i, k int) bool { return lists[i].used.Before(lists[k].used) })
	for _, one := range lists {
		if (one.domain && mine >= mailBackReadyPerDomain) || len(mailBackBook.jobs) >= mailBackJobsMost {
			job := mailBackBook.jobs[one.id]
			job.set(job.forget)
			delete(mailBackBook.jobs, one.id)
			if one.domain {
				mine--
			}
		}
	}
	return len(mailBackBook.jobs) < mailBackJobsMost
}

// end writes how the job ended.
func (j *mailBackJob) end(state string, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.state, j.current, j.used = state, "", time.Now()
	if err != nil {
		f := mailNightFailureOf(err)
		if j.stop {
			f = mailNightFail(transport.MailBackCodePerson, "stopped")
		}
		j.code, j.detail = f.code, f.detail
	}
	if j.ended() {
		j.forget()
	}
}

func (j *mailBackJob) recovered(what string) {
	if v := recover(); v != nil {
		log.Printf("mail back: %s ended by an internal error: %v", what, v)
		j.end(transport.MailBackStopped, mailNightFail(transport.MailBackCodeStoreFailed, "an internal error ended it"))
	}
}

func (j *mailBackJob) look(ctx context.Context) {
	defer j.cancel()
	defer j.recovered("a comparison")
	select {
	case mailBackBook.looks <- struct{}{}:
	case <-ctx.Done():
		j.end(transport.MailBackStopped, ctx.Err())
		return
	}
	defer func() { <-mailBackBook.looks }()
	ctx, cancel := context.WithTimeout(ctx, mailBackLookTime)
	defer cancel()
	j.set(func() { j.state = transport.MailBackComparing })
	for _, part := range j.parts {
		j.set(func() { j.current, j.done, j.total = part.address, 0, 0 })
		err := compareMailBack(ctx, j, part)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if err == nil {
			continue
		}
		f := mailNightFailureOf(err)
		if ctx.Err() != nil || f.code == transport.MailBackCodeBusy {
			j.end(transport.MailBackStopped, f)
			return
		}
		j.set(func() { part.fail(f) })
	}
	j.end(transport.MailBackReady, nil)
}

// MailBackStatusV1 reads a job. Asking for it keeps its list.
func (a *Agent) MailBackStatusV1(req *transport.MailBackStatusRequest, resp *transport.MailBackStatusResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail back status request and response are required")
	}
	*resp = transport.MailBackStatusResponse{}
	job := mailBackJobOf(req.DomainID, req.JobID)
	if job == nil {
		return nil
	}
	job.mu.Lock()
	defer job.mu.Unlock()
	job.used = time.Now()
	*resp = transport.MailBackStatusResponse{Known: true, State: job.state, Done: job.done, Total: job.total, Current: job.current, More: job.more,
		Code: job.code, Class: transport.MailBackClassOf(job.code), Detail: job.detail}
	for _, part := range job.parts {
		view := transport.MailBackPart{AccountID: part.accountID, Address: part.address, Missing: part.missing, Chosen: part.chosen,
			Restored: part.restored, Skipped: part.skipped, NeededBytes: part.needed, RoomBytes: part.room,
			Code: part.code, Class: transport.MailBackClassOf(part.code), Detail: part.detail}
		if !part.copy.at.IsZero() {
			view.CopyAt = part.copy.at.Format(time.RFC3339)
		}
		if job.state == transport.MailBackReady {
			for _, folder := range part.folders {
				view.Folders = append(view.Folders, transport.MailBackFolder{Name: folder.title, Missing: len(folder.rows)})
			}
		}
		resp.Parts = append(resp.Parts, view)
	}
	return nil
}

// MailBackMessagesV1 reads one page: who, what and when, never the text.
func (a *Agent) MailBackMessagesV1(req *transport.MailBackMessagesRequest, resp *transport.MailBackMessagesResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail back messages request and response are required")
	}
	*resp = transport.MailBackMessagesResponse{Messages: []transport.MailBackMessage{}}
	refuse := func(err error) error {
		f := mailNightFailureOf(err)
		*resp = transport.MailBackMessagesResponse{Messages: []transport.MailBackMessage{}, Code: f.code, Class: transport.MailBackClassOf(f.code), Detail: f.detail}
		return nil
	}
	job := mailBackJobOf(req.DomainID, req.JobID)
	if job == nil {
		return refuse(mailNightFail(transport.MailBackCodeGone, "the list is no longer kept"))
	}
	job.mu.Lock()
	job.used = time.Now()
	if job.state != transport.MailBackReady {
		job.mu.Unlock()
		return refuse(mailNightFail(transport.MailBackCodeGone, "the list is no longer kept"))
	}
	if req.Part < 0 || req.Part >= len(job.parts) || req.Folder < 0 || req.Folder >= len(job.parts[req.Part].folders) ||
		req.From < 0 || req.Limit < 1 || req.Limit > transport.MailBackPageMost {
		job.mu.Unlock()
		return refuse(mailNightFail(transport.MailNightCodeInvalid, "the page was not named correctly"))
	}
	part := job.parts[req.Part]
	folder := part.folders[req.Folder]
	titles := make([]string, len(part.folders))
	for i, one := range part.folders {
		titles[i] = one.title
	}
	// The rows are never changed once the list is ready.
	rows := folder.rows[min(req.From, len(folder.rows)):min(req.From+req.Limit, len(folder.rows))]
	domainID, accountID, copied := job.domainID, part.accountID, part.copy.name
	job.mu.Unlock()

	headers, err := mailBackHeaders(domainID, accountID, copied, folder.dir, rows)
	if err != nil {
		return refuse(err)
	}
	for i, row := range rows {
		one := transport.MailBackMessage{Row: req.From + i, At: time.Unix(row.at, 0).UTC().Format(time.RFC3339), Bytes: row.size,
			From: mailBackText(mailBackField(headers[i], "from")), Subject: mailBackText(mailBackField(headers[i], "subject"))}
		if row.same >= 0 {
			one.Same, one.SameAs = true, titles[row.same]
		}
		resp.Messages = append(resp.Messages, one)
	}
	return nil
}

// mailBackChosen is one chosen message.
type mailBackChosen struct {
	folder string
	row    mailBackRow
}

// choose turns the choices into messages, in the order of the lists.
func (j *mailBackJob) choose(choices []transport.MailBackChoice) (map[*mailBackPart][]mailBackChosen, int, error) {
	wrong := mailNightFail(transport.MailNightCodeInvalid, "what to bring back was not named correctly")
	if len(choices) == 0 || len(choices) > transport.MailBackChoiceMost {
		return nil, 0, wrong
	}
	picked, total := map[*mailBackPart][]mailBackChosen{}, 0
	seen := map[[2]int]bool{}
	for _, choice := range choices {
		if choice.Part < 0 || choice.Part >= len(j.parts) || choice.Folder < 0 || choice.Folder >= len(j.parts[choice.Part].folders) ||
			seen[[2]int{choice.Part, choice.Folder}] || len(choice.Rows) > transport.MailBackRowMost {
			return nil, 0, wrong
		}
		seen[[2]int{choice.Part, choice.Folder}] = true
		part := j.parts[choice.Part]
		folder := part.folders[choice.Folder]
		named := map[int]bool{}
		for _, row := range choice.Rows {
			if row < 0 || row >= len(folder.rows) {
				return nil, 0, wrong
			}
			named[row] = true
		}
		for i, row := range folder.rows {
			if named[i] != choice.All {
				picked[part] = append(picked[part], mailBackChosen{folder.dir, row})
				total++
			}
		}
	}
	if total == 0 {
		return nil, 0, wrong
	}
	return picked, total, nil
}

// MailBackPutV1 brings the chosen messages back; it returns at once.
func (a *Agent) MailBackPutV1(req *transport.MailBackPutRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("mail back request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "bringing mail back"); err != nil {
		return err
	}
	*resp = transport.MailBackAnswer{}
	mailBackBook.Lock()
	defer mailBackBook.Unlock()
	mailBackForget()
	job := mailBackBook.jobs[req.JobID]
	if job == nil || job.domainID != req.DomainID {
		*resp = mailBackRefusal(mailNightFail(transport.MailBackCodeGone, "the list is no longer kept"))
		return nil
	}
	job.mu.Lock()
	defer job.mu.Unlock()
	switch job.state {
	case transport.MailBackReady:
	case transport.MailBackPutting:
		resp.Accepted, resp.Chosen = true, job.total // the same press a second time
		return nil
	default:
		*resp = mailBackRefusal(mailNightFail(transport.MailBackCodeGone, "the list is no longer kept"))
		return nil
	}
	picked, total, err := job.choose(req.Choices)
	if err != nil {
		*resp = mailBackRefusal(err)
		return nil
	}
	for _, other := range mailBackBook.jobs {
		if other == job {
			continue
		}
		other.mu.Lock()
		taken := false
		if other.state == transport.MailBackPutting {
			for _, theirs := range other.parts {
				for mine := range picked {
					taken = taken || theirs.address == mine.address
				}
			}
		}
		other.mu.Unlock()
		if taken {
			*resp = mailBackRefusal(mailNightFail(transport.MailBackCodeRunning, "mail is being brought back into this mailbox already"))
			return nil
		}
	}
	for part, rows := range picked {
		part.chosen = len(rows)
	}
	ctx, cancel := context.WithCancel(context.Background())
	job.cancel, job.state, job.done, job.total, job.used = cancel, transport.MailBackPutting, 0, total, time.Now()
	go job.put(ctx, picked)
	resp.Accepted, resp.Chosen = true, total
	return nil
}

func (j *mailBackJob) put(ctx context.Context, picked map[*mailBackPart][]mailBackChosen) {
	defer j.cancel()
	defer j.recovered("a return")
	select {
	case mailBackBook.puts <- struct{}{}:
	case <-ctx.Done():
		j.end(transport.MailBackStopped, ctx.Err())
		return
	}
	defer func() { <-mailBackBook.puts }()
	ctx, cancel := context.WithTimeout(ctx, mailBackPutTime)
	defer cancel()
	var first error
	for _, part := range j.parts {
		rows := picked[part]
		if len(rows) == 0 {
			continue
		}
		j.set(func() { j.current = part.address })
		before := j.done
		err := ctx.Err()
		if err == nil {
			err = putMailBack(ctx, j, part, rows)
		}
		j.set(func() { j.done = before + len(rows) })
		if err == nil {
			continue
		}
		f := mailNightFailureOf(err)
		if j.stopped() {
			f = mailNightFail(transport.MailBackCodePerson, "stopped")
		}
		j.set(func() { part.fail(f) })
		if first == nil {
			first = f
		}
	}
	state := transport.MailBackDone
	if first != nil {
		state = transport.MailBackStopped
	}
	j.end(state, first)
}

func (j *mailBackJob) stopped() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.stop
}

// MailBackStopV1 ends a job after the messages the mail store is taking at
// that moment.
func (a *Agent) MailBackStopV1(req *transport.MailBackStopRequest, resp *transport.MailBackAnswer) error {
	if req == nil || resp == nil {
		return errors.New("mail back stop request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "stopping mail being brought back"); err != nil {
		return err
	}
	*resp = transport.MailBackAnswer{}
	job := mailBackJobOf(req.DomainID, req.JobID)
	if job == nil {
		*resp = mailBackRefusal(mailNightFail(transport.MailBackCodeGone, "nothing is running under this name"))
		return nil
	}
	job.mu.Lock()
	defer job.mu.Unlock()
	if !job.ended() && job.state != transport.MailBackReady {
		job.stop = true
		job.cancel()
		resp.Accepted = true
	}
	return nil
}

// ----- what the mailbox holds now -----

// mailBackPresent is what a mailbox holds now: the file numbers and names of
// its messages and, once they are asked for, who they are. A second look adds
// only what is new since.
type mailBackPresent struct {
	seed       maphash.Seed
	files      map[uint64]struct{}
	names      map[uint64]bool // true: its identity was read too
	identities map[uint64]struct{}
	// sizes of the missing messages without a Message-ID: only a message of
	// the same size is read to its end.
	sizes map[int64]struct{}
	grow  func() error
	step  func()
}

func newMailBackPresent(grow func() error) *mailBackPresent {
	return &mailBackPresent{seed: maphash.MakeSeed(), files: map[uint64]struct{}{}, names: map[uint64]bool{},
		identities: map[uint64]struct{}{}, sizes: map[int64]struct{}{}, grow: grow, step: func() {}}
}

func (p *mailBackPresent) key(text string) uint64 { return maphash.String(p.seed, text) }

// addFile notes a message's file.
func (p *mailBackPresent) addFile(base string, inode uint64) error {
	key := p.key(base)
	if _, known := p.names[key]; !known {
		p.names[key] = false
		if err := p.grow(); err != nil {
			return err
		}
	}
	if _, known := p.files[inode]; !known {
		p.files[inode] = struct{}{}
		return p.grow()
	}
	return nil
}

func (p *mailBackPresent) addIdentity(identity string) error {
	if identity == "" {
		return nil
	}
	key := p.key(identity)
	if _, known := p.identities[key]; known {
		return nil
	}
	p.identities[key] = struct{}{}
	return p.grow()
}

func (p *mailBackPresent) holds(identity uint64) bool {
	_, there := p.identities[identity]
	return there
}

// mailBackIdentity is who a message is: its Message-ID or, without one, its
// content. With sizes, a message without a Message-ID whose size is not among
// them cannot be one that is looked for and is not read; its answer is "".
func mailBackIdentity(file *os.File, size int64, sizes map[int64]struct{}) (identity string, byContent bool, err error) {
	header, err := readMailBackHeader(file)
	if err != nil {
		return "", false, err
	}
	if id := normalizeMessageID(mailBackField(header, "message-id")); id != "" && id != "<>" {
		return "id:" + id, false, nil
	}
	if _, wanted := sizes[size]; sizes != nil && !wanted {
		return "", true, nil
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", true, err
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return "", true, err
	}
	return "sum:" + hex.EncodeToString(sum.Sum(nil)), true, nil
}

// readMailBackHeader reads a message up to its first empty line, or up to a
// limit.
func readMailBackHeader(file io.Reader) ([]byte, error) {
	header := make([]byte, 0, 8<<10)
	for len(header) < mailBackHeaderLimit {
		if len(header) == cap(header) {
			header = append(header, 0)[:len(header)]
		}
		size, err := file.Read(header[len(header):cap(header)])
		from := max(len(header)-3, 0)
		header = header[:len(header)+size]
		if bytes.HasPrefix(header, []byte("\n")) || bytes.HasPrefix(header, []byte("\r\n")) {
			return nil, nil // a message without a header
		}
		for _, end := range []string{"\n\n", "\n\r\n"} {
			if at := bytes.Index(header[from:], []byte(end)); at >= 0 {
				return header[:from+at+1], nil
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return header, nil
}

// mailBackField is the first field of that name (given in small letters),
// its lines joined and bounded.
func mailBackField(header []byte, name string) string {
	for rest := header; len(rest) > 0; {
		line, after, _ := bytes.Cut(rest, []byte("\n"))
		rest = after
		colon := bytes.IndexByte(line, ':')
		if colon < 0 || !strings.EqualFold(strings.TrimRight(string(line[:min(colon, 80)]), " \t"), name) {
			continue
		}
		value := append([]byte(nil), line[colon+1:min(len(line), colon+1+mailBackFieldLimit)]...)
		for len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') && len(value) < mailBackFieldLimit {
			line, after, _ = bytes.Cut(rest, []byte("\n"))
			value = append(append(value, ' '), bytes.TrimSpace(line[:min(len(line), mailBackFieldLimit)])...)
			rest = after
		}
		return strings.TrimSpace(string(value))
	}
	return ""
}

var mailBackWords = mime.WordDecoder{CharsetReader: func(charset string, input io.Reader) (io.Reader, error) {
	encoding, err := htmlindex.Get(charset)
	if err != nil {
		return nil, err
	}
	return encoding.NewDecoder().Reader(input), nil
}}

// mailBackText makes a field readable: its encoded words decoded, no control
// or direction characters, one line, a bounded length. It stays data: whoever
// shows it shows it as text.
func mailBackText(value string) string {
	if decoded, err := mailBackWords.DecodeHeader(value); err == nil {
		value = decoded
	}
	value = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case unicode.IsControl(r), unicode.In(r, unicode.Bidi_Control), r == '\ufeff':
			return -1
		}
		return r
	}, strings.ToValidUTF8(value, "\ufffd"))), " ")
	if runes := []rune(value); len(runes) > mailBackTextRunes {
		value = string(runes[:mailBackTextRunes]) + "…"
	}
	return value
}
