package main

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
)

// The sign-in proof (security lane A2, slice S1, 29 November 2026; required
// since slice S2, 1 December 2026).
//
// A browser sends the panel's session cookie to every website or service on
// the panel's exact host name, whatever the port (signin_cookies.go). Such a
// service can read the cookie and can set one under the panel's name. The
// sign-in proof is a second value that only the panel's own page keeps (its
// origin's local storage: scheme, host and port) and that the page sends with
// every /api/ request in the X-CelikPanel-Session-Proof header:
//
//	proof = MAC("celikpanel-signin-proof/v1", session token)
//
// under a key derived from secret.key (internal/secrets), outside the
// database, so nothing new is stored and nothing new is backed up. The proof
// is handed out only where a session token goes into the cookie anew
// (issueSessionCookie), in a response header with Cache-Control: no-store;
// no endpoint ever hands out the proof of an existing session for the cookies
// alone. "Log in as" and Return hand out a proof only to a request that
// carried the proof of the session it came on (Return: the proof of the
// "Log in as" session, for the operator's own session back).
//
// The proof is required (proofRequired, slice S2): every cookie-authenticated
// request on the panel's port must carry the proof of the session its cookie
// names, or it is refused before anything is written; a request without the
// header counts as one that says "absent". So a cookie that another service
// read is useless alone, and a cookie it planted does not put the person into
// another account. The only request accepted without the proof is the
// sign-out (POST /api/v1/auth/logout), and it does nothing else. API tokens
// and the remote DNS machine requests are decided before the cookie and are
// not affected. The database tools' door (port 1924, dbtool_gate.go) does
// not check the proof: a navigation cannot carry a header; the one-time pass,
// minted by an /api/ request that needs the proof, stands in its place.
//
// Sessions opened before this installation first ran a panel with the proof
// (auth.signin_proof_since, written by alpha.152's first start, or by this
// release's on a direct jump) have no proof. Only an administrator's is
// carried, and only by the panel process whose own start wrote that row: the
// sessions that existed when it did (signinProofCarriedKeys, read then), for the
// first hour of that process (signinProofCarryUntil, on its monotonic clock),
// so that the update page of a direct jump reaches its end by itself;
// everyone else signs in once (SIGNIN_FROM_BEFORE_UPDATE). The carry does not
// read the wall clock. A start that finds the row already there carries
// nobody, whatever time it holds.

const (
	signinProofHeader = "X-CelikPanel-Session-Proof"
	signinProofLabel  = "celikpanel-signin-proof/v1"
	// signinProofAbsent is what a page of this release sends when it holds no
	// proof: a page that knows the proof exists, but has none for this cookie.
	signinProofAbsent = "absent"

	// settingSigninProofSince is when this installation first ran a panel
	// that hands out the sign-in proof (panel_settings, RFC 3339 UTC). Written
	// once by the first real start, never moved, never written by
	// --check-startup-readiness.
	settingSigninProofSince = "auth.signin_proof_since"

	// proofRequired is the only difference between slice S1 (false: a request
	// without the header passed) and slice S2 (true: it is treated as
	// "absent"). Nothing else in signinProofRule changes between them. S2,
	// 1 December 2026: required.
	proofRequired = true
	// signinProofAdministratorCarry is how long an administrator's session
	// from before the first start is carried when the proof is required (S2
	// on a direct jump from a release without the proof): from the moment the
	// start that wrote auth.signin_proof_since loaded it, in that process
	// only (loadSigninProofSince).
	signinProofAdministratorCarry = time.Hour

	errCodeSigninProofMissing  = "SIGNIN_PROOF_MISSING"
	errCodeSigninProofMismatch = "SIGNIN_PROOF_MISMATCH"

	signinProofMissingMessage = "This browser does not hold the panel's sign-in key for this sign-in: its site data was cleared, " +
		"the panel was opened at another address or port, or the sign-in was made by a page of an earlier panel release. " +
		"Sign in again; nothing on the server was changed."
	signinProofMismatchMessage = "The sign-in cookie this browser sent does not belong to this page's sign-in, so it was not used " +
		"and nothing was changed. Sign in again. If this keeps happening, another website or service on this host name is replacing " +
		"the panel's cookie: the server administrator should check what runs on that host name."
)

// signinProof is the proof of a session token ("" when it cannot be made).
func (p *Panel) signinProof(token string) string {
	if p == nil || p.secrets == nil || token == "" {
		return ""
	}
	return p.secrets.MAC(signinProofLabel, token)
}

