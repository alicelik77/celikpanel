package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The control client and the registration (slice S2b, part B, 11 December
// 2026; design docs/DBMANAGER-JOIN-DESIGN.md C.2-C.5, D.4).
//
// The client speaks HTTP/1.1 over a subscription's control Unix socket
// (/run/celikpanel-dbmanager/<sub>-control.sock), one connection per call
// (Connection: close), under one total deadline (connect, write, read) and
// with the door's bounds on answers: headers and body at most 64 KiB each.
// The request is written by hand, its head and then its body, so the body
// that carries a password exists in one byte slice that the caller clears
// after the write; nothing of it passes through a pooled buffer.
//
// /v1/register is part B's; /v1/end and /v1/touch are methods of the same
// client for part C, which queues and retries them.
//
// Nothing here logs a body, an answer, a binding or a password (a call that
// panicked logs one fixed sentence).
//
// Denetim istemcisi: aboneliğin denetim soketi üzerinden HTTP, tek bağlantı,
// tek süre sınırı, 64 KiB'lık yanıt sınırı; parola tek bir bayt diliminde
// yazılır ve hemen silinir.

const (
	// dbmControlAnswerMax bounds a control answer's body (design B.5).
	dbmControlAnswerMax = 64 << 10
	// dbmControlHeaderMax bounds a control answer's head.
	dbmControlHeaderMax = 64 << 10
	// dbmEndDeadline: an end's deadline (design C.5); dbmTouchDeadline is the
	// other control calls' (C.4).
	dbmEndDeadline = 25 * time.Second
	// dbmCodeStartUnknownText is DBM_START_UNKNOWN as a seam's code.
	dbmCodeStartUnknownText = "DBM_START_UNKNOWN"
)

// dbManagerControlSocket is a subscription's control socket; swapped by tests.
var dbManagerControlSocket = func(subscription int64) string {
	return sitesandbox.DBManagerSocketPath("control", subscription)
}

// dbmControlDial connects to a control socket; swapped by tests.
var dbmControlDial = func(ctx context.Context, path string) (net.Conn, error) {
	var dialer net.Dialer
	return dialer.DialContext(ctx, "unix", path)
}

// dbmControlFailure is why a control call has no answer.
type dbmControlFailure int

const (
	// dbmControlNotConnected: no connection was made (no socket file, or the
	// listener refused): nothing was sent.
	dbmControlNotConnected dbmControlFailure = iota + 1
	// dbmControlUnknown: the request may have been read (a deadline, a reset,
	// a connection closed before the answer).
	dbmControlUnknown
	// dbmControlBadAnswer: an answer came that the door does not read (not
	// HTTP, not JSON, over a bound).
	dbmControlBadAnswer
	// dbmControlRefused: the socket is there and refuses the panel (no right
	// to connect to it): nothing was sent.
	dbmControlRefused
)

type dbmControlError struct {
	failure dbmControlFailure
}

func (e *dbmControlError) Error() string {
	switch e.failure {
	case dbmControlNotConnected:
		return "the database tool's control socket did not take a connection"
	case dbmControlBadAnswer:
		return "the database tool's control answer is not one the door reads"
	case dbmControlRefused:
		return "the database tool's control socket refused the panel"
	}
	return "the database tool's control call has no known result"
}

func dbmControlFailureOf(err error) dbmControlFailure {
	var e *dbmControlError
	if errors.As(err, &e) {
		return e.failure
	}
	return dbmControlUnknown
}

// dbmControlClient is the door's client of the instances' control sockets.
// connected, when set, is called once the socket took the connection (before
// anything is written): the registration's moment for its window's epoch.
type dbmControlClient struct {
	connected func()
}

// call sends one POST with a JSON body to a subscription's control socket and
// returns the answer's status and body. body is written as it is and never
// kept; the caller clears it. The context's deadline is the call's one total
// deadline.
func (c dbmControlClient) call(ctx context.Context, subscription int64, path string, body []byte) (int, []byte, error) {
	conn, err := dbmControlDial(ctx, dbManagerControlSocket(subscription))
	if err == nil && c.connected != nil {
		c.connected()
	}
	if err != nil {
		if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) {
			return 0, nil, &dbmControlError{dbmControlRefused}
		}
		if errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ECONNREFUSED) {
			return 0, nil, &dbmControlError{dbmControlNotConnected}
		}
		if ctx.Err() == nil {
			var op *net.OpError
			if errors.As(err, &op) && op.Op == "dial" {
				// A connect that failed at once (a socket that is not a
				// socket, no right to it): nothing was sent.
				return 0, nil, &dbmControlError{dbmControlNotConnected}
			}
		}
		return 0, nil, &dbmControlError{dbmControlUnknown}
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	head := "POST " + path + " HTTP/1.1\r\nHost: control\r\nContent-Type: application/json\r\nContent-Length: " +
		strconv.Itoa(len(body)) + "\r\nConnection: close\r\n\r\n"
	if _, err := conn.Write([]byte(head)); err != nil {
		return 0, nil, &dbmControlError{dbmControlUnknown}
	}
	if _, err := conn.Write(body); err != nil {
		return 0, nil, &dbmControlError{dbmControlUnknown}
	}
	// The head is read within its own bound; the body's bound is added once
	// the head is read.
	bounded := &dbmBoundedReader{r: conn, n: dbmControlHeaderMax}
	reader := bufio.NewReaderSize(bounded, 4096)
	answer, err := http.ReadResponse(reader, nil)
	if err != nil {
		if bounded.cut {
			return 0, nil, &dbmControlError{dbmControlBadAnswer}
		}
		var netErr net.Error
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &netErr) || errors.Is(err, syscall.ECONNRESET) {
			if reader.Buffered() == 0 {
				return 0, nil, &dbmControlError{dbmControlUnknown}
			}
		}
		return 0, nil, &dbmControlError{dbmControlBadAnswer}
	}
	defer answer.Body.Close()
	bounded.n += dbmControlAnswerMax + 1
	data, err := io.ReadAll(io.LimitReader(answer.Body, dbmControlAnswerMax+1))
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) || errors.Is(err, syscall.ECONNRESET) {
			return 0, nil, &dbmControlError{dbmControlUnknown}
		}
		return 0, nil, &dbmControlError{dbmControlBadAnswer}
	}
	if len(data) > dbmControlAnswerMax {
		return 0, nil, &dbmControlError{dbmControlBadAnswer}
	}
	if media, _, err := mime.ParseMediaType(answer.Header.Get("Content-Type")); err != nil || media != "application/json" || !json.Valid(data) {
		return 0, nil, &dbmControlError{dbmControlBadAnswer}
	}
	return answer.StatusCode, data, nil
}

