//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// backTestStore is the mail store's half with its own files; only what the
// program itself would do is played: the size, and taking the messages.
type backTestStore struct {
	dovecot24Returner
	t           *testing.T
	box         string
	used, limit int64
	before      func()                 // before each look
	put         func(number int) error // instead of an ordinary end of a batch
	batches     *[]string              // the folders each batch was asked to make
}

func (s backTestStore) usage(context.Context, string) (int64, int64, error) {
	return s.used, s.limit, nil
}

func (s backTestStore) look(ctx context.Context, address string, present *mailBackPresent, need uint8) error {
	if s.before != nil {
		s.before()
	}
	return s.dovecot24Returner.look(ctx, address, present, need)
}

func (s backTestStore) putBack(_ context.Context, _, tree string, makeFolders bool) error {
	*s.batches = append(*s.batches, fmt.Sprint(makeFolders))
	for _, name := range nightFiles(s.t, tree) {
		if filepath.Base(name) == "dovecot-keywords" {
			continue
		}
		into := filepath.Join(s.box, filepath.Dir(name))
		if err := os.MkdirAll(into, 0o700); err != nil {
			s.t.Fatal(err)
		}
		if err := os.Link(filepath.Join(tree, name), filepath.Join(s.box, name)); err != nil {
			s.t.Fatal(err)
		}
	}
	if s.put != nil {
		return s.put(len(*s.batches))
	}
	return nil
}

func configureBackTest(t *testing.T) (root, box string, store *backTestStore) {
	t.Helper()
	root, box = configureNightTest(t)
	store = &backTestStore{t: t, box: box, batches: &[]string{}}
	savedStore, savedBatch, savedRows, savedEntries, savedLooks := mailStoreReturnerFor, mailBackBatchMessages, mailBackRowsMost, mailBackEntriesMost, mailBackLooksMost
	mailStoreReturnerFor = func() (mailStoreReturner, error) { return *store, nil }
	t.Cleanup(func() {
		mailStoreReturnerFor, mailBackBatchMessages, mailBackRowsMost, mailBackEntriesMost, mailBackLooksMost = savedStore, savedBatch, savedRows, savedEntries, savedLooks
		mailBackBook.Lock()
		clear(mailBackBook.jobs)
		mailBackBook.Unlock()
		mailBackShares.Clear()
		clear(mailBackStarted)
	})
	return root, box, store
}

func backMail(id, subject string) string {
	return "From: Someone <someone@example.test>\nDate: Tue, 22 Dec 2026 10:00:00 +0300\nSubject: " + subject + "\nMessage-ID: <" + id + "@example.test>\n\ntext of " + id + "\n"
}

var backTestJobs int

func backLook(t *testing.T, domainID int, mailboxes ...transport.MailBackMailbox) string {
	t.Helper()
	id, answer := backLookAs(t, domainID, domainID, domainID, mailboxes...)
	if !answer.Accepted {
		t.Fatalf("look: %+v", answer)
	}
	return id
}

func backLookAs(t *testing.T, customer, person, domainID int, mailboxes ...transport.MailBackMailbox) (string, transport.MailBackAnswer) {
	t.Helper()
	backTestJobs++
	id := fmt.Sprintf("%032x", backTestJobs)
	var answer transport.MailBackAnswer
	if err := (&Agent{}).MailBackLookV1(&transport.MailBackLookRequest{ExpectedBuildCommit: buildCommit, JobID: id, DomainID: domainID,
		Customer: customer, Person: person, Mailboxes: mailboxes, Until: time.Now().Add(time.Hour).Format(time.RFC3339)}, &answer); err != nil {
		t.Fatal(err)
	}
	return id, answer
}

