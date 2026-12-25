package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Account mail (v0.1.0-alpha.114, P6): the messages the panel itself sends to
// a person about their account - a password reset link, an invitation, an
// address confirmation and a notice that the address changed.
//
// The panel has no mail system of its own and adds no outside dependency.
// Until alpha.125 it handed each message to the server's own mail system over
// SMTP on the loopback address (127.0.0.1:25) without a password, which
// Postfix relayed only because loopback was in permit_mynetworks. That is the
// passwordless path the owner closed for every sender on 4 Nov 2026
// (mail_passwordless_handlers.go), so the panel now asks the Agent to hand the
// message to Postfix's own sendmail command as root (Agent.SendAccountMailV1;
// authorized_submit_users keeps root). The panel process runs with
// NoNewPrivileges, so it cannot run the setgid sendmail itself. Whether a mail
// system is there is still read by one EHLO on 127.0.0.1:25, which sends
// nothing. Nothing is configured,
// started or changed on the mail system: when no mail system answers there,
// or the panel has no public address for its links, or no sender domain is
// known, the feature says so (accountMailStatus.Reason) and the screens give
// the person who can act the other way: an administrator sets a temporary
// password, or the inviter copies the invitation link.
//
// A message accepted by the local mail system is "handed over", not
// "delivered": whether it reached the inbox is not known to the panel.
//
// Hesap postası: panel kendi posta sistemine sahip değildir; iletiyi
// sunucunun kendi posta sistemine 127.0.0.1:25 üzerinden SMTP ile verir.
// Posta sisteminde hiçbir şey yapılandırılmaz. Posta sistemi yanıt vermezse,
// bağlantılar için panel adresi yoksa ya da gönderen alan adı bilinmiyorsa
// özellik bunu söyler ve ekran işi yapabilecek kişiye öteki yolu gösterir.
// Yerel posta sisteminin kabul ettiği ileti "teslim edildi" değil
// "posta sistemine verildi" sayılır.

const (
	accountMailReasonNoPanelAddress = "no_panel_address"
	accountMailReasonNoSender       = "no_sender"
	accountMailReasonNoMailServer   = "no_mail_server"

	accountMailStatusTTL = time.Minute
)

// accountMailRelayAddress is where the probe asks whether a mail system answers.
var accountMailRelayAddress = "127.0.0.1:25"

// Replaced by tests only. Production reads the active panel certificate's
// name; the port is the configured panel port (CELIKPANEL_LISTEN), never a
// constant.
var (
	accountLinkPanelHost = panelCertificateHostname
	accountMailProbe     = probeLocalSMTP
	// accountMailSend is nil in production: the Agent hands the message over
	// (sendAccountMailViaAgent). Tests set it.
	accountMailSend      func(ctx context.Context, from, to string, message []byte) error
	accountMailStatusNow = time.Now
)

// accountMailStatus is what any screen may know: whether account mail can be
// sent from this server and, when not, why. It names no address.
type accountMailStatus struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// accountMailSetup is the server-side whole: where links point and who sends.
type accountMailSetup struct {
	accountMailStatus
	baseURL string
	from    string
	domain  string
	host    string
}

var accountMailCache struct {
	mu      sync.Mutex
	checked time.Time
	probeOK bool
}

// resetAccountMailCache forgets the last probe (tests, and after a failed send).
func resetAccountMailCache() {
	accountMailCache.mu.Lock()
	accountMailCache.checked = time.Time{}
	accountMailCache.mu.Unlock()
}

