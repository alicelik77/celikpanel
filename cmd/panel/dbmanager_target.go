package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The target function, the 1925 pass route and the last enter refusal
// (slice S2b, part B, 11 December 2026; design docs/DBMANAGER-JOIN-DESIGN.md
// C.1, C.3, H).
//
//   - dbManagerTarget decides the target of an Open: one query (part 1), the
//     databases right read through the existing rights code (part 2), and the
//     engine against what the Agent reported at the last Prepare. It runs when
//     the pass is made and again at enter; part C's sweep calls it too.
//   - The pass route sits under the database's route
//     (POST /api/v1/domains/{id}/databases/{id}/tool-pass): the dispatcher's
//     ownership and rights checks, then an explicit team-member refusal, the
//     door bound, the target function, the last enter refusal, the Agent's
//     DBManager.Prepare for the subscription (no instance is started here),
//     and the mint. No screen calls it in this slice.
//   - The last enter refusal per (panel session, database) is kept in memory
//     for ten minutes for the card (C.3).
//
// Nothing here decrypts a password or logs a value: the target answers the
// sealed value as stored, and only the registration decrypts it.
//
// Hedef işlevi, 1925 geçiş yolu ve son giriş reddi: hedef tek sorgu, mevcut
// hak kodu ve Ajan'ın son Prepare yanıtıyla belirlenir; parola burada açılmaz.

// dbmDomainJoin and dbmDomainCondition are the one condition that a database
// belongs to its subscription through its domain: the target query, the
// refusal's words and the registered list of databases (dbmDatabasesOf) all
// carry it (fix round 1).
const (
	dbmDomainJoin      = "JOIN domains dm                ON dm.id = d.domain_id"
	dbmDomainCondition = "dm.subscription_id = d.subscription_id"
)

// dbmTargetQuery is design C.1's one query, written for the schema as it is
// (internal/db/migrations/001_full_schema.sql:19-32, :51-62, :194-257;
// 003_authz.sql for users.parent_id; 046_postgresql_clusters.sql for
// database_servers.cluster).
const dbmTargetQuery = `
SELECT d.id, d.name, s.id, u.id, u.username, u.password, ds.id, dst.name, ds.port, ds.cluster
  FROM databases_v2 d
  JOIN subscriptions s           ON s.id = d.subscription_id
  ` + dbmDomainJoin + `
  JOIN database_servers ds       ON ds.id = d.server_id
  JOIN database_server_types dst ON dst.id = ds.type_id
  JOIN database_user_grants g    ON g.database_id = d.id
  JOIN database_users u          ON u.id = g.user_id
 WHERE d.id = ?
   AND d.domain_id = ?
   AND ` + dbmDomainCondition + `
   AND g.id = (SELECT MIN(g2.id) FROM database_user_grants g2 WHERE g2.database_id = d.id)
   AND s.status = 'active'
   AND ds.subscription_id = d.subscription_id
   AND u.subscription_id  = d.subscription_id
   AND u.server_id        = d.server_id
   AND ds.host IN ('localhost', '127.0.0.1', '::1')
   AND (   ? = 1
        OR s.owner_id = ?
        OR s.owner_id IN (SELECT id FROM users WHERE parent_id = ?))`

// dbmTargetWhyQuery only chooses the words of a refusal the one query already
// made: the same joins and the same standing condition, without the
// subscription's status and the host. It can never turn a refusal into an
// answer.
const dbmTargetWhyQuery = `
SELECT s.status, COALESCE(ds.host, '')
  FROM databases_v2 d
  JOIN subscriptions s           ON s.id = d.subscription_id
  ` + dbmDomainJoin + `
  JOIN database_servers ds       ON ds.id = d.server_id
  JOIN database_user_grants g    ON g.database_id = d.id
  JOIN database_users u          ON u.id = g.user_id
 WHERE d.id = ?
   AND d.domain_id = ?
   AND ` + dbmDomainCondition + `
   AND g.id = (SELECT MIN(g2.id) FROM database_user_grants g2 WHERE g2.database_id = d.id)
   AND ds.subscription_id = d.subscription_id
   AND u.subscription_id  = d.subscription_id
   AND u.server_id        = d.server_id
   AND (   ? = 1
        OR s.owner_id = ?
        OR s.owner_id IN (SELECT id FROM users WHERE parent_id = ?))`

