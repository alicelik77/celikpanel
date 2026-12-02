package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C2, part 2: the side doors' sub-step that keys the tools' server.

// testDBToolsServer is a recorded host: the tools' file in memory, nginx's
// commands and the tools' answers as the test sets them.
type testDBToolsServer struct {
	file      mailFileSnapshot
	written   []string
	snapshots int
	restored  int
	tests     int
	reloads   int
	dumps     int
	probes    []string
	dumpErr   error
	testErr   error
	reloadErr error
	// answers: whether a tool answers before (false) or after (true) the
	// write.
	answersBefore, answersAfter map[string]bool
	// publishMode, when set, is the mode the recorded write leaves on disk
	// whatever it was asked (a writer that kept an existing file's mode).
	publishMode os.FileMode
	// Third fix round, point 3: the tools' server refuses a request without
	// the key once nginx has reloaded openUntilReloads times (0: from the
	// start), never when neverRefuses; keyless counts the questions.
	openUntilReloads int
	neverRefuses     bool
	keyless          int
}

func (h *testDBToolsServer) ops(t *testing.T, key dbToolsKeyOps) dbToolsServerOps {
	return dbToolsServerOps{
		key:            key,
		nginxInstalled: func() bool { return true },
		snapshot:       func() (mailFileSnapshot, error) { h.snapshots++; return h.file, nil },
		write: func(content []byte) error {
			h.written = append(h.written, string(content))
			mode := dbToolsConfMode(content)
			if h.publishMode != 0 {
				mode = h.publishMode
			}
			h.file = mailFileSnapshot{path: h.file.path, exists: true, content: content, mode: mode}
			return nil
		},
		restore: func(previous mailFileSnapshot) error {
			h.restored++
			h.file = previous
			return nil
		},
		dump: func(context.Context) (string, error) {
			h.dumps++
			if h.dumpErr != nil {
				return "", h.dumpErr
			}
			return testNginxMain, nil
		},
		test:     func(context.Context) error { h.tests++; return h.testErr },
		reload:   func(context.Context) error { h.reloads++; return h.reloadErr },
		readConf: testNginxDisk(testNginxMain),
		probe: func(_ context.Context, tool, _ string) error {
			h.probes = append(h.probes, tool)
			answers := h.answersBefore
			if len(h.written) > 0 && h.restored == 0 {
				answers = h.answersAfter
			}
			if answers[tool] {
				return nil
			}
			return errors.New("it did not answer")
		},
		version: func(string) string { return "8.4" },
		keyless: func(context.Context) (bool, string) {
			h.keyless++
			if h.neverRefuses || h.reloads < h.openUntilReloads {
				return false, "it answered 200 without the key"
			}
			return true, ""
		},
	}
}

func testDBToolsHost(content string, mode os.FileMode) *testDBToolsServer {
	return &testDBToolsServer{
		file:          mailFileSnapshot{path: "/etc/nginx/conf.d/celikpanel-dbtools.conf", exists: content != "", content: []byte(content), mode: mode},
		answersBefore: map[string]bool{"phpmyadmin": true, "phppgadmin": true},
		answersAfter:  map[string]bool{"phpmyadmin": true, "phppgadmin": true},
	}
}

func assertNoKeyIn(t *testing.T, row *transport.SideDoorsDBToolsServer) {
	t.Helper()
	if testHex64.MatchString(row.Detail) || testHex64.MatchString(row.Path) {
		t.Fatalf("the step's answer must never carry the key")
	}
}

