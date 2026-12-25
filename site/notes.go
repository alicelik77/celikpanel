package main

import (
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Two texts of the repository are pages of the site as they stand, read when
// the pages are generated: the notes of every beta and rc of the changelog
// (docs/RELEASE-NOTES-<version>.md and .tr.md) and the licence (LICENSE).
// Nothing is copied by hand, so a page cannot say something else than its file.
//
// The converter below knows exactly the Markdown those notes are written in:
// headings (#, ##, ###), paragraphs, lists with continuation lines and lists
// inside them, block quotes, tables, fenced code, **bold**, `code` and
// [links](target). Everything is escaped. Anything else stops the generation
// and names the file and the line: a page never shows half-understood text.
//
// Sürüm notları ve lisans metni sayfalar üretilirken depodaki dosyalarından
// okunur. Dönüştürücü yalnız notların kullandığı Markdown'ı bilir; bilmediği
// bir yazım üretimi dosya ve satır adıyla durdurur.

// notesPrefix begins the key of a release's notes page: "notes/<version>".
const notesPrefix = "notes/"

// notesPaths are the addresses of a version's notes. The version may be the
// placeholder the portal builder fills with the published release's.
func notesPaths(version string) map[string]string {
	return map[string]string{"en": "en/release-notes-" + version + ".html", "tr": "surum-notlari-" + version + ".html"}
}

// notesVersions are the releases of the changelog whose notes are pages: every
// beta and rc, newest first. An alpha has none.
func notesVersions() []string {
	names, err := fs.Glob(sources, "changelog/*.json")
	if err != nil {
		panic(err) // the pattern is a constant
	}
	var versions []string
	for _, name := range names {
		version := strings.TrimSuffix(strings.TrimPrefix(name, "changelog/"), ".json")
		if stage, _, ok := releaseOrder(version); ok && stage > releaseStages["alpha"] {
			versions = append(versions, version)
		}
	}
	sort.Slice(versions, func(i, j int) bool { return releaseNewer(versions[i], versions[j]) })
	return versions
}

func notesFile(version, lang string) string {
	if lang == "tr" {
		return "docs/RELEASE-NOTES-" + version + ".tr.md"
	}
	return "docs/RELEASE-NOTES-" + version + ".md"
}

// notesDoc is a release's notes: what stands before the first "##", then one
// part for each "##".
type notesDoc struct {
	Intro template.HTML
	Parts []notesPart
}

type notesPart struct {
	ID    string
	Title template.HTML
	Body  template.HTML
}

// loadNotes converts the notes of every version in both languages, by output
// path, and proves that every part a link names exists.
func loadNotes(root string, versions []string) (map[string]*notesDoc, error) {
	docs := map[string]*notesDoc{}
	ids := map[string]map[string]bool{}
	var wanted []anchorLink
	pages := map[string]string{} // notes file → page
	for _, version := range versions {
		for lang, page := range notesPaths(version) {
			pages[notesFile(version, lang)] = page
		}
	}
	for _, version := range versions {
		for _, lang := range fullLanguages {
			file, page := notesFile(version, lang), notesPaths(version)[lang]
			raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
			if err != nil {
				return nil, err
			}
			m := &markdown{file: file, page: page, pages: pages, ids: map[string]bool{}}
			doc, err := m.document(forVisitors(string(raw)), version)
			if err != nil {
				return nil, err
			}
			docs[page], ids[page] = doc, m.ids
			wanted = append(wanted, m.anchors...)
		}
	}
	for _, link := range wanted {
		if !ids[link.page][link.id] {
			return nil, fmt.Errorf("%s:%d: %s has no part #%s", link.file, link.line, link.page, link.id)
		}
	}
	return docs, nil
}

// forVisitors blanks two things at the head of a notes file that serve the
// repository's reader only: the link to the file in the other language, which
// the page's own language menu replaces, and our record of the publication
// (commit and times); the changelog shows the day. The lines stay, so an error
// below still names the right one.
func forVisitors(raw string) string {
	lines := strings.Split(raw, "\n")
	record := false
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			break
		}
		if strings.HasPrefix(line, "> **Published**") || strings.HasPrefix(line, "> **Yayımlandı") {
			record = true
		}
		if record = record && strings.HasPrefix(line, ">"); record || otherLanguage.MatchString(line) {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

var otherLanguage = regexp.MustCompile(`^\[(Türkçe|English)\]\(RELEASE-NOTES-[a-z0-9.-]+\.md\)\r?$`)

// anchorLink is a link to a part of a notes page, and where it is written.
type anchorLink struct {
	file string
	line int
	page string
	id   string
}

// mdLine is one line with its number in the file, whatever was cut from its
// beginning for the list or the quote it stands in.
type mdLine struct {
	n    int
	text string
}

type markdown struct {
	file, page string
	pages      map[string]string
	ids        map[string]bool
	anchors    []anchorLink
}

func (m *markdown) fail(line int, format string, args ...any) error {
	return fmt.Errorf("%s:%d: %s", m.file, line, fmt.Sprintf(format, args...))
}

var (
	mdHeading   = regexp.MustCompile(`^(#+) (.+)$`)
	mdOrdered   = regexp.MustCompile(`^([0-9]+)\. `)
	mdFence     = regexp.MustCompile("^```([a-z]*)$")
	mdDelimiter = regexp.MustCompile(`^\|( ?-+ ?\|)+$`)
	mdRule      = regexp.MustCompile(`^(-+|=+|\*[* ]*|_[_ ]*|- [- ]*)$`)
	mdEntity    = regexp.MustCompile(`^&#?[A-Za-z0-9]+;`)
	mdMarkup    = regexp.MustCompile(`^<[A-Za-z/!?]`)
	mdBareLink  = regexp.MustCompile(`^(https?://|www\.)`)
	mdScheme    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
)

// document splits the notes into the text before the first "##" and one part
// for each "##". The first line is "# <version>": it is the page's own title.
func (m *markdown) document(raw, version string) (*notesDoc, error) {
	var lines []mdLine
	for i, text := range strings.Split(strings.TrimRight(strings.ReplaceAll(raw, "\r\n", "\n"), "\n"), "\n") {
		switch {
		case strings.ContainsAny(text, "\t\r"):
			return nil, m.fail(i+1, "a tab or a stray carriage return")
		case strings.TrimSpace(text) == "":
			text = ""
		case strings.HasSuffix(text, " "):
			return nil, m.fail(i+1, "a space at the end of the line (a line break?) is not supported")
		}
		lines = append(lines, mdLine{i + 1, text})
	}
	if lines[0].text != "# "+version {
		return nil, m.fail(1, "the first line must be \"# %s\"", version)
	}
	doc := &notesDoc{}
	start, fenced := 1, false
	var part *notesPart
	finish := func(end int) error {
		body, err := m.blocks(lines[start:end], true)
		if err != nil {
			return err
		}
		if part == nil {
			doc.Intro = template.HTML(body)
			return nil
		}
		part.Body = template.HTML(body)
		doc.Parts = append(doc.Parts, *part)
		return nil
	}
	for i := 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i].text, "```") {
			fenced = !fenced
		}
		if fenced || !strings.HasPrefix(lines[i].text, "## ") {
			continue
		}
		if err := finish(i); err != nil {
			return nil, err
		}
		title, id, err := m.heading(lines[i], lines[i].text[3:])
		if err != nil {
			return nil, err
		}
		part, start = &notesPart{ID: id, Title: template.HTML(title)}, i+1
	}
	if err := finish(len(lines)); err != nil {
		return nil, err
	}
	return doc, nil
}

