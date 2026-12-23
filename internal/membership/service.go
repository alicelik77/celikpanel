// Package membership is the member service of celikpanel.net: accounts, e-mail confirmation,
// sign-in, password reset, licences and the panels' activation and refresh. It began as a
// port of portal-membership/ (PHP) and keeps its pages, texts, refusal codes, limits and
// signed receipts; its data lives in PostgreSQL (database.go). Central state only: never
// installed on a customer's panel server.
//
// Uye hizmeti: hesaplar, e-posta dogrulama, giris, parola yenileme, lisanslar ve panellerin
// etkinlestirme ile yenileme istekleri. Verisi PostgreSQL'dedir (database.go).
package membership

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/nacl/secretbox"
)

// Problem is a refusal with the code PHP's Problem exception carries; the pages and
// the panel API show only the code.
type Problem string

func (p Problem) Error() string { return string(p) }

// The refusal codes of Service.php and http.php.
const (
	ErrRateLimited Problem = "rate_limited"
	// ErrServiceBusy: every password slot is busy and the queue is full or its wait ran out;
	// the Go service's own code (PHP has no slot queue).
	ErrServiceBusy    Problem = "service_busy"
	ErrInvalidEmail   Problem = "invalid_email"
	ErrPasswordLength Problem = "password_length"
	ErrInvalidRequest Problem = "invalid_request"
	ErrInvalidToken   Problem = "invalid_token"
	ErrInvalidLogin   Problem = "invalid_login"
	// ErrSignInPaused: too many wrong passwords for one account, from anywhere (Login).
	ErrSignInPaused           Problem = "sign_in_paused"
	ErrVerifyEmail            Problem = "verify_email"
	ErrAuthenticationRequired Problem = "authentication_required"
	ErrLicenseNotFound        Problem = "license_not_found"
	ErrKeyNotSaved            Problem = "key_not_saved"
	ErrRenewalNotDue          Problem = "renewal_not_due"
	ErrInvalidServerIP        Problem = "invalid_server_ip"
	ErrInvalidActivation      Problem = "invalid_activation"
	ErrInvalidLicense         Problem = "invalid_license"
	ErrLicenseInUse           Problem = "license_in_use"
	ErrLicenseExpired         Problem = "license_expired"
	ErrMailUnavailable        Problem = "mail_unavailable"
	ErrSessionChanged         Problem = "session_changed"
	ErrAcceptTerms            Problem = "accept_terms"
)

// RefreshAfter: a panel in use asks again after this many seconds (Service.php
// REFRESH_AFTER). OfflineGrace: one successful check keeps an unreachable panel
// manageable this long, never past the annual expiry (D-039, OFFLINE_GRACE).
const (
	RefreshAfter = 3600
	OfflineGrace = 7 * 86400
)

// Sender delivers a verification or reset token to an address. An error becomes
// mail_unavailable for the member (the PHP closure throws Problem('mail_unavailable')). lang is
// "tr" or "en".
type Sender func(email, purpose, token, lang string) error

// Service is Service.php: central state only.
type Service struct {
	db         *sql.DB
	signingKey ed25519.PrivateKey
	send       Sender
	clock      func() int64
	// databaseIsAuthority switches the "database behind" answer off: every unknown or
	// older state is rejected as the PHP service does. The operator sets it in the
	// private configuration after a deliberate restore (third look at #361, 2).
	databaseIsAuthority bool
	ready               atomic.Bool
	sweep               atomic.Uint64
	kick                chan struct{}
	languages           mailLanguages
}

// SetDatabaseIsAuthority is the private configuration's "database_is_authority".
func (s *Service) SetDatabaseIsAuthority(on bool) { s.databaseIsAuthority = on }

// New is the service over a database whose tables CreateTables made. clock nil means the
// wall clock.
func New(db *sql.DB, signingKey []byte, send Sender, clock func() int64) (*Service, error) {
	if len(signingKey) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid license signing key")
	}
	if clock == nil {
		clock = func() int64 { return time.Now().Unix() }
	}
	return &Service{db: db, signingKey: ed25519.PrivateKey(append([]byte(nil), signingKey...)), send: send, clock: clock, kick: make(chan struct{}, 1)}, nil
}

// Ready reports whether the database answers and holds this service's tables; a yes is
// remembered, a no is asked again at the next request.
func (s *Service) Ready() error {
	if s.ready.Load() {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), databaseWait)
	defer cancel()
	if err := checkSchema(ctx, s.db); err != nil {
		return ErrNoDatabase
	}
	s.ready.Store(true)
	return nil
}

// DB is the open database, for tests.
func (s *Service) DB() *sql.DB { return s.db }

// Now is the service clock (Service::now()).
func (s *Service) Now() int64 { return s.clock() }

