package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/secrets"
)

// The updater runs this closed mode as the panel account after the candidate's
// database is published and before completion.pending exists. It walks the
// normal start up to, but excluding, binding the listener and dialing the
// Agent. It never creates, migrates, repairs or seeds anything: where the
// normal start would create a file, the check either reports "would create"
// (SQLite sidecars, demo accounts) or fails (state an installed panel has
// already created on its first start). One product-authored line explains a
// failure; no path, key material or raw library error is printed.
//
// Güncelleyici bu kapalı kipi panel hesabıyla, aday veritabanı yayımlandıktan
// sonra ve completion.pending oluşmadan önce çalıştırır. Olağan açılışı
// dinleyiciyi bağlamadan ve Agent'a bağlanmadan önceki adıma kadar izler;
// hiçbir şey oluşturmaz, taşımaz, onarmaz. Hata tek, ürünün yazdığı bir satırdır.
const startupReadinessFlag = "--check-startup-readiness"

// detail, when set, is one closed "token: fixed sentence" pair naming which
// part refused; it is printed on its own line after the reason line, so the
// reason line older readers parse is unchanged.
// detail, ayrı satırda hangi bölümün reddettiğini kapalı bir değerle söyler.
type startupReadinessFailure struct{ code, text, detail string }

const startupReadinessDetailPrefix = "panel startup check detail: "

func (failure *startupReadinessFailure) Error() string {
	return "panel startup check failed: " + failure.code + ": " + failure.text
}

func startupFail(code, text string) error {
	return &startupReadinessFailure{code: code, text: text}
}

var errStartupWouldCreateTLS = errors.New("startup readiness: the normal start would create a TLS pair")

type startupReadinessReport struct {
	listen      string
	scheme      string
	pins        []string
	wouldCreate []string
	// databaseRereads counts the read-only database reads that were taken
	// again because the database changed while it was being read.
	databaseRereads int
}

// Test seams only; production always uses defaultStartupReadinessDeps.
type startupReadinessDeps struct {
	database func(path string) (rereads int, err error)
	license  func(file string) error
}

func defaultStartupReadinessDeps() startupReadinessDeps {
	return startupReadinessDeps{
		database: checkStartupDatabaseReadOnly,
		license: func(file string) error {
			_, err := newServerLicense(file)
			return err
		},
	}
}

// runStartupReadinessEntry handles the mode before ordinary flag parsing, so
// no other panel mode or runtime flag can be combined with it.
func runStartupReadinessEntry(args []string, stdout, stderr io.Writer) (bool, int) {
	present := false
	for _, argument := range args {
		if argument == startupReadinessFlag || strings.HasPrefix(argument, startupReadinessFlag+"=") {
			present = true
		}
	}
	if !present {
		return false, 0
	}
	if len(args) != 1 || args[0] != startupReadinessFlag {
		fmt.Fprintln(stderr, startupFail("usage", "the startup readiness check accepts no other argument").Error())
		return true, 2
	}
	report, err := checkStartupReadiness(defaultStartupReadinessDeps())
	if err != nil {
		var failure *startupReadinessFailure
		if !errors.As(err, &failure) {
			failure = &startupReadinessFailure{code: "unclassified", text: "the startup readiness check stopped for an unclassified reason"}
		}
		fmt.Fprintln(stderr, failure.Error())
		if failure.detail != "" {
			fmt.Fprintln(stderr, startupReadinessDetailPrefix+failure.detail)
		}
		return true, 1
	}
	writeStartupReadinessReport(stdout, report)
	return true, 0
}

func writeStartupReadinessReport(w io.Writer, report startupReadinessReport) {
	fmt.Fprintf(w, "listen=%s\nscheme=%s\n", report.listen, report.scheme)
	for _, pin := range report.pins {
		fmt.Fprintf(w, "pin=%s\n", pin)
	}
	for _, item := range report.wouldCreate {
		fmt.Fprintf(w, "would_create=%s\n", item)
	}
	if report.databaseRereads > 0 {
		fmt.Fprintf(w, "database_rereads=%d\n", report.databaseRereads)
	}
	fmt.Fprintln(w, "ready")
}