// heading converts a heading's text and gives it the anchor other notes link:
// its words in small letters, joined by hyphens, without punctuation.
func (m *markdown) heading(line mdLine, text string) (html, id string, err error) {
	html, err = m.inline([]mdLine{{line.n, text}})
	if err != nil {
		return "", "", err
	}
	id = strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-', r == '_', unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r):
			return unicode.ToLower(r)
		}
		return -1
	}, text)
	if id == "" || m.ids[id] {
		return "", "", m.fail(line.n, "the heading %q has no anchor of its own", text)
	}
	m.ids[id] = true
	return html, id, nil
}

// startsBlock says whether a line ends the paragraph above it. As in every
// Markdown reader, a number other than 1 at the beginning of a line of a
// paragraph is part of its text.
func startsBlock(text string) bool {
	return text == "" || strings.HasPrefix(text, "- ") || strings.HasPrefix(text, "1. ") || strings.HasPrefix(text, "> ") ||
		text == ">" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, "```") || strings.HasPrefix(text, "|")
}

// blocks converts lines that stand at one level: of the page (top), of a list
// item or of a quote.
func (m *markdown) blocks(lines []mdLine, top bool) (string, error) {
	var out strings.Builder
	for i := 0; i < len(lines); {
		line := lines[i]
		switch text := line.text; {
		case text == "":
			i++
		case strings.HasPrefix(text, "#"):
			match := mdHeading.FindStringSubmatch(text)
			if match == nil || match[1] != "###" || !top {
				return "", m.fail(line.n, "a heading of this kind is not supported here: %q", text)
			}
			title, id, err := m.heading(line, match[2])
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&out, "<h3 id=\"%s\">%s</h3>\n", template.HTMLEscapeString(id), title)
			i++
		case strings.HasPrefix(text, "```"):
			if !mdFence.MatchString(text) {
				return "", m.fail(line.n, "a code block of this kind is not supported: %q", text)
			}
			end := i + 1
			var code []string
			for ; end < len(lines) && lines[end].text != "```"; end++ {
				code = append(code, template.HTMLEscapeString(lines[end].text))
			}
			if end == len(lines) {
				return "", m.fail(line.n, "the code block is not closed")
			}
			// One line of HTML, so that tidy cannot take a blank line out of it.
			fmt.Fprintf(&out, "<pre dir=\"ltr\" tabindex=\"0\"><code>%s</code></pre>\n", strings.Join(code, "&#10;"))
			i = end + 1
		case text == ">" || strings.HasPrefix(text, "> "):
			var inside []mdLine
			for ; i < len(lines) && strings.HasPrefix(lines[i].text, ">"); i++ {
				rest := lines[i].text[1:]
				if rest != "" && rest[0] != ' ' {
					return "", m.fail(lines[i].n, "a quote's line needs a space after \">\"")
				}
				inside = append(inside, mdLine{lines[i].n, strings.TrimPrefix(rest, " ")})
			}
			if i < len(lines) && lines[i].text != "" {
				return "", m.fail(lines[i].n, "a quote ends with a blank line")
			}
			body, err := m.blocks(inside, false)
			if err != nil {
				return "", err
			}
			out.WriteString("<blockquote>\n" + body + "</blockquote>\n")
		case strings.HasPrefix(text, "|"):
			end := i
			for end < len(lines) && strings.HasPrefix(lines[end].text, "|") {
				end++
			}
			if err := m.table(&out, lines[i:end]); err != nil {
				return "", err
			}
			i = end
		case strings.HasPrefix(text, "- ") && !mdRule.MatchString(text), mdOrdered.MatchString(text):
			next, err := m.list(&out, lines, i)
			if err != nil {
				return "", err
			}
			i = next
		default:
			end := i + 1
			for end < len(lines) && !startsBlock(lines[end].text) {
				end++
			}
			for _, l := range lines[i:end] {
				if strings.HasPrefix(l.text, " ") || strings.HasPrefix(l.text, "* ") || strings.HasPrefix(l.text, "+ ") || mdRule.MatchString(l.text) {
					return "", m.fail(l.n, "not supported here: %q", l.text)
				}
			}
			body, err := m.inline(lines[i:end])
			if err != nil {
				return "", err
			}
			out.WriteString("<p>" + body + "</p>\n")
			i = end
		}
	}
	return out.String(), nil
}

