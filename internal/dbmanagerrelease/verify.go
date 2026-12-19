package dbmanagerrelease

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"debug/elf"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
)

// The bounds of reading a release. The pinned release is far inside them
// (an archive of about 6 MiB, a program of about 16 MiB); they exist so that
// a wrong file cannot make the build read without end.
const (
	MaxKey        = 4096
	MaxManifest   = 4096
	MaxArchive    = 64 << 20
	maxEntries    = 1024
	maxEntrySize  = 128 << 20
	maxTotalSize  = 256 << 20
	maxScreenPart = 64
	maxScreenPath = 128
)

// limits are the archive bounds; tests lower them to prove each refusal.
type limits struct {
	entries, entry, total int64
}

var defaultLimits = limits{entries: maxEntries, entry: maxEntrySize, total: maxTotalSize}

// Screen is one file of the release's screens/ folder, its path relative to
// that folder.
type Screen struct {
	Path string
	Data []byte
}

// Release is what a verification that passed hands to the build.
type Release struct {
	Program []byte
	Screens []Screen // sorted by Path
	License []byte
	Release []byte
	Notices []byte
}

// The archive's fixed files, beside the screens/ and systemd/ folders.
const (
	programName = "celikdbmanager"
	licenseName = "LICENSE"
	releaseName = "RELEASE"
	noticesName = "THIRD-PARTY-NOTICES"
)

// Verify checks the release files against the pin and the key, in this order:
// the key's checksum and form, the manifest's size, checksum, signature and
// exact lines, the archive's size and checksum, then every archive entry, the
// program, the screens and the licence, release and notice files. The first
// failure is the answer, with its one word.
func Verify(pin Pin, key, manifest, signature, archive []byte) (*Release, error) {
	return verify(pin, key, manifest, signature, archive, defaultLimits)
}

func verify(pin Pin, key, manifest, signature, archive []byte, lim limits) (*Release, error) {
	if _, err := ParsePin(pin.Encode()); err != nil {
		return nil, err
	}
	public, err := verifyKey(pin, key)
	if err != nil {
		return nil, err
	}
	size, err := verifyManifest(pin, public, manifest, signature)
	if err != nil {
		return nil, err
	}
	if int64(len(archive)) != size {
		return nil, refuse(ArchiveSize, "the archive has %d bytes; the manifest names %d", len(archive), size)
	}
	if sum := sha256Hex(archive); sum != pin.ArchiveSHA256 {
		return nil, refuse(ArchiveChecksum, "the archive's SHA-256 is %s; the pin names %s", sum, pin.ArchiveSHA256)
	}
	return readArchive(pin, archive, lim)
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// verifyKey: the key file's checksum equals the pin's, and it is one canonical
// PEM "PUBLIC KEY" block holding an Ed25519 key and nothing else.
func verifyKey(pin Pin, key []byte) (ed25519.PublicKey, error) {
	if len(key) == 0 || len(key) > MaxKey {
		return nil, refuse(KeyInvalid, "the key file is empty or larger than %d bytes", MaxKey)
	}
	if sum := sha256Hex(key); sum != pin.SigningKeySHA256 {
		return nil, refuse(KeyChecksum, "the key's SHA-256 is %s; the pin names %s", sum, pin.SigningKeySHA256)
	}
	block, rest := pem.Decode(key)
	if block == nil || block.Type != "PUBLIC KEY" || len(block.Headers) != 0 || len(rest) != 0 {
		return nil, refuse(KeyInvalid, "the key file is not exactly one PEM PUBLIC KEY block")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, refuse(KeyInvalid, "the key cannot be read: %v", err)
	}
	public, ok := parsed.(ed25519.PublicKey)
	if !ok || len(public) != ed25519.PublicKeySize {
		return nil, refuse(KeyInvalid, "the key is not an Ed25519 public key")
	}
	der, err := x509.MarshalPKIXPublicKey(public)
	if err != nil || !bytes.Equal(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), key) {
		return nil, refuse(KeyInvalid, "the key file is not in its canonical form")
	}
	return public, nil
}

// manifestKeys is the manifest's exact line order (format 1).
var manifestKeys = []string{"format", "version", "commit", "os", "arch", "archive", "archive_sha256", "archive_size"}

