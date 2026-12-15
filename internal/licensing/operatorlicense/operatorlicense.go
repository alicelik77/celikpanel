// Package operatorlicense is the format of the operator licence: a licence file
// signed offline, on the key holder's own computer, for ONE server. The panel
// reads it (internal/licensing) and the signing tool writes it
// (cmd/operator-licence); both use this package, so they cannot disagree on
// the bytes that are signed or on the server identity they bind.
//
// It has no network code, reads no environment variable, flag or file, and
// holds no key: the panel passes its pinned public key, the tool its own.
//
// Operatör lisansı biçimi: anahtar sahibinin kendi bilgisayarında, TEK sunucu
// için çevrimdışı imzalanan lisans dosyası. Panel okur, imzalama aracı yazar;
// ikisi de bu paketi kullanır. Ağ kodu, ortam değişkeni, bayrak ya da dosya
// okuması ve anahtarı yoktur.
package operatorlicense

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"regexp"
	"unicode"
	"unicode/utf8"
)

// Format names the claim set; the signature domain is Format followed by a
// newline, so no other signed CelikPanel document (the licence service's
// celikpanel-license-v1 receipt signs its raw payload) can be taken for an
// operator licence even under the same key.
const Format = "celikpanel-operator-license-v1"

// Product is the only product an operator licence opens.
const Product = "celikpanel"

const signatureDomain = Format + "\n"

// MaxTermSeconds is the longest licence: 366 days from issued_at to expires_at.
const MaxTermSeconds = 366 * 86400

// ClockSkewSeconds is how far a server's clock may lie before a licence's
// issued_at: the panel refuses a licence for the clock only when its clock is
// more than this before issued_at. The signing tool dates a licence this much
// before its own clock, so a signing computer whose clock runs up to twice
// this ahead of the server's does not lock the panel. Both read it here.
const ClockSkewSeconds = 5 * 60

// MaxFileSize bounds the file the panel reads; MaxPayloadSize the signed claims.
const MaxFileSize = 8192
const MaxPayloadSize = 4096

// MaxHolderRunes bounds the display label.
const MaxHolderRunes = 64

// Reasons a present file is not accepted. The list is closed: the panel shows
// an administrator one sentence per code and never the path, a key or a claim.
const (
	// The file's own bytes.
	ReasonMalformed     = "malformed"
	ReasonUnknownFormat = "unknown_format"
	ReasonBadSignature  = "bad_signature"
	ReasonOtherServer   = "other_server"
	// This panel release carries no usable operator public key.
	ReasonNoKey = "no_key"
	// The file on disk (internal/licensing checks these before the bytes).
	ReasonNotRegular   = "not_regular"
	ReasonNotRootOwned = "not_root_owned"
	ReasonWritable     = "writable"
	ReasonTooLarge     = "too_large"
	ReasonUnreadable   = "unreadable"
)

// Reasons is the closed list above, for callers that validate a code.
var Reasons = []string{ReasonMalformed, ReasonUnknownFormat, ReasonBadSignature, ReasonOtherServer, ReasonNoKey,
	ReasonNotRegular, ReasonNotRootOwned, ReasonWritable, ReasonTooLarge, ReasonUnreadable}

// Error is a refusal with its reason code.
type Error struct{ Reason string }

func (e *Error) Error() string { return "operator licence not accepted: " + e.Reason }

func refuse(reason string) error { return &Error{Reason: reason} }

// ReasonOf returns the reason code of a refusal, or ReasonMalformed for any
// other error.
func ReasonOf(err error) string {
	var refusal *Error
	if errors.As(err, &refusal) {
		return refusal.Reason
	}
	return ReasonMalformed
}

// Envelope is the file: the base64 payload and the base64 signature, nothing
// else (an unknown field is refused).
type Envelope struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// Claims is the closed claim set of Format (an unknown claim is refused).
type Claims struct {
	Format    string `json:"format"`
	Product   string `json:"product"`
	LicenseID string `json:"license_id"`
	ServerID  string `json:"server_id"`
	Holder    string `json:"holder"`
	IssuedAt  int64  `json:"issued_at"`
	ExpiresAt int64  `json:"expires_at"`
}

var hex32 = regexp.MustCompile(`^[a-f0-9]{32}$`)
var hex64 = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ServerID is the server identity a licence is bound to:
// sha256("celikpanel-license-server-v1:" + the 16 raw bytes of /etc/machine-id),
// as lowercase hex. internal/licensing.ServerID is this function, so the tool
// that signs and the panel that verifies compute the same value.
func ServerID(machineID []byte) (string, error) {
	b := bytes.TrimSpace(machineID)
	if len(b) != 32 {
		return "", errors.New("invalid machine identity")
	}
	raw, err := hex.DecodeString(string(b))
	if err != nil || bytes.Equal(raw, make([]byte, 16)) {
		return "", errors.New("invalid machine identity")
	}
	sum := sha256.Sum256(append([]byte("celikpanel-license-server-v1:"), raw...))
	return hex.EncodeToString(sum[:]), nil
}

