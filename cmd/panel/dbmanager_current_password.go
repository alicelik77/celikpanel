package main

import (
	"context"
	"errors"
	"hash/fnv"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/transport"
)

// "Enter current password" (design docs/DBMANAGER-JOIN-DESIGN.md G.3; the
// lane of 13 December 2026).
//
// POST /api/v1/domains/{domainID}/databases/{databaseID}/users/{userID}/current-password
// {"password": "..."}
//
// A database user whose password the panel does not keep (DBM_NO_PASSWORD)
// gets it kept here: the Agent signs in to this server's own engine as the
// user with the password sent (cmd/agent/database_password_check.go) and
// signs out again, and only when the database accepted it does the panel keep
// it, sealed exactly as every other kept password. Nothing on the database
// server changes. Who may: the set-password route's own rule (the same domain
// dispatcher rule, rights and team capability, and the same resolution of
// the user, resolveDomainDatabaseUser); an API token reaches neither route.
//
// Guessing is bounded: per database user (its server and name) at most five
// refused passwords in ten minutes, after which the database is not asked
// again until the oldest leaves the window; per signed-in person (the
// operator behind a "Log in as") at most twenty passwords sent to a database
// in ten minutes. One check at a time per database user; once the Agent was
// asked, a caller who leaves ends neither the check, its turn nor its count.
// Every attempt leaves one audit row with a fixed name; the password is in no
// address, log line, audit row, error or answer.
//
// "Şu anki parolayı gir": Ajan kullanıcı olarak oturum açıp kapatır; veritabanı
// kabul ederse panel parolayı mühürlü saklar. Veritabanı sunucusunda hiçbir şey
// değişmez. Kim yapabilir: yeni parola verme rotasının kuralı. Tahmin sınırlı.

const (
	dbmCurrentPasswordUserLimit    = 5
	dbmCurrentPasswordPersonLimit  = 20
	dbmCurrentPasswordWindow       = 10 * time.Minute
	dbmCurrentPasswordStripes      = 64
	dbmCurrentPasswordAgentMethod  = "Agent.CheckDatabaseUserPasswordV1"
	errCodeDatabaseCurrentPassword = "DATABASE_CURRENT_PASSWORD_INVALID"
)

// The states of "Enter current password" (dbmanager_states.go holds their
// rows; their words are below). A privileged account and a database on
// another server use the door's own codes (DBM_PRIVILEGED_USER,
// DBM_NOT_LOCAL).
const (
	dbmCodePasswordNotAccepted  dbmCode = "DBM_PASSWORD_NOT_ACCEPTED"
	dbmCodePasswordTries        dbmCode = "DBM_PASSWORD_TRIES"
	dbmCodePasswordUnfinished   dbmCode = "DBM_PASSWORD_UPDATE_UNFINISHED"
	dbmCodePasswordNoAnswer     dbmCode = "DBM_PASSWORD_NO_ANSWER"
	dbmCodePasswordEngineDown   dbmCode = "DBM_PASSWORD_ENGINE_DOWN"
	dbmCodePasswordNotCheckable dbmCode = "DBM_PASSWORD_NOT_CHECKABLE"
	dbmCodePasswordAlreadyKept  dbmCode = "DBM_PASSWORD_ALREADY_KEPT"
	// dbmCodePasswordNameUnusable: the Agent does not use this user's or this
	// database's name in a statement or a sign-in (an imported name, for
	// one), so it checked nothing.
	dbmCodePasswordNameUnusable dbmCode = "DBM_PASSWORD_NAME_UNUSABLE"

	dbmNextEnterCurrentPassword = "enter_current_password"

	// The fixed words an audit row of a limit's refusal names (B-S2 of the
	// reviews of 13 December 2026): which limit fired.
	dbmPasswordLimitPerson = "person"
	dbmPasswordLimitUser   = "user"

	// dbmCurrentPasswordAuditedCap bounds the memory of refusals already
	// audited in the window (dbmCurrentPasswordGuard.firstRefusal).
	dbmCurrentPasswordAuditedCap = 4096
)

