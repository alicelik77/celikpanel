package membership

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// solveWork is what check.js does in a visitor's browser.
func solveWork(ticket string) string {
	nonce, _, _ := strings.Cut(ticket, ".")
	out := make([]string, workParts)
	for i := range out {
		for n := uint64(0); ; n++ {
			out[i] = strconv.FormatUint(n, 10)
			sum := sha256.Sum256([]byte(nonce + ":" + strconv.Itoa(i) + ":" + out[i]))
			if binary.BigEndian.Uint32(sum[:4])>>(32-workBits) == 0 {
				break
			}
		}
	}
	return strings.Join(out, ",")
}

func TestTicketsLetOneFormThrough(t *testing.T) {
	var ts, other tickets
	start := time.UnixMilli(1_800_000_000_123)
	later := start.Add(ticketLeast)
	ticket := ts.issue("register", "session", start)
	work := solveWork(ticket)
	parts := strings.Split(ticket, ".")
	for what, c := range map[string]struct {
		ts                          *tickets
		form, session, ticket, work string
		at                          time.Time
	}{
		"no ticket":                {&ts, "register", "session", "", "", later},
		"no work":                  {&ts, "register", "session", ticket, "", later},
		"work of another ticket":   {&ts, "register", "session", ts.issue("register", "session", start), work, later},
		"one answer missing":       {&ts, "register", "session", ticket, work[:strings.LastIndexByte(work, ',')], later},
		"one answer twice":         {&ts, "register", "session", ticket, strings.Repeat("0,", workParts-1) + "0", later},
		"an answer written oddly":  {&ts, "register", "session", ticket, "0" + work, later},
		"another form":             {&ts, "resend", "session", ticket, work, later},
		"another session":          {&ts, "register", "session2", ticket, work, later},
		"another program's ticket": {&other, "register", "session", ticket, work, later},
		"a later time written in":  {&ts, "register", "session", parts[0] + "." + strconv.FormatInt(later.UnixMilli(), 10) + "." + parts[2], work, later.Add(ticketLeast)},
		"too soon":                 {&ts, "register", "session", ticket, work, later.Add(-time.Millisecond)},
		"too late":                 {&ts, "register", "session", ticket, work, start.Add(ticketLife)},
		"from the future":          {&ts, "register", "session", ticket, work, start.Add(-time.Hour)},
	} {
		if c.ts.redeem(c.form, c.session, c.ticket, c.work, c.at) {
			t.Errorf("%s was let through", what)
		}
	}
	results := atOnce(8, func(int) error {
		if ts.redeem("register", "session", ticket, work, later) {
			return nil
		}
		return errors.New("used")
	})
	if got := tally(results); got[""] != 1 {
		t.Fatalf("one ticket used at once: %v", got)
	}
	// A full list refuses, and is emptied of what has ended.
	ts.used = map[string]time.Time{}
	for i := range mostUsedTickets {
		ts.used[strconv.Itoa(i)] = later.Add(time.Minute)
	}
	if ts.redeem("register", "session", ticket, work, later) {
		t.Fatal("a full list let one through")
	}
	if !ts.redeem("register", "session", ticket, work, later.Add(time.Minute)) || len(ts.used) != 1 {
		t.Fatalf("after the used ones ended: %d kept", len(ts.used))
	}
}

var ticketPattern = regexp.MustCompile(`data-ticket="([^"]+)"`)

