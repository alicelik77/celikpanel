// Package languages is the panel server's list of languages and the texts the
// server itself writes to a person, by language: its letters and notices, the
// sentences its answers carry to the screens, and its own pages. A text that a
// person reads has its key in texts/en.json and texts/tr.json, never its words
// in the code: that is how a translator is given it.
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
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// Language is one language of the panel. Ready is set when every text is
// translated; only a ready language is offered.
type Language struct {
	Code  string
	Ready bool
}

// All is the list, in the order of the web list. Spanish and German were
// offered in beta.9 to beta.11 and wait since 25 December 2026; their texts
// stay.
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

// Known says that a code is one of the list, offered or not: a page or a
// choice from the time it was offered may still name it.
func Known(code string) bool {
	for _, language := range All {
		if language.Code == code {
			return true
		}
	}
	return false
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
		text, language = texts()["en"][key], "en"
	}
	return fill(language, text, values)
}

// Words is one text in every offered language, by the language's code. It is
// what an answer carries: {"en": …, "tr": …}; the screen takes its reader's
// language, English when that is not there.
type Words map[string]string

// In is a text in every offered language.
func In(key string, values ...string) Words {
	return Each(func(language string) string { return Text(language, key, values...) })
}

// Each is what say says in every offered language: for a sentence that holds
// another one.
func Each(say func(language string) string) Words {
	words := Words{}
	for _, language := range All {
		if language.Ready {
			words[language.Code] = say(language.Code)
		}
	}
	return words
}

// Fill returns the words with more of their places filled.
func (w Words) Fill(values ...string) Words {
	filled := make(Words, len(w))
	for language, text := range w {
		filled[language] = fill(language, text, values)
	}
	return filled
}

// Of is the words in a language, English when they are not there.
func (w Words) Of(language string) string {
	if text := w[language]; text != "" {
		return text
	}
	return w["en"]
}

// HTML is the lang attribute of a page in a language ("" for English), with the
// reading direction where it is not from left to right.
func HTML(language string) string {
	switch language {
	case "":
		return `lang="en"`
	case "ar":
		return `lang="ar" dir="rtl"`
	}
	return `lang="` + language + `"`
}

// Accepted is the first offered language of an Accept-Language header, in the
// order the browser wrote it; English when there is none.
func Accepted(header string) string {
	for _, tag := range strings.Split(header, ",") {
		if code := Offered(tag); code != "" {
			return code
		}
	}
	return "en"
}

// fill puts the values into a text, as web/src/i18n/fill.ts does on the
// screens: {name}, and the form a count needs, {n|one=файл|few=файла|many=файлов}.
func fill(language, text string, values []string) string {
	if len(values) < 2 {
		return text
	}
	given := make(map[string]string, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		given[values[i]] = values[i+1]
	}
	return place.ReplaceAllStringFunc(text, func(whole string) string {
		name, forms, counted := strings.Cut(whole[1:len(whole)-1], "|")
		value, ok := given[name]
		if !ok {
			return whole
		}
		if !counted {
			return value
		}
		said := map[string]string{}
		for _, form := range strings.Split(forms, "|") {
			which, word, _ := strings.Cut(form, "=")
			said[which] = word
		}
		for _, which := range []string{countForm(language, value), "other", "many"} {
			if word, ok := said[which]; ok {
				return word
			}
		}
		return ""
	})
}

var place = regexp.MustCompile(`\{\w+(?:\|[^{}]*)?\}`)

// countForm is the name of the form a count takes in a language: what
// Intl.PluralRules answers on the screens (whole numbers up to a million).
func countForm(language, value string) string {
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return "other"
	}
	last, lastTwo := n%10, n%100
	switch language {
	case "zh":
		return "other"
	case "fr", "pt":
		if n <= 1 {
			return "one"
		}
	case "ru":
		switch {
		case last == 1 && lastTwo != 11:
			return "one"
		case last >= 2 && last <= 4 && (lastTwo < 12 || lastTwo > 14):
			return "few"
		}
		return "many"
	case "ar":
		switch {
		case n == 0:
			return "zero"
		case n == 1:
			return "one"
		case n == 2:
			return "two"
		case lastTwo >= 3 && lastTwo <= 10:
			return "few"
		case lastTwo >= 11:
			return "many"
		}
	default:
		if n == 1 {
			return "one"
		}
	}
	return "other"
}
