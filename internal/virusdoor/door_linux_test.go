package virusdoor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeScanner speaks clamd's side: it keeps what reached it and answers.
type fakeScanner struct {
	path     string
	listener net.Listener
	mu       sync.Mutex
	commands []string
	files    [][]byte
	// hold, when set, keeps each scan waiting until it is closed.
	hold            chan struct{}
	silent          atomic.Bool
	running, atMost atomic.Int32
}

func newFakeScanner(t *testing.T, path string) *fakeScanner {
	t.Helper()
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeScanner{path: path, listener: listener}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s
}

func (s *fakeScanner) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	command, err := r.ReadString(0)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.commands = append(s.commands, strings.Trim(command, "z\x00"))
	hold := s.hold
	s.mu.Unlock()
	if s.silent.Load() {
		_, _ = io.Copy(io.Discard, conn)
		return
	}
	switch command {
	case "zPING\x00":
		_, _ = conn.Write([]byte("PONG\x00"))
	case "zVERSION\x00":
		_, _ = conn.Write([]byte("ClamAV 1.5.5/1/today\x00"))
	case "zINSTREAM\x00":
		var file []byte
		for {
			var head [4]byte
			if _, err := io.ReadFull(r, head[:]); err != nil {
				return
			}
			size := binary.BigEndian.Uint32(head[:])
			if size == 0 {
				break
			}
			chunk := make([]byte, size)
			if _, err := io.ReadFull(r, chunk); err != nil {
				s.mu.Lock()
				s.commands = append(s.commands, "BROKEN CHUNK")
				s.mu.Unlock()
				return
			}
			file = append(file, chunk...)
		}
		s.mu.Lock()
		s.files = append(s.files, file)
		s.mu.Unlock()
		now := s.running.Add(1)
		for old := s.atMost.Load(); now > old && !s.atMost.CompareAndSwap(old, now); old = s.atMost.Load() {
		}
		if hold != nil {
			<-hold
		}
		s.running.Add(-1)
		if bytes.Contains(file, []byte("VIRUS")) {
			_, _ = conn.Write([]byte("stream: Test FOUND\x00"))
			return
		}
		_, _ = conn.Write([]byte("stream: OK\x00"))
	}
}

func (s *fakeScanner) got() ([]string, [][]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.commands...), append([][]byte(nil), s.files...)
}

type testDoor struct {
	t       *testing.T
	dir     string
	socket  string
	door    *Door
	scanner *fakeScanner
	dialMu  sync.Mutex
	peers   chan uint32
}

// shortLimits are the real ones with shorter times.
func shortLimits() Limits {
	l := DefaultLimits()
	l.Command, l.Idle, l.Upload = 300*time.Millisecond, 300*time.Millisecond, 5*time.Second
	l.Turn, l.Ready, l.Answer = 400*time.Millisecond, 400*time.Millisecond, 5*time.Second
	l.Linger, l.Recheck = 3*time.Second, 20*time.Millisecond
	return l
}

func openDoor(t *testing.T, limits Limits, withScanner bool) *testDoor {
	t.Helper()
	dir := t.TempDir()
	d := &testDoor{t: t, dir: dir, socket: filepath.Join(dir, "door.sock"), peers: make(chan uint32, 256)}
	d.passwd("one:x:1001:1001::/h/one:/x", "two:x:1002:1002::/h/two:/x", "three:x:1003:1003::/h/three:/x",
		"four:x:1004:1004::/h/four:/x", "five:x:1005:1005::/h/five:/x", "off:x:1009:1009::/h/off:/x")
	d.list("# the accounts", "one", "two  # with a note", "three", "four", "five")
	if withScanner {
		d.scanner = newFakeScanner(t, filepath.Join(dir, "scanner.sock"))
	}
	d.door = New(filepath.Join(dir, "scanner.sock"), filepath.Join(dir, "accounts"), filepath.Join(dir, "passwd"), limits)
	d.door.peer = func(*net.UnixConn) (uint32, error) { return <-d.peers, nil }
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: d.socket, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { defer close(ended); _ = d.door.Serve(ctx, listener) }()
	t.Cleanup(func() { cancel(); <-ended })
	return d
}

func (d *testDoor) write(name string, lines []string) {
	d.t.Helper()
	path := filepath.Join(d.dir, name)
	if err := os.WriteFile(path+".new", []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		d.t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		d.t.Fatal(err)
	}
}
func (d *testDoor) passwd(lines ...string) { d.write("passwd", lines) }
func (d *testDoor) list(lines ...string)   { d.write("accounts", lines) }

