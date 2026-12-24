package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The screens of the remote mail copies (mail_remote.go).
//
//	GET  /api/v1/domains/<id>/mail/remote          where the domain's mail goes and how each mailbox stands
//	PUT  /api/v1/domains/<id>/mail/remote          {destination_id, keep_daily, keep_weekly, enabled}
//	POST /api/v1/domains/<id>/mail/remote/send     {} "Send now"
//	POST /api/v1/domains/<id>/mail/remote/renew    {store} a new store beside one that cannot be used
//	POST /api/v1/domains/<id>/mail/remote/remove   {store} deletes copies nothing sends to any more
//	POST /api/v1/domains/<id>/mail/remote/own      {} "This server goes on there" (administrator)
//	     /api/v1/mail/remote...                    the same for every domain (administrator), and
//	POST /api/v1/mail/remote/install               {} "Install again"
//	POST /api/v1/remote-backup/destinations/<id>/passphrase  {password, code}
//
// Everything that changes something needs the management of mail and of
// backups. Reading starts nothing. No answer carries a credential; the
// passphrase is given only by its own address, to the person who manages the
// place, after the account's password.

const (
	mailRemoteRoute = "mail-remote"
	mailRemotePath  = "/api/v1/mail/remote"

	errCodeMailRemoteUnsupported = "MAIL_REMOTE_UNSUPPORTED"
	errCodeMailRemoteNothing     = "MAIL_REMOTE_NOTHING_TO_SEND"
	errCodeMailRemoteInUse       = "MAIL_REMOTE_STILL_USED"
	errCodeMailRemoteChanged     = "MAIL_REMOTE_CHANGED"
	errCodeMailRemoteHoldsPlace  = "REMOTE_DESTINATION_HAS_MAIL"
	errCodePassphraseReauth      = "PASSPHRASE_PASSWORD_WRONG"
	errCodePassphraseLimited     = "PASSPHRASE_TOO_MANY_TRIES"

	mailRemoteLeftShown = 200
	mailRemoteSizeMost  = 200 // mailboxes whose size is asked for one question
)

func (p *Panel) handleDomainMailRemote(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet {
		// As the nightly copies: whoever may see mail and backups.
		if caller := currentCaller(r); caller != nil && caller.isAdditionalUser() {
			capabilities, err := p.teamMemberEffectiveDomainCapabilities(r.Context(), caller, domainID)
			if err != nil || !teamMemberModeAllows(capabilities[core.TeamCapabilityBackups], core.TeamPermissionView) {
				writeClientError(w, http.StatusForbidden, "forbidden")
				return
			}
		}
	} else {
		if !p.requireDomainRight(w, r, domainID, rightMail) || !p.requireDomainRight(w, r, domainID, rightBackups) {
			return
		}
		if !p.mayStartMailNights(r, domainID) {
			writeClientError(w, http.StatusForbidden, "forbidden")
			return
		}
		if err := p.ensureMailDomainMutable(r.Context(), domainID); err != nil {
			writeMailDomainMutationError(w, err)
			return
		}
	}
	site, err := p.loadRemoteDomain(r.Context(), domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	_, step, _ := strings.Cut(r.URL.Path, "/mail/remote")
	p.routeMailRemote(w, r, &site, strings.Trim(step, "/"))
}

func (p *Panel) handleMailRemote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	p.routeMailRemote(w, r, nil, strings.Trim(strings.TrimPrefix(r.URL.Path, mailRemotePath), "/"))
}

// routeMailRemote: site is nil for every domain, which is the
// administrator's (the route table lets nobody else in).
func (p *Panel) routeMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain, step string) {
	if step == "" {
		switch r.Method {
		case http.MethodGet:
			p.answerMailRemote(w, r, site)
		case http.MethodPut:
			p.saveMailRemote(w, r, site)
		default:
			rejectRouteMethod(w, []string{http.MethodGet, http.MethodPut})
		}
		return
	}
	if r.Method != http.MethodPost {
		rejectRouteMethod(w, []string{http.MethodPost})
		return
	}
	var body struct {
		Store int64 `json:"store"`
	}
	if err := decodeStrictJSON(w, r, &body); err != nil || body.Store < 0 {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch {
	case step == "send":
		p.sendMailRemoteNow(w, r, site)
	case step == "renew":
		p.renewMailRemote(w, r, site, body.Store)
	case step == "remove":
		p.removeMailRemote(w, r, site, body.Store)
	case step == "own" && callerIsAdministrator(r):
		p.ownMailRemote(w, r, site)
	case step == "install" && site == nil:
		if p.writeMailRemoteEngine(r.Context(), `wanted_at = ?, code = '', detail = ''`, mailNightStamp(mailRemoteNow())) {
			p.audit(r, "mail.remote.engine:install", "mail_remote_engine", 1)
			wakeMailRemoteWorker()
		}
		p.answerMailRemote(w, r, site)
	default:
		http.NotFound(w, r)
	}
}

// ----- where it goes -----

type mailRemoteBody struct {
	DestinationID int64 `json:"destination_id"`
	KeepDaily     int   `json:"keep_daily"`
	KeepWeekly    int   `json:"keep_weekly"`
	Enabled       bool  `json:"enabled"`
}

func (p *Panel) saveMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain) {
	var body mailRemoteBody
	if err := decodeStrictJSON(w, r, &body); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !p.checkMailRemotePlan(w, r, site, body) {
		return
	}
	if err := p.writeMailRemotePlan(r, site, body); err != nil {
		writeServerError(w, err)
		return
	}
	p.answerMailRemote(w, r, site)
}