func TestDBToolsServerStepKeysCelikPanelsForm(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	for name, earlier := range map[string]string{
		"8306 form":    renderDBToolsConfig(tools, roots, sockets),
		"alpha.103":    legacyRenderDBToolsConfig(tools, roots, sockets),
		"keyed, other": renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyB, dbToolsServerLimits{}),
	} {
		t.Run(name, func(t *testing.T) {
			key, _ := testDBToolsKeyOps(t)
			host := testDBToolsHost(earlier, 0o644)
			row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
			if row.State != transport.SideDoorsDBToolsWritten || len(host.written) != 1 || host.tests != 1 || host.reloads != 1 || host.restored != 0 {
				t.Fatalf("CelikPanel's own form is keyed once, checked and reloaded: %+v written=%d tests=%d reloads=%d", row, len(host.written), host.tests, host.reloads)
			}
			made, _, err := readDBToolsKey(key)
			if err != nil {
				t.Fatal(err)
			}
			if got, limits, ok := dbToolsKeyedForm(host.written[0]); !ok || got != made || limits != (dbToolsServerLimits{BodyLimit: true, ReadTimeout: true}) {
				t.Fatalf("the written form asks for the key file's key, with both lines where the owner set none")
			}
			// The step read the file back after its write, before nginx was
			// asked (first fix round, point 1). (That the real writer leaves
			// the keyed file 0600 root's is shown through the real writer:
			// TestDBToolsKeyedFileIsRootOnlyOverAnEarlierFile; that the
			// read-back refuses a file others can read: "the written file is
			// readable by others" below. Second fix round, point 5: the
			// stub's own mode alone proved nothing.)
			if host.snapshots != 2 {
				t.Fatalf("the file is read before and once after its write: %d reads", host.snapshots)
			}
			assertNoKeyIn(t, row)
			// The next start: current, nothing written or reloaded.
			host.file.uid = 0
			again := closeDBToolsServerWith(context.Background(), host.ops(t, key))
			if again.State != transport.SideDoorsDBToolsKeyed || len(host.written) != 1 || host.reloads != 1 {
				t.Fatalf("a current keyed file is left alone: %+v", again)
			}
		})
	}
}

// Third fix round, point 3: "the file is current" also means nginx has
// loaded it. A current keyed file is never written; the tools' server is
// asked once without the key; only when it does not refuse are nginx -t and
// one graceful reload run and the question asked again.
func TestDBToolsServerStepCurrentMeansLoaded(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	current := func(t *testing.T) (dbToolsKeyOps, *testDBToolsServer) {
		key, _ := testDBToolsKeyOps(t)
		if _, _, err := ensureDBToolsKey(key); err != nil {
			t.Fatal(err)
		}
		held, _, _ := readDBToolsKey(key)
		return key, testDBToolsHost(renderDBToolsKeyedConfig(tools, roots, sockets, held, dbToolsServerLimits{BodyLimit: true, ReadTimeout: true}), 0o600)
	}
	t.Run("a refusing server: no reload", func(t *testing.T) {
		key, host := current(t)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsKeyed || host.keyless != 1 || host.tests != 0 || host.reloads != 0 || len(host.written) != 0 || len(host.probes) != 0 {
			t.Fatalf("current and loaded: one question, nothing else: %+v asks=%d tests=%d reloads=%d", row, host.keyless, host.tests, host.reloads)
		}
	})
	t.Run("an open server: one reload, then done", func(t *testing.T) {
		key, host := current(t)
		host.openUntilReloads = 1
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsKeyed || host.keyless != 2 || host.tests != 1 || host.reloads != 1 || len(host.written) != 0 || host.restored != 0 {
			t.Fatalf("nginx -t, one reload, asked again, no write: %+v asks=%d tests=%d reloads=%d", row, host.keyless, host.tests, host.reloads)
		}
		assertNoKeyIn(t, row)
	})
	t.Run("still open after the reload: failed, one reload only", func(t *testing.T) {
		key, host := current(t)
		host.neverRefuses = true
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.keyless != 2 || host.tests != 1 || host.reloads != 1 || len(host.written) != 0 || host.restored != 0 {
			t.Fatalf("failed after one reload, nothing written: %+v asks=%d tests=%d reloads=%d", row, host.keyless, host.tests, host.reloads)
		}
		if !strings.Contains(row.Detail, "after nginx was reloaded once") || !strings.Contains(row.Detail, "the file was not changed") {
			t.Fatalf("the line says what was found: %s", row.Detail)
		}
		assertNoKeyIn(t, row)
		// The next start does the same, once again: one reload per run, no loop
		// inside a run.
		_ = closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if host.reloads != 2 || len(host.written) != 0 {
			t.Fatalf("one reload per run: %d", host.reloads)
		}
	})
	t.Run("nginx -t refuses for the owner's reason", func(t *testing.T) {
		key, host := current(t)
		host.neverRefuses = true
		host.testErr = errors.New("nginx: [emerg] unknown directive \"foo\" in /etc/nginx/sites-enabled/x:3")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsNginxOwner || host.reloads != 0 || len(host.written) != 0 || !strings.Contains(row.Detail, "sites-enabled/x:3") {
			t.Fatalf("nothing changes and nginx's line is said: %+v", row)
		}
	})
	t.Run("the reload fails", func(t *testing.T) {
		key, host := current(t)
		host.neverRefuses = true
		host.reloadErr = errors.New("nginx.service is not active, cannot reload")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.keyless != 1 || host.reloads != 1 || len(host.written) != 0 || !strings.Contains(row.Detail, "did not reload") {
			t.Fatalf("failed, the file unchanged: %+v", row)
		}
	})
}

