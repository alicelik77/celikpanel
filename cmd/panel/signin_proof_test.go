package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	secretstore "github.com/alicelik/celikpanel/internal/secrets"
)

// Security lane A2, slice S1 (29 November 2026): the sign-in proof is handed
// out at every new sign-in; since slice S2 (1 December 2026) every request
// signed in with the cookie must carry it (signin_proof.go). Test values
// only: no real cookie or proof appears here.

// proofFixture is the sign-in fixture with the key file's MAC and the first
// start of the proof one hour ago (so the fixture's sessions are from after it).
type proofFixture struct {
	*signinFixture
	reached string
}

func newProofFixture(t *testing.T) *proofFixture {
	t.Helper()
	base := newSigninFixture(t, time.Now().Add(-time.Hour))
	box, err := secretstore.LoadOrCreate(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	base.panel.secrets = box
	base.panel.signinProofSince = time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	f := &proofFixture{signinFixture: base}
	mux := http.NewServeMux()
	for _, path := range []string{signinTestMeRoute, sessionActivityPath, "/api/v1/auth/logout", "/api/v1/domains", "/dbtool/phpmyadmin/"} {
		path := path
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			f.reached = r.Method + " " + path
			f.seenToken = currentSessionToken(r)
			w.WriteHeader(http.StatusNoContent)
		})
	}
	f.handler = base.panel.requireAuth(mux)
	return f
}

func (f *proofFixture) send(t *testing.T, method, path, token string, proof ...string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	if token != "" {
		request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: token})
	}
	for _, value := range proof {
		request.Header.Add(signinProofHeader, value)
	}
	recorder := httptest.NewRecorder()
	f.reached = ""
	f.handler.ServeHTTP(recorder, request)
	return recorder
}

func (f *proofFixture) lastSeen(t *testing.T, token string) string {
	t.Helper()
	var value *string
	if err := f.panel.db.GetDB().QueryRow(`SELECT last_seen_at FROM sessions WHERE token_hash = ?`, tokenHash(token)).Scan(&value); err != nil {
		t.Fatalf("read last_seen_at: %v", err)
	}
	if value == nil {
		return ""
	}
	return *value
}

func (f *proofFixture) setLastSeen(t *testing.T, token string, at time.Time) {
	t.Helper()
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, at.UTC().Format(time.RFC3339), tokenHash(token)); err != nil {
		t.Fatal(err)
	}
}

// carryFromThisStart is what loadSigninProofSince leaves when this process's
// start wrote the first moment: the sessions stored now, except those named
// as opened after that start, are carried, until `left` from now on the
// process's clock (second fix round, point 1 (a)).
func (f *proofFixture) carryFromThisStart(t *testing.T, left time.Duration, openedLater ...string) {
	t.Helper()
	keys, err := f.panel.sessions.Keys(context.Background())
	if err != nil || len(keys) == 0 {
		t.Fatalf("read the sessions stored now: %d, %v", len(keys), err)
	}
	for _, token := range openedLater {
		delete(keys, auth.SessionKey(token))
	}
	f.panel.signinProofCarriedKeys = keys
	f.panel.signinProofCarryUntil = signinProofMonotonic() + left
}

// requireWroteNothing: a refusal for the proof sets no cookie and writes no
// session row.
func requireWroteNothing(t *testing.T, f *proofFixture, recorder *httptest.ResponseRecorder, token, seenBefore string) {
	t.Helper()
	if cookies := recorder.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a refusal for the proof set cookies: %q", cookies)
	}
	if f.reached != "" {
		t.Fatalf("a refusal for the proof reached the handler %s", f.reached)
	}
	if got := f.lastSeen(t, token); got != seenBefore {
		t.Fatalf("a refusal for the proof moved last_seen_at from %q to %q", seenBefore, got)
	}
	if _, err := f.panel.sessions.Validate(context.Background(), token); err != nil {
		t.Fatalf("a refusal for the proof ended the session: %v", err)
	}
	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("a refusal for the proof may be cached: %q", recorder.Header().Get("Cache-Control"))
	}
}

