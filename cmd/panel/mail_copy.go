package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Copying mail from another server (20 Dec 2026): the Panel's side.
//
//	GET  /api/v1/domains/{id}/mail/copy        the domain's latest runs (read only)
//	POST /api/v1/domains/{id}/mail/copy/check  one mailbox: sign-in, folders, size, fits (reads only)
//	POST /api/v1/domains/{id}/mail/copy/start  the mailboxes that passed: one run each
//	POST /api/v1/domains/{id}/mail/copy/stop   stop every run of the domain that waits or copies
//
// Who may: whoever may manage the domain's mailboxes (route kind "mail": a
// team member needs the mail right; read-only access only reads). A run
// copies only into a mailbox of this domain, named by the Panel's own record
// of the mailbox. The old password is passed straight to the Agent in the
// same request and is never stored, logged or audited. The runs' state lives
// in mail_copy_runs; one worker mirrors the Agent's state into it, so a
// screen that polls only reads the table and never starts or changes a run
// (the long-work pattern of the remote backup worker, remote_backup_worker.go).
//
// Başka sunucudan posta kopyalama: Panel tarafı. Eski parola aynı istekte
// Agent'a geçer, hiçbir yerde saklanmaz.

const (
	mailCopyPollEvery    = 2 * time.Second
	mailCopyIdleEvery    = time.Minute
	mailCopyMaxLines     = 200
	mailCopyLostAfter    = 10 * time.Minute
	mailCopyDetailMax    = 400
	mailCopyCertNamesMax = 20
	// mailCopyUnknownGrace: a run the Agent does not know ends as interrupted
	// only this long after it was recorded (its start reply may still come).
	mailCopyUnknownGrace = "-120 seconds"
	// mailCopyFollowWindow: how long after its start a run the Panel ended
	// without the Agent's word is still asked about (the run's six hours and
	// its wait).
	mailCopyFollowWindow = "-8 hours"
	// The Panel's own words in detail for the two ends it decides itself (the
	// screen shows the code's sentence; detail is for the log).
	mailCopyDetailUnknown  = "the server's agent did not know the run"
	mailCopyDetailLost     = "the server's agent could not be reached for ten minutes"
	mailCopyDetailLostSent = "the server's agent could not be reached for ten minutes; it was asked to stop the run when it answered again"
	// errCodeMailCopySignInLimit: too many refused sign-ins at the old server.
	errCodeMailCopySignInLimit = "MAIL_COPY_SIGN_IN_LIMIT"
	// errCodeMailCopyCheckFirst: a Start line no Check proved, refused for
	// that mailbox because the limit of sign-ins was reached.
	errCodeMailCopyCheckFirst = "MAIL_COPY_CHECK_FIRST"
	// errCodeMailCopyActive: a mailbox or domain whose mail is being copied in
	// is not deleted.
	errCodeMailCopyActive = "MAIL_COPY_ACTIVE"
)

var (
	// mailCopyAgentCall is the Agent call (a test seam).
	mailCopyAgentCall = func(p *Panel, ctx context.Context, method string, args, reply any) error {
		return p.callAgentContext(ctx, method, args, reply)
	}
	mailCopyCheckSlots = make(chan struct{}, transport.MailCopyParallel)
	mailCopyWake       = make(chan struct{}, 1)
	mailCopyWorkerOnce sync.Once
	// mailCopyMu: a Start's insert and its Agent call, and one pass of the
	// worker, never interleave, so the worker never asks about a run whose
	// start is still on its way.
	mailCopyMu sync.Mutex
	// mailCopySignIns: refused sign-ins at old servers, per person and per old
	// server, at most 10 in 5 minutes (the server must not become a tool to
	// guess passwords).
	mailCopySignIns = newRateLimiter(10, 5*time.Minute)
)

func mailCopySignInKeys(person int, host string) []string {
	return []string{"person:" + strconv.Itoa(person), "host:" + host}
}

// refuseMailCopySignInLimit answers a refusal when the person or the old
// server is at the limit of refused sign-ins.
func refuseMailCopySignInLimit(w http.ResponseWriter, person int, host string) bool {
	var wait time.Duration
	for _, key := range mailCopySignInKeys(person, host) {
		wait = max(wait, mailCopySignIns.retryAfter(key))
	}
	if wait <= 0 {
		return false
	}
	writeMailCopySignInLimit(w, wait)
	return true
}

func writeMailCopySignInLimit(w http.ResponseWriter, wait time.Duration) {
	minutes := max(int((wait+time.Minute-1)/time.Minute), 1)
	writeCodedErrorVars(w, http.StatusTooManyRequests, errCodeMailCopySignInLimit,
		"the old server refused too many sign-ins in the last minutes, so nothing was sent to it; try again in "+strconv.Itoa(minutes)+" minutes",
		"", nil, map[string]string{"minutes": strconv.Itoa(minutes)})
}

// noteMailCopySignInRefused counts one refused sign-in.
func noteMailCopySignInRefused(person int, host string) {
	for _, key := range mailCopySignInKeys(person, host) {
		mailCopySignIns.allow(key)
	}
}

// reserveMailCopySignIn takes one place of the limit before a sign-in is sent,
// so requests sent together cannot all pass while the count is still low (a
// refused sign-in is only known after it). The place is given back when the
// sign-in turned out not to be refused.
func reserveMailCopySignIn(person int, host string) (time.Time, bool) {
	return mailCopySignIns.reserve(mailCopySignInKeys(person, host)...)
}