// requestIdentityRouteDomainDBUserCurrentPassword: guarded when the screen
// sends an identity (so a repeated request never asks the database twice);
// the stored digest leaves the password out.
var requestIdentityRouteDomainDBUserCurrentPassword = requestIdentityRoute{
	pattern: "/api/v1/domains/{id}/databases/{id}/users/{id}/current-password", timeout: 2 * time.Minute,
	optional: true, digest: requestIdentityDatabaseUserCurrentPasswordDigest,
}

func requestIdentityDatabaseUserCurrentPasswordDigest([]byte) []byte {
	return []byte("database-user-current-password")
}

// dbmCurrentPasswordCheck asks the Agent; a test replaces it.
type dbmCurrentPasswordCheck func(ctx context.Context, req transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error)

// dbmCurrentPasswordGuard holds the limits and the per-user turn.
type dbmCurrentPasswordGuard struct {
	once    sync.Once
	user    *rateLimiter
	person  *rateLimiter
	stripes []chan struct{}
	check   dbmCurrentPasswordCheck

	// audited remembers, beside the limits and bounded in size, when a
	// refusal that comes before the check (already kept, not on this server,
	// a limit, no turn) was last written to the audit for one person, user
	// and kind, so a loop of such refusals writes one row per window.
	auditedMu sync.Mutex
	audited   map[string]time.Time
}

func (g *dbmCurrentPasswordGuard) init() {
	g.once.Do(func() {
		g.user = newRateLimiter(dbmCurrentPasswordUserLimit, dbmCurrentPasswordWindow)
		g.person = newRateLimiter(dbmCurrentPasswordPersonLimit, dbmCurrentPasswordWindow)
		g.stripes = make([]chan struct{}, dbmCurrentPasswordStripes)
		for i := range g.stripes {
			g.stripes[i] = make(chan struct{}, 1)
		}
		g.audited = make(map[string]time.Time)
	})
}

// firstRefusal reports whether a refusal before the check under key (person,
// user and kind) is the first in the window, and remembers it. The memory
// holds at most dbmCurrentPasswordAuditedCap keys: rows older than the window
// leave first; when it is still full, the refusal is written and not
// remembered (an audit row is never dropped for want of memory).
func (g *dbmCurrentPasswordGuard) firstRefusal(key string, now time.Time) bool {
	g.init()
	g.auditedMu.Lock()
	defer g.auditedMu.Unlock()
	if last, ok := g.audited[key]; ok && now.Sub(last) < dbmCurrentPasswordWindow {
		return false
	}
	if _, ok := g.audited[key]; !ok && len(g.audited) >= dbmCurrentPasswordAuditedCap {
		for k, last := range g.audited {
			if now.Sub(last) >= dbmCurrentPasswordWindow {
				delete(g.audited, k)
			}
		}
		if len(g.audited) >= dbmCurrentPasswordAuditedCap {
			return true
		}
	}
	g.audited[key] = now
	return true
}

// turn waits for the one check of this database user at a time; false when
// the request ended first.
func (g *dbmCurrentPasswordGuard) turn(ctx context.Context, key string) (func(), bool) {
	g.init()
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	stripe := g.stripes[h.Sum32()%uint32(len(g.stripes))]
	select {
	case stripe <- struct{}{}:
		return func() { <-stripe }, true
	case <-ctx.Done():
		return nil, false
	}
}

// dbmCurrentPasswordWords are the states' sentences for every reader; the
// administrator's own are in dbmCurrentPasswordAdminWords. The refused
// password's are design G.3's own.
var dbmCurrentPasswordWords = map[dbmCode]languages.Words{
	dbmCodePasswordNotAccepted:  languages.In("dbm.currentPassword.passwordNotAccepted"),
	dbmCodePasswordTries:        dbmPasswordTriesWords(0),
	dbmCodePasswordUnfinished:   languages.In("dbm.currentPassword.passwordUnfinished"),
	dbmCodePasswordNoAnswer:     languages.In("dbm.currentPassword.passwordNoAnswer"),
	dbmCodePasswordEngineDown:   languages.In("dbm.currentPassword.passwordEngineDown"),
	dbmCodePasswordNotCheckable: languages.In("dbm.currentPassword.passwordNotCheckable"),
	dbmCodePasswordAlreadyKept:  languages.In("dbm.currentPassword.passwordAlreadyKept"),
	dbmCodePasswordNameUnusable: languages.In("dbm.currentPassword.passwordNameUnusable"),
}

