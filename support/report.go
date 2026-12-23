package support

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The public form's side: reading a sent form, checking it, and deciding whether it is stored in the
// list or among the suspicious ones.

// textFields are the form's fields and the most characters each takes; the page's maxlength values are
// these numbers.
var textFields = map[string]int{
	"what": 6000, "before": 3000, "screen": 6000, "version": 60, "page": 80, "email": 254, "system": 20,
}

const maxMessage = 4000 // a later message on the status page

// longFields take line breaks.
var longFields = []string{"what", "before", "screen"}

var systems = []string{"unknown", "ubuntu2604", "ubuntu2404", "ubuntu2204", "debian13", "debian12", "arch", "other"}

// The values a link can bring into the form. They are strict: a link is written by anybody.
var (
	prefillVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,39}$`)
	prefillPage    = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._/>:()→-]{0,79}$`)
)

func (f *form) field(name string) *string {
	switch name {
	case "what":
		return &f.What
	case "before":
		return &f.Before
	case "screen":
		return &f.Screen
	case "version":
		return &f.Version
	case "system":
		return &f.System
	case "page":
		return &f.Page
	case "email":
		return &f.Email
	}
	return nil
}

// answer is what the page's script reads; the plain page says the same in words. A held report gets
// exactly the answer of any other.
type answer struct {
	OK      bool   `json:"ok"`
	Outcome string `json:"outcome"` // received, refused, not_received
	Reason  string `json:"reason,omitempty"`
	Number  string `json:"number,omitempty"`
	Link    string `json:"link,omitempty"` // the private status link, from the root of the site
	Field   string `json:"field,omitempty"`
	Text    string `json:"text,omitempty"` // the reason in words
	status  int
	minutes int
	line    int
	kind    string
	picture int
}

func refused(status int, reason string) *answer {
	return &answer{Outcome: "refused", Reason: reason, status: status}
}

func refusedField(reason, field string) *answer {
	a := refused(http.StatusBadRequest, reason)
	a.Field = field
	return a
}

func tooMany(wait time.Duration, own bool) *answer {
	a := refused(http.StatusTooManyRequests, "full")
	if own {
		a.Reason = "too_many"
	}
	a.minutes = max(1, int(math.Ceil(wait.Minutes())))
	return a
}

// words says why, in the visitor's language.
func (s *Server) words(lang string, a *answer) string {
	if a.Outcome == "received" {
		return ""
	}
	field := ""
	if a.Field != "" {
		field = s.texts.get(lang, "form."+a.Field)
	}
	limit := textFields[a.Field]
	if a.Field == "message" {
		limit = maxMessage
	}
	return s.texts.get(lang, "reason."+a.Reason, "field", field, "max", strconv.Itoa(limit),
		"minutes", strconv.Itoa(a.minutes), "line", strconv.Itoa(a.line), "n", strconv.Itoa(a.picture),
		"kind", s.texts.get(lang, "secret."+a.kind), "size", s.sizeWords())
}

// usedTicket is the report a ticket brought: the same form sent again with it (the answer was lost on
// the way) gets the same number and link, and is not stored twice.
type usedTicket struct {
	number, print string
	at            time.Time
}

// sentForm is a form as it came in.
type sentForm struct {
	form
	trap, elapsed, ticket, work string
	pictures                    [][]byte
	problem                     *answer // the first field that cannot be used
}