// dbmBoundedReader reads at most n more bytes; cut says a read was refused
// because the bound was reached.
type dbmBoundedReader struct {
	r   io.Reader
	n   int64
	cut bool
}

func (b *dbmBoundedReader) Read(p []byte) (int, error) {
	if b.n <= 0 {
		b.cut = true
		return 0, io.EOF
	}
	if int64(len(p)) > b.n {
		p = p[:b.n]
	}
	n, err := b.r.Read(p)
	b.n -= int64(n)
	return n, err
}

// callCleared is call for a body the caller hands over: the body is cleared
// (every byte set to zero) when the call returns, whatever its result.
func (c dbmControlClient) callCleared(ctx context.Context, subscription int64, path string, body []byte) (int, []byte, error) {
	defer clear(body)
	return c.call(ctx, subscription, path, body)
}

// dbmBindingBody is {"binding":"<binding>"} in a slice the caller clears.
func dbmBindingBody(binding string) []byte {
	body := make([]byte, 0, len(`{"binding":}`)+dbmJSONStringMax(binding))
	body = append(body, `{"binding":`...)
	body = dbmAppendJSONString(body, binding)
	return append(body, '}')
}

// dbmEndAnswer is /v1/end's answer: confirmed when ended is 1, or 0 with the
// binding remembered (design C.5).
type dbmEndAnswer struct {
	Ended      int  `json:"ended"`
	Remembered bool `json:"remembered"`
}