// dbmPasswordPrivilegedWords: this window's own refusal for an account with
// rights over the whole database server (the door's DBM_PRIVILEGED_USER
// words speak of opening the tool).
var dbmPasswordPrivilegedWords = languages.In("dbm.passwordPrivileged")

// dbmCurrentPasswordAdminWords: what the administrator reads where it differs.
var dbmCurrentPasswordAdminWords = map[dbmCode]languages.Words{
	dbmCodePasswordUnfinished:   languages.In("dbm.currentPasswordAdmin.passwordUnfinished"),
	dbmCodePasswordNoAnswer:     languages.In("dbm.currentPasswordAdmin.passwordNoAnswer"),
	dbmCodePasswordEngineDown:   languages.In("dbm.currentPasswordAdmin.passwordEngineDown"),
	dbmCodePasswordNotCheckable: languages.In("dbm.currentPasswordAdmin.passwordNotCheckable"),
}

// dbmPasswordWait is the minutes to wait in words (0: "a few minutes").
func dbmPasswordWait(language string, minutes int) string {
	if minutes < 1 {
		return languages.Text(language, "dbm.passwordWait.few")
	}
	if minutes == 1 {
		return languages.Text(language, "dbm.passwordWait.minute")
	}
	return languages.Text(language, "dbm.passwordWait.minutes", "n", strconv.Itoa(minutes))
}

func dbmPasswordWaitWords(key string, minutes int) languages.Words {
	return languages.Each(func(language string) string {
		return languages.Text(language, key, "wait", dbmPasswordWait(language, minutes))
	})
}

// dbmPasswordTriesWords: the database user's limit's sentence with the
// minutes to wait (0: "a few minutes", the table's copy).
func dbmPasswordTriesWords(minutes int) languages.Words {
	return dbmPasswordWaitWords("dbm.passwordTries", minutes)
}

// dbmPasswordPersonTriesWords: the person's own limit's sentence (twenty
// passwords in ten minutes, whichever database users they were for).
func dbmPasswordPersonTriesWords(minutes int) languages.Words {
	return dbmPasswordWaitWords("dbm.passwordPersonTries", minutes)
}

func init() {
	for code, words := range dbmCurrentPasswordWords {
		dbmWords[code] = words
	}
	for code, words := range dbmCurrentPasswordAdminWords {
		dbmAdminWords[code] = words
	}
}

// dbmCurrentPasswordKept is the answer of a kept password.
type dbmCurrentPasswordKept struct {
	Kept bool `json:"kept"`
}