// Slice S2 (1 December 2026): the proof is required; this test was
// TestSigninProofIsCheckedWhenPresent, whose header-less request passed (S1).
func TestSigninProofIsRequired(t *testing.T) {
	f := newProofFixture(t)
	token := f.tokens[signinAdminID]
	proof := f.panel.signinProof(token)
	if proof == "" || proof != f.panel.secrets.MAC("celikpanel-signin-proof/v1", token) {
		t.Fatal("the proof is not MAC(\"celikpanel-signin-proof/v1\", token)")
	}

	// The right proof: the handler runs and the use is recorded as before.
	f.setLastSeen(t, token, time.Now().Add(-5*time.Minute))
	before := f.lastSeen(t, token)
	if recorder := f.send(t, http.MethodPost, sessionActivityPath, token, proof); recorder.Code != http.StatusNoContent || f.seenToken != token {
		t.Fatalf("right proof: %d %s", recorder.Code, recorder.Body.String())
	}
	if f.lastSeen(t, token) == before {
		t.Fatal("the control request did not record the use, so the no-write checks below would prove nothing")
	}

	// The cookie alone (no header), a wrong proof, "absent", the header twice,
	// another session's proof: refused with the code and nothing written. In
	// S1 the cookie alone passed; with the proof required it is "absent".
	other := f.panel.signinProof(f.tokens[signinAdmin2ID])
	for _, c := range []struct {
		name  string
		proof []string
		code  string
	}{
		{"no header", nil, errCodeSigninProofMissing},
		{"wrong", []string{strings.Repeat("0", 64)}, errCodeSigninProofMismatch},
		{"another session's", []string{other}, errCodeSigninProofMismatch},
		{"absent", []string{signinProofAbsent}, errCodeSigninProofMissing},
		{"empty", []string{""}, errCodeSigninProofMismatch},
		{"twice", []string{proof, proof}, errCodeSigninProofMismatch},
		{"upper case", []string{strings.ToUpper(proof)}, errCodeSigninProofMismatch},
	} {
		f.setLastSeen(t, token, time.Now().Add(-5*time.Minute))
		seen := f.lastSeen(t, token)
		recorder := f.send(t, http.MethodPost, sessionActivityPath, token, c.proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != c.code {
			t.Fatalf("%s: %d %s", c.name, recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, token, seen)
	}

	// An idle session with a wrong proof or the cookie alone is not ended by
	// that request (a cookie thief must not be able to end it, nor keep it
	// from going idle).
	for _, proof := range [][]string{{"absent"}, nil} {
		f.setLastSeen(t, token, time.Now().Add(-3*time.Hour))
		idle := f.lastSeen(t, token)
		recorder := f.send(t, http.MethodGet, signinTestMeRoute, token, proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninProofMissing {
			t.Fatalf("idle session, proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, token, idle)
	}
	f.setLastSeen(t, token, time.Now())

	// Logout is the one path accepted with a wrong or missing proof; GET
	// logout and every other path are not.
	for _, proof := range [][]string{{"absent"}, nil} {
		if recorder := f.send(t, http.MethodGet, "/api/v1/auth/logout", token, proof...); recorder.Code != http.StatusUnauthorized {
			t.Fatalf("GET logout with proof %q: %d", proof, recorder.Code)
		}
		for _, path := range []string{signinTestMeRoute, "/api/v1/domains", sessionActivityPath, "/dbtool/phpmyadmin/"} {
			if recorder := f.send(t, http.MethodPost, path, token, proof...); recorder.Code != http.StatusUnauthorized || f.reached != "" {
				t.Fatalf("POST %s with proof %q: %d reached %q", path, proof, recorder.Code, f.reached)
			}
		}
	}
	if recorder := f.send(t, http.MethodPost, "/api/v1/auth/logout", token, "absent"); recorder.Code != http.StatusNoContent || f.reached != "POST /api/v1/auth/logout" {
		t.Fatalf("logout with absent proof: %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder := f.send(t, http.MethodPost, "/api/v1/auth/logout", token, strings.Repeat("0", 64)); recorder.Code != http.StatusNoContent {
		t.Fatalf("logout with a wrong proof: %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder := f.send(t, http.MethodPost, "/api/v1/auth/logout", token); recorder.Code != http.StatusNoContent || f.reached != "POST /api/v1/auth/logout" {
		t.Fatalf("logout with the cookie alone: %d %s", recorder.Code, recorder.Body.String())
	}
}

// A logout let through only by the exemption (a wrong or "absent" proof) is
// not use of the session (first review, point 4): when a later gate refuses
// it, the idle clock has not moved. A logout with the right proof records the
// use as before. With the proof required (S2) a logout with the cookie alone
// is let through only by the exemption too, so it does not move the clock
// either (in S1 it did: the header-less request passed as before).
func TestSigninProofLogoutExemptionIsNotUse(t *testing.T) {
	f := newProofFixture(t)
	token := f.tokens[signinCustomerID]
	// A later gate refuses every request of this account: it is suspended.
	if _, err := f.panel.db.GetDB().Exec(`UPDATE users SET status = 'suspended' WHERE id = ?`, signinCustomerID); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		proof []string
		moves bool
	}{
		{"absent", []string{signinProofAbsent}, false},
		{"a wrong proof", []string{strings.Repeat("0", 64)}, false},
		{"the right proof", []string{f.panel.signinProof(token)}, true},
		{"no header", nil, false},
	} {
		f.setLastSeen(t, token, time.Now().Add(-5*time.Minute))
		seen := f.lastSeen(t, token)
		recorder := f.send(t, http.MethodPost, "/api/v1/auth/logout", token, c.proof...)
		if recorder.Code == http.StatusNoContent || f.reached != "" {
			t.Fatalf("logout with %s of a suspended account was not refused by the later gate: %d", c.name, recorder.Code)
		}
		if moved := f.lastSeen(t, token) != seen; moved != c.moves {
			t.Fatalf("logout with %s refused by a later gate: last_seen moved %v, want %v", c.name, moved, c.moves)
		}
	}
}

// The update's own probe (update.sh panel_http_probe) is an anonymous GET of
// the availability path and must answer 401 AUTH_REQUIRED, header or not.
func TestSigninProofAnonymousStillAuthRequired(t *testing.T) {
	f := newProofFixture(t)
	for _, proof := range [][]string{nil, {"absent"}, {strings.Repeat("0", 64)}} {
		recorder := f.send(t, http.MethodGet, panelAvailabilityPath, "", proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeAuthRequired {
			t.Fatalf("anonymous probe with %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
	}
}

func TestSigninProofLeavesAPITokensAndRemoteDNSAlone(t *testing.T) {
	tokens := newAPITokenFixture(t)
	unlimitedAPITokenGuards(tokens.panel)
	probe := &apiTokenProbe{}
	request := tokenRequest(http.MethodGet, "/api/v1/domains", tokens.minted["customer/read"])
	request.Header.Set(signinProofHeader, strings.Repeat("0", 64))
	recorder := httptest.NewRecorder()
	tokens.panel.requireAuth(probe.handler()).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent || !probe.reached {
		t.Fatalf("API token with a wrong proof header: %d %s", recorder.Code, recorder.Body.String())
	}

	f := newProofFixture(t)
	machine := httptest.NewRequest(http.MethodPost, "/api/v1/dns/remote/accept", nil)
	machine.TLS = &tls.ConnectionState{}
	machine.Header.Set(signinProofHeader, "absent")
	machine = machine.WithContext(context.WithValue(machine.Context(), remoteDNSMachineClaimKey{},
		remoteDNSMachineClaim{path: "/api/v1/dns/remote/accept", clientID: "test-client"}))
	reached := false
	recorder = httptest.NewRecorder()
	f.panel.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(recorder, machine)
	if recorder.Code != http.StatusNoContent || !reached {
		t.Fatalf("remote DNS machine request with a proof header: %d %s", recorder.Code, recorder.Body.String())
	}
}

// The transition with the proof required (slice S2; in S1 this test pinned
// "every pre-proof session is carried, with or without the header"). A
// direct jump from a release without the proof: this release's first start
// wrote auth.signin_proof_since ten minutes ago, so this process carries for
// fifty minutes more (fix round 1, point 2: the carry is the process's that
// wrote the row, signinProofCarryUntil, not "an hour after the stored time";
// second fix round, point 1: and only the sessions that existed when that
// start ran, carryFromThisStart).
func TestSigninProofTransition(t *testing.T) {
	f := newProofFixture(t)
	since := time.Now().Add(-10 * time.Minute).UTC().Truncate(time.Second)
	f.panel.signinProofSince = since
	// The second administrator's session is the one opened after that start.
	f.carryFromThisStart(t, 50*time.Minute, f.tokens[signinAdmin2ID])
	// Sessions opened before the first start of the proof have none.
	for _, id := range []int{signinAdminID, signinCustomerID} {
		f.openedAt(t, id, since.Add(-2*time.Hour))
	}
	admin, customer := f.tokens[signinAdminID], f.tokens[signinCustomerID]

	// The administrator's session from before the update is carried for the
	// first hour, from the earlier release's page (no header) and from this
	// release's page after its reload ("absent"): the update page that
	// administrator watches reaches its end by itself.
	for _, proof := range [][]string{nil, {"absent"}} {
		if recorder := f.send(t, http.MethodGet, signinTestMeRoute, admin, proof...); recorder.Code != http.StatusNoContent {
			t.Fatalf("administrator from before the update, proof %q, inside the hour: %d %s", proof, recorder.Code, recorder.Body.String())
		}
	}
	// Everyone else (reseller, customer, team member) signs in once, with the
	// reason the earlier pages already show, and nothing is written.
	for _, proof := range [][]string{nil, {"absent"}} {
		seen := f.lastSeen(t, customer)
		recorder := f.send(t, http.MethodPost, sessionActivityPath, customer, proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("customer from before the update, proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, customer, seen)
	}
	// A session opened after the first start by a page of an earlier release
	// (it holds no proof): the cookie alone is refused SIGNIN_PROOF_MISSING,
	// and so is that page's session on this release's page ("absent"); one
	// sign-in on this release's page ends it.
	fresh := f.tokens[signinAdmin2ID]
	for _, proof := range [][]string{nil, {"absent"}} {
		if recorder := f.send(t, http.MethodGet, signinTestMeRoute, fresh, proof...); recorder.Code != http.StatusUnauthorized ||
			signinErrorCode(t, recorder) != errCodeSigninProofMissing {
			t.Fatalf("session after the first start without its proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
	}
	// A wrong proof is never carried, also inside the window, and it is
	// answered as what the panel saw: a value that is not the session's proof
	// (second fix round, point 1 (b); before, SIGNIN_FROM_BEFORE_UPDATE).
	for _, wrong := range []string{f.panel.signinProof(f.tokens[signinAdmin2ID]), strings.Repeat("0", 64)} {
		seen := f.lastSeen(t, admin)
		recorder := f.send(t, http.MethodPost, sessionActivityPath, admin, wrong)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninProofMismatch {
			t.Fatalf("wrong proof on a pre-proof session: %d %s", recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, admin, seen)
	}
	// Only on /api/: a tools request is not carried.
	if recorder := f.send(t, http.MethodGet, "/dbtool/phpmyadmin/", admin, "absent"); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("pre-proof session on /dbtool/ with absent: %d", recorder.Code)
	}
	// A "Log in as" session from before is not carried.
	impersonated, err := f.panel.sessions.CreateImpersonation(context.Background(), signinCustomerID, signinAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET created_at = ? WHERE token_hash = ?`,
		since.Add(-time.Hour).Format("2006-01-02 15:04:05"), tokenHash(impersonated)); err != nil {
		t.Fatal(err)
	}
	for _, proof := range [][]string{nil, {"absent"}} {
		if recorder := f.send(t, http.MethodGet, signinTestMeRoute, impersonated, proof...); recorder.Code != http.StatusUnauthorized ||
			signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("pre-proof Log in as with proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
	}

	// After the hour the administrator signs in once too, and nothing is
	// written. (Fix round 1, point 2: the hour is over on the process's clock;
	// the stored moment is left as it was.)
	f.panel.signinProofCarryUntil = signinProofMonotonic() - time.Minute
	for _, proof := range [][]string{nil, {"absent"}} {
		seen := f.lastSeen(t, admin)
		recorder := f.send(t, http.MethodPost, sessionActivityPath, admin, proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("administrator from before the update after the hour, proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, admin, seen)
	}

	// The first start could not be recorded: nothing is carried.
	f.panel.signinProofSince = time.Time{}
	for _, proof := range [][]string{nil, {"absent"}} {
		if recorder := f.send(t, http.MethodGet, signinTestMeRoute, admin, proof...); recorder.Code != http.StatusUnauthorized ||
			signinErrorCode(t, recorder) != errCodeSigninProofMissing {
			t.Fatalf("no first start recorded, proof %q: %d %s", proof, recorder.Code, recorder.Body.String())
		}
	}
}

func TestSigninProofSinceIsWrittenOnceAndAFailureCarriesNothing(t *testing.T) {
	f := newProofFixture(t)
	f.panel.signinProofSince = time.Time{}
	f.panel.loadSigninProofSince(context.Background())
	first := f.panel.signinProofSince
	if first.IsZero() {
		t.Fatal("the first start was not recorded")
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE panel_settings SET value = ? WHERE key = ?`,
		first.Add(-time.Hour).Format(time.RFC3339), settingSigninProofSince); err != nil {
		t.Fatal(err)
	}
	f.panel.loadSigninProofSince(context.Background())
	if !f.panel.signinProofSince.Equal(first.Add(-time.Hour)) {
		t.Fatalf("a restart moved the first start: %v", f.panel.signinProofSince)
	}

	// A failed write leaves it zero (the table is gone here).
	broken := newProofFixture(t)
	broken.panel.signinProofSince = time.Time{}
	if _, err := broken.panel.db.GetDB().Exec(`DROP TABLE panel_settings`); err != nil {
		t.Fatal(err)
	}
	broken.panel.loadSigninProofSince(context.Background())
	if !broken.panel.signinProofSince.IsZero() {
		t.Fatal("a failed write left a first start")
	}

	// Only the real start writes it: the read-only start check never reaches
	// it, and main calls it after the check's return.
	readiness, err := os.ReadFile("startup_readiness.go")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(readiness, []byte("loadSigninProofSince")) || bytes.Contains(readiness, []byte("settingSigninProofSince")) {
		t.Fatal("the start check refers to the sign-in proof's first start")
	}
	mainSource, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	check := bytes.Index(mainSource, []byte("runStartupReadinessEntry(os.Args[1:]"))
	load := bytes.Index(mainSource, []byte("panel.loadSigninProofSince("))
	gate := bytes.Index(mainSource, []byte("startupGate := newPanelHTTPStartupGate("))
	if check < 0 || load < 0 || gate < 0 || !(check < load && load < gate) || bytes.Count(mainSource, []byte("loadSigninProofSince(")) != 1 {
		t.Fatalf("loadSigninProofSince must be called once, after the start check and before serving (check %d, load %d, gate %d)", check, load, gate)
	}
}

// Fix round 1, point 2 (1 December 2026): the one-hour carry belongs only to
// the panel process whose own start wrote auth.signin_proof_since (its INSERT
// OR IGNORE inserted), and it is measured on that process's monotonic clock
// (signinProofMonotonic, the test seam): a start that finds the row carries
// nobody, whatever time the row holds; a restart inside the hour ends the
// carry; the carry ends an hour after the start that wrote the row; the
// server's clock set back does not extend it.
func TestSigninProofCarryBelongsToTheStartThatWroteTheRow(t *testing.T) {
	if !strings.Contains(signinProofProcessStart.String(), " m=") {
		t.Fatal("the process's clock has no monotonic reading, so setting the server's clock would move the carry")
	}
	clock := time.Duration(0)
	previous := signinProofMonotonic
	signinProofMonotonic = func() time.Duration { return clock }
	t.Cleanup(func() { signinProofMonotonic = previous })

	f := newProofFixture(t)
	admin := f.tokens[signinAdminID]
	carried := func(t *testing.T, step string) bool {
		t.Helper()
		recorder := f.send(t, http.MethodGet, signinTestMeRoute, admin)
		if recorder.Code == http.StatusNoContent {
			return true
		}
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("%s: %d %s", step, recorder.Code, recorder.Body.String())
		}
		return false
	}
	writeRow := func(at time.Time) {
		t.Helper()
		if _, err := f.panel.db.GetDB().Exec(`INSERT OR REPLACE INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)`,
			settingSigninProofSince, at.UTC().Format(time.RFC3339)); err != nil {
			t.Fatal(err)
		}
	}

	// A start that finds the row, written a minute ago (a server that already
	// ran a release with the proof, or a restart): no carry, the
	// administrator's session from before it signs in once.
	written := time.Now().Add(-time.Minute).UTC().Truncate(time.Second)
	writeRow(written)
	clock = 10 * time.Minute
	f.panel.loadSigninProofSince(context.Background())
	if !f.panel.signinProofSince.Equal(written) || f.panel.signinProofCarryUntil != 0 {
		t.Fatalf("a start that found the row: since %v, carry until %v", f.panel.signinProofSince, f.panel.signinProofCarryUntil)
	}
	f.openedAt(t, signinAdminID, written.Add(-time.Hour))
	if carried(t, "a start that found the row") {
		t.Fatal("a start that found the row (written a minute ago) carried an administrator's session from before it")
	}

	// The start that writes the row carries for its first hour, not after.
	if _, err := f.panel.db.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingSigninProofSince); err != nil {
		t.Fatal(err)
	}
	f.panel.loadSigninProofSince(context.Background())
	if f.panel.signinProofSince.IsZero() || f.panel.signinProofCarryUntil != clock+signinProofAdministratorCarry {
		t.Fatalf("the start that wrote the row: since %v, carry until %v", f.panel.signinProofSince, f.panel.signinProofCarryUntil)
	}
	f.openedAt(t, signinAdminID, f.panel.signinProofSince.Add(-time.Hour))
	clock += 59 * time.Minute
	if !carried(t, "inside the hour") {
		t.Fatal("the start that wrote the row did not carry the administrator inside its hour")
	}
	clock += time.Minute
	if carried(t, "after the hour") {
		t.Fatal("the carry outlived its hour")
	}

	// The server's clock set back after that start: the stored moment now
	// looks a minute old, but the process's clock says the hour is over.
	f.panel.signinProofSince = time.Now().Add(-time.Minute).UTC().Truncate(time.Second)
	f.openedAt(t, signinAdminID, f.panel.signinProofSince.Add(-time.Hour))
	if carried(t, "the server's clock set back") {
		t.Fatal("setting the server's clock back extended the carry")
	}

	// A restart inside the hour: the new start finds the row and carries
	// nobody (the administrator signs in once).
	clock = 0
	if _, err := f.panel.db.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingSigninProofSince); err != nil {
		t.Fatal(err)
	}
	f.panel.loadSigninProofSince(context.Background())
	f.openedAt(t, signinAdminID, f.panel.signinProofSince.Add(-time.Hour))
	if !carried(t, "the first start") {
		t.Fatal("the start that wrote the row did not carry")
	}
	clock = 5 * time.Minute
	f.panel.loadSigninProofSince(context.Background())
	if f.panel.signinProofCarryUntil != 0 || carried(t, "a restart inside the hour") {
		t.Fatal("a restart inside the hour carried on")
	}
}

// Second fix round, point 1 (a) (1 December 2026): the carry is exactly the
// sessions that existed when the start that wrote the first moment ran, not
// "a session whose created_at is before the stored moment". The server's
// clock was ahead when that start wrote the moment and was set right
// afterwards: a session opened after that start then reads as older than
// the moment. Inside the hour of the inserting process, such a session of an
// administrator with the cookie alone (or "absent") is refused and writes
// nothing; the session that existed at that start is carried as before. A
// failed read of the sessions at that start carries nobody.
func TestSigninProofCarryIsTheSessionsThatExistedAtTheStart(t *testing.T) {
	clock := time.Duration(0)
	previous := signinProofMonotonic
	signinProofMonotonic = func() time.Duration { return clock }
	t.Cleanup(func() { signinProofMonotonic = previous })

	f := newProofFixture(t)
	if _, err := f.panel.db.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingSigninProofSince); err != nil {
		t.Fatal(err)
	}
	f.panel.loadSigninProofSince(context.Background())
	if f.panel.signinProofCarryUntil != signinProofAdministratorCarry || len(f.panel.signinProofCarriedKeys) == 0 {
		t.Fatalf("the start that wrote the row: carry until %v, %d sessions", f.panel.signinProofCarryUntil, len(f.panel.signinProofCarriedKeys))
	}
	since := f.panel.signinProofSince
	existed := f.tokens[signinAdminID]
	f.openedAt(t, signinAdminID, since.Add(-2*time.Hour))
	later, err := f.panel.sessions.Create(context.Background(), signinAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET created_at = ? WHERE token_hash = ?`,
		since.Add(-time.Hour).Format("2006-01-02 15:04:05"), tokenHash(later)); err != nil {
		t.Fatal(err)
	}
	clock = 10 * time.Minute
	for _, proof := range [][]string{nil, {signinProofAbsent}} {
		seen := f.lastSeen(t, later)
		recorder := f.send(t, http.MethodPost, sessionActivityPath, later, proof...)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("an administrator's session opened after the start, read as older, proof %q, inside the hour: %d", proof, recorder.Code)
		}
		requireWroteNothing(t, f, recorder, later, seen)
		if recorder := f.send(t, http.MethodGet, signinTestMeRoute, existed, proof...); recorder.Code != http.StatusNoContent {
			t.Fatalf("the administrator's session that existed at the start, proof %q, inside the hour: %d", proof, recorder.Code)
		}
	}
	// Control: the session opened later works with its own proof.
	if recorder := f.send(t, http.MethodGet, signinTestMeRoute, later, f.panel.signinProof(later)); recorder.Code != http.StatusNoContent {
		t.Fatalf("control: the later session with its proof: %d", recorder.Code)
	}

	// The sessions cannot be read at the start that writes the row: nobody is
	// carried.
	broken := newProofFixture(t)
	db := broken.panel.db.GetDB()
	if _, err := db.Exec(`DELETE FROM panel_settings WHERE key = ?`, settingSigninProofSince); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ALTER TABLE sessions RENAME TO sessions_away`); err != nil {
		t.Fatal(err)
	}
	broken.panel.loadSigninProofSince(context.Background())
	if _, err := db.Exec(`ALTER TABLE sessions_away RENAME TO sessions`); err != nil {
		t.Fatal(err)
	}
	if broken.panel.signinProofSince.IsZero() || broken.panel.signinProofCarryUntil != 0 || broken.panel.signinProofCarriedKeys != nil {
		t.Fatalf("a failed read of the sessions: since zero %v, carry until %v, %d sessions",
			broken.panel.signinProofSince.IsZero(), broken.panel.signinProofCarryUntil, len(broken.panel.signinProofCarriedKeys))
	}
	broken.openedAt(t, signinAdminID, broken.panel.signinProofSince.Add(-2*time.Hour))
	if recorder := broken.send(t, http.MethodGet, signinTestMeRoute, broken.tokens[signinAdminID]); recorder.Code != http.StatusUnauthorized ||
		signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
		t.Fatalf("a failed read of the sessions carried the administrator: %d", recorder.Code)
	}
}

// The rule is one function for S1 and S2: S2 flips proofRequired, nothing else.
func TestSigninProofRuleForBothSlices(t *testing.T) {
	if !proofRequired {
		t.Fatal("S2 ships with the proof required")
	}
	since := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	expected := strings.Repeat("e", 64)
	old := auth.SessionIdentity{CreatedAt: since.Add(-time.Hour)}
	fresh := auth.SessionIdentity{CreatedAt: since.Add(time.Minute)}
	logInAs := auth.SessionIdentity{CreatedAt: since.Add(-time.Hour), ImpersonatorID: 7}
	role := func(administrator bool, err error) func() (bool, error) {
		return func() (bool, error) { return administrator, err }
	}
	readFailed := errors.New("read failed")
	// carried: only the carry branch let it through (refuseCarriedSigninProof
	// goes by it). In S1 a request without the header is never carried.
	type want struct {
		pass    bool
		code    string
		err     bool
		carried bool
	}
	for _, c := range []struct {
		name   string
		in     signinProofInput
		s1, s2 want
	}{
		{"right proof", signinProofInput{header: expected, present: true, session: fresh}, want{pass: true}, want{pass: true}},
		{"no header", signinProofInput{session: fresh}, want{pass: true}, want{code: errCodeSigninProofMissing}},
		{"absent", signinProofInput{header: "absent", present: true, session: fresh}, want{code: errCodeSigninProofMissing}, want{code: errCodeSigninProofMissing}},
		{"wrong", signinProofInput{header: "x", present: true, session: fresh}, want{code: errCodeSigninProofMismatch}, want{code: errCodeSigninProofMismatch}},
		{"logout absent", signinProofInput{header: "absent", present: true, session: fresh, logout: true}, want{pass: true}, want{pass: true}},
		{"logout no header", signinProofInput{session: fresh, logout: true}, want{pass: true}, want{pass: true}},
		// Fix round 1, point 2: "in the hour" is on the process's clock, before
		// the carryUntil of the start that wrote the first moment (an hour after
		// it loaded); a start that found the row has carryUntil zero.
		{"old admin absent in the hour", signinProofInput{header: "absent", present: true, session: old, clock: 30 * time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{pass: true, carried: true}, want{pass: true, carried: true}},
		{"old admin no header in the hour", signinProofInput{session: old, clock: 30 * time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{pass: true}, want{pass: true, carried: true}},
		{"old admin absent after the hour", signinProofInput{header: "absent", present: true, session: old, clock: 2 * time.Hour, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{pass: true, carried: true}, want{code: errCodeSigninFromBeforeUpdate}},
		{"old admin absent, a start that found the row", signinProofInput{header: "absent", present: true, session: old, clock: time.Minute, administrator: role(true, nil)}, want{pass: true, carried: true}, want{code: errCodeSigninFromBeforeUpdate}},
		{"old customer absent in the hour", signinProofInput{header: "absent", present: true, session: old, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(false, nil)}, want{pass: true, carried: true}, want{code: errCodeSigninFromBeforeUpdate}},
		{"old admin, account unreadable", signinProofInput{header: "absent", present: true, session: old, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(false, readFailed)}, want{pass: true, carried: true}, want{err: true}},
		// Second fix round, point 1 (b): a value other than "absent" is answered
		// MISMATCH whatever the session's age (it was SIGNIN_FROM_BEFORE_UPDATE
		// for a session from before), and never carried.
		{"old wrong proof in the hour", signinProofInput{header: "x", present: true, session: old, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{code: errCodeSigninProofMismatch}, want{code: errCodeSigninProofMismatch}},
		{"old proof-form wrong value", signinProofInput{header: strings.Repeat("0", 64), present: true, session: old, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{code: errCodeSigninProofMismatch}, want{code: errCodeSigninProofMismatch}},
		{"old Log in as absent", signinProofInput{header: "absent", present: true, session: logInAs, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{code: errCodeSigninFromBeforeUpdate}, want{code: errCodeSigninFromBeforeUpdate}},
		// Second fix round, point 1 (a): S2 carries exactly the sessions that
		// existed at the start that wrote the first moment, not by the wall
		// clock. One opened after that start whose created_at reads earlier
		// than the stored moment (the clock was set back) is not carried; one
		// that existed then is carried whatever its created_at reads.
		{"old admin absent in the hour, opened after the start", signinProofInput{header: "absent", present: true, session: old, clock: time.Minute, carryUntil: time.Hour, administrator: role(true, nil)}, want{pass: true, carried: true}, want{code: errCodeSigninFromBeforeUpdate}},
		{"old admin no header in the hour, opened after the start", signinProofInput{session: old, clock: time.Minute, carryUntil: time.Hour, administrator: role(true, nil)}, want{pass: true}, want{code: errCodeSigninFromBeforeUpdate}},
		{"admin at the start with a later created_at, absent in the hour", signinProofInput{header: "absent", present: true, session: fresh, clock: time.Minute, carryUntil: time.Hour, existedAtStart: true, administrator: role(true, nil)}, want{code: errCodeSigninProofMissing}, want{pass: true, carried: true}},
	} {
		for slice, w := range map[bool]want{false: c.s1, true: c.s2} {
			in := c.in
			in.expected, in.since, in.apiPath = expected, since, true
			verdict, err := signinProofRule(slice, in)
			if (err != nil) != w.err || verdict.pass != w.pass || verdict.code != w.code || verdict.carried != w.carried {
				t.Fatalf("%s (required=%v): got %+v, %v; want %+v", c.name, slice, verdict, err, w)
			}
		}
	}
}

// signinProofPageForm is the only form of proof the panel's page accepts and
// stores: FORM in web/src/auth/sessionProof.ts. A proof of another form is
// dropped by the page, which then sends "absent" and is refused. The web test
// (web/tests/session-proof.test.mjs) reads this line and compares it with
// FORM, so the two cannot drift apart silently.
const signinProofPageForm = `^[0-9a-f]{64}$`

// requirePageForm: the proof has the form the page stores.
func requirePageForm(t *testing.T, site, proof string) {
	t.Helper()
	if !regexp.MustCompile(signinProofPageForm).MatchString(proof) {
		t.Fatalf("%s: the proof does not have the form the page accepts (%s), so the page would drop it", site, signinProofPageForm)
	}
}

// Every proof the server makes has the page's form (first review, point 2);
// issuedProof checks the same for every site that hands one out.
func TestSigninProofHasThePagesForm(t *testing.T) {
	f := newProofFixture(t)
	for id, token := range f.tokens {
		requirePageForm(t, "session "+strconv.Itoa(id), f.panel.signinProof(token))
	}
	for i := 0; i < 64; i++ {
		token, err := f.panel.sessions.Create(context.Background(), signinCustomerID)
		if err != nil {
			t.Fatal(err)
		}
		requirePageForm(t, "a new session", f.panel.signinProof(token))
	}
}

// issuedProof: the answer sets the session cookie under name with a value and
// carries exactly that session's proof, uncached, in the page's form.
func issuedProof(t *testing.T, p *Panel, site string, recorder *httptest.ResponseRecorder, name string) string {
	t.Helper()
	var token string
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == name && cookie.Value != "" {
			token = cookie.Value
		}
	}
	if token == "" {
		t.Fatalf("%s: no session cookie (status %d %s)", site, recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Values(signinProofHeader); len(got) != 1 || got[0] != p.signinProof(token) {
		t.Fatalf("%s: the proof header is not the new session's proof", site)
	}
	requirePageForm(t, site, recorder.Header().Get(signinProofHeader))
	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%s: Cache-Control = %q", site, recorder.Header().Get("Cache-Control"))
	}
	if strings.Contains(recorder.Body.String(), p.signinProof(token)) {
		t.Fatalf("%s: the proof is in the body", site)
	}
	return token
}

// Every site that puts a new session token in the cookie hands out its proof:
// sign-in, its second step, the three two-factor changes, "Log in as" and
// Return; and the proof is never written to the log.
func TestSigninProofIsIssuedAtEverySite(t *testing.T) {
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	issued := map[string]string{}

	// Sign-in, the second step, the two-factor setup, enable and disable.
	isolatePendingLogins(t)
	panel, database, user := newTOTPSecurityPanel(t)
	login := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		panel.handleLogin(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"username":"totp-user","password":"Correct horse battery staple"}`)))
		return recorder
	}
	issued["sign-in"] = issuedProof(t, panel, "sign-in", login(), sessionCookieName)
	post := func(path, body string, handler func(http.ResponseWriter, *http.Request, int)) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler(recorder, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)), user.ID)
		return recorder
	}
	setup := post("/api/v1/auth/2fa/setup", `{"password":"Correct horse battery staple"}`, panel.handle2FASetup)
	issued["two-factor setup"] = issuedProof(t, panel, "two-factor setup", setup, sessionCookieName)
	var secret struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(setup.Body.Bytes(), &secret); err != nil || secret.Secret == "" {
		t.Fatalf("setup secret: %v", err)
	}
	enable := post("/api/v1/auth/2fa/enable", `{"password":"Correct horse battery staple","code":"`+totpCodeForSecurityTest(t, secret.Secret)+`"}`, panel.handle2FAEnable)
	issued["two-factor enable"] = issuedProof(t, panel, "two-factor enable", enable, sessionCookieName)
	pending := login()
	var step struct {
		PendingToken string `json:"pending_token"`
	}
	if err := json.Unmarshal(pending.Body.Bytes(), &step); err != nil || step.PendingToken == "" {
		t.Fatalf("pending sign-in: %v %s", err, pending.Body.String())
	}
	if pending.Header().Get(signinProofHeader) != "" {
		t.Fatal("the first step of a two-factor sign-in (no session) carries a proof")
	}
	issued["sign-in second step"] = issuedProof(t, panel, "sign-in second step",
		completePendingTOTPForSecurityTest(panel, step.PendingToken, totpCodeForSecurityTest(t, secret.Secret)), sessionCookieName)
	disable := post("/api/v1/auth/2fa/disable", `{"password":"Correct horse battery staple","code":"`+totpCodeForSecurityTest(t, secret.Secret)+`"}`, panel.handle2FADisable)
	issued["two-factor disable"] = issuedProof(t, panel, "two-factor disable", disable, sessionCookieName)
	_ = database

	// "Log in as" and Return, through requireAuth as in production.
	f := newProofFixture(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/test/log-in-as-customer", func(w http.ResponseWriter, r *http.Request) {
		target, err := f.panel.users.GetByID(r.Context(), signinCustomerID)
		if err != nil {
			t.Errorf("read the customer: %v", err)
			return
		}
		f.panel.handleImpersonate(w, r, currentCaller(r), target)
	})
	mux.HandleFunc("/api/v1/auth/unimpersonate", f.panel.handleUnimpersonate)
	mux.HandleFunc(signinTestMeRoute, f.panel.handleMe)
	handler := f.panel.requireAuth(mux)
	operator := f.tokens[signinAdminID]
	do := func(method, path string, cookies map[string]string, proof string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, nil)
		for name, value := range cookies {
			request.AddCookie(&http.Cookie{Name: name, Value: value})
		}
		if proof != "" {
			request.Header.Set(signinProofHeader, proof)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	logInAs := do(http.MethodPost, "/api/v1/test/log-in-as-customer", map[string]string{hostSessionCookieName: operator}, f.panel.signinProof(operator))
	impersonated := issuedProof(t, f.panel, "Log in as", logInAs, hostSessionCookieName)
	issued["Log in as"] = impersonated
	if impersonated == operator {
		t.Fatal("Log in as kept the operator's session")
	}
	// Inside "Log in as" the operator's proof no longer fits the cookie, and
	// the impersonated session's does.
	if recorder := do(http.MethodGet, signinTestMeRoute, map[string]string{hostSessionCookieName: impersonated}, f.panel.signinProof(operator)); recorder.Code != http.StatusUnauthorized ||
		signinErrorCode(t, recorder) != errCodeSigninProofMismatch {
		t.Fatalf("Log in as with the operator's proof: %d %s", recorder.Code, recorder.Body.String())
	}
	me := do(http.MethodGet, signinTestMeRoute, map[string]string{hostSessionCookieName: impersonated}, f.panel.signinProof(impersonated))
	if me.Code != http.StatusOK || me.Header().Get(signinProofHeader) != "" {
		t.Fatalf("/auth/me inside Log in as: %d, proof header present %v", me.Code, me.Header().Get(signinProofHeader) != "")
	}
	// Return needs the impersonated session's proof: refused with the
	// operator's, and nothing changed.
	back := map[string]string{hostSessionCookieName: impersonated, hostImpersonatorCookieName: operator}
	if recorder := do(http.MethodPost, "/api/v1/auth/unimpersonate", back, f.panel.signinProof(operator)); recorder.Code != http.StatusUnauthorized ||
		len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("Return with the wrong proof: %d, cookies %q", recorder.Code, recorder.Header().Values("Set-Cookie"))
	}
	if _, err := f.panel.sessions.Validate(context.Background(), impersonated); err != nil {
		t.Fatalf("a refused Return ended the Log in as session: %v", err)
	}
	restored := issuedProof(t, f.panel, "Return", do(http.MethodPost, "/api/v1/auth/unimpersonate", back, f.panel.signinProof(impersonated)), hostSessionCookieName)
	if restored != operator {
		t.Fatal("Return did not restore the operator's session")
	}
	issued["Return"] = restored

	if len(issued) != 7 {
		t.Fatalf("sites covered: %d, want 7", len(issued))
	}
	for site, token := range issued {
		for _, secretValue := range []string{token, panel.signinProof(token), f.panel.signinProof(token)} {
			if secretValue != "" && strings.Contains(logged.String(), secretValue) {
				t.Fatalf("%s: a session token or proof was written to the log", site)
			}
		}
	}
}

// "Log in as" and Return hand out a proof only to a request that carried the
// proof of the session it came on (first review, point 1): the cookies alone
// never collect one, so a stolen cookie cannot gather proofs now to use them
// once the proof is required. A carried session from before the first start
// (a page that holds no proof) is refused "Log in as" before anything is
// created (no session, no cookie, no audit row of a "Log in as"; the carried
// session's own use is recorded as for any request); Return never meets that
// case.
func TestSigninProofLogInAsAndReturnNeedTheSessionsProof(t *testing.T) {
	f := newProofFixture(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/test/log-in-as-customer", func(w http.ResponseWriter, r *http.Request) {
		target, err := f.panel.users.GetByID(r.Context(), signinCustomerID)
		if err != nil {
			t.Errorf("read the customer: %v", err)
			return
		}
		f.panel.handleImpersonate(w, r, currentCaller(r), target)
	})
	mux.HandleFunc("/api/v1/auth/unimpersonate", f.panel.handleUnimpersonate)
	mux.HandleFunc(signinTestMeRoute, f.panel.handleMe)
	handler := f.panel.requireAuth(mux)
	do := func(method, path string, cookies map[string]string, proof ...string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, nil)
		for name, value := range cookies {
			request.AddCookie(&http.Cookie{Name: name, Value: value})
		}
		for _, value := range proof {
			request.Header.Add(signinProofHeader, value)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	count := func(query string) int {
		var n int
		if err := f.panel.db.GetDB().QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	sessionCount := func() int { return count(`SELECT COUNT(*) FROM sessions`) }
	logInAsRows := func() int {
		return count(`SELECT COUNT(*) FROM audit_logs WHERE action LIKE 'impersonate.start:%'`)
	}
	cookieOnly := func(site string, recorder *httptest.ResponseRecorder) string {
		t.Helper()
		session := cookieNamed(recorder, hostSessionCookieName)
		if recorder.Code != http.StatusOK || session == nil || session.Value == "" {
			t.Fatalf("%s: %d %s", site, recorder.Code, recorder.Body.String())
		}
		if got := recorder.Header().Values(signinProofHeader); len(got) != 0 {
			t.Fatalf("%s handed out a proof to a request that carried none", site)
		}
		if recorder.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: Cache-Control = %q", site, recorder.Header().Get("Cache-Control"))
		}
		return session.Value
	}
	operator := f.tokens[signinAdminID]

	// The reviewer's sequence with the proof required (S2): the cookie alone
	// is refused "Log in as" in requireAuth, before anything is created, and
	// Return with the cookies alone is refused too. No proof at any step. (In
	// S1 both ran and set the cookie alone.)
	sessionsBefore, rowsBefore := sessionCount(), logInAsRows()
	refusedAlone := do(http.MethodPost, "/api/v1/test/log-in-as-customer", map[string]string{hostSessionCookieName: operator})
	if refusedAlone.Code != http.StatusUnauthorized || signinErrorCode(t, refusedAlone) != errCodeSigninProofMissing ||
		len(refusedAlone.Header().Values("Set-Cookie")) != 0 || len(refusedAlone.Header().Values(signinProofHeader)) != 0 ||
		sessionCount() != sessionsBefore || logInAsRows() != rowsBefore {
		t.Fatalf("Log in as with the cookie alone: %d %s", refusedAlone.Code, refusedAlone.Body.String())
	}
	impersonated, err := f.panel.sessions.CreateImpersonation(context.Background(), signinCustomerID, signinAdminID)
	if err != nil {
		t.Fatal(err)
	}
	if back := do(http.MethodPost, "/api/v1/auth/unimpersonate",
		map[string]string{hostSessionCookieName: impersonated, hostImpersonatorCookieName: operator}); back.Code != http.StatusUnauthorized ||
		len(back.Header().Values("Set-Cookie")) != 0 || len(back.Header().Values(signinProofHeader)) != 0 {
		t.Fatalf("Return with the cookies alone: %d %s", back.Code, back.Body.String())
	}
	if _, err := f.panel.sessions.Validate(context.Background(), impersonated); err != nil {
		t.Fatalf("a refused Return ended the Log in as session: %v", err)
	}
	// The handlers' own safe answer for a request that did not show its
	// session's proof (unreachable through requireAuth since S2): the cookie
	// alone, never a proof.
	direct := httptest.NewRequest(http.MethodPost, "/api/v1/test/log-in-as-customer", nil)
	direct = withSessionToken(direct, operator)
	target, err := f.panel.users.GetByID(context.Background(), signinCustomerID)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	f.panel.handleImpersonate(recorder, direct, &Caller{ID: signinAdminID, Role: roleAdmin, AccountType: "account"}, target)
	cookieOnly("Log in as for a request that did not show the proof", recorder)

	// With the session's proof both carry the new cookie's proof
	// (TestSigninProofIsIssuedAtEverySite pins the value).
	withProof := do(http.MethodPost, "/api/v1/test/log-in-as-customer", map[string]string{hostSessionCookieName: operator}, f.panel.signinProof(operator))
	second := issuedProof(t, f.panel, "Log in as with the proof", withProof, hostSessionCookieName)
	back := do(http.MethodPost, "/api/v1/auth/unimpersonate",
		map[string]string{hostSessionCookieName: second, hostImpersonatorCookieName: operator}, f.panel.signinProof(second))
	if issuedProof(t, f.panel, "Return with the proof", back, hostSessionCookieName) != operator {
		t.Fatal("Return with the proof did not restore the operator's session")
	}

	// An administrator's session from before the first start, carried in the
	// first hour for the earlier page (no header) and for this release's page
	// ("absent"): "Log in as" is refused either way, and nothing is created.
	// (In S1 the header-less request was not carried and "Log in as" ran.)
	// This process wrote the first moment ten minutes ago (fix round 1,
	// point 2: only that process carries).
	f.panel.signinProofSince = time.Now().Add(-10 * time.Minute).UTC().Truncate(time.Second)
	f.carryFromThisStart(t, 50*time.Minute)
	f.openedAt(t, signinAdminID, f.panel.signinProofSince.Add(-time.Hour))
	for _, proof := range [][]string{nil, {signinProofAbsent}} {
		if me := do(http.MethodGet, signinTestMeRoute, map[string]string{hostSessionCookieName: operator}, proof...); me.Code != http.StatusOK {
			t.Fatalf("the carried session's control read (proof %q): %d %s", proof, me.Code, me.Body.String())
		}
		sessionsBefore, rowsBefore = sessionCount(), logInAsRows()
		refused := do(http.MethodPost, "/api/v1/test/log-in-as-customer", map[string]string{hostSessionCookieName: operator}, proof...)
		if refused.Code != http.StatusUnauthorized || signinErrorCode(t, refused) != errCodeSigninFromBeforeUpdate {
			t.Fatalf("carried Log in as (proof %q): %d %s", proof, refused.Code, refused.Body.String())
		}
		if cookies := refused.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Fatalf("a refused carried Log in as set cookies: %q", cookies)
		}
		if refused.Header().Get(signinProofHeader) != "" || sessionCount() != sessionsBefore || logInAsRows() != rowsBefore {
			t.Fatalf("a refused carried Log in as created something (sessions %d→%d, rows %d→%d)",
				sessionsBefore, sessionCount(), rowsBefore, logInAsRows())
		}
	}

	// Return cannot meet that case: a "Log in as" session is never carried,
	// so an "absent" Return is refused before Return runs, even for a "Log in
	// as" session from before the first start, and nothing changes.
	for _, openedAt := range []time.Time{time.Now(), f.panel.signinProofSince.Add(-time.Hour)} {
		logInAs, err := f.panel.sessions.CreateImpersonation(context.Background(), signinCustomerID, signinAdminID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.panel.db.GetDB().Exec(`UPDATE sessions SET created_at = ? WHERE token_hash = ?`,
			openedAt.UTC().Format("2006-01-02 15:04:05"), tokenHash(logInAs)); err != nil {
			t.Fatal(err)
		}
		recorder := do(http.MethodPost, "/api/v1/auth/unimpersonate",
			map[string]string{hostSessionCookieName: logInAs, hostImpersonatorCookieName: operator}, signinProofAbsent)
		if recorder.Code != http.StatusUnauthorized || len(recorder.Header().Values("Set-Cookie")) != 0 ||
			recorder.Header().Get(signinProofHeader) != "" {
			t.Fatalf("Return with absent (opened %v): %d, cookies %q", openedAt, recorder.Code, recorder.Header().Values("Set-Cookie"))
		}
		if _, err := f.panel.sessions.Validate(context.Background(), logInAs); err != nil {
			t.Fatalf("a refused Return ended the Log in as session: %v", err)
		}
	}

	// Only admitSigninProof records that the request showed its proof.
	source, err := os.ReadFile("signin_proof.go")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(source, []byte("signinProofAdmissionKey{}, ")) != 1 {
		t.Fatal("the proof's admission is recorded in more than one place")
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name == "signin_proof.go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(text, []byte("signinProofAdmissionKey")) {
			t.Fatalf("%s names the proof's admission", name)
		}
	}
}

// "Log in as" is refused for a carried session however it was carried
// (second review, point 1): once the proof is required (S2), a request
// without the header counts as "absent", so an administrator's session from
// before the first start is carried inside the hour, and its "Log in as" is
// refused as for a page that sends "absent": 401 SIGNIN_FROM_BEFORE_UPDATE, no
// session, no audit row, no cookie. The constant is not flipped:
// admitSigninProof is given required = true on the request S1 let through.
func TestSigninProofCarriedLogInAsIsRefusedWhenTheProofIsRequired(t *testing.T) {
	f := newProofFixture(t)
	f.panel.signinProofSince = time.Now().Add(-10 * time.Minute).UTC().Truncate(time.Second)
	// This process wrote that moment (fix round 1, point 2: only it carries;
	// second fix round, point 1: the sessions that existed then).
	f.carryFromThisStart(t, 50*time.Minute)
	f.openedAt(t, signinAdminID, f.panel.signinProofSince.Add(-time.Hour))
	operator := f.tokens[signinAdminID]
	count := func(query string) int {
		var n int
		if err := f.panel.db.GetDB().QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const sessions, logInAsRows = `SELECT COUNT(*) FROM sessions`, `SELECT COUNT(*) FROM audit_logs WHERE action LIKE 'impersonate.start:%'`
	var admitted bool
	var admission signinProofAdmission
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/test/log-in-as-customer", func(w http.ResponseWriter, r *http.Request) {
		session, err := f.panel.sessions.ValidateIdentity(r.Context(), operator)
		if err != nil {
			t.Errorf("read the session: %v", err)
			return
		}
		if r, admitted = f.panel.admitSigninProof(w, r, operator, session, true); !admitted {
			return
		}
		admission = signinProofAdmissionOf(r)
		target, err := f.panel.users.GetByID(r.Context(), signinCustomerID)
		if err != nil {
			t.Errorf("read the customer: %v", err)
			return
		}
		f.panel.handleImpersonate(w, r, currentCaller(r), target)
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/test/log-in-as-customer", nil)
	request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: operator})
	sessionsBefore, rowsBefore := count(sessions), count(logInAsRows)
	recorder := httptest.NewRecorder()
	f.panel.requireAuth(mux).ServeHTTP(recorder, request)
	if !admitted || admission != signinProofCarried {
		t.Fatalf("with the proof required, the header-less administrator from before the first start was not carried inside the hour (admitted %v, admission %d)", admitted, admission)
	}
	if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninFromBeforeUpdate {
		t.Fatalf("carried header-less Log in as with the proof required: %d %s", recorder.Code, recorder.Body.String())
	}
	if cookies := recorder.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a refused carried Log in as set cookies: %q", cookies)
	}
	if recorder.Header().Get(signinProofHeader) != "" || count(sessions) != sessionsBefore || count(logInAsRows) != rowsBefore {
		t.Fatalf("a refused carried Log in as created something (sessions %d→%d, rows %d→%d)",
			sessionsBefore, count(sessions), rowsBefore, count(logInAsRows))
	}
}

// The transition's carry-over re-sets the cookie of an existing session and
// never hands out a proof, nor does /auth/me.
func TestSigninProofNeverOnCarryOverOrMe(t *testing.T) {
	f := newProofFixture(t)
	since := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	f.panel.signinCookieNamesSince = since
	f.openedAt(t, signinAdminID, since.Add(-time.Hour))
	mux := http.NewServeMux()
	mux.HandleFunc(signinTestMeRoute, f.panel.handleMe)
	handler := f.panel.requireAuth(mux)
	request := httptest.NewRequest(http.MethodGet, signinTestMeRoute, nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: f.tokens[signinAdminID]})
	// With the proof required the request shows its session's proof (S1 sent
	// "absent" here): even then the carry-over hands no proof out.
	request.Header.Set(signinProofHeader, f.panel.signinProof(f.tokens[signinAdminID]))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || cookieNamed(recorder, hostSessionCookieName) == nil {
		t.Fatalf("carry-over: %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get(signinProofHeader) != "" {
		t.Fatal("the carry-over handed out the proof of an existing session")
	}
	request = httptest.NewRequest(http.MethodGet, signinTestMeRoute, nil)
	request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: f.tokens[signinCustomerID]})
	request.Header.Set(signinProofHeader, f.panel.signinProof(f.tokens[signinCustomerID]))
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Header().Get(signinProofHeader) != "" {
		t.Fatalf("/auth/me: %d, proof header present %v", recorder.Code, recorder.Header().Get(signinProofHeader) != "")
	}
}

// The start-up recovery view serves its paths through the same requireAuth.
func TestSigninProofInTheStartupRecoveryView(t *testing.T) {
	f := newProofFixture(t)
	handler := f.panel.startupRecoveryHandler(t.TempDir(), "", "")
	token := f.tokens[signinAdminID]
	for _, c := range []struct {
		proof string
		code  int
	}{{"", http.StatusUnauthorized}, {f.panel.signinProof(token), http.StatusOK}, {"absent", http.StatusUnauthorized}} {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: token})
		if c.proof != "" {
			request.Header.Set(signinProofHeader, c.proof)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != c.code {
			t.Fatalf("recovery view /auth/me with proof %v: %d %s", c.proof != "", recorder.Code, recorder.Body.String())
		}
	}
	request := httptest.NewRequest(http.MethodGet, panelAvailabilityPath, nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeAuthRequired {
		t.Fatalf("recovery view anonymous probe: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestSigninProofDBToolProxyStripsPanelHeadersBothWays(t *testing.T) {
	var inward http.Header
	tool := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inward = r.Header.Clone()
		w.Header().Set(signinProofHeader, strings.Repeat("f", 64))
		w.Header().Set("X-Celikpanel-Request-Replayed", "1")
		w.Header().Set("X-Tool-Own", "kept")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(tool.Close)
	target, _ := url.Parse(tool.URL)
	request := httptest.NewRequest(http.MethodGet, "/dbtool/phpmyadmin/", nil)
	request.Header.Set(signinProofHeader, strings.Repeat("a", 64))
	request.Header.Set(requestIdentityHeader, strings.Repeat("b", 32))
	request.Header.Set("X-Other", "kept")
	recorder := httptest.NewRecorder()
	newDBToolProxy(target).ServeHTTP(recorder, request)
	for name := range inward {
		if strings.HasPrefix(strings.ToLower(name), "x-celikpanel-") {
			t.Fatalf("the tool received %s", name)
		}
	}
	if inward.Get("X-Other") != "kept" {
		t.Fatal("the proxy dropped an ordinary header")
	}
	for name := range recorder.Header() {
		if strings.HasPrefix(strings.ToLower(name), "x-celikpanel-") {
			t.Fatalf("the page received the tool's %s", name)
		}
	}
	if recorder.Header().Get("X-Tool-Own") != "kept" {
		t.Fatal("the proxy dropped the tool's own header")
	}
}

// sessionCookieWrites lists every other way a file of this package could
// write the session cookie (first review, point 6): any use of
// sessionCookieNameInUse outside signin_cookies.go and signin_proof.go; an
// http.Cookie literal under the session cookie's name with a value anywhere
// but the builder (signin_cookies.go sessionCookie); a raw Set-Cookie header
// outside signin_cookies.go and signin_proof.go. The one raw Set-Cookie use
// left is the database tools' proxy (dbtool_proxy.go takeToolSetCookies),
// which removes every Set-Cookie of a tool's answer and writes none (B1 fix
// round, point 2: the tool's cookies stay in the panel's jar).
//
// The two builders' call sites are explicit, in every file, the issuer
// files included (second review, point 4): sessionCookie with any arguments
// only at sessionCookieSites (an empty value filled in afterwards is still a
// session cookie); cookie(name, …) only with a string literal that is not a
// session cookie's name, or at cookieNameSites (the "Log in as" cookie under
// the name in use); neither builder used other than by calling it.
var (
	sessionCookieSites = map[string]bool{
		"signin_proof.go issueSessionCookie":           true,
		"signin_proof.go issueSessionCookieToSignedIn": true,
		"signin_cookies.go carrySessionCookieOver":     true,
		"signin_cookies.go clearSessionCookie":         true,
	}
	cookieNameSites = map[string]bool{
		"signin_cookies.go expireImpersonatorCookieSent": true,
		"signin_cookies.go setImpersonatorCookie":        true,
		"signin_cookies.go clearImpersonatorCookie":      true,
	}
)

func sessionCookieWrites(name string, file *ast.File) []string {
	issuerFile := name == "signin_cookies.go" || name == "signin_proof.go"
	namesSession := func(expr ast.Expr) bool {
		switch e := expr.(type) {
		case *ast.CallExpr:
			selector, ok := e.Fun.(*ast.SelectorExpr)
			return ok && selector.Sel.Name == "sessionCookieNameInUse"
		case *ast.Ident:
			return e.Name == "hostSessionCookieName" || e.Name == "sessionCookieName"
		case *ast.BasicLit:
			return strings.Contains(e.Value, "celikpanel_session")
		}
		return false
	}
	isCookie := func(expr ast.Expr) bool {
		switch e := expr.(type) {
		case *ast.SelectorExpr:
			return e.Sel.Name == "Cookie"
		case *ast.Ident:
			return e.Name == "Cookie"
		}
		return false
	}
	var problems []string
	for _, decl := range file.Decls {
		where := "package level"
		if fn, ok := decl.(*ast.FuncDecl); ok {
			where = fn.Name.Name
		}
		site := name + " " + where
		called := map[*ast.SelectorExpr]bool{}
		ast.Inspect(decl, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.CallExpr:
				selector, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name != "cookie" {
					return true
				}
				called[selector] = true
				var cookieName ast.Expr
				if len(n.Args) > 0 {
					cookieName = n.Args[0]
				}
				literal, isLiteral := cookieName.(*ast.BasicLit)
				plainLiteral := isLiteral && literal.Kind == token.STRING && !namesSession(literal)
				if !plainLiteral && (!cookieNameSites[site] || cookieName == nil || namesSession(cookieName)) {
					problems = append(problems, where+" ("+name+") calls cookie with a name that is not a literal other than the session cookie's")
				}
			case *ast.SelectorExpr:
				if n.Sel.Name == "sessionCookieNameInUse" && !issuerFile {
					problems = append(problems, where+" ("+name+") uses the session cookie's name outside signin_cookies.go and signin_proof.go")
				}
				if n.Sel.Name == "sessionCookie" && !sessionCookieSites[site] {
					problems = append(problems, where+" ("+name+") uses the session cookie's builder outside its call sites")
				}
				if n.Sel.Name == "cookie" && !called[n] {
					problems = append(problems, where+" ("+name+") uses the cookie builder other than by calling it")
				}
			case *ast.BasicLit:
				if n.Kind == token.STRING && strings.EqualFold(strings.Trim(n.Value, "`\""), "Set-Cookie") && !issuerFile &&
					!(name == "dbtool_proxy.go" && where == "takeToolSetCookies") {
					problems = append(problems, where+" ("+name+") writes a raw Set-Cookie header outside signin_cookies.go and signin_proof.go")
				}
			case *ast.CompositeLit:
				if !isCookie(n.Type) {
					return true
				}
				var cookieName, value ast.Expr
				for i, element := range n.Elts {
					if field, keyed := element.(*ast.KeyValueExpr); keyed {
						if key, ok := field.Key.(*ast.Ident); ok && key.Name == "Name" {
							cookieName = field.Value
						} else if ok && key.Name == "Value" {
							value = field.Value
						}
					} else if i == 0 {
						cookieName = element
					} else if i == 1 {
						value = element
					}
				}
				empty := value == nil
				if literal, ok := value.(*ast.BasicLit); ok && (literal.Value == `""` || literal.Value == "``") {
					empty = true
				}
				if cookieName != nil && namesSession(cookieName) && !empty && !(name == "signin_cookies.go" && where == "sessionCookie") {
					problems = append(problems, where+" ("+name+") builds the session cookie with a value outside its builder")
				}
			}
			return true
		})
	}
	return problems
}

// signinProofIssuerIndirections are the functions between a handler and the
// one issuer, issueSessionCookie: a function that calls one of them (or the
// issuer) and is not one of them gives a session.
var signinProofIssuerIndirections = map[string]bool{
	"issueSessionCookie": true, "issueSessionCookieToSignedIn": true, "setSessionCookie": true, "replaceSessionAfterTOTPChange": true,
}

// signinProofIssuerCallers is the source scan's view of the package (no test
// file): for the issuer, its indirections and the cookie builders, the
// functions that call them, by name, sorted.
func signinProofIssuerCallers(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	callers := map[string][]string{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				n, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				selector, ok := n.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch called := selector.Sel.Name; {
				case signinProofIssuerIndirections[called]:
					callers[called] = append(callers[called], fn.Name.Name)
				case called == "sessionCookie":
					// With any arguments (sessionCookieSites).
					callers["sessionCookie"] = append(callers["sessionCookie"], fn.Name.Name)
				case called == "cookie":
					// Only with a literal name, or at cookieNameSites.
					if len(n.Args) == 0 {
						callers["cookie with a name not a literal"] = append(callers["cookie with a name not a literal"], fn.Name.Name)
					} else if literal, isLiteral := n.Args[0].(*ast.BasicLit); !isLiteral || literal.Kind != token.STRING {
						callers["cookie with a name not a literal"] = append(callers["cookie with a name not a literal"], fn.Name.Name)
					}
				}
				return true
			})
		}
	}
	for _, list := range callers {
		sort.Strings(list)
	}
	return callers
}

// One issuer: only issueSessionCookie, its form for a signed-in request
// ("Log in as", Return) and the carry-over write the session cookie with a
// value, and they are called from exactly the seven sites; no other code
// writes the cookie another way (sessionCookieWrites).
func TestSigninProofSourceHasOneIssuer(t *testing.T) {
	// The scan sees what the first review planted, in any file of the package.
	for plant, source := range map[string]string{
		"a cookie literal":                    `func (p *Panel) planted(w http.ResponseWriter, token string) { http.SetCookie(w, &http.Cookie{Name: p.sessionCookieNameInUse(), Value: token}) }`,
		"a cookie literal under a plain name": `func planted(w http.ResponseWriter, token string) { http.SetCookie(w, &http.Cookie{Name: hostSessionCookieName, Value: token, Path: "/"}) }`,
		"an unkeyed cookie literal":           `func planted(token string) http.Cookie { return http.Cookie{sessionCookieName, token, "/", "", time.Time{}, "", 0, true, true, 0, false, nil, ""} }`,
		"the name in a variable":              `func (p *Panel) planted(w http.ResponseWriter, token string) { name := p.sessionCookieNameInUse(); http.SetCookie(w, p.cookie(name, token, 0)) }`,
		"a raw header":                        `func planted(w http.ResponseWriter, token string) { w.Header().Add("Set-Cookie", "x="+token) }`,
		"a raw header by index":               `func planted(w http.ResponseWriter, token string) { w.Header()["set-cookie"] = []string{token} }`,
	} {
		for _, name := range []string{"planted.go", "dbtool_proxy.go"} {
			file, err := parser.ParseFile(token.NewFileSet(), name, "package main\n"+source, 0)
			if err != nil {
				t.Fatalf("%s: %v", plant, err)
			}
			if len(sessionCookieWrites(name, file)) == 0 {
				t.Errorf("the scan does not see %s in %s", plant, name)
			}
		}
	}
	// In signin_cookies.go only the builder may hold the session cookie's
	// name with a value.
	builder, err := parser.ParseFile(token.NewFileSet(), "signin_cookies.go",
		"package main\nfunc (p *Panel) other(token string) *http.Cookie { return &http.Cookie{Name: p.sessionCookieNameInUse(), Value: token} }", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessionCookieWrites("signin_cookies.go", builder)) == 0 {
		t.Error("the scan does not see a second builder in signin_cookies.go")
	}
	// What the second review planted (point 4), in a new file and in both
	// issuer files: the builder with an empty value filled in afterwards, and
	// the session cookie's name in a variable handed to cookie.
	for plant, source := range map[string]string{
		"an empty session cookie filled in": `func (p *Panel) planted(w http.ResponseWriter, token string) { c := p.sessionCookie("", time.Time{}); c.Value = token; http.SetCookie(w, c) }`,
		"the name in a variable to cookie":  `func (p *Panel) planted(w http.ResponseWriter, token string) { name := p.sessionCookieNameInUse(); http.SetCookie(w, p.cookie(name, token, 0)) }`,
		"the cookie builder as a value":     `func (p *Panel) planted(w http.ResponseWriter, token string) { build := p.cookie; http.SetCookie(w, build("x", token, 0)) }`,
	} {
		for _, name := range []string{"planted.go", "signin_cookies.go", "signin_proof.go"} {
			file, err := parser.ParseFile(token.NewFileSet(), name, "package main\n"+source, 0)
			if err != nil {
				t.Fatalf("%s: %v", plant, err)
			}
			if len(sessionCookieWrites(name, file)) == 0 {
				t.Errorf("the scan does not see %s in %s", plant, name)
			}
		}
	}

	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, problem := range sessionCookieWrites(name, file) {
			t.Error(problem)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if n, ok := node.(*ast.Ident); ok && (n.Name == "hostSessionCookieName" || n.Name == "sessionCookieName") && name != "signin_cookies.go" {
					t.Errorf("%s (%s) names the session cookie outside signin_cookies.go", fn.Name.Name, name)
				}
				return true
			})
		}
	}
	callers := signinProofIssuerCallers(t)
	want := map[string][]string{
		"issueSessionCookie":               {"issueSessionCookieToSignedIn", "replaceSessionAfterTOTPChange", "setSessionCookie"},
		"issueSessionCookieToSignedIn":     {"handleImpersonate", "handleUnimpersonate"},
		"setSessionCookie":                 {"handleLogin", "handleLoginTOTP"},
		"replaceSessionAfterTOTPChange":    {"handle2FADisable", "handle2FAEnable", "handle2FASetup"},
		"sessionCookie":                    {"carrySessionCookieOver", "clearSessionCookie", "issueSessionCookie", "issueSessionCookieToSignedIn"},
		"cookie with a name not a literal": {"clearImpersonatorCookie", "expireImpersonatorCookieSent", "setImpersonatorCookie"},
	}
	for key, list := range want {
		if strings.Join(callers[key], ",") != strings.Join(list, ",") {
			t.Errorf("%s is called from %v, want %v", key, callers[key], list)
		}
	}
	// No other code anywhere in the repository spells the session cookie's name.
	root := filepath.Join("..", "..")
	for _, dir := range []string{"cmd", "internal"} {
		_ = filepath.Walk(filepath.Join(root, dir), func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return nil
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING && strings.Contains(literal.Value, "celikpanel_session") &&
					filepath.Base(path) != "signin_cookies.go" {
					t.Errorf("%s spells the session cookie's name", path)
				}
				return true
			})
			return nil
		})
	}
}

