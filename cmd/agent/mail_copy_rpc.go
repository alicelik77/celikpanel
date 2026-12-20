package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Copying mail from another server (20 Dec 2026): the Agent's four calls.
//
//   - CheckMailCopyV1 reads only, at the old server (sign-in, folders,
//     messages, sizes, Message-IDs) and here (the mailbox's size and limit,
//     its Message-IDs), and says whether the copy fits.
//   - StartMailCopyV1 queues one run for one mailbox and returns at once.
//     At most transport.MailCopyParallel runs copy at a time; one run per
//     mailbox. The old password lives in this process's memory for the run
//     only and is cleared when it ends.
//   - MailCopyStatusV1 reads the runs (the Panel mirrors them; polling never
//     starts or changes a run).
//   - StopMailCopyV1 stops runs.
//
// The runs live in memory. When the Agent stops, the copy tool, a child of
// the Agent, stops with it; the Panel then finds the run unknown and shows
// it as interrupted: starting it again copies only what is not here yet.
//
// Each run: the name is resolved once and judged (mail_copy_imap.go), the
// address that answers is kept, the sign-in and the folders are read, the
// size is checked again, then the copy guard (mail_copy_guard.go) and the mail
// store's copy command (mail_store_copy.go) run. A watchdog reads the
// mailbox's size every few seconds and stops the copy at the mailbox's limit:
// the mail store's copy does not stop at it by itself (measured).
//
// Ajan tarafı: denetim, başlatma, durum, durdurma. Parola yalnız çalışma
// süresince bellektedir.

const (
	mailCopyCheckLimit     = 9 * time.Minute
	mailCopyWatchEvery     = 3 * time.Second
	mailCopyStopGrace      = 20 * time.Second
	mailCopyKeepFinished   = 24 * time.Hour
	mailCopyRunDirectory   = "/run/celikpanel-mail-copy"
	mailCopyMaxRunsInBook  = 500
	mailCopyStderrKeepLine = 300
)

// mailCopyRunDir is the folder of the runs' settings files (a test seam).
var mailCopyRunDir = mailCopyRunDirectory

// mailCopyRunLimit is a run's upper time, counted from when its turn came
// (a test seam).
var mailCopyRunLimit = 6 * time.Hour

// The copy keeps a mailbox below its limit by a margin, so new mail is still
// accepted while and after it copies (a full mailbox refuses new mail): the
// larger of 5 % of the limit and 50 MB. Every mailbox, with a limit or
// without, is also kept from filling the disk (20 Dec 2026: a 100 GB mailbox
// on a disk with 50 GB free would have filled it): the copy stops while at
// least mailCopyDiskFloor is still free where the mailbox keeps its mail.
const (
	mailCopyMarginMin = 50 << 20
	mailCopyDiskFloor = 2 << 30
	// mailCopyWatchMisses: this many failed size reads in a row stop a copy.
	mailCopyWatchMisses = 3
)

func mailCopyMargin(limit int64) int64 { return max(limit/20, mailCopyMarginMin) }

// mailCopyCheckSlots bounds the checks the Agent runs at a time, whoever asks.
var mailCopyCheckSlots = make(chan struct{}, transport.MailCopyParallel)

// mailCopyRecover turns a panic in a copy call into a failure the person can
// act on; the Agent keeps running.
func mailCopyRecover(where string, failed func(*mailCopyFailure)) {
	if v := recover(); v != nil {
		log.Printf("mail copy: %s ended by an internal error: %v", where, v)
		failed(mailCopyFail(transport.MailCopyCodeCopyFailed, "an internal error ended it"))
	}
}

// mailCopyRun is one run.
type mailCopyRun struct {
	id       string
	address  string
	host     string
	user     string
	password transport.MailCopySecret
	own      []string

	mu            sync.Mutex
	state         string
	folderIndex   int
	folderTotal   int
	messagesDone  int
	messagesTotal int
	bytesRead     int64
	code, detail  string
	certNames     []string
	startedAt     time.Time
	finishedAt    time.Time
	cancel        context.CancelFunc
	stopRequested bool
	guard         *mailCopyGuardSession
}