// accountMailSetup resolves the link address and the sender, then whether a
// mail system answers on the loopback address (cached for a minute so a
// public status read never becomes a probe per request).
func (p *Panel) accountMailSetup(ctx context.Context) accountMailSetup {
	setup := accountMailSetup{}
	host := strings.TrimSpace(accountLinkPanelHost())
	if canonical, err := hostname.CanonicalFQDN(host); err == nil && host != "" {
		setup.host = canonical
		setup.baseURL = "https://" + net.JoinHostPort(canonical, strconv.Itoa(panelPort()))
	}
	setup.domain = p.accountMailSenderDomain(ctx, setup.host)
	if setup.domain != "" {
		setup.from = "no-reply@" + setup.domain
		if _, err := mutationpayload.CanonicalContactEmail(setup.from); err != nil {
			setup.from, setup.domain = "", ""
		}
	}
	switch {
	case setup.baseURL == "":
		setup.Reason = accountMailReasonNoPanelAddress
		return setup
	case setup.from == "":
		setup.Reason = accountMailReasonNoSender
		return setup
	}
	accountMailCache.mu.Lock()
	defer accountMailCache.mu.Unlock()
	now := accountMailStatusNow()
	if accountMailCache.checked.IsZero() || now.Sub(accountMailCache.checked) >= accountMailStatusTTL {
		probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		accountMailCache.probeOK = accountMailProbe(probeCtx) == nil
		cancel()
		accountMailCache.checked = now
	}
	if !accountMailCache.probeOK {
		setup.Reason = accountMailReasonNoMailServer
		return setup
	}
	setup.Available = true
	return setup
}

// accountMailSenderDomain: the owner's main domain from server setup (its SPF
// and DKIM name this server), else the saved mail host name, else the panel's
// own name. No address is invented when none of them is known.
func (p *Panel) accountMailSenderDomain(ctx context.Context, panelHost string) string {
	candidates := []string{}
	if p != nil && p.db != nil {
		if state, err := p.loadServerSetup(ctx); err == nil {
			candidates = append(candidates, state.Draft.MainDomain)
		}
		candidates = append(candidates, p.setting(ctx, settingMailHostname))
	}
	candidates = append(candidates, panelHost)
	for _, candidate := range candidates {
		if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(candidate)); err == nil && candidate != "" {
			return canonical
		}
	}
	return ""
}

