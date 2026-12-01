package main

import (
	"path/filepath"
	"strings"
)

// The keyed form's two optional lines (slice C2, design addendum Point 3, the
// Agent's part): client_max_body_size 8m and fastcgi_read_timeout 300s raise
// nginx's defaults (1 MiB, 60 s) for the tools' server alone. A value the
// server's owner set at nginx's http level applies to the tools' server
// (which sets none of its own) and must keep applying, larger or smaller: a
// server-level line would replace it there. So each line is written only
// when nginx's own configuration (nginx -T, read by the side doors step)
// certainly sets no such directive where the tools' server inherits it.
//
// "Certainly" is decided in the safe direction only. A directive counts as
// set (the line is NOT written) unless it lies, in the file's own text,
// inside a server or location block, or in a file nginx includes only from
// inside one: nothing in a server or location reaches another server. The
// files nginx -T prints are followed by their include lines (relative names
// against the main file's folder, shell patterns as nginx reads them). Any
// text that cannot be read so (an unterminated quote, a brace that does not
// match, a Lua block, a file no include names) makes the answer "set", and
// so does any file whose printed text is not its content on disk (second
// fix round, point 4). CelikPanel's own tools' file is skipped: its lines
// are what is decided.
//
// İsteğe bağlı iki satır yalnız sahibin nginx'in http düzeyinde böyle bir değer
// koymadığı kesinse yazılır; belirsiz olan her şey "koymuş" sayılır.

// nginxStatement is one directive of a file nginx -T printed: its words and
// the blocks around it in that file's own text.
type nginxStatement struct {
	file   string
	blocks []string
	words  []string
	// raw is each word as written (without its quotes, escapes not read):
	// this reader and nginx read some backslash escapes differently, so a
	// reader that must be certain looks for a backslash here (second fix
	// round, point 3).
	raw []string
	// scope numbers the blocks around the statement (one number per block
	// instance, in blocks' order); opens is the number of the block the
	// statement opens (0 for a directive that ends with ";").
	scope []int
	opens int
}

// nginxDumpFiles splits nginx -T's output into its files, in its order (the
// first is the main file). ok is false when there is none.
//
// A file's own text may hold a line of the same shape as nginx's header (an
// owner's comment "# configuration file X:"), which would cut the file there
// and give what follows to X (first fix round, point 4). nginx prints each
// file once, so a name printed twice, or a header line met while the text so
// far of the current file does not read as whole nginx text (a brace or a
// quote still open), makes the dump unreadable (ok false): the answer is
// then "set" for every directive and nothing is written.
func nginxDumpFiles(dump string) (names []string, texts map[string]string, ok bool) {
	texts = map[string]string{}
	var current string
	var body []string
	flush := func() {
		if current != "" {
			texts[current] += strings.Join(body, "\n") + "\n"
		}
	}
	for _, line := range strings.Split(dump, "\n") {
		trimmed := strings.TrimRight(line, "\r")
		if name, found := strings.CutPrefix(trimmed, "# configuration file "); found && strings.HasSuffix(name, ":") {
			if current != "" {
				if _, whole := nginxStatements(current, strings.Join(body, "\n")+"\n"); !whole {
					return nil, nil, false
				}
			}
			flush()
			current, body = strings.TrimSuffix(name, ":"), nil
			if _, seen := texts[current]; seen {
				return nil, nil, false
			}
			names = append(names, current)
			texts[current] = ""
			continue
		}
		if current != "" {
			body = append(body, trimmed)
		}
	}
	flush()
	return names, texts, len(names) > 0
}

// nginxStatements reads one file's text as nginx's own reader does: words
// split by blanks, "#" comments to the line's end, quoted words with
// backslash escapes, ";" ending a directive, "{" and "}" around a block, "${"
// inside a word. ok is false for text it cannot read with certainty.
func nginxStatements(file, text string) (out []nginxStatement, ok bool) {
	var blocks []string
	var scope []int
	opened := 0
	var words, raws []string
	var word, raw strings.Builder
	inWord := false
	endWord := func() {
		if inWord {
			words = append(words, word.String())
			raws = append(raws, raw.String())
			word.Reset()
			raw.Reset()
			inWord = false
		}
	}
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		switch {
		case ch == '#' && !inWord:
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
		case ch == '"' || ch == '\'':
			if inWord {
				return nil, false
			}
			quote := ch
			i++
			for ; i < len(runes) && runes[i] != quote; i++ {
				raw.WriteRune(runes[i])
				if runes[i] == '\\' && i+1 < len(runes) {
					i++
					raw.WriteRune(runes[i])
					switch runes[i] {
					case 'n':
						word.WriteRune('\n')
					case 't':
						word.WriteRune('\t')
					case 'r':
						word.WriteRune('\r')
					default:
						word.WriteRune(runes[i])
					}
					continue
				}
				word.WriteRune(runes[i])
			}
			if i >= len(runes) {
				return nil, false
			}
			inWord = true
			endWord()
		case ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r':
			endWord()
		case ch == ';':
			endWord()
			if len(words) > 0 {
				out = append(out, nginxStatement{file: file, blocks: append([]string(nil), blocks...), words: words, raw: raws, scope: append([]int(nil), scope...)})
			}
			words, raws = nil, nil
		case ch == '{' && inWord && strings.HasSuffix(word.String(), "$"):
			// "${name}" inside a word is a variable, not a block.
			word.WriteRune(ch)
			raw.WriteRune(ch)
			for i++; i < len(runes) && runes[i] != '}'; i++ {
				word.WriteRune(runes[i])
				raw.WriteRune(runes[i])
			}
			if i >= len(runes) {
				return nil, false
			}
			word.WriteRune('}')
			raw.WriteRune('}')
		case ch == '{':
			endWord()
			if len(words) == 0 || strings.HasSuffix(words[0], "_by_lua_block") || strings.HasSuffix(words[0], "_lua_block") {
				return nil, false
			}
			opened++
			out = append(out, nginxStatement{file: file, blocks: append([]string(nil), blocks...), words: words, raw: raws, scope: append([]int(nil), scope...), opens: opened})
			blocks = append(blocks, words[0])
			scope = append(scope, opened)
			words, raws = nil, nil
		case ch == '}':
			endWord()
			if len(words) > 0 || len(blocks) == 0 {
				return nil, false
			}
			blocks = blocks[:len(blocks)-1]
			scope = scope[:len(scope)-1]
		case ch == '\\' && i+1 < len(runes):
			word.WriteRune(ch)
			raw.WriteRune(ch)
			i++
			word.WriteRune(runes[i])
			raw.WriteRune(runes[i])
			inWord = true
		default:
			word.WriteRune(ch)
			raw.WriteRune(ch)
			inWord = true
		}
	}
	endWord()
	if len(words) > 0 || len(blocks) > 0 {
		return nil, false
	}
	return out, true
}

