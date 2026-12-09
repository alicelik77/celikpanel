package remotebackup

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
)

// A destination owned by an account may only be dialled at a public address
// of another machine (9 December 2026). These tests use only the loopback
// address: "localhost" is a name that resolves inside, judged at the dial.

// countingS3 is the fake S3 behind an httptest server that counts the
// connections that reached it.
func countingS3(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var conns atomic.Int64
	srv := httptest.NewUnstartedServer(newFakeS3())
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, &conns
}

func guardedS3Config(endpoint string, guard *netguard.Guard) S3Config {
	return S3Config{Endpoint: endpoint, Region: "eu-central-1", Bucket: "bucket", AccessKeyID: "AKIDTEST",
		SecretAccessKey: "very-secret-value-123", RetryDelay: time.Millisecond, allowHTTP: true, PartSize: 1 << 20,
		Guard: guard}
}

func TestS3GuardRefusesInsideAtTheDial(t *testing.T) {
	srv, conns := countingS3(t)
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	guard := netguard.NewGuard(nil)
	// A name that resolves inside: only the dial can see where it goes.
	store, err := NewS3(guardedS3Config("http://localhost:"+port, guard))
	if err != nil {
		t.Fatalf("a name is judged at the dial, not refused by NewS3: %v", err)
	}
	_, err = store.Put(context.Background(), "k/test.bin", bytes.NewReader([]byte("payload")))
	wantKind(t, err, KindAddress)
	if !strings.Contains(err.Error(), "public address of another machine") || !strings.Contains(err.Error(), "nothing was sent") {
		t.Fatalf("refusal text: %v", err)
	}
	if strings.Contains(err.Error(), "127.0.0.1") || strings.Contains(err.Error(), "::1") {
		t.Fatalf("the refusal names the address the name resolved to: %v", err)
	}
	// A literal inside address is refused before any network use.
	if _, err := NewS3(guardedS3Config(srv.URL, guard)); KindOf(err) != KindAddress {
		t.Fatalf("literal loopback: %v", err)
	}
	if _, err := NewS3(guardedS3Config("http://[::ffff:127.0.0.1]:"+port, guard)); KindOf(err) != KindAddress {
		t.Fatalf("mapped loopback: %v", err)
	}
	// A client of the caller's choosing is not combined with a guard.
	withClient := guardedS3Config("http://localhost:"+port, guard)
	withClient.HTTPClient = srv.Client()
	if _, err := NewS3(withClient); KindOf(err) != KindConfig {
		t.Fatalf("guard with a supplied client: %v", err)
	}
	if n := conns.Load(); n != 0 {
		t.Fatalf("%d connections reached the storage", n)
	}
	// The same storage without a guard (the administrator's destination).
	open, err := NewS3(guardedS3Config("http://localhost:"+port, nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := open.Put(context.Background(), "k/test.bin", bytes.NewReader([]byte("payload"))); err != nil {
		t.Fatalf("unguarded put: %v", err)
	}
	if conns.Load() == 0 {
		t.Fatal("the unguarded destination did not connect")
	}
}

// With a guard no proxy is used: the dial must see the storage's own address.
func TestS3GuardUsesNoProxy(t *testing.T) {
	guard := netguard.NewGuard(nil)
	store, err := NewS3(guardedS3Config("https://s3.example.com", guard))
	if err != nil {
		t.Fatal(err)
	}
	transport := store.(*s3Store).client.Transport.(*http.Transport)
	if transport.Proxy != nil {
		t.Fatal("a guarded destination uses a proxy")
	}
	open, err := NewS3(guardedS3Config("https://s3.example.com", nil))
	if err != nil {
		t.Fatal(err)
	}
	if open.(*s3Store).client.Transport.(*http.Transport).Proxy == nil {
		t.Fatal("the administrator's destination lost the environment's proxy")
	}
}

func TestSFTPGuardRefusesInsideAtTheDial(t *testing.T) {
	srv := startFakeSFTP(t, true)
	guard := netguard.NewGuard(nil)
	cfg := srv.config()
	cfg.Host = "localhost"
	cfg.Guard = guard
	_, err := DialSFTP(testCtx(t), cfg)
	wantKind(t, err, KindAddress)
	_, err = ProbeSFTPHostKey(testCtx(t), "localhost", srv.port, 5*time.Second, guard)
	wantKind(t, err, KindAddress)
	// Literal inside addresses: refused before any network use.
	for _, host := range []string{"127.0.0.1", "[::1]", "::ffff:127.0.0.1"} {
		literal := srv.config()
		literal.Host = host
		literal.Guard = guard
		if _, err := DialSFTP(testCtx(t), literal); KindOf(err) != KindAddress {
			t.Fatalf("dial %s: %v", host, err)
		}
		if _, err := ProbeSFTPHostKey(testCtx(t), host, srv.port, 5*time.Second, guard); KindOf(err) != KindAddress {
			t.Fatalf("probe %s: %v", host, err)
		}
	}
	// This server's own address, as the guard knows it.
	own := netguard.NewGuard([]netip.Addr{netip.MustParseAddr("203.0.114.77")})
	if _, err := ProbeSFTPHostKey(testCtx(t), "203.0.114.77", srv.port, 5*time.Second, own); KindOf(err) != KindAddress {
		t.Fatalf("own address: %v", err)
	}
	if n := srv.accepted.Load(); n != 0 {
		t.Fatalf("%d connections reached the SFTP server", n)
	}
	if n := srv.authAttempts.Load(); n != 0 {
		t.Fatalf("%d sign-in attempts reached the SFTP server", n)
	}
	// The administrator's destination (no guard) reaches the same server.
	open := srv.config()
	open.Host = "localhost"
	st, err := DialSFTP(testCtx(t), open)
	if err != nil {
		t.Fatalf("unguarded dial: %v", err)
	}
	st.Close()
	if _, err := ProbeSFTPHostKey(testCtx(t), "localhost", srv.port, 5*time.Second, nil); err != nil {
		t.Fatalf("unguarded probe: %v", err)
	}
}

// The refusal is the same whatever listens there: an open port and a closed
// one give the same error.
func TestGuardRefusalIsTheSameForOpenAndClosedPorts(t *testing.T) {
	srv := startFakeSFTP(t, true)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	guard := netguard.NewGuard(nil)
	_, openErr := ProbeSFTPHostKey(testCtx(t), "localhost", srv.port, 5*time.Second, guard)
	_, closedErr := ProbeSFTPHostKey(testCtx(t), "localhost", closedPort, 5*time.Second, guard)
	if openErr == nil || closedErr == nil || openErr.Error() != closedErr.Error() || KindOf(openErr) != KindAddress {
		t.Fatalf("open port: %v; closed port: %v", openErr, closedErr)
	}
	if strings.Contains(openErr.Error(), strconv.Itoa(srv.port)) {
		t.Fatalf("the refusal names the port: %v", openErr)
	}
	if Transient(openErr) {
		t.Fatal("an address refusal is retried")
	}
}