// The target function's refusals (design C.7; G.3 holds their words).
const (
	dbmRefuseNotYours    = "DBM_NOT_YOURS"
	dbmRefuseSuspended   = "DBM_SUSPENDED"
	dbmRefuseNoPassword  = "DBM_NO_PASSWORD"
	dbmRefuseNotLocal    = "DBM_NOT_LOCAL"
	dbmRefuseEngineDown  = "DBM_ENGINE_DOWN"
	dbmRefuseSocket      = "DBM_ENGINE_SOCKET"
	dbmRefuseLifeShort   = "DBM_LIFE_TOO_SHORT"
	dbmRefuseOpenChanged = "DBM_OPEN_AGAIN"
)

// dbmTargetRead is parts 1 and 2 of the target function: the target and the
// person's standing on its subscription, then the databases right through
// effectiveSubscriptionRights / permissionRefusal (the code
// requireSubscriptionRight uses; never a second copy of the rights model).
func (p *Panel) dbmTargetRead(ctx context.Context, caller *Caller, domainID, databaseID int64) (dbmTarget, error) {
	notYours := &dbmSeamRefusal{Code: dbmRefuseNotYours, Status: http.StatusForbidden}
	// A team member reaches no subscription (visibleOwnerIDs), and an identity
	// that is not valid reaches nothing.
	if caller == nil || !caller.validAuthorizationIdentity() || caller.isAdditionalUser() || domainID <= 0 || databaseID <= 0 {
		return dbmTarget{}, notYours
	}
	if p.db == nil {
		return dbmTarget{}, errors.New("the panel's database is not open")
	}
	admin := 0
	if caller.hasAccountRole(roleAdmin) {
		admin = 1
	}
	var t dbmTarget
	var cluster sql.NullString
	err := p.db.GetDB().QueryRowContext(ctx, dbmTargetQuery, databaseID, domainID, admin, caller.ID, caller.ID).Scan(
		&t.DatabaseID, &t.Database, &t.Subscription, &t.DatabaseUserID, &t.User, &t.Sealed, &t.ServerID, &t.Engine, &t.Port, &cluster)
	if errors.Is(err, sql.ErrNoRows) {
		return dbmTarget{}, p.dbmTargetWhy(ctx, admin, caller.ID, domainID, databaseID)
	}
	if err != nil {
		return dbmTarget{}, err
	}
	t.DomainID, t.Cluster = domainID, cluster.String
	if admin == 0 {
		e, err := p.dbmRightsOf(ctx, t.Subscription)
		if errors.Is(err, errRightsSubscriptionMissing) {
			return dbmTarget{}, notYours
		}
		if err != nil {
			return dbmTarget{}, err
		}
		if e.permissionRefusal(rightDatabases) != "" {
			return dbmTarget{}, notYours
		}
	}
	if t.Sealed == "" {
		return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseNoPassword}
	}
	return t, nil
}

// dbmRightsMemo holds a subscription's rights for the length of one request
// (fix round 1 of S3, decision 5: the card's read computes them once per
// subscription, however many rows it lists).
type dbmRightsMemo struct {
	rights map[int64]dbmRightsRead
}

type dbmRightsRead struct {
	e   *effectiveRights
	err error
}

type dbmRightsMemoKey struct{}

// withDBMRightsMemo gives the request's context a memo of the rights.
func withDBMRightsMemo(ctx context.Context) context.Context {
	return context.WithValue(ctx, dbmRightsMemoKey{}, &dbmRightsMemo{rights: map[int64]dbmRightsRead{}})
}

// dbmRightsOf is effectiveSubscriptionRights, read once per subscription in
// a request that carries a memo (one goroutine per request: no lock).
func (p *Panel) dbmRightsOf(ctx context.Context, subscription int64) (*effectiveRights, error) {
	memo, _ := ctx.Value(dbmRightsMemoKey{}).(*dbmRightsMemo)
	if memo != nil {
		if read, ok := memo.rights[subscription]; ok {
			return read.e, read.err
		}
	}
	e, err := dbmEffectiveRights(p, ctx, subscription)
	if memo != nil {
		memo.rights[subscription] = dbmRightsRead{e: e, err: err}
	}
	return e, err
}

// dbmEffectiveRights is effectiveSubscriptionRights; swapped by tests that
// count it.
var dbmEffectiveRights = func(p *Panel, ctx context.Context, subscription int64) (*effectiveRights, error) {
	return p.effectiveSubscriptionRights(ctx, int(subscription))
}

