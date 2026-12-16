//go:build linux

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
)

// Bag 1 (16 December 2026): a fresh install takes the newest release on the
// pin's line, chosen by the update's rule and verified by the update's
// verifier; the pin is the floor and the only fallback. The release list and
// the archives are served by the tests' own fake.

var rcInstallDigest = regexp.MustCompile(`[0-9a-fA-F]{64}`)

// rcInstallSigner is a signing key made at run time; the tests' verifier is
// the update's own function with this key in place of Roundcube's.
type rcInstallSigner struct {
	entity      *openpgp.Entity
	armored     string
	fingerprint string
}

func newRCInstallSigner(t *testing.T) rcInstallSigner {
	t.Helper()
	entity, err := openpgp.NewEntity("test publisher", "", "publisher@example.test", nil)
	if err != nil {
		t.Fatal(err)
	}
	var public bytes.Buffer
	w, err := armor.Encode(&public, openpgp.PublicKeyType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := entity.Serialize(w); err != nil {
		t.Fatal(err)
	}
	w.Close()
	return rcInstallSigner{entity, public.String(), strings.ToUpper(hex.EncodeToString(entity.PrimaryKey.Fingerprint[:]))}
}

func (s rcInstallSigner) sign(t *testing.T, data []byte) []byte {
	t.Helper()
	var signature bytes.Buffer
	if err := openpgp.ArmoredDetachSign(&signature, s.entity, bytes.NewReader(data), nil); err != nil {
		t.Fatal(err)
	}
	return signature.Bytes()
}

func (s rcInstallSigner) verify(archive io.Reader, signature []byte) error {
	return verifyRoundcubeSignature(archive, signature, s.armored, s.fingerprint)
}

// rcInstallArchive is a release archive as Roundcube ships it: one top
// folder, the version in program/include/iniset.php.
func rcInstallArchive(t *testing.T, folder, version string) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	files := map[string]string{
		"program/include/iniset.php": "<?php define('RCMAIL_VERSION', '" + version + "');\n",
		"public_html/index.php":      "<?php // " + version + "\n",
		"SQL/sqlite.initial.sql":     "-- " + version + "\n",
	}
	for _, name := range []string{"program/include/iniset.php", "public_html/index.php", "SQL/sqlite.initial.sql"} {
		body := files[name]
		if err := tw.WriteHeader(&tar.Header{Name: folder + "/" + name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg, ModTime: time.Unix(0, 0)}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	return out.Bytes()
}

// rcInstallFake serves the release list and the release files.
type rcInstallFake struct {
	list      string
	listErr   error
	files     map[string][]byte
	requested []string
	logs      []string
}

func (f *rcInstallFake) ops(verify func(io.Reader, []byte) error) roundcubeInstallOps {
	return roundcubeInstallOps{
		releases: func(context.Context) ([]byte, error) {
			if f.listErr != nil {
				return nil, f.listErr
			}
			return []byte(f.list), nil
		},
		download: func(_ context.Context, url string, limit int64, w io.Writer) error {
			f.requested = append(f.requested, url)
			body, ok := f.files[url]
			if !ok {
				return errors.New("HTTP 404")
			}
			if int64(len(body)) > limit {
				return fmt.Errorf("larger than %d bytes", limit)
			}
			_, err := w.Write(body)
			return err
		},
		verify: verify,
		logf:   func(format string, args ...any) { f.logs = append(f.logs, fmt.Sprintf(format, args...)) },
	}
}

func (f *rcInstallFake) serve(t *testing.T, signer rcInstallSigner, version string) []byte {
	t.Helper()
	archive := rcInstallArchive(t, "roundcubemail-"+version, version)
	f.files[roundcubeReleaseURL(version, "")] = archive
	f.files[roundcubeReleaseURL(version, ".asc")] = signer.sign(t, archive)
	return archive
}

// The list as GitHub gives it: a draft, a pre-release and another line are
// newer than the newest stable 1.6 release, and each is served signed.
const rcInstallList = `[
 {"tag_name":"1.7.5","draft":false,"prerelease":false},
 {"tag_name":"1.6.25","draft":false,"prerelease":true},
 {"tag_name":"1.6.24","draft":true,"prerelease":false},
 {"tag_name":"1.6.23-rc1","draft":false,"prerelease":false},
 {"tag_name":"1.6.22","draft":false,"prerelease":false},
 {"tag_name":"1.6.21","draft":false,"prerelease":false},
 {"tag_name":"1.6.20","draft":false,"prerelease":false},
 {"tag_name":"1.6.19","draft":false,"prerelease":false}
]`

// rcInstallFixture pins 1.6.20 (served, with its digest as the pinned one)
// and serves every newer tag of the list signed by the run-time key.
func rcInstallFixture(t *testing.T) (*rcInstallFake, rcInstallSigner, []byte, *os.File) {
	t.Helper()
	signer := newRCInstallSigner(t)
	fake := &rcInstallFake{list: rcInstallList, files: map[string][]byte{}}
	pinned := rcInstallArchive(t, "roundcubemail-1.6.20", "1.6.20")
	fake.files[roundcubeReleaseURL("1.6.20", "")] = pinned
	for _, version := range []string{"1.7.5", "1.6.25", "1.6.24", "1.6.22"} {
		fake.serve(t, signer, version)
	}
	sum := sha256.Sum256(pinned)
	previousVersion, previousSHA := roundcubeVersion, roundcubeSHA256
	roundcubeVersion, roundcubeSHA256 = "1.6.20", hex.EncodeToString(sum[:])
	t.Cleanup(func() { roundcubeVersion, roundcubeSHA256 = previousVersion, previousSHA })
	archive, err := os.CreateTemp(t.TempDir(), "rc-dl-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { archive.Close() })
	return fake, signer, pinned, archive
}

func rcInstallFileIs(t *testing.T, archive *os.File, want []byte) {
	t.Helper()
	got, err := os.ReadFile(archive.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		version, _ := roundcubeArchiveVersion(bytes.NewReader(got))
		t.Fatalf("the archive left for the install is %d bytes saying %q, not the one expected", len(got), version)
	}
}

func rcInstallLogged(fake *rcInstallFake, parts ...string) bool {
	for _, line := range fake.logs {
		all := true
		for _, part := range parts {
			all = all && strings.Contains(line, part)
		}
		if all {
			return true
		}
	}
	return false
}

func TestAFreshRoundcubeInstallTakesTheNewestSignedReleaseOnThePinsLine(t *testing.T) {
	fake, signer, _, archive := rcInstallFixture(t)
	want := fake.files[roundcubeReleaseURL("1.6.22", "")]
	version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
	if err != nil || version != "1.6.22" {
		t.Fatalf("version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, want)
	for _, url := range fake.requested {
		for _, never := range []string{"/1.7.5/", "/1.6.25/", "/1.6.24/", "/1.6.23-rc1/", "/1.6.20/"} {
			if strings.Contains(url, never) {
				t.Fatalf("%s was fetched: %v", url, fake.requested)
			}
		}
	}
	if !rcInstallLogged(fake, "1.6.22", "signing key") {
		t.Fatalf("logs: %q", fake.logs)
	}
}

func TestAFreshRoundcubeInstallTakesThePinWhenTheReleaseListCannotBeRead(t *testing.T) {
	fake, signer, pinned, archive := rcInstallFixture(t)
	fake.listErr = errors.New("Roundcube's release list answered HTTP 403")
	version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
	if err != nil || version != "1.6.20" {
		t.Fatalf("version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, pinned)
	if !rcInstallLogged(fake, "release list", "HTTP 403", "pinned Roundcube 1.6.20") {
		t.Fatalf("logs: %q", fake.logs)
	}
	fake.listErr, fake.list = nil, "not a list"
	if version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive); err != nil || version != "1.6.20" {
		t.Fatalf("an unreadable list: version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, pinned)
}

func TestAFreshRoundcubeInstallTakesThePinWhenTheNewerArchiveOrSignatureCannotBeFetched(t *testing.T) {
	for _, missing := range []string{"", ".asc"} {
		t.Run("missing"+missing, func(t *testing.T) {
			fake, signer, pinned, archive := rcInstallFixture(t)
			delete(fake.files, roundcubeReleaseURL("1.6.22", missing))
			version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
			if err != nil || version != "1.6.20" {
				t.Fatalf("version=%q err=%v", version, err)
			}
			rcInstallFileIs(t, archive, pinned)
			if !rcInstallLogged(fake, "1.6.22", "could not be downloaded", "HTTP 404", "pinned Roundcube 1.6.20") {
				t.Fatalf("logs: %q", fake.logs)
			}
		})
	}
	t.Run("too large", func(t *testing.T) {
		fake, signer, pinned, archive := rcInstallFixture(t)
		fake.files[roundcubeReleaseURL("1.6.22", ".asc")] = bytes.Repeat([]byte("x"), roundcubeSignatureMax+1)
		if version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive); err != nil || version != "1.6.20" {
			t.Fatalf("version=%q err=%v", version, err)
		}
		rcInstallFileIs(t, archive, pinned)
	})
}

// A signature that is fetched and does not verify: the newer release is
// never installed, the pin is, and the refusal is in the log with its reason.
func TestAFreshRoundcubeInstallNeverTakesABadlySignedReleaseAndInstallsThePin(t *testing.T) {
	cases := map[string]func(t *testing.T, fake *rcInstallFake, signer rcInstallSigner) func(io.Reader, []byte) error{
		// The host's own verifier (Roundcube's pinned key) and a signature
		// by another key.
		"another key, the host's verifier": func(t *testing.T, fake *rcInstallFake, signer rcInstallSigner) func(io.Reader, []byte) error {
			return hostRoundcubeInstallOps().verify
		},
		"a changed archive": func(t *testing.T, fake *rcInstallFake, signer rcInstallSigner) func(io.Reader, []byte) error {
			changed := append([]byte(nil), fake.files[roundcubeReleaseURL("1.6.22", "")]...)
			changed[len(changed)/2] ^= 0xff
			fake.files[roundcubeReleaseURL("1.6.22", "")] = changed
			return signer.verify
		},
		"not a signature": func(t *testing.T, fake *rcInstallFake, signer rcInstallSigner) func(io.Reader, []byte) error {
			fake.files[roundcubeReleaseURL("1.6.22", ".asc")] = []byte("-----BEGIN PGP SIGNATURE-----\nnonsense\n")
			return signer.verify
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			fake, signer, pinned, archive := rcInstallFixture(t)
			verify := prepare(t, fake, signer)
			version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(verify), archive)
			if err != nil || version != "1.6.20" {
				t.Fatalf("version=%q err=%v", version, err)
			}
			rcInstallFileIs(t, archive, pinned)
			if !rcInstallLogged(fake, "REFUSED Roundcube 1.6.22", "signature did not verify", "pinned Roundcube 1.6.20") {
				t.Fatalf("logs: %q", fake.logs)
			}
			for _, line := range fake.logs {
				if rcInstallDigest.MatchString(line) {
					t.Fatalf("a digest is in the log: %q", line)
				}
			}
		})
	}
}

// A signed archive that says it is another release is refused the same way.
func TestAFreshRoundcubeInstallRefusesASignedArchiveOfAnotherRelease(t *testing.T) {
	fake, signer, pinned, archive := rcInstallFixture(t)
	other := rcInstallArchive(t, "roundcubemail-1.6.22", "1.7.5")
	fake.files[roundcubeReleaseURL("1.6.22", "")] = other
	fake.files[roundcubeReleaseURL("1.6.22", ".asc")] = signer.sign(t, other)
	version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
	if err != nil || version != "1.6.20" {
		t.Fatalf("version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, pinned)
	if !rcInstallLogged(fake, "REFUSED Roundcube 1.6.22", `"1.7.5"`) {
		t.Fatalf("logs: %q", fake.logs)
	}
	// A signed archive that does not say its version at all.
	fake.logs = nil
	empty := rcInstallArchive(t, "roundcubemail-1.6.22", "")
	fake.files[roundcubeReleaseURL("1.6.22", "")] = empty
	fake.files[roundcubeReleaseURL("1.6.22", ".asc")] = signer.sign(t, empty)
	if version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive); err != nil || version != "1.6.20" {
		t.Fatalf("version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, pinned)
	if !rcInstallLogged(fake, "REFUSED Roundcube 1.6.22", "version could not be read", "does not say the version") {
		t.Fatalf("logs: %q", fake.logs)
	}
}

func TestAFreshRoundcubeInstallNeverGoesBelowThePin(t *testing.T) {
	fake, signer, pinned, archive := rcInstallFixture(t)
	fake.list = `[{"tag_name":"1.6.19","draft":false,"prerelease":false},{"tag_name":"1.6.18","draft":false,"prerelease":false}]`
	fake.serve(t, signer, "1.6.19")
	version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
	if err != nil || version != "1.6.20" {
		t.Fatalf("version=%q err=%v", version, err)
	}
	rcInstallFileIs(t, archive, pinned)
	if len(fake.requested) != 1 || fake.requested[0] != roundcubeReleaseURL("1.6.20", "") {
		t.Fatalf("requested: %v", fake.requested)
	}
}

// The fallback stays as strict as the install was: the pinned archive only
// with its pinned digest.
func TestAFreshRoundcubeInstallRefusesAPinnedArchiveWithAnotherDigest(t *testing.T) {
	fake, signer, _, archive := rcInstallFixture(t)
	fake.listErr = errors.New("unreachable")
	fake.files[roundcubeReleaseURL("1.6.20", "")] = rcInstallArchive(t, "roundcubemail-1.6.20", "1.6.20-changed")
	if version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("version=%q err=%v", version, err)
	}
}

// After a fresh install with the network reachable the update check finds
// nothing to offer; after the pinned fallback it says the truth.
func TestAfterAFreshRoundcubeInstallTheUpdateCheckOffersNothing(t *testing.T) {
	for _, reachable := range []bool{true, false} {
		t.Run(fmt.Sprintf("list reachable %v", reachable), func(t *testing.T) {
			fake, signer, _, archive := rcInstallFixture(t)
			if !reachable {
				fake.listErr = errors.New("unreachable")
			}
			version, err := fetchRoundcubeInstallArchive(context.Background(), fake.ops(signer.verify), archive)
			if err != nil {
				t.Fatal(err)
			}
			original := webmailBaseDir
			webmailBaseDir = filepath.Join(t.TempDir(), "celikpanel-webmail")
			t.Cleanup(func() { webmailBaseDir = original })
			if err := os.MkdirAll(webmailBaseDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("tar", "-xzf", archive.Name(), "-C", webmailBaseDir, "--strip-components=1").CombinedOutput(); err != nil {
				t.Fatalf("tar: %v: %s", err, out)
			}
			mustWriteTestFile(t, filepath.Join(webmailBaseDir, "config", "config.inc.php"), []byte("<?php\n"), 0o600)
			mustWriteTestFile(t, filepath.Join(webmailBaseDir, "db", "roundcube.sqlite3"), []byte("db"), 0o600)
			if got := roundcubeTreeVersion(webmailBaseDir); got != version {
				t.Fatalf("the tree says %q, the install chose %q", got, version)
			}
			previousFetch := roundcubeFetchReleases
			roundcubeFetchReleases = func(context.Context, bool) ([]byte, time.Time, error) {
				return []byte(rcInstallList), time.Now(), nil
			}
			t.Cleanup(func() { roundcubeFetchReleases = previousFetch })
			check := roundcubeUpdateCheck(context.Background(), false)
			if check.Error != "" || check.Version != version || check.LatestOnLine != "1.6.22" {
				t.Fatalf("check = %+v", check)
			}
			if check.UpdateAvailable == reachable {
				t.Fatalf("installed %s with the list reachable=%v, and the check offers an update=%v", version, reachable, check.UpdateAvailable)
			}
		})
	}
}

// One verifier and one download, the update's: the install's host sources
// are the same functions.
func TestAFreshRoundcubeInstallUsesTheUpdatesVerifierAndDownload(t *testing.T) {
	install, update := hostRoundcubeInstallOps(), hostRoundcubeUpdateOps()
	if reflect.ValueOf(install.verify).Pointer() != reflect.ValueOf(update.verify).Pointer() ||
		reflect.ValueOf(install.verify).Pointer() != reflect.ValueOf(verifyRoundcubeRelease).Pointer() {
		t.Fatal("the install does not verify with the update's verifier")
	}
	if reflect.ValueOf(install.download).Pointer() != reflect.ValueOf(update.download).Pointer() {
		t.Fatal("the install does not download with the update's download")
	}
	signer := newRCInstallSigner(t)
	archive := rcInstallArchive(t, "roundcubemail-1.6.22", "1.6.22")
	if err := install.verify(bytes.NewReader(archive), signer.sign(t, archive)); err == nil {
		t.Fatal("the host verifier accepted a signature by another key")
	}
}

func TestRoundcubeArchiveVersionNeedsExactlyOneIniset(t *testing.T) {
	if got, err := roundcubeArchiveVersion(bytes.NewReader(rcInstallArchive(t, "roundcubemail-1.6.22", "1.6.22"))); err != nil || got != "1.6.22" {
		t.Fatalf("got %q err %v", got, err)
	}
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, version := range []string{"1.6.22", "1.7.5"} {
		body := "<?php define('RCMAIL_VERSION', '" + version + "');\n"
		tw.WriteHeader(&tar.Header{Name: "roundcubemail-1.6.22/program/include/iniset.php", Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	if got, err := roundcubeArchiveVersion(bytes.NewReader(out.Bytes())); err == nil {
		t.Fatalf("two copies read as %q", got)
	}
	if got, err := roundcubeArchiveVersion(bytes.NewReader([]byte("not gzip"))); err == nil {
		t.Fatalf("not an archive read as %q", got)
	}
	// Only the top folder's program/include/iniset.php counts; a file of the
	// same name deeper in the tree (a plugin's, a vendor's) does not.
	out.Reset()
	gz = gzip.NewWriter(&out)
	tw = tar.NewWriter(gz)
	for name, version := range map[string]string{
		"roundcubemail-1.6.22/program/include/iniset.php":               "1.6.22",
		"roundcubemail-1.6.22/plugins/old/program/include/iniset.php":   "1.5.0",
		"roundcubemail-1.6.22/vendor/x/program/include/iniset.php.dist": "1.5.0",
		"roundcubemail-1.6.22/skins/elastic/program/include/iniset.php": "1.5.0",
	} {
		body := "<?php define('RCMAIL_VERSION', '" + version + "');\n"
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	if got, err := roundcubeArchiveVersion(bytes.NewReader(out.Bytes())); err != nil || got != "1.6.22" {
		t.Fatalf("got %q err %v", got, err)
	}
}

// The install unpacks only what fetchRoundcubeInstallArchive left, checks
// that the unpacked tree says it is that release before the tree is
// published, and has no download or checksum of its own.
func TestAFreshRoundcubeInstallChecksTheUnpackedTreeBeforePublishing(t *testing.T) {
	source, err := os.ReadFile("webmail_rpc.go")
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(source), "func (a *Agent) installRoundcubeWith(")
	end := strings.Index(string(source), "type webmailCommandRunner")
	if start < 0 || end <= start {
		t.Fatal("installRoundcubeWith source boundaries not found")
	}
	body := string(source[start:end])
	fetch := strings.Index(body, "version, err := fetchRoundcubeInstallArchive(ctx, roundcubeInstallSource(), tmp)")
	unpack := strings.Index(body, `"tar", "-xzf", tmp.Name()`)
	check := strings.Index(body, "if got := roundcubeTreeVersion(stage); got != version {")
	publish := strings.Index(body, "publishRoundcubeStage(stage, webmailBaseDir)")
	if fetch < 0 || unpack < fetch || check < unpack || publish < check {
		t.Fatalf("order: fetch %d, unpack %d, check %d, publish %d", fetch, unpack, check, publish)
	}
	for _, own := range []string{"http.", "roundcubeSHA256", "sha256.", "roundcubeVersion"} {
		if strings.Contains(body, own) {
			t.Fatalf("the install has its own %q", own)
		}
	}
}
