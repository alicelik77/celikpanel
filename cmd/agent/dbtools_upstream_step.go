package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The side doors' sub-step of slice C2 (1 December 2026): the database tools'
// local server is turned into its keyed form (dbtools_upstream_key.go) by
// the side doors job only: after a Panel start, at least three minutes later,
// when the server is quiet, never inside an update (cmd/panel/side_doors.go),
// or by the administrator's Try again in Problems now (ReClose
// "dbtools_server"). Nothing a page reads starts it.
//
//  1. The key is made when its file is missing (once); a key file that is
//     there and bad stops the sub-step before anything is written.
//  2. Only a file that is exactly one of CelikPanel's own forms (alpha.103's,
//     the 8306 form, the keyed form) is rewritten. A file the owner changed
//     is never rewritten: the answer says which lines it lacks, never with
//     the key itself (owner_config), or that it carries them (owner_keyed).
//  3. nginx -T reads nginx's whole configuration first: when nginx refuses
//     it, the reason lies outside the tools' file (CelikPanel's own form was
//     accepted before), so nothing is changed and the first line is said.
//     The same dump decides the two optional lines
//     (dbtools_upstream_limits.go).
//  4. A file already in the current keyed form, root's and 0600, is left
//     alone: no write, no reload.
//  5. Otherwise: which tools answer now is asked; the keyed form is written
//     (0600 root), nginx -t checks it, nginx reloads gracefully (the one
//     disturbance, as every write of this file has always done), and each
//     tool that answered before must answer with the key. Any refusal puts
//     the previous file back (and checks and reloads it when nginx had
//     loaded the new one) and says how far it went.
//
// The key file is written before the tools' file, so the panel finds it at
// the first refusal. A key lives only as long as the keyed form it was
// written for (second fix round, point 1): turning a form that does not
// check the key into the keyed form makes a NEW key first (the key file's
// earlier key is not reused); rewriting a keyed form keeps its key; putting
// an earlier form back after nginx had loaded the keyed one replaces the key
// file's key once more. The panel's door sends the key only after the tools'
// server refused a request with its refusal text, and stops at the first
// answer that shows the server no longer checks it
// (cmd/panel/dbtool_upstream_key.go); so when the keyed form is taken back
// (the put-back below, or the owner's own replacement), only the door's
// requests sent before the earlier form's first answer came back (usually
// one) can carry its key to that form's PHP: after the put-back that key is
// already worth nothing; after the owner's replacement it is the key file's
// key, which nothing checks any more, until the next keying makes a new one.
//
// Yan kapıların C2 alt adımı: araçların yerel sunucusu yalnız yan kapı
// işinde (başlangıçtan en az üç dakika sonra, sunucu sakinken, güncelleme
// içinde asla) ya da yöneticinin Tekrar dene düğmesiyle anahtarlı biçime
// geçer; sahibin dosyası asla yeniden yazılmaz; her ret önceki dosyayı geri
// koyar.

// dbToolsServerOps is the sub-step's seam.
type dbToolsServerOps struct {
	key            dbToolsKeyOps
	nginxInstalled func() bool
	snapshot       func() (mailFileSnapshot, error)
	write          func(content []byte) error
	restore        func(mailFileSnapshot) error
	// dump is nginx -T; test is nginx -t; reload is a graceful reload.
	dump   func(ctx context.Context) (string, error)
	test   func(ctx context.Context) error
	reload func(ctx context.Context) error
	// readConf reads a file nginx -T named, on disk (second fix round,
	// point 4: the dump's text is trusted only where it is the file's).
	readConf func(path string) ([]byte, error)
	// probe asks a tool through the tools' server, with the key its file on
	// disk names (probePHPToolHTTP); version is the tool's PHP version.
	probe   func(ctx context.Context, tool, version string) error
	version func(tool string) string
	// fileOwner is the owner the keyed file must have: root (a test on a
	// temporary folder: its own account).
	fileOwner int
}

