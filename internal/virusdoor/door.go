// Package virusdoor is the door to the server's virus scanner for the
// programs of sites (beta.10, 24 December 2026; D-058).
//
// While mail is scanned the scanner's own socket is closed to every site, and
// stays closed: whoever connects to it can stop an older clamd, have it read
// files by path, or keep it so busy that mail passes unscanned. The door is a
// second socket with a small filter behind it. The filter lets three commands
// through (protocol.go), only from the accounts on its list (accounts.go), and
// only so many at a time that mail finds the scanner free.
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
//   - a site that is not switched on: the socket's own access list holds the
//     numbers of the listed accounts, so the kernel refuses everybody else
//     before they stand in the queue (acl_linux.go). SO_PEERCRED, asked of the
//     kernel once at the connection, is the check that counts, and the only
//     one where the access list cannot be set. The list is read again twice a
//     second, so switching off cuts open connections too;
//   - a site that opens many connections or sends slowly: the limits of one
//     account and the time limits. Slow sending occupies no scanning thread,
//     for the scan starts only with the closing zero;
//   - a customer whose many sites take every place: an account that has none
//     gets one from the account that holds most (makeRoom), and a scan's place
//     goes to the account that scanned least recently (hand). Accounts are
//     what the kernel tells apart, not customers, so many sites of one
//     customer still get more turns than one site of another;
//   - a site that keeps the scanner scanning: one scan at a time for each
//     account and Limits.Scans in all, one for every two processors, counted
//     until the scanner has closed its side: also when the program has gone
//     away, and for Limits.Hold after an answer that did not come in time;
//   - a scanner that is missing or hangs: an answer at once, or after the
//     time limits.
//
// Root is outside every limit, so the panel's question whether the door
// answers never competes with a program.
//
// Sitelerin programları için virüs tarayıcısının kapısı: posta taranırken
// tarayıcının kendi soketi sitelere kapalıdır; bu küçük süzgeç üç komutu,
// yalnız listedeki hesaplardan ve postaya yer kalacak sayıda geçirir.
// CelikPanel'den bağımsızdır.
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
	"maps"
	"net"
	"os"
	"runtime"
	"slices"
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
	// Uploads are files on their way to the scanner or in it, of one account
	// and in all.
	Uploads, PerAccountUploads int
	// Scans that run at once in all; one account has one.
	Scans int
	// Command is the time for the command, Idle for each next bytes of the
	// file, Upload for the whole file.
	Command, Idle, Upload time.Duration
	// Turn is how long a file waits to be sent, and then for its scan. clamd
	// gives up on a connection that is silent for 30 seconds.
	Turn time.Duration
	// Ready is the time for the scanner to say that it is there: it says
	// nothing for about ten seconds while it renews its signatures. Answer is
	// the time for a scan, more than clamd's own MaxScanTime.
	Ready, Answer time.Duration
	// Hold is how long a scan that did not answer in time still counts, unless
	// the scanner closes before.
	Hold time.Duration
	// Linger is how long the rest of a refused file is read and dropped, so
	// that a program that sends everything first still reads the answer.
	Linger time.Duration
	// Recheck is how often the list is read for the socket's access list and
	// the open connections.
	Recheck time.Duration
}

// DefaultLimits are the ones the door runs with.
func DefaultLimits() Limits {
	return Limits{
		File: 25 << 20, Connections: 16, PerAccount: 4, Uploads: 8, PerAccountUploads: 2,
		Scans:   scansFor(runtime.NumCPU()),
		Command: 10 * time.Second, Idle: 20 * time.Second, Upload: 5 * time.Minute,
		Turn: 25 * time.Second, Ready: 15 * time.Second, Answer: 130 * time.Second,
		Hold: 10 * time.Minute, Linger: 10 * time.Second, Recheck: 500 * time.Millisecond,
	}
}

