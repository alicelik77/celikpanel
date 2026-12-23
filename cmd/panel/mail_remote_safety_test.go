package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What the remote copies of mail do when a place, another server or a clock
// does not behave.

func (f *mailRemoteFixture) box(t *testing.T, list, address string) map[string]any {
	t.Helper()
	return boxOf(t, f.page(t, authzMatrixAdminID, remotePath), list, address)
}

const (
	addressOne = "info@customer.matrix.test"
	addressTwo = "sales@customer.matrix.test"
)

// A place that never answers costs its mailbox a bounded time and nobody else
// anything; and it does not come first again after the panel was restarted.
func TestMailRemotePlaceThatHangs(t *testing.T) {
	f := newMailRemoteFixture(t)
	saved := mailRemoteStepMost
	t.Cleanup(func() { mailRemoteStepMost = saved })
	f.run()
	f.installs, f.state.Code, f.state.Installed, f.state.Version = 0, "", true, "1.0"
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))

	// The panel is restarted while the place hangs.
	mailRemoteStepMost = time.Hour
	f.hangs.Store(1)
	ctx, kill := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { defer close(ended); f.panel.mailRemoteStep(ctx) }()
	for i := 0; f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE account_id = 9931 AND tried_at <> ''`) == 0; i++ {
		if i > 400 {
			t.Fatal("that it had its turn is not written down before the work")
		}
		time.Sleep(5 * time.Millisecond)
	}
	turns, err := f.panel.mailRemoteTurns(context.Background(), f.now)
	if err != nil || len(turns) != 2 || turns[0].store.Address != addressTwo {
		t.Fatalf("after a restart: %+v, %v", turns, err)
	}
	kill()
	<-ended
	f.exec(t, `UPDATE mail_remote_stores SET code = '', next_try_at = '', tries = 0, tried_at = ''`)

	mailRemoteStepMost = 30 * time.Millisecond
	f.hangs.Store(1)
	begun := time.Now()
	f.steps()
	if took := time.Since(begun); took > 5*time.Second {
		t.Fatalf("the worker was held for %v", took)
	}
	if got := f.works(); !slices.Equal(got, []string{"create 9932", "send 9932", "keep 9932"}) {
		t.Fatalf("beside the place that hangs: %v", got)
	}
	if box := f.box(t, "mailboxes", addressOne); box["code"] != "REMOTE_TIMED_OUT" || box["who"] != "nobody" || box["next_try_at"] == nil {
		t.Fatalf("box = %v", box)
	}
	f.now = f.now.Add(11 * time.Minute)
	f.steps()
	if f.code(t, nightBoxOne) != "" || f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE sent_at <> ''`) != 2 {
		t.Fatal("it did not go on when the place answered again")
	}
}

