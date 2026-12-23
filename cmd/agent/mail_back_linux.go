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
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/transport"
)

// mailBackFolderName holds, for as long as mail is being brought back, the
// second names of the chosen messages: root's folder, and in it a folder for
// each job the mail account may enter. Nothing else is ever put there, and
// what an interrupted job left is removed.
const mailBackFolderName = ".celikpanel-mail-back"

// ----- which copies there are -----

// mailBackCopyFact is what is read of a copy to offer it. A copy never
// changes after it got its name, so it is read once.
type mailBackCopyFact struct {
	address  string
	created  string
	messages int
}

// isOf: the copy was made of this mailbox.
func (f mailBackCopyFact) isOf(box transport.MailBackMailbox) bool {
	return f.address != "" && f.address == box.Address && (f.created == "" || box.CreatedAt == "" || f.created == box.CreatedAt)
}

var mailBackFacts = struct {
	sync.Mutex
	known map[string]mailBackCopyFact
}{known: map[string]mailBackCopyFact{}}

func (n *mailNights) fact(dir string, one mailNightCopy) (mailBackCopyFact, error) {
	key := path.Join(dir, one.name)
	mailBackFacts.Lock()
	fact, known := mailBackFacts.known[key]
	mailBackFacts.Unlock()
	if known {
		return fact, nil
	}
	read := func(name string, into any) error {
		file, err := n.root.Open(path.Join(key, name))
		if err != nil {
			return err
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, mailNightAccountLimit))
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, into)
	}
	var account struct {
		Address   string `json:"address"`
		CreatedAt string `json:"created_at"`
	}
	var manifest struct {
		Messages int `json:"messages"`
	}
	if err := errors.Join(read(mailNightAccountFile, &account), read(mailNightManifestFile, &manifest)); err != nil {
		return fact, err
	}
	fact = mailBackCopyFact{address: account.Address, created: account.CreatedAt, messages: manifest.Messages}
	mailBackFacts.Lock()
	if len(mailBackFacts.known) > 50_000 {
		clear(mailBackFacts.known)
	}
	mailBackFacts.known[key] = fact
	mailBackFacts.Unlock()
	return fact, nil
}

// copiesOf lists a mailbox's copies, oldest first. A copy belongs to the
// mailbox with the number in its folder's name, and the Panel gives a number
// once: a mailbox made again under the same address has another number and
// another folder. A Panel database that went back to an earlier state can
// give a number a second time, so the copy's own record has to agree too,
// with the address and with the day the mailbox was made; one that does not,
// or cannot be read, is not offered, not opened and not deleted.
func (n *mailNights) copiesOf(dir string, box transport.MailBackMailbox) ([]mailNightCopy, error) {
	copies, _, err := n.copies(dir)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(copies, func(one mailNightCopy) bool {
		fact, err := n.fact(dir, one)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("mail back: the copy %s is not offered: %v", path.Join(dir, one.name), err)
		}
		return err != nil || !fact.isOf(box)
	}), nil
}

func mailBackCopies(ctx context.Context, domainID int, mailboxes []transport.MailBackMailbox) ([]transport.MailBackCopy, error) {
	out := []transport.MailBackCopy{}
	nights, err := openMailNights(false)
	if err != nil || nights == nil {
		return out, err
	}
	defer nights.close()
	days := map[string]time.Time{}
	for _, one := range mailboxes {
		if err := ctx.Err(); err != nil {
			return nil, mailNightFail(transport.MailNightCodeTimeLimit, "reading the copies took too long; one mailbox alone takes less")
		}
		dir := mailNightAccountDir(domainID, one.AccountID)
		copies, err := nights.copiesOf(dir, one)
		if err != nil {
			return nil, err
		}
		for _, copied := range copies {
			if len(mailboxes) == 1 {
				fact, _ := nights.fact(dir, copied)
				out = append(out, transport.MailBackCopy{At: copied.at.Format(time.RFC3339), Kind: copied.kind, Messages: fact.messages})
			} else if day := copied.at.Format(time.DateOnly); copied.at.After(days[day]) {
				days[day] = copied.at
			}
		}
	}
	for _, last := range days {
		out = append(out, transport.MailBackCopy{At: last.Format(time.RFC3339)})
	}
	slices.SortStableFunc(out, func(a, b transport.MailBackCopy) int { return strings.Compare(b.At, a.At) })
	return out, nil
}

