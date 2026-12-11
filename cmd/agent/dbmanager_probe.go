package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The address-rule probe of the database tool's profile
// (docs/DBMANAGER-JOIN-DESIGN.md §D.3; slice S1, part 2). It decides, on this
// server, whether IPAddressDeny=any with IPAddressAllow=localhost is enforced,
// from the rules themselves rather than from systemd's build flag. Two
// listeners of the Agent's own (loopback, and one of the server's own
// non-loopback addresses that accepts only the server's own addresses), two
// transient runs of a fixed bash text (a control run without the rules, a
// rule run with them), each handed a secret of its own on its standard
// input; the verdict is read from the listeners, and only a connection that
// presents the run's secret counts. Nothing
// leaves the server and nothing in the command comes from anyone else. It
// runs only under the tool lock, at Install and Render.
//
// Adres kuralı yoklaması: kurallar bu sunucuda gerçekten uygulanıyor mu,
// derleme bayrağına değil kuralların kendisine bakarak karar verir.

// dbManagerCommandEnvironment is the whole environment of the tool's two
// host commands (systemd-run here, my_print_defaults in dbmanager_units.go):
// a fixed locale and search path and nothing inherited from the Agent.
var dbManagerCommandEnvironment = []string{
	"LC_ALL=C",
	"LANG=C",
	"PATH=/usr/sbin:/usr/bin:/sbin:/bin",
}

// dbManagerTransient runs one transient unit and waits for it (systemd-run
// --pipe --wait --collect): stdin is handed to the unit as its standard input
// (--pipe), so the run's secret is in none of the unit's properties, its
// command line or its environment, which systemctl show and /proc let local
// accounts read (fix round 1, A1). Tests replace it; nothing in the tests
// starts a unit. Its failure is read through hostcmd.Fail: the evidence
// keeps the cause, never systemd-run's own words.
var dbManagerTransient = func(ctx context.Context, unit string, props []string, argv []string, stdin string) error {
	args := []string{"--pipe", "--wait", "--collect", "--quiet", "--unit=" + unit}
	for _, p := range props {
		args = append(args, "-p", p)
	}
	args = append(append(args, "--"), argv...)
	cmd := exec.CommandContext(ctx, "systemd-run", args...)
	cmd.Env = dbManagerCommandEnvironment
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	return hostcmd.Fail("systemd-run", out, err, nil)
}

// dbManagerOwnAddresses are the server's configured addresses (the second
// listener accepts only these as peers, and offers the first usable one).
var dbManagerOwnAddresses = func() ([]net.IP, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	var out []net.IP
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			out = append(out, n.IP)
		}
	}
	return out, nil
}

// dbManagerProbeTools are the bash and timeout programs, named explicitly
// (Debian's /bin/sh has no TCP connect).
var dbManagerProbeTools = func() (bash, timeout string, err error) {
	if bash, err = exec.LookPath("bash"); err != nil {
		return "", "", err
	}
	timeout, err = exec.LookPath("timeout")
	return bash, timeout, err
}

// probeAddress picks the non-loopback address the probe listens on: an IPv4
// global address first (IPv4 has no tentative state), else an IPv6 global one.
func probeAddress(ips []net.IP) net.IP {
	var v6 net.IP
	for _, ip := range ips {
		if ip.IsLoopback() || !ip.IsGlobalUnicast() {
			continue
		}
		if ip.To4() != nil {
			return ip
		}
		if v6 == nil {
			v6 = ip
		}
	}
	return v6
}

// dbManagerProbeAddress is probeAddress; tests name a 127/8 address instead.
var dbManagerProbeAddress = probeAddress

// probeListener counts the connections that present the current run's
// secret from an allowed peer (count) and every other connection (foreign):
// a connection of anyone else on the server, an old run's secret, or a peer
// that is not allowed (fix round 1, A1). Each connection is read in its own
// goroutine, so no connection can hold back another.
type probeListener struct {
	ln       net.Listener
	allowed  func(net.IP) bool
	secret   atomic.Value // string: the current run's secret
	count    atomic.Int64
	foreign  atomic.Int64
	inflight atomic.Int64
	wg       sync.WaitGroup
}

// dbManagerProbeReadWait bounds the read of one connection's secret.
var dbManagerProbeReadWait = 3 * time.Second

func newProbeListener(host string, allowed func(net.IP) bool) (*probeListener, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, err
	}
	p := &probeListener{ln: ln, allowed: allowed}
	p.secret.Store("")
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			p.inflight.Add(1)
			go p.read(conn)
		}
	}()
	return p, nil
}