func sha256Hex(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("membership: no randomness: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// atomic runs one deciding change: a transaction that holds the database's write lock, so
// two requests that decide from the same row are done one after the other (database.go).
func (s *Service) atomic(fn func(ctx context.Context, tx *sql.Tx) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), databaseWait)
	defer cancel()
	return locked(ctx, s.db, fn)
}

// read bounds one reading call.
func read() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), databaseWait)
}

// Limit is Service::limit(): at most max hits per bucket in a window that starts
// with the first hit; the bucket is stored only as its SHA-256. One statement counts, so
// requests at the same moment are all counted without waiting for the write lock.
func (s *Service) Limit(bucket string, max int64, seconds int64) error {
	ctx, cancel := read()
	defer cancel()
	now := s.Now()
	var count int64
	if err := s.db.QueryRowContext(ctx, `INSERT INTO rate_limits AS r (bucket, count, expires) VALUES ($1, 1, $2)
		ON CONFLICT (bucket) DO UPDATE SET
			count = CASE WHEN r.expires <= $3 THEN 1 ELSE r.count + 1 END,
			expires = CASE WHEN r.expires <= $3 THEN excluded.expires ELSE r.expires END
		RETURNING count`, sha256Hex(bucket), now+seconds, now).Scan(&count); err != nil {
		return err
	}
	if s.sweep.Add(1)%64 == 1 {
		// Ended windows are removed now and then; a row another request holds is left for later.
		if _, err := s.db.ExecContext(ctx, `DELETE FROM rate_limits WHERE bucket IN
			(SELECT bucket FROM rate_limits WHERE expires <= $1 LIMIT 5000 FOR UPDATE SKIP LOCKED)`, now); err != nil {
			return err
		}
	}
	if count > max {
		return ErrRateLimited
	}
	return nil
}

var printableASCII = regexp.MustCompile(`^[\x21-\x7e]*$`)

// normalEmail is Service::email(): lower-cased, trimmed, at most 254 bytes, valid
// for FILTER_VALIDATE_EMAIL and printable ASCII only.
func normalEmail(email string) (string, error) {
	email = phpLower(phpTrim(email))
	if len(email) > 254 || !validEmail(email) || !printableASCII.MatchString(email) {
		return "", ErrInvalidEmail
	}
	return email, nil
}

const maxPassword = 128 // characters

func passwordTooLong(password string) bool { return utf8.RuneCountInString(password) > maxPassword }

// checkPassword is the rule for a new password: 8 to 128 characters with a letter and a
// digit. Guessing is held back by the limits of Login.
func checkPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 || passwordTooLong(password) || strings.Contains(password, "\x00") ||
		!strings.ContainsFunc(password, unicode.IsLetter) || !strings.ContainsFunc(password, unicode.IsDigit) {
		return ErrPasswordLength
	}
	return nil
}

// noPassword stands in place of a hash until the owner of the address chooses a password. No
// password matches it, and Login spends the usual work on it.
const noPassword = "!"

// Register: the owner chooses the password only after proving the address. A
// duplicate registration never replaces the password of an unverified account.
func (s *Service) Register(email, lang string) error {
	email, err := normalEmail(email)
	if err != nil {
		return err
	}
	if err := s.mayMail("verify"); err != nil {
		return err
	}
	ctx, cancel := read()
	defer cancel()
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO members(email,password,created,accepted_terms) VALUES($1,$2,$3,$4) ON CONFLICT(email) DO NOTHING",
		email, noPassword, s.Now(), "2026-10-30"); err != nil {
		return err
	}
	return s.queueLink(email, "verify", lang)
}

// mayMail says whether a mail with a link can be asked for now. How many of them one mailbox
// gets is decided when they are sent (mailLimit).
func (s *Service) mayMail(purpose string) error {
	if s.send == nil {
		return ErrMailUnavailable
	}
	if purpose == "verify" {
		return s.strangerMail()
	}
	return nil
}

// RequestToken asks for a verify or reset mail; a reset only ever goes to a confirmed address.
// The mail is written to the outbox and sent by DeliverMail, so the answer is the same whether or not
// the address is eligible or has had its share of mails, and a mail server that is away costs the
// member nothing but a wait. Writing takes a little longer than finding nobody to write for; the pages
// answer no sooner than mailAnswer, which covers it.
func (s *Service) RequestToken(email, purpose, lang string) error {
	email, err := normalEmail(email)
	if err != nil {
		return err
	}
	if purpose != "verify" && purpose != "reset" {
		return ErrInvalidRequest
	}
	if err := s.mayMail(purpose); err != nil {
		return err
	}
	return s.queueLink(email, purpose, lang)
}

func (s *Service) queueLink(email, purpose, lang string) error {
	ctx, cancel := read()
	defer cancel()
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback() // nothing after a commit
	if err := s.owe(ctx, tx, "email=$3 AND verified=CASE WHEN $1::text='verify' THEN 0 ELSE 1 END", purpose, lang, email); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.kickMail()
	return nil
}

