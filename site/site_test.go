package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// The portal tree the generator writes into, as the repository holds it.
const portal = "../download-portal"

func rendered(t *testing.T) (map[string][]byte, map[string]map[string]bool) {
	t.Helper()
	files, used, err := render(false)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return files, used
}

func pageNames(files map[string][]byte) []string {
	var names []string
	for name := range files {
		if strings.HasSuffix(name, ".html") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// The committed pages are exactly what the generator writes now. When this
// fails, run `go run ./site` from the repository root and commit the result.
func TestCommittedSiteIsCurrent(t *testing.T) {
	files, _ := rendered(t)
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(portal, filepath.FromSlash(name)))
		if err != nil {
			t.Errorf("%s is not committed: %v (run `go run ./site`)", name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("download-portal/%s differs from what site/ generates (run `go run ./site`)", name)
		}
	}
	got, err := os.ReadFile(filepath.Join(portal, manifestName))
	if err != nil || !bytes.Equal(got, manifest(files)) {
		t.Errorf("download-portal/%s is not the manifest of the generated files (run `go run ./site`)", manifestName)
	}
	// No other page at the top level or in a language's folder: the builder
	// ships only listed pages.
	dirs := []string{"", "tr"}
	for _, lang := range languages {
		if folder := languageOf[lang].Folder; folder != "" {
			dirs = append(dirs, strings.TrimSuffix(folder, "/"))
		}
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(portal, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := path.Join(dir, entry.Name())
			if strings.HasSuffix(name, ".html") {
				if _, ok := files[name]; !ok {
					t.Errorf("download-portal/%s is a page the generator does not write", name)
				}
			}
		}
	}
}

// Turkish and English have the same keys, and the other seven exactly those
// their own pages use: a text cannot be missing in a language, or linger.
func TestCataloguesMatchAndAreUsed(t *testing.T) {
	_, used := rendered(t)
	text, err := loadCatalogues()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		for key, value := range text[lang] {
			if strings.TrimSpace(value) == "" {
				t.Errorf("%s.json: %q is empty", lang, key)
			}
			if !used[lang][key] && !(lang != full(lang) && sameEverywhere(text, key)) {
				t.Errorf("%s.json: %q is not used by any page", lang, key)
			}
			if lang == full(lang) {
				for _, other := range fullLanguages {
					if _, ok := text[other][key]; !ok {
						t.Errorf("%q is in %s.json but not in %s.json", key, lang, other)
					}
				}
			} else if _, ok := text["en"][key]; !ok && key != "common.english" {
				t.Errorf("%q is in %s.json but not in en.json", key, lang)
			}
			if strings.HasSuffix(key, "_html") {
				rest := allowedMarkup.ReplaceAllString(value, "")
				if strings.ContainsAny(rest, "<>") {
					t.Errorf("%s.json: %q carries markup outside the allowed inline elements", lang, key)
				}
			} else if strings.ContainsAny(value, "<>") {
				t.Errorf("%s.json: %q carries markup but is not an _html key", lang, key)
			}
		}
	}
	for _, page := range pages {
		need := languages
		if page.Key == "releases" || page.Key == "changelog" || page.Key == "problems" {
			need = fullLanguages
		}
		if len(page.Paths) != len(need) {
			t.Errorf("page %s exists in %d languages, not in %d", page.Key, len(page.Paths), len(need))
		}
		for _, lang := range need {
			if _, ok := page.Paths[lang]; !ok {
				t.Errorf("page %s has no %s version", page.Key, lang)
			}
		}
	}
}

// Every page says its language and direction, its own address, the same page
// in every language it exists in and English for all others; and its switch
// names each language in that language, as plain links that need no script.
func TestLanguagesOfAPage(t *testing.T) {
	files, _ := rendered(t)
	for _, page := range pages {
		for lang, out := range page.Paths {
			body, own := string(files[out]), languageOf[lang]
			want := []string{
				`<html lang="` + own.Tag + `"`,
				`<link rel="canonical" href="` + address(out) + `">`,
				`<link rel="alternate" hreflang="x-default" href="` + address(page.Paths["en"]) + `">`,
			}
			for other, target := range page.Paths {
				want = append(want, `<link rel="alternate" hreflang="`+languageOf[other].Tag+`" href="`+address(target)+`">`)
			}
			for _, needle := range want {
				if strings.Count(body, needle) != 1 {
					t.Errorf("%s: %d times %s", out, strings.Count(body, needle), needle)
				}
			}
			if rtl := strings.Contains(strings.SplitN(body, "\n", 3)[1], `dir="rtl"`); rtl != (lang == "ar") {
				t.Errorf("%s: right-to-left is %v", out, rtl)
			}
			if got := strings.Count(body, " data-set-lang="); got != len(page.Paths) {
				t.Errorf("%s: the switch lists %d languages, the page has %d", out, got, len(page.Paths))
			}
			for other, target := range page.Paths {
				named := regexp.MustCompile(`<a href="` + regexp.QuoteMeta(view{Path: out}.href(target)) + `"[^>]*>` + languageOf[other].Name + `</a>`)
				if !named.MatchString(body) {
					t.Errorf("%s: the switch does not lead to %s", out, target)
				}
			}
		}
	}
}