// Confirmed: the tool ended the binding's sign-in or keeps the binding so a
// late registration with it is refused.
func (a dbmEndAnswer) Confirmed() bool { return a.Ended == 1 || (a.Ended == 0 && a.Remembered) }

// End sends /v1/end for a binding (part C queues it, retries it and stops the
// instance when it stays unconfirmed). ctx carries dbmEndDeadline.
func (c dbmControlClient) End(ctx context.Context, subscription int64, binding string) (dbmEndAnswer, error) {
	status, data, err := c.callCleared(ctx, subscription, "/v1/end", dbmBindingBody(binding))
	if err != nil {
		return dbmEndAnswer{}, err
	}
	var answer dbmEndAnswer
	if status != http.StatusOK || dbmDecodeStrict(data, &answer) != nil || answer.Ended < 0 || answer.Ended > 1 {
		return dbmEndAnswer{}, &dbmControlError{dbmControlBadAnswer}
	}
	return answer, nil
}

// dbmTouchAnswer is /v1/touch's answer: touched 1 with the seconds left, or 0
// when no live sign-in holds the binding.
type dbmTouchAnswer struct {
	Touched int    `json:"touched"`
	Idle    *int64 `json:"idle,omitempty"`
	Life    *int64 `json:"life,omitempty"`
}

// Touch sends /v1/touch for a binding (part C counts its timeouts). ctx
// carries dbmTouchDeadline.
func (c dbmControlClient) Touch(ctx context.Context, subscription int64, binding string) (dbmTouchAnswer, error) {
	status, data, err := c.callCleared(ctx, subscription, "/v1/touch", dbmBindingBody(binding))
	if err != nil {
		return dbmTouchAnswer{}, err
	}
	var answer dbmTouchAnswer
	if status != http.StatusOK || dbmDecodeStrict(data, &answer) != nil || answer.Touched < 0 || answer.Touched > 1 {
		return dbmTouchAnswer{}, &dbmControlError{dbmControlBadAnswer}
	}
	return answer, nil
}

func dbmDecodeStrict(data []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(into); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("more than one value")
	}
	return nil
}

// ---- the registration (design C.2) ----

// dbmK is K: 32 random bytes made at the first registration of this panel
// process and kept in memory only, so panel_session and account mean nothing
// after a restart (when every instance is stopped anyway, C.6).
func (s *dbManagerState) dbmK() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.k == nil {
		k := make([]byte, 32)
		if _, err := rand.Read(k); err != nil {
			return nil, err
		}
		s.k = k
	}
	return s.k, nil
}

// dbmOpaque is base64url(HMAC-SHA256(K, label || 0 || value)) without padding.
func dbmOpaque(k []byte, label, value string) string {
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte(label))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// dbmConnections is every registration's bound of connections (MariaDB:
// decision of 10 December 2026; PostgreSQL too since slice S3, 13 December
// 2026; the tool's member "connections",
// celikdbmanager/internal/core/control/control.go:237-240, :590-599 at
// 47879fe: 1 or 2).
const dbmConnections = 2

// dbmDatabasesMax is the tool's bound on the list (panel.MaxDatabases).
const dbmDatabasesMax = 256

// dbmDatabasesQuery lists the other databases of the same subscription and
// database server on which the panel records a grant for the user, each
// belonging to its subscription through its domain as the target query
// requires (fix round 1: the same dbmDomainJoin and dbmDomainCondition).
const dbmDatabasesQuery = `
SELECT d.name
  FROM databases_v2 d
  JOIN database_user_grants g ON g.database_id = d.id
  ` + dbmDomainJoin + `
 WHERE g.user_id = ? AND d.subscription_id = ? AND d.server_id = ? AND d.id <> ?
   AND ` + dbmDomainCondition + `
 ORDER BY d.name`