var hex64 = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ConsumeToken verifies the address (choosing the password) or resets the
// password; either way every existing session ends (epoch+1). address is where the visitor is.
func (s *Service) ConsumeToken(token, purpose, newPassword, address, lang string) error {
	if !hex64.MatchString(token) || (purpose != "verify" && purpose != "reset") {
		return ErrInvalidToken
	}
	if err := checkPassword(newPassword); err != nil {
		return err
	}
	// A link that is not ours costs no password work; the transaction below asks again.
	if known, err := s.tokenWorks(token, purpose); err != nil {
		return err
	} else if !known {
		return ErrInvalidToken
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	defer s.kickMail()
	return s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		var member int64
		var email string
		err := tx.QueryRowContext(ctx, "SELECT member_id FROM tokens WHERE hash=$1 AND purpose=$2 AND expires>$3", sha256Hex(token), purpose, s.Now()).Scan(&member)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		verified := 0
		if purpose == "verify" {
			verified = 1
		}
		if err := tx.QueryRowContext(ctx, "UPDATE members SET verified=GREATEST(verified,$1),password=$2,epoch=epoch+1 WHERE id=$3 RETURNING email",
			verified, hash, member).Scan(&email); err != nil {
			return err
		}
		// Whoever reads the member's mail gets in at once, however many wrong passwords others tried
		// or he himself from here.
		if err := freshStart(ctx, tx, email, loginTries(email, address)); err != nil {
			return err
		}
		if purpose == "reset" {
			if err := s.owe(ctx, tx, "id=$3 AND verified=1", "changed", lang, member); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM tokens WHERE member_id=$1 AND purpose=$2", member, purpose)
		return err
	})
}

// freshStart forgets the wrong passwords and the reset mails counted against a member who just
// chose a password: his links are gone with it, so the next one must not have to wait. more are
// other counts to forget.
func freshStart(ctx context.Context, tx *sql.Tx, email string, more ...string) error {
	resets, _, _ := mailLimit("reset", email)
	for _, bucket := range append(more, wrongPasswords+email, resets) {
		if _, err := tx.ExecContext(ctx, "DELETE FROM rate_limits WHERE bucket=$1", sha256Hex(bucket)); err != nil {
			return err
		}
	}
	return nil
}

// loginTries counts the tries for one account from one address.
func loginTries(email, address string) string { return "login:" + email + " " + limitAddress(address) }

func (s *Service) tokenWorks(token, purpose string) (works bool, err error) {
	ctx, cancel := read()
	defer cancel()
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM tokens WHERE hash=$1 AND purpose=$2 AND expires>$3)", sha256Hex(token), purpose, s.Now()).Scan(&works)
	return works, err
}

// Member is a signed-in member as the session carries it.
type Member struct {
	ID    int64
	Email string
	Epoch int64
}

const (
	wrongPasswords    = "wrong:"
	maxWrongPasswords = 20 // in wrongPasswordWindow, from all addresses together
	// wrongPasswordWindow is also the longest an outsider can keep a member waiting at a time.
	wrongPasswordWindow = 900
)

// Login checks the password; an unknown address costs the same work and meets the same limits.
//
// Two brakes hold back guessing. Ten tries in 15 minutes for one account from one address: an
// outsider spends his own, not the member's. Twenty wrong passwords in 15 minutes for one
// account from everywhere: this one an outsider can reach, so it ends by itself, a right
// password before it starts it again, and a new password by mail opens it at once
// (after kapsora's internal/identity lockout: ten failures, 15 minutes).
func (s *Service) Login(email, password, address string) (Member, error) {
	email, err := normalEmail(email)
	if err != nil {
		return Member{}, err
	}
	if err := s.Limit(loginTries(email, address), 10, 900); err != nil {
		return Member{}, err
	}
	if err := s.Limit(wrongPasswords+email, maxWrongPasswords, wrongPasswordWindow); err != nil {
		if errors.Is(err, ErrRateLimited) {
			return Member{}, ErrSignInPaused
		}
		return Member{}, err
	}
	var m Member
	var hash string
	var verified int64
	ctx, cancel := read()
	defer cancel()
	err = s.db.QueryRowContext(ctx, "SELECT id,email,epoch,password,verified FROM members WHERE email=$1", email).
		Scan(&m.ID, &m.Email, &m.Epoch, &hash, &verified)
	found := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Member{}, err
	}
	candidate := password
	if passwordTooLong(candidate) {
		candidate = "" // refused below, after the same work
	}
	if !found || hash == noPassword {
		found, hash = false, dummyHash
	}
	valid, err := verifyPassword(candidate, hash)
	if err != nil {
		return Member{}, err
	}
	if !found || !valid || passwordTooLong(password) {
		return Member{}, ErrInvalidLogin
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM rate_limits WHERE bucket=$1", sha256Hex(wrongPasswords+email)); err != nil {
		return Member{}, err
	}
	if verified == 0 {
		return Member{}, ErrVerifyEmail
	}
	return m, nil
}

