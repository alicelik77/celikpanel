// Package languages is the panel server's list of languages and the texts the
// server itself writes to a person, by language: the letters of
// cmd/panel/account_mail.go and mailbox_recovery_mail.go.
//
// The list is the same as web/src/i18n/languages.ts; a test holds the two
// together (web/tests/languages.test.mjs). English and Turkish texts are written
// by hand (texts/en.json, texts/tr.json). Every other language's file is written
// by web/scripts/translations.mjs; each of its texts carries the fingerprint of
// the English one it was made from.
//
// Paket, panel sunucusunun dil listesi ve sunucunun kendisinin yazdığı
// metinlerdir. İngilizce ve Türkçe elle, ötekiler betikle yazılır.
package languages

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Language is one language of the panel. Ready is set when every text is
// translated; only a ready language is offered.
type Language struct {
	Code  string
	Ready bool
}

// All is the list, in the order of the web list.
var All = []Language{
	{Code: "tr", Ready: true},
	{Code: "en", Ready: true},
	{Code: "es"},
	{Code: "de"},
	{Code: "fr"},
	{Code: "pt"},
	{Code: "ru"},
	{Code: "zh"},
	{Code: "ar"},
}

// Offered returns the code of the offered language a tag or an Accept-Language
// value names first ("es-MX" is es), or "" when the panel does not offer it.
func Offered(tag string) string {
	code := strings.ToLower(strings.TrimSpace(tag))
	if end := strings.IndexAny(code, "-_,;"); end >= 0 {
		code = strings.TrimSpace(code[:end])
	}
	for _, language := range All {
		if language.Ready && language.Code == code {
			return code
		}
	}
	return ""
}

// Of is Offered with English for everything else.
func Of(tag string) string {
	if code := Offered(tag); code != "" {
		return code
	}
	return "en"
}

//go:embed texts/*.json
var files embed.FS

var texts = sync.OnceValue(func() map[string]map[string]string {
	all := map[string]map[string]string{}
	for _, language := range All {
		raw, err := files.ReadFile("texts/" + language.Code + ".json")
		if err != nil {
			continue // not translated yet: Text answers in English
		}
		words, err := decode(language.Code, raw)
		if err != nil {
			panic(fmt.Sprintf("languages: texts/%s.json: %v", language.Code, err))
		}
		all[language.Code] = words
	}
	return all
})

// decode reads a file of texts. A generated file holds [text, fingerprint].
func decode(code string, raw []byte) (map[string]string, error) {
	words := map[string]string{}
	if code == "en" || code == "tr" {
		return words, json.Unmarshal(raw, &words)
	}
	generated := map[string][2]string{}
	if err := json.Unmarshal(raw, &generated); err != nil {
		return nil, err
	}
	for key, entry := range generated {
		words[key] = entry[0]
	}
	return words, nil
}

// Text returns the text of a key in a language, English when that language does
// not have it, with its {name} places filled in one pass: a value is never read
// for places of its own. Values are name, value, name, value.
func Text(language, key string, values ...string) string {
	text, ok := texts()[language][key]
	if !ok {
		text = texts()["en"][key]
	}
	pairs := make([]string, len(values))
	copy(pairs, values)
	for i := 0; i+1 < len(pairs); i += 2 {
		pairs[i] = "{" + pairs[i] + "}"
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