func (p *Panel) handleDomainDatabaseUserCurrentPassword(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	reportOperationPlan(ctx, "check", "records")
	reportOperationStep(ctx, "check")
	var request struct {
		Password string `json:"password"`
	}
	if err := decodeStrictJSON(w, r, &request); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	password := request.Password
	if password == "" || len(password) > transport.MaxCurrentPasswordBytes || strings.ContainsRune(password, 0) || !utf8.ValidString(password) {
		writeCodedError(w, http.StatusBadRequest, errCodeDatabaseCurrentPassword,
			"the password must be 1 to 1024 bytes of text; nothing was checked or kept", "")
		return
	}
	user, target, ok := p.resolveDomainDatabaseUser(w, r, domainID)
	if !ok {
		return
	}
	caller := currentCaller(r)
	reader := dbmReaderOf(caller)
	guard := &p.dbManager.currentPassword
	userKey := strconv.Itoa(user.ServerID) + ":" + user.Username
	personKey := strconv.Itoa(dbmCurrentPasswordPerson(caller))
	answerRefusal := func(status int, code dbmCode, words languages.Words) {
		state := dbmStateOf(code, reader, 0, 0)
		if words != nil {
			state.Words = words
		}
		writeDBToolsJSON(w, status, dbmRefusalBody{Error: state.Words["en"], Code: state.Code, State: &state})
	}
	// refuse answers a check's own outcome: one audit row each.
	refuse := func(status int, code dbmCode, audit string, words languages.Words) {
		p.auditCurrentPassword(r, audit, user, string(code), "")
		answerRefusal(status, code, words)
	}
	// refuseBefore answers a refusal that comes before the check (already
	// kept, not on this server, a limit, no turn) every time, and writes at
	// most one audit row per person, user and kind in the window (B-M8).
	refuseBefore := func(status int, code dbmCode, audit, limit string, words languages.Words) {
		if guard.firstRefusal(personKey+"|"+strconv.Itoa(user.ID)+"|"+string(code)+"|"+limit, time.Now()) {
			p.auditCurrentPassword(r, audit, user, string(code), limit)
		}
		answerRefusal(status, code, words)
	}
	if user.Password != "" {
		refuseBefore(http.StatusConflict, dbmCodePasswordAlreadyKept, "unchecked", "", nil)
		return
	}
	server, err := repositories.NewPostgresDatabaseServerRepository(p.db.GetDB()).GetByID(ctx, user.ServerID)
	if err != nil {
		writeClientError(w, http.StatusNotFound, "database user not found")
		return
	}
	if !databaseRecordIsOurLocalEngine(server) {
		refuseBefore(http.StatusConflict, dbmCodeNotLocal, "unchecked", "", nil)
		return
	}
	if p.secrets == nil {
		writeServerError(w, errors.New("secret storage is unavailable"))
		return
	}

	release, ok := guard.turn(ctx, userKey)
	if !ok {
		refuseBefore(http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, "unchecked", "", nil)
		return
	}
	defer release()
	// Two limits: the database user's (refused passwords) and the person's
	// own (passwords sent, whatever the user). The one with the longer wait
	// names the sentence and the audit row's limit; both are true then.
	userWait, personWait := guard.user.retryAfter(userKey), guard.person.retryAfter(personKey)
	if wait := max(userWait, personWait); wait > 0 {
		minutes := int((wait + time.Minute - 1) / time.Minute)
		w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
		if userWait >= personWait {
			refuseBefore(http.StatusTooManyRequests, dbmCodePasswordTries, "limited", dbmPasswordLimitUser, dbmPasswordTriesWords(minutes))
		} else {
			refuseBefore(http.StatusTooManyRequests, dbmCodePasswordTries, "limited", dbmPasswordLimitPerson, dbmPasswordPersonTriesWords(minutes))
		}
		return
	}
	guard.person.allow(personKey)

	// From here the check no longer depends on the caller's connection (the
	// small last round of 14 December 2026): a request without the identity
	// header runs on its connection's context, and a caller who leaves once
	// the Agent was asked must neither free this user's turn while the Agent
	// still signs in nor take the attempt out of the count. The Agent's call
	// is still bounded by its RPC policy (20 s); the turn is held until it
	// returned; its outcome is counted, audited and, when accepted, kept
	// exactly as when the caller stayed.
	ctx = context.WithoutCancel(ctx)
	engine, port := "mysql", 0
	if dbDriverTypeFor(server) == "postgresql" {
		engine, port = "postgresql", server.Port
	}
	check := guard.check
	if check == nil {
		check = p.dbmAgentCheckPassword
	}
	// Nothing in the request chooses a system account: the Agent's MariaDB
	// client always runs as the panel's own service account.
	answer, err := check(ctx, transport.CheckDatabaseUserPasswordRequest{
		User:     transport.SuspensionDatabaseUser{Engine: engine, Port: port, Username: user.Username},
		Database: target.identity.Name,
		Password: password,
	})
	switch {
	case err != nil && agentRPCMethodUnavailable(err, dbmCurrentPasswordAgentMethod):
		refuse(http.StatusConflict, dbmCodePasswordUnfinished, "unchecked", nil)
		return
	case err != nil:
		refuse(http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, "unchecked", nil)
		return
	}
	switch answer.Outcome {
	case transport.PasswordCheckAccepted:
	case transport.PasswordCheckRefused:
		guard.user.allow(userKey)
		refuse(http.StatusConflict, dbmCodePasswordNotAccepted, "refused", nil)
		return
	case transport.PasswordCheckPrivileged:
		refuse(http.StatusConflict, dbmCodePrivilegedUser, "unchecked", dbmPasswordPrivilegedWords)
		return
	case transport.PasswordCheckEngineDown:
		refuse(http.StatusConflict, dbmCodePasswordEngineDown, "unchecked", nil)
		return
	case transport.PasswordCheckNotCheckable:
		refuse(http.StatusConflict, dbmCodePasswordNotCheckable, "unchecked", nil)
		return
	case transport.PasswordCheckInvalid:
		refuse(http.StatusConflict, dbmCodePasswordNameUnusable, "unchecked", nil)
		return
	default:
		refuse(http.StatusServiceUnavailable, dbmCodePasswordNoAnswer, "unchecked", nil)
		return
	}

	// Accepted: kept sealed, only where the panel still keeps none.
	reportOperationStep(ctx, "records")
	sealed, err := p.secrets.Encrypt(password)
	if err != nil {
		writeServerError(w, err)
		return
	}
	result, err := p.db.GetDB().ExecContext(ctx, `UPDATE database_users SET password = ?, updated_at = datetime('now')
		WHERE id = ? AND (password IS NULL OR password = '')`, sealed, user.ID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		refuse(http.StatusConflict, dbmCodePasswordAlreadyKept, "unchecked", nil)
		return
	}
	p.auditCurrentPassword(r, "stored", user, "", "")
	writeDBToolsJSON(w, http.StatusOK, dbmCurrentPasswordKept{Kept: true})
}

