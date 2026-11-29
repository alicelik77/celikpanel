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

// The sign-in proof (security lane A2, slice S1, 29 November 2026).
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
// no endpoint ever hands out the proof of an existing session.
//
// S1 checks the proof when the request carries the header: a page of this
// release or later whose proof does not belong to the cookie it sent is
// refused before anything is written, so a cookie another service planted no
// longer puts the person into another account. A request without the header
// (an older page, a command-line client) passes as before: the proof is not
// yet required (proofRequired). Sessions opened before this installation first
// ran S1 (auth.signin_proof_since) have no proof; a page that says it holds
// none ("absent") is carried for them, and they end by their own 24 hours.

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
	// without the header passes) and slice S2 (true: it is treated as
	// "absent"). Nothing else in signinProofRule changes between them.
	proofRequired = false
	// signinProofAdministratorCarry is how long, from the first start, an
	// administrator's session from before it is carried when the proof is
	// required (S2 on a direct jump from a release without the proof).
	signinProofAdministratorCarry = time.Hour

	errCodeSigninProofMissing  = "SIGNIN_PROOF_MISSING"
	errCodeSigninProofMismatch = "SIGNIN_PROOF_MISMATCH"

	signinProofMissingMessage = "This browser no longer holds the panel's sign-in key for this page: its site data was cleared, " +
		"or the panel was opened at another address or port. Sign in again; nothing on the server was changed."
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
// replace the session, "Log in as" and Return. With the cookie the response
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

// loadSigninProofSince records, once per installation, when a panel that
// hands out the sign-in proof first started, and keeps that moment. A failed
// write or read leaves it zero: no session from before it is then carried,
// and people who were signed in sign in once.
func (p *Panel) loadSigninProofSince(ctx context.Context) {
	if p == nil || p.db == nil {
		return
	}
	db := p.db.GetDB()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`,
		settingSigninProofSince, now); err != nil {
		log.Printf("[signin-proof] the first start of the sign-in proof could not be recorded (%v); sessions from before it are not carried over", err)
		return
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
}

// signinProofInput is what the rule decides on. administrator is read only
// when the rule needs it (the proof required, a session from before the first
// start, inside the hour); it only reads.
type signinProofInput struct {
	header        string
	present       bool
	expected      string
	session       auth.SessionIdentity
	since         time.Time
	now           time.Time
	apiPath       bool
	logout        bool
	administrator func() (bool, error)
}

// signinProofVerdict is the rule's answer: pass, or the refusal's code.
type signinProofVerdict struct {
	pass bool
	code string
}

// signinProofRule is the check, written once for S1 and S2 (required is
// proofRequired; S2 flips that constant and nothing here):
//  1. no header: S1 passes; S2 treats it as "absent";
//  2. the header is the session's proof: pass;
//  3. POST /api/v1/auth/logout: pass (ending a session gains nothing and
//     hands out no token; every other gate still applies);
//  4. "absent" for a session opened before the first start of the proof
//     (it cannot have one), not "Log in as", on /api/: S1 carries it (such
//     sessions end by their own 24 hours); S2 only an administrator's, and
//     only for the first hour;
//  5. otherwise refused: SIGNIN_FROM_BEFORE_UPDATE for a session from before
//     the first start, SIGNIN_PROOF_MISSING for "absent", SIGNIN_PROOF_MISMATCH
//     for any other value. A wrong value is never carried.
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
		return signinProofVerdict{pass: true}, nil
	}
	if in.logout {
		return signinProofVerdict{pass: true}, nil
	}
	before := !in.since.IsZero() && !in.session.CreatedAt.IsZero() && in.session.CreatedAt.Before(in.since)
	if value == signinProofAbsent && before && in.session.ImpersonatorID == 0 && in.apiPath {
		if !required {
			return signinProofVerdict{pass: true}, nil
		}
		if in.now.Before(in.since.Add(signinProofAdministratorCarry)) && in.administrator != nil {
			administrator, err := in.administrator()
			if err != nil {
				return signinProofVerdict{}, err
			}
			if administrator {
				return signinProofVerdict{pass: true}, nil
			}
		}
	}
	switch {
	case before:
		return signinProofVerdict{code: errCodeSigninFromBeforeUpdate}, nil
	case value == signinProofAbsent:
		return signinProofVerdict{code: errCodeSigninProofMissing}, nil
	default:
		return signinProofVerdict{code: errCodeSigninProofMismatch}, nil
	}
}

// admitSigninProof applies the rule in requireAuth, right after the session
// was read and before anything that writes (the idle step's last_seen, the
// transition's cookies) or ends a session ("Log in as" ended, idle). A refused
// request is answered 401 and writes nothing: no last_seen, no session
// deleted, no Set-Cookie (another tab's fresh sign-in must not be undone; the
// person's next sign-in replaces the cookie).
func (p *Panel) admitSigninProof(w http.ResponseWriter, r *http.Request, token string, session auth.SessionIdentity) bool {
	values := r.Header.Values(signinProofHeader)
	in := signinProofInput{
		present:  len(values) > 0,
		expected: p.signinProof(token),
		session:  session,
		since:    p.signinProofSince,
		now:      time.Now(),
		apiPath:  strings.HasPrefix(r.URL.Path, "/api/"),
		logout:   r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/logout",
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
	// The header sent more than once is never this page's own proof.
	if len(values) == 1 {
		in.header = strings.TrimSpace(values[0])
	}
	verdict, err := signinProofRule(proofRequired, in)
	if err != nil {
		writeAuthStatusUnavailable(w)
		return false
	}
	if verdict.pass {
		return true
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
	return false
}
