package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The nightly copies of mailboxes (23 Dec 2026, design "Mail backup", slice
// 1). On disk, beside the mailboxes and enterable by root only:
//
//	<mail root>/.celikpanel-mail-nights/d<domain id>/m<account id>/<copy>/
//	    night.json            what this copy is (written last)
//	    account.json          the mailbox's data from the Panel
//	    mail/                 the mailbox as plain Maildir++
//	    webmail/contacts.vcf  the mailbox's webmail contacts
//	    webmail/webmail.json  its webmail identities and settings
//
// <copy> is <number>-<UTC time>-<night|now>. The number, not the clock, says
// which copy is newer: a clock set back moves nothing out of its place. The
// ids are the Panel's, so a mailbox made again under the same address has
// copies of its own. A Panel database that went back to an earlier state can
// give a number a second time: before a copy is made, and whenever one is
// read, the address in its account.json is compared with the mailbox's.
//
// A copy under a name of this form is whole. It is made as .work-<copy>,
// written to the disk and only then renamed; what an interrupted run left
// under .work- is removed by the next run for that mailbox and is shown
// nowhere. The former copies are never opened for writing.
//
// Nothing here needs the Panel to be read: ordinary folders, ordinary files.
//
// Posta kutularının gecelik kopyaları: düz klasörler; adı bu biçimde olan her
// kopya eksiksizdir, yarım kalan iş gizli bir adda durur ve sonraki çalışmada
// silinir.

const (
	mailNightsFolder       = ".celikpanel-mail-nights"
	mailNightWorkPrefix    = ".work-"
	mailNightManifestFile  = "night.json"
	mailNightAccountFile   = "account.json"
	mailNightManifestVer   = 1
	mailNightStampLayout   = "20060102T150405Z"
	mailNightMaxSequence   = 999_999_999
	mailNightOneRunMinutes = 20
)

var (
	mailNightCopyName    = regexp.MustCompile(`^([0-9]{6,9})-([0-9]{8}T[0-9]{6}Z)-(night|now)$`)
	mailNightDomainName  = regexp.MustCompile(`^d([1-9][0-9]{0,17})$`)
	mailNightAccountName = regexp.MustCompile(`^m([1-9][0-9]{0,17})$`)
)

// mailNightClock is the clock (tests set it back).
var mailNightClock = time.Now

// mailNightCopy is one whole copy, by its name.
type mailNightCopy struct {
	name     string
	sequence int
	at       time.Time
	kind     string
}

func parseMailNightCopy(name string) (mailNightCopy, bool) {
	match := mailNightCopyName.FindStringSubmatch(name)
	if match == nil {
		return mailNightCopy{}, false
	}
	sequence, err := strconv.Atoi(match[1])
	if err != nil || sequence < 1 {
		return mailNightCopy{}, false
	}
	at, err := time.Parse(mailNightStampLayout, match[2])
	if err != nil {
		return mailNightCopy{}, false
	}
	return mailNightCopy{name: name, sequence: sequence, at: at.UTC(), kind: match[3]}, true
}

func mailNightName(sequence int, at time.Time, kind string) string {
	return fmt.Sprintf("%06d-%s-%s", sequence, at.UTC().Format(mailNightStampLayout), kind)
}

func sortMailNightCopies(copies []mailNightCopy) {
	sort.Slice(copies, func(i, j int) bool { return copies[i].sequence < copies[j].sequence })
}

// mailNightsToPrune: which copies go when nights are kept (copies oldest
// first). The newest nights stay; of the copies made with the button the
// newest few stay, but none older than the oldest night that is kept once
// all the nights are there. A button press never takes a night away.
func mailNightsToPrune(copies []mailNightCopy, nights int) []mailNightCopy {
	var regular, pressed []mailNightCopy
	for _, one := range copies {
		if one.kind == transport.MailNightKindNight {
			regular = append(regular, one)
		} else {
			pressed = append(pressed, one)
		}
	}
	var gone []mailNightCopy
	if len(regular) > nights {
		gone = append(gone, regular[:len(regular)-nights]...)
	}
	if extra := len(pressed) - transport.MailNightPressedKept; extra > 0 {
		gone = append(gone, pressed[:extra]...)
		pressed = pressed[extra:]
	}
	if len(regular) >= nights {
		oldestKept := regular[len(regular)-nights].sequence
		for _, one := range pressed {
			if one.sequence < oldestKept {
				gone = append(gone, one)
			}
		}
	}
	sortMailNightCopies(gone)
	return gone
}

// mailNightEvictable: the copies the disk floor may take, oldest first. The
// newest three nights stay; while there are fewer nights, the newest copies
// made with the button fill up the three.
func mailNightEvictable(copies []mailNightCopy) []mailNightCopy {
	kept := map[string]bool{}
	for _, kind := range []string{transport.MailNightKindNight, transport.MailNightKindPressed} {
		for i := len(copies) - 1; i >= 0 && len(kept) < transport.MailNightNewestKept; i-- {
			if copies[i].kind == kind {
				kept[copies[i].name] = true
			}
		}
	}
	var out []mailNightCopy
	for _, one := range copies {
		if !kept[one.name] {
			out = append(out, one)
		}
	}
	return out
}

func mailNightHeldOf(copies []mailNightCopy, bytes int64) transport.MailNightHeld {
	held := transport.MailNightHeld{Copies: len(copies), Bytes: bytes}
	if len(copies) > 0 {
		held.NewestAt = copies[len(copies)-1].at.Format(time.RFC3339)
		held.OldestAt = copies[0].at.Format(time.RFC3339)
	}
	return held
}

// mailNightManifest is night.json: written last, so its presence says the
// copy was finished; the names above say it was also on the disk.
type mailNightManifest struct {
	Version   int    `json:"version"`
	Address   string `json:"address"`
	DomainID  int    `json:"domain_id"`
	AccountID int    `json:"account_id"`
	Kind      string `json:"kind"`
	Number    int    `json:"number"`
	MadeAt    string `json:"made_at"`
	Messages  int    `json:"messages"`
	Folders   int    `json:"folders"`
	Bytes     int64  `json:"message_bytes"`
	LeftOut   int    `json:"left_out"`
	Looks     int    `json:"looks"`
	Webmail   string `json:"webmail"`
	// NoMailFolder: the mailbox had never held mail and had no folder yet.
	NoMailFolder bool `json:"no_mail_folder,omitempty"`
	// ActiveFilter: what the mailbox's active filter pointed at.
	ActiveFilter string `json:"active_filter,omitempty"`
}
