package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/loopbackowner"
)

// Slice C2, part 1: the key and the keyed form of the database tools' local
// server. Test keys are obviously fake constants; no test prints a key.

const (
	testDBToolsKeyA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testDBToolsKeyB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

var testHex64 = regexp.MustCompile(`[0-9a-fA-F]{64}`)

// testDBToolsKeyOps is a key file in a temporary folder whose owner reads as
// root:42 unless owner says otherwise.
func testDBToolsKeyOps(t *testing.T) (dbToolsKeyOps, *struct{ uid, gid uint32 }) {
	t.Helper()
	who := &struct{ uid, gid uint32 }{0, 42}
	return dbToolsKeyOps{
		path:     filepath.Join(t.TempDir(), "dbtools-upstream.key"),
		lstat:    os.Lstat,
		readFile: os.ReadFile,
		owner:    func(os.FileInfo) (uint32, uint32, bool) { return who.uid, who.gid, true },
		panelGID: func() (uint32, error) { return 42, nil },
		write: func(path string, content []byte, gid uint32) error {
			if gid != 42 {
				return errors.New("wrong group")
			}
			if err := os.WriteFile(path, content, 0o600); err != nil {
				return err
			}
			return os.Chmod(path, 0o640)
		},
		random: &testDBToolsCounter{},
	}, who
}

// testDBToolsCounter stands for the random source: each key the tests make
// gets bytes of its own (a counter, obviously not random), so a new key is
// told from the one before it.
type testDBToolsCounter struct{ next byte }

func (c *testDBToolsCounter) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = c.next
		c.next++
	}
	return len(p), nil
}

func TestDBToolsKeyMadeOnceAndKept(t *testing.T) {
	ops, _ := testDBToolsKeyOps(t)
	key, created, err := ensureDBToolsKey(ops)
	if err != nil || !created {
		t.Fatalf("first ensure: created=%v err=%v", created, err)
	}
	if !dbToolsKeyText.MatchString(key) {
		t.Fatalf("the key is not 64 lowercase hexadecimal characters")
	}
	info, err := os.Stat(ops.path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("key file mode: %v %v", info, err)
	}
	ops.random = bytes.NewReader(bytes.Repeat([]byte{0x11}, 64))
	again, created, err := ensureDBToolsKey(ops)
	if err != nil || created || again != key {
		t.Fatalf("second ensure must keep the key: created=%v same=%v err=%v", created, again == key, err)
	}
}

func TestDBToolsKeyBadFileIsNeverUsedNorReplaced(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mode    os.FileMode
		uid     uint32
		gid     uint32
		reason  string
	}{
		{"empty", "", 0o640, 0, 42, "is empty"},
		{"not a key", "hello\n", 0o640, 0, 42, "does not hold a key"},
		{"short", strings.Repeat("a", 63) + "\n", 0o640, 0, 42, "does not hold a key"},
		{"upper case", strings.ToUpper(testDBToolsKeyA) + "\n", 0o640, 0, 42, "does not hold a key"},
		{"readable by all", testDBToolsKeyA + "\n", 0o644, 0, 42, "has mode 0644"},
		{"root only", testDBToolsKeyA + "\n", 0o600, 0, 42, "has mode 0600"},
		{"not root's", testDBToolsKeyA + "\n", 0o640, 1000, 42, "is not owned by root"},
		{"another group", testDBToolsKeyA + "\n", 0o640, 0, 7, "is not in the group"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, who := testDBToolsKeyOps(t)
			who.uid, who.gid = tc.uid, tc.gid
			if err := os.WriteFile(ops.path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(ops.path, tc.mode); err != nil {
				t.Fatal(err)
			}
			key, created, err := ensureDBToolsKey(ops)
			var bad *errDBToolsKey
			if !errors.As(err, &bad) || key != "" || created {
				t.Fatalf("a bad key file must be refused: key empty=%v created=%v err=%v", key == "", created, err)
			}
			if !strings.Contains(err.Error(), tc.reason) || testHex64.MatchString(err.Error()) {
				t.Fatalf("the refusal must say why and never carry a key: %q", err.Error())
			}
			if data, _ := os.ReadFile(ops.path); string(data) != tc.content {
				t.Fatalf("a bad key file must never be replaced by itself")
			}
		})
	}
	t.Run("not a plain file", func(t *testing.T) {
		ops, _ := testDBToolsKeyOps(t)
		if err := os.Mkdir(ops.path, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ensureDBToolsKey(ops); err == nil || !strings.Contains(err.Error(), "is not a plain file") {
			t.Fatalf("a folder in the key's place must be refused: %v", err)
		}
	})
	t.Run("a link", func(t *testing.T) {
		ops, _ := testDBToolsKeyOps(t)
		target := filepath.Join(filepath.Dir(ops.path), "elsewhere")
		if err := os.WriteFile(target, []byte(testDBToolsKeyA+"\n"), 0o640); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, ops.path); err != nil {
			t.Skip("no symbolic links here")
		}
		if _, _, err := ensureDBToolsKey(ops); err == nil || !strings.Contains(err.Error(), "is not a plain file") {
			t.Fatalf("a link in the key's place must be refused: %v", err)
		}
	})
}