// pick is the newest copy of a mailbox that is not newer than until.
func (n *mailNights) pick(dir string, box transport.MailBackMailbox, until time.Time) (mailNightCopy, bool, error) {
	copies, err := n.copiesOf(dir, box)
	var best mailNightCopy
	found := false
	for _, one := range copies {
		if !one.at.After(until) && (!found || !one.at.Before(best.at)) {
			best, found = one, true
		}
	}
	return best, found, err
}

// removeCopy takes a whole copy away. It loses its name first, in one step:
// whoever reads it meanwhile sees at the end that it is no longer there and
// takes nothing half read for the whole.
func (n *mailNights) removeCopy(dir, name string) error {
	hidden := path.Join(dir, mailNightWorkPrefix+name)
	if err := n.root.RemoveAll(hidden); err != nil {
		return err
	}
	if err := n.root.Rename(path.Join(dir, name), hidden); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return n.root.RemoveAll(hidden)
}

// mailBackCopyTree is an opened copy's mail.
type mailBackCopyTree struct {
	nights *mailNights
	path   string
	copied fs.FileInfo
	mail   *os.Root
}

func (t *mailBackCopyTree) close() { t.mail.Close() }

var errMailBackCopyGone = mailNightFail(transport.MailBackCodeCopyGone, "the copy was deleted meanwhile")

func (n *mailNights) openCopy(dir, name string) (*mailBackCopyTree, error) {
	tree := &mailBackCopyTree{nights: n, path: path.Join(dir, name)}
	var err error
	if tree.copied, err = n.root.Lstat(tree.path); err == nil {
		tree.mail, err = n.root.OpenRoot(path.Join(tree.path, "mail"))
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errMailBackCopyGone
	}
	return tree, err
}

// whole: the copy still has its name, so all of it was there while it was
// read (removeCopy). err is what the reading met.
func (t *mailBackCopyTree) whole(err error) error {
	now, statErr := t.nights.root.Lstat(t.path)
	if statErr != nil || !os.SameFile(now, t.copied) {
		return errMailBackCopyGone
	}
	return err
}

// folders lists the copy's folders, the inbox ("") first.
func (t *mailBackCopyTree) folders() ([]string, error) {
	top, err := t.mail.Open(".")
	if err != nil {
		return nil, err
	}
	defer top.Close()
	folders := []string{""}
	err = readMailNightDir(int(top.Fd()), func(name string, _ uint64, kind byte) error {
		if kind == unix.DT_DIR && strings.HasPrefix(name, ".") {
			folders = append(folders, name)
		}
		if len(folders) > mailNightMaxFolders+1 {
			return mailNightFail(transport.MailNightCodeTooManyDirs, "the copy has more folders than one copy may hold")
		}
		return nil
	})
	return folders, err
}

func mailBackSub(fresh bool) string {
	if fresh {
		return "new"
	}
	return "cur"
}

