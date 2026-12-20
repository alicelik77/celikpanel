package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The old server's side of copying mail (mail_copy_rpc.go): the address
// check, the TLS connection with its certificate checked against the typed
// name, the sign-in, and a small IMAP reader. It reads only: EXAMINE, never
// SELECT; BODY.PEEK, never BODY; no STORE, EXPUNGE, APPEND, COPY, MOVE,
// CREATE, DELETE, RENAME or SUBSCRIBE is ever written by this file.
//
// Eski sunucu tarafı: adres denetimi, adı doğrulanan TLS, oturum açma ve
// küçük bir IMAP okuyucu. Yalnız okur.

const (
	mailCopyDialTimeout      = 15 * time.Second
	mailCopyHandshakeTimeout = 20 * time.Second
	mailCopyCommandTimeout   = 2 * time.Minute
	mailCopyMaxLiteral       = 64 << 20
	mailCopyMaxLine          = 1 << 20
)

// Seams for tests: they never resolve or reach real names.
var (
	mailCopyLookup = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return net.DefaultResolver.LookupIPAddr(ctx, host)
	}
	// mailCopyDial dials an address already judged public; the guard judges
	// it again on the socket itself.
	mailCopyDial = func(ctx context.Context, guard *netguard.Guard, addr netip.AddrPort) (net.Conn, error) {
		return guard.Dialer(mailCopyDialTimeout, 30*time.Second).DialContext(ctx, "tcp", addr.String())
	}
	mailCopyInterfaces = net.InterfaceAddrs
	// mailCopyRoots nil: the system's trusted authorities.
	mailCopyRoots *x509.CertPool
)

// mailCopyFailure is a classified failure with its reason code.
type mailCopyFailure struct {
	code, detail string
	certNames    []string
}

func (f *mailCopyFailure) Error() string { return f.code + ": " + f.detail }

func mailCopyFail(code, detail string) *mailCopyFailure {
	return &mailCopyFailure{code: code, detail: detail}
}

// mailCopyFailureOf returns the classified failure inside err, or an unknown
// one that names no secret.
func mailCopyFailureOf(err error) *mailCopyFailure {
	var f *mailCopyFailure
	if errors.As(err, &f) {
		return f
	}
	return mailCopyFail(transport.MailCopyCodeOldServerLost, "the connection to the old server ended unexpectedly")
}

// mailCopyGuard is the address rule for this run: this server's addresses
// (interfaces and the ones the Panel knows) are refused with every private,
// loopback, link-local, unique-local, multicast and unspecified address.
func mailCopyGuard(extra []string) (*netguard.Guard, error) {
	own, err := netguard.OwnAddresses(mailCopyInterfaces, extra...)
	if err != nil {
		return nil, mailCopyFail(transport.MailCopyCodeAddressRefused,
			"this server's own network addresses could not be read, so the old server's address could not be checked; nothing was sent")
	}
	return netguard.NewGuard(own), nil
}

// mailCopyResolve looks the name up once and judges every address it has:
// one address that is not a public address of another machine refuses the
// name. The caller connects to the addresses returned, never to the name.
func mailCopyResolve(ctx context.Context, host string, guard *netguard.Guard) ([]netip.Addr, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, netguard.LookupTimeout)
	resolved, err := mailCopyLookup(lookupCtx, host)
	cancel()
	if err != nil || len(resolved) == 0 {
		return nil, mailCopyFail(transport.MailCopyCodeNameNotFound, host+" does not resolve to an address")
	}
	var addrs []netip.Addr
	for _, ip := range resolved {
		addr, ok := netip.AddrFromSlice(ip.IP)
		if !ok {
			return nil, mailCopyFail(transport.MailCopyCodeAddressRefused, host+" resolves to an address that cannot be read")
		}
		addr = addr.Unmap()
		if err := guard.Allows(addr); err != nil {
			why := "a private, local or reserved address"
			if refused := netguard.Refused(err); refused != nil && refused.Verdict == netguard.ThisServer {
				why = "this server's own address"
			}
			return nil, mailCopyFail(transport.MailCopyCodeAddressRefused, host+" points to "+why+", so it is not connected to")
		}
		addrs = append(addrs, addr)
	}
	return addrs, nil
}

