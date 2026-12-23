package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// What the remote copies read and write on this server: the finished nightly
// copy that is sent, and the folder a copy is fetched into.
//
// Uzak kopyanın bu sunucuda okuduğu gecelik kopya ve getirilen kopyanın
// konduğu klasör.

// mailFetchedFolder holds, below the mail root, one folder for each job that
// brings mail back from the remote place. Only root can enter it. A fetched
// copy has the shape of a nightly one, so mail_back_linux.go compares it and
// brings its messages back by the same path and with the same checks.
const mailFetchedFolder = ".celikpanel-mail-fetched"

// mailFetchedThere is a file beside a fetched copy's mail: the names of the
// messages that were not fetched because the mailbox has them. Such a message
// stands for itself only, as when the whole copy is here (mail_back_match.go).
const mailFetchedThere = "there"

// openCopies opens the folder a job of "Bring mail back" reads its copies in.
func (j *mailBackJob) openCopies() (*mailNights, error) {
	if j.fetched {
		return openMailCopies(false, mailFetchedFolder, j.id)
	}
	return openMailNights(false)
}

// notFetched notes the messages the fetched copy does not carry because the
// mailbox had them.
func (n *mailNights) notFetched(copied string, present *mailBackPresent) error {
	file, err := n.root.Open(path.Join(copied, mailFetchedThere))
	if err != nil {
		return err
	}
	defer file.Close()
	names := bufio.NewScanner(file)
	for names.Scan() {
		present.hasFile(names.Text(), 0)
	}
	return names.Err()
}

// sendMailCopy sends the newest finished copy; again: the store has it already.
func sendMailCopy(ctx context.Context, engine mailBackupEngine, run mailEngineRun, req *transport.MailEngineRunRequest, stored []transport.MailEngineCopy) (sent transport.MailEngineCopy, again bool, err error) {
	none := transport.MailEngineCopy{}
	noCopy := mailNightFail(transport.MailEngineCodeNoCopy, "the mailbox has no finished copy on this server yet")
	nights, err := openMailNights(false)
	if err != nil {
		return none, false, err
	}
	if nights == nil {
		return none, false, noCopy
	}
	defer nights.close()
	dir := mailNightAccountDir(req.DomainID, req.Mailbox.AccountID)
	newest, found, err := nights.pick(dir, req.Mailbox, mailNightClock().Add(24*time.Hour))
	if err != nil {
		return none, false, err
	}
	if !found {
		return none, false, noCopy
	}
	tree, err := nights.openCopy(dir, newest.name)
	if err != nil {
		return none, false, err
	}
	defer tree.close()
	files, err := countMailCopyFiles(ctx, nights, path.Join(dir, newest.name))
	if err != nil {
		return none, false, tree.whole(err)
	}
	// An answer that was lost after the copy was stored: it is there.
	for _, one := range stored {
		if one.At == newest.at.UTC().Format(time.RFC3339) && one.Kind == newest.kind && one.Files == files {
			return one, true, nil
		}
	}
	rootPath, err := managedMailRootPath()
	if err != nil {
		return none, false, err
	}
	sent, err = engine.sendCopy(ctx, run, filepath.Join(rootPath, mailNightsFolder, dir, newest.name), newest.at, newest.kind)
	if ctx.Err() != nil {
		return none, false, ctx.Err()
	}
	// The copy must have been there, whole, until the end.
	if tree.whole(nil) != nil {
		return none, false, mailNightFail(transport.MailEngineCodeCopyChanged, "the nightly copy was deleted while it was being sent")
	}
	if err != nil {
		return none, false, err
	}
	if sent.Files != files {
		return none, false, mailNightFail(transport.MailEngineCodeCopyChanged, fmt.Sprintf("the nightly copy has %d files, but %d were sent", files, sent.Files))
	}
	return sent, false, nil
}

func countMailCopyFiles(ctx context.Context, nights *mailNights, dir string) (int, error) {
	files := 0
	err := fs.WalkDir(nights.root.FS(), dir, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			if files++; files%1024 == 0 {
				err = ctx.Err()
			}
		}
		return err
	})
	return files, err
}

// mailEngineFreeBytes is the space left where the engine keeps its lists (a
// seam for tests).
var mailEngineFreeBytes = func(dir string) (int64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(dir, &stat); err != nil {
		return 0, err
	}
	return int64(stat.Bavail) * int64(stat.Bsize), nil
}

// markMailCopiesHere marks the stored copies of nights this server has. Such a
// copy was sent from here, also when the run was cut off before that was
// written down, or the Panel's records went back to an earlier state: another
// machine makes its nights at other moments. One it has in common with this
// server, from before it was cloned, is the same copy.
func markMailCopiesHere(copies []transport.MailEngineCopy, req *transport.MailEngineRunRequest) error {
	nights, err := openMailNights(false)
	if err != nil || nights == nil {
		return err
	}
	defer nights.close()
	here, err := nights.copiesOf(mailNightAccountDir(req.DomainID, req.Mailbox.AccountID), req.Mailbox)
	if err != nil {
		return err
	}
	for i := range copies {
		copies[i].Here = slices.ContainsFunc(here, func(night mailNightCopy) bool {
			return night.kind == copies[i].Kind && night.at.UTC().Format(time.RFC3339) == copies[i].At
		})
	}
	return nil
}