var (
	translatedCode   = regexp.MustCompile(`<code>.*?</code>`)
	translatedHost   = regexp.MustCompile(`[a-z0-9-]+(\.[a-z0-9-]+)*\.(net|org|com)(/[a-z/-]*[a-z])?`)
	translatedNumber = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)*`)
	decimalComma     = regexp.MustCompile(`([0-9]),([0-9])`)
	chineseMonth     = regexp.MustCompile(`[0-9]+ 月`)
	englishMonth     = regexp.MustCompile(`September|October`)
	productName      = regexp.MustCompile(`CelikPanel|CelikDBManager|Nginx|Postfix|Dovecot|Rspamd|Roundcube|BIND|PowerDNS|MariaDB|PostgreSQL|PHP-FPM|PHP|Node\.js|Python|SFTP|FTP|SSH|Ed25519|SHA-256|Debian|Ubuntu|Arch\b|Redis|Valkey|Memcached|SpamAssassin|Fail2ban|ClamAV|Netdata|WordPress|PrestaShop|Nextcloud|Drupal|Joomla|MediaWiki|OpenDKIM|ESM|LTS|AUR|DNS|SQL|amd64|certbot|Apache|Exim|phpMyAdmin|phpPgAdmin|cpmove|crontab|S3|Outlook|Thunderbird|AlmaLinux|Rocky Linux|RHEL`)
)

// How each language writes "optional".
var optionalIn = map[string]*regexp.Regexp{
	"de": regexp.MustCompile(`(?i)optional`),
	"fr": regexp.MustCompile(`(?i)facultati(f|ve)`),
	"cn": regexp.MustCompile(`可选(?:[^择]|$)`),
	"ar": regexp.MustCompile(`اختياري`),
	"ru": regexp.MustCompile(`(?i)необязат`),
	"es": regexp.MustCompile(`(?i)opcional`),
	"pt": regexp.MustCompile(`(?i)opciona(l|is)`),
}

// distinct are the different matches in a text, sorted.
func distinct(found []string) []string {
	found = slices.Clone(found)
	sort.Strings(found)
	return slices.Compact(found)
}

// What a translation may not change: the inline markup and the commands in it,
// the release placeholders, the addresses, the numbers, the product names and
// the word "optional". Each is compared with the English text key by key.
func TestTranslationsKeepTheFacts(t *testing.T) {
	text, err := loadCatalogues()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		if lang == full(lang) {
			continue
		}
		for key, value := range text[lang] {
			english, ok := text["en"][key]
			if !ok || key == "release.date" {
				continue // the seven show the release day as a date in digits
			}
			own := decimalComma.ReplaceAllString(value, "$1.$2")
			if lang == "cn" && englishMonth.MatchString(english) {
				own = chineseMonth.ReplaceAllString(own, "")
			}
			numbers := func(s string) []string {
				found := translatedNumber.FindAllString(s, -1)
				sort.Strings(found)
				return found
			}
			every := func(re *regexp.Regexp, s string) []string {
				found := re.FindAllString(s, -1)
				sort.Strings(found)
				return found
			}
			for what, pair := range map[string][2][]string{
				"numbers":      {numbers(english), numbers(own)},
				"markup":       {every(allowedMarkup, english), every(allowedMarkup, value)},
				"commands":     {every(translatedCode, english), every(translatedCode, value)},
				"placeholders": {every(placeholder, english), every(placeholder, value)},
				"addresses":    {distinct(translatedHost.FindAllString(english, -1)), distinct(translatedHost.FindAllString(value, -1))},
				"names":        {distinct(productName.FindAllString(english, -1)), distinct(productName.FindAllString(value, -1))},
			} {
				if !slices.Equal(pair[0], pair[1]) {
					t.Errorf("%s.json %q: the %s are %q, in English %q", lang, key, what, pair[1], pair[0])
				}
			}
			if optionalWord.MatchString(english) != optionalIn[lang].MatchString(value) {
				t.Errorf("%s.json %q: English and %s do not both say optional: %q", lang, key, lang, value)
			}
		}
	}
}

var (
	reference = regexp.MustCompile(`(href|src|srcset)="([^"]*)"`)
	idAttr    = regexp.MustCompile(` id="([^"]+)"`)
	tagToken  = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9]*)((?:\s+[a-zA-Z_:][-a-zA-Z0-9_:.]*(?:="[^"]*")?)*)\s*(/?)>`)
)

var voidElements = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

// The SVG elements the sprite writes self-closed.
var selfClosing = map[string]bool{"animate": true, "mpath": true, "path": true, "circle": true, "line": true, "polyline": true, "polygon": true, "rect": true, "ellipse": true}

// Elements a browser does not let a paragraph contain.
var blockElements = map[string]bool{"p": true, "div": true, "ul": true, "ol": true, "dl": true, "h1": true, "h2": true, "h3": true, "h4": true, "section": true, "article": true, "figure": true, "table": true, "pre": true, "details": true, "nav": true, "header": true, "footer": true, "form": true, "blockquote": true}

// Structure: every element closes in order, attributes are quoted, ids are
// unique, every image has a text alternative and its size, and the document
// declares its language.
func TestPagesAreWellFormed(t *testing.T) {
	files, _ := rendered(t)
	for _, name := range pageNames(files) {
		page := string(files[name])
		if !strings.HasPrefix(page, "<!doctype html>\n<html lang=\"") {
			t.Errorf("%s: no doctype or document language", name)
		}
		var stack []string
		for _, match := range tagToken.FindAllStringSubmatchIndex(page, -1) {
			closing, tag, selfClose := page[match[2]:match[3]] == "/", strings.ToLower(page[match[4]:match[5]]), page[match[8]:match[9]] == "/"
			switch {
			case closing:
				if len(stack) == 0 || stack[len(stack)-1] != tag {
					t.Errorf("%s: </%s> closes %v", name, tag, stack)
					stack = nil
					continue
				}
				stack = stack[:len(stack)-1]
			case voidElements[tag], selfClose && selfClosing[tag]:
			case selfClose:
				t.Errorf("%s: <%s/> is not a void element", name, tag)
			default:
				if blockElements[tag] && slices.Contains(stack, "p") {
					t.Errorf("%s: <%s> inside <p> (the browser ends the paragraph early): %v", name, tag, stack)
				}
				stack = append(stack, tag)
			}
		}
		if len(stack) != 0 {
			t.Errorf("%s: unclosed elements %v", name, stack)
		}
		if strings.Count(page, "<") != strings.Count(page, ">") {
			t.Errorf("%s: an angle bracket in text is not escaped", name)
		}
		seen := map[string]bool{}
		for _, id := range idAttr.FindAllStringSubmatch(page, -1) {
			if seen[id[1]] {
				t.Errorf("%s: duplicate id %q", name, id[1])
			}
			seen[id[1]] = true
		}
		for _, img := range regexp.MustCompile(`<img [^>]*>`).FindAllString(page, -1) {
			for _, attribute := range []string{` alt="`, ` width="`, ` height="`} {
				if !strings.Contains(img, attribute) {
					t.Errorf("%s: an image without%s: %s", name, attribute, img)
				}
			}
		}
	}
}

// The Content-Security-Policy the portal sends (download-portal/.htaccess)
// allows only the site's own scripts, styles, images and fonts: no inline
// script, no style attribute, no event handler, nothing from outside.
func TestPagesKeepToTheContentSecurityPolicy(t *testing.T) {
	htaccess, err := os.ReadFile(filepath.Join(portal, ".htaccess"))
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"script-src 'self'", "style-src 'self'", "img-src 'self'", "font-src 'self'", "default-src 'none'"} {
		if !bytes.Contains(htaccess, []byte(rule)) {
			t.Fatalf(".htaccess no longer sends %q; review this test", rule)
		}
	}
	files, _ := rendered(t)
	inlineScript := regexp.MustCompile(`<script(?:\s[^>]*)?>[^<]`)
	handler := regexp.MustCompile(`\son[a-z]+="`)
	for _, name := range pageNames(files) {
		page := string(files[name])
		switch {
		case inlineScript.MatchString(page):
			t.Errorf("%s: inline script", name)
		case strings.Contains(page, " style=\"") || strings.Contains(page, "<style"):
			t.Errorf("%s: inline style", name)
		case handler.MatchString(page):
			t.Errorf("%s: inline event handler", name)
		}
		for _, script := range regexp.MustCompile(`<script[^>]*>`).FindAllString(page, -1) {
			if !strings.Contains(script, ` src="`) {
				t.Errorf("%s: script without src: %s", name, script)
			}
		}
		for _, ref := range references(page) {
			target, err := url.Parse(ref[1])
			if err != nil {
				t.Errorf("%s: unparsable address %q", name, ref[1])
				continue
			}
			if target.Scheme != "" && regexp.MustCompile(`\.(css|js|woff2|webp|png|svg|jpg)$`).MatchString(target.Path) {
				t.Errorf("%s: loads %s from outside the site", name, ref[1])
			}
		}
	}
	for _, name := range assetFiles {
		if strings.HasSuffix(name, ".css") && bytes.Contains(files["assets/"+name], []byte("@import")) {
			t.Errorf("assets/%s imports another stylesheet", name)
		}
	}
}

