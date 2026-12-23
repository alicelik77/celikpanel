//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What the review of bringing mail back found (23 Dec 2026).

func backBoxMadeAgain(t *testing.T, root, box string) {
	t.Helper()
	mustDo(t, os.Rename(box, filepath.Join(root, "held")))
	for _, sub := range []string{"cur", "new"} {
		mustDo(t, os.MkdirAll(filepath.Join(box, sub), 0o700))
	}
}

func backFour(t *testing.T) (root, box string, store *backTestStore) {
	t.Helper()
	root, box, store = configureBackTest(t)
	for i := range 4 {
		nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), backMail(fmt.Sprint(i), "private of the first person"))
	}
	keptNight(t, root, 7, 31, 14)
	for i := range 4 {
		mustDo(t, os.Remove(filepath.Join(box, fmt.Sprintf("cur/%d.m:2,S", i))))
	}
	return root, box, store
}

func TestAMailboxMadeAgainNeverGetsTheEarlierPersonsMail(t *testing.T) {
	t.Run("while the return waits", func(t *testing.T) {
		root, box, _ := backFour(t)
		id, part := backMissing(t)
		first, second := mailBackBook.puts.take(t.Context(), 901), mailBackBook.puts.take(t.Context(), 902)
		backPut(t, id, backEverything(part)...)
		var running transport.MailBackRunningResponse
		mustDo(t, (&Agent{}).MailBackRunningV1(&transport.MailBackRunningRequest{DomainID: 7}, &running))
		if !slices.Equal(running.Mailboxes, []transport.MailBackMailbox{backBox}) {
			t.Fatalf("a waiting return is not named: %+v", running)
		}
		backBoxMadeAgain(t, root, box)
		first()
		second()
		done := backStatus(t, 7, id)
		if done.State != transport.MailBackStopped || done.Code != transport.MailBackCodeOtherBox || done.Parts[0].Restored != 0 || len(nightFiles(t, box)) != 0 {
			t.Fatalf("done: %+v, files %q", done, nightFiles(t, box))
		}
		running = transport.MailBackRunningResponse{}
		mustDo(t, (&Agent{}).MailBackRunningV1(&transport.MailBackRunningRequest{DomainID: 7}, &running))
		if len(running.Mailboxes) != 0 {
			t.Fatalf("an ended return is still named: %+v", running)
		}
	})
	t.Run("between two batches", func(t *testing.T) {
		root, box, store := backFour(t)
		mailBackBatchMessages = 1
		id, part := backMissing(t)
		store.put = func(n int) error {
			if n == 1 {
				backBoxMadeAgain(t, root, box)
			}
			return nil
		}
		backPut(t, id, backEverything(part)...)
		done := backStatus(t, 7, id)
		if done.Code != transport.MailBackCodeOtherBox || done.Parts[0].Restored != 1 || len(nightFiles(t, box)) != 0 {
			t.Fatalf("done: %+v, files %q", done, nightFiles(t, box))
		}
	})
	t.Run("while it is compared", func(t *testing.T) {
		root, box, store := backFour(t)
		looks := 0
		store.before = func() {
			if looks++; looks == 2 {
				backBoxMadeAgain(t, root, box)
			}
		}
		id := backLook(t, 7, backBox)
		if status := backStatus(t, 7, id); status.Parts[0].Code != transport.MailBackCodeOtherBox || status.Parts[0].Missing != 0 {
			t.Fatalf("status: %+v", status)
		}
	})
}

