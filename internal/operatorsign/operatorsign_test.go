package operatorsign

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
)

// Fast parameters for tests only; the tool uses DefaultKDF.
var testKDF = KDFParams{Time: 1, MemoryKiB: minMemoryKiB, Threads: 1}

const testPass = "correct horse battery"
const testMachine = "0123456789abcdef0123456789abcdef"

// The same vector internal/licensing/operatorlicense pins for this machine id.
const serverIDVector = "e3aac186dfddc1aef5381e595ad58bcc41d9b16f8d0d87ff953a856e014c7680"

func makeKey(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	public, err := NewKey(dir, []byte(testPass), testKDF, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return dir, public
}

func TestKeyFileIsUselessWithoutThePassphrase(t *testing.T) {
	dir, public := makeKey(t)
	data, err := os.ReadFile(filepath.Join(dir, KeyFileName))
	if err != nil {
		t.Fatal(err)
	}
	priv, err := LoadKey(dir, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	seed := priv.Seed()
	for _, form := range [][]byte{seed, []byte(hex.EncodeToString(seed)), []byte(base64.StdEncoding.EncodeToString(seed)),
		[]byte(base64.RawStdEncoding.EncodeToString(seed)), priv, []byte(base64.StdEncoding.EncodeToString(priv))} {
		if bytes.Contains(data, form) {
			t.Fatal("the key file carries the private key in the clear")
		}
	}
	if hex.EncodeToString(priv.Public().(ed25519.PublicKey)) != public {
		t.Fatal("opened key does not match its public half")
	}
	for _, wrong := range []string{"", "correct horse batterY", testPass + " ", "x"} {
		if _, err := LoadKey(dir, []byte(wrong)); !errors.Is(err, ErrWrongPassphrase) {
			t.Fatalf("passphrase %q: %v", wrong, err)
		}
	}
	// Every header field is bound to the sealed key: change one, and even the
	// right passphrase no longer opens it.
	var k map[string]any
	if err := json.Unmarshal(data, &k); err != nil {
		t.Fatal(err)
	}
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	for field, value := range map[string]any{
		"kdf_time":       float64(2),
		"kdf_memory_kib": float64(minMemoryKiB * 2),
		"public_key":     hex.EncodeToString(other),
	} {
		changed := map[string]any{}
		for name, v := range k {
			changed[name] = v
		}
		changed[field] = value
		b, _ := json.Marshal(changed)
		tampered := t.TempDir()
		if err := os.WriteFile(filepath.Join(tampered, KeyFileName), b, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadKey(tampered, []byte(testPass)); !errors.Is(err, ErrWrongPassphrase) {
			t.Fatalf("changed %s: %v", field, err)
		}
	}
	// Out-of-range costs and unknown fields are refused before any derivation.
	for field, value := range map[string]any{"kdf_memory_kib": float64(maxMemoryKiB + 1), "kdf_time": float64(0), "extra": "x",
		"format": "other", "version": float64(2)} {
		changed := map[string]any{}
		for name, v := range k {
			changed[name] = v
		}
		changed[field] = value
		b, _ := json.Marshal(changed)
		tampered := t.TempDir()
		_ = os.WriteFile(filepath.Join(tampered, KeyFileName), b, 0o600)
		if _, err := LoadKey(tampered, []byte(testPass)); err == nil || errors.Is(err, ErrWrongPassphrase) {
			t.Fatalf("%s=%v: %v", field, value, err)
		}
	}
}

// The sealed key is bound to its header bytes: with the right passphrase it
// opens only with the header as additional data, never without it.
func TestSealedKeyIsBoundToItsHeader(t *testing.T) {
	dir, _ := makeKey(t)
	k, salt, nonce, err := readKeyFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := base64.StdEncoding.Strict().DecodeString(k.Sealed)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := sealer([]byte(testPass), k.keyHeader, salt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := aead.Open(nil, nonce, sealed, k.aad()); err != nil {
		t.Fatalf("with its header: %v", err)
	}
	if _, err := aead.Open(nil, nonce, sealed, nil); err == nil {
		t.Fatal("the sealed key opens without its header")
	}
}

func TestNewKeyNeverOverwrites(t *testing.T) {
	dir, _ := makeKey(t)
	before, _ := os.ReadFile(filepath.Join(dir, KeyFileName))
	beforePublic, _ := os.ReadFile(filepath.Join(dir, PublicFileName))
	if _, err := NewKey(dir, []byte(testPass), testKDF, rand.Reader); !errors.Is(err, ErrExists) {
		t.Fatalf("second NewKey: %v", err)
	}
	// Only the public file present still refuses, and so does a link.
	only := t.TempDir()
	_ = os.WriteFile(filepath.Join(only, PublicFileName), []byte("x\n"), 0o644)
	if _, err := NewKey(only, []byte(testPass), testKDF, rand.Reader); !errors.Is(err, ErrExists) {
		t.Fatalf("NewKey over a public file: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, KeyFileName))
	afterPublic, _ := os.ReadFile(filepath.Join(dir, PublicFileName))
	if !bytes.Equal(before, after) || !bytes.Equal(beforePublic, afterPublic) {
		t.Fatal("a refused NewKey changed the key")
	}
	if _, err := os.Stat(filepath.Join(only, KeyFileName)); !os.IsNotExist(err) {
		t.Fatal("a refused NewKey left a key file")
	}
	if _, err := NewKey(t.TempDir(), []byte("short pass"), testKDF, rand.Reader); err == nil {
		t.Fatal("a passphrase under 12 characters was accepted")
	}
}

func TestLinkedKeyFileIsRefused(t *testing.T) {
	dir, _ := makeKey(t)
	linked := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, KeyFileName), filepath.Join(linked, KeyFileName)); err != nil {
		t.Skipf("symbolic links unavailable here: %v", err)
	}
	if _, err := LoadKey(linked, []byte(testPass)); err == nil || !strings.Contains(err.Error(), "link") {
		t.Fatalf("linked key file: %v", err)
	}
	if _, err := PublicKey(linked); err == nil {
		t.Fatal("public half read through a link")
	}
}

// sign never writes through a link at the licence file's place: it refuses,
// and the link and what it points to stay as they were.
func TestWriteLicenceRefusesALink(t *testing.T) {
	dir, _ := makeKey(t)
	priv, err := LoadKey(dir, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	l, err := SignLicence(priv, testMachine, "CelikPanel Frankfurt", DefaultDays, time.Unix(1_800_000_000, 0), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "elsewhere.json")
	if err := os.WriteFile(target, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	place := filepath.Join(dir, LicenceFileName(l.Claims.ServerID))
	if err := os.Symlink(target, place); err != nil {
		t.Skipf("symbolic links unavailable here: %v", err)
	}
	before := listNames(t, dir)
	if _, err := WriteLicence(dir, l); err == nil || !strings.Contains(err.Error(), "link") {
		t.Fatalf("WriteLicence over a link: %v", err)
	}
	if info, err := os.Lstat(place); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v %v", info, err)
	}
	if b, _ := os.ReadFile(target); string(b) != "before\n" {
		t.Fatalf("the link's target was changed: %q", b)
	}
	if after := listNames(t, dir); strings.Join(after, ",") != strings.Join(before, ",") {
		t.Fatalf("files before %v, after %v", before, after)
	}
}

func listNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestSignedLicenceVerifiesAndBindsTheServer(t *testing.T) {
	dir, public := makeKey(t)
	priv, err := LoadKey(dir, []byte(testPass))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	l, err := SignLicence(priv, testMachine+"\n", "CelikPanel Frankfurt", DefaultDays, now, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// Dated the panel's skew (5 minutes) before the signing clock, so that a
	// clock a little ahead of the server's does not lock it; the term counts
	// from that date.
	if operatorlicense.ClockSkewSeconds != 300 || l.Claims.ServerID != serverIDVector ||
		l.Claims.IssuedAt != now.Unix()-300 || l.Claims.ExpiresAt != now.Unix()-300+365*86400 {
		t.Fatalf("claims %+v", l.Claims)
	}
	key, _ := operatorlicense.ParsePublicKey(public)
	if _, err := operatorlicense.Verify(l.File, key, serverIDVector); err != nil {
		t.Fatal(err)
	}
	path, err := WriteLicence(dir, l)
	if err != nil || filepath.Base(path) != "operator-license-e3aac186dfdd.json" {
		t.Fatalf("WriteLicence = %s, %v", path, err)
	}
	block := InstallBlock(l)
	if !strings.HasPrefix(block, "install -o root -g celikpanel -m 0640 /dev/stdin /etc/celikpanel/operator-license.json <<'CELIKPANEL_OPERATOR_LICENSE'\n") ||
		!strings.HasSuffix(block, "\nCELIKPANEL_OPERATOR_LICENSE\n") || strings.Count(block, "\n") != 3 {
		t.Fatalf("install block:\n%s", block)
	}
	for _, bad := range []struct {
		machine, holder string
		days            int
	}{{"", "x", 1}, {strings.Repeat("0", 32), "x", 1}, {testMachine, "", 1}, {testMachine, "x", 0}, {testMachine, "x", 367}} {
		if _, err := SignLicence(priv, bad.machine, bad.holder, bad.days, now, rand.Reader); err == nil {
			t.Fatalf("signed %+v", bad)
		}
	}
	if l, err := SignLicence(priv, testMachine, "x", MaxDays, now, rand.Reader); err != nil || MaxDays != 366 ||
		l.Claims.ExpiresAt-l.Claims.IssuedAt != operatorlicense.MaxTermSeconds {
		t.Fatalf("366 days: %+v %v", l.Claims, err)
	}
}

func TestNonASCIIPassphraseIsRefusedForNewKeysOnly(t *testing.T) {
	turkish := []byte("eski parola ğüşıöç 2026")
	if _, err := NewKey(t.TempDir(), turkish, testKDF, rand.Reader); err == nil || !strings.Contains(err.Error(), "English letters") {
		t.Fatalf("NewKey with a Turkish letter: %v", err)
	}
	// A key whose passphrase was made before the rule still opens and signs.
	dir := t.TempDir()
	if _, err := writeKey(dir, turkish, testKDF, rand.Reader); err != nil {
		t.Fatal(err)
	}
	priv, err := LoadKey(dir, turkish)
	if err != nil {
		t.Fatalf("LoadKey refused an earlier non-ASCII passphrase: %v", err)
	}
	if _, err := SignLicence(priv, testMachine, "x", 1, time.Unix(1_800_000_000, 0), rand.Reader); err != nil {
		t.Fatal(err)
	}
	for _, ok := range []string{" !~", "AZaz09"} {
		if !ASCIIPassphrase([]byte(ok)) {
			t.Fatalf("%q refused", ok)
		}
	}
	for _, bad := range []string{"\t", "\x7f", "ı", "\x00"} {
		if ASCIIPassphrase([]byte(bad)) {
			t.Fatalf("%q accepted", bad)
		}
	}
}