// dbmDatabasesOf lists the databases registered with a window (design C.2):
// the target's own first, then dbmDatabasesQuery's, at most dbmDatabasesMax.
func (p *Panel) dbmDatabasesOf(ctx context.Context, t dbmTarget) ([]string, error) {
	others, err := p.dbmOtherDatabases(ctx, t)
	if err != nil {
		return nil, err
	}
	names := []string{t.Database}
	for _, name := range others {
		if len(names) >= dbmDatabasesMax {
			break
		}
		names = append(names, name)
	}
	return names, nil
}

// dbmOtherDatabases is dbmDatabasesQuery's whole answer (the sweep compares
// a window's list with it).
func (p *Panel) dbmOtherDatabases(ctx context.Context, t dbmTarget) ([]string, error) {
	if p.db == nil {
		return nil, errors.New("the panel's database is not open")
	}
	rows, err := p.db.GetDB().QueryContext(ctx, dbmDatabasesQuery, t.DatabaseUserID, t.Subscription, t.ServerID, t.DatabaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// dbmRegistrationBody writes the registration (design C.2) into one byte
// slice, sized before the first byte is written so it never grows (a grown
// slice would leave a copy of the password behind). The caller clears it.
func dbmRegistrationBody(k []byte, reg dbmRegistration, password string, databases []string) []byte {
	t := reg.Target
	strs := []string{
		reg.Binding, dbmOpaque(k, "cdm/panel_session", reg.PanelSessionHash), dbmOpaque(k, "cdm/account", strconv.Itoa(reg.UserID)),
	}
	body := make([]byte, 0, dbmRegistrationBodySize(reg, strs[1], strs[2], password, databases))
	member := func(name string) {
		if len(body) > 1 {
			body = append(body, ',')
		}
		body = dbmAppendJSONString(body, name)
		body = append(body, ':')
	}
	text := func(name, value string) {
		member(name)
		body = dbmAppendJSONString(body, value)
	}
	body = append(body, '{')
	text("binding", reg.Binding)
	text("panel_session", strs[1])
	text("account", strs[2])
	text("origin", reg.Origin)
	text("return_link", reg.ReturnLink)
	text("language", reg.Language)
	member("idle")
	body = strconv.AppendInt(body, reg.Idle, 10)
	member("life")
	body = strconv.AppendInt(body, reg.Life, 10)
	text("driver", t.Engine)
	text("name", t.Database)
	member("values")
	var values [][2]string
	if t.Engine == "mariadb" {
		values = [][2]string{{"via", "socket"}, {"socket", t.Socket}, {"user", t.User}}
	} else {
		values = [][2]string{{"via", "network"}, {"host", "127.0.0.1"}, {"port", strconv.Itoa(t.Port)}, {"tls", "off"},
			{"user", t.User}, {"database", t.Database}}
	}
	body = append(body, '{')
	for i, kv := range values {
		if i > 0 {
			body = append(body, ',')
		}
		body = dbmAppendJSONString(body, kv[0])
		body = append(body, ':')
		body = dbmAppendJSONString(body, kv[1])
	}
	body = append(body, '}')
	member("secrets")
	body = append(body, `{"password":`...)
	body = dbmAppendJSONString(body, password)
	body = append(body, '}')
	member("databases")
	body = append(body, '[')
	for i, name := range databases {
		if i > 0 {
			body = append(body, ',')
		}
		body = dbmAppendJSONString(body, name)
	}
	body = append(body, ']')
	// Slice S3 (the planner's decision 4): PostgreSQL registrations carry
	// the same bound (the tool's member is engine-neutral:
	// celikdbmanager/internal/core/control/control.go:555-556 at a32c4f5).
	member("connections")
	body = strconv.AppendInt(body, dbmConnections, 10)
	// The panel's look, each member without the other and only a listed word
	// (dbmanager_look.go); a registration without them ends as before.
	if reg.Look != "" {
		text("look", reg.Look)
	}
	if reg.Style != "" {
		text("style", reg.Style)
	}
	return append(body, '}')
}

// dbmRegistrationBodySize is the most bytes dbmRegistrationBody writes: each
// text at its longest escaped form, and 512 bytes for the member names, the
// fixed values and the two numbers.
func dbmRegistrationBodySize(reg dbmRegistration, panelSession, account, password string, databases []string) int {
	t := reg.Target
	size := 512
	for _, s := range []string{reg.Binding, panelSession, account, reg.Origin, reg.ReturnLink, reg.Language, reg.Look, reg.Style,
		t.Engine, t.Database, t.Database, t.User, t.Socket, strconv.Itoa(t.Port), password} {
		size += dbmJSONStringMax(s)
	}
	for _, name := range databases {
		size += dbmJSONStringMax(name) + 1
	}
	return size
}

// dbmJSONStringMax is the most bytes dbmAppendJSONString writes for s.
func dbmJSONStringMax(s string) int { return 2 + 6*len(s) }

// dbmAppendJSONString appends s as a JSON string. A byte that is not UTF-8 is
// written as U+FFFD (the tool takes UTF-8 text only).
func dbmAppendJSONString(dst []byte, s string) []byte {
	const hexDigits = "0123456789abcdef"
	dst = append(dst, '"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch {
			case c == '"' || c == '\\':
				dst = append(dst, '\\', c)
			case c < 0x20 || c == 0x7f:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
			default:
				dst = append(dst, c)
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			dst = append(dst, "\ufffd"...)
			i++
			continue
		}
		dst = append(dst, s[i:i+size]...)
		i += size
	}
	return append(dst, '"')
}

// dbmControlRegistrar is part B's registration, installed when the door
// starts (dbmFillPartB): it builds the body, sends /v1/register on the
// subscription's control socket within the enter's one deadline, and turns
// the answer into nil, a refusal (nothing registered) or an unknown result.
type dbmControlRegistrar struct{ p *Panel }

func (d dbmControlRegistrar) Register(ctx context.Context, reg dbmRegistration) error {
	p := d.p
	if p.dbManager.stopOwed(reg.Target.Subscription) {
		// The subscription's instance is being stopped (design C.5): nothing
		// is sent.
		return &dbmSeamRefusal{Code: string(dbmCodeStopPending)}
	}
	k, err := p.dbManager.dbmK()
	if err != nil {
		return &dbmSeamRefusal{Code: "DBM_INTERNAL"}
	}
	databases := reg.Databases
	if databases == nil {
		if databases, err = p.dbmDatabasesOf(ctx, reg.Target); err != nil {
			return &dbmSeamRefusal{Code: "DBM_INTERNAL"}
		}
	}
	// Nothing is sent once the door is closing, does not listen, or the tool
	// is being removed (fix round 2): asked immediately before each send.
	if p.dbManager.registrationClosed() {
		return &dbmSeamRefusal{Code: string(dbmCodeOpenAgain)}
	}
	reg = p.dbManager.lookForTool(reg)
	status, data, err := d.send(ctx, k, reg, databases)
	if err != nil && dbmControlFailureOf(err) == dbmControlNotConnected {
		// No listener (a start limit hit, the sockets stopped): nothing was
		// sent. Prepare once more (it resets a failed start) and try once
		// again (design D.4), bounded by this one Open. Not while a stop of
		// the subscription's instance is owed (part C) or the tool is being
		// turned off (fix round 1): no Prepare races either.
		if p.dbManager.stopOwed(reg.Target.Subscription) {
			return &dbmSeamRefusal{Code: string(dbmCodeStopPending)}
		}
		if p.dbManager.removingNow() {
			return &dbmSeamRefusal{Code: string(dbmCodeRemoving)}
		}
		if p.dbManager.shut.Load() {
			return &dbmSeamRefusal{Code: string(dbmCodeOpenAgain)}
		}
		_, prepErr := p.dbmPrepare(ctx, reg.Target.Subscription)
		var prepRefused *dbmSeamRefusal
		if errors.As(prepErr, &prepRefused) {
			// Prepare refused (busy, this server's system, the Agent's own
			// refusal): nothing was sent, and nothing is.
			return prepRefused
		}
		if prepErr == nil {
			if p.dbManager.registrationClosed() {
				return &dbmSeamRefusal{Code: string(dbmCodeOpenAgain)}
			}
			reg = p.dbManager.lookForTool(reg)
			status, data, err = d.send(ctx, k, reg, databases)
		}
		if err != nil && dbmControlFailureOf(err) == dbmControlNotConnected {
			if p.dbmStartFailed(context.WithoutCancel(ctx), reg.Target.Subscription) {
				return &dbmSeamRefusal{Code: "DBM_DID_NOT_START"}
			}
			return &dbmSeamRefusal{Code: dbmCodeStartUnknownText, Status: http.StatusServiceUnavailable}
		}
	}
	if err == nil && (reg.Look != "" || reg.Style != "") && dbmUnknownField(status, data) {
		// The tool does not take the look after all: nothing was registered.
		// The same registration is sent once more without the two members,
		// under the same total deadline, and asks first what every send asks.
		if p.dbManager.stopOwed(reg.Target.Subscription) {
			return &dbmSeamRefusal{Code: string(dbmCodeStopPending)}
		}
		if p.dbManager.registrationClosed() {
			return &dbmSeamRefusal{Code: string(dbmCodeOpenAgain)}
		}
		reg.Look, reg.Style = "", ""
		status, data, err = d.send(ctx, k, reg, databases)
	}
	if err != nil {
		switch dbmControlFailureOf(err) {
		case dbmControlRefused:
			// Nothing was sent (design C.7, DBM_CONTROL_REFUSED).
			return &dbmSeamRefusal{Code: string(dbmCodeControlRefused)}
		case dbmControlBadAnswer:
			return &dbmUnknownResult{Code: string(dbmCodeBadAnswer)}
		}
		if p.dbmStartFailed(context.WithoutCancel(ctx), reg.Target.Subscription) {
			return &dbmUnknownResult{Code: "DBM_DID_NOT_START"}
		}
		return &dbmUnknownResult{Code: dbmCodeStartUnknownText}
	}
	return dbmRegisterOutcome(status, data)
}

// send decrypts the stored password for this one call, writes the body into
// one byte slice, sends it and clears it.
func (d dbmControlRegistrar) send(ctx context.Context, k []byte, reg dbmRegistration, databases []string) (int, []byte, error) {
	if d.p.secrets == nil {
		return 0, nil, &dbmControlError{dbmControlUnknown}
	}
	password, err := d.p.secrets.Decrypt(reg.Target.Sealed)
	if err != nil {
		return 0, nil, &dbmControlError{dbmControlUnknown}
	}
	client := dbmControlClient{connected: reg.Connected}
	return dbmCalm3(func() (int, []byte, error) {
		return client.callCleared(ctx, reg.Target.Subscription, "/v1/register", dbmRegistrationBody(k, reg, password, databases))
	})
}

// dbmCalm3 is dbmCalm for a call with three results: a panic is a call with
// no known result.
func dbmCalm3(call func() (int, []byte, error)) (status int, data []byte, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[dbmanager] a control call of the database tool's door met an error and caught it; the panel runs on")
			status, data, err = 0, nil, &dbmControlError{dbmControlUnknown}
		}
	}()
	return call()
}

