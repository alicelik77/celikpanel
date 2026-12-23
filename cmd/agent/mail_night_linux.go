//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/transport"
)

// mailNightFreeBytes is the space left where the copies lie (a seam).
var mailNightFreeBytes = func(dir *os.File) (int64, error) {
	var stat unix.Statfs_t
	if err := unix.Fstatfs(int(dir.Fd()), &stat); err != nil {
		return 0, err
	}
	return int64(stat.Bavail) * int64(stat.Bsize), nil
}

// mailNightFileNumbers is how many file numbers (inodes) the file system has
// and how many are free; a file system that keeps no such count answers 0 (a
// seam).
var mailNightFileNumbers = func(dir *os.File) (total, free uint64, err error) {
	var stat unix.Statfs_t
	if err := unix.Fstatfs(int(dir.Fd()), &stat); err != nil {
		return 0, 0, err
	}
	return stat.Files, stat.Ffree, nil
}

// short: nil while the disk has room; otherwise what is short, in bytes or in
// file numbers. Every copy makes folders and small files, and a disk without
// a free file number stops mail as a full one does.
func (n *mailNights) short() *mailNightFailure {
	free, err := mailNightFreeBytes(n.dir)
	if err != nil {
		return mailNightFail(transport.MailNightCodeDiskLow, "the free space of the disk could not be read: "+boundedNativeDetail(err.Error()))
	}
	if free < transport.MailNightDiskFloorBytes {
		return mailNightFail(transport.MailNightCodeDiskLow, "less than 2 GB is free on the disk that keeps the mail")
	}
	total, left, err := mailNightFileNumbers(n.dir)
	if err != nil {
		return mailNightFail(transport.MailNightCodeFilesLow, "the free file numbers of the disk could not be read: "+boundedNativeDetail(err.Error()))
	}
	if total > 0 && left < min(total/transport.MailNightFilesFloorShare, transport.MailNightFilesFloorMost) {
		return mailNightFail(transport.MailNightCodeFilesLow,
			fmt.Sprintf("the disk that keeps the mail has %d of %d file numbers (inodes) left", left, total))
	}
	return nil
}

// lowestThreadPriority puts the calling thread last for the processor and the
// disk. The thread is never given back: it ends with the goroutine.
func lowestThreadPriority() {
	runtime.LockOSThread()
	if err := unix.Setpriority(unix.PRIO_PROCESS, unix.Gettid(), 19); err != nil {
		log.Printf("mail copy: the processor priority was not lowered: %v", err)
	}
	const whoProcess, idleClass = 1, 3 << 13
	if _, _, errno := unix.Syscall(unix.SYS_IOPRIO_SET, whoProcess, 0, idleClass); errno != 0 {
		log.Printf("mail copy: the disk priority was not lowered: %v", errno)
	}
}

// mailNights is the opened folder of the copies.
type mailNights struct {
	root *os.Root
	dir  *os.File
}

func (n *mailNights) close() { n.root.Close(); n.dir.Close() }

// openMailNights opens the folder of the copies under the mail root; nil
// without an error when it is not there and create is false. Every step
// inside it goes through this one opened folder, never through its path.
func openMailNights(create bool) (*mailNights, error) {
	return openMailCopies(create, mailNightsFolder)
}

