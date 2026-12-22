//go:build linux && !cgo

package main

// Run with CGO_ENABLED=0, as deploy/test-membership-go.sh does: the program is published without cgo,
// and one that needs the system's libraries could not start again once it is shut off from them.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// startedBySite: site starts its parts from its own file, which is this test's file here. A file
// "old-kernel" in the private folder makes the form meet a kernel that cannot shut it off.
func startedBySite() {
	if len(os.Args) < 2 {
		return
	}
	switch os.Args[1] {
	case "serve", "form":
		if private, ok := strings.CutPrefix(os.Args[2], "-private="); ok {
			if _, err := os.Stat(filepath.Join(private, "old-kernel")); err == nil {
				landlockABI = func() int { return landlockNeeded - 1 }
			}
		}
		main()
	case "shut-off": // data, mail port, then what probe takes
		port, _ := strconv.ParseUint(os.Args[3], 10, 16)
		fmt.Println("not shut off:", confine(os.Args[2], port, append([]string{"probe"}, os.Args[4:]...)...))
		os.Exit(1)
	case "end": // counts its starts in a file, then ends with this code
		f, _ := os.OpenFile(os.Args[2], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		_, _ = f.WriteString("x")
		code, _ := strconv.Atoi(os.Args[3])
		os.Exit(code)
	case "probe":
		probe(os.Args[2:])
		os.Exit(0)
	case "take-memory":
		mb, _ := strconv.Atoi(os.Args[2])
		var held [][]byte
		for range mb / 16 {
			held = append(held, bytes.Repeat([]byte{1}, 16<<20))
		}
		fmt.Println("has", len(held)*16)
		os.Exit(0)
	}
}

// probe tries each "kind=target" and prints it with "yes" or "no".
func probe(tries []string) {
	for _, try := range tries {
		kind, target, _ := strings.Cut(try, "=")
		var err error
		switch kind {
		case "read":
			_, err = os.ReadFile(target)
		case "list":
			_, err = os.ReadDir(target)
		case "write":
			err = os.WriteFile(target, []byte("x"), 0o600)
		case "connect":
			var c net.Conn
			if c, err = net.DialTimeout("tcp", target, 3*time.Second); err == nil {
				c.Close()
			}
		case "listen":
			_, err = net.Listen("tcp", target)
		case "listen-tcp": // without MPTCP, which Go prefers where the kernel has it
			config := net.ListenConfig{}
			config.SetMultipathTCP(false)
			_, err = config.Listen(context.Background(), "tcp", target)
		case "socket":
			_, err = net.Listen("unix", target)
		case "call":
			err = calls[target]()
		case "mptcp", "first-send", "unix":
			err = reach(kind, target)
		case "lookup":
			var c net.Conn
			if c, err = net.Dial("udp", target); err == nil {
				_, err = c.Write([]byte("x"))
			}
		case "signal":
			pid, _ := strconv.Atoi(target)
			err = syscall.Kill(pid, 0)
		case "run":
			err = exec.Command(target).Run()
		}
		answer := "yes"
		if errors.Is(err, os.ErrPermission) {
			answer = "no"
		} else if err != nil {
			answer = err.Error()
		}
		fmt.Printf("%s %s %s\n", kind, target, answer)
	}
}

// reach sends one byte to a server past the calls that Landlock looks at.
func reach(how, target string) error {
	family, protocol, address := unix.AF_INET, 0, unix.Sockaddr(&unix.SockaddrUnix{Name: target})
	if how == "unix" {
		family = unix.AF_UNIX
	} else {
		at := netip.MustParseAddrPort(target)
		address = &unix.SockaddrInet4{Port: int(at.Port()), Addr: at.Addr().As4()}
	}
	if how == "mptcp" {
		protocol = unix.IPPROTO_MPTCP
	}
	fd, err := unix.Socket(family, unix.SOCK_STREAM, protocol)
	if err != nil {
		return err
	}
	if how == "first-send" {
		return unix.Sendto(fd, []byte("x"), unix.MSG_FASTOPEN, address)
	}
	if err := unix.Connect(fd, address); err != nil {
		return err
	}
	_, err = unix.Write(fd, []byte("x"))
	return err
}

func socket(family, kind, protocol int) error {
	_, err := unix.Socket(family, kind, protocol)
	return err
}

func onTCP(use func(fd int) error) error {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, 0)
	if err != nil {
		return err
	}
	return use(fd)
}

