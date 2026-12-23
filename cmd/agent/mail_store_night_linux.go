//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Limits of one tree. Each has a reason of its own when it is reached.
var (
	// mailNightMaxPasses: a mailbox that never comes to rest within this many
	// looks is asked again later.
	mailNightMaxPasses = 60
	// mailNightMaxMessages bounds the memory of one copy: about 40 bytes for
	// each message, no more than some 90 MB.
	mailNightMaxMessages = 2_000_000
	// mailNightMaxFolders bounds the file numbers of one copy: each folder
	// costs four folders and a list file in every copy.
	mailNightMaxFolders = 2_000
	// mailNightCopiedLimit bounds the bytes of the messages of one copy that
	// had to be really copied, because their file can take no further name.
	mailNightCopiedLimit int64 = 256 << 20
)

const (
	mailNightListFileLimit  = 512 << 20
	mailNightSmallFileLimit = 4 << 20
	mailNightFilterLimit    = 1 << 20
	mailNightFilterFiles    = 500
	mailNightFilterDepth    = 4
)

// mailNightAfterFolder is a seam: tests change the mailbox between two steps.
var mailNightAfterFolder = func(pass int, folder, sub string) {}

// mailNightLinkMessage gives a message a second name in the tree (a seam).
var mailNightLinkMessage = func(from int, name string, into int) error {
	return unix.Linkat(from, name, into, name, 0)
}

// mailNightOwner is the account every message belongs to.
func mailNightOwner() (uint32, uint32) {
	if os.Getenv("CELIKPANEL_MAIL_DIR") != "" {
		return uint32(os.Geteuid()), uint32(os.Getegid())
	}
	uid, _ := strconv.Atoi(vmailUID)
	gid, _ := strconv.Atoi(vmailGID)
	return uint32(uid), uint32(gid)
}

// maildirNight is one tree being made.
type maildirNight struct {
	ctx      context.Context
	box, dst int
	uid, gid uint32
	tree     mailNightTree
	// seen: the messages already in the tree (or left out on purpose), by
	// folder and the part of the file name that never changes.
	seen         map[[2]uint64]struct{}
	seedA, seedB maphash.Seed
	started      time.Time
	entries      int
	// copied: the messages really copied, by the file number in the mailbox,
	// and where in the tree their copy is; its further names are linked to it.
	copied      map[uint64]string
	copiedBytes int64
}

func (maildirNightMaker) makeTree(ctx context.Context, address string, dst *os.File) (mailNightTree, error) {
	_, local, domain, err := canonicalAgentMailbox(address)
	if err != nil {
		return mailNightTree{}, mailNightFail(transport.MailNightCodeInvalid, "the mailbox's address is not one the mail store keeps mail for")
	}
	rootFD, err := autoresponderOpenMailRoot()
	if err != nil {
		return mailNightTree{}, mailNightFolderFailure(err, "the mail folder")
	}
	defer unix.Close(rootFD)
	box, err := openMailboxDirAt(rootFD, domain, local, false)
	if err != nil {
		return mailNightTree{}, mailNightFolderFailure(err, "the mailbox's folder")
	}
	defer unix.Close(box)
	n := &maildirNight{ctx: ctx, box: box, dst: int(dst.Fd()), seen: map[[2]uint64]struct{}{}, copied: map[uint64]string{},
		seedA: maphash.MakeSeed(), seedB: maphash.MakeSeed(), started: time.Now()}
	n.uid, n.gid = mailNightOwner()

	for {
		n.tree.passes++
		news, err := n.pass()
		if err != nil {
			return n.tree, err
		}
		if !news {
			break
		}
		if n.tree.passes >= mailNightMaxPasses {
			return n.tree, mailNightFail(transport.MailNightCodeMailboxBusy,
				fmt.Sprintf("the mailbox kept changing: %d looks and it never came to rest (mail may be being copied into it right now)", n.tree.passes))
		}
	}
	if err := n.smallFiles(); err != nil {
		return n.tree, err
	}
	return n.tree, nil
}