// mailCopyConnect dials the checked addresses in turn on port 993 and makes
// the TLS connection, the certificate checked against host. It returns the
// address that answered.
func mailCopyConnect(ctx context.Context, host string, addrs []netip.Addr, guard *netguard.Guard) (*imapClient, netip.Addr, error) {
	var conn net.Conn
	var used netip.Addr
	for _, addr := range addrs {
		c, err := mailCopyDial(ctx, guard, netip.AddrPortFrom(addr, transport.MailCopyPort))
		if err == nil {
			conn, used = c, addr
			break
		}
		if netguard.Refused(err) != nil {
			return nil, netip.Addr{}, mailCopyFail(transport.MailCopyCodeAddressRefused, host+" points to an address that is not connected to")
		}
	}
	if conn == nil {
		return nil, netip.Addr{}, mailCopyFail(transport.MailCopyCodePortClosed, "nothing answered on port 993 at "+host)
	}
	tlsConn := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12, RootCAs: mailCopyRoots})
	_ = tlsConn.SetDeadline(time.Now().Add(mailCopyHandshakeTimeout))
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = conn.Close()
		return nil, netip.Addr{}, mailCopyTLSFailure(host, err)
	}
	_ = tlsConn.SetDeadline(time.Time{})
	client := newIMAPClient(tlsConn)
	if err := client.greeting(); err != nil {
		_ = tlsConn.Close()
		return nil, netip.Addr{}, err
	}
	return client, used, nil
}

// mailCopyTLSFailure classifies a failed TLS handshake.
func mailCopyTLSFailure(host string, err error) error {
	var hostname x509.HostnameError
	if errors.As(err, &hostname) && hostname.Certificate != nil {
		names := append([]string(nil), hostname.Certificate.DNSNames...)
		if len(names) == 0 && hostname.Certificate.Subject.CommonName != "" {
			names = []string{hostname.Certificate.Subject.CommonName}
		}
		if len(names) > 20 {
			names = names[:20]
		}
		return &mailCopyFailure{code: transport.MailCopyCodeCertMismatch,
			detail: "the certificate on port 993 is for other names, not " + host, certNames: names}
	}
	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) {
		if invalid.Reason == x509.Expired {
			return mailCopyFail(transport.MailCopyCodeCertExpired, "the certificate of "+host+" has expired or is not valid yet")
		}
		return mailCopyFail(transport.MailCopyCodeCertNotTrusted, "the certificate of "+host+" is not valid")
	}
	var unknown x509.UnknownAuthorityError
	if errors.As(err, &unknown) {
		return mailCopyFail(transport.MailCopyCodeCertNotTrusted, "the certificate of "+host+" is self-signed or from an issuer that is not trusted")
	}
	return mailCopyFail(transport.MailCopyCodeTLSFailed, "port 993 at "+host+" does not speak TLS")
}

// ----- the IMAP reader -----

// imapClient is one connection. Responses are read with their literals.
type imapClient struct {
	conn net.Conn
	r    *bufio.Reader
	tag  int
	caps map[string]bool
}

func newIMAPClient(conn net.Conn) *imapClient {
	return &imapClient{conn: conn, r: bufio.NewReaderSize(conn, 64<<10), caps: map[string]bool{}}
}

func (c *imapClient) close() { _ = c.conn.Close() }

// imapResponse is one response: Tag ("*", "+" or a tag), the words after it
// and, for a status response (OK, NO, BAD, BYE, PREAUTH), its raw text.
type imapResponse struct {
	Tag    string
	Fields []any // atoms and strings are string; lists are []any
	Status string
	Text   string
}

func (c *imapClient) greeting() error {
	_ = c.conn.SetReadDeadline(time.Now().Add(mailCopyHandshakeTimeout))
	resp, err := readIMAPResponse(c.r)
	if err != nil || resp.Tag != "*" || resp.Status != "OK" {
		return mailCopyFail(transport.MailCopyCodeNotIMAP, "the server on port 993 did not greet as an IMAP server")
	}
	c.noteCapabilities(resp.Text)
	return nil
}

// noteCapabilities reads a [CAPABILITY ...] response code.
func (c *imapClient) noteCapabilities(text string) {
	if rest, ok := strings.CutPrefix(text, "[CAPABILITY "); ok {
		if end := strings.IndexByte(rest, ']'); end >= 0 {
			c.setCapabilities(strings.Fields(rest[:end]))
		}
	}
}

func (c *imapClient) setCapabilities(words []string) {
	c.caps = map[string]bool{}
	for _, word := range words {
		c.caps[strings.ToUpper(word)] = true
	}
}