// checkMailRemotePlan answers the request when the plan is refused; nothing
// is written then. The site's schedule form asks it too, before it saves.
func (p *Panel) checkMailRemotePlan(w http.ResponseWriter, r *http.Request, site *remoteDomain, body mailRemoteBody) bool {
	ctx, c := r.Context(), currentCaller(r)
	if message := validRemotePolicy(remotePolicyBody{Frequency: "daily", BackupType: "files", KeepDaily: body.KeepDaily, KeepWeekly: body.KeepWeekly}); message != "" {
		writeRemoteCodedError(w, r, http.StatusBadRequest, "REMOTE_SCHEDULE", message)
		return false
	}
	d, err := p.loadRemoteDestination(ctx, body.DestinationID)
	if errors.Is(err, sql.ErrNoRows) {
		writeClientError(w, http.StatusNotFound, "destination not found")
		return false
	}
	if err != nil {
		writeServerError(w, err)
		return false
	}
	before, err := p.mailRemotePlanOf(ctx, site)
	if err != nil {
		writeServerError(w, err)
		return false
	}
	if site == nil {
		if !d.serverWide() {
			writeClientError(w, http.StatusBadRequest, "a remote copy for every domain needs a server-wide destination")
			return false
		}
	} else {
		if before != nil && before.Enabled && !c.hasAccountRole(roleAdmin) && p.userIsAdministrator(ctx, before.CreatedBy) {
			writeRemotePolicyHeld(w, r)
			return false
		}
		// Turning off, and other numbers for the same place, are always allowed.
		if body.Enabled && (before == nil || !before.Enabled || before.DestinationID != d.ID) {
			refusal, err := p.destinationChoiceRefusal(ctx, c, d, *site)
			if err != nil {
				writeServerError(w, err)
				return false
			}
			if refusal != "" {
				p.writeRemoteChoiceRefusal(w, r, refusal)
				return false
			}
		}
	}
	if body.Enabled {
		var state transport.MailEngineState
		if err := mailRemoteAgent(p, ctx, "state", &transport.Empty{}, &state); err != nil {
			writeServerError(w, err)
			return false
		}
		if state.Code == transport.MailEngineCodeUnsupported {
			writeCodedErrorVars(w, http.StatusConflict, errCodeMailRemoteUnsupported,
				"nothing was changed: this system cannot send mail copies to a remote place: "+state.Detail, "", nil, map[string]string{"detail": state.Detail})
			return false
		}
		if !p.recordMailEngine(ctx, state) {
			writeServerError(w, errors.New("the backup program's state could not be written down"))
			return false
		}
	}
	return true
}

// mayPlanMailRemote: a schedule for backups that takes mail along needs what
// the mail's own page needs.
func (p *Panel) mayPlanMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain, body mailRemoteBody) bool {
	if site != nil {
		if !p.requireDomainRight(w, r, site.ID, rightMail) || !p.requireDomainRight(w, r, site.ID, rightBackups) {
			return false
		}
		if !p.mayStartMailNights(r, site.ID) {
			writeClientError(w, http.StatusForbidden, "forbidden")
			return false
		}
		if err := p.ensureMailDomainMutable(r.Context(), site.ID); err != nil {
			writeMailDomainMutationError(w, err)
			return false
		}
	}
	return p.checkMailRemotePlan(w, r, site, body)
}

func (p *Panel) mailRemotePlanOf(ctx context.Context, site *remoteDomain) (*mailRemotePlan, error) {
	where, args := `domain_id IS NULL`, []any{}
	if site != nil {
		where, args = `domain_id = ?`, []any{site.ID}
	}
	plans, err := p.mailRemotePlans(ctx, where, args...)
	if err != nil || len(plans) == 0 {
		return nil, err
	}
	return &plans[0], nil
}