// dbmTargetWhy names the refusal of a query that found nothing: suspended or
// expired, a host that is not this server's, otherwise not the caller's (or
// gone, or a crossing row: the same words, so nothing can be probed).
func (p *Panel) dbmTargetWhy(ctx context.Context, admin, callerID int, domainID, databaseID int64) error {
	var status, host string
	err := p.db.GetDB().QueryRowContext(ctx, dbmTargetWhyQuery, databaseID, domainID, admin, callerID, callerID).Scan(&status, &host)
	switch {
	case err != nil:
		return &dbmSeamRefusal{Code: dbmRefuseNotYours, Status: http.StatusForbidden}
	case status != "active":
		return &dbmSeamRefusal{Code: dbmRefuseSuspended}
	case host != "localhost" && host != "127.0.0.1" && host != "::1":
		return &dbmSeamRefusal{Code: dbmRefuseNotLocal}
	}
	return &dbmSeamRefusal{Code: dbmRefuseNotYours, Status: http.StatusForbidden}
}

// dbmEngineCheck is the target function's last step: the engine must be one
// the Agent reported running on this server at the last Prepare (design
// C.1): MariaDB with a socket the instance can use, or the PostgreSQL cluster
// with the recorded port (and the recorded cluster, when one is recorded),
// online.
func dbmEngineCheck(t dbmTarget, engines []transport.DBManagerEngine) (dbmTarget, error) {
	switch t.Engine {
	case "mariadb":
		for _, e := range engines {
			if e.Engine != "mariadb" {
				continue
			}
			if e.SocketProblem != "" || e.Socket == "" {
				return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseSocket}
			}
			t.Socket = e.Socket
			return t, nil
		}
	case "postgresql":
		for _, e := range engines {
			if e.Engine != "postgresql" || e.Port != t.Port || t.Port <= 0 {
				continue
			}
			if t.Cluster != "" && e.Version+"/"+e.Cluster != t.Cluster {
				continue
			}
			if e.Closed != "" {
				// Part D fix round 1: the Agent closes Open for this
				// engine's databases (DBM_NO_MAIL_BLOCK).
				return dbmTarget{}, &dbmSeamRefusal{Code: string(dbmCodeNoMailBlock)}
			}
			if !e.Online {
				return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseEngineDown}
			}
			return t, nil
		}
	}
	return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseNotLocal}
}

// dbManagerTarget is design C.1's one function, dbManagerTarget(caller,
// domainID, databaseID): parts 1 and 2, then the engine against the last
// Prepare the door holds for the subscription. Part C's sweep calls it for
// each live window.
func (p *Panel) dbManagerTarget(ctx context.Context, caller *Caller, domainID, databaseID int64) (dbmTarget, error) {
	t, err := p.dbmTargetRead(ctx, caller, domainID, databaseID)
	if err != nil {
		return dbmTarget{}, err
	}
	engines, ok := p.dbManager.lastPrepare(t.Subscription)
	if !ok {
		return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseNotLocal}
	}
	return dbmEngineCheck(t, engines)
}

// dbmPanelTarget is part B's target check at enter, installed when the door
// starts (dbmFillPartB): the target function again, for the pass's database,
// and the same main user the pass was made for.
type dbmPanelTarget struct{ p *Panel }

func (d dbmPanelTarget) CheckAtEnter(ctx context.Context, caller *Caller, pass dbmPass) (dbmTarget, error) {
	t, err := d.p.dbManagerTarget(ctx, caller, pass.domainID, pass.databaseID)
	if err != nil {
		return dbmTarget{}, err
	}
	if t.DatabaseUserID != pass.databaseUserID {
		// The database's first user changed since the pass was made.
		return dbmTarget{}, &dbmSeamRefusal{Code: dbmRefuseOpenChanged}
	}
	return t, nil
}

// ---- the Agent's Prepare, and what it reported last ----

// dbmPrepared is what the Agent reported at a subscription's last Prepare.
type dbmPrepared struct {
	engines []transport.DBManagerEngine
	// tool is the release of the tool whose program the Agent found installed
	// ("" from an Agent that does not say it).
	tool string
	at   time.Time
}

// dbManagerAgentCall calls one of the Agent's DBManager calls for a
// subscription (Prepare, State); swapped by tests.
var dbManagerAgentCall = func(p *Panel, ctx context.Context, method string, subscription int64) (transport.DBManagerResponse, error) {
	var answer transport.DBManagerResponse
	if p == nil || p.agentClient == nil {
		return answer, errors.New("the Agent is not connected")
	}
	err := p.callAgentContext(ctx, method, &transport.DBManagerRequest{Subscription: subscription}, &answer)
	return answer, err
}