var mailCopyBook = struct {
	sync.Mutex
	runs  map[string]*mailCopyRun
	slots chan struct{}
}{runs: map[string]*mailCopyRun{}, slots: make(chan struct{}, transport.MailCopyParallel)}

func mailCopyToken() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

// CheckMailCopyV1 reads one mailbox at the old server and here.
func (a *Agent) CheckMailCopyV1(req *transport.MailCopyCheckRequest, resp *transport.MailCopyCheckResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy check request and response are required")
	}
	defer req.Target.Password.Clear()
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "checking a mailbox at another server"); err != nil {
		return err
	}
	*resp = transport.MailCopyCheckResponse{}
	host, err := transport.CanonicalMailCopyHost(req.Host)
	if err != nil {
		mailCopyAnswer(resp, mailCopyFail(transport.MailCopyCodeHostInvalid, err.Error()))
		return nil
	}
	if err := transport.ValidateMailCopyTarget(req.Target); err != nil {
		return err
	}
	if err := transport.ValidateMailCopyOwnAddresses(req.OwnAddresses); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), mailCopyCheckLimit)
	defer cancel()
	select {
	case mailCopyCheckSlots <- struct{}{}:
	case <-ctx.Done():
		mailCopyAnswer(resp, mailCopyFail(transport.MailCopyCodeServerBusy, "the server was busy with other checks"))
		return nil
	}
	defer func() { <-mailCopyCheckSlots }()
	defer mailCopyRecover("a check", func(f *mailCopyFailure) {
		*resp = transport.MailCopyCheckResponse{}
		mailCopyAnswer(resp, f)
	})
	checkMailCopy(ctx, host, req.OwnAddresses, req.Target, resp)
	return nil
}

func mailCopyAnswer(resp *transport.MailCopyCheckResponse, err error) {
	f := mailCopyFailureOf(err)
	resp.Code, resp.Detail, resp.CertNames, resp.Folder = f.code, f.detail, f.certNames, f.folder
	resp.Class = transport.MailCopyClassOf(f.code)
}

// mailCopyRooms is what may still be copied in, by each of the two rooms:
// the mailbox's (its limit less the margin, less what it holds; -1 when it has
// no limit) and the disk's (its free space above the floor). The copy is held
// to the smaller.
type mailCopyRooms struct {
	mailbox, disk int64
}

func (r mailCopyRooms) room() int64 {
	if r.mailbox < 0 {
		return r.disk
	}
	return min(r.mailbox, r.disk)
}

// reason is why needed bytes do not fit ("" when they do): the disk when the
// disk cannot take them, whatever the mailbox's size (raising the size would
// not help), otherwise the mailbox's size.
func (r mailCopyRooms) reason(needed int64) string {
	switch {
	case needed <= r.room():
		return ""
	case needed > r.disk:
		return transport.MailCopyRoomDisk
	}
	return transport.MailCopyRoomMailbox
}

// mailCopyMailboxRoom is the mailbox's room (-1 without a limit).
func mailCopyMailboxRoom(used, limit int64) int64 {
	if limit <= 0 {
		return -1
	}
	return max(limit-mailCopyMargin(limit)-used, 0)
}

// mailCopyDiskRoom turns the free space read by free into the disk's room.
func mailCopyDiskRoom(free int64, err error) (int64, error) {
	if err != nil {
		return 0, mailCopyFail(transport.MailCopyCodeSizeUnreadable, "the free space here could not be read: "+err.Error())
	}
	return max(free-mailCopyDiskFloor, 0), nil
}

