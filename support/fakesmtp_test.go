package support

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSMTP is a mail server on 127.0.0.1 for the tests: it keeps what it is given and sends nothing on.
type fakeSMTP struct {
	ln          net.Listener
	tls         *tls.Config // offer STARTTLS with this certificate
	implicit    bool        // TLS from the first byte (port 465 style)
	requireAuth bool
	user, pass  string
	rejectRcpt  bool

	mu   sync.Mutex
	msgs []fakeMessage
	auth []string // the user names that signed in
}

type fakeMessage struct {
	from string
	to   []string
	data string
	tls  bool
}

func startFakeSMTP(t *testing.T, configure func(*fakeSMTP)) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeSMTP{ln: ln}
	if configure != nil {
		configure(f)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c)
		}
	}()
	return f
}

func (f *fakeSMTP) addr() string { return f.ln.Addr().String() }

func (f *fakeSMTP) messages() []fakeMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeMessage(nil), f.msgs...)
}

func (f *fakeSMTP) serve(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(20 * time.Second))
	inTLS := false
	if f.implicit {
		tc := tls.Server(c, f.tls)
		if tc.Handshake() != nil {
			return
		}
		c, inTLS = tc, true
	}
	r := bufio.NewReader(c)
	w := bufio.NewWriter(c)
	say := func(s string) { w.WriteString(s + "\r\n"); w.Flush() }
	say("220 fake.test ESMTP")
	authed := false
	var cur *fakeMessage
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch verb {
		case "EHLO", "HELO":
			ext := []string{"250-fake.test", "250-8BITMIME"}
			if f.tls != nil && !inTLS && !f.implicit {
				ext = append(ext, "250-STARTTLS")
			}
			if f.requireAuth && inTLS {
				ext = append(ext, "250-AUTH PLAIN")
			}
			ext = append(ext, "250 OK")
			say(strings.Join(ext, "\r\n"))
		case "STARTTLS":
			if f.tls == nil || inTLS {
				say("454 TLS not available")
				continue
			}
			say("220 go ahead")
			tc := tls.Server(c, f.tls)
			if tc.Handshake() != nil {
				return
			}
			c, inTLS = tc, true
			r, w = bufio.NewReader(c), bufio.NewWriter(c)
		case "AUTH":
			parts := strings.Fields(line)
			if !inTLS || len(parts) != 3 || strings.ToUpper(parts[1]) != "PLAIN" {
				say("504 unsupported")
				continue
			}
			raw, _ := base64.StdEncoding.DecodeString(parts[2])
			p := strings.Split(string(raw), "\x00")
			if len(p) == 3 && p[1] == f.user && p[2] == f.pass {
				authed = true
				f.mu.Lock()
				f.auth = append(f.auth, p[1])
				f.mu.Unlock()
				say("235 ok")
			} else {
				say("535 authentication failed")
			}
		case "MAIL":
			if f.requireAuth && !authed {
				say("530 authentication required")
				continue
			}
			cur = &fakeMessage{from: between(line, "<", ">"), tls: inTLS}
			say("250 ok")
		case "RCPT":
			if cur == nil {
				say("503 need MAIL")
				continue
			}
			if f.rejectRcpt {
				say("550 no such user here")
				continue
			}
			cur.to = append(cur.to, between(line, "<", ">"))
			say("250 ok")
		case "DATA":
			if cur == nil || len(cur.to) == 0 {
				say("503 need RCPT")
				continue
			}
			say("354 go on")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				if strings.HasPrefix(l, ".") {
					l = l[1:]
				}
				b.WriteString(l)
			}
			cur.data = b.String()
			f.mu.Lock()
			f.msgs = append(f.msgs, *cur)
			f.mu.Unlock()
			cur = nil
			say("250 queued")
		case "RSET", "NOOP":
			say("250 ok")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("502 unknown")
		}
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	j := strings.LastIndex(s, b)
	if i < 0 || j <= i {
		return ""
	}
	return s[i+1 : j]
}

// testCert makes a certificate for name, and a pool that trusts it.
func testCert(t *testing.T, name string) (*tls.Config, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA: true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}, pool
}
