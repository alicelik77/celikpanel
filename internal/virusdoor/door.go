// Package virusdoor is the door to the server's virus scanner for the
// programs of sites (beta.10, 24 December 2026; D-058).
//
// The scanner's own socket is closed to every site while mail is scanned, and
// stays closed: whoever connects to it can stop an older clamd, have it read
// files by path, or keep it so busy that mail passes unscanned. The door is a
// second socket with a small filter behind it. The filter lets three commands
// through (protocol.go), only from the accounts on its list (accounts.go), and
// only so many at a time that mail always finds the scanner free.
//
// It is a program of its own, started by systemd from its own unit with an
// account of its own (cmd/agent/virus_door.go writes both). It asks nothing of
// CelikPanel, holds a file's bytes only in one small buffer for each
// connection, and writes nothing to disk.
//
// Threats and what answers them:
//
//   - a command that harms the scanner: refused here, the scanner never sees
//     it, and what it does see is composed here;
//   - a site that is not switched on: SO_PEERCRED, asked of the kernel once at
//     the connection; the list is read again twice a second for connections
//     that are open, so switching off cuts them too;
//   - a site that opens many connections or sends slowly: Limits.PerAccount
//     and the time limits. Slow sending occupies no scanning thread, for the
//     scan starts only with the closing zero;
//   - a site that keeps the scanner scanning: one scan at a time for each
//     account and Limits.Scans in all, counted until the scanner has
//     answered, also when the program has gone away meanwhile. clamd scans
//     ten or twelve files side by side, so mail has the rest;
//   - a scanner that is missing or hangs: an answer at once, or after the
//     time limits.
//
// Sitelerin programları için virüs tarayıcısının kapısı: tarayıcının kendi
// soketi kapalı kalır; bu küçük süzgeç üç komutu, yalnız listedeki hesaplardan
// ve postaya her zaman yer kalacak sayıda geçirir. CelikPanel'den bağımsızdır.
package virusdoor

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"syscall"
	"time"
)

// Limits bound what the programs together can take from the scanner.
type Limits struct {
	// File is the largest file, clamd's own StreamMaxLength.
	File int64
	// Connections in all, and of one account.
	Connections, PerAccount int
	// Scans that run at once in all; one account has one.
	Scans int
	// Command is the time for the command, Idle for each next bytes of the
	// file, Upload for the whole file.
	Command, Idle, Upload time.Duration
	// Turn is how long a file waits for its scan. clamd gives up on a
	// connection that is silent for 30 seconds.
	Turn time.Duration
	// Ready is the time for the scanner to say that it is there: it says
	// nothing for about ten seconds while it renews its signatures. Answer is
	// the time for a scan, more than clamd's own MaxScanTime.
	Ready, Answer time.Duration
	// Linger is how long the rest of a refused file is read and dropped, so
	// that a program that sends everything first still reads the answer.
	Linger time.Duration
	// Recheck is how often open connections are held against the list.
	Recheck time.Duration
}

// DefaultLimits are the ones the door runs with.
func DefaultLimits() Limits {
	return Limits{
		File: 25 << 20, Connections: 16, PerAccount: 4, Scans: 4,
		Command: 10 * time.Second, Idle: 20 * time.Second, Upload: 5 * time.Minute,
		Turn: 25 * time.Second, Ready: 15 * time.Second, Answer: 130 * time.Second,
		Linger: 10 * time.Second, Recheck: 500 * time.Millisecond,
	}
}

// The door's own answers. They end as clamd's errors do, so a program's ClamAV
// library reads them as an error and never as a clean file.
const (
	sayNotAllowed  = "This program may not ask the virus scanner. ERROR"
	sayManyOfYours = "Too many scans of this site at once. ERROR"
	sayManyInAll   = "Too many scans at once. ERROR"
	sayUnknown     = "UNKNOWN COMMAND. ERROR"
	sayUnavailable = "The virus scanner is not available. ERROR"
	sayBusy        = "The virus scanner is busy. ERROR"
	sayNoAnswer    = "The virus scanner did not answer in time. ERROR"
	sayMalformed   = "The file was not sent completely. ERROR"
	// sayTooLarge is clamd's own sentence.
	sayTooLarge = "INSTREAM size limit exceeded. ERROR"
)

// Door is one running door.
type Door struct {
	scanner  string
	accounts *accountList
	limits   Limits
	// peer is peerUID; tests give accounts of their own.
	peer func(*net.UnixConn) (uint32, error)

	mu       sync.Mutex
	open     map[*net.UnixConn]uint32
	counts   map[uint32]int
	scanning map[uint32]bool
	// freed is closed, and made anew, when a scan ends.
	freed chan struct{}
	// readyAt is when the scanner last said that it is there.
	readyAt time.Time
	// lost is told when the scanner's socket refuses the door's own account.
	lost chan struct{}
	// refusedAt keeps the log to one line a minute.
	refusedAt time.Time
}

