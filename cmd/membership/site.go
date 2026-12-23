package main

// membership site: one program for the hosting panel, two parts behind it. The panel runs one
// program for a site and gives it one port; this one takes the port and starts itself twice:
//
//	/account/                   the member service (serve), on a socket file
//	/support/ and /tr/destek/   the support form (package support), on another
//
// The parts are processes of their own because their risks differ. The form takes texts and
// pictures from anybody; the member service holds the licence signing key. The form's process can
// open neither the key nor the member service's data (confine_linux.go), knows no password but its
// own, and has a memory limit of its own. When one part ends, the other goes on and the ended one is
// started again.
//
// This process opens no visitor's data: it passes requests on and names the visitor's address.

import (
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
)

const (
	formPart = "form"

	formEN = "/support/"
	formTR = "/tr/destek/"

	// The form's own ends after which a new start would end the same way. Not 2: that is how Go ends a
	// program that ran out of memory or crashed, and such a form is started again.
	exitNotConfined = 3 // it could not be shut off from the member service's files
	exitSettings    = 4 // it cannot run with its settings

	partRequests = 128              // of one part at a time; more is answered 503
	stopWait     = 27 * time.Second // the panel's unit is ended hard 30 seconds after the stop
)

// part is one of the two processes.
type part struct {
	name    string
	args    []string
	env     []string
	socket  string
	proxy   *httputil.ReverseProxy
	running atomic.Int64 // requests
	// giveUp: exit codes after which a new start would end the same way.
	giveUp map[int]bool
	pauses []time.Duration // before the next start; the last one repeats
}

var formGivesUp = map[int]bool{exitNotConfined: true, exitSettings: true}

var restartPauses = []time.Duration{time.Second, 2 * time.Second, 5 * time.Second, 15 * time.Second, 30 * time.Second}

func newPart(name, socket string, args, env []string) *part {
	p := &part{name: name, socket: socket, args: args, env: env, pauses: restartPauses}
	p.proxy = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.Out.URL.Scheme, r.Out.URL.Host = "http", "part"
			r.Out.Host = r.In.Host
			// The one value the parts read; what the visitor sent is gone.
			r.Out.Header.Set("X-Forwarded-For", membership.ForwardedAddress(r.In))
		},
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
			},
			MaxIdleConnsPerHost: 16, IdleConnTimeout: 30 * time.Second, DisableCompression: true,
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { unavailable(w) },
	}
	if name == formPart {
		p.keepFrom(membership.SessionCookies)
	}
	return p
}

// keepFrom keeps these cookies from the part: both parts are one origin, so the browser sends the
// member's session to the form too. The part neither gets such a cookie nor can set one.
func (p *part) keepFrom(cookies []string) {
	drop := func(h http.Header, name, separator string) {
		lines := h.Values(name)
		h.Del(name)
		for _, line := range lines {
			var kept []string
			for _, piece := range strings.Split(line, separator) {
				if !slices.ContainsFunc(cookies, func(c string) bool { return strings.Contains(strings.ToLower(piece), strings.ToLower(c)) }) {
					kept = append(kept, piece)
				}
			}
			if left := strings.TrimSpace(strings.Join(kept, separator)); left != "" {
				h.Add(name, left)
			}
		}
	}
	rewrite := p.proxy.Rewrite
	p.proxy.Rewrite = func(r *httputil.ProxyRequest) {
		rewrite(r)
		drop(r.Out.Header, "Cookie", ";")
	}
	p.proxy.ModifyResponse = func(r *http.Response) error {
		drop(r.Header, "Set-Cookie", "\n") // a line is one cookie, and holds no line end
		return nil
	}
}

func unavailable(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = io.WriteString(w, "Bu bölüme şu anda ulaşılamıyor. Lütfen biraz sonra tekrar deneyin.\nThis part is not available at the moment. Please try again later.\n")
}

func (p *part) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if p.running.Add(1) > partRequests || membership.ForwardedAddress(r) == "" {
		p.running.Add(-1)
		unavailable(w)
		return
	}
	defer p.running.Add(-1)
	p.proxy.ServeHTTP(w, r)
}