// testDBToolsOwnerShapes are tools' files the server owner wrote or changed:
// without a check of their own, with one (the refusal text, the mark and the
// blanked parameter as CelikPanel's form has them, with key), with includes
// before or after it, and CelikPanel's keyed form with a line added.
func testDBToolsOwnerShapes(key string) map[string]string {
	tools, roots, sockets := testDBToolsParts()
	owners := strings.Replace(renderDBToolsConfig(tools, roots, sockets), "    server_name _;\n", "    server_name _;\n    access_log off;\n", 1)
	withBlank := strings.ReplaceAll(owners, "            fastcgi_pass", "            fastcgi_param HTTP_X_CELIKPANEL_TOOLS \"\";\n            fastcgi_pass")
	withBlank = strings.ReplaceAll(withBlank, "        fastcgi_pass", "        fastcgi_param HTTP_X_CELIKPANEL_TOOLS \"\";\n        fastcgi_pass")
	check := "    if ($http_x_celikpanel_tools != \"" + key + "\") {\n        return 403 \"celikpanel-dbtools-key-refused\\n\";\n    }\n    add_header X-CelikPanel-Tools-Keyed 1 always;\n"
	with := func(lines string) string {
		return strings.Replace(withBlank, "    server_name _;\n", "    server_name _;\n"+lines, 1)
	}
	return map[string]string{
		"a line added, no check of its own": owners,
		"a check of its own":                with(check),
		"an include before its check":       with("    include /etc/nginx/snippets/tools-extra.conf;\n" + check),
		"an include after its check":        with(check + "    include /etc/nginx/snippets/tools-extra.conf;\n"),
		"only the refusal, nothing blanked": strings.Replace(owners, "    server_name _;\n", "    server_name _;\n    if ($http_x_celikpanel_tools != \""+key+"\") { return 403 \"celikpanel-dbtools-key-refused\\n\"; }\n", 1),
		"CelikPanel's keyed form edited":    strings.Replace(renderDBToolsKeyedConfig(tools, roots, sockets, key, dbToolsServerLimits{}), "    server_name _;\n", "    server_name _;\n    client_max_body_size 64m;\n", 1),
	}
}