func backStatus(t *testing.T, domainID int, id string) transport.MailBackStatusResponse {
	t.Helper()
	for range 500 {
		var status transport.MailBackStatusResponse
		if err := (&Agent{}).MailBackStatusV1(&transport.MailBackStatusRequest{DomainID: domainID, JobID: id}, &status); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains([]string{transport.MailBackWaiting, transport.MailBackComparing, transport.MailBackPutting}, status.State) {
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the job did not end")
	return transport.MailBackStatusResponse{}
}

func backPut(t *testing.T, id string, choices ...transport.MailBackChoice) transport.MailBackAnswer {
	t.Helper()
	var answer transport.MailBackAnswer
	if err := (&Agent{}).MailBackPutV1(&transport.MailBackPutRequest{ExpectedBuildCommit: buildCommit, DomainID: 7, JobID: id, Choices: choices}, &answer); err != nil {
		t.Fatal(err)
	}
	return answer
}

var backBox = transport.MailBackMailbox{AccountID: 31, Address: nightTestAddress}

// backMissing looks once and answers the folders with their counts.
func backMissing(t *testing.T) (string, transport.MailBackPart) {
	t.Helper()
	id := backLook(t, 7, backBox)
	status := backStatus(t, 7, id)
	if status.State != transport.MailBackReady || len(status.Parts) != 1 || status.Parts[0].Code != "" {
		t.Fatalf("look: %+v", status)
	}
	return id, status.Parts[0]
}

func backEverything(part transport.MailBackPart) (choices []transport.MailBackChoice) {
	for i := range part.Folders {
		choices = append(choices, transport.MailBackChoice{Folder: i, All: true})
	}
	return choices
}

func backSubjects(t *testing.T, id string, folder int) (subjects []string) {
	t.Helper()
	var page transport.MailBackMessagesResponse
	if err := (&Agent{}).MailBackMessagesV1(&transport.MailBackMessagesRequest{DomainID: 7, JobID: id, Folder: folder, Limit: 100}, &page); err != nil || page.Code != "" {
		t.Fatalf("messages: %+v %v", page, err)
	}
	for _, one := range page.Messages {
		subjects = append(subjects, one.Subject)
	}
	return subjects
}

func mustDo(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestOnlyWhatIsMissingComesBackAndNeverTwice(t *testing.T) {
	root, box, _ := configureBackTest(t)
	for name, text := range map[string]string{
		"cur/1.stays:2,S": backMail("stays", "stays"), "cur/2.read:2,": backMail("read", "read meanwhile"), "cur/3.moved:2,S": backMail("moved", "moved"),
		"cur/4.gone:2,ST": backMail("gone", "gone"), "new/5.unseen": backMail("unseen", "unseen"), "cur/6.known:2,S": backMail("known", "known by its id"),
		"cur/7.plain:2,S": "Subject: no id, still there\n\nsame text\n", "cur/8.plain:2,S": "Subject: no id, deleted\n\nsome text\n",
		".Projects/cur/9.deep:2,Sa": backMail("deep", "in a deleted folder"),
	} {
		nightMessage(t, box, name, text)
	}
	holdingTestFile(t, filepath.Join(box, ".Projects/dovecot-keywords"), "0 $Label\n")
	copied, _ := keptNight(t, root, 7, 31, 14)
	before := nightTreeSum(t, copied)

	mustDo(t, os.Rename(filepath.Join(box, "cur/2.read:2,"), filepath.Join(box, "cur/2.read:2,S")))
	mustDo(t, os.Rename(filepath.Join(box, "cur/3.moved:2,S"), filepath.Join(box, ".Sent/cur/33.other-name:2,S")))
	// The same Message-ID in another file, and the same text without one.
	mustDo(t, os.Remove(filepath.Join(box, "cur/6.known:2,S")))
	nightMessage(t, box, ".Sent/cur/66.again:2,S", "Received: again\n"+backMail("known", "known by its id"))
	mustDo(t, os.Remove(filepath.Join(box, "cur/7.plain:2,S")))
	nightMessage(t, box, ".Sent/cur/77.again:2,S", "Subject: no id, still there\n\nsame text\n")
	for _, gone := range []string{"cur/4.gone:2,ST", "new/5.unseen", "cur/8.plain:2,S"} {
		mustDo(t, os.Remove(filepath.Join(box, gone)))
	}
	mustDo(t, os.RemoveAll(filepath.Join(box, ".Projects")))
	there := nightFiles(t, box)

	id, part := backMissing(t)
	if want := []transport.MailBackFolder{{Name: "", Missing: 3}, {Name: "Projects", Missing: 1}}; !slices.Equal(part.Folders, want) || part.Missing != 4 {
		t.Fatalf("missing: %+v", part)
	}
	subjects := backSubjects(t, id, 0)
	if sorted := slices.Sorted(slices.Values(subjects)); !slices.Equal(sorted, []string{"gone", "no id, deleted", "unseen"}) {
		t.Fatalf("subjects: %q", subjects)
	}
	// One message, then one folder, then everything.
	if answer := backPut(t, id, transport.MailBackChoice{Rows: []int{slices.Index(subjects, "unseen")}}); !answer.Accepted || answer.Chosen != 1 {
		t.Fatalf("one message: %+v", answer)
	}
	if done := backStatus(t, 7, id); done.State != transport.MailBackDone || done.Parts[0].Restored != 1 {
		t.Fatalf("one message: %+v", done)
	}
	if _, err := os.Stat(filepath.Join(box, "new/5.unseen")); err != nil {
		t.Fatalf("an unseen message did not come back as unseen: %v", err)
	}
	id, part = backMissing(t)
	backPut(t, id, transport.MailBackChoice{Folder: 1, All: true})
	if done := backStatus(t, 7, id); done.Parts[0].Restored != 1 {
		t.Fatalf("a folder: %+v", done)
	}
	if _, err := os.Stat(filepath.Join(box, ".Projects/cur/9.deep:2,Sa")); err != nil {
		t.Fatalf("the folder did not come back: %v", err)
	}
	id, part = backMissing(t)
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.Parts[0].Restored != 2 || part.Missing != 2 {
		t.Fatalf("the rest: %+v", done)
	}
	// A message that was marked as deleted comes back without the mark.
	if _, err := os.Stat(filepath.Join(box, "cur/4.gone:2,S")); err != nil {
		t.Fatalf("the mark was kept: %v", err)
	}
	if _, part = backMissing(t); part.Missing != 0 || len(part.Folders) != 0 {
		t.Fatalf("a second time something was missing: %+v", part)
	}
	for _, name := range there {
		if _, err := os.Stat(filepath.Join(box, name)); err != nil {
			t.Errorf("%s was in the mailbox and is not: %v", name, err)
		}
	}
	if now := nightFiles(t, box); len(now) != len(there)+4 {
		t.Errorf("files: %d, want %d", len(now), len(there)+4)
	}
	if nightTreeSum(t, copied) != before {
		t.Error("the copy was changed")
	}
	if left, _ := os.ReadDir(filepath.Join(root, mailBackFolderName)); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// nightTreeSum tells whether a tree's names, sizes and file numbers changed.
func nightTreeSum(t *testing.T, dir string) string {
	t.Helper()
	var out strings.Builder
	for _, name := range nightFiles(t, dir) {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		mustDo(t, err)
		fmt.Fprintf(&out, "%s %x\n", name, raw)
	}
	return out.String()
}

func TestACopyOfAnotherAddressIsNeitherListedNorOpened(t *testing.T) {
	root, box, _ := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "somebody else's"))
	copied, _ := keptNight(t, root, 7, 31, 14)
	list := func(address string) []transport.MailBackCopy {
		var resp transport.MailBackCopiesResponse
		mustDo(t, (&Agent{}).MailBackCopiesV1(&transport.MailBackCopiesRequest{DomainID: 7, Mailboxes: []transport.MailBackMailbox{{AccountID: 31, Address: address}}}, &resp))
		return resp.Copies
	}
	if got := list(nightTestAddress); len(got) != 1 || got[0].Messages != 1 {
		t.Fatalf("own copy: %+v", got)
	}
	if got := list("new@example.test"); len(got) != 0 {
		t.Fatalf("a foreign copy was listed: %+v", got)
	}
	mustDo(t, os.MkdirAll(filepath.Join(root, "example.test/new/cur"), 0o700))
	id := backLook(t, 7, transport.MailBackMailbox{AccountID: 31, Address: "new@example.test"})
	if status := backStatus(t, 7, id); status.Parts[0].Code != transport.MailBackCodeNoCopy || status.Parts[0].Missing != 0 || len(status.Parts[0].Folders) != 0 {
		t.Fatalf("a foreign copy was opened: %+v", status)
	}
	// A copy whose record cannot be read is nobody's.
	clear(mailBackFacts.known)
	mustDo(t, os.WriteFile(filepath.Join(copied, mailNightAccountFile), []byte("{"), 0o600))
	if got := list(nightTestAddress); len(got) != 0 {
		t.Fatalf("a copy without a readable record was listed: %+v", got)
	}
}

func TestOneFileInTwoFoldersOfTheCopyComesBackOnce(t *testing.T) {
	root, box, _ := configureBackTest(t)
	nightMessage(t, box, "cur/1.moving:2,S", backMail("moving", "moved during the copy"))
	nightMessage(t, box, "cur/2.self:2,S", backMail("self", "sent to myself"))
	nightMessage(t, box, ".Sent/cur/3.self:2,S", backMail("self", "sent to myself"))
	copied, _ := keptNight(t, root, 7, 31, 14)
	// The move went by while the copy was being made: the copy has it twice.
	mustDo(t, os.Link(filepath.Join(copied, "mail/cur/1.moving:2,S"), filepath.Join(copied, "mail/.Sent/cur/4.moving:2,S")))
	for _, gone := range []string{"cur/1.moving:2,S", "cur/2.self:2,S", ".Sent/cur/3.self:2,S"} {
		mustDo(t, os.Remove(filepath.Join(box, gone)))
	}
	id, part := backMissing(t)
	if part.Missing != 3 || part.Folders[1].Missing != 2 {
		t.Fatalf("missing: %+v", part)
	}
	var page transport.MailBackMessagesResponse
	mustDo(t, (&Agent{}).MailBackMessagesV1(&transport.MailBackMessagesRequest{DomainID: 7, JobID: id, Folder: 1, Limit: 100}, &page))
	marked := 0
	for _, one := range page.Messages {
		if one.Same {
			marked++
		}
	}
	if marked != 1 {
		t.Fatalf("page: %+v", page)
	}
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.State != transport.MailBackDone || done.Parts[0].Restored != 3 || done.Parts[0].Skipped != 1 {
		t.Fatalf("done: %+v", done)
	}
	if files := nightFiles(t, box); len(files) != 3 {
		t.Fatalf("files: %q", files)
	}
	if _, part = backMissing(t); part.Missing != 0 {
		t.Fatalf("again: %+v", part)
	}
}

func TestAMailboxOrADiskWithoutRoomTakesNothing(t *testing.T) {
	root, box, store := configureBackTest(t)
	text := backMail("a", "a") + strings.Repeat("x", 5000)
	nightMessage(t, box, "cur/1.a:2,S", text)
	keptNight(t, root, 7, 31, 14)
	mustDo(t, os.Remove(filepath.Join(box, "cur/1.a:2,S")))
	try := func(code string) transport.MailBackStatusResponse {
		t.Helper()
		id, part := backMissing(t)
		backPut(t, id, backEverything(part)...)
		done := backStatus(t, 7, id)
		if done.State != transport.MailBackStopped || done.Code != code || done.Parts[0].Code != code || done.Class != transport.MailNightClassPrerequisite {
			t.Fatalf("done: %+v", done)
		}
		if files := nightFiles(t, box); len(files) != 0 || len(*store.batches) != 0 {
			t.Fatalf("the mail store was asked although there is no room: %q", files)
		}
		return done
	}
	store.used, store.limit = 93_000, 100_000
	if done := try(transport.MailBackCodeMailboxFull); done.Parts[0].RoomBytes != 2000 || done.Parts[0].NeededBytes != int64(len(text)) {
		t.Fatalf("room: %+v", done.Parts[0])
	}
	store.used, store.limit = 0, 0
	mailNightFreeBytes = func(*os.File) (int64, error) { return transport.MailNightDiskFloorBytes - 1, nil }
	try(transport.MailNightCodeDiskLow)
	mailNightFreeBytes = func(*os.File) (int64, error) { return transport.MailNightDiskFloorBytes + 100, nil }
	try(transport.MailNightCodeDiskLow)
}

func TestACopyDeletedDuringTheComparisonIsNotTakenForAnEmptyOne(t *testing.T) {
	root, box, store := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	copied, _ := keptNight(t, root, 7, 31, 14)
	mustDo(t, os.Remove(filepath.Join(box, "cur/1.a:2,S")))
	store.before = func() {
		nights, err := openMailNights(false)
		mustDo(t, err)
		defer nights.close()
		mustDo(t, nights.removeCopy("d7/m31", filepath.Base(copied)))
	}
	id := backLook(t, 7, backBox)
	if status := backStatus(t, 7, id); status.Parts[0].Code != transport.MailBackCodeCopyGone {
		t.Fatalf("status: %+v", status)
	}
	if _, err := os.Stat(copied); err == nil {
		t.Fatal("the copy is still there")
	}
}

func TestWhatCameMeanwhileIsNotDoubled(t *testing.T) {
	root, box, _ := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	nightMessage(t, box, "cur/2.b:2,S", backMail("b", "b"))
	keptNight(t, root, 7, 31, 14)
	mustDo(t, os.Remove(filepath.Join(box, "cur/1.a:2,S")))
	mustDo(t, os.Remove(filepath.Join(box, "cur/2.b:2,S")))
	id, part := backMissing(t)
	nightMessage(t, box, ".Sent/cur/9.a-again:2,S", backMail("a", "a"))
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.State != transport.MailBackDone || done.Parts[0].Restored != 1 || done.Parts[0].Skipped != 1 {
		t.Fatalf("done: %+v", done)
	}
	if files := nightFiles(t, box); len(files) != 2 {
		t.Fatalf("files: %q", files)
	}
}

func TestAStopAndAFailureKeepWhatIsBackAndTheNextPressBringsTheRest(t *testing.T) {
	root, box, store := configureBackTest(t)
	mailBackBatchMessages = 1
	for i := range 4 {
		nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), backMail(fmt.Sprint(i), "m"))
	}
	keptNight(t, root, 7, 31, 14)
	for i := range 4 {
		mustDo(t, os.Remove(filepath.Join(box, fmt.Sprintf("cur/%d.m:2,S", i))))
	}
	id, part := backMissing(t)
	store.put = func(int) error {
		var answer transport.MailBackAnswer
		mustDo(t, (&Agent{}).MailBackStopV1(&transport.MailBackStopRequest{ExpectedBuildCommit: buildCommit, DomainID: 7, JobID: id}, &answer))
		return nil
	}
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.Code != transport.MailBackCodePerson || done.Parts[0].Restored != 1 {
		t.Fatalf("stopped: %+v", done)
	}
	// The mail store takes one and then fails: what is back is counted in
	// the mailbox.
	id, part = backMissing(t)
	if part.Missing != 3 {
		t.Fatalf("after the stop: %+v", part)
	}
	store.put = func(int) error { return errors.New("broke off") }
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.State != transport.MailBackStopped || done.Parts[0].Restored != 1 || done.Parts[0].Code == "" {
		t.Fatalf("failed: %+v", done)
	}
	store.put = nil
	id, part = backMissing(t)
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.State != transport.MailBackDone || done.Parts[0].Restored != 2 {
		t.Fatalf("the rest: %+v", done)
	}
	if files := nightFiles(t, box); len(files) != 4 {
		t.Fatalf("files: %q", files)
	}
}

