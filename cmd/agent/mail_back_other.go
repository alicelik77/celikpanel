//go:build !linux

package main

import (
	"context"

	"github.com/alicelik/celikpanel/internal/transport"
)

func errMailBackLinux() error {
	return mailNightFail(transport.MailNightCodeUnsupported, "mail is brought back on Linux only")
}

func mailBackCopies(context.Context, int, []transport.MailBackMailbox) ([]transport.MailBackCopy, error) {
	return nil, errMailBackLinux()
}

func compareMailBack(context.Context, *mailBackJob, *mailBackPart) error { return errMailBackLinux() }

func mailBackHeaders(*mailBackJob, int, string, string, []mailBackRow) ([][]byte, error) {
	return nil, errMailBackLinux()
}

func putMailBack(context.Context, *mailBackJob, *mailBackPart, []mailBackChosen) error {
	return errMailBackLinux()
}

func (dovecot24Returner) look(context.Context, string, *mailBackPresent, uint8) error {
	return errMailBackLinux()
}

func (dovecot24Returner) mark(string) (string, error) { return "", errMailBackLinux() }

func (dovecot24Returner) hasFolder(string, string) bool { return false }