func testDBToolsParts() ([]string, map[string]string, map[string]string) {
	return []string{"phpmyadmin", "phppgadmin"},
		map[string]string{"phpmyadmin": "/usr/share/phpmyadmin", "phppgadmin": "/usr/share/phppgadmin"},
		map[string]string{"phpmyadmin": "/run/php/php8.4-fpm-celikpanel-phpmyadmin.sock", "phppgadmin": "/run/php/php8.4-fpm-celikpanel-phppgadmin.sock"}
}

// The key check runs before ANY location of the tools' server: it is the
// server block's own rewrite directive (blocks == [server]), it comes before
// the first location, it is the only if, and no location holds one. nginx
// runs a server's rewrite directives before it searches a location (and
// again after an internal redirect), so static files, the PHP check and the
// tools' PHP are all behind it. PHP never receives the key: every
// fastcgi_pass has the blanked parameter in its own block.
func TestDBToolsKeyedFormShape(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	for _, limits := range []dbToolsServerLimits{{}, {BodyLimit: true, ReadTimeout: true}} {
		conf := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, limits)
		statements, ok := nginxStatements("tools", conf)
		if !ok {
			t.Fatalf("the keyed form must read as nginx text")
		}
		ifs, firstLocation, passes, marks := 0, -1, 0, 0
		blanked := map[string]int{}
		https := map[string]int{}
		for i, statement := range statements {
			path := strings.Join(statement.blocks, "/")
			switch statement.words[0] {
			case "if":
				ifs++
				if path != "server" || firstLocation != -1 {
					t.Fatalf("the key check must be the server's own, before every location: %q at %d", path, i)
				}
				if len(statement.words) != 5 || statement.words[1] != "($http_x_celikpanel_tools" || statement.words[2] != "!=" || statement.words[3] != testDBToolsKeyA || statement.words[4] != ")" {
					t.Fatalf("the key check compares the header with the key")
				}
			case "return":
				if path != "server/if" || len(statement.words) != 3 || statement.words[1] != "403" || statement.words[2] != dbToolsKeyRefusedText+"\n" {
					t.Fatalf("a request without the key gets 403 with the refusal text, inside the check: %q %v", path, statement.words[1:])
				}
			case "location":
				if firstLocation == -1 {
					firstLocation = i
				}
			case "fastcgi_pass":
				passes++
			case "fastcgi_param":
				if len(statement.words) == 3 && statement.words[1] == dbToolsKeyParam && statement.words[2] == "" {
					blanked[path]++
				}
				if len(statement.words) == 3 && statement.words[1] == "HTTPS" && statement.words[2] == "on" {
					https[path]++
				}
			case "client_max_body_size", "fastcgi_read_timeout":
				if path != "server" {
					t.Fatalf("%s belongs to the server level", statement.words[0])
				}
			case "add_header":
				// First fix round, point 3: the mark at the server level
				// only, so the check's if block and every location inherit
				// it (nginx inherits add_header into a block without one of
				// its own) and "always" puts it on the 403 too.
				marks++
				if path != "server" || strings.Join(statement.words, " ")+";" != dbToolsKeyedMarkLine {
					t.Fatalf("the mark is the server level's only add_header: %q %v", path, statement.words)
				}
			}
		}
		if marks != 1 {
			t.Fatalf("exactly one add_header, the mark: %d", marks)
		}
		if ifs != 1 || firstLocation == -1 {
			t.Fatalf("exactly one key check and the tools' locations: ifs=%d", ifs)
		}
		if blanked["server/location"] != len(tools) || blanked["server/location/location"] != len(tools) || https["server/location/location"] != len(tools) {
			t.Fatalf("the blanked parameter in every PHP location and check, HTTPS on in the tools' PHP: %v %v", blanked, https)
		}
		// Each fastcgi_pass has the blanked parameter in its own block (read
		// line by line: a block opens at a line ending in "{").
		blank := false
		for _, line := range strings.Split(conf, "\n") {
			switch trimmed := strings.TrimSpace(line); {
			case strings.HasSuffix(trimmed, "{"):
				blank = false
			case trimmed == `fastcgi_param `+dbToolsKeyParam+` "";`:
				blank = true
			case strings.HasPrefix(trimmed, "fastcgi_pass "):
				if !blank {
					t.Fatalf("a fastcgi_pass without the key's parameter blanked in its block")
				}
			}
		}
		if passes != 4 {
			t.Fatalf("two tools, a PHP location and a check each: %d", passes)
		}
		if strings.Contains(conf, "client_max_body_size") != limits.BodyLimit || strings.Contains(conf, "fastcgi_read_timeout") != limits.ReadTimeout {
			t.Fatalf("the optional lines follow the decision")
		}
	}
}

