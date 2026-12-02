package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
//  1. The key is made when its file is missing, and made anew whenever a
//     form that does not check it becomes the keyed form (below); a key file
//     that is there and bad stops the sub-step before anything is written,
//     and one that cannot be written (a full or read-only disk) is said as
//     such (key_unwritten). An owner's file (2) gets no key.
//  2. Only a file that is exactly one of CelikPanel's own forms (alpha.103's,
//     the 8306 form, the keyed form) is rewritten. Any other file is the
//     server owner's (third fix round, point 1): it is never written, never
//     sent the key (the Agent's own check asks it without one only), and
//     has one state, owner_config, whatever it holds. CelikPanel does not
//     read what such a file does with a key: only the file it wrote itself
//     is keyed.
//  3. nginx -T reads nginx's whole configuration first: when nginx refuses
//     it, the reason lies outside the tools' file (CelikPanel's own form was
//     accepted before), so nothing is changed and the first line is said.
//     The same dump decides the two optional lines
//     (dbtools_upstream_limits.go).
//  4. A file already in the current keyed form, root's and 0600, is not
//     written. "Current" also means nginx has loaded it (third fix round,
//     point 3: a crash between a write and its reload would leave nginx
//     serving the earlier, open form): the tools' server is asked once
//     without the key; a refusal means it is current; any other answer
//     makes nginx -t and one graceful reload, then the same question again,
//     and a server that still does not refuse is "failed".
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
	// keyless asks the tools' server once without the key, through the
	// Agent's checked dial (third fix round, point 3): refused is true only
	// for the keyed form's own refusal; seen says what came instead.
	keyless func(ctx context.Context) (refused bool, seen string)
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
		keyless:   dbToolsServerRefusesKeyless,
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
	if dbToolsOwnersFile(previous) {
		return dbToolsOwnerFileRow(row)
	}
	key, created, keyErr := ensureDBToolsKey(ops.key)
	keyBad := func() *transport.SideDoorsDBToolsServer {
		row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, dbToolsKeyBadDetail(keyErr, content)
		// Third fix round, point 5(a): a key that could not be written is
		// not a bad key file: its own state and words.
		var unwritten *errDBToolsKeyWrite
		if errors.As(keyErr, &unwritten) {
			row.State = transport.SideDoorsDBToolsKeyUnwritten
		}
		return row
	}
	if !previous.exists || strings.TrimSpace(content) == "" {
		if keyErr != nil {
			return keyBad()
		}
		row.State = transport.SideDoorsDBToolsNoConfig
		return row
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
		return dbToolsCurrentLoaded(ctx, ops, row, key)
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

// dbToolsCurrentLoaded decides a file already in the current keyed form
// (third fix round, point 3): it is current only when nginx has loaded it,
// i.e. the tools' server refuses a request without the key. Otherwise nginx
// -t (a refusal is the owner's reason: CelikPanel's form was accepted
// before, so nothing is changed and nginx's first line is said, as for the
// dump) and one graceful reload, then the question once more. The file is
// never written here.
func dbToolsCurrentLoaded(ctx context.Context, ops dbToolsServerOps, row *transport.SideDoorsDBToolsServer, key string) *transport.SideDoorsDBToolsServer {
	refused, seen := ops.keyless(ctx)
	if refused {
		row.State = transport.SideDoorsDBToolsKeyed
		return row
	}
	if err := ops.test(ctx); err != nil {
		row.State, row.Detail = transport.SideDoorsDBToolsNginxOwner, redactDBToolsKey(err.Error(), key)
		return row
	}
	if err := ops.reload(ctx); err != nil {
		row.State = transport.SideDoorsDBToolsFailed
		row.Detail = redactDBToolsKey(fmt.Sprintf("the tools' web server file is CelikPanel's current keyed form, but the tools' local server answered a request without the key (%s) and nginx did not reload (%v); the file was not changed; the server administrator reloads nginx (sudo systemctl reload nginx)", seen, err), key)
		return row
	}
	if refused, seen = ops.keyless(ctx); refused {
		row.State = transport.SideDoorsDBToolsKeyed
		row.Detail = "nginx had not loaded the current keyed file; it was reloaded once and now refuses requests without the key"
		return row
	}
	row.State = transport.SideDoorsDBToolsFailed
	row.Detail = redactDBToolsKey(fmt.Sprintf("the tools' web server file is CelikPanel's current keyed form, but the tools' local server still answers a request without the key after nginx was reloaded once (%s); the file was not changed; the server administrator checks which configuration nginx runs for 127.0.0.1:8306 (sudo nginx -T) and what listens there (sudo ss -ltnp)", seen), key)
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

// dbToolsOwnersFile: the tools' file is there, holds text, and is not
// exactly one of CelikPanel's own forms, so it is the server owner's.
func dbToolsOwnersFile(file mailFileSnapshot) bool {
	content := string(file.content)
	return file.exists && strings.TrimSpace(content) != "" && !managedDBToolsConfig(content)
}

// dbToolsOwnerFileRow is the one state of an owner's tools' file (third fix
// round, point 1): CelikPanel neither writes it nor puts its key in it, and
// does not read what it does; whatever it holds, the answer is the same and
// names no key. (Until the third fix round an owner's file that carried the
// key check counted as keyed by its owner; three reviews found forms that
// checker accepted while nginx would have handed the key on, so the state
// and its checker were removed.)
func dbToolsOwnerFileRow(row *transport.SideDoorsDBToolsServer) *transport.SideDoorsDBToolsServer {
	row.State = transport.SideDoorsDBToolsOwnerConfig
	row.Detail = fmt.Sprintf("%s was changed outside CelikPanel, so CelikPanel does not manage it and does not put its key in it; whether other accounts of this server reach the tools' local server is as that file makes it", phpToolDBToolsConfPath)
	return row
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
	if dbToolsOwnersFile(file) {
		return dbToolsOwnerFileRow(row)
	}
	key, exists, keyErr := readDBToolsKey(ops.key)
	if !file.exists || strings.TrimSpace(content) == "" {
		row.State = transport.SideDoorsDBToolsNoConfig
		if keyErr != nil {
			row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, dbToolsKeyBadDetail(keyErr, content)
		}
		return row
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