// Slice S2 (1 December 2026), point 5: with the proof required, the cookie
// alone is a request refused for the proof, and such a request writes
// nothing. It can neither keep a session from going idle nor end it. The
// sign-out is the one request accepted without the proof, and it only signs
// out. A refusal writes no audit row and no log line (so it cannot flood
// either), and it is not counted against any limit: there is nothing to
// limit.
func TestSigninProofCookieAloneNeitherKeepsNorEndsASession(t *testing.T) {
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	f := newProofFixture(t)
	count := func(query string) int {
		var n int
		if err := f.panel.db.GetDB().QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	auditRows := count(`SELECT COUNT(*) FROM audit_logs`)
	token := f.tokens[signinCustomerID]

	// A session last used five minutes ago: the cookie alone does not record
	// a use, on any path (the activity signal included).
	for _, path := range []string{sessionActivityPath, signinTestMeRoute, "/api/v1/domains"} {
		f.setLastSeen(t, token, time.Now().Add(-5*time.Minute))
		seen := f.lastSeen(t, token)
		recorder := f.send(t, http.MethodPost, path, token)
		if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninProofMissing {
			t.Fatalf("cookie alone on %s: %d %s", path, recorder.Code, recorder.Body.String())
		}
		requireWroteNothing(t, f, recorder, token, seen)
	}
	// An idle session: the cookie alone does not end it either.
	f.setLastSeen(t, token, time.Now().Add(-3*time.Hour))
	idle := f.lastSeen(t, token)
	recorder := f.send(t, http.MethodGet, signinTestMeRoute, token)
	if recorder.Code != http.StatusUnauthorized || signinErrorCode(t, recorder) != errCodeSigninProofMissing {
		t.Fatalf("cookie alone on an idle session: %d %s", recorder.Code, recorder.Body.String())
	}
	requireWroteNothing(t, f, recorder, token, idle)
	if count(`SELECT COUNT(*) FROM audit_logs`) != auditRows || logged.Len() != 0 {
		t.Fatalf("refusals for the proof wrote audit rows (%d → %d) or log lines (%q)", auditRows, count(`SELECT COUNT(*) FROM audit_logs`), logged.String())
	}
	// Control: the same idle session with its proof is ended by the idle
	// step, so the check above was sensitive.
	if recorder := f.send(t, http.MethodGet, signinTestMeRoute, token, f.panel.signinProof(token)); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("control: the idle session with its proof: %d %s", recorder.Code, recorder.Body.String())
	}
	if _, err := f.panel.sessions.Validate(context.Background(), token); err == nil {
		t.Fatal("control: the idle session with its proof was not ended, so the cookie-alone check proved nothing")
	}

	// The sign-out with the cookie alone (the real handler): the session ends,
	// the cookies are cleared, no proof is handed out, nothing else happens.
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/logout", f.panel.handleLogout)
	other := f.tokens[signinAdminID]
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.AddCookie(&http.Cookie{Name: hostSessionCookieName, Value: other})
	signOut := httptest.NewRecorder()
	f.panel.requireAuth(mux).ServeHTTP(signOut, request)
	if signOut.Code/100 != 2 || signOut.Header().Get(signinProofHeader) != "" {
		t.Fatalf("sign-out with the cookie alone: %d %s", signOut.Code, signOut.Body.String())
	}
	if _, err := f.panel.sessions.Validate(context.Background(), other); err == nil {
		t.Fatal("the sign-out with the cookie alone did not end the session")
	}
	if cleared := cookieNamed(signOut, hostSessionCookieName); cleared == nil || cleared.Value != "" {
		t.Fatalf("the sign-out did not clear the cookie: %v", signOut.Header().Values("Set-Cookie"))
	}
	if count(`SELECT COUNT(*) FROM audit_logs`) != auditRows {
		t.Fatal("the sign-out with the cookie alone wrote an audit row")
	}
	if _, err := f.panel.sessions.Validate(context.Background(), f.tokens[signinAdmin2ID]); err != nil {
		t.Fatalf("the sign-out ended another session: %v", err)
	}
}