// dbmPrepareDeadline bounds Prepare at the pass route and at enter's one
// retry (a first Prepare after an Agent start renders first, design D.5).
const dbmPrepareDeadline = 90 * time.Second

// dbmPrepareSubscriptionsMax bounds the subscriptions being prepared at once
// (fix round 2: the places count subscriptions, not waiting Opens); an Open
// for one more subscription is told the tool is busy getting ready for other
// accounts (DBM_BUSY_OTHERS, passing) without an Agent call.
const dbmPrepareSubscriptionsMax = 8

// dbmPrepareJoinersMax bounds the Opens that wait for one subscription's
// Prepare, the Open that started it included (fix round 2: an Open that joins
// takes no place of the eight); the next Open of that subscription is told
// the panel is already getting the tool ready for it (DBM_BUSY, passing).
const dbmPrepareJoinersMax = 8

// dbmPrepareFlight is one Prepare under way for a subscription; every Open of
// that subscription meanwhile waits for it and shares its result. waiting
// counts the Opens that wait for it (under the door's lock).
type dbmPrepareFlight struct {
	done    chan struct{}
	engines []transport.DBManagerEngine
	err     error
	waiting int
}

// dbmPrepare asks the Agent to prepare a subscription's sockets (design D.4;
// no instance is started) and keeps the engines it read. A refusal answers
// its code (a *dbmSeamRefusal); an Agent that cannot be reached, or an answer
// of unknown kind, is a *dbmUnknownResult. Fix round 1: one Prepare runs per
// subscription at a time (a second Open waits for it and shares its result);
// the panel's own call policy refusing the call on this server's system is
// its own state (DBM_PLATFORM_REFUSED). Fix round 2: at most
// dbmPrepareSubscriptionsMax subscriptions are prepared at once (an Open for
// another one gets DBM_BUSY_OTHERS), and at most dbmPrepareJoinersMax Opens
// wait for one subscription's Prepare (the next gets DBM_BUSY); both are
// passing and make no Agent call. A flight holds its place until its Prepare
// returned, even when every Open waiting for it has left.
func (p *Panel) dbmPrepare(ctx context.Context, subscription int64) ([]transport.DBManagerEngine, error) {
	s := &p.dbManager
	var flight *dbmPrepareFlight
	lead := false
	var busy dbmCode
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if flight = s.flights[subscription]; flight != nil {
			if flight.waiting >= dbmPrepareJoinersMax {
				busy, flight = dbmCodeBusy, nil
				return
			}
			flight.waiting++
			return
		}
		if len(s.flights) >= dbmPrepareSubscriptionsMax {
			busy = dbmCodeBusyOthers
			return
		}
		flight, lead = &dbmPrepareFlight{done: make(chan struct{}), waiting: 1}, true
		if s.flights == nil {
			s.flights = map[int64]*dbmPrepareFlight{}
		}
		s.flights[subscription] = flight
	}()
	if busy != "" {
		return nil, &dbmSeamRefusal{Code: string(busy), Status: http.StatusServiceUnavailable}
	}
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		flight.waiting--
	}()
	if lead {
		// The call runs on its own, so an Open that leaves does not end the
		// call the others wait for.
		s.background(func() { p.dbmPrepareRun(context.WithoutCancel(ctx), subscription, flight) })
	}
	select {
	case <-flight.done:
		return append([]transport.DBManagerEngine(nil), flight.engines...), flight.err
	case <-ctx.Done():
		return nil, &dbmUnknownResult{Code: dbmCodeStartUnknownText}
	}
}

// dbmPrepareRun is one Prepare call for a flight; whatever happens in it the
// flight ends and is forgotten.
func (p *Panel) dbmPrepareRun(ctx context.Context, subscription int64, flight *dbmPrepareFlight) {
	s := &p.dbManager
	s.beginPrepare(subscription)
	defer func() {
		s.endPrepare(subscription)
		func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.flights[subscription] == flight {
				delete(s.flights, subscription)
			}
		}()
		close(flight.done)
	}()
	flight.err = &dbmUnknownResult{Code: dbmCodeStartUnknownText}
	callCtx, cancel := context.WithTimeout(ctx, dbmPrepareDeadline)
	defer cancel()
	answer, err := dbmCalm(func() (transport.DBManagerResponse, error) {
		return dbManagerAgentCall(p, callCtx, "DBManager.Prepare", subscription)
	})
	switch {
	case dbmPlatformRefused(err):
		flight.err = &dbmSeamRefusal{Code: string(dbmCodePlatformRefused)}
		return
	case err != nil:
		return
	case !answer.OK:
		code := answer.Code
		if !transport.DBManagerCode(code) || len(code) > 64 {
			code = dbmCodeStartUnknownText
		}
		if answer.Kind == transport.DBManagerKindUnknown {
			flight.err = &dbmUnknownResult{Code: code}
			return
		}
		flight.err = &dbmSeamRefusal{Code: code}
		return
	}
	p.dbManager.keepPrepare(subscription, answer.Engines, answer.Tool, time.Now())
	flight.engines, flight.err = answer.Engines, nil
}

