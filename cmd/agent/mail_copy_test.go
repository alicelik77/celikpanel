package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The marker password: no captured output may ever hold it.
const mailCopyMarker = "Marker-Pw-7f3c9a!x"

// ----- a test certificate authority and a fake old IMAP server -----

type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	pool *x509.CertPool
}

func newTestCA(t *testing.T) testCA {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "copy test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true,
		KeyUsage: x509.KeyUsageCertSign, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return testCA{cert: cert, key: key, pool: pool}
}

func (ca testCA) leaf(t *testing.T, names []string, notAfter time.Time) tls.Certificate {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: names[0]},
		DNSNames: names, NotBefore: time.Now().Add(-2 * time.Hour), NotAfter: notAfter,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// fakeIMAP is an old server: one INBOX and one Archive folder, the marker
// password, and every command it received.
type fakeIMAP struct {
	listener net.Listener
	password string
	mu       sync.Mutex
	commands []string
	// messages per folder: Message-IDs ("" = none), each 1000 bytes.
	folders map[string][]string
	sep     string
	prefix  string
	// Hostile answers: exists replaces the EXISTS number, literal makes every
	// header literal this long, flood answers a FETCH with endless lines,
	// extraFolder is listed as a literal folder name.
	exists      string
	literal     int
	flood       bool
	extraFolder string
}

func newFakeIMAP(t *testing.T, cert tls.Certificate) *fakeIMAP {
	t.Helper()
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIMAP{listener: listener, password: mailCopyMarker, sep: ".",
		folders: map[string][]string{"INBOX": {"<a@x>", "<b@x>", ""}, "Archive": {"<c@x>"}}}
	t.Cleanup(func() { listener.Close() })
	go f.serve()
	return f
}

func (f *fakeIMAP) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.commands...)
}

func (f *fakeIMAP) serve() {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		go f.session(conn)
	}
}

func (f *fakeIMAP) session(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := func(format string, args ...any) { fmt.Fprintf(conn, format+"\r\n", args...) }
	w("* OK [CAPABILITY IMAP4rev1 NAMESPACE UNSELECT LITERAL+ IDLE AUTH=PLAIN] fake ready")
	var current string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		tag, rest, _ := strings.Cut(line, " ")
		verb, args, _ := strings.Cut(rest, " ")
		f.mu.Lock()
		if strings.EqualFold(verb, "LOGIN") {
			f.commands = append(f.commands, "LOGIN [args not kept]")
		} else {
			f.commands = append(f.commands, strings.ToUpper(verb)+" "+args)
		}
		f.mu.Unlock()
		switch strings.ToUpper(verb) {
		case "LOGIN":
			if strings.Contains(args, `"`+f.password+`"`) {
				w("%s OK [CAPABILITY IMAP4rev1 NAMESPACE UNSELECT IDLE] Logged in", tag)
			} else {
				w("%s NO [AUTHENTICATIONFAILED] Authentication failed.", tag)
			}
		case "CAPABILITY":
			w("* CAPABILITY IMAP4rev1 NAMESPACE UNSELECT")
			w("%s OK done", tag)
		case "NAMESPACE":
			w(`* NAMESPACE (("%s" "%s")) NIL NIL`, f.prefix, f.sep)
			w("%s OK done", tag)
		case "LIST":
			w(`* LIST (\HasNoChildren) "%s" INBOX`, f.sep)
			w(`* LIST (\HasNoChildren) "%s" "%sArchive"`, f.sep, f.prefix)
			w(`* LIST (\Noselect \HasChildren) "%s" {9}`, f.sep)
			fmt.Fprintf(conn, "Müşteri\r\n")
			for name := range f.folders {
				if name != "INBOX" && name != "Archive" {
					w(`* LIST (\HasNoChildren) "%s" "%s%s"`, f.sep, f.prefix, name)
				}
			}
			if f.extraFolder != "" {
				w(`* LIST (\HasNoChildren) "%s" {%d}`, f.sep, len(f.extraFolder))
				fmt.Fprintf(conn, "%s\r\n", f.extraFolder)
			}
			w("%s OK done", tag)
		case "EXAMINE":
			current = strings.Trim(args, `"`)
			current = strings.TrimPrefix(current, f.prefix)
			if f.exists != "" {
				w("* %s EXISTS", f.exists)
			} else {
				w("* %d EXISTS", len(f.folders[current]))
			}
			w("%s OK [READ-ONLY] done", tag)
		case "FETCH", "UID":
			if f.flood {
				for i := 1; ; i++ {
					if _, err := fmt.Fprintf(conn, "* %d FETCH (RFC822.SIZE 1000 BODY[HEADER.FIELDS (MESSAGE-ID)] {2}\r\n\r\n)\r\n", i); err != nil {
						return
					}
				}
			}
			ids := f.folders[current]
			first, last := 1, len(ids)
			if set, _, _ := strings.Cut(args, " "); strings.Contains(set, ":") && !strings.Contains(set, "*") {
				a, b, _ := strings.Cut(set, ":")
				fmt.Sscan(a, &first)
				fmt.Sscan(b, &last)
			}
			for i := first; i <= min(last, len(ids)); i++ {
				header := ""
				if id := ids[i-1]; id != "" {
					header = "Message-ID: " + id + "\r\n"
				}
				header += "\r\n"
				if f.literal > 0 {
					header = strings.Repeat("x", f.literal)
				}
				fmt.Fprintf(conn, "* %d FETCH (RFC822.SIZE 1000 BODY[HEADER.FIELDS (MESSAGE-ID)] {%d}\r\n%s)\r\n", i, len(header), header)
			}
			w("%s OK done", tag)
		case "LOGOUT":
			w("* BYE bye")
			w("%s OK done", tag)
			return
		default:
			w("%s OK done", tag)
		}
	}
}

// fakeCopier is the mail store here.
type fakeCopier struct {
	uid        int
	used       int64
	limit      int64
	free       int64
	storeFree  int64
	freeErr    error
	ids        map[string]bool
	plans      []mailStoreCopyPlan
	usageCalls int
	panics     bool
	mu         sync.Mutex
}

