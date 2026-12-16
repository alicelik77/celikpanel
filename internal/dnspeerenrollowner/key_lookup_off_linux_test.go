//go:build linux

package dnspeerenrollowner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The words dnsPeerInspectionInstallReason (cmd/agent) reads as another
// cause; a refusal of the key-lookup program must stay a native step.
var keyLookupOffMisleadingWords = []string{"sshd", "Include", "changed", "exists", "already", "active native", "OpenSSH", "SSH reload failed"}

func keyLookupOffFixtureRoot(t *testing.T, base string) string {
	t.Helper()
	root, err := os.MkdirTemp(base, "peer-false-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func keyLookupOffWrite(t *testing.T, path string) string {
	t.Helper()
	if err := os.WriteFile(path, append([]byte{0x7f, 'E', 'L', 'F'}, bytes.Repeat([]byte{'f'}, 64)...), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func keyLookupOffLink(t *testing.T, path, target string) string {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertKeyLookupOffRefusal(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("refusal = %v, want one naming %q", err, want)
	}
	for _, word := range keyLookupOffMisleadingWords {
		if strings.Contains(err.Error(), word) {
			t.Fatalf("refusal %q carries %q, which the Agent reads as another cause", err, word)
		}
	}
}

// Shapes refused before any ownership is read run without root: a linked
// /usr/bin/false with no GNU file, with a GNU file that is itself a link, and
// with a GNU path that is a directory.
func TestKeyLookupOffRefusesALinkWithoutARegularGNUFile(t *testing.T) {
	root := t.TempDir()
	multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
	cases := map[string]string{
		"no GNU file":           filepath.Join(root, "absent"),
		"GNU file is a link":    keyLookupOffLink(t, filepath.Join(root, "gnufalse-linked"), multicall),
		"GNU path is directory": root,
	}
	for name, gnu := range cases {
		t.Run(name, func(t *testing.T) {
			plain := keyLookupOffLink(t, filepath.Join(t.TempDir(), "false"), multicall)
			got, err := chooseKeyLookupOff(plain, gnu)
			if got != "" {
				t.Fatalf("chose %q", got)
			}
			assertKeyLookupOffRefusal(t, err, "is a symbolic link and "+gnu+" is not a regular file")
			assertKeyLookupOffRefusal(t, err, "gnu-coreutils")
		})
	}
	_, err := chooseKeyLookupOff(filepath.Join(root, "missing"), filepath.Join(root, "absent"))
	assertKeyLookupOffRefusal(t, err, "is missing or unreadable")
}

// The choice, held to readTrustedFile's rule, and the sshd text the writer
// renders with it, which the effective-settings validator accepts exactly.
func TestKeyLookupOffChoiceAndTheValidatorAgree(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root-owned fixture: the rule requires root-owned files and directories, which only root can create")
	}
	key := testKey(t)
	o := SecondaryOptions{PrimaryIP: "192.0.2.10", PeerIP: "192.0.2.11"}
	accepted := func(t *testing.T, plain, gnu, want string) {
		t.Helper()
		got, err := chooseKeyLookupOff(plain, gnu)
		if err != nil || got != want {
			t.Fatalf("choice = %q, %v; want %q", got, err, want)
		}
		for _, p := range []*profile{bindProfile, pdnsProfile} {
			_, _, _, sshd, _ := p.renderFilesWith(o, key, got)
			if !bytes.Contains(sshd, []byte("\n    AuthorizedKeysCommand "+got+"\n")) {
				t.Fatalf("%s: rendered sshd lacks the chosen program:\n%s", p.label, sshd)
			}
			if err := p.checkRestrictedSSHDSettings(parseSSHDSettings(sshd), got); err != nil {
				t.Fatalf("%s: validator refuses what the writer wrote with %s: %v", p.label, got, err)
			}
			other := keyLookupOffPath
			if got == keyLookupOffPath {
				other = keyLookupOffGNUPath
			}
			_, _, _, otherSSHD, _ := p.renderFilesWith(o, key, other)
			if err := p.checkRestrictedSSHDSettings(parseSSHDSettings(otherSSHD), got); err == nil {
				t.Fatalf("%s: validator expecting %s accepts sshd text written with %s", p.label, got, other)
			}
		}
	}

	t.Run("link and regular GNU file", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
		gnu := keyLookupOffWrite(t, filepath.Join(root, "gnufalse"))
		accepted(t, keyLookupOffLink(t, filepath.Join(root, "false"), multicall), gnu, gnu)
	})
	t.Run("plain regular file keeps the plain path", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		plain := keyLookupOffWrite(t, filepath.Join(root, "false"))
		accepted(t, plain, keyLookupOffWrite(t, filepath.Join(root, "gnufalse")), plain)
		accepted(t, plain, filepath.Join(root, "absent"), plain)
	})
	t.Run("GNU file with several hard links", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
		gnu := keyLookupOffWrite(t, filepath.Join(root, "gnufalse"))
		if err := os.Link(gnu, filepath.Join(root, "second-name")); err != nil {
			t.Fatal(err)
		}
		_, err := chooseKeyLookupOff(keyLookupOffLink(t, filepath.Join(root, "false"), multicall), gnu)
		assertKeyLookupOffRefusal(t, err, gnu+" cannot be trusted")
		assertKeyLookupOffRefusal(t, err, "it has 2 hard links and exactly one is required")
	})
	t.Run("GNU file not owned by root", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
		gnu := keyLookupOffWrite(t, filepath.Join(root, "gnufalse"))
		if err := os.Chown(gnu, 65534, 65534); err != nil {
			t.Fatal(err)
		}
		_, err := chooseKeyLookupOff(keyLookupOffLink(t, filepath.Join(root, "false"), multicall), gnu)
		assertKeyLookupOffRefusal(t, err, "it is not owned by root")
	})
	t.Run("GNU file others can write", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
		gnu := keyLookupOffWrite(t, filepath.Join(root, "gnufalse"))
		if err := os.Chmod(gnu, 0o757); err != nil {
			t.Fatal(err)
		}
		_, err := chooseKeyLookupOff(keyLookupOffLink(t, filepath.Join(root, "false"), multicall), gnu)
		assertKeyLookupOffRefusal(t, err, "group or others can write to it")
	})
	t.Run("GNU file under a directory others can write", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		open := filepath.Join(root, "open")
		if err := os.Mkdir(open, 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(open, 0o777); err != nil {
			t.Fatal(err)
		}
		multicall := keyLookupOffWrite(t, filepath.Join(root, "coreutils"))
		gnu := keyLookupOffWrite(t, filepath.Join(open, "gnufalse"))
		_, err := chooseKeyLookupOff(keyLookupOffLink(t, filepath.Join(root, "false"), multicall), gnu)
		assertKeyLookupOffRefusal(t, err, "a directory above it")
	})
	t.Run("plain regular file with several hard links", func(t *testing.T) {
		root := keyLookupOffFixtureRoot(t, "/root")
		plain := keyLookupOffWrite(t, filepath.Join(root, "false"))
		if err := os.Link(plain, filepath.Join(root, "second-name")); err != nil {
			t.Fatal(err)
		}
		_, err := chooseKeyLookupOff(plain, keyLookupOffWrite(t, filepath.Join(root, "gnufalse")))
		assertKeyLookupOffRefusal(t, err, plain+" cannot be trusted")
		assertKeyLookupOffRefusal(t, err, "hard links")
	})
}

