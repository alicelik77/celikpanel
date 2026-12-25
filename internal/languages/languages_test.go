package languages

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestOfferedNamesOnlyReadyLanguages(t *testing.T) {
	for tag, want := range map[string]string{
		"tr": "tr", "tr-TR,tr;q=0.9,en;q=0.8": "tr", " EN_us ": "en", "": "", "xx": "", "trx": "", "es-MX": "", "de": "",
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
		if !Known(language.Code) {
			t.Errorf("%s is not known", language.Code)
		}
	}
	if Known("xx") || Known("") {
		t.Error("a code that is no language is known")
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

// Every language that is ready has every text, with the places of the English
// one. A language that waits fails nothing: its texts are caught up before it is
// offered.
func TestReadyLanguagesAreComplete(t *testing.T) {
	places := func(text string) string {
		found := regexp.MustCompile(`\{\w+\}`).FindAllString(text, -1)
		sort.Strings(found)
		return strings.Join(found, " ")
	}
	for _, language := range All {
		if !language.Ready {
			continue
		}
		words := texts()[language.Code]
		for key, english := range texts()["en"] {
			text, ok := words[key]
			if !ok {
				t.Errorf("%s has no %s", language.Code, key)
				continue
			}
			if places(text) != places(english) {
				t.Errorf("%s %s: places %q, English has %q", language.Code, key, places(text), places(english))
			}
		}
	}
}

// Words hold every offered language, and a value given to them is never read
// for places of its own.
func TestWordsHoldEveryOfferedLanguage(t *testing.T) {
	words := In("alert.certificate_expired", "subject", "{subject}")
	for _, language := range All {
		if _, ok := words[language.Code]; ok != language.Ready {
			t.Errorf("%s: in the words %v, ready %v", language.Code, ok, language.Ready)
		}
	}
	if !strings.Contains(words["en"], "{subject}") {
		t.Fatalf("a value was read for places: %q", words["en"])
	}
	if words.Of("xx") != words["en"] || words.Of("tr") != words["tr"] {
		t.Fatal("a language the words do not have is not read in English")
	}
	waiting := Words{"en": "Wait {n} for {who}"}
	if got := waiting.Fill("n", "3")["en"]; got != "Wait 3 for {who}" || waiting["en"] != "Wait {n} for {who}" {
		t.Fatalf("filling left %q and %q", got, waiting["en"])
	}
}

// The forms of a count are those the screens write (web/src/i18n/fill.ts).
func TestACountTakesTheFormItsLanguageNeeds(t *testing.T) {
	text := "{n} {n|zero=Z|one=O|two=T|few=F|many=M|other=X}"
	for language, want := range map[string]string{
		"en": "0 X,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"tr": "0 X,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"es": "0 X,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"de": "0 X,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"fr": "0 O,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"pt": "0 O,1 O,2 X,5 X,11 X,21 X,100 X,103 X",
		"zh": "0 X,1 X,2 X,5 X,11 X,21 X,100 X,103 X",
		"ru": "0 M,1 O,2 F,5 M,11 M,21 O,100 M,103 F",
		"ar": "0 Z,1 O,2 T,5 F,11 M,21 M,100 X,103 F",
	} {
		var got []string
		for _, n := range []string{"0", "1", "2", "5", "11", "21", "100", "103"} {
			got = append(got, fill(language, text, []string{"n", n}))
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s: %s, want %s", language, strings.Join(got, ","), want)
		}
	}
}

func TestAcceptedTakesTheFirstOfferedLanguage(t *testing.T) {
	for header, want := range map[string]string{
		"": "en", "tr-TR,tr;q=0.9,en;q=0.8": "tr", "xx,tr;q=0.9": "tr", "xx": "en", "en-GB,tr": "en",
		// Not offered now: English, or the next one the browser asks for.
		"de-DE,de;q=0.9": "en", "es": "en", "de,tr;q=0.8": "tr",
	} {
		if got := Accepted(header); got != want {
			t.Errorf("Accepted(%q) = %q, want %q", header, got, want)
		}
	}
}

// Every text the server names in its code exists, and every text there is has
// a place in the code that names it: a translator is never given a sentence
// nobody reads, and nobody reads an empty one.
func TestEveryTextIsNamedInTheCode(t *testing.T) {
	names := regexp.MustCompile(`"((?:[a-z][A-Za-z0-9_]*\.)+[A-Za-z0-9_]*)"`)
	named, starts := map[string]bool{}, map[string]bool{}
	read := func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.Contains(filepath.ToSlash(path), "internal/languages/") || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(source), "internal/languages") {
			return nil
		}
		for _, found := range names.FindAllStringSubmatch(string(source), -1) {
			if strings.HasSuffix(found[1], ".") {
				starts[found[1]] = true
			} else {
				named[found[1]] = true
			}
		}
		return nil
	}
	for _, folder := range []string{"../../cmd", "../../internal"} {
		if err := filepath.WalkDir(folder, read); err != nil {
			t.Fatal(err)
		}
	}
	for key := range texts()["en"] {
		found := named[key]
		for start := range starts {
			found = found || strings.HasPrefix(key, start)
		}
		if !found {
			t.Errorf("no code names %s", key)
		}
	}
	for name := range named {
		area, _, _ := strings.Cut(name, ".")
		if _, ok := texts()["en"][name]; !ok && areas()[area] {
			t.Errorf("the code names %s, which has no text", name)
		}
	}
}

// areas are the first words of the keys.
func areas() map[string]bool {
	found := map[string]bool{}
	for key := range texts()["en"] {
		area, _, _ := strings.Cut(key, ".")
		found[area] = true
	}
	return found
}