func (c *fakeCopier) mailboxUID(context.Context, string) (int, error) {
	if c.panics {
		panic("a test panic")
	}
	return c.uid, nil
}
func (c *fakeCopier) freeBytes(context.Context, string) (int64, error) {
	if c.freeErr != nil {
		return 0, c.freeErr
	}
	if c.free == 0 {
		return 1 << 40, nil
	}
	return c.free, nil
}
func (c *fakeCopier) storeFreeBytes(context.Context) (int64, error) {
	if c.freeErr != nil {
		return 0, c.freeErr
	}
	if c.storeFree == 0 {
		return 1 << 40, nil
	}
	return c.storeFree, nil
}
func (c *fakeCopier) unusableFolder(layout imapLayout, folders []imapFolder) string {
	return dovecot24Copier{}.unusableFolder(layout, folders)
}
func (c *fakeCopier) usage(context.Context, string) (int64, int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.usageCalls++
	return c.used, c.limit, nil
}
func (c *fakeCopier) messageIDs(context.Context, string) (map[string]bool, error) { return c.ids, nil }
func (c *fakeCopier) messageCount(context.Context, string) (int, error)           { return 0, nil }
func (c *fakeCopier) copyCommand(plan mailStoreCopyPlan) (mailStoreCopyInvocation, error) {
	c.mu.Lock()
	c.plans = append(c.plans, plan)
	c.mu.Unlock()
	return dovecot24CopierAt(plan, filepath.Join(plan.RunDir, "dovecot.conf"))
}

// dovecot24CopierAt builds the real command against a test dovecot.conf. Two
// runs copy at the same time in these tests, so the swap of the package's
// settings path is done by one of them at a time.
var dovecot24CopierAtMu sync.Mutex

func dovecot24CopierAt(plan mailStoreCopyPlan, conf string) (mailStoreCopyInvocation, error) {
	dovecot24CopierAtMu.Lock()
	defer dovecot24CopierAtMu.Unlock()
	old := mailStoreDovecotConf
	mailStoreDovecotConf = conf
	defer func() { mailStoreDovecotConf = old }()
	return dovecot24Copier{}.copyCommand(plan)
}

// copyTestWorld points every seam at test doubles: names resolve as given,
// every dial reaches the fake server, the fake CA is trusted.
type copyTestWorld struct {
	lookups int
	dialled []netip.AddrPort
	mu      sync.Mutex
}

func setupCopyWorld(t *testing.T, server *fakeIMAP, ca testCA, resolve func(n int) []net.IPAddr, copier mailStoreCopier) *copyTestWorld {
	t.Helper()
	world := &copyTestWorld{}
	oldLookup, oldDial, oldIfaces, oldRoots, oldFor := mailCopyLookup, mailCopyDial, mailCopyInterfaces, mailCopyRoots, mailStoreCopierForFunc
	t.Cleanup(func() {
		mailCopyLookup, mailCopyDial, mailCopyInterfaces, mailCopyRoots, mailStoreCopierForFunc = oldLookup, oldDial, oldIfaces, oldRoots, oldFor
	})
	mailCopyLookup = func(context.Context, string) ([]net.IPAddr, error) {
		world.mu.Lock()
		world.lookups++
		n := world.lookups
		world.mu.Unlock()
		return resolve(n), nil
	}
	mailCopyDial = func(ctx context.Context, guard *netguard.Guard, addr netip.AddrPort) (net.Conn, error) {
		if err := guard.Allows(addr.Addr()); err != nil {
			return nil, err
		}
		world.mu.Lock()
		world.dialled = append(world.dialled, addr)
		world.mu.Unlock()
		return net.Dial("tcp", server.listener.Addr().String())
	}
	mailCopyInterfaces = func() ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.ParseIP("198.51.99.7"), Mask: net.CIDRMask(24, 32)}}, nil
	}
	mailCopyRoots = ca.pool
	mailStoreCopierForFunc = func() (mailStoreCopier, error) { return copier, nil }
	return world
}

func publicAddrs(values ...string) func(int) []net.IPAddr {
	return func(int) []net.IPAddr {
		var out []net.IPAddr
		for _, v := range values {
			out = append(out, net.IPAddr{IP: net.ParseIP(v)})
		}
		return out
	}
}

// ----- the address rule -----

func TestMailCopyRefusesEveryNonPublicAddress(t *testing.T) {
	guard, err := mailCopyGuardFor(t, []string{"203.0.114.10", "2001:4860:1::10"})
	if err != nil {
		t.Fatal(err)
	}
	refused := map[string]string{
		"loopback v4": "127.0.0.1", "loopback v6": "::1", "private 10": "10.1.2.3", "private 172": "172.16.0.9",
		"private 192.168": "192.168.1.1", "link-local v4 (metadata)": "169.254.169.254", "link-local v6": "fe80::1",
		"unique-local v6": "fd00::7", "multicast v4": "224.0.0.1", "multicast v6": "ff02::1", "unspecified v4": "0.0.0.0",
		"unspecified v6": "::", "shared (CGNAT)": "100.64.0.1", "mapped loopback": "::ffff:127.0.0.1",
		"this server (from the Panel)": "203.0.114.10", "this server v6": "2001:4860:1::10",
		"this server (network card)": "198.51.99.7",
	}
	for name, value := range refused {
		t.Run(name, func(t *testing.T) {
			mailCopyLookup = func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP(value)}}, nil
			}
			_, err := mailCopyResolve(context.Background(), "imap.old.test", guard)
			if f := mailCopyFailureOf(err); err == nil || f.code != transport.MailCopyCodeAddressRefused {
				t.Fatalf("%s was not refused: %v", value, err)
			}
		})
	}
	// A name with several addresses: one inside refuses the name.
	mailCopyLookup = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("203.0.114.20")}, {IP: net.ParseIP("10.0.0.5")}}, nil
	}
	if _, err := mailCopyResolve(context.Background(), "imap.old.test", guard); mailCopyFailureOf(err).code != transport.MailCopyCodeAddressRefused {
		t.Fatalf("a name with a private address among public ones was accepted: %v", err)
	}
	// Public addresses pass.
	mailCopyLookup = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("203.0.114.20")}, {IP: net.ParseIP("2001:4860:2::5")}}, nil
	}
	addrs, err := mailCopyResolve(context.Background(), "imap.old.test", guard)
	if err != nil || len(addrs) != 2 {
		t.Fatalf("public addresses: %v %v", addrs, err)
	}
	// A name that does not resolve.
	mailCopyLookup = func(context.Context, string) ([]net.IPAddr, error) { return nil, fmt.Errorf("no such host") }
	if _, err := mailCopyResolve(context.Background(), "imap.old.test", guard); mailCopyFailureOf(err).code != transport.MailCopyCodeNameNotFound {
		t.Fatalf("unresolved name: %v", err)
	}
}

