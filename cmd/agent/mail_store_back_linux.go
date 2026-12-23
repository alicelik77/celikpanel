//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What mailStoreReturner reads of a mailbox itself: the Maildir++ folders the
// mail store keeps (mail_store_back.go).
//
// Posta deposunun, kutunun kendi klasörlerini okuyan yarısı.

// look reads the mailbox's folders until a whole pass finds nothing it did
// not know: a message being renamed while the folder is read shows up in the
// next pass.
func (dovecot24Returner) look(ctx context.Context, address string, present *mailBackPresent, need uint8) error {
	_, local, domain, err := canonicalAgentMailbox(address)
	if err != nil {
		return mailNightFail(transport.MailNightCodeInvalid, "the mailbox's address is not one the mail store keeps mail for")
	}
	mailRoot, err := autoresponderOpenMailRoot()
	if err != nil {
		return mailNightFolderFailure(err, "the mail folder")
	}
	defer unix.Close(mailRoot)
	box, err := openMailboxDirAt(mailRoot, domain, local, false)
	if errors.Is(err, unix.ENOENT) {
		return nil // a mailbox without a folder holds nothing
	}
	if err != nil {
		return mailNightFolderFailure(err, "the mailbox's folder")
	}
	defer unix.Close(box)
	// Only folders() of it is used: the same list the nightly copy makes.
	lister := &maildirNight{ctx: ctx, box: box, seen: map[[2]uint64]struct{}{}}
	started, looked := time.Now(), 0
	for pass := 1; ; pass++ {
		again := false
		folders, err := lister.folders()
		if err != nil {
			return err
		}
		for _, folder := range folders {
			for _, sub := range []string{"new", "cur"} {
				dir, err := openMailBoxSub(box, folder, sub)
				if errors.Is(err, unix.ENOENT) {
					// Not there, or renamed a moment ago: the next pass lists again.
					again = again || pass == 1
					continue
				}
				if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
					continue // links are never followed; the copy leaves them out too
				}
				if err != nil {
					return mailNightEntryFailure(err, folder)
				}
				err = readMailNightDir(dir, func(name string, inode uint64, kind byte) error {
					if looked++; looked%256 == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					if kind != unix.DT_REG && kind != unix.DT_UNKNOWN {
						return nil
					}
					base, _, _ := strings.Cut(name, ":")
					read, known := present.names[present.key(base)]
					if _, file := present.files[inode]; known && file && read&need == need {
						return nil
					}
					if read&need != need {
						there, err := readMailBoxMessage(dir, name, base, inode, present, need)
						if err != nil {
							return err
						}
						if !there {
							again = true
							return nil
						}
						present.step()
					} else if err := present.addFile(base, inode); err != nil {
						return err
					}
					if !known && !again {
						var stat unix.Stat_t
						again = pass == 1 || unix.Fstatat(dir, name, &stat, unix.AT_SYMLINK_NOFOLLOW) != nil ||
							time.Unix(stat.Mtim.Unix()).Before(started)
					}
					return nil
				})
				unix.Close(dir)
				if err != nil {
					return err
				}
			}
		}
		if !again {
			return nil
		}
		if pass >= mailNightMaxPasses {
			return mailNightFail(transport.MailNightCodeMailboxBusy, fmt.Sprintf("the mailbox kept changing: %d looks and it never came to rest", pass))
		}
	}
}

func openMailBoxSub(box int, folder, sub string) (int, error) {
	if folder == "" {
		return openMailDirectoryAt(box, sub)
	}
	parent, err := openMailDirectoryAt(box, folder)
	if err != nil {
		return -1, err
	}
	defer unix.Close(parent)
	return openMailDirectoryAt(parent, sub)
}

// readMailBoxMessage notes who one message of the mailbox is; there is false
// when it is no longer under that name.
func readMailBoxMessage(dir int, name, base string, inode uint64, present *mailBackPresent, need uint8) (there bool, err error) {
	fd, err := unix.Openat2(dir, name, &unix.OpenHow{
		Flags:   uint64(unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK),
		Resolve: secureMaildirResolve,
	})
	if errors.Is(err, unix.ENOENT) {
		return false, nil
	}
	if err != nil && !errors.Is(err, unix.ELOOP) && !errors.Is(err, unix.ENXIO) {
		return false, mailNightEntryFailure(err, name)
	}
	noted := present.addFile(base, inode)
	if noted != nil || err != nil { // no ordinary file is no message
		if err == nil {
			unix.Close(fd)
		}
		return true, noted
	}
	defer func() { present.names[present.key(base)] |= need }()
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return false, mailNightEntryFailure(err, name)
	}
	if !info.Mode().IsRegular() {
		return true, nil
	}
	if err := present.read(file, base, inode, info.Size(), need); err != nil {
		var full *mailNightFailure
		if errors.As(err, &full) {
			return true, err
		}
		return false, mailNightEntryFailure(err, name)
	}
	return true, nil
}

// mark is the mailbox folder's file number and the moment it was made: a
// file number alone can be given again once a folder is deleted.
func (dovecot24Returner) mark(address string) (string, error) {
	_, local, domain, err := canonicalAgentMailbox(address)
	if err != nil {
		return "", mailNightFail(transport.MailNightCodeInvalid, "the mailbox's address is not one the mail store keeps mail for")
	}
	mailRoot, err := autoresponderOpenMailRoot()
	if err != nil {
		return "", mailNightFolderFailure(err, "the mail folder")
	}
	defer unix.Close(mailRoot)
	box, err := openMailboxDirAt(mailRoot, domain, local, false)
	if errors.Is(err, unix.ENOENT) {
		return "", nil
	}
	if err != nil {
		return "", mailNightFolderFailure(err, "the mailbox's folder")
	}
	defer unix.Close(box)
	var stat unix.Statx_t
	if err := unix.Statx(box, "", unix.AT_EMPTY_PATH, unix.STATX_INO|unix.STATX_BTIME, &stat); err != nil {
		return "", mailNightFolderFailure(err, "the mailbox's folder")
	}
	return fmt.Sprintf("%d:%d:%d:%d.%d", stat.Dev_major, stat.Dev_minor, stat.Ino, stat.Btime.Sec, stat.Btime.Nsec), nil
}

func (dovecot24Returner) hasFolder(address, folder string) bool {
	_, local, domain, err := canonicalAgentMailbox(address)
	if err != nil {
		return false
	}
	mailRoot, err := autoresponderOpenMailRoot()
	if err != nil {
		return false
	}
	defer unix.Close(mailRoot)
	box, err := openMailboxDirAt(mailRoot, domain, local, false)
	if err != nil {
		return false
	}
	defer unix.Close(box)
	fd, err := openMailDirectoryAt(box, folder)
	if err != nil {
		return false
	}
	unix.Close(fd)
	return true
}