// openMessage opens one message of the copy for reading; an entry that is no
// ordinary file is no message.
func (t *mailBackCopyTree) openMessage(folder string, row mailBackRow) (*os.File, fs.FileInfo, error) {
	file, err := t.mail.OpenFile(path.Join(folder, mailBackSub(row.fresh), row.name), os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%q is no message", row.name)
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return file, info, nil
}

// ----- comparing -----

func compareMailBack(ctx context.Context, j *mailBackJob, part *mailBackPart) error {
	store, err := mailStoreReturnerFor()
	if err != nil {
		return err
	}
	noCopy := mailNightFail(transport.MailBackCodeNoCopy, "the mailbox has no copy from that time")
	nights, err := j.openCopies()
	if err != nil {
		return err
	}
	if nights == nil {
		return noCopy
	}
	defer nights.close()
	dir := mailNightAccountDir(j.domainID, part.accountID)
	copied, found, err := nights.pick(dir, part.box(), j.until)
	if err != nil {
		return err
	}
	if !found {
		return noCopy
	}
	j.set(func() { part.copy = copied })
	tree, err := nights.openCopy(dir, copied.name)
	if err != nil {
		return err
	}
	defer tree.close()

	mark, err := store.mark(part.address)
	if err != nil {
		return err
	}
	// First by file: a message still in the mailbox, wherever it was moved,
	// has the file or the name the copy has. Nothing is opened for that.
	present := newMailBackPresent(j.grow)
	if err := store.look(ctx, part.address, present, 0); err != nil {
		return err
	}
	if j.fetched {
		if err := tree.whole(nights.notFetched(tree.path, present)); err != nil {
			return err
		}
	}
	folders, err := tree.missing(ctx, j, present)
	if err = tree.whole(err); err != nil {
		return err
	}
	if len(folders) > 0 {
		// Then by what they say of themselves.
		candidates := 0
		for _, folder := range folders {
			candidates += len(folder.rows)
		}
		j.set(func() { j.done, j.total = 0, candidates+len(present.names) })
		present.step = func() { j.set(func() { j.done++ }) }
		if err := tree.whole(tree.identify(ctx, folders, present)); err != nil {
			return err
		}
		if err := store.look(ctx, part.address, present, mailBackHeaderRead); err != nil {
			return err
		}
		undecided, err := tree.readContents(ctx, j, folders, present)
		if err = tree.whole(err); err != nil {
			return err
		}
		if undecided {
			if err := store.look(ctx, part.address, present, present.need()); err != nil {
				return err
			}
		}
		present.step = func() {}
	}
	if now, err := store.mark(part.address); err != nil || now != mark {
		return errors.Join(err, errMailBackOtherBox)
	}
	var there int64
	for i := range folders {
		folder := &folders[i]
		folder.title = store.folderTitle(folder.dir)
		before := len(folder.rows)
		folder.rows = slices.DeleteFunc(folder.rows, present.holds)
		there += int64(before - len(folder.rows))
		slices.SortStableFunc(folder.rows, func(a, b mailBackRow) int { return int(max(min(b.at-a.at, 1), -1)) })
	}
	_ = j.grow(-there * mailBackRowEntries)
	folders = slices.DeleteFunc(folders, func(folder mailBackFolder) bool { return len(folder.rows) == 0 })
	slices.SortStableFunc(folders, func(a, b mailBackFolder) int { return strings.Compare(a.title, b.title) })
	// One file in two folders of the copy is one message: it was moved while
	// the copy was being made. It is counted and comes back once. Two files
	// were two messages that night, also with one Message-ID (sent to oneself,
	// for example), and each comes back to its own folder.
	first := map[uint64]int32{}
	missing, unlisted := 0, 0
	for i := range folders {
		listed := folders[i].rows[:0]
		for _, row := range folders[i].rows {
			at, known := first[row.inode]
			if !known {
				if at = int32(i); j.rows+missing >= mailBackRowsMost {
					at = -1
				}
				first[row.inode] = at
				if at < 0 {
					unlisted++
				} else {
					missing++
				}
			} else {
				row.same = at
			}
			if at >= 0 {
				listed = append(listed, row)
			}
		}
		_ = j.grow(int64(len(listed)-len(folders[i].rows)) * mailBackRowEntries)
		folders[i].rows = slices.Clip(listed)
	}
	// Only what comes back needs to know what is there.
	if missing == 0 {
		_ = j.grow(-present.held)
		present = nil
	}
	j.rows += missing
	j.set(func() {
		part.folders, part.missing, part.unlisted, part.present, part.mark = folders, missing, unlisted, present, mark
	})
	return nil
}

var errMailBackOtherBox = mailNightFail(transport.MailBackCodeOtherBox, "the mailbox's folder is not the one that was compared")

// mailBackRowEntries is what one row weighs in mailBackEntriesMost.
const mailBackRowEntries = 3

// missing lists the copy's messages whose file and name the mailbox does not
// have.
func (t *mailBackCopyTree) missing(ctx context.Context, j *mailBackJob, present *mailBackPresent) (out []mailBackFolder, err error) {
	dirs, err := t.folders()
	if err != nil {
		return nil, err
	}
	looked := 0
	for _, dir := range dirs {
		folder := mailBackFolder{dir: dir}
		for _, fresh := range []bool{true, false} {
			from, err := t.mail.Open(path.Join(".", dir, mailBackSub(fresh)))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			err = readMailNightDir(int(from.Fd()), func(name string, inode uint64, kind byte) error {
				if looked++; looked%512 == 0 {
					if err := ctx.Err(); err != nil {
						return err
					}
				}
				if kind != unix.DT_REG && kind != unix.DT_UNKNOWN {
					return nil
				}
				base, _, _ := strings.Cut(name, ":")
				if present.hasFile(base, inode) {
					return nil
				}
				folder.rows = append(folder.rows, mailBackRow{name: name, fresh: fresh, inode: inode, same: -1})
				return j.grow(mailBackRowEntries)
			})
			from.Close()
			if err != nil {
				return nil, err
			}
		}
		if len(folder.rows) > 0 {
			out = append(out, folder)
		}
	}
	return out, nil
}

// identify reads who each listed message is, how large and from when.
func (t *mailBackCopyTree) identify(ctx context.Context, folders []mailBackFolder, present *mailBackPresent) error {
	noted := map[uint64]bool{}
	for i := range folders {
		for k := range folders[i].rows {
			row := &folders[i].rows[k]
			if err := ctx.Err(); err != nil {
				return err
			}
			present.step()
			file, info, err := t.openMessage(folders[i].dir, *row)
			if err != nil {
				return err
			}
			header, err := readMailBackHeader(file)
			file.Close()
			if err != nil {
				return err
			}
			row.size, row.at = info.Size(), info.ModTime().Unix()
			present.want(row, header, !noted[row.inode])
			noted[row.inode] = true
		}
	}
	return nil
}

// readContents reads the listed messages their content decides; undecided
// says that there are such.
func (t *mailBackCopyTree) readContents(ctx context.Context, j *mailBackJob, folders []mailBackFolder, present *mailBackPresent) (undecided bool, err error) {
	var rows []*mailBackRow
	var dirs []string
	for i := range folders {
		for k := range folders[i].rows {
			if row := &folders[i].rows[k]; row.content || present.twice(row.id) {
				rows, dirs = append(rows, row), append(dirs, folders[i].dir)
			}
		}
	}
	if len(rows) == 0 {
		return false, nil
	}
	j.set(func() { j.total += len(rows) + len(present.names) })
	for i, row := range rows {
		if err := ctx.Err(); err != nil {
			return true, err
		}
		present.step()
		file, _, err := t.openMessage(dirs[i], *row)
		if err != nil {
			return true, err
		}
		row.content = true
		row.who, err = present.content(file)
		file.Close()
		if err != nil {
			return true, err
		}
		present.sizes[row.size] = struct{}{}
	}
	return true, nil
}

// mailBackHeaders reads the headers of one page.
func mailBackHeaders(j *mailBackJob, accountID int, copied, folder string, rows []mailBackRow) ([][]byte, error) {
	domainID := j.domainID
	nights, err := j.openCopies()
	if err != nil {
		return nil, err
	}
	if nights == nil {
		return nil, errMailBackCopyGone
	}
	defer nights.close()
	tree, err := nights.openCopy(mailNightAccountDir(domainID, accountID), copied)
	if err != nil {
		return nil, err
	}
	defer tree.close()
	headers := make([][]byte, len(rows))
	for i, row := range rows {
		file, _, err := tree.openMessage(folder, row)
		if err != nil {
			return nil, tree.whole(err)
		}
		headers[i], err = readMailBackHeader(file)
		file.Close()
		if err != nil {
			return nil, err
		}
	}
	return headers, nil
}

// ----- bringing back -----

// mailBackMargin keeps a mailbox below its limit, so new mail is still
// accepted afterwards: a twentieth of the limit, 50 MB at the most.
func mailBackMargin(limit int64) int64 { return min(limit/20, mailCopyMarginMin) }

// mailBackBatch is what the mail store takes in one step.
type mailBackBatch struct {
	name        string
	rows        int
	bytes       int64
	makeFolders bool
}

func putMailBack(ctx context.Context, j *mailBackJob, part *mailBackPart, chosen []mailBackChosen) (failed error) {
	store, err := mailStoreReturnerFor()
	if err != nil {
		return err
	}
	// The mail goes into the mailbox that was compared and into no other: one
	// that was deleted and made again under the same address is another
	// person's. The Panel deletes no mailbox while this runs; this holds also
	// when one goes by another way. Looked at before every batch.
	same := func() error {
		if now, err := store.mark(part.address); err != nil || now != part.mark {
			return errors.Join(err, errMailBackOtherBox)
		}
		return nil
	}
	if err := same(); err != nil {
		return err
	}
	// What came into the mailbox since the comparison is not doubled, nor is
	// one file chosen in two folders.
	if err := store.look(ctx, part.address, part.present, part.present.need()); err != nil {
		return err
	}
	taken := map[uint64]bool{}
	var needed int64
	rows := make([]mailBackChosen, 0, len(chosen))
	for _, one := range chosen {
		if taken[one.row.inode] || part.present.holds(one.row) {
			continue
		}
		taken[one.row.inode] = true
		needed += one.row.size
		rows = append(rows, one)
	}
	j.set(func() { part.skipped, part.needed = len(chosen)-len(rows), needed; j.done += len(chosen) - len(rows) })
	if len(rows) == 0 {
		return nil
	}
	nights, err := j.openCopies()
	if err != nil {
		return err
	}
	if nights == nil {
		return errMailBackCopyGone
	}
	defer nights.close()
	room := func(bytes int64) error {
		used, limit, err := store.usage(ctx, part.address)
		if err != nil {
			return mailNightFail(transport.MailBackCodeStoreFailed, boundedNativeDetail(err.Error()))
		}
		if limit <= 0 {
			return nil
		}
		left := max(limit-mailBackMargin(limit)-used, 0)
		if bytes <= left {
			return nil
		}
		j.set(func() { part.room = left })
		return mailNightFail(transport.MailBackCodeMailboxFull, "the chosen messages do not fit below the mailbox's size limit")
	}
	if err := errors.Join(nights.floorFor(0), room(needed)); err != nil {
		return err
	}
	tree, err := nights.openCopy(mailNightAccountDir(j.domainID, part.accountID), part.copy.name)
	if err != nil {
		return err
	}
	defer tree.close()
	trees, err := openMailBackTrees()
	if err != nil {
		return err
	}
	defer trees.close()
	trees.sweep()
	defer func() {
		if err := trees.root.RemoveAll(j.id); err != nil {
			log.Printf("mail back: the second names are left until the next look: %v", err)
		}
	}()
	// All second names are made first: what is deleted of the copies
	// afterwards takes nothing from this job.
	batches, err := trees.fill(ctx, j.id, tree, rows, func(folder string) bool { return folder != "" && !store.hasFolder(part.address, folder) })
	if err != nil {
		return err
	}
	given := 0
	for _, batch := range batches {
		if failed = ctx.Err(); failed != nil {
			break
		}
		if failed = same(); failed != nil {
			break
		}
		if failed = errors.Join(nights.floorFor(batch.bytes), room(batch.bytes)); failed != nil {
			break
		}
		// A stop waits for the messages being taken at that moment.
		step, done := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Minute)
		failed = store.putBack(step, part.address, filepath.Join(trees.path, j.id, batch.name), batch.makeFolders)
		done()
		if failed != nil {
			break
		}
		given += batch.rows
		if part.mark == "" { // the mailbox had no folder yet; now it has one
			part.mark, _ = store.mark(part.address)
		}
		j.set(func() { j.done += batch.rows })
		_ = trees.root.RemoveAll(path.Join(j.id, batch.name))
	}
	// What is back is read from the mailbox, not from the mail store's word.
	last, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer done()
	if err := same(); err != nil {
		// What another mailbox holds says nothing about this return.
		j.set(func() { part.restored = given })
		return err
	}
	if err := store.look(last, part.address, part.present, part.present.need()); err != nil {
		return errors.Join(failed, err)
	}
	back := 0
	for _, one := range rows {
		if part.present.holds(one.row) {
			back++
		}
	}
	j.set(func() { part.restored = back })
	if failed == nil && back < len(rows) {
		failed = mailNightFail(transport.MailBackCodeStoreFailed, fmt.Sprintf("the mail store took %d of %d messages without an error", back, len(rows)))
	}
	return failed
}

