package support

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Every text of the pages and the mails is in texts/, one file per language with the same keys and the
// same {marks}; loadTexts refuses anything else.
//
//go:embed texts/*.json
var textFiles embed.FS

var languages = []string{"en", "tr"}

type texts map[string]map[string]string

func loadTexts() (texts, error) {
	all := texts{}
	for _, lang := range languages {
		raw, err := textFiles.ReadFile("texts/" + lang + ".json")
		if err != nil {
			return nil, err
		}
		var one map[string]string
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, fmt.Errorf("texts/%s.json: %w", lang, err)
		}
		all[lang] = one
	}
	for _, pair := range [][2]string{{"en", "tr"}, {"tr", "en"}} {
		for key, text := range all[pair[0]] {
			other, ok := all[pair[1]][key]
			if !ok || other == "" || marks(text) != marks(other) {
				return nil, fmt.Errorf("text %q of %s has no equal in %s", key, pair[0], pair[1])
			}
		}
	}
	return all, nil
}

var markPattern = regexp.MustCompile(`\{\w+\}`)

// marks lists a text's {name} marks, sorted.
func marks(s string) string {
	m := markPattern.FindAllString(s, -1)
	sort.Strings(m)
	return strings.Join(m, " ")
}

func language(code string) string {
	if code == "tr" {
		return "tr"
	}
	return "en"
}

// get is a text with values in place of its marks: get("tr", "key", "minutes", "5"). The values are put
// in in one pass, so a value is never read for marks itself.
func (t texts) get(lang, key string, pairs ...string) string {
	text, ok := t[lang][key]
	if !ok {
		return key
	}
	if len(pairs) == 0 {
		return text
	}
	vars := make([]string, len(pairs))
	copy(vars, pairs)
	for i := 0; i+1 < len(vars); i += 2 {
		vars[i] = "{" + vars[i] + "}"
	}
	return strings.NewReplacer(vars...).Replace(text)
}

// span says a number of days as a person would: 365 is 12 months.
func (t texts) span(lang string, days int) string {
	switch {
	case days%365 == 0:
		return t.get(lang, "span.months", "n", fmt.Sprint(days/365*12))
	case days == 1:
		return t.get(lang, "span.day")
	}
	return t.get(lang, "span.days", "n", fmt.Sprint(days))
}
