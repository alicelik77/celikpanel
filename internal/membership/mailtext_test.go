package membership

import (
	"bytes"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"testing"
	"time"
)

// readMail gives the subject and the text as a mail program shows them.
func readMail(t *testing.T, raw []byte) (subject, body string) {
	t.Helper()
	message, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	subject, err = new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil {
		t.Fatal(err)
	}
	return subject, strings.ReplaceAll(string(text), "\r\n", "\n")
}

// mailLink is the link in the text of a mail.
func mailLink(purpose, token, lang string) string {
	_, body := mailText("https://example.test", purpose, token, lang)
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "https://example.test/") {
			return line
		}
	}
	return ""
}

func TestEachMailIsInOneLanguage(t *testing.T) {
	const origin = "https://example.test"
	token := strings.Repeat("ab", 32)
	m := Mailer{Sender: "noreply@example.test"}
	turkish, english := []string{"Merhaba", "bağlantı", "Bağlantı", "parola", "geçerlidir", "hesap"}, []string{"Hello", "link", "password", "account", "valid", "you"}
	for _, c := range []struct {
		purpose, lang, subject, link string
		says                         []string
	}{
		{"verify", "tr", "CelikPanel: e-posta adresinizi doğrulayın", origin + "/account/?action=verify&lang=tr#token=" + token, []string{"hesap oluşturuldu", "30 dakika geçerlidir", "siz oluşturmadıysanız", "3 gün sonra silinir"}},
		{"verify", "en", "CelikPanel: confirm your email address", origin + "/account/?action=verify&lang=en#token=" + token, []string{"account was created", "valid for 30 minutes", "If you did not create", "deleted after 3 days"}},
		{"reset", "tr", "CelikPanel: parolanızı yenileyin", origin + "/account/?action=reset&lang=tr#token=" + token, []string{"parola yenileme istendi", "30 dakika geçerlidir", "siz istemediyseniz"}},
		{"reset", "en", "CelikPanel: reset your password", origin + "/account/?action=reset&lang=en#token=" + token, []string{"password reset was requested", "valid for 30 minutes", "If you did not request"}},
		{"changed", "tr", "CelikPanel: parolanız değiştirildi", origin + "/account/?action=forgot&lang=tr", []string{"parolası değiştirildi", "Siz değiştirmediyseniz"}},
		{"changed", "en", "CelikPanel: your password was changed", origin + "/account/?action=forgot&lang=en", []string{"was changed", "If you did not"}},
	} {
		written := token
		if c.purpose == "changed" {
			written = ""
		}
		writtenSubject, writtenBody := mailText(origin, c.purpose, written, c.lang)
		raw := m.message("member@example.test", writtenSubject, writtenBody)
		for _, line := range strings.Split(string(raw), "\r\n") {
			if len(line) > 76 && !strings.HasPrefix(line, "Message-ID") {
				t.Errorf("%s %s: a line of %d: %q", c.purpose, c.lang, len(line), line)
			}
		}
		subject, body := readMail(t, raw)
		if subject != c.subject {
			t.Errorf("%s %s: subject %q", c.purpose, c.lang, subject)
		}
		start, home, other := "Merhaba,\n\n", "https://celikpanel.net\n", english
		if c.lang == "en" {
			start, home, other = "Hello,\n\n", "https://celikpanel.net/en/\n", turkish
			if strings.ContainsAny(subject+body, "çğıöşüÇĞİÖŞÜ") {
				t.Errorf("%s en: Turkish letters: %s", c.purpose, body)
			}
		}
		if !strings.HasPrefix(body, start) || !strings.HasSuffix(body, "\n\nCelikPanel\n"+home) {
			t.Errorf("%s %s: greeting or closing: %s", c.purpose, c.lang, body)
		}
		if strings.Count(body, "\n"+c.link+"\n") != 1 || strings.Count(body, origin) != 1 {
			t.Errorf("%s %s: the link does not stand once on a line of its own: %s", c.purpose, c.lang, body)
		}
		for _, words := range c.says {
			if !strings.Contains(body, words) {
				t.Errorf("%s %s does not say %q: %s", c.purpose, c.lang, words, body)
			}
		}
		for _, word := range other {
			if strings.Contains(strings.ReplaceAll(body, c.link, ""), word) {
				t.Errorf("%s %s says %q: %s", c.purpose, c.lang, word, body)
			}
		}
	}
	// What a visitor sends is never taken over.
	for _, lang := range []string{"", "de", "TR", "tr\r\nBcc: x@example.test"} {
		subject, body := mailText(origin, "reset", token, lang)
		if wantSubject, wantBody := mailText(origin, "reset", token, "en"); subject != wantSubject || body != wantBody {
			t.Errorf("language %q: %q", lang, subject)
		}
	}
}

