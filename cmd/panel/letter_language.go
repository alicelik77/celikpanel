package main

import (
	"strings"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The language of the letters the panel sends about an account. An account
// whose language is stored (users.language, the one last chosen in the panel's
// menu) gets them in that language alone. An account without one, and an
// address whose reader the panel does not know (a person's extra address, the
// administrator's address of an event group), gets them in English and Turkish
// together, as they always were.
//
// Panelin hesap mektuplarının dili: hesabın dili kayıtlıysa yalnız o dil;
// kayıtlı değilse ya da okuyan bilinmiyorsa İngilizce ve Türkçe birlikte.

// letterLanguage is the language of a letter to the address: the account's
// stored one for its own address, "" (both) for any other.
func letterLanguage(stored, own, to string) string {
	if !strings.EqualFold(strings.TrimSpace(own), strings.TrimSpace(to)) {
		return ""
	}
	return accountLanguage(stored)
}

// accountLanguage is the language an account's letters are in: English when
// the stored one is not offered now (it stays stored), "" when none is stored.
func accountLanguage(stored string) string {
	if stored == "" {
		return ""
	}
	return languages.Of(stored)
}

// inReaderLanguage is what say says in the reader's language, or in English
// and Turkish with between between them.
func inReaderLanguage(language, between string, say func(language string) string) string {
	if language == "" {
		return say("en") + between + say("tr")
	}
	return say(language)
}

// letterSubject is a subject about someone: "what: who", or "what / ne: who".
func letterSubject(language, who string, what func(language string) string) string {
	named := language
	if named == "" {
		named = "en"
	}
	return languages.Text(named, "letter.subjectOf", "what", inReaderLanguage(language, " / ", what), "who", who)
}