// checkStartupReadiness follows the order of main(): data directory, database
// and users, secret key, license configuration, TLS and cookie posture, the
// served certificate pair, the listen address and the built interface.
func checkStartupReadiness(deps startupReadinessDeps) (startupReadinessReport, error) {
	var report startupReadinessReport
	info, err := os.Stat(dataDir())
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.IsDir()) {
		// Installed hosts always have the systemd StateDirectory. An empty new
		// directory would hold no database, key or TLS identity.
		return report, startupFail("data_directory_missing", "the panel data directory is missing or is not a directory")
	}
	if err != nil {
		return report, startupFail("data_directory_unreadable", "the panel data directory cannot be read by the panel account")
	}

	database := databaseFile()
	info, err = os.Lstat(database)
	if errors.Is(err, os.ErrNotExist) {
		// The normal start would create an empty database and then refuse to
		// run without a user; on an installed host that is never an update result.
		return report, startupFail("database_missing", "the panel database is missing; the normal start would create an empty one")
	}
	if err != nil || !info.Mode().IsRegular() {
		return report, startupFail("database_unverified", "the panel database is not a readable regular file")
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Lstat(database + suffix); errors.Is(err, os.ErrNotExist) {
			// Every normal SQLite open creates these; they are not required
			// beforehand and publication deliberately leaves them absent.
			report.wouldCreate = append(report.wouldCreate, "sqlite"+suffix)
		}
	}
	if deps.database == nil {
		return report, startupFail("database_unverified", "the panel database check is unavailable")
	}
	rereads, err := deps.database(database)
	report.databaseRereads = rereads
	if err != nil {
		var failure *startupReadinessFailure
		if errors.As(err, &failure) {
			return report, failure
		}
		return report, startupFail("database_unverified", "the panel database does not match this release's schema, migration history and idle operation queue")
	}

	if _, err := secrets.Load(filepath.Join(dataDir(), "secret.key")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// An installed panel created this key on its first start. A new key
			// would silently orphan every credential sealed with the old one.
			return report, startupFail("secret_key_missing", "the panel secret key is missing; the normal start would create a new key and sealed credentials would become unreadable")
		}
		return report, startupFail("secret_key_invalid", "the panel secret key cannot be read or has the wrong size")
	}

	if deps.license == nil || deps.license(filepath.Join(dataDir(), "license.json")) != nil {
		// Only the configuration the start needs is checked. License state
		// (missing, expired, unverifiable) never stops the panel from starting.
		return report, startupFail("license_configuration_failed", "the license verification configuration cannot be loaded (machine identity or verification key)")
	}
	if os.Getenv("CELIKPANEL_PANEL_DEMO_FLAG") == "--demo" {
		report.wouldCreate = append(report.wouldCreate, "demo-accounts")
	}

	enabled, certPath, keyPath, err := tlsSettingsWith(func(string, string) error { return errStartupWouldCreateTLS })
	if errors.Is(err, errStartupWouldCreateTLS) {
		// The self-signed pair is created on an installed panel's first start;
		// a new one would change the identity owners and browsers already know.
		return report, startupFail("tls_pair_missing", "the panel TLS certificate pair is missing; the normal start would create a new self-signed certificate")
	}
	if err != nil {
		return report, startupFail("tls_settings_invalid", "the panel TLS settings are incomplete or the managed certificate link is invalid")
	}
	if !enabled && os.Getenv("CELIKPANEL_PANEL_INSECURE_COOKIES_FLAG") != "--insecure-cookies" {
		return report, startupFail("tls_required", "the panel would serve plain HTTP with secure cookies, which the normal start refuses")
	}
	server := &http.Server{}
	tlsOn, err := configurePanelHTTPTLS(server, certPath, keyPath)
	if err != nil {
		return report, startupFail("tls_pair_invalid", "the panel TLS certificate and private key cannot be loaded as a matching pair")
	}
	report.scheme = "http"
	if tlsOn {
		report.scheme = "https"
		report.pins, err = servedPanelPublicKeyPins(server.TLSConfig)
		if err != nil {
			return report, startupFail("tls_pair_invalid", "the panel TLS certificate cannot be parsed")
		}
	}

	report.listen = listenAddr()
	if !validStartupListenAddress(report.listen) {
		return report, startupFail("listen_address_invalid", "the panel listen address is not a valid host and port")
	}

	index, err := os.Open(filepath.Join(webDir(), "index.html"))
	if err != nil {
		return report, startupFail("web_index_missing", "the web interface index.html is missing or unreadable; the panel would serve no interface")
	}
	indexInfo, err := index.Stat()
	index.Close()
	if err != nil || !indexInfo.Mode().IsRegular() {
		return report, startupFail("web_index_missing", "the web interface index.html is missing or unreadable; the panel would serve no interface")
	}
	return report, nil
}

