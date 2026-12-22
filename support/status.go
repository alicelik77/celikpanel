package support

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The reporter's own page. Its link is /status#KEY: what stands behind "#" is never sent to a server by
// a browser, so the key reaches no log on the way. The page's script posts it; without scripts the
// person pastes the link into the page's field. Whoever has the key may see, add to and delete this one
// report, and nothing else is needed for it: no cookie, no origin.

var statusKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{27}$`)

const pictureLife = 10 * time.Minute

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request, lang string) {
	s.publicHeaders(w, "no-referrer")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	look := func(status int, reason string) {
		s.show(w, status, lang, "lookup", map[string]any{"Reason": reason, "Open": reason == ""})
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		look(http.StatusOK, "")
		return
	case http.MethodPost:
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	if err := r.ParseForm(); err != nil {
		look(http.StatusBadRequest, "bad_form")
		return
	}
	key := strings.TrimSpace(r.PostForm.Get("key")) // the key alone, or the whole link
	key = key[strings.LastIndexByte(key, '#')+1:]
	if !statusKeyPattern.MatchString(key) {
		look(http.StatusBadRequest, "bad_key")
		return
	}
	rec, err := s.store.byStatusKey(key)
	switch {
	case errors.Is(err, errNotFound):
		look(http.StatusNotFound, "no_report")
		return
	case err != nil:
		look(http.StatusServiceUnavailable, "server")
		return
	}
	switch r.PostForm.Get("do") {
	case "message":
		s.addMessage(w, r, lang, key, rec)
	case "ask":
		s.show(w, http.StatusOK, lang, "delete", map[string]any{"Key": key, "Number": rec.Number})
	case "delete":
		if err := s.store.remove(rec.Number); err != nil && !errors.Is(err, errNotFound) {
			s.events.count("store_error")
			s.showStatus(w, http.StatusServiceUnavailable, lang, key, rec, &answer{Reason: "server"}, "")
			return
		}
		s.events.count("deleted_by_reporter")
		s.show(w, http.StatusOK, lang, "deleted", map[string]any{"Number": rec.Number})
	default:
		s.showStatus(w, http.StatusOK, lang, key, rec, nil, "")
	}
}

func (s *Server) showStatus(w http.ResponseWriter, status int, lang, key string, rec *report, a *answer, typed string) {
	var pictures []string
	expires := strconv.FormatInt(s.now().Add(pictureLife).Unix(), 10)
	for i := range rec.Pictures {
		q := url.Values{"n": {rec.Number}, "i": {strconv.Itoa(i)}, "e": {expires}}
		q.Set("s", s.pictureMark(q))
		pictures = append(pictures, s.at("/status/picture?")+q.Encode())
	}
	reason := ""
	if a != nil {
		reason = s.words(lang, a)
	}
	s.show(w, status, lang, "status", map[string]any{"Key": key, "R": rec, "Pictures": pictures, "Reason": reason, "Typed": typed,
		"Max": maxMessage, "Left": s.cfg.MessagesPerReport - len(rec.Messages), "Closed": s.texts.span(lang, s.cfg.KeepClosedDays)})
}

func (s *Server) addMessage(w http.ResponseWriter, r *http.Request, lang, key string, rec *report) {
	text, reason := cleanText(r.PostForm.Get("message"), maxMessage, false)
	refuse := func(a *answer) {
		s.events.count("message_refused:" + a.Reason)
		s.showStatus(w, a.status, lang, key, rec, a, text)
	}
	if n := len(rec.Messages); n > 0 && rec.Messages[n-1].Text == text { // sent twice, or the page loaded again
		s.showStatus(w, http.StatusOK, lang, key, rec, nil, "")
		return
	}
	switch {
	case reason != "":
		refuse(refusedField(reason, "message"))
		return
	case text == "":
		refuse(refusedField("missing", "message"))
		return
	case len(rec.Messages) >= s.cfg.MessagesPerReport:
		refuse(refused(http.StatusTooManyRequests, "messages_full"))
		return
	}
	if hit := findSecret("message", text); hit != nil {
		a := refusedField("secret", "message")
		a.line, a.kind = hit.Line, hit.Kind
		refuse(a)
		return
	}
	now, client := s.now(), clientKey(r)
	if wait, own, ok := s.messages.take(client, now); !ok {
		refuse(tooMany(wait, own))
		return
	}
	err := s.store.addMessage(rec.Number, func(rec *report) error {
		if len(rec.Messages) >= s.cfg.MessagesPerReport { // another one at the same moment
			return errNoRoom
		}
		rec.Messages = append(rec.Messages, message{At: now.UTC().Truncate(time.Second), Text: text})
		rec.Unread = true
		return nil
	}, onDisk(len(text)))
	if err != nil {
		s.messages.give(client, now)
		reason := "server"
		if errors.Is(err, errNoRoom) {
			reason = "no_room"
		}
		refuse(refused(http.StatusServiceUnavailable, reason))
		return
	}
	s.events.count("message")
	if fresh, err := s.store.full(rec.Number); err == nil {
		rec = fresh
	}
	s.showStatus(w, http.StatusOK, lang, key, rec, nil, "")
}

// pictureMark signs a picture's address for a few minutes: an <img> cannot post the key, and the key
// itself must not stand in an address that a web server writes down.
func (s *Server) pictureMark(q url.Values) string {
	m := hmac.New(sha256.New, s.store.secret())
	m.Write([]byte("picture:" + q.Get("n") + ":" + q.Get("i") + ":" + q.Get("e")))
	return b64.EncodeToString(m.Sum(nil))
}

func (s *Server) handleStatusPicture(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	expires, err := strconv.ParseInt(q.Get("e"), 10, 64)
	i, ierr := strconv.Atoi(q.Get("i"))
	if !hmac.Equal([]byte(q.Get("s")), []byte(s.pictureMark(q))) || err != nil || ierr != nil || !s.now().Before(time.Unix(expires, 0)) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	p, data, err := s.store.picture(q.Get("n"), i)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	sendPicture(w, p, data)
}