// verifyManifest: bounded, the pin's checksum, a valid signature with the
// pinned key, then exactly the eight lines of the pinned format whose values
// equal the pin's. It returns the archive size the manifest names.
func verifyManifest(pin Pin, public ed25519.PublicKey, manifest, signature []byte) (int64, error) {
	if len(manifest) == 0 || len(manifest) > MaxManifest {
		return 0, refuse(ManifestBounds, "the manifest is empty or larger than %d bytes", MaxManifest)
	}
	if sum := sha256Hex(manifest); sum != pin.ManifestSHA256 {
		return 0, refuse(ManifestChecksum, "the manifest's SHA-256 is %s; the pin names %s", sum, pin.ManifestSHA256)
	}
	if len(signature) != ed25519.SignatureSize || !ed25519.Verify(public, manifest, signature) {
		return 0, refuse(SignatureInvalid, "the manifest's signature does not verify with the pinned key")
	}
	text := string(manifest)
	first, _, _ := strings.Cut(text, "\n")
	if first != "format="+pin.ManifestFormat {
		return 0, refuse(ManifestFormatWord, "the manifest's first line is %q, not format=%s", first, pin.ManifestFormat)
	}
	if !strings.HasSuffix(text, "\n") || strings.ContainsAny(text, "\r\x00") {
		return 0, refuse(ManifestLines, "the manifest does not end in a line feed or holds a carriage return or NUL")
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) != len(manifestKeys) {
		return 0, refuse(ManifestLines, "the manifest has %d lines, not %d", len(lines), len(manifestKeys))
	}
	values := map[string]string{}
	for i, line := range lines {
		key, value, ok := strings.Cut(line, "=")
		if !ok || key != manifestKeys[i] || value == "" {
			return 0, refuse(ManifestLines, "manifest line %d is not %s=<value>", i+1, manifestKeys[i])
		}
		values[key] = value
	}
	for _, kv := range [][2]string{{"version", pin.Version}, {"commit", pin.Commit}, {"os", pin.OS}, {"arch", pin.Arch},
		{"archive", pin.Archive}, {"archive_sha256", pin.ArchiveSHA256}} {
		if values[kv[0]] != kv[1] {
			return 0, refuse(ManifestMismatch, "the manifest's %s is %q; the pin names %q", kv[0], values[kv[0]], kv[1])
		}
	}
	size := values["archive_size"]
	n, err := strconv.ParseInt(size, 10, 64)
	if err != nil || n <= 0 || n > MaxArchive || strconv.FormatInt(n, 10) != size {
		return 0, refuse(ManifestLines, "the manifest's archive_size %q is not a size from 1 to %d", size, MaxArchive)
	}
	return n, nil
}

// readArchive reads the gzip-compressed tar archive entry by entry within the
// bounds, and accepts only the release's own layout: one top folder holding
// the program, LICENSE, RELEASE, THIRD-PARTY-NOTICES, a screens/ folder and a
// systemd/ folder; folders and the program 0755, every other file 0644; no
// link, device or other kind of entry; no path that leaves the folder; no
// entry twice.
func readArchive(pin Pin, archive []byte, lim limits) (*Release, error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, refuse(ArchiveUnreadable, "the archive is not gzip: %v", err)
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	top := pin.TopFolder()
	// dirs holds only the folder entries read so far: a file of the same
	// name never stands in for a folder.
	dirs, folded := map[string]bool{}, map[string]bool{}
	files := map[string][]byte{}
	var count, total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if errors.Is(err, tar.ErrInsecurePath) && h != nil {
			return nil, refuse(ArchivePath, "%q leaves its folder", h.Name)
		}
		if err != nil {
			return nil, refuse(ArchiveUnreadable, "the archive cannot be read: %v", err)
		}
		count++
		if count > lim.entries {
			return nil, refuse(ArchiveBounds, "the archive holds more than %d entries", lim.entries)
		}
		name, isDir, err := entryName(h, top)
		if err != nil {
			return nil, err
		}
		// The tool's procedure (release/RELEASE.md, the archive check): names
		// appear once, also when case is ignored, and no entry comes before
		// the folder it is in.
		if folded[strings.ToLower(name)] {
			return nil, refuse(ArchiveUnexpected, "the archive holds %q twice (also when case is ignored)", name)
		}
		folded[strings.ToLower(name)] = true
		if name != top && !dirs[path.Dir(name)] {
			return nil, refuse(ArchiveOrder, "%q comes before the folder it is in, or what it is in is not a folder", name)
		}
		if isDir {
			dirs[name] = true
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(name, top), "/")
		if err := allowedEntry(rel, isDir); err != nil {
			return nil, err
		}
		want := int64(0o644)
		if isDir || rel == programName {
			want = 0o755
		}
		// The permission bits must be exactly the release's; a set-user-ID,
		// set-group-ID or sticky bit is refused, never dropped. Type bits some
		// writers add to the mode field (0o170000) carry no permission.
		if h.Mode&0o7777 != want {
			return nil, refuse(ArchiveMode, "%q has mode %o, not %o", name, h.Mode&0o7777, want)
		}
		if isDir {
			continue
		}
		if h.Size < 0 || h.Size > lim.entry || total+h.Size > lim.total {
			return nil, refuse(ArchiveBounds, "%q has %d bytes, above the bound of an entry (%d) or of the archive (%d)", name, h.Size, lim.entry, lim.total)
		}
		data, err := io.ReadAll(io.LimitReader(tr, h.Size+1))
		if err != nil || int64(len(data)) != h.Size {
			return nil, refuse(ArchiveUnreadable, "%q cannot be read whole", name)
		}
		total += h.Size
		files[rel] = data
	}
	if _, err := io.Copy(io.Discard, io.LimitReader(zr, 1<<20)); err != nil {
		return nil, refuse(ArchiveUnreadable, "the archive's end cannot be read: %v", err)
	}
	if !dirs[top] {
		return nil, refuse(ArchivePath, "the archive does not hold its folder %s/", top)
	}
	return checkContent(pin, files, dirs, top)
}