// list converts the list that begins at lines[i] and returns the line after
// it. An item goes on over the lines indented as far as its text.
func (m *markdown) list(out *strings.Builder, lines []mdLine, i int) (int, error) {
	marker := func(text string) (width int, ordered string) {
		if strings.HasPrefix(text, "- ") {
			return 2, ""
		}
		if match := mdOrdered.FindStringSubmatch(text); match != nil {
			return len(match[0]), match[1]
		}
		return 0, ""
	}
	_, first := marker(lines[i].text)
	tag := "ul"
	if first != "" {
		tag = "ol"
	}
	out.WriteString("<" + tag + ">\n")
	for number := 1; i < len(lines); number++ {
		width, ordered := marker(lines[i].text)
		if width == 0 || (ordered == "") != (first == "") {
			break
		}
		if ordered != "" && ordered != fmt.Sprint(number) {
			return 0, m.fail(lines[i].n, "the list's number is %s, not %d", ordered, number)
		}
		indent := strings.Repeat(" ", width)
		item := []mdLine{{lines[i].n, lines[i].text[width:]}}
		end := i + 1
		for ; end < len(lines); end++ {
			text := lines[end].text
			if text != "" && !strings.HasPrefix(text, indent) {
				break
			}
			item = append(item, mdLine{lines[end].n, strings.TrimPrefix(text, indent)})
		}
		// The blank lines after the item are not part of it.
		loose := false
		for len(item) > 0 && item[len(item)-1].text == "" {
			item, loose = item[:len(item)-1], true
		}
		if end < len(lines) && !loose && !startsBlock(lines[end].text) && !mdOrdered.MatchString(lines[end].text) {
			return 0, m.fail(lines[end].n, "a line that goes on with a list item is indented by %d spaces", width)
		}
		body, err := m.blocks(item, false)
		if err != nil {
			return 0, err
		}
		// An item of one paragraph, with or without a list under it, stands
		// without the paragraph's own space.
		if strings.HasPrefix(body, "<p>") && strings.Count(body, "<p>") == 1 {
			body = strings.Replace(strings.Replace(body, "<p>", "", 1), "</p>\n", "\n", 1)
		}
		out.WriteString("<li>" + strings.TrimSuffix(body, "\n") + "</li>\n")
		i = end
	}
	out.WriteString("</" + tag + ">\n")
	return i, nil
}