// The member's way through the pages, in each language: every mail is in the language of the page
// that caused it, and the notice after asking for a mail is the same for every address.
func TestMailsFollowTheLanguageOfThePage(t *testing.T) {
	const known = "api@example.com"
	const createTR, createEN = "Hesabınız yoksa e-posta gelmez; önce hesap oluşturun.", "If you have no account, no email comes; create an account first."
	for _, c := range []struct{ lang, create, other string }{{"tr", createTR, createEN}, {"en", createEN, createTR}} {
		t.Run(c.lang, func(t *testing.T) {
			a := newAPIServer(t)
			a.issueKey() // makes the member
			service := a.handler.Service
			type sent struct{ email, purpose, token, lang string }
			var mails []sent
			service.send = func(email, purpose, token, lang string) error {
				mails = append(mails, sent{email, purpose, token, lang})
				return nil
			}
			now := time.Now()
			a.handler.WallClock = func() time.Time { return now }
			s := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
			post := func(action string, form url.Values) string {
				_, page := s.page(t, http.MethodGet, "action="+action+"&lang="+c.lang, nil)
				form.Set("csrf", s.csrf)
				if m := ticketPattern.FindStringSubmatch(page); m != nil {
					form.Set("ticket", m[1])
					form.Set("work", solveWork(m[1]))
					now = now.Add(ticketLeast)
				}
				_, body := s.page(t, http.MethodPost, "action="+action+"&lang="+c.lang, form)
				return body
			}
			last := func(email, purpose string) string {
				t.Helper()
				for {
					if handled, err := service.deliverNext(nil); err != nil {
						t.Fatal(err)
					} else if !handled {
						break
					}
				}
				if len(mails) == 0 {
					t.Fatalf("no mail; %s was due", purpose)
				}
				m := mails[len(mails)-1]
				if m.email != email || m.purpose != purpose || m.lang != c.lang {
					t.Fatalf("%s to %s in %s was due, sent: %v", purpose, email, c.lang, m)
				}
				mails = nil
				return m.token
			}

			body := post("register", url.Values{"email": {"new@example.com"}, "terms": {"yes"}})
			if !strings.Contains(body, `role="status"`) || strings.Contains(body, c.create) {
				t.Fatalf("after signing up: %s", body)
			}
			last("new@example.com", "verify")
			// csrf and form tickets differ from page to page; the notice is what is compared.
			notice := func(body string) string {
				_, rest, _ := strings.Cut(body, `role="status">`)
				text, _, _ := strings.Cut(rest, "</p>")
				return text
			}
			for action, eligible := range map[string]string{"forgot": known, "resend": "new@example.com"} {
				told := notice(post(action, url.Values{"email": {eligible}}))
				if !strings.HasSuffix(told, c.create) || strings.Contains(told, c.other) {
					t.Fatalf("%s: %q", action, told)
				}
				purpose := map[string]string{"forgot": "reset", "resend": "verify"}[action]
				token := last(eligible, purpose)
				if stranger := notice(post(action, url.Values{"email": {"nobody@example.com"}})); stranger != told {
					t.Fatalf("%s tells the addresses apart: %q and %q", action, told, stranger)
				}
				if handled, err := service.deliverNext(nil); handled || err != nil || len(mails) != 0 {
					t.Fatalf("%s: a mail to a stranger: %v %v", action, mails, err)
				}
				if action == "forgot" {
					// The link in a browser that was never here: the page, its form and what follows
					// are in the mail's language.
					link, _, _ := strings.Cut(strings.TrimPrefix(mailLink("reset", token, c.lang), "https://example.test/account/?"), "#")
					elsewhere := &signedIn{a: a, client: &http.Client{Timeout: 30 * time.Second, Jar: newJar()}}
					_, page := elsewhere.page(t, http.MethodGet, link, nil)
					if !strings.Contains(page, `<html lang="`+c.lang+`"`) || !strings.Contains(page, `action="/account/?action=reset&amp;lang=`+c.lang+`"`) || !strings.Contains(page, `id="email-token"`) {
						t.Fatalf("the page behind the link: %s", page)
					}
					_, after := elsewhere.page(t, http.MethodPost, link, url.Values{"csrf": {elsewhere.csrf}, "token": {token}, "password": {"chosen-password-0"}})
					if want := messages["password_reset"][map[string]int{"tr": 0, "en": 1}[c.lang]]; notice(after) != want {
						t.Fatalf("after the new password: %s", after)
					}
					last(known, "changed")
					post("forgot", url.Values{"email": {known}})
					token = last(known, "reset")
					post("reset", url.Values{"token": {token}, "password": {"chosen-password-1"}})
					last(known, "changed")
				}
			}
			post("login", url.Values{"email": {known}, "password": {"chosen-password-1"}})
			s.page(t, http.MethodGet, "action=account&lang="+c.lang, nil)
			s.page(t, http.MethodPost, "action=password&lang="+c.lang, url.Values{"csrf": {s.csrf}, "password": {"chosen-password-1"}, "new-password": {"chosen-password-2"}})
			last(known, "changed")
		})
	}
}

// A retry keeps the language, the latest request decides it, and a program started again in
// between, which does not know it, writes English.
func TestAWaitingMailKeepsItsLanguage(t *testing.T) {
	h := newHarness(t)
	const email = "wait@example.com"
	h.member(email, "waiting-password-1")
	var langs []string
	away := func(_, _, _, lang string) error { langs = append(langs, lang); return ErrMailUnavailable }
	h.sendWith(away)
	ask := func(lang string) {
		t.Helper()
		if err := h.s.RequestToken(email, "reset", lang); err != nil {
			t.Fatal(err)
		}
		h.deliver()
	}
	ask("tr")
	h.now += mailWaits[0]
	h.deliver()
	ask("en")
	ask("tr")
	h.s = h.open()
	h.sendWith(away)
	h.now += mailWaits[0]
	h.deliver()
	if got := strings.Join(langs, " "); got != "tr tr en tr en" {
		t.Fatalf("languages: %s", got)
	}

	ask("tr")
	h.now += mailLife - 1
	h.s.languages.forget(h.now)
	if len(h.s.languages.asked) != 1 {
		t.Fatal("forgotten while the mail may still wait")
	}
	h.now++
	h.s.languages.forget(h.now)
	if len(h.s.languages.asked) != 0 {
		t.Fatal("kept for ever")
	}
}
