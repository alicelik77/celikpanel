package support

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The desk (/desk under BaseEN): where the operator reads and answers. Not linked from the public pages, never
// indexed, never cached, without a script. One password (DESK_PASSWORD) opens it.
//
// Every change is a POST from this site's own page with the session's token. Everything a visitor typed
// is hostile: the templates escape it, and nothing of it becomes a link or a header.

const (
	sessionCookie  = "__Secure-desk"
	knownCookie    = "__Secure-desk-known"
	languageCookie = "__Secure-desk-language"
	sessionLife    = 12 * time.Hour
	knownLife      = 90 * 24 * time.Hour
	maxSessions    = 50
	pageSize       = 100
	maxOwnText     = 6000 // our reply, our note

	// The password may be as short as seven characters, so guessing is held to 30 tries a day from
	// everybody together: a random one of seven letters stands for centuries.
	triesPerAddress = 5
	triesSpan       = 15 * time.Minute
	triesInHour     = 10
	triesInDay      = 30
)

type session struct {
	expires time.Time
	token   string // goes with every change
}

type desk struct {
	s        *Server
	mu       sync.Mutex
	sessions map[[32]byte]session // by the hash of the cookie's value
	perAddr  *limiter
	unknown  *limiter // tries from browsers that never signed in here; one key for all
	replies  window   // answers sent by e-mail
}

func newDesk(s *Server) *desk {
	return &desk{s: s, sessions: map[[32]byte]session{},
		perAddr: newLimiter(triesPerAddress, triesSpan),
		unknown: newLimiter(triesInDay+1, 24*time.Hour,
			&window{max: triesInHour, span: time.Hour}, &window{max: triesInDay, span: 24 * time.Hour}),
		replies: window{max: s.cfg.RepliesPerDay, span: 24 * time.Hour},
	}
}

func (d *desk) headers(h http.Header) {
	commonHeaders(h)
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; font-src 'self'; img-src 'self'; "+
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
}

func (d *desk) language(r *http.Request) string {
	if c, err := r.Cookie(languageCookie); err == nil && known(languages, c.Value) {
		return c.Value
	}
	return d.s.cfg.DeskLanguage
}

// call is one request to the desk.
type call struct {
	*desk
	w    http.ResponseWriter
	r    *http.Request
	lang string
	ses  session
}

func (c *call) t(key string, pairs ...string) string { return c.s.texts.get(c.lang, key, pairs...) }

func (d *desk) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.headers(w.Header())
	c := &call{desk: d, w: w, r: r, lang: d.language(r)}
	path := strings.TrimPrefix(r.URL.Path, d.s.cfg.BaseEN)
	if path == "/desk/" {
		http.Redirect(w, r, d.s.at("/desk"), http.StatusMovedPermanently)
		return
	}
	if len(d.s.cfg.DeskProblems) > 0 {
		c.show(http.StatusServiceUnavailable, "desk-message", map[string]any{"Title": c.t("desk.closed"), "Problems": c.settingWords(d.s.cfg.DeskProblems)})
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
	case http.MethodPost:
		if !ownOrigin(r) {
			d.s.events.count("desk_refused:origin")
			c.message(http.StatusForbidden, "desk.not_done", "desk.wrong_origin")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		if err := r.ParseForm(); err != nil {
			c.message(http.StatusBadRequest, "desk.not_done", "desk.bad_request")
			return
		}
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch path {
	case "/desk/signin":
		if r.Method == http.MethodPost {
			c.signIn()
			return
		}
		http.Redirect(w, r, d.s.at("/desk"), http.StatusSeeOther)
		return
	case "/desk/language":
		if to := r.URL.Query().Get("to"); known(languages, to) {
			http.SetCookie(w, c.s.deskCookie(languageCookie, to, 365*24*time.Hour))
		}
		http.Redirect(w, r, d.s.at("/desk"), http.StatusSeeOther)
		return
	}
	var ok bool
	if c.ses, ok = d.session(r); !ok {
		switch {
		case r.Method == http.MethodPost:
			c.message(http.StatusUnauthorized, "desk.not_done", "desk.session_over")
		case path != "/desk":
			http.Redirect(w, r, d.s.at("/desk"), http.StatusSeeOther)
		default:
			c.show(http.StatusOK, "desk-signin", nil)
		}
		return
	}
	if r.Method == http.MethodPost && subtle.ConstantTimeCompare([]byte(r.PostForm.Get("token")), []byte(c.ses.token)) != 1 {
		d.s.events.count("desk_refused:token")
		c.message(http.StatusForbidden, "desk.not_done", "desk.old_page")
		return
	}
	switch {
	case path == "/desk/signout" && r.Method == http.MethodPost:
		c.signOut()
	case path == "/desk" && r.Method != http.MethodPost:
		c.list()
	case path == "/desk/reports.csv" && r.Method != http.MethodPost:
		c.export()
	case strings.HasPrefix(path, "/desk/r/"):
		number, action, _ := strings.Cut(strings.TrimPrefix(path, "/desk/r/"), "/")
		c.report(number, action)
	default:
		c.gone()
	}
}

// ---------------------------------------------------------------- signing in

func randomToken() string {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	return b64.EncodeToString(raw)
}

func (s *Server) deskCookie(name, value string, life time.Duration) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: s.at("/desk"), Secure: true, HttpOnly: true,
		SameSite: http.SameSiteStrictMode, MaxAge: int(life / time.Second)}
	if life <= 0 {
		c.MaxAge = -1
	}
	return c
}