// openMailCopies opens a root-only folder of copies below the mail root: the
// nights, or one job's copies from the remote place (mail_engine_linux.go).
func openMailCopies(create bool, names ...string) (*mailNights, error) {
	at, err := openManagedMailRoot()
	if errors.Is(err, unix.ENOENT) {
		if !create {
			return nil, nil
		}
		return nil, mailNightFail(transport.MailNightCodeFolderMissing, "the mail folder of this server is not there")
	}
	if err != nil {
		return nil, err
	}
	uid, gid := quarantineOwnerIDs()
	for _, name := range names {
		if create {
			if err := unix.Mkdirat(at, name, 0o700); err != nil && !errors.Is(err, unix.EEXIST) {
				unix.Close(at)
				return nil, mailNightEntryFailure(err, name)
			}
		}
		fd, err := openMailDirectoryAt(at, name)
		unix.Close(at)
		if errors.Is(err, unix.ENOENT) {
			return nil, nil
		}
		if err != nil {
			return nil, mailNightFolderFailure(err, "the folder of the mail copies")
		}
		if err := errors.Join(unix.Fchown(fd, uid, gid), unix.Fchmod(fd, 0o700)); err != nil {
			unix.Close(fd)
			return nil, fmt.Errorf("close the folder of the mail copies to others: %w", err)
		}
		at = fd
	}
	root, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", at))
	if err != nil {
		unix.Close(at)
		return nil, fmt.Errorf("open the folder of the mail copies: %w", err)
	}
	return &mailNights{root: root, dir: os.NewFile(uintptr(at), names[len(names)-1])}, nil
}

func mailNightDomainDir(domainID int) string { return "d" + strconv.Itoa(domainID) }
func mailNightAccountDir(domainID, accountID int) string {
	return path.Join(mailNightDomainDir(domainID), "m"+strconv.Itoa(accountID))
}