// Third fix round, point 1: a tools' file that is not exactly one of
// CelikPanel's own forms is the owner's, whatever it holds: one state, never
// written, nothing asked of nginx, no key made for it or put in it, and its
// answer names no key and teaches no lines. (Until this round a file with a
// check of its own, root's and 0600, counted as keyed by its owner.)
func TestDBToolsServerStepOwnersFileHasOneState(t *testing.T) {
	for name, content := range testDBToolsOwnerShapes(testDBToolsKeyA) {
		for _, mode := range []os.FileMode{0o600, 0o644} {
			for _, keyFile := range []bool{false, true} {
				key, _ := testDBToolsKeyOps(t)
				if keyFile {
					if err := os.WriteFile(key.path, []byte(testDBToolsKeyA+"\n"), 0o640); err != nil {
						t.Fatal(err)
					}
					if err := os.Chmod(key.path, 0o640); err != nil {
						t.Fatal(err)
					}
				}
				host := testDBToolsHost(content, mode)
				host.file.uid = 0
				row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
				if row.State != transport.SideDoorsDBToolsOwnerConfig || len(host.written) != 0 || host.restored != 0 || host.dumps != 0 || host.tests != 0 || host.reloads != 0 || len(host.probes) != 0 {
					t.Fatalf("%s (%04o, key file %v): the owner's file, nothing written or asked: %+v", name, mode, keyFile, row)
				}
				for _, want := range []string{"was changed outside CelikPanel", "does not put its key in it"} {
					if !strings.Contains(row.Detail, want) {
						t.Fatalf("%s: the answer says what was found and what it means (%q): %s", name, want, row.Detail)
					}
				}
				for _, taught := range []string{"<the key", "add_header", "fastcgi_param", "chmod", "return 403"} {
					if strings.Contains(row.Detail, taught) {
						t.Fatalf("%s: the answer teaches no lines (%q)", name, taught)
					}
				}
				assertNoKeyIn(t, row)
				if data, err := os.ReadFile(key.path); keyFile != (err == nil) || (keyFile && string(data) != testDBToolsKeyA+"\n") {
					t.Fatalf("%s: no key is made or replaced for an owner's file", name)
				}
				if read := readDBToolsServerWith(host.ops(t, key)); read.State != transport.SideDoorsDBToolsOwnerConfig || read.Detail != row.Detail {
					t.Fatalf("%s: the hourly read says the same: %+v", name, read)
				}
			}
		}
	}
}

// Third fix round, point 1(b): the state "keyed by the owner" and its checker
// are gone from the source (the names are put together here so that this
// file does not hold them).
func TestDBToolsOwnerKeyedStateIsGone(t *testing.T) {
	removed := []string{"owner" + "_keyed", "Owner" + "Keyed", "dbToolsOwner" + "FileLacks", "dbToolsOwner" + "CheckLines", "dbToolsKey" + "Condition", "dbToolsRaw" + "Escaped", "dbToolsProbe" + "KeyOps"}
	for _, path := range []string{
		"dbtools_upstream_step.go", "dbtools_upstream_key.go", "dbtools_upstream_limits.go",
		"../../internal/transport/side_doors.go", "../panel/side_doors.go", "../panel/monitoring_alerts.go",
		"../../web/src/i18n/screens/dbtoolsServer/en.ts", "../../web/src/i18n/screens/dbtoolsServer/tr.ts",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range removed {
			if strings.Contains(string(data), name) {
				t.Fatalf("%s still holds %s", path, name)
			}
		}
	}
}