// signIn checks the password. Two limits hold back guessing: tries per address, and tries in all. The
// second could be used to keep the operator out, so it does not count for a browser that has signed in
// here before (knownCookie).
func (c *call) signIn() {
	now, client := c.s.now(), clientKey(c.r)
	refuse := func(wait time.Duration) {
		c.s.events.count("desk_refused:too_many")
		c.w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		c.show(http.StatusTooManyRequests, "desk-signin", map[string]any{"Error": c.t("desk.too_many", "minutes", strconv.Itoa(int(wait/time.Minute)+1))})
	}
	// A try is counted before the password is looked at and taken back when it was right: many tries at
	// the same moment cannot slip past the limits.
	if wait, _, ok := c.perAddr.take(client, now); !ok {
		refuse(wait)
		return
	}
	knownBrowser := c.known(now)
	if !knownBrowser {
		if wait, _, ok := c.unknown.take("all", now); !ok {
			c.perAddr.give(client, now)
			refuse(wait)
			return
		}
	}
	given, right := hashOf(c.r.PostForm.Get("password")), hashOf(c.s.cfg.DeskPassword)
	if subtle.ConstantTimeCompare(given[:], right[:]) != 1 {
		c.s.events.count("desk_refused:password")
		if !knownBrowser { // a restart does not give the day's tries anew
			_ = c.s.store.setNotice(func(n *notice) {
				n.Tries = slices.DeleteFunc(append(slices.Clone(n.Tries), now.UTC()), func(at time.Time) bool { return now.Sub(at) >= 24*time.Hour })
			})
		}
		c.show(http.StatusUnauthorized, "desk-signin", map[string]any{"Error": c.t("desk.wrong_password")})
		return
	}
	c.perAddr.give(client, now)
	if !knownBrowser {
		c.unknown.give("all", now)
	}
	value := randomToken()
	c.mu.Lock()
	var oldest [32]byte
	var oldestAt time.Time
	for k, s := range c.sessions {
		if !now.Before(s.expires) {
			delete(c.sessions, k)
		} else if oldestAt.IsZero() || s.expires.Before(oldestAt) {
			oldest, oldestAt = k, s.expires
		}
	}
	if len(c.sessions) >= maxSessions {
		delete(c.sessions, oldest)
	}
	c.sessions[hashOf(value)] = session{expires: now.Add(sessionLife), token: randomToken()}
	c.mu.Unlock()
	http.SetCookie(c.w, c.s.deskCookie(sessionCookie, value, sessionLife))
	http.SetCookie(c.w, c.s.deskCookie(knownCookie, c.knownValue(now.Add(knownLife)), knownLife))
	c.s.events.count("desk_signed_in")
	http.Redirect(c.w, c.r, c.s.at("/desk"), http.StatusSeeOther)
}

func (d *desk) session(r *http.Request) (session, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return session{}, false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	key := hashOf(cookie.Value)
	s, ok := d.sessions[key]
	if ok && !d.s.now().Before(s.expires) {
		delete(d.sessions, key)
		ok = false
	}
	return s, ok
}

