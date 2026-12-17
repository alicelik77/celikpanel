package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.171 pre-candidate: with the release server unreachable the Updates
// card said "Signed-update trust is unavailable". The Agent now names the
// closed cause of a failed release read beside its unchanged error text; only
// a signature or trust-material failure is the trust cause. Every case below
// talks to a server on this machine or to no server at all.
func TestSystemUpdateCheckNamesWhyTheReleaseReadFailed(t *testing.T) {
	manifest, raw, signature, publicKey := signedSystemUpdateFixture(t)
	base := "/releases/" + manifest.Version + "/linux/amd64/release-manifest-v2"
	serve := func(latest string, status int, sig []byte) *httptest.Server {
		return httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if status != http.StatusOK {
				writer.WriteHeader(status)
				return
			}
			switch request.URL.Path {
			case "/releases/latest.txt":
				writer.Write([]byte(latest))
			case base:
				writer.Write(raw)
			case base + ".sig":
				writer.Write(sig)
			default:
				http.NotFound(writer, request)
			}
		}))
	}
	dialing := func(err error) *httpSystemUpdateManifestFetcher {
		return &httpSystemUpdateManifestFetcher{
			origin: "https://releases.example.invalid",
			client: &http.Client{Timeout: time.Second, Transport: &http.Transport{
				DialContext: func(context.Context, string, string) (net.Conn, error) { return nil, err },
			}},
			loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil },
		}
	}
	otherKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, reason, text string
		fetcher            func(t *testing.T) *httpSystemUpdateManifestFetcher
	}{
		{"name-does-not-resolve", transport.SystemUpdateCheckReasonNameNotResolved, "no such host",
			func(*testing.T) *httpSystemUpdateManifestFetcher {
				return dialing(&net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "releases.example.invalid", IsNotFound: true}})
			}},
		{"connection-refused", transport.SystemUpdateCheckReasonUnreachable, "connection refused",
			func(*testing.T) *httpSystemUpdateManifestFetcher {
				return dialing(&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED})
			}},
		{"timed-out", transport.SystemUpdateCheckReasonUnreachable, "",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				listener, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				// Accepts and never answers the TLS handshake.
				var (
					mu    sync.Mutex
					conns []net.Conn
				)
				go func() {
					for {
						conn, err := listener.Accept()
						if err != nil {
							return
						}
						mu.Lock()
						conns = append(conns, conn)
						mu.Unlock()
					}
				}()
				t.Cleanup(func() {
					listener.Close()
					mu.Lock()
					defer mu.Unlock()
					for _, conn := range conns {
						conn.Close()
					}
				})
				return &httpSystemUpdateManifestFetcher{
					origin:  "https://" + listener.Addr().String(),
					client:  &http.Client{Timeout: 200 * time.Millisecond},
					loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil },
				}
			}},
		{"certificate-not-trusted", transport.SystemUpdateCheckReasonTLSFailed, "certificate",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := serve(manifest.Version+"\n", http.StatusOK, signature)
				t.Cleanup(server.Close)
				// The system's own roots: the test server's certificate is unknown.
				return &httpSystemUpdateManifestFetcher{origin: server.URL, client: &http.Client{Timeout: time.Second},
					loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil }}
			}},
		// Beta lab B.5 c: a server that refuses the handshake with an alert
		// (a web server that does not carry the release server's name) is a
		// failed secure connection, not an unreachable server.
		{"server-sent-unrecognized-name-alert", transport.SystemUpdateCheckReasonTLSFailed, "remote error: tls: unrecognized name",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				return alertingSystemUpdateFetcher(t, publicKey)
			}},
		{"tls-server-refused-the-handshake", transport.SystemUpdateCheckReasonTLSFailed, "remote error: tls:",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				// A real crypto/tls server with no certificate for the name:
				// it answers the ClientHello with an internal_error alert.
				// (httptest would add its own certificate, so a bare listener.)
				ln, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = ln.Close() })
				tlsLn := tls.NewListener(ln, &tls.Config{GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
					return nil, errors.New("no certificate for this name")
				}})
				go func() {
					for {
						conn, err := tlsLn.Accept()
						if err != nil {
							return
						}
						go func() {
							_ = conn.(*tls.Conn).Handshake()
							_ = conn.Close()
						}()
					}
				}()
				return &httpSystemUpdateManifestFetcher{origin: "https://" + ln.Addr().String(), client: &http.Client{Timeout: time.Second},
					loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil }}
			}},
		{"self-signed-certificate", transport.SystemUpdateCheckReasonTLSFailed, "certificate",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := httptest.NewUnstartedServer(http.NotFoundHandler())
				server.TLS = &tls.Config{Certificates: []tls.Certificate{selfSignedSystemUpdateCertificate(t)}}
				server.StartTLS()
				t.Cleanup(server.Close)
				return &httpSystemUpdateManifestFetcher{origin: server.URL, client: &http.Client{Timeout: time.Second},
					loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil }}
			}},
		{"server-answered-an-error", transport.SystemUpdateCheckReasonServerError, "update origin returned HTTP 503",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := serve("", http.StatusServiceUnavailable, nil)
				t.Cleanup(server.Close)
				return testHTTPSystemUpdateFetcher(server, publicKey)
			}},
		{"server-answered-no-release-line", transport.SystemUpdateCheckReasonServerError, "latest release discovery is not one canonical line",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := serve("<html>", http.StatusOK, signature)
				t.Cleanup(server.Close)
				return testHTTPSystemUpdateFetcher(server, publicKey)
			}},
		{"signature-does-not-verify", transport.SystemUpdateCheckReasonTrustFailed, "release manifest signature is invalid",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := serve(manifest.Version+"\n", http.StatusOK, signature)
				t.Cleanup(server.Close)
				return testHTTPSystemUpdateFetcher(server, otherKey)
			}},
		{"signature-length", transport.SystemUpdateCheckReasonTrustFailed, "release signature length is invalid",
			func(t *testing.T) *httpSystemUpdateManifestFetcher {
				server := serve(manifest.Version+"\n", http.StatusOK, signature[:10])
				t.Cleanup(server.Close)
				return testHTTPSystemUpdateFetcher(server, publicKey)
			}},
	} {
		t.Run(test.name, func(t *testing.T) {
			withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
			service := newSystemUpdateService(test.fetcher(t), &fakeSystemUpdateBackend{}, "linux", "amd64")
			globalSystemUpdateMu.Lock()
			oldService, oldErr := globalSystemUpdateService, globalSystemUpdateErr
			globalSystemUpdateService, globalSystemUpdateErr = service, nil
			globalSystemUpdateMu.Unlock()
			t.Cleanup(func() {
				globalSystemUpdateMu.Lock()
				globalSystemUpdateService, globalSystemUpdateErr = oldService, oldErr
				globalSystemUpdateMu.Unlock()
			})
			var reply transport.SystemUpdateCheckResponse
			if err := (&Agent{}).CheckSystemUpdate(&transport.Empty{}, &reply); err != nil {
				t.Fatal(err)
			}
			if reply.Error == "" || reply.ErrorReason != test.reason || !strings.Contains(reply.Error, test.text) {
				t.Fatalf("error=%q reason=%q, want reason %q with %q", reply.Error, reply.ErrorReason, test.reason, test.text)
			}
		})
	}
	t.Run("a-failure-that-is-no-release-read-has-no-reason", func(t *testing.T) {
		withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
		fetcher := &fakeSystemUpdateFetcher{version: manifest.Version, manifest: manifest}
		service := newSystemUpdateService(fetcher, &fakeSystemUpdateBackend{floorErr: errFakeFloor}, "linux", "amd64")
		reply, err := service.check(context.Background())
		if err == nil || systemUpdateCheckErrorReason(err) != "" || reply.ErrorReason != "" {
			t.Fatalf("err=%v reason=%q", err, systemUpdateCheckErrorReason(err))
		}
	})
}