// Copies this server did not send: nothing is deleted, sending goes on, and
// the page says it until the administrator decides.
func TestMailRemoteNeverDeletesWhatItDidNotSend(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 1, 0, true))
	f.steps()
	folder := f.folder(t, nightBoxOne)
	held := func() int { return len(f.store.under(folder + "/snapshots/")) }
	// The clone's copy of the same day; it comes between the sending and the
	// keeping, so the program itself sees it first.
	other := ""
	f.before = func(work transport.MailEngineRunRequest) {
		if other == "" && work.Work == transport.MailEngineKeep && work.Mailbox.AccountID == nightBoxOne {
			other = f.put(folder, mailNightStamp(f.now.Add(-time.Minute)))
		}
	}
	f.nextDay()
	if held() != 3 {
		t.Fatalf("%d copies, want all 3", held())
	}
	f.works()
	for range 3 {
		f.nextDay()
	}
	if got := f.works(); held() != 6 || slices.Contains(got, "keep 9931") || !slices.Contains(got, "keep 9932") {
		t.Fatalf("%d copies after %v", held(), got)
	}
	box := f.box(t, "mailboxes", addressOne)
	if box["state"] != "problem" || box["code"] != transport.MailEngineCodeForeign || box["who"] != "administrator" || box["foreign"] != 1.0 || box["may_renew"] != true ||
		box["newest_at"] != mailNightStamp(f.now) {
		t.Fatalf("box = %v", box)
	}
	if f.box(t, "mailboxes", addressTwo)["code"] != nil {
		t.Fatal("another mailbox is said to have it too")
	}
	if box := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", addressOne); box["may_renew"] == true || box["code"] != transport.MailEngineCodeForeign {
		t.Fatalf("the customer's box = %v", box)
	}
	// Whether this server goes on there is the administrator's to say.
	if got := f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/own", `{}`); got.Code != http.StatusNotFound && got.Code != http.StatusForbidden {
		t.Fatalf("the customer's own press answered %d", got.Code)
	}
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, remotePath+"/own", `{}`), http.StatusOK, "")
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, remotePath+"/own", `{}`), http.StatusConflict, errCodeMailRemoteChanged)
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["foreign"] != nil {
		t.Fatalf("after the press: %v", box)
	}
	f.nextDay()
	if held() != 1 || f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'mail.remote.own'`) != 1 {
		t.Fatalf("%d copies are kept, want 1", held())
	}
}

// A run cut off between sending and writing it down, a panel database put
// back from an older day, and one that does not know the store at all: this
// server's own nights are recognised; what is not is never deleted silently.
func TestMailRemoteKnowsItsOwnCopiesAgain(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 2, 0, true))
	f.steps()
	folder := f.folder(t, nightBoxOne)
	first := remoteCopyID(mailNightStamp(f.now))
	f.now = f.now.Add(24 * time.Hour)
	f.run()
	f.here[f.put(folder, mailNightStamp(f.now))] = true // sent, and then the panel was ended
	f.steps()
	if box := f.box(t, "mailboxes", addressOne); box["foreign"] != nil || box["state"] != "current" || box["copies"] != 2.0 {
		t.Fatalf("after a cut-off run: %v", box)
	}
	f.works()
	for _, back := range []string{`DELETE FROM mail_remote_copies WHERE store_id IN (SELECT id FROM mail_remote_stores WHERE account_id = 9931)`,
		`UPDATE mail_remote_stores SET identity = '', copies = 0, newest_at = '', night_at = '', sent_at = '' WHERE account_id = 9931`} {
		f.exec(t, back)
		f.nextDay()
		if len(f.store.under(folder+"/snapshots/")) < 3 || slices.Contains(f.works(), "create 9931") {
			t.Fatal("copies this server cannot recognise were deleted")
		}
		if box := f.box(t, "mailboxes", addressOne); box["code"] != transport.MailEngineCodeForeign {
			t.Fatalf("after an older database: %v", box)
		}
		if n := f.count(t, `SELECT own FROM mail_remote_copies WHERE copy_id = ? AND store_id IN (SELECT id FROM mail_remote_stores WHERE account_id = 9931)`, first); n != 0 {
			t.Fatal("the unknown copy counts as this server's own")
		}
	}
}

// "Delete there" from a clone, or of a store whose other server is still
// sending, stops; what then goes is only the entry.
func TestMailRemoteDeletingSparesAnotherServersCopies(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	folder := f.folder(t, nightBoxOne)
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, false))
	f.put(folder, mailNightStamp(f.now.Add(26*time.Hour)))
	all := len(f.store.under(folder))
	store := f.box(t, "left", addressOne)["store"]
	remove := func() {
		t.Helper()
		wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%v}`, store)), http.StatusOK, "")
		f.steps()
	}
	remove()
	box := f.box(t, "left", addressOne)
	if len(f.store.under(folder)) != all || box["state"] != "off" || box["foreign"] != 1.0 || box["only_entry"] != true {
		t.Fatalf("%d of %d objects, left = %v", len(f.store.under(folder)), all, box)
	}
	remove()
	if len(f.store.under(folder)) != all || f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE account_id = 9931`) != 0 {
		t.Fatal("more than the entry went")
	}
	for _, action := range []string{"mail.remote.remove:foreign", "mail.remote.unlisted"} {
		if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = ?`, action) != 1 {
			t.Errorf("%s is not in the activity log", action)
		}
	}
}

// One storage entered twice leads to one store: its copies count as this
// server's through both entries, and deleting one entry deletes no copy.
func TestMailRemoteOneStorageEnteredTwice(t *testing.T) {
	f := newMailRemoteFixture(t)
	place := remoteFixture{panel: f.panel, passphrase: remoteTestPass, secretKey: "very-secret-storage-key-123"}
	f.exec(t, `UPDATE remote_backup_destinations SET name = 'the first entry' WHERE id = ?`, f.own)
	second := place.insertDestination(t, authzMatrixCustomerID, false)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	folder := f.folder(t, nightBoxOne)
	f.plan(t, authzMatrixCustomerID, f.body(second, 7, 4, true))
	f.nextDay()
	if f.folder(t, nightBoxOne) != folder || len(f.store.under(folder+"/snapshots/")) != 2 {
		t.Fatalf("the second entry leads to %s", f.folder(t, nightBoxOne))
	}
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["foreign"] != nil {
		t.Fatalf("through the second entry: %v", box)
	}
	left := f.box(t, "left", addressOne)
	if left["only_entry"] != true {
		t.Fatalf("left = %v", left)
	}
	before := len(f.store.under(folder))
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%v}`, left["store"])), http.StatusOK, "")
	f.steps()
	if len(f.store.under(folder)) != before || f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE account_id = 9931`) != 1 {
		t.Fatal("deleting one entry deleted the copies of the other")
	}
	f.nextDay()
	if f.code(t, nightBoxOne) != "" || len(f.store.under(folder+"/snapshots/")) != 3 {
		t.Fatal("the entry that stayed does not go on")
	}
}

