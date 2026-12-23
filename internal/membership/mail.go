package membership

// Port of portal-membership/src/Mail.php (origin/main 2584a566e).
//
// Implicit TLS (SMTPS) with certificate and host-name verification and a signed-in mailbox; no
// plaintext and no other way after a failure. Every failure is mail_unavailable; neither
// SMTP diagnostics nor credentials enter an answer or a log; the log gets only which step failed.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/textproto"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// SMTPConfig is the mailbox the service sends from.
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}

// Mailer sends the service's mails.
type Mailer struct {
	Sender string
	// Greeting is the name given to the mail server, "" for localhost.
	Greeting string
	// SMTP nil: nothing can be sent.
	SMTP *SMTPConfig
	// RootCAs replaces the system roots; tests only (PHP's openssl.cafile).
	RootCAs *x509.CertPool
	// Log receives the step that failed, in the fixed words of this file: never an address,
	// a credential or the mail server's own text. nil keeps silent.
	Log func(string)
}

var (
	smtpHostPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9.-]*[A-Za-z0-9])?$`)
	greetingPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	lineBreak       = regexp.MustCompile(`[\r\n]`)
)

// greetingName is the host name of the site's address, or "" when that is not a name with a
// domain: an address of digits (the loopback development origin), or anything out of form.
func greetingName(origin string) string {
	u, err := url.Parse(origin)
	if err != nil {
		return ""
	}
	name := strings.ToLower(u.Hostname())
	if len(name) > 253 || !greetingPattern.MatchString(name) || net.ParseIP(name) != nil {
		return ""
	}
	return name
}

// Send delivers one plain-text mail, or answers mail_unavailable.
func (m Mailer) Send(recipient, subject, body string) error {
	if err := m.send(recipient, subject, body); err != nil {
		if m.Log != nil {
			m.Log("CelikPanel membership mail not sent: " + err.Error())
		}
		if errors.Is(err, errMailRefused) {
			return errors.Join(ErrMailUnavailable, errMailRefused)
		}
		return ErrMailUnavailable
	}
	return nil
}

func (m Mailer) send(recipient, subject, body string) error {
	for _, address := range []string{m.Sender, recipient} {
		if !validEmail(address) || lineBreak.MatchString(address) {
			return errors.New("invalid address")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if m.SMTP == nil {
		return errors.New("no SMTP settings")
	}
	if err := m.SMTP.check(); err != nil {
		return err
	}
	return m.smtpSend(ctx, recipient, m.message(recipient, subject, body))
}

// check refuses settings no mail server could be reached with; the error names none of them.
func (c *SMTPConfig) check() error {
	if len(c.Host) > 253 || !smtpHostPattern.MatchString(c.Host) || c.Port < 1 || c.Port > 65535 ||
		!validEmail(c.Username) || c.Password == "" || len(c.Password) > 1024 {
		return errors.New("membership: SMTP_HOST, SMTP_PORT, SMTP_USERNAME (a mail address) and SMTP_PASSWORD must be given together")
	}
	return nil
}

// message builds the mail: UTF-8, quoted-printable body, From "CelikPanel <sender>".
func (m Mailer) message(recipient, subject, body string) []byte {
	var b bytes.Buffer
	header := func(name, value string) { b.WriteString(name + ": " + value + "\r\n") }
	header("Date", time.Now().UTC().Format(time.RFC1123Z))
	domain := m.Sender[strings.LastIndexByte(m.Sender, '@')+1:]
	var id [16]byte
	_, _ = rand.Read(id[:])
	header("Message-ID", "<"+hex.EncodeToString(id[:])+"@"+domain+">")
	header("To", recipient)
	header("From", "CelikPanel <"+m.Sender+">")
	header("Subject", mime.QEncoding.Encode("UTF-8", subject))
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=UTF-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")
	w := quotedprintable.NewWriter(&b)
	_, _ = w.Write([]byte(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")))
	_ = w.Close()
	return b.Bytes()
}

func (m Mailer) smtpSend(ctx context.Context, recipient string, message []byte) error {
	c := m.SMTP
	deadline, _ := ctx.Deadline()
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	config := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12, RootCAs: m.RootCAs}
	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(c.Host, itoa(c.Port)), config)
	if err != nil {
		return errors.New("no connection to SMTP_HOST, or its certificate is not valid for that name")
	}
	defer conn.Close()
	_ = conn.SetDeadline(deadline)
	client, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		return errors.New("the mail server did not greet")
	}
	defer client.Close()
	if err := client.Hello(cmp.Or(m.Greeting, "localhost")); err != nil {
		return errors.New("the mail server refused the greeting")
	}
	// PLAIN where it is offered (a CelikPanel mail server offers only that), LOGIN otherwise.
	// Both carry the password as it is, inside the verified TLS connection.
	ok, offered := client.Extension("AUTH")
	if !ok {
		return errors.New("the mail server offers no sign-in")
	}
	var signIn smtp.Auth = loginAuth{username: c.Username, password: c.Password}
	if slices.Contains(strings.Fields(strings.ToUpper(offered)), "PLAIN") {
		signIn = smtp.PlainAuth("", c.Username, c.Password, c.Host)
	}
	if err := client.Auth(signIn); err != nil {
		_ = client.Quit()
		return errors.New("the mail server refused SMTP_USERNAME and SMTP_PASSWORD")
	}
	if err := client.Mail(m.Sender); err != nil {
		return errors.New("the mail server refused the sender (MAIL_SENDER must be the mailbox that signs in)")
	}
	if err := client.Rcpt(recipient); err != nil {
		return refused("the mail server refused the recipient", err)
	}
	w, err := client.Data()
	if err != nil {
		return errors.New("the mail server did not take the message")
	}
	if _, err := w.Write(message); err != nil {
		return errors.New("the mail server did not take the message")
	}
	if err := w.Close(); err != nil {
		return refused("the mail server did not take the message", err)
	}
	_ = client.Quit()
	return nil
}

// refused names the step; a 5xx answer to it is for good.
func refused(step string, err error) error {
	var answer *textproto.Error
	if errors.As(err, &answer) && answer.Code >= 500 {
		return fmt.Errorf("%s: %w", step, errMailRefused)
	}
	return errors.New(step)
}

// loginAuth is SMTP AUTH LOGIN (net/smtp has PLAIN and CRAM-MD5 only). It refuses
// to answer outside TLS.
type loginAuth struct{ username, password string }

func (a loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("unencrypted connection")
	}
	return "LOGIN", nil, nil
}

func (a loginAuth) Next(challenge []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(challenge))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}
	return nil, errors.New("unexpected challenge")
}

func itoa(n int) string {
	var b [20]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			break
		}
	}
	return string(b[i:])
}