func (n *mailNights) entries(dir string) ([]fs.DirEntry, error) {
	file, err := n.root.Open(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return file.ReadDir(-1)
}

// copies lists a mailbox's whole copies, oldest first, and the hidden names
// an interrupted run left.
func (n *mailNights) copies(dir string) (copies []mailNightCopy, unfinished []string, err error) {
	entries, err := n.entries(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if one, ok := parseMailNightCopy(entry.Name()); ok {
			copies = append(copies, one)
		} else if strings.HasPrefix(entry.Name(), mailNightWorkPrefix) {
			unfinished = append(unfinished, entry.Name())
		}
	}
	sortMailNightCopies(copies)
	return copies, unfinished, nil
}

// each visits every mailbox that has a folder here.
func (n *mailNights) each(visit func(domainID, accountID int) error) error {
	domains, err := n.entries(".")
	if err != nil {
		return err
	}
	for _, domain := range domains {
		match := mailNightDomainName.FindStringSubmatch(domain.Name())
		if match == nil || !domain.IsDir() {
			continue
		}
		accounts, err := n.entries(domain.Name())
		if err != nil {
			return err
		}
		domainID, _ := strconv.Atoi(match[1])
		for _, account := range accounts {
			match := mailNightAccountName.FindStringSubmatch(account.Name())
			if match == nil || !account.IsDir() {
				continue
			}
			accountID, _ := strconv.Atoi(match[1])
			if err := visit(domainID, accountID); err != nil {
				return err
			}
		}
	}
	return nil
}

// removeEmpty removes a mailbox's folder, and its domain's, when nothing is
// left in them.
func (n *mailNights) removeEmpty(domainID, accountID int) {
	if n.root.Remove(mailNightAccountDir(domainID, accountID)) == nil {
		_ = n.root.Remove(mailNightDomainDir(domainID))
	}
}

// mailNightSwept is when the hidden leftovers of all mailboxes were last
// looked for.
var mailNightSwept time.Time

// sweep removes what interrupted runs left for any mailbox, also one that was
// deleted since; at most once an hour. The caller holds mailNightMu, so no
// copy is being made.
func (n *mailNights) sweep() {
	if time.Since(mailNightSwept) < time.Hour {
		return
	}
	mailNightSwept = time.Now()
	if err := n.each(func(domainID, accountID int) error {
		dir := mailNightAccountDir(domainID, accountID)
		_, unfinished, err := n.copies(dir)
		for _, name := range unfinished {
			err = errors.Join(err, n.root.RemoveAll(path.Join(dir, name)))
		}
		n.removeEmpty(domainID, accountID)
		return err
	}); err != nil {
		log.Printf("mail copy: what an interrupted run left was not all removed: %v", err)
	}
}

// makeRoom keeps the disk floor: below it the oldest copies go, over all
// mailboxes, never the newest three of one; when that is not enough no copy
// is made. The mail itself is never touched.
func (n *mailNights) makeRoom() ([]transport.MailNightEvicted, error) {
	short := n.short()
	if short == nil {
		return nil, nil
	}
	type choice struct {
		domainID, accountID int
		copy                mailNightCopy
	}
	var choices []choice
	if err := n.each(func(domainID, accountID int) error {
		copies, _, err := n.copies(mailNightAccountDir(domainID, accountID))
		for _, one := range mailNightEvictable(copies) {
			choices = append(choices, choice{domainID, accountID, one})
		}
		return err
	}); err != nil {
		return nil, err
	}
	slices.SortStableFunc(choices, func(a, b choice) int {
		if a.domainID == b.domainID && a.accountID == b.accountID {
			return a.copy.sequence - b.copy.sequence
		}
		return a.copy.at.Compare(b.copy.at)
	})
	touched := map[int]int{}
	for _, one := range choices {
		if short == nil {
			break
		}
		if err := n.removeCopy(mailNightAccountDir(one.domainID, one.accountID), one.copy.name); err != nil {
			return nil, err
		}
		touched[one.accountID] = one.domainID
		_ = unix.Syncfs(int(n.dir.Fd())) // some file systems give the space back only then
		short = n.short()
	}
	var evicted []transport.MailNightEvicted
	for accountID, domainID := range touched {
		copies, _, err := n.copies(mailNightAccountDir(domainID, accountID))
		if err != nil {
			return evicted, err
		}
		evicted = append(evicted, transport.MailNightEvicted{AccountID: accountID, MailNightHeld: mailNightHeldOf(copies, -1)})
	}
	if short != nil {
		return evicted, short
	}
	return evicted, nil
}

// mailNightAccountLimit bounds what is read of a copy's account.json.
const mailNightAccountLimit = 1 << 20

// copyOf answers whether a copy is of this mailbox: the address in its
// account.json. The folder's numbers alone do not prove it, because a Panel
// database that went back to an earlier state gives numbers a second time.
func (n *mailNights) copyOf(dir string, one mailNightCopy, address string) (bool, error) {
	file, err := n.root.Open(path.Join(dir, one.name, mailNightAccountFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, mailNightAccountLimit))
	if err != nil {
		return false, err
	}
	var account struct {
		Address string `json:"address"`
	}
	if json.Unmarshal(raw, &account) != nil {
		return false, nil
	}
	return account.Address != "" && account.Address == address, nil
}

// thinMailNights deletes every copy of one mailbox but the newest. What the
// folder holds of another mailbox is left alone.
func thinMailNights(ctx context.Context, req *transport.MailNightThinRequest, resp *transport.MailNightThinResponse) error {
	nights, err := openMailNights(false)
	if err != nil || nights == nil {
		return err
	}
	defer nights.close()
	dir := mailNightAccountDir(req.DomainID, req.Mailbox.AccountID)
	copies, err := nights.copiesOf(dir, req.Mailbox)
	if err != nil {
		return err
	}
	var failed error
	for i := 0; i < len(copies)-1; i++ {
		if err := nights.removeCopy(dir, copies[i].name); err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		resp.Removed++
	}
	if copies, err = nights.copiesOf(dir, req.Mailbox); err != nil {
		return errors.Join(failed, err)
	}
	resp.MailNightHeld = mailNightHeldOf(copies, nights.measureInTime(ctx, []string{dir}, true))
	return failed
}

// keepMailNightFloor is makeRoom without a copy to be made.
func keepMailNightFloor() ([]transport.MailNightEvicted, error) {
	sweepMailBack()
	sweepMailFetched()
	nights, err := openMailNights(false)
	if err != nil || nights == nil {
		return nil, err
	}
	defer nights.close()
	return nights.makeRoom()
}

func makeMailNight(ctx context.Context, req *transport.MailNightMakeRequest, resp *transport.MailNightMakeResponse) error {
	maker, err := mailStoreNightMakerFor()
	if err != nil {
		return err
	}
	nights, err := openMailNights(true)
	if err != nil {
		return err
	}
	defer nights.close()
	nights.sweep()
	if resp.Evicted, err = nights.makeRoom(); err != nil {
		return err
	}
	dir := mailNightAccountDir(req.DomainID, req.AccountID)
	if err := nights.root.MkdirAll(dir, 0o700); err != nil {
		return mailNightRootFailure(err)
	}
	defer func() {
		if resp.Token == "" {
			nights.removeEmpty(req.DomainID, req.AccountID)
		}
	}()
	copies, unfinished, err := nights.copies(dir)
	if err != nil {
		return err
	}
	for _, name := range unfinished {
		if err := nights.root.RemoveAll(path.Join(dir, name)); err != nil {
			return err
		}
	}
	number := 1
	if len(copies) > 0 {
		same, err := nights.copyOf(dir, copies[len(copies)-1], req.Account.Address)
		if err != nil {
			return err
		}
		if !same {
			return mailNightFail(transport.MailNightCodeOtherMailbox,
				"the copies in "+path.Join(mailNightsFolder, dir)+" of the mail folder belong to another mailbox that had this number before; nothing was changed in them")
		}
		number = copies[len(copies)-1].sequence + 1
	}
	if number > mailNightMaxSequence {
		return mailNightFail(transport.MailNightCodeFailed, "the copies of this mailbox ran out of numbers")
	}
	at := mailNightClock().UTC()
	token := mailNightName(number, at, req.Kind)
	work := path.Join(dir, mailNightWorkPrefix+token)
	if err := nights.root.MkdirAll(path.Join(work, "mail"), 0o700); err != nil {
		return mailNightRootFailure(err)
	}
	manifest, err := fillMailNight(ctx, nights, work, maker, req, len(copies) > 0)
	if err != nil {
		if cleanup := nights.root.RemoveAll(work); cleanup != nil {
			log.Printf("mail copy: a part of a failed copy is left until the next run: %v", cleanup)
		}
		return err
	}
	manifest.Number, manifest.MadeAt = number, at.Format(time.RFC3339)
	if err := writeMailNightJSON(nights.root, path.Join(work, mailNightManifestFile), manifest); err != nil {
		_ = nights.root.RemoveAll(work)
		return err
	}
	resp.Token = token
	resp.Messages, resp.Folders, resp.LeftOut, resp.Webmail = manifest.Messages, manifest.Folders, manifest.LeftOut, manifest.Webmail
	return nil
}

func fillMailNight(ctx context.Context, nights *mailNights, work string, maker mailStoreNightMaker, req *transport.MailNightMakeRequest, before bool) (mailNightManifest, error) {
	manifest := mailNightManifest{Version: mailNightManifestVer, Address: req.Account.Address,
		DomainID: req.DomainID, AccountID: req.AccountID, Kind: req.Kind}
	mail, err := nights.root.Open(path.Join(work, "mail"))
	if err != nil {
		return manifest, err
	}
	defer mail.Close()
	tree, err := maker.makeTree(ctx, req.Account.Address, mail)
	if err != nil {
		f := mailNightFailureOf(err)
		if f.code != transport.MailNightCodeFolderMissing {
			return manifest, f
		}
		if before {
			return manifest, mailNightFail(transport.MailNightCodeFolderMissing,
				"the mailbox's folder is not there although it was copied before; the earlier copies are kept as they are")
		}
		// A mailbox that never received a message has no folder yet.
		manifest.NoMailFolder = true
	}
	manifest.Messages, manifest.Folders, manifest.Bytes = tree.messages, tree.folders, tree.bytes
	manifest.LeftOut, manifest.Looks, manifest.ActiveFilter = tree.leftOut, tree.passes, tree.activeFilter
	if err := writeMailNightJSON(nights.root, path.Join(work, mailNightAccountFile), req.Account); err != nil {
		return manifest, err
	}
	// The webmail data is a help beside the mail: when it cannot be read the
	// copy of the mail stands, and says so.
	contacts, settings, err := webmailMailboxExport(ctx, req.Account.Address)
	switch {
	case err != nil:
		log.Printf("mail copy: the webmail data of mailbox #%d was not copied: %v", req.AccountID, err)
		manifest.Webmail = transport.MailNightWebmailFailed
	case contacts == nil && settings == nil:
		manifest.Webmail = transport.MailNightWebmailNone
	default:
		manifest.Webmail = transport.MailNightWebmailCopied
		if err := nights.root.Mkdir(path.Join(work, "webmail"), 0o700); err != nil {
			return manifest, mailNightRootFailure(err)
		}
		if contacts != nil {
			if err := nights.root.WriteFile(path.Join(work, "webmail", "contacts.vcf"), contacts, 0o600); err != nil {
				return manifest, mailNightRootFailure(err)
			}
		}
		if err := nights.root.WriteFile(path.Join(work, "webmail", "webmail.json"), settings, 0o600); err != nil {
			return manifest, mailNightRootFailure(err)
		}
	}
	return manifest, ctx.Err()
}

func mailNightRootFailure(err error) error {
	if errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT) {
		return mailNightFail(transport.MailNightCodeDiskLow, "the disk that keeps the mail is full")
	}
	return err
}