// command sends one command (no literals) and collects its untagged answers.
func (c *imapClient) command(line string) ([]imapResponse, imapResponse, error) {
	c.tag++
	tag := "c" + strconv.Itoa(c.tag)
	_ = c.conn.SetDeadline(time.Now().Add(mailCopyCommandTimeout))
	if _, err := io.WriteString(c.conn, tag+" "+line+"\r\n"); err != nil {
		return nil, imapResponse{}, mailCopyFail(transport.MailCopyCodeOldServerLost, "the old server closed the connection")
	}
	var untagged []imapResponse
	for {
		resp, err := readIMAPResponse(c.r)
		if err != nil {
			return nil, imapResponse{}, mailCopyFail(transport.MailCopyCodeOldServerLost, "the old server closed the connection")
		}
		switch resp.Tag {
		case tag:
			c.noteCapabilities(resp.Text)
			return untagged, resp, nil
		case "*":
			if resp.Status == "BYE" {
				continue
			}
			if len(resp.Fields) > 0 && strings.EqualFold(fieldString(resp.Fields[0]), "CAPABILITY") {
				words := make([]string, 0, len(resp.Fields)-1)
				for _, f := range resp.Fields[1:] {
					words = append(words, fieldString(f))
				}
				c.setCapabilities(words)
			}
			untagged = append(untagged, resp)
		default:
			return nil, imapResponse{}, mailCopyFail(transport.MailCopyCodeNotIMAP, "the old server answered outside the IMAP protocol")
		}
	}
}

// imapQuote writes a quoted string (the value is already checked to hold no
// control character).
func imapQuote(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}

// login signs in. A refusal is a verified failure, except when the server
// says it could not check now ([UNAVAILABLE]).
func (c *imapClient) login(user string, password transport.MailCopySecret) error {
	if c.caps["LOGINDISABLED"] {
		return mailCopyFail(transport.MailCopyCodeSignInRefused, "the old server does not accept a sign-in with a password")
	}
	line := "LOGIN " + imapQuote(user) + " " + imapQuote(string(password))
	_, done, err := c.command(line)
	if err != nil {
		return err
	}
	switch done.Status {
	case "OK":
		if len(c.caps) == 0 || !c.caps["IMAP4REV1"] && !c.caps["IMAP4REV2"] {
			_, _, _ = c.command("CAPABILITY")
		}
		return nil
	case "NO":
		if strings.Contains(strings.ToUpper(done.Text), "[UNAVAILABLE]") {
			return mailCopyFail(transport.MailCopyCodeSignInUnavailable, "the old server could not check the sign-in now")
		}
		return mailCopyFail(transport.MailCopyCodeSignInRefused, "the old server refused the user name or password")
	}
	return mailCopyFail(transport.MailCopyCodeNotIMAP, "the old server did not accept the sign-in command")
}

func (c *imapClient) logout() {
	_, _, _ = c.command("LOGOUT")
	c.close()
}

// imapLayout is how the old server names folders: its hierarchy separator
// and the prefix of its personal folders ("" or for example "INBOX.").
type imapLayout struct {
	Separator string
	Prefix    string
}

// layout reads NAMESPACE, or LIST "" "" when the server has no NAMESPACE.
func (c *imapClient) layout() (imapLayout, error) {
	if c.caps["NAMESPACE"] {
		untagged, done, err := c.command("NAMESPACE")
		if err != nil {
			return imapLayout{}, err
		}
		if done.Status == "OK" {
			for _, resp := range untagged {
				if len(resp.Fields) >= 2 && strings.EqualFold(fieldString(resp.Fields[0]), "NAMESPACE") {
					if personal, ok := resp.Fields[1].([]any); ok && len(personal) > 0 {
						if first, ok := personal[0].([]any); ok && len(first) >= 2 {
							return imapLayout{Prefix: fieldString(first[0]), Separator: fieldString(first[1])}, nil
						}
					}
				}
			}
		}
	}
	untagged, _, err := c.command(`LIST "" ""`)
	if err != nil {
		return imapLayout{}, err
	}
	for _, resp := range untagged {
		if len(resp.Fields) >= 3 && strings.EqualFold(fieldString(resp.Fields[0]), "LIST") {
			return imapLayout{Separator: fieldString(resp.Fields[2])}, nil
		}
	}
	return imapLayout{Separator: "."}, nil
}

// imapFolder is one folder of the old server.
type imapFolder struct {
	Name     string
	NoSelect bool
}