func giveBackMailCopySignIn(at time.Time, person int, host string) {
	mailCopySignIns.giveBack(at, mailCopySignInKeys(person, host)...)
}

// mailCopySignedIn: the sign-ins a Check proved, per person, old server,
// mailbox and old user name, for mailCopyProofFor. A Start line proved this way
// is not a guess and takes no place of the limit; any other Start line does,
// before its run is sent to the Agent (its sign-in happens there later, when
// no refusal could be counted in time). No password or part of one is kept.
// The Check's figures are kept with it (20 Dec 2026): what the mailbox needs
// and the disk's room then, for the disk sum of a Start.
var mailCopySignedIn = struct {
	sync.Mutex
	at map[string]mailCopyProof
}{at: map[string]mailCopyProof{}}

// mailCopyProof is one Check that signed in: when, what the mailbox needs
// here, and the disk's room the Agent read (0: not known).
type mailCopyProof struct {
	at             time.Time
	needed, onDisk int64
}

const (
	mailCopyProofFor = time.Hour
	mailCopyProofMax = 4096
)

func mailCopyProofKey(person int, host, address, oldUser string) string {
	if oldUser == "" {
		oldUser = address
	}
	return strconv.Itoa(person) + "\n" + host + "\n" + address + "\n" + oldUser
}

func noteMailCopySignedIn(key string, needed, diskRoom int64) {
	mailCopySignedIn.Lock()
	defer mailCopySignedIn.Unlock()
	now := time.Now()
	for k, proof := range mailCopySignedIn.at {
		if now.Sub(proof.at) > mailCopyProofFor {
			delete(mailCopySignedIn.at, k)
		}
	}
	if _, ok := mailCopySignedIn.at[key]; ok || len(mailCopySignedIn.at) < mailCopyProofMax {
		mailCopySignedIn.at[key] = mailCopyProof{at: now, needed: max(needed, 0), onDisk: max(diskRoom, 0)}
	}
}

func mailCopyProved(key string) (mailCopyProof, bool) {
	mailCopySignedIn.Lock()
	defer mailCopySignedIn.Unlock()
	proof, ok := mailCopySignedIn.at[key]
	return proof, ok && time.Since(proof.at) <= mailCopyProofFor
}

func resetMailCopySignedIn() {
	mailCopySignedIn.Lock()
	defer mailCopySignedIn.Unlock()
	mailCopySignedIn.at = map[string]mailCopyProof{}
}

// mailCopyDiskSum decides, for the lines of one Start in their order, which
// would together need more than the disk's room: the sum of what the lines
// accepted before still need, plus this line's need, above the smallest disk
// room their Checks read. A line without a remembered Check (or whose Check
// could not read the disk) is not counted: the Agent's own room check when its
// turn comes and its watch cover it. Runs of other Starts or other domains are
// not counted here either; the free space each run reads at its turn already
// holds what they wrote, and the watch stops any run at the disk's floor.
func mailCopyDiskSum(proofs []mailCopyProof, known []bool) []bool {
	refused := make([]bool, len(proofs))
	room := int64(-1)
	for i, proof := range proofs {
		if known[i] && proof.onDisk > 0 && (room < 0 || proof.onDisk < room) {
			room = proof.onDisk
		}
	}
	if room < 0 {
		return refused
	}
	var sum int64
	for i, proof := range proofs {
		if !known[i] || proof.onDisk <= 0 {
			continue
		}
		if sum+proof.needed > room {
			refused[i] = true
			continue
		}
		sum += proof.needed
	}
	return refused
}

func wakeMailCopyWorker() {
	select {
	case mailCopyWake <- struct{}{}:
	default:
	}
}

