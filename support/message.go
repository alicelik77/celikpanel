package support

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The three mails. A header holds only fixed words, a report's number and checked addresses, never a
// word of a visitor; composeMail checks once more that none holds a line break.

// buildNoticeOfReport tells the operator about a new report: its number, kind, version, system, the first 300
// characters and the address of the desk. No picture and no e-mail address of the reporter.
func (s *Server) buildNoticeOfReport(rec *report, now time.Time) ([]byte, error) {
	lang := s.cfg.DeskLanguage
	get := func(key string, pairs ...string) string { return s.texts.get(lang, key, pairs...) }
	version := rec.Version
	if version == "" {
		version = get("mail.not_given")
	}
	var b strings.Builder
	b.WriteString(get("mail.new_intro", "number", rec.Number) + "\n\n")
	b.WriteString(get("desk.kind") + ": " + get("kind."+rec.Kind) + "\n")
	b.WriteString(get("desk.version") + ": " + version + "\n")
	b.WriteString(get("desk.system") + ": " + get("system."+rec.System) + "\n\n")
	b.WriteString(firstCharacters(rec.What, 300) + "\n\n")
	if s.cfg.Address != "" {
		b.WriteString(get("mail.open") + "\n" + s.cfg.Address + s.at("/desk/r/") + rec.Number + "\n")
	} else {
		b.WriteString(get("mail.open_desk", "desk", s.at("/desk")) + "\n")
	}
	return s.composeMail(s.cfg.To, get("mail.new_subject", "kind", get("kind."+rec.Kind), "number", rec.Number), strings.ToLower(rec.Number)+".report", b.String(), now)
}

// buildNoticeOfHeld tells the operator that suspicious reports wait: a count and an address, nothing of
// what anybody typed.
func (s *Server) buildNoticeOfHeld(waiting int, now time.Time) ([]byte, error) {
	lang := s.cfg.DeskLanguage
	n := strconv.Itoa(waiting)
	body := s.texts.get(lang, "mail.held_text", "n", n) + "\n"
	if s.cfg.Address != "" {
		body += s.cfg.Address + s.at("/desk?state=held\n")
	}
	body += "\n" + s.texts.get(lang, "mail.held_note") + "\n"
	return s.composeMail(s.cfg.To, s.texts.get(lang, "mail.held_subject", "n", n), randomID()+".held", body, now)
}

// buildReply is our answer to the reporter: our own words and the number, nothing of the report. The
// private link cannot be in it, and it says why.
func (s *Server) buildReply(rec *report, now time.Time) ([]byte, error) {
	get := func(key string, pairs ...string) string { return s.texts.get(rec.Lang, key, pairs...) }
	body := get("mail.reply_intro", "number", rec.Number) + "\n\n" + rec.ReplyMail.Text + "\n\n-- \n" +
		get("mail.reply_link") + "\n" + get("mail.reply_why") + "\n"
	return s.composeMail(rec.Email, get("mail.reply_subject", "number", rec.Number), randomID()+".reply", body, now)
}

func randomID() string {
	id := make([]byte, 8)
	_, _ = rand.Read(id)
	return hex.EncodeToString(id)
}

func firstCharacters(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

func (s *Server) composeMail(to, subject, id, body string, now time.Time) ([]byte, error) {
	if !validAddress(to) || !validAddress(s.cfg.SMTPUser) {
		return nil, errors.New("an address cannot be used")
	}
	var msg bytes.Buffer
	for _, h := range [][2]string{
		{"From", (&mail.Address{Name: "CelikPanel", Address: s.cfg.SMTPUser}).String()},
		{"To", (&mail.Address{Address: to}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", subject)},
		{"Message-ID", "<" + id + "@" + domainOf(s.cfg.SMTPUser) + ">"},
		{"Date", now.UTC().Format(time.RFC1123Z)},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		if strings.ContainsAny(h[1], "\r\n") || !utf8.ValidString(h[1]) {
			return nil, errors.New("a header value holds a line break")
		}
		msg.WriteString(h[0] + ": " + h[1] + "\r\n")
	}
	msg.WriteString("\r\n")
	qp := quotedprintable.NewWriter(&msg)
	if _, err := qp.Write([]byte(body)); err != nil {
		return nil, err
	}
	if err := qp.Close(); err != nil {
		return nil, err
	}
	return msg.Bytes(), nil
}