// issueSessionCookie is the one place a session token goes into the session
// cookie anew: sign-in, its second step, the three two-factor changes that
// replace the session, and "Log in as" and Return through
// issueSessionCookieToSignedIn when the request carried its session's proof
// (otherwise those two set the cookie alone). With the cookie the response
// carries the session's proof, and no cache may keep it. expires zero is a
// cookie that ends with the browser session ("Log in as", Return). The
// transition's carry-over (carrySessionCookieOver) is the same session and
// never carries the proof; /auth/me never does either.
func (p *Panel) issueSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, p.sessionCookie(token, expires))
	w.Header().Set("Cache-Control", "no-store")
	if proof := p.signinProof(token); proof != "" {
		w.Header().Set(signinProofHeader, proof)
	}
}

// issueSessionCookieToSignedIn is "Log in as" and Return: a session token
// goes into the cookie for a request that is already signed in. The new
// cookie's proof goes only to a request that itself carried the proof of the
// session it came on (signinProofShown); any other request gets the cookie
// alone, so a cookie alone never collects a proof. With the proof required
// (S2) no such other request reaches "Log in as" or Return: a request without
// the session's proof is refused in requireAuth, and a carried session (from
// before the first start, let through by the rule's carry branch, with or
// without the header) is refused "Log in as" before it
// (refuseCarriedSigninProof); Return never meets it ("Log in as" sessions are
// never carried). The cookie-alone branch stays as the safe answer.
func (p *Panel) issueSessionCookieToSignedIn(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	if signinProofShown(r) {
		p.issueSessionCookie(w, token, expires)
		return
	}
	http.SetCookie(w, p.sessionCookie(token, expires))
	w.Header().Set("Cache-Control", "no-store")
}