// One night with the clock ahead: the nights after it are sent, nothing is
// deleted while that date lies ahead, and the page says the true reason.
func TestMailRemoteAfterANightInTheFuture(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 1, 0, true))
	f.steps()
	folder, today := f.folder(t, nightBoxOne), f.now
	f.now = today.Add(400 * 24 * time.Hour)
	f.run()
	f.steps()
	f.now = today
	f.works()
	for day := range 3 {
		f.nextDay()
		if got := f.works(); !slices.Contains(got, "send 9931") || slices.Contains(got, "keep 9931") {
			t.Fatalf("day %d: %v", day+1, got)
		}
	}
	box := f.box(t, "mailboxes", addressOne)
	if box["code"] != transport.MailEngineCodeNotNewest || box["state"] != "problem" || box["late_since"] != nil || len(f.store.under(folder+"/snapshots/")) != 4 {
		t.Fatalf("box = %v, %d copies", box, len(f.store.under(folder+"/snapshots/")))
	}
}

// The turn goes to the customer served longest ago; what somebody asks for
// goes first among his own mailboxes only; a check is not put off for ever.
func TestMailRemoteFairTurns(t *testing.T) {
	f := newMailRemoteFixture(t)
	for i := range 6 {
		f.exec(t, `INSERT INTO email_accounts (id, domain_id, address, password_hash) VALUES (?, 9902, ?, 'x')`, 9940+i, fmt.Sprintf("box%d@customer.matrix.test", i))
	}
	f.run()
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailRemotePath, f.body(f.server, 7, 4, true)), http.StatusOK, "")
	sent := func() (order []string) {
		for _, one := range f.works() {
			if work, account, _ := strings.Cut(one, " "); work == "send" {
				order = append(order, account)
			}
		}
		return order
	}
	f.steps()
	if got := sent(); len(got) != 9 || !slices.Contains(got[:2], "9933") {
		t.Fatalf("the small customer waits behind the large one: %v", got)
	}
	f.now = f.now.Add(24 * time.Hour)
	f.run()
	f.exec(t, `UPDATE mail_remote_stores SET requested_at = ? WHERE account_id IN (9943, 9944, 9945)`, mailNightStamp(f.now))
	mailRemoteServed.order = map[int64]int{authzMatrixCustomerID: 7}
	f.steps()
	if got := sent(); len(got) != 9 || got[0] != "9933" || !slices.Equal(got[1:4], []string{"9943", "9944", "9945"}) {
		t.Fatalf("what was asked for: %v", got)
	}
	// Twenty turns with news and a check that is due.
	f.now = f.now.Add(24 * time.Hour)
	f.run()
	f.exec(t, `UPDATE mail_remote_stores SET checked_at = '2026-01-01T00:00:00Z' WHERE account_id = 9932`)
	mailRemoteServed.checks = mailRemoteCheckTurns - 2
	f.panel.mailRemoteStep(context.Background())
	f.panel.mailRemoteStep(context.Background())
	if got := f.works(); len(got) != 3 || !strings.HasPrefix(got[0], "send ") || got[2] != "check 9932" {
		t.Fatalf("the check waits for ever: %v", got)
	}
}

// Two copies are fetched at once: never two for one customer, and one place
// does not hold both while somebody waits for another.
func TestMailRemoteFetchPlacesAreShared(t *testing.T) {
	at := time.Now()
	mailRemoteFetches.Lock()
	saved := mailRemoteFetches.jobs
	jobs := map[string]*mailRemoteFetch{}
	mailRemoteFetches.jobs = jobs
	mailRemoteFetches.Unlock()
	t.Cleanup(func() { mailRemoteFetches.Lock(); mailRemoteFetches.jobs = saved; mailRemoteFetches.Unlock() })
	add := func(name string, customer int, place int64) *mailRemoteFetch {
		at = at.Add(time.Second)
		jobs[name] = &mailRemoteFetch{job: name, customer: customer, destination: place, at: at}
		return jobs[name]
	}
	a, again, b, c := add("a", 1, 10), add("again", 1, 11), add("b", 2, 10), add("c", 3, 10)
	if !mailRemoteFetchTurn(a) || mailRemoteFetchTurn(again) {
		t.Fatal("one customer holds both")
	}
	if mailRemoteFetchTurn(c) || !mailRemoteFetchTurn(b) {
		t.Fatal("with nobody waiting for another place the longest waiting goes")
	}
	if mailRemoteFetchYield(a) || mailRemoteFetchYield(b) {
		t.Fatal("given back although nobody waits for another place")
	}
	d := add("d", 4, 12)
	if mailRemoteFetchYield(a) || !mailRemoteFetchYield(b) {
		t.Fatal("one place holds both while another waits")
	}
	if mailRemoteFetchTurn(c) || mailRemoteFetchTurn(b) || !mailRemoteFetchTurn(d) {
		t.Fatal("the turn that was given back did not go to the other place")
	}
}