// calls are system calls that open another way out. Where the kernel does not know one, its own answer
// would not be "not permitted".
var calls = map[string]func() error{
	"listen-unbound": func() error { return onTCP(func(fd int) error { return unix.Listen(fd, 1) }) },
	"smc-over-tcp": func() error {
		return onTCP(func(fd int) error { return unix.SetsockoptString(fd, unix.SOL_TCP, unix.TCP_ULP, "smc") })
	},
	"first-sendmsg": func() error {
		return onTCP(func(fd int) error {
			return unix.Sendmsg(fd, []byte("x"), nil, &unix.SockaddrInet4{Port: 1, Addr: [4]byte{127, 0, 0, 1}}, unix.MSG_FASTOPEN)
		})
	},
	"first-sendmmsg": func() error {
		return onTCP(func(fd int) error {
			_, _, e := unix.Syscall6(unix.SYS_SENDMMSG, uintptr(fd), 0, 0, unix.MSG_FASTOPEN, 0, 0)
			if e != 0 {
				return e
			}
			return nil
		})
	},
	"io_uring": func() error {
		var parameters [120]byte
		if _, _, e := unix.Syscall(unix.SYS_IO_URING_SETUP, 1, uintptr(unsafe.Pointer(&parameters)), 0); e != 0 {
			return e
		}
		return nil
	},
	"smc":       func() error { return socket(unix.AF_SMC, unix.SOCK_STREAM, 0) },
	"smc-inet":  func() error { return socket(unix.AF_INET, unix.SOCK_STREAM, 256) },
	"sctp":      func() error { return socket(unix.AF_INET, unix.SOCK_STREAM, unix.IPPROTO_SCTP) },
	"seqpacket": func() error { return socket(unix.AF_INET, unix.SOCK_SEQPACKET, 0) },
	"udplite":   func() error { return socket(unix.AF_INET, unix.SOCK_DGRAM, unix.IPPROTO_UDPLITE) },
	"netlink":   func() error { return socket(unix.AF_NETLINK, unix.SOCK_RAW, 0) },
	"vsock":     func() error { return socket(unix.AF_VSOCK, unix.SOCK_STREAM, 0) },
	"tcp6":      func() error { return socket(unix.AF_INET6, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, unix.IPPROTO_TCP) },
}

func TestWhatTheFormCannotReach(t *testing.T) {
	private, sockets := t.TempDir(), t.TempDir()
	local := filepath.Join(sockets, "database")
	if l, err := net.Listen("unix", local); err != nil {
		t.Fatal(err)
	} else {
		t.Cleanup(func() { l.Close() })
	}
	data := filepath.Join(private, "support")
	for _, folder := range []string{data, filepath.Join(private, "sessions")} {
		if err := os.Mkdir(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(private, "signing.key"), []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	listen := func() (string, string) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		_, port, _ := net.SplitHostPort(l.Addr().String())
		return l.Addr().String(), port
	}
	database, _ := listen()
	mail, mailPort := listen()
	tries := []struct{ try, want string }{
		{"read=" + filepath.Join(private, "signing.key"), "no"},
		{"list=" + private, "no"},
		{"list=" + filepath.Join(private, "sessions"), "no"},
		{"write=" + filepath.Join(private, "signing.key"), "no"},
		{"write=" + filepath.Join(private, "x"), "no"},
		{"list=" + os.TempDir(), "no"},
		{fmt.Sprintf("read=/proc/%d/environ", os.Getpid()), "no"},
		{"read=/proc/self/environ", "no"},
		{"connect=" + database, "no"},
		{"mptcp=" + database, "no"},
		{"first-send=" + database, "no"},
		{"unix=" + local, "no"},
		{"listen=127.0.0.1:0", "no"},
		{"listen-tcp=127.0.0.1:0", "no"},
		{fmt.Sprintf("signal=%d", os.Getpid()), "no"},
		{"run=/usr/bin/true", "no"},
		{"connect=" + mail, "yes"},
		{"write=" + filepath.Join(data, "report"), "yes"},
		{"list=" + data, "yes"},
		{"socket=" + filepath.Join(data, "s"), "no"},
		{"lookup=" + mail, "yes"},
		{"call=tcp6", "yes"},
		{"read=/etc/hosts", "yes"},
	}
	for name := range calls {
		if name != "tcp6" {
			tries = append(tries, struct{ try, want string }{"call=" + name, "no"})
		}
	}
	args := []string{"shut-off", data, mailPort}
	want := ""
	for _, try := range tries {
		args = append(args, try.try)
		want += strings.Replace(try.try, "=", " ", 1) + " " + try.want + "\n"
	}
	out, err := exec.Command(os.Args[0], args...).CombinedOutput()
	if abi := landlockABI(); abi < landlockNeeded {
		if err == nil || !strings.Contains(string(out), "not shut off:") {
			t.Fatalf("Landlock %d, and the form was not refused: %s", abi, out)
		}
		return
	}
	if err != nil || string(out) != want {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, want)
	}
}

