package main

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	systemUpdateHTTPTimeout      = 12 * time.Second
	systemUpdateLatestMaxSize    = 128
	systemUpdateSignatureMaxSize = ed25519.SignatureSize
)

type systemUpdateManifestFetcher interface {
	Discover(context.Context) (string, error)
	Fetch(context.Context, string, string, string) (systemUpdateManifest, error)
}

type httpSystemUpdateManifestFetcher struct {
	origin  string
	client  *http.Client
	loadKey func() (ed25519.PublicKey, error)
}

// systemUpdateFetchError carries the closed cause of a failed release read
// (transport.SystemUpdateCheckReason*) beside the unchanged error text, so
// the Panel can say whether the release server could not be reached or the
// update trust refused, instead of one sentence for both (alpha.171
// pre-candidate: an unreachable release server read as a trust problem).
// Sürüm okumasının kapalı nedeni; hata metni değişmez.
type systemUpdateFetchError struct {
	reason string
	err    error
}

func (e *systemUpdateFetchError) Error() string { return e.err.Error() }
func (e *systemUpdateFetchError) Unwrap() error { return e.err }

func systemUpdateFetchFailure(reason string, err error) error {
	return &systemUpdateFetchError{reason: reason, err: err}
}

// systemUpdateTransportReason classifies an error of the HTTPS request itself
// (no answer was received): the name did not resolve, the TLS handshake or
// the certificate failed, or the server could not be reached in time.
func systemUpdateTransportReason(err error) string {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return transport.SystemUpdateCheckReasonNameNotResolved
	}
	var (
		verifyErr    *tls.CertificateVerificationError
		recordErr    tls.RecordHeaderError
		alertErr     tls.AlertError
		unknownCA    x509.UnknownAuthorityError
		hostnameErr  x509.HostnameError
		invalidCert  x509.CertificateInvalidError
		systemRoots  x509.SystemRootsError
		constraints  x509.ConstraintViolationError
		insecureAlgo x509.InsecureAlgorithmError
	)
	if errors.As(err, &verifyErr) || errors.As(err, &recordErr) || errors.As(err, &alertErr) ||
		errors.As(err, &unknownCA) || errors.As(err, &hostnameErr) || errors.As(err, &invalidCert) ||
		errors.As(err, &systemRoots) || errors.As(err, &constraints) || errors.As(err, &insecureAlgo) ||
		systemUpdateRemoteTLSAlert(err) {
		return transport.SystemUpdateCheckReasonTLSFailed
	}
	return transport.SystemUpdateCheckReasonUnreachable
}

// systemUpdateRemoteTLSAlert reports an alert the release server SENT during
// the handshake (for example unrecognized_name). Go's client wraps it as a
// *net.OpError with Op "remote error" around an unexported alert type whose
// text begins "tls:"; tls.AlertError only covers alerts this side sends (beta
// lab B.5 c: a refusing TLS server read as "unreachable").
// Sunucunun gönderdiği TLS uyarısı: güvenli bağlantı kurulamadı, erişilemez değil.
func systemUpdateRemoteTLSAlert(err error) bool {
	for err != nil {
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			return false
		}
		if opErr.Op == "remote error" && opErr.Err != nil && strings.HasPrefix(opErr.Err.Error(), "tls:") {
			return true
		}
		err = opErr.Err
	}
	return false
}

// systemUpdateCheckErrorReason is the closed cause of a failed check, or ""
// when the failure is not a release read this Agent classified.
func systemUpdateCheckErrorReason(err error) string {
	var failure *systemUpdateFetchError
	if errors.As(err, &failure) {
		return failure.reason
	}
	return ""
}