var errFakeFloor = errors.New("fixture floor unreadable")

// alertingSystemUpdateFetcher points the fetcher at a local TCP server that
// reads the ClientHello and answers with one fatal TLS alert record,
// unrecognized_name (112), as nginx does for a name it does not carry.
func alertingSystemUpdateFetcher(t *testing.T, publicKey ed25519.PublicKey) *httpSystemUpdateManifestFetcher {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(2 * time.Second))
				header := make([]byte, 5)
				if _, err := io.ReadFull(conn, header); err != nil {
					return
				}
				body := make([]byte, int(header[3])<<8|int(header[4]))
				if _, err := io.ReadFull(conn, body); err != nil {
					return
				}
				conn.Write([]byte{0x15, 0x03, 0x03, 0x00, 0x02, 0x02, 112})
			}(conn)
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		<-done
	})
	return &httpSystemUpdateManifestFetcher{origin: "https://" + listener.Addr().String(),
		client: &http.Client{Timeout: time.Second}, loadKey: func() (ed25519.PublicKey, error) { return publicKey, nil }}
}

// selfSignedSystemUpdateCertificate is a certificate signed by its own key for
// 127.0.0.1, trusted by nobody.
func selfSignedSystemUpdateCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "celikpanel.net"},
		DNSNames:     []string{"celikpanel.net"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}