func writeMailNightJSON(root *os.Root, name string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return mailNightRootFailure(root.WriteFile(name, append(raw, '\n'), 0o600))
}

func finishMailNight(req *transport.MailNightFinishRequest, resp *transport.MailNightFinishResponse) error {
	nights, err := openMailNights(false)
	if err != nil {
		return err
	}
	dir := mailNightAccountDir(req.DomainID, req.AccountID)
	work := path.Join(dir, mailNightWorkPrefix+req.Token)
	gone := mailNightFail(transport.MailNightCodeFailed, "the copy that was made is no longer there; the next run makes it again")
	if nights == nil {
		return gone
	}
	defer nights.close()
	if !req.Keep {
		if err := nights.root.RemoveAll(work); err != nil {
			return err
		}
		nights.removeEmpty(req.DomainID, req.AccountID)
		return nil
	}
	raw, err := nights.root.ReadFile(path.Join(work, mailNightManifestFile))
	var manifest mailNightManifest
	if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.AccountID != req.AccountID || manifest.DomainID != req.DomainID {
		return gone
	}
	// Everything of the copy is on the disk before it gets its name.
	if err := unix.Syncfs(int(nights.dir.Fd())); err != nil {
		return fmt.Errorf("write the copy to the disk: %w", err)
	}
	if err := nights.root.Rename(work, path.Join(dir, req.Token)); err != nil {
		return fmt.Errorf("give the copy its name: %w", err)
	}
	resp.Kept = true
	if folder, err := nights.root.Open(dir); err == nil {
		_ = folder.Sync()
		folder.Close()
	}
	copies, _, err := nights.copies(dir)
	if err != nil {
		return err
	}
	for _, one := range mailNightsToPrune(copies, req.Nights) {
		if err := nights.removeCopy(dir, one.name); err != nil {
			log.Printf("mail copy: an old copy of mailbox #%d was not removed and is tried again: %v", req.AccountID, err)
		}
	}
	if copies, _, err = nights.copies(dir); err != nil {
		return err
	}
	resp.MailNightHeld = mailNightHeldOf(copies, nights.measureInTime(context.Background(), []string{dir}, true))
	return nil
}