func mailCopyGuardFor(t *testing.T, own []string) (*netguard.Guard, error) {
	t.Helper()
	old, oldIfaces := mailCopyLookup, mailCopyInterfaces
	t.Cleanup(func() { mailCopyLookup, mailCopyInterfaces = old, oldIfaces })
	mailCopyInterfaces = func() ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.ParseIP("198.51.99.7"), Mask: net.CIDRMask(24, 32)}}, nil
	}
	return mailCopyGuard(own)
}

// A name that points elsewhere after the check is never looked up again:
// the run connects to the address the check judged.
func TestMailCopyResolvesOnceAndConnectsToTheCheckedAddress(t *testing.T) {
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	copier := &fakeCopier{uid: os.Getuid()}
	world := setupCopyWorld(t, server, ca, func(n int) []net.IPAddr {
		if n == 1 {
			return []net.IPAddr{{IP: net.ParseIP("203.0.114.30")}}
		}
		return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}
	}, copier)
	guard, _ := mailCopyGuard(nil)
	addrs, err := mailCopyResolve(context.Background(), "imap.old.test", guard)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		client, used, err := mailCopyConnect(context.Background(), "imap.old.test", addrs, guard)
		if err != nil {
			t.Fatal(err)
		}
		client.close()
		if used != netip.MustParseAddr("203.0.114.30") {
			t.Fatalf("connected to %v", used)
		}
	}
	session := newMailCopyGuardSession("imap.old.test", addrs, guard, "u@example.test", transport.MailCopySecret(mailCopyMarker), strings.Repeat("ab", 24), 0)
	upstream, err := session.connectUpstream(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	upstream.close()
	if world.lookups != 1 {
		t.Fatalf("the name was looked up %d times", world.lookups)
	}
	for _, d := range world.dialled {
		if d.Addr() != netip.MustParseAddr("203.0.114.30") || d.Port() != 993 {
			t.Fatalf("dialled %v", d)
		}
	}
}

// ----- TLS -----

func TestMailCopyCertificateRefusals(t *testing.T) {
	ca := newTestCA(t)
	cases := map[string]struct {
		cert  tls.Certificate
		roots *x509.CertPool
		code  string
		names string
	}{
		"other names": {ca.leaf(t, []string{"mail.other.test", "other.test"}, time.Now().Add(time.Hour)), ca.pool, transport.MailCopyCodeCertMismatch, "mail.other.test,other.test"},
		"expired":     {ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(-time.Minute)), ca.pool, transport.MailCopyCodeCertExpired, ""},
		"unknown CA":  {ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)), x509.NewCertPool(), transport.MailCopyCodeCertNotTrusted, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			server := newFakeIMAP(t, c.cert)
			setupCopyWorld(t, server, testCA{pool: c.roots}, publicAddrs("203.0.114.40"), &fakeCopier{})
			guard, _ := mailCopyGuard(nil)
			_, _, err := mailCopyConnect(context.Background(), "imap.old.test", []netip.Addr{netip.MustParseAddr("203.0.114.40")}, guard)
			f := mailCopyFailureOf(err)
			if f.code != c.code || strings.Join(f.certNames, ",") != c.names {
				t.Fatalf("%s: %+v", name, f)
			}
			for _, seen := range server.seen() {
				if strings.HasPrefix(seen, "LOGIN") {
					t.Fatal("a sign-in was sent over a refused connection")
				}
			}
		})
	}
}

// ----- the check, and the password nowhere -----

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

func TestMailCopyCheckReadsOnlyAndNeverShowsThePassword(t *testing.T) {
	logs := captureLog(t)
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	copier := &fakeCopier{uid: 5000, used: 2000, limit: 200 << 20, ids: map[string]bool{"<a@x>": true}}
	setupCopyWorld(t, server, ca, publicAddrs("203.0.114.50"), copier)
	agent := &Agent{}
	req := &transport.MailCopyCheckRequest{Host: "IMAP.old.test.", Target: transport.MailCopyTarget{
		Address: "u@example.test", Exists: true, Password: transport.MailCopySecret(mailCopyMarker)}}
	var resp transport.MailCopyCheckResponse
	if err := agent.CheckMailCopyV1(req, &resp); err != nil {
		t.Fatal(err)
	}
	// 2 folders that hold mail (the \Noselect one is only a name); 4 messages of 1000 bytes;
	// <a@x> is here: 3000 needed; 2000 used + 3000 within 200 MB less the 50 MB margin.
	if !resp.SignedIn || resp.Folders != 2 || resp.Messages != 4 || resp.Bytes != 4000 || resp.NeededBytes != 3000 || !resp.Fits {
		t.Fatalf("%+v", resp)
	}
	for _, cmd := range server.seen() {
		verb, _, _ := strings.Cut(cmd, " ")
		switch verb {
		case "LOGIN", "CAPABILITY", "NAMESPACE", "LIST", "EXAMINE", "FETCH", "LOGOUT":
		default:
			t.Fatalf("the check sent %q", cmd)
		}
		if verb == "FETCH" && (!strings.Contains(cmd, "BODY.PEEK[") || strings.Contains(cmd, "BODY[")) {
			t.Fatalf("a fetch that could mark mail read: %q", cmd)
		}
	}
	// The request's password is cleared after the call.
	if string(req.Target.Password) == mailCopyMarker {
		t.Fatal("the request still holds the password")
	}
	// A wrong password: a verified failure, and the marker nowhere.
	server.password = "something-else"
	req.Target.Password = transport.MailCopySecret(mailCopyMarker)
	resp = transport.MailCopyCheckResponse{}
	_ = agent.CheckMailCopyV1(req, &resp)
	if resp.Code != transport.MailCopyCodeSignInRefused || resp.Class != transport.MailCopyVerifiedFailure {
		t.Fatalf("%+v", resp)
	}
	// Too small: the margin (50 MB here) is kept free below the limit.
	server.password = mailCopyMarker
	copier.limit = mailCopyMarginMin + 4000
	req.Target.Password = transport.MailCopySecret(mailCopyMarker)
	resp = transport.MailCopyCheckResponse{}
	_ = agent.CheckMailCopyV1(req, &resp)
	if !resp.SignedIn || resp.Fits || resp.HereRoomBytes != 2000 {
		t.Fatalf("too small: %+v", resp)
	}
	var everything bytes.Buffer
	fmt.Fprintf(&everything, "%v %+v %#v %s", req, req, req.Target, req.Target.Password)
	encoded, _ := json.Marshal(req)
	everything.Write(encoded)
	encoded, _ = json.Marshal(resp)
	everything.Write(encoded)
	everything.WriteString(logs.String())
	if strings.Contains(everything.String(), mailCopyMarker) {
		t.Fatal("the password appeared in a log, a printed request or an answer")
	}
	// Gob (the Panel to Agent wire) still carries it.
	secret := transport.MailCopySecret(mailCopyMarker)
	var wire bytes.Buffer
	if err := gob.NewEncoder(&wire).Encode(transport.MailCopyTarget{Password: secret}); err != nil {
		t.Fatal(err)
	}
	var back transport.MailCopyTarget
	if err := gob.NewDecoder(&wire).Decode(&back); err != nil || string(back.Password) != mailCopyMarker {
		t.Fatalf("gob: %v", err)
	}
}