func (c *call) signOut() {
	if cookie, err := c.r.Cookie(sessionCookie); err == nil {
		c.mu.Lock()
		delete(c.sessions, hashOf(cookie.Value))
		c.mu.Unlock()
	}
	http.SetCookie(c.w, c.s.deskCookie(sessionCookie, "", 0))
	http.Redirect(c.w, c.r, c.s.at("/desk"), http.StatusSeeOther)
}

// knownValue marks a browser that signed in with the present password. It opens nothing.
func (d *desk) knownValue(until time.Time) string {
	at := strconv.FormatInt(until.Unix(), 10)
	password := hashOf(d.s.cfg.DeskPassword)
	m := hmac.New(sha256.New, d.s.store.secret())
	m.Write([]byte("known-browser:"))
	m.Write(password[:])
	m.Write([]byte(at))
	return at + "." + b64.EncodeToString(m.Sum(nil))
}

func (c *call) known(now time.Time) bool {
	cookie, err := c.r.Cookie(knownCookie)
	if err != nil {
		return false
	}
	at, _, _ := strings.Cut(cookie.Value, ".")
	sec, err := strconv.ParseInt(at, 10, 64)
	return err == nil && now.Before(time.Unix(sec, 0)) &&
		hmac.Equal([]byte(cookie.Value), []byte(c.knownValue(time.Unix(sec, 0))))
}

// ---------------------------------------------------------------- the list

func (c *call) show(status int, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Token"] = c.ses.token
	c.s.show(c.w, status, c.lang, page, data)
}

func (c *call) message(status int, title, text string) {
	c.show(status, "desk-message", map[string]any{"Title": c.t(title), "Text": c.t(text)})
}

func (c *call) gone() { c.message(http.StatusNotFound, "desk.gone", "desk.gone_text") }

func (c *call) alerts() (alerts, problems []string) {
	st := c.s.store
	if !st.ready() {
		alerts = append(alerts, c.t("desk.alert_data"))
	}
	if !c.s.cfg.mailOK() {
		alerts = append(alerts, c.t("desk.alert_mail"))
	} else if !c.s.cfg.noticesOK() {
		alerts = append(alerts, c.t("desk.alert_notices"))
	}
	list, held := st.counts()
	if held >= c.s.cfg.HeldMax {
		alerts = append(alerts, c.t("desk.alert_held", "n", strconv.Itoa(held)))
	}
	if list >= c.s.cfg.ListMax {
		alerts = append(alerts, c.t("desk.alert_list", "n", strconv.Itoa(list)))
	}
	if used, _ := st.used(); used >= c.s.cfg.DataLimit/10*8 {
		alerts = append(alerts, c.t("desk.alert_room", "used", strconv.FormatInt(used>>20, 10), "limit", strconv.FormatInt(c.s.cfg.DataLimit>>20, 10)))
	}
	if damaged := st.damagedReports(); len(damaged) > 0 {
		alerts = append(alerts, c.t("desk.alert_damaged", "n", strconv.Itoa(len(damaged)), "names", strings.Join(damaged[:min(5, len(damaged))], ", ")))
	}
	for _, p := range [][]string{c.s.cfg.MailProblems, c.s.cfg.NoticeProblems, c.s.cfg.OtherProblems} {
		problems = append(problems, c.settingWords(p)...)
	}
	return alerts, problems
}

// settingWords turns "missing=SMTP_PASSWORD" into a sentence that names the setting.
func (c *call) settingWords(problems []string) []string {
	var out []string
	for _, p := range problems {
		what, name, _ := strings.Cut(p, "=")
		out = append(out, c.t("desk.setting_"+what, "name", name, "n", strconv.Itoa(minDeskPassword)))
	}
	return out
}

// chosen is the list as the two filters (kind, state) and the one search field ask for it.
func (c *call) chosen() (entries []entry, kind, state, search string) {
	q := c.r.URL.Query()
	state = q.Get("state")
	if state != "held" && !anyState(state) {
		state = ""
	}
	if kind = q.Get("kind"); !known(kinds, kind) {
		kind = ""
	}
	search, _ = cleanText(firstCharacters(q.Get("q"), 100), 200, true)
	needle := strings.ToLower(search)
	for _, e := range c.s.store.list(state == "held") {
		if state != "" && state != "held" && e.State != state || kind != "" && e.Kind != kind {
			continue
		}
		if needle != "" && !c.holds(e, needle) {
			continue
		}
		entries = append(entries, e)
	}
	return entries, kind, state, search
}

