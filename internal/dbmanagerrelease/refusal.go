package dbmanagerrelease

import (
	"errors"
	"fmt"
)

// The stable words of a refusal, one per cause. A release build prints the
// word with its sentence; tests and the build compare the word only.
const (
	PinInvalid         = "pin_invalid"
	KeyChecksum        = "key_checksum"
	KeyInvalid         = "key_invalid"
	ManifestBounds     = "manifest_bounds"
	ManifestChecksum   = "manifest_checksum"
	SignatureInvalid   = "signature_invalid"
	ManifestFormatWord = "manifest_format"
	ManifestLines      = "manifest_lines"
	ManifestMismatch   = "manifest_mismatch"
	ArchiveSize        = "archive_size"
	ArchiveChecksum    = "archive_checksum"
	ArchiveUnreadable  = "archive_unreadable"
	ArchiveBounds      = "archive_bounds"
	ArchivePath        = "archive_path"
	ArchiveOrder       = "archive_order"
	ArchiveType        = "archive_type"
	ArchiveMode        = "archive_mode"
	ArchiveUnexpected  = "archive_unexpected"
	ProgramMissing     = "program_missing"
	ProgramChecksum    = "program_checksum"
	ProgramNotELF      = "program_not_elf"
	ProgramPlatform    = "program_platform"
	ProgramNotStatic   = "program_not_static"
	ScreensMissing     = "screens_missing"
	ScreensName        = "screens_name"
	LicenseMissing     = "license_missing"
	ReleaseMissing     = "release_missing"
	ReleaseMismatch    = "release_mismatch"
	NoticesMissing     = "notices_missing"
	FilesAbsent        = "files_absent"
	FilesUnreadable    = "files_unreadable"
)

// Refusal is a verification that did not pass: Word is the stable word of its
// one cause, Detail says what was found.
type Refusal struct {
	Word   string
	Detail string
}

func (r *Refusal) Error() string {
	return "database tool release refused (" + r.Word + "): " + r.Detail
}

func refuse(word, format string, args ...any) error {
	return &Refusal{Word: word, Detail: fmt.Sprintf(format, args...)}
}

// Word returns the refusal's word, or "" when err is not a Refusal.
func Word(err error) string {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Word
	}
	return ""
}
