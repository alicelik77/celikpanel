package support

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The pages, the styles, the scripts and the fonts are inside the program. Every page is written by
// html/template, which escapes what a visitor typed; no page has a script or a style inside it, and
// nothing is loaded from anywhere else (publicHeaders).

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed assets
var assetFiles embed.FS

// mailer hands one message to the mail server.
type mailer interface {
	Send(from, to string, msg []byte) error
}

// Server is the whole program behind the listener.
type Server struct {
	cfg    Config
	texts  texts
	pages  map[string]*template.Template // by language
	assets map[string]asset
	mail   mailer
	events *eventLog
	now    func() time.Time
	store  *store
	desk   *desk

	accepting sync.Mutex // one report at a time from its limits to the disk
	perAddr   *limiter   // every accepted report
	listed    *limiter   // those for the list
	held      *limiter   // suspicious ones: a flood of these never closes the form for the others
	messages  *limiter
	pictures  *limiter
	used      map[string]usedTicket // by the hash of the ticket's nonce

	reading  chan struct{} // forms being read at one time
	decoding chan struct{} // the one picture being decoded
	wake     chan struct{} // the mail worker has something to do
	noticeAt time.Time     // no notice about suspicious reports before this time (after a failed one)
	swept    time.Time     // the last deletion of old reports
}

type asset struct {
	data []byte
	kind string
	mark string
}

var assetKinds = map[string]string{
	".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".svg": "image/svg+xml",
	".woff2": "font/woff2", ".txt": "text/plain; charset=utf-8",
}

func newServer(cfg Config, m mailer, events *eventLog) (*Server, error) {
	all, err := loadTexts()
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg: cfg, texts: all, mail: m, events: events, now: time.Now, assets: map[string]asset{}, pages: map[string]*template.Template{},
		perAddr: newLimiter(cfg.PerAddressPerHour, time.Hour),
		listed: newLimiter(cfg.TotalPerHour+1, time.Hour,
			&window{max: cfg.TotalPerHour, span: time.Hour}, &window{max: cfg.TotalPerDay, span: 24 * time.Hour}),
		held: newLimiter(cfg.HeldPerAddress, time.Hour,
			&window{max: cfg.HeldPerHour, span: time.Hour}, &window{max: cfg.HeldPerDay, span: 24 * time.Hour}),
		messages: newLimiter(cfg.MessagesPerHour, time.Hour, &window{max: 20 * cfg.MessagesPerHour, span: time.Hour}),
		pictures: newLimiter(cfg.PicturesPerHour, time.Hour, &window{max: cfg.PicturesPerHourAll, span: time.Hour}),
		used:     map[string]usedTicket{},
		reading:  make(chan struct{}, 4),
		decoding: make(chan struct{}, 1),
		wake:     make(chan struct{}, 1),
	}
	err = fs.WalkDir(assetFiles, "assets", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := assetFiles.ReadFile(name)
		sum := sha256.Sum256(data)
		s.assets["/"+name] = asset{data: data, kind: assetKinds[path.Ext(name)], mark: hex.EncodeToString(sum[:6])}
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, lang := range languages {
		t, err := template.New("pages").Funcs(s.funcs(lang)).ParseFS(templateFiles, "templates/*.html")
		if err != nil {
			return nil, err
		}
		s.pages[lang] = t
	}
	s.store = newStore(cfg.DataDir, cfg.DataLimit, cfg.HeldDataLimit, func() time.Time { return s.now() })
	s.desk = newDesk(s)
	return s, nil
}

func (s *Server) funcs(lang string) template.FuncMap {
	return template.FuncMap{
		"t":       func(key string, pairs ...string) string { return s.texts.get(lang, key, pairs...) },
		"lang":    func() string { return lang },
		"other":   func() string { return map[string]string{"en": "tr", "tr": "en"}[lang] },
		"home":    s.cfg.homePath,
		"status":  s.cfg.statusPath,
		"privacy": s.cfg.privacyPath,
		"at":      s.at,
		// asset names a file with its content's mark, so that a new program is never seen with old styles.
		"asset": func(name string) string { return s.at("/assets/") + name + "?v=" + s.assets["/assets/"+name].mark },
		"when": func(at time.Time) string {
			if lang == "tr" {
				return at.UTC().Format("02.01.2006 15:04") + " UTC"
			}
			return at.UTC().Format("2006-01-02 15:04") + " UTC"
		},
		"num":  strconv.Itoa,
		"dict": dict,
	}
}