// scansFor leaves half of the processors to everything else on the server. It
// is asked with the server's processors; the unit's GOMAXPROCS is the door's
// own.
func scansFor(processors int) int { return min(4, max(1, processors/2)) }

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
	// letIn tells the kernel which accounts may connect at all; nil leaves
	// that to the socket's mode. Only Serve calls it.
	letIn     func([]uint32) error
	letInNow  map[uint32]bool
	letInSaid bool

	mu sync.Mutex
	// open are the connections that have a place, uploads the files that have
	// one, scanning the accounts whose scan runs. Root is in none of them.
	open     map[*visit]bool
	uploads  map[*upload]bool
	scanning map[uint32]bool
	waiting  []*waiter
	// scanned is when an account's last scan ended.
	scanned map[uint32]time.Time
	// readyAt is when the scanner last said that it is there.
	readyAt time.Time
	// lost is told when the scanner's socket refuses the door's own account.
	lost chan struct{}
	// refusedAt keeps the log to one line a minute.
	refusedAt time.Time
}

// visit is one connection. Its fields below since belong to Door.mu.
type visit struct {
	conn  *net.UnixConn
	uid   uint32
	since time.Time
	// end is what ends an answer.
	end    byte
	upload *upload
	// sent: the whole file is there and waits for its scan.
	sent bool
	// answered: its one answer is being written; gone: put out, and nothing
	// above changes any more.
	answered, gone bool
}

// upload is one file's place, kept until its scan has ended.
type upload struct {
	uid      uint32
	since    time.Time
	scanning bool
}

// waiter is a visit that waits for its upload's or its scan's place.
type waiter struct {
	visit   *visit
	scan    bool
	granted bool
	// over is closed when the place is granted or the visit was put out.
	over chan struct{}
}

// New is a door to the scanner at a socket path, for the accounts named in a
// list, whose numbers stand in a passwd file.
func New(scanner, list, passwd string, limits Limits) *Door {
	return &Door{
		scanner: scanner, accounts: &accountList{list: list, passwd: passwd}, limits: limits, peer: peerUID,
		open: map[*visit]bool{}, uploads: map[*upload]bool{}, scanning: map[uint32]bool{}, scanned: map[uint32]time.Time{},
		lost: make(chan struct{}, 1),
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
	door := New(*scanner, *accounts, "/etc/passwd", DefaultLimits())
	door.letIn = func(uids []uint32) error { return letIn(*socket, uids) }
	log.Printf("the door is open at %s; the scanner is %s", *socket, *scanner)
	log.Print(door.Serve(context.Background(), listener))
	return 1
}

// Serve answers connections until the listener or the context ends, or the
// scanner's socket no longer lets the door's own account in (the scanner was
// installed anew with another group): a new start takes the new group.
func (d *Door) Serve(ctx context.Context, listener *net.UnixListener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ended := make(chan error, 1)
	d.follow()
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
			d.follow()
		}
	}
}

// follow brings the socket and the open connections to today's list, the
// socket first: who is cut finds it closed.
func (d *Door) follow() {
	uids := d.accounts.now()
	if d.letIn != nil && (d.letInNow == nil || !maps.Equal(d.letInNow, uids)) {
		if err := d.letIn(slices.Sorted(maps.Keys(uids))); err != nil && !d.letInSaid {
			d.letInSaid = true
			log.Printf("the socket is open to every account, and only listed ones are answered: %v", err)
		}
		if d.letInNow = uids; uids == nil {
			d.letInNow = map[uint32]bool{}
		}
	}
	d.mu.Lock()
	var out []*visit
	uids = d.accounts.now() // whoever was let in since then stands on it
	for v := range d.open {
		if !uids[v.uid] {
			out = append(out, v)
			d.putOut(v)
		}
	}
	d.hand()
	d.mu.Unlock()
	for _, v := range out {
		_ = v.conn.Close()
	}
}