func TestAJobIsBoundedAndAnswersOnlyItsOwnDomain(t *testing.T) {
	root, box, _ := configureBackTest(t)
	for i := range 5 {
		nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), backMail(fmt.Sprint(i), "m"))
	}
	keptNight(t, root, 7, 31, 14)
	for i := range 5 {
		mustDo(t, os.Remove(filepath.Join(box, fmt.Sprintf("cur/%d.m:2,S", i))))
	}
	mailBackRowsMost = 3
	id, part := backMissing(t)
	if part.Missing != 3 || part.Unlisted != 2 {
		t.Fatalf("the list: %+v", part)
	}
	var status transport.MailBackStatusResponse
	mustDo(t, (&Agent{}).MailBackStatusV1(&transport.MailBackStatusRequest{DomainID: 8, JobID: id}, &status))
	var page transport.MailBackMessagesResponse
	mustDo(t, (&Agent{}).MailBackMessagesV1(&transport.MailBackMessagesRequest{DomainID: 8, JobID: id, Limit: 10}, &page))
	if status.Known || page.Code != transport.MailBackCodeGone || len(page.Messages) != 0 {
		t.Fatalf("another domain's job was answered: %+v %+v", status, page)
	}
	for _, wrong := range []transport.MailBackChoice{{Part: 1, All: true}, {Folder: 4, All: true}, {Rows: []int{99}}, {Rows: []int{-1}}, {}} {
		if answer := backPut(t, id, wrong); answer.Accepted || answer.Code != transport.MailNightCodeInvalid {
			t.Fatalf("%+v was accepted: %+v", wrong, answer)
		}
	}
	// A list nobody reads is dropped, and gives back what it remembered.
	mailBackBook.jobs[id].used = time.Now().Add(-mailBackIdle - time.Minute)
	if mailBackShare("all").Load() == 0 {
		t.Fatal("nothing was counted")
	}
	if answer := backPut(t, id, transport.MailBackChoice{All: true}); answer.Code != transport.MailBackCodeGone {
		t.Fatalf("a dropped list was used: %+v", answer)
	}
	if left := mailBackShare("all").Load(); left != 0 {
		t.Fatalf("remembered after the end: %d", left)
	}
	mailBackEntriesMost = 2
	id = backLook(t, 7, backBox)
	if status := backStatus(t, 7, id); status.State != transport.MailBackStopped || status.Code != transport.MailBackCodeBusy {
		t.Fatalf("beyond the bound: %+v", status)
	}
}