func TestDBToolsServerStepRefusalsPutBack(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	earlier := renderDBToolsConfig(tools, roots, sockets)
	t.Run("nginx refuses its configuration for the owner's reason", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.dumpErr = errors.New("nginx: [emerg] unknown directive \"foo\" in /etc/nginx/sites-enabled/x:3")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsNginxOwner || len(host.written) != 0 || host.reloads != 0 || !strings.Contains(row.Detail, "sites-enabled/x:3") {
			t.Fatalf("nothing changes and nginx's line is said: %+v", row)
		}
	})
	t.Run("nginx -t refuses the keyed form", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.testErr = errors.New("nginx: [emerg] invalid condition \"" + testDBToolsKeyA + "\"")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.restored != 1 || host.reloads != 0 || string(host.file.content) != earlier {
			t.Fatalf("the previous file is put back, nothing reloaded: %+v", row)
		}
		assertNoKeyIn(t, row)
	})
	// First fix round, point 1: a write that leaves the keyed file readable
	// by others (a writer that kept the earlier file's 0644) is put back
	// before nginx is asked anything.
	t.Run("the written file is readable by others", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.publishMode = 0o644
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.restored != 1 || host.tests != 0 || host.reloads != 0 || string(host.file.content) != earlier {
			t.Fatalf("a keyed file others can read is put back, nothing reloaded: %+v tests=%d reloads=%d", row, host.tests, host.reloads)
		}
		if !strings.Contains(row.Detail, "0644") {
			t.Fatalf("the line says the mode it found: %s", row.Detail)
		}
		assertNoKeyIn(t, row)
	})
	t.Run("the reload fails", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.reloadErr = errors.New("reload failed")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.restored != 1 || string(host.file.content) != earlier {
			t.Fatalf("the previous file is put back: %+v", row)
		}
	})
	t.Run("a tool that answered does not answer with the key", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.answersAfter = map[string]bool{"phpmyadmin": true}
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.restored != 1 || host.reloads != 2 || string(host.file.content) != earlier || !strings.Contains(row.Detail, "phpPgAdmin") {
			t.Fatalf("put back, checked and reloaded again: %+v reloads=%d", row, host.reloads)
		}
	})
	t.Run("a tool that was already down does not hold the step back", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost(earlier, 0o644)
		host.answersBefore = map[string]bool{"phpmyadmin": true}
		host.answersAfter = map[string]bool{"phpmyadmin": true}
		if row := closeDBToolsServerWith(context.Background(), host.ops(t, key)); row.State != transport.SideDoorsDBToolsWritten {
			t.Fatalf("only the tools that answered before must answer after: %+v", row)
		}
	})
	t.Run("a bad key file stops it before anything is written", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		if err := os.WriteFile(key.path, []byte(testDBToolsKeyA+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		host := testDBToolsHost(earlier, 0o644)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsKeyBad || row.Path != key.path || len(host.written) != 0 || host.dumps != 0 {
			t.Fatalf("no keyed write without a good key: %+v", row)
		}
		// First fix round, point 6: what is true now, for an earlier form.
		if !strings.Contains(row.Detail, "does not ask for a key yet: the tools open through the panel as before") {
			t.Fatalf("the line says the tools still open: %s", row.Detail)
		}
		assertNoKeyIn(t, row)
	})
	// Third fix round, point 5(a): a key that could not be WRITTEN (a full
	// or read-only disk) is not a bad key file: its own state, the cause as
	// the system gave it and the owner's action; nothing to delete.
	t.Run("the key file cannot be written", func(t *testing.T) {
		for name, existing := range map[string]bool{"no key file yet": false, "an earlier key to renew": true} {
			key, _ := testDBToolsKeyOps(t)
			if existing {
				if _, _, err := ensureDBToolsKey(key); err != nil {
					t.Fatal(err)
				}
			}
			key.write = func(string, []byte, uint32) error {
				return errors.New("write /etc/celikpanel/.dbtools-upstream.key.tmp: no space left on device")
			}
			host := testDBToolsHost(earlier, 0o644)
			row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
			if row.State != transport.SideDoorsDBToolsKeyUnwritten || row.Path != key.path || len(host.written) != 0 || host.reloads != 0 {
				t.Fatalf("%s: its own state, nothing written: %+v", name, row)
			}
			for _, want := range []string{"could not write the database tools' key file", "no space left on device", "frees space on the disk or makes /etc/celikpanel writable", "the tools open through the panel as before"} {
				if !strings.Contains(row.Detail, want) {
					t.Fatalf("%s: the line says %q: %s", name, want, row.Detail)
				}
			}
			if strings.Contains(row.Detail, "deletes that file") {
				t.Fatalf("%s: a key that could not be written is not a file to delete: %s", name, row.Detail)
			}
			assertNoKeyIn(t, row)
		}
	})
	t.Run("the put-back's renewal cannot write the key", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		if _, _, err := ensureDBToolsKey(key); err != nil {
			t.Fatal(err)
		}
		writes, write := 0, key.write
		key.write = func(path string, content []byte, gid uint32) error {
			if writes++; writes > 1 {
				return errors.New("open /etc/celikpanel/.dbtools-upstream.key.tmp: read-only file system")
			}
			return write(path, content, gid)
		}
		host := testDBToolsHost(earlier, 0o644)
		host.answersAfter = map[string]bool{"phpmyadmin": true}
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsFailed || host.reloads != 2 || writes != 2 {
			t.Fatalf("put back and reloaded; the renewal's write failed: %+v writes=%d", row, writes)
		}
		for _, want := range []string{"the key could not be replaced", "could not write the database tools' key file", "read-only file system", "frees space on the disk or makes /etc/celikpanel writable"} {
			if !strings.Contains(row.Detail, want) {
				t.Fatalf("the line says %q: %s", want, row.Detail)
			}
		}
		if strings.Contains(row.Detail, "deletes that file") {
			t.Fatalf("a key that could not be written is not a file to delete: %s", row.Detail)
		}
		assertNoKeyIn(t, row)
	})
	t.Run("no tools' file", func(t *testing.T) {
		key, _ := testDBToolsKeyOps(t)
		host := testDBToolsHost("", 0)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsNoConfig || len(host.written) != 0 {
			t.Fatalf("nothing to close: %+v", row)
		}
		if _, err := os.Stat(key.path); err != nil {
			t.Fatalf("the key is made so that every later write is keyed")
		}
	})
}