// mailCopyRoom reads both rooms of a mailbox that exists here.
func mailCopyRoom(ctx context.Context, copier mailStoreCopier, address string, used, limit int64) (mailCopyRooms, error) {
	disk, err := mailCopyDiskRoom(copier.freeBytes(ctx, address))
	if err != nil {
		return mailCopyRooms{}, err
	}
	return mailCopyRooms{mailbox: mailCopyMailboxRoom(used, limit), disk: disk}, nil
}

// mailCopyRoomFailure is a Start's refusal (and the run's end) for mail that
// does not fit, naming the room that is too small.
func mailCopyRoomFailure(reason string) *mailCopyFailure {
	if reason == transport.MailCopyRoomDisk {
		return mailCopyFail(transport.MailCopyCodeDiskLow, "the mail at the old server does not fit in the free space of this server's disk")
	}
	return mailCopyFail(transport.MailCopyCodeTooSmall, "the mail at the old server does not fit below this mailbox's size limit")
}

// mailCopyRead is what a check found at the old server.
type mailCopyRead struct {
	layout   imapLayout
	folders  []imapFolder
	messages int
	bytes    int64
	needed   int64
}

func checkMailCopy(ctx context.Context, host string, own []string, target transport.MailCopyTarget, resp *transport.MailCopyCheckResponse) {
	copier, err := mailStoreCopierFor()
	if err != nil {
		mailCopyAnswer(resp, err)
		return
	}
	var here map[string]bool
	var rooms mailCopyRooms
	if target.Exists {
		if _, err := copier.mailboxUID(ctx, target.Address); err != nil {
			mailCopyAnswer(resp, err)
			return
		}
		used, limit, err := copier.usage(ctx, target.Address)
		if err != nil {
			mailCopyAnswer(resp, mailCopyFail(transport.MailCopyCodeSizeUnreadable, err.Error()))
			return
		}
		resp.HereUsedBytes, resp.HereLimitBytes = used, limit
		if rooms, err = mailCopyRoom(ctx, copier, target.Address, used, limit); err != nil {
			mailCopyAnswer(resp, err)
			return
		}
		if used > 0 {
			if here, err = copier.messageIDs(ctx, target.Address); err != nil {
				mailCopyAnswer(resp, mailCopyFail(transport.MailCopyCodeCopyFailed, err.Error()))
				return
			}
		}
	} else {
		// The mailbox to create: its size (none for MailboxNoLimit), empty,
		// on the file system that keeps new mailboxes.
		resp.HereLimitBytes = int64(target.QuotaMB) << 20
		disk, err := mailCopyDiskRoom(copier.storeFreeBytes(ctx))
		if err != nil {
			mailCopyAnswer(resp, err)
			return
		}
		rooms = mailCopyRooms{mailbox: mailCopyMailboxRoom(0, resp.HereLimitBytes), disk: disk}
	}
	resp.HereRoomBytes, resp.HereDiskRoomBytes = rooms.room(), rooms.disk
	guard, err := mailCopyGuard(own)
	if err != nil {
		mailCopyAnswer(resp, err)
		return
	}
	addrs, err := mailCopyResolve(ctx, host, guard)
	if err != nil {
		mailCopyAnswer(resp, err)
		return
	}
	read, _, err := readOldMailbox(ctx, host, addrs, guard, target, here)
	if err != nil {
		mailCopyAnswer(resp, err)
		return
	}
	if name := copier.unusableFolder(read.layout, read.folders); name != "" {
		mailCopyAnswer(resp, mailCopyLayoutFailure(name, `a folder name at the old server holds "." while that server separates folders with "/"`))
		return
	}
	resp.SignedIn = true
	// Folders that hold mail (a \Noselect parent is only a name), as the
	// run's progress counts them.
	selectable := 0
	for _, folder := range read.folders {
		if !folder.NoSelect {
			selectable++
		}
	}
	resp.Folders, resp.Messages, resp.Bytes, resp.NeededBytes = selectable, read.messages, read.bytes, read.needed
	resp.RoomReason = rooms.reason(read.needed)
	resp.Fits = resp.RoomReason == ""
}