// nginxBlocksOutsideHTTP: the blocks put a directive inside a server or a
// location, so it reaches no other server.
func nginxBlocksOutsideHTTP(blocks []string) bool {
	for _, block := range blocks {
		if block == "server" || block == "location" {
			return true
		}
	}
	return false
}

// nginxDumpTextIs: the text nginx -T printed for a file is that file's
// content on disk. nginx prints a file's content as it read it, then one
// line end; the dump's reader drops a carriage return at a line's end; so
// both are compared with line-end carriage returns and trailing line ends
// left out. A header line of the dump's shape written inside a file cuts
// that file's printed text short, so the file it lies in never matches.
func nginxDumpTextIs(text string, disk []byte) bool {
	norm := func(s string) string {
		lines := strings.Split(s, "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], "\r")
		}
		return strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}
	return norm(text) == norm(string(disk))
}

// nginxHTTPLevelDirectives answers, for each name, whether nginx's
// configuration may set it where the tools' server inherits it (true also
// when that cannot be known). skip is the tools' own file; read reads a file
// on disk (the Agent is root).
//
// Second fix round, point 4: only what is on disk is trusted. For every file
// the dump names, the text the dump gives for it must be that file's
// content on disk; a file that is missing, unreadable or different (an
// owner's comment of the header's shape naming another file, a file changed
// since nginx read it) makes the answer "set" for every name, and nothing
// is written.
func nginxHTTPLevelDirectives(dump, skip string, read func(string) ([]byte, error), names ...string) map[string]bool {
	set := map[string]bool{}
	all := func() map[string]bool {
		for _, name := range names {
			set[name] = true
		}
		return set
	}
	files, texts, ok := nginxDumpFiles(dump)
	if !ok {
		return all()
	}
	for _, file := range files {
		disk, err := read(file)
		if err != nil || !nginxDumpTextIs(texts[file], disk) {
			return all()
		}
	}
	statements := map[string][]nginxStatement{}
	for _, file := range files {
		parsed, ok := nginxStatements(file, texts[file])
		if !ok {
			return all()
		}
		statements[file] = parsed
	}
	main := files[0]
	prefix := filepath.Dir(main)
	// contexts: every block path a file can be read in (the include lines
	// that name it, followed back to the main file); nil when none is known.
	type includeAt struct {
		from   string
		blocks []string
	}
	includes := map[string][]includeAt{}
	for _, file := range files {
		for _, statement := range statements[file] {
			if statement.words[0] != "include" || len(statement.words) != 2 {
				continue
			}
			pattern := statement.words[1]
			if !filepath.IsAbs(pattern) {
				pattern = filepath.Join(prefix, pattern)
			}
			for _, target := range files {
				if matched, err := filepath.Match(pattern, target); err == nil && matched {
					includes[target] = append(includes[target], includeAt{from: file, blocks: statement.blocks})
				}
			}
		}
	}
	var contexts func(file string, depth int) ([][]string, bool)
	contexts = func(file string, depth int) ([][]string, bool) {
		if file == main {
			return [][]string{nil}, true
		}
		if depth > 16 || len(includes[file]) == 0 {
			return nil, false
		}
		var out [][]string
		for _, at := range includes[file] {
			outer, ok := contexts(at.from, depth+1)
			if !ok {
				return nil, false
			}
			for _, path := range outer {
				out = append(out, append(append([]string(nil), path...), at.blocks...))
			}
		}
		return out, true
	}
	for _, file := range files {
		if file == skip {
			continue
		}
		for _, statement := range statements[file] {
			name := statement.words[0]
			wanted := false
			for _, candidate := range names {
				if name == candidate {
					wanted = true
				}
			}
			if !wanted || set[name] {
				continue
			}
			if nginxBlocksOutsideHTTP(statement.blocks) {
				continue
			}
			outer, ok := contexts(file, 0)
			if !ok {
				set[name] = true
				continue
			}
			for _, path := range outer {
				if !nginxBlocksOutsideHTTP(path) {
					set[name] = true
				}
			}
		}
	}
	for _, name := range names {
		if _, decided := set[name]; !decided {
			set[name] = false
		}
	}
	return set
}

// dbToolsLimitsFrom decides the keyed form's optional lines from nginx -T and
// the files it names as read reads them on disk.
func dbToolsLimitsFrom(dump, toolsFile string, read func(string) ([]byte, error)) dbToolsServerLimits {
	set := nginxHTTPLevelDirectives(dump, toolsFile, read, "client_max_body_size", "fastcgi_read_timeout")
	return dbToolsServerLimits{BodyLimit: !set["client_max_body_size"], ReadTimeout: !set["fastcgi_read_timeout"]}
}
