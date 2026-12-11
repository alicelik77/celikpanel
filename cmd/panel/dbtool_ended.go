package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"
	"time"
)

// Why a tool's window was closed (slice C1, 1 December 2026; design addendum
// Point 5 (a); lab of alpha.153, F3).
//
// Until this slice the closed window named three causes at once ("it was
// idle, the panel restarted, or it belongs to another sign-in"), mostly none
// of them true (a sign-out, "Log in as", Return). The door now says the one
// cause:
//
//   - every place that ends a tools session records why, under the hash of
//     its cookie (the same key the session had): the person's sign-out,
//     "Log in as" (the operator's own windows), Return (the windows opened
//     inside the account left), idle (the tools session's or the panel
//     session's), a newer window pushing the longest unused one out, the
//     tool removed or no longer installed, the panel session ended for any
//     other reason (password or two-step change, revoked, its 24-hour end);
//   - the record is bounded: dbToolsEndedMax entries, each forgotten after
//     dbToolsEndedLife; when full, the oldest goes first;
//   - a restart cannot be remembered in memory, so every tools cookie begins
//     with a non-secret name of the panel process that gave it (11 random
//     characters, a dot, then the 32 random bytes): a cookie of another
//     process means "the panel restarted";
//   - the cause is read by the hash of the cookie the window sent, and told
//     only to a request from the client address the tools session was bound
//     to (fix round 1 after the first review, point 5b; the record keeps a
//     hash of that address), so only the holder of that cookie there learns
//     it; the same value from elsewhere, a planted or a made-up cookie learns
//     "not known" (or "restarted" for a cookie that names another panel
//     process, made-up or not): nothing of anybody else's session.
//
// The prefix changes nothing in what a cookie admits: a tools session is
// still found only by the hash of the whole value (session), a value is at
// most 128 bytes (55 now), the jars are keyed by the panel session's hash,
// and the pass is a value of its own.
//
// Aracın penceresi neden kapandı: kapı tek nedeni söyler; neden, yalnız o
// çerezin sahibine, çerezin özetiyle okunur.

const (
	dbToolsEndedMax  = 2000
	dbToolsEndedLife = 24 * time.Hour
)

// dbToolsEnded is a record of why a tools session ended.
type dbToolsEnded struct {
	cause   dbToolsReason
	at      time.Time
	minutes int // the idle setting, for the idle words
	// client is the hash of the client address the tools session was bound
	// to (dbToolsClientKey): the cause is told only to a request from there
	// (fix round 1 after the first review, point 5b). Only the hash is kept.
	client string
	// admin: the 1925 door's window was the administrator's, who alone reads
	// the administrator's copy of its words (dbmanager_words.go); the 1924
	// door leaves it false.
	admin bool
	// subscription: the 1925 window's subscription, so the administrator's
	// copy names its real units (fix round 3, D3); the 1924 door leaves it 0.
	subscription int64
}

// dbToolsInstanceRandom names a panel process; swapped by tests.
var dbToolsInstanceRandom = func() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// instanceLocked is this process's name in tools cookies, made once.
func (s *dbToolsState) instanceLocked() (string, error) {
	if s.instance == "" {
		instance, err := dbToolsInstanceRandom()
		if err != nil {
			return "", err
		}
		s.instance = instance
	}
	return s.instance, nil
}

// endLocked ends the tools session under key (the hash of its cookie) and
// records why. Called with s.mu held.
func (s *dbToolsState) endLocked(key string, cause dbToolsReason, now time.Time, minutes int) {
	session, live := s.sessions[key]
	if !live {
		return
	}
	client := dbToolsHash("client:" + session.client)
	delete(s.sessions, key)
	s.ended = keepDBToolsEnded(s.ended, key, dbToolsEnded{cause: cause, at: now, minutes: minutes, client: client}, now)
}

// keepDBToolsEnded records ended under key in records (made when nil) and
// keeps the record bounded: dbToolsEndedMax entries, each forgotten after
// dbToolsEndedLife; when full, the oldest goes first. Shared by the database
// tools' door (1924) and the database tool's door (1925, dbmanager_door.go).
func keepDBToolsEnded(records map[string]dbToolsEnded, key string, ended dbToolsEnded, now time.Time) map[string]dbToolsEnded {
	if records == nil {
		records = map[string]dbToolsEnded{}
	}
	if len(records) >= dbToolsEndedMax {
		for old, kept := range records {
			if now.Sub(kept.at) >= dbToolsEndedLife {
				delete(records, old)
			}
		}
	}
	for len(records) >= dbToolsEndedMax {
		oldestKey, oldest := "", time.Time{}
		for old, kept := range records {
			if oldestKey == "" || kept.at.Before(oldest) {
				oldestKey, oldest = old, kept.at
			}
		}
		delete(records, oldestKey)
	}
	records[key] = ended
	return records
}

// whyEnded says why the tools session of a cookie value is not there, to a
// request from client (dbToolsClientKey): its recorded cause (with the idle
// minutes) when the request comes from the address the session was bound
// to, "restarted" for a cookie another panel process gave, otherwise "not
// known" (a holder of the cookie's value elsewhere learns nothing).
func (s *dbToolsState) whyEnded(value, client string, now time.Time) (dbToolsReason, int) {
	if value == "" || len(value) > 128 {
		return dbToolsReasonUnknown, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ended, ok := s.ended[dbToolsHash(value)]; ok && now.Sub(ended.at) < dbToolsEndedLife {
		if subtle.ConstantTimeCompare([]byte(ended.client), []byte(dbToolsHash("client:"+client))) != 1 {
			return dbToolsReasonUnknown, 0
		}
		return ended.cause, ended.minutes
	}
	instance, _, found := strings.Cut(value, ".")
	if !found || s.instance == "" || instance != s.instance {
		// A cookie from before this process: an earlier start, or a release
		// before C1 (its cookie had no process name).
		return dbToolsReasonRestarted, 0
	}
	return dbToolsReasonUnknown, 0
}