// dbmControlErrorBody is the tool's error answer (control.go:152-170 at
// 47879fe). Only stable words are kept from it.
type dbmControlErrorBody struct {
	Error struct {
		Code       string   `json:"code"`
		Field      string   `json:"field"`
		Cap        string   `json:"cap"`
		Rights     []string `json:"rights"`
		EngineCode string   `json:"engine_code"`
	} `json:"error"`
}

// dbmStableWord is a word the tool gives with a code (its stableWord).
var dbmStableWord = regexp.MustCompile(`^[a-z_]{1,40}$`)

// dbmRegisterCodes maps each refusal the tool's registration answers at
// 47879fe (control.go:79-150, signin.go) to the door's code. Every one of
// them registered nothing (the tool's own words).
var dbmRegisterCodes = map[string]string{
	"password_refused":         "DBM_PASSWORD_REFUSED",
	"no_password_check":        "DBM_NO_PASSWORD_CHECK",
	"privileged_user":          "DBM_PRIVILEGED_USER",
	"database_not_listed":      "DBM_DATABASE_NOT_LISTED",
	"connection_limit":         "DBM_TOO_MANY_CONNECTIONS",
	"unreachable":              "DBM_ENGINE_UNREACHABLE",
	"time_limit":               "DBM_SIGN_IN_SLOW",
	"sign_in_failed":           "DBM_SIGN_IN_FAILED",
	"ended":                    "DBM_ENDED_WHILE_OPENING",
	"internal":                 "DBM_INTERNAL",
	"unreadable_body":          "DBM_INTERNAL",
	"body_timeout":             "DBM_INTERNAL",
	"invalid_field":            "DBM_PANEL_TOOL_DISAGREE",
	"binding_in_use":           "DBM_PANEL_TOOL_DISAGREE",
	"unknown_field":            "DBM_PANEL_TOOL_DISAGREE",
	"duplicate_field":          "DBM_PANEL_TOOL_DISAGREE",
	"invalid_json":             "DBM_PANEL_TOOL_DISAGREE",
	"unsupported_content_type": "DBM_PANEL_TOOL_DISAGREE",
	"method_not_allowed":       "DBM_PANEL_TOOL_DISAGREE",
	"not_found":                "DBM_PANEL_TOOL_DISAGREE",
	"too_large":                "DBM_PANEL_TOOL_DISAGREE",
	"tls_failed":               "DBM_PANEL_TOOL_DISAGREE",
}