// read takes one line from a connection and counts it.
func (p *probeListener) read(conn net.Conn) {
	defer p.inflight.Add(-1)
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(dbManagerProbeReadWait))
	buf := make([]byte, 0, 64)
	one := make([]byte, 1)
	for len(buf) < 64 {
		n, err := conn.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				break
			}
			buf = append(buf, one[0])
		}
		if err != nil {
			break
		}
	}
	secret, _ := p.secret.Load().(string)
	tcp, ok := conn.RemoteAddr().(*net.TCPAddr)
	if ok && p.allowed(tcp.IP) && secret != "" && subtle.ConstantTimeCompare(buf, []byte(secret)) == 1 {
		p.count.Add(1)
		return
	}
	p.foreign.Add(1)
}

// settle waits until no connection is being read (bounded).
func (p *probeListener) settle() {
	deadline := time.Now().Add(dbManagerProbeReadWait + time.Second)
	for p.inflight.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
}

func (p *probeListener) port() int { return p.ln.Addr().(*net.TCPAddr).Port }

func (p *probeListener) close() {
	_ = p.ln.Close()
	p.wg.Wait()
	p.settle()
}

func randomProbeSuffix() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b)
}

// randomProbeSecret is one run's secret; "" when no random bytes could be
// read (the probe is then unknown, never a guessable secret).
func randomProbeSecret() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// runDBManagerProbe runs the probe and answers its verdict with the evidence
// (which listener each run reached). Any step that cannot be done, a run
// that failed, and any connection without the run's secret make the verdict
// "unknown", never "not enforced" (fix round 1, A1); "unknown" keeps the
// last proven verdict in force (DBManagerRecord.SetProbe).
func runDBManagerProbe(ctx context.Context) (verdict, evidence string) {
	unknown := func(format string, args ...any) (string, string) {
		return sitesandbox.DBMProbeUnknown, fmt.Sprintf(format, args...)
	}
	bash, timeout, err := dbManagerProbeTools()
	if err != nil {
		return unknown("bash or timeout is not available: %v", err)
	}
	ips, err := dbManagerOwnAddresses()
	if err != nil {
		return unknown("the server's addresses could not be read: %v", err)
	}
	own := dbManagerProbeAddress(ips)
	if own == nil {
		return unknown("the server has no non-loopback address to test against")
	}
	isOwn := func(ip net.IP) bool {
		for _, candidate := range ips {
			if candidate.Equal(ip) {
				return true
			}
		}
		return false
	}
	loop, err := newProbeListener("127.0.0.1", func(net.IP) bool { return true })
	if err != nil {
		return unknown("the loopback listener could not be opened: %v", err)
	}
	defer loop.close()
	remote, err := newProbeListener(own.String(), isOwn)
	if err != nil {
		return unknown("the listener on %s could not be opened: %v", own, err)
	}
	defer remote.close()
	script := sitesandbox.DBManagerProbeScript(bash, timeout, "127.0.0.1", loop.port(), own.String(), remote.port())
	run := func(rule bool) (sitesandbox.DBManagerProbeReach, error) {
		secret := randomProbeSecret()
		if secret == "" {
			return sitesandbox.DBManagerProbeReach{}, fmt.Errorf("no random secret could be made")
		}
		loop.secret.Store(secret)
		remote.secret.Store(secret)
		loopBefore, remoteBefore := loop.count.Load(), remote.count.Load()
		runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		err := dbManagerTransient(runCtx, "celikpanel-dbm-probe-"+randomProbeSuffix()+".service",
			sitesandbox.DBManagerProbeProperties(rule), []string{bash, "-c", script}, secret+"\n")
		// A connection accepted just before the unit ended is read and
		// counted before the run's reach is taken.
		time.Sleep(50 * time.Millisecond)
		loop.settle()
		remote.settle()
		return sitesandbox.DBManagerProbeReach{
			Loopback: loop.count.Load() > loopBefore,
			Own:      remote.count.Load() > remoteBefore,
		}, err
	}
	control, controlErr := run(false)
	rule, ruleErr := run(true)
	loop.close()
	remote.close()
	verdict = sitesandbox.DBManagerProbeVerdict(control, rule)
	evidence = fmt.Sprintf("address %s; control run reached loopback=%v own=%v; rule run reached loopback=%v own=%v",
		own, control.Loopback, control.Own, rule.Loopback, rule.Own)
	if controlErr != nil || ruleErr != nil {
		verdict = sitesandbox.DBMProbeUnknown
		evidence += fmt.Sprintf("; a run failed: %v / %v", controlErr, ruleErr)
	}
	if foreign := loop.foreign.Load() + remote.foreign.Load(); foreign > 0 {
		verdict = sitesandbox.DBMProbeUnknown
		evidence += fmt.Sprintf("; %d connection(s) without the run's secret reached a listener, so nothing is concluded", foreign)
	}
	return verdict, evidence
}
