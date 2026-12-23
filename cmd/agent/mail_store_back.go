package main

import (
	"context"
	"encoding/base64"
	"strings"
	"unicode/utf16"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail store's one place (D-056) for bringing messages back into a
// mailbox, beside its places for the nightly tree (mail_store_night.go) and
// for copying mail in (mail_store_copy.go). A second mail store pays only its
// own half: a mailStoreReturner of its own and a line in
// installedMailStoreReturner.
//
// Today: Dovecot 2.4 with Maildir. Dovecot 2.3 is not offered: it was not
// measured, so the screen says so. Facts this is built on, measured on Debian
// 13 with Dovecot 2.4.1 on 23 Dec 2026:
//
//   - `doveadm import` adds the messages of a Maildir to the folders of the
//     same names, makes a folder that is not there, and keeps flags, own flag
//     names and dates. It never looks whether a message is there already: only
//     missing ones may be given to it. On one disk it gives the message's file
//     another name, so a message that comes back takes no second room.
//   - Against a mailbox that becomes full it ends with an internal error
//     (assertion in mail-storage.c) and can leave the mailbox above its limit.
//     So the room is looked at before every batch, never left to it.
//   - With -s it subscribes to every folder it touches, also one the person
//     had unsubscribed. So -s is given only for folders it has to make.
//   - `doveadm sync` cannot do this: it takes the missing messages for wanted
//     deletions.
//
// Posta deposunun "iletileri kutuya geri koy" işi için tek yeri.
type mailStoreReturner interface {
	// usage is the mailbox's size and limit in bytes (limit 0: none).
	usage(ctx context.Context, address string) (used, limit int64, err error)
	// look adds to present what the mailbox holds now and present does not
	// know yet; need is what of each message is read (mail_back_match.go).
	look(ctx context.Context, address string, present *mailBackPresent, need uint8) error
	// mark tells this mailbox from one made later under the same address; ""
	// is a mailbox that has no folder.
	mark(address string) (string, error)
	// hasFolder: the mailbox has this folder now (its name as in the tree).
	hasFolder(address, folder string) bool
	// folderTitle is a folder's name as a person reads it ("" for the inbox).
	folderTitle(folder string) string
	// putBack adds every message of a plain Maildir++ tree to the mailbox's
	// folders of the same names; with makeFolders those are made. Nothing
	// that is in the mailbox is touched.
	putBack(ctx context.Context, address, tree string, makeFolders bool) error
}

// mailStoreReturnerFor is the returner of the mail store installed here, or
// the reason there is none (a seam for tests).
var mailStoreReturnerFor = installedMailStoreReturner

func installedMailStoreReturner() (mailStoreReturner, error) {
	if !mailStoreHasDovecot() {
		return nil, mailNightFail(transport.MailNightCodeUnsupported, "this server keeps no mailboxes CelikPanel can bring mail back into")
	}
	is24, err := mailStoreIs24()
	if err != nil {
		return nil, mailNightFail(transport.MailBackCodeUnsupported, "the version of this server's mail store could not be read")
	}
	if !is24 {
		return nil, mailNightFail(transport.MailBackCodeUnsupported, "bringing mail back was not checked with this server's mail store (Dovecot 2.3); Dovecot 2.4 can")
	}
	return dovecot24Returner{}, nil
}

// mailStoreKeywordsFile names, in each folder, the person's own labels of its
// messages.
const mailStoreKeywordsFile = "dovecot-keywords"

type dovecot24Returner struct{ dovecot24Copier }

func (dovecot24Returner) putBack(ctx context.Context, address, tree string, makeFolders bool) error {
	args := []string{"import", "-u", address}
	if makeFolders {
		args = append(args, "-s")
	}
	_, err := mailStoreRun(ctx, mailStoreDoveadm, append(args, "maildir:"+tree, "", "all")...)
	switch {
	case err == nil:
		return nil
	case strings.Contains(err.Error(), "Quota exceeded"):
		return mailNightFail(transport.MailBackCodeMailboxFull, "the mailbox reached its size limit")
	case ctx.Err() != nil:
		return mailNightFail(transport.MailNightCodeTimeLimit, "the mail store took too long")
	}
	return mailNightFail(transport.MailBackCodeStoreFailed, boundedNativeDetail("the mail store did not take the messages: "+err.Error()))
}

func (dovecot24Returner) folderTitle(folder string) string {
	title := mailBackLine(strings.ReplaceAll(decodeMailUTF7(strings.TrimPrefix(folder, ".")), ".", "/"))
	if title == "" && folder != "" {
		return mailBackLine(folder) // nothing readable is in its name; "" is the inbox
	}
	return title
}

// decodeMailUTF7 reads a folder name as IMAP writes it (RFC 3501, 5.1.3); a
// name that is not of that form is shown as it is.
func decodeMailUTF7(name string) string {
	var out strings.Builder
	for rest := name; rest != ""; {
		before, after, coded := strings.Cut(rest, "&")
		out.WriteString(before)
		if !coded {
			break
		}
		word, tail, closed := strings.Cut(after, "-")
		if !closed {
			return name
		}
		rest = tail
		if word == "" {
			out.WriteByte('&')
			continue
		}
		raw, err := base64.RawStdEncoding.DecodeString(strings.ReplaceAll(word, ",", "/"))
		if err != nil || len(raw)%2 != 0 {
			return name
		}
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = uint16(raw[2*i])<<8 | uint16(raw[2*i+1])
		}
		out.WriteString(string(utf16.Decode(units)))
	}
	return out.String()
}