func (f *sentForm) print() string {
	h := sha256.New()
	_ = json.NewEncoder(h).Encode(f.form)
	for _, p := range f.pictures {
		sum := sha256.Sum256(p)
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

var errBusy = errors.New("busy")

// endReader keeps the last bytes read, enough for the longest closing line (a boundary has at most 70).
type endReader struct {
	r    io.Reader
	last []byte
}

func (e *endReader) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	e.last = append(e.last, p[max(0, n-128):n]...)
	e.last = e.last[max(0, len(e.last)-128):]
	return n, err
}

// readForm reads the parts one after the other. Whatever is wrong, the texts read so far come back, so
// that the plain page can show them again.
func readForm(body io.Reader, boundary string) (*sentForm, *answer) {
	f := &sentForm{form: form{Kind: kindProblem, Lang: "en", System: "unknown"}}
	bad := func(err error) (*sentForm, *answer) {
		var big *http.MaxBytesError
		if errors.As(err, &big) {
			return f, refused(http.StatusRequestEntityTooLarge, "too_large")
		}
		return f, refused(http.StatusBadRequest, "bad_form")
	}
	seen := map[string]bool{}
	end := &endReader{r: body}
	reader := multipart.NewReader(end, boundary)
	for parts := 0; ; parts++ {
		part, err := reader.NextRawPart()
		if errors.Is(err, io.EOF) {
			// The reader says the same when the form ended and when it broke off
			// between two parts: only the closing line tells them apart.
			if _, err := io.Copy(io.Discard, end); err != nil {
				return bad(err)
			}
			if !bytes.HasSuffix(bytes.TrimRight(end.last, "\r\n"), []byte("--"+boundary+"--")) {
				return bad(nil)
			}
			return f, nil
		}
		if err != nil || parts >= 30 {
			return bad(err)
		}
		name := part.FormName()
		if name == "picture" {
			raw, err := io.ReadAll(io.LimitReader(part, maxPictureFile+1))
			switch {
			case err != nil:
				return bad(err)
			case len(raw) == 0: // the field was left empty
				continue
			case len(f.pictures) == maxPictures:
				return f, refusedField("too_many_pictures", "pictures")
			}
			f.pictures = append(f.pictures, raw)
			if len(raw) > maxPictureFile {
				a := refusedField("picture_large", "pictures")
				a.picture = len(f.pictures)
				return f, a
			}
			continue
		}
		raw, err := io.ReadAll(io.LimitReader(part, 64<<10))
		if err != nil {
			return bad(err)
		}
		if len(raw) == 64<<10 || seen[name] {
			return bad(nil)
		}
		seen[name] = true
		value := string(raw)
		switch name {
		case "lang":
			f.Lang = language(value)
		case "kind":
			if known(kinds, value) {
				f.Kind = value
			}
		case "leave_empty":
			f.trap = value
		case "t":
			f.elapsed = value
		case "ticket":
			f.ticket = value
		case "work":
			f.work = value
		default:
			target := f.field(name)
			if target == nil {
				continue // not a field of ours
			}
			clean, reason := cleanText(value, textFields[name], !known(longFields, name))
			*target = clean
			if reason != "" && f.problem == nil {
				f.problem = refusedField(reason, name)
			}
		}
	}
}

// cleanText puts line ends in order, takes out characters that nobody types and nobody sees, and checks
// the length. A one-line text cannot hold a line break.
func cleanText(v string, limit int, oneLine bool) (string, string) {
	if !utf8.ValidString(v) {
		v = strings.ToValidUTF8(v, "\ufffd")
	}
	v = strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", "\n"), "\r", "\n")
	v = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			if oneLine {
				return ' '
			}
			return r
		case r < 0x20, r >= 0x7f && r <= 0x9f, r == 0xfeff, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		case r == 0x2028 || r == 0x2029:
			if oneLine {
				return ' '
			}
			return '\n'
		}
		return r
	}, v)
	if oneLine {
		v = strings.TrimSpace(v)
	} else {
		v = strings.TrimRight(v, " \t\n")
		if strings.TrimSpace(v) == "" {
			v = ""
		}
	}
	if utf8.RuneCountInString(v) > limit {
		return v, "too_long"
	}
	return v, ""
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	s.publicHeaders(w, "same-origin")
	asJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
	f := &sentForm{form: form{Kind: kindProblem, Lang: "en", System: "unknown"}}
	if r.Method != http.MethodPost {
		http.Redirect(w, r, s.cfg.homePath("en"), http.StatusSeeOther)
		return
	}
	if !ownOrigin(r) {
		s.reply(w, r, asJSON, refused(http.StatusForbidden, "origin"), f)
		return
	}
	mt, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" || params["boundary"] == "" {
		s.reply(w, r, asJSON, refused(http.StatusUnsupportedMediaType, "bad_form"), f)
		return
	}
	select {
	case s.reading <- struct{}{}:
		defer func() { <-s.reading }()
	case <-time.After(s.cfg.SlotWait):
		s.reply(w, r, asJSON, refused(http.StatusServiceUnavailable, "busy"), f)
		return
	}
	f, a := readForm(http.MaxBytesReader(w, r.Body, s.cfg.MaxBody), params["boundary"])
	if a == nil {
		a = s.accept(f, clientKey(r))
	}
	s.reply(w, r, asJSON, a, f)
}