// mailNightMeasureTime is how long an answer waits for a size; after it the
// size is not known (tests shorten it).
var mailNightMeasureTime = 30 * time.Second

// measureInTime is measure with a time limit; -1 when the size is not known.
func (n *mailNights) measureInTime(ctx context.Context, dirs []string, live bool) int64 {
	ctx, cancel := context.WithTimeout(ctx, mailNightMeasureTime)
	defer cancel()
	bytes, err := n.measure(ctx, dirs, live)
	if err != nil {
		log.Printf("mail copy: the size of the copies in %s is not known: %v", strings.Join(dirs, ", "), err)
		return -1
	}
	return bytes
}

// measure is the disk only the copies hold: folder lists, the small files,
// and the messages nothing but copies still names (a message still in the
// mailbox has a name there too and costs nothing). With live the newest copy
// of the one mailbox in dirs is taken as the mailbox as it is now, so only
// what it no longer has is looked up one by one.
func (n *mailNights) measure(ctx context.Context, dirs []string, live bool) (int64, error) {
	type file struct {
		names, links uint64
		bytes        int64
	}
	var (
		total  int64
		looked int
		inBox  []uint64
		others = map[uint64]*file{}
	)
	walk := func(folder string, newest bool) error {
		top, err := n.root.Open(folder)
		if err != nil {
			return err
		}
		defer top.Close()
		var down func(dir int, inMessages bool) error
		down = func(dir int, inMessages bool) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return readMailNightDir(dir, func(name string, inode uint64, kind byte) error {
				if looked++; looked%512 == 0 {
					if err := ctx.Err(); err != nil {
						return err
					}
				}
				if newest && inMessages && kind == unix.DT_REG {
					inBox = append(inBox, inode)
					return nil
				}
				if kind == unix.DT_REG && len(inBox) > 0 {
					if _, known := slices.BinarySearch(inBox, inode); known {
						return nil
					}
				}
				if one := others[inode]; one != nil {
					one.names++
					return nil
				}
				var stat unix.Stat_t
				if err := unix.Fstatat(dir, name, &stat, unix.AT_SYMLINK_NOFOLLOW); err != nil {
					return err
				}
				if stat.Mode&unix.S_IFMT != unix.S_IFDIR {
					others[inode] = &file{names: 1, links: uint64(stat.Nlink), bytes: stat.Blocks * 512}
					return nil
				}
				total += stat.Blocks * 512
				fd, err := openMailDirectoryAt(dir, name)
				if err != nil {
					return err
				}
				defer unix.Close(fd)
				return down(fd, name == "cur" || name == "new")
			})
		}
		return down(int(top.Fd()), false)
	}
	for _, dir := range dirs {
		copies, _, err := n.copies(dir)
		if err != nil {
			return 0, err
		}
		if live && len(copies) > 0 {
			if err := walk(path.Join(dir, copies[len(copies)-1].name), true); err != nil {
				return 0, err
			}
			slices.Sort(inBox)
			copies = copies[:len(copies)-1]
		}
		for _, one := range copies {
			if err := walk(path.Join(dir, one.name), false); err != nil {
				return 0, err
			}
		}
	}
	for _, one := range others {
		if one.names >= one.links {
			total += one.bytes
		}
	}
	return total, nil
}