func TestTheFormsMemoryEndsWithItsLimit(t *testing.T) {
	for mb, fits := range map[int]bool{160: true, formMemory>>20 + 80: false} {
		command := exec.Command("/bin/sh", "-c", fmt.Sprintf(`ulimit -d %d; exec "$0" take-memory %d`, formMemory>>10, mb), os.Args[0])
		out, err := command.CombinedOutput()
		if fits != (err == nil) {
			t.Fatalf("%d MB: %v %.200s", mb, err, out)
		}
	}
}

type siteRun struct {
	t      *testing.T
	url    string
	cmd    *exec.Cmd
	logs   *bytes.Buffer
	client http.Client
}

func startSite(t *testing.T, prepare func(private string), env ...string) *siteRun {
	t.Helper()
	private, public, _ := privateFolder(t)
	if prepare != nil {
		prepare(private)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	l.Close()
	s := &siteRun{t: t, url: "http://127.0.0.1:" + port, logs: &bytes.Buffer{}}
	s.client = http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	temp := t.TempDir()
	s.cmd = program(append([]string{"PORT=" + port, "SITE_ORIGIN=" + s.url, "TMPDIR=" + temp, "PGHOST=" + temp, "PGDATABASE=none", "PGUSER=none",
		"PGPASSWORD=the-database-password", "SMTP_HOST=mail.example.test", "SMTP_USERNAME=noreply@example.test", "SMTP_PASSWORD=the-members-mailbox",
		"SUPPORT_SMTP_USER=support@example.test", "SUPPORT_SMTP_PASSWORD=the-forms-mailbox"}, env...),
		"site", "-private="+private, "-behind-web-server", "-test-signing-public-key="+public)
	s.cmd.Stderr = s.logs
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _ = s.cmd.Wait(); close(ended) }()
	t.Cleanup(func() {
		_ = s.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-ended:
		case <-time.After(20 * time.Second):
			_ = s.cmd.Process.Kill()
			<-ended
			t.Error("the program did not end when asked to")
		}
		if s.cmd.ProcessState.ExitCode() != 0 {
			t.Errorf("ended with %v: %s", s.cmd.ProcessState, s.logs)
		}
		if left, _ := os.ReadDir(temp); len(left) != 0 {
			t.Errorf("left in the temporary folder: %v", left)
		}
		if t.Failed() {
			t.Log(s.logs)
		}
	})
	s.wait("/account/", 503, "Üyelik hizmetine")
	return s
}

func (s *siteRun) get(path string) (int, string, http.Header) {
	response, err := s.client.Get(s.url + path)
	if err != nil {
		return 0, err.Error(), nil
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(body), response.Header
}

func (s *siteRun) wait(path string, status int, text string) {
	s.t.Helper()
	var got int
	var body string
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if got, body, _ = s.get(path); got == status && strings.Contains(body, text) {
			return
		}
	}
	s.t.Fatalf("%s: %d %.200s, want %d with %q", path, got, body, status, text)
}