// Slice S2, point 6: the database tools' pass is minted by an /api/ request,
// so it needs the proof now; the tools' door on port 1924 does not check the
// proof, and the panel's cookie alone opens nothing there: without a pass no
// tools session, without the tools cookie no tool request.
func TestSigninProofDBToolsPassNeedsTheProofAndTheCookieAloneOpensNothing(t *testing.T) {
	f := newDoorFixture(t)
	mux := http.NewServeMux()
	mux.HandleFunc(dbToolsAPIRoot+"/", f.panel.handleDBTools)
	api := f.panel.requireAuth(mux)
	token := f.tokens[doorCustomerID]
	for _, proof := range [][]string{nil, {signinProofAbsent}, {strings.Repeat("0", 64)}} {
		request := httptest.NewRequest(http.MethodPost, "https://"+doorHost+":1923"+dbToolsAPIRoot+"/phpmyadmin/pass", nil)
		request.RemoteAddr = doorClient
		request.AddCookie(panelCookie(token))
		for _, value := range proof {
			request.Header.Add(signinProofHeader, value)
		}
		recorder := httptest.NewRecorder()
		api.ServeHTTP(recorder, request)
		// The answer is never printed: it would hold a pass.
		if recorder.Code != http.StatusUnauthorized || strings.Contains(recorder.Body.String(), dbToolsEnterPath) {
			t.Fatalf("a pass for the proof %q: status %d", proof, recorder.Code)
		}
	}
	f.panel.dbTools.mu.Lock()
	open := len(f.panel.dbTools.passes)
	f.panel.dbTools.mu.Unlock()
	if open != 0 {
		t.Fatalf("%d passes were minted for requests without the proof", open)
	}
	// Control: with the proof the same request is given a pass.
	if _, pass := f.mint(t, doorCustomerID, "phpmyadmin"); pass == "" {
		t.Fatal("control: no pass with the proof, so the refusals above proved nothing")
	}

	// The door with the panel's cookie alone: no tool content, no tools
	// cookie, the tool never reached.
	for _, path := range []string{"/dbtool/phpmyadmin/", "/dbtool/phppgadmin/index.php", dbToolsEnterPath, dbToolsEnterPath + "?t=" + strings.Repeat("A", 43), "/", "/api/v1/auth/me"} {
		recorder := f.send(t, path, doorRequest{cookies: []*http.Cookie{panelCookie(token)}})
		if recorder.Code/100 == 2 && strings.Contains(recorder.Body.String(), "tool page") || cookieNamed(recorder, dbToolsCookieName) != nil {
			t.Fatalf("the panel's cookie alone opened %s: %d", path, recorder.Code)
		}
	}
	if f.reached != 0 {
		t.Fatalf("the tool was reached %d times with the panel's cookie alone", f.reached)
	}
}