// New is a door to the scanner at a socket path, for the accounts named in a
// list, whose numbers stand in a passwd file.
func New(scanner, list, passwd string, limits Limits) *Door {
	return &Door{
		scanner: scanner, accounts: &accountList{list: list, passwd: passwd}, limits: limits, peer: peerUID,
		open: map[*net.UnixConn]uint32{}, counts: map[uint32]int{}, scanning: map[uint32]bool{},
		freed: make(chan struct{}), lost: make(chan struct{}, 1),
	}
}

// Main runs the door from its unit's command line. It returns only with an
// error; systemd then starts it again.
func Main(args []string, stderr io.Writer) int {
	log.SetOutput(stderr)
	log.SetFlags(0)
	flags := flag.NewFlagSet("virus-scan-door", flag.ContinueOnError)
	flags.SetOutput(stderr)
	socket := flags.String("socket", "", "the door's own socket")
	scanner := flags.String("scanner", "", "the scanner's socket")
	accounts := flags.String("accounts", "", "the list of accounts that may pass, one name on a line")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *socket == "" || *scanner == "" || *accounts == "" || flags.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: virus-scan-door --socket=PATH --scanner=PATH --accounts=FILE")
		return 2
	}
	_ = os.Remove(*socket)
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: *socket, Net: "unix"})
	if err != nil {
		log.Print(err)
		return 1
	}
	// Everybody may knock; who may pass is decided by the account.
	if err := os.Chmod(*socket, 0o666); err != nil {
		log.Print(err)
		return 1
	}
	log.Printf("the door is open at %s; the scanner is %s", *socket, *scanner)
	log.Print(New(*scanner, *accounts, "/etc/passwd", DefaultLimits()).Serve(context.Background(), listener))
	return 1
}

// Serve answers connections until the listener or the context ends, or the
// scanner's socket no longer lets the door's own account in (the scanner was
// installed anew with another group): a new start takes the new group.
func (d *Door) Serve(ctx context.Context, listener *net.UnixListener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ended := make(chan error, 1)
	go func() {
		for {
			conn, err := listener.AcceptUnix()
			if err != nil {
				if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENFILE) || errors.Is(err, syscall.ECONNABORTED) {
					time.Sleep(50 * time.Millisecond)
					continue
				}
				ended <- err
				return
			}
			d.admit(conn)
		}
	}()
	recheck := time.NewTicker(d.limits.Recheck)
	defer recheck.Stop()
	defer listener.Close()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-ended:
			return err
		case <-d.lost:
			return errors.New("the scanner's socket is closed to the door's account; starting again")
		case <-recheck.C:
			d.cutRevoked()
		}
	}
}

// admit decides in the listening loop, so a refused account costs no more than
// this and never a place.
func (d *Door) admit(conn *net.UnixConn) {
	uid, err := d.peer(conn)
	say := ""
	switch {
	case err != nil || !d.accounts.allowed(uid):
		say = sayNotAllowed
		if now := time.Now(); now.Sub(d.refusedAt) > time.Minute {
			d.refusedAt = now
			log.Printf("account %d is not on the list and was refused", uid)
		}
	default:
		d.mu.Lock()
		switch {
		case d.counts[uid] >= d.limits.PerAccount:
			say = sayManyOfYours
		case len(d.open) >= d.limits.Connections:
			say = sayManyInAll
		default:
			d.open[conn] = uid
			d.counts[uid]++
		}
		d.mu.Unlock()
	}
	if say != "" {
		_ = conn.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
		_, _ = conn.Write([]byte(say + "\n"))
		_ = conn.Close()
		return
	}
	go func() {
		defer func() {
			_ = conn.Close()
			d.mu.Lock()
			delete(d.open, conn)
			if d.counts[uid]--; d.counts[uid] <= 0 {
				delete(d.counts, uid)
			}
			d.mu.Unlock()
		}()
		d.serve(conn, uid)
	}()
}

// cutRevoked closes every open connection whose account may no longer pass.
func (d *Door) cutRevoked() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for conn, uid := range d.open {
		if !d.accounts.allowed(uid) {
			_ = conn.Close()
		}
	}
}

// client is a connection whose reads have both time limits of a file.
type client struct {
	*net.UnixConn
	idle time.Duration
	end  time.Time
}

func (c client) Read(p []byte) (int, error) {
	limit := time.Now().Add(c.idle)
	if limit.After(c.end) {
		limit = c.end
	}
	_ = c.SetReadDeadline(limit)
	return c.UnixConn.Read(p)
}