// A Panel database that went back gives numbers a second time: the copies of
// another mailbox are recognised by the day it was made, too.
func TestACopyOfAnEarlierMailboxOfTheSameAddressIsNotListed(t *testing.T) {
	root, box, _ := configureBackTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	copied, _ := keptNight(t, root, 7, 31, 14)
	mustDo(t, os.WriteFile(filepath.Join(copied, mailNightAccountFile), []byte(`{"address":"`+nightTestAddress+`","created_at":"2026-01-01 10:00:00"}`), 0o600))
	for created, want := range map[string]int{"2026-01-01 10:00:00": 1, "2026-12-20 10:00:00": 0} {
		var resp transport.MailBackCopiesResponse
		mustDo(t, (&Agent{}).MailBackCopiesV1(&transport.MailBackCopiesRequest{DomainID: 7, Mailboxes: []transport.MailBackMailbox{{AccountID: 31, Address: nightTestAddress, CreatedAt: created}}}, &resp))
		if len(resp.Copies) != want {
			t.Errorf("made %s: %d copies, want %d", created, len(resp.Copies), want)
		}
	}
	// Nor does the number of a mailbox made again lead to the earlier one's.
	var resp transport.MailBackCopiesResponse
	mustDo(t, (&Agent{}).MailBackCopiesV1(&transport.MailBackCopiesRequest{DomainID: 7, Mailboxes: []transport.MailBackMailbox{{AccountID: 32, Address: nightTestAddress}}}, &resp))
	if len(resp.Copies) != 0 {
		t.Errorf("another number's copies: %+v", resp.Copies)
	}
}

func backInvoice(i int) string {
	return fmt.Sprintf("From: Scanner <scan@example.test>\nDate: day %d\nSubject: invoice %d\nMessage-ID: <scan@printer>\n\ninvoice %d\n", i, i, i)
}

func TestOneMessageIDForAllIsNotOneMessage(t *testing.T) {
	for name, text := range map[string]func(int) string{
		"other words": backInvoice,
		"same words": func(i int) string {
			return fmt.Sprintf("From: s@example.test\nDate: d\nSubject: scan\nMessage-ID: <scan@printer>\n\npage %d\n", i)
		},
		"no date": func(i int) string {
			return fmt.Sprintf("From: s@example.test\nSubject: scan\nMessage-ID: <scan@printer>\n\npage %d\n", i)
		},
		"nothing said": func(i int) string { return fmt.Sprintf("X: y\n\npage %d\n", i) },
	} {
		t.Run(name, func(t *testing.T) {
			root, box, _ := configureBackTest(t)
			for i := range 5 {
				nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), text(i))
			}
			keptNight(t, root, 7, 31, 14)
			for i := range 4 {
				mustDo(t, os.Remove(filepath.Join(box, fmt.Sprintf("cur/%d.m:2,S", i))))
			}
			// One of them is back already, under another name in another folder.
			nightMessage(t, box, ".Trash/cur/9.other:2,S", text(2))
			id, part := backMissing(t)
			if part.Missing != 3 {
				t.Fatalf("missing = %d, want 3", part.Missing)
			}
			backPut(t, id, backEverything(part)...)
			if done := backStatus(t, 7, id); done.State != transport.MailBackDone || done.Parts[0].Restored != 3 {
				t.Fatalf("done: %+v", done)
			}
			if _, part = backMissing(t); part.Missing != 0 || len(nightFiles(t, box)) != 5 {
				t.Fatalf("a second time: %+v, files %q", part, nightFiles(t, box))
			}
		})
	}
}

func TestADeletedTwinIsMissingAlthoughTheOtherIsThere(t *testing.T) {
	root, box, _ := configureBackTest(t)
	sent := backMail("self", "to myself")
	nightMessage(t, box, "cur/1.in:2,S", "Received: by us\n"+sent)
	nightMessage(t, box, ".Sent/cur/2.out:2,S", sent)
	keptNight(t, root, 7, 31, 14)
	mustDo(t, os.Remove(filepath.Join(box, ".Sent/cur/2.out:2,S")))
	id, part := backMissing(t)
	if part.Missing != 1 || part.Folders[0].Name != "Sent" {
		t.Fatalf("part: %+v", part)
	}
	backPut(t, id, backEverything(part)...)
	if done := backStatus(t, 7, id); done.Parts[0].Restored != 1 {
		t.Fatalf("done: %+v", done)
	}
	if _, part = backMissing(t); part.Missing != 0 {
		t.Fatalf("a second time: %+v", part)
	}
	// Both deleted, and only one chosen: the other stays missing.
	for _, name := range nightFiles(t, box) {
		mustDo(t, os.Remove(filepath.Join(box, name)))
	}
	id, _ = backMissing(t)
	backPut(t, id, transport.MailBackChoice{Folder: 0, All: true})
	backStatus(t, 7, id)
	if _, part = backMissing(t); part.Missing != 1 || part.Folders[0].Name != "Sent" {
		t.Fatalf("the other twin: %+v", part)
	}
}

