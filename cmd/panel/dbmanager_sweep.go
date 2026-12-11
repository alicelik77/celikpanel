package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// The door's sweep (slice S2b, part C; design C.5, "the sweep that sees
// 1925"): every 30 s, and at once for the windows an immediate end names,
// each live window is checked against what the panel's database says now:
//
//  1. the window's own idle and life;
//  2. the panel session's row, by its hash (gone or expired: signed out;
//     unused past the panel's idle: idle; another account: another sign-in);
//  3. the account, rebuilt as the admission rebuilds it (readAccountIdentity),
//     and a "Log in as" whose operator may no longer act for it;
//  4. the administrators' address list, for the address recorded at enter;
//  5. the gates every admitted request passes (admitCallerGates: team member,
//     the suspension, the licence), decided by the admission refusals table;
//  6. the target function (dbManagerTarget), and the sealed password value
//     compared as stored, never decrypted (a value changed without the
//     password's own writer ends the window with the general page; only
//     that writer's immediate end says "the password was changed");
//  7. the list of databases registered with the window, read again with the
//     target's own condition (dbmDatabasesQuery): a database that left the
//     list ends the window with the general page; a list that grew ends
//     nothing (fix round 1).
//
// Its cost: one read of the session row per panel session, one account read
// per window, one target query per window and one list query per (database
// user, subscription, database server); with 50 windows open, at most about
// 200 small indexed reads every 30 seconds, never under the door's lock.
//
// "The panel cannot check right now" (a read that failed, a licence or
// sign-in state that cannot be read) is not a refusal: the window is held
// (no request of it passes, design C.5) and is checked again at the next
// sweep; it ends at its idle time if it stays held. The sweep runs only while
// the door listens and never makes a control call, so it never starts an
// instance.

// dbmVerdict is the sweep's decision for one window.
type dbmVerdict struct {
	id      string
	lastUse time.Time
	end     bool
	code    dbmCode
	minutes int
	hold    bool
	// own: the window's own idle ended it (applied only if it was not used
	// meanwhile); soon: its subscription was suspended (its instance stops
	// once nothing of it is open).
	own  bool
	soon bool
}

func dbmEndVerdict(code dbmCode, minutes int) dbmVerdict {
	return dbmVerdict{end: true, code: code, minutes: minutes}
}

// dbmSessionRow is a panel session's row as the sweep reads it.
type dbmSessionRow struct {
	found        bool
	err          error
	userID       int
	impersonator int
	expires      time.Time
	lastSeen     time.Time
}

// dbmSweepMemo keeps one sweep's reads, so windows of one sign-in or one
// account cost one read, and windows of one database user one list.
type dbmSweepMemo struct {
	sessions map[string]dbmSessionRow
	lists    map[dbmListKey]dbmListRead
}

type dbmListKey struct {
	user, subscription, server int64
}

type dbmListRead struct {
	names map[string]bool
	err   error
}

// dbmSweep checks the live windows filter matches and applies the verdicts.
func (p *Panel) dbmSweep(ctx context.Context, now time.Time, filter dbmFilter) {
	s := &p.dbManager
	var windows []dbmWindow
	dbmSendEnds(s, s.locked(func() []dbmEnd {
		ends := s.sweepLocked(now)
		for _, window := range s.windows {
			if window.live && filter.matches(window) {
				windows = append(windows, *window)
			}
		}
		return ends
	}))
	if len(windows) == 0 {
		return
	}
	memo := &dbmSweepMemo{sessions: map[string]dbmSessionRow{}, lists: map[dbmListKey]dbmListRead{}}
	verdicts := make([]dbmVerdict, 0, len(windows))
	for _, window := range windows {
		verdict := p.dbmCheckWindow(ctx, now, window, memo)
		verdict.id, verdict.lastUse = window.id, window.lastUse
		verdicts = append(verdicts, verdict)
	}
	dbmSendEnds(s, s.locked(func() []dbmEnd {
		var ends []dbmEnd
		for _, verdict := range verdicts {
			window, ok := s.windows[verdict.id]
			if !ok {
				continue
			}
			if verdict.end {
				if verdict.own && !window.lastUse.Equal(verdict.lastUse) {
					// Used since the snapshot: not idle.
					continue
				}
				if verdict.soon {
					s.subLocked(window.target.Subscription).soon = true
				}
				ends = append(ends, s.endWindowLocked(verdict.id, verdict.code, now, verdict.minutes)...)
				continue
			}
			window.held = verdict.hold
		}
		return ends
	}))
}

