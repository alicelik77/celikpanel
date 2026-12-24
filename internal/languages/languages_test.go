package languages

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestOfferedNamesOnlyReadyLanguages(t *testing.T) {
	for tag, want := range map[string]string{
		"tr": "tr", "tr-TR,tr;q=0.9,en;q=0.8": "tr", " EN_us ": "en", "": "", "xx": "", "trx": "",
	} {
		if got := Offered(tag); got != want {
			t.Errorf("Offered(%q) = %q, want %q", tag, got, want)
		}
	}
	for _, language := range All {
		if got := Offered(language.Code) != ""; got != language.Ready {
			t.Errorf("%s: offered %v, ready %v", language.Code, got, language.Ready)
		}
		if !language.Ready && Of(language.Code) != "en" {
			t.Errorf("%s is not ready and is not read as English", language.Code)
		}
	}
}

func TestTextFillsItsPlacesOnceAndFallsBackToEnglish(t *testing.T) {
	got := Text("en", "account.emailChanged.body", "user", "{host}", "host", "panel.example.test")
	if !strings.HasPrefix(got, "The email address of the CelikPanel account {host} on panel.example.test was changed.") {
		t.Fatalf("a value was read for places: %q", got)
	}
	if Text("ar", "account.reset.subject") == "" || Text("xx", "account.reset.subject") != Text("en", "account.reset.subject") {
		t.Fatal("a language without the text does not answer in English")
	}
	if Text("tr", "account.reset.subject") != "CelikPanel parolanızı sıfırlayın" {
		t.Fatal("the Turkish text is not read")
	}
}

// Every language that is ready has every text, and every text of any language
// has the places of the English one.
func TestReadyLanguagesAreComplete(t *testing.T) {
	places := func(text string) string {
		found := regexp.MustCompile(`\{\w+\}`).FindAllString(text, -1)
		sort.Strings(found)
		return strings.Join(found, " ")
	}
	for _, language := range All {
		words := texts()[language.Code]
		for key, english := range texts()["en"] {
			text, ok := words[key]
			if !ok {
				if language.Ready {
					t.Errorf("%s has no %s", language.Code, key)
				}
				continue
			}
			if places(text) != places(english) {
				t.Errorf("%s %s: places %q, English has %q", language.Code, key, places(text), places(english))
			}
		}
	}
}
