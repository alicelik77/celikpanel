package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Bringing mail back from the nightly copies (23 Dec 2026, design "Mail
// backup", slice 2). The Agent compares and brings back
// (internal/transport/mail_back_contracts.go); the Panel decides who may ask
// and for which mailboxes, and writes the activity log.
//
//	GET  mail/restore?mailbox=<id, or 0 for every mailbox>&place=<remote destination>  the copies to choose from
//	POST mail/restore            {mailbox, until, place}     compares; answers the job. With a place
//	                             what is missing is first fetched from there (mail_remote_run.go)
//	GET  mail/restore/status?job=
//	GET  mail/restore/messages?job=&part=&folder=&from=      sender, subject, date
//	POST mail/restore/put        {job, choices}
//	POST mail/restore/stop       {job}
//
// Everything here, reading included, needs the right to manage mail and
// backups: who may not manage a mailbox does not see who wrote to it. Each
// look is written to the activity log with the person, the mailbox and the
// day, never with a sender or a subject; the list is shown only to the person
// whose look it was.
//
// Gecelik kopyalardan posta geri getirme: okumak da yönetme hakkı ister; her
// bakış işlem kaydına yazılır, gönderen ve konu asla yazılmaz.

const (
	mailBackRoute         = "mail-restore"
	errCodeMailBackNoBox  = "MAIL_BACK_NO_MAILBOX"
	errCodeMailBackMany   = "MAIL_BACK_TOO_MANY_MAILBOXES"
	errCodeMailBackNotNow = "MAIL_BACK_MAILBOX_CHANGED"
	errCodeMailBackActive = "MAIL_BACK_ACTIVE"
	mailBackLooksKept     = 1024
	mailBackAuditNames    = 20
)

// Seams for tests.
var (
	mailBackFollowEvery = 5 * time.Second
	mailBackFollowLost  = 10 * time.Minute
	mailBackAgent       = func(p *Panel, ctx context.Context, call string, req, resp any) error {
		switch call {
		case "copies":
			return p.callAgentContext(ctx, "Agent.MailBackCopiesV1", req, resp)
		case "look":
			return p.callAgentContext(ctx, "Agent.MailBackLookV1", req, resp)
		case "status":
			return p.callAgentContext(ctx, "Agent.MailBackStatusV1", req, resp)
		case "messages":
			return p.callAgentContext(ctx, "Agent.MailBackMessagesV1", req, resp)
		case "put":
			return p.callAgentContext(ctx, "Agent.MailBackPutV1", req, resp)
		case "stop":
			return p.callAgentContext(ctx, "Agent.MailBackStopV1", req, resp)
		case "running":
			return p.callAgentContext(ctx, "Agent.MailBackRunningV1", req, resp)
		}
		return fmt.Errorf("mail back: unknown call %q", call)
	}
)

// mailBackLook is whose comparison a job is. After a restart of the panel
// nobody's: its list is made again, and so is its line in the activity log.
type mailBackLook struct {
	user, actingAs int
	at             time.Time
	followed       bool
}

var mailBackSeen = struct {
	sync.Mutex
	jobs map[string]*mailBackLook
}{jobs: map[string]*mailBackLook{}}

func rememberMailBackLook(r *http.Request, job string) {
	user, actingAs := auditPerson(r)
	mailBackSeen.Lock()
	defer mailBackSeen.Unlock()
	for len(mailBackSeen.jobs) >= mailBackLooksKept {
		oldest := ""
		for id, look := range mailBackSeen.jobs {
			if oldest == "" || look.at.Before(mailBackSeen.jobs[oldest].at) {
				oldest = id
			}
		}
		delete(mailBackSeen.jobs, oldest)
	}
	mailBackSeen.jobs[job] = &mailBackLook{user: user, actingAs: actingAs, at: time.Now()}
}

func ownMailBackLook(r *http.Request, job string) bool {
	user, actingAs := auditPerson(r)
	mailBackSeen.Lock()
	defer mailBackSeen.Unlock()
	look := mailBackSeen.jobs[job]
	return look != nil && look.user == user && look.actingAs == actingAs
}

// mailBackBoxes are the living mailboxes a request names: one, or with 0
// every mailbox of the domain.
func (p *Panel) mailBackBoxes(ctx context.Context, domainID, mailbox int) ([]transport.MailBackMailbox, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT id, address, COALESCE(created_at, '') FROM email_accounts WHERE domain_id = ? AND (? = 0 OR id = ?) ORDER BY address`,
		domainID, mailbox, mailbox)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	boxes := []transport.MailBackMailbox{}
	for rows.Next() {
		var box transport.MailBackMailbox
		if err := rows.Scan(&box.AccountID, &box.Address, &box.CreatedAt); err != nil {
			return nil, err
		}
		boxes = append(boxes, box)
	}
	return boxes, rows.Err()
}

// refuseWhileMailBackRuns answers a refusal when mail is being brought back,
// or waits to be, into a mailbox that is to be deleted (accountID 0: any
// mailbox of the domain). The caller holds p.mailMutationMu until the mailbox
// is gone or the domain is marked; a return starts under the same lock, so
// none begins in between.
func (p *Panel) refuseWhileMailBackRuns(w http.ResponseWriter, ctx context.Context, domainID, accountID int) bool {
	boxes, err := p.mailBackBoxes(ctx, domainID, accountID)
	if err != nil {
		writeServerError(w, err)
		return true
	}
	if len(boxes) == 0 {
		return false
	}
	var running transport.MailBackRunningResponse
	if err := mailBackAgent(p, ctx, "running", &transport.MailBackRunningRequest{DomainID: domainID}, &running); err != nil {
		writeServerError(w, fmt.Errorf("whether mail is being brought back could not be read, so nothing was deleted: %w", err))
		return true
	}
	for _, one := range running.Mailboxes {
		if accountID == 0 || one.AccountID == accountID {
			writeCodedErrorVars(w, http.StatusConflict, errCodeMailBackActive,
				"mail is being brought back into "+one.Address+", so nothing was deleted; stop it first (Mail, Mail backups, Bring mail back) or wait until it is done, then delete",
				"", nil, map[string]string{"address": one.Address})
			return true
		}
	}
	return false
}

// boundMailBackBoxes answers the request when there is nothing, or too much,
// to compare.
func boundMailBackBoxes(w http.ResponseWriter, boxes []transport.MailBackMailbox) bool {
	if len(boxes) == 0 {
		writeCodedError(w, http.StatusNotFound, errCodeMailBackNoBox, "this domain has no such mailbox", "")
		return false
	}
	if len(boxes) > transport.MailBackMailboxMost {
		writeCodedErrorVars(w, http.StatusConflict, errCodeMailBackMany, "this domain has too many mailboxes for one comparison", "", nil,
			map[string]string{"most": strconv.Itoa(transport.MailBackMailboxMost)})
		return false
	}
	return true
}

func (p *Panel) handleDomainMailBack(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if caller := currentCaller(r); caller != nil && caller.isAdditionalUser() && !p.mayStartMailNights(r, domainID) {
		writeClientError(w, http.StatusForbidden, "forbidden")
		return
	}
	if !p.requireDomainRight(w, r, domainID, rightMail) || !p.requireDomainRight(w, r, domainID, rightBackups) {
		return
	}
	_, step, _ := strings.Cut(r.URL.Path, "/mail/restore")
	switch strings.Trim(step, "/") {
	case "":
		if r.Method == http.MethodPost {
			p.startMailBackLook(w, r, domainID)
			return
		}
		p.answerMailBackCopies(w, r, domainID)
	case "status":
		p.answerMailBackStatus(w, r, domainID)
	case "messages":
		p.answerMailBackMessages(w, r, domainID)
	case "put":
		p.startMailBackPut(w, r, domainID)
	case "stop":
		p.stopMailBack(w, r, domainID)
	default:
		http.NotFound(w, r)
	}
}

func (p *Panel) answerMailBackCopies(w http.ResponseWriter, r *http.Request, domainID int) {
	mailbox, err := strconv.Atoi(r.URL.Query().Get("mailbox"))
	if err != nil || mailbox < 0 {
		writeClientError(w, http.StatusBadRequest, "the mailbox was not named correctly")
		return
	}
	place := int64(0)
	if named := r.URL.Query().Get("place"); named != "" {
		if place, err = strconv.ParseInt(named, 10, 64); err != nil || place < 0 {
			writeClientError(w, http.StatusBadRequest, "the place was not named correctly")
			return
		}
	}
	boxes, err := p.mailBackBoxes(r.Context(), domainID, mailbox)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if !boundMailBackBoxes(w, boxes) {
		return
	}
	var resp transport.MailBackCopiesResponse
	if err := mailBackAgent(p, r.Context(), "copies", &transport.MailBackCopiesRequest{DomainID: domainID, Mailboxes: boxes}, &resp); err != nil {
		writeServerError(w, err)
		return
	}
	places, copies, err := p.mailBackPlaces(r, domainID, boxes, place)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if place != 0 {
		resp = transport.MailBackCopiesResponse{Copies: copies, Running: resp.Running}
	}
	if resp.Copies == nil {
		resp.Copies = []transport.MailBackCopy{}
	}
	if !callerIsAdmin(r) {
		resp.Detail = ""
	}
	_ = json.NewEncoder(w).Encode(struct {
		transport.MailBackCopiesResponse
		Places []mailBackPlace `json:"places"`
	}{resp, places})
}

type mailBackPlace struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// mailBackPlaces are the remote places that hold copies of exactly these
// mailboxes, and the copies at one of them: all of one mailbox, or the last
// of each day of several. It reads what the last run listed there.
func (p *Panel) mailBackPlaces(r *http.Request, domainID int, boxes []transport.MailBackMailbox, place int64) ([]mailBackPlace, []transport.MailBackCopy, error) {
	ctx := r.Context()
	places := []mailBackPlace{}
	site, err := p.loadRemoteDomain(ctx, domainID)
	if err != nil {
		return nil, nil, err
	}
	stores, err := p.mailRemoteStores(ctx, `WHERE s.domain_id = ? AND s.removing = 0 AND s.copies > 0 ORDER BY s.destination_id, s.id`, domainID)
	if err != nil {
		return nil, nil, err
	}
	shown := map[int64]bool{}
	last := map[string]transport.MailBackCopy{}
	for _, s := range stores {
		if !slices.Contains(boxes, transport.MailBackMailbox{AccountID: int(s.AccountID), Address: s.Address, CreatedAt: s.AccountMade}) {
			continue
		}
		if _, known := shown[s.DestinationID]; !known {
			d, err := p.loadRemoteDestination(ctx, s.DestinationID)
			if err != nil {
				return nil, nil, err
			}
			if shown[s.DestinationID] = p.mailRemoteShown(r, site, s.DestinationID); shown[s.DestinationID] {
				places = append(places, mailBackPlace{d.ID, d.Name})
			}
		}
		if s.DestinationID != place || !shown[place] {
			continue
		}
		rows, err := p.db.GetDB().QueryContext(ctx, `SELECT at, kind FROM mail_remote_copies WHERE store_id = ? AND at <> ''`, s.ID)
		if err != nil {
			return nil, nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var one transport.MailBackCopy
			if err := rows.Scan(&one.At, &one.Kind); err != nil {
				return nil, nil, err
			}
			key := one.At
			if len(boxes) > 1 {
				one.Kind = ""
				if at, err := time.Parse(time.RFC3339, one.At); err == nil {
					key = at.UTC().Format(time.DateOnly)
				}
			}
			if one.At >= last[key].At {
				last[key] = one
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, nil, err
		}
	}
	copies := []transport.MailBackCopy{}
	for _, one := range last {
		copies = append(copies, one)
	}
	slices.SortFunc(copies, func(a, b transport.MailBackCopy) int { return strings.Compare(b.At, a.At) })
	return places, copies, nil
}

// writeMailBackAnswer: a refusal of the Agent is an answer with its reason,
// not an error of the request.
func writeMailBackAnswer(w http.ResponseWriter, r *http.Request, job string, answer transport.MailBackAnswer) {
	if !callerIsAdmin(r) {
		answer.Detail = ""
	}
	_ = json.NewEncoder(w).Encode(struct {
		Job string `json:"job,omitempty"`
		transport.MailBackAnswer
	}{job, answer})
}

func (p *Panel) startMailBackLook(w http.ResponseWriter, r *http.Request, domainID int) {
	var body struct {
		Mailbox int    `json:"mailbox"`
		Until   string `json:"until"`
		Place   int64  `json:"place"`
	}
	if err := decodeStrictJSON(w, r, &body); err != nil || body.Mailbox < 0 || body.Place < 0 {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if _, err := time.Parse(time.RFC3339, body.Until); err != nil {
		writeClientError(w, http.StatusBadRequest, "the copy was not named correctly")
		return
	}
	ctx := r.Context()
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	boxes, err := p.mailBackBoxes(ctx, domainID, body.Mailbox)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if !boundMailBackBoxes(w, boxes) {
		return
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		writeServerError(w, err)
		return
	}
	job := hex.EncodeToString(random)
	var customer int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT s.owner_id FROM domains d JOIN subscriptions s ON s.id = d.subscription_id WHERE d.id = ?`, domainID).Scan(&customer); err != nil {
		writeServerError(w, err)
		return
	}
	person, _ := auditPerson(r)
	var answer transport.MailBackAnswer
	if body.Place != 0 {
		places, _, err := p.mailBackPlaces(r, domainID, boxes, 0)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if !slices.ContainsFunc(places, func(one mailBackPlace) bool { return one.ID == body.Place }) {
			writeMailBackAnswer(w, r, "", transport.MailBackAnswer{Code: transport.MailBackCodeNoCopy, Class: transport.MailBackClassOf(transport.MailBackCodeNoCopy)})
			return
		}
		answer.Accepted = true
		if refused := p.startMailRemoteFetch(&mailRemoteFetch{job: job, domainID: domainID, destination: body.Place, customer: customer, person: person,
			until: body.Until, boxes: boxes}); refused != nil {
			answer = *refused
		}
	} else if err := mailBackAgent(p, ctx, "look", &transport.MailBackLookRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		JobID: job, DomainID: domainID, Mailboxes: boxes, Until: body.Until, Customer: customer, Person: person}, &answer); err != nil {
		writeServerError(w, err)
		return
	}
	if !answer.Accepted {
		writeMailBackAnswer(w, r, "", answer)
		return
	}
	details := map[string]any{"mailboxes": len(boxes), "until": body.Until}
	if body.Mailbox != 0 {
		details["mailbox"] = boxes[0].Address
	}
	if body.Place != 0 {
		details["place"] = body.Place
	}
	p.auditDetailed(r, "mail.back.look", "domain", domainID, details)
	rememberMailBackLook(r, job)
	writeMailBackAnswer(w, r, job, answer)
}