func mailNightFolderFailure(err error, what string) error {
	switch {
	case errors.Is(err, unix.ENOENT):
		return mailNightFail(transport.MailNightCodeFolderMissing, what+" is not there")
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.ENOTDIR), errors.Is(err, unix.EXDEV), errors.Is(err, errMailPathSymlinkRefused):
		return mailNightFail(transport.MailNightCodeUnsafeFolder, what+" is a link or not a folder; links are never followed")
	}
	return mailNightFail(transport.MailNightCodeFailed, what+" could not be opened: "+boundedNativeDetail(err.Error()))
}

// pass looks at the whole mailbox once and links what the tree does not have.
// news: it is the first look and found messages, a message slipped away while
// it looked, or one turned up that was in the mailbox before the copy began
// (it was renamed or moved while an earlier look went by), so the mailbox
// must be looked at once more. A message that
// arrived meanwhile is taken too but asks for no further look: the next
// night has it in any case.
func (n *maildirNight) pass() (news bool, err error) {
	folders, err := n.folders()
	if err != nil {
		return false, err
	}
	n.tree.folders = len(folders)
	for _, folder := range folders {
		again, err := n.folder(folder)
		if err != nil {
			return false, err
		}
		news = news || again
	}
	return news, nil
}

// folders lists the mailbox's folders: "" (the inbox) and every folder whose
// name begins with a dot (Maildir++).
func (n *maildirNight) folders() ([]string, error) {
	folders := []string{""}
	err := readMailNightDir(n.box, func(name string, _ uint64, kind byte) error {
		if !strings.HasPrefix(name, ".") || strings.HasPrefix(name, "..DOVECOT-TRASHED") {
			return nil
		}
		switch kind {
		case unix.DT_DIR:
			folders = append(folders, name)
		case unix.DT_UNKNOWN:
			var stat unix.Stat_t
			if unix.Fstatat(n.box, name, &stat, unix.AT_SYMLINK_NOFOLLOW) == nil && stat.Mode&unix.S_IFMT == unix.S_IFDIR {
				folders = append(folders, name)
			}
		case unix.DT_LNK:
			n.leaveOut(name, "")
		}
		if len(folders) > mailNightMaxFolders {
			return mailNightFail(transport.MailNightCodeTooManyDirs,
				fmt.Sprintf("the mailbox has more than %d folders, the most one copy may hold", mailNightMaxFolders))
		}
		return nil
	})
	return folders, err
}

func (n *maildirNight) key(folder, base string) [2]uint64 {
	text := folder + "/" + base
	return [2]uint64{maphash.String(n.seedA, text), maphash.String(n.seedB, text)}
}

// leaveOut counts one entry that is not copied, once.
func (n *maildirNight) leaveOut(folder, name string) {
	key := n.key(folder, "\x00"+name)
	if _, known := n.seen[key]; !known {
		n.seen[key] = struct{}{}
		n.tree.leftOut++
	}
}

func (n *maildirNight) folder(folder string) (news bool, err error) {
	source := n.box
	if folder != "" {
		fd, err := openMailDirectoryAt(n.box, folder)
		if errors.Is(err, unix.ENOENT) {
			// Renamed or deleted between the list and now.
			return true, nil
		}
		if err != nil {
			if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
				n.leaveOut(folder, "")
				return false, nil
			}
			return false, mailNightEntryFailure(err, folder)
		}
		defer unix.Close(fd)
		source = fd
	}
	target, err := n.target(n.dst, folder)
	if err != nil {
		return false, err
	}
	if folder != "" {
		defer unix.Close(target)
	}
	// new before cur: a message read for the first time goes that way.
	for _, sub := range []string{"new", "cur", "tmp"} {
		into, err := n.target(target, sub)
		if err != nil {
			return false, err
		}
		if sub != "tmp" { // tmp holds deliveries that are not finished
			var again bool
			again, err = n.messages(source, into, folder, sub)
			news = news || again
		}
		unix.Close(into)
		if err != nil {
			return false, err
		}
		mailNightAfterFolder(n.tree.passes, folder, sub)
	}
	return news, nil
}