// Every system whose /usr/bin/false is a plain file keeps the exact bytes it
// had before: the plain path, and renderFiles' historical sshd text.
func TestKeyLookupOffKeepsUsrBinFalseWhereItIsARegularFile(t *testing.T) {
	entry, err := os.Lstat(keyLookupOffPath)
	if err != nil || !entry.Mode().IsRegular() {
		t.Skip("this host's /usr/bin/false is not a regular file")
	}
	if os.Geteuid() != 0 {
		t.Skip("the system's root-owned /usr/bin/false is checked as root")
	}
	got, err := keyLookupOffCommand()
	if err != nil || got != keyLookupOffPath {
		t.Fatalf("keyLookupOffCommand() = %q, %v; want %s", got, err, keyLookupOffPath)
	}
	key := testKey(t)
	o := SecondaryOptions{PrimaryIP: "192.0.2.10", PeerIP: "192.0.2.11"}
	for _, p := range []*profile{bindProfile, pdnsProfile} {
		_, _, _, chosen, _ := p.renderFilesWith(o, key, got)
		_, _, _, historical, _ := p.renderFiles(o, key)
		if !bytes.Equal(chosen, historical) || !bytes.Contains(historical, []byte("    AuthorizedKeysCommand /usr/bin/false\n")) {
			t.Fatalf("%s: sshd text changed on a system with a regular /usr/bin/false", p.label)
		}
	}
}