// Second fix round, point 1: a key lives only as long as the keyed form it
// was written for. Keying a form that does not check the key makes a new
// key; rewriting a keyed form keeps it; putting an earlier form back after
// nginx had loaded the keyed one replaces the key the panel's door may have
// learned from the keyed form.
func TestDBToolsServerStepKeyLivesOnlyWithItsKeyedForm(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	earlier := renderDBToolsConfig(tools, roots, sockets)
	keyFileWith := func(t *testing.T) (dbToolsKeyOps, string) {
		key, _ := testDBToolsKeyOps(t)
		if _, _, err := ensureDBToolsKey(key); err != nil {
			t.Fatal(err)
		}
		held, _, _ := readDBToolsKey(key)
		return key, held
	}
	t.Run("keying an earlier form makes a new key", func(t *testing.T) {
		key, held := keyFileWith(t)
		host := testDBToolsHost(earlier, 0o644)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		now, _, _ := readDBToolsKey(key)
		written, _, ok := dbToolsKeyedForm(host.written[0])
		if row.State != transport.SideDoorsDBToolsWritten || !ok || written == held || written != now {
			t.Fatalf("the keyed form asks for a new key, the key file holds it: %+v", row)
		}
		assertNoKeyIn(t, row)
	})
	t.Run("rewriting a keyed form keeps its key", func(t *testing.T) {
		key, held := keyFileWith(t)
		// Keyed without its optional lines: the step rewrites it with them.
		host := testDBToolsHost(renderDBToolsKeyedConfig(tools, roots, sockets, held, dbToolsServerLimits{}), 0o600)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		now, _, _ := readDBToolsKey(key)
		written, limits, _ := dbToolsKeyedForm(host.written[0])
		if row.State != transport.SideDoorsDBToolsWritten || written != held || now != held || limits != (dbToolsServerLimits{BodyLimit: true, ReadTimeout: true}) {
			t.Fatalf("a rewritten keyed form keeps the key: %+v", row)
		}
	})
	t.Run("an earlier form put back after nginx loaded the keyed one", func(t *testing.T) {
		key, _ := keyFileWith(t)
		host := testDBToolsHost(earlier, 0o644)
		host.answersAfter = map[string]bool{"phpmyadmin": true}
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		// What the panel's door could have learned: the key of the keyed
		// form nginx ran.
		learned, _, _ := dbToolsKeyedForm(host.written[0])
		now, _, _ := readDBToolsKey(key)
		if row.State != transport.SideDoorsDBToolsFailed || host.reloads != 2 || string(host.file.content) != earlier || now == learned || !dbToolsKeyText.MatchString(now) {
			t.Fatalf("after the put-back the key file's key differs from the one the door learned: %+v", row)
		}
		if !strings.Contains(row.Detail, "the key the keyed form asked for was replaced") {
			t.Fatalf("the line says the key was replaced: %s", row.Detail)
		}
		assertNoKeyIn(t, row)
	})
	t.Run("a put-back nginx did not load keeps the key nginx still runs", func(t *testing.T) {
		key, _ := keyFileWith(t)
		host := testDBToolsHost(earlier, 0o644)
		host.reloadErr = errors.New("reload failed")
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		learned, _, _ := dbToolsKeyedForm(host.written[0])
		if now, _, _ := readDBToolsKey(key); row.State != transport.SideDoorsDBToolsFailed || now != learned {
			t.Fatalf("nginx still runs the keyed form: its key stays: %+v", row)
		}
	})
	t.Run("a keyed form put back keeps its key", func(t *testing.T) {
		key, held := keyFileWith(t)
		host := testDBToolsHost(renderDBToolsKeyedConfig(tools, roots, sockets, held, dbToolsServerLimits{}), 0o600)
		host.answersAfter = map[string]bool{"phpmyadmin": true}
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if now, _, _ := readDBToolsKey(key); row.State != transport.SideDoorsDBToolsFailed || host.reloads != 2 || now != held {
			t.Fatalf("the keyed form put back still asks for its key: %+v", row)
		}
	})
}