// front sends a request to its part by its path alone; every other path is not here.
func front(member, form http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.Path; {
		case path == "/account/" || path == "/account/index.php":
			member.ServeHTTP(w, r)
		case strings.HasPrefix(path, formEN) || strings.HasPrefix(path, formTR):
			form.ServeHTTP(w, r)
		case path+"/" == formEN || path+"/" == formTR:
			to := path + "/"
			if r.URL.RawQuery != "" {
				to += "?" + r.URL.RawQuery
			}
			w.Header().Set("Location", to)
			w.WriteHeader(http.StatusMovedPermanently)
		default:
			http.NotFound(w, r)
		}
	})
}

// child is one run of a part's process.
type child struct {
	process *os.Process
	ended   chan struct{} // closed when it has ended; then state is set
	state   *os.ProcessState
	began   time.Time
}

// start starts the process once. Its log lines are this program's.
func (p *part) start(self string) (*child, error) {
	c := exec.Command(self, p.args...)
	c.Env, c.Stdout, c.Stderr = p.env, os.Stderr, os.Stderr
	if err := c.Start(); err != nil {
		return nil, err
	}
	run := &child{process: c.Process, ended: make(chan struct{}), began: time.Now()}
	go func() { _ = c.Wait(); run.state = c.ProcessState; close(run.ended) }()
	return run, nil
}

// stop asks the process to finish what it has begun, and ends it when it does not in time.
func (c *child) stop() {
	_ = c.process.Signal(syscall.SIGTERM)
	select {
	case <-c.ended:
	case <-time.After(stopWait):
		_ = c.process.Kill()
		<-c.ended
	}
}

// keep starts the process again whenever it ends, until ctx ends; then it stops it. run is the
// process that is there already, or nil.
func (p *part) keep(ctx context.Context, self string, run *child) {
	for failed := 0; ; failed++ {
		if run == nil {
			var err error
			if run, err = p.start(self); err != nil {
				logLine("membership site: the part " + p.name + " could not be started")
			}
		}
		if run != nil {
			select {
			case <-ctx.Done():
				run.stop()
				return
			case <-run.ended:
			}
			if ctx.Err() != nil {
				return
			}
			logLine("membership site: the part " + p.name + " ended: " + run.state.String())
			if p.giveUp[run.state.ExitCode()] {
				logLine("membership site: the part " + p.name + " stays closed until this program is started again")
				return
			}
			if time.Since(run.began) > time.Minute {
				failed = 0
			}
			run = nil
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(p.pauses[min(failed, len(p.pauses)-1)]):
		}
	}
}