func (d *testDoor) dial(uid uint32) *net.UnixConn {
	d.t.Helper()
	d.dialMu.Lock()
	defer d.dialMu.Unlock()
	d.peers <- uid
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: d.socket, Net: "unix"})
	if err != nil {
		d.t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	d.t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func answer(conn net.Conn) string {
	defer conn.Close()
	all, _ := io.ReadAll(conn)
	return string(all)
}

func (d *testDoor) say(uid uint32, text string) string {
	conn := d.dial(uid)
	_, _ = conn.Write([]byte(text))
	return answer(conn)
}

func chunk(data []byte) []byte {
	return append(binary.BigEndian.AppendUint32(nil, uint32(len(data))), data...)
}

func stream(chunks ...[]byte) string {
	out := []byte("zINSTREAM\x00")
	for _, c := range chunks {
		out = append(out, chunk(c)...)
	}
	return string(append(out, 0, 0, 0, 0))
}

func TestTheThreeCommandsPassInEachForm(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	file := string(chunk([]byte("hello"))) + "\x00\x00\x00\x00"
	for sent, want := range map[string]string{
		"PING\n": "PONG\n", "PING\r\n": "PONG\n", "PING": "PONG\n", "zPING\x00": "PONG\x00", "nPING\n": "PONG\n",
		"VERSION\n": "ClamAV 1.5.5/1/today\n", "VERSION": "ClamAV 1.5.5/1/today\n",
		"zVERSION\x00": "ClamAV 1.5.5/1/today\x00", "nVERSION\n": "ClamAV 1.5.5/1/today\n",
		"INSTREAM\n" + file: "stream: OK\n", "zINSTREAM\x00" + file: "stream: OK\x00", "nINSTREAM\n" + file: "stream: OK\n",
	} {
		if got := d.say(1001, sent); got != want {
			t.Errorf("%q answered %q, want %q", sent, got, want)
		}
	}
	if got := d.say(1001, stream([]byte("a VI"), []byte("RUS"))); got != "stream: Test FOUND\x00" {
		t.Errorf("a virus over two chunks: %q", got)
	}
}

// Nothing of a refused connection reaches the scanner, whatever stands behind
// or around the command.
func TestEverythingElseIsRefusedBeforeTheScanner(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	for _, command := range []string{
		"SHUTDOWN", "RELOAD", "STATS", "VERSIONCOMMANDS", "SCAN /etc/passwd", "RAWSCAN /etc/passwd", "CONTSCAN /", "MULTISCAN /",
		"ALLMATCHSCAN /", "FILDES", "IDSESSION", "END", "STREAM", "DETSTATS", "DETSTATSCLEAR", "ping", "PING ", " PING", "PINGPING",
		"INSTREAM /x", "", "z", "n", "zPING", strings.Repeat("A", 5000),
	} {
		for _, sent := range []string{command + "\n", "n" + command + "\n", "z" + command + "\x00"} {
			got := strings.TrimRight(d.say(1001, sent), "\n\x00")
			if sent[0] == 'z' && !strings.Contains(sent, "\x00") && got == "" {
				continue // it never ended, and was let go
			}
			if got != sayUnknown {
				t.Errorf("%.40q answered %q", sent, got)
			}
		}
	}
	for _, sent := range []string{
		"zPING\x00zSHUTDOWN\x00", "nPING\nnRELOAD\n", "PING\nSHUTDOWN\n", "zVERSION\x00zPING\x00",
		"zPING\n", "zSHUTDOWN\x00zPING\x00", "nSHUTDOWN\nzINSTREAM\x00",
	} {
		if got := strings.TrimRight(d.say(1001, sent), "\n\x00"); got == "PONG" {
			t.Errorf("%q answered %q", sent, got)
		}
	}
	if commands, files := d.scanner.got(); len(commands) != 0 || len(files) != 0 {
		t.Fatalf("the scanner saw %q and %d files", commands, len(files))
	}
}

// A second command after the first has been answered finds a closed
// connection; behind a file it is never read as a command.
func TestASecondCommandNeverPasses(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	conn := d.dial(1001)
	_, _ = conn.Write([]byte("zPING\x00"))
	time.Sleep(50 * time.Millisecond)
	_, _ = conn.Write([]byte("zSHUTDOWN\x00"))
	if got := answer(conn); got != "PONG\x00" {
		t.Errorf("answered %q", got)
	}
	if got := d.say(1001, stream([]byte("x"))+"zSHUTDOWN\x00"); got != "stream: OK\x00" {
		t.Errorf("a command behind a file: %q", got)
	}
	commands, _ := d.scanner.got()
	for _, command := range commands {
		if command != "PING" && command != "INSTREAM" {
			t.Errorf("the scanner saw %q", command)
		}
	}
}

func TestBrokenChunksNeverStartAScan(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	for name, sent := range map[string]string{
		"half a length":        "zINSTREAM\x00\x00\x00",
		"a length that lies":   "zINSTREAM\x00\x00\x00\x00\x64only this",
		"no closing zero":      "zINSTREAM\x00" + string(chunk([]byte("whole"))),
		"a lie after a chunk":  "zINSTREAM\x00" + string(chunk([]byte("whole"))) + "\x00\x00\x01\x00half",
		"no chunk at all":      "zINSTREAM\x00",
		"a command as a chunk": "zINSTREAM\x00zSHUTDOWN\x00",
	} {
		for _, hangUp := range []bool{true, false} {
			conn := d.dial(1001)
			_, _ = conn.Write([]byte(sent))
			if hangUp {
				_ = conn.CloseWrite()
			}
			if got := answer(conn); strings.Contains(got, "OK") || strings.Contains(got, "FOUND") {
				t.Errorf("%s: %q", name, got)
			}
		}
	}
	commands, files := d.scanner.got()
	if len(files) != 0 {
		t.Errorf("%d broken files were scanned", len(files))
	}
	for _, command := range commands {
		if command == "BROKEN CHUNK" {
			t.Error("a broken chunk was handed on")
		}
	}
}

func TestTheSizeLimitAtItsEdge(t *testing.T) {
	// The size counts here and not the time: the test's own scanner needs
	// longer than the short limits for 25 MiB on a busy machine.
	limits := DefaultLimits()
	d := openDoor(t, limits, true)
	exact := bytes.Repeat([]byte("abcdefg."), int(limits.File)/8)
	send := func(chunks ...[]byte) string {
		all := []byte(stream(chunks...))
		conn := d.dial(1001)
		// Everything first, then the answer, as a simple client does.
		if _, err := conn.Write(all); err != nil {
			t.Logf("write: %v", err)
		}
		return answer(conn)
	}
	if got := send(exact); got != "stream: OK\x00" {
		t.Fatalf("exactly the limit: %q", got)
	}
	if _, files := d.scanner.got(); len(files) != 1 || !bytes.Equal(files[0], exact) {
		t.Fatal("the file did not arrive as it was sent")
	}
	for name, got := range map[string]string{
		"one byte more in a chunk of its own": send(exact, []byte("x")),
		"one byte more in the same chunk":     send(append(bytes.Clone(exact), 'x')),
		"one MiB more":                        send(append(bytes.Clone(exact), exact[:1<<20]...)),
	} {
		if got != sayTooLarge+"\x00" {
			t.Errorf("%s: %q", name, got)
		}
	}
	if got := d.say(1001, "zINSTREAM\x00\xff\xff\xff\xff"); got != sayTooLarge+"\x00" {
		t.Errorf("a length of 4 GiB: %q", got)
	}
	if _, files := d.scanner.got(); len(files) != 1 {
		t.Errorf("a file over the limit was scanned")
	}
}

func TestASlowOrSilentClientIsLetGo(t *testing.T) {
	limits := shortLimits()
	limits.Upload = 700 * time.Millisecond
	d := openDoor(t, limits, true)
	started := time.Now()
	if got := answer(d.dial(1001)); got != "" {
		t.Errorf("a silent client: %q", got)
	}
	// Bytes that come one by one stay under Idle and end at Upload.
	conn := d.dial(1001)
	_, _ = conn.Write([]byte("zINSTREAM\x00\x00\x00\xff\xff"))
	for time.Since(started) < 10*time.Second {
		if _, err := conn.Write([]byte("x")); err != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("a slow client kept its place for %v", took)
	}
	waitFor(t, "the places to be free", func() bool {
		d.door.mu.Lock()
		defer d.door.mu.Unlock()
		return len(d.door.open) == 0 && len(d.door.counts) == 0
	})
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited in vain for %s", what)
		}
	}
}