// dbmRegisterOutcome reads /v1/register's answer: 201 with a connection is a
// live sign-in; a known refusal code is a refusal (nothing registered); any
// other answer is an unknown result (the binding may be live: its end is
// sent).
func dbmRegisterOutcome(status int, data []byte) error {
	if status == http.StatusCreated {
		var answer struct {
			Connection string `json:"connection"`
		}
		if json.Unmarshal(data, &answer) == nil && answer.Connection != "" {
			return nil
		}
		return &dbmUnknownResult{Code: string(dbmCodeBadAnswer)}
	}
	var refused dbmControlErrorBody
	if status < 400 || status > 599 || json.Unmarshal(data, &refused) != nil {
		return &dbmUnknownResult{Code: string(dbmCodeBadAnswer)}
	}
	code, known := dbmRegisterCodes[refused.Error.Code]
	switch refused.Error.Code {
	case "cap_reached":
		// It names its cap: the person's own sign-ins (account, panel
		// session) or all of the instance's.
		switch refused.Error.Cap {
		case "account", "panel_session":
			code, known = "DBM_CAP_OWN", true
		case "all":
			code, known = "DBM_CAP_ALL", true
		}
	case "sign_in_failed":
		if refused.Error.EngineCode == "database_not_listed" {
			code = "DBM_DATABASE_NOT_LISTED"
		}
	}
	if !known {
		return &dbmUnknownResult{Code: string(dbmCodeBadAnswer)}
	}
	refusal := &dbmSeamRefusal{Code: code}
	if refusal.Code == "DBM_PRIVILEGED_USER" || refusal.Code == "DBM_DATABASE_NOT_LISTED" {
		for _, word := range refused.Error.Rights {
			if dbmStableWord.MatchString(word) && len(refusal.Rights) < 16 {
				refusal.Rights = append(refusal.Rights, word)
			}
		}
	}
	if refusal.Code == "DBM_PANEL_TOOL_DISAGREE" && dbmStableWord.MatchString(refused.Error.Field) {
		refusal.Field = refused.Error.Field
	}
	return refusal
}
