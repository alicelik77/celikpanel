// Command membership is the member service of celikpanel.net (internal/membership): the
// account pages and the panels' activation and refresh, at /account/. It stands behind the
// web server of its own machine and needs nothing of CelikPanel's to run.
//
//	membership serve -private DIR [-behind-web-server] [-create-tables]
//	                 [-database-is-authority] [-listen 127.0.0.1:PORT | -listen unix:/PATH]
//	membership site -private DIR [the same, but -listen]
//	membership public-key -private DIR
//
// site is what celikpanel.net runs: this service and the support form behind one port, each in a
// process of its own (site.go).
//
// serve listens on HOST and PORT from the environment, or on -listen; on the loopback only.
// -private names the folder with signing.key and the session files. -behind-web-server
// takes the visitor's address from the end of X-Forwarded-For, which the web server of this
// machine writes (internal/membership/address.go); without it the address is the TCP peer.
// -create-tables makes the tables, once, in a database that is completely empty; without
// it an empty database is answered 503 and stays empty.
//
// The database is named by PGHOST, PGPORT, PGDATABASE, PGUSER and PGPASSWORD, the site by
// SITE_ORIGIN, the sending mailbox by SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD
// and MAIL_SENDER.
//
// The service refuses to start with a signing key whose public half is not the pinned
// production key (internal/licensing.PublicKeyHex); only a test names a throwaway key with
// -test-signing-public-key. It never creates or writes a key.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
)

func main() {
	restrictUmask()
	code := 2
	switch {
	case len(os.Args) > 1 && os.Args[1] == "serve":
		code = runServe(os.Args[2:])
	case len(os.Args) > 1 && os.Args[1] == "site":
		code = runSite(os.Args[2:])
	case len(os.Args) > 1 && os.Args[1] == "form": // started by site alone
		code = runForm(os.Args[2:])
	case len(os.Args) > 1 && os.Args[1] == "public-key":
		code = runPublicKey(os.Args[2:])
	default:
		logLine("usage: membership serve|site -private DIR [-behind-web-server] [-create-tables] [-database-is-authority] [-listen 127.0.0.1:PORT] | public-key -private DIR")
	}
	os.Exit(code)
}

func logLine(line string) { fmt.Fprintln(os.Stderr, line) }

func parseTestKey(value string) (ed25519.PublicKey, error) {
	if value == "" {
		return nil, nil
	}
	key, err := hex.DecodeString(value)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("the test signing public key must be 64 hex characters")
	}
	if ed25519.PublicKey(key).Equal(membership.ProductionPublicKey()) {
		return nil, errors.New("the test signing public key names the production key")
	}
	return key, nil
}

// listenAddress is -listen, or the HOST and PORT the environment gives. Loopback only.
func listenAddress(flagValue string) (string, error) {
	address := flagValue
	if path, ok := strings.CutPrefix(address, "unix:"); ok {
		if !filepath.IsAbs(path) {
			return "", errors.New("name the socket by its absolute path: -listen unix:/PATH")
		}
		return address, nil
	}
	if address == "" {
		host := os.Getenv("HOST")
		if host == "" {
			host = "127.0.0.1"
		}
		address = net.JoinHostPort(host, os.Getenv("PORT"))
	}
	host, port, err := net.SplitHostPort(address)
	if ip := net.ParseIP(host); err != nil || port == "" || ip == nil || !ip.IsLoopback() {
		return "", errors.New("give a loopback address: PORT in the environment, or -listen 127.0.0.1:PORT")
	}
	return address, nil
}

type serveFlags struct {
	private, listen, testHex, testMail *string
	proxied, create, authority         *bool
}

func addServeFlags(flags *flag.FlagSet) serveFlags {
	return serveFlags{
		private:   flags.String("private", "", "the folder with signing.key and the sessions (absolute)"),
		listen:    flags.String("listen", "", "loopback address to listen on, or unix:/PATH for a socket file (default: HOST and PORT)"),
		proxied:   flags.Bool("behind-web-server", false, "the visitor's address is the last value of X-Forwarded-For, written by this machine's web server"),
		create:    flags.Bool("create-tables", false, "make the tables in a completely empty database"),
		authority: flags.Bool("database-is-authority", false, "reject a panel whose licence this database does not know (after a deliberate restore)"),
		testHex:   flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)"),
		testMail:  flags.String("test-mail-dir", "", "write mails to this folder; only while SITE_ORIGIN is http://127.0.0.1:PORT (tests)"),
	}
}