func TestDBToolsKeyedFormRecognised(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	for _, limits := range []dbToolsServerLimits{{}, {BodyLimit: true}, {ReadTimeout: true}, {BodyLimit: true, ReadTimeout: true}} {
		conf := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyB, limits)
		key, got, ok := dbToolsKeyedForm(conf)
		if !ok || key != testDBToolsKeyB || got != limits || !managedDBToolsConfig(conf) {
			t.Fatalf("the keyed form is CelikPanel's own with its key and lines: ok=%v limits=%+v", ok, got)
		}
		if dbToolsConfMode([]byte(conf)) != 0o600 {
			t.Fatalf("the keyed form is root's only")
		}
	}
	for _, earlier := range []string{renderDBToolsConfig(tools, roots, sockets), legacyRenderDBToolsConfig(tools, roots, sockets)} {
		if !managedDBToolsConfig(earlier) {
			t.Fatalf("the 8306 form and alpha.103's stay CelikPanel's own")
		}
		if _, _, keyed := dbToolsKeyedForm(earlier); keyed || dbToolsConfMode([]byte(earlier)) != 0o644 {
			t.Fatalf("an earlier form is not keyed and keeps 0644")
		}
	}
	conf := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{})
	for name, edited := range map[string]string{
		"line added":     strings.Replace(conf, "    server_name _;\n", "    server_name _;\n    access_log off;\n", 1),
		"check removed":  strings.Replace(conf, "            fastcgi_param HTTP_X_CELIKPANEL_TOOLS \"\";\n", "", 1),
		"another return": strings.Replace(conf, "return 403", "return 404", 1),
		"bigger body":    strings.Replace(conf, "    server_name _;\n", "    server_name _;\n    client_max_body_size 64m;\n", 1),
	} {
		if managedDBToolsConfig(edited) {
			t.Fatalf("an edited keyed form is the owner's (%s)", name)
		}
	}
}