// entryName checks one header: a regular file or a folder only, and a clean
// path inside the top folder. It returns the path without a trailing slash.
func entryName(h *tar.Header, top string) (string, bool, error) {
	var isDir bool
	switch h.Typeflag {
	case tar.TypeReg:
	case tar.TypeDir:
		isDir = true
	default:
		return "", false, refuse(ArchiveType, "%q is of kind %q; only files and folders are accepted (no link, device or other entry)", h.Name, string(h.Typeflag))
	}
	name := h.Name
	if isDir {
		name = strings.TrimSuffix(name, "/")
	}
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") || path.Clean(name) != name ||
		(name != top && !strings.HasPrefix(name, top+"/")) {
		return "", false, refuse(ArchivePath, "%q is not a clean path inside %s/", h.Name, top)
	}
	for _, part := range strings.Split(name, "/") {
		if part == "." || part == ".." || part == "" {
			return "", false, refuse(ArchivePath, "%q leaves its folder", h.Name)
		}
	}
	if h.Linkname != "" {
		return "", false, refuse(ArchiveType, "%q names a link target", h.Name)
	}
	return name, isDir, nil
}

// allowedEntry accepts only the release's layout (rel is relative to the top
// folder, "" for the folder itself).
func allowedEntry(rel string, isDir bool) error {
	switch {
	case rel == "":
		if !isDir {
			return refuse(ArchiveType, "the archive's top entry is not a folder")
		}
		return nil
	case rel == programName || rel == licenseName || rel == releaseName || rel == noticesName:
		if isDir {
			return refuse(ArchiveType, "%s is a folder, not a file", rel)
		}
		return nil
	case rel == "screens" || rel == "systemd":
		if !isDir {
			return refuse(ArchiveType, "%s is a file, not a folder", rel)
		}
		return nil
	case strings.HasPrefix(rel, "screens/"):
		if !screenName(strings.TrimPrefix(rel, "screens/")) {
			return refuse(ScreensName, "screen %q is not named by the screens' rule (letters, digits, '.', '-', '_'; each part begins with a letter or digit and does not end in a dot; no Go source, go.mod, go.work or go.sum; no Windows device name; at most %d characters a part and %d in all)", rel, maxScreenPart, maxScreenPath)
		}
		return nil
	case strings.HasPrefix(rel, "systemd/"):
		unit := strings.TrimPrefix(rel, "systemd/")
		if isDir || !screenName(unit) || strings.Contains(unit, "/") {
			return refuse(ArchiveUnexpected, "%q is not a unit file directly inside systemd/", rel)
		}
		return nil
	}
	return refuse(ArchiveUnexpected, "%q is not part of the release's layout", rel)
}

// screenName is the screens' name rule (and the units' file names). Besides
// the letters a part may hold, it refuses what would change the folder the
// screens are placed in (cmd/panel/dbmanagerscreens, a package folder inside
// the Go module): a Go source file and Go's module and workspace files, which
// a later go command in the same tree would read as code or as a module
// boundary. It also refuses what the tool's own archive check refuses: a part
// ending in a dot or a space, and a Windows device name, with or without an
// extension, in any letter case.
func screenName(rel string) bool {
	if rel == "" || len(rel) > maxScreenPath {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || len(part) > maxScreenPart || !alnum(part[0]) {
			return false
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			if !alnum(c) && c != '.' && c != '-' && c != '_' {
				return false
			}
		}
		// A space is not among the letters above, so a part never ends in
		// one; a dot is, so the end is checked.
		if strings.HasSuffix(part, ".") {
			return false
		}
		lower := strings.ToLower(part)
		if strings.HasSuffix(lower, ".go") || goModuleFiles[lower] {
			return false
		}
		stem, _, _ := strings.Cut(lower, ".")
		if windowsDeviceNames[stem] {
			return false
		}
	}
	return true
}