func newMailCopyID(prefix string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

// handleMailCopy routes the copy's requests (kind "mail").
func (p *Panel) handleMailCopy(w http.ResponseWriter, r *http.Request, domainID int) {
	switch {
	case strings.HasSuffix(r.URL.Path, "/mail/copy") && r.Method == http.MethodGet:
		p.handleMailCopyRuns(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/check") && r.Method == http.MethodPost:
		p.handleMailCopyCheck(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/start") && r.Method == http.MethodPost:
		p.handleMailCopyStart(w, r, domainID)
	case strings.HasSuffix(r.URL.Path, "/mail/copy/stop") && r.Method == http.MethodPost:
		p.handleMailCopyStop(w, r, domainID)
	default:
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// mailCopyOwnAddresses: this server's addresses the Panel knows (the Agent
// adds its network cards'). The Agent refuses them all.
func (p *Panel) mailCopyOwnAddresses(ctx context.Context) []string {
	own, _ := p.serverOwnAddresses(ctx)
	out := make([]string, 0, len(own))
	for _, addr := range own {
		if len(out) == transport.MailCopyMaxOwnAddresses {
			break
		}
		out = append(out, addr.String())
	}
	return out
}

// mailCopyMailbox is the domain's mailbox with this id (its stored address).
func (p *Panel) mailCopyMailbox(ctx context.Context, domainID, accountID int) (string, int, error) {
	var stored, domain string
	var quota sql.NullInt64
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT a.address, d.name, a.quota_mb FROM email_accounts a JOIN domains d ON d.id = a.domain_id
		WHERE a.id = ? AND a.domain_id = ?`, accountID, domainID).Scan(&stored, &domain, &quota)
	if err != nil {
		return "", 0, err
	}
	address, err := transport.CanonicalMailboxForDomain(stored, domain)
	if err != nil {
		return "", 0, errors.New("stored mailbox identity is invalid")
	}
	return address, int(quota.Int64), nil
}

// mailCopyCopiedBefore: an earlier run of this mailbox reached copying (it
// started, whatever its end). Copying it again also deletes here what was
// deleted at the old server since, so a Start must carry the person's
// confirmation for it. A run that never left waiting, or was refused, does
// not count.
func (p *Panel) mailCopyCopiedBefore(ctx context.Context, accountID int) (bool, error) {
	var n int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM mail_copy_runs
		WHERE email_account_id = ? AND (started_at IS NOT NULL OR messages_copied > 0)`, accountID).Scan(&n)
	return n > 0, err
}

type mailCopyCheckRequest struct {
	Host      string `json:"host"`
	AccountID int    `json:"account_id"`
	Address   string `json:"address"`
	OldUser   string `json:"old_user"`
	Password  string `json:"password"`
	// QuotaMB: the size of a mailbox to create; 0 is a mailbox without a size
	// limit (transport.MailboxNoLimit), so it must be sent for one.
	QuotaMB *int `json:"quota_mb"`
}

// handleMailCopyCheck reads one mailbox at the old server and here.
func (p *Panel) handleMailCopyCheck(w http.ResponseWriter, r *http.Request, domainID int) {
	var request mailCopyCheckRequest
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	password := transport.MailCopySecret(request.Password)
	request.Password = ""
	defer password.Clear()
	ctx := r.Context()
	host, err := transport.CanonicalMailCopyHost(request.Host)
	if err != nil {
		writeCodedError(w, http.StatusBadRequest, transport.MailCopyCodeHostInvalid, err.Error(),
			"Type the old provider's mail server name, as its certificate names it (for example imap.example.com).")
		return
	}
	target := transport.MailCopyTarget{OldUser: strings.TrimSpace(request.OldUser), Password: password}
	copiedBefore := false
	person, _ := auditPerson(r)
	if refuseMailCopySignInLimit(w, person, host) {
		return
	}
	if request.AccountID > 0 {
		address, quota, err := p.mailCopyMailbox(ctx, domainID, request.AccountID)
		if errors.Is(err, sql.ErrNoRows) {
			writeCodedError(w, http.StatusNotFound, transport.MailCopyCodeMailboxUnknown, "mailbox not found", "")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		target.Address, target.Exists, target.QuotaMB = address, true, quota
		if copiedBefore, err = p.mailCopyCopiedBefore(ctx, request.AccountID); err != nil {
			writeServerError(w, err)
			return
		}
	} else {
		domain, err := p.domainNameByIDStrict(ctx, domainID)
		if err != nil {
			writeServerError(w, err)
			return
		}
		address, err := transport.CanonicalMailboxForDomain(request.Address, domain)
		if err != nil {
			writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_ADDRESS_INVALID", err.Error(), "")
			return
		}
		exists, err := p.emailAccountExists(ctx, address)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if exists {
			writeMailAccountExists(w, address)
			return
		}
		if request.QuotaMB == nil || !transport.ValidMailboxQuotaMB(*request.QuotaMB) {
			writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_SIZE_INVALID", "quota is outside the allowed range", "")
			return
		}
		if p.refuseMailboxAbovePlan(w, r, domainID, *request.QuotaMB) {
			return
		}
		target.Address, target.QuotaMB = address, *request.QuotaMB
	}
	if err := transport.ValidateMailCopyTarget(target); err != nil {
		writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_SIGN_IN_INVALID", err.Error(), "")
		return
	}
	select {
	case mailCopyCheckSlots <- struct{}{}:
	case <-ctx.Done():
		return
	}
	// The slot is kept until the Agent answers, also when the browser has
	// gone: the Agent's check goes on either way.
	defer func() { <-mailCopyCheckSlots }()
	// The sign-in's place of the limit is taken now, before it is sent.
	reserved, ok := reserveMailCopySignIn(person, host)
	if !ok {
		var wait time.Duration
		for _, key := range mailCopySignInKeys(person, host) {
			wait = max(wait, mailCopySignIns.retryAfter(key))
		}
		writeMailCopySignInLimit(w, wait)
		return
	}
	var resp transport.MailCopyCheckResponse
	err = mailCopyAgentCall(p, context.WithoutCancel(ctx), "Agent.CheckMailCopyV1", &transport.MailCopyCheckRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), Host: host,
		OwnAddresses: p.mailCopyOwnAddresses(ctx), Target: target,
	}, &resp)
	if err != nil {
		// Unknown whether a sign-in was sent: its place stays taken.
		writeCodedError(w, http.StatusBadGateway, "AGENT_UNREACHABLE",
			"The server's agent could not be asked, so nothing was checked and nothing was changed.",
			"Check again in a minute. If it keeps failing, the server administrator checks the agent (systemctl status celikpanel-agent).")
		return
	}
	// A refused sign-in keeps its place; any other answer gives it back.
	if resp.Code != transport.MailCopyCodeSignInRefused {
		giveBackMailCopySignIn(reserved, person, host)
	}
	if resp.SignedIn {
		noteMailCopySignedIn(mailCopyProofKey(person, host, target.Address, target.OldUser), resp.NeededBytes, resp.HereDiskRoomBytes)
	}
	if resp.Detail != "" {
		log.Printf("mail copy check of %s at %s: %s: %s", target.Address, host, resp.Code, resp.Detail)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"address": target.Address, "exists": target.Exists, "signed_in": resp.SignedIn,
		"class": resp.Class, "code": resp.Code, "cert_names": resp.CertNames, "folder": resp.Folder,
		"folders": resp.Folders, "messages": resp.Messages, "bytes": resp.Bytes, "needed_bytes": resp.NeededBytes,
		"here_used_bytes": resp.HereUsedBytes, "here_limit_bytes": resp.HereLimitBytes, "here_room_bytes": resp.HereRoomBytes,
		"here_disk_room_bytes": resp.HereDiskRoomBytes, "room_reason": resp.RoomReason,
		"fits": resp.Fits, "copied_before": copiedBefore,
	})
}

// mailCopyStartLine is one mailbox of a Start. CopyAgain is the person's
// confirmation, given in the window, that copying a mailbox copied before
// also deletes here what was deleted at the old server since.
type mailCopyStartLine struct {
	AccountID int    `json:"account_id"`
	OldUser   string `json:"old_user"`
	Password  string `json:"password"`
	CopyAgain bool   `json:"copy_again"`
}

// mailCopyRunView is one run as the screen reads it.
type mailCopyRunView struct {
	ID             string   `json:"id"`
	BatchID        string   `json:"batch_id"`
	AccountID      int      `json:"account_id"`
	Address        string   `json:"address"`
	OldHost        string   `json:"old_host"`
	State          string   `json:"state"`
	Class          string   `json:"class"`
	Code           string   `json:"code"`
	CertNames      []string `json:"cert_names"`
	FoldersDone    int      `json:"folders_done"`
	FoldersTotal   int      `json:"folders_total"`
	MessagesCopied int      `json:"messages_copied"`
	MessagesTotal  int      `json:"messages_total"`
	// BytesRead: how much the copy has read from the old server so far, for a
	// run that copies (0 otherwise, and until the Agent said it).
	BytesRead  int64  `json:"bytes_read"`
	CreatedAt  string `json:"created_at"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
}

// handleMailCopyStart starts one run per mailbox. Each line's mailbox must be
// this domain's; a mailbox already copying is refused for that line.
func (p *Panel) handleMailCopyStart(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct {
		Host  string              `json:"host"`
		Lines []mailCopyStartLine `json:"lines"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	passwords := make([]transport.MailCopySecret, len(request.Lines))
	for i := range request.Lines {
		passwords[i] = transport.MailCopySecret(request.Lines[i].Password)
		request.Lines[i].Password = ""
	}
	defer func() {
		for _, pw := range passwords {
			pw.Clear()
		}
	}()
	ctx := r.Context()
	host, err := transport.CanonicalMailCopyHost(request.Host)
	if err != nil {
		writeCodedError(w, http.StatusBadRequest, transport.MailCopyCodeHostInvalid, err.Error(),
			"Type the old provider's mail server name, as its certificate names it (for example imap.example.com).")
		return
	}
	if len(request.Lines) == 0 || len(request.Lines) > mailCopyMaxLines {
		writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_LINES_INVALID", "choose between 1 and 200 mailboxes", "")
		return
	}
	startedBy, _ := auditPerson(r)
	if refuseMailCopySignInLimit(w, startedBy, host) {
		return
	}
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	type planned struct {
		accountID   int
		target      transport.MailCopyTarget
		unconfirmed bool
	}
	plans := make([]planned, 0, len(request.Lines))
	seen := map[int]bool{}
	for i, line := range request.Lines {
		if line.AccountID <= 0 || seen[line.AccountID] {
			writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_LINES_INVALID", "each line names one mailbox of this domain, once", "")
			return
		}
		seen[line.AccountID] = true
		address, quota, err := p.mailCopyMailbox(ctx, domainID, line.AccountID)
		if errors.Is(err, sql.ErrNoRows) {
			writeCodedError(w, http.StatusNotFound, transport.MailCopyCodeMailboxUnknown, "mailbox not found", "")
			return
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
		target := transport.MailCopyTarget{Address: address, Exists: true, QuotaMB: quota,
			OldUser: strings.TrimSpace(line.OldUser), Password: passwords[i]}
		if err := transport.ValidateMailCopyTarget(target); err != nil {
			writeCodedErrorVars(w, http.StatusBadRequest, "MAIL_COPY_SIGN_IN_INVALID", address+": "+err.Error(), "", nil,
				map[string]string{"address": address})
			return
		}
		copiedBefore, err := p.mailCopyCopiedBefore(ctx, line.AccountID)
		if err != nil {
			writeServerError(w, err)
			return
		}
		plans = append(plans, planned{accountID: line.AccountID, target: target, unconfirmed: copiedBefore && !line.CopyAgain})
	}
	batch, err := newMailCopyID("mcb-")
	if err != nil {
		writeServerError(w, err)
		return
	}
	own := p.mailCopyOwnAddresses(ctx)
	var started, refused, limited, diskFull int
	confirmed := false
	for _, line := range request.Lines {
		confirmed = confirmed || line.CopyAgain
	}
	// The disk's room is shared by the lines of this Start (20 Dec 2026):
	// those that would together need more than it are refused, each with the
	// disk's reason, before anything is sent for them.
	proofs := make([]mailCopyProof, len(plans))
	proved := make([]bool, len(plans))
	for i, plan := range plans {
		proofs[i], proved[i] = mailCopyProved(mailCopyProofKey(startedBy, host, plan.target.Address, plan.target.OldUser))
		proved[i] = proved[i] && !plan.unconfirmed
	}
	overDisk := mailCopyDiskSum(proofs, proved)
	for i, plan := range plans {
		id, err := newMailCopyID("mc-")
		if err != nil {
			writeServerError(w, err)
			return
		}
		var by any
		if startedBy > 0 {
			by = startedBy
		}
		// Refused for this mailbox only, recorded with its reason; nothing is
		// sent to the Agent for it.
		refuse := func(code string) bool {
			if _, err := p.db.GetDB().ExecContext(ctx, `
				INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, started_by, state,
				    failure_class, reason_code, finished_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, 'stopped', ?, ?, datetime('now'))`,
				id, batch, domainID, plan.accountID, plan.target.Address, host, by,
				transport.MailCopyPrerequisite, code); err != nil {
				writeServerError(w, err)
				return false
			}
			return true
		}
		if plan.unconfirmed {
			if !refuse(transport.MailCopyCodeAgainUnconfirmed) {
				return
			}
			refused++
			continue
		}
		// A line no Check proved takes a place of the sign-in limit now: its
		// sign-in happens at the Agent later, too late to be counted first.
		// Its place is not given back (and a refusal of it counts once more when
		// the worker sees it): the window always checks first, so only a
		// request without a Check meets this.
		if overDisk[i] {
			if !refuse(transport.MailCopyCodeDiskLow) {
				return
			}
			diskFull++
			continue
		}
		if !proved[i] {
			if _, ok := reserveMailCopySignIn(startedBy, host); !ok {
				if !refuse(errCodeMailCopyCheckFirst) {
					return
				}
				limited++
				continue
			}
		}
		ok, err := p.startMailCopyLine(ctx, id, batch, domainID, plan.accountID, host, by, own, plan.target)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if ok {
			started++
		}
	}
	p.auditDetailed(r, "mail.copy.start", "domain", domainID, map[string]any{
		"old_server": host, "mailboxes": len(plans), "started": started,
		"copy_again_confirmed": confirmed, "copy_again_unconfirmed": refused, "sign_in_limit": limited,
		"disk_room": diskFull,
	})
	wakeMailCopyWorker()
	runs, err := p.mailCopyRuns(ctx, domainID, batch)
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"batch_id": batch, "runs": runs})
}

// startMailCopyLine records one run and asks the Agent to start it, under
// mailCopyMu. A start call that fails leaves the row waiting: the worker asks
// the Agent and settles it (a run the Agent never got ends as interrupted).
func (p *Panel) startMailCopyLine(ctx context.Context, id, batch string, domainID, accountID int, host string, by any,
	own []string, target transport.MailCopyTarget) (bool, error) {
	mailCopyMu.Lock()
	defer mailCopyMu.Unlock()
	db := p.db.GetDB()
	{
		if _, err := db.ExecContext(ctx, `
			INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, started_by, state)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'waiting')`,
			id, batch, domainID, accountID, target.Address, host, by); err != nil {
			if !strings.Contains(err.Error(), "UNIQUE") {
				return false, err
			}
			// The unique index: this mailbox is already waiting or copying.
			_, _ = db.ExecContext(ctx, `
				INSERT INTO mail_copy_runs (id, batch_id, domain_id, email_account_id, address, old_host, started_by, state,
				    failure_class, reason_code, finished_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, 'stopped', 'prerequisite', ?, datetime('now'))`,
				id, batch, domainID, accountID, target.Address, host, by, transport.MailCopyCodeBusy)
			return false, nil
		}
	}
	var resp transport.MailCopyStartResponse
	callErr := mailCopyAgentCall(p, context.WithoutCancel(ctx), "Agent.StartMailCopyV1", &transport.MailCopyStartRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunID: id, Host: host, OwnAddresses: own, Target: target,
	}, &resp)
	switch {
	case callErr != nil:
		log.Printf("mail copy: run %s: the start call failed (%v); the worker settles it with the agent", id, callErr)
		return false, nil
	case !resp.Accepted:
		class := resp.Class
		if class == "" {
			class = transport.MailCopyClassOf(resp.Code)
		}
		p.endMailCopyRun(ctx, id, class, resp.Code, resp.Detail)
		return false, nil
	}
	return true, nil
}