// check looks at everything that needs no other report.
func (s *Server) check(f *sentForm) *answer {
	if f.trap != "" {
		return refused(http.StatusBadRequest, "spam_check")
	}
	switch f.elapsed {
	case "nojs":
		// Sent by the browser without the page's script: there is no time to check, and no ticket either,
		// so the report waits among the suspicious ones (accept).
	default:
		ms, err := strconv.ParseInt(f.elapsed, 10, 64)
		if err != nil || ms < 0 {
			return refused(http.StatusBadRequest, "bad_form")
		}
		if time.Duration(ms)*time.Millisecond < s.cfg.MinElapsed {
			return refused(http.StatusBadRequest, "too_fast")
		}
	}
	switch {
	case f.problem != nil:
		return f.problem
	case strings.TrimSpace(f.What) == "":
		return refusedField("missing", "what")
	case !known(systems, f.System):
		f.System = "unknown"
		return refusedField("bad_system", "system")
	case f.Email != "" && !validAddress(f.Email):
		return refusedField("bad_email", "email")
	}
	for _, name := range []string{"what", "before", "screen", "version", "page"} {
		if hit := findSecret(name, *f.field(name)); hit != nil {
			a := refusedField("secret", hit.Field)
			a.line, a.kind = hit.Line, hit.Kind
			return a
		}
	}
	return nil
}