func TestANewComparisonEndsTheDomainsEarlierOne(t *testing.T) {
	root, box, store := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	keptNight(t, root, 7, 31, 14)
	entered, release := make(chan struct{}), make(chan struct{})
	first := true
	store.before = func() {
		if first {
			first = false
			close(entered)
			<-release
		}
	}
	earlier := backLook(t, 7, backBox)
	<-entered
	later := backLook(t, 7, backBox)
	close(release)
	if status := backStatus(t, 7, earlier); status.State != transport.MailBackStopped || status.Code != transport.MailBackCodePerson {
		t.Fatalf("earlier: %+v", status)
	}
	if status := backStatus(t, 7, later); status.State != transport.MailBackReady {
		t.Fatalf("later: %+v", status)
	}
}

func TestEveryMailboxOfADomainIsComparedWithItsOwnCopy(t *testing.T) {
	root, box, store := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	keptNight(t, root, 7, 31, 14)
	mustDo(t, os.Remove(filepath.Join(box, "cur/1.a:2,S")))
	id := backLook(t, 7, transport.MailBackMailbox{AccountID: 32, Address: "none@example.test"}, backBox)
	status := backStatus(t, 7, id)
	if status.State != transport.MailBackReady || status.Parts[0].Code != transport.MailBackCodeNoCopy || status.Parts[1].Missing != 1 {
		t.Fatalf("status: %+v", status)
	}
	backPut(t, id, transport.MailBackChoice{Part: 1, All: true})
	if done := backStatus(t, 7, id); done.Parts[1].Restored != 1 || len(*store.batches) != 1 {
		t.Fatalf("done: %+v", done)
	}
}

func TestWhatAnInterruptedReturnLeftIsRemoved(t *testing.T) {
	root, box, _ := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	keptNight(t, root, 7, 31, 14)
	left := filepath.Join(root, mailBackFolderName, strings.Repeat("a", 32), "b000001/cur")
	mustDo(t, os.MkdirAll(left, 0o700))
	if _, err := keepMailNightFloor(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(filepath.Join(root, mailBackFolderName)); err != nil || len(entries) != 0 {
		t.Fatalf("left: %v %v", entries, err)
	}
}
