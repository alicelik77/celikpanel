package dbmanagerrelease

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/x509"
	"debug/elf"
	"encoding/binary"
	"encoding/pem"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeELF writes the smallest ELF file debug/elf reads: a 64-bit header and
// one loadable segment, with an interpreter segment when interp is set.
func fakeELF(t *testing.T, machine elf.Machine, typ elf.Type, interp bool) []byte {
	t.Helper()
	phnum := 1
	if interp {
		phnum = 2
	}
	tail := []byte("/lib64/ld-x.so\x00\x00")
	total := 64 + 56*phnum + len(tail)
	var b bytes.Buffer
	hdr := elf.Header64{Type: uint16(typ), Machine: uint16(machine), Version: uint32(elf.EV_CURRENT),
		Entry: 0x400000, Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: uint16(phnum), Shentsize: 64}
	copy(hdr.Ident[:], []byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT), byte(elf.ELFOSABI_NONE)})
	progs := []elf.Prog64{{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_X), Vaddr: 0x400000, Paddr: 0x400000,
		Filesz: uint64(total), Memsz: uint64(total), Align: 0x1000}}
	if interp {
		progs = append(progs, elf.Prog64{Type: uint32(elf.PT_INTERP), Flags: uint32(elf.PF_R), Off: uint64(64 + 56*phnum),
			Filesz: uint64(len(tail)), Memsz: uint64(len(tail)), Align: 1})
	}
	for _, v := range []any{hdr, progs} {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	b.Write(tail)
	return b.Bytes()
}

type tarEntry struct {
	name string
	typ  byte
	mode int64
	data []byte
	link string
}

type spec struct {
	program  []byte
	entries  func(top string, s *spec) []tarEntry
	manifest func(lines []string) []string
	signer   ed25519.PrivateKey
	after    func(r *fixture)
}

type fixture struct {
	pin                         Pin
	key, manifest, sig, archive []byte
}

var (
	releaseKey = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))
	otherKey   = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9}, ed25519.SeedSize))
)

func keyPEM(t *testing.T, k ed25519.PrivateKey) []byte {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(k.Public())
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
}

func releaseEntries(top string, s *spec) []tarEntry {
	return []tarEntry{
		{name: top + "/", typ: tar.TypeDir, mode: 0o755},
		{name: top + "/LICENSE", typ: tar.TypeReg, mode: 0o644, data: []byte("licence text\n")},
		{name: top + "/RELEASE", typ: tar.TypeReg, mode: 0o644, data: []byte("version=v1.2.3-beta.1\ncommit=" + strings.Repeat("c", 40) + "\nos=linux\narch=amd64\n")},
		{name: top + "/THIRD-PARTY-NOTICES", typ: tar.TypeReg, mode: 0o644, data: []byte("notices\n")},
		{name: top + "/celikdbmanager", typ: tar.TypeReg, mode: 0o755, data: s.program},
		{name: top + "/screens/", typ: tar.TypeDir, mode: 0o755},
		{name: top + "/screens/assets/", typ: tar.TypeDir, mode: 0o755},
		{name: top + "/screens/assets/index-A1.js", typ: tar.TypeReg, mode: 0o644, data: []byte("js")},
		{name: top + "/screens/index.html", typ: tar.TypeReg, mode: 0o644, data: []byte("<!doctype html>")},
		{name: top + "/systemd/", typ: tar.TypeDir, mode: 0o755},
		{name: top + "/systemd/celikdbmanager.service", typ: tar.TypeReg, mode: 0o644, data: []byte("[Unit]\n")},
	}
}