// dbmCheckWindow is the sweep's check of one window (the order above).
func (p *Panel) dbmCheckWindow(ctx context.Context, now time.Time, window dbmWindow, memo *dbmSweepMemo) dbmVerdict {
	access := p.panelAccess(ctx)
	idle := window.idleOr()
	if now.Sub(window.lastUse) > idle {
		verdict := dbmEndVerdict(dbmCodeIdle, int(idle/time.Minute))
		verdict.own = true
		return verdict
	}
	if !now.Before(window.lifeEnd()) {
		return dbmEndVerdict(dbmCodeSignedOut, 0)
	}
	if p.db == nil || p.users == nil {
		return dbmVerdict{hold: true}
	}
	row := memo.session(ctx, p, window.panelSessionHash)
	switch {
	case row.err != nil:
		return dbmVerdict{hold: true}
	case !row.found || !now.Before(row.expires):
		return dbmEndVerdict(dbmCodeSignedOut, 0)
	case !row.lastSeen.IsZero() && now.Sub(row.lastSeen) > access.idle:
		return dbmEndVerdict(dbmCodeIdle, access.idleMin)
	case row.userID != window.userID:
		return dbmEndVerdict(dbmCodeOtherSignin, 0)
	}
	caller, user, refusal := p.readAccountIdentity(ctx, row.userID)
	if caller == nil {
		switch refusal.status {
		case http.StatusForbidden:
			verdict := dbmEndVerdict(dbmCodeSuspended, 0)
			verdict.soon = true
			return verdict
		case http.StatusUnauthorized:
			return dbmEndVerdict(dbmCodeSignedOut, 0)
		}
		return dbmVerdict{hold: true}
	}
	if caller.ID != window.userID {
		return dbmEndVerdict(dbmCodeOtherSignin, 0)
	}
	if impersonator := row.impersonator; impersonator > 0 {
		allowed, err := p.impersonationStillAllowed(ctx, impersonator, user)
		if err != nil {
			return dbmVerdict{hold: true}
		}
		if !allowed {
			return dbmEndVerdict(dbmCodeSignedOut, 0)
		}
		caller.ImpersonatorID = impersonator
	}
	// The admission's own checks, on a request that stands for the window's
	// next one: its address as recorded at enter, the door's fixed path.
	request := (&http.Request{
		Method: http.MethodGet, URL: &url.URL{Path: dbmAdmissionPath}, Header: http.Header{},
		RemoteAddr: window.remote, Host: window.host,
	}).WithContext(ctx)
	if !p.adminSessionAddressAllowed(request, caller) {
		return dbmEndVerdict(dbmCodeAddressList, 0)
	}
	capture := &dbToolsRefusalCapture{header: http.Header{}}
	if _, ok := p.admitCallerGates(capture, request, caller); !ok {
		refused := &dbToolsRefusal{status: capture.status}
		if refused.status == 0 {
			refused.status = http.StatusForbidden
		}
		var body struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(capture.body.Bytes(), &body) == nil {
			refused.code = body.Code
		}
		code, minutes := p.dbmAdmissionCode(request, refused)
		if code == dbmCodeCheckUnavailable {
			return dbmVerdict{hold: true}
		}
		verdict := dbmEndVerdict(code, minutes)
		verdict.soon = code == dbmCodeSuspended || code == dbmCodeSubSuspended
		return verdict
	}
	target, err := p.dbManagerTarget(ctx, caller, window.target.DomainID, window.target.DatabaseID)
	if err != nil {
		var refusal *dbmSeamRefusal
		if !errors.As(err, &refusal) {
			return dbmVerdict{hold: true}
		}
		switch refusal.Code {
		case dbmRefuseNotYours:
			return dbmEndVerdict(dbmCodeDeleted, 0)
		case dbmRefuseSuspended:
			// The subscription (the target query reads its status), not the
			// account: its own words (fix round 1).
			verdict := dbmEndVerdict(dbmCodeSubSuspended, 0)
			verdict.soon = true
			return verdict
		case dbmRefuseNoPassword:
			// The stored value is gone: as any change the password's own
			// writer did not make, the general page (fix round 1).
			return dbmEndVerdict(dbmCodeOpenAgain, 0)
		}
		return dbmEndVerdict(dbmCodeOpenAgain, 0)
	}
	switch {
	case target.Subscription != window.target.Subscription || target.DatabaseUserID != window.target.DatabaseUserID:
		// The database's main user, or the subscription it belongs to, is
		// not the window's any more.
		return dbmEndVerdict(dbmCodeDeleted, 0)
	case subtle.ConstantTimeCompare([]byte(target.Sealed), []byte(window.target.Sealed)) != 1:
		// The stored value changed (compared as stored, never decrypted) by
		// something other than the password's own writer, which ends the
		// window at once with its own page (a re-seal, a raw change): the
		// general page (fix round 1).
		return dbmEndVerdict(dbmCodeOpenAgain, 0)
	case target.ServerID != window.target.ServerID || target.Engine != window.target.Engine || target.Port != window.target.Port ||
		target.Cluster != window.target.Cluster || target.Socket != window.target.Socket ||
		target.Database != window.target.Database || target.User != window.target.User:
		// Moved, or renamed: the window's registration is not this
		// database's any more.
		return dbmEndVerdict(dbmCodeOpenAgain, 0)
	}
	// The registered list (fix round 1): every database registered with the
	// window must still be on it; one more on it ends nothing.
	if len(window.databases) > 1 {
		list := memo.list(ctx, p, target)
		if list.err != nil {
			return dbmVerdict{hold: true}
		}
		for _, name := range window.databases[1:] {
			if !list.names[name] {
				return dbmEndVerdict(dbmCodeOpenAgain, 0)
			}
		}
	}
	return dbmVerdict{}
}

