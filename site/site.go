package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed templates/*.html text/*.json assets/* changelog/*.json problems.json
var sources embed.FS

// language is one language of the site: the folder its pages live in (the root
// for Turkish), the tag a browser reads, its own name in the language switch
// and the direction it is written in.
type language struct {
	Folder, Tag, Name, Dir string
}

// The languages, in the order the language switch shows them.
var languages = []string{"tr", "en", "de", "fr", "cn", "ar", "ru", "es", "pt"}

var languageOf = map[string]language{
	"tr": {"", "tr", "Türkçe", "ltr"},
	"en": {"en/", "en", "English", "ltr"},
	"de": {"de/", "de", "Deutsch", "ltr"},
	"fr": {"fr/", "fr", "Français", "ltr"},
	"cn": {"cn/", "zh-Hans", "简体中文", "ltr"},
	"ar": {"ar/", "ar", "العربية", "rtl"},
	"ru": {"ru/", "ru", "Русский", "ltr"},
	"es": {"es/", "es", "Español", "ltr"},
	"pt": {"pt/", "pt", "Português", "ltr"},
}

// Turkish and English carry the whole site and are the languages of the
// guide, the account, the support form and the panel's own screens.
var fullLanguages = []string{"tr", "en"}

// full is the language of those parts for a page in lang: Turkish for the
// Turkish pages, English for all others.
func full(lang string) string {
	if lang == "tr" {
		return "tr"
	}
	return "en"
}

// Every page: its key (template and catalogue prefix) and its output path per
// language. Turkish is the root of the site and keeps its own file names;
// every other language lives in its folder under the English ones. A page that
// exists in Turkish and English only is linked in English by the others.
var pages = append([]sitePage{
	{"home", inEvery("index.html", "index.html")},
	{"technical", inEvery("teknik-bilgiler.html", "technical-details.html")},
	{"pricing", inEvery("fiyat.html", "pricing.html")},
	{"download", inEvery("indir.html", "download.html")},
	{"systems", inEvery("sistemler.html", "systems.html")},
	{"releases", map[string]string{"en": "en/releases.html", "tr": "surumler.html"}},
	{"changelog", map[string]string{"en": "en/changelog.html", "tr": "degisiklikler.html"}},
	{"problems", map[string]string{"en": "en/problems.html", "tr": "sorunlar.html"}},
	{"licence", map[string]string{"en": "en/licence.html", "tr": "lisans.html"}},
}, notesPages()...)

type sitePage struct {
	Key   string
	Paths map[string]string
}

// notesPages are the pages of the releases' notes (notes.go), one for each beta
// and rc that has a changelog file.
func notesPages() []sitePage {
	var out []sitePage
	for _, version := range notesVersions() {
		out = append(out, sitePage{notesPrefix + version, notesPaths(version)})
	}
	return out
}

func inEvery(tr, others string) map[string]string {
	paths := map[string]string{"tr": tr}
	for _, lang := range languages {
		if lang != "tr" {
			paths[lang] = languageOf[lang].Folder + others
		}
	}
	return paths
}

// Every address the site had while it was in two languages, when English was at the
// root and Turkish under tr/. Each stays for good as a small page that leads to
// the page's new address, part of the page included (problems.html#CP-2026-1):
// installed panels, the guide and other people's pages keep linking them. The
// old English home page is the one that cannot stay, because the Turkish home
// is there now; boot.js knows its parts.
var moved = []struct {
	Path     string
	Target   string // page key
	Lang     string
	Fragment map[string]string // a fixed part of the target, or none
}{
	{"technical-details.html", "technical", "en", nil},
	{"pricing.html", "pricing", "en", nil},
	{"download.html", "download", "en", nil},
	{"systems.html", "systems", "en", nil},
	{"releases.html", "releases", "en", nil},
	{"changelog.html", "changelog", "en", nil},
	{"problems.html", "problems", "en", nil},
	{"technical.html", "download", "en", map[string]string{"en": "how", "tr": "nasil"}},
	{"tr/index.html", "home", "tr", nil},
	{"tr/teknik-bilgiler.html", "technical", "tr", nil},
	{"tr/fiyat.html", "pricing", "tr", nil},
	{"tr/indir.html", "download", "tr", nil},
	{"tr/sistemler.html", "systems", "tr", nil},
	{"tr/surumler.html", "releases", "tr", nil},
	{"tr/degisiklikler.html", "changelog", "tr", nil},
	{"tr/sorunlar.html", "problems", "tr", nil},
}

// Files copied verbatim from assets/ into <out>/assets/.
var assetFiles = []string{"public.css", "home.css", "pages.css", "public.js", "boot.js"}

// The panel's screens: parts of the v0.1.0-beta.5 interface at the size it
// draws them, with sample data (web/tools/browser-inspect, batch 42;
// site/tools/shots.py makes the files), and of the CelikDBManager that
// release carries, opened the way the panel opens it. `mailback` is the
// interface after v0.1.0-beta.10. Per language: the drawn width and
// height, then the phone cut's pixels, or zero for a screen the page leaves out
// on a phone. The files are assets/shots/<name>-<lang>-light{,-2x,-phone}.webp;
// there is one set, light, for both of the visitor's themes. A new capture
// replaces files; a new screen is one line here, in site/tools/shots.py and in
// deploy/build-download-portal.sh's list.
var parts = map[string][4]int{
	"dbmanager-en": {1256, 580, 780, 860},
	"dbmanager-tr": {1256, 580, 780, 860},
	"overview-en":  {1280, 800, 780, 1040},
	"overview-tr":  {1280, 800, 780, 1040},
	"apps-en":      {770, 668, 632, 760},
	"apps-tr":      {770, 684, 632, 760},
	"mail-en":      {1058, 344, 0, 0},
	"mail-tr":      {1058, 360, 0, 0},
	"mailback-en":  {770, 668, 632, 1260},
	"mailback-tr":  {770, 648, 632, 1220},
	"copy-en":      {758, 246, 0, 0},
	"copy-tr":      {758, 286, 0, 0},
	"backups-en":   {784, 576, 0, 0},
	"backups-tr":   {784, 576, 0, 0},
	"security-en":  {742, 432, 0, 0},
	"security-tr":  {742, 432, 0, 0},
}

const manifestName = "site.sha256"

type catalogue map[string]string

func loadCatalogues() (map[string]catalogue, error) {
	result := map[string]catalogue{}
	for _, lang := range languages {
		raw, err := sources.ReadFile("text/" + lang + ".json")
		if err != nil {
			return nil, err
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		var text catalogue
		if err := decoder.Decode(&text); err != nil {
			return nil, fmt.Errorf("text/%s.json: %w", lang, err)
		}
		result[lang] = text
	}
	// The other seven files hold only what is translated: a part's address is
	// the English one, and a text that English and Turkish write alike (a
	// name, a version, a date) is the same everywhere unless the file has its
	// own.
	for _, lang := range languages {
		if lang == full(lang) {
			continue
		}
		for key, value := range result["en"] {
			if _, ok := result[lang][key]; !ok && sameEverywhere(result, key) {
				result[lang][key] = value
			}
		}
	}
	return result, nil
}

func sameEverywhere(text map[string]catalogue, key string) bool {
	return strings.HasSuffix(key, ".id") || text["en"][key] == text["tr"][key]
}

// view is what a page template sees.
type view struct {
	Key     string
	Lang    string
	Path    string
	Preview bool
}

// Kind is the page's template and the beginning of its catalogue keys: the key
// itself, and "notes" for every release's notes.
func (v view) Kind() string {
	kind, _, _ := strings.Cut(v.Key, "/")
	return kind
}

// Version is the release whose notes the page holds, or nothing.
func (v view) Version() string {
	_, version, _ := strings.Cut(v.Key, "/")
	return version
}

// root is the relative way back to the site root from the page.
func (v view) root() string {
	return strings.Repeat("../", strings.Count(v.Path, "/"))
}

func pagePath(key, lang string) (string, bool) {
	for _, page := range pages {
		if page.Key == key {
			p, ok := page.Paths[lang]
			return p, ok
		}
	}
	return "", false
}

// address is a page's public address.
func address(p string) string {
	return "https://celikpanel.net/" + strings.TrimSuffix(p, "index.html")
}

// href is the relative address of another page from this one. Published
// pages name a directory's index by the directory (./, en/); the disk
// preview names the file, because a browser opens a directory listing from
// disk.
func (v view) href(target string) string {
	from := path.Dir(v.Path)
	dir, file := path.Split(target)
	dir = path.Clean("/" + dir)
	rel := ""
	// Walk up from the page's directory until the target's directory is
	// below it, then down to the target.
	for here := path.Clean("/" + from); ; here = path.Dir(here) {
		if here == "/" || dir == here || strings.HasPrefix(dir, here+"/") {
			down := strings.TrimPrefix(strings.TrimPrefix(dir, here), "/")
			if down != "" {
				rel += down + "/"
			}
			break
		}
		rel += "../"
	}
	if v.Preview || file != "index.html" {
		rel += file
	}
	if rel == "" {
		rel = "./"
	}
	return rel
}

// renderer renders every page and records the catalogue keys it used.
type renderer struct {
	text     map[string]catalogue
	used     map[string]map[string]bool // by language
	preview  bool
	releases []changelogRelease
	cases    []problemCase
	notes    map[string]*notesDoc // by page
	licence  *licenceDoc
}

var allowedMarkup = regexp.MustCompile(`</?(strong|em|code|br|abbr|small)( title="[^"<>]*")?>`)

func (r *renderer) funcs(v view) template.FuncMap {
	lookup := func(key string) (string, error) {
		value, ok := r.text[v.Lang][key]
		if !ok {
			return "", fmt.Errorf("catalogue %s has no key %q (page %s)", v.Lang, key, v.Path)
		}
		r.use(v.Lang, key)
		return value, nil
	}
	written := func(value string) string {
		if v.Lang != full(v.Lang) {
			value = strings.NewReplacer("E-Mail", "E-\u2060Mail", "e-mail", "e-\u2060mail").Replace(value) // no line ends in "E-"
		}
		if languageOf[v.Lang].Dir == "rtl" {
			return isolate(value)
		}
		return value
	}
	funcs := template.FuncMap{
		"t": func(key string) (string, error) {
			value, err := lookup(key)
			if strings.HasSuffix(key, ".id") {
				return value, err // an address, not a text
			}
			return written(value), err
		},
		// headtext is the page's title or description as bare text; the notes of a
		// release begin with its version.
		"headtext": func(which string) (string, error) {
			value, err := lookup(v.Kind() + "." + which)
			if v.Version() != "" {
				value = v.Version() + " " + value
			}
			return value, err
		},
		// punct is a mark between two parts of a line, as the language writes it.
		"punct": func(mark string) string {
			if own, ok := punctuation[v.Lang][mark]; ok {
				return own
			}
			return mark + " "
		},
		// th returns reviewed catalogue markup; only keys ending in "_html"
		// may carry it, and only the few inline elements allowedMarkup names.
		"th": func(key string) (template.HTML, error) {
			if !strings.HasSuffix(key, "_html") {
				return "", fmt.Errorf("th used on %q, which is not an _html key", key)
			}
			value, err := lookup(key)
			return template.HTML(written(value)), err
		},
		"link": func(key string, fragment ...string) (string, error) {
			target, ok := pagePath(key, v.Lang)
			if !ok {
				target, ok = pagePath(key, "en")
			}
			if !ok {
				return "", fmt.Errorf("no page %q in %s", key, v.Lang)
			}
			result := v.href(target)
			if len(fragment) > 0 && fragment[0] != "" {
				result += "#" + fragment[0]
			}
			return result, nil
		},
		// in is the same page in another language.
		"in": func(lang string) (string, error) {
			target, ok := pagePath(v.Key, lang)
			if !ok {
				return "", fmt.Errorf("page %q has no %s version", v.Key, lang)
			}
			return v.href(target), nil
		},
		// english stands beside a link that opens in English although the page
		// is in one of the seven languages without that page: it says so in the
		// reader's language. Without a page key the target is never translated.
		"english": func(key ...string) (template.HTML, error) {
			if v.Lang == full(v.Lang) {
				return "", nil
			}
			if len(key) > 0 {
				if _, ok := pagePath(key[0], v.Lang); ok {
					return "", nil
				}
			}
			note, err := lookup("common.english")
			return template.HTML(` <small class="in-en">` + template.HTMLEscapeString(note) + `</small>`), err
		},
		"asset": func(name string) string { return v.root() + "assets/" + name },
		"guide": func(chapter string) string {
			if chapter == "" {
				if v.Preview {
					return v.root() + "guide/" + full(v.Lang) + "/index.html"
				}
				return v.root() + "guide/" + full(v.Lang) + "/"
			}
			return v.root() + "guide/" + full(v.Lang) + "/" + chapter + ".html"
		},
		// account names the existing membership pages (portal-membership,
		// unchanged by this site).
		"account": func(action string) string {
			return v.root() + "account/?action=" + action + "&lang=" + full(v.Lang)
		},
		"feedback": func(kind string) (string, error) {
			const base = "https://github.com/alicelik77/celikpanel-feedback"
			switch kind {
			case "bug", "feature":
				return base + "/issues/new?template=" + kind + "_" + full(v.Lang) + ".yml", nil
			case "security":
				return base + "/security/advisories/new", nil
			}
			return "", fmt.Errorf("unknown feedback kind %q", kind)
		},
		// notes are the release notes this page holds, licence the licence.
		"notes": func() (*notesDoc, error) {
			doc, ok := r.notes[v.Path]
			if !ok {
				return nil, fmt.Errorf("no release notes for %s", v.Path)
			}
			return doc, nil
		},
		"licence": func() *licenceDoc { return r.licence },
		// currentnotes is the address of the notes of the release the portal
		// builder fills in; TestNotesOfTheNewestRelease proves that it exists.
		"currentnotes": func() string { return v.href(notesPaths(phVersion)[full(v.Lang)]) },
		"screen": func(name string) (map[string]any, error) {
			size, ok := parts[name+"-"+full(v.Lang)]
			if !ok {
				return nil, fmt.Errorf("no panel screen %q", name)
			}
			file := v.root() + "assets/shots/" + name + "-" + full(v.Lang) + "-light"
			phone := ""
			if size[2] > 0 {
				phone = file + "-phone.webp"
			}
			return map[string]any{"One": file + ".webp", "Two": file + "-2x.webp", "Phone": phone,
				"Width": size[0], "Height": size[1], "TwoWidth": 2 * size[0], "PhoneWidth": size[2], "PhoneHeight": size[3]}, nil
		},
		"current": func(key string) bool { return key == v.Key },
		"root":    v.root,
		"dict": func(pairs ...any) (map[string]any, error) {
			if len(pairs)%2 != 0 {
				return nil, errors.New("dict needs key and value pairs")
			}
			result := map[string]any{}
			for i := 0; i < len(pairs); i += 2 {
				key, ok := pairs[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict key %v is not a string", pairs[i])
				}
				result[key] = pairs[i+1]
			}
			return result, nil
		},
		"list": func(items ...string) []string { return items },
		// marker writes a signed-block marker (html/template drops comments
		// written in a template).
		"marker": func(which string) (template.HTML, error) {
			switch which {
			case "start":
				return template.HTML(signedStart), nil
			case "end":
				return template.HTML(signedEnd), nil
			}
			return "", fmt.Errorf("unknown marker %q", which)
		},
		// langs are the languages this page exists in, for the language
		// switch and the page's alternates; offer is what the switch's script
		// says in that language to a reader of it (public.js).
		"langs": func() ([]map[string]string, error) {
			var out []map[string]string
			for _, lang := range languages {
				target, ok := pagePath(v.Key, lang)
				if !ok {
					continue
				}
				own := languageOf[lang]
				entry := map[string]string{"Tag": own.Tag, "Name": own.Name, "Dir": own.Dir, "Here": "", "Href": v.href(target), "Address": address(target)}
				if lang == v.Lang {
					entry["Here"] = "yes"
				}
				for field, key := range map[string]string{"Offer": "lang.offer", "Close": "lang.close"} {
					value, ok := r.text[lang][key]
					if !ok {
						return nil, fmt.Errorf("catalogue %s has no key %q", lang, key)
					}
					r.use(lang, key)
					entry[field] = value
				}
				out = append(out, entry)
			}
			return out, nil
		},
		"tag":  func() string { return languageOf[v.Lang].Tag },
		"dir":  func() string { return languageOf[v.Lang].Dir },
		"name": func() string { return languageOf[v.Lang].Name },
		"canonical": func() string {
			p, _ := pagePath(v.Key, v.Lang)
			return address(p)
		},
		"default": func() string {
			p, _ := pagePath(v.Key, "en")
			return address(p)
		},
	}
	for name, fn := range r.recordFuncs(v, lookup) {
		funcs[name] = fn
	}
	return funcs
}

func (r *renderer) use(lang, key string) {
	if r.used[lang] == nil {
		r.used[lang] = map[string]bool{}
	}
	r.used[lang][key] = true
}

// The marks that stand in the templates between two parts of a line; every
// other language writes the mark and a space.
var punctuation = map[string]map[string]string{
	"cn": {",": "，", ";": "；", ":": "："},
	"ar": {",": "، ", ";": "؛ "},
	"fr": {";": "\u00a0; ", ":": "\u00a0: "},
}

var (
	// A run of Latin letters, digits and what joins them: a name, a version, a
	// date, an address, a command. A placeholder the builder fills is one whole
	// run: a mark inside it would leave it unfilled.
	latinRun  = regexp.MustCompile(`@@CP_[A-Z0-9_]+@@|(?:≤ )?[A-Za-z0-9]+(?:[A-Za-z0-9]|[-._/:+%@](?:[A-Za-z0-9])| / [0-9]| [A-Za-z0-9])*`)
	markupRun = regexp.MustCompile(`<code>.*?</code>|<[^>]*>`)
)

// isolate keeps every Latin run of a right-to-left text together and in its own
// order (Unicode's LRI and PDI, invisible characters): without it "2026-09-05"
// or "PHP 8.4" is drawn back to front. Markup and commands are left alone.
func isolate(text string) string {
	mark := func(s string) string { return latinRun.ReplaceAllString(s, "\u2066$0\u2069") }
	var out strings.Builder
	last := 0
	for _, at := range markupRun.FindAllStringIndex(text, -1) {
		out.WriteString(mark(text[last:at[0]]))
		out.WriteString(text[at[0]:at[1]])
		last = at[1]
	}
	out.WriteString(mark(text[last:]))
	return out.String()
}

func (r *renderer) base() (*template.Template, error) {
	return template.New("site").Funcs(r.funcs(view{})).ParseFS(sources, "templates/layout.html", "templates/parts.html")
}

func (r *renderer) page(key, lang, out string) ([]byte, error) {
	base, err := r.base()
	if err != nil {
		return nil, err
	}
	v := view{Key: key, Lang: lang, Path: out, Preview: r.preview}
	set, err := base.Clone()
	if err != nil {
		return nil, err
	}
	set = set.Funcs(r.funcs(v))
	if key != "moved" {
		if set, err = set.ParseFS(sources, "templates/"+v.Kind()+".html"); err != nil {
			return nil, err
		}
	}
	var buffer bytes.Buffer
	name := "layout"
	if key == "moved" {
		name = "moved"
	}
	if err := set.ExecuteTemplate(&buffer, name, v); err != nil {
		return nil, err
	}
	return tidy(buffer.Bytes()), nil
}

// tidy removes the blank lines and trailing spaces template actions leave.
func tidy(page []byte) []byte {
	lines := strings.Split(string(page), "\n")
	kept := lines[:0]
	for _, line := range lines {
		line = strings.TrimRight(line, " \t\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		kept = append(kept, line)
	}
	return []byte(strings.Join(kept, "\n") + "\n")
}

// render returns every generated file by its path below the site root. root is
// the repository, where the release notes and the licence are read.
func render(root string, preview bool) (map[string][]byte, map[string]map[string]bool, error) {
	text, err := loadCatalogues()
	if err != nil {
		return nil, nil, err
	}
	releases, cases, err := loadRecords()
	if err != nil {
		return nil, nil, err
	}
	notes, err := loadNotes(root, notesVersions())
	if err != nil {
		return nil, nil, err
	}
	licence, err := loadLicence(root)
	if err != nil {
		return nil, nil, err
	}
	r := &renderer{text: text, used: map[string]map[string]bool{}, preview: preview, releases: releases, cases: cases, notes: notes, licence: licence}
	files := map[string][]byte{}
	for _, page := range pages {
		for _, lang := range languages {
			out, ok := page.Paths[lang]
			if !ok {
				continue
			}
			body, err := r.page(page.Key, lang, out)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", out, err)
			}
			files[out] = body
		}
	}
	for _, item := range moved {
		body, err := r.movedPage(item.Path, item.Target, item.Lang, item.Fragment)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", item.Path, err)
		}
		files[item.Path] = body
	}
	for _, name := range assetFiles {
		raw, err := sources.ReadFile("assets/" + name)
		if err != nil {
			return nil, nil, err
		}
		// A Windows checkout may hand the sources over with CRLF; the
		// published bytes are always LF, so their digests match everywhere.
		raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
		if strings.HasSuffix(name, ".css") {
			raw = minifyCSS(raw)
		}
		files["assets/"+name] = raw
	}
	return files, r.used, nil
}

var (
	cssComment    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssSpace      = regexp.MustCompile(`\s+`)
	cssPunctSpace = regexp.MustCompile(`\s*([{};,>])\s*`)
	// a media or support feature, "(max-width: 640px)"
	cssMediaFeature = regexp.MustCompile(`\(([a-z-]+): `)
)

// minifyCSS drops comments and the whitespace that carries no meaning: runs
// collapse to one space, and none is kept around braces, semicolons, commas
// and child combinators. A space before a colon is kept, because in a
// selector it is a descendant combinator (".doc :focus-visible"). The
// readable source stays in site/assets/public.css.
func minifyCSS(source []byte) []byte {
	out := cssComment.ReplaceAll(source, nil)
	out = cssSpace.ReplaceAll(out, []byte(" "))
	out = cssPunctSpace.ReplaceAll(out, []byte("$1"))
	out = cssMediaFeature.ReplaceAll(out, []byte("($1:"))
	// In a declaration ("{color: x;" or ";color: x}") the space after the
	// property's colon goes too. A selector is told apart by the "{" that
	// follows it before any ";" or "}".
	var result []byte
	last := 0
	for _, match := range cssDeclaration.FindAllIndex(out, -1) {
		end := bytes.IndexAny(out[match[1]:], "{;}")
		if end < 0 || out[match[1]+end] == '{' {
			continue
		}
		result = append(result, out[last:match[1]-1]...)
		last = match[1]
	}
	result = append(result, out[last:]...)
	result = bytes.ReplaceAll(result, []byte(";}"), []byte("}"))
	return append(bytes.TrimSpace(result), '\n')
}

var cssDeclaration = regexp.MustCompile(`[{;]-{0,2}[a-z][-a-z]*: `)

// movedPage is the small page of an old address, in the language the address
// was in, with the other language's link below. boot.js goes on to the new
// address at once and takes the part of the page along; without JavaScript the
// browser does the same without the part.
func (r *renderer) movedPage(out, target, lang string, fragment map[string]string) ([]byte, error) {
	base, err := r.base()
	if err != nil {
		return nil, err
	}
	v := view{Key: "moved", Lang: lang, Path: out, Preview: r.preview}
	other := "tr"
	if lang == "tr" {
		other = "en"
	}
	says := "moved.text"
	if fragment != nil {
		says = "moved.technical"
	}
	var ways []map[string]string
	for _, lang := range []string{lang, other} {
		p, ok := pagePath(target, lang)
		if !ok {
			return nil, fmt.Errorf("no %s page %q", lang, target)
		}
		way := map[string]string{"Tag": languageOf[lang].Tag, "Href": v.href(p), "Address": address(p)}
		if fragment != nil {
			way["Href"] += "#" + fragment[lang]
		}
		for field, key := range map[string]string{"Title": "moved.title", "Text": says, "Link": target + ".title"} {
			value, ok := r.text[lang][key]
			if !ok {
				return nil, fmt.Errorf("catalogue %s has no key %q", lang, key)
			}
			r.use(lang, key)
			way[field] = value
		}
		ways = append(ways, way)
	}
	set, err := base.Clone()
	if err != nil {
		return nil, err
	}
	data := map[string]any{
		"To": ways[0], "Ways": ways,
		"CSS": v.root() + "assets/public.css", "Pages": v.root() + "assets/pages.css", "Boot": v.root() + "assets/boot.js",
		"Icon": v.root() + "assets/favicon-v2.svg",
	}
	var buffer bytes.Buffer
	if err := set.ExecuteTemplate(&buffer, "moved", data); err != nil {
		return nil, err
	}
	return tidy(buffer.Bytes()), nil
}

func manifest(files map[string][]byte) []byte {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var buffer bytes.Buffer
	for _, name := range names {
		sum := sha256.Sum256(files[name])
		fmt.Fprintf(&buffer, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	return buffer.Bytes()
}

// writeSite writes the generated files and their manifest into out, and
// removes a file the previous manifest listed that is no longer generated.
func writeSite(out string) error {
	files, _, err := render(".", false)
	if err != nil {
		return err
	}
	if previous, err := os.ReadFile(filepath.Join(out, manifestName)); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(previous)), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 2 {
				continue
			}
			if _, still := files[fields[1]]; !still {
				if err := os.Remove(filepath.Join(out, filepath.FromSlash(fields[1]))); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
		}
	}
	for name, body := range files {
		target := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, body, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(out, manifestName), manifest(files), 0o644)
}

// writePreview writes a copy of the site that opens from disk: the pages
// with file links, the portal's assets and guide beside them, and the
// release placeholders filled with the release download-portal/get.sh pins.
func writePreview(portal, dir string) error {
	files, _, err := render(".", true)
	if err != nil {
		return err
	}
	release, err := currentRelease(portal)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, body := range files {
		if strings.HasSuffix(name, ".html") {
			body = fillRelease(body, release)
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, body, 0o644); err != nil {
			return err
		}
	}
	for _, sub := range []string{"assets/fonts", "assets/shots", "guide"} {
		if err := copyTree(filepath.Join(portal, filepath.FromSlash(sub)), filepath.Join(dir, filepath.FromSlash(sub))); err != nil {
			return err
		}
	}
	for _, name := range []string{"assets/favicon-v2.svg", "assets/site.css", "assets/guide.css"} {
		if err := copyFile(filepath.Join(portal, filepath.FromSlash(name)), filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			return err
		}
	}
	return nil
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		if path.Ext(entry.Name()) == ".sha256" {
			return nil
		}
		return copyFile(p, filepath.Join(to, rel))
	})
}

func copyFile(from, to string) error {
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, raw, 0o644)
}