func (m *markdown) table(out *strings.Builder, lines []mdLine) error {
	if len(lines) < 3 || !mdDelimiter.MatchString(lines[1].text) {
		return m.fail(lines[0].n, "a table has a line of names, a line of |---| and its rows")
	}
	columns := strings.Count(lines[1].text, "|") - 1
	row := func(line mdLine, open, shut string) error {
		if !strings.HasSuffix(line.text, "|") || strings.Count(line.text, "|") != columns+1 {
			return m.fail(line.n, "the table's row does not have %d cells", columns)
		}
		out.WriteString("<tr>")
		for _, cell := range strings.Split(line.text[1:len(line.text)-1], "|") {
			body, err := m.inline([]mdLine{{line.n, strings.TrimSpace(cell)}})
			if err != nil {
				return err
			}
			out.WriteString(open + body + shut)
		}
		out.WriteString("</tr>\n")
		return nil
	}
	out.WriteString("<div class=\"table\" tabindex=\"0\">\n<table>\n<thead>\n")
	if err := row(lines[0], `<th scope="col">`, "</th>"); err != nil {
		return err
	}
	out.WriteString("</thead>\n<tbody>\n")
	for _, line := range lines[2:] {
		if err := row(line, "<td>", "</td>"); err != nil {
			return err
		}
	}
	out.WriteString("</tbody>\n</table>\n</div>\n")
	return nil
}

// inline converts the text of a paragraph, a heading or a cell. Bold, code and
// links may go on over the end of a line.
func (m *markdown) inline(lines []mdLine) (string, error) {
	var texts []string
	for _, line := range lines {
		texts = append(texts, line.text)
	}
	return m.span(strings.Join(texts, "\n"), lines[0].n, true)
}

// span converts text whose first line is line; links says whether a link may
// stand in it (not inside another link).
func (m *markdown) span(text string, line int, links bool) (string, error) {
	var out strings.Builder
	at := func(i int) int { return line + strings.Count(text[:i], "\n") }
	word := func(i int) bool {
		return i >= 0 && i < len(text) && (text[i] >= 0x80 || unicode.IsLetter(rune(text[i])) || unicode.IsDigit(rune(text[i])))
	}
	bold := -1
	for i := 0; i < len(text); {
		rest := text[i:]
		switch c := text[i]; {
		case c == '`':
			end := strings.IndexByte(rest[1:], '`')
			if end <= 0 {
				return "", m.fail(at(i), "code that is not closed, or empty")
			}
			out.WriteString("<code>" + template.HTMLEscapeString(strings.ReplaceAll(rest[1:1+end], "\n", " ")) + "</code>")
			i += end + 2
		case strings.HasPrefix(rest, "**"):
			space := func(j int) bool { return j < 0 || j >= len(text) || text[j] == ' ' || text[j] == '\n' }
			switch {
			case bold < 0 && !space(i+2):
				out.WriteString("<strong>")
				bold = i
			case bold >= 0 && !space(i-1) && i > bold+2:
				out.WriteString("</strong>")
				bold = -1
			default:
				return "", m.fail(at(i), "\"**\" that neither begins nor ends bold text")
			}
			i += 2
		case c == '[':
			shut := closing(rest)
			if shut < 0 || shut+1 >= len(rest) || !strings.ContainsRune("([:", rune(rest[shut+1])) {
				out.WriteByte('[') // a bracket of the text
				i++
				continue
			}
			end := strings.IndexByte(rest[shut:], ')')
			if rest[shut+1] != '(' || end < 0 || !links {
				return "", m.fail(at(i), "a link of this kind is not supported")
			}
			label, err := m.span(rest[1:shut], at(i), false)
			if err != nil {
				return "", err
			}
			href, err := m.target(rest[shut+2:shut+end], at(i+shut))
			if err != nil {
				return "", err
			}
			if href != "" {
				label = `<a href="` + template.HTMLEscapeString(href) + `">` + label + "</a>"
			}
			out.WriteString(label)
			i += shut + end + 1
		case c == '*', c == '\\', strings.HasPrefix(rest, "~~"), strings.HasPrefix(rest, "!["),
			c == '_' && !(word(i-1) && word(i+1)),
			mdMarkup.MatchString(rest), mdEntity.MatchString(rest),
			mdBareLink.MatchString(rest) && !word(i-1):
			return "", m.fail(at(i), "not supported outside code: %q", strings.SplitN(rest, "\n", 2)[0])
		case c < 0x80:
			out.WriteString(template.HTMLEscapeString(string(rune(c))))
			i++
		default:
			out.WriteByte(c)
			i++
		}
	}
	if bold >= 0 {
		return "", m.fail(at(bold), "bold text that is not closed")
	}
	return out.String(), nil
}