func hostDBToolsServerOps() dbToolsServerOps {
	bind := hostPHPToolBindOps()
	return dbToolsServerOps{
		key: hostDBToolsKeyOps(),
		nginxInstalled: func() bool {
			_, err := exec.LookPath("nginx")
			return err == nil
		},
		snapshot: func() (mailFileSnapshot, error) { return snapshotMailFile(phpToolDBToolsConfPath) },
		write:    func(content []byte) error { return writeDBToolsConfFile(phpToolDBToolsConfPath, content) },
		restore:  restoreDBToolsConfFile,
		dump: func(ctx context.Context) (string, error) {
			// nginx prints its verdict before the dump; the dump's reader
			// starts at the first "# configuration file" line.
			out, err := serviceMutationCommand(ctx, "nginx", "-T").CombinedOutput()
			if err != nil {
				if line := firstLine(string(out)); line != "" {
					return "", errors.New(line)
				}
				return "", err
			}
			return string(out), nil
		},
		test:      bind.nginxTest,
		reload:    bind.nginxReload,
		readConf:  os.ReadFile,
		probe:     bind.httpProbe,
		version:   func(tool string) string { return phpToolStateFor(tool).version() },
		fileOwner: dbToolsConfOwnerUID(phpToolDBToolsConfPath),
	}
}

// closeDBToolsServerWith is the sub-step.
func closeDBToolsServerWith(ctx context.Context, ops dbToolsServerOps) *transport.SideDoorsDBToolsServer {
	row := &transport.SideDoorsDBToolsServer{Path: phpToolDBToolsConfPath}
	if !ops.nginxInstalled() {
		row.State = transport.SideDoorsDBToolsNotInstalled
		return row
	}
	previous, err := ops.snapshot()
	if err != nil {
		row.State, row.Detail = transport.SideDoorsDBToolsFailed, redactDBToolsKey(fmt.Sprintf("the tools' web server file could not be read (%v); nothing was changed", err), "")
		return row
	}
	content := string(previous.content)
	key, created, keyErr := ensureDBToolsKey(ops.key)
	keyBad := func() *transport.SideDoorsDBToolsServer {
		row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, dbToolsKeyBadDetail(keyErr, content)
		return row
	}
	if !previous.exists || strings.TrimSpace(content) == "" {
		if keyErr != nil {
			return keyBad()
		}
		row.State = transport.SideDoorsDBToolsNoConfig
		return row
	}
	if !managedDBToolsConfig(content) {
		return dbToolsOwnerFileRow(row, previous, key, keyErr, ops.fileOwner)
	}
	if keyErr != nil {
		return keyBad()
	}
	dump, err := ops.dump(ctx)
	if err != nil {
		row.State = transport.SideDoorsDBToolsNginxOwner
		row.Detail = redactDBToolsKey(err.Error(), key)
		return row
	}
	limits := dbToolsLimitsFrom(dump, phpToolDBToolsConfPath, ops.readConf)
	row.BodyLimit, row.ReadTimeout = limits.BodyLimit, limits.ReadTimeout
	tools, roots, sockets := dbToolsFormParts(content)
	// Second fix round, point 1(a): an earlier form becomes the keyed form
	// with a NEW key (one made just now is new already); a keyed form that
	// is rewritten keeps its key.
	_, _, wasKeyed := dbToolsKeyedForm(content)
	if !wasKeyed && !created {
		fresh, err := renewDBToolsKey(ops.key)
		if err != nil {
			keyErr = err
			return keyBad()
		}
		key = fresh
	}
	next := renderDBToolsKeyedConfig(tools, roots, sockets, key, limits)
	if dbToolsKeyedFileSafe(previous, []byte(next), ops.fileOwner) == nil {
		row.State = transport.SideDoorsDBToolsKeyed
		return row
	}
	// Which tools answer as the server is now: only those must answer after.
	answered := []string{}
	for _, tool := range tools {
		if ops.probe(ctx, tool, ops.version(tool)) == nil {
			answered = append(answered, tool)
		}
	}
	fail := func(format string, args ...any) *transport.SideDoorsDBToolsServer {
		row.State = transport.SideDoorsDBToolsFailed
		row.Detail = redactDBToolsKey(fmt.Sprintf(format, args...), key)
		return row
	}
	// putBack restores the previous file and, when nginx had loaded the new
	// one, checks and reloads it; it says how far it went. It runs detached
	// from the step's cancellation, so a step cut after the reload still
	// brings the earlier server back.
	putBack := func(loaded bool) string {
		undoCtx, cancel := detachedUndoContext(ctx)
		defer cancel()
		if err := ops.restore(previous); err != nil {
			return fmt.Sprintf("the previous file could not be put back (%v); the server administrator checks %s", err, phpToolDBToolsConfPath)
		}
		if !loaded {
			return "the previous file was put back and nothing was reloaded"
		}
		if err := ops.test(undoCtx); err != nil {
			return fmt.Sprintf("the previous file was put back, but nginx refuses it (%v); the server administrator checks the web server configuration", err)
		}
		if err := ops.reload(undoCtx); err != nil {
			return fmt.Sprintf("the previous file was put back, but nginx did not reload it (%v); the server administrator reloads nginx", err)
		}
		// Second fix round, point 1(b): nginx runs the earlier form again,
		// which does not check the key; the panel's door may still send the
		// key it learned once to it, so that key is replaced now. (When the
		// put-back's check or reload failed, nginx still runs the keyed form
		// with the key: it is kept, so the tools stay open, and the next
		// keying makes a new one.)
		if !wasKeyed {
			if _, err := renewDBToolsKey(ops.key); err != nil {
				return fmt.Sprintf("the previous file was put back and nginx reloaded it, but the key could not be replaced (%v)", err)
			}
			return "the previous file was put back and nginx reloaded it; the key the keyed form asked for was replaced"
		}
		return "the previous file was put back and nginx reloaded it"
	}
	if err := ops.write([]byte(next)); err != nil {
		return fail("the tools' web server file could not be written (%v); %s", err, putBack(false))
	}
	// The file on disk, before nginx reads it (first fix round, point 1): a
	// plain file holding the keyed form, 0600, root's; otherwise it is put
	// back and nothing is reloaded, so no keyed file stays readable by others.
	written, err := ops.snapshot()
	if err == nil {
		err = dbToolsKeyedFileSafe(written, []byte(next), ops.fileOwner)
	}
	if err != nil {
		return fail("the tools' web server file is not as it must be after its write (%v); %s", err, putBack(false))
	}
	if err := ops.test(ctx); err != nil {
		return fail("nginx refused CelikPanel's keyed form of the tools' file (%v); %s", err, putBack(false))
	}
	if err := ops.reload(ctx); err != nil {
		return fail("nginx did not reload with the keyed form (%v); %s", err, putBack(true))
	}
	for _, tool := range answered {
		if err := ops.probe(ctx, tool, ops.version(tool)); err != nil {
			return fail("%s did not answer through the keyed form (%v); %s", phpToolDisplayName(tool), err, putBack(true))
		}
	}
	row.State = transport.SideDoorsDBToolsWritten
	return row
}