// answers waits until the part's socket takes a connection; false when run ends first or takes too long.
func (p *part) answers(run *child, wait time.Duration) bool {
	for end := time.Now().Add(wait); time.Now().Before(end); {
		if conn, err := net.Dial("unix", p.socket); err == nil {
			_ = conn.Close()
			return true
		}
		select {
		case <-run.ended:
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
	return false
}

// pick is the environment a part gets: these names, as far as they are set.
func pick(names ...string) []string {
	var out []string
	for _, name := range names {
		if v, ok := os.LookupEnv(name); ok {
			out = append(out, name+"="+v)
		}
	}
	return out
}

func memberEnvironment() []string {
	return pick("PGHOST", "PGPORT", "PGDATABASE", "PGUSER", "PGPASSWORD", "PGSSLMODE", "PGSSLROOTCERT", "SITE_ORIGIN",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USERNAME", "SMTP_PASSWORD", "MAIL_SENDER", "HOME", "TZ")
}

// formEnvironment names the form's settings. It signs in to the same mail server with a mailbox of its
// own; the member service's mailbox is never lent to it.
func formEnvironment(socket, data string) []string {
	env := pick("SUPPORT_TO", "DESK_PASSWORD", "DESK_LANGUAGE", "KEEP_CLOSED_DAYS", "KEEP_SUSPICIOUS_DAYS", "DATA_LIMIT_MB",
		"REQUEST_LIMIT_KB", "TZ")
	env = append(env, "SUPPORT_SOCKET="+socket, "SUPPORT_PATH="+formEN, "SUPPORT_PATH_TR="+formTR, "DATA_DIR="+data,
		"SUPPORT_ADDRESS="+os.Getenv("SITE_ORIGIN"),
		"SMTP_USER="+os.Getenv("SUPPORT_SMTP_USER"), "SMTP_PASSWORD="+os.Getenv("SUPPORT_SMTP_PASSWORD"))
	if host := os.Getenv("SMTP_HOST"); host != "" {
		env = append(env, "SMTP_TLS_NAME="+host, "SMTP_ADDR="+net.JoinHostPort(host, mailPort(os.Getenv)))
	}
	return env
}

// mailPort is SMTP_PORT, or the member service's own default.
func mailPort(get func(string) string) string {
	if port := strings.TrimSpace(get("SMTP_PORT")); port != "" {
		return port
	}
	return "465"
}

func runSite(args []string) int {
	fail := func(code int, err error) int { logLine("membership site: " + err.Error()); return code }
	flags := flag.NewFlagSet("site", flag.ContinueOnError)
	options := addServeFlags(flags)
	if flags.Parse(args) != nil || flags.NArg() != 0 {
		return 2
	}
	address, err := listenAddress(*options.listen)
	if err != nil || strings.HasPrefix(address, "unix:") {
		return fail(2, errors.New("give a loopback address: PORT in the environment, or -listen 127.0.0.1:PORT"))
	}
	if !filepath.IsAbs(*options.private) {
		return fail(2, errors.New("name the private folder by its absolute path: -private DIR"))
	}
	self, err := os.Executable()
	if err != nil {
		return fail(1, errors.New("this program's own file was not found"))
	}
	data := filepath.Join(*options.private, "support")
	if err := os.Mkdir(data, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fail(1, errors.New("the form's folder cannot be made in the private folder"))
	}
	// Two folders with names nobody can guess, kept for as long as this process lives. What a hard end
	// leaves behind is an ordinary old folder, which the system's clean-up takes.
	var sockets [2]string
	for i := range sockets {
		folder, err := os.MkdirTemp("", "celikpanel-")
		if err != nil {
			return fail(1, errors.New("no folder for the sockets can be made"))
		}
		defer os.RemoveAll(folder)
		if err := holdFolder(folder); err != nil {
			return fail(1, errors.New("the folder for the sockets cannot be kept from the clean-up of old files"))
		}
		sockets[i] = filepath.Join(folder, "s")
	}
	member := newPart("member", sockets[0], append(append([]string{"serve"}, args...), "-listen=unix:"+sockets[0], "-behind-web-server"), memberEnvironment())
	form := newPart(formPart, sockets[1], []string{"form", "-private=" + *options.private}, formEnvironment(sockets[1], data))
	form.giveUp = formGivesUp

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	// The member service first: when it cannot start, this program ends, and the panel says so.
	run, err := member.start(self)
	if err != nil {
		return fail(1, errors.New("the member service could not be started"))
	}
	if !member.answers(run, 25*time.Second) {
		run.stop()
		return fail(1, errors.New("the member service did not start"))
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		run.stop()
		return fail(1, err)
	}
	var parts sync.WaitGroup
	parts.Go(func() { member.keep(stop, self, run) })
	parts.Go(func() { form.keep(stop, self, nil) })

	// The form's own times are longest: a message with pictures waits for its turn.
	server := &http.Server{Handler: front(member, form), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 75 * time.Second,
		WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 64 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	finished := make(chan struct{})
	go func() {
		<-stop.Done()
		ctx, cancel := context.WithTimeout(context.Background(), stopWait)
		defer cancel()
		_ = server.Shutdown(ctx)
		close(finished)
	}()
	logLine("membership site: listening on " + listener.Addr().String())
	err = server.Serve(listener)
	cancel() // whatever ended the server ends the parts
	<-finished
	parts.Wait()
	if !errors.Is(err, http.ErrServerClosed) {
		return fail(1, err)
	}
	return 0
}
