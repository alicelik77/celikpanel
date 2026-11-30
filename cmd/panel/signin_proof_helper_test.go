package main

import (
	"bytes"
	"net/http"
	"sync"

	secretstore "github.com/alicelik/celikpanel/internal/secrets"
)

// Slice S2 (1 December 2026): the sign-in proof is required, so every test
// request that is signed in with the session cookie and is not about the
// proof itself carries the proof, as the panel's own page does. A panel built
// by a test without a key file gets an in-memory test key here; the value is
// derived as in production (Panel.signinProof). Test values only.

var testSigninProofKey struct {
	sync.Mutex
	box *secretstore.Box
}

// withTestSigninKey gives p the shared in-memory test key when it has none.
func withTestSigninKey(p *Panel) *Panel {
	testSigninProofKey.Lock()
	defer testSigninProofKey.Unlock()
	if p.secrets != nil {
		return p
	}
	if testSigninProofKey.box == nil {
		box, err := secretstore.New(bytes.Repeat([]byte{0x5a}, 32))
		if err != nil {
			panic(err)
		}
		testSigninProofKey.box = box
	}
	p.secrets = testSigninProofKey.box
	return p
}

// sendsSigninProof gives request the sign-in proof of the session cookie the
// panel reads from it (readSessionCookie, the production rule), unless it
// already carries the header. A request whose cookies the panel refuses
// (duplicates) or that has none is left as it is.
func sendsSigninProof(p *Panel, request *http.Request) *http.Request {
	if len(request.Header.Values(signinProofHeader)) > 0 {
		return request
	}
	cookie, present, err := p.readSessionCookie(request)
	if err != nil || !present || cookie.token == "" {
		return request
	}
	request.Header.Set(signinProofHeader, withTestSigninKey(p).signinProof(cookie.token))
	return request
}

// provingHandler is next with sendsSigninProof applied to every request: a
// fixture's handler as the panel's page reaches it.
func provingHandler(p *Panel, next http.Handler) http.Handler {
	withTestSigninKey(p)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, sendsSigninProof(p, r))
	})
}

// provingAuth is p.requireAuth(next) reached by the panel's own page: the
// fixtures of tests that are not about the proof itself use it.
func provingAuth(p *Panel, next http.Handler) http.Handler {
	return provingHandler(p, p.requireAuth(next))
}