func dict(pairs ...any) map[string]any {
	out := map[string]any{}
	for i := 0; i+1 < len(pairs); i += 2 {
		out[pairs[i].(string)] = pairs[i+1]
	}
	return out
}

// The program answers under two addresses of a site and nowhere else: BaseEN holds the English pages and
// everything both languages share, BaseTR the Turkish pages (config.go).
func (c Config) base(lang string) string {
	if lang == "tr" {
		return c.BaseTR
	}
	return c.BaseEN
}

func (c Config) homePath(lang string) string   { return c.base(lang) + "/" }
func (c Config) statusPath(lang string) string { return c.base(lang) + "/status" }
func (c Config) privacyPath(lang string) string {
	return c.base(lang) + map[string]string{"en": "/privacy", "tr": "/gizlilik"}[lang]
}

// at is the address of something both languages share.
func (s *Server) at(path string) string { return s.cfg.BaseEN + path }

// place says to which of the two addresses a path belongs and what is left of it. Of two that fit, the
// longer one is meant: at the root of a site, /tr/ is the Turkish form.
func (c Config) place(path string) (lang, rest string, ok bool) {
	for _, l := range languages {
		if b := c.base(l); strings.HasPrefix(path, b+"/") && (!ok || len(b) > len(c.base(lang))) {
			lang, rest, ok = l, path[len(b):], true
		}
	}
	return lang, rest, ok
}