// part finds a part's process and its environment.
func (s *siteRun) part(name string) (pid int, environment string) {
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		n, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		status, _ := os.ReadFile("/proc/" + entry.Name() + "/status")
		line, _ := os.ReadFile("/proc/" + entry.Name() + "/cmdline")
		if words := strings.Split(string(line), "\x00"); len(words) > 1 && words[1] == name && strings.Contains(string(status), fmt.Sprintf("PPid:\t%d\n", s.cmd.Process.Pid)) {
			env, _ := os.ReadFile("/proc/" + entry.Name() + "/environ")
			return n, string(env)
		}
	}
	s.t.Fatalf("no part %s", name)
	return 0, ""
}

const (
	formText    = "<form"
	closedText  = "This part is not available"
	memberFails = "Üyelik hizmetine" // the member service itself, without its database
)

func TestOnePartEndsAndTheOtherGoesOn(t *testing.T) {
	if landlockABI() < landlockNeeded {
		s := startSite(t, nil)
		s.wait("/support/", 503, closedText)
		return
	}
	s := startSite(t, nil)
	s.wait("/support/", 200, formText)
	s.wait("/tr/destek/", 200, formText)

	form, environment := s.part("form")
	for _, secret := range []string{"the-database-password", "the-members-mailbox", "noreply@example.test"} {
		if strings.Contains(environment, secret) {
			t.Errorf("the form's process was told %s", secret)
		}
	}
	member, environment := s.part("serve")
	if strings.Contains(environment, "the-forms-mailbox") || !strings.Contains(environment, "the-database-password") {
		t.Error("the member service's environment")
	}
	limits, _ := os.ReadFile(fmt.Sprintf("/proc/%d/limits", form))
	if !strings.Contains(string(limits), strconv.Itoa(formMemory)) {
		t.Errorf("no memory limit on the form: %s", limits)
	}

	for _, c := range []struct {
		pid                    int
		gone, answers          string
		goneText, answersText  string
		goneBefore, answerCode int
	}{
		{form, "/support/", "/account/", formText, memberFails, 200, 503},
		{member, "/account/", "/support/", memberFails, formText, 503, 200},
	} {
		if err := syscall.Kill(c.pid, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		s.wait(c.gone, 503, closedText)
		if status, body, _ := s.get(c.answers); status != c.answerCode || !strings.Contains(body, c.answersText) {
			t.Fatalf("%s while the other part is away: %d %.200s", c.answers, status, body)
		}
		s.wait(c.gone, c.goneBefore, c.goneText) // started again
	}
}

func TestAFormThatCannotBeShutOffStaysClosed(t *testing.T) {
	s := startSite(t, func(private string) {
		if err := os.WriteFile(filepath.Join(private, "old-kernel"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	})
	time.Sleep(3 * time.Second) // longer than the first pauses before a new start
	s.wait("/support/", 503, closedText)
	s.wait("/account/", 503, memberFails)
	_ = s.cmd.Process.Signal(syscall.SIGTERM)
	time.Sleep(time.Second)
	if n := strings.Count(s.logs.String(), "the form is closed"); n != 1 {
		t.Fatalf("tried %d times: %s", n, s.logs)
	}
}

// The form sees for itself that the key's folder is shut and the call filter is in place; told so while
// they are not, it does not start.
func TestTheFormChecksThatTheKeyIsShut(t *testing.T) {
	private, _, _ := privateFolder(t)
	socket := filepath.Join(t.TempDir(), "s")
	code, _, stderr := run(t, []string{"SUPPORT_SOCKET=" + socket, "DATA_DIR=" + t.TempDir()}, "form", "-private="+private, "-listening=3")
	if code != exitNotConfined || !strings.Contains(stderr, "are not shut to it") {
		t.Fatalf("%d %s", code, stderr)
	}
	if os.Geteuid() == 0 {
		return // no folder is shut to root
	}
	if err := os.Chmod(private, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(private, 0o700)
	code, _, stderr = run(t, []string{"SUPPORT_SOCKET=" + socket, "DATA_DIR=" + t.TempDir()}, "form", "-private="+private, "-listening=3")
	if code != exitNotConfined || !strings.Contains(stderr, "could reach other programs") {
		t.Fatalf("%d %s", code, stderr)
	}
}

// Go ends a program that ran out of memory with 2: such a form is started again and again. One that
// cannot be shut off, or has settings it cannot run with, is not.
func TestWhichEndsAreFinal(t *testing.T) {
	for code, final := range map[int]bool{0: false, 1: false, 2: false, exitNotConfined: true, exitSettings: true} {
		starts := filepath.Join(t.TempDir(), "starts")
		p := newPart("form", "", []string{"end", starts, strconv.Itoa(code)}, nil)
		p.giveUp, p.pauses = formGivesUp, []time.Duration{10 * time.Millisecond}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		p.keep(ctx, os.Args[0], nil)
		cancel()
		if n, _ := os.ReadFile(starts); (len(n) == 1) != final || len(n) == 0 {
			t.Errorf("ended with %d: started %d times", code, len(n))
		}
	}
}

// A member service that cannot start ends the program, so that the panel says so.
func TestWithoutTheMemberServiceNothingStarts(t *testing.T) {
	private, _, _ := privateFolder(t)
	code, _, stderr := run(t, []string{"PORT=1", "SITE_ORIGIN=https://example.test", "PGDATABASE=none", "PGUSER=none", "TMPDIR=" + t.TempDir()},
		"site", "-private="+private) // its key is not the expected one
	if code != 1 || !strings.Contains(stderr, "the member service did not start") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestTheFrontGoesByThePath(t *testing.T) {
	seen := func(name string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, name+" "+r.URL.RequestURI()) })
	}
	handler := front(seen("member"), seen("form"))
	for path, want := range map[string]string{
		"/account/": "200 member /account/", "/account/index.php?action=refresh": "200 member /account/index.php?action=refresh",
		"/support/": "200 form /support/", "/support/desk?x=1": "200 form /support/desk?x=1", "/tr/destek/status": "200 form /tr/destek/status",
		"/support?kind=q": "301 /support/?kind=q", "/tr/destek": "301 /tr/destek/",
		"/": "404", "/account": "404", "/account/x": "404", "/supportx": "404", "/tr/": "404", "//support/": "404", "/account/../support/": "404",
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "http://example.test/", nil)
		r.RequestURI = path
		r.URL.Path, r.URL.RawQuery, _ = strings.Cut(path, "?")
		handler.ServeHTTP(w, r)
		got := strconv.Itoa(w.Code)
		switch w.Code {
		case 200:
			got += " " + w.Body.String()
		case 301:
			got += " " + w.Header().Get("Location")
		}
		if got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}

func TestWhatAPartIsToldOfTheVisitor(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %q", r.Host, r.Header.Values("X-Forwarded-For"))
	})}
	go server.Serve(l)
	defer server.Close()
	p := newPart("test", socket, nil, nil)
	ask := func(peer string, forwarded ...string) string {
		r := httptest.NewRequest(http.MethodGet, "http://celik.example.test/support/", nil)
		r.RemoteAddr = peer
		for _, line := range forwarded {
			r.Header.Add("X-Forwarded-For", line)
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		return fmt.Sprint(w.Code, " ", w.Body.String())
	}
	for _, c := range []struct {
		peer      string
		forwarded []string
		want      string
	}{
		{"127.0.0.1:5", []string{"1.2.3.4, 8.8.8.8"}, `200 celik.example.test ["8.8.8.8"]`},
		{"127.0.0.1:5", []string{"1.2.3.4", "2001:db8::1"}, `200 celik.example.test ["2001:db8::1"]`},
		{"127.0.0.1:5", nil, `200 celik.example.test ["127.0.0.1"]`},
	} {
		if got := ask(c.peer, c.forwarded...); got != c.want {
			t.Errorf("%v: %s, want %s", c.forwarded, got, c.want)
		}
	}
	for _, c := range [][]string{{"127.0.0.1:5", "nonsense"}, {"9.9.9.9:5", "8.8.8.8"}} {
		if got := ask(c[0], c[1]); !strings.HasPrefix(got, "503") {
			t.Errorf("%v: %s", c, got)
		}
	}
	p.running.Store(partRequests)
	if got := ask("127.0.0.1:5", "8.8.8.8"); !strings.HasPrefix(got, "503") || p.running.Load() != partRequests {
		t.Errorf("past the most requests: %s", got)
	}
}
