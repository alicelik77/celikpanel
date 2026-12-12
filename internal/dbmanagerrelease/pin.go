// Package dbmanagerrelease is CelikPanel's own verifier of the database tool's
// signed release (docs/DBMANAGER-JOIN-DESIGN.md §E.3, §E.4, slice S2a). It is
// written from the Go standard library against the rules the tool's release
// procedure states; none of the other program's code is used.
//
// A release build reads the pin (deploy/dbmanager/PIN), the tool's public key
// (deploy/dbmanager/signing-key.pem) and the three release files (the archive,
// its manifest and the manifest's signature), and takes the program, the
// screens and the licence and notice texts only from a Verify that passed.
// Nothing is trusted because of where it came from.
//
// Bu paket veritabanı aracının imzalı sürümünü CelikPanel'in kendi kurallarıyla
// doğrular: sabitleme, açık anahtar, imza, sağlama toplamları ve arşivin içi.
// Sürüm derlemesi programı, ekranları ve lisans metinlerini yalnız başarılı bir
// doğrulamadan alır.
package dbmanagerrelease

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// PinFormat is the one pin format this verifier reads.
const PinFormat = "1"

// ManifestFormat is the one manifest format this verifier reads: eight fixed
// lines (the tool's release/RELEASE.md). A pin that names another format is
// refused; a new format needs a new verifier.
const ManifestFormat = "celikdbmanager-release-manifest-1"

// MaxPin bounds the pin file.
const MaxPin = 4096

// Pin is the parsed deploy/dbmanager/PIN.
type Pin struct {
	Version          string
	OS               string
	Arch             string
	Commit           string
	Archive          string
	ArchiveSHA256    string
	ManifestFormat   string
	ManifestSHA256   string
	ProgramSHA256    string
	LargeAnswers     int
	MemoryMaxMiB     int
	SigningKeySHA256 string
	Source           string
}

// pinKeys is the pin's exact line order (§E.3).
var pinKeys = []string{"format", "version", "os", "arch", "commit", "archive", "archive_sha256",
	"manifest_format", "manifest_sha256", "program_sha256", "large_answers", "memory_max_mib",
	"signing_key_sha256", "source"}

var (
	versionPattern = regexp.MustCompile(`^v[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$`)
	commitPattern  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	sha256Pattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	sourcePattern  = regexp.MustCompile(`^https://[A-Za-z0-9.-]+/[A-Za-z0-9._~/-]+$`)
	numberPattern  = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
)

// TopFolder is the one folder the release's archive holds.
func (p Pin) TopFolder() string {
	return "celikdbmanager-" + p.Version + "-" + p.OS + "-" + p.Arch
}

// ManifestName and SignatureName are the release's other two files.
func (p Pin) ManifestName() string  { return p.TopFolder() + ".manifest" }
func (p Pin) SignatureName() string { return p.ManifestName() + ".sig" }

