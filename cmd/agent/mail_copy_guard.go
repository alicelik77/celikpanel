package main

import (
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The copy guard: the only way the mail store's copy tool reaches the old
// server. It listens on 127.0.0.1 for one run, lets in only a connection of
// the mailbox's own mail user (the socket's owner, read from the kernel) that
// signs in with the run's one-time token, and then connects to the old
// server itself: to the address checked at the run's start, never the name
// again, on port 993, TLS with the certificate checked against the typed
// name, signed in with the old password it alone holds. The copy tool never
// sees the password and cannot connect anywhere else.
//
// After the sign-in it lets through only reading commands: CAPABILITY, NOOP,
// LOGOUT, ID, ENABLE, NAMESPACE, LIST, LSUB, STATUS, EXAMINE, FETCH, SEARCH
// (also as UID FETCH and UID SEARCH), CHECK, UNSELECT. SELECT becomes EXAMINE
// (the folder opens read-only), CLOSE becomes UNSELECT (or NOOP), BODY[ and
// BINARY[ become their PEEK forms, a FETCH of RFC822 or RFC822.TEXT is
// refused. Any other command (STORE, EXPUNGE, APPEND, COPY, MOVE, CREATE,
// DELETE, RENAME, SUBSCRIBE, SETMETADATA, IDLE, COMPRESS, AUTHENTICATE, ...)
// or a command with a literal ends the connection before it reaches the old
// server, and the run says so. Measured: dsync sends none of them.
//
// Kopya koruyucusu: kopyalama aracının eski sunucuya tek yolu. Yalnız okuma
// komutlarını geçirir; yazan her komut eski sunucuya ulaşmadan bağlantıyı
// kapatır.

// mailCopyGuardWriteWait bounds one write to the copy tool. It is set again
// before every write: a deadline set once would cut every copy that lasts
// longer than it (measured on 20 December 2026: each connection ended after
// one minute and a large mailbox never finished).
var mailCopyGuardWriteWait = time.Minute

const (
	mailCopyGuardIdle     = 15 * time.Minute
	mailCopyGuardMaxConns = 4
	mailCopyGuardMaxLine  = 64 << 10
)

// mailCopyProcTCP is the kernel's table of IPv4 TCP sockets (a test seam).
var mailCopyProcTCP = "/proc/net/tcp"

// mailCopyGuardSession is the guard of one run.
type mailCopyGuardSession struct {
	host     string
	addrs    []netip.Addr
	netGuard *netguard.Guard
	user     string
	password transport.MailCopySecret
	token    string
	allowUID int

	listener net.Listener
	conns    atomic.Int32
	closing  atomic.Bool

	mu        sync.Mutex
	examined  map[string]bool
	failure   *mailCopyFailure
	open      map[net.Conn]bool
	upstreams []*imapClient

	bodyFetches atomic.Int64
	// bytesRead counts every byte read from the old server and passed on, in
	// both of the mail store's phases: first it reads each message's headers
	// (tens of thousands of small answers, while bodyFetches stays at 0),
	// then the messages themselves (20 Dec 2026: the counter stood at 0 for a
	// long time and the owner thought the copy had stopped).
	bytesRead atomic.Int64
}

// readBytes is how much has been read from the old server so far.
func (s *mailCopyGuardSession) readBytes() int64 { return s.bytesRead.Load() }

func newMailCopyGuardSession(host string, addrs []netip.Addr, g *netguard.Guard, user string,
	password transport.MailCopySecret, token string, allowUID int) *mailCopyGuardSession {
	return &mailCopyGuardSession{host: host, addrs: addrs, netGuard: g, user: user, password: password,
		token: token, allowUID: allowUID, examined: map[string]bool{}, open: map[net.Conn]bool{}}
}

// listen opens the guard's port on 127.0.0.1 (a free one the kernel picks).
func (s *mailCopyGuardSession) listen() (int, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	s.listener = listener
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// serve accepts connections until ctx ends or close is called.
func (s *mailCopyGuardSession) serve(ctx context.Context) {
	go func() {
		<-ctx.Done()
		s.close()
	}()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		if s.conns.Add(1) > mailCopyGuardMaxConns {
			s.conns.Add(-1)
			_ = conn.Close()
			continue
		}
		go func() {
			defer s.conns.Add(-1)
			defer mailCopyRecover("the copy guard", func(f *mailCopyFailure) {
				s.fail(f)
				_ = conn.Close()
			})
			s.handle(ctx, conn)
		}()
	}
}

// close ends the listener and every connection.
func (s *mailCopyGuardSession) close() {
	s.closing.Store(true)
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.mu.Lock()
	for conn := range s.open {
		_ = conn.Close()
	}
	for _, upstream := range s.upstreams {
		upstream.close()
	}
	s.mu.Unlock()
}

func (s *mailCopyGuardSession) track(conn net.Conn) {
	s.mu.Lock()
	s.open[conn] = true
	s.mu.Unlock()
}

func (s *mailCopyGuardSession) fail(f *mailCopyFailure) {
	s.mu.Lock()
	if s.failure == nil {
		s.failure = f
	}
	s.mu.Unlock()
}

// firstFailure is what ended the run on the old server's side, if anything.
func (s *mailCopyGuardSession) firstFailure() *mailCopyFailure {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failure
}

// progress: folders opened so far and messages fetched so far.
func (s *mailCopyGuardSession) progress() (int, int) {
	s.mu.Lock()
	folders := len(s.examined)
	s.mu.Unlock()
	return folders, int(s.bodyFetches.Load())
}

func (s *mailCopyGuardSession) handle(ctx context.Context, local net.Conn) {
	s.track(local)
	defer local.Close()
	uid, err := mailCopyPeerUID(local)
	if err != nil || uid != s.allowUID {
		return
	}
	reader := bufio.NewReaderSize(local, 64<<10)
	write := func(text string) bool {
		_ = local.SetWriteDeadline(time.Now().Add(mailCopyGuardWriteWait))
		_, err := io.WriteString(local, text)
		return err == nil
	}
	if !write("* OK [CAPABILITY IMAP4rev1] CelikPanel copy guard ready\r\n") {
		return
	}
	// Before the sign-in: answered here, nothing goes out.
	for {
		_ = local.SetReadDeadline(time.Now().Add(time.Minute))
		line, err := readGuardLine(reader)
		if err != nil {
			return
		}
		tag, verb, rest := splitGuardCommand(line)
		switch verb {
		case "CAPABILITY":
			write("* CAPABILITY IMAP4rev1\r\n" + tag + " OK done\r\n")
		case "NOOP":
			write(tag + " OK done\r\n")
		case "ID":
			write("* ID NIL\r\n" + tag + " OK done\r\n")
		case "LOGOUT":
			write("* BYE\r\n" + tag + " OK done\r\n")
			return
		case "LOGIN":
			if !s.tokenMatches(rest) {
				write(tag + " NO [AUTHENTICATIONFAILED] not this run\r\n")
				return
			}
			upstream, err := s.connectUpstream(ctx)
			if err != nil {
				s.fail(mailCopyFailureOf(err))
				write(tag + " NO [UNAVAILABLE] the old server could not be used\r\n")
				return
			}
			defer upstream.close()
			if !write(tag + " OK [CAPABILITY " + guardCapabilities(upstream.caps) + "] Logged in\r\n") {
				return
			}
			s.relay(local, reader, upstream)
			return
		default:
			write(tag + " BAD sign in first\r\n")
			return
		}
	}
}

// tokenMatches compares the LOGIN password with the run's token.
func (s *mailCopyGuardSession) tokenMatches(rest string) bool {
	fields, err := parseIMAPList(bufio.NewReader(strings.NewReader(rest+"\r\n")), false, 0)
	if err != nil || len(fields) != 2 {
		return false
	}
	given := fieldString(fields[1])
	return subtle.ConstantTimeCompare([]byte(given), []byte(s.token)) == 1
}

// connectUpstream opens the old server's connection and signs in.
func (s *mailCopyGuardSession) connectUpstream(ctx context.Context) (*imapClient, error) {
	upstream, _, err := mailCopyConnect(ctx, s.host, s.addrs, s.netGuard)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.upstreams = append(s.upstreams, upstream)
	s.mu.Unlock()
	if err := upstream.login(s.user, s.password); err != nil {
		upstream.close()
		return nil, err
	}
	_ = upstream.conn.SetDeadline(time.Time{})
	return upstream, nil
}

// guardCapabilities are the old server's capabilities without those whose
// commands the guard refuses or that change the stream.
func guardCapabilities(caps map[string]bool) string {
	words := []string{"IMAP4rev1"}
	for word := range caps {
		switch {
		case word == "IMAP4REV1", word == "STARTTLS", word == "LOGINDISABLED", word == "IDLE",
			strings.HasPrefix(word, "AUTH="), strings.HasPrefix(word, "COMPRESS="), word == "NOTIFY",
			word == "LITERAL+", word == "LITERAL-", word == "BINARY":
			continue
		}
		words = append(words, word)
	}
	return strings.Join(words, " ")
}

// relay passes the old server's answers back unchanged and the copy tool's
// commands through the filter.
func (s *mailCopyGuardSession) relay(local net.Conn, reader *bufio.Reader, upstream *imapClient) {
	done := make(chan struct{})
	// ended is set once the copy tool's side is finished (it signed out or
	// closed its connection): the upstream connection is then closed on
	// purpose, and the read that this ends is not a lost connection.
	var ended atomic.Bool
	go func() {
		defer close(done)
		defer func() { _ = local.Close() }()
		_ = upstream.conn.SetReadDeadline(time.Time{})
		// Each write gets its own deadline; a write that fails means the
		// copy tool's side ended or stopped reading, not the old server.
		toTool := func(b []byte) bool {
			_ = local.SetWriteDeadline(time.Now().Add(mailCopyGuardWriteWait))
			_, err := local.Write(b)
			return err == nil
		}
		// The bytes the reader already holds first, then the stream.
		if n := upstream.r.Buffered(); n > 0 {
			buffered, _ := upstream.r.Peek(n)
			s.bytesRead.Add(int64(n))
			if !toTool(buffered) {
				return
			}
			_, _ = upstream.r.Discard(n)
		}
		buf := make([]byte, 32<<10)
		for {
			n, err := upstream.conn.Read(buf)
			if n > 0 {
				s.bytesRead.Add(int64(n))
				if !toTool(buf[:n]) {
					return
				}
			}
			if err != nil {
				if err != io.EOF && !ended.Load() && !s.closing.Load() {
					s.fail(mailCopyFail(transport.MailCopyCodeOldServerLost, "the old server closed the connection during the copy"))
				}
				return
			}
		}
	}()
	unselect := upstream.caps["UNSELECT"]
	for {
		_ = local.SetReadDeadline(time.Now().Add(mailCopyGuardIdle))
		line, err := readGuardLine(reader)
		if err != nil {
			break
		}
		out, verb, ok := filterGuardCommand(line, unselect)
		if !ok {
			s.fail(mailCopyFail(transport.MailCopyCodeRefusedCommand,
				"the copy tool sent a command that would change the old server ("+verb+"); it was not sent and the copy stopped"))
			break
		}
		s.count(out)
		_ = upstream.conn.SetWriteDeadline(time.Now().Add(time.Minute))
		if _, err := io.WriteString(upstream.conn, out+"\r\n"); err != nil {
			break
		}
	}
	ended.Store(true)
	upstream.close()
	<-done
}

// count notes a folder opened and messages fetched (for the progress).
func (s *mailCopyGuardSession) count(line string) {
	_, verb, rest := splitGuardCommand(line)
	switch verb {
	case "EXAMINE":
		name := strings.TrimSpace(rest)
		s.mu.Lock()
		s.examined[name] = true
		s.mu.Unlock()
	case "UID":
		sub, args, _ := strings.Cut(rest, " ")
		if strings.EqualFold(sub, "FETCH") && strings.Contains(strings.ToUpper(args), "BODY.PEEK[]") {
			set, _, _ := strings.Cut(args, " ")
			s.bodyFetches.Add(int64(countSequenceSet(set)))
		}
	}
}

// countSequenceSet counts the numbers a set such as 1:5,7 names (a range
// with * counts as one).
func countSequenceSet(set string) int {
	total := 0
	for _, part := range strings.Split(set, ",") {
		from, to, isRange := strings.Cut(part, ":")
		a, errA := strconv.Atoi(from)
		if !isRange {
			total++
			continue
		}
		b, errB := strconv.Atoi(to)
		if errA != nil || errB != nil {
			total++
			continue
		}
		if a > b {
			a, b = b, a
		}
		total += b - a + 1
	}
	return total
}

// readGuardLine reads one command line (without CRLF). A line that ends in a
// literal is returned as is; the filter refuses it.
func readGuardLine(r *bufio.Reader) (string, error) {
	var out []byte
	for {
		chunk, prefix, err := r.ReadLine()
		if err != nil {
			return "", err
		}
		out = append(out, chunk...)
		if len(out) > mailCopyGuardMaxLine {
			return "", fmt.Errorf("command line too long")
		}
		if !prefix {
			return string(out), nil
		}
	}
}

// splitGuardCommand: tag, upper-case verb, the rest.
func splitGuardCommand(line string) (string, string, string) {
	tag, rest, _ := strings.Cut(line, " ")
	verb, args, _ := strings.Cut(rest, " ")
	return tag, strings.ToUpper(verb), args
}

var guardAllowed = map[string]bool{
	"CAPABILITY": true, "NOOP": true, "LOGOUT": true, "ID": true, "ENABLE": true, "NAMESPACE": true,
	"LIST": true, "LSUB": true, "STATUS": true, "EXAMINE": true, "SELECT": true, "FETCH": true,
	"SEARCH": true, "CHECK": true, "CLOSE": true, "UNSELECT": true,
}

// filterGuardCommand returns the command to send, or ok false (with the verb
// named) when it must not reach the old server.
func filterGuardCommand(line string, unselect bool) (string, string, bool) {
	tag, verb, rest := splitGuardCommand(line)
	if tag == "" || verb == "" {
		return "", "?", false
	}
	if strings.HasSuffix(line, "}") {
		// A literal: only commands that write carry one.
		return "", verb, false
	}
	switch verb {
	case "UID":
		sub, args, _ := strings.Cut(rest, " ")
		sub = strings.ToUpper(sub)
		switch sub {
		case "FETCH":
			fetched, ok := guardFetchItems(args)
			if !ok {
				return "", "UID FETCH", false
			}
			return tag + " UID FETCH " + fetched, "", true
		case "SEARCH":
			return line, "", true
		}
		return "", "UID " + sub, false
	case "SELECT":
		return tag + " EXAMINE " + rest, "", true
	case "CLOSE":
		if unselect {
			return tag + " UNSELECT", "", true
		}
		return tag + " NOOP", "", true
	case "FETCH":
		fetched, ok := guardFetchItems(rest)
		if !ok {
			return "", verb, false
		}
		return tag + " FETCH " + fetched, "", true
	}
	if !guardAllowed[verb] {
		return "", verb, false
	}
	return line, "", true
}

// guardFetchItems makes a FETCH read-only: BODY[ and BINARY[ become their
// PEEK forms; RFC822 and RFC822.TEXT (which mark a message read) are refused.
func guardFetchItems(args string) (string, bool) {
	upper := strings.ToUpper(args)
	for i := 0; ; {
		at := strings.Index(upper[i:], "RFC822")
		if at < 0 {
			break
		}
		at += i
		after := upper[at+len("RFC822"):]
		if !strings.HasPrefix(after, ".SIZE") && !strings.HasPrefix(after, ".HEADER") {
			return "", false
		}
		i = at + len("RFC822")
	}
	var out strings.Builder
	for i := 0; i < len(args); {
		switch {
		case strings.HasPrefix(upper[i:], "BODY["):
			out.WriteString("BODY.PEEK[")
			i += len("BODY[")
		case strings.HasPrefix(upper[i:], "BINARY["):
			out.WriteString("BINARY.PEEK[")
			i += len("BINARY[")
		default:
			out.WriteByte(args[i])
			i++
		}
	}
	return out.String(), true
}

// mailCopyPeerUID is the owner of the connecting socket, read from the
// kernel's socket table: the line whose local end is the peer's address and
// whose remote end is the guard's.
func mailCopyPeerUID(conn net.Conn) (int, error) {
	remote, err := netip.ParseAddrPort(conn.RemoteAddr().String())
	if err != nil {
		return 0, err
	}
	local, err := netip.ParseAddrPort(conn.LocalAddr().String())
	if err != nil {
		return 0, err
	}
	table, err := os.ReadFile(mailCopyProcTCP)
	if err != nil {
		return 0, err
	}
	return socketOwnerUID(table, remote, local)
}

// socketOwnerUID finds the socket from a to b in a /proc/net/tcp table.
func socketOwnerUID(table []byte, a, b netip.AddrPort) (int, error) {
	want := procTCPAddr(a) + " " + procTCPAddr(b)
	for _, line := range strings.Split(string(table), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}
		if strings.EqualFold(fields[1]+" "+fields[2], want) {
			return strconv.Atoi(fields[7])
		}
	}
	return 0, fmt.Errorf("socket not found")
}

// procTCPAddr is an IPv4 address and port as /proc/net/tcp writes them:
// the address's bytes in host order (little endian) and the port, in hex.
func procTCPAddr(addr netip.AddrPort) string {
	ip := addr.Addr().Unmap().As4()
	return strings.ToUpper(hex.EncodeToString([]byte{ip[3], ip[2], ip[1], ip[0]})) + ":" + fmt.Sprintf("%04X", addr.Port())
}
