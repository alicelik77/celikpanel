package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The letters follow the account's stored language; without one, and at an
// address whose reader is not known, they keep both languages.

func bodyTo(t *testing.T, box *alertMailbox, to string) string {
	t.Helper()
	for i, address := range box.to {
		if address == to {
			return box.bodies[i]
		}
	}
	t.Fatalf("nothing was sent to %s, only to %v", to, box.to)
	return ""
}

func TestAccountLetterIsInTheAccountsOwnLanguage(t *testing.T) {
	const english, turkish = "Nothing is deleted", "Hiçbir şey silinmez"
	f := newUsageFixture(t)
	box := stubAlertMail(t, true)
	ctx := context.Background()
	f.exec(t, `UPDATE users SET language = 'tr' WHERE id = 9702`)
	f.exec(t, `UPDATE users SET language = 'es' WHERE id = 9703`) // not offered now: English
	f.exec(t, `INSERT INTO notification_preferences (user_id, mode, extra_email) VALUES (9702, 'action', 'desk@example.com')`)
	if err := f.panel.setSetting(ctx, "notify.extra.account", "ops@example.com"); err != nil {
		t.Fatal(err)
	}
	setEndsAt(t, f, 9802, f.now.Add(3*24*time.Hour))
	if err := f.panel.raiseExpiryNotices(ctx, f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.panel.sendPendingAccountNotices(ctx); err != nil {
		t.Fatal(err)
	}
	// want: English in it, Turkish in it.
	for to, want := range map[string][2]bool{
		"matrix-reseller@example.test": {false, true},
		"matrix-customer@example.test": {true, false},
		// Never told a language.
		"matrix-admin@example.test": {true, true},
		// The panel does not know who reads these.
		"desk@example.com": {true, true},
		"ops@example.com":  {true, true},
	} {
		body := bodyTo(t, box, to)
		if got := [2]bool{strings.Contains(body, english), strings.Contains(body, turkish)}; got != want {
			t.Errorf("%s got English %v, Turkish %v:\n%s", to, got[0], got[1], body)
		}
	}
}

func TestAlertLetterIsInTheAdministratorsLanguage(t *testing.T) {
	p, db := metricsTestDB(t)
	box := stubAlertMail(t, true)
	seedAlertAdmin(t, db, "turkish", true)
	seedAlertAdmin(t, db, "unknown", true)
	seedAlertAdmin(t, db, "german", true)
	if _, err := db.Exec(`UPDATE users SET language = CASE username WHEN 'turkish' THEN 'tr' ELSE 'de' END WHERE username IN ('turkish', 'german')`); err != nil {
		t.Fatal(err)
	}
	openTestAlert(t, db, "cpu")
	p.sendPendingAlertMail(context.Background(), time.Now())
	one, both := bodyTo(t, box, "turkish@example.com"), bodyTo(t, box, "unknown@example.com")
	// English comes first in the letter with both; the Turkish part is the
	// whole of the administrator's own.
	turkish := strings.SplitN(one, "\n\n", 2)[0]
	if turkish == "" || strings.HasPrefix(both, turkish) || !strings.Contains(both, turkish) || !strings.Contains(one, "https://panel.example.test") {
		t.Fatalf("the one-language letter:\n%s\nboth:\n%s", one, both)
	}
	// A language the panel does not offer now: the English part alone.
	english := strings.SplitN(bodyTo(t, box, "german@example.com"), "\n\n", 2)[0]
	if english == "" || english == turkish || !strings.HasPrefix(both, english) {
		t.Fatalf("the letter to a reader of German:\n%s\nboth:\n%s", english, both)
	}
}

func TestLetterLanguage(t *testing.T) {
	for _, c := range [][4]string{
		// stored, the account's address, the address written to, language
		{"tr", "a@example.test", "A@example.test", "tr"},
		{"en", "a@example.test", "a@example.test", "en"},
		{"", "a@example.test", "a@example.test", ""},
		{"tr", "a@example.test", "desk@example.test", ""},
		{"es", "a@example.test", "a@example.test", "en"}, // stored, not offered now
		{"de", "a@example.test", "A@example.test", "en"},
		{"de", "a@example.test", "desk@example.test", ""},
		{"xx", "a@example.test", "a@example.test", "en"},
	} {
		if got := letterLanguage(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%v: %q", c, got)
		}
	}
	both := inReaderLanguage("", " / ", func(language string) string { return language })
	if both != "en / tr" || inReaderLanguage("tr", " / ", func(language string) string { return language }) != "tr" {
		t.Fatalf("both languages: %q", both)
	}
}

// A page of the release before, still open during an update, reads title_en,
// title_tr, text_en and text_tr.
func TestNoticeWordsKeepTheNamesAnOlderPageReads(t *testing.T) {
	raw, err := json.Marshal(accountNoticeWords{Title: languages.Words{"en": "T", "tr": "B", "es": "E"}, Text: languages.Words{"en": "t", "tr": "b", "es": "e"}})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"title_en": "T", "title_tr": "B", "title_es": "E", "text_en": "t", "text_tr": "b", "text_es": "e"} {
		if got[name] != want {
			t.Errorf("%s = %q", name, got[name])
		}
	}
}

// A door's page stays in English and Turkish for every browser that does not
// ask first for a further language the panel offers.
func TestPageLanguage(t *testing.T) {
	for _, header := range []string{"", "en-US,en;q=0.9", "tr-TR,tr;q=0.9", "xx", "de-DE,de;q=0.9", "es-MX"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Language", header)
		if got := pageLanguage(r); got != "" {
			t.Errorf("%q: %q", header, got)
		}
	}
	var both, one strings.Builder
	say := func(page *strings.Builder) func(string, string) {
		return func(language, mark string) { page.WriteString("<p" + mark + ">" + language + "</p>") }
	}
	writePageLanguages(&both, "", say(&both))
	writePageLanguages(&one, "es", say(&one))
	if both.String() != "<p>en</p><hr>\n<p lang=\"tr\">tr</p>" || one.String() != "<p>es</p>" {
		t.Fatalf("%q %q", both.String(), one.String())
	}
}

// CelikDBManager speaks English and Turkish; a person who reads the panel in
// another of its languages gets the tool in English instead of a refusal.
func TestDBManagerOpensInEnglishForALanguageItDoesNotSpeak(t *testing.T) {
	for body, want := range map[string]string{``: "", `{}`: "", `{"language":"en"}`: "en", `{"language":"tr"}`: "tr",
		`{"language":"es"}`: "en", `{"language":"ar"}`: "en"} {
		got, ok := dbmReadPassBody(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if !ok || got.language != want {
			t.Errorf("%q opens in %q %v, want %q", body, got.language, ok, want)
		}
	}
	for _, body := range []string{`{"language":"xx"}`, `{"language":""}`, `{"language":"es","x":1}`, `[]`} {
		if got, ok := dbmReadPassBody(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))); ok {
			t.Errorf("%q was accepted as %q", body, got.language)
		}
	}
}
