package main

// The program as it is started: the test binary runs itself again as "membership"
// (MEMBERSHIP_RUN_MAIN). Keys are throwaway keys made here; no database is needed.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
)

func TestMain(m *testing.M) {
	if os.Getenv("MEMBERSHIP_RUN_MAIN") == "1" {
		os.Args = append([]string{"membership"}, strings.Split(os.Getenv("MEMBERSHIP_ARGS"), "\n")...)
		main()
	}
	startedBySite() // the parts, and what the tests of site.go let run in their place
	os.Exit(m.Run())
}

func program(env []string, args ...string) *exec.Cmd {
	command := exec.Command(os.Args[0], "-test.run=^$")
	command.Env = append([]string{"MEMBERSHIP_RUN_MAIN=1", "MEMBERSHIP_ARGS=" + strings.Join(args, "\n"), "PATH=" + os.Getenv("PATH")}, env...)
	return command
}

func run(t *testing.T, env []string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	command := program(env, args...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil && command.ProcessState == nil {
		t.Fatal(err)
	}
	return command.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func privateFolder(t *testing.T) (dir, publicHex, secretText string) {
	t.Helper()
	public, secret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir, secretText = t.TempDir(), base64.StdEncoding.EncodeToString(secret)
	if err := os.WriteFile(filepath.Join(dir, membership.SigningKeyFile), []byte(secretText), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, hex.EncodeToString(public), secretText
}

var settings = []string{"SITE_ORIGIN=https://example.test", "PGHOST=127.0.0.1", "PGPORT=1", "PGDATABASE=members", "PGUSER=members",
	"PGPASSWORD=never-in-a-log", "HOST=127.0.0.1", "PORT=0"}

func TestServeRefusesBeforeListening(t *testing.T) {
	dir, public, secret := privateFolder(t)
	test := "-test-signing-public-key=" + public
	without := func(name string) []string {
		out := []string{}
		for _, s := range settings {
			if !strings.HasPrefix(s, name+"=") {
				out = append(out, s)
			}
		}
		return out
	}
	for _, c := range []struct {
		what string
		env  []string
		args []string
		code int
		says string
	}{
		{"an unpinned key", settings, []string{"-private=" + dir}, 1, "pinned production key"},
		{"the production key named as a test key", settings, []string{"-private=" + dir, "-test-signing-public-key=" + hex.EncodeToString(membership.ProductionPublicKey())}, 2, "names the production key"},
		{"no private folder", settings, []string{test}, 2, "absolute path"},
		{"a relative private folder", settings, []string{test, "-private=data"}, 2, "absolute path"},
		{"a folder without a key", settings, []string{test, "-private=" + t.TempDir()}, 1, membership.SigningKeyFile},
		{"every address of the machine", settings, []string{test, "-private=" + dir, "-listen=0.0.0.0:0"}, 2, "loopback"},
		{"a name instead of an address", settings, []string{test, "-private=" + dir, "-listen=example.test:80"}, 2, "loopback"},
		{"HOST that is not the loopback", append(without("HOST"), "HOST=0.0.0.0"), []string{test, "-private=" + dir}, 2, "loopback"},
		{"a socket file by a relative path", settings, []string{test, "-private=" + dir, "-listen=unix:s", "-behind-web-server"}, 2, "absolute path"},
		{"a socket file without a web server in front", settings, []string{test, "-private=" + dir, "-listen=unix:" + filepath.Join(dir, "s")}, 2, "-behind-web-server"},
		{"no port", without("PORT"), []string{test, "-private=" + dir}, 2, "loopback"},
		{"no site address", without("SITE_ORIGIN"), []string{test, "-private=" + dir}, 1, "SITE_ORIGIN"},
		{"no database name", without("PGDATABASE"), []string{test, "-private=" + dir}, 1, "PGDATABASE"},
		{"a database elsewhere without TLS", append(without("PGHOST"), "PGHOST=192.0.2.4", "PGSSLMODE=disable"), []string{test, "-private=" + dir}, 1, "verify-full"},
		{"a word nobody asked for", settings, []string{test, "-private=" + dir, "extra"}, 2, ""},
	} {
		code, out, stderr := run(t, c.env, append([]string{"serve"}, c.args...)...)
		if code != c.code || !strings.Contains(stderr, c.says) {
			t.Errorf("%s: %d %s", c.what, code, stderr)
		}
		if strings.Contains(out+stderr, secret) || strings.Contains(out+stderr, "never-in-a-log") {
			t.Errorf("%s: a secret was printed", c.what)
		}
	}
}

func TestPublicKey(t *testing.T) {
	dir, public, secret := privateFolder(t)
	code, out, stderr := run(t, nil, "public-key", "-private="+dir)
	if code != 1 || strings.TrimSpace(out) != "license_public_key="+public || strings.Contains(out+stderr, secret) {
		t.Fatalf("an unpinned key: %d %q %q", code, out, stderr)
	}
	if code, _, stderr = run(t, nil, "public-key", "-private="+dir, "-test-signing-public-key="+public); code != 0 {
		t.Fatalf("the named key: %d %s", code, stderr)
	}
}

// The database does not answer: the program starts all the same (after a restart of the
// machine the database may come later), answers 503, says so once, and ends when asked.
func TestServeWaitsForItsDatabase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ends by a signal; the service runs on Linux")
	}
	t.Run("on a port", func(t *testing.T) { serveWithoutDatabase(t, "127.0.0.1:18379", http.DefaultClient) })
	t.Run("on a socket file an earlier run left", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "s")
		left, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		left.(*net.UnixListener).SetUnlinkOnClose(false)
		left.Close()
		client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", path)
		}}}
		defer client.CloseIdleConnections()
		serveWithoutDatabase(t, "unix:"+path, client)
	})
}

func serveWithoutDatabase(t *testing.T, listen string, client *http.Client) {
	dir, public, _ := privateFolder(t)
	command := program(settings, "serve", "-private="+dir, "-create-tables", "-behind-web-server", "-listen="+listen, "-test-signing-public-key="+public)
	pipe, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer command.Process.Kill()
	lines := make(chan string, 20)
	go func() {
		scanner := bufio.NewScanner(pipe)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	log := ""
	for !strings.Contains(log, "listening on") {
		select {
		case line := <-lines:
			log += line + "\n"
		case <-time.After(20 * time.Second):
			t.Fatalf("it did not listen: %s", log)
		}
	}
	if !strings.Contains(log, "answered 503") || strings.Contains(log, "never-in-a-log") {
		t.Fatalf("log: %s", log)
	}
	for path, want := range map[string]int{"/account/": 503, "/account/index.php": 503, "/": 404, "/account/config.json": 404, "/account/signing.key": 404} {
		response, err := client.Get("http://127.0.0.1:18379" + path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if response.StatusCode != want {
			t.Errorf("%s: %d, want %d", path, response.StatusCode, want)
		}
	}
	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	for range lines {
	}
	if err := command.Wait(); err != nil {
		t.Fatalf("the end: %v", err)
	}
}
