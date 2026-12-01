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

func TestDBToolsServerStepNeverRewritesTheOwnersFile(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	owners := strings.Replace(renderDBToolsConfig(tools, roots, sockets), "    server_name _;\n", "    server_name _;\n    access_log off;\n", 1)
	key, _ := testDBToolsKeyOps(t)
	host := testDBToolsHost(owners, 0o644)
	row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
	if row.State != transport.SideDoorsDBToolsOwnerConfig || len(host.written) != 0 || host.reloads != 0 || host.dumps != 0 {
		t.Fatalf("an owner's file is never rewritten nor reloaded: %+v", row)
	}
	for _, want := range []string{`if ($http_x_celikpanel_tools != "<the key in`, `return 403 "celikpanel-dbtools-key-refused\n"; }`, `fastcgi_param HTTP_X_CELIKPANEL_TOOLS "";`, "chmod 600", "mode 0644"} {
		if !strings.Contains(row.Detail, want) {
			t.Fatalf("the line names what to add (%q): %s", want, row.Detail)
		}
	}
	assertNoKeyIn(t, row)
	if _, err := os.Stat(key.path); err != nil {
		t.Fatalf("the key is made so that the owner can copy it into the file")
	}
	made, _, _ := readDBToolsKey(key)
	withBlank := strings.ReplaceAll(owners, "            fastcgi_pass", "            fastcgi_param HTTP_X_CELIKPANEL_TOOLS \"\";\n            fastcgi_pass")
	withBlank = strings.ReplaceAll(withBlank, "        fastcgi_pass", "        fastcgi_param HTTP_X_CELIKPANEL_TOOLS \"\";\n        fastcgi_pass")
	withCheck := func(check string) string {
		return strings.Replace(withBlank, "    server_name _;\n", "    server_name _;\n"+check, 1)
	}
	fullCheck := "    if ($http_x_celikpanel_tools != \"" + made + "\") {\n        return 403 \"celikpanel-dbtools-key-refused\\n\";\n    }\n    add_header X-CelikPanel-Tools-Keyed 1 always;\n"
	// First fix round, point 2: only the full lines, live at the server
	// level, in a root-only file, count as keyed by the owner.
	for name, tc := range map[string]struct {
		content string
		mode    os.FileMode
		missing string
	}{
		"the plain return 403":    {withCheck("    if ($http_x_celikpanel_tools != \"" + made + "\") { return 403; }\n"), 0o600, `return 403 "celikpanel-dbtools-key-refused\n"`},
		"the lines commented out": {withCheck(strings.ReplaceAll(fullCheck, "    ", "    # ")), 0o600, `return 403 "celikpanel-dbtools-key-refused\n"`},
		"inside a location":       {strings.Replace(withBlank, "        index index.php;\n", "        index index.php;\n"+strings.ReplaceAll(fullCheck, "    ", "        "), 1), 0o600, `return 403 "celikpanel-dbtools-key-refused\n"`},
		"after a break":           {withCheck("    break;\n" + fullCheck), 0o600, "before any other if"},
		"another key":             {withCheck(strings.Replace(fullCheck, made, testDBToolsKeyB, 1)), 0o600, `return 403 "celikpanel-dbtools-key-refused\n"`},
		// The first PHP location's blanked parameter (two lines there).
		"a PHP block not blanked": {strings.Replace(withCheck(fullCheck), `fastcgi_param HTTP_X_CELIKPANEL_TOOLS "";`, "access_log off;", 2), 0o600, `fastcgi_param HTTP_X_CELIKPANEL_TOOLS "";`},
		"readable by others":      {withCheck(fullCheck), 0o644, "mode 0644"},
		// First fix round, point 3: the keyed form's mark.
		"the mark missing":            {withCheck(strings.Replace(fullCheck, "    add_header X-CelikPanel-Tools-Keyed 1 always;\n", "", 1)), 0o600, "add_header X-CelikPanel-Tools-Keyed 1 always;"},
		"a location's own add_header": {strings.Replace(withCheck(fullCheck), "        index index.php;\n", "        index index.php;\n        add_header X-Frame-Options DENY;\n", 1), 0o600, "add_header X-CelikPanel-Tools-Keyed 1 always;"},
		// Second fix round, point 3 (the review's cases): nginx would not
		// refuse first, or the header would be handed on, or the text cannot
		// be read for certain.
		"an include before the check": {withCheck("    include /etc/nginx/snippets/tools-extra.conf;\n" + fullCheck), 0o600, "no include at the level of a server block before the key check"},
		"a break inside the check":    {withCheck(strings.Replace(fullCheck, "{\n        return 403", "{\n        break;\n        return 403", 1)), 0o600, "with nothing else in that if block"},
		"a rewrite last inside the check": {withCheck(strings.Replace(fullCheck, "{\n        return 403", "{\n        rewrite ^ /dbtool/phpmyadmin/ last;\n        return 403", 1)), 0o600,
			"with nothing else in that if block"},
		"a location with proxy_pass": {strings.Replace(withCheck(fullCheck), "        index index.php;\n", "        index index.php;\n        proxy_pass http://127.0.0.1:9000;\n", 1), 0o600, "no proxy_pass, grpc_pass, uwsgi_pass or scgi_pass in the file (it has proxy_pass"},
		"a grpc_pass and a uwsgi_pass": {strings.Replace(withCheck(fullCheck), "        index index.php;\n", "        index index.php;\n        grpc_pass grpc://127.0.0.1:9001;\n        uwsgi_pass 127.0.0.1:9002;\n", 1), 0o600,
			"(it has grpc_pass, uwsgi_pass"},
		"a backslash in the key":          {withCheck(strings.Replace(fullCheck, made, made[:5]+`\`+made[5:], 1)), 0o600, "written without a backslash"},
		"a backslash in the refusal text": {withCheck(strings.Replace(fullCheck, `refused\n`, `refuse\d\n`, 1)), 0o600, "written without a backslash"},
	} {
		host = testDBToolsHost(tc.content, tc.mode)
		row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
		if row.State != transport.SideDoorsDBToolsOwnerConfig || len(host.written) != 0 || !strings.Contains(row.Detail, tc.missing) {
			t.Fatalf("%s: the owner's file with lines missing names them (%q): %+v", name, tc.missing, row)
		}
		assertNoKeyIn(t, row)
	}
	// The full lines, the blanked parameter, root's and 0600: kept, nobody
	// needs to act.
	host = testDBToolsHost(withCheck(fullCheck), 0o600)
	if row := closeDBToolsServerWith(context.Background(), host.ops(t, key)); row.State != transport.SideDoorsDBToolsOwnerKeyed || len(host.written) != 0 {
		t.Fatalf("an owner's file that carries the key is kept and needs nobody: %+v", row)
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