// dbmStartFailed reads the subscription's units after a control call that
// found no listener, a deadline or a reset (design D.4): units the Agent
// reads failed are a failed start; otherwise, or when they cannot be read,
// the start is unknown.
func (p *Panel) dbmStartFailed(ctx context.Context, subscription int64) bool {
	callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	answer, err := dbmCalm(func() (transport.DBManagerResponse, error) {
		return dbManagerAgentCall(p, callCtx, "DBManager.State", subscription)
	})
	if err != nil || !answer.OK {
		return false
	}
	for _, unit := range answer.Units {
		if unit.ActiveState == "failed" {
			return true
		}
	}
	return false
}

func (s *dbManagerState) keepPrepare(subscription int64, engines []transport.DBManagerEngine, tool string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prepared == nil {
		s.prepared = map[int64]dbmPrepared{}
	}
	s.prepared[subscription] = dbmPrepared{engines: append([]transport.DBManagerEngine(nil), engines...), tool: tool, at: now}
	// A prepared subscription's sockets listen: an instance may run from now
	// (part C's unused stop counts from here).
	sub := s.subLocked(subscription)
	sub.activity, sub.mayRun = now, true
}

// lastPrepare is what the Agent reported at the subscription's last Prepare.
func (s *dbManagerState) lastPrepare(subscription int64) ([]transport.DBManagerEngine, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok := s.prepared[subscription]
	if !ok {
		return nil, false
	}
	return append([]transport.DBManagerEngine(nil), kept.engines...), true
}

// ---- the last enter refusal, kept for the card (design C.3) ----

// dbmRefusalLife: the last enter refusal is kept ten minutes.
const dbmRefusalLife = 10 * time.Minute

// dbmRefusalsMax bounds the memory of refusals.
const dbmRefusalsMax = 4096

// dbmEnterRefusal is the last refusal of an Open at enter for one (panel
// session, database): its code and, for a privileged user, the kinds of
// right the tool named. fingerprint is a hash of what the fix changes (the
// main user, its stored password value, the engine), so a fixed cause no
// longer refuses a pass.
type dbmEnterRefusal struct {
	Code        string
	Rights      []string
	At          time.Time
	fingerprint string
}

// dbmRefusalBlocksPass: the refusals a new click cannot fix by itself; the
// pass route refuses with them until the cause is fixed or ten minutes pass.
// A refusal a new attempt may clear (a limit, a cap, a start, a slow or
// unreachable engine, an unknown result) is kept for the card only.
var dbmRefusalBlocksPass = map[string]bool{
	"DBM_PASSWORD_REFUSED":    true,
	"DBM_PRIVILEGED_USER":     true,
	"DBM_NO_PASSWORD_CHECK":   true,
	"DBM_DATABASE_NOT_LISTED": true,
	"DBM_PANEL_TOOL_DISAGREE": true,
}

type dbmRefusalKey struct {
	sessionHash string
	databaseID  int64
}

// dbmTargetFingerprint: what a fix of a kept refusal changes.
func dbmTargetFingerprint(t dbmTarget) string {
	return dbToolsHash("dbm-refusal\x00" + strconv.FormatInt(t.DatabaseUserID, 10) + "\x00" + t.Sealed + "\x00" + t.Engine +
		"\x00" + strconv.Itoa(t.Port) + "\x00" + t.Cluster)
}