func TestDBToolsServerReadChangesNothing(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	key, _ := testDBToolsKeyOps(t)
	// An earlier form before the step: only the step decides.
	host := testDBToolsHost(renderDBToolsConfig(tools, roots, sockets), 0o644)
	if row := readDBToolsServerWith(host.ops(t, key)); row.State != "" {
		t.Fatalf("an earlier form is the step's to decide: %+v", row)
	}
	if _, err := os.Stat(key.path); !os.IsNotExist(err) {
		t.Fatalf("a read makes no key")
	}
	keyed := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{})
	host = testDBToolsHost(keyed, 0o600)
	if row := readDBToolsServerWith(host.ops(t, key)); row.State != transport.SideDoorsDBToolsOutOfStep {
		t.Fatalf("a keyed file without its key file is out of step: %+v", row)
	}
	if err := os.WriteFile(key.path, []byte(testDBToolsKeyA+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(key.path, 0o640); err != nil {
		t.Fatal(err)
	}
	if row := readDBToolsServerWith(host.ops(t, key)); row.State != transport.SideDoorsDBToolsKeyed {
		t.Fatalf("keyed and in step: %+v", row)
	}
	host.file.mode = 0o644
	if row := readDBToolsServerWith(host.ops(t, key)); row.State != transport.SideDoorsDBToolsOutOfStep {
		t.Fatalf("a keyed file others can read is out of step: %+v", row)
	}
	if err := os.Chmod(key.path, 0o600); err != nil {
		t.Fatal(err)
	}
	row := readDBToolsServerWith(host.ops(t, key))
	if row.State != transport.SideDoorsDBToolsKeyBad || len(host.written) != 0 || host.reloads != 0 || host.dumps != 0 {
		t.Fatalf("a bad key file is said; the read changes nothing: %+v", row)
	}
	if !strings.Contains(row.Detail, "asks for its key: the panel opens the tools only while it can still read that same key") {
		t.Fatalf("the line says what is true for a keyed server: %s", row.Detail)
	}
	assertNoKeyIn(t, row)
}