func TestDBToolsNextFormKeepsTheFilesForm(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	unkeyed := renderDBToolsConfig(tools, roots, sockets)
	keyed := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyB, dbToolsServerLimits{BodyLimit: true})

	ops, _ := testDBToolsKeyOps(t)
	// No key file: an earlier form stays as it is and makes no key.
	if isKeyed, _, _, err := dbToolsNextForm(unkeyed, ops); isKeyed || err != nil {
		t.Fatalf("without the step, an earlier form stays: %v %v", isKeyed, err)
	}
	if _, err := os.Stat(ops.path); !os.IsNotExist(err) {
		t.Fatalf("a move of an earlier form before the step makes no key")
	}
	// First fix round, point 5: a missing file (a first install) is written
	// keyed; the key is made.
	if isKeyed, made, _, err := dbToolsNextForm("", ops); !isKeyed || err != nil || !dbToolsKeyText.MatchString(made) {
		t.Fatalf("a first install is keyed with a new key: %v %v", isKeyed, err)
	}
	if err := os.Remove(ops.path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ops.path, []byte(testDBToolsKeyA+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ops.path, 0o640); err != nil {
		t.Fatal(err)
	}
	// An earlier form stays earlier even with a key: only the step turns it.
	if isKeyed, _, _, err := dbToolsNextForm(unkeyed, ops); isKeyed || err != nil {
		t.Fatalf("only the side doors step turns an earlier form: %v %v", isKeyed, err)
	}
	// A keyed form stays keyed with the key FILE's key and its own lines
	// (a tool installed, removed or moved after the step).
	isKeyed, key, limits, err := dbToolsNextForm(keyed, ops)
	if !isKeyed || err != nil || key != testDBToolsKeyA || limits != (dbToolsServerLimits{BodyLimit: true}) {
		t.Fatalf("a keyed form stays keyed: %v same=%v %+v %v", isKeyed, key == testDBToolsKeyA, limits, err)
	}
	// A missing file after the step is written keyed, with a NEW key (second
	// fix round, point 1: the deleted keyed file took its key with it).
	isKeyed, key, limits, err = dbToolsNextForm("", ops)
	if now, _, _ := readDBToolsKey(ops); !isKeyed || err != nil || key == testDBToolsKeyA || key != now {
		t.Fatalf("after the step a new file is keyed with a new key: %v %v", isKeyed, err)
	}
	// alpha.156 lab (2 Dec 2026): such a file has neither optional line; only
	// the side doors step writes them, at its next run. The release notes say
	// so ("A tools' file written where there was none"); if this changes,
	// they change with it.
	if limits != (dbToolsServerLimits{}) {
		t.Fatalf("a file written where there was none waits for the step for its optional lines: %+v", limits)
	}
	// A bad key file: nothing keyed and nothing open is written.
	if err := os.Chmod(ops.path, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, current := range []string{keyed, ""} {
		if _, _, _, err := dbToolsNextForm(current, ops); err == nil {
			t.Fatalf("a bad key file stops the write")
		}
	}
}

func TestRedactDBToolsKey(t *testing.T) {
	text := "nginx: [emerg] invalid condition \"" + testDBToolsKeyA + "\" in /etc/nginx/conf.d/celikpanel-dbtools.conf:7; " + strings.ToUpper(testDBToolsKeyB)
	out := redactDBToolsKey(text, testDBToolsKeyA)
	if testHex64.MatchString(out) || !strings.Contains(out, "celikpanel-dbtools.conf:7") {
		t.Fatalf("every 64-character hexadecimal run goes, the rest stays: %q", out)
	}
}

// The Agent's own check sends exactly the key the file on disk names, and a
// refusal for the key is said as such.
func TestDBToolsProbeSendsTheServedKey(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	dir := t.TempDir()
	conf := filepath.Join(dir, "celikpanel-dbtools.conf")
	oldConf, oldBase := phpToolDBToolsConfPath, dbToolsProbeBase
	t.Cleanup(func() { phpToolDBToolsConfPath, dbToolsProbeBase = oldConf, oldBase })
	phpToolDBToolsConfPath = conf

	var got []string
	unmarked := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get(dbToolsKeyHeader))
		served := dbToolsServedKey()
		if served != "" && !unmarked {
			w.Header().Set(dbToolsKeyedMark, "1")
		}
		if served != "" && r.Header.Get(dbToolsKeyHeader) != served {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(dbToolsKeyRefusedText + "\n"))
			return
		}
		if strings.HasPrefix(r.URL.Path, phpToolCheckPrefix) {
			_, _ = w.Write([]byte("celikpanel-php-check:ok:8.4.1"))
			return
		}
		_, _ = w.Write([]byte("<html><title>phpMyAdmin</title></html>"))
	}))
	defer server.Close()
	dbToolsProbeBase = server.URL

	// The 8306 form: no key is sent.
	if err := os.WriteFile(conf, []byte(renderDBToolsConfig(tools, roots, sockets)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4"); err != nil {
		t.Fatalf("the earlier form answers without a key: %v", err)
	}
	for _, sent := range got {
		if sent != "" {
			t.Fatalf("no key goes to a server whose file does not ask for one")
		}
	}
	// The keyed form (first fix round, point 3): the first request goes
	// without the key; the key goes only after the refusal text, then on the
	// next request while the answers carry the keyed form's mark.
	got = nil
	if err := os.WriteFile(conf, []byte(renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{})), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4"); err != nil {
		t.Fatalf("the keyed form answers the Agent's key: %v", err)
	}
	if len(got) != 3 || got[0] != "" || got[1] != testDBToolsKeyA || got[2] != testDBToolsKeyA {
		t.Fatalf("without, then with the key after the refusal, then with it (%d requests)", len(got))
	}
	// Answers without the mark: the next request goes without the key again.
	got, unmarked = nil, true
	if err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4"); err != nil {
		t.Fatalf("%v", err)
	}
	if len(got) != 4 || got[0] != "" || got[1] != testDBToolsKeyA || got[2] != "" || got[3] != testDBToolsKeyA {
		t.Fatalf("an answer without the mark ends the key until the next refusal (%d requests)", len(got))
	}
	unmarked = false
	// Another account's program on the tools' address (or a table that
	// cannot be read): second fix round, point 2, nothing at all is sent to
	// it, with or without the key: no connection is made.
	for _, verdict := range []loopbackowner.Verdict{loopbackowner.Other, loopbackowner.Unknown} {
		oldListener := dbToolsProbeListener
		dbToolsProbeListener = func() loopbackowner.Verdict { return verdict }
		got = nil
		err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4")
		dbToolsProbeListener = oldListener
		var listenerErr *phpToolProbeError
		if !errors.As(err, &listenerErr) || listenerErr.Kind != "tools_listener" || len(got) != 0 {
			t.Fatalf("nothing to a listener that is not root's: %v (%d requests)", err, len(got))
		}
	}
	// The server asks for another key: said as the key's refusal.
	dbToolsProbeBase = server.URL
	if err := os.WriteFile(conf, []byte(renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyB, dbToolsServerLimits{})), 0o600); err != nil {
		t.Fatal(err)
	}
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(dbToolsKeyRefusedText + "\n"))
	}))
	defer refusing.Close()
	dbToolsProbeBase = refusing.URL
	err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4")
	var typed *phpToolProbeError
	if !errors.As(err, &typed) || typed.Kind != "key_refused" || testHex64.MatchString(err.Error()) {
		t.Fatalf("a refusal for the key is said as such, without the key: %v", err)
	}
}

