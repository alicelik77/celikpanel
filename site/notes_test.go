package main

import (
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// asPublished says whether a page holds a text that is shown as it was
// published: a release's notes or the licence. The rules for the site's own
// words (truth_test.go) do not rewrite those; whoever writes them keeps to the
// rules there.
func asPublished(name string) bool {
	return name == "en/licence.html" || name == "lisans.html" ||
		strings.HasPrefix(name, "en/release-notes-") || strings.HasPrefix(name, "surum-notlari-")
}

// The product's repository is not a place a visitor can open: no page and no
// source of the site names an address in it. The feedback repository is public
// and stays.
func TestNoLinkIntoTheProductRepository(t *testing.T) {
	files, _ := rendered(t)
	for name, body := range files {
		for _, found := range productRepository(string(body)) {
			t.Errorf("%s names %s", name, found)
		}
	}
	err := filepath.WalkDir(".", func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || p == "notes_test.go" {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, found := range productRepository(string(raw)) {
			t.Errorf("site/%s names %s", filepath.ToSlash(p), found)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../SECURITY.md", "../download-portal/security.txt"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if found := productRepository(string(raw)); len(found) > 0 {
			t.Errorf("%s names %v", name, found)
		}
	}
	for address, private := range map[string]bool{
		"https://github.com/alicelik77/celikpanel":                                     true,
		"https://github.com/alicelik77/celikpanel.":                                    true,
		"https://github.com/alicelik77/celikpanel/releases":                            true,
		"https://GitHub.com/AliCelik77/CelikPanel/blob/main/LICENSE":                   true,
		"git@github.com:alicelik77/celikpanel.git":                                     true,
		"https://raw.githubusercontent.com/alicelik77/celikpanel/main/LICENSE":         true,
		"https://api.github.com/repos/alicelik77/celikpanel/releases":                  true,
		"https://github.com/celikbros/celikpanel":                                      true,
		"https://github.com/alicelik77/celikpanel-feedback":                            false,
		"https://github.com/alicelik77/celikpanel-feedback/issues/new?template=bug_en": false,
	} {
		if got := len(productRepository(address)) > 0; got != private {
			t.Errorf("%s: an address in the product's repository: %v, want %v", address, got, private)
		}
	}
}

// Every beta and rc of the changelog has its notes in both languages, linked
// from its row; an alpha has no notes link. The releases page names the
// current notes through the placeholder the portal builder fills: with the
// release get.sh pins, which a signed build requires to be the one it
// publishes, that address is a page of the site.
func TestNotesOfTheNewestRelease(t *testing.T) {
	files, _ := rendered(t)
	releases, _, err := loadRecords()
	if err != nil {
		t.Fatal(err)
	}
	changelog := map[string]string{"en": "en/changelog.html", "tr": "degisiklikler.html"}
	for _, release := range releases {
		stage, _, _ := releaseOrder(release.Version)
		for lang, page := range notesPaths(release.Version) {
			_, written := files[page]
			link := `href="` + view{Path: changelog[lang]}.href(page) + `"`
			linked := strings.Contains(string(files[changelog[lang]]), link)
			if want := stage > 0; written != want || linked != want {
				t.Errorf("%s: written %v, linked from the changelog %v, want %v", page, written, linked, want)
			}
		}
	}
	bootstrap, err := os.ReadFile(filepath.Join(portal, "get.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := pinnedVersion.FindSubmatch(bootstrap)
	if pin == nil {
		t.Fatal("get.sh pins no version")
	}
	for page, prefix := range map[string]string{"en/releases.html": "release-notes-", "surumler.html": "surum-notlari-"} {
		body := string(files[page])
		if !strings.Contains(body, `href="`+prefix+phVersion+`.html"`) {
			t.Errorf("%s does not link the current release's notes", page)
		}
		target := strings.TrimSuffix(page, "releases.html")
		if target == page {
			target = ""
		}
		if target += prefix + string(pin[1]) + ".html"; files[target] == nil {
			t.Errorf("%s leads to %s, which is not a page: the release has no changelog file or no notes", page, target)
		}
	}
}

var wordSpace = regexp.MustCompile(`\s+`)

// words are a page's visible words between its own head and foot.
func words(page []byte) string {
	body := string(page)
	if _, after, ok := strings.Cut(body, `<main id="main">`); ok {
		body, _, _ = strings.Cut(after, "</main>")
	}
	body = regexp.MustCompile(`</?(strong|a|code)\b[^>]*>`).ReplaceAllString(body, "")
	return strings.TrimSpace(wordSpace.ReplaceAllString(html.UnescapeString(anyTag.ReplaceAllString(body, " ")), " "))
}

// The licence stands on the site word for word.
func TestLicencePageIsTheLicence(t *testing.T) {
	files, _ := rendered(t)
	raw, err := os.ReadFile("../LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(wordSpace.ReplaceAllString(string(raw), " "))
	for _, page := range []string{"en/licence.html", "lisans.html"} {
		if !strings.HasSuffix(words(files[page]), want) {
			t.Errorf("%s does not end with the text of LICENSE", page)
		}
	}
}

// Every word of the notes is on their page: the marks of the Markdown and the
// two lines TestNotesWithoutOurRecord names aside,
// the page says what the file says, in its order.
func TestNotesPagesSayWhatTheNotesSay(t *testing.T) {
	files, _ := rendered(t)
	link := regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	mark := regexp.MustCompile("(?m)^#+ |^> ?|^ *- |^ *[0-9]+\\. |\\*\\*|`|^\\|[-|]+\\|$|\\|")
	number := regexp.MustCompile(`(^| )[0-9]+\. `)
	plain := func(s string) string {
		return strings.TrimSpace(wordSpace.ReplaceAllString(number.ReplaceAllString(wordSpace.ReplaceAllString(s, " "), " "), " "))
	}
	for _, version := range notesVersions() {
		for lang, page := range notesPaths(version) {
			raw, err := os.ReadFile(filepath.Join("..", notesFile(version, lang)))
			if err != nil {
				t.Fatal(err)
			}
			_, text, _ := strings.Cut(forVisitors(string(raw)), "\n")
			want := plain(mark.ReplaceAllString(link.ReplaceAllString(text, "$1"), " "))
			got := plain(strings.ReplaceAll(words(files[page]), "|", " "))
			// Bold marks between a word and its comma leave a space here only.
			tight := func(s string) string { return strings.ReplaceAll(s, " ", "") }
			if !strings.HasSuffix(tight(got), tight(want)) {
				t.Errorf("%s does not hold the whole text of %s", page, notesFile(version, lang))
			}
		}
	}
}

func convert(text string) (string, error) {
	m := &markdown{file: "docs/x.md", page: "en/release-notes-v0.1.0-beta.2.html", ids: map[string]bool{},
		pages: map[string]string{"docs/RELEASE-NOTES-v0.1.0-beta.1.md": "en/release-notes-v0.1.0-beta.1.html"}}
	doc, err := m.document("# v\n\n"+text, "v")
	if err != nil {
		return "", err
	}
	out := string(doc.Intro)
	for _, part := range doc.Parts {
		out += fmt.Sprintf("[%s|%s]%s", part.ID, part.Title, part.Body)
	}
	return out, nil
}

func TestNotesConverter(t *testing.T) {
	for text, want := range map[string]string{
		"One\ntwo **bold\nmore** `a <b>\nc`.":              "<p>One\ntwo <strong>bold\nmore</strong> <code>a &lt;b&gt; c</code>.</p>\n",
		"1 < 2 & \"x\" io_uring [object Object]":           "<p>1 &lt; 2 &amp; &#34;x&#34; io_uring [object Object]</p>\n",
		"## Bilinen sınırlar\n\n### It's a, b\n":           "[bilinen-sınırlar|Bilinen sınırlar]<h3 id=\"its-a-b\">It&#39;s a, b</h3>\n",
		"- one\n  goes on\n- two\n  - in\n    side\n\nEnd": "<ul>\n<li>one\ngoes on</li>\n<li>two\n<ul>\n<li>in\nside</li>\n</ul></li>\n</ul>\n<p>End</p>\n",
		"- a\n\n  b":                      "<ul>\n<li><p>a</p>\n<p>b</p></li>\n</ul>\n",
		"1. a\n2. b\n   c":                "<ol>\n<li>a</li>\n<li>b\nc</li>\n</ol>\n",
		"step\n85. goes on":               "<p>step\n85. goes on</p>\n",
		"> **Published** on\n> a day":     "<blockquote>\n<p><strong>Published</strong> on\na day</p>\n</blockquote>\n",
		"```sh\na <b\n\n  c\n```":         "<pre dir=\"ltr\" tabindex=\"0\"><code>a &lt;b&#10;&#10;  c</code></pre>\n",
		"| A | B |\n|---|---|\n| 1 | - |": "<div class=\"table\" tabindex=\"0\">\n<table>\n<thead>\n<tr><th scope=\"col\">A</th><th scope=\"col\">B</th></tr>\n</thead>\n<tbody>\n<tr><td>1</td><td>-</td></tr>\n</tbody>\n</table>\n</div>\n",
		"[notes](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits)":                                  "<p><a href=\"release-notes-v0.1.0-beta.1.html#known-limits\">notes</a></p>\n",
		"[a **file**](DECISIONS.md) [b](../README.md#x)":                                        "<p>a <strong>file</strong> b</p>\n",
		"[r](https://github.com/" + "alicelik77/celikpanel/releases) [e](https://e.test/a?b&c)": "<p>r <a href=\"https://e.test/a?b&amp;c\">e</a></p>\n",
	} {
		got, err := convert(text)
		if err != nil || got != want {
			t.Errorf("%q:\n got %q, %v\nwant %q", text, got, err, want)
		}
	}
	// What the converter does not know stops it, on the line where it stands
	// (the notes begin on line 3 here).
	for text, line := range map[string]int{
		"a\n<b>x</b>":                 4,
		"a &nbsp; b":                  3,
		"*slanted*":                   3,
		"_slanted_":                   3,
		"a\nb\n\n**open":              6,
		"`open":                       3,
		"![i](x.png)":                 3,
		"a\\*b":                       3,
		"see https://e.test/":         3,
		"[a](http://e.test/)":         3,
		"[a](javascript:x)":           3,
		"[a][b]":                      3,
		"[a]: https://e.test/":        3,
		"a  \nb":                      3,
		"a\tb":                        3,
		"* star":                      3,
		"Title\n---":                  4,
		"---":                         3,
		"    code":                    3,
		"#### deep":                   3,
		"## A\n\n## A":                5,
		"```\nx":                      3,
		"- a\nb":                      4,
		"2. a":                        3,
		"1. a\n3. b":                  4,
		"| A |\n| 1 |":                3,
		"| A | B |\n|---|---|\n| 1 |": 5,
		"> a\nb":                      4,
		"~~gone~~":                    3,
		"a <!-- hidden -->":           3,
		"- a\n  - b\n    <script>x":   5,
	} {
		if got, err := convert(text); err == nil || !strings.HasPrefix(err.Error(), fmt.Sprintf("docs/x.md:%d: ", line)) {
			t.Errorf("%q: %q, %v; want an error on line %d", text, got, err, line)
		}
	}
}

// A link to a part another version's notes do not have stops the generation.
func TestNotesAnchorsMustExist(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(version, text string) {
		for _, lang := range fullLanguages {
			if err := os.WriteFile(filepath.Join(root, notesFile(version, lang)), []byte("# "+version+"\n\n"+text+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	versions := []string{"v0.1.0-beta.2", "v0.1.0-beta.1"}
	write("v0.1.0-beta.1", "## Known limits")
	write("v0.1.0-beta.2", "[a](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits)")
	if _, err := loadNotes(root, versions); err != nil {
		t.Fatal(err)
	}
	write("v0.1.0-beta.2", "[a](RELEASE-NOTES-v0.1.0-beta.1.md#gone)")
	if _, err := loadNotes(root, versions); err == nil || !strings.Contains(err.Error(), "beta.2.tr.md:3: ") || !strings.Contains(err.Error(), "#gone") {
		t.Fatalf("a missing part was not refused: %v", err)
	}
}

// A page does not show our record of the publication or the link between the
// two files; the rest of the head stays, on its own line.
func TestNotesWithoutOurRecord(t *testing.T) {
	const text = "# v1\n\n[English](RELEASE-NOTES-v1.md)\n\n> **Yayımlandı:** commit\n> saat\n\n> A quote.\n\n## A\n\n> **Published** stays"
	const want = "# v1\n\n\n\n\n\n\n> A quote.\n\n## A\n\n> **Published** stays"
	if got := forVisitors(text); got != want {
		t.Errorf("%q, want %q", got, want)
	}
	files, _ := rendered(t)
	for name, body := range files {
		if strings.Contains(name, "release-notes-") || strings.Contains(name, "surum-notlari-") {
			for _, record := range []string{"<strong>Published</strong> on", "<strong>Yayımlandı", "GitHub pre-release at"} {
				if strings.Contains(string(body), record) {
					t.Errorf("%s shows %q", name, record)
				}
			}
		}
	}
}