// list reads dbmDatabasesQuery's names for a target, once per database user,
// subscription and database server in one sweep.
func (m *dbmSweepMemo) list(ctx context.Context, p *Panel, t dbmTarget) dbmListRead {
	key := dbmListKey{user: t.DatabaseUserID, subscription: t.Subscription, server: t.ServerID}
	if read, ok := m.lists[key]; ok {
		return read
	}
	// The target's own database is not in the query's answer; the list is
	// the same for every database of this user (only the one excluded
	// differs), so it is read without excluding any.
	names, err := p.dbmOtherDatabases(ctx, dbmTarget{DatabaseUserID: t.DatabaseUserID, Subscription: t.Subscription, ServerID: t.ServerID})
	read := dbmListRead{names: map[string]bool{}, err: err}
	for _, name := range names {
		read.names[name] = true
	}
	m.lists[key] = read
	return read
}

// session reads a panel session's row by its hash (as dbtool_jar.go does).
func (m *dbmSweepMemo) session(ctx context.Context, p *Panel, hash string) dbmSessionRow {
	if row, ok := m.sessions[hash]; ok {
		return row
	}
	var row dbmSessionRow
	var expiresAt string
	var lastSeen sql.NullString
	var impersonator sql.NullInt64
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT user_id, impersonator_id, expires_at, last_seen_at FROM sessions WHERE token_hash = ?`, hash).
		Scan(&row.userID, &impersonator, &expiresAt, &lastSeen)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		row.err = err
	default:
		row.found = true
		if impersonator.Valid {
			row.impersonator = int(impersonator.Int64)
		}
		if row.expires, err = time.Parse(time.RFC3339, expiresAt); err != nil {
			row.found = false
		}
		if lastSeen.Valid {
			if at, parseErr := time.Parse(time.RFC3339, lastSeen.String); parseErr == nil {
				row.lastSeen = at
			}
		}
	}
	m.sessions[hash] = row
	return row
}