// dbToolsKeyBadDetail is the key_bad line's detail: why the key file cannot
// be used and what that means for the tools now (first fix round, point 6),
// from the tools' file as it is.
func dbToolsKeyBadDetail(keyErr error, content string) string {
	now := "the tools' local web server does not ask for a key yet: the tools open through the panel as before, and they still answer every account of this server"
	switch _, _, keyed := dbToolsKeyedForm(content); {
	case strings.TrimSpace(content) == "":
		now = "there is no tools' web server file yet, so no tool is served; an install writes nothing until the key file is good"
	case keyed:
		now = "the tools' local web server asks for its key: the panel opens the tools only while it can still read that same key from this file"
	}
	return keyErr.Error() + "; " + now
}

// dbToolsOwnerFileRow says what an owner's own tools' file lacks. It counts
// as keyed by the owner only when nginx would really run the lines (first
// fix round, point 2): read with the nginx lexer (a commented line, a line
// inside a location or a quote that does not close does not count), every
// server block of the file has, at its own level and before any other if,
// return, rewrite, break or set there, the key check with the key file's
// key whose block returns 403 with the refusal text the panel's door and the
// Agent's check wait for; every block with a fastcgi_pass blanks the key's
// parameter; and the file is a plain file, 0600, root's. Second fix round,
// point 3: that if block holds exactly one statement, the return; no include
// stands at the server's level before it; the file has no proxy_pass,
// grpc_pass, uwsgi_pass or scgi_pass (they would hand the header on); and
// the key and the refusal text are written without a backslash (other than
// the text's closing "\n"), which this reader and nginx may read
// differently. The key itself is never named; the owner reads it from the
// key file.
func dbToolsOwnerFileRow(row *transport.SideDoorsDBToolsServer, file mailFileSnapshot, key string, keyErr error, owner int) *transport.SideDoorsDBToolsServer {
	var lacks []string
	if keyErr != nil {
		lacks = append(lacks, keyErr.Error())
	}
	lacks = append(lacks, dbToolsOwnerFileLacks(string(file.content), key, keyErr == nil)...)
	if file.mode != 0o600 || file.uid != owner {
		lacks = append(lacks, fmt.Sprintf("to be root's and readable by root only (it is mode %04o, owner %d; chown root:root and chmod 600)", uint32(file.mode), file.uid))
	}
	if len(lacks) == 0 {
		row.State = transport.SideDoorsDBToolsOwnerKeyed
		return row
	}
	row.State = transport.SideDoorsDBToolsOwnerConfig
	row.Detail = redactDBToolsKey(fmt.Sprintf("%s was changed outside CelikPanel, so CelikPanel does not rewrite it; it still answers every account of this server: it lacks %s", phpToolDBToolsConfPath, strings.Join(lacks, "; ")), key)
	return row
}