// closing is the place of the bracket that closes the one text begins with.
func closing(text string) int {
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '`': // code hides its brackets
			if end := strings.IndexByte(text[i+1:], '`'); end >= 0 {
				i += end + 1
			}
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// target is the address a link leads to: another notes page and its part, or
// an outside page. A file or a page of the product's repository, which a
// visitor cannot open, has none, and its words stay as text.
func (m *markdown) target(link string, line int) (string, error) {
	switch {
	case link == "" || strings.ContainsAny(link, " \n\"<>("):
		return "", m.fail(line, "a link's target of this kind is not supported: %q", link)
	case strings.HasPrefix(link, "https://"):
		if len(productRepository(link)) > 0 {
			return "", nil
		}
		return link, nil
	case mdScheme.MatchString(link) || strings.HasPrefix(link, "//"):
		return "", m.fail(line, "a link goes to an https address or a file: %q", link)
	}
	file, id, part := strings.Cut(link, "#")
	page := m.page
	if file != "" {
		name := filepath.ToSlash(filepath.Join("docs", filepath.FromSlash(file)))
		var ok bool
		if page, ok = m.pages[name]; !ok {
			return "", nil
		}
	}
	href := ""
	if file != "" {
		href = view{Path: m.page}.href(page)
	}
	if part {
		m.anchors = append(m.anchors, anchorLink{m.file, line, page, id})
		href += "#" + id
	}
	return href, nil
}

var repositoryAddress = regexp.MustCompile(`(?i)github(?:usercontent)?\.com[/:](?:repos/)?(?:alicelik77|celikbros)/celikpanel([a-z0-9_.-]*)`)

// productRepository finds the addresses of the product's own repository in a
// text. The feedback repository, where a visitor reports a problem, is
// another one and public.
func productRepository(text string) []string {
	var found []string
	for _, match := range repositoryAddress.FindAllStringSubmatch(text, -1) {
		if name := strings.TrimRight(match[1], "."); name == "" || name == ".git" {
			found = append(found, match[0])
		}
	}
	return found
}

// licenceDoc is LICENSE: its name and version, the paragraphs before the first
// number, then one part for each numbered heading.
type licenceDoc struct {
	Name, Version string
	Opening       []string
	Parts         []licencePart
}

type licencePart struct {
	Title string
	Text  []string
}

var licenceHeading = regexp.MustCompile(`^[1-9][0-9]*\. [^\n]+$`)

// loadLicence reads the licence word for word; only its line ends, which HTML
// takes for spaces, are the page's own.
func loadLicence(root string) (*licenceDoc, error) {
	raw, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return nil, err
	}
	blocks := regexp.MustCompile(`\n{2,}`).Split(strings.TrimSpace(strings.ReplaceAll(string(raw), "\r\n", "\n")), -1)
	name, version, ok := strings.Cut(blocks[0], "\n")
	if !ok || strings.Contains(version, "\n") {
		return nil, errors.New("LICENSE must begin with its name and, on the next line, its version")
	}
	doc := &licenceDoc{Name: name, Version: version}
	for _, block := range blocks[1:] {
		switch {
		case licenceHeading.MatchString(block):
			doc.Parts = append(doc.Parts, licencePart{Title: block})
		case len(doc.Parts) == 0:
			doc.Opening = append(doc.Opening, block)
		default:
			last := &doc.Parts[len(doc.Parts)-1]
			last.Text = append(last.Text, block)
		}
	}
	if len(doc.Opening) == 0 || len(doc.Parts) == 0 {
		return nil, errors.New("LICENSE has no numbered parts")
	}
	return doc, nil
}