// ChangePassword replaces the password of a signed-in member who gives the present one. Every
// session ends; the answer is the epoch the caller's own session goes on with.
func (s *Service) ChangePassword(member int64, present, next, lang string) (int64, error) {
	if err := checkPassword(next); err != nil {
		return 0, err
	}
	verified, err := s.verifyMember(member, present)
	if err != nil {
		return 0, err
	}
	hash, err := hashPassword(next)
	if err != nil {
		return 0, err
	}
	var epoch int64
	err = s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		var email string
		err := tx.QueryRowContext(ctx, "UPDATE members SET password=$1,epoch=epoch+1 WHERE id=$2 AND verified=1 AND password=$3 RETURNING epoch,email",
			hash, member, verified).Scan(&epoch, &email)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidLogin // changed by another request meanwhile
		}
		if err != nil {
			return err
		}
		if err := freshStart(ctx, tx, email); err != nil {
			return err
		}
		// A reset link asked for before this change must not undo it.
		for _, table := range []string{"tokens", "mail_outbox"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE member_id=$1 AND purpose='reset'", member); err != nil {
				return err
			}
		}
		return s.owe(ctx, tx, "id=$3", "changed", lang, member)
	})
	if err == nil {
		s.kickMail()
	}
	return epoch, err
}

// SignOutEverywhere ends every session of the member, this one too.
func (s *Service) SignOutEverywhere(member int64) error {
	ctx, cancel := read()
	defer cancel()
	_, err := s.db.ExecContext(ctx, "UPDATE members SET epoch=epoch+1 WHERE id=$1", member)
	return err
}

// MemberByEpoch is Service::member(): the session is valid only while the
// member's epoch is unchanged and the address verified.
func (s *Service) MemberByEpoch(id, epoch int64) (*Member, error) {
	var m Member
	ctx, cancel := read()
	defer cancel()
	err := s.db.QueryRowContext(ctx, "SELECT id,email,epoch FROM members WHERE id=$1 AND epoch=$2 AND verified=1", id, epoch).
		Scan(&m.ID, &m.Email, &m.Epoch)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func event(ctx context.Context, q querier, now int64, member int64, license *string, kind string) error {
	var lic any
	if license != nil {
		lic = *license
	}
	_, err := q.ExecContext(ctx, "INSERT INTO events(member_id,license_id,kind,created) VALUES($1,$2,$3,$4)", member, lic, kind, now)
	return err
}

// License is one row of the member's list (Service::licenses()); no credential.
type License struct {
	ID           string
	KeySuffix    string
	Created      int64
	Activated    sql.NullInt64
	Expires      sql.NullInt64
	Hostname     sql.NullString
	ServerID     sql.NullString
	ServerIP     sql.NullString
	KeyAvailable int64
}

// Licenses lists the member's licences that were not removed, newest first.
func (s *Service) Licenses(member int64) ([]License, error) {
	ctx, cancel := read()
	defer cancel()
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,key_suffix,created,activated,expires,hostname,server_id,server_ip,CASE WHEN key_encrypted IS NULL THEN 0 ELSE 1 END AS key_available FROM licenses WHERE member_id=$1 AND removed IS NULL ORDER BY created DESC,id", member)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []License
	for rows.Next() {
		var l License
		if err := rows.Scan(&l.ID, &l.KeySuffix, &l.Created, &l.Activated, &l.Expires, &l.Hostname, &l.ServerID, &l.ServerIP, &l.KeyAvailable); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Issued is a licence id with its key, shown to the member once.
type Issued struct {
	ID  string
	Key string
}

// Issue creates a free licence whose year starts now.
func (s *Service) Issue(member int64) (Issued, error) {
	if err := s.Limit("issue:"+strconv.FormatInt(member, 10), 10, 86400); err != nil {
		return Issued{}, err
	}
	var out Issued
	err := s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM members WHERE id=$1 AND verified=1", member).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAuthenticationRequired
		}
		if err != nil {
			return err
		}
		licence := randomHex(16)
		key := "CPK-" + randomHex(32)
		now := s.Now()
		encrypted, err := s.encryptKey(licence, key)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO licenses(id,member_id,key_hash,key_suffix,created,expires,key_encrypted) VALUES($1,$2,$3,$4,$5,$6,$7)",
			licence, member, sha256Hex(key), key[len(key)-8:], now, anniversary(now), encrypted); err != nil {
			return err
		}
		if err := event(ctx, tx, s.Now(), member, &licence, "issued"); err != nil {
			return err
		}
		out = Issued{ID: licence, Key: key}
		return nil
	})
	return out, err
}