func TestAMissingOrHangingScannerIsSaid(t *testing.T) {
	d := openDoor(t, shortLimits(), false)
	started := time.Now()
	for _, sent := range []string{"zPING\x00", "zVERSION\x00", stream([]byte("x")), stream(make([]byte, 3<<20))} {
		if got := d.say(1001, sent); got != sayUnavailable+"\x00" {
			t.Errorf("no scanner: %q", got)
		}
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("a missing scanner took %v", took)
	}
	// It comes back without a new start of the door.
	scanner := newFakeScanner(t, d.door.scanner)
	if got := d.say(1001, "zPING\x00"); got != "PONG\x00" {
		t.Errorf("after its installation: %q", got)
	}
	scanner.silent.Store(true)
	d.door.mu.Lock()
	d.door.readyAt = time.Time{}
	d.door.mu.Unlock()
	started = time.Now()
	for _, sent := range []string{"zPING\x00", stream([]byte("x"))} {
		if got := d.say(1001, sent); got != sayUnavailable+"\x00" {
			t.Errorf("a silent scanner: %q", got)
		}
	}
	if took := time.Since(started); took > 3*time.Second {
		t.Errorf("a silent scanner took %v", took)
	}
}

func TestAScanThatNeverEndsIsSaid(t *testing.T) {
	limits := shortLimits()
	limits.Answer = 300 * time.Millisecond
	d := openDoor(t, limits, true)
	d.scanner.hold = make(chan struct{})
	defer close(d.scanner.hold)
	if got := d.say(1001, stream([]byte("x"))); got != sayNoAnswer+"\x00" {
		t.Errorf("answered %q", got)
	}
}