// floorFor: the disk keeps its floor also when bytes more are written. On
// one disk a message that comes back takes no second room, but that is the
// mail store's choice and not relied on.
func (n *mailNights) floorFor(bytes int64) error {
	if short := n.short(); short != nil {
		return short
	}
	if free, err := mailNightFreeBytes(n.dir); err == nil && free-bytes < transport.MailNightDiskFloorBytes {
		return mailNightFail(transport.MailNightCodeDiskLow, "less than 2 GB would be free on the disk that keeps the mail")
	}
	return nil
}

type mailBackTrees struct {
	root *os.Root
	path string
}

func (t *mailBackTrees) close() { t.root.Close() }

func openMailBackTrees() (*mailBackTrees, error) {
	rootPath, err := managedMailRootPath()
	if err != nil {
		return nil, err
	}
	mailRoot, err := openManagedMailRoot()
	if err != nil {
		return nil, mailNightFolderFailure(err, "the mail folder")
	}
	defer unix.Close(mailRoot)
	if err := unix.Mkdirat(mailRoot, mailBackFolderName, 0o700); err != nil && !errors.Is(err, unix.EEXIST) {
		return nil, mailNightEntryFailure(err, mailBackFolderName)
	}
	fd, err := openMailDirectoryAt(mailRoot, mailBackFolderName)
	if err != nil {
		return nil, mailNightFolderFailure(err, "the folder for mail being brought back")
	}
	defer unix.Close(fd)
	// The mail account passes through it and can list or write nothing in it.
	owner, _ := quarantineOwnerIDs()
	_, group := mailNightOwner()
	if err := errors.Join(unix.Fchown(fd, owner, int(group)), unix.Fchmod(fd, 0o710)); err != nil {
		return nil, fmt.Errorf("close the folder for mail being brought back to others: %w", err)
	}
	root, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return nil, fmt.Errorf("open the folder for mail being brought back: %w", err)
	}
	return &mailBackTrees{root: root, path: filepath.Join(rootPath, mailBackFolderName)}, nil
}