// row is SELECT * FROM licenses.
type row struct {
	ID           string
	Member       int64
	KeyHash      string
	KeySuffix    string
	Created      int64
	Activated    sql.NullInt64
	Expires      sql.NullInt64
	ServerID     sql.NullString
	Hostname     sql.NullString
	Generation   int64
	KeyEncrypted sql.NullString
	ServerIP     sql.NullString
	Removed      sql.NullInt64
}

const rowColumns = "id,member_id,key_hash,key_suffix,created,activated,expires,server_id,hostname,generation,key_encrypted,server_ip,removed"

func scanRow(r *sql.Row) (*row, error) {
	var l row
	err := r.Scan(&l.ID, &l.Member, &l.KeyHash, &l.KeySuffix, &l.Created, &l.Activated, &l.Expires, &l.ServerID, &l.Hostname,
		&l.Generation, &l.KeyEncrypted, &l.ServerIP, &l.Removed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

// verifyMember is the password half of Service::owned(), done before any transaction so
// the database's write lock is never held while the password work runs or waits for a
// slot (second review of #361, 6). It answers the hash it verified.
//
// Every action that asks a signed-in member for the password comes through here, so ten tries in
// 15 minutes is the limit of all of them together: whoever finds a session open cannot go on
// guessing with the next form.
func (s *Service) verifyMember(member int64, password string) (string, error) {
	if err := s.Limit("password:"+strconv.FormatInt(member, 10), 10, 900); err != nil {
		return "", err
	}
	var hash string
	ctx, cancel := read()
	defer cancel()
	err := s.db.QueryRowContext(ctx, "SELECT password FROM members WHERE id=$1 AND verified=1", member).Scan(&hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if errors.Is(err, sql.ErrNoRows) || passwordTooLong(password) {
		return "", ErrInvalidLogin
	}
	valid, err := verifyPassword(password, hash)
	if err != nil {
		return "", err
	}
	if !valid {
		return "", ErrInvalidLogin
	}
	return hash, nil
}

// owned is the rest of Service::owned(): the member's password is still the one just
// verified (a reset in between refuses), then the member's own licence that was not
// removed. The codes and their order are PHP's: invalid_login before license_not_found.
func (s *Service) owned(ctx context.Context, q querier, member int64, id, verified string) (*row, error) {
	var hash string
	err := q.QueryRowContext(ctx, "SELECT password FROM members WHERE id=$1 AND verified=1", member).Scan(&hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) || !hmac.Equal([]byte(hash), []byte(verified)) {
		return nil, ErrInvalidLogin
	}
	if !hex32.MatchString(id) {
		return nil, ErrLicenseNotFound // not an id: never text the database would refuse to compare
	}
	l, err := scanRow(q.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=$1 AND member_id=$2 AND removed IS NULL", id, member))
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, ErrLicenseNotFound
	}
	return l, nil
}

// storageKey: storage encryption is domain-separated from receipt signing,
// BLAKE2b-256 keyed with the first 32 bytes of the signing secret
// (sodium_crypto_generichash). Only the private membership host holds it.
func (s *Service) storageKey() *[32]byte {
	h, err := blake2b.New256(s.signingKey[:32])
	if err != nil {
		panic("membership: blake2b: " + err.Error())
	}
	h.Write([]byte("celikpanel-license-key-storage-v1"))
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return &key
}

// encryptKey is base64(nonce || secretbox("<id>:<key>")), as Service::encryptKey().
func (s *Service) encryptKey(id, key string) (string, error) {
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	sealed := secretbox.Seal(nonce[:], []byte(id+":"+key), &nonce, s.storageKey())
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// decryptKey reverses encryptKey; any doubt is key_not_saved.
func (s *Service) decryptKey(id, stored, keyHash string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(stored)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(stored)
	}
	if err != nil || len(raw) < 24+secretbox.Overhead {
		return "", ErrKeyNotSaved
	}
	var nonce [24]byte
	copy(nonce[:], raw[:24])
	plain, ok := secretbox.Open(nil, raw[24:], &nonce, s.storageKey())
	if !ok || !strings.HasPrefix(string(plain), id+":") {
		return "", ErrKeyNotSaved
	}
	key := string(plain[len(id)+1:])
	if !hmac.Equal([]byte(keyHash), []byte(sha256Hex(key))) {
		return "", ErrKeyNotSaved
	}
	return key, nil
}

// Reveal shows a saved key again after the member's password.
func (s *Service) Reveal(member int64, id, password string) (Issued, error) {
	verified, err := s.verifyMember(member, password)
	if err != nil {
		return Issued{}, err
	}
	ctx, cancel := read()
	defer cancel()
	l, err := s.owned(ctx, s.db, member, id, verified)
	if err != nil {
		return Issued{}, err
	}
	if !l.KeyEncrypted.Valid || !phpTruthyString(l.KeyEncrypted.String) {
		return Issued{}, ErrKeyNotSaved
	}
	key, err := s.decryptKey(id, l.KeyEncrypted.String, l.KeyHash)
	if err != nil {
		return Issued{}, err
	}
	if err := event(ctx, s.db, s.Now(), member, &id, "key_viewed"); err != nil {
		return Issued{}, err
	}
	return Issued{ID: id, Key: key}, nil
}

// Release unbinds the server: the same key works on another server, the term
// stays, and the old activation stops (generation+1).
func (s *Service) Release(member int64, id, password string) error {
	if err := s.Limit("release:"+strconv.FormatInt(member, 10), 5, 86400); err != nil {
		return err
	}
	verified, err := s.verifyMember(member, password)
	if err != nil {
		return err
	}
	return s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		if _, err := s.owned(ctx, tx, member, id, verified); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET server_id=NULL,server_ip=NULL,hostname=NULL,generation=generation+1 WHERE id=$1", id); err != nil {
			return err
		}
		return event(ctx, tx, s.Now(), member, &id, "server_released")
	})
}