func TestTheListIsFullOfWhatIsMissingOnly(t *testing.T) {
	root, box, _ := configureBackTest(t)
	for i := range 20 {
		nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), backMail(fmt.Sprint(i), "m"))
	}
	keptNight(t, root, 7, 31, 14)
	mailBackRowsMost = 4
	mustDo(t, os.RemoveAll(filepath.Join(box, "cur")))
	mustDo(t, os.MkdirAll(filepath.Join(box, "cur"), 0o700))
	for i := range 15 { // there again by another way, under other names
		nightMessage(t, box, fmt.Sprintf("cur/n%d.m:2,S", i), backMail(fmt.Sprint(i), "m"))
	}
	id, part := backMissing(t)
	if part.Missing != 4 || part.Unlisted != 1 {
		t.Fatalf("part: %+v", part)
	}
	backPut(t, id, backEverything(part)...)
	backStatus(t, 7, id)
	if _, part = backMissing(t); part.Missing != 1 || part.Unlisted != 0 {
		t.Fatalf("the rest: %+v", part)
	}
}

func TestOneCustomerTakesNothingFromAnother(t *testing.T) {
	otherBox := transport.MailBackMailbox{AccountID: 41, Address: nightTestAddress}
	setup := func(t *testing.T) (string, *backTestStore) {
		root, box, store := configureBackTest(t)
		for i := range 20 {
			nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,S", i), backMail(fmt.Sprint(i), "m"))
		}
		keptNight(t, root, 7, 31, 14)
		keptNight(t, root, 8, 41, 14)
		mustDo(t, os.Remove(filepath.Join(box, "cur/1.m:2,S")))
		return box, store
	}
	t.Run("memory", func(t *testing.T) {
		setup(t)
		mailBackEntriesMost = 150 // one list of this mailbox is 42, a domain may have 50
		for n := 1; n <= 5; n++ {
			if s := backStatus(t, 7, backLook(t, 7, backBox)); s.State != transport.MailBackReady {
				t.Fatalf("look %d of the same person: %+v", n, s)
			}
		}
		// A second person of the same customer finds the domain's part taken.
		id, _ := backLookAs(t, 7, 99, 7, backBox)
		if s := backStatus(t, 7, id); s.Code != transport.MailBackCodeBusy {
			t.Fatalf("a second person: %+v", s)
		}
		if s := backStatus(t, 8, backLook(t, 8, otherBox)); s.State != transport.MailBackReady {
			t.Fatalf("another customer: %+v", s)
		}
	})
	t.Run("what has nothing missing remembers nothing", func(t *testing.T) {
		box, _ := setup(t)
		nightMessage(t, box, "cur/again.m:2,S", backMail("1", "m"))
		if s := backStatus(t, 7, backLook(t, 7, backBox)); s.Parts[0].Missing != 0 || mailBackShare("all").Load() != 0 {
			t.Fatalf("remembered %d: %+v", mailBackShare("all").Load(), s)
		}
	})
	t.Run("lists", func(t *testing.T) {
		setup(t)
		mailBackLooksMost = 1000
		victim := backLook(t, 8, otherBox)
		backStatus(t, 8, victim)
		for range 2 * mailBackJobsMost {
			id := backLook(t, 7, backBox)
			var a transport.MailBackAnswer
			mustDo(t, (&Agent{}).MailBackStopV1(&transport.MailBackStopRequest{ExpectedBuildCommit: buildCommit, DomainID: 7, JobID: id}, &a))
			backStatus(t, 7, id)
		}
		if s := backStatus(t, 8, victim); s.State != transport.MailBackReady {
			t.Fatalf("somebody else's list went: %+v", s)
		}
		// Many people of one customer: he is refused, nobody else.
		refused := 0
		for person := range mailBackListsMost + 3 {
			id, answer := backLookAs(t, 7, 1000+person, 7, backBox)
			if answer.Accepted {
				backStatus(t, 7, id)
			} else if refused++; answer.Code != transport.MailBackCodeBusy {
				t.Fatalf("answer: %+v", answer)
			}
		}
		if refused < 3 {
			t.Fatalf("refused %d", refused)
		}
		if s := backStatus(t, 8, victim); s.State != transport.MailBackReady {
			t.Fatalf("somebody else's list went: %+v", s)
		}
	})
	t.Run("how often", func(t *testing.T) {
		setup(t)
		for range mailBackLooksMost {
			backLook(t, 7, backBox)
		}
		if _, answer := backLookAs(t, 7, 7, 7, backBox); answer.Code != transport.MailBackCodeTooOften || answer.Class != transport.MailNightClassPrerequisite {
			t.Fatalf("answer: %+v", answer)
		}
		if _, answer := backLookAs(t, 7, 55, 7, backBox); answer.Code != transport.MailBackCodeTooOften {
			t.Fatalf("the customer's other person: %+v", answer)
		}
		backStatus(t, 8, backLook(t, 8, otherBox))
		mailBackBook.Lock()
		job := &mailBackJob{customer: 7, person: 7}
		again := mailBackTooOften(job, time.Now().Add(mailBackWindow+time.Second))
		mailBackBook.Unlock()
		if again {
			t.Fatal("the window does not end")
		}
	})
	t.Run("places", func(t *testing.T) {
		_, store := setup(t)
		entered, release := make(chan struct{}, 9), make(chan struct{})
		store.before = func() {
			entered <- struct{}{}
			<-release
		}
		first := backLook(t, 7, backBox)
		<-entered
		second, _ := backLookAs(t, 7, 99, 7, backBox) // the same customer waits
		other := backLook(t, 8, otherBox)             // another does not
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("another customer waits for the first")
		}
		var status transport.MailBackStatusResponse
		mustDo(t, (&Agent{}).MailBackStatusV1(&transport.MailBackStatusRequest{DomainID: 7, JobID: second}, &status))
		if status.State != transport.MailBackWaiting {
			t.Fatalf("one customer has both places: %+v", status)
		}
		close(release)
		for id, domain := range map[string]int{first: 7, second: 7, other: 8} {
			if s := backStatus(t, domain, id); s.State != transport.MailBackReady {
				t.Fatalf("%+v", s)
			}
		}
	})
}

func TestThinningLeavesAnotherMailboxesCopiesAlone(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", backMail("a", "a"))
	var copies []string
	for range 4 {
		copied, _ := keptNight(t, root, 7, 31, 14)
		copies = append(copies, copied)
	}
	for _, copied := range copies[:2] {
		mustDo(t, os.WriteFile(filepath.Join(copied, mailNightAccountFile), []byte(`{"address":"somebody@example.test"}`), 0o600))
	}
	clear(mailBackFacts.known)
	var resp transport.MailNightThinResponse
	mustDo(t, (&Agent{}).MailNightThinV1(&transport.MailNightThinRequest{ExpectedBuildCommit: buildCommit, DomainID: 7, Mailbox: backBox}, &resp))
	if resp.Code != "" || resp.Removed != 1 || resp.Copies != 1 {
		t.Fatalf("answer: %+v", resp)
	}
	for i, there := range []bool{true, true, false, true} {
		if _, err := os.Stat(copies[i]); (err == nil) != there || (err != nil && !errors.Is(err, os.ErrNotExist)) {
			t.Errorf("copy %d: %v", i, err)
		}
	}
}