// sweep removes what jobs that are gone left.
func (t *mailBackTrees) sweep() {
	top, err := t.root.Open(".")
	if err != nil {
		return
	}
	entries, _ := top.ReadDir(-1)
	top.Close()
	for _, entry := range entries {
		mailBackBook.Lock()
		job := mailBackBook.jobs[entry.Name()]
		mailBackBook.Unlock()
		if job != nil {
			job.mu.Lock()
			live := job.state == transport.MailBackPutting
			job.mu.Unlock()
			if live {
				continue
			}
		}
		if err := t.root.RemoveAll(entry.Name()); err != nil {
			log.Printf("mail back: %q was not removed: %v", entry.Name(), err)
		}
	}
}

// sweepMailBack is sweep without a job of its own, when the folder is there.
func sweepMailBack() {
	rootPath, err := managedMailRootPath()
	if err != nil {
		return
	}
	if info, err := os.Lstat(filepath.Join(rootPath, mailBackFolderName)); err != nil || !info.IsDir() {
		return
	}
	if trees, err := openMailBackTrees(); err == nil {
		defer trees.close()
		trees.sweep()
	}
}

// fill gives every chosen message a second name in the job's own trees.
func (t *mailBackTrees) fill(ctx context.Context, jobID string, copied *mailBackCopyTree, rows []mailBackChosen, isNew func(folder string) bool) ([]mailBackBatch, error) {
	uid, gid := mailNightOwner()
	if err := t.root.Mkdir(jobID, 0o700); err != nil {
		return nil, mailNightRootFailure(err)
	}
	var (
		batches []mailBackBatch
		open    *mailBackBatch
		folder  string
		first   = true
		makeIt  bool
		dirs    []string
		from    = map[bool]*os.File{}
		into    = map[bool]*os.File{}
	)
	shut := func(files map[bool]*os.File) {
		for key, file := range files {
			file.Close()
			delete(files, key)
		}
	}
	defer shut(from)
	defer shut(into)
	folderInto := func() error {
		shut(into)
		base := path.Join(jobID, open.name, folder)
		if folder != "" {
			if err := t.root.Mkdir(base, 0o700); err != nil {
				return err
			}
			dirs = append(dirs, base)
		}
		for _, sub := range []string{"cur", "new", "tmp"} {
			dir := path.Join(base, sub)
			if err := t.root.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			dirs = append(dirs, dir)
			if sub == "tmp" {
				continue
			}
			file, err := t.root.Open(dir)
			if err != nil {
				return err
			}
			into[sub == "new"] = file
		}
		// The names of the mailbox's own flags, which the messages' names
		// only number.
		keywords, err := copied.mail.ReadFile(path.Join(".", folder, mailStoreKeywordsFile))
		if err != nil {
			return nil //nolint:nilerr // no such file: no own flags
		}
		return t.root.WriteFile(path.Join(base, mailStoreKeywordsFile), keywords, 0o600)
	}
	for _, one := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		changed := first || one.folder != folder
		if changed {
			first, folder, makeIt = false, one.folder, isNew(one.folder)
			shut(from)
		}
		if open == nil || open.makeFolders != makeIt || open.rows >= mailBackBatchMessages || open.bytes+one.row.size > mailBackBatchBytes && open.rows > 0 {
			batches = append(batches, mailBackBatch{name: fmt.Sprintf("b%06d", len(batches)+1), makeFolders: makeIt})
			open = &batches[len(batches)-1]
			dir := path.Join(jobID, open.name)
			if err := t.root.Mkdir(dir, 0o700); err != nil {
				return nil, mailNightRootFailure(err)
			}
			dirs = append(dirs, dir)
			if folder != "" { // the tree's own top is the inbox
				for _, sub := range []string{"cur", "new", "tmp"} {
					if err := t.root.Mkdir(path.Join(dir, sub), 0o700); err != nil {
						return nil, mailNightRootFailure(err)
					}
					dirs = append(dirs, path.Join(dir, sub))
				}
			}
			changed = true
		}
		if changed {
			if err := folderInto(); err != nil {
				return nil, mailNightRootFailure(err)
			}
		}
		source := from[one.row.fresh]
		if source == nil {
			var err error
			if source, err = copied.mail.Open(path.Join(".", folder, mailBackSub(one.row.fresh))); err != nil {
				return nil, copied.whole(err)
			}
			from[one.row.fresh] = source
		}
		if err := secondMailName(ctx, int(source.Fd()), int(into[one.row.fresh].Fd()), one.row.name, uid, gid); err != nil {
			return nil, copied.whole(err)
		}
		open.rows++
		open.bytes += one.row.size
	}
	shut(into)
	// Only now, and only its own folders, the mail account may enter.
	for i := len(dirs) - 1; i >= 0; i-- {
		if keywords := path.Join(dirs[i], mailStoreKeywordsFile); path.Base(dirs[i]) != "cur" {
			if err := t.root.Lchown(keywords, int(uid), int(gid)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
		if err := t.root.Lchown(dirs[i], int(uid), int(gid)); err != nil {
			return nil, err
		}
	}
	owner, _ := quarantineOwnerIDs()
	if err := errors.Join(t.root.Lchown(jobID, owner, int(gid)), t.root.Chmod(jobID, 0o710)); err != nil {
		return nil, err
	}
	return batches, nil
}

// secondMailName gives a message of the copy a second name; the copy's own
// name stays. A message the mailbox had marked as deleted comes back without
// that mark, or the next tidying up would take it away again.
func secondMailName(ctx context.Context, from, into int, name string, uid, gid uint32) error {
	target := name
	if base, flags, marked := strings.Cut(name, ":2,"); marked {
		target = base + ":2," + strings.ReplaceAll(flags, "T", "")
	}
	err := unix.Linkat(from, name, into, target, 0)
	if !errors.Is(err, unix.EMLINK) {
		return err
	}
	// The file can take no further name: it is really copied.
	copier := &maildirNight{ctx: ctx, uid: uid, gid: gid, seen: map[[2]uint64]struct{}{}}
	if err := copier.copyFile(from, into, "", name, mailNightCopiedLimit, false); err != nil {
		return err
	}
	return unix.Renameat(into, name, into, target)
}