// target opens a folder of the tree, made when it is not there. The tree lies
// in a folder only root can enter, so nobody else can put anything in it.
func (n *maildirNight) target(parent int, name string) (int, error) {
	if name == "" {
		return parent, nil
	}
	if err := unix.Mkdirat(parent, name, 0o700); err != nil && !errors.Is(err, unix.EEXIST) {
		return -1, mailNightEntryFailure(err, name)
	}
	fd, err := openMailDirectoryAt(parent, name)
	if err != nil {
		return -1, mailNightEntryFailure(err, name)
	}
	return fd, nil
}

func (n *maildirNight) messages(source, into int, folder, sub string) (news bool, err error) {
	from, err := openMailDirectoryAt(source, sub)
	switch {
	case errors.Is(err, unix.ENOENT):
		return false, nil
	case errors.Is(err, unix.ELOOP), errors.Is(err, unix.ENOTDIR):
		n.leaveOut(folder, sub)
		return false, nil
	case err != nil:
		return false, mailNightEntryFailure(err, sub)
	}
	defer unix.Close(from)
	err = readMailNightDir(from, func(name string, _ uint64, kind byte) error {
		if n.entries++; n.entries%512 == 0 {
			if err := n.ctx.Err(); err != nil {
				return err
			}
		}
		if kind != unix.DT_REG && kind != unix.DT_UNKNOWN {
			n.leaveOut(folder, name)
			return nil
		}
		base, _, _ := strings.Cut(name, ":")
		key := n.key(folder, base)
		if _, known := n.seen[key]; known {
			return nil
		}
		if len(n.seen) >= mailNightMaxMessages {
			return mailNightFail(transport.MailNightCodeTooMany,
				fmt.Sprintf("the mailbox holds more than %d messages, the most one copy may hold", mailNightMaxMessages))
		}
		// The link is made by name and never follows one: what was linked is
		// looked at inside the private folder, where nobody can swap it.
		err := mailNightLinkMessage(from, name, into)
		if errors.Is(err, unix.EMLINK) {
			var there bool
			if there, err = n.copyMessage(from, into, folder, sub, name); err == nil && !there {
				return nil
			}
		}
		if err != nil {
			if errors.Is(err, unix.ENOENT) {
				news = true
				return nil
			}
			return n.linkFailure(err, from, into, folder, name)
		}
		var stat unix.Stat_t
		if err := unix.Fstatat(into, name, &stat, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			return mailNightEntryFailure(err, name)
		}
		if stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Uid != n.uid {
			if err := unix.Unlinkat(into, name, 0); err != nil {
				return mailNightEntryFailure(err, name)
			}
			n.leaveOut(folder, name)
			return nil
		}
		n.seen[key] = struct{}{}
		n.tree.messages++
		n.tree.bytes += stat.Size
		if n.tree.passes == 1 || time.Unix(stat.Mtim.Unix()).Before(n.started) {
			news = true
		}
		return nil
	})
	return news, err
}

// copyMessage really copies a message whose file already has as many names as
// the file system allows (a message copied thousands of times inside one
// mailbox); its further names in this tree are linked to that copy. What goes
// beyond the limit is left out and counted. there: the tree has it now.
func (n *maildirNight) copyMessage(from, into int, folder, sub, name string) (there bool, err error) {
	var stat unix.Stat_t
	if err := unix.Fstatat(from, name, &stat, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return false, err
	}
	if first, known := n.copied[stat.Ino]; known {
		err := unix.Linkat(n.dst, first, into, name, 0)
		if err == nil || !errors.Is(err, unix.EMLINK) {
			return err == nil, err
		}
	}
	if n.copiedBytes+stat.Size > mailNightCopiedLimit {
		n.leaveOut(folder, name)
		return false, nil
	}
	if err := n.copyFile(from, into, folder, name, mailNightCopiedLimit, false); err != nil {
		return false, err
	}
	if err := unix.Fstatat(into, name, &unix.Stat_t{}, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return false, nil // not an ordinary message: left out and counted
		}
		return false, err
	}
	n.copiedBytes += stat.Size
	n.copied[stat.Ino] = path.Join(folder, sub, name)
	return true, nil
}