// readOldMailbox signs in at the old server and reads every folder: its
// messages' sizes and Message-IDs (read-only). needed counts the messages
// whose Message-ID is not in here (and every message without one).
func readOldMailbox(ctx context.Context, host string, addrs []netip.Addr, guard *netguard.Guard,
	target transport.MailCopyTarget, here map[string]bool) (mailCopyRead, netip.Addr, error) {
	var read mailCopyRead
	client, used, err := mailCopyConnect(ctx, host, addrs, guard)
	if err != nil {
		return read, used, err
	}
	defer client.logout()
	user := target.OldUser
	if user == "" {
		user = target.Address
	}
	if err := client.login(user, target.Password); err != nil {
		return read, used, err
	}
	if read.layout, err = client.layout(); err != nil {
		return read, used, err
	}
	if read.folders, err = client.folders(); err != nil {
		return read, used, err
	}
	if err := mailCopyFolderNamesUsable(read.folders); err != nil {
		return read, used, err
	}
	for _, folder := range read.folders {
		if folder.NoSelect {
			continue
		}
		count, err := client.examine(folder.Name)
		if err != nil {
			return read, used, err
		}
		err = client.messages(ctx, count, func(msg imapMessage) {
			read.messages++
			read.bytes += msg.Size
			if msg.MessageID == "" || !here[msg.MessageID] {
				read.needed += msg.Size
			}
		})
		if err != nil {
			return read, used, err
		}
	}
	return read, used, nil
}

// StartMailCopyV1 queues one run.
func (a *Agent) StartMailCopyV1(req *transport.MailCopyStartRequest, resp *transport.MailCopyStartResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy start request and response are required")
	}
	*resp = transport.MailCopyStartResponse{}
	refuse := func(err error) error {
		req.Target.Password.Clear()
		f := mailCopyFailureOf(err)
		resp.Code, resp.Detail, resp.Class = f.code, f.detail, transport.MailCopyClassOf(f.code)
		return nil
	}
	defer mailCopyRecover("a start", func(f *mailCopyFailure) {
		req.Target.Password.Clear()
		*resp = transport.MailCopyStartResponse{Code: f.code, Detail: f.detail, Class: transport.MailCopyClassOf(f.code)}
	})
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "copying mail from another server"); err != nil {
		req.Target.Password.Clear()
		return err
	}
	if !transport.ValidMailCopyRunID(req.RunID) {
		req.Target.Password.Clear()
		return errors.New("mail copy run id is not valid")
	}
	host, err := transport.CanonicalMailCopyHost(req.Host)
	if err != nil {
		return refuse(mailCopyFail(transport.MailCopyCodeHostInvalid, err.Error()))
	}
	if !req.Target.Exists {
		return refuse(mailCopyFail(transport.MailCopyCodeMailboxUnknown, "the mailbox must exist here before its mail is copied"))
	}
	if err := transport.ValidateMailCopyTarget(req.Target); err != nil {
		req.Target.Password.Clear()
		return err
	}
	if err := transport.ValidateMailCopyOwnAddresses(req.OwnAddresses); err != nil {
		req.Target.Password.Clear()
		return err
	}
	if _, err := mailStoreCopierFor(); err != nil {
		return refuse(err)
	}
	run := &mailCopyRun{id: req.RunID, address: req.Target.Address, host: host, user: req.Target.OldUser,
		password: append(transport.MailCopySecret(nil), req.Target.Password...), own: append([]string(nil), req.OwnAddresses...),
		state: transport.MailCopyWaiting}
	req.Target.Password.Clear()
	if run.user == "" {
		run.user = run.address
	}
	mailCopyBook.Lock()
	if existing, ok := mailCopyBook.runs[run.id]; ok {
		mailCopyBook.Unlock()
		run.password.Clear()
		resp.Accepted = existing.address == run.address
		return nil
	}
	for _, other := range mailCopyBook.runs {
		other.mu.Lock()
		active := other.address == run.address && (other.state == transport.MailCopyWaiting || other.state == transport.MailCopyCopying)
		other.mu.Unlock()
		if active {
			mailCopyBook.Unlock()
			run.password.Clear()
			return refuse(mailCopyFail(transport.MailCopyCodeBusy, run.address+" is already being copied"))
		}
	}
	mailCopyForgetOld()
	// The six hours start when the run's turn comes (execute); while it
	// waits, only Stop ends it.
	ctx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	mailCopyBook.runs[run.id] = run
	mailCopyBook.Unlock()
	go run.execute(ctx)
	resp.Accepted = true
	return nil
}

