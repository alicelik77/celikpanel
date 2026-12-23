package main

import (
	"context"
	"errors"
	"os"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail store's one place (D-056) for making the folder tree of a mailbox
// as it is now, beside its places for copying mail in (mail_store_copy.go)
// and for the search index (mail_store_search.go). Only here is it known how
// the installed mail store keeps a mailbox on disk. The nightly copies
// (mail_night.go), the Panel and the screens never name the program.
//
// The tree is always plain Maildir++: one file per message in cur/ or new/ of
// a folder. A mail store that keeps messages another way exports them into
// this form in a maker of its own (and only loses the disk saving) and adds a
// line to installedMailStoreNightMaker.
//
// Today: Dovecot's Maildir, the form CelikPanel gives every mailbox, on
// Dovecot 2.3 and 2.4 alike (the files on disk are the same). Facts this is
// built on, measured on Debian 13 with Dovecot 2.4.1 on 23 Dec 2026:
//
//   - A message file is never changed after it arrived; it is renamed (its
//     flags are in its name), linked into another folder or deleted. A second
//     name for the same file (a hard link) therefore keeps the message and
//     costs no disk.
//   - A mailbox read while its messages are being renamed misses some: one
//     pass over it is not enough. The maker looks again until a whole pass
//     finds nothing it did not have.
//   - The mailbox is only read: no lock is taken, nothing is asked of the
//     mail store, and mail is delivered and read as if no copy were running.
//
// Posta deposunun "bir kutunun klasör ağacını yap" işi için tek yeri: kurulu
// programın kutuyu diskte nasıl tuttuğu yalnız burada bilinir.
type mailStoreNightMaker interface {
	// makeTree fills dst (an empty folder only root can enter, on the disk
	// that keeps the mail) with the mailbox's folders, messages and small
	// files. An error is a *mailNightFailure; dst then holds a part and the
	// caller removes it.
	makeTree(ctx context.Context, address string, dst *os.File) (mailNightTree, error)
}

// mailNightTree is what a finished tree holds.
type mailNightTree struct {
	messages, folders, leftOut, passes int
	bytes                              int64
	// activeFilter is what the mailbox's active filter link points at, as
	// text: a link is never made in a copy.
	activeFilter string
}

// mailNightFailure is a refusal with its reason code.
type mailNightFailure struct {
	code, detail string
}

func (f *mailNightFailure) Error() string { return f.detail }

func mailNightFail(code, detail string) *mailNightFailure {
	return &mailNightFailure{code: code, detail: detail}
}

// mailNightFailureOf turns any error into a coded failure.
func mailNightFailureOf(err error) *mailNightFailure {
	var f *mailNightFailure
	switch {
	case errors.As(err, &f):
		return f
	case errors.Is(err, context.DeadlineExceeded):
		return mailNightFail(transport.MailNightCodeTimeLimit, "the mailbox took longer than the time one copy may take")
	}
	return mailNightFail(transport.MailNightCodeFailed, boundedNativeDetail(err.Error()))
}

// mailStoreNightMakerFor is the maker of the mail store installed here, or
// the reason there is none (a seam for tests).
var mailStoreNightMakerFor = installedMailStoreNightMaker

func installedMailStoreNightMaker() (mailStoreNightMaker, error) {
	if !mailStoreHasDovecot() {
		return nil, mailNightFail(transport.MailNightCodeUnsupported, "this server keeps no mailboxes CelikPanel can copy")
	}
	return maildirNightMaker{}, nil
}

type maildirNightMaker struct{}