// linkFailure: why the file system refused a second name.
func (n *maildirNight) linkFailure(err error, from, into int, folder, name string) error {
	switch {
	case errors.Is(err, unix.EXDEV):
		return mailNightFail(transport.MailNightCodeOtherDisk,
			"the mailbox lies on another file system than the folder of the copies, and a second name for a message cannot reach over")
	case errors.Is(err, unix.ENOSPC), errors.Is(err, unix.EDQUOT):
		return mailNightFail(transport.MailNightCodeDiskLow, "the disk that keeps the mail is full")
	case errors.Is(err, unix.EPERM), errors.Is(err, unix.EOPNOTSUPP), errors.Is(err, unix.ENOSYS):
		var stat unix.Stat_t
		if unix.Fstatat(from, name, &stat, unix.AT_SYMLINK_NOFOLLOW) == nil &&
			(stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Uid != n.uid) {
			n.leaveOut(folder, name)
			return nil
		}
		if !mailNightLinksWork(into) {
			return mailNightFail(transport.MailNightCodeNoHardLinks,
				"the file system that keeps the mail cannot give a file a second name (hard link)")
		}
	}
	return mailNightEntryFailure(err, name)
}

// mailNightLinksWork tries one second name in dir and leaves nothing behind.
var mailNightLinksWork = func(dir int) bool {
	const probe, second = ".celikpanel-link-probe", ".celikpanel-link-probe-2"
	fd, err := unix.Openat(dir, probe, unix.O_CREAT|unix.O_EXCL|unix.O_WRONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return true // not the answer to this question
	}
	unix.Close(fd)
	defer func() { _ = unix.Unlinkat(dir, probe, 0) }()
	if err := unix.Linkat(dir, probe, dir, second, 0); err != nil {
		return false
	}
	_ = unix.Unlinkat(dir, second, 0)
	return true
}

func mailNightEntryFailure(err error, name string) error {
	if errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) {
		return mailNightFail(transport.MailNightCodeDiskLow, "the disk that keeps the mail is full")
	}
	return mailNightFail(transport.MailNightCodeFailed, boundedNativeDetail(fmt.Sprintf("%q: %v", name, err)))
}

// mailNightKeptFile: the small files of a folder that change and are really
// copied; everything else beside the messages (search and index files, the
// size count) the mail store builds again by itself.
func mailNightKeptFile(folder, name string) (limit int64, keep bool) {
	switch name {
	case "dovecot-uidlist":
		return mailNightListFileLimit, true
	case "dovecot-keywords", "dovecot-acl", "maildirfolder":
		return mailNightSmallFileLimit, true
	case "subscriptions", "dovecot-uidvalidity", "dovecot.sieve", ".dovecot.sieve":
		return mailNightSmallFileLimit, folder == ""
	}
	return mailNightSmallFileLimit, folder == "" && strings.HasPrefix(name, "dovecot-uidvalidity.")
}

func (n *maildirNight) smallFiles() error {
	folders, err := n.folders()
	if err != nil {
		return err
	}
	for _, folder := range folders {
		if err := n.ctx.Err(); err != nil {
			return err
		}
		if err := n.smallFilesOf(folder); err != nil {
			return err
		}
	}
	return n.filters(n.box, n.dst, "sieve", 0, new(int))
}

func (n *maildirNight) smallFilesOf(folder string) error {
	source, target := n.box, n.dst
	if folder != "" {
		var err error
		if source, err = openMailDirectoryAt(n.box, folder); err != nil {
			return nil // gone since the last look, or a link: counted there
		}
		defer unix.Close(source)
		if target, err = n.target(n.dst, folder); err != nil {
			return err
		}
		defer unix.Close(target)
	}
	return readMailNightDir(source, func(name string, _ uint64, kind byte) error {
		limit, keep := mailNightKeptFile(folder, name)
		if !keep {
			return nil
		}
		if kind == unix.DT_LNK && name == "dovecot.sieve" {
			text := make([]byte, 256)
			if size, err := unix.Readlinkat(source, name, text); err == nil {
				n.tree.activeFilter = strings.ToValidUTF8(string(text[:size]), "?")
			}
			return nil
		}
		return n.copyFile(source, target, folder, name, limit, name == "dovecot-uidlist")
	})
}