// accept decides about a sent form and stores it. It answers "received" only when the report is on the
// disk.
func (s *Server) accept(f *sentForm, client string) *answer {
	if a := s.check(f); a != nil {
		return a
	}
	now := s.now()
	signs := textSigns(f.form)
	secret := s.store.secret()
	nonce, ticket, print := "", "", ""
	if f.ticket == "" {
		signs = append([]string{signNoTicket}, signs...)
	} else {
		var err error
		if nonce, err = openTicket(secret, f.ticket, now, s.cfg.TicketLife); err != nil ||
			checkWork(nonce, f.work, s.cfg.WorkParts, s.cfg.WorkBits) != nil {
			return refused(http.StatusConflict, "ticket") // the page's script gets a new one and sends again
		}
		ticket, print = hexHash(nonce), f.print()
		if a := s.sentBefore(ticket, print, nonce, f.Lang); a != nil {
			return a
		}
	}
	if !s.store.ready() {
		return &answer{Outcome: "not_received", Reason: "server", status: http.StatusServiceUnavailable}
	}

	var pictures []cleanPicture
	if len(f.pictures) > 0 {
		for range f.pictures { // looking at them is work, whether they are kept or not
			if wait, own, ok := s.pictures.take(client, now); !ok {
				return tooMany(wait, own)
			}
		}
		var at int
		var err error
		if pictures, at, err = s.redrawAll(f.pictures); err != nil {
			if errors.Is(err, errBusy) {
				return refused(http.StatusServiceUnavailable, "busy")
			}
			reason := map[error]string{errPictureType: "picture_type", errPictureSize: "picture_pixels", errPictureLarge: "picture_large"}[err]
			if reason == "" {
				reason = "picture_broken"
			}
			a := refusedField(reason, "pictures")
			a.picture = at
			return a
		}
	}

	s.accepting.Lock()
	defer s.accepting.Unlock()
	if ticket != "" { // it may have been used while the pictures were drawn
		if a := s.sentBeforeLocked(ticket, print, nonce, f.Lang); a != nil {
			return a
		}
	}
	if s.store.repeated(f.form, now) {
		signs = append(signs, signSameText)
	}
	held := len(signs) > 0
	total := s.listed
	if held {
		total = s.held
	}
	list, waiting := s.store.counts()
	if held && waiting >= s.cfg.HeldMax || !held && list >= s.cfg.ListMax {
		return refused(http.StatusServiceUnavailable, "no_room")
	}
	if wait, _, ok := s.perAddr.take(client, now); !ok {
		return tooMany(wait, true)
	}
	if wait, own, ok := total.take(client, now); !ok {
		s.perAddr.give(client, now)
		return tooMany(wait, own)
	}
	key := statusKey(secret, nonce)
	rec := &report{Received: now.UTC().Truncate(time.Millisecond), form: f.form, State: stateReceived, Unread: true,
		Key: hexHash(key), Ticket: ticket, Print: print, Held: held, Signs: signs, Mail: mailState{State: mailWaiting}}
	if held {
		rec.Mail.State = mailNone
	}
	if err := s.store.add(rec, pictures); err != nil {
		// Not the visitor's doing: this attempt does not count against their address.
		s.perAddr.give(client, now)
		total.give(client, now)
		if errors.Is(err, errNoRoom) {
			if len(pictures) > 0 {
				return refusedField("no_room_pictures", "pictures")
			}
			return refused(http.StatusServiceUnavailable, "no_room")
		}
		return &answer{Outcome: "not_received", Reason: "server", status: http.StatusServiceUnavailable}
	}
	if ticket != "" {
		for n, u := range s.used {
			if now.Sub(u.at) > s.cfg.TicketLife+time.Hour {
				delete(s.used, n)
			}
		}
		s.used[ticket] = usedTicket{number: rec.Number, print: print, at: now}
	}
	if held {
		s.events.count("held")
	}
	s.poke()
	return s.received(rec.Number, f.Lang, key)
}

func (s *Server) received(number, lang, key string) *answer {
	return &answer{OK: true, Outcome: "received", Number: number, Link: s.cfg.statusPath(lang) + "#" + key, status: http.StatusOK}
}

func (s *Server) sentBefore(ticket, print, nonce, lang string) *answer {
	s.accepting.Lock()
	defer s.accepting.Unlock()
	return s.sentBeforeLocked(ticket, print, nonce, lang)
}

func (s *Server) sentBeforeLocked(ticket, print, nonce, lang string) *answer {
	u, ok := s.used[ticket]
	if !ok {
		return nil
	}
	if u.print != print {
		return refused(http.StatusConflict, "ticket")
	}
	return s.received(u.number, lang, statusKey(s.store.secret(), nonce))
}

// statusKey is the 160-bit key of a report's status page. With a ticket it is made from the ticket and
// the program's own key, so that a form sent twice gets the same link although only the key's hash is
// stored; without one it is random.
func statusKey(secret []byte, nonce string) string {
	raw := make([]byte, 20)
	if nonce == "" {
		_, _ = rand.Read(raw)
	} else {
		m := hmac.New(sha256.New, secret)
		m.Write([]byte("status-key:" + nonce))
		copy(raw, m.Sum(nil))
	}
	return b64.EncodeToString(raw)
}

// reply writes an answer and counts it.
func (s *Server) reply(w http.ResponseWriter, r *http.Request, asJSON bool, a *answer, f *sentForm) {
	outcome := a.Outcome
	if a.Reason != "" {
		outcome += ":" + a.Reason
	}
	s.events.count(outcome)
	if a.minutes > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(a.minutes*60))
	}
	a.Text = s.words(f.Lang, a)
	if asJSON {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(a.status)
		_ = json.NewEncoder(w).Encode(a)
		return
	}
	if a.OK {
		w.Header().Set("Referrer-Policy", "no-referrer")
		s.show(w, a.status, f.Lang, "sent", map[string]any{"Number": a.Number, "Link": s.siteAddress(r) + a.Link})
		return
	}
	s.show(w, a.status, f.Lang, "form", s.formData(f.form, a, len(f.pictures) > 0))
}