// Every relative address resolves to a generated file, to a file the portal
// ships, or to the membership pages; every in-page anchor exists.
func TestLinksResolve(t *testing.T) {
	files, _ := rendered(t)
	ids := map[string]map[string]bool{}
	for _, name := range pageNames(files) {
		ids[name] = map[string]bool{}
		for _, id := range idAttr.FindAllStringSubmatch(string(files[name]), -1) {
			ids[name][id[1]] = true
		}
	}
	exists := func(target string) bool {
		if _, ok := files[target]; ok {
			return true
		}
		if target == "release-signing-ed25519.pem" {
			// The builder publishes the tracked key at the site root.
			_, err := os.Stat("../deploy/release-signing-ed25519.pem")
			return err == nil
		}
		info, err := os.Stat(filepath.Join(portal, filepath.FromSlash(target)))
		return err == nil && !info.IsDir()
	}
	for _, name := range pageNames(files) {
		page := string(files[name])
		for _, ref := range references(page) {
			raw := ref[1]
			if strings.Contains(raw, "@@CP_") {
				if !strings.HasPrefix(raw, "/releases/") && !strings.HasPrefix(raw, "@@CP_") && !strings.HasPrefix(raw, "https://github.com/alicelik77/celikpanel/blob/main/docs/RELEASE-NOTES-") {
					t.Errorf("%s: unexpected placeholder address %q", name, raw)
				}
				continue
			}
			target, err := url.Parse(strings.ReplaceAll(raw, "&amp;", "&"))
			if err != nil {
				t.Errorf("%s: %q: %v", name, raw, err)
				continue
			}
			if target.Scheme == "https" && target.Host == "celikpanel.net" {
				// A page's own address and its versions in other languages.
				own := strings.TrimPrefix(target.Path, "/")
				if own == "" || strings.HasSuffix(own, "/") {
					own += "index.html"
				}
				if _, ok := files[own]; !ok {
					t.Errorf("%s: %q is no page of the site", name, raw)
				}
				continue
			}
			if target.Scheme == "https" {
				if target.Host != "github.com" {
					t.Errorf("%s: links an unexpected host %q", name, target.Host)
				}
				if target.Host == "github.com" && strings.HasPrefix(target.Path, "/alicelik77/celikpanel/blob/main/") {
					file := strings.TrimPrefix(target.Path, "/alicelik77/celikpanel/blob/main/")
					if _, err := os.Stat(filepath.Join("..", filepath.FromSlash(file))); err != nil {
						t.Errorf("%s: links a repository file that does not exist: %s", name, file)
					}
				}
				continue
			}
			if target.Scheme != "" {
				t.Errorf("%s: unexpected address %q", name, raw)
				continue
			}
			resolved := name
			if target.Path != "" {
				resolved = path.Join(path.Dir(name), target.Path)
				if strings.HasPrefix(resolved, "..") {
					t.Errorf("%s: %q leaves the site", name, raw)
					continue
				}
				if strings.HasSuffix(target.Path, "/") || target.Path == "." || target.Path == "./" {
					resolved = path.Join(resolved, "index.html")
				}
			}
			switch {
			case resolved == "account/index.html":
				if _, err := os.Stat(filepath.Join(portal, "account", "index.php")); err != nil {
					t.Errorf("%s: the membership pages are missing", name)
				}
				if action := target.Query().Get("action"); action != "login" && action != "register" && action != "terms" {
					t.Errorf("%s: unknown account action %q", name, action)
				}
			case !exists(resolved):
				t.Errorf("%s: %q points to %s, which does not exist", name, raw, resolved)
			case target.Fragment != "" && strings.HasSuffix(resolved, ".html"):
				if target, ok := ids[resolved]; ok && !target[strings.SplitN(raw, "#", 2)[1]] {
					t.Errorf("%s: %q names an anchor that %s does not have", name, raw, resolved)
				}
			}
		}
	}
}