// The two forms that can write to a stranger ask for the check; without it nothing is stored and
// nothing is mailed. The forms of members do not ask.
func TestSignUpNeedsTheCheck(t *testing.T) {
	a := newAPIServer(t)
	mails := 0
	a.handler.Service.send = func(string, string, string, string) error { mails++; return nil }
	now := time.Now()
	a.handler.WallClock = func() time.Time { return now }
	s := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
	accounts := func() (n int) {
		if err := a.db.QueryRow("SELECT COUNT(*) FROM members").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	send := func(action string, more url.Values) string {
		_, page := s.page(t, http.MethodGet, "action="+action, nil)
		ticket := ""
		if m := ticketPattern.FindStringSubmatch(page); m != nil {
			ticket = m[1]
		}
		form := url.Values{"csrf": {s.csrf}, "email": {"new@example.com"}, "terms": {"yes"}, "ticket": {ticket}, "work": {solveWork(ticket)}}
		for name, value := range more {
			form[name] = value
		}
		now = now.Add(ticketLeast)
		_, body := s.page(t, http.MethodPost, "action="+action, form)
		return body
	}
	const refused, sent = "Otomatik kayıtlara karşı", "e-posta yola çıktı"
	for _, action := range []string{"register", "resend"} {
		for what, more := range map[string]url.Values{"no work": {"work": {""}}, "no ticket": {"ticket": {""}}, "the trap filled": {trapField: {"x"}}} {
			if body := send(action, more); !strings.Contains(body, refused) || !strings.Contains(body, "data-ticket=") || !strings.Contains(body, `value="new@example.com"`) {
				t.Fatalf("%s, %s: %s", action, what, body)
			}
		}
	}
	if accounts() != 0 {
		t.Fatal("a refused form made an account")
	}
	for _, action := range []string{"register", "resend"} {
		if body := send(action, nil); !strings.Contains(body, sent) {
			t.Fatalf("%s: %s", action, body)
		}
	}
	if accounts() != 1 {
		t.Fatalf("%d accounts", accounts())
	}
	_, page := s.page(t, http.MethodGet, "action=register&lang=en", nil)
	if !strings.Contains(page, "<noscript>") || !strings.Contains(page, "?action=check.js") {
		t.Fatal("the page does not say that it needs scripts, or does not load its own")
	}
	for _, action := range []string{"login", "forgot"} {
		if _, page := s.page(t, http.MethodGet, "action="+action+"&lang=tr", nil); strings.Contains(page, "data-ticket") {
			t.Fatalf("%s asks for the check", action)
		}
	}
	if _, body := s.page(t, http.MethodPost, "action=forgot", url.Values{"csrf": {s.csrf}, "email": {"new@example.com"}}); !strings.Contains(body, sent) {
		t.Fatal("forgot without the check")
	}
	status, header, script := a.call(http.MethodGet, "check.js", "", nil)
	if status != 200 || header.Get("Content-Type") != "text/javascript; charset=UTF-8" || script != string(checkScript) {
		t.Fatalf("the script: %d %v", status, header)
	}
}

// The total of mails to strangers is held; a member's own mails and a member's reset are not.
func TestMailToStrangersIsHeld(t *testing.T) {
	h := newHarness(t)
	h.member("held@example.com", "held-password-1") // counts as the first
	signUp := func(i int) error { return h.s.Register(fmt.Sprintf("stranger%d@example.com", i), "tr") }
	next := 0
	hour := func(want int) {
		t.Helper()
		ok := 0
		for range strangerMailsPerHour + 5 {
			next++
			if err := signUp(next); err == nil {
				ok++
			} else if !errors.Is(err, ErrSignUpClosed) {
				t.Fatal(err)
			}
		}
		if ok != want {
			t.Fatalf("%d sign-ups in this hour, want %d", ok, want)
		}
	}
	hour(strangerMailsPerHour - 1)
	if got := h.count("SELECT COUNT(*) FROM members WHERE verified=0"); got != strangerMailsPerHour-1 {
		t.Fatalf("%d accounts: a refused sign-up left one", got)
	}
	// The answer is the same for an address that has an account.
	for _, address := range []string{"held@example.com", "stranger1@example.com", "nobody@example.com"} {
		if err := h.s.RequestToken(address, "verify", "tr"); !errors.Is(err, ErrSignUpClosed) {
			t.Fatalf("%s: %v", address, err)
		}
	}
	h.deliver()
	if err := h.s.RequestToken("held@example.com", "reset", "tr"); err != nil {
		t.Fatalf("a member's reset: %v", err)
	}
	if m := h.lastMail(); m.Email != "held@example.com" || m.Purpose != "reset" {
		t.Fatalf("the reset mail: %v", m)
	}
	h.now += 3600
	hour(strangerMailsPerHour)
	h.now += 3600
	hour(strangerMailsPerDay - 2*strangerMailsPerHour)
	h.now += 3600
	hour(0)
	h.now += 86400
	hour(strangerMailsPerHour)
}

// A reset goes to confirmed addresses only, and signing up with a member's address does not use up
// the member's resets.
func TestAResetNeverGoesToAStranger(t *testing.T) {
	h := newHarness(t)
	h.member("sure@example.com", "sure-password-12")
	if err := h.s.Register("unsure@example.com", "tr"); err != nil {
		t.Fatal(err)
	}
	h.deliver()
	before := len(h.mail)
	if err := h.s.RequestToken("unsure@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		_ = h.s.Register("sure@example.com", "tr")
	}
	if h.deliver(); len(h.mail) != before {
		t.Fatalf("mailed: %v", h.mail[before:])
	}
	if err := h.s.RequestToken("sure@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	if h.deliver(); len(h.mail) != before+1 {
		t.Fatal("no reset mail for the member")
	}
}

func TestUnconfirmedAccountsAreForgotten(t *testing.T) {
	h := newHarness(t)
	kept := h.member("confirmed@example.com", "confirmed-password-1")
	if err := h.s.Register("never@example.com", "tr"); err != nil {
		t.Fatal(err)
	}
	h.deliver()
	forget := func(want int64) {
		t.Helper()
		if err := h.s.forgetUnconfirmed(); err != nil {
			t.Fatal(err)
		}
		if got := h.count("SELECT COUNT(*) FROM members WHERE verified=0"); got != want {
			t.Fatalf("%d unconfirmed accounts, want %d", got, want)
		}
	}
	h.now += unconfirmedLife - 1
	forget(1)
	// Asked again at the last moment: the new link works to its end.
	if err := h.s.RequestToken("never@example.com", "verify", "tr"); err != nil {
		t.Fatal(err)
	}
	h.now++
	forget(1) // the mail waits
	h.deliver()
	h.now += linkLife - 1
	forget(1) // the link works
	h.now++
	forget(0)
	if must(h.s.MemberByEpoch(kept.ID, kept.Epoch)) == nil {
		t.Fatal("a confirmed account is gone")
	}
	if err := h.s.Register("never@example.com", "tr"); err != nil {
		t.Fatalf("signing up again: %v", err)
	}
}