// The larger number of each kind wins when two plans send to one place.
func TestMailRemoteKeepsTheLargerNumbers(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailRemotePath, f.body(f.server, 14, 1, true)), http.StatusOK, "")
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, remotePath, f.body(f.server, 3, 8, true)), http.StatusOK, "")
	f.steps()
	seen := 0
	for _, one := range f.runs {
		if one.Work == transport.MailEngineKeep && one.DomainID == 9902 {
			if seen++; one.KeepDaily != 14 || one.KeepWeekly != 8 {
				t.Fatalf("keeps %d and %d, want 14 and 8", one.KeepDaily, one.KeepWeekly)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("kept %d times", seen)
	}
}

// After a change of owner the place is said, not its name.
func TestMailRemotePlaceOfTheEarlierOwner(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.exec(t, `UPDATE remote_backup_destinations SET name = 'private name of the first owner' WHERE id = ?`, f.own)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	f.exec(t, `UPDATE subscriptions SET owner_id = ? WHERE id = ?`, authzMatrixOutsiderID, authzMatrixCustomerSubID)
	got := f.as(t, authzMatrixOutsiderID, http.MethodGet, remotePath, "")
	wantStatus(t, got, http.StatusOK, "")
	if strings.Contains(got.Body.String(), "private name") {
		t.Fatalf("the new owner reads the name: %s", got.Body.String())
	}
	if plan := readRemoteAnswer(t, got.Body.Bytes())["plan"].(map[string]any); plan["earlier"] != true {
		t.Fatalf("plan = %v", plan)
	}
}

// An installation that failed begins again by itself once a day, whatever is
// saved meanwhile, and at once by the administrator's press.
func TestMailRemoteInstallsOnceADay(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.installAnswer = transport.MailBackAnswer{Code: transport.MailEngineCodeNoPackage, Detail: "no such package"}
	f.run()
	for range 6 {
		f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, false))
		f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
		f.steps()
		f.now = f.now.Add(2 * time.Hour)
	}
	if f.installs != 1 {
		t.Fatalf("begun %d times in half a day", f.installs)
	}
	f.now = f.now.Add(13 * time.Hour)
	f.steps()
	f.steps()
	if f.installs != 2 {
		t.Fatalf("begun %d times after a day", f.installs)
	}
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, mailRemotePath+"/install", `{}`), http.StatusOK, "")
	f.steps()
	if f.installs != 3 {
		t.Fatal("the administrator's press did not begin it")
	}
}

// The journal holds the reason and the store's number, not a mail address.
func TestMailRemoteJournalNamesNobody(t *testing.T) {
	f := newMailRemoteFixture(t)
	var journal bytes.Buffer
	log.SetOutput(&journal)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	f.run()
	journal.Reset()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.fail[transport.MailEngineSend] = transport.MailEngineCodeFailed
	f.detail = "Fatal: /mail/" + addressOne + ": no such file"
	f.steps()
	if got := journal.String(); !strings.Contains(got, transport.MailEngineCodeFailed) || strings.Contains(got, "@") || strings.Contains(got, "Fatal") {
		t.Fatalf("journal:\n%s", got)
	}
	if box := f.box(t, "mailboxes", addressOne); box["detail"] != f.detail {
		t.Fatalf("the administrator does not see why: %v", box)
	}
}

// What a broken upload left goes at the next good send, a day later.
func TestMailRemoteHalfFilesGo(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	if len(f.store.tidied) != 0 || f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE broken_at <> ''`) != 0 {
		t.Fatal("looked for half files after good runs")
	}
	f.fail[transport.MailEngineSend] = transport.MailEngineCodeInterrupted
	f.nextDay()
	f.fail = map[string]string{}
	f.now = f.now.Add(time.Hour)
	f.steps()
	if len(f.store.tidied) != 0 {
		t.Fatal("looked for half files that can still be written")
	}
	f.nextDay()
	if want := []string{f.folder(t, nightBoxOne), f.folder(t, nightBoxTwo)}; !slices.Equal(f.store.tidied, want) {
		t.Fatalf("tidied %v, want %v", f.store.tidied, want)
	}
	f.nextDay()
	if len(f.store.tidied) != 2 {
		t.Fatal("tidied again and again")
	}
}