// heldMailNightSizes keeps what a deleted mailbox's copies weigh for an hour:
// the list is read every ten minutes, and nothing is added to them.
var heldMailNightSizes = struct {
	sync.Mutex
	turn    sync.Mutex
	known   map[string]heldMailNightSize
	running map[string]chan struct{}
}{known: map[string]heldMailNightSize{}, running: map[string]chan struct{}{}}

type heldMailNightSize struct {
	bytes int64
	at    time.Time
}

// Seams: how long the list waits for sizes, and how long one may take.
var (
	heldMailNightListWait    = 10 * time.Second
	heldMailNightMeasureTime = 10 * time.Minute
)

// heldMailNightSizeOf is the known size of a deleted mailbox's copies. An
// unknown or old one is measured in the background at the lowest priority;
// the caller waits until deadline at the most and is told -1 when it is not
// ready: the list is read again every ten minutes.
func heldMailNightSizeOf(key string, dirs []string, deadline time.Time) int64 {
	heldMailNightSizes.Lock()
	size, known := heldMailNightSizes.known[key]
	ready := heldMailNightSizes.running[key]
	if known && time.Since(size.at) < time.Hour {
		heldMailNightSizes.Unlock()
		return size.bytes
	}
	if ready == nil {
		ready = make(chan struct{})
		heldMailNightSizes.running[key] = ready
		go func() {
			bytes := int64(-1)
			quietly(func() {
				heldMailNightSizes.turn.Lock() // one at a time
				defer heldMailNightSizes.turn.Unlock()
				nights, err := openMailNights(false)
				if err != nil || nights == nil {
					return
				}
				defer nights.close()
				ctx, cancel := context.WithTimeout(context.Background(), heldMailNightMeasureTime)
				defer cancel()
				if measured, err := nights.measure(ctx, dirs, false); err == nil {
					bytes = measured
				}
			}, func(any) {})
			heldMailNightSizes.Lock()
			heldMailNightSizes.known[key] = heldMailNightSize{bytes: bytes, at: time.Now()}
			delete(heldMailNightSizes.running, key)
			heldMailNightSizes.Unlock()
			close(ready)
		}()
	}
	heldMailNightSizes.Unlock()
	wait := time.NewTimer(max(time.Until(deadline), 0))
	defer wait.Stop()
	select {
	case <-ready:
		heldMailNightSizes.Lock()
		defer heldMailNightSizes.Unlock()
		return heldMailNightSizes.known[key].bytes
	case <-wait.C:
	}
	if known {
		return size.bytes // the last known one, until the new one is ready
	}
	return -1
}