// mailEngineCopyIsOf: the copy's own record is this mailbox's, by the same rule
// as for the copies on this server.
func mailEngineCopyIsOf(ctx context.Context, engine mailBackupEngine, run mailEngineRun, copy string, box transport.MailBackMailbox) error {
	raw, err := engine.readCopyFile(ctx, run, copy, "/"+mailNightAccountFile, mailNightAccountLimit)
	if err != nil {
		return err
	}
	var account struct {
		Address   string `json:"address"`
		CreatedAt string `json:"created_at"`
	}
	if json.Unmarshal(raw, &account) != nil || !(mailBackCopyFact{address: account.Address, created: account.CreatedAt}).isOf(box) {
		return mailNightFail(transport.MailEngineCodeOtherMailbox, "the copies in this store were made of another mailbox; nothing was added and nothing was read from them")
	}
	return nil
}

// ----- fetching -----

const (
	// mailFetchNamed: up to so many missing messages are named one by one;
	// above that their whole folders are fetched.
	mailFetchNamed = 500
	mailFetchIdle  = 30 * time.Minute
	// mailFetchNamesMost bounds the names read of one copy: some 600,000
	// messages.
	mailFetchNamesMost = 64 << 20
	// mailFetchSpare stays free above the floor of the disk: below the floor
	// the oldest nights of all mailboxes go, and a fetch never costs a night.
	mailFetchSpare = 1 << 30
)

var mailFetchLive = struct {
	sync.Mutex
	jobs map[string]time.Time // the job, and when its last fetch ended (zero: now)
}{jobs: map[string]time.Time{}}

// sweepMailFetched removes the fetched copies of jobs that are gone.
func sweepMailFetched() {
	all, err := openMailCopies(false, mailFetchedFolder)
	if err != nil || all == nil {
		return
	}
	defer all.close()
	entries, err := all.entries(".")
	if err != nil {
		return
	}
	for _, entry := range entries {
		mailBackBook.Lock()
		mailBackForget()
		live := mailBackBook.jobs[entry.Name()] != nil && !func() bool {
			job := mailBackBook.jobs[entry.Name()]
			job.mu.Lock()
			defer job.mu.Unlock()
			return job.ended()
		}()
		mailBackBook.Unlock()
		mailFetchLive.Lock()
		if at, known := mailFetchLive.jobs[entry.Name()]; known {
			if at.IsZero() || time.Since(at) < mailFetchIdle {
				live = true
			} else {
				delete(mailFetchLive.jobs, entry.Name())
			}
		}
		mailFetchLive.Unlock()
		if live {
			continue
		}
		if err := all.root.RemoveAll(entry.Name()); err != nil {
			log.Printf("mail back: the fetched copy %q was not removed: %v", entry.Name(), err)
		}
	}
}