func TestOnlyListedAccountsPass(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	for _, uid := range []uint32{1009, 1010, 33, 65534} {
		if got := answer(d.dial(uid)); got != sayNotAllowed+"\n" {
			t.Errorf("account %d: %q", uid, got)
		}
	}
	if got := d.say(1002, "zPING\x00"); got != "PONG\x00" {
		t.Errorf("a listed account: %q", got)
	}
	if commands, _ := d.scanner.got(); len(commands) != 1 {
		t.Errorf("the scanner saw %q", commands)
	}
	// Without a readable list nobody passes.
	if err := os.Remove(filepath.Join(d.dir, "accounts")); err != nil {
		t.Fatal(err)
	}
	if got := answer(d.dial(1001)); got != sayNotAllowed+"\n" {
		t.Errorf("without the list: %q", got)
	}
}

// The number of a deleted site's account, given to a new account, passes
// nobody: the list holds names.
func TestAReusedNumberDoesNotInheritTheRight(t *testing.T) {
	d := openDoor(t, shortLimits(), true)
	if got := d.say(1001, "zPING\x00"); got != "PONG\x00" {
		t.Fatalf("before: %q", got)
	}
	held := d.dial(1001)
	_, _ = held.Write([]byte("zINSTREAM\x00"))
	d.passwd("newcomer:x:1001:1001::/h/new:/x", "one:x:1050:1050::/h/one:/x")
	if got := answer(d.dial(1001)); got != sayNotAllowed+"\n" {
		t.Errorf("the new account: %q", got)
	}
	if got := answer(held); strings.Contains(got, "OK") {
		t.Errorf("the open connection: %q", got)
	}
	if got := d.say(1050, "zPING\x00"); got != "PONG\x00" {
		t.Errorf("the listed name with its new number: %q", got)
	}
}

func TestSwitchingOffCutsAnOpenConnection(t *testing.T) {
	limits := shortLimits()
	limits.Idle = 10 * time.Second
	d := openDoor(t, limits, true)
	conn := d.dial(1001)
	_, _ = conn.Write([]byte("zINSTREAM\x00" + string(chunk([]byte("the first part")))))
	other := d.dial(1002)
	_, _ = other.Write([]byte("zINSTREAM\x00" + string(chunk([]byte("another site")))))
	time.Sleep(50 * time.Millisecond)
	started := time.Now()
	d.list("two")
	if got := answer(conn); strings.Contains(got, "OK") {
		t.Errorf("after switching off: %q", got)
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("the connection was cut after %v", took)
	}
	_, _ = other.Write([]byte{0, 0, 0, 0})
	if got := answer(other); got != "stream: OK\x00" {
		t.Errorf("another site's scan: %q", got)
	}
	if _, files := d.scanner.got(); len(files) != 1 {
		t.Errorf("%d files were scanned", len(files))
	}
}