// heldMailNights lists the copies whose domain or mailbox the Panel no longer
// has: one item for a deleted domain, one for a deleted mailbox of a domain
// that lives on. Read only.
func heldMailNights(liveDomains, liveAccounts []int) ([]transport.HeldItemInfo, error) {
	nights, err := openMailNights(false)
	if err != nil || nights == nil {
		return nil, err
	}
	defer nights.close()
	mailRoot, err := managedMailRootPath()
	if err != nil {
		return nil, err
	}
	items := map[string]*transport.HeldItemInfo{}
	folders := map[string][]string{}
	var order []string
	if err := nights.each(func(domainID, accountID int) error {
		dir := mailNightAccountDir(domainID, accountID)
		copies, _, err := nights.copies(dir)
		if err != nil {
			return err
		}
		if len(copies) == 0 || (slices.Contains(liveDomains, domainID) && slices.Contains(liveAccounts, accountID)) {
			return nil
		}
		item := transport.HeldItemInfo{Kind: transport.HeldItemMailNights, DomainID: domainID, AccountID: accountID}
		key := dir
		if !slices.Contains(liveDomains, domainID) {
			item.AccountID, key = 0, mailNightDomainDir(domainID)
		}
		if items[key] == nil {
			item.Path = filepath.Join(mailRoot, mailNightsFolder, filepath.FromSlash(key))
			items[key] = &item
			order = append(order, key)
		}
		items[key].Files += len(copies)
		folders[key] = append(folders[key], dir)
		return nil
	}); err != nil {
		return nil, err
	}
	out := make([]transport.HeldItemInfo, 0, len(order))
	deadline := time.Now().Add(heldMailNightListWait)
	for _, key := range order {
		item := *items[key]
		bytes := heldMailNightSizeOf(fmt.Sprintf("%s %d", item.Path, item.Files), folders[key], deadline)
		item.Bytes, item.Unknown = max(bytes, 0), bytes < 0
		out = append(out, item)
	}
	return out, nil
}

// removeHeldMailNights removes the copies of one mailbox, or with accountID 0
// of a whole domain. That they belong to nothing living is the Panel's
// decision, as for every held item.
func removeHeldMailNights(domainID, accountID int) (absent bool, err error) {
	if !mailNightMu.TryLock() {
		return false, errMailNightBusy
	}
	defer mailNightMu.Unlock()
	nights, err := openMailNights(false)
	if err != nil {
		return false, err
	}
	if nights == nil {
		return true, nil
	}
	defer nights.close()
	dir := mailNightDomainDir(domainID)
	if accountID > 0 {
		dir = mailNightAccountDir(domainID, accountID)
	}
	if _, err := nights.root.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err := nights.root.RemoveAll(dir); err != nil {
		return false, fmt.Errorf("remove the copies: %s", strings.TrimSpace(err.Error()))
	}
	if accountID > 0 {
		_ = nights.root.Remove(mailNightDomainDir(domainID))
	}
	return false, nil
}