func (c *imapClient) folders() ([]imapFolder, error) {
	untagged, done, err := c.command(`LIST "" "*"`)
	if err != nil {
		return nil, err
	}
	if done.Status != "OK" {
		return nil, mailCopyFail(transport.MailCopyCodeNotIMAP, "the old server did not list its folders")
	}
	var out []imapFolder
	for _, resp := range untagged {
		if len(resp.Fields) < 4 || !strings.EqualFold(fieldString(resp.Fields[0]), "LIST") {
			continue
		}
		folder := imapFolder{Name: fieldString(resp.Fields[3])}
		if flags, ok := resp.Fields[1].([]any); ok {
			for _, f := range flags {
				if s := strings.ToLower(fieldString(f)); s == `\noselect` || s == `\nonexistent` {
					folder.NoSelect = true
				}
			}
		}
		out = append(out, folder)
	}
	return out, nil
}

// examine opens a folder read-only and returns its message count.
func (c *imapClient) examine(name string) (int, error) {
	untagged, done, err := c.command("EXAMINE " + imapQuote(name))
	if err != nil {
		return 0, err
	}
	if done.Status != "OK" {
		return 0, nil
	}
	for _, resp := range untagged {
		if len(resp.Fields) >= 2 && strings.EqualFold(fieldString(resp.Fields[1]), "EXISTS") {
			n, _ := strconv.Atoi(fieldString(resp.Fields[0]))
			return n, nil
		}
	}
	return 0, nil
}

// imapMessage is one message's size and Message-ID ("" when it has none).
type imapMessage struct {
	Size      int64
	MessageID string
}

// messages reads every message's size and Message-ID in the folder opened by
// examine (BODY.PEEK: nothing is marked read).
func (c *imapClient) messages(count int) ([]imapMessage, error) {
	if count <= 0 {
		return nil, nil
	}
	untagged, done, err := c.command("FETCH 1:* (RFC822.SIZE BODY.PEEK[HEADER.FIELDS (MESSAGE-ID)])")
	if err != nil {
		return nil, err
	}
	if done.Status != "OK" {
		return nil, mailCopyFail(transport.MailCopyCodeNotIMAP, "the old server did not give the sizes of its messages")
	}
	out := make([]imapMessage, 0, count)
	for _, resp := range untagged {
		if len(resp.Fields) < 3 || !strings.EqualFold(fieldString(resp.Fields[1]), "FETCH") {
			continue
		}
		items, ok := resp.Fields[2].([]any)
		if !ok {
			continue
		}
		var msg imapMessage
		for i := 0; i+1 < len(items); i += 2 {
			key := strings.ToUpper(fieldString(items[i]))
			switch {
			case key == "RFC822.SIZE":
				msg.Size, _ = strconv.ParseInt(fieldString(items[i+1]), 10, 64)
			case strings.HasPrefix(key, "BODY["):
				msg.MessageID = headerMessageID(fieldString(items[i+1]))
			}
		}
		out = append(out, msg)
	}
	return out, nil
}

// headerMessageID is the Message-ID in a header block ("" when none).
func headerMessageID(block string) string {
	unfolded := strings.NewReplacer("\r\n ", " ", "\r\n\t", " ", "\n ", " ", "\n\t", " ").Replace(block)
	for _, line := range strings.Split(unfolded, "\n") {
		name, value, ok := strings.Cut(strings.TrimRight(line, "\r"), ":")
		if ok && strings.EqualFold(strings.TrimSpace(name), "message-id") {
			return normalizeMessageID(value)
		}
	}
	return ""
}

// normalizeMessageID: the <...> part, without spaces.
func normalizeMessageID(value string) string {
	value = strings.TrimSpace(value)
	if start := strings.IndexByte(value, '<'); start >= 0 {
		if end := strings.IndexByte(value[start:], '>'); end > 0 {
			value = value[start : start+end+1]
		}
	}
	return strings.Join(strings.Fields(value), "")
}

func fieldString(field any) string {
	if s, ok := field.(string); ok {
		return s
	}
	return ""
}

// ----- the response parser -----

var errIMAPSyntax = errors.New("imap: response outside the protocol")

// readIMAPResponse reads one response with its literals.
func readIMAPResponse(r *bufio.Reader) (imapResponse, error) {
	var resp imapResponse
	tag, err := readIMAPAtom(r)
	if err != nil {
		return resp, err
	}
	resp.Tag = tag
	if tag == "+" {
		text, err := readIMAPLineRest(r)
		resp.Text = text
		return resp, err
	}
	if err := expectIMAPSpace(r); err != nil {
		return resp, err
	}
	word, err := peekIMAPAtom(r)
	if err != nil {
		return resp, err
	}
	switch strings.ToUpper(word) {
	case "OK", "NO", "BAD", "BYE", "PREAUTH":
		_, _ = readIMAPAtom(r)
		resp.Status = strings.ToUpper(word)
		text, err := readIMAPLineRest(r)
		resp.Text = strings.TrimPrefix(text, " ")
		return resp, err
	case "CAPABILITY", "SEARCH", "ESEARCH", "ENABLED", "ID", "FLAGS":
	}
	fields, err := parseIMAPList(r, false, 0)
	resp.Fields = fields
	return resp, err
}