// Second fix round, point 2: the Agent's check never follows a redirect of
// the tools' server (the answer is judged as it is: nothing goes to the
// address it names, the key least of all), and each of its requests is a
// new connection checked before it is made.
func TestDBToolsProbeFollowsNoRedirect(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	conf := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	oldConf, oldBase, oldListener := phpToolDBToolsConfPath, dbToolsProbeBase, dbToolsProbeListener
	t.Cleanup(func() { phpToolDBToolsConfPath, dbToolsProbeBase, dbToolsProbeListener = oldConf, oldBase, oldListener })
	phpToolDBToolsConfPath = conf
	if err := os.WriteFile(conf, []byte(renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{})), 0o600); err != nil {
		t.Fatal(err)
	}
	elsewhere := 0
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { elsewhere++ }))
	defer other.Close()
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get(dbToolsKeyHeader))
		w.Header().Set(dbToolsKeyedMark, "1")
		if r.Header.Get(dbToolsKeyHeader) != testDBToolsKeyA {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(dbToolsKeyRefusedText + "\n"))
			return
		}
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusFound)
	}))
	defer server.Close()
	dbToolsProbeBase = server.URL
	checks := 0
	dbToolsProbeListener = func() loopbackowner.Verdict { checks++; return loopbackowner.Root }
	err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4")
	if elsewhere != 0 {
		t.Fatalf("the redirect was followed: %d requests elsewhere", elsewhere)
	}
	var typed *phpToolProbeError
	if !errors.As(err, &typed) || typed.Status != http.StatusFound {
		t.Fatalf("the redirect is judged as it is: %v", err)
	}
	if len(got) != 2 || checks != len(got) {
		t.Fatalf("one check before each new connection: %d checks, %d requests", checks, len(got))
	}
}