// endMailCopyRun records a run's end as stopped with its reason.
func (p *Panel) endMailCopyRun(ctx context.Context, id, class, code, detail string) {
	if class == "" && code != transport.MailCopyCodeStoppedByPerson {
		class = transport.MailCopyUnknown
	}
	_, err := p.db.GetDB().ExecContext(context.WithoutCancel(ctx), `
		UPDATE mail_copy_runs SET state = 'stopped', failure_class = ?, reason_code = ?, detail = ?,
		    finished_at = COALESCE(finished_at, datetime('now'))
		WHERE id = ? AND state IN ('waiting', 'copying')`,
		class, boundText(code, 64), boundText(detail, mailCopyDetailMax), id)
	if err != nil {
		log.Printf("mail copy: recording the end of run %s: %v", id, err)
	}
}

func boundText(value string, max int) string {
	value = strings.ToValidUTF8(value, "")
	for len(value) > max {
		value = value[:max]
		value = strings.ToValidUTF8(value, "")
	}
	return value
}

// handleMailCopyStop stops every run of the domain that waits or copies,
// whatever Start recorded it (the screen shows them all under one Stop).
// "stopping" 0 tells the screen that nothing was copying any more.
func (p *Panel) handleMailCopyStop(w http.ResponseWriter, r *http.Request, domainID int) {
	var request struct{}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeCodedError(w, http.StatusBadRequest, "MAIL_COPY_REQUEST_INVALID", "invalid request body", "")
		return
	}
	ctx := r.Context()
	stopped, err := p.stopMailCopyRuns(ctx, `domain_id = ?`, domainID)
	if errors.Is(err, errMailCopyAgentUnreachable) {
		writeCodedError(w, http.StatusBadGateway, "AGENT_UNREACHABLE",
			"The server's agent could not be asked to stop the copy; it may still be running.",
			"Press Stop again in a minute.")
		return
	}
	if err != nil {
		writeServerError(w, err)
		return
	}
	if stopped > 0 {
		p.auditDetailed(r, "mail.copy.stop", "domain", domainID, map[string]any{"runs": stopped})
	}
	wakeMailCopyWorker()
	_ = json.NewEncoder(w).Encode(map[string]any{"stopping": stopped})
}

