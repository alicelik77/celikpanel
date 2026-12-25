package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/languages"
)

// 24 Dec 2026: an alert's subject was cut at a letter count, in the middle of
// a word (and, for a reader without a language, in the middle of a letter).
func TestAnAlertsSubjectEndsAfterAWholeWord(t *testing.T) {
	long := pendingAlertMail{kind: "vpn_forward_owner_changed", subject: "wg0"}
	for _, language := range append([]string{""}, offeredCodes()...) {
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

// offeredCodes are the languages the panel offers now.
func offeredCodes() []string {
	var codes []string
	for _, language := range languages.All {
		if language.Ready {
			codes = append(codes, language.Code)
		}
	}
	return codes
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
			for _, language := range offeredCodes() {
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