// ValidHolder: 1 to MaxHolderRunes printable characters (Unicode letters,
// marks, numbers, punctuation, symbols and the ASCII space), valid UTF-8.
func ValidHolder(holder string) bool {
	if !utf8.ValidString(holder) {
		return false
	}
	n := utf8.RuneCountInString(holder)
	if n < 1 || n > MaxHolderRunes {
		return false
	}
	for _, r := range holder {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

func validClaims(c Claims) bool {
	return c.Format == Format && c.Product == Product && hex32.MatchString(c.LicenseID) &&
		hex64.MatchString(c.ServerID) && ValidHolder(c.Holder) && c.IssuedAt > 0 &&
		c.ExpiresAt > c.IssuedAt && c.ExpiresAt-c.IssuedAt <= MaxTermSeconds
}

// SignedMessage is the exact byte string an operator licence signature covers.
func SignedMessage(payload []byte) []byte {
	return append([]byte(signatureDomain), payload...)
}

// Sign encodes the claims and signs them. It refuses claims the verifier
// would refuse, so the tool never writes a file the panel cannot read.
func Sign(key ed25519.PrivateKey, c Claims) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid signing key")
	}
	if !validClaims(c) {
		return nil, errors.New("invalid operator licence claims")
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	if len(payload) > MaxPayloadSize {
		return nil, errors.New("operator licence claims too large")
	}
	e := Envelope{Payload: base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, SignedMessage(payload)))}
	file, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return append(file, '\n'), nil
}

// strictDecode decodes exactly one JSON value into v, refusing unknown fields
// and anything after it.
func strictDecode(b []byte, v any) bool {
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if decoder.Decode(v) != nil {
		return false
	}
	return decoder.Decode(new(any)) == io.EOF
}

// strictBase64 decodes standard padded base64 and accepts only its one
// canonical spelling: the decoder's Strict mode still skips CR and LF, so the
// text must also be exactly what encoding the bytes gives back.
func strictBase64(text string) ([]byte, bool) {
	b, err := base64.StdEncoding.Strict().DecodeString(text)
	if err != nil || base64.StdEncoding.EncodeToString(b) != text {
		return nil, false
	}
	return b, true
}

// Verify checks a file's bytes: its form, its signature by key over the
// signature domain, its closed claims, and that it is bound to server. Times
// are the caller's: Verify does not judge issued_at or expires_at against a
// clock, because the panel turns those into states (expired, clock behind),
// not into a refusal. Every refusal is an *Error with a reason code.
func Verify(file []byte, key ed25519.PublicKey, server string) (Claims, error) {
	if len(file) > MaxFileSize {
		return Claims{}, refuse(ReasonTooLarge)
	}
	if len(key) != ed25519.PublicKeySize {
		return Claims{}, refuse(ReasonNoKey)
	}
	var e Envelope
	if !strictDecode(file, &e) || e.Payload == "" || e.Signature == "" {
		return Claims{}, refuse(ReasonMalformed)
	}
	payload, ok := strictBase64(e.Payload)
	if !ok || len(payload) == 0 || len(payload) > MaxPayloadSize {
		return Claims{}, refuse(ReasonMalformed)
	}
	sig, ok := strictBase64(e.Signature)
	if !ok || len(sig) != ed25519.SignatureSize {
		return Claims{}, refuse(ReasonMalformed)
	}
	// Only the format name is read before the signature, so a file of another
	// kind (a newer format, or a licence service receipt) is named as such.
	var kind struct {
		Format string `json:"format"`
	}
	if json.Unmarshal(payload, &kind) != nil {
		return Claims{}, refuse(ReasonMalformed)
	}
	if kind.Format != Format {
		return Claims{}, refuse(ReasonUnknownFormat)
	}
	if !ed25519.Verify(key, SignedMessage(payload), sig) {
		return Claims{}, refuse(ReasonBadSignature)
	}
	var c Claims
	if !strictDecode(payload, &c) || !validClaims(c) {
		return Claims{}, refuse(ReasonMalformed)
	}
	if !hex64.MatchString(server) || c.ServerID != server {
		return Claims{}, refuse(ReasonOtherServer)
	}
	return c, nil
}

// The curve25519 field prime and the y-coordinates of the eight points of
// small order (the identity, order 2, the two of order 4 and the four of
// order 8): y = 1, y = p-1, y = 0, and y = ±y8. A public key whose y,
// reduced mod p, is one of them has small order whatever its sign bit.
var fieldPrime, _ = new(big.Int).SetString("7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffed", 16)
var y8, _ = new(big.Int).SetString("05fc536d880238b13933c6d305acdfd5f098eff289f4c345b027b2c28f95e826", 16)

func lowOrder(key []byte) bool {
	le := bytes.Clone(key)
	le[31] &= 0x7f // the sign of x
	for i, j := 0, len(le)-1; i < j; i, j = i+1, j-1 {
		le[i], le[j] = le[j], le[i]
	}
	y := new(big.Int).SetBytes(le)
	if y.Cmp(fieldPrime) >= 0 {
		y.Sub(y, fieldPrime) // a non-canonical encoding of y-p
	}
	minusOne := new(big.Int).Sub(fieldPrime, big.NewInt(1))
	minusY8 := new(big.Int).Sub(fieldPrime, y8)
	for _, small := range []*big.Int{big.NewInt(0), big.NewInt(1), minusOne, y8, minusY8} {
		if y.Cmp(small) == 0 {
			return true
		}
	}
	return false
}

var lowerHex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ParsePublicKey reads a pinned public key: exactly 64 lowercase hex digits
// of a key that is not of small order (the all-zero key included). An empty,
// malformed, all-zero or low-order pin is refused, so no operator licence can
// verify under it.
func ParsePublicKey(pin string) (ed25519.PublicKey, error) {
	if !lowerHex64.MatchString(pin) {
		return nil, errors.New("operator licence key is not pinned")
	}
	key, err := hex.DecodeString(pin)
	if err != nil || len(key) != ed25519.PublicKeySize || lowOrder(key) {
		return nil, errors.New("operator licence key is not usable")
	}
	return ed25519.PublicKey(key), nil
}