// siteAddress is this site as the visitor sees it: the setting, or the name the request came to.
func (s *Server) siteAddress(r *http.Request) string {
	if s.cfg.Address != "" {
		return s.cfg.Address
	}
	if loopbackHost(r.Host) {
		return "http://" + r.Host
	}
	if validHostName(r.Host) {
		return "https://" + r.Host
	}
	return ""
}

func (s *Server) handleForm(w http.ResponseWriter, r *http.Request, lang string) {
	q := r.URL.Query()
	if l := q.Get("lang"); l != "" && language(l) != lang { // a link names the language: the same page in it
		q.Del("lang")
		keep := url.Values{}
		for _, k := range []string{"kind", "version", "system", "page"} {
			if v := q.Get(k); v != "" && len(v) <= 400 {
				keep.Set(k, v)
			}
		}
		target := s.cfg.homePath(language(l))
		if len(keep) > 0 {
			target += "?" + keep.Encode()
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	f := form{Kind: kindProblem, Lang: lang, System: "unknown"}
	if v := q.Get("kind"); known(kinds, v) {
		f.Kind = v
	}
	if v := q.Get("version"); prefillVersion.MatchString(v) {
		f.Version = v
	}
	if v := q.Get("system"); known(systems, v) {
		f.System = v
	}
	if v := q.Get("page"); prefillPage.MatchString(v) && secretKind(v) == "" {
		f.Page = v
	}
	data := s.formData(f, nil, false)
	if r.URL.RawQuery != "" { // the other language keeps what the link brought
		keep := url.Values{}
		for k, v := range map[string]string{"kind": f.Kind, "version": f.Version, "system": f.System, "page": f.Page} {
			if v != "" && v != "unknown" && v != kindProblem {
				keep.Set(k, v)
			}
		}
		if len(keep) > 0 {
			data["Switch"] = s.cfg.homePath(map[string]string{"en": "tr", "tr": "en"}[lang]) + "?" + keep.Encode()
		}
	}
	s.show(w, http.StatusOK, lang, "form", data)
}

func (s *Server) formData(f form, a *answer, hadPictures bool) map[string]any {
	return map[string]any{"Form": f, "Answer": a, "HadPictures": hadPictures, "Systems": systems, "Kinds": kinds, "Max": textFields,
		"Room": s.cfg.pictureRoom(), "Size": s.sizeWords(),
		"Closed": s.texts.span(f.Lang, s.cfg.KeepClosedDays), "Held": s.texts.span(f.Lang, s.cfg.KeepHeldDays)}
}

// sizeWords is the room for all pictures together when no script makes them smaller.
func (s *Server) sizeWords() string {
	room := s.cfg.pictureRoom()
	if room >= 2<<20 {
		return strconv.FormatInt(room>>20, 10) + " MB"
	}
	return strconv.FormatInt(room>>10/100*100, 10) + " KB"
}

// handleTicket gives the page's script a form ticket and the size of its silent computation.
func (s *Server) handleTicket(w http.ResponseWriter, r *http.Request) {
	s.publicHeaders(w, "same-origin")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch {
	case r.Method != http.MethodPost:
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = io.WriteString(w, "{}\n")
		return
	case !ownOrigin(r):
		s.events.count("ticket_refused:origin")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "{}\n")
		return
	}
	ticket, nonce := newTicket(s.store.secret(), s.now())
	_ = json.NewEncoder(w).Encode(map[string]any{"ticket": ticket, "nonce": nonce, "parts": s.cfg.WorkParts, "bits": s.cfg.WorkBits})
}

// firstWords is the beginning of a text on one line.
func firstWords(s string, limit int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) <= limit {
		return string(r)
	}
	return strings.TrimSpace(string(r[:limit-1])) + "…"
}
