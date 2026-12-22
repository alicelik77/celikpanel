package support

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// smtpMailer hands a message to the configured mail server as the mailbox SMTPUser. It always uses TLS
// (STARTTLS, or TLS from the first byte on port 465), checked against SMTPTLSName, before the password
// is sent.
type smtpMailer struct {
	addr     string
	tlsName  string
	user     string
	password string
	implicit bool
	helo     string
	timeout  time.Duration
	roots    *x509.CertPool // nil: the system's certificate authorities
}

func newSMTPMailer(cfg Config) *smtpMailer {
	return &smtpMailer{
		addr: cfg.SMTPAddr, tlsName: cfg.SMTPTLSName, user: cfg.SMTPUser, password: cfg.SMTPPassword,
		implicit: cfg.ImplicitTLS, helo: domainOf(cfg.SMTPUser), timeout: cfg.SendTimeout,
	}
}

// sendError names the step at which the mail server did not take the message. Only the step is ever
// logged: the server's own words can hold addresses.
type sendError struct {
	stage string
	err   error
}

func (e *sendError) Error() string { return e.stage + ": " + e.err.Error() }
func (e *sendError) Unwrap() error { return e.err }

func stageOf(err error) string {
	var se *sendError
	if errors.As(err, &se) {
		return se.stage
	}
	return "unknown"
}

func fail(stage string, err error) error { return &sendError{stage: stage, err: err} }

func (m *smtpMailer) tlsConfig() *tls.Config {
	return &tls.Config{ServerName: m.tlsName, RootCAs: m.roots, MinVersion: tls.VersionTLS12}
}

func (m *smtpMailer) Send(from, to string, msg []byte) error {
	conn, err := net.DialTimeout("tcp", m.addr, 10*time.Second)
	if err != nil {
		return fail("connect", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(m.timeout))
	if m.implicit {
		tc := tls.Client(conn, m.tlsConfig())
		if err := tc.Handshake(); err != nil {
			return fail("tls", err)
		}
		conn = tc
	}
	c, err := smtp.NewClient(conn, m.tlsName)
	if err != nil {
		return fail("greeting", err)
	}
	defer c.Close()
	if err := c.Hello(m.helo); err != nil {
		return fail("hello", err)
	}
	if !m.implicit {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return fail("tls", errors.New("the mail server offers no STARTTLS, so the password is not sent"))
		}
		if err := c.StartTLS(m.tlsConfig()); err != nil {
			return fail("tls", err)
		}
	}
	if err := c.Auth(smtp.PlainAuth("", m.user, m.password, m.tlsName)); err != nil {
		return fail("sign_in", err)
	}
	if err := c.Mail(from); err != nil {
		return fail("sender", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fail("recipient", err)
	}
	w, err := c.Data()
	if err != nil {
		return fail("data", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fail("data", err)
	}
	if err := w.Close(); err != nil {
		return fail("data", err)
	}
	// The message is accepted once DATA ends with 250; a lost QUIT changes nothing.
	_ = c.Quit()
	return nil
}

func domainOf(address string) string { return address[strings.LastIndexByte(address, '@')+1:] }