// startupListenHostPattern is install.sh's valid_panel_listen host grammar for
// an unbracketed host: a name or an IPv4 literal.
var startupListenHostPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// validStartupListenAddress accepts what installed panels are configured with
// and the real start's net.Listen binds: install.sh's grammar (an empty host,
// a name or IPv4 literal, or a bracketed IPv6 literal, and a decimal port of at
// most five digits, leading zeros allowed, in 1..65535). A name is not resolved
// here: the running previous release already listens on the same value, a
// resolver outage must not turn into a rollback, and a name that no longer
// resolves at the real start is caught by the updater's post-start proof.
// Kurulumun dilbilgisini kabul eder; ad çözümlemesi yapılmaz, çünkü önceki
// sürüm aynı değerle dinliyor ve gerçek açılıştan sonraki kanıt bunu yakalar.
func validStartupListenAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil || len(port) < 1 || len(port) > 5 {
		return false
	}
	for _, digit := range port {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return false
	}
	if strings.HasPrefix(address, "[") {
		return strings.Contains(host, ":") && net.ParseIP(host) != nil
	}
	return host == "" || startupListenHostPattern.MatchString(host)
}

// servedPanelPublicKeyPins returns the SubjectPublicKeyInfo SHA-256 pins of
// every leaf the configured listener can present: the default certificate
// (served without SNI, e.g. to a loopback IP) and the SNI pair when they differ.
// These are public values; the updater pins its loopback probe to them.
func servedPanelPublicKeyPins(config *tls.Config) ([]string, error) {
	if config == nil || len(config.Certificates) == 0 {
		return nil, errors.New("panel TLS configuration has no certificate")
	}
	served := []tls.Certificate{config.Certificates[0]}
	if config.GetCertificate != nil {
		named, err := config.GetCertificate(&tls.ClientHelloInfo{ServerName: "panel.invalid"})
		if err != nil || named == nil {
			return nil, errors.New("panel TLS configuration has no named certificate")
		}
		served = append(served, *named)
	}
	pins := make([]string, 0, len(served))
	seen := map[string]bool{}
	for _, certificate := range served {
		if len(certificate.Certificate) == 0 {
			return nil, errors.New("panel TLS certificate chain is empty")
		}
		leaf, err := x509.ParseCertificate(certificate.Certificate[0])
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
		pin := "sha256//" + base64.StdEncoding.EncodeToString(digest[:])
		if !seen[pin] {
			seen[pin] = true
			pins = append(pins, pin)
		}
	}
	return pins, nil
}