func (p *Panel) writeMailRemotePlan(r *http.Request, site *remoteDomain, body mailRemoteBody) error {
	ctx, c := r.Context(), currentCaller(r)
	var domain any // NULL: every domain
	resource := 0
	if site != nil {
		domain, resource = site.ID, site.ID
	}
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	changed, err := tx.ExecContext(ctx, `UPDATE mail_remote_plans SET destination_id = ?, keep_daily = ?, keep_weekly = ?, enabled = ?, created_by = ?, updated_at = datetime('now')
		WHERE domain_id IS ?`, body.DestinationID, body.KeepDaily, body.KeepWeekly, body.Enabled, c.ID, domain)
	if err != nil {
		return err
	}
	if n, err := changed.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO mail_remote_plans (destination_id, domain_id, keep_daily, keep_weekly, enabled, created_by) VALUES (?, ?, ?, ?, ?, ?)`,
			body.DestinationID, domain, body.KeepDaily, body.KeepWeekly, body.Enabled, c.ID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	action := "mail.remote.plan:off"
	if body.Enabled {
		action = "mail.remote.plan:on"
		// The program comes with the first remote copy that is turned on. One
		// that was here and was removed comes back only by "Install again",
		// or when the administrator turns a copy on. After an installation that
		// failed the worker begins again once a day, not at every Save.
		if engine, err := p.readMailRemoteEngine(ctx); err != nil {
			return err
		} else if engine.Code != "" && engine.Version == "" && (!engine.InstalledOnce || c.hasAccountRole(roleAdmin)) &&
			mailRemoteSince(engine.InstallTriedAt, mailRemoteNow(), mailRemoteInstallEach) {
			p.writeMailRemoteEngine(ctx, `wanted_at = ?`, mailNightStamp(mailRemoteNow()))
		}
	}
	p.auditDetailed(r, action, "domain", resource, map[string]any{"destination": body.DestinationID, "keep_daily": body.KeepDaily, "keep_weekly": body.KeepWeekly})
	if err := p.makeMailRemoteStores(ctx); err != nil {
		return err
	}
	p.stopMailRemoteTurnedOff(ctx)
	wakeMailRemoteWorker()
	return nil
}

// ----- the presses -----

// mailRemoteStoreFor is a store the caller may act on: of this domain at a
// place that may hold its mail, or any for the administrator.
func (p *Panel) mailRemoteStoreFor(w http.ResponseWriter, r *http.Request, site *remoteDomain, id int64) (mailRemoteStore, bool) {
	stores, err := p.mailRemoteStores(r.Context(), `WHERE s.id = ?`, id)
	if err != nil {
		writeServerError(w, err)
		return mailRemoteStore{}, false
	}
	if len(stores) == 0 || site != nil && (stores[0].DomainID != site.ID || !p.mailRemoteShown(r, *site, stores[0].DestinationID)) {
		writeClientError(w, http.StatusNotFound, "there is no such remote copy")
		return mailRemoteStore{}, false
	}
	return stores[0], true
}

// mailRemoteShown: what lies at an earlier owner's place is not shown to the
// new owner of a domain.
func (p *Panel) mailRemoteShown(r *http.Request, site remoteDomain, destination int64) bool {
	d, err := p.loadRemoteDestination(r.Context(), destination)
	return err == nil && (callerIsAdministrator(r) || destinationUsableForSite(d, site, true))
}

func (p *Panel) sendMailRemoteNow(w http.ResponseWriter, r *http.Request, site *remoteDomain) {
	ctx := r.Context()
	if err := p.makeMailRemoteStores(ctx); err != nil {
		writeServerError(w, err)
		return
	}
	domain, resource := `1 = 1`, 0
	if site != nil {
		domain, resource = `s.domain_id = `+strconv.Itoa(site.ID), site.ID
	}
	// What has something new is sent, whenever the last one went. What did not
	// go well is tried again, but nobody holds up the others by pressing again
	// and again.
	stores, err := p.mailRemoteStores(ctx, `JOIN `+mailRemoteLiving+` LEFT JOIN mail_night_copies n ON n.account_id = s.account_id AND n.copies > 0
		WHERE `+mailRemoteCovered+` AND s.removing = 0 AND `+domain+` AND (COALESCE(n.newest_at, '') NOT IN ('', s.night_at)
			OR s.code <> '' AND (s.tried_at = '' OR s.tried_at <= ? OR s.tried_at > ?))`,
		mailNightStamp(mailRemoteNow().Add(-time.Minute)), mailNightStamp(mailRemoteNow()))
	if err != nil {
		writeServerError(w, err)
		return
	}
	if len(stores) == 0 {
		writeCodedError(w, http.StatusConflict, errCodeMailRemoteNothing, "the newest nightly copy of every mailbox is at the remote place already", "")
		return
	}
	for _, s := range stores {
		if !p.writeMailRemoteStore(ctx, s.ID, `requested_at = ?`, mailNightStamp(mailRemoteNow())) {
			writeServerError(w, errors.New("the press could not be written down"))
			return
		}
	}
	p.auditDetailed(r, "mail.remote.send", "domain", resource, map[string]any{"mailboxes": len(stores)})
	wakeMailRemoteWorker()
	p.answerMailRemote(w, r, site)
}

// renewMailRemote starts a new store beside one that cannot be used. The old
// one is not touched and its copies stay on the list.
func (p *Panel) renewMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain, id int64) {
	s, ok := p.mailRemoteStoreFor(w, r, site, id)
	if !ok {
		return
	}
	if s.Retired || s.Removing || !s.mayRenew() {
		writeMailRemoteChanged(w)
		return
	}
	if !p.writeMailRemoteStore(r.Context(), s.ID, `retired = 1, requested_at = '', next_try_at = ''`) {
		writeServerError(w, errors.New("the new store could not be written down"))
		return
	}
	p.auditDetailed(r, "mail.remote.renew", "domain", s.DomainID, map[string]any{"mailbox": s.Address, "code": s.reason()})
	if err := p.makeMailRemoteStores(r.Context()); err != nil {
		writeServerError(w, err)
		return
	}
	wakeMailRemoteWorker()
	p.answerMailRemote(w, r, site)
}

func writeMailRemoteChanged(w http.ResponseWriter) {
	writeCodedError(w, http.StatusConflict, errCodeMailRemoteChanged, "nothing was changed: this remote copy is no longer as the page showed it", "")
}

// ownMailRemote: the administrator says that this server goes on where copies
// of another one lie, a cloned machine. From now on they count as its own; the
// number of copies kept is applied to all of them together. The screen asks
// first and says what that takes away.
func (p *Panel) ownMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain) {
	ctx := r.Context()
	domain, resource := `1 = 1`, 0
	if site != nil {
		domain, resource = `domain_id = `+strconv.Itoa(site.ID), site.ID
	}
	changed, err := p.db.GetDB().ExecContext(ctx, `UPDATE mail_remote_copies SET own = 1 WHERE own = 0 AND store_id IN (SELECT id FROM mail_remote_stores WHERE `+domain+`)`)
	if err != nil {
		writeServerError(w, err)
		return
	}
	copies, err := changed.RowsAffected()
	if err != nil {
		writeServerError(w, err)
		return
	}
	if copies == 0 {
		writeMailRemoteChanged(w)
		return
	}
	p.auditDetailed(r, "mail.remote.own", "domain", resource, map[string]any{"copies": copies})
	p.answerMailRemote(w, r, site)
}

// removeMailRemote deletes the copies of one store at the place: of a deleted
// mailbox, of a store a new one stands beside, or after sending was turned
// off. When another entry or another server uses the same store, only the row
// goes. The screen asks first and says which of the two it is. One the mailbox
// is still sent to is deleted only while its settings file is empty: nothing
// opens it any more, and the mailbox is then sent into a new store.
func (p *Panel) removeMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain, id int64) {
	s, ok := p.mailRemoteStoreFor(w, r, site, id)
	if !ok {
		return
	}
	ctx := r.Context()
	used, err := p.mailRemoteStores(ctx, `JOIN `+mailRemoteLiving+` WHERE s.id = ? AND `+mailRemoteCovered, s.ID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if len(used) > 0 && !s.mayEmpty() {
		writeCodedError(w, http.StatusConflict, errCodeMailRemoteInUse, "nothing was deleted: this mailbox is still sent there; turn the remote copy off first", "")
		return
	}
	if !p.writeMailRemoteStore(ctx, s.ID, `removing = 1, next_try_at = '', code = '', detail = '', tries = 0`) {
		writeServerError(w, errors.New("the deletion could not be written down"))
		return
	}
	p.auditDetailed(r, "mail.remote.remove", "domain", s.DomainID, map[string]any{"mailbox": s.Address, "copies": s.Copies})
	wakeMailRemoteWorker()
	p.answerMailRemote(w, r, site)
}

// ----- the answer -----

type mailRemotePlanView struct {
	DestinationID int64  `json:"destination_id"`
	Destination   string `json:"destination"`
	KeepDaily     int    `json:"keep_daily"`
	KeepWeekly    int    `json:"keep_weekly"`
	Enabled       bool   `json:"enabled"`
	// Held: set by the administrator; only the administrator changes it.
	Held bool `json:"held,omitempty"`
	// Earlier: a place of the domain's earlier owner; its name is not said.
	Earlier bool `json:"earlier,omitempty"`
}

type mailRemoteBox struct {
	Store         int64  `json:"store"`
	Address       string `json:"address"`
	Domain        string `json:"domain"`
	DomainID      int    `json:"domain_id"`
	DestinationID int64  `json:"destination_id"`
	Destination   string `json:"destination"`
	Copies        int    `json:"copies"`
	NewestAt      string `json:"newest_at,omitempty"`
	OldestAt      string `json:"oldest_at,omitempty"`
	SentAt        string `json:"sent_at,omitempty"`
	// State: current, waiting (nothing was sent yet), working, problem; and of
	// copies nothing sends to: deleted, retired, off, removing.
	State string `json:"state"`
	Work  string `json:"work,omitempty"`
	Done  int64  `json:"done,omitempty"`
	Total int64  `json:"total,omitempty"`
	// LateSince: no proven copy for two days; since when.
	LateSince string `json:"late_since,omitempty"`
	Code      string `json:"code,omitempty"`
	Class     string `json:"class,omitempty"`
	Who       string `json:"who,omitempty"`
	Detail    string `json:"detail,omitempty"`
	NextTryAt string `json:"next_try_at,omitempty"`
	MayRenew  bool   `json:"may_renew,omitempty"`
	// MayRemove: a store that is still sent to may be deleted and begun again,
	// because its settings file is empty.
	MayRemove bool `json:"may_remove,omitempty"`
	// SilentSince (working): the place does not answer since then; the work
	// goes on by itself when it does.
	SilentSince string `json:"silent_since,omitempty"`
	// Foreign: copies there that this server did not send. OnlyEntry: deleting
	// takes the row away and nothing at the place; Shared names the other
	// entry that leads there.
	Foreign   int  `json:"foreign,omitempty"`
	OnlyEntry bool `json:"only_entry,omitempty"`
	// Kept: the newest copy is there; only older ones are not cleared.
	Kept   bool   `json:"kept,omitempty"`
	Shared string `json:"shared,omitempty"`
}

type mailRemoteEngineView struct {
	// State: ready, installing, unsupported, missing (is not there although
	// copies are turned on), failed (cannot be used, or not be installed),
	// none (comes with the first remote copy).
	State      string `json:"state"`
	Program    string `json:"program,omitempty"`
	Version    string `json:"version,omitempty"`
	Code       string `json:"code,omitempty"`
	Detail     string `json:"detail,omitempty"`
	MayInstall bool   `json:"may_install,omitempty"`
}

type mailRemoteAsk struct {
	DestinationID int64  `json:"destination_id"`
	Destination   string `json:"destination"`
	KeepDaily     int    `json:"keep_daily"`
	KeepWeekly    int    `json:"keep_weekly"`
	Mailboxes     int    `json:"mailboxes"`
	// Bytes of all of them; -1: not known.
	Bytes int64 `json:"bytes"`
}

func mailRemoteEngineViewOf(e mailRemoteEngine, used, admin bool) mailRemoteEngineView {
	view := mailRemoteEngineView{State: "ready", Program: e.Program, Version: e.Version, Code: e.Code}
	switch {
	case e.WantedAt != "":
		view.State, view.Code = "installing", ""
	case e.Code == transport.MailEngineCodeUnsupported:
		view.State = "unsupported"
	case !used && e.Version == "":
		view.State, view.Code = "none", ""
	case e.Code == transport.MailEngineCodeMissing:
		view.State, view.MayInstall = "missing", admin
	case e.Code != "":
		view.State, view.MayInstall = "failed", admin && e.Version == ""
	}
	if admin || view.State == "unsupported" {
		view.Detail = e.Detail
	}
	return view
}

// mailRemoteBoxOf says how one store stands. engine is the reason nothing can
// be sent at all, night the mailbox's newest copy on this server.
func mailRemoteBoxOf(s mailRemoteStore, d remoteDestination, covered, living bool, engine, night string, doing mailRemoteDoing, now time.Time, admin bool) mailRemoteBox {
	box := mailRemoteBox{Store: s.ID, Address: s.Address, Domain: s.Domain, DomainID: s.DomainID, DestinationID: s.DestinationID, Destination: d.Name,
		Copies: s.Copies, NewestAt: s.NewestAt, OldestAt: s.OldestAt, SentAt: s.SentAt, Code: s.reason(), State: "current",
		Foreign: s.Foreign, OnlyEntry: s.onlyEntry()}
	if admin {
		box.Shared = s.SharedWith
	}
	explain := func() {
		box.Class, box.Who = mailRemoteClass(box.Code), mailRemoteWho(box.Code, d.serverWide())
		if box.Code == s.Code {
			box.NextTryAt = s.NextTryAt
			if admin {
				box.Detail = s.Detail
			}
		}
	}
	switch {
	case s.Removing:
		box.State = "removing"
	case !living:
		box.State = "deleted"
	case s.Retired:
		box.State = "retired"
	case !covered:
		box.State = "off"
	}
	if box.State != "current" {
		if box.State != "removing" || s.Code == "" {
			box.Code = ""
		} else {
			explain()
		}
		return box
	}
	since := s.SentAt
	if since == "" {
		since = s.CreatedAt
	}
	if at, err := time.Parse(time.RFC3339, since); err == nil && now.Sub(at) >= mailRemoteLate {
		box.LateSince = since
	}
	switch {
	case engine != "":
		box.Code = engine
	case box.Code == "" && box.LateSince != "" && !s.fresh(night):
		box.Code = mailRemoteCodeNoNight
	case box.Code == "" && box.LateSince != "":
		box.Code = mailRemoteCodeWaiting
	}
	switch {
	case doing.Store == s.ID:
		box.State, box.Work, box.Done, box.Total, box.SilentSince = "working", doing.Work, doing.Done, doing.Total, doing.SilentSince
		if box.Code == mailRemoteCodeUnchecked {
			box.Code = "" // that is what it does now
		}
	case box.Code != "":
		box.State = "problem"
		// The newest copy is there; what is held up is clearing the older ones.
		box.Kept = engine == "" && box.Code == s.reason() && !s.unproven() && (s.Code == "" ||
			s.NightAt != "" && !s.fresh(night) && mailRemoteOnlyKeeping(s.Code))
	case s.SentAt == "":
		box.State = "waiting"
	}
	if box.Code != "" {
		explain()
		// Which of two servers goes on is the administrator's to know.
		box.MayRenew = box.Code == s.reason() && s.mayRenew() && (admin || box.Code != transport.MailEngineCodeForeign)
		box.MayRemove = box.Code == s.reason() && s.mayEmpty()
	}
	return box
}

// mailRemoteBoxes reads stores (where) and says how each stands.
func (p *Panel) mailRemoteBoxes(ctx context.Context, admin bool, where string, args ...any) ([]mailRemoteBox, error) {
	stores, err := p.mailRemoteStores(ctx, where+` ORDER BY s.address, s.id`, args...)
	if err != nil {
		return nil, err
	}
	ids := func(from string) (map[int64]bool, error) {
		some, err := p.mailRemoteStores(ctx, from)
		out := map[int64]bool{}
		for _, one := range some {
			out[one.ID] = true
		}
		return out, err
	}
	covered, err := ids(`WHERE ` + mailRemoteCovered)
	if err != nil {
		return nil, err
	}
	living, err := ids(`JOIN ` + mailRemoteLiving)
	if err != nil {
		return nil, err
	}
	nights, err := p.mailRemoteNights(ctx)
	if err != nil {
		return nil, err
	}
	engine, err := p.readMailRemoteEngine(ctx)
	if err != nil {
		return nil, err
	}
	reason := engine.Code
	if engine.WantedAt != "" {
		reason = ""
	}
	places := map[int64]remoteDestination{}
	doing, now := mailRemoteWorkNow(), mailRemoteNow()
	boxes := []mailRemoteBox{}
	for _, s := range stores {
		d, known := places[s.DestinationID]
		if !known {
			if d, err = p.loadRemoteDestination(ctx, s.DestinationID); err != nil {
				return nil, err
			}
			places[s.DestinationID] = d
		}
		boxes = append(boxes, mailRemoteBoxOf(s, d, covered[s.ID], living[s.ID], reason, nights[s.AccountID], doing, now, admin))
	}
	return boxes, nil
}

func (p *Panel) answerMailRemote(w http.ResponseWriter, r *http.Request, site *remoteDomain) {
	answer, err := p.mailRemoteAnswer(r, site)
	if err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(answer)
}

func (p *Panel) mailRemoteAnswer(r *http.Request, site *remoteDomain) (map[string]any, error) {
	ctx, c, admin := r.Context(), currentCaller(r), callerIsAdministrator(r)
	engine, err := p.readMailRemoteEngine(ctx)
	if err != nil {
		return nil, err
	}
	planView := func(plan *mailRemotePlan) (*mailRemotePlanView, error) {
		if plan == nil {
			return nil, nil
		}
		d, err := p.loadRemoteDestination(ctx, plan.DestinationID)
		if err != nil {
			return nil, err
		}
		earlier := site != nil && !d.serverWide() && !p.mailRemoteShown(r, *site, d.ID)
		if earlier {
			d.Name = ""
		}
		return &mailRemotePlanView{DestinationID: plan.DestinationID, Destination: d.Name, Earlier: earlier, KeepDaily: plan.KeepDaily, KeepWeekly: plan.KeepWeekly, Enabled: plan.Enabled,
			Held: site != nil && plan.Enabled && !c.hasAccountRole(roleAdmin) && p.userIsAdministrator(ctx, plan.CreatedBy)}, nil
	}
	used, err := p.mailRemotePlans(ctx, `enabled = 1`)
	if err != nil {
		return nil, err
	}
	// The worker looks at the program only while something is turned on. Before
	// that the page needs its name, and to say when this system has none.
	if len(used) == 0 && mailRemoteSince(engine.LookedAt, mailRemoteNow(), mailRemoteLookEach) {
		short, cancel := context.WithTimeout(ctx, 10*time.Second)
		p.lookAtMailEngine(short)
		cancel()
		if engine, err = p.readMailRemoteEngine(ctx); err != nil {
			return nil, err
		}
	}
	own, err := p.mailRemotePlanOf(ctx, site)
	if err != nil {
		return nil, err
	}
	plan, err := planView(own)
	if err != nil {
		return nil, err
	}
	answer := map[string]any{"engine": mailRemoteEngineViewOf(engine, len(used) > 0, admin), "plan": plan, "late_after_hours": int(mailRemoteLate / time.Hour)}

	var places []remoteDestination
	var boxes []mailRemoteBox
	mayManage := true
	if site == nil {
		all, err := p.serverDestinations(ctx)
		if err != nil {
			return nil, err
		}
		places = all
		if boxes, err = p.mailRemoteBoxes(ctx, admin, ``); err != nil {
			return nil, err
		}
	} else {
		if places, err = p.destinationsForSite(ctx, c, *site); err != nil {
			return nil, err
		}
		every, err := p.mailRemotePlanOf(ctx, nil)
		if err != nil {
			return nil, err
		}
		if every != nil && every.Enabled {
			if answer["every"], err = planView(every); err != nil {
				return nil, err
			}
		}
		if boxes, err = p.mailRemoteBoxes(ctx, admin, `WHERE s.domain_id = ?`, site.ID); err != nil {
			return nil, err
		}
		boxes = slices.DeleteFunc(boxes, func(box mailRemoteBox) bool { return !p.mailRemoteShown(r, *site, box.DestinationID) })
		mayManage = p.mayStartMailNights(r, site.ID)
	}
	views := []remoteDestinationView{}
	for _, d := range places {
		owner := int64(0)
		if site != nil {
			owner = site.OwnerID
		}
		view := remoteDestinationViewFor(c, d, owner)
		view.Config, view.Location, view.HostKeyFingerprint = nil, "", ""
		views = append(views, view)
	}
	answer["destinations"], answer["may_manage"] = views, mayManage
	// Mailboxes: how many there are to send, for a new schedule's question.
	here, mailboxes := ``, 0
	if site != nil {
		here = ` WHERE domain_id = ` + strconv.Itoa(site.ID)
	}
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts`+here).Scan(&mailboxes); err != nil {
		return nil, err
	}
	answer["accounts"] = mailboxes

	sent, left, late, current := []mailRemoteBox{}, []mailRemoteBox{}, 0, 0
	for _, box := range boxes {
		switch box.State {
		case "deleted", "retired", "off", "removing":
			left = append(left, box)
			continue
		case "current":
			current++
		case "problem":
			if box.Kept && box.LateSince == "" {
				current++
			}
		}
		if box.LateSince != "" {
			late++
		}
		// The administrator's page names only those that need somebody.
		if site != nil || box.State != "current" && box.State != "waiting" {
			sent = append(sent, box)
		}
	}
	answer["covered"], answer["current"], answer["late"] = len(boxes)-len(left), current, late
	if site == nil && len(sent) > mailNightProblemsShown {
		sent, answer["more"] = sent[:mailNightProblemsShown], true
	}
	if len(left) > mailRemoteLeftShown {
		left, answer["more_left"] = left[:mailRemoteLeftShown], true
	}
	answer["mailboxes"], answer["left"] = sent, left
	if doing := mailRemoteWorkNow(); site == nil && doing.Store != 0 {
		answer["working"] = map[string]any{"address": doing.Address, "work": doing.Work, "done": doing.Done, "total": doing.Total, "silent_since": doing.SilentSince}
	}
	if own == nil && mayManage && answer["every"] == nil && engine.Code != transport.MailEngineCodeUnsupported {
		if answer["asks"], err = p.mailRemoteAsks(ctx, site, places); err != nil {
			return nil, err
		}
	}
	return answer, nil
}