func runServe(args []string) int {
	fail := func(code int, err error) int { logLine("membership serve: " + err.Error()); return code }
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	options := addServeFlags(flags)
	if flags.Parse(args) != nil || flags.NArg() != 0 {
		return 2
	}
	testKey, err := parseTestKey(*options.testHex)
	if err != nil {
		return fail(2, err)
	}
	address, err := listenAddress(*options.listen)
	if err != nil {
		return fail(2, err)
	}
	if !filepath.IsAbs(*options.private) {
		return fail(2, errors.New("name the private folder by its absolute path: -private DIR"))
	}
	// Each password check takes 19 MB for a moment. Without a limit Go keeps much of what many checks at
	// once have used, and a flood of sign-ins beside a flood of pictures came near the panel's 512 MB.
	debug.SetMemoryLimit(180 << 20)
	config, err := membership.LoadConfig(*options.private, os.Getenv)
	if err != nil {
		return fail(1, err)
	}
	if err := membership.CheckSigningKey(config.SigningKey, testKey); err != nil {
		return fail(1, err)
	}
	config.TestMailDir = *options.testMail
	sessions := filepath.Join(*options.private, "sessions")
	if err := os.Mkdir(sessions, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fail(1, errors.New("the sessions folder cannot be made in the private folder"))
	}
	db, err := membership.OpenDatabase()
	if err != nil {
		return fail(1, err)
	}
	defer db.Close()
	service, err := membership.New(db, config.SigningKey, membership.MailSender(config, logLine), nil)
	if err != nil {
		return fail(1, err)
	}
	service.SetDatabaseIsAuthority(*options.authority)
	if *options.create {
		switch created, err := membership.CreateTables(db); {
		case errors.Is(err, membership.ErrOtherTables):
			return fail(1, err)
		case err != nil:
			logLine("membership serve: the tables could not be checked or made; the database does not answer yet, or refuses this user")
		case created:
			logLine("membership serve: the tables were made in the empty database")
		}
	}
	// A database that does not answer yet does not stop the start: requests are answered 503
	// until it does, and after a restart of the machine nobody has to start this by hand.
	if err := service.Ready(); err != nil {
		logLine(err.Error() + "; every request is answered 503 until it is")
	}
	if config.SMTP == nil {
		logLine("membership serve: no SMTP settings; nobody can register or reset a password")
	}
	network := "tcp"
	if path, ok := strings.CutPrefix(address, "unix:"); ok {
		network, address = "unix", path
		if !*options.proxied {
			return fail(2, errors.New("a socket file has no visitor address of its own: add -behind-web-server"))
		}
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
			_ = os.Remove(path) // left by an earlier run
		}
	}
	remote := membership.PeerAddress
	if *options.proxied {
		remote = membership.ForwardedAddress
		if network == "unix" {
			remote = membership.SocketAddress
		}
	}
	mux := http.NewServeMux()
	handler := &membership.Handler{Config: config, Service: service, Sessions: sessions, RemoteAddr: remote, Log: logLine}
	mux.Handle("/account/{$}", handler)
	mux.Handle("/account/index.php", handler)
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10}
	listener, err := net.Listen(network, address)
	if err != nil {
		return fail(1, err)
	}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	delivered := make(chan struct{})
	go func() { service.DeliverMail(stop, logLine); close(delivered) }()
	finished := make(chan struct{})
	go func() {
		<-stop.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx) // requests in flight end; a new one is refused
		close(finished)
	}()
	logLine("membership serve: the signing key is the expected one; listening on " + listener.Addr().String())
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return fail(1, err)
	}
	<-finished
	<-delivered
	return 0
}

func runPublicKey(args []string) int {
	fail := func(code int, err error) int { logLine("membership public-key: " + err.Error()); return code }
	flags := flag.NewFlagSet("public-key", flag.ContinueOnError)
	private := flags.String("private", "", "the folder with signing.key (absolute)")
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	if flags.Parse(args) != nil || flags.NArg() != 0 {
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		return fail(2, err)
	}
	if !filepath.IsAbs(*private) {
		return fail(2, errors.New("name the private folder by its absolute path: -private DIR"))
	}
	secret, err := membership.ReadSigningKey(*private)
	if err != nil {
		return fail(1, err)
	}
	public, err := membership.PublicHalf(secret)
	if err != nil {
		return fail(1, err)
	}
	fmt.Println("license_public_key=" + hex.EncodeToString(public))
	if err := membership.CheckSigningKey(secret, testKey); err != nil {
		return fail(1, err)
	}
	return 0
}