// probeLocalSMTP reads the greeting and answers one EHLO; it sends nothing.
func probeLocalSMTP(ctx context.Context) error {
	client, conn, err := dialLocalSMTP(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer client.Close()
	if err := client.Hello("localhost"); err != nil {
		return err
	}
	return client.Quit()
}

func dialLocalSMTP(ctx context.Context) (*smtp.Client, net.Conn, error) {
	host, _, err := net.SplitHostPort(accountMailRelayAddress)
	if err != nil {
		return nil, nil, err
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return nil, nil, errors.New("account mail is handed only to a loopback mail system")
	}
	conn, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp", accountMailRelayAddress)
	if err != nil {
		return nil, nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(30 * time.Second)
	}
	if err := conn.SetDeadline(deadline); err != nil {
		conn.Close()
		return nil, nil, err
	}
	client, err := smtp.NewClient(conn, "localhost")
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	return client, conn, nil
}

// sendAccountMailViaAgent hands one message to Postfix's sendmail command,
// run by the Agent as root.
func (p *Panel) sendAccountMailViaAgent(ctx context.Context, from, to string, message []byte) error {
	var resp transport.SendAccountMailResponse
	if err := p.callAgentContext(ctx, "Agent.SendAccountMailV1",
		&transport.SendAccountMailRequest{From: from, To: to, Message: message}, &resp); err != nil {
		return err
	}
	if !resp.Sent {
		return fmt.Errorf("account mail was not handed over: %s", resp.Error)
	}
	return nil
}

// accountMailKind names one of the four messages.
type accountMailKind string

const (
	accountMailReset        accountMailKind = "password_reset"
	accountMailInvitation   accountMailKind = "invitation"
	accountMailVerify       accountMailKind = "email_verify"
	accountMailEmailChanged accountMailKind = "email_changed"
	// accountMailSecurityNotice (alpha.117, D-043): a security emergency
	// notice; its subject and body are written by security_emergency_notices.go.
	accountMailSecurityNotice accountMailKind = "security_notice"
	// accountMailUsageNotice (alpha.118, D-044): a traffic or disk notice;
	// its subject and body are written by usage_limits.go.
	accountMailUsageNotice accountMailKind = "usage_notice"
	// accountMailAlert (alpha.127): a monitoring alert; its subject and body
	// are written by monitoring_alerts.go.
	accountMailAlert accountMailKind = "monitoring_alert"
	// accountMailAccountNotice (alpha.128): an account notice (a
	// subscription's end date, and other features' notices); its subject and
	// body are written by account_notices.go.
	accountMailAccountNotice accountMailKind = "account_notice"
	// accountMailMailboxRecovery (alpha.130): a mailbox recovery message; its
	// subject and body are written by mailbox_recovery_mail.go.
	accountMailMailboxRecovery accountMailKind = "mailbox_recovery"
)

type accountMailContent struct {
	kind     accountMailKind
	lang     string
	username string
	inviter  string
	link     string
	subject  string
	body     string
}

// accountMailLang is the language of a letter: one the panel offers, else English.
func accountMailLang(raw string) string {
	return languages.Of(raw)
}

// accountMailText returns the subject and the body; the words are in
// internal/languages/texts. Every value placed in them is checked by the caller:
// user names pass auth.ValidateUsername, the link is built here from the panel's
// own address and a URL-safe token.
func accountMailText(content accountMailContent, host string) (string, string) {
	key := "account."
	switch content.kind {
	case accountMailSecurityNotice, accountMailUsageNotice, accountMailAlert, accountMailAccountNotice, accountMailMailboxRecovery:
		return content.subject, content.body
	case accountMailReset:
		key += "reset"
	case accountMailInvitation:
		key += "invitation"
	case accountMailVerify:
		key += "verify"
	default: // accountMailEmailChanged
		key += "emailChanged"
	}
	return languages.Text(content.lang, key+".subject"),
		languages.Text(content.lang, key+".body", "host", host, "user", content.username, "inviter", content.inviter, "link", content.link)
}

// buildAccountMail writes the complete message. No header carries a value
// that could hold a line break: the recipient passed the address validator,
// the subject is encoded and fixed text.
func buildAccountMail(setup accountMailSetup, to string, content accountMailContent, now time.Time) ([]byte, error) {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(setup.from, "\r\n") {
		return nil, errors.New("invalid mail header value")
	}
	subject, body := accountMailText(content, setup.host)
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, err
	}
	var message bytes.Buffer
	header := func(name, value string) {
		message.WriteString(name + ": " + value + "\r\n")
	}
	header("From", "CelikPanel <"+setup.from+">")
	header("To", "<"+to+">")
	// One coded word a line: a long subject in Russian or Chinese would otherwise pass
	// the 998 bytes a line of a letter may have.
	header("Subject", strings.ReplaceAll(mime.QEncoding.Encode("utf-8", subject), "?= =?", "?=\r\n =?"))
	header("Date", now.UTC().Format(time.RFC1123Z))
	header("Message-ID", "<"+hex.EncodeToString(idBytes)+"@"+setup.domain+">")
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=UTF-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	header("Auto-Submitted", "auto-generated")
	message.WriteString("\r\n")
	encoder := quotedprintable.NewWriter(&message)
	if _, err := encoder.Write([]byte(strings.ReplaceAll(body, "\n", "\r\n") + "\r\n")); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return message.Bytes(), nil
}

// sendAccountMail builds and hands over one message. A refused hand-over
// forgets the cached probe so the next status read looks again.
func (p *Panel) sendAccountMail(ctx context.Context, setup accountMailSetup, to string, content accountMailContent) error {
	if !setup.Available {
		return fmt.Errorf("account mail unavailable: %s", setup.Reason)
	}
	message, err := buildAccountMail(setup, to, content, time.Now())
	if err != nil {
		return err
	}
	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	send := accountMailSend
	if send == nil {
		send = p.sendAccountMailViaAgent
	}
	if err := send(sendCtx, setup.from, to, message); err != nil {
		resetAccountMailCache()
		return err
	}
	return nil
}