// fetchMailCopy brings what the mailbox lacks of one copy into the job's
// folder, as a copy that slice 2's path opens. The engine writes into it from
// its box; everything it wrote is looked at again before the copy gets its
// name: only ordinary files and folders, given to this server's mail account.
func fetchMailCopy(ctx context.Context, engine mailBackupEngine, run mailEngineRun, req *transport.MailEngineRunRequest) error {
	store, err := mailStoreReturnerFor()
	if err != nil {
		return err
	}
	mailFetchLive.Lock()
	mailFetchLive.jobs[req.BackJob] = time.Time{}
	mailFetchLive.Unlock()
	defer func() {
		mailFetchLive.Lock()
		mailFetchLive.jobs[req.BackJob] = time.Now()
		mailFetchLive.Unlock()
	}()
	sweepMailFetched()
	if err := mailEngineCopyIsOf(ctx, engine, run, req.Copy, req.Mailbox); err != nil {
		return err
	}
	present := newMailBackPresent(func(int64) error { return nil })
	if err := store.look(ctx, req.Mailbox.Address, present, 0); err != nil {
		return err
	}
	paths := []string{"/" + mailNightAccountFile, "/" + mailNightManifestFile}
	folders := map[string]int64{}
	wanted := map[string]int64{}
	var there strings.Builder
	var bytes, needed int64
	names, beside := 0, int64(0)
	err = engine.listCopyFiles(ctx, run, req.Copy, func(entry mailEngineEntry) error {
		dir, name := path.Split(entry.path)
		sub := path.Base(dir)
		mail := strings.HasPrefix(dir, "/mail/")
		if side := entry.path == "/"+mailNightAccountFile || entry.path == "/"+mailNightManifestFile || mail && name == mailStoreKeywordsFile; side {
			if entry.size < 0 || entry.size > mailNightAccountLimit {
				return mailNightFail(transport.MailEngineCodeFailed, "a small file beside the messages of the copy is larger than it can be")
			}
			beside += entry.size
		}
		if !mail || name != mailStoreKeywordsFile && sub != "new" && sub != "cur" {
			return nil
		}
		// What lies at the place is somebody else's to change: what is
		// remembered of it has a bound of its own.
		if names += len(entry.path); names > mailFetchNamesMost || entry.size < 0 {
			return mailNightFail(transport.MailNightCodeTooMany, "the copy holds more messages than one mailbox may")
		}
		if name == mailStoreKeywordsFile {
			paths = append(paths, entry.path)
			return nil
		}
		folders[dir] += entry.size
		base, _, _ := strings.Cut(name, ":")
		if present.hasFile(base, 0) { // an inode of the copy says nothing here
			there.WriteString(base + "\n")
			return nil
		}
		wanted[entry.path] = entry.size
		needed += entry.size
		return nil
	})
	if err != nil {
		return err
	}
	// A copy that holds more than the mailbox may was not made of it as it is
	// now; it would only fill the disk everybody shares.
	if _, limit, err := store.usage(ctx, req.Mailbox.Address); err != nil {
		return mailNightFail(transport.MailBackCodeStoreFailed, boundedNativeDetail(err.Error()))
	} else if limit > 0 && needed > limit {
		return mailNightFail(transport.MailBackCodeMailboxFull, "what is missing is more than the mailbox may hold")
	}
	bytes = needed + beside
	if len(wanted) <= mailFetchNamed {
		for name := range wanted {
			paths = append(paths, name)
		}
	} else {
		bytes = beside
		for name := range wanted {
			dir, _ := path.Split(name)
			if size, once := folders[dir]; once {
				delete(folders, dir)
				paths = append(paths, strings.TrimSuffix(dir, "/"))
				bytes += size
			}
		}
	}
	fetched, err := openMailCopies(true, mailFetchedFolder, req.BackJob)
	if err != nil {
		return err
	}
	defer fetched.close()
	if err := mailFetchRoom(fetched, bytes+mailFetchSpare); err != nil {
		return err
	}
	at, err := time.Parse(time.RFC3339, req.At)
	if err != nil {
		return err
	}
	dir := mailNightAccountDir(req.DomainID, req.Mailbox.AccountID)
	name := mailNightName(1, at.UTC(), req.Kind)
	work := path.Join(dir, mailNightWorkPrefix+name)
	if err := errors.Join(fetched.root.RemoveAll(path.Join(dir, name)), fetched.root.RemoveAll(work), fetched.root.MkdirAll(path.Join(work, "mail"), 0o700)); err != nil {
		return mailNightRootFailure(err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = fetched.root.RemoveAll(work)
		}
	}()
	rootPath, err := managedMailRootPath()
	if err != nil {
		return err
	}
	// The store says how large a message is; the disk is watched all the same.
	watched, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	go func() {
		for {
			select {
			case <-watched.Done():
				return
			case <-time.After(2 * time.Second):
				if short := mailFetchRoom(fetched, mailFetchSpare/2); short != nil {
					stop(short)
				}
			}
		}
	}()
	err = engine.fetchCopyFiles(watched, run, req.Copy, paths, filepath.Join(rootPath, mailFetchedFolder, req.BackJob, work))
	if cause := context.Cause(watched); cause != nil {
		return cause
	}
	if err != nil {
		return err
	}
	if err := settleFetchedMail(ctx, fetched, work, wanted); err != nil {
		return err
	}
	if err := fetched.root.WriteFile(path.Join(work, mailFetchedThere), []byte(there.String()), 0o600); err != nil {
		return mailNightRootFailure(err)
	}
	if err := fetched.root.Rename(work, path.Join(dir, name)); err != nil {
		return mailNightRootFailure(err)
	}
	keep = true
	return nil
}

func mailFetchRoom(fetched *mailNights, bytes int64) error {
	if err := fetched.floorFor(bytes); err != nil {
		return mailNightFail(transport.MailEngineCodeDisk, "a copy is fetched only while about 3 GB stay free on the disk that keeps the mail")
	}
	return nil
}

// settleFetchedMail takes out what is no ordinary file or folder, gives the
// messages to the mail account and says when one that was wanted is missing.
func settleFetchedMail(ctx context.Context, fetched *mailNights, work string, wanted map[string]int64) error {
	uid, gid := mailNightOwner()
	owner, group := quarantineOwnerIDs()
	found, looked := 0, 0
	err := fs.WalkDir(fetched.root.FS(), work, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if looked++; looked%256 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if entry.IsDir() {
			return errors.Join(fetched.root.Lchown(name, owner, group), fetched.root.Chmod(name, 0o700))
		}
		if !entry.Type().IsRegular() {
			return fetched.root.Remove(name)
		}
		file, err := fetched.root.OpenFile(name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return err
		}
		if size, asked := wanted[strings.TrimPrefix(name, work)]; asked && size == info.Size() {
			found++
		}
		return errors.Join(file.Chown(int(uid), int(gid)), file.Chmod(0o600))
	})
	if err != nil {
		return mailNightRootFailure(err)
	}
	if found < len(wanted) {
		return mailNightFail(transport.MailEngineCodeFailed, fmt.Sprintf("%d of %d missing messages came from the remote place", found, len(wanted)))
	}
	return nil
}