var errMailCopyAgentUnreachable = errors.New("the server's agent could not be asked to stop the copy")

// stopMailCopyRuns asks the Agent to stop the runs matching where (a
// condition on mail_copy_runs with its one argument) that wait or copy.
func (p *Panel) stopMailCopyRuns(ctx context.Context, where string, arg any) (int, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT id FROM mail_copy_runs WHERE `+where+` AND state IN ('waiting', 'copying') LIMIT ?`,
		arg, transport.MailCopyMaxStatusRuns)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		return 0, nil
	}
	var resp transport.MailCopyStopResponse
	if err := mailCopyAgentCall(p, ctx, "Agent.StopMailCopyV1", &transport.MailCopyStopRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunIDs: ids}, &resp); err != nil {
		return 0, errMailCopyAgentUnreachable
	}
	return len(ids), nil
}

// mailCopyActive reports whether a run waits or copies that matches where.
func (p *Panel) mailCopyActive(ctx context.Context, where string, arg any) (bool, error) {
	var n int
	err := p.db.GetDB().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM mail_copy_runs WHERE `+where+` AND state IN ('waiting', 'copying')`, arg).Scan(&n)
	return n > 0, err
}

// refuseWhileMailCopyActive answers a refusal when mail is being copied into
// what is about to be deleted ("stop the copy first").
func (p *Panel) refuseWhileMailCopyActive(w http.ResponseWriter, ctx context.Context, where string, arg any) bool {
	active, err := p.mailCopyActive(ctx, where, arg)
	if err != nil {
		writeServerError(w, err)
		return true
	}
	if active {
		writeCodedError(w, http.StatusConflict, errCodeMailCopyActive,
			"mail is being copied into it from another server, so nothing was deleted; stop the copy first (Mail, Stop), then delete", "")
		return true
	}
	return false
}