// Third fix round, point 3: the step's question whether nginx has loaded the
// keyed file goes without the key, through the Agent's checked dial: a
// refusal text is "loaded", any other answer is not, and a listener that is
// not root's is sent nothing.
func TestDBToolsServerRefusesKeylessAsksThroughTheCheckedDial(t *testing.T) {
	oldBase, oldListener := dbToolsProbeBase, dbToolsProbeListener
	t.Cleanup(func() { dbToolsProbeBase, dbToolsProbeListener = oldBase, oldListener })
	refusing := true
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get(dbToolsKeyHeader))
		if refusing {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(dbToolsKeyRefusedText + "\n"))
			return
		}
		http.Redirect(w, r, "/dbtool/", http.StatusFound)
	}))
	defer server.Close()
	dbToolsProbeBase = server.URL
	checks := 0
	verdict := loopbackowner.Root
	dbToolsProbeListener = func() loopbackowner.Verdict { checks++; return verdict }
	if refused, _ := dbToolsServerRefusesKeyless(context.Background()); !refused || len(got) != 1 || got[0] != "" || checks != 1 {
		t.Fatalf("the keyed form's refusal, asked once without the key over a checked connection: %v %d %d", refused, len(got), checks)
	}
	refusing = false
	if refused, seen := dbToolsServerRefusesKeyless(context.Background()); refused || len(got) != 2 || !strings.Contains(seen, "302") {
		t.Fatalf("any other answer (a redirect, not followed) is not the refusal: %v %q %d", refused, seen, len(got))
	}
	verdict = loopbackowner.Other
	if refused, _ := dbToolsServerRefusesKeyless(context.Background()); refused || len(got) != 2 {
		t.Fatalf("a listener that is not root's is sent nothing: %v %d", refused, len(got))
	}
}

// Third fix round, point 1: the Agent's own check asks an owner's file
// without a key only, whatever it holds, even when that file refuses with
// CelikPanel's refusal text and the key file holds the key it compares.
// (Until this round the key file's key went to an owner's file that carried
// the key check.)
func TestDBToolsProbeSendsNoKeyToAnOwnersFile(t *testing.T) {
	conf := filepath.Join(t.TempDir(), "celikpanel-dbtools.conf")
	oldConf, oldBase := phpToolDBToolsConfPath, dbToolsProbeBase
	t.Cleanup(func() { phpToolDBToolsConfPath, dbToolsProbeBase = oldConf, oldBase })
	phpToolDBToolsConfPath = conf
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get(dbToolsKeyHeader))
		w.Header().Set(dbToolsKeyedMark, "1")
		if r.Header.Get(dbToolsKeyHeader) != testDBToolsKeyA {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(dbToolsKeyRefusedText + "\n"))
			return
		}
		if strings.HasPrefix(r.URL.Path, phpToolCheckPrefix) {
			_, _ = w.Write([]byte("celikpanel-php-check:ok:8.4.1"))
			return
		}
		_, _ = w.Write([]byte("<html><title>phpMyAdmin</title></html>"))
	}))
	defer server.Close()
	dbToolsProbeBase = server.URL
	for name, content := range testDBToolsOwnerShapes(testDBToolsKeyA) {
		if err := os.WriteFile(conf, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got = nil
		if err := probePHPToolHTTP(context.Background(), phpToolPHPMyAdmin, "8.4"); err == nil {
			t.Fatalf("%s: a server that refuses without the key does not answer the check", name)
		}
		if len(got) == 0 {
			t.Fatalf("%s: the check asked the server", name)
		}
		for _, sent := range got {
			if sent != "" {
				t.Fatalf("%s: no key goes to an owner's file", name)
			}
		}
	}
}