// Remove keeps the row and its events as the record; the key stops matching, the
// saved copy is erased and the bound server's next refresh is refused.
func (s *Service) Remove(member int64, id, password string) error {
	if err := s.Limit("remove:"+strconv.FormatInt(member, 10), 10, 86400); err != nil {
		return err
	}
	verified, err := s.verifyMember(member, password)
	if err != nil {
		return err
	}
	return s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		if _, err := s.owned(ctx, tx, member, id, verified); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET removed=$1,key_hash=$2,key_encrypted=NULL,server_id=NULL,server_ip=NULL,generation=generation+1 WHERE id=$3",
			s.Now(), "removed:"+id, id); err != nil {
			return err
		}
		return event(ctx, tx, s.Now(), member, &id, "removed")
	})
}

// Rotate replaces the key; binding and term stay, the old activation stops.
func (s *Service) Rotate(member int64, id, password string) (Issued, error) {
	if err := s.Limit("rotate:"+strconv.FormatInt(member, 10), 5, 86400); err != nil {
		return Issued{}, err
	}
	verified, err := s.verifyMember(member, password)
	if err != nil {
		return Issued{}, err
	}
	var out Issued
	err = s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		if _, err := s.owned(ctx, tx, member, id, verified); err != nil {
			return err
		}
		key := "CPK-" + randomHex(32)
		encrypted, err := s.encryptKey(id, key)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET generation=generation+1,key_hash=$1,key_suffix=$2,key_encrypted=$3 WHERE id=$4",
			sha256Hex(key), key[len(key)-8:], encrypted, id); err != nil {
			return err
		}
		if err := event(ctx, tx, s.Now(), member, &id, "key_rotated"); err != nil {
			return err
		}
		out = Issued{ID: id, Key: key}
		return nil
	})
	return out, err
}

// anniversary is the same calendar moment one year later in UTC; 29 February
// becomes 28 February (Service::anniversary()).
func anniversary(timestamp int64) int64 {
	d := time.Unix(timestamp, 0).UTC()
	year, month := d.Year()+1, d.Month()
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := d.Day()
	if day > last {
		day = last
	}
	return time.Date(year, month, day, d.Hour(), d.Minute(), d.Second(), 0, time.UTC).Unix()
}

// Renew is the free renewal: in the last 30 days or after expiry, one year from
// the later of now and the old end. A later fulfilled order grants the same.
func (s *Service) Renew(member int64, id, password string) error {
	verified, err := s.verifyMember(member, password)
	if err != nil {
		return err
	}
	return s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		l, err := s.owned(ctx, tx, member, id, verified)
		if err != nil {
			return err
		}
		now := s.Now()
		if !l.Expires.Valid || l.Expires.Int64 == 0 || l.Expires.Int64 > now+30*86400 {
			return ErrRenewalNotDue
		}
		base := now
		if l.Expires.Int64 > base {
			base = l.Expires.Int64
		}
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET expires=$1 WHERE id=$2", anniversary(base), id); err != nil {
			return err
		}
		return event(ctx, tx, s.Now(), member, &id, "renewed_free")
	})
}