func (p *Panel) answerMailBackStatus(w http.ResponseWriter, r *http.Request, domainID int) {
	job := r.URL.Query().Get("job")
	if !transport.ValidMailBackJobID(job) {
		writeClientError(w, http.StatusBadRequest, "the job was not named correctly")
		return
	}
	// While its copy is fetched, the job is the Panel's; then the Agent's.
	resp, fetching := p.mailRemoteFetchStatus(domainID, job)
	if !fetching {
		if err := mailBackAgent(p, r.Context(), "status", &transport.MailBackStatusRequest{DomainID: domainID, JobID: job}, &resp); err != nil {
			writeServerError(w, err)
			return
		}
	}
	own, admin := ownMailBackLook(r, job), callerIsAdmin(r)
	if !own && resp.State == transport.MailBackReady {
		// The list is another person's look; how a return goes on is not.
		resp = transport.MailBackStatusResponse{}
	}
	if !admin {
		resp.Detail = ""
	}
	if resp.Parts == nil {
		resp.Parts = []transport.MailBackPart{}
	}
	for i := range resp.Parts {
		if resp.Parts[i].Folders == nil {
			resp.Parts[i].Folders = []transport.MailBackFolder{}
		}
		if !admin {
			resp.Parts[i].Detail = ""
		}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (p *Panel) answerMailBackMessages(w http.ResponseWriter, r *http.Request, domainID int) {
	query := r.URL.Query()
	req := transport.MailBackMessagesRequest{DomainID: domainID, JobID: query.Get("job"), Limit: transport.MailBackPageMost}
	valid := transport.ValidMailBackJobID(req.JobID)
	for name, value := range map[string]*int{"part": &req.Part, "folder": &req.Folder, "from": &req.From} {
		number, err := strconv.Atoi(query.Get(name))
		valid = valid && err == nil && number >= 0
		*value = number
	}
	if !valid {
		writeClientError(w, http.StatusBadRequest, "the page was not named correctly")
		return
	}
	resp := transport.MailBackMessagesResponse{Code: transport.MailBackCodeGone, Class: transport.MailBackClassOf(transport.MailBackCodeGone)}
	if ownMailBackLook(r, req.JobID) {
		resp = transport.MailBackMessagesResponse{}
		if err := mailBackAgent(p, r.Context(), "messages", &req, &resp); err != nil {
			writeServerError(w, err)
			return
		}
	}
	if resp.Messages == nil {
		resp.Messages = []transport.MailBackMessage{}
	}
	if !callerIsAdmin(r) {
		resp.Detail = ""
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (p *Panel) startMailBackPut(w http.ResponseWriter, r *http.Request, domainID int) {
	var body struct {
		Job     string                     `json:"job"`
		Choices []transport.MailBackChoice `json:"choices"`
	}
	// One choice for each folder of a whole domain is more than other bodies.
	if err := decodeStrictJSONWithin(w, r, &body, 1<<20); err != nil || !transport.ValidMailBackJobID(body.Job) || len(body.Choices) == 0 ||
		len(body.Choices) > transport.MailBackChoiceMost {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx := r.Context()
	// From here until the Agent has started no mailbox and no domain is
	// deleted; both ask, under the same lock, whether a return runs.
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	gone := transport.MailBackAnswer{Code: transport.MailBackCodeGone, Class: transport.MailBackClassOf(transport.MailBackCodeGone)}
	if !ownMailBackLook(r, body.Job) {
		writeMailBackAnswer(w, r, "", gone)
		return
	}
	var status transport.MailBackStatusResponse
	if err := mailBackAgent(p, ctx, "status", &transport.MailBackStatusRequest{DomainID: domainID, JobID: body.Job}, &status); err != nil {
		writeServerError(w, err)
		return
	}
	// The mailboxes are asked for again: one deleted, or deleted and made
	// again, since the comparison is not given another mailbox's mail.
	living, err := p.mailBackBoxes(ctx, domainID, 0)
	if err != nil {
		writeServerError(w, err)
		return
	}
	names := []string{}
	for _, choice := range body.Choices {
		if choice.Part < 0 || choice.Part >= len(status.Parts) {
			writeMailBackAnswer(w, r, "", gone)
			return
		}
		part := status.Parts[choice.Part]
		if !slices.ContainsFunc(living, func(box transport.MailBackMailbox) bool {
			return box.AccountID == part.AccountID && box.Address == part.Address
		}) {
			writeCodedErrorVars(w, http.StatusConflict, errCodeMailBackNotNow, "the mailbox was deleted or made again since the comparison", "", nil,
				map[string]string{"address": part.Address})
			return
		}
		if !slices.Contains(names, part.Address) {
			names = append(names, part.Address)
		}
	}
	var answer transport.MailBackAnswer
	if err := mailBackAgent(p, ctx, "put", &transport.MailBackPutRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		DomainID: domainID, JobID: body.Job, Choices: body.Choices}, &answer); err != nil {
		writeServerError(w, err)
		return
	}
	if !answer.Accepted {
		writeMailBackAnswer(w, r, "", answer)
		return
	}
	mailBackSeen.Lock()
	look := mailBackSeen.jobs[body.Job]
	first := look == nil || !look.followed
	if look != nil {
		look.followed = true
	}
	mailBackSeen.Unlock()
	if first {
		details := map[string]any{"mailboxes": len(names), "messages": answer.Chosen, "names": names[:min(len(names), mailBackAuditNames)]}
		p.auditDetailed(r, "mail.back.start", "domain", domainID, details)
		user, actingAs := auditPerson(r)
		userAgent := r.UserAgent()
		record := auditRecord{UserID: user, ActingAs: actingAs, ResourceType: "domain", ResourceID: domainID, IP: clientIP(r),
			UserAgent: userAgent[:min(len(userAgent), 300)]}
		go p.followMailBack(domainID, body.Job, record)
	}
	writeMailBackAnswer(w, r, body.Job, answer)
}

// followMailBack writes how a return ended to the activity log. It only
// reads. A panel that restarts meanwhile leaves the start alone in the log;
// the return itself goes on in the Agent.
func (p *Panel) followMailBack(domainID int, job string, record auditRecord) {
	answered := time.Now()
	for {
		time.Sleep(mailBackFollowEvery)
		var status transport.MailBackStatusResponse
		err := mailBackAgent(p, context.Background(), "status", &transport.MailBackStatusRequest{DomainID: domainID, JobID: job}, &status)
		if err != nil {
			if time.Since(answered) < mailBackFollowLost {
				continue
			}
			status = transport.MailBackStatusResponse{}
		}
		answered = time.Now()
		if status.Known && status.State == transport.MailBackPutting {
			continue
		}
		restored, skipped := 0, 0
		for _, part := range status.Parts {
			restored += part.Restored
			skipped += part.Skipped
		}
		details := map[string]any{"messages": restored, "already_there": skipped}
		if !status.Known {
			// The Agent restarted: what came back until then is in the mailbox.
			details = map[string]any{"code": transport.MailBackCodeInterrupted}
		} else if status.Code != "" {
			details["code"] = status.Code
		}
		p.recordAudit(auditRecord{UserID: record.UserID, ActingAs: record.ActingAs, Action: "mail.back.end", ResourceType: record.ResourceType,
			ResourceID: record.ResourceID, IP: record.IP, UserAgent: record.UserAgent, Details: auditDetailsText(details)})
		return
	}
}

func (p *Panel) stopMailBack(w http.ResponseWriter, r *http.Request, domainID int) {
	var body struct {
		Job string `json:"job"`
	}
	if err := decodeStrictJSON(w, r, &body); err != nil || !transport.ValidMailBackJobID(body.Job) {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var answer transport.MailBackAnswer
	if p.stopMailRemoteFetch(domainID, body.Job) {
		answer.Accepted = true
	} else if err := mailBackAgent(p, r.Context(), "stop", &transport.MailBackStopRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
		DomainID: domainID, JobID: body.Job}, &answer); err != nil {
		writeServerError(w, err)
		return
	}
	if answer.Accepted {
		p.auditDetailed(r, "mail.back.stop", "domain", domainID, nil)
	}
	writeMailBackAnswer(w, r, body.Job, answer)
}