// signinProofSessionAnswers are the answers that put a new session token in
// the cookie and hand out its proof (TestSigninProofIsIssuedAtEverySite pins
// the seven sites): each handler that gives a session, by name, with the path
// the page sees it on. The panel's page (SESSION in
// web/src/auth/sessionProof.ts) treats exactly these paths as giving a
// session: one that arrives without its proof is ended and the sign-in page
// says why (slice S2, point 4). The web test web/tests/session-proof.test.mjs
// reads the paths here; TestSigninProofSessionAnswersAreThePanelsOwn takes
// the handlers from the source scan (fix round 1, point 4), so a handler that
// starts giving a session fails until its path is named here, and then the
// web test fails until SESSION matches it.
var signinProofSessionAnswers = map[string]string{
	"handleLogin":         "/api/v1/auth/login",
	"handleLoginTOTP":     "/api/v1/auth/login/totp",
	"handle2FASetup":      "/api/v1/auth/2fa/setup",
	"handle2FAEnable":     "/api/v1/auth/2fa/enable",
	"handle2FADisable":    "/api/v1/auth/2fa/disable",
	"handleImpersonate":   "/api/v1/users/{id}/impersonate",
	"handleUnimpersonate": "/api/v1/auth/unimpersonate",
}

// The list is the panel's: the handlers that give a session are the ones the
// source scan finds calling the issuer or one of its indirections
// (signinProofIssuerCallers, the scan of TestSigninProofSourceHasOneIssuer),
// by name, and each path is served by its handler.
func TestSigninProofSessionAnswersAreThePanelsOwn(t *testing.T) {
	callers := signinProofIssuerCallers(t)
	givers := map[string]bool{}
	for issuer := range signinProofIssuerIndirections {
		for _, caller := range callers[issuer] {
			if !signinProofIssuerIndirections[caller] {
				givers[caller] = true
			}
		}
	}
	for giver := range givers {
		if _, named := signinProofSessionAnswers[giver]; !named {
			t.Errorf("%s gives a session (the source scan finds it calling the session cookie's issuer), but signinProofSessionAnswers does not name its path: "+
				"add it there and to the page's SESSION (web/src/auth/sessionProof.ts)", giver)
		}
	}
	for handler := range signinProofSessionAnswers {
		if !givers[handler] {
			t.Errorf("signinProofSessionAnswers names %s, which the source scan no longer finds giving a session", handler)
		}
	}
	if len(givers) < 7 {
		t.Fatalf("the source scan found %d handlers that give a session; it lost its way", len(givers))
	}

	read := func(name string) string {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	mainSource, totp, accounts := read("main.go"), read("totp_handlers.go"), read("account_handlers.go")
	served := map[string][]string{
		"handleLogin":         {mainSource, `http.HandleFunc("/api/v1/auth/login", panel.handleLogin)`},
		"handleLoginTOTP":     {mainSource, `http.HandleFunc("/api/v1/auth/login/totp", panel.handleLoginTOTP)`},
		"handle2FASetup":      {totp, "case \"/api/v1/auth/2fa/setup\":\n\t\tp.handle2FASetup(w, r, c.ID)"},
		"handle2FAEnable":     {totp, "case \"/api/v1/auth/2fa/enable\":\n\t\tp.handle2FAEnable(w, r, c.ID)"},
		"handle2FADisable":    {totp, "case \"/api/v1/auth/2fa/disable\":\n\t\tp.handle2FADisable(w, r, c.ID)"},
		"handleImpersonate":   {accounts, `case action == "impersonate" && r.Method == http.MethodPost:`},
		"handleUnimpersonate": {mainSource, `http.HandleFunc("/api/v1/auth/unimpersonate", panel.handleUnimpersonate)`},
	}
	for handler, path := range signinProofSessionAnswers {
		where, listed := served[handler]
		if !listed {
			t.Fatalf("%s: say here where it is served, so the test can check its path %s", handler, path)
		}
		// "Log in as" is the impersonate action under /api/v1/users/ (handleUserByID).
		atPath := handler == "handleImpersonate" && path == "/api/v1/users/{id}/impersonate" || strings.Contains(where[1], strconv.Quote(path))
		if !atPath || !strings.Contains(where[0], where[1]) {
			t.Fatalf("%s is not served at %s as the list says (%q)", handler, path, where[1])
		}
	}
	for _, path := range []string{`http.HandleFunc("/api/v1/users/", panel.handleUserByID)`, `http.HandleFunc("/api/v1/auth/2fa/setup", panel.handle2FA)`,
		`http.HandleFunc("/api/v1/auth/2fa/enable", panel.handle2FA)`, `http.HandleFunc("/api/v1/auth/2fa/disable", panel.handle2FA)`} {
		if !strings.Contains(mainSource, path) {
			t.Fatalf("main.go does not register %s", path)
		}
	}
}

// Fix round 1, point 5: no route answers the cookie alone. Every path of the
// route corpus the route tests use (apiTokenCorpus: the real route table, the
// domain sub-routes and unusual spellings) with every method of
// apiTokenTestMethods, through the real requireAuth with a valid
// administrator's session cookie and no proof (no header, and "absent"):
// nothing reaches the handler except the public paths (those an anonymous
// request reaches too) and POST /api/v1/auth/logout. Control, in the same
// fixture (an active licence; requireAuth has no start gate of its own): the
// same requests WITH the proof reach the handler on every route of the real
// table, so the walk would see a route that works without it.
func TestSigninProofNoRouteAnswersTheCookieAlone(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	withTestSigninKey(fixture.panel)
	reached := false
	handler := fixture.panel.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusNoContent)
	}))
	admin := fixture.tokens[authzMatrixAdminID]
	send := func(method, path, token string, proof ...string) (bool, int) {
		request := httptest.NewRequest(method, path, nil)
		if token != "" {
			request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		}
		for _, value := range proof {
			request.Header.Add(signinProofHeader, value)
		}
		reached = false
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return reached, recorder.Code
	}
	corpus := apiTokenCorpus(t)
	if len(corpus) < 300 {
		t.Fatalf("the corpus has only %d paths", len(corpus))
	}
	var requests, public, logout int
	withProof, publicPaths := map[string]bool{}, map[string]bool{}
	for _, path := range corpus {
		for _, method := range apiTokenTestMethods {
			anonymous, _ := send(method, path, "")
			if anonymous {
				public++
				publicPaths[path] = true
			}
			for _, proof := range [][]string{nil, {signinProofAbsent}} {
				requests++
				alone, code := send(method, path, admin, proof...)
				isLogout := method == http.MethodPost && path == "/api/v1/auth/logout"
				switch {
				case isLogout && !alone:
					t.Errorf("POST /api/v1/auth/logout with the cookie alone (proof %q) was not accepted: %d", proof, code)
				case isLogout:
					logout++
				case alone && !anonymous:
					t.Errorf("%s %s with an administrator's cookie alone (proof %q) reached the handler (%d)", method, path, proof, code)
				}
			}
			if proved, _ := send(method, path, admin, fixture.panel.signinProof(admin)); proved && !anonymous {
				withProof[path] = true
			}
		}
	}
	// The control: with the proof, every route of the real table is reached.
	for _, route := range registeredPanelRoutes(t) {
		probe := route
		switch {
		case route == "/api/v1/domains/":
			probe = route + strconv.Itoa(apiTokenTestDomain) + "/hosting"
		case strings.HasSuffix(route, "/") && route != "/":
			probe = route + "1"
		}
		if !withProof[probe] && !publicPaths[probe] {
			t.Errorf("control: %s (sent as %s) did not reach the handler even with the proof, so the walk proves nothing for it", route, probe)
		}
	}
	if logout != 2 {
		t.Errorf("the sign-out was accepted %d times with the cookie alone, want 2", logout)
	}
	neither := 0
	for _, path := range corpus {
		if !withProof[path] && !publicPaths[path] {
			neither++
		}
	}
	t.Logf("%d requests with the cookie alone over %d paths × %d methods; %d path×method pairs (%d paths) public; %d paths reach their handler with the proof on a method that is not public; %d paths reach no handler either way",
		requests, len(corpus), len(apiTokenTestMethods), public, len(publicPaths), len(withProof), neither)
}