func TestTheLimitsPerAccountAndInAll(t *testing.T) {
	limits := shortLimits()
	limits.Command = 10 * time.Second
	d := openDoor(t, limits, true)
	var held []*net.UnixConn
	places := func() int { d.door.mu.Lock(); defer d.door.mu.Unlock(); return len(d.door.open) }
	for range limits.PerAccount {
		held = append(held, d.dial(1001))
	}
	waitFor(t, "the account's places", func() bool { return places() == limits.PerAccount })
	if got := answer(d.dial(1001)); got != sayManyOfYours+"\n" {
		t.Errorf("one more of the same account: %q", got)
	}
	if got := d.say(1002, "zPING\x00"); got != "PONG\x00" {
		t.Errorf("another account beside a full one: %q", got)
	}
	waitFor(t, "the other account's place", func() bool { return places() == limits.PerAccount })
	for _, uid := range []uint32{1002, 1003, 1004} {
		for range limits.PerAccount {
			held = append(held, d.dial(uid))
		}
	}
	waitFor(t, "all places", func() bool { return places() == limits.Connections })
	if got := answer(d.dial(1005)); got != sayManyInAll+"\n" {
		t.Errorf("one more in all: %q", got)
	}
	for _, conn := range held {
		_ = conn.Close()
	}
	waitFor(t, "the places to be free", func() bool { return places() == 0 })
	if got := d.say(1005, "zPING\x00"); got != "PONG\x00" {
		t.Errorf("afterwards: %q", got)
	}
}

// One account has one scan at a time and all have Limits.Scans, also when the
// program hangs up during the scan to begin the next.
func TestScansSideBySide(t *testing.T) {
	limits := shortLimits()
	limits.Scans = 2
	d := openDoor(t, limits, true)
	hold := make(chan struct{})
	d.scanner.hold = hold
	first := d.dial(1001)
	_, _ = first.Write([]byte(stream([]byte("1"))))
	waitFor(t, "the first scan", func() bool { return d.scanner.running.Load() == 1 })
	_ = first.Close()
	if got := d.say(1001, stream([]byte("2"))); got != sayBusy+"\x00" {
		t.Errorf("a second scan of the account: %q", got)
	}
	second := d.dial(1002)
	_, _ = second.Write([]byte(stream([]byte("3"))))
	waitFor(t, "another account's scan", func() bool { return d.scanner.running.Load() == 2 })
	if got := d.say(1003, stream([]byte("4"))); got != sayBusy+"\x00" {
		t.Errorf("one more than all may have: %q", got)
	}
	waiting := d.dial(1003)
	_, _ = waiting.Write([]byte(stream([]byte("5"))))
	time.Sleep(50 * time.Millisecond)
	close(hold)
	if got := answer(waiting); got != "stream: OK\x00" {
		t.Errorf("the one that waited its turn: %q", got)
	}
	if got := answer(second); got != "stream: OK\x00" {
		t.Errorf("the other account's: %q", got)
	}
	if most := d.scanner.atMost.Load(); most != 2 {
		t.Errorf("%d scans ran side by side", most)
	}
}

// The kernel's answer, not the client's: a process of another account.
func TestTheKernelTellsTheAccount(t *testing.T) {
	if socket := os.Getenv("DOOR_TEST_SOCKET"); socket != "" {
		conn, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(os.Stderr, conn)
		return
	}
	if os.Getuid() != 0 {
		t.Skip("needs root to run a process of another account")
	}
	dir, err := os.MkdirTemp("/tmp", "door")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "s")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := os.Chmod(socket, 0o666); err != nil {
		t.Fatal(err)
	}
	self := filepath.Join(dir, "test")
	program, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(self, program, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, uid := range []uint32{12345, 0} {
		cmd := exec.Command(self, "-test.run=^TestTheKernelTellsTheAccount$")
		cmd.Dir, cmd.Env = dir, []string{"DOOR_TEST_SOCKET=" + socket}
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: uid}}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_ = listener.SetDeadline(time.Now().Add(20 * time.Second))
		conn, err := listener.AcceptUnix()
		if err != nil {
			t.Fatal(err)
		}
		got, err := peerUID(conn)
		_ = conn.Close()
		if err != nil || got != uid {
			t.Errorf("a process of %d was read as %d (%v)", uid, got, err)
		}
		_ = cmd.Wait()
	}
}

func TestMainNeedsItsThreePaths(t *testing.T) {
	var said bytes.Buffer
	if code := Main([]string{"--socket=/x"}, &said); code != 2 || !strings.Contains(said.String(), "usage") {
		t.Errorf("code %d: %s", code, said.String())
	}
}