func (s *Service) activationToken(id, serverID string, generation int64) string {
	mac := hmac.New(sha256.New, s.signingKey)
	mac.Write([]byte("activation-v1:" + id + ":" + serverID + ":" + strconv.FormatInt(generation, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// Envelope is the panel's receipt: base64 payload, base64 Ed25519 signature over
// the raw payload bytes, and the activation token for later refreshes.
type Envelope struct {
	Payload         string
	Signature       string
	ActivationToken string
}

// JSON is PHP's json_encode() of the envelope, byte for byte: without
// JSON_UNESCAPED_SLASHES, so every "/" of the base64 text is written "\/".
func (e Envelope) JSON() []byte {
	esc := func(s string) string { return strings.ReplaceAll(s, "/", `\/`) }
	return []byte(`{"payload":"` + esc(e.Payload) + `","signature":"` + esc(e.Signature) + `","activation_token":"` + esc(e.ActivationToken) + `"}`)
}

// Payload is the claims text exactly as Service::entitlement() encodes it.
func payloadJSON(id, serverID string, issued, activated, expires int64) []byte {
	offline := issued + OfflineGrace
	if expires < offline {
		offline = expires
	}
	return []byte(`{"format":"celikpanel-license-v1","product":"celikpanel","license_id":` + jsonString(id) +
		`,"server_id":` + jsonString(serverID) + `,"issued_at":` + strconv.FormatInt(issued, 10) +
		`,"activated_at":` + strconv.FormatInt(activated, 10) + `,"expires_at":` + strconv.FormatInt(expires, 10) +
		`,"refresh_after":` + strconv.FormatInt(issued+RefreshAfter, 10) + `,"offline_until":` + strconv.FormatInt(offline, 10) + `}`)
}

// jsonString is json_encode() of a string with JSON_UNESCAPED_SLASHES: licence and
// server ids are hex, but anything else is escaped as PHP does for ASCII.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00` + hex.EncodeToString([]byte{c}))
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func (s *Service) entitlement(id, serverID string, activated, expires, generation int64) Envelope {
	payload := payloadJSON(id, serverID, s.Now(), activated, expires)
	return Envelope{
		Payload:         base64.StdEncoding.EncodeToString(payload),
		Signature:       base64.StdEncoding.EncodeToString(ed25519.Sign(s.signingKey, payload)),
		ActivationToken: s.activationToken(id, serverID, generation),
	}
}

var (
	keyPattern      = regexp.MustCompile(`^CPK-[a-f0-9]{64}$`)
	hostnamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}$`)
)

// Activate binds a key to a server at the address the web server saw.
func (s *Service) Activate(key, server, hostname, observedIP string) (Envelope, error) {
	ip, err := publicIP(observedIP)
	if err != nil {
		return Envelope{}, err
	}
	if !keyPattern.MatchString(key) || !hex64.MatchString(server) || !hostnamePattern.MatchString(hostname) {
		return Envelope{}, ErrInvalidActivation
	}
	var out Envelope
	err = s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		l, err := scanRow(tx.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE key_hash=$1", sha256Hex(key)))
		if err != nil {
			return err
		}
		if l == nil {
			return ErrInvalidLicense
		}
		if l.ServerIP.Valid && !hmac.Equal([]byte(l.ServerIP.String), []byte(ip)) {
			return ErrLicenseInUse
		}
		// Legacy bindings prove the old installation once, or the owner releases them.
		if !l.ServerIP.Valid && l.ServerID.Valid && !hmac.Equal([]byte(l.ServerID.String), []byte(server)) {
			return ErrLicenseInUse
		}
		generation := l.Generation
		if l.ServerID.Valid && !hmac.Equal([]byte(l.ServerID.String), []byte(server)) {
			generation++
		}
		now := s.Now()
		if l.Expires.Valid && l.Expires.Int64 <= now {
			return ErrLicenseExpired
		}
		activated, expires := l.Activated, l.Expires
		if !activated.Valid {
			activated = sql.NullInt64{Int64: now, Valid: true}
			if !expires.Valid {
				expires = sql.NullInt64{Int64: anniversary(l.Created), Valid: true}
			}
		}
		first := !l.ServerID.Valid
		encrypted, err := s.encryptKey(l.ID, key)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE licenses SET activated=$1,expires=$2,server_id=$3,hostname=$4,server_ip=$5,generation=$6,key_encrypted=$7 WHERE id=$8",
			activated, expires, server, hostname, ip, generation, encrypted, l.ID); err != nil {
			return err
		}
		if first {
			if err := event(ctx, tx, s.Now(), l.Member, &l.ID, "activated"); err != nil {
				return err
			}
		}
		out = s.entitlement(l.ID, server, activated.Int64, expires.Int64, generation)
		return nil
	})
	return out, err
}

// Refresh renews the receipt of the bound server, at the bound address.
func (s *Service) Refresh(id, server, token, observedIP string) (Envelope, error) {
	ip, err := publicIP(observedIP)
	if err != nil {
		return Envelope{}, err
	}
	var out Envelope
	err = s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		if !hex32.MatchString(id) {
			return ErrInvalidActivation // not an id: never text the database would refuse to compare
		}
		l, err := scanRow(tx.QueryRowContext(ctx, "SELECT "+rowColumns+" FROM licenses WHERE id=$1", id))
		if err != nil {
			return err
		}
		if l == nil || !l.ServerID.Valid || !phpTruthyString(l.ServerID.String) || !hmac.Equal([]byte(l.ServerID.String), []byte(server)) ||
			!hmac.Equal([]byte(s.activationToken(l.ID, l.ServerID.String, l.Generation)), []byte(token)) {
			if s.tokenAhead(l, id, server, token) {
				return ErrDatabaseBehind // a deliberate difference from PHP (which answers 400 here)
			}
			return ErrInvalidActivation
		}
		if l.ServerIP.Valid && !hmac.Equal([]byte(l.ServerIP.String), []byte(ip)) {
			if strings.Contains(l.ServerIP.String, ":") != strings.Contains(ip, ":") {
				return ErrOtherFamily // a deliberate difference from PHP (which answers 400 here)
			}
			return ErrLicenseInUse
		}
		if !l.ServerIP.Valid {
			if _, err := tx.ExecContext(ctx, "UPDATE licenses SET server_ip=$1 WHERE id=$2", ip, id); err != nil {
				return err
			}
			if err := event(ctx, tx, s.Now(), l.Member, &id, "ip_bound"); err != nil {
				return err
			}
		}
		out = s.entitlement(l.ID, l.ServerID.String, l.Activated.Int64, l.Expires.Int64, l.Generation)
		return nil
	})
	return out, err
}

// ErrOtherFamily: the bound server itself, by its id and its activation token, called over IPv6
// while its licence is bound to its IPv4 address, or the other way round. A healthy server with
// both does that when one of the two ways is down for a while. It is not another server's use of
// the key, so the answer is 503: the panel keeps its receipt and asks again, where a 400 would be
// stored as a refusal. The binding does not change.
var ErrOtherFamily = errors.New("membership: the licence's own server called from its other address family")

// ErrDatabaseBehind: a panel presented an activation token that our signing key made, for
// a state this database does not know yet (the licence row is missing, or the token's
// generation is above the row's, or the row is unbound at that generation). The database
// is older than the licence, for example a stale copy after a move. The service answers
// 503 so the panel keeps its receipt, instead of PHP's 400 that would lock it. Second
// review of #361, finding 1(b): a difference from the PHP service, the coordinator's
// decision of 23 November 2026, awaiting the owner's confirmation (D-047).
var ErrDatabaseBehind = errors.New("membership: the database is older than a licence our key signed")

// tokenAhead reports whether token is ours for a generation this database has not reached.
//
// The invariant it rests on: a licence row is never deleted, its generation never falls,
// and every revocation -- release, remove, rotate, a reinstall at the same address, and
// any later one (refund, operator revoke, account closing) -- raises the generation in the
// same statement. So the token of a revoked state is always for a LOWER generation and
// keeps its rejection. A first activation binds an unbound row without a raise, which is
// why "unbound at the token's generation" counts as behind.
//
// Never behind (the ordinary rejection):
//   - the operator declared this database the authority (database_is_authority);
//   - a row that is marked removed -- and, when that state exists, revoked: such a row is
//     the record of a deliberate end, whatever its generation;
//   - a row bound to another server at the token's generation: in one database that only
//     moves forward that state cannot be reached from a stale copy, only from a fork or a
//     deliberate restore, where the database's answer is the one to give.
func (s *Service) tokenAhead(l *row, id, server, token string) bool {
	if s.databaseIsAuthority {
		return false
	}
	if l != nil && l.Removed.Valid { // a future "revoked" column is checked here as well
		return false
	}
	if !hex32.MatchString(id) || !hex64.MatchString(server) || !hex64.MatchString(token) {
		return false
	}
	from := int64(1)
	if l != nil && l.Generation > 0 {
		from = l.Generation
	}
	for g := from; g <= from+64; g++ {
		if !hmac.Equal([]byte(s.activationToken(id, server, g)), []byte(token)) {
			continue
		}
		return l == nil || g > l.Generation || !l.ServerID.Valid
	}
	return false
}

var hex32 = regexp.MustCompile(`^[a-f0-9]{32}$`)

// HasLicences reports whether the file holds at least one licence row. A file without any
// (a fresh initialisation, or the wrong file) cannot answer panels: the API answers 503.
func (s *Service) HasLicences() (bool, error) {
	ctx, cancel := read()
	defer cancel()
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM licenses)").Scan(&exists)
	return exists, err
}

// phpTruthyString is PHP's truthiness of a string: "" and "0" are false.
func phpTruthyString(s string) bool { return s != "" && s != "0" }

// PublicKey is the public half of the signing key.
func (s *Service) PublicKey() ed25519.PublicKey { return s.signingKey.Public().(ed25519.PublicKey) }