// ----- the guard's filter -----

func TestMailCopyGuardLetsOnlyReadingCommandsThrough(t *testing.T) {
	refused := []string{
		"a STORE 1 +FLAGS (\\Deleted)", "a UID STORE 1 +FLAGS (\\Seen)", "a EXPUNGE", "a UID EXPUNGE 1",
		"a APPEND INBOX {5}", "a COPY 1 Drafts", "a UID COPY 1 Drafts", "a MOVE 1 Drafts", "a UID MOVE 1 Drafts",
		"a CREATE X", "a DELETE Drafts", "a RENAME Drafts D2", "a SUBSCRIBE X", "a UNSUBSCRIBE X",
		"a SETMETADATA INBOX (/private/comment \"x\")", "a IDLE", "a COMPRESS DEFLATE", "a AUTHENTICATE PLAIN",
		"a SETACL INBOX u lr", "a FETCH 1 RFC822", "a FETCH 1 (RFC822.TEXT)", "a UID FETCH 1 (FLAGS RFC822)",
		"a SEARCH {3}", "a XAPPLEPUSHSERVICE", "a NOTIFY SET",
	}
	for _, line := range refused {
		if out, _, ok := filterGuardCommand(line, true); ok {
			t.Errorf("%q was let through as %q", line, out)
		}
	}
	rewritten := map[string]string{
		"a SELECT INBOX":                                      "a EXAMINE INBOX",
		"a select \"Sent\"":                                   "a EXAMINE \"Sent\"",
		"a CLOSE":                                             "a UNSELECT",
		"a UID FETCH 1:5 (UID FLAGS BODY[])":                  "a UID FETCH 1:5 (UID FLAGS BODY.PEEK[])",
		"a FETCH 1 (body[header] BINARY[1])":                  "a FETCH 1 (BODY.PEEK[header] BINARY.PEEK[1])",
		"a UID FETCH 1 (RFC822.SIZE INTERNALDATE)":            "a UID FETCH 1 (RFC822.SIZE INTERNALDATE)",
		"a UID FETCH 1:* (INTERNALDATE SAVEDATE BODY.PEEK[])": "a UID FETCH 1:* (INTERNALDATE SAVEDATE BODY.PEEK[])",
		"a EXAMINE INBOX":                                     "a EXAMINE INBOX",
		"a LIST \"\" \"*\"":                                   "a LIST \"\" \"*\"",
		"a STATUS INBOX (MESSAGES UIDNEXT UIDVALIDITY HIGHESTMODSEQ)": "a STATUS INBOX (MESSAGES UIDNEXT UIDVALIDITY HIGHESTMODSEQ)",
		"a UID SEARCH ALL": "a UID SEARCH ALL",
		"a ENABLE QRESYNC": "a ENABLE QRESYNC",
		"a LOGOUT":         "a LOGOUT",
	}
	for in, want := range rewritten {
		if out, _, ok := filterGuardCommand(in, true); !ok || out != want {
			t.Errorf("%q became %q (%v), want %q", in, out, ok, want)
		}
	}
	if out, _, _ := filterGuardCommand("a CLOSE", false); out != "a NOOP" {
		t.Errorf("CLOSE without UNSELECT became %q", out)
	}
	if countSequenceSet("1:5,7,10:8") != 9 || countSequenceSet("4") != 1 || countSequenceSet("1:*") != 1 {
		t.Error("sequence set counts")
	}
}

// Measured on Debian 13: the copy tool signs out and closes its side while
// the old server's last answer is still on its way; closing the old server's
// connection then is the copy's normal end, not a lost connection.
func TestMailCopyGuardNormalEndIsNotALostConnection(t *testing.T) {
	s := newMailCopyGuardSession("imap.old.test", nil, nil, "u", transport.MailCopySecret("p"), "tok", 0)
	guardLocal, toolSide := net.Pipe()
	guardUp, oldServer := net.Pipe()
	defer oldServer.Close()
	go func() {
		r := bufio.NewReader(oldServer)
		if line, err := r.ReadString('\n'); err != nil || line != "a LOGOUT\r\n" {
			return
		}
		_, _ = io.WriteString(oldServer, "* BYE\r\na OK done\r\n")
		// The old server keeps its side open until the guard closes it.
	}()
	go func() {
		_, _ = io.WriteString(toolSide, "a LOGOUT\r\n")
		r := bufio.NewReader(toolSide)
		_, _ = r.ReadString('\n')
		_, _ = r.ReadString('\n')
		_ = toolSide.Close()
	}()
	s.relay(guardLocal, bufio.NewReader(guardLocal), newIMAPClient(guardUp))
	if f := s.firstFailure(); f != nil {
		t.Fatalf("a normal end was reported as %v", f)
	}
}

