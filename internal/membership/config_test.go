package membership

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSigningKeyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, SigningKeyFile)
	_, secret, _ := ed25519.GenerateKey(rand.Reader)
	text := base64.StdEncoding.EncodeToString(secret)
	refused := func(what string) {
		t.Helper()
		if _, err := ReadSigningKey(dir); err == nil {
			t.Fatalf("%s was accepted", what)
		} else if strings.Contains(err.Error(), text[:12]) {
			t.Fatalf("%s: the error carries the key", what)
		}
	}
	write := func(content string, mode os.FileMode) {
		t.Helper()
		_ = os.Remove(path)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	refused("a missing file")
	write(text+"\n", 0o600)
	if key, err := ReadSigningKey(dir); err != nil || !key.Equal(secret) {
		t.Fatalf("the key: %v", err)
	}
	write(text[:40], 0o600)
	refused("half a key")
	if runtime.GOOS == "windows" {
		return
	}
	write(text, 0o640)
	refused("a key the group can read")
	write(text, 0o604)
	refused("a key everybody can read")
	other := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(other, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(path)
	if err := os.Symlink(other, path); err != nil {
		t.Fatal(err)
	}
	refused("a link")
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	_, secret, _ := ed25519.GenerateKey(rand.Reader)
	if err := os.WriteFile(filepath.Join(dir, SigningKeyFile), []byte(base64.StdEncoding.EncodeToString(secret)), 0o600); err != nil {
		t.Fatal(err)
	}
	load := func(pairs ...string) (Config, error) {
		env := map[string]string{}
		for i := 0; i < len(pairs); i += 2 {
			env[pairs[i]] = pairs[i+1]
		}
		return LoadConfig(dir, func(name string) string { return env[name] })
	}
	mail := []string{"SITE_ORIGIN", "https://example.test", "SMTP_HOST", "mail.example.test", "SMTP_USERNAME", "noreply@example.test", "SMTP_PASSWORD", "kept-out-of-errors"}
	c, err := load(mail...)
	if err != nil || c.Origin != "https://example.test" || c.SMTP.Port != 465 || c.Sender != "noreply@example.test" {
		t.Fatalf("%+v %v", c, err)
	}
	if c, err = load(append([]string{"MAIL_SENDER", "accounts@example.test", "SMTP_PORT", "2465"}, mail...)...); err != nil || c.SMTP.Port != 2465 || c.Sender != "accounts@example.test" {
		t.Fatalf("%+v %v", c, err)
	}
	if c, err = load("SITE_ORIGIN", "https://example.test"); err != nil || c.SMTP != nil {
		t.Fatalf("no mail settings: %+v %v", c, err)
	}
	for _, origin := range []string{"", "example.test", "http://example.test", "https://", "https://example.test/", "https://example.test/account", "https://a@example.test"} {
		if _, err := load("SITE_ORIGIN", origin); err == nil {
			t.Errorf("SITE_ORIGIN %q was accepted", origin)
		}
	}
	for _, change := range [][]string{{"SMTP_PORT", "465x"}, {"SMTP_PORT", "0"}, {"SMTP_USERNAME", "noreply"}, {"SMTP_PASSWORD", ""}, {"SMTP_HOST", ""}} {
		if _, err := load(append(append([]string{}, mail...), change...)...); err == nil || strings.Contains(err.Error(), "kept-out-of-errors") {
			t.Errorf("%v: %v", change, err)
		}
	}
}
