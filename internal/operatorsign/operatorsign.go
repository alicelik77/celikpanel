// Package operatorsign holds the signing key of operator licences and signs
// them. It is the body of cmd/operator-licence, a program for the key
// holder's own computer: no panel, Agent or release program links it (a test
// in internal/licensing proves that), and it has no network code.
//
// The private key exists on disk only encrypted: argon2id (parameters stored
// in the file) derives a key from the passphrase, and AES-256-GCM seals the
// 32-byte Ed25519 seed, with every other field of the file as associated
// data, so a changed parameter, public key or format is refused like a wrong
// passphrase.
//
// Operatör lisansı imzalama anahtarını tutar ve lisansı imzalar. Yalnız anahtar
// sahibinin bilgisayarındaki araç kullanır; panel, Ajan ya da sürüm programı
// bağlamaz; ağ kodu yoktur. Gizli anahtar diskte yalnız şifreli durur.
package operatorsign

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
	"golang.org/x/crypto/argon2"
)

// KeyFormat and KeyVersion name the encrypted key file.
const KeyFormat = "celikpanel-operator-signing-key"
const KeyVersion = 1

// File names inside the key folder.
const KeyFileName = "operator-signing-key.json"
const PublicFileName = "operator-public-key.txt"

// MinPassphraseRunes is the shortest passphrase new-key accepts.
const MinPassphraseRunes = 12

// DefaultDays and MaxDays bound a licence's term in days.
const DefaultDays = 365
const MaxDays = operatorlicense.MaxTermSeconds / 86400

const maxKeyFileSize = 4096

// ServerLicenseFile is where root places the file on the server.
const ServerLicenseFile = "/etc/celikpanel/operator-license.json"

// ServerGroup is the group the panel runs with on a CelikPanel server.
const ServerGroup = "celikpanel"

// KDFParams are argon2id's cost parameters, stored in the key file.
type KDFParams struct {
	Time      uint32
	MemoryKiB uint32
	Threads   uint8
}

// DefaultKDF is what new-key uses: 3 passes over 256 MiB with 4 lanes.
var DefaultKDF = KDFParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}

// Bounds a key file's parameters must stay within when it is read, so a
// damaged or hostile file cannot make the tool spend unbounded time or memory.
const (
	minMemoryKiB = 8 * 1024
	maxMemoryKiB = 2 * 1024 * 1024
	maxTime      = 16
	maxThreads   = 64
)

// ErrWrongPassphrase: the passphrase does not open the key file (or the file
// was changed; the two cannot be told apart, by design).
var ErrWrongPassphrase = errors.New("wrong passphrase, or the key file was changed")

// ErrExists: new-key never overwrites a key.
var ErrExists = errors.New("a key file already exists in this folder; new-key never overwrites it")

type keyHeader struct {
	Format       string `json:"format"`
	Version      int    `json:"version"`
	KDF          string `json:"kdf"`
	KDFTime      uint32 `json:"kdf_time"`
	KDFMemoryKiB uint32 `json:"kdf_memory_kib"`
	KDFThreads   uint8  `json:"kdf_threads"`
	Salt         string `json:"salt"`
	Cipher       string `json:"cipher"`
	Nonce        string `json:"nonce"`
	PublicKey    string `json:"public_key"`
}