// copyToolExit is a copy tool's exit status.
type copyToolExit int

func (e copyToolExit) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
func (e copyToolExit) ExitCode() int { return int(e) }

// Exit status 2 ("done, but run again") gets one more pass, once; a second 2
// ends the run as done with its note; any other failure stays a failure.
func TestMailCopyRunsOnceMoreWhenTheOldMailboxChanged(t *testing.T) {
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	setupCopyWorld(t, server, ca, publicAddrs("203.0.114.81"), &fakeCopier{uid: os.Getuid(), limit: 1 << 30})
	oldExec, oldDir := mailCopyExec, mailCopyRunDir
	t.Cleanup(func() { mailCopyExec, mailCopyRunDir = oldExec, oldDir })
	mailCopyRunDir = t.TempDir()
	os.WriteFile(filepath.Join(mailCopyRunDir, "dovecot.conf"), []byte("dovecot_config_version = 2.4.0\ndovecot_storage_version = 2.4.0\n"), 0o644)
	agent := &Agent{}
	for i, c := range []struct {
		exits []int
		state string
		code  string
	}{
		{[]int{2, 0}, transport.MailCopyDone, ""},
		{[]int{2, 2}, transport.MailCopyDone, transport.MailCopyCodeChangedDuringCopy},
		{[]int{2, 1}, transport.MailCopyStopped, transport.MailCopyCodeCopyFailed},
		{[]int{1}, transport.MailCopyStopped, transport.MailCopyCodeCopyFailed},
	} {
		var mu sync.Mutex
		calls := 0
		mailCopyExec = func(ctx context.Context, args []string, token string) (string, error) {
			mu.Lock()
			defer mu.Unlock()
			calls++
			if calls > len(c.exits) || c.exits[calls-1] == 0 {
				return "", nil
			}
			return "", copyToolExit(c.exits[calls-1])
		}
		id := fmt.Sprintf("mc-again-run-%08d", i)
		var resp transport.MailCopyStartResponse
		if err := agent.StartMailCopyV1(&transport.MailCopyStartRequest{RunID: id, Host: "imap.old.test",
			Target: transport.MailCopyTarget{Address: fmt.Sprintf("a%d@example.test", i), Exists: true, Password: transport.MailCopySecret(mailCopyMarker)}}, &resp); err != nil || !resp.Accepted {
			t.Fatalf("%d: %+v %v", i, resp, err)
		}
		var last transport.MailCopyRunStatus
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			var status transport.MailCopyStatusResponse
			_ = agent.MailCopyStatusV1(&transport.MailCopyStatusRequest{RunIDs: []string{id}}, &status)
			if last = status.Runs[0]; last.State == transport.MailCopyDone || last.State == transport.MailCopyStopped {
				break
			}
		}
		mu.Lock()
		n := calls
		mu.Unlock()
		if last.State != c.state || last.Code != c.code || n != len(c.exits) || last.Class != "" && c.state == transport.MailCopyDone {
			t.Fatalf("%d %v: %+v after %d passes", i, c.exits, last, n)
		}
	}
}

// A copy that lasts longer than one write's wait is not cut: the guard sets
// the wait again before every write to the copy tool (the greeting's write
// leaves a deadline behind, as here).
func TestMailCopyGuardLongCopyIsNotCut(t *testing.T) {
	old := mailCopyGuardWriteWait
	t.Cleanup(func() { mailCopyGuardWriteWait = old })
	mailCopyGuardWriteWait = 100 * time.Millisecond
	s := newMailCopyGuardSession("imap.old.test", nil, nil, "u", transport.MailCopySecret("p"), "tok", 0)
	guardLocal, toolSide := net.Pipe()
	guardUp, oldServer := net.Pipe()
	defer oldServer.Close()
	go func() {
		r := bufio.NewReader(oldServer)
		if line, err := r.ReadString('\n'); err != nil || line != "a NOOP\r\n" {
			return
		}
		for i := 0; i < 8; i++ {
			time.Sleep(60 * time.Millisecond)
			if _, err := fmt.Fprintf(oldServer, "* %d EXISTS\r\n", i+1); err != nil {
				return
			}
		}
		_, _ = io.WriteString(oldServer, "a OK done\r\n")
		if line, err := r.ReadString('\n'); err != nil || line != "b LOGOUT\r\n" {
			return
		}
		_, _ = io.WriteString(oldServer, "* BYE\r\nb OK done\r\n")
	}()
	got := make(chan []string, 1)
	go func() {
		var lines []string
		r := bufio.NewReader(toolSide)
		_, _ = io.WriteString(toolSide, "a NOOP\r\n")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				break
			}
			lines = append(lines, line)
			if line == "a OK done\r\n" {
				_, _ = io.WriteString(toolSide, "b LOGOUT\r\n")
			}
			if line == "b OK done\r\n" {
				break
			}
		}
		_ = toolSide.Close()
		got <- lines
	}()
	_ = guardLocal.SetWriteDeadline(time.Now().Add(mailCopyGuardWriteWait))
	s.relay(guardLocal, bufio.NewReader(guardLocal), newIMAPClient(guardUp))
	if f := s.firstFailure(); f != nil {
		t.Fatalf("a long copy was cut: %v", f)
	}
	if lines := <-got; len(lines) != 11 {
		t.Fatalf("the copy tool got %d lines: %q", len(lines), lines)
	}
}

func TestSocketOwnerUIDReadsTheKernelTable(t *testing.T) {
	table := []byte(`  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:A3D2 0100007F:9C41 01 00000000:00000000 00:00000000 00000000  5000        0 1
   1: 0100007F:9C41 0100007F:A3D2 01 00000000:00000000 00:00000000 00000000     0        0 2
`)
	peer := netip.MustParseAddrPort("127.0.0.1:41938")
	guard := netip.MustParseAddrPort("127.0.0.1:40001")
	if uid, err := socketOwnerUID(table, peer, guard); err != nil || uid != 5000 {
		t.Fatalf("uid %d %v", uid, err)
	}
	if _, err := socketOwnerUID(table, netip.MustParseAddrPort("127.0.0.1:1"), guard); err == nil {
		t.Fatal("an unknown socket was found")
	}
}