// handleMailCopyRuns: the runs of the domain's latest batch, and any run
// still waiting or copying. Reads only.
func (p *Panel) handleMailCopyRuns(w http.ResponseWriter, r *http.Request, domainID int) {
	runs, err := p.mailCopyRuns(r.Context(), domainID, "")
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"runs": runs})
}

const mailCopyRunColumns = `id, batch_id, COALESCE(email_account_id, 0), address, old_host, state, failure_class,
	reason_code, detail, cert_names, folders_done, folders_total, messages_copied, messages_total, created_at,
	COALESCE(started_at, ''), COALESCE(finished_at, '')`

func (p *Panel) mailCopyRuns(ctx context.Context, domainID int, batch string) ([]mailCopyRunView, error) {
	db := p.db.GetDB()
	if batch == "" {
		err := db.QueryRowContext(ctx, `SELECT batch_id FROM mail_copy_runs WHERE domain_id = ?
			ORDER BY created_at DESC, rowid DESC LIMIT 1`, domainID).Scan(&batch)
		if errors.Is(err, sql.ErrNoRows) {
			return []mailCopyRunView{}, nil
		}
		if err != nil {
			return nil, err
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT `+mailCopyRunColumns+` FROM mail_copy_runs
		WHERE domain_id = ? AND (batch_id = ? OR state IN ('waiting', 'copying'))
		ORDER BY created_at, address`, domainID, batch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []mailCopyRunView{}
	for rows.Next() {
		var v mailCopyRunView
		var names, detail string
		// The stored detail is the tool's own words: the log has them, the
		// screen says the reason in the reader's language.
		if err := rows.Scan(&v.ID, &v.BatchID, &v.AccountID, &v.Address, &v.OldHost, &v.State, &v.Class, &v.Code,
			&detail, &names, &v.FoldersDone, &v.FoldersTotal, &v.MessagesCopied, &v.MessagesTotal, &v.CreatedAt,
			&v.StartedAt, &v.FinishedAt); err != nil {
			return nil, err
		}
		v.CertNames = []string{}
		if names != "" {
			v.CertNames = strings.Split(names, "\n")
		}
		if v.State == transport.MailCopyCopying {
			v.BytesRead = mailCopyBytesOf(v.ID)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ----- the worker: mirrors the Agent's runs into mail_copy_runs -----

func (p *Panel) startMailCopyWorker() {
	mailCopyWorkerOnce.Do(func() {
		go func() {
			ctx := context.Background()
			lostSince := map[string]time.Time{}
			for {
				active := p.mirrorMailCopyRuns(ctx, lostSince)
				every := mailCopyIdleEvery
				if active {
					every = mailCopyPollEvery
				}
				select {
				case <-time.After(every):
				case <-mailCopyWake:
				}
			}
		}()
	})
}

// mirrorMailCopyRuns asks the Agent about every run that waits or copies and
// writes what it says. It holds mailCopyMu for the pass, so a Start's insert
// and its start call are never seen half way.
//
//   - A run the Agent does not know ends as interrupted, but only
//     mailCopyUnknownGrace after it was recorded (its start reply may have been
//     lost on the way while the Agent took it).
//   - A run the Panel ended that way is still asked about for a while: if the
//     Agent does know it after all, its row follows the Agent again, so the
//     line shows it and Stop reaches it.
//   - When the Agent cannot be asked, the runs keep their state; after
//     mailCopyLostAfter they end as interrupted, and once the Agent answers
//     again it is asked to stop those runs, so no copy goes on unseen.
func (p *Panel) mirrorMailCopyRuns(ctx context.Context, lostSince map[string]time.Time) bool {
	mailCopyMu.Lock()
	defer mailCopyMu.Unlock()
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT id, state IN ('waiting', 'copying'), created_at <= datetime('now', ?), COALESCE(started_by, 0), old_host
		FROM mail_copy_runs
		WHERE state IN ('waiting', 'copying')
		   OR (state = 'stopped' AND reason_code = ? AND detail = ? AND created_at > datetime('now', ?))
		ORDER BY created_at LIMIT ?`,
		mailCopyUnknownGrace, transport.MailCopyCodeInterrupted, mailCopyDetailUnknown, mailCopyFollowWindow,
		transport.MailCopyMaxStatusRuns)
	if err != nil {
		log.Printf("mail copy worker: %v", err)
		return false
	}
	type known struct {
		active, pastGrace bool
		by                int
		host              string
	}
	asked := map[string]known{}
	var ids []string
	anyActive := false
	for rows.Next() {
		var id, host string
		var k known
		if rows.Scan(&id, &k.active, &k.pastGrace, &k.by, &host) == nil {
			k.host = host
			asked[id] = k
			ids = append(ids, id)
			anyActive = anyActive || k.active
		}
	}
	rows.Close()
	if !anyActive {
		clear(lostSince)
	}
	stillAsked := map[string]bool{}
	for id, k := range asked {
		stillAsked[id] = k.active
	}
	forgetMailCopyBytes(stillAsked)
	if len(ids) == 0 {
		// A run the ten-minute rule ended may be the server's only one: its
		// stop is sent on this pass too, not only beside other runs.
		p.stopLostMailCopyRuns(ctx)
		return false
	}
	var resp transport.MailCopyStatusResponse
	if err := mailCopyAgentCall(p, ctx, "Agent.MailCopyStatusV1", &transport.MailCopyStatusRequest{RunIDs: ids}, &resp); err != nil {
		now := time.Now()
		for _, id := range ids {
			if !asked[id].active {
				continue
			}
			first, ok := lostSince[id]
			if !ok {
				lostSince[id] = now
				continue
			}
			if now.Sub(first) > mailCopyLostAfter {
				p.endMailCopyRun(ctx, id, transport.MailCopyUnknown, transport.MailCopyCodeInterrupted, mailCopyDetailLost)
				delete(lostSince, id)
			}
		}
		return anyActive
	}
	for _, status := range resp.Runs {
		delete(lostSince, status.RunID)
		k, ok := asked[status.RunID]
		if !ok {
			continue
		}
		switch {
		case status.Known:
			noteMailCopyBytes(status)
			p.applyMailCopyStatus(ctx, status, k.by, k.host)
		case k.active && k.pastGrace:
			p.endMailCopyRun(ctx, status.RunID, transport.MailCopyUnknown, transport.MailCopyCodeInterrupted, mailCopyDetailUnknown)
		}
	}
	p.stopLostMailCopyRuns(ctx)
	if anyActive {
		p.stopSuspendedMailCopyRuns(ctx)
	}
	return anyActive
}

// stopSuspendedMailCopyRuns stops the runs of a subscription that is
// suspended: nothing is copied into a suspended subscription's mailboxes.
func (p *Panel) stopSuspendedMailCopyRuns(ctx context.Context) {
	stopped, err := p.stopMailCopyRuns(ctx, `domain_id IN (SELECT d.id FROM domains d JOIN subscriptions s ON s.id = d.subscription_id
		WHERE s.status IN ('suspended', 'expired')) AND ? = 1`, 1)
	if err != nil {
		log.Printf("mail copy worker: stopping the runs of suspended subscriptions: %v", err)
		return
	}
	if stopped > 0 {
		log.Printf("mail copy worker: %d runs of suspended subscriptions were stopped", stopped)
	}
}

// stopLostMailCopyRuns asks the Agent, now that it answers, to stop the runs
// the Panel ended because it could not reach the Agent (once each).
func (p *Panel) stopLostMailCopyRuns(ctx context.Context) {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT id FROM mail_copy_runs WHERE state = 'stopped' AND reason_code = ? AND detail = ?
		AND created_at > datetime('now', ?) LIMIT ?`,
		transport.MailCopyCodeInterrupted, mailCopyDetailLost, mailCopyFollowWindow, transport.MailCopyMaxStatusRuns)
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		return
	}
	var resp transport.MailCopyStopResponse
	if err := mailCopyAgentCall(p, ctx, "Agent.StopMailCopyV1", &transport.MailCopyStopRequest{
		ExpectedBuildCommit: strings.TrimSpace(buildCommit), RunIDs: ids}, &resp); err != nil {
		return
	}
	for _, id := range ids {
		_, _ = db.ExecContext(ctx, `UPDATE mail_copy_runs SET detail = ? WHERE id = ? AND detail = ?`,
			mailCopyDetailLostSent, id, mailCopyDetailLost)
	}
	if resp.Stopped > 0 {
		log.Printf("mail copy worker: %d runs the agent still had after it could not be reached were stopped", resp.Stopped)
	}
}

// mailCopyBytes is how much each copying run has read from the old server, as
// the Agent last said (20 Dec 2026). It changes every few seconds, so it is
// kept in memory, not written to mail_copy_runs: after a restart of the Panel
// the line shows no amount until the next pass (two seconds).
var mailCopyBytes = struct {
	sync.Mutex
	of map[string]int64
}{of: map[string]int64{}}

func noteMailCopyBytes(s transport.MailCopyRunStatus) {
	mailCopyBytes.Lock()
	defer mailCopyBytes.Unlock()
	if s.State == transport.MailCopyCopying && s.BytesRead > 0 {
		mailCopyBytes.of[s.RunID] = s.BytesRead
		return
	}
	delete(mailCopyBytes.of, s.RunID)
}

func mailCopyBytesOf(id string) int64 {
	mailCopyBytes.Lock()
	defer mailCopyBytes.Unlock()
	return mailCopyBytes.of[id]
}

// forgetMailCopyBytes keeps only the runs still asked about.
func forgetMailCopyBytes(keep map[string]bool) {
	mailCopyBytes.Lock()
	defer mailCopyBytes.Unlock()
	for id := range mailCopyBytes.of {
		if !keep[id] {
			delete(mailCopyBytes.of, id)
		}
	}
}

// applyMailCopyStatus writes the Agent's word for a run. A row the Panel had
// ended as interrupted because the Agent did not know the run follows the
// Agent again. A refused sign-in counts toward the sign-in limit once.
func (p *Panel) applyMailCopyStatus(ctx context.Context, s transport.MailCopyRunStatus, by int, host string) {
	names := s.CertNames
	if len(names) > mailCopyCertNamesMax {
		names = names[:mailCopyCertNamesMax]
	}
	var started, finished any
	if s.StartedAt != "" {
		if t, err := time.Parse(time.RFC3339, s.StartedAt); err == nil {
			started = t.UTC().Format("2006-01-02 15:04:05")
		}
	}
	if s.FinishedAt != "" {
		if t, err := time.Parse(time.RFC3339, s.FinishedAt); err == nil {
			finished = t.UTC().Format("2006-01-02 15:04:05")
		}
	}
	state := s.State
	switch state {
	case transport.MailCopyWaiting, transport.MailCopyCopying, transport.MailCopyDone, transport.MailCopyStopped:
	default:
		return
	}
	class := ""
	if state == transport.MailCopyStopped {
		class = transport.MailCopyClassOf(s.Code)
	}
	if s.Detail != "" && state == transport.MailCopyStopped {
		log.Printf("mail copy run %s: %s: %s", s.RunID, s.Code, boundText(s.Detail, mailCopyDetailMax))
	}
	result, err := p.db.GetDB().ExecContext(ctx, `
		UPDATE mail_copy_runs SET state = ?, failure_class = ?, reason_code = ?, detail = ?, cert_names = ?,
		    folders_done = ?, folders_total = ?, messages_copied = ?, messages_total = ?,
		    started_at = COALESCE(started_at, ?),
		    finished_at = CASE WHEN ? IN ('waiting', 'copying') THEN NULL ELSE COALESCE(?, finished_at, datetime('now')) END
		WHERE id = ? AND (state IN ('waiting', 'copying') OR (state = 'stopped' AND reason_code = ? AND detail = ?))
		  AND NOT (state = ? AND reason_code = ? AND messages_copied = ? AND folders_done = ?)`,
		state, class, boundText(s.Code, 64), boundText(s.Detail, mailCopyDetailMax),
		boundText(strings.Join(names, "\n"), 2000), max(s.FolderIndex, 0), max(s.FolderTotal, 0),
		max(s.MessagesCopied, 0), max(s.MessagesTotal, 0), started, state, finished, s.RunID,
		transport.MailCopyCodeInterrupted, mailCopyDetailUnknown,
		state, boundText(s.Code, 64), max(s.MessagesCopied, 0), max(s.FolderIndex, 0))
	if err != nil {
		log.Printf("mail copy worker: run %s: %v", s.RunID, err)
		return
	}
	if n, _ := result.RowsAffected(); n > 0 && state == transport.MailCopyStopped && s.Code == transport.MailCopyCodeSignInRefused {
		noteMailCopySignInRefused(by, host)
	}
}