func expectIMAPSpace(r *bufio.Reader) error {
	b, err := r.ReadByte()
	if err != nil {
		return err
	}
	if b != ' ' {
		return errIMAPSyntax
	}
	return nil
}

// readIMAPLineRest reads to CRLF (a status response's text holds no literal).
func readIMAPLineRest(r *bufio.Reader) (string, error) {
	var out []byte
	for {
		chunk, prefix, err := r.ReadLine()
		if err != nil {
			return "", err
		}
		out = append(out, chunk...)
		if len(out) > mailCopyMaxLine {
			return "", errIMAPSyntax
		}
		if !prefix {
			return string(out), nil
		}
	}
}

func peekIMAPAtom(r *bufio.Reader) (string, error) {
	for n := 1; n <= 16; n++ {
		b, err := r.Peek(n)
		if err != nil {
			return string(b), nil
		}
		if c := b[n-1]; c == ' ' || c == '\r' || c == '(' || c == '[' {
			return string(b[:n-1]), nil
		}
	}
	return "", nil
}

func readIMAPAtom(r *bufio.Reader) (string, error) {
	var out []byte
	depth := 0
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		switch {
		case b == '[':
			depth++
		case b == ']' && depth > 0:
			depth--
		case depth == 0 && (b == ' ' || b == '(' || b == ')' || b == '\r'):
			_ = r.UnreadByte()
			if len(out) == 0 {
				return "", errIMAPSyntax
			}
			return string(out), nil
		case b == '\n':
			return "", errIMAPSyntax
		}
		out = append(out, b)
		if len(out) > mailCopyMaxLine {
			return "", errIMAPSyntax
		}
	}
}

// parseIMAPList reads fields to the end of the line (top) or to ")" (inner).
func parseIMAPList(r *bufio.Reader, inner bool, depth int) ([]any, error) {
	if depth > 16 {
		return nil, errIMAPSyntax
	}
	var out []any
	for {
		b, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		switch b {
		case ' ':
			continue
		case '\r':
			if inner {
				return nil, errIMAPSyntax
			}
			if nl, err := r.ReadByte(); err != nil || nl != '\n' {
				return nil, errIMAPSyntax
			}
			return out, nil
		case ')':
			if !inner {
				return nil, errIMAPSyntax
			}
			return out, nil
		case '(':
			list, err := parseIMAPList(r, true, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, list)
		case '"':
			s, err := readIMAPQuoted(r)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		case '{':
			s, err := readIMAPLiteral(r)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		default:
			_ = r.UnreadByte()
			atom, err := readIMAPAtom(r)
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(atom, "NIL") {
				out = append(out, nil)
			} else {
				out = append(out, atom)
			}
		}
		if len(out) > 1<<20 {
			return nil, errIMAPSyntax
		}
	}
}

func readIMAPQuoted(r *bufio.Reader) (string, error) {
	var out []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		switch b {
		case '"':
			return string(out), nil
		case '\\':
			if b, err = r.ReadByte(); err != nil {
				return "", err
			}
		case '\r', '\n':
			return "", errIMAPSyntax
		}
		out = append(out, b)
		if len(out) > mailCopyMaxLine {
			return "", errIMAPSyntax
		}
	}
}

func readIMAPLiteral(r *bufio.Reader) (string, error) {
	var digits []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if b == '}' {
			break
		}
		if b == '+' {
			continue
		}
		if b < '0' || b > '9' || len(digits) > 10 {
			return "", errIMAPSyntax
		}
		digits = append(digits, b)
	}
	n, err := strconv.Atoi(string(digits))
	if err != nil || n < 0 || n > mailCopyMaxLiteral {
		return "", errIMAPSyntax
	}
	if cr, err := r.ReadByte(); err != nil || cr != '\r' {
		return "", errIMAPSyntax
	}
	if lf, err := r.ReadByte(); err != nil || lf != '\n' {
		return "", errIMAPSyntax
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

// mailCopyDescribe is a short, secret-free text for a log line.
func mailCopyDescribe(host string, addr netip.Addr) string {
	return fmt.Sprintf("%s (%s)", host, addr)
}