// refuseCarriedSigninProof answers 401 SIGNIN_FROM_BEFORE_UPDATE, and true,
// for a request that the rule's carry branch let through (admission
// "carried"), however it was carried: a page that sends "absent", and, with
// the proof required, a request without the header (it counts as "absent").
// It goes by the admission, not by the header. "Log in as" calls it
// before it creates anything (no session, no cookie, no audit row of a "Log
// in as"); the carried session's own use of this request is recorded as for
// any request it makes (requireAuth). Such a session cannot be given a
// proof, and one sign-in ends this.
func refuseCarriedSigninProof(w http.ResponseWriter, r *http.Request) bool {
	if signinProofAdmissionOf(r) != signinProofCarried {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	writeCodedError(w, http.StatusUnauthorized, errCodeSigninFromBeforeUpdate, legacySigninRefusedMessage, "")
	return true
}

// signinProofAdmission is what admitSigninProof records in the request's
// context about how the proof let the request through; only admitSigninProof
// sets it.
type signinProofAdmission int

const (
	// signinProofWasShown: the header was the proof of the session the
	// request came on.
	signinProofWasShown signinProofAdmission = iota + 1
	// signinProofLogoutOnly: a logout let through only by its exemption (a
	// wrong or "absent" proof).
	signinProofLogoutOnly
	// signinProofCarried: a session from before the first start, let through
	// by the rule's carry branch (refuseCarriedSigninProof).
	signinProofCarried
)

type signinProofAdmissionKey struct{}

func signinProofAdmissionOf(r *http.Request) signinProofAdmission {
	admission, _ := r.Context().Value(signinProofAdmissionKey{}).(signinProofAdmission)
	return admission
}

// signinProofShown reports whether the request carried the proof of the
// session it came on.
func signinProofShown(r *http.Request) bool {
	return signinProofAdmissionOf(r) == signinProofWasShown
}

// signinProofLogoutExempt reports whether the request is a logout that only
// its exemption let through. That is not use of the session: the idle step
// does not record it (sessionIdleCheck), so a later gate that refuses it
// leaves the idle clock where it was.
func signinProofLogoutExempt(r *http.Request) bool {
	return signinProofAdmissionOf(r) == signinProofLogoutOnly
}

// signinProofProcessStart is a reading of this process's monotonic clock,
// taken when the package is loaded; signinProofMonotonic measures from it.
var signinProofProcessStart = time.Now()

// signinProofMonotonic is this process's monotonic clock: the time since it
// started. Setting the server's clock, back or forward, does not move it
// (time.Since compares the monotonic readings). Tests replace it.
var signinProofMonotonic = func() time.Duration { return time.Since(signinProofProcessStart) }

// loadSigninProofSince records, once per installation, when a panel that
// hands out the sign-in proof first started, and keeps that moment. A failed
// write or read leaves it zero: no session from before it is then carried,
// and people who were signed in sign in once.
//
// The carry (an administrator's session from before that moment, for one
// hour) belongs only to the process whose own start wrote the row: its
// INSERT OR IGNORE really inserted. That process reads here, once, the
// sessions that exist now (signinProofCarriedKeys; a failed read carries
// nobody), before it serves any request, and carries only those, until
// signinProofCarryUntil, fixed here once on its monotonic clock, so neither a
// restart nor the server's clock, set back or forward, extends the carry or
// adds a session to it. A start that finds the row already there (any later
// start, a restart inside that hour, a server that already ran alpha.152 or
// later) carries nobody, whatever time the row holds.
func (p *Panel) loadSigninProofSince(ctx context.Context) {
	if p == nil || p.db == nil {
		return
	}
	p.signinProofCarryUntil, p.signinProofCarriedKeys = 0, nil
	db := p.db.GetDB()
	now := time.Now().UTC().Format(time.RFC3339)
	result, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`,
		settingSigninProofSince, now)
	if err != nil {
		log.Printf("[signin-proof] the first start of the sign-in proof could not be recorded (%v); sessions from before it are not carried over", err)
		return
	}
	inserted := false
	if rows, err := result.RowsAffected(); err == nil && rows == 1 {
		inserted = true
	}
	var raw string
	if err := db.QueryRowContext(ctx, `SELECT value FROM panel_settings WHERE key = ?`, settingSigninProofSince).Scan(&raw); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("[signin-proof] the first start of the sign-in proof could not be read (%v); sessions from before it are not carried over", err)
		}
		return
	}
	since, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		log.Printf("[signin-proof] the recorded first start of the sign-in proof is not a time; sessions from before it are not carried over")
		return
	}
	p.signinProofSince = since.UTC()
	if !inserted || p.sessions == nil {
		return
	}
	existing, err := p.sessions.Keys(ctx)
	if err != nil {
		log.Printf("[signin-proof] the sessions open at the first start of the sign-in proof could not be read (%v); none is carried over", err)
		return
	}
	p.signinProofCarriedKeys = existing
	p.signinProofCarryUntil = signinProofMonotonic() + signinProofAdministratorCarry
}

// signinProofInput is what the rule decides on. clock is the process's
// monotonic clock now (signinProofMonotonic) and carryUntil the end of the
// carry on it (signinProofCarryUntil; zero: no carry). existedAtStart: the
// request's session is one of signinProofCarriedKeys. administrator is read only
// when the rule needs it (the proof required, inside the carry, a session
// that existed at the start); it only reads.
type signinProofInput struct {
	header         string
	present        bool
	expected       string
	session        auth.SessionIdentity
	since          time.Time
	clock          time.Duration
	carryUntil     time.Duration
	existedAtStart bool
	apiPath        bool
	logout         bool
	administrator  func() (bool, error)
}

// signinProofVerdict is the rule's answer: pass, or the refusal's code. A
// pass says shown when the header was the session's proof, logoutOnly when
// only the logout exemption let it through, and carried when only the carry
// branch (rule 4) did.
type signinProofVerdict struct {
	pass       bool
	code       string
	shown      bool
	logoutOnly bool
	carried    bool
}

// signinProofRule is the check, written once for S1 and S2 (required is
// proofRequired, true since S2; S2 flipped that constant and nothing here):
//  1. no header: S1 passed it; S2 treats it as "absent";
//  2. the header is the session's proof: pass;
//  3. POST /api/v1/auth/logout: pass (ending a session gains nothing and
//     hands out no token; every other gate still applies);
//  4. "absent", not "Log in as", on /api/: S1 carries a session opened
//     before the first start of the proof (it cannot have one; such sessions
//     end by their own 24 hours); S2 only an administrator's session that
//     existed when the start that wrote the first moment ran
//     (existedAtStart), and only before carryUntil (that start's first hour;
//     any other start has none). S2's carry does not read the wall clock;
//  5. otherwise refused: SIGNIN_PROOF_MISMATCH for any value other than
//     "absent" (a wrong value is never carried, whatever the session's age);
//     for "absent", SIGNIN_FROM_BEFORE_UPDATE for a session from before the
//     first start, SIGNIN_PROOF_MISSING otherwise.
//
// A failed read of the account (only in S2's hour) is an error: the caller
// answers that the sign-in status could not be checked, and writes nothing.
func signinProofRule(required bool, in signinProofInput) (signinProofVerdict, error) {
	value := in.header
	if !in.present {
		if !required {
			return signinProofVerdict{pass: true}, nil
		}
		value = signinProofAbsent
	}
	if value != signinProofAbsent && in.expected != "" && hmac.Equal([]byte(value), []byte(in.expected)) {
		return signinProofVerdict{pass: true, shown: true}, nil
	}
	if in.logout {
		return signinProofVerdict{pass: true, logoutOnly: true}, nil
	}
	before := !in.since.IsZero() && !in.session.CreatedAt.IsZero() && in.session.CreatedAt.Before(in.since)
	if value == signinProofAbsent && in.session.ImpersonatorID == 0 && in.apiPath {
		if !required && before {
			return signinProofVerdict{pass: true, carried: true}, nil
		}
		if required && in.existedAtStart && in.clock < in.carryUntil && in.administrator != nil {
			administrator, err := in.administrator()
			if err != nil {
				return signinProofVerdict{}, err
			}
			if administrator {
				return signinProofVerdict{pass: true, carried: true}, nil
			}
		}
	}
	switch {
	case value != signinProofAbsent:
		return signinProofVerdict{code: errCodeSigninProofMismatch}, nil
	case before:
		return signinProofVerdict{code: errCodeSigninFromBeforeUpdate}, nil
	default:
		return signinProofVerdict{code: errCodeSigninProofMissing}, nil
	}
}

// admitSigninProof applies the rule in requireAuth, right after the session
// was read and before anything that writes (the idle step's last_seen, the
// transition's cookies) or ends a session ("Log in as" ended, idle). A refused
// request is answered 401 and writes nothing: no last_seen, no session
// deleted, no Set-Cookie (another tab's fresh sign-in must not be undone; the
// person's next sign-in replaces the cookie). An admitted request is returned
// with how the proof let it through in its context (signinProofShown,
// signinProofLogoutExempt, refuseCarriedSigninProof); this is the only place
// that records it. required is proofRequired (requireAuth); a test passes
// true to pin S2's case without flipping the constant.
func (p *Panel) admitSigninProof(w http.ResponseWriter, r *http.Request, token string, session auth.SessionIdentity, required bool) (*http.Request, bool) {
	values := r.Header.Values(signinProofHeader)
	clock := signinProofMonotonic()
	in := signinProofInput{
		present:    len(values) > 0,
		expected:   p.signinProof(token),
		session:    session,
		since:      p.signinProofSince,
		clock:      clock,
		carryUntil: p.signinProofCarryUntil,
		apiPath:    strings.HasPrefix(r.URL.Path, "/api/"),
		logout:     r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/logout",
		administrator: func() (bool, error) {
			c, _, refusal := p.readAccountIdentity(r.Context(), session.UserID)
			if c == nil {
				if refusal.refusesIdentity() {
					return false, nil
				}
				return false, errors.New("the account could not be read")
			}
			return c.hasAccountRole(roleAdmin), nil
		},
	}
	// The set is only written before serving (loadSigninProofSince) and
	// looked at only inside the carry.
	if clock < p.signinProofCarryUntil {
		_, in.existedAtStart = p.signinProofCarriedKeys[auth.SessionKey(token)]
	}
	// The header sent more than once is never this page's own proof.
	if len(values) == 1 {
		in.header = strings.TrimSpace(values[0])
	}
	verdict, err := signinProofRule(required, in)
	if err != nil {
		writeAuthStatusUnavailable(w)
		return r, false
	}
	if verdict.pass {
		admission := signinProofAdmission(0)
		switch {
		case verdict.shown:
			admission = signinProofWasShown
		case verdict.logoutOnly:
			admission = signinProofLogoutOnly
		case verdict.carried:
			admission = signinProofCarried
		}
		if admission != 0 {
			r = r.WithContext(context.WithValue(r.Context(), signinProofAdmissionKey{}, admission))
		}
		return r, true
	}
	w.Header().Set("Cache-Control", "no-store")
	switch verdict.code {
	case errCodeSigninFromBeforeUpdate:
		writeCodedError(w, http.StatusUnauthorized, verdict.code, legacySigninRefusedMessage, "")
	case errCodeSigninProofMissing:
		writeCodedError(w, http.StatusUnauthorized, verdict.code, signinProofMissingMessage, "")
	default:
		writeCodedError(w, http.StatusUnauthorized, errCodeSigninProofMismatch, signinProofMismatchMessage, "")
	}
	return r, false
}