func newHTTPSystemUpdateManifestFetcher() *httpSystemUpdateManifestFetcher {
	return &httpSystemUpdateManifestFetcher{
		origin: systemUpdateOrigin,
		client: &http.Client{
			Timeout: systemUpdateHTTPTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		loadKey: func() (ed25519.PublicKey, error) {
			return loadSystemUpdatePublicKey(systemUpdateKeyPath)
		},
	}
}

func (fetcher *httpSystemUpdateManifestFetcher) Discover(ctx context.Context) (string, error) {
	raw, err := fetcher.fetchBytes(ctx, "/releases/latest.txt", systemUpdateLatestMaxSize)
	if err != nil {
		return "", fmt.Errorf("discover latest release: %w", err)
	}
	if len(raw) < 2 || raw[len(raw)-1] != '\n' || strings.Contains(string(raw[:len(raw)-1]), "\n") {
		return "", systemUpdateFetchFailure(transport.SystemUpdateCheckReasonServerError,
			errors.New("latest release discovery is not one canonical line"))
	}
	version := string(raw[:len(raw)-1])
	if _, err := parseSystemUpdateSemver(version); err != nil {
		return "", systemUpdateFetchFailure(transport.SystemUpdateCheckReasonServerError,
			fmt.Errorf("latest release discovery is invalid: %w", err))
	}
	return version, nil
}

func (fetcher *httpSystemUpdateManifestFetcher) Fetch(
	ctx context.Context,
	version, platformOS, platformArch string,
) (systemUpdateManifest, error) {
	if _, err := parseSystemUpdateSemver(version); err != nil {
		return systemUpdateManifest{}, err
	}
	if platformOS != "linux" || (platformArch != "amd64" && platformArch != "arm64") {
		return systemUpdateManifest{}, errors.New("unsupported system-update platform")
	}
	base := "/releases/" + version + "/" + platformOS + "/" + platformArch + "/release-manifest-v2"
	raw, err := fetcher.fetchBytes(ctx, base, systemUpdateMaxManifestSize)
	if err != nil {
		return systemUpdateManifest{}, fmt.Errorf("fetch signed release manifest: %w", err)
	}
	signature, err := fetcher.fetchBytes(ctx, base+".sig", systemUpdateSignatureMaxSize)
	if err != nil {
		return systemUpdateManifest{}, fmt.Errorf("fetch release signature: %w", err)
	}
	trust := transport.SystemUpdateCheckReasonTrustFailed
	if len(signature) != ed25519.SignatureSize {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, errors.New("release signature length is invalid"))
	}
	if fetcher.loadKey == nil {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, errors.New("release public-key loader is unavailable"))
	}
	publicKey, err := fetcher.loadKey()
	if err != nil {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, fmt.Errorf("load release public key: %w", err))
	}
	if len(publicKey) != ed25519.PublicKeySize || !ed25519.Verify(publicKey, raw, signature) {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, errors.New("release manifest signature is invalid"))
	}
	manifest, err := parseCanonicalSystemUpdateManifest(raw)
	if err != nil {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, err)
	}
	if manifest.Version != version || manifest.OS != platformOS || manifest.Arch != platformArch {
		return systemUpdateManifest{}, systemUpdateFetchFailure(trust, errors.New("signed release manifest targets another release or platform"))
	}
	return manifest, nil
}

func (fetcher *httpSystemUpdateManifestFetcher) fetchBytes(ctx context.Context, path string, maximum int64) ([]byte, error) {
	if fetcher == nil || fetcher.client == nil || maximum <= 0 || !strings.HasPrefix(path, "/") {
		return nil, errors.New("invalid fixed-origin fetch request")
	}
	origin, err := url.Parse(fetcher.origin)
	if err != nil || origin.Scheme != "https" || origin.Host == "" || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return nil, errors.New("invalid update origin")
	}
	target, err := url.Parse(fetcher.origin + path)
	if err != nil || target.Scheme != origin.Scheme || target.Host != origin.Host || target.User != nil {
		return nil, errors.New("update target escaped the fixed origin")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/octet-stream")
	request.Header.Set("User-Agent", "CelikPanel-Agent-SystemUpdate/1")
	response, err := fetcher.client.Do(request)
	if err != nil {
		return nil, systemUpdateFetchFailure(systemUpdateTransportReason(err), err)
	}
	defer response.Body.Close()
	if response.Request == nil || response.Request.URL == nil || response.Request.URL.Scheme != origin.Scheme || response.Request.URL.Host != origin.Host {
		return nil, errors.New("update response escaped the fixed origin")
	}
	serverError := transport.SystemUpdateCheckReasonServerError
	if response.StatusCode != http.StatusOK {
		return nil, systemUpdateFetchFailure(serverError, fmt.Errorf("update origin returned HTTP %d", response.StatusCode))
	}
	if response.ContentLength > maximum {
		return nil, systemUpdateFetchFailure(serverError, errors.New("update response exceeds its size limit"))
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, maximum+1))
	if err != nil {
		// The answer stopped arriving: the connection broke or timed out.
		return nil, systemUpdateFetchFailure(transport.SystemUpdateCheckReasonUnreachable, err)
	}
	if int64(len(raw)) > maximum {
		return nil, systemUpdateFetchFailure(serverError, errors.New("update response exceeds its size limit"))
	}
	return raw, nil
}