// mailCopyForgetOld drops finished runs kept longer than a day (book locked).
func mailCopyForgetOld() {
	for id, run := range mailCopyBook.runs {
		run.mu.Lock()
		old := !run.finishedAt.IsZero() && (time.Since(run.finishedAt) > mailCopyKeepFinished || len(mailCopyBook.runs) > mailCopyMaxRunsInBook)
		run.mu.Unlock()
		if old {
			delete(mailCopyBook.runs, id)
		}
	}
}

// MailCopyStatusV1 reads runs.
func (a *Agent) MailCopyStatusV1(req *transport.MailCopyStatusRequest, resp *transport.MailCopyStatusResponse) (err error) {
	if req == nil || resp == nil {
		return errors.New("mail copy status request and response are required")
	}
	if len(req.RunIDs) > transport.MailCopyMaxStatusRuns {
		return errors.New("too many runs asked for")
	}
	defer mailCopyRecover("a status read", func(*mailCopyFailure) { err = errors.New("the copy status could not be read") })
	*resp = transport.MailCopyStatusResponse{Runs: make([]transport.MailCopyRunStatus, 0, len(req.RunIDs))}
	mailCopyBook.Lock()
	defer mailCopyBook.Unlock()
	for _, id := range req.RunIDs {
		run, ok := mailCopyBook.runs[id]
		if !ok {
			resp.Runs = append(resp.Runs, transport.MailCopyRunStatus{RunID: id})
			continue
		}
		resp.Runs = append(resp.Runs, run.status())
	}
	return nil
}

func (r *mailCopyRun) status() transport.MailCopyRunStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := transport.MailCopyRunStatus{RunID: r.id, Known: true, State: r.state, FolderIndex: r.folderIndex,
		FolderTotal: r.folderTotal, MessagesCopied: r.messagesDone, MessagesTotal: r.messagesTotal,
		BytesRead: r.bytesRead, Code: r.code, Detail: r.detail, CertNames: append([]string(nil), r.certNames...)}
	if r.guard != nil && r.state == transport.MailCopyCopying {
		folders, messages := r.guard.progress()
		out.FolderIndex = min(folders, r.folderTotal)
		out.MessagesCopied = min(messages, r.messagesTotal)
		out.BytesRead = r.guard.readBytes()
	}
	out.Class = transport.MailCopyClassOf(r.code)
	if !r.startedAt.IsZero() {
		out.StartedAt = r.startedAt.UTC().Format(time.RFC3339)
	}
	if !r.finishedAt.IsZero() {
		out.FinishedAt = r.finishedAt.UTC().Format(time.RFC3339)
	}
	return out
}