// dbToolsOwnerCheckLines are the exact lines an owner's file needs at its
// server level (the key itself never: the owner reads it from its file).
func dbToolsOwnerCheckLines() string {
	return fmt.Sprintf(`if (%s != "<the key in %s>") { return 403 "%s\n"; }`, dbToolsKeyVariable, dbToolsKeyPath, dbToolsKeyRefusedText)
}

// dbToolsOwnerFileLacks reads an owner's tools' file as nginx would and says
// which lines it lacks; keyKnown is false when the key file cannot be used
// (the check is then said as missing without comparing a key).
func dbToolsOwnerFileLacks(content, key string, keyKnown bool) []string {
	checkLine := fmt.Sprintf("the lines %s at the level of each server block, before any other if, return, rewrite, break or set there, with nothing else in that if block", dbToolsOwnerCheckLines())
	blankLine := fmt.Sprintf(`the line fastcgi_param %s ""; in every block that has a fastcgi_pass`, dbToolsKeyParam)
	statements, ok := nginxStatements(phpToolDBToolsConfPath, content)
	if !ok {
		return []string{checkLine + " (its text cannot be read as nginx configuration: a quote or a brace does not match)", blankLine}
	}
	var lacks []string
	servers := map[int]bool{}      // server block → keyed
	firstRewrite := map[int]bool{} // server block → a rewrite directive seen
	checks := map[int]int{}        // key check's block → its server block
	inCheck := map[int]int{}       // key check's block → statements in it
	refuses := map[int]bool{}      // key check's block → its return 403 with the refusal text
	blanked := map[int]bool{}      // blocks that blank the key's parameter
	var passes []int               // the blocks of the fastcgi_pass lines
	headers := map[int]bool{}      // blocks with an add_header of their own
	marked := map[int]bool{}       // blocks whose add_header lines carry the mark
	// Second fix round, point 3: what makes the file not keyed for certain.
	includeFirst := map[int]bool{} // server block → an include at its level before the key check
	var forwards []string          // proxy_pass, grpc_pass, uwsgi_pass, scgi_pass lines
	escaped := false               // the key check's key or refusal text written with a backslash
	for _, s := range statements {
		depth := len(s.blocks)
		if s.words[0] == "add_header" && depth > 0 {
			block := s.scope[depth-1]
			headers[block] = true
			if len(s.words) == 4 && s.words[1] == dbToolsKeyedMark && s.words[2] != "" && s.words[3] == "always" {
				marked[block] = true
			}
		}
		// Any statement inside a key check's if block counts: only its one
		// return may stand there (a break or a rewrite ... last before it
		// would end the block without the 403).
		if depth >= 2 && s.blocks[0] == "server" && s.blocks[1] == "if" {
			if _, isCheck := checks[s.scope[1]]; isCheck {
				inCheck[s.scope[1]]++
			}
		}
		switch s.words[0] {
		case "proxy_pass", "grpc_pass", "uwsgi_pass", "scgi_pass":
			forwards = append(forwards, s.words[0])
		}
		switch {
		case s.words[0] == "server" && depth == 0 && s.opens != 0:
			servers[s.opens] = false
		case depth == 1 && s.blocks[0] == "server" && s.words[0] == "include":
			// What an include at the server level holds is not read here; it
			// could run before the key check.
			if !firstRewrite[s.scope[0]] {
				includeFirst[s.scope[0]] = true
			}
		case depth == 1 && s.blocks[0] == "server" && dbToolsRewriteDirective(s.words[0]):
			server := s.scope[0]
			if !firstRewrite[server] && s.words[0] == "if" && s.opens != 0 && keyKnown && dbToolsKeyCondition(s.words[1:], key) {
				if dbToolsRawEscaped(s.raw, false) {
					escaped = true
				} else {
					checks[s.opens] = server
				}
			}
			firstRewrite[server] = true
		case depth == 2 && s.blocks[0] == "server" && s.blocks[1] == "if" && s.words[0] == "return":
			if _, isCheck := checks[s.scope[1]]; isCheck && len(s.words) == 3 && s.words[1] == "403" && strings.TrimSpace(s.words[2]) == dbToolsKeyRefusedText {
				if dbToolsRawEscaped(s.raw[2:], true) {
					escaped = true
				} else {
					refuses[s.scope[1]] = true
				}
			}
		case s.words[0] == "fastcgi_param" && len(s.words) == 3 && s.words[1] == dbToolsKeyParam && s.words[2] == "" && depth > 0:
			blanked[s.scope[depth-1]] = true
		case s.words[0] == "fastcgi_pass" && depth > 0:
			passes = append(passes, s.scope[depth-1])
		}
	}
	includeBefore := false
	for check, server := range checks {
		if includeFirst[server] {
			includeBefore = true
		}
		if inCheck[check] == 1 && refuses[check] && !includeFirst[server] {
			servers[server] = true
		}
	}
	keyed := len(servers) > 0
	for _, isKeyed := range servers {
		keyed = keyed && isKeyed
	}
	if !keyed {
		lacks = append(lacks, checkLine)
	}
	if includeBefore {
		lacks = append(lacks, "no include at the level of a server block before the key check (CelikPanel does not read what it includes, which nginx would run first)")
	}
	if escaped {
		lacks = append(lacks, "the key check's key and refusal text written without a backslash (CelikPanel cannot read such text for certain as nginx does)")
	}
	if len(forwards) > 0 {
		lacks = append(lacks, fmt.Sprintf("no proxy_pass, grpc_pass, uwsgi_pass or scgi_pass in the file (it has %s, which would hand the key header on)", strings.Join(dbToolsUnique(forwards), ", ")))
	}
	// The mark (first fix round, point 3): at the level of every server
	// block, and beside any add_header of a block below it (nginx inherits
	// add_header only into a block that has none of its own).
	markLine := fmt.Sprintf("the line %s at the level of each server block and in every block that has an add_header of its own", dbToolsKeyedMarkLine)
	markMissing := len(servers) == 0
	for server := range servers {
		if !marked[server] {
			markMissing = true
		}
	}
	for block := range headers {
		if !marked[block] {
			markMissing = true
		}
	}
	if markMissing {
		lacks = append(lacks, markLine)
	}
	for _, block := range passes {
		if !blanked[block] {
			lacks = append(lacks, blankLine)
			break
		}
	}
	return lacks
}