// show writes a page. It is made whole first: an error never leaves half a page.
func (s *Server) show(w http.ResponseWriter, status int, lang, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Page"] = name
	if data["Switch"] == nil { // the same page in the other language
		other := map[string]string{"en": "tr", "tr": "en"}[lang]
		switch key, _ := data["Key"].(string); {
		case name == "privacy":
			data["Switch"] = s.cfg.privacyPath(other)
		case key != "":
			data["Switch"] = s.cfg.statusPath(other) + "#" + key
		case name == "lookup" || name == "deleted":
			data["Switch"] = s.cfg.statusPath(other)
		default:
			data["Switch"] = s.cfg.homePath(other)
		}
	}
	var buf bytes.Buffer
	if err := s.pages[lang].ExecuteTemplate(&buf, name, data); err != nil {
		s.events.count("page_error:" + name)
		http.Error(w, "The page could not be made. Please try again later.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", lang)
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

// start opens the data folder and says in the log what works and what is missing.
func (s *Server) start() {
	word := func(ok bool, yes, no string) string {
		if ok {
			return yes
		}
		return no
	}
	s.events.line("outcome=ready data=" + word(s.openStore(), "ok", "not_writable") + " mail=" + word(s.cfg.mailOK(), "ok", "off") +
		" notices=" + word(s.cfg.noticesOK(), "ok", "off") + " desk=" + word(len(s.cfg.DeskProblems) == 0, "ok", "off"))
	for _, list := range [][]string{s.cfg.MailProblems, s.cfg.NoticeProblems, s.cfg.DeskProblems, s.cfg.OtherProblems} {
		for _, p := range list {
			s.events.line("outcome=setting " + p)
		}
	}
}

// openStore opens the data folder and takes from the stored reports what a restart would forget: the
// day's totals and the used tickets.
func (s *Server) openStore() bool {
	s.accepting.Lock()
	defer s.accepting.Unlock()
	if s.store.ready() {
		return true
	}
	if s.store.open() != nil {
		return false
	}
	now := s.now()
	for _, held := range []bool{false, true} {
		list := s.store.list(held)
		s.desk.seedReplies(list)
		for i := len(list) - 1; i >= 0; i-- {
			e := list[i]
			if e.Received.Before(now.Add(-24 * time.Hour)) {
				continue
			}
			if held {
				s.held.seed(e.Received)
			} else {
				s.listed.seed(e.Received)
			}
			if e.Ticket != "" {
				s.used[e.Ticket] = usedTicket{number: e.Number, print: e.Print, at: e.Received}
			}
		}
	}
	s.desk.seedTries(s.store.getNotice().Tries)
	if n := len(s.store.damagedReports()); n > 0 {
		s.events.line("outcome=damaged_records count=" + strconv.Itoa(n))
	}
	return true
}

func (s *Server) routes() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang, p, ok := s.cfg.place(r.URL.Path)
		switch {
		case !ok:
			s.publicHeaders(w, "same-origin")
			http.Error(w, "not found", http.StatusNotFound)
			return
		case r.URL.Path == s.cfg.BaseTR: // inside the English pages, as "/tr" is at the root of a site
			s.publicHeaders(w, "same-origin")
			http.Redirect(w, r, s.cfg.homePath("tr"), http.StatusMovedPermanently)
			return
		}
		shared := lang == "en"
		switch {
		case shared && (p == "/desk" || strings.HasPrefix(p, "/desk/")):
			s.desk.ServeHTTP(w, r)
			return
		case shared && p == "/report":
			s.handleReport(w, r)
			return
		case shared && p == "/ticket":
			s.handleTicket(w, r)
			return
		case p == "/status":
			s.handleStatus(w, r, lang)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			s.publicHeaders(w, "same-origin")
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if shared && strings.HasPrefix(p, "/assets/") {
			s.handleAsset(w, r, p)
			return
		}
		s.publicHeaders(w, "same-origin")
		switch {
		case p == "/":
			s.handleForm(w, r, lang)
		case s.cfg.base(lang)+p == s.cfg.privacyPath(lang):
			s.show(w, http.StatusOK, lang, "privacy", map[string]any{
				"Closed": s.texts.span(lang, s.cfg.KeepClosedDays), "Held": s.texts.span(lang, s.cfg.KeepHeldDays)})
		case shared && p == "/health":
			// "ok" whatever the settings are: a missing one closes its own part and is named on the desk.
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "ok\n")
		case shared && p == "/status/picture":
			s.handleStatusPicture(w, r)
		case p == "/robots.txt" && s.cfg.base(lang) == "": // elsewhere it is the site's own file
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, "User-agent: *\nDisallow: "+s.at("/desk")+"\nDisallow: "+s.cfg.statusPath("en")+
				"\nDisallow: "+s.cfg.statusPath("tr")+"\n")
		default:
			s.show(w, http.StatusNotFound, lang, "missing", nil)
		}
	})
}

func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request, name string) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	a, ok := s.assets[name]
	if !ok {
		h.Set("Cache-Control", "no-store")
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("Content-Type", a.kind)
	h.Set("Content-Length", strconv.Itoa(len(a.data)))
	if r.URL.Query().Get("v") == a.mark {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=3600")
	}
	_, _ = w.Write(a.data)
}

// publicHeaders are the headers of every page and answer. referrer is "no-referrer" where the address or
// the page belongs to one report.
func (s *Server) publicHeaders(w http.ResponseWriter, referrer string) {
	commonHeaders(w.Header())
	w.Header().Set("Referrer-Policy", referrer)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; "+
		"img-src 'self'; connect-src 'self'; worker-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
}

func commonHeaders(h http.Header) {
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

// sendPicture writes a stored picture: the type is one of two fixed words, never what a visitor said, and
// opened on its own it is a document that can do nothing.
func sendPicture(w http.ResponseWriter, p picture, data []byte) {
	h := w.Header()
	commonHeaders(h)
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox; frame-ancestors 'none'")
	h.Set("Content-Disposition", "inline")
	h.Set("Content-Type", p.Type)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func loopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// ownOrigin: the request comes from one of this site's own pages. Browsers send Origin with every form
// and fetch; where it is missing or "null", what the browser says of the request's origin is used, else
// the Referer.
func ownOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "null" {
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
			return site == "same-origin"
		}
		origin = r.Header.Get("Referer")
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || !strings.EqualFold(u.Host, r.Host) {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && loopbackHost(u.Host)
}