// StopMailCopyV1 stops runs that wait or copy.
func (a *Agent) StopMailCopyV1(req *transport.MailCopyStopRequest, resp *transport.MailCopyStopResponse) (err error) {
	if req == nil || resp == nil {
		return errors.New("mail copy stop request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "stopping a mail copy"); err != nil {
		return err
	}
	if len(req.RunIDs) > transport.MailCopyMaxStatusRuns {
		return errors.New("too many runs asked for")
	}
	*resp = transport.MailCopyStopResponse{}
	defer mailCopyRecover("a stop", func(*mailCopyFailure) { err = errors.New("the copy could not be stopped") })
	mailCopyBook.Lock()
	defer mailCopyBook.Unlock()
	for _, id := range req.RunIDs {
		run, ok := mailCopyBook.runs[id]
		if !ok {
			continue
		}
		run.mu.Lock()
		if run.state == transport.MailCopyWaiting || run.state == transport.MailCopyCopying {
			run.stopRequested = true
			run.cancel()
			resp.Stopped++
		}
		run.mu.Unlock()
	}
	return nil
}

func (r *mailCopyRun) set(change func()) {
	r.mu.Lock()
	change()
	r.mu.Unlock()
}

// finish records the end once and clears the password.
func (r *mailCopyRun) finish(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.password.Clear()
	r.password = nil
	if r.state == transport.MailCopyDone || r.state == transport.MailCopyStopped {
		return
	}
	r.finishedAt = time.Now()
	if err == nil || errors.Is(err, errMailCopyChangedDuringCopy) {
		// The copy tool ended well: every message the old server listed at
		// the start is here (the guard's fetch count can miss a few).
		r.state, r.code, r.detail = transport.MailCopyDone, "", ""
		if err != nil {
			r.code = transport.MailCopyCodeChangedDuringCopy
		}
		r.folderIndex, r.messagesDone = r.folderTotal, r.messagesTotal
		return
	}
	f := mailCopyFailureOf(err)
	r.state, r.code, r.detail, r.certNames = transport.MailCopyStopped, f.code, f.detail, f.certNames
}

// execute runs the copy (its own goroutine). queued ends only by Stop; the
// run's time limit starts when its turn comes.
func (r *mailCopyRun) execute(queued context.Context) {
	defer r.cancel()
	defer mailCopyRecover("a run", func(f *mailCopyFailure) { r.finish(f) })
	select {
	case mailCopyBook.slots <- struct{}{}:
	case <-queued.Done():
		r.finish(r.endReason(queued, nil))
		return
	}
	defer func() { <-mailCopyBook.slots }()
	ctx, cancel := context.WithTimeout(queued, mailCopyRunLimit)
	defer cancel()
	r.set(func() { r.state, r.startedAt = transport.MailCopyCopying, time.Now() })
	err := r.copy(ctx)
	r.finish(r.endReason(ctx, err))
}

// endReason: the person's Stop, the time limit, or err.
func (r *mailCopyRun) endReason(ctx context.Context, err error) error {
	r.mu.Lock()
	stopped := r.stopRequested
	r.mu.Unlock()
	switch {
	case stopped:
		return mailCopyFail(transport.MailCopyCodeStoppedByPerson, "stopped; mail already copied stays, and starting again copies only what is not here yet")
	case errors.Is(err, errMailCopyChangedDuringCopy):
		return err
	case err != nil:
		var f *mailCopyFailure
		if errors.As(err, &f) {
			return f
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return mailCopyFail(transport.MailCopyCodeTimeLimit, "the copy reached its time limit of six hours")
		}
		if ctx.Err() != nil {
			return mailCopyFail(transport.MailCopyCodeInterrupted, "the copy was interrupted")
		}
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the copy ended with an error")
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return mailCopyFail(transport.MailCopyCodeTimeLimit, "the copy reached its time limit of six hours")
	case ctx.Err() != nil:
		return mailCopyFail(transport.MailCopyCodeInterrupted, "the copy was interrupted")
	}
	return nil
}

// copy is one run's work after its turn came.
func (r *mailCopyRun) copy(ctx context.Context) error {
	copier, err := mailStoreCopierFor()
	if err != nil {
		return err
	}
	uid, err := copier.mailboxUID(ctx, r.address)
	if err != nil {
		return err
	}
	used, limit, err := copier.usage(ctx, r.address)
	if err != nil {
		return mailCopyFail(transport.MailCopyCodeSizeUnreadable, err.Error())
	}
	rooms, err := mailCopyRoom(ctx, copier, r.address, used, limit)
	if err != nil {
		return err
	}
	var here map[string]bool
	if used > 0 {
		if here, err = copier.messageIDs(ctx, r.address); err != nil {
			return mailCopyFail(transport.MailCopyCodeCopyFailed, err.Error())
		}
	}
	guard, err := mailCopyGuard(r.own)
	if err != nil {
		return err
	}
	addrs, err := mailCopyResolve(ctx, r.host, guard)
	if err != nil {
		return err
	}
	read, answered, err := readOldMailbox(ctx, r.host, addrs, guard,
		transport.MailCopyTarget{Address: r.address, OldUser: r.user, Password: r.password, Exists: true}, here)
	if err != nil {
		return err
	}
	if name := copier.unusableFolder(read.layout, read.folders); name != "" {
		return mailCopyLayoutFailure(name, `a folder name at the old server holds "." while that server separates folders with "/"`)
	}
	if reason := rooms.reason(read.needed); reason != "" {
		return mailCopyRoomFailure(reason)
	}
	selectable := 0
	for _, folder := range read.folders {
		if !folder.NoSelect {
			selectable++
		}
	}
	r.set(func() { r.folderTotal, r.messagesTotal = selectable, read.messages })

	token, err := mailCopyToken()
	if err != nil {
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "a one-time key for the run could not be made")
	}
	// The guard connects only to the address that answered the check.
	session := newMailCopyGuardSession(r.host, []netip.Addr{answered}, guard, r.user, r.password, token, uid)
	port, err := session.listen()
	if err != nil {
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the copy guard could not open its local port")
	}
	guardCtx, stopGuard := context.WithCancel(ctx)
	defer stopGuard()
	go session.serve(guardCtx)
	r.set(func() { r.guard = session })
	defer func() {
		folders, messages := session.progress()
		read := session.readBytes()
		r.set(func() {
			r.guard = nil
			r.folderIndex, r.messagesDone = min(folders, r.folderTotal), min(messages, r.messagesTotal)
			r.bytesRead = read
		})
	}()

	invocation, err := copier.copyCommand(mailStoreCopyPlan{Address: r.address, GuardPort: port, Token: token,
		Layout: read.layout, RunDir: mailCopyRunDir, RunID: r.id})
	if err != nil {
		var f *mailCopyFailure
		if errors.As(err, &f) {
			return f
		}
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the copy command could not be prepared")
	}
	if err := os.MkdirAll(mailCopyRunDir, 0o700); err != nil {
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the run's settings folder could not be made")
	}
	if err := os.WriteFile(invocation.ConfigPath, []byte(invocation.ConfigText), 0o600); err != nil {
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the run's settings could not be written")
	}
	defer os.Remove(invocation.ConfigPath)

	// The watchdog: the copy stops a margin below the mailbox's limit and
	// while the disk still has its floor free, both watched for every
	// mailbox. Sizes that cannot be read several times in a row stop it too.
	copyCtx, stopCopy := context.WithCancel(ctx)
	defer stopCopy()
	var watchStop *mailCopyFailure
	var watchMu sync.Mutex
	go func() {
		ticker := time.NewTicker(mailCopyWatchEvery)
		defer ticker.Stop()
		misses := 0
		for {
			select {
			case <-copyCtx.Done():
				return
			case <-ticker.C:
			}
			stop, err := mailCopyWatchOnce(copyCtx, copier, r.address, limit)
			if copyCtx.Err() != nil {
				return
			}
			if err != nil {
				if misses++; misses >= mailCopyWatchMisses {
					stop = mailCopyFail(transport.MailCopyCodeSizeUnreadable, "the mailbox's size could not be read while copying, so the copy stopped; mail copied so far stays")
				}
			} else {
				misses = 0
			}
			if stop != nil {
				watchMu.Lock()
				watchStop = stop
				watchMu.Unlock()
				stopCopy()
				return
			}
		}
	}()
	stderr, runErr := mailCopyExec(copyCtx, invocation.Args, token)
	// The tool's exit status 2 (its manual): "done without errors, but some
	// changes couldn't be done ... Running dsync again usually fixes this ...
	// It can also occur if one of the mailboxes change during the syncing."
	// One more pass, once; a second 2 ends the run as done, with the note
	// that mail which arrived meanwhile is copied by copying again later.
	changed := false
	if mailCopyExitStatus(runErr) == 2 && copyCtx.Err() == nil && session.firstFailure() == nil {
		log.Printf("mail copy %s into %s: the old mailbox changed during the copy; one more pass", r.id, r.address)
		stderr, runErr = mailCopyExec(copyCtx, invocation.Args, token)
		if mailCopyExitStatus(runErr) == 2 && copyCtx.Err() == nil && session.firstFailure() == nil {
			changed, runErr = true, nil
		}
	}
	watchMu.Lock()
	stopped := watchStop
	watchMu.Unlock()
	if stopped != nil {
		return stopped
	}
	// A refused command always decides the result. Otherwise a stop decides
	// it, and the guard's view counts only when the copy tool failed too: when
	// the tool ended well, everything was read, whatever the connection's end.
	failure := session.firstFailure()
	if failure != nil && failure.code == transport.MailCopyCodeRefusedCommand {
		return failure
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if failure != nil && runErr != nil {
		return failure
	}
	if runErr != nil {
		log.Printf("mail copy %s into %s: the copy tool ended with an error (%v): %s", r.id, r.address, runErr, stderr)
		return mailCopyFail(transport.MailCopyCodeCopyFailed, "the copy tool ended with an error: "+stderr)
	}
	if changed {
		return errMailCopyChangedDuringCopy
	}
	return nil
}

// mailCopyWatchOnce is one look of the watchdog: the mailbox near its limit
// (when it has one) or the disk near its floor (always) stops the copy. err:
// a size or the free space could not be read this time.
func mailCopyWatchOnce(ctx context.Context, copier mailStoreCopier, address string, limit int64) (*mailCopyFailure, error) {
	free, err := copier.freeBytes(ctx, address)
	if err != nil {
		return nil, err
	}
	if free <= mailCopyDiskFloor {
		return mailCopyFail(transport.MailCopyCodeDiskLow, "the disk here came near full, so the copy stopped; mail copied so far stays"), nil
	}
	if limit <= 0 {
		return nil, nil
	}
	now, _, err := copier.usage(ctx, address)
	if err != nil {
		return nil, err
	}
	if now >= limit-mailCopyMargin(limit) {
		return mailCopyFail(transport.MailCopyCodeTooSmall, "the mailbox came near its size limit, so the copy stopped; mail copied so far stays"), nil
	}
	return nil, nil
}

// errMailCopyChangedDuringCopy ends a run as done with its note.
var errMailCopyChangedDuringCopy = errors.New("the old mailbox changed during the copy")

// mailCopyExitStatus is the copy tool's exit status (0 without an error, -1
// when it did not end by itself).
func mailCopyExitStatus(err error) int {
	if err == nil {
		return 0
	}
	var exit interface{ ExitCode() int }
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return -1
}

// mailCopyExec runs the copy command without a shell. On cancel it is asked
// to stop (SIGTERM) and killed after a grace time. It returns the last line
// of its error output (with the run's token removed, should it appear).
var mailCopyExec = func(ctx context.Context, args []string, token string) (string, error) {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = mailStoreEnv
	cmd.SysProcAttr = mailCopyProcAttr()
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = mailCopyStopGrace
	var stderr strings.Builder
	cmd.Stderr = &limitedWriter{w: &stderr, left: 64 << 10}
	err := cmd.Run()
	return lastMailCopyLine(stderr.String(), token), err
}

// lastMailCopyLine is the last non-empty line, bounded, without the token.
func lastMailCopyLine(text, token string) string {
	if token != "" {
		text = strings.ReplaceAll(text, token, "[hidden]")
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if len(last) > mailCopyStderrKeepLine {
		last = last[:mailCopyStderrKeepLine]
	}
	return last
}