// goModuleFiles are the names that make a folder a module or a workspace for
// the go command.
var goModuleFiles = map[string]bool{"go.mod": true, "go.work": true, "go.sum": true}

// windowsDeviceNames are the reserved names Windows treats as devices, also
// with an extension (lower case; a name is compared in lower case). The list
// is the tool's own (release/RELEASE.md at v0.1.0-beta.1, the same at
// v0.1.0-beta.2, v0.1.0-beta.3 and the pinned v0.1.0-beta.4), COM0 and LPT0
// included.
var windowsDeviceNames = map[string]bool{
	"con": true, "nul": true, "aux": true, "prn": true,
	"com0": true, "lpt0": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true, "com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true, "lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

func alnum(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' }

// checkContent: the program, its checksum and kind; the screens with an
// index.html; the licence, notices and RELEASE (which names the pinned
// version, commit, os and arch).
func checkContent(pin Pin, files map[string][]byte, dirs map[string]bool, top string) (*Release, error) {
	program, ok := files[programName]
	if !ok {
		return nil, refuse(ProgramMissing, "the archive holds no %s/%s", top, programName)
	}
	if sum := sha256Hex(program); sum != pin.ProgramSHA256 {
		return nil, refuse(ProgramChecksum, "the program's SHA-256 is %s; the pin names %s", sum, pin.ProgramSHA256)
	}
	if err := staticLinuxAMD64(program); err != nil {
		return nil, err
	}
	if !dirs[top+"/screens"] {
		return nil, refuse(ScreensMissing, "the archive holds no screens/ folder")
	}
	var screens []Screen
	for rel, data := range files {
		if strings.HasPrefix(rel, "screens/") {
			screens = append(screens, Screen{Path: strings.TrimPrefix(rel, "screens/"), Data: data})
		}
	}
	if _, ok := files["screens/index.html"]; !ok {
		return nil, refuse(ScreensMissing, "the screens/ folder holds no index.html")
	}
	sort.Slice(screens, func(i, j int) bool { return screens[i].Path < screens[j].Path })
	license, notices, release := files[licenseName], files[noticesName], files[releaseName]
	if len(license) == 0 {
		return nil, refuse(LicenseMissing, "the archive holds no %s, or it is empty", licenseName)
	}
	if len(release) == 0 {
		return nil, refuse(ReleaseMissing, "the archive holds no %s, or it is empty", releaseName)
	}
	if len(notices) == 0 {
		return nil, refuse(NoticesMissing, "the archive holds no %s, or it is empty", noticesName)
	}
	wantRelease := "version=" + pin.Version + "\ncommit=" + pin.Commit + "\nos=" + pin.OS + "\narch=" + pin.Arch + "\n"
	if string(release) != wantRelease {
		return nil, refuse(ReleaseMismatch, "the archive's RELEASE does not name the pinned version, commit, os and arch")
	}
	return &Release{Program: program, Screens: screens, License: license, Release: release, Notices: notices}, nil
}

// staticLinuxAMD64 accepts a 64-bit little-endian x86-64 executable (not a
// shared object) with no interpreter and no dynamic section: a static
// linux/amd64 program.
func staticLinuxAMD64(program []byte) error {
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		return refuse(ProgramNotELF, "the program is not an ELF file: %v", err)
	}
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_X86_64 || f.Type != elf.ET_EXEC ||
		(f.OSABI != elf.ELFOSABI_NONE && f.OSABI != elf.ELFOSABI_LINUX) {
		return refuse(ProgramPlatform, "the program is %v %v %v %v %v, not a 64-bit little-endian x86-64 Linux executable", f.Class, f.Data, f.Machine, f.Type, f.OSABI)
	}
	loads := 0
	for _, p := range f.Progs {
		switch p.Type {
		case elf.PT_INTERP, elf.PT_DYNAMIC:
			return refuse(ProgramNotStatic, "the program has a %v program header; it is not statically linked", p.Type)
		case elf.PT_LOAD:
			loads++
		}
	}
	if loads == 0 {
		return refuse(ProgramNotELF, "the program has no loadable segment")
	}
	return nil
}
