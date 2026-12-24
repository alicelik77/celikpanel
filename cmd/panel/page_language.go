package main

import (
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The database tools' doors answer on addresses of their own, without the
// panel's sign-in, so their pages know only what the browser says. They are
// written in English and Turkish together, as they always were, unless the
// browser asks first for a further language of the panel: then in that one.
//
// Veritabanı araçlarının kapılarındaki sayfalar İngilizce ve Türkçe birliktedir;
// tarayıcı önce panelin başka bir dilini istiyorsa yalnız o dildedir.

// pageLanguage is that further language, "" for the page in English and
// Turkish.
func pageLanguage(r *http.Request) string {
	if language := languages.Accepted(r.Header.Get("Accept-Language")); language != "en" && language != "tr" {
		return language
	}
	return ""
}

// writePageLanguages writes a page's text in its one language, or in English
// and Turkish under a rule. mark is the lang attribute of the Turkish part.
func writePageLanguages(page *strings.Builder, one string, say func(language, mark string)) {
	if one != "" {
		say(one, "")
		return
	}
	say("en", "")
	page.WriteString("<hr>\n")
	say("tr", ` lang="tr"`)
}