// admit decides in the listening loop, so a refused account costs no more than
// this and never a place.
func (d *Door) admit(conn *net.UnixConn) {
	uid, err := d.peer(conn)
	v := &visit{conn: conn, uid: uid, since: time.Now(), end: '\n'}
	say := ""
	switch {
	case err != nil || !d.accounts.allowed(uid):
		say = sayNotAllowed
		if now := time.Now(); now.Sub(d.refusedAt) > time.Minute {
			d.refusedAt = now
			log.Printf("account %d is not on the list and was refused", uid)
		}
	case uid != 0:
		var out *visit
		d.mu.Lock()
		connections, _ := d.holds(uid)
		if connections == 0 && len(d.open) >= d.limits.Connections {
			out = d.makeRoom(false)
		}
		switch {
		case connections >= d.limits.PerAccount:
			say = sayManyOfYours
		case len(d.open) >= d.limits.Connections:
			say = sayManyInAll
		default:
			d.open[v] = true
		}
		d.mu.Unlock()
		out.refuse()
	}
	if say != "" {
		refuse(conn, say, '\n')
		return
	}
	go func() {
		defer func() {
			_ = conn.Close()
			d.mu.Lock()
			delete(d.open, v)
			d.mu.Unlock()
		}()
		d.serve(v)
	}()
}

func refuse(conn *net.UnixConn, say string, end byte) {
	_ = conn.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
	_, _ = conn.Write(append([]byte(say), end))
	_ = conn.Close()
}

// refuse tells a visit that was put out to make room why, unless it has its
// answer already.
func (v *visit) refuse() {
	switch {
	case v == nil:
	case v.answered:
		_ = v.conn.Close()
	default:
		refuse(v.conn, sayManyInAll, v.end)
	}
}

// holds counts an account's connections and uploads. The caller has d.mu, as
// for everything down to wait.
func (d *Door) holds(uid uint32) (connections, uploads int) {
	for v := range d.open {
		if v.uid == uid {
			connections++
		}
	}
	for u := range d.uploads {
		if u.uid == uid {
			uploads++
		}
	}
	return connections, uploads
}

// putOut ends a visit's right to its places. A running scan keeps its own
// until the scanner is done.
func (d *Door) putOut(v *visit) {
	v.gone = true
	delete(d.open, v)
	if v.upload != nil && !v.upload.scanning {
		delete(d.uploads, v.upload)
	}
	d.waiting = slices.DeleteFunc(d.waiting, func(w *waiter) bool {
		if w.visit == v {
			close(w.over)
		}
		return w.visit == v
	})
}

// makeRoom puts out one visit of the account that holds most, for an account
// that has nothing: its longest, one that is still sending before one whose
// file is there, and never one whose scan runs. It is the caller who then
// calls refuse, without the lock.
func (d *Door) makeRoom(uploads bool) *visit {
	var out *visit
	var most int
	var since time.Time
	for v := range d.open {
		if v.upload != nil && v.upload.scanning || uploads && v.upload == nil {
			continue
		}
		held, files := d.holds(v.uid)
		at := v.since
		if v.upload != nil {
			at = v.upload.since
		}
		if uploads {
			held = files
		}
		if out == nil || held > most || held == most && (out.sent && !v.sent || out.sent == v.sent && at.Before(since)) {
			out, most, since = v, held, at
		}
	}
	if out != nil {
		d.putOut(out)
	}
	return out
}

// hand gives each free place to one waiter: a scan's to the account that
// scanned least recently, an upload's to the account that has fewest, and
// between equals to the one that waits longest.
func (d *Door) hand() {
	for {
		var next *waiter
		var nextFiles int
		for _, w := range d.waiting {
			uid := w.visit.uid
			_, files := d.holds(uid)
			if w.scan && (d.scanning[uid] || len(d.scanning) >= d.limits.Scans) ||
				!w.scan && (files >= d.limits.PerAccountUploads || len(d.uploads) >= d.limits.Uploads) {
				continue
			}
			if next == nil || w.scan == next.scan &&
				(w.scan && d.scanned[uid].Before(d.scanned[next.visit.uid]) || !w.scan && files < nextFiles) {
				next, nextFiles = w, files
			}
		}
		if next == nil {
			return
		}
		if v := next.visit; next.scan {
			v.upload.scanning = true
			d.scanning[v.uid] = true
		} else {
			v.upload = &upload{uid: v.uid, since: time.Now()}
			d.uploads[v.upload] = true
		}
		next.granted = true
		close(next.over)
		d.waiting = slices.DeleteFunc(d.waiting, func(w *waiter) bool { return w == next })
	}
}