type keyFile struct {
	keyHeader
	Sealed string `json:"sealed"`
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Wipe overwrites a passphrase or a private key in memory.
func Wipe(b []byte) { wipe(b) }

func (h keyHeader) aad() []byte {
	b, _ := json.Marshal(h)
	return b
}

func sealer(passphrase []byte, h keyHeader, salt []byte) (cipher.AEAD, error) {
	derived := argon2.IDKey(passphrase, salt, h.KDFTime, h.KDFMemoryKiB, h.KDFThreads, 32)
	defer wipe(derived)
	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// ValidPassphrase reports whether new-key accepts it (at least
// MinPassphraseRunes characters of valid UTF-8).
func ValidPassphrase(passphrase []byte) bool {
	return utf8.Valid(passphrase) && utf8.RuneCount(passphrase) >= MinPassphraseRunes
}

// ASCIIPassphrase reports whether every byte is printable ASCII (0x20 to
// 0x7E). new-key requires it: on a Windows console the hidden and the visible
// (--show) reader can deliver different bytes for another character, so such
// a passphrase could open the key in one mode and not in the other. LoadKey
// does not require it, so a key made before this rule stays openable.
func ASCIIPassphrase(passphrase []byte) bool {
	for _, b := range passphrase {
		if b < 0x20 || b > 0x7e {
			return false
		}
	}
	return true
}

// exists reports whether anything (a file, a folder, a link) is at path.
func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// CheckNewKeyFolder refuses before any passphrase is asked when new-key could
// not write both files.
func CheckNewKeyFolder(dir string) error {
	for _, name := range []string{KeyFileName, PublicFileName} {
		found, err := exists(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if found {
			return ErrExists
		}
	}
	return nil
}

func writeNew(path string, data []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrExists
		}
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

// NewKey makes a key pair from random and writes the encrypted private half
// and the public half (64 hex and a newline) into dir. It refuses when either
// file exists. It returns the public half.
func NewKey(dir string, passphrase []byte, params KDFParams, random io.Reader) (string, error) {
	if !ValidPassphrase(passphrase) {
		return "", fmt.Errorf("the passphrase needs at least %d characters", MinPassphraseRunes)
	}
	if !ASCIIPassphrase(passphrase) {
		return "", errors.New("the passphrase may hold only English letters, digits and signs")
	}
	return writeKey(dir, passphrase, params, random)
}

// writeKey is NewKey after its passphrase rules.
func writeKey(dir string, passphrase []byte, params KDFParams, random io.Reader) (string, error) {
	if params.MemoryKiB < minMemoryKiB || params.MemoryKiB > maxMemoryKiB || params.Time < 1 || params.Time > maxTime ||
		params.Threads < 1 || params.Threads > maxThreads {
		return "", errors.New("key derivation parameters out of range")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := CheckNewKeyFolder(dir); err != nil {
		return "", err
	}
	seed := make([]byte, ed25519.SeedSize)
	defer wipe(seed)
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	for _, b := range [][]byte{seed, salt, nonce} {
		if _, err := io.ReadFull(random, b); err != nil {
			return "", err
		}
	}
	priv := ed25519.NewKeyFromSeed(seed)
	defer wipe(priv)
	public := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	h := keyHeader{Format: KeyFormat, Version: KeyVersion, KDF: "argon2id", KDFTime: params.Time,
		KDFMemoryKiB: params.MemoryKiB, KDFThreads: params.Threads, Salt: base64.StdEncoding.EncodeToString(salt),
		Cipher: "aes-256-gcm", Nonce: base64.StdEncoding.EncodeToString(nonce), PublicKey: public}
	aead, err := sealer(passphrase, h, salt)
	if err != nil {
		return "", err
	}
	sealed := aead.Seal(nil, nonce, seed, h.aad())
	data, err := json.MarshalIndent(keyFile{keyHeader: h, Sealed: base64.StdEncoding.EncodeToString(sealed)}, "", "  ")
	if err != nil {
		return "", err
	}
	keyPath := filepath.Join(dir, KeyFileName)
	if err = writeNew(keyPath, append(data, '\n'), 0o600); err != nil {
		return "", err
	}
	if err = writeNew(filepath.Join(dir, PublicFileName), []byte(public+"\n"), 0o644); err != nil {
		_ = os.Remove(keyPath) // made by this call a moment ago
		return "", err
	}
	return public, nil
}

// readKeyFile reads and checks the key file's form, refusing a link or any
// other non-regular file.
func readKeyFile(dir string) (keyFile, []byte, []byte, error) {
	var k keyFile
	path := filepath.Join(dir, KeyFileName)
	info, err := os.Lstat(path)
	if err != nil {
		return k, nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return k, nil, nil, errors.New("the key file is a link or not a regular file; refused")
	}
	f, err := os.Open(path)
	if err != nil {
		return k, nil, nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return k, nil, nil, err
	}
	if !os.SameFile(info, opened) {
		return k, nil, nil, errors.New("the key file changed while it was opened; refused")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxKeyFileSize+1))
	if err != nil {
		return k, nil, nil, err
	}
	malformed := errors.New("the key file is damaged or not a CelikPanel operator signing key")
	if len(data) > maxKeyFileSize {
		return k, nil, nil, malformed
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&k) != nil || decoder.Decode(new(any)) != io.EOF {
		return k, nil, nil, malformed
	}
	h := k.keyHeader
	salt, saltErr := base64.StdEncoding.Strict().DecodeString(h.Salt)
	nonce, nonceErr := base64.StdEncoding.Strict().DecodeString(h.Nonce)
	if h.Format != KeyFormat || h.Version != KeyVersion || h.KDF != "argon2id" || h.Cipher != "aes-256-gcm" ||
		h.KDFMemoryKiB < minMemoryKiB || h.KDFMemoryKiB > maxMemoryKiB || h.KDFTime < 1 || h.KDFTime > maxTime ||
		h.KDFThreads < 1 || h.KDFThreads > maxThreads || saltErr != nil || len(salt) != 16 || nonceErr != nil ||
		len(nonce) != 12 {
		return k, nil, nil, malformed
	}
	if _, err = operatorlicense.ParsePublicKey(h.PublicKey); err != nil {
		return k, nil, nil, malformed
	}
	return k, salt, nonce, nil
}

// PublicKey returns the public half recorded in dir's key file (no
// passphrase needed: it is not secret).
func PublicKey(dir string) (string, error) {
	k, _, _, err := readKeyFile(dir)
	if err != nil {
		return "", err
	}
	return k.PublicKey, nil
}

// LoadKey opens the key file with the passphrase. The caller wipes the key
// with Wipe when done.
func LoadKey(dir string, passphrase []byte) (ed25519.PrivateKey, error) {
	k, salt, nonce, err := readKeyFile(dir)
	if err != nil {
		return nil, err
	}
	sealed, err := base64.StdEncoding.Strict().DecodeString(k.Sealed)
	if err != nil {
		return nil, errors.New("the key file is damaged or not a CelikPanel operator signing key")
	}
	aead, err := sealer(passphrase, k.keyHeader, salt)
	if err != nil {
		return nil, err
	}
	seed, err := aead.Open(nil, nonce, sealed, k.aad())
	if err != nil || len(seed) != ed25519.SeedSize {
		wipe(seed)
		return nil, ErrWrongPassphrase
	}
	priv := ed25519.NewKeyFromSeed(seed)
	wipe(seed)
	want, _ := hex.DecodeString(k.PublicKey)
	if subtle.ConstantTimeCompare(priv.Public().(ed25519.PublicKey), want) != 1 {
		wipe(priv)
		return nil, ErrWrongPassphrase
	}
	return priv, nil
}

// Licence is one signed operator licence and where it belongs.
type Licence struct {
	Claims operatorlicense.Claims
	File   []byte
}

// SignLicence signs a licence for the server whose /etc/machine-id is
// machineID, for days days, and verifies the result with the public half
// before returning it. It is dated (issued_at) the skew the panel tolerates
// before now, operatorlicense.ClockSkewSeconds, so a signing computer whose
// clock runs a few minutes ahead of the server's does not lock the panel;
// expires_at is issued_at plus the days.
func SignLicence(priv ed25519.PrivateKey, machineID, holder string, days int, now time.Time, random io.Reader) (Licence, error) {
	server, err := operatorlicense.ServerID([]byte(machineID))
	if err != nil {
		return Licence{}, errors.New("the machine id must be the 32 hex characters of the server's /etc/machine-id")
	}
	if !operatorlicense.ValidHolder(holder) {
		return Licence{}, fmt.Errorf("the holder must be 1 to %d printable characters", operatorlicense.MaxHolderRunes)
	}
	if days < 1 || days > MaxDays {
		return Licence{}, fmt.Errorf("days must be between 1 and %d", MaxDays)
	}
	id := make([]byte, 16)
	if _, err = io.ReadFull(random, id); err != nil {
		return Licence{}, err
	}
	issued := now.Unix() - operatorlicense.ClockSkewSeconds
	c := operatorlicense.Claims{Format: operatorlicense.Format, Product: operatorlicense.Product,
		LicenseID: hex.EncodeToString(id), ServerID: server, Holder: holder, IssuedAt: issued,
		ExpiresAt: issued + int64(days)*86400}
	file, err := operatorlicense.Sign(priv, c)
	if err != nil {
		return Licence{}, err
	}
	// The panel's own verifier, with the public half, before anything is written.
	got, err := operatorlicense.Verify(file, priv.Public().(ed25519.PublicKey), server)
	if err != nil || got != c {
		return Licence{}, errors.New("the signed licence did not verify; nothing was written")
	}
	return Licence{Claims: c, File: file}, nil
}

// LicenceFileName is the file SignLicence's result is written to: named after
// the first 12 hex characters of the server id.
func LicenceFileName(serverID string) string {
	return "operator-license-" + serverID[:12] + ".json"
}

// WriteLicence writes the licence next to the key, replacing an earlier file
// of the same server (a renewal) but never a link.
func WriteLicence(dir string, l Licence) (string, error) {
	path := filepath.Join(dir, LicenceFileName(l.Claims.ServerID))
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return "", errors.New("the licence file's place is a link or not a regular file; refused")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".operator-license-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	defer os.Remove(name)
	_, err = f.Write(l.File)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	return path, os.Rename(name, path)
}

// InstallBlock is what the owner pastes into the server's root terminal: one
// command that writes the file with its owner and mode from a here-document
// (no temporary file is left behind). The content is not a secret.
func InstallBlock(l Licence) string {
	const end = "CELIKPANEL_OPERATOR_LICENSE"
	return "install -o root -g " + ServerGroup + " -m 0640 /dev/stdin " + ServerLicenseFile + " <<'" + end + "'\n" +
		string(bytes.TrimRight(l.File, "\n")) + "\n" + end + "\n"
}