// A read that saw the database change while it was being read (the typed
// concurrent-write refusal, nothing else) is taken again, each time as a
// complete new proof, at most this many times in all and this far apart. The
// panel is stopped here; alpha.171 pre-candidate, Ubuntu 26.04: one of three
// updates was rolled back by this check with an empty detail. Every other
// refusal is final on the first read, and a database that keeps changing is
// still refused after the last read.
// Okunurken değişen veritabanı en çok bu kadar kez, her seferinde baştan
// okunur; başka her ret ilk okumada kesindir.
var (
	startupDatabaseReadAttempts = 3
	startupDatabaseReadDelay    = 2 * time.Second
	startupDatabaseReadSleep    = time.Sleep
	// Test seam only; production always uses the pinned private-copy proof.
	startupDatabaseProof = checkWALAwareServiceOperationsIdleWith
)

// checkStartupDatabaseReadOnly never opens the canonical database or its
// sidecars through SQLite. It reuses the pinned private WAL-aware copy that the
// updater's idle and independent completion checks already trust (created
// under the fixed /tmp workspace and removed before return), then requires the
// exact embedded schema and migration history, an idle queue and a user.
func checkStartupDatabaseReadOnly(databasePath string) (int, error) {
	var (
		err     error
		users   int
		rereads int
	)
	for attempt := 1; ; attempt++ {
		users = -1
		err = startupDatabaseProof(databasePath, func(snapshotPath string) error {
			if err := checkCompletedUpdateDatabase(snapshotPath); err != nil {
				return err
			}
			count, err := countStartupUsers(snapshotPath)
			if err != nil {
				return refusePanelDatabasePart(panelDatabasePartUnreadable, err)
			}
			users = count
			return nil
		})
		if err == nil || !isConcurrentPanelDatabaseWrite(err) || attempt >= startupDatabaseReadAttempts {
			break
		}
		rereads++
		startupDatabaseReadSleep(startupDatabaseReadDelay)
	}
	if err != nil {
		return rereads, &startupReadinessFailure{
			code:   "database_unverified",
			text:   "the panel database does not match this release's schema, migration history and idle operation queue",
			detail: startupDatabaseRefusalDetail(err),
		}
	}
	if users < 1 {
		// The normal start exits when no user exists.
		return rereads, startupFail("no_users", "the panel database has no user account; the normal start refuses to run without one")
	}
	return rereads, nil
}

var startupOperationKindPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,47}$`)

// startupDatabaseRefusalDetail names the refusing part with a closed token and
// a fixed sentence: no path, host, identifier or library text. A time limit is
// named before the part it interrupted, because the part itself was not
// refused. Bölümü kapalı bir değer ve sabit bir cümleyle adlandırır.
func startupDatabaseRefusalDetail(err error) string {
	if isConcurrentPanelDatabaseWrite(err) {
		return fmt.Sprintf("database_changed_while_read: the database changed while it was being read, on each of %d read-only reads about %d seconds apart",
			startupDatabaseReadAttempts, int(startupDatabaseReadDelay/time.Second))
	}
	if strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		return "timed_out: a read-only database read did not finish within its time limit"
	}
	var refusal *panelDatabaseRefusal
	if errors.As(err, &refusal) {
		switch refusal.part {
		case panelDatabasePartSchema:
			return "schema: the database schema does not match this release"
		case panelDatabasePartMigrationHistory:
			return "migration_history: the database migration history does not match this release"
		case panelDatabasePartIntegrity:
			return "integrity: the database integrity check did not pass"
		case panelDatabasePartOperationActive:
			kind := refusal.kind
			if !startupOperationKindPattern.MatchString(kind) {
				kind = "unknown"
			}
			return "operation_active: a panel operation of kind " + kind + " is still queued or running"
		case panelDatabasePartUnreadable:
			return "unreadable: the database or its private read-only copy could not be read"
		}
	}
	return "unverified: the database files or their private read-only copy could not be verified (file identity, owner or mode, an unexpected SQLite file, or a copy error)"
}

func countStartupUsers(snapshotPath string) (int, error) {
	database, err := sql.Open("sqlite", sqliteSnapshotURI(snapshotPath, true))
	if err != nil {
		return 0, err
	}
	defer database.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var count int
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