// wait waits for the place of an upload, or of its scan; false is a visit that
// got none in time or was put out.
func (d *Door) wait(v *visit, scan bool) bool {
	if v.uid == 0 {
		return true
	}
	w := &waiter{visit: v, scan: scan, over: make(chan struct{})}
	var out *visit
	d.mu.Lock()
	if v.gone {
		d.mu.Unlock()
		return false
	}
	if v.sent = scan; !scan && len(d.uploads) >= d.limits.Uploads {
		if _, files := d.holds(v.uid); files == 0 {
			out = d.makeRoom(true)
		}
	}
	d.waiting = append(d.waiting, w)
	d.hand()
	d.mu.Unlock()
	out.refuse()
	timeout := time.NewTimer(d.limits.Turn)
	defer timeout.Stop()
	select {
	case <-w.over:
	case <-timeout.C:
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.waiting = slices.DeleteFunc(d.waiting, func(other *waiter) bool { return other == w })
	return w.granted
}

// leave gives back the place of a visit's upload and of its scan.
func (d *Door) leave(v *visit) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v.upload == nil {
		return
	}
	if now := time.Now(); v.upload.scanning {
		delete(d.scanning, v.uid)
		d.scanned[v.uid] = now
		maps.DeleteFunc(d.scanned, func(_ uint32, at time.Time) bool { return now.Sub(at) > 10*time.Minute })
	}
	delete(d.uploads, v.upload)
	v.upload = nil
	d.hand()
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

func (d *Door) serve(v *visit) {
	conn := v.conn
	r := bufio.NewReaderSize(client{conn, d.limits.Command, time.Now().Add(d.limits.Command)}, 4<<10)
	command, end, err := readCommand(r)
	d.mu.Lock()
	if !v.gone {
		v.end = end
	}
	d.mu.Unlock()
	say, rest := "", false
	switch {
	case errors.Is(err, errRefused):
		say = sayUnknown
	case err != nil:
		return
	case command == commandScan:
		say, rest = d.scan(v, r)
	default:
		if say = d.ask(command); say == "" {
			say = sayUnavailable
		}
	}
	d.mu.Lock()
	if v.gone {
		d.mu.Unlock()
		return
	}
	v.answered = true
	d.mu.Unlock()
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
func (d *Door) scan(v *visit, r *bufio.Reader) (say string, rest bool) {
	// Until the file has its place nothing of it is read, and the scanner does
	// not know of it.
	if !d.wait(v, false) {
		return sayBusy, true
	}
	held := false
	defer func() {
		if !held {
			d.leave(v)
		}
	}()
	if !d.ready() {
		return sayUnavailable, true
	}
	conn, err := d.dial(d.limits.Ready)
	if err != nil {
		return sayUnavailable, true
	}
	defer func() {
		if !held {
			_ = conn.Close()
		}
	}()
	scanner := deadlineWriter{conn, d.limits.Idle}
	if _, err := scanner.Write([]byte("z" + commandScan + "\x00")); err != nil {
		return sayUnavailable, true
	}
	// What the reader already holds is the start of the file.
	start, _ := r.Peek(r.Buffered())
	file := bufio.NewReaderSize(io.MultiReader(bytes.NewReader(start),
		client{v.conn, d.limits.Idle, time.Now().Add(d.limits.Upload)}), 4<<10)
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
	if !d.wait(v, true) {
		return sayBusy, false
	}
	if _, err := scanner.Write([]byte{0, 0, 0, 0}); err != nil {
		return sayUnavailable, false
	}
	_ = conn.SetReadDeadline(time.Now().Add(d.limits.Answer))
	if say = readAnswer(conn); say != "" {
		return say, false
	}
	// The scanner may still be at it: the program gets its answer, the places
	// are given back when the scanner has closed its side.
	held = true
	go func() {
		_ = conn.SetReadDeadline(time.Now().Add(d.limits.Hold))
		_, _ = io.Copy(io.Discard, conn)
		_ = conn.Close()
		d.leave(v)
	}()
	return sayNoAnswer, false
}

type deadlineWriter struct {
	net.Conn
	limit time.Duration
}

func (w deadlineWriter) Write(p []byte) (int, error) {
	_ = w.SetWriteDeadline(time.Now().Add(w.limit))
	return w.Conn.Write(p)
}
