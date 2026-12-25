package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/languages"
)

// A refusal whose sentence is one of the server's texts carries it in every
// offered language; `error` stays the English sentence an older page reads.
func TestCodedWordsCarryEveryLanguage(t *testing.T) {
	w := httptest.NewRecorder()
	(&Panel{}).allowLicensedPanel(w, httptest.NewRequest(http.MethodPost, "/api/v1/domains", nil))
	var body apiErrorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusServiceUnavailable || body.Code != errCodeLicenseStatusUnavailable ||
		body.Error != "License status could not be checked. The administrator can check again; this request did not proceed." {
		t.Fatalf("%d %+v", w.Code, body)
	}
	seen := map[string]bool{}
	for _, language := range languages.All {
		if said := body.Words[language.Code]; language.Ready && (said == "" || seen[said]) {
			t.Errorf("%s: %q is missing or another language's", language.Code, said)
		} else {
			seen[said] = true
		}
	}

	w = httptest.NewRecorder()
	writeCodedError(w, http.StatusConflict, "X", "said in English", "")
	if got := w.Body.String(); got != "{\"error\":\"said in English\",\"code\":\"X\"}\n" {
		t.Fatalf("a refusal without words changed: %s", got)
	}
}

func TestRefusedDatabaseAddressHasWords(t *testing.T) {
	_, err := dbremote.CanonicalAddress(dbremote.EngineMySQL, "203.0.113.0/8")
	var refusal *dbremote.AddressError
	if !errors.As(err, &refusal) {
		t.Fatal(err)
	}
	if refusal.Message != "203.0.0.0/8 is too wide: an IPv4 range may hold at most 256 addresses (/24). List your own address or a /24 or smaller range." ||
		refusal.Words["en"] != refusal.Message || refusal.Words.Of("tr") == refusal.Message {
		t.Fatalf("%q %v", refusal.Message, refusal.Words)
	}
}