// dbToolsRawEscaped: a backslash in the words as written (second fix round,
// point 3: nginx and this reader read some escapes differently, so such
// text cannot be read for certain); refusal allows the one "\n" that ends
// the refusal text.
func dbToolsRawEscaped(raws []string, refusal bool) bool {
	for _, raw := range raws {
		if refusal {
			raw = strings.TrimSuffix(raw, `\n`)
		}
		if strings.Contains(raw, `\`) {
			return true
		}
	}
	return false
}

// dbToolsUnique keeps the first of each name, in order.
func dbToolsUnique(names []string) []string {
	var out []string
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// dbToolsRewriteDirective: a directive of nginx's rewrite module, which runs
// in order at the server level before any location is chosen.
func dbToolsRewriteDirective(name string) bool {
	switch name {
	case "if", "return", "rewrite", "break", "set":
		return true
	}
	return false
}

// dbToolsKeyCondition: an if's words compare the key header with key, as
// ($http_x_celikpanel_tools != "key") in any of nginx's spacings.
func dbToolsKeyCondition(words []string, key string) bool {
	var tokens []string
	for i, word := range words {
		if i == 0 {
			word = strings.TrimPrefix(word, "(")
		}
		if i == len(words)-1 {
			word = strings.TrimSuffix(word, ")")
		}
		if word != "" {
			tokens = append(tokens, word)
		}
	}
	return len(tokens) == 3 && tokens[0] == dbToolsKeyVariable && tokens[1] == "!=" && tokens[2] == key
}

// readDBToolsServerWith is the hourly read: what can be said without
// changing anything ("" State: only the step decides, the Panel keeps its
// word).
func readDBToolsServerWith(ops dbToolsServerOps) *transport.SideDoorsDBToolsServer {
	row := &transport.SideDoorsDBToolsServer{Path: phpToolDBToolsConfPath}
	if !ops.nginxInstalled() {
		row.State = transport.SideDoorsDBToolsNotInstalled
		return row
	}
	file, err := ops.snapshot()
	if err != nil {
		return row
	}
	content := string(file.content)
	key, exists, keyErr := readDBToolsKey(ops.key)
	if !file.exists || strings.TrimSpace(content) == "" {
		row.State = transport.SideDoorsDBToolsNoConfig
		if keyErr != nil {
			row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, dbToolsKeyBadDetail(keyErr, content)
		}
		return row
	}
	if !managedDBToolsConfig(content) {
		if keyErr == nil && !exists {
			keyErr = &errDBToolsKey{Path: ops.key.path, Reason: "is missing (it is made at the panel's next start or by Try again)"}
		}
		return dbToolsOwnerFileRow(row, file, key, keyErr, ops.fileOwner)
	}
	served, limits, keyed := dbToolsKeyedForm(content)
	if !keyed {
		return row
	}
	row.BodyLimit, row.ReadTimeout = limits.BodyLimit, limits.ReadTimeout
	switch {
	case keyErr != nil:
		row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, dbToolsKeyBadDetail(keyErr, content)
	case !exists:
		row.State, row.Detail = transport.SideDoorsDBToolsOutOfStep, "the key file "+ops.key.path+" is missing, so the panel cannot send the key the tools' server asks for"
	case served != key:
		row.State, row.Detail = transport.SideDoorsDBToolsOutOfStep, "the tools' web server file asks for another key than the key file holds"
	case file.mode != 0o600 || file.uid != ops.fileOwner:
		row.State, row.Detail = transport.SideDoorsDBToolsOutOfStep, "the tools' web server file is readable by other accounts than root"
	default:
		row.State = transport.SideDoorsDBToolsKeyed
	}
	return row
}

// dbToolsServerStepBound bounds the sub-step: probes before and after for two
// tools (each at most phpToolProbeSettle and a moment) and nginx's commands.
const dbToolsServerStepBound = 4 * time.Minute

// closeDBToolsServer runs the sub-step on this host within its bound.
func closeDBToolsServer(ctx context.Context) *transport.SideDoorsDBToolsServer {
	stepCtx, cancel := context.WithTimeout(ctx, dbToolsServerStepBound)
	defer cancel()
	return closeDBToolsServerWith(stepCtx, hostDBToolsServerOps())
}