func (d *Door) serve(conn *net.UnixConn, uid uint32) {
	r := bufio.NewReaderSize(client{conn, d.limits.Command, time.Now().Add(d.limits.Command)}, 4<<10)
	command, end, err := readCommand(r)
	say, rest := "", false
	switch {
	case errors.Is(err, errRefused):
		say = sayUnknown
	case err != nil:
		return
	case command == commandScan:
		// What the reader already holds is the start of the file.
		held, _ := r.Peek(r.Buffered())
		file := client{conn, d.limits.Idle, time.Now().Add(d.limits.Upload)}
		say, rest = d.scan(uid, bufio.NewReaderSize(io.MultiReader(bytes.NewReader(held), file), 4<<10))
	default:
		if say = d.ask(command); say == "" {
			say = sayUnavailable
		}
	}
	_ = conn.SetWriteDeadline(time.Now().Add(d.limits.Linger))
	if _, err := conn.Write(append([]byte(say), end)); err != nil || !rest {
		return
	}
	_ = conn.CloseWrite()
	_ = conn.SetReadDeadline(time.Now().Add(d.limits.Linger))
	_, _ = io.CopyN(io.Discard, conn, 4*d.limits.File)
}

// dial connects to the scanner.
func (d *Door) dial(limit time.Duration) (net.Conn, error) {
	conn, err := net.DialTimeout("unix", d.scanner, limit)
	if errors.Is(err, os.ErrPermission) {
		select {
		case d.lost <- struct{}{}:
		default:
		}
	}
	return conn, err
}

// ask puts PING or VERSION to the scanner; "" is no answer.
func (d *Door) ask(command string) string {
	conn, err := d.dial(d.limits.Ready)
	if err != nil {
		return ""
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(d.limits.Ready))
	if _, err := conn.Write([]byte("z" + command + "\x00")); err != nil {
		return ""
	}
	return readAnswer(conn)
}

// ready is false where the scanner is missing or silent, so that a file is not
// sent to one that hangs.
func (d *Door) ready() bool {
	d.mu.Lock()
	known := time.Since(d.readyAt) < 2*time.Second
	d.mu.Unlock()
	if known {
		return true
	}
	if d.ask(commandPing) != "PONG" {
		return false
	}
	d.mu.Lock()
	d.readyAt = time.Now()
	d.mu.Unlock()
	return true
}

// readAnswer reads the scanner's one answer without what ends it.
func readAnswer(conn net.Conn) string {
	answer, _ := bufio.NewReader(io.LimitReader(conn, 4<<10)).ReadBytes(0)
	return string(bytes.TrimRight(answer, "\x00\r\n"))
}

// scan hands one file to the scanner. rest says that the client may still be
// sending.
func (d *Door) scan(uid uint32, file io.Reader) (say string, rest bool) {
	if !d.ready() {
		return sayUnavailable, true
	}
	conn, err := d.dial(d.limits.Ready)
	if err != nil {
		return sayUnavailable, true
	}
	defer conn.Close()
	scanner := deadlineWriter{conn, d.limits.Idle}
	if _, err := scanner.Write([]byte("z" + commandScan + "\x00")); err != nil {
		return sayUnavailable, true
	}
	switch err := copyFile(scanner, file, d.limits.File, make([]byte, 4+chunkSize), 5*time.Second); err {
	case nil:
	case errTooLarge:
		return sayTooLarge, true
	case errScanner:
		// An owner's smaller limit: the scanner has said so and closed.
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		if say := readAnswer(conn); say != "" {
			return say, true
		}
		return sayUnavailable, true
	default:
		return sayMalformed, false
	}
	done, ok := d.turn(uid)
	if !ok {
		return sayBusy, false
	}
	defer done()
	if _, err := scanner.Write([]byte{0, 0, 0, 0}); err != nil {
		return sayUnavailable, false
	}
	_ = conn.SetReadDeadline(time.Now().Add(d.limits.Answer))
	if say = readAnswer(conn); say == "" {
		return sayNoAnswer, false
	}
	return say, false
}

type deadlineWriter struct {
	net.Conn
	limit time.Duration
}

func (w deadlineWriter) Write(p []byte) (int, error) {
	_ = w.SetWriteDeadline(time.Now().Add(w.limit))
	return w.Conn.Write(p)
}

// turn waits until this account may scan: it has no other scan running, and
// fewer than Limits.Scans run in all.
func (d *Door) turn(uid uint32) (done func(), ok bool) {
	timeout := time.NewTimer(d.limits.Turn)
	defer timeout.Stop()
	for {
		d.mu.Lock()
		if !d.scanning[uid] && len(d.scanning) < d.limits.Scans {
			d.scanning[uid] = true
			d.mu.Unlock()
			return func() {
				d.mu.Lock()
				delete(d.scanning, uid)
				close(d.freed)
				d.freed = make(chan struct{})
				d.mu.Unlock()
			}, true
		}
		freed := d.freed
		d.mu.Unlock()
		select {
		case <-freed:
		case <-timeout.C:
			return nil, false
		}
	}
}