func (s *dbManagerState) keepEnterRefusal(sessionHash string, databaseID int64, refusal dbmEnterRefusal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refusals == nil {
		s.refusals = map[dbmRefusalKey]dbmEnterRefusal{}
	}
	for key, kept := range s.refusals {
		if refusal.At.Sub(kept.At) >= dbmRefusalLife {
			delete(s.refusals, key)
		}
	}
	key := dbmRefusalKey{sessionHash, databaseID}
	if _, kept := s.refusals[key]; !kept && len(s.refusals) >= dbmRefusalsMax {
		// The oldest goes first.
		oldest, at := dbmRefusalKey{}, time.Time{}
		for other, kept := range s.refusals {
			if at.IsZero() || kept.At.Before(at) {
				oldest, at = other, kept.At
			}
		}
		delete(s.refusals, oldest)
	}
	refusal.Rights = append([]string(nil), refusal.Rights...)
	s.refusals[key] = refusal
}

// lastEnterRefusal is the card's read (its state route is the screens'
// slice's): the last enter refusal for this panel session and database,
// within ten minutes.
func (s *dbManagerState) lastEnterRefusal(sessionHash string, databaseID int64, now time.Time) (dbmEnterRefusal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := dbmRefusalKey{sessionHash, databaseID}
	kept, ok := s.refusals[key]
	if !ok {
		return dbmEnterRefusal{}, false
	}
	if now.Sub(kept.At) >= dbmRefusalLife {
		delete(s.refusals, key)
		return dbmEnterRefusal{}, false
	}
	kept.Rights = append([]string(nil), kept.Rights...)
	return kept, true
}

func (s *dbManagerState) clearEnterRefusal(sessionHash string, databaseID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.refusals, dbmRefusalKey{sessionHash, databaseID})
}

// dbmPassRefusal: the kept refusal that still refuses a pass for target
// (the cause not fixed, within ten minutes), or "".
func (s *dbManagerState) dbmPassRefusal(sessionHash string, t dbmTarget, now time.Time) (dbmEnterRefusal, bool) {
	kept, ok := s.lastEnterRefusal(sessionHash, t.DatabaseID, now)
	if !ok || !dbmRefusalBlocksPass[kept.Code] {
		return dbmEnterRefusal{}, false
	}
	if kept.fingerprint != dbmTargetFingerprint(t) {
		// Fixed: the user, its stored password or the engine changed.
		s.clearEnterRefusal(sessionHash, t.DatabaseID)
		return dbmEnterRefusal{}, false
	}
	return kept, true
}

// ---- the pass route (design H, C.3 step 2) ----

// dbmPassAnswer is the pass route's answer: the form's action and its one
// field, and the pass's life. The panel page builds the form in the window's
// own document (C.3 step 3); the pass never goes into an address.
type dbmPassAnswer struct {
	Action    string `json:"action"`
	Pass      string `json:"pass"`
	ExpiresIn int    `json:"expires_in"`
}