func buildRelease(t *testing.T, change func(*spec)) fixture {
	t.Helper()
	s := &spec{program: fakeELF(t, elf.EM_X86_64, elf.ET_EXEC, false), entries: releaseEntries, signer: releaseKey}
	if change != nil {
		change(s)
	}
	pin := Pin{Version: "v1.2.3-beta.1", OS: "linux", Arch: "amd64", Commit: strings.Repeat("c", 40),
		ManifestFormat: ManifestFormat, LargeAnswers: 2, MemoryMaxMiB: 256,
		Source: "https://example.org/celikdbmanager/tree/" + strings.Repeat("c", 40)}
	pin.Archive = pin.TopFolder() + ".tar.gz"
	var archive bytes.Buffer
	zw := gzip.NewWriter(&archive)
	tw := tar.NewWriter(zw)
	for _, e := range s.entries(pin.TopFolder(), s) {
		h := &tar.Header{Name: e.name, Typeflag: e.typ, Mode: e.mode, Size: int64(len(e.data)), Linkname: e.link, Format: tar.FormatPAX}
		if e.typ != tar.TypeReg {
			h.Size = 0
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := tw.Write(e.data); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	pin.ArchiveSHA256 = sha256Hex(archive.Bytes())
	lines := []string{"format=" + ManifestFormat, "version=" + pin.Version, "commit=" + pin.Commit, "os=linux", "arch=amd64",
		"archive=" + pin.Archive, "archive_sha256=" + pin.ArchiveSHA256, "archive_size=" + strconv.Itoa(archive.Len())}
	if s.manifest != nil {
		lines = s.manifest(lines)
	}
	manifest := []byte(strings.Join(lines, "\n") + "\n")
	key := keyPEM(t, releaseKey)
	pin.ManifestSHA256 = sha256Hex(manifest)
	pin.ProgramSHA256 = sha256Hex(s.program)
	pin.SigningKeySHA256 = sha256Hex(key)
	f := fixture{pin: pin, key: key, manifest: manifest, sig: ed25519.Sign(s.signer, manifest), archive: archive.Bytes()}
	if s.after != nil {
		s.after(&f)
	}
	return f
}

func (f fixture) verify(lim limits) (*Release, error) {
	return verify(f.pin, f.key, f.manifest, f.sig, f.archive, lim)
}

func TestVerifyAcceptsTheReleaseLayout(t *testing.T) {
	r, err := buildRelease(t, nil).verify(defaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Screens) != 2 || r.Screens[0].Path != "assets/index-A1.js" || r.Screens[1].Path != "index.html" ||
		string(r.License) != "licence text\n" || string(r.Notices) != "notices\n" || len(r.Program) == 0 {
		t.Fatalf("verified release content: %+v", r.Screens)
	}
}

func without(name string) func(*spec) {
	return func(s *spec) {
		base := s.entries
		s.entries = func(top string, s *spec) []tarEntry {
			var out []tarEntry
			for _, e := range base(top, s) {
				if e.name != top+"/"+name && !strings.HasPrefix(e.name, top+"/"+name+"/") {
					out = append(out, e)
				}
			}
			return out
		}
	}
}

func adding(e tarEntry) func(*spec) {
	return func(s *spec) {
		base := s.entries
		s.entries = func(top string, s *spec) []tarEntry {
			e := e
			e.name = strings.ReplaceAll(e.name, "TOP", top)
			return append(base(top, s), e)
		}
	}
}

// TestVerifyRefusesEachMismatchWithItsWord is the build's list of refusals
// (DBM-S2A brief, tests): each mutation fails with its own word.
func TestVerifyRefusesEachMismatchWithItsWord(t *testing.T) {
	cases := []struct {
		name, word string
		change     func(*spec)
		lim        limits
	}{
		{"another manifest format", ManifestFormatWord, func(s *spec) {
			s.manifest = func(l []string) []string { l[0] = "format=celikdbmanager-release-manifest-2"; return l }
		}, defaultLimits},
		{"a ninth manifest line", ManifestLines, func(s *spec) {
			s.manifest = func(l []string) []string { return append(l, "extra=1") }
		}, defaultLimits},
		{"manifest lines out of order", ManifestLines, func(s *spec) {
			s.manifest = func(l []string) []string { l[3], l[4] = l[4], l[3]; return l }
		}, defaultLimits},
		{"manifest names another version", ManifestMismatch, func(s *spec) {
			s.manifest = func(l []string) []string { l[1] = "version=v9.9.9"; return l }
		}, defaultLimits},
		{"a changed archive byte", ArchiveChecksum, func(s *spec) {
			s.after = func(f *fixture) { f.archive = append([]byte{}, f.archive...); f.archive[len(f.archive)/2] ^= 1 }
		}, defaultLimits},
		{"an archive of another size", ArchiveSize, func(s *spec) {
			s.after = func(f *fixture) { f.archive = append(append([]byte{}, f.archive...), 0) }
		}, defaultLimits},
		{"a changed manifest byte", ManifestChecksum, func(s *spec) {
			s.after = func(f *fixture) { f.manifest = bytes.Replace(f.manifest, []byte("os=linux"), []byte("os=linuX"), 1) }
		}, defaultLimits},
		{"another key's signature", SignatureInvalid, func(s *spec) { s.signer = otherKey }, defaultLimits},
		{"a short signature", SignatureInvalid, func(s *spec) {
			s.after = func(f *fixture) { f.sig = f.sig[:63] }
		}, defaultLimits},
		{"a key with a different checksum", KeyChecksum, func(s *spec) {
			s.after = func(f *fixture) { f.key = keyPEM(t, otherKey) }
		}, defaultLimits},
		{"a key file that is not canonical", KeyInvalid, func(s *spec) {
			s.after = func(f *fixture) { f.key = append(f.key, '\n'); f.pin.SigningKeySHA256 = sha256Hex(f.key) }
		}, defaultLimits},
		{"a program with a different checksum", ProgramChecksum, func(s *spec) {
			s.after = func(f *fixture) { f.pin.ProgramSHA256 = strings.Repeat("0", 64) }
		}, defaultLimits},
		{"a dynamically linked program", ProgramNotStatic, func(s *spec) {
			s.program = fakeELF(t, elf.EM_X86_64, elf.ET_EXEC, true)
		}, defaultLimits},
		{"an arm64 program", ProgramPlatform, func(s *spec) {
			s.program = fakeELF(t, elf.EM_AARCH64, elf.ET_EXEC, false)
		}, defaultLimits},
		{"a position-independent program", ProgramPlatform, func(s *spec) {
			s.program = fakeELF(t, elf.EM_X86_64, elf.ET_DYN, false)
		}, defaultLimits},
		{"a program that is not ELF", ProgramNotELF, func(s *spec) { s.program = []byte("#!/bin/sh\n") }, defaultLimits},
		{"no program", ProgramMissing, without("celikdbmanager"), defaultLimits},
		{"no screens folder", ScreensMissing, without("screens"), defaultLimits},
		{"screens without index.html", ScreensMissing, without("screens/index.html"), defaultLimits},
		{"a screen with a hidden name", ScreensName, adding(tarEntry{name: "TOP/screens/.env", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"no LICENSE", LicenseMissing, without("LICENSE"), defaultLimits},
		{"no RELEASE", ReleaseMissing, without("RELEASE"), defaultLimits},
		{"a RELEASE of another version", ReleaseMismatch, func(s *spec) {
			base := s.entries
			s.entries = func(top string, s *spec) []tarEntry {
				out := base(top, s)
				for i := range out {
					if strings.HasSuffix(out[i].name, "/RELEASE") {
						out[i].data = []byte("version=v0.0.1\n")
					}
				}
				return out
			}
		}, defaultLimits},
		{"no notices", NoticesMissing, without("THIRD-PARTY-NOTICES"), defaultLimits},
		{"an entry leaving its folder", ArchivePath, adding(tarEntry{name: "TOP/screens/../../escape", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"an entry outside the folder", ArchivePath, adding(tarEntry{name: "elsewhere/file", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"an absolute entry", ArchivePath, adding(tarEntry{name: "/etc/passwd", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"a symbolic link", ArchiveType, adding(tarEntry{name: "TOP/screens/link.js", typ: tar.TypeSymlink, mode: 0o777, link: "/etc/shadow"}), defaultLimits},
		{"a hard link", ArchiveType, adding(tarEntry{name: "TOP/screens/hard.js", typ: tar.TypeLink, mode: 0o644, link: "TOP/LICENSE"}), defaultLimits},
		{"a device", ArchiveType, adding(tarEntry{name: "TOP/screens/dev", typ: tar.TypeChar, mode: 0o644}), defaultLimits},
		{"a set-user-ID program", ArchiveMode, func(s *spec) {
			base := s.entries
			s.entries = func(top string, s *spec) []tarEntry {
				out := base(top, s)
				for i := range out {
					if strings.HasSuffix(out[i].name, "/celikdbmanager") {
						out[i].mode = 0o4755
					}
				}
				return out
			}
		}, defaultLimits},
		{"an entry of another layout", ArchiveUnexpected, adding(tarEntry{name: "TOP/install.sh", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"an entry twice", ArchiveUnexpected, adding(tarEntry{name: "TOP/LICENSE", typ: tar.TypeReg, mode: 0o644, data: []byte("other")}), defaultLimits},
		{"an entry twice when case is ignored", ArchiveUnexpected, adding(tarEntry{name: "TOP/screens/INDEX.html", typ: tar.TypeReg, mode: 0o644, data: []byte("other")}), defaultLimits},
		{"an entry before its folder", ArchiveOrder, adding(tarEntry{name: "TOP/screens/texts/en", typ: tar.TypeReg, mode: 0o644, data: []byte("x")}), defaultLimits},
		{"a file standing in for the folder an entry is in", ArchiveOrder, func(s *spec) {
			adding(tarEntry{name: "TOP/screens/texts", typ: tar.TypeReg, mode: 0o644, data: []byte("x")})(s)
			adding(tarEntry{name: "TOP/screens/texts/en.js", typ: tar.TypeReg, mode: 0o644, data: []byte("x")})(s)
		}, defaultLimits},
		{"a file before the top folder", ArchiveOrder, func(s *spec) {
			base := s.entries
			s.entries = func(top string, s *spec) []tarEntry {
				out := base(top, s)
				return append(out[1:2:2], append([]tarEntry{out[0]}, out[2:]...)...)
			}
		}, defaultLimits},
		{"an oversized entry", ArchiveBounds, nil, limits{entries: maxEntries, entry: 64, total: maxTotalSize}},
		{"an archive above its total", ArchiveBounds, nil, limits{entries: maxEntries, entry: maxEntrySize, total: 100}},
		{"too many entries", ArchiveBounds, nil, limits{entries: 4, entry: maxEntrySize, total: maxTotalSize}},
		{"an archive that is not gzip", ArchiveUnreadable, func(s *spec) {
			s.after = func(f *fixture) {
				f.archive = []byte("not gzip")
				f.pin.ArchiveSHA256 = sha256Hex(f.archive)
				f.manifest = []byte(strings.Join([]string{"format=" + ManifestFormat, "version=" + f.pin.Version, "commit=" + f.pin.Commit,
					"os=linux", "arch=amd64", "archive=" + f.pin.Archive, "archive_sha256=" + f.pin.ArchiveSHA256, "archive_size=8"}, "\n") + "\n")
				f.pin.ManifestSHA256 = sha256Hex(f.manifest)
				f.sig = ed25519.Sign(releaseKey, f.manifest)
			}
		}, defaultLimits},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := buildRelease(t, c.change).verify(c.lim)
			if got := Word(err); got != c.word {
				t.Fatalf("got %q (%v), want %q", got, err, c.word)
			}
		})
	}
}

// TestScreenNamesThatWouldChangeTheirFolderAreRefused: the screens are placed
// in a package folder inside the Go module (cmd/panel/dbmanagerscreens), so
// a Go source file or Go's module and workspace files are refused, and so is
// what the tool's own archive check refuses (a part ending in a dot or a
// space, a Windows device name). One case per class; names that only look
// alike still pass.
func TestScreenNamesThatWouldChangeTheirFolderAreRefused(t *testing.T) {
	for class, names := range map[string][]string{
		"a Go source file":         {"x.go", "assets/x_test.go", "X.GO"},
		"go.mod":                   {"go.mod", "assets/GO.MOD"},
		"go.work":                  {"go.work"},
		"go.sum":                   {"go.sum"},
		"a name ending in a dot":   {"index.", "assets/look.js."},
		"a name ending in a space": {"index.html ", "assets/look.js "},
		"a Windows device name":    {"CON", "nul.txt", "Aux.js", "prn", "com0.js", "com1", "COM9.css", "LPT0", "lpt1.js", "Lpt9", "assets/con.tar.gz"},
	} {
		for _, name := range names {
			t.Run(class+": "+name, func(t *testing.T) {
				_, err := buildRelease(t, adding(tarEntry{name: "TOP/screens/" + name, typ: tar.TypeReg, mode: 0o644, data: []byte("x")})).verify(defaultLimits)
				if Word(err) != ScreensName {
					t.Fatalf("got %q (%v), want %q", Word(err), err, ScreensName)
				}
			})
		}
	}
	for _, name := range []string{"gopher.js", "go.js", "console.js", "com10.js", "lpt.css", "nullable.js", "auxiliary.svg", "a.go.txt", "go.modx"} {
		t.Run("passes: "+name, func(t *testing.T) {
			if _, err := buildRelease(t, adding(tarEntry{name: "TOP/screens/" + name, typ: tar.TypeReg, mode: 0o644, data: []byte("x")})).verify(defaultLimits); err != nil {
				t.Fatalf("%s refused: %v", name, err)
			}
		})
	}
}

func TestParsePinIsStrict(t *testing.T) {
	good := buildRelease(t, nil).pin.Encode()
	if p, err := ParsePin(good); err != nil || !bytes.Equal(p.Encode(), good) {
		t.Fatalf("round trip: %v", err)
	}
	for name, raw := range map[string]string{
		"a fifteenth line":    string(good) + "extra=1\n",
		"no final line feed":  strings.TrimSuffix(string(good), "\n"),
		"a carriage return":   strings.Replace(string(good), "\n", "\r\n", 1),
		"lines out of order":  strings.Replace(strings.Replace(string(good), "os=linux\n", "", 1), "arch=amd64\n", "arch=amd64\nos=linux\n", 1),
		"a comment":           "# pin\n" + string(good),
		"another format":      strings.Replace(string(good), "format=1\n", "format=2\n", 1),
		"another platform":    strings.Replace(string(good), "arch=amd64\n", "arch=arm64\n", 1),
		"large answers three": strings.Replace(string(good), "large_answers=2\n", "large_answers=3\n", 1),
		"a memory figure 032": strings.Replace(string(good), "memory_max_mib=256\n", "memory_max_mib=032\n", 1),
		"manifest format 2":   strings.Replace(string(good), "manifest_format="+ManifestFormat, "manifest_format=celikdbmanager-release-manifest-2", 1),
		"an upper-case sum":   strings.Replace(string(good), "program_sha256="+buildRelease(t, nil).pin.ProgramSHA256, "program_sha256="+strings.ToUpper(buildRelease(t, nil).pin.ProgramSHA256), 1),
		"an http source":      strings.Replace(string(good), "source=https://", "source=http://", 1),
		"another archive":     strings.Replace(string(good), "-linux-amd64.tar.gz", "-linux-amd64.tgz", 1),
	} {
		if _, err := ParsePin([]byte(raw)); Word(err) != PinInvalid {
			t.Errorf("%s: got %v, want %s", name, err, PinInvalid)
		}
	}
}

// TestCommittedPinAndKey: the committed pin parses and the committed public
// key's checksum is the one the pin names (the tool's notes of 9 and 12
// December 2026 name the same checksum).
func TestCommittedPinAndKey(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "PIN"))
	if err != nil {
		t.Fatal(err)
	}
	pin, err := ParsePin(raw)
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "signing-key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256Hex(key) != pin.SigningKeySHA256 || pin.SigningKeySHA256 != "a1a75e590cfeeafcd497fb6f007f7087860e2062ae0076ab73af2151bf16324b" {
		t.Fatalf("committed key checksum %s, pin %s", sha256Hex(key), pin.SigningKeySHA256)
	}
	if _, err := verifyKey(pin, key); err != nil {
		t.Fatal(err)
	}
}

// TestRealReleaseFiles verifies the pinned release's own files when they are
// in the build's cache (DBM_FILES, or the default cache folder keyed by the
// archive's checksum); otherwise it says "skipped: files absent".
func TestRealReleaseFiles(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "PIN"))
	if err != nil {
		t.Fatal(err)
	}
	pin, err := ParsePin(raw)
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "signing-key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	dir := FilesDir(pin, os.Getenv("DBM_FILES"), os.Getenv("DBM_CACHE"))
	files, err := ReadFiles(pin, dir)
	if Word(err) == FilesAbsent {
		if os.Getenv("DBM_REQUIRE_FILES") == "1" {
			t.Fatalf("the release files are required here and absent: %v", err)
		}
		t.Skip("skipped: files absent (" + dir + ")")
	}
	if err != nil {
		t.Fatal(err)
	}
	r, err := Verify(pin, key, files.Manifest, files.Signature, files.Archive)
	if err != nil {
		t.Fatal(err)
	}
	if sha256Hex(r.Program) != pin.ProgramSHA256 {
		t.Fatal("program checksum")
	}
	var index bool
	for _, s := range r.Screens {
		index = index || s.Path == "index.html"
	}
	if !index || !bytes.HasPrefix(r.License, []byte("CELIKBROS FREE-USE LICENSE")) {
		t.Fatal("real release lacks index.html or its licence")
	}
	t.Logf("verified %s: program %d bytes, %d screens, licence %d bytes, notices %d bytes", pin.Version, len(r.Program), len(r.Screens), len(r.License), len(r.Notices))
}