// The release placeholders are the ones the builder fills, the signed block
// is well formed, and the pages that show the release carry it.
func TestReleasePlaceholders(t *testing.T) {
	files, _ := rendered(t)
	for _, name := range pageNames(files) {
		page := files[name]
		for _, found := range placeholdersIn(page) {
			if !knownPlaceholders[found] {
				t.Errorf("%s: unknown placeholder %s", name, found)
			}
		}
		if split := bytes.Count(page, []byte("CP_")) - bytes.Count(page, []byte("@@CP_")); split != 0 {
			t.Errorf("%s: %d placeholders the builder cannot find", name, split)
		}
		if err := signedBlocksWellFormed(page); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	builder, err := os.ReadFile("../deploy/build-download-portal.sh")
	if err != nil {
		t.Fatal(err)
	}
	for found := range knownPlaceholders {
		if !bytes.Contains(builder, []byte(found)) {
			t.Errorf("deploy/build-download-portal.sh does not fill %s", found)
		}
	}
	for _, name := range []string{"en/releases.html", "surumler.html"} {
		page := string(files[name])
		for _, want := range []string{phVersion, phSHA256, phCommit, phArchiveURL, signedStart} {
			if !strings.Contains(page, want) {
				t.Errorf("%s does not show %s", name, want)
			}
		}
	}
	filled := string(fillRelease(files["en/releases.html"], release{Version: "v1.2.3", Commit: "c", CommitShort: "c", SHA256: "s"}))
	if placeholder.MatchString(filled) || strings.Contains(filled, "cp:") {
		t.Error("the preview's substitution leaves a placeholder or marker")
	}
}

// The files the pages show are present: the panel screens in both languages at
// the size the pages declare, and the typefaces. No other screen lies beside
// them: a file no page shows would be published all the same.
func TestRequiredFilesArePresent(t *testing.T) {
	files, _ := rendered(t)
	expected := map[string]bool{}
	for name, size := range parts {
		sizes := map[string][2]int{"": {size[0], size[1]}, "-2x": {2 * size[0], 2 * size[1]}}
		if size[2] > 0 {
			sizes["-phone"] = [2]int{size[2], size[3]}
		}
		for suffix, want := range sizes {
			expected[name+"-light"+suffix+".webp"] = true
			file := filepath.Join(portal, "assets", "shots", name+"-light"+suffix+".webp")
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Errorf("panel screen missing: %v", err)
				continue
			}
			width, height, err := webpSize(raw)
			if err != nil || width != want[0] || height != want[1] {
				t.Errorf("%s: %dx%d (%v), the page declares %dx%d", file, width, height, err, want[0], want[1])
			}
			if len(raw) > 120*1024 {
				t.Errorf("%s weighs %d bytes; keep a screen under 120 KiB", file, len(raw))
			}
		}
	}
	present, err := os.ReadDir(filepath.Join(portal, "assets", "shots"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range present {
		if !expected[entry.Name()] {
			t.Errorf("assets/shots/%s is not a screen of the site", entry.Name())
		}
		shown := false
		for name, body := range files {
			shown = shown || strings.HasSuffix(name, ".html") && bytes.Contains(body, []byte("assets/shots/"+entry.Name()))
		}
		if !shown {
			t.Errorf("no page shows assets/shots/%s", entry.Name())
		}
	}
	for _, font := range []string{"overpass-latin.woff2", "overpass-latin-ext.woff2", "overpass-mono-latin.woff2", "overpass-mono-latin-ext.woff2", "OFL-Overpass.txt", "OFL-OverpassMono.txt"} {
		if _, err := os.Stat(filepath.Join(portal, "assets", "fonts", font)); err != nil {
			t.Errorf("typeface file missing: %v", err)
		}
	}
	// The styles a page loads: the shared sheet plus its own.
	for _, own := range []string{"home.css", "pages.css"} {
		if size := len(files["assets/public.css"]) + len(files["assets/"+own]); size > 40*1024 {
			t.Errorf("public.css with %s is %d bytes; the budget is 40 KiB", own, size)
		}
	}
}

// No published address dies: every page the site had in two languages is still
// there, as a small page that leads to the new address and names it as the
// real one. The list is written out here, so that a change of `moved` cannot
// drop one unseen.
func TestOldAddressesAreKept(t *testing.T) {
	files, _ := rendered(t)
	for old, target := range map[string]string{
		"technical-details.html":  "en/technical-details.html",
		"pricing.html":            "en/pricing.html",
		"download.html":           "en/download.html",
		"systems.html":            "en/systems.html",
		"releases.html":           "en/releases.html",
		"changelog.html":          "en/changelog.html",
		"problems.html":           "en/problems.html",
		"technical.html":          "en/download.html#how",
		"tr/index.html":           "../",
		"tr/teknik-bilgiler.html": "../teknik-bilgiler.html",
		"tr/fiyat.html":           "../fiyat.html",
		"tr/indir.html":           "../indir.html",
		"tr/sistemler.html":       "../sistemler.html",
		"tr/surumler.html":        "../surumler.html",
		"tr/degisiklikler.html":   "../degisiklikler.html",
		"tr/sorunlar.html":        "../sorunlar.html",
	} {
		page := string(files[old])
		public := address(strings.SplitN(path.Join(path.Dir(old), target), "#", 2)[0])
		if target == "../" {
			public = "https://celikpanel.net/"
		}
		for _, want := range []string{
			`data-to="` + target + `"`,
			`href="` + target + `"`,
			`http-equiv="refresh" content="0; url=` + target + `"`,
			`<link rel="canonical" href="` + public + `">`,
			"assets/boot.js",
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s", old, want)
			}
		}
		if len(page) > 2048 {
			t.Errorf("%s weighs %d bytes; it only leads on", old, len(page))
		}
	}
	for _, item := range moved {
		if _, ok := files[item.Path]; !ok {
			t.Errorf("%s is not written", item.Path)
		}
	}
	// A part of the old page goes along (problems.html#CP-2026-1), and the old
	// English home's parts, whose address is Turkish now, lead to the English
	// home.
	boot := string(files["assets/boot.js"])
	for _, want := range []string{"data-to", "location.hash", "features|free|install"} {
		if !strings.Contains(boot, want) {
			t.Errorf("boot.js does not handle %s", want)
		}
	}
	// No visitor is sent to another language because of the browser's.
	if strings.Contains(boot, "navigator.language") {
		t.Error("boot.js reads the browser's language; public.js only offers it")
	}
}

// webpSize reads the canvas size of a lossy, lossless or extended WebP.
func webpSize(raw []byte) (int, int, error) {
	if len(raw) < 30 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("not a WebP file")
	}
	switch string(raw[12:16]) {
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(raw[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(raw[28:30]) & 0x3fff), nil
	case "VP8L":
		bits := binary.LittleEndian.Uint32(raw[21:25])
		return int(bits&0x3fff) + 1, int((bits>>14)&0x3fff) + 1, nil
	case "VP8X":
		width := int(raw[24]) | int(raw[25])<<8 | int(raw[26])<<16
		height := int(raw[27]) | int(raw[28])<<8 | int(raw[29])<<16
		return width + 1, height + 1, nil
	}
	return 0, 0, fmt.Errorf("unknown WebP chunk %q", raw[12:16])
}

// references lists every address a page names, as [attribute value, address]
// pairs; each candidate of a srcset is its own address.
func references(page string) [][]string {
	var result [][]string
	for _, match := range reference.FindAllStringSubmatch(page, -1) {
		if match[1] != "srcset" {
			result = append(result, []string{match[2], match[2]})
			continue
		}
		for _, candidate := range strings.Split(match[2], ",") {
			fields := strings.Fields(candidate)
			if len(fields) > 0 {
				result = append(result, []string{fields[0], fields[0]})
			}
		}
	}
	return result
}