// ----- the mail store's command -----

func TestDovecotCopyCommandReadsOnlyAndCarriesNoSecret(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "dovecot.conf")
	os.WriteFile(conf, []byte("dovecot_config_version = 2.4.0\ndovecot_storage_version = 2.4.0\n!include conf.d/*.conf\n"), 0o644)
	token := strings.Repeat("0f", 24)
	plan := mailStoreCopyPlan{Address: "u@example.test", GuardPort: 40001, Token: token, RunDir: dir, RunID: "mc-0123456789abcdef0123"}
	for _, c := range []struct {
		layout imapLayout
		args   string
		prefix string
	}{
		{imapLayout{Separator: "."}, "/usr/bin/doveadm -c " + filepath.Join(dir, plan.RunID+".conf") + " sync -1 -R -u u@example.test imapc:", ""},
		{imapLayout{Separator: "/"}, "/usr/bin/doveadm -c " + filepath.Join(dir, plan.RunID+".conf") + " -o namespace/inbox/separator=/ sync -1 -R -u u@example.test imapc:", ""},
		{imapLayout{Separator: ".", Prefix: "INBOX."}, "/usr/bin/doveadm -c " + filepath.Join(dir, plan.RunID+".conf") + " sync -1 -R -u u@example.test imapc:", "imapc_list_prefix = INBOX\n"},
	} {
		plan.Layout = c.layout
		inv, err := dovecot24CopierAt(plan, conf)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(inv.Args, " "); got != c.args {
			t.Fatalf("args %q", got)
		}
		for _, want := range []string{"dovecot_config_version = 2.4.0\ndovecot_storage_version = 2.4.0\n", "!include " + conf,
			"imapc_host = 127.0.0.1\n", "imapc_port = 40001\n", "imapc_ssl = no\n", "imapc_password = " + token + "\n",
			"imapc_features = guid-forced\n", c.prefix} {
			if !strings.Contains(inv.ConfigText, want) {
				t.Fatalf("config lacks %q:\n%s", want, inv.ConfigText)
			}
		}
		if strings.Contains(strings.Join(inv.Args, " "), token) || strings.Contains(inv.ConfigText, "backup") {
			t.Fatal("the token is in the arguments, or the command could delete here")
		}
	}
	plan.Layout = imapLayout{Separator: "\\"}
	if _, err := dovecot24CopierAt(plan, conf); mailCopyFailureOf(err).code != transport.MailCopyCodeLayoutUnsupported {
		t.Fatalf("an unknown separator: %v", err)
	}
	plan.Layout = imapLayout{Separator: ".", Prefix: "IN BOX."}
	if _, err := dovecot24CopierAt(plan, conf); err == nil {
		t.Fatal("a prefix that could break the settings line was accepted")
	}
}

func TestDovecotReadersParse(t *testing.T) {
	used, limit, err := parseDovecotQuota([]byte("Quota name=User quota Type=STORAGE Value=6789 Limit=2048 %=331\nQuota name=User quota Type=MESSAGE Value=30 Limit=- %=0\n"))
	if err != nil || used != 6789*1024 || limit != 2048*1024 {
		t.Fatalf("%d %d %v", used, limit, err)
	}
	if _, limit, _ := parseDovecotQuota([]byte("Quota name=User quota Type=STORAGE Value=1 Limit=- %=0\n")); limit != 0 {
		t.Fatal("no limit")
	}
	ids := parseDovecotMessageIDs([]byte("hdr.message-id=<a@x>\nhdr.message-id= <b@y> \nhdr.message-id=\n"))
	if len(ids) != 2 || !ids["<a@x>"] || !ids["<b@y>"] {
		t.Fatalf("%v", ids)
	}
	if headerMessageID("Message-Id:\r\n <c@z>\r\n\r\n") != "<c@z>" || headerMessageID("\r\n") != "" {
		t.Fatal("header Message-ID")
	}
}

// ----- runs: one per mailbox, at most two at a time, Stop, unknown -----

