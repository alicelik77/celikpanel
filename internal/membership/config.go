package membership

// The service's settings. Everything the person who runs the service types comes from the
// environment; the one thing nobody types, the licence-signing key, is a file in the
// private folder. No setting has a value here that could quietly be the wrong one.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/licensing"
)

// SigningKeyFile is the key's name in the private folder: the base64 text of the 64-byte
// Ed25519 secret, exactly as the "signing_key" value of the PHP service's config.json.
const SigningKeyFile = "signing.key"

// Config is what one running service needs.
type Config struct {
	Origin     string // https://name, without a path
	Sender     string
	SigningKey ed25519.PrivateKey
	SMTP       *SMTPConfig // nil: no mail can be sent (mail_unavailable)
	// TestMailDir receives the mails as files instead of sending them; used only while
	// Origin is http://127.0.0.1:.
	TestMailDir string
	// DatabaseIsAuthority: a panel's own token for a state this database does not know is
	// rejected instead of answered 503. For use after a deliberate restore only.
	DatabaseIsAuthority bool
}

// ErrUnpinnedKey: the configured signing key is neither the production key panels
// trust nor the throwaway key a test named.
var ErrUnpinnedKey = errors.New("membership: the signing key is not the pinned production key")

// ProductionPublicKey is the public key every released panel trusts
// (internal/licensing.PublicKeyHex).
func ProductionPublicKey() ed25519.PublicKey {
	key, err := hex.DecodeString(licensing.PublicKeyHex)
	if err != nil || len(key) != ed25519.PublicKeySize {
		panic("membership: pinned public key is malformed")
	}
	return key
}

// PublicHalf derives the public key from the secret's seed and requires the stored
// second half to be the same key (a sodium secret key is seed || public key).
func PublicHalf(secret ed25519.PrivateKey) (ed25519.PublicKey, error) {
	if len(secret) != ed25519.PrivateKeySize {
		return nil, errors.New("membership: invalid license signing key")
	}
	derived := ed25519.NewKeyFromSeed(secret[:32]).Public().(ed25519.PublicKey)
	if !bytes.Equal(derived, secret[32:]) {
		return nil, errors.New("membership: the signing key's halves do not match")
	}
	return derived, nil
}

// CheckSigningKey allows the pinned production key, or exactly the throwaway public
// key a test named (allowTest). Anything else is ErrUnpinnedKey.
func CheckSigningKey(secret ed25519.PrivateKey, allowTest ed25519.PublicKey) error {
	public, err := PublicHalf(secret)
	if err != nil {
		return err
	}
	if bytes.Equal(public, ProductionPublicKey()) {
		return nil
	}
	if len(allowTest) == ed25519.PublicKeySize && bytes.Equal(public, allowTest) {
		return nil
	}
	return ErrUnpinnedKey
}

// ReadSigningKey reads the private folder's key. A key other accounts of the server can
// read is refused; no error carries a value.
func ReadSigningKey(private string) (ed25519.PrivateKey, error) {
	path := filepath.Join(private, SigningKeyFile)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return nil, errors.New("membership: no " + SigningKeyFile + " in the private folder")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("membership: " + SigningKeyFile + " can be read by other accounts; set its mode to 600")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("membership: " + SigningKeyFile + " cannot be read")
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("membership: " + SigningKeyFile + " does not hold a signing key")
	}
	return key, nil
}

// LoadConfig reads the key and the environment: SITE_ORIGIN, SMTP_HOST, SMTP_PORT (465
// when unset), SMTP_USERNAME, SMTP_PASSWORD and MAIL_SENDER (the SMTP user when unset).
func LoadConfig(private string, env func(string) string) (Config, error) {
	c := Config{Origin: env("SITE_ORIGIN"), Sender: env("MAIL_SENDER")}
	host, ok := strings.CutPrefix(c.Origin, "https://")
	if !ok {
		host, ok = strings.CutPrefix(c.Origin, "http://127.0.0.1:")
	}
	if !ok || host == "" || strings.ContainsAny(host, "/?#@ \t\r\n") {
		return Config{}, errors.New("membership: set SITE_ORIGIN to the site's address, for example https://example.test")
	}
	if env("SMTP_HOST")+env("SMTP_USERNAME")+env("SMTP_PASSWORD") != "" {
		port := 465
		if text := env("SMTP_PORT"); text != "" {
			var err error
			if port, err = strconv.Atoi(text); err != nil {
				port = 0
			}
		}
		c.SMTP = &SMTPConfig{Host: env("SMTP_HOST"), Port: port, Username: env("SMTP_USERNAME"), Password: env("SMTP_PASSWORD")}
		if err := c.SMTP.check(); err != nil {
			return Config{}, err
		}
		if c.Sender == "" {
			c.Sender = c.SMTP.Username
		}
	}
	key, err := ReadSigningKey(private)
	if err != nil {
		return Config{}, err
	}
	c.SigningKey = key
	return c, nil
}