func (c *call) holds(e entry, needle string) bool {
	rec, err := c.s.store.full(e.Number)
	if err != nil {
		return false
	}
	parts := []string{rec.Number, rec.What, rec.Before, rec.Screen, rec.Version, c.t("system." + rec.System), rec.Page, rec.Email,
		rec.Reply, rec.Note, rec.Case, rec.FixedIn, rec.SameAs}
	for _, m := range rec.Messages {
		parts = append(parts, m.Text)
	}
	return strings.Contains(strings.ToLower(strings.Join(parts, "\n")), needle)
}

type listRow struct {
	Number, Kind, State, SameAs, Version, System, First string
	Received                                            time.Time
	Unread, Email                                       bool
	Pictures                                            int
	Signs                                               []string
}

func (c *call) list() {
	entries, kind, state, search := c.chosen()
	if n := c.s.store.getNotice(); state == "held" && len(entries) > 0 && entries[0].Received.After(n.Seen) {
		_ = c.s.store.setNotice(func(n *notice) { n.Seen = c.s.now().UTC() })
	}
	pages := max(1, (len(entries)+pageSize-1)/pageSize)
	page, err := strconv.Atoi(c.r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	page = min(page, pages)
	var rows []listRow
	for _, e := range entries[(page-1)*pageSize : min(len(entries), page*pageSize)] {
		rows = append(rows, listRow{Number: e.Number, Kind: e.Kind, State: e.State, SameAs: e.SameAs, Version: e.Version, System: e.System, First: e.first,
			Received: e.Received, Unread: e.Unread, Email: e.Email != "", Pictures: len(e.Pictures), Signs: e.Signs})
	}
	query := url.Values{}
	if kind != "" {
		query.Set("kind", kind)
	}
	if state != "" {
		query.Set("state", state)
	}
	if search != "" {
		query.Set("q", search)
	}
	link := func(path string, page int) string {
		q := url.Values{}
		for k, v := range query {
			q[k] = v
		}
		if page > 1 {
			q.Set("page", strconv.Itoa(page))
		}
		if len(q) == 0 {
			return path
		}
		return path + "?" + q.Encode()
	}
	data := map[string]any{"Rows": rows, "Found": len(entries), "Kind": kind, "State": state, "Search": search, "Kinds": kinds, "General": generalStates, "OfKind": kindStates, "PageNo": page, "Pages": pages,
		"Export": link(c.s.at("/desk/reports.csv"), 1), "Deleted": c.r.URL.Query().Get("done") == "delete"}
	if page > 1 {
		data["Newer"] = link(c.s.at("/desk"), page-1)
	}
	if page < pages {
		data["Older"] = link(c.s.at("/desk"), page+1)
	}
	data["Total"], data["HeldCount"] = c.s.store.counts()
	data["Alerts"], data["Problems"] = c.alerts()
	c.show(http.StatusOK, "desk-list", data)
}

// export writes the chosen list as a CSV. A Turkish spreadsheet program expects semicolons.
func (c *call) export() {
	entries, _, _, _ := c.chosen()
	h := c.w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="reports-`+c.s.now().UTC().Format("2006-01-02")+`.csv"`)
	_, _ = io.WriteString(c.w, "\ufeff")
	out := csv.NewWriter(c.w)
	out.UseCRLF = true
	if c.lang == "tr" {
		out.Comma = ';'
	}
	row := func(cells ...string) {
		for i := range cells {
			cells[i] = safeCell(cells[i])
		}
		_ = out.Write(cells)
	}
	row(c.t("desk.number"), c.t("desk.received"), c.t("desk.kind"), c.t("desk.state"), c.t("desk.version"), c.t("desk.system"), c.t("form.page"), c.t("desk.message"),
		c.t("form.before"), c.t("form.screen"), c.t("desk.email"), c.t("desk.messages"), c.t("form.pictures"), c.t("desk.same_as"), c.t("desk.case"),
		c.t("desk.fixed_in"), c.t("desk.reply"), c.t("desk.note"))
	for _, e := range entries {
		rec, err := c.s.store.full(e.Number)
		if err != nil {
			continue
		}
		var later []string
		for _, m := range rec.Messages {
			later = append(later, m.At.Format("2006-01-02 15:04")+" "+m.Text)
		}
		row(rec.Number, rec.Received.UTC().Format("2006-01-02 15:04"), c.t("kind."+rec.Kind), c.t("state."+rec.State), rec.Version, c.t("system."+rec.System), rec.Page, rec.What,
			rec.Before, rec.Screen, rec.Email, strings.Join(later, "\n"), strconv.Itoa(len(rec.Pictures)), rec.SameAs, rec.Case, rec.FixedIn, rec.Reply, rec.Note)
	}
	out.Flush()
}

// safeCell keeps a spreadsheet from reading a visitor's text as a formula.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r\n＝＋－＠", []rune(s)[0]) {
		return "'" + s
	}
	return s
}

// ---------------------------------------------------------------- one report

func (c *call) report(number, action string) {
	if !numberPattern.MatchString(number) {
		c.gone()
		return
	}
	rec, err := c.s.store.full(number)
	switch {
	case errors.Is(err, errDamaged):
		c.message(http.StatusInternalServerError, "desk.damaged", "desk.damaged_text")
		return
	case err != nil:
		c.gone()
		return
	}
	post := c.r.Method == http.MethodPost
	switch {
	case action == "" && !post:
		if rec.Unread {
			_ = c.s.store.update(number, func(r *report) error { r.Unread = false; return nil })
		}
		c.one(http.StatusOK, rec, decisionOf(rec), "")
	case action == "save" && post:
		c.save(rec)
	case action == "mail" && post:
		c.mailReply(rec)
	case action == "real" && post:
		c.finish(c.s.store.update(number, func(r *report) error { r.Held = false; return nil }), c.s.at("/desk/r/")+number+"?done=real")
	case action == "delete" && !post:
		c.show(http.StatusOK, "desk-delete", map[string]any{"R": rec})
	case action == "delete":
		target := c.s.at("/desk?done=delete")
		if rec.Held {
			target += "&state=held"
		}
		c.finish(c.s.store.remove(number), target)
	case action == "draft":
		c.draft(rec, post)
	case strings.HasPrefix(action, "picture/") && !post:
		i, err := strconv.Atoi(strings.TrimPrefix(action, "picture/"))
		if err != nil {
			c.gone()
			return
		}
		p, data, err := c.s.store.picture(number, i)
		if err != nil {
			c.gone()
			return
		}
		sendPicture(c.w, p, data)
	default:
		c.gone()
	}
}

func (c *call) finish(err error, target string) {
	switch {
	case errors.Is(err, errNotFound), errors.Is(err, errDamaged):
		c.gone()
	case err != nil:
		c.s.events.count("store_error")
		c.message(http.StatusServiceUnavailable, "desk.not_done", "desk.disk")
	default:
		c.s.poke()
		http.Redirect(c.w, c.r, target, http.StatusSeeOther)
	}
}

func (c *call) one(status int, rec *report, typed decision, problem string) {
	doneWord := ""
	if done := c.r.URL.Query().Get("done"); known([]string{"save", "mail", "real"}, done) && problem == "" {
		doneWord = c.t("desk.done_" + done)
	}
	alerts, problems := c.alerts()
	c.show(status, "desk-report", map[string]any{"R": rec, "In": typed, "Kinds": kinds, "General": generalStates, "OfKind": kindStates, "Error": problem, "Done": doneWord,
		"Alerts": alerts, "Problems": problems, "MailOK": c.s.cfg.mailOK(), "Max": maxOwnText,
		"MailSame":  rec.ReplyMail.Text == rec.Reply && known([]string{mailWaiting, mailSent}, rec.ReplyMail.State),
		"CanDraft":  canDraft(rec),
		"DailyMail": c.s.cfg.RepliesPerDay})
}

// decision is what the operator sets on a report.
type decision struct {
	Kind, State, SameAs, Case, FixedIn, Reply, Note string
}

func decisionOf(r *report) decision {
	return decision{Kind: r.Kind, State: r.State, SameAs: r.SameAs, Case: r.Case, FixedIn: r.FixedIn, Reply: r.Reply, Note: r.Note}
}

var (
	casePattern = regexp.MustCompile(`^CP-20\d{2}-[1-9]\d{0,6}$`)

	errSameSelf    = errors.New("same_self")
	errSameMissing = errors.New("same_missing")
	errHeld        = errors.New("held")
)

func (c *call) save(rec *report) {
	in := decision{Kind: c.r.PostForm.Get("kind"), State: c.r.PostForm.Get("state")}
	var long bool
	take := func(to *string, name string, limit int, oneLine bool) {
		text, reason := cleanText(c.r.PostForm.Get(name), limit, oneLine)
		*to, long = text, long || reason != ""
	}
	take(&in.SameAs, "same_as", 20, true)
	take(&in.Case, "case", 20, true)
	take(&in.FixedIn, "fixed_in", 40, true)
	take(&in.Reply, "reply", maxOwnText, false)
	take(&in.Note, "note", maxOwnText, false)
	in.SameAs, in.Case = strings.ToUpper(in.SameAs), strings.ToUpper(in.Case)
	problem := ""
	switch {
	case long:
		problem = "too_long"
	case !known(kinds, in.Kind):
		problem = "bad_kind"
	case in.SameAs != "" && !numberPattern.MatchString(in.SameAs):
		problem = "bad_same"
	case in.Case != "" && !casePattern.MatchString(in.Case):
		problem = "bad_case"
	case in.FixedIn != "" && !prefillVersion.MatchString(in.FixedIn):
		problem = "bad_version"
	case in.SameAs != "": // kind, state, case and version come from the other one
	case !stateOfKind(in.State, in.Kind):
		problem = "bad_state"
	case in.Case != "" && in.Kind != kindProblem:
		problem = "case_kind"
	case namesVersion(in.State) && in.FixedIn == "":
		problem = "need_version"
	case in.State == stateAnswered && in.Reply == "":
		problem = "need_reply"
	}
	if problem == "" {
		err := c.s.store.decide(rec.Number, in)
		switch {
		case err == nil:
			c.finish(nil, c.s.at("/desk/r/")+rec.Number+"?done=save")
			return
		case errors.Is(err, errSameSelf), errors.Is(err, errSameMissing), errors.Is(err, errHeld):
			problem = err.Error()
		default:
			c.finish(err, "")
			return
		}
	}
	c.one(http.StatusBadRequest, rec, in, c.t("desk.error_"+problem, "max", strconv.Itoa(maxOwnText)))
}

// decide stores the operator's decision. A report that is the same problem as another follows that one's
// state, case and version from now on; reports that followed this one follow the other too.
func (st *store) decide(number string, in decision) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	rec, err := st.fullLocked(number)
	if err != nil {
		return err
	}
	if rec.Held {
		return errHeld
	}
	now := st.now().UTC().Truncate(time.Second)
	if rec.Reply != in.Reply {
		rec.Reply, rec.ReplyAt = in.Reply, now
		if in.Reply == "" {
			rec.ReplyAt = time.Time{}
		}
	}
	rec.Note, rec.Unread, rec.SameAs = in.Note, false, ""
	main := rec
	if in.SameAs != "" {
		e := st.index[in.SameAs]
		if e == nil || e.Held {
			return errSameMissing
		}
		root := st.root(in.SameAs)
		if root == number {
			return errSameSelf
		}
		main = &st.index[root].report
		rec.SameAs = root
		copyState(rec, main)
	} else {
		rec.Kind, rec.State, rec.Case, rec.FixedIn = in.Kind, in.State, in.Case, in.FixedIn
		if !namesVersion(in.State) {
			rec.FixedIn = ""
		}
		if !closedState(rec.State) {
			rec.ClosedAt = time.Time{}
		} else if rec.ClosedAt.IsZero() {
			rec.ClosedAt = now
		}
	}
	if err := st.put(rec); err != nil {
		return err
	}
	for other, e := range st.index {
		if e.SameAs == number {
			if err := st.updateLocked(other, func(r *report) error { r.SameAs = main.Number; copyState(r, main); return nil }); err != nil {
				return err
			}
		}
	}
	return nil
}

// mailReply hands the saved reply to the mail worker: the operator's own decision for this one report.
func (c *call) mailReply(rec *report) {
	refuse := func(problem string) {
		c.one(http.StatusBadRequest, rec, decisionOf(rec), c.t("desk.error_"+problem, "n", strconv.Itoa(c.s.cfg.RepliesPerDay)))
	}
	switch {
	case !c.s.cfg.mailOK():
		refuse("mail_off")
		return
	case rec.Email == "" || rec.Reply == "":
		refuse("mail_nothing")
		return
	case rec.ReplyMail.Text == rec.Reply && known([]string{mailWaiting, mailSent}, rec.ReplyMail.State):
		refuse("mail_same")
		return
	}
	now := c.s.now()
	c.mu.Lock()
	wait := c.replies.wait(now)
	if wait == 0 {
		c.replies.at = append(c.replies.at, now)
	}
	c.mu.Unlock()
	if wait > 0 {
		refuse("mail_limit")
		return
	}
	err := c.s.store.update(rec.Number, func(r *report) error {
		if r.Email == "" || r.Reply != rec.Reply {
			return errNotFound
		}
		var asked []time.Time
		for _, at := range r.ReplyMail.Asked {
			if now.Sub(at) < 24*time.Hour {
				asked = append(asked, at)
			}
		}
		r.ReplyMail = replyMail{mailState: mailState{State: mailWaiting}, Text: r.Reply, Asked: append(asked, now.UTC())}
		return nil
	})
	if err != nil {
		c.mu.Lock()
		c.replies.drop(now)
		c.mu.Unlock()
	}
	c.finish(err, c.s.at("/desk/r/")+rec.Number+"?done=mail")
}

// seedTries counts the wrong passwords of the last day after a restart, those of everybody together.
func (d *desk) seedTries(tries []time.Time) {
	now := d.s.now()
	for _, at := range tries {
		if now.Sub(at) < 24*time.Hour {
			d.unknown.seed(at)
		}
	}
}

// seedReplies counts the answers mailed in the last day after a restart.
func (d *desk) seedReplies(entries []entry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.s.now()
	for _, e := range entries {
		for _, at := range e.ReplyMail.Asked {
			if now.Sub(at) < 24*time.Hour {
				d.replies.at = append(d.replies.at, at)
			}
		}
	}
	slices.SortFunc(d.replies.at, time.Time.Compare)
}

// ---------------------------------------------------------------- the draft for the site's problem list

type bothTexts struct {
	EN string `json:"en"`
	TR string `json:"tr"`
}

// draftCase is a case of site/problems.json, as that file writes it.
type draftCase struct {
	ID        string        `json:"id"`
	Opened    string        `json:"opened"`
	State     string        `json:"state"`
	Summary   bothTexts     `json:"summary"`
	Meanwhile *bothTexts    `json:"meanwhile,omitempty"`
	Sources   []draftSource `json:"sources"`
}

type draftSource struct {
	Cite string `json:"cite"`
	Says string `json:"says"`
}

// canDraft: only an accepted problem becomes a case of the public list.
func canDraft(r *report) bool { return r.Kind == kindProblem && r.State == stateAccepted }

// draft makes a block for site/problems.json out of what the operator types here. Nothing of the report
// but its day is put in, and nothing is stored.
func (c *call) draft(rec *report, post bool) {
	if !canDraft(rec) {
		c.gone()
		return
	}
	data := map[string]any{"R": rec, "Max": 2000}
	status := http.StatusOK
	if post {
		var v [4]string
		long := false
		for i, name := range []string{"summary_en", "summary_tr", "meanwhile_en", "meanwhile_tr"} {
			text, reason := cleanText(c.r.PostForm.Get(name), 2000, true)
			v[i], long = text, long || reason != ""
		}
		data["SummaryEN"], data["SummaryTR"], data["MeanwhileEN"], data["MeanwhileTR"] = v[0], v[1], v[2], v[3]
		switch {
		case long:
			data["Error"], status = c.t("desk.error_too_long", "max", "2000"), http.StatusBadRequest
		case v[0] == "" || v[1] == "" || (v[2] == "") != (v[3] == ""):
			data["Error"], status = c.t("desk.draft_both"), http.StatusBadRequest
		default:
			block := draftCase{ID: rec.Case, Opened: rec.Received.UTC().Format("2006-01-02"), State: rec.State,
				Summary: bothTexts{v[0], v[1]}, Sources: []draftSource{{Cite: "docs/FILE.md:LINE", Says: "WORDS OF THAT LINE"}}}
			if block.ID == "" {
				block.ID = "CP-" + rec.Received.UTC().Format("2006") + "-NUMBER"
			}
			if v[2] != "" {
				block.Meanwhile = &bothTexts{v[2], v[3]}
			}
			var buf bytes.Buffer
			enc := json.NewEncoder(&buf)
			enc.SetEscapeHTML(false)
			enc.SetIndent("    ", "  ")
			_ = enc.Encode(block)
			data["Block"] = "    " + strings.TrimSpace(buf.String())
		}
	}
	c.show(status, "desk-draft", data)
}
