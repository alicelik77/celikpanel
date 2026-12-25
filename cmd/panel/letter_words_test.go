package main

import (
	"bytes"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/languages"
)

// 24 Dec 2026: an alert's subject was cut at a letter count, in the middle of
// a word (and, for a reader without a language, in the middle of a letter).
func TestAnAlertsSubjectEndsAfterAWholeWord(t *testing.T) {
	long := pendingAlertMail{kind: "vpn_forward_owner_changed", subject: "wg0"}
	for _, language := range []string{"", "en", "tr", "es", "de"} {
		subject, body := alertMailText(language, []pendingAlertMail{long}, "server1.example.test", "https://server1.example.test:1923")
		if !utf8.ValidString(subject) || utf8.RuneCountInString(subject) > alertSubjectLetters || strings.ContainsAny(subject, "\r\n") {
			t.Fatalf("%q: subject %q", language, subject)
		}
		kept, short := strings.CutSuffix(subject, "...")
		if !short {
			t.Fatalf("%q: the test's alert is not long enough: %q", language, subject)
		}
		named := language
		if named == "" {
			named = "en"
		}
		words := alertWords(long).Of(named)
		if last := kept[strings.LastIndex(kept, " ")+1:]; !wholeWordIn(words, last) {
			t.Fatalf("%q: the subject ends inside a word: %q", language, subject)
		}
		if !strings.Contains(body, words) {
			t.Fatalf("%q: the letter does not say the whole alert", language)
		}
	}
	if got := shortSubject("short"); got != "short" {
		t.Fatalf("a short subject changed: %q", got)
	}
	if got := shortSubject(strings.Repeat("ş", 200)); utf8.RuneCountInString(got) != alertSubjectLetters || !utf8.ValidString(got) {
		t.Fatalf("one long word: %q", got)
	}
}

// Chinese is written without spaces: its subject ends after a character, never
// at a space far before it, and with no mark left hanging.
func TestAChineseSubjectIsCutNearItsEnd(t *testing.T) {
	got := shortSubject("server1.example.test " + strings.Repeat("服务已停止，请检查。", 30))
	kept, short := strings.CutSuffix(got, "...")
	if letters := utf8.RuneCountInString(got); !short || letters > alertSubjectLetters || letters < alertSubjectLetters-5 || !utf8.ValidString(got) {
		t.Fatalf("%d letters: %q", letters, got)
	}
	if strings.HasSuffix(kept, "，") || strings.HasSuffix(kept, "。") {
		t.Fatalf("a mark is left at the end: %q", got)
	}
}

// Letters of every language travel as plain ASCII in short lines and arrive as
// they were written.
func TestALetterInRussianOrChineseArrivesAsWritten(t *testing.T) {
	for subject, body := range map[string]string{
		strings.Repeat("Служба остановлена на server1.example.test, ", 4): strings.Repeat("Проверьте службу на странице «Мониторинг». ", 60) + "\n\nhttps://server1.example.test:1923",
		strings.Repeat("服务已停止，请检查。", 14):                                  strings.Repeat("服务器上的服务已停止，请在面板中检查。", 80) + "\n\nhttps://server1.example.test:1923",
	} {
		raw, err := buildAccountMail(accountMailSetup{from: "panel@example.test", domain: "example.test", host: "server1.example.test"}, "ada@example.test",
			accountMailContent{kind: accountMailAlert, subject: subject, body: body}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(raw), "\r\n") {
			if len(line) > len("Subject: ")+75 || strings.ContainsFunc(line, func(r rune) bool { return r > 126 }) {
				t.Fatalf("a line of %d bytes: %q", len(line), line)
			}
		}
		message, err := mail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject")); err != nil || got != subject {
			t.Fatalf("subject %q, %v", got, err)
		}
		read, err := io.ReadAll(quotedprintable.NewReader(message.Body))
		if err != nil || strings.TrimSpace(strings.ReplaceAll(string(read), "\r\n", "\n")) != body {
			t.Fatalf("body %q, %v", read, err)
		}
	}
}

func wholeWordIn(text, word string) bool {
	for _, field := range strings.Fields(text) {
		if strings.TrimRight(field, ",;:.(-–—") == word {
			return true
		}
	}
	return false
}

// 24 Dec 2026: a limit's letter told a reseller to ask "the provider", who he
// is himself. Each reader is told who can give more.
func TestALimitsLetterNamesWhoCanGiveThisReaderMore(t *testing.T) {
	ofCustomer := usageNoticeBody{Subscription: "Small", Owner: "cust1", Reseller: "res1", UsedBytes: 100 * mib, LimitBytes: 100 * mib, Cause: "subscription"}
	own := ofCustomer
	own.Owner, own.Reseller = "res1", ""
	pool := ofCustomer
	pool.Cause = trafficCausePool
	for _, c := range []struct {
		audience string
		body     usageNoticeBody
		want     string
	}{
		{audienceCustomer, ofCustomer, "customer"},
		{audienceReseller, ofCustomer, "raise"},
		{audienceReseller, own, "reseller"},
		{audienceReseller, pool, "reseller"},
		{audienceAdministrator, ofCustomer, "raise"},
		{audienceAdministrator, pool, "raise"},
	} {
		for _, kind := range []string{noticeTraffic80, noticeTraffic100, noticeDisk80, noticeDisk100, noticeDiskSuspended} {
			head := "usage.act."
			if kind == noticeDiskSuspended {
				head = "usage.actSuspended."
			}
			for _, language := range []string{"en", "tr", "es", "de"} {
				_, letter := usageNoticeMail(language, kind, c.audience, c.body, "https://server1.example.test:1923")
				for _, act := range []string{"customer", "reseller", "raise"} {
					if said := strings.Contains(letter, languages.Text(language, head+act)); said != (act == c.want) {
						t.Fatalf("%s to a %s (%s): %q said=%v in:\n%s", kind, c.audience, language, act, said, letter)
					}
				}
				if strings.Contains(letter, "{") {
					t.Fatalf("%s (%s): an unfilled word:\n%s", kind, language, letter)
				}
			}
		}
	}
}