// filters copies the mailbox's filter folder; the compiled forms are left
// out, the mail store makes them again.
func (n *maildirNight) filters(source, target int, name string, depth int, files *int) error {
	from, err := openMailDirectoryAt(source, name)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		n.leaveOut("sieve", name)
		return nil
	}
	defer unix.Close(from)
	into, err := n.target(target, name)
	if err != nil {
		return err
	}
	defer unix.Close(into)
	return readMailNightDir(from, func(entry string, _ uint64, kind byte) error {
		switch {
		case strings.HasSuffix(entry, ".svbin"):
			return nil
		case *files >= mailNightFilterFiles:
			n.leaveOut("sieve", entry)
			return nil
		case kind == unix.DT_DIR && depth < mailNightFilterDepth:
			return n.filters(from, into, entry, depth+1, files)
		}
		*files++
		return n.copyFile(from, into, "sieve", entry, mailNightFilterLimit, false)
	})
}

// copyFile copies one ordinary file of the mail account; anything else is
// left out. wholeLines cuts a line that was being written at that moment.
func (n *maildirNight) copyFile(source, target int, folder, name string, limit int64, wholeLines bool) error {
	fd, err := unix.Openat2(source, name, &unix.OpenHow{
		Flags:   uint64(unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK),
		Resolve: secureMaildirResolve,
	})
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENXIO) {
			n.leaveOut(folder, name)
			return nil
		}
		return mailNightEntryFailure(err, name)
	}
	in := os.NewFile(uintptr(fd), name)
	defer in.Close()
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return mailNightEntryFailure(err, name)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Uid != n.uid || stat.Size > limit {
		n.leaveOut(folder, name)
		return nil
	}
	outFD, err := unix.Openat(target, name, unix.O_CREAT|unix.O_EXCL|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return mailNightEntryFailure(err, name)
	}
	out := os.NewFile(uintptr(outFD), name)
	defer out.Close()
	size, err := io.Copy(out, io.LimitReader(in, limit))
	if err != nil {
		return mailNightEntryFailure(err, name)
	}
	if wholeLines {
		if err := cutAtLastLine(out, size); err != nil {
			return mailNightEntryFailure(err, name)
		}
	}
	if err := unix.Fchown(outFD, int(n.uid), int(n.gid)); err != nil {
		return mailNightEntryFailure(err, name)
	}
	times := []unix.Timespec{stat.Atim, stat.Mtim}
	if err := unix.UtimesNanoAt(target, name, times, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return mailNightEntryFailure(err, name)
	}
	return nil
}

func cutAtLastLine(file *os.File, size int64) error {
	const window = 64 << 10
	from := max(size-window, 0)
	tail := make([]byte, size-from)
	if _, err := file.ReadAt(tail, from); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if end := bytes.LastIndexByte(tail, '\n'); end >= 0 && end != len(tail)-1 {
		return file.Truncate(from + int64(end) + 1)
	}
	return nil
}

// readMailNightDir reads a folder's entries in the order of the disk, a few
// at a time (a folder may hold hundreds of thousands), each with its file
// number and kind. The folder is opened again, so it is read from its start.
func readMailNightDir(dir int, each func(name string, inode uint64, kind byte) error) error {
	fd, err := unix.Openat(dir, ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return mailNightEntryFailure(err, ".")
	}
	defer unix.Close(fd)
	buffer := make([]byte, 64<<10)
	for {
		size, err := unix.Getdents(fd, buffer)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return mailNightEntryFailure(err, ".")
		}
		if size <= 0 {
			return nil
		}
		// struct linux_dirent64: inode 8, offset 8, length 2, kind 1, name.
		for rest := buffer[:size]; len(rest) > 19; {
			length := int(binary.NativeEndian.Uint16(rest[16:18]))
			if length < 20 || length > len(rest) {
				return mailNightFail(transport.MailNightCodeFailed, "a folder's list could not be read")
			}
			inode, kind := binary.NativeEndian.Uint64(rest[:8]), rest[18]
			name := rest[19:length]
			if end := bytes.IndexByte(name, 0); end >= 0 {
				name = name[:end]
			}
			rest = rest[length:]
			if text := string(name); text != "." && text != ".." {
				if err := each(text, inode, kind); err != nil {
					return err
				}
			}
		}
	}
}