func (p *Panel) serverDestinations(ctx context.Context) ([]remoteDestination, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT `+remoteDestinationColumns+` FROM remote_backup_destinations WHERE owner_user_id IS NULL ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []remoteDestination
	for rows.Next() {
		d, err := scanRemoteDestination(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// mailRemoteAsks: a schedule sends the sites' backups to a place already;
// whether mail goes there too is asked once, with its size. It never starts
// by itself: the owner pays for the storage.
func (p *Panel) mailRemoteAsks(ctx context.Context, site *remoteDomain, places []remoteDestination) (*mailRemoteAsk, error) {
	where, args, boxesWhere := `enabled = 1 AND domain_id IS NULL`, []any{}, `1 = 1`
	if site != nil {
		where, args, boxesWhere = `enabled = 1 AND domain_id = ?`, []any{site.ID}, `domain_id = `+strconv.Itoa(site.ID)
	}
	policies, err := p.listPolicies(ctx, where, args...)
	if err != nil {
		return nil, err
	}
	for _, policy := range policies {
		at := slices.IndexFunc(places, func(d remoteDestination) bool { return d.ID == policy.DestinationID })
		if at < 0 {
			continue
		}
		ask := &mailRemoteAsk{DestinationID: policy.DestinationID, Destination: places[at].Name, KeepDaily: policy.KeepDaily, KeepWeekly: policy.KeepWeekly, Bytes: -1}
		rows, err := p.db.GetDB().QueryContext(ctx, `SELECT address FROM email_accounts WHERE `+boxesWhere+` ORDER BY id`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		addresses := []string{}
		for rows.Next() {
			var address string
			if err := rows.Scan(&address); err != nil {
				return nil, err
			}
			addresses = append(addresses, address)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
		if ask.Mailboxes = len(addresses); ask.Mailboxes == 0 {
			return nil, nil
		}
		if len(addresses) <= mailRemoteSizeMost {
			ask.Bytes = p.mailboxesBytes(ctx, addresses)
		}
		return ask, nil
	}
	return nil, nil
}

// mailboxesBytes is what the mail server counts for these mailboxes together;
// -1 when it does not know all of them.
func (p *Panel) mailboxesBytes(ctx context.Context, addresses []string) int64 {
	var usage transport.MailQuotaStatusResponse
	if err := p.callAgentContext(ctx, "Agent.GetMailQuotaStatus", &transport.MailQuotaStatusRequest{Emails: addresses}, &usage); err != nil || len(usage.Usages) != len(addresses) {
		return -1
	}
	sum := int64(0)
	for _, one := range usage.Usages {
		if !one.Available {
			return -1
		}
		sum += int64(one.UsedKB) << 10
	}
	return sum
}

// ----- the passphrase -----

// handleRemotePassphrase shows a place's passphrase to the person who manages
// the place, after the account's password (and its code when that is on). It
// is the only answer that carries it. Not kept by the browser, written to the
// activity log without its content.
func (p *Panel) handleRemotePassphrase(w http.ResponseWriter, r *http.Request, id int64) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, c := r.Context(), currentCaller(r)
	d, err := p.loadRemoteDestination(ctx, id)
	if err != nil || !destinationManageable(c, d) {
		writeClientError(w, http.StatusNotFound, "destination not found")
		return
	}
	var body struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	wrong := func() {
		writeCodedError(w, http.StatusForbidden, errCodePassphraseReauth, "the password or the code is not correct, so the passphrase was not shown", "")
	}
	if body.Password == "" {
		wrong()
		return
	}
	if !p.allowSensitiveAuthAttempt(r, c.ID, reauthAttemptAction) {
		writeCodedError(w, http.StatusTooManyRequests, errCodePassphraseLimited, "too many attempts; wait a few minutes, then try again", "")
		return
	}
	state, err := p.userAuthState(ctx, c.ID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	verified, err := auth.VerifyPassword(body.Password, state.passwordHash)
	if err != nil || !verified || state.totpEnabled && !auth.ValidateTOTP(state.totpSecret, strings.TrimSpace(body.Code)) {
		wrong()
		return
	}
	_, passphrase, err := p.remoteDestinationSecrets(d)
	if err != nil {
		writeServerError(w, err)
		return
	}
	p.audit(r, "backup.remote.passphrase", "remote_backup_destination", int(id))
	_ = json.NewEncoder(w).Encode(map[string]string{"passphrase": passphrase})
}

// ----- Problems now -----

// mailRemoteProblems: remote copies that are late, and what cannot pass by
// itself, one line for each reason and who acts.
func (p *Panel) mailRemoteProblems(ctx context.Context) ([]monitoringProblem, *monitoringUnknown) {
	boxes, err := p.mailRemoteBoxes(ctx, true, `WHERE `+mailRemoteCovered)
	if err != nil {
		return nil, &monitoringUnknown{Source: "mail_remote", Reason: "unreadable"}
	}
	lines := map[string]*monitoringProblem{}
	order := []string{}
	for _, box := range boxes {
		if box.State == "deleted" || box.Code == "" || box.LateSince == "" && (box.Who == "nobody" || box.Class == transport.MailNightClassUnknown) {
			continue
		}
		since := box.LateSince
		key, way := box.Code, ""
		if box.Kept {
			key, way = box.Code+":kept", "kept"
		}
		line := lines[key]
		if line == nil {
			line = &monitoringProblem{Key: "mail_remote:" + key, Kind: "mail_remote", Severity: "warning", Actor: "administrator", Reason: box.Code, Way: way, Subject: box.Address,
				Name: box.Destination, Since: since, Action: monitoringProblemAction{Kind: "open", To: "/mail-backups"}}
			lines[key] = line
			order = append(order, key)
		} else if line.Value < 3 {
			line.Subject += ", " + box.Address
		}
		if line.Since == "" || since != "" && since < line.Since {
			line.Since = since
		}
		line.Value++
	}
	problems := []monitoringProblem{}
	for _, code := range order {
		problems = append(problems, *lines[code])
	}
	return problems, nil
}

// mailRemoteHoldsDestination: mail goes to this place, or copies there are
// being removed or fetched; the place is not taken away then.
func (p *Panel) mailRemoteHoldsDestination(ctx context.Context, id int64) (bool, error) {
	plans, err := p.mailRemotePlans(ctx, `enabled = 1 AND destination_id = ?`, id)
	if err != nil || len(plans) > 0 {
		return len(plans) > 0, err
	}
	stores, err := p.mailRemoteStores(ctx, `WHERE s.destination_id = ?`, id)
	if err != nil {
		return false, err
	}
	mailRemoteHeld.Lock()
	defer mailRemoteHeld.Unlock()
	return slices.ContainsFunc(stores, func(s mailRemoteStore) bool { return s.Removing || mailRemoteHeld.stores[s.ID] }), nil
}
