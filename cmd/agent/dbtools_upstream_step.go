package main

import (
	"context"
	"errors"
	"fmt"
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
// The key file is made before the tools' file is written, so the panel
// finds it at the first refusal; the panel sends the key only after the
// tools' server asked for it (cmd/panel/dbtool_upstream_key.go), so a key
// never reaches PHP through an earlier form that does not blank it.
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
		test:    bind.nginxTest,
		reload:  bind.nginxReload,
		probe:   bind.httpProbe,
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
	key, _, keyErr := ensureDBToolsKey(ops.key)
	keyBad := func() *transport.SideDoorsDBToolsServer {
		row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, keyErr.Error()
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
		return dbToolsOwnerFileRow(row, previous, key, keyErr)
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
	limits := dbToolsLimitsFrom(dump, phpToolDBToolsConfPath)
	row.BodyLimit, row.ReadTimeout = limits.BodyLimit, limits.ReadTimeout
	tools, roots, sockets := dbToolsFormParts(content)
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

// dbToolsOwnerFileRow says what an owner's own tools' file lacks: the key
// check at its server level, the blanked parameter beside each fastcgi_pass,
// and that only root reads it. The key itself is never named; the owner
// reads it from the key file.
func dbToolsOwnerFileRow(row *transport.SideDoorsDBToolsServer, file mailFileSnapshot, key string, keyErr error) *transport.SideDoorsDBToolsServer {
	content := string(file.content)
	var lacks []string
	if keyErr != nil {
		lacks = append(lacks, keyErr.Error())
	} else if !strings.Contains(content, fmt.Sprintf("if (%s != \"%s\")", dbToolsKeyVariable, key)) {
		lacks = append(lacks, fmt.Sprintf(`the line if (%s != "<the key in %s>") { return 403; } at its server level`, dbToolsKeyVariable, dbToolsKeyPath))
	}
	if passes := strings.Count(content, "fastcgi_pass "); strings.Count(content, fmt.Sprintf(`fastcgi_param %s "";`, dbToolsKeyParam)) < passes {
		lacks = append(lacks, fmt.Sprintf(`the line fastcgi_param %s ""; beside each fastcgi_pass`, dbToolsKeyParam))
	}
	if file.mode.Perm()&0o077 != 0 {
		lacks = append(lacks, "to be readable by root only (chmod 600)")
	}
	if len(lacks) == 0 {
		row.State = transport.SideDoorsDBToolsOwnerKeyed
		return row
	}
	row.State = transport.SideDoorsDBToolsOwnerConfig
	row.Detail = redactDBToolsKey(fmt.Sprintf("%s was changed outside CelikPanel, so CelikPanel does not rewrite it; it still answers every account of this server: it lacks %s", phpToolDBToolsConfPath, strings.Join(lacks, "; ")), key)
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
	key, exists, keyErr := readDBToolsKey(ops.key)
	if !file.exists || strings.TrimSpace(content) == "" {
		row.State = transport.SideDoorsDBToolsNoConfig
		if keyErr != nil {
			row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, keyErr.Error()
		}
		return row
	}
	if !managedDBToolsConfig(content) {
		if keyErr == nil && !exists {
			keyErr = &errDBToolsKey{Path: ops.key.path, Reason: "is missing (it is made at the panel's next start or by Try again)"}
		}
		return dbToolsOwnerFileRow(row, file, key, keyErr)
	}
	served, limits, keyed := dbToolsKeyedForm(content)
	if !keyed {
		return row
	}
	row.BodyLimit, row.ReadTimeout = limits.BodyLimit, limits.ReadTimeout
	switch {
	case keyErr != nil:
		row.State, row.Path, row.Detail = transport.SideDoorsDBToolsKeyBad, ops.key.path, keyErr.Error()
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