func TestMailCopyRunsQueueStopAndUnknown(t *testing.T) {
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	copier := &fakeCopier{uid: os.Getuid(), limit: 0}
	setupCopyWorld(t, server, ca, publicAddrs("203.0.114.60"), copier)
	oldExec, oldDir := mailCopyExec, mailCopyRunDir
	t.Cleanup(func() { mailCopyExec, mailCopyRunDir = oldExec, oldDir })
	mailCopyRunDir = t.TempDir()
	os.WriteFile(filepath.Join(mailCopyRunDir, "dovecot.conf"), []byte("dovecot_config_version = 2.4.0\ndovecot_storage_version = 2.4.0\n"), 0o644)
	release := make(chan struct{})
	var running sync.WaitGroup
	var argsSeen []string
	var mu sync.Mutex
	maxParallel, now := 0, 0
	mailCopyExec = func(ctx context.Context, args []string, token string) (string, error) {
		mu.Lock()
		now++
		maxParallel = max(maxParallel, now)
		argsSeen = append(argsSeen, strings.Join(args, " "))
		mu.Unlock()
		defer func() { mu.Lock(); now--; mu.Unlock() }()
		running.Done()
		select {
		case <-release:
			return "", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	agent := &Agent{}
	start := func(id, address string) transport.MailCopyStartResponse {
		var resp transport.MailCopyStartResponse
		if err := agent.StartMailCopyV1(&transport.MailCopyStartRequest{RunID: id, Host: "imap.old.test",
			Target: transport.MailCopyTarget{Address: address, Exists: true, Password: transport.MailCopySecret(mailCopyMarker)}}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	running.Add(2)
	for i, address := range []string{"a@example.test", "b@example.test", "c@example.test"} {
		if r := start(fmt.Sprintf("mc-test-run-%010d", i), address); !r.Accepted {
			t.Fatalf("%s: %+v", address, r)
		}
	}
	if r := start("mc-test-run-9999999999", "a@example.test"); r.Accepted || r.Code != transport.MailCopyCodeBusy {
		t.Fatalf("a second run of one mailbox: %+v", r)
	}
	running.Wait()
	status := func(id string) transport.MailCopyRunStatus {
		var resp transport.MailCopyStatusResponse
		_ = agent.MailCopyStatusV1(&transport.MailCopyStatusRequest{RunIDs: []string{id}}, &resp)
		return resp.Runs[0]
	}
	waiting := 0
	for i := 0; i < 3; i++ {
		if status(fmt.Sprintf("mc-test-run-%010d", i)).State == transport.MailCopyWaiting {
			waiting++
		}
	}
	if waiting != 1 {
		t.Fatalf("%d runs wait; two copy at a time", waiting)
	}
	// Stop one that copies: the waiting one takes its place. Which two of the
	// three got the two places is not fixed, so the one to stop is read from
	// the states (stopping the waiting one frees no place, and nothing more
	// would start).
	stopID, others := "", []string{}
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("mc-test-run-%010d", i)
		if stopID == "" && status(id).State != transport.MailCopyWaiting {
			stopID = id
			continue
		}
		others = append(others, id)
	}
	var stop transport.MailCopyStopResponse
	running.Add(1)
	_ = agent.StopMailCopyV1(&transport.MailCopyStopRequest{RunIDs: []string{stopID}}, &stop)
	running.Wait()
	close(release)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if status(others[0]).State == transport.MailCopyDone && status(others[1]).State == transport.MailCopyDone {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if s := status(stopID); s.State != transport.MailCopyStopped || s.Code != transport.MailCopyCodeStoppedByPerson {
		t.Fatalf("stopped run: %+v", s)
	}
	for _, id := range others {
		if s := status(id); s.State != transport.MailCopyDone {
			t.Fatalf("finished run: %+v", s)
		}
	}
	if s := status("mc-unknown-run-00000000"); s.Known {
		t.Fatal("an unknown run is known")
	}
	if maxParallel > transport.MailCopyParallel {
		t.Fatalf("%d copies ran at once", maxParallel)
	}
	for _, a := range argsSeen {
		if strings.Contains(a, mailCopyMarker) {
			t.Fatal("the password is in the copy command's arguments")
		}
	}
	entries, _ := os.ReadDir(mailCopyRunDir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".conf") && e.Name() != "dovecot.conf" {
			t.Fatalf("a run's settings file was left: %s", e.Name())
		}
	}
	mailCopyBook.Lock()
	for _, run := range mailCopyBook.runs {
		run.mu.Lock()
		if len(run.password) != 0 {
			t.Error("a finished run still holds its password")
		}
		run.mu.Unlock()
	}
	mailCopyBook.runs = map[string]*mailCopyRun{}
	mailCopyBook.Unlock()
}

func TestMailCopyHostAndClasses(t *testing.T) {
	for raw, want := range map[string]string{"IMAP.Example.com.": "imap.example.com", "mail.ex-ample.co.uk": "mail.ex-ample.co.uk"} {
		if got, err := transport.CanonicalMailCopyHost(raw); err != nil || got != want {
			t.Errorf("%q: %q %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "localhost", "192.0.2.1", "[::1]", "imap_x.example.com", "-a.example.com", "a.123", "imap example.com", "ex\u00e4mple.com"} {
		if _, err := transport.CanonicalMailCopyHost(raw); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
	if transport.MailCopyClassOf(transport.MailCopyCodeSignInRefused) != transport.MailCopyVerifiedFailure ||
		transport.MailCopyClassOf(transport.MailCopyCodeCertMismatch) != transport.MailCopyPrerequisite ||
		transport.MailCopyClassOf(transport.MailCopyCodeTooSmall) != transport.MailCopyPrerequisite ||
		transport.MailCopyClassOf(transport.MailCopyCodeInterrupted) != transport.MailCopyUnknown ||
		transport.MailCopyClassOf(transport.MailCopyCodeStoppedByPerson) != "" {
		t.Fatal("classes")
	}
	bad := transport.MailCopyTarget{Address: "u@example.test", Exists: true, Password: transport.MailCopySecret("a\r\nb")}
	if transport.ValidateMailCopyTarget(bad) == nil {
		t.Fatal("a password with a line break was accepted")
	}
}

// ----- a hostile or unusual old server -----

func checkAgainst(t *testing.T, change func(*fakeIMAP), copier *fakeCopier) transport.MailCopyCheckResponse {
	t.Helper()
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	change(server)
	if copier == nil {
		copier = &fakeCopier{uid: 5000, limit: 1 << 30}
	}
	setupCopyWorld(t, server, ca, publicAddrs("203.0.114.70"), copier)
	var resp transport.MailCopyCheckResponse
	if err := (&Agent{}).CheckMailCopyV1(&transport.MailCopyCheckRequest{Host: "imap.old.test", Target: transport.MailCopyTarget{
		Address: "u@example.test", Exists: true, Password: transport.MailCopySecret(mailCopyMarker)}}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// An old server's numbers never size an allocation, and what it may send for
// one command is bounded: the Agent answers NOT_IMAP instead of crashing or
// filling memory.
func TestMailCopyHostileOldServerIsRefusedNotTrusted(t *testing.T) {
	for name, change := range map[string]func(*fakeIMAP){
		"EXISTS beyond int64":   func(f *fakeIMAP) { f.exists = "9000000000000000000" },
		"EXISTS of ten billion": func(f *fakeIMAP) { f.exists = "10000000000" },
		"a 100 KiB header":      func(f *fakeIMAP) { f.literal = 100 << 10 },
		"endless FETCH answers": func(f *fakeIMAP) { f.flood = true },
	} {
		t.Run(name, func(t *testing.T) {
			resp := checkAgainst(t, change, nil)
			if resp.SignedIn || resp.Code != transport.MailCopyCodeNotIMAP {
				t.Fatalf("%+v", resp)
			}
		})
	}
}

// A real large folder still passes: it is read 500 messages at a time.
func TestMailCopyReadsALargeFolderInRanges(t *testing.T) {
	big := make([]string, 100000)
	resp := checkAgainst(t, func(f *fakeIMAP) { f.folders["Big"] = big }, nil)
	if !resp.SignedIn || resp.Messages != 100004 || !resp.Fits {
		t.Fatalf("%+v", resp)
	}
}

// Folder names: a control character, and "." in a name at a server that
// separates with "/", are refused naming the folder.
func TestMailCopyRefusesFolderNamesItCannotKeep(t *testing.T) {
	resp := checkAgainst(t, func(f *fakeIMAP) { f.extraFolder = "Bad\x01Name" }, nil)
	if resp.Code != transport.MailCopyCodeLayoutUnsupported || resp.Folder != "Bad?Name" {
		t.Fatalf("control character: %+v", resp)
	}
	resp = checkAgainst(t, func(f *fakeIMAP) { f.sep = "/"; f.folders["Invoices 2024.01"] = []string{"<i@x>"} }, nil)
	if resp.Code != transport.MailCopyCodeLayoutUnsupported || resp.Folder != "Invoices 2024.01" {
		t.Fatalf("dot under slash: %+v", resp)
	}
	resp = checkAgainst(t, func(f *fakeIMAP) { f.folders["Invoices 2024"] = []string{"<i@x>"} }, nil)
	if !resp.SignedIn || resp.Code != "" {
		t.Fatalf("an ordinary folder: %+v", resp)
	}
}

// A mailbox without a limit is checked against the disk's free space above
// the floor; a size that cannot be read stops the check with its own reason.
func TestMailCopyCheckRoomWithoutALimit(t *testing.T) {
	resp := checkAgainst(t, func(*fakeIMAP) {}, &fakeCopier{uid: 5000, free: mailCopyDiskFloor + 2000})
	if !resp.SignedIn || resp.Fits || resp.HereRoomBytes != 2000 {
		t.Fatalf("%+v", resp)
	}
}

// A panic inside a call becomes COPY_FAILED; the Agent keeps running.
func TestMailCopyPanicBecomesAFailure(t *testing.T) {
	logs := captureLog(t)
	resp := checkAgainst(t, func(*fakeIMAP) {}, &fakeCopier{uid: 5000, limit: 1 << 30, panics: true})
	if resp.Code != transport.MailCopyCodeCopyFailed {
		t.Fatalf("check: %+v", resp)
	}
	if !strings.Contains(logs.String(), "internal error") {
		t.Fatalf("the panic was not logged: %q", logs.String())
	}
	run := &mailCopyRun{id: "mc-panic-run-000000", address: "u@example.test", host: "imap.old.test",
		password: transport.MailCopySecret("x"), state: transport.MailCopyWaiting}
	ctx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	run.execute(ctx)
	if s := run.status(); s.State != transport.MailCopyStopped || s.Code != transport.MailCopyCodeCopyFailed {
		t.Fatalf("run: %+v", s)
	}
}

// The six hours start when a run's turn comes: a run that waits longer than
// the limit still copies.
func TestMailCopyTimeLimitStartsWithTheTurn(t *testing.T) {
	ca := newTestCA(t)
	server := newFakeIMAP(t, ca.leaf(t, []string{"imap.old.test"}, time.Now().Add(time.Hour)))
	setupCopyWorld(t, server, ca, publicAddrs("203.0.114.80"), &fakeCopier{uid: os.Getuid(), limit: 1 << 30})
	oldExec, oldDir, oldLimit := mailCopyExec, mailCopyRunDir, mailCopyRunLimit
	t.Cleanup(func() { mailCopyExec, mailCopyRunDir, mailCopyRunLimit = oldExec, oldDir, oldLimit })
	mailCopyRunDir = t.TempDir()
	os.WriteFile(filepath.Join(mailCopyRunDir, "dovecot.conf"), []byte("dovecot_config_version = 2.4.0\ndovecot_storage_version = 2.4.0\n"), 0o644)
	mailCopyRunLimit = 2 * time.Second
	release := make(chan struct{})
	var busy sync.WaitGroup
	busy.Add(transport.MailCopyParallel)
	mailCopyExec = func(ctx context.Context, args []string, token string) (string, error) {
		if strings.Contains(strings.Join(args, " "), "w@example.test") {
			return "", nil
		}
		// x and y hold both turns past the limit, whatever their own limit says.
		busy.Done()
		<-release
		return "", nil
	}
	agent := &Agent{}
	for i, address := range []string{"x@example.test", "y@example.test", "w@example.test"} {
		var resp transport.MailCopyStartResponse
		if err := agent.StartMailCopyV1(&transport.MailCopyStartRequest{RunID: fmt.Sprintf("mc-limit-run-%08d", i), Host: "imap.old.test",
			Target: transport.MailCopyTarget{Address: address, Exists: true, Password: transport.MailCopySecret(mailCopyMarker)}}, &resp); err != nil || !resp.Accepted {
			t.Fatalf("%s: %+v %v", address, resp, err)
		}
		if i == transport.MailCopyParallel-1 {
			started := make(chan struct{})
			go func() { busy.Wait(); close(started) }()
			select {
			case <-started:
			case <-time.After(10 * time.Second):
				var resp transport.MailCopyStatusResponse
				_ = agent.MailCopyStatusV1(&transport.MailCopyStatusRequest{RunIDs: []string{"mc-limit-run-00000000", "mc-limit-run-00000001"}}, &resp)
				close(release)
				t.Fatalf("x and y did not start copying: %+v", resp.Runs)
			}
		}
	}
	time.Sleep(3 * time.Second) // longer than the limit, while w waits
	close(release)
	deadline := time.Now().Add(10 * time.Second)
	var last transport.MailCopyRunStatus
	for time.Now().Before(deadline) {
		var resp transport.MailCopyStatusResponse
		_ = agent.MailCopyStatusV1(&transport.MailCopyStatusRequest{RunIDs: []string{"mc-limit-run-00000002"}}, &resp)
		if last = resp.Runs[0]; last.State == transport.MailCopyDone || last.State == transport.MailCopyStopped {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if last.State != transport.MailCopyDone {
		t.Fatalf("the run that waited: %+v", last)
	}
	mailCopyBook.Lock()
	mailCopyBook.runs = map[string]*mailCopyRun{}
	mailCopyBook.Unlock()
}