// dbmCurrentPasswordPerson is the person a limit counts: the operator behind
// a "Log in as", otherwise the signed-in account.
func dbmCurrentPasswordPerson(caller *Caller) int {
	if caller == nil {
		return 0
	}
	if caller.ImpersonatorID > 0 {
		return caller.ImpersonatorID
	}
	return caller.ID
}

// dbmAgentCheckPassword asks this server's Agent.
func (p *Panel) dbmAgentCheckPassword(ctx context.Context, req transport.CheckDatabaseUserPasswordRequest) (transport.CheckDatabaseUserPasswordResponse, error) {
	var resp transport.CheckDatabaseUserPasswordResponse
	err := p.callAgentContext(ctx, dbmCurrentPasswordAgentMethod, &req, &resp)
	return resp, err
}

// auditCurrentPassword writes the attempt's one row: stored, refused,
// limited (with the limit that fired, "person" or "user"), or unchecked
// (every other outcome, named by its code). The details never hold the
// password.
func (p *Panel) auditCurrentPassword(r *http.Request, outcome string, user *core.DatabaseUser, code, limit string) {
	details := map[string]any{}
	if code != "" {
		details["outcome"] = code
	}
	if limit != "" {
		details["limit"] = limit
	}
	// The row is written whether or not the caller is still there
	// (recordAudit), so the owner it names is read the same way, bounded as
	// the row's own first write.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), auditDirectTimeout.get())
	defer cancel()
	if owner, ok := p.databaseSubscriptionOwner(ctx, user.SubscriptionID); ok {
		details["owner"], details["owner_id"] = owner.Username, owner.ID
	}
	switch outcome {
	case "stored":
		p.auditDetailed(r, "database_user_password_stored:"+user.Username, "database_user", user.ID, details)
	case "refused":
		p.auditDetailed(r, "database_user_password_refused:"+user.Username, "database_user", user.ID, details)
	case "limited":
		p.auditDetailed(r, "database_user_password_limited:"+user.Username, "database_user", user.ID, details)
	default:
		p.auditDetailed(r, "database_user_password_unchecked:"+user.Username, "database_user", user.ID, details)
	}
}