// handleDBManagerPass is POST /api/v1/domains/{id}/databases/{id}/tool-pass.
// The dispatcher has already proven the caller may act on the domain and
// that the subscription holds the databases right (rights_gate.go); the
// target function proves both again, as at enter and in the sweep.
func (p *Panel) handleDBManagerPass(w http.ResponseWriter, r *http.Request, domainID int) {
	w.Header().Set("Cache-Control", "no-store")
	caller := currentCaller(r)
	// Team members: refused here by an explicit check (design H), not only by
	// the dispatcher's deny-by-default for an unmapped kind.
	if caller == nil || caller.isAdditionalUser() {
		writeCodedError(w, http.StatusForbidden, errCodeAdditionalUserScope,
			"Team members cannot open CelikDBManager. The account's owner opens it from the panel.", "")
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := currentSessionToken(r)
	if token == "" || caller.APIToken != nil {
		writeCodedError(w, http.StatusForbidden, errCodeDBToolsBrowserOnly,
			"CelikDBManager opens in a browser signed in to the panel. Open the panel in a browser and press Open there.", "")
		return
	}
	host := dbToolsHostName(r.Host)
	if host == "" {
		writeCodedError(w, http.StatusBadRequest, errCodeDBToolsHostInvalid,
			"The panel was opened at an address CelikDBManager cannot use. Open the panel at its host name or IP address and press Open again.", "")
		return
	}
	// Slice S3 (the planner's decision 3): the page's interface language,
	// kept with the pass; the tool's pages are registered in it. Beside it
	// the panel's look (dbmanager_look.go).
	asked, ok := dbmReadPassBody(r)
	if !ok {
		writeCodedError(w, http.StatusBadRequest, errCodeDBMBadLanguage,
			`The request names a language CelikDBManager does not take: send {"language": "en"} or {"language": "tr"}, or no body.`, "")
		return
	}
	// Wherever the door is not bound (every build without the tool's screens)
	// the route refuses with the tool's "not available" code; Reason says why,
	// and the state is the listener's for this reader (slice S3).
	// No page load or poll reaches this route: it is the Open button's POST,
	// and the only other Prepare is enter's one retry (dbmControlRegistrar).
	if view := p.dbManagerListenerView(); view.State != dbmListenerListening {
		reader := dbmReaderOf(caller)
		state := p.dbmToolStateFor(r.Context(), reader, p.dbmTurning(r.Context(), time.Now()))
		body := dbmRefusalBody{Code: string(dbmCodeNotAvailable), State: state,
			Error: "CelikDBManager is not available on this server now, so it does not open. The panel says why on the database's card."}
		// Fix round 1 of S3 (decision 4): the reason is the administrator's
		// alone; every other reader reads the state for that reader.
		if reader == dbmReaderAdmin {
			body.Reason = view.Code
		}
		writeDBToolsJSON(w, http.StatusConflict, body)
		return
	}
	segments, ok := strictRouteSegments(r, "/api/v1/domains/")
	var databaseID int
	if ok && len(segments) >= 3 {
		databaseID, ok = strictPositiveID(segments[2])
	}
	if !ok || databaseID <= 0 || domainID <= 0 {
		writeClientError(w, http.StatusNotFound, "database not found")
		return
	}
	sessionHash := dbToolsHash(token)
	now := time.Now()
	// The press's limit comes before anything is read or audited (fix round
	// 1): a press over it writes nothing.
	if !p.dbManager.passLimiter().allow(sessionHash) {
		w.Header().Set("Retry-After", "60")
		writeCodedError(w, http.StatusTooManyRequests, errCodeDBToolsTooManyPasses,
			"Open was pressed too often in a short time. Wait a minute, then press Open again.", "")
		return
	}
	t, err := p.dbmTargetRead(r.Context(), caller, int64(domainID), int64(databaseID))
	if err != nil {
		p.dbmWritePassRefusal(w, r, int64(databaseID), dbmTarget{}, err)
		return
	}
	if p.dbManager.removingNow() {
		// The tool is being turned off (fix round 1): no Open starts.
		p.dbmWritePassRefusal(w, r, t.DatabaseID, t, &dbmSeamRefusal{Code: string(dbmCodeRemoving)})
		return
	}
	if kept, refused := p.dbManager.dbmPassRefusal(sessionHash, t, now); refused {
		p.dbmWritePassRefusal(w, r, t.DatabaseID, t, &dbmSeamRefusal{Code: kept.Code, Rights: kept.Rights})
		return
	}
	if p.dbManager.stopOwed(t.Subscription) {
		// The subscription's instance is being stopped (design C.5, C.7
		// DBM_STOP_PENDING): no Prepare races the stop; the panel retries
		// the stop by itself.
		p.dbmWritePassRefusal(w, r, t.DatabaseID, t, &dbmSeamRefusal{Code: string(dbmCodeStopPending)})
		return
	}
	engines, err := p.dbmPrepare(r.Context(), t.Subscription)
	if err != nil {
		p.dbmWritePassRefusal(w, r, t.DatabaseID, t, err)
		return
	}
	checked, err := dbmEngineCheck(t, engines)
	if err != nil {
		p.dbmWritePassRefusal(w, r, t.DatabaseID, t, err)
		return
	}
	t = checked
	value, err := p.dbManager.mintPass(dbmPass{
		sessionHash: sessionHash, userID: caller.ID, host: host,
		domainID: t.DomainID, databaseID: t.DatabaseID, databaseUserID: t.DatabaseUserID, subscription: t.Subscription,
		language: asked.language, look: asked.look, style: asked.style,
	}, now)
	if err != nil {
		if errors.Is(err, errDBToolsTooManyPasses) {
			w.Header().Set("Retry-After", "60")
			writeCodedError(w, http.StatusTooManyRequests, errCodeDBToolsTooManyPasses,
				"Open was pressed too often in a short time. Wait a minute, then press Open again.", "")
			return
		}
		writeServerError(w, err)
		return
	}
	writeDBToolsJSON(w, http.StatusOK, dbmPassAnswer{
		Action: dbmOriginOf(host) + dbmEnterPath, Pass: value, ExpiresIn: int(dbToolsPassLife / time.Second),
	})
}

// dbmAuditKey names a refused press for the audit's once-per-refusal rule.
type dbmAuditKey struct {
	sessionHash string
	databaseID  int64
	code        string
}

// auditDue: no record was written for this refused press within the time a
// refusal is kept; it notes the record. The memory is bounded as the
// refusals' (the oldest goes first).
func (s *dbManagerState) auditDue(key dbmAuditKey, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.audited == nil {
		s.audited = map[dbmAuditKey]time.Time{}
	}
	if at, ok := s.audited[key]; ok && now.Sub(at) < dbmRefusalLife {
		return false
	}
	oldest, oldestAt := dbmAuditKey{}, time.Time{}
	for other, at := range s.audited {
		if now.Sub(at) >= dbmRefusalLife {
			delete(s.audited, other)
			continue
		}
		if oldestAt.IsZero() || at.Before(oldestAt) {
			oldest, oldestAt = other, at
		}
	}
	if len(s.audited) >= dbmRefusalsMax {
		delete(s.audited, oldest)
	}
	s.audited[key] = now
	return true
}

// passLimiter: 20 passes a panel session in five minutes, as the 1924 door.
func (s *dbManagerState) passLimiter() *rateLimiter {
	s.passOnce.Do(func() { s.passes20 = newRateLimiter(20, 5*time.Minute) })
	return s.passes20
}

// dbmWritePassRefusal answers a refused Open at the pass route with its code
// (design C.7) and records it (design H: one audit record per Open). An
// unknown result is a 503 with Retry-After; a refusal is 409, or 403 for a
// database that is not the caller's (the words never tell which).
func (p *Panel) dbmWritePassRefusal(w http.ResponseWriter, r *http.Request, databaseID int64, t dbmTarget, err error) {
	var refusal *dbmSeamRefusal
	var unknown *dbmUnknownResult
	code, status := "", http.StatusConflict
	var rights []string
	switch {
	case errors.As(err, &refusal):
		code, rights = refusal.Code, refusal.Rights
		if refusal.Status != 0 {
			status = refusal.Status
		}
	case errors.As(err, &unknown):
		code, status = unknown.Code, http.StatusServiceUnavailable
	default:
		writeServerError(w, err)
		return
	}
	// One audit record per (panel session, database, code) within the time a
	// refusal is kept (fix round 1): pressing Open again and again for the
	// same refusal does not fill the audit.
	if p.dbManager.auditDue(dbmAuditKey{sessionHash: dbToolsHash(currentSessionToken(r)), databaseID: databaseID, code: code}, time.Now()) {
		p.dbmAuditOpen(r, databaseID, t, code)
	}
	caller := currentCaller(r)
	admin := caller != nil && caller.hasAccountRole(roleAdmin)
	// Fix round 1 of S3 (decision 4): a cause only the administrator reads is
	// DBM_NOT_AVAILABLE for everyone else (the audit keeps the cause). Fix
	// round 2 (decision 4): with one status and no Retry-After, whatever the
	// cause, so the answer's status does not tell one cause from another.
	code = string(dbmShownCode(dbmCode(code), admin))
	if !admin && dbmCode(code) == dbmCodeNotAvailable {
		status = dbmGeneralStatus
	}
	if status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", "5")
	}
	words := dbmWithoutHoles(dbmCode(code), dbmWordsOf(dbmCode(code), 0, admin, t.Subscription))
	if _, known := dbmWords[dbmCode(code)]; !known {
		words = dbmWordsFor(dbmCodeEnterRefused, 0)
	}
	// Slice S3: the state of the planner's decision 1, for this reader, so
	// the card shows it in the interface language with its fix.
	stateCode := dbmCode(code)
	if _, known := dbmWords[stateCode]; !known {
		stateCode = dbmCodeEnterRefused
	}
	state := dbmStateOf(stateCode, dbmReaderOf(caller), 0, t.Subscription)
	state.Code = code
	if stateCode == dbmCodeDatabaseNotListed {
		state = dbmNotListedState(dbmReaderOf(caller), rights)
	}
	writeDBToolsJSON(w, status, dbmRefusalBody{Error: words["en"], Code: code, Details: rights, State: &state})
}

// dbmAuditOpen is the one audit record of an Open (design H): action
// database_tool_open with the acting person and the account acted as
// (auditDetailed), details {engine, database, user, outcome}; never a
// password, binding, pass, window key or derived value.
func (p *Panel) dbmAuditOpen(r *http.Request, databaseID int64, t dbmTarget, outcome string) {
	if p.db == nil || r == nil {
		return
	}
	p.auditDetailed(r, "database_tool_open", "database", int(databaseID), map[string]any{
		"engine": t.Engine, "database": t.Database, "user": t.User, "outcome": outcome,
	})
}