// ParsePin reads the pin strictly: exactly the fourteen lines of §E.3 in their
// order, each ending in LF, no other byte, every value of its own form.
func ParsePin(raw []byte) (Pin, error) {
	if len(raw) == 0 || len(raw) > MaxPin || raw[len(raw)-1] != '\n' {
		return Pin{}, refuse(PinInvalid, "the pin is empty, too large or does not end in a line feed")
	}
	for _, b := range raw {
		if b != '\n' && (b < 0x20 || b > 0x7e) {
			return Pin{}, refuse(PinInvalid, "the pin holds a byte other than printable ASCII and line feeds")
		}
	}
	lines := strings.Split(string(raw[:len(raw)-1]), "\n")
	if len(lines) != len(pinKeys) {
		return Pin{}, refuse(PinInvalid, "the pin has %d lines, not %d", len(lines), len(pinKeys))
	}
	values := map[string]string{}
	for i, line := range lines {
		key, value, ok := strings.Cut(line, "=")
		if !ok || key != pinKeys[i] || value == "" {
			return Pin{}, refuse(PinInvalid, "pin line %d is not %s=<value>", i+1, pinKeys[i])
		}
		values[key] = value
	}
	p := Pin{
		Version: values["version"], OS: values["os"], Arch: values["arch"], Commit: values["commit"],
		Archive: values["archive"], ArchiveSHA256: values["archive_sha256"],
		ManifestFormat: values["manifest_format"], ManifestSHA256: values["manifest_sha256"],
		ProgramSHA256: values["program_sha256"], SigningKeySHA256: values["signing_key_sha256"],
		Source: values["source"],
	}
	switch {
	case values["format"] != PinFormat:
		return Pin{}, refuse(PinInvalid, "pin format %q is not %s", values["format"], PinFormat)
	case !versionPattern.MatchString(p.Version):
		return Pin{}, refuse(PinInvalid, "pin version %q is not a release version", p.Version)
	case p.OS != "linux" || p.Arch != "amd64":
		return Pin{}, refuse(PinInvalid, "the pin names %s/%s; CelikPanel carries the linux/amd64 program only", p.OS, p.Arch)
	case !commitPattern.MatchString(p.Commit):
		return Pin{}, refuse(PinInvalid, "pin commit is not 40 lowercase hex digits")
	case p.Archive != p.TopFolder()+".tar.gz":
		return Pin{}, refuse(PinInvalid, "pin archive %q is not %s.tar.gz", p.Archive, p.TopFolder())
	case p.ManifestFormat != ManifestFormat:
		return Pin{}, refuse(PinInvalid, "the pin names manifest format %q; this verifier reads %s only", p.ManifestFormat, ManifestFormat)
	case !sha256Pattern.MatchString(p.ArchiveSHA256) || !sha256Pattern.MatchString(p.ManifestSHA256) ||
		!sha256Pattern.MatchString(p.ProgramSHA256) || !sha256Pattern.MatchString(p.SigningKeySHA256):
		return Pin{}, refuse(PinInvalid, "a pin checksum is not 64 lowercase hex digits")
	case !sourcePattern.MatchString(p.Source) || len(p.Source) > 256:
		return Pin{}, refuse(PinInvalid, "pin source is not an https address")
	}
	var err error
	if p.LargeAnswers, err = pinNumber(values["large_answers"]); err != nil || p.LargeAnswers < 1 || p.LargeAnswers > 2 {
		return Pin{}, refuse(PinInvalid, "pin large_answers must be 1 or 2")
	}
	if p.MemoryMaxMiB, err = pinNumber(values["memory_max_mib"]); err != nil || p.MemoryMaxMiB < 64 || p.MemoryMaxMiB > 65536 {
		return Pin{}, refuse(PinInvalid, "pin memory_max_mib must be from 64 to 65536")
	}
	return p, nil
}

func pinNumber(s string) (int, error) {
	if !numberPattern.MatchString(s) {
		return 0, fmt.Errorf("not a number")
	}
	return strconv.Atoi(s)
}

// Encode writes the pin back in its exact form (used by tests to build
// fixtures; ParsePin(p.Encode()) returns p).
func (p Pin) Encode() []byte {
	var b bytes.Buffer
	for _, kv := range [][2]string{{"format", PinFormat}, {"version", p.Version}, {"os", p.OS}, {"arch", p.Arch},
		{"commit", p.Commit}, {"archive", p.Archive}, {"archive_sha256", p.ArchiveSHA256},
		{"manifest_format", p.ManifestFormat}, {"manifest_sha256", p.ManifestSHA256},
		{"program_sha256", p.ProgramSHA256}, {"large_answers", strconv.Itoa(p.LargeAnswers)},
		{"memory_max_mib", strconv.Itoa(p.MemoryMaxMiB)}, {"signing_key_sha256", p.SigningKeySHA256},
		{"source", p.Source}} {
		b.WriteString(kv[0] + "=" + kv[1] + "\n")
	}
	return b.Bytes()
}
