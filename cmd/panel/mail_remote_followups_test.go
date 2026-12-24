package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/enginebridge"
	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/transport"
)

// What happens when the place itself fails: it loses its power, the line to
// it breaks, or what it had stored comes back otherwise than it was.

// asking gives the bridge of the run that goes on: the program's requests are
// made to it directly, as only root may use its socket.
func (f *mailRemoteFixture) asking(t *testing.T) func(ctx context.Context, method, path, body string) int {
	t.Helper()
	var bridge *enginebridge.Bridge
	saved := newMailRemoteBridge
	newMailRemoteBridge = func(folder string, work enginebridge.Work, locks enginebridge.Locks, open func(context.Context) (remotebackup.PartStore, error)) *enginebridge.Bridge {
		bridge = saved(folder, work, locks, open)
		return bridge
	}
	t.Cleanup(func() { newMailRemoteBridge = saved })
	return func(ctx context.Context, method, path, body string) int {
		w := httptest.NewRecorder()
		bridge.ServeHTTP(w, httptest.NewRequest(method, "http://place"+enginebridge.Path+path, strings.NewReader(body)).WithContext(ctx))
		return w.Code
	}
}

func remoteBroken() error {
	return &remotebackup.Error{Kind: remotebackup.KindNetwork, Op: "put", Message: "the connection broke"}
}

// startedMailRemote is a fixture whose two mailboxes were sent once.
func startedMailRemote(t *testing.T) *mailRemoteFixture {
	t.Helper()
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 1, 0, true))
	f.steps()
	f.works()
	return f
}

func TestMailRemoteChecksAfterABrokenConnection(t *testing.T) {
	f := startedMailRemote(t)
	folder := f.folder(t, nightBoxOne)
	broken := func() string {
		t.Helper()
		var at string
		mustDo(t, f.panel.db.GetDB().QueryRow(`SELECT broken_at FROM mail_remote_stores WHERE account_id = ?`, nightBoxOne).Scan(&at))
		return at
	}
	only := func(got []string, account string) []string {
		return slices.DeleteFunc(got, func(one string) bool { return !strings.HasSuffix(one, " "+account) })
	}
	f.nextDay()
	if got := f.works(); !slices.Equal(got, []string{"send 9931", "keep 9931", "send 9932", "keep 9932"}) {
		t.Fatalf("a day without a broken connection: %v", got)
	}
	// The connection breaks and the program's next try goes through: the send
	// itself ends well.
	ask, during := f.asking(t), ""
	f.before = func(work transport.MailEngineRunRequest) {
		if work.Work == transport.MailEngineCheck && work.Part != 0 {
			t.Errorf("part %d of the mail is read", work.Part)
		}
		if work.Work != transport.MailEngineSend || work.Mailbox.AccountID != nightBoxOne {
			return
		}
		during = broken()
		f.store.failPut = []error{remoteBroken()}
		if first, second := ask(context.Background(), http.MethodPost, "data/"+remoteCopyID("x"), "x"), ask(context.Background(), http.MethodPost, "data/"+remoteCopyID("x"), "x"); first == http.StatusOK || second != http.StatusOK {
			t.Errorf("the requests answered %d, %d", first, second)
		}
	}
	f.nextDay()
	if got := f.works(); !slices.Equal(only(slices.Clone(got), "9931"), []string{"send 9931", "check 9931", "keep 9931"}) || !slices.Equal(only(got, "9932"), []string{"send 9932", "keep 9932"}) {
		t.Fatalf("after the connection broke: %v", got)
	}
	if during == "" || strings.HasSuffix(during, mailRemoteProven) {
		t.Fatalf("while it is sent %q is written down; a panel that ends now would forget the check", during)
	}
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["newest_at"] != mailNightStamp(f.now) {
		t.Fatalf("after the check passed: %v", box)
	}
	// The check does not pass: not current, and nothing is taken away.
	sent := f.box(t, "mailboxes", addressOne)["sent_at"]
	f.fail[transport.MailEngineCheck] = transport.MailEngineCodeDamaged
	held := len(f.store.under(folder + "/snapshots/"))
	f.nextDay()
	box := f.box(t, "mailboxes", addressOne)
	if box["state"] != "problem" || box["code"] != transport.MailEngineCodeDamaged || box["kept"] == true || box["sent_at"] != sent {
		t.Fatalf("after the check failed: %v", box)
	}
	if got := f.works(); slices.Contains(got, "keep 9931") || len(f.store.under(folder+"/snapshots/")) != held+1 {
		t.Fatalf("something was taken away: %v", got)
	}
	// Once the store is sound again it goes on by itself.
	breaks := f.before
	f.fail, f.before = map[string]string{}, nil
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" {
		t.Fatalf("after the store was sound again: %v, %v", box, f.works())
	}
	// The place lost the new copy as a whole: what is left is sound, but the
	// mailbox is not current, and the copy is sent again.
	f.before = func(work transport.MailEngineRunRequest) {
		breaks(work)
		if work.Work == transport.MailEngineCheck {
			f.store.Delete(context.Background(), folder+"/snapshots/"+remoteCopyID(mailNightStamp(f.now)))
		}
	}
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "problem" || box["code"] != "remote_unchecked" || box["kept"] == true {
		t.Fatalf("after the place lost the copy: %v", box)
	}
	f.works()
	f.before, f.now = nil, f.now.Add(time.Hour)
	f.steps()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["newest_at"] == nil || !slices.Contains(f.works(), "send 9931") {
		t.Fatalf("it was not sent again: %v", box)
	}
}

// remoteLine is one connection to the place: it is dead once the place lost
// its power, also after the place is back.
type remoteLine struct {
	*memStore
	dead *atomic.Bool
}

func (l remoteLine) broke() error {
	if l.dead.Load() {
		return remoteBroken()
	}
	return nil
}

func (l remoteLine) Put(ctx context.Context, key string, r io.Reader) (remotebackup.PutResult, error) {
	if err := l.broke(); err != nil {
		return remotebackup.PutResult{}, err
	}
	return l.memStore.Put(ctx, key, r)
}

func (l remoteLine) List(ctx context.Context, prefix string) ([]remotebackup.Object, error) {
	if err := l.broke(); err != nil {
		return nil, err
	}
	return l.memStore.List(ctx, prefix)
}

func (l remoteLine) Delete(ctx context.Context, key string) error {
	if err := l.broke(); err != nil {
		return err
	}
	return l.memStore.Delete(ctx, key)
}

// The place loses its power during a send and comes back: the send goes on
// over a new connection, and so does the check after it, at once. A place
// that stays away is said as before.
func TestMailRemoteChecksOverANewConnection(t *testing.T) {
	f := startedMailRemote(t)
	f.exec(t, `UPDATE mail_remote_stores SET retired = 1 WHERE account_id = ?`, nightBoxTwo)
	var lines []*atomic.Bool
	gone := false
	openRemoteBackupStore = func(context.Context, string, remoteDestinationConfig, remoteDestinationSecret, string, *netguard.Guard) (remotebackup.Store, error) {
		if gone {
			return nil, remoteBroken()
		}
		lines = append(lines, &atomic.Bool{})
		return remoteLine{f.store, lines[len(lines)-1]}, nil
	}
	ask, stays := f.asking(t), false
	f.before = func(work transport.MailEngineRunRequest) {
		if work.Work != transport.MailEngineSend || work.Mailbox.AccountID != nightBoxOne {
			return
		}
		put := func() int {
			return ask(context.Background(), http.MethodPost, "data/"+remoteCopyID("x"), "x")
		}
		// Every run takes a lock and takes it back at its end.
		ask(context.Background(), http.MethodPost, "locks/"+remoteCopyID("mine"), "mine")
		for _, line := range lines {
			line.Store(true)
		}
		if put(); put() != http.StatusOK {
			t.Error("the send did not go on over a new connection")
		}
		ask(context.Background(), http.MethodDelete, "locks/"+remoteCopyID("mine"), "")
		gone = stays
	}
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["newest_at"] != mailNightStamp(f.now) {
		t.Fatalf("after the place was back: %v", box)
	}
	stays = true
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "problem" || box["code"] != "REMOTE_UNREACHABLE" || box["kept"] == true {
		t.Fatalf("a place that stays away: %v", box)
	}
}

// The panel ends in the middle of a send: what it wrote down before asks for
// the check when it is back.
func TestMailRemoteChecksAfterARestart(t *testing.T) {
	f := startedMailRemote(t)
	f.exec(t, `UPDATE mail_remote_stores SET broken_at = ? WHERE account_id = ?`, mailNightStamp(f.now), nightBoxOne)
	box := f.box(t, "mailboxes", addressOne)
	if box["state"] != "problem" || box["code"] != "remote_unchecked" || box["class"] != transport.MailNightClassUnknown || box["who"] != "nobody" {
		t.Fatalf("before the check: %v", box)
	}
	f.steps()
	if got := f.works(); !slices.Equal(got, []string{"check 9931"}) {
		t.Fatalf("after the restart: %v", got)
	}
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" {
		t.Fatalf("after the check: %v", box)
	}
	f.steps()
	if got := f.works(); len(got) != 0 {
		t.Fatalf("checked again and again: %v", got)
	}
	// The place lost the newest copy meanwhile.
	f.nextDay()
	f.works()
	f.exec(t, `UPDATE mail_remote_stores SET broken_at = ? WHERE account_id = ?`, mailNightStamp(f.now), nightBoxOne)
	f.store.Delete(context.Background(), f.folder(t, nightBoxOne)+"/snapshots/"+remoteCopyID(mailNightStamp(f.now)))
	f.steps()
	f.now = f.now.Add(time.Hour)
	f.steps()
	if got := f.works(); !slices.Equal(got, []string{"check 9931", "send 9931", "check 9931", "keep 9931"}) {
		t.Fatalf("after a lost copy: %v", got)
	}
}

func TestMailRemoteSaysThatThePlaceIsGone(t *testing.T) {
	savedAfter, savedMost, savedLook, savedEach := mailRemoteSilentAfter, mailRemoteAskMost, mailRemoteSilentLook, mailRemoteAskEach
	// Together well below a minute.
	if whole := savedAfter + 2*(savedMost+savedLook) + savedLook; whole > time.Minute {
		t.Errorf("the page can take %v to say it", whole)
	}
	mailRemoteSilentAfter, mailRemoteAskMost, mailRemoteSilentLook, mailRemoteAskEach = 60*time.Millisecond, 20*time.Millisecond, 5*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		mailRemoteSilentAfter, mailRemoteAskMost, mailRemoteSilentLook, mailRemoteAskEach = savedAfter, savedMost, savedLook, savedEach
	})
	f := startedMailRemote(t)
	ask := f.asking(t)
	begun := make(chan struct{}, 1)
	f.before = func(work transport.MailEngineRunRequest) {
		if work.Work == transport.MailEngineSend && work.Mailbox.AccountID == nightBoxOne {
			begun <- struct{}{}
		}
	}
	f.hold[transport.MailEngineSend] = true
	f.now = f.now.Add(24 * time.Hour)
	f.run()
	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { defer close(ended); f.panel.mailRemoteStep(ctx) }()
	defer func() { stop(); <-ended }()
	<-begun
	since := func(want bool) string {
		t.Helper()
		for i := 0; ; i++ {
			box := f.box(t, "mailboxes", addressOne)
			got, _ := box["silent_since"].(string)
			if (got != "") == want {
				if box["state"] != "working" {
					t.Fatalf("the work does not go on: %v", box)
				}
				return got
			}
			if i > 400 {
				t.Fatalf("silent_since = %q", got)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	// One request breaks off, the place itself answers: no alarm.
	f.hangs.Store(1)
	short, end := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer end()
	ask(short, http.MethodHead, "config", "")
	time.Sleep(150 * time.Millisecond)
	since(false)
	// The place is gone: every connection to it hangs.
	f.hangs.Store(1 << 30)
	gone, back := context.WithCancel(context.Background())
	asked := make(chan struct{})
	go func() { defer close(asked); ask(gone, http.MethodHead, "config", "") }()
	at, err := time.Parse(time.RFC3339, since(true))
	if err != nil || time.Since(at) > time.Minute || time.Until(at) > time.Minute {
		t.Fatalf("since %v, %v", at, err)
	}
	if working := f.page(t, authzMatrixAdminID, mailRemotePath)["working"].(map[string]any); working["silent_since"] == "" {
		t.Fatalf("the server's page: %v", working)
	}
	f.mu.Lock()
	stops := f.stops
	f.mu.Unlock()
	if stops != 0 {
		t.Fatal("the work was ended")
	}
	// It is back.
	f.hangs.Store(0)
	back()
	<-asked
	since(false)
}

// A store whose settings file is empty is told from every other failure, is
// deleted by a person's press only, and the mailbox is then sent anew.
func TestMailRemoteEmptySettingsFile(t *testing.T) {
	f := startedMailRemote(t)
	folder, other := f.folder(t, nightBoxOne), f.folder(t, nightBoxTwo)
	remove := func(want int, code string) {
		t.Helper()
		store := f.box(t, "mailboxes", addressOne)["store"]
		wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%v}`, store)), want, code)
	}
	is := func(code string, may bool) {
		t.Helper()
		box := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", addressOne)
		if box["state"] != "problem" || box["code"] != code || (box["may_remove"] == true) != may {
			t.Fatalf("box = %v, want %s", box, code)
		}
	}
	// A wrong passphrase and a place that does not answer never offer it.
	f.fail[transport.MailEngineSend] = transport.MailEngineCodePassphrase
	f.nextDay()
	is(transport.MailEngineCodePassphrase, false)
	remove(http.StatusConflict, errCodeMailRemoteInUse)
	f.fail = map[string]string{}
	f.open = remoteBroken()
	f.nextDay()
	is("REMOTE_UNREACHABLE", false)
	remove(http.StatusConflict, errCodeMailRemoteInUse)
	f.open = nil

	kept, err := f.store.Get(context.Background(), folder+"/config")
	mustDo(t, err)
	settings, _ := io.ReadAll(kept)
	f.store.set(folder+"/config", "")
	f.works()
	for range 3 { // never by itself
		f.nextDay()
	}
	is("remote_store_empty", true)
	box := f.box(t, "mailboxes", addressOne)
	if box["class"] != transport.MailNightClassFailed || box["who"] != "mail_manager" || box["may_renew"] == true || box["kept"] == true {
		t.Fatalf("box = %v", box)
	}
	if got := f.works(); slices.ContainsFunc(got, func(one string) bool { return strings.HasSuffix(one, " 9931") }) || len(f.store.under(folder+"/snapshots/")) == 0 {
		t.Fatalf("something was done without a press: %v", got)
	}
	// Pressed, but the settings are back before its turn: nothing is deleted.
	remove(http.StatusOK, "")
	f.store.set(folder+"/config", string(settings))
	f.steps()
	if len(f.store.under(folder+"/snapshots/")) == 0 || f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'mail.remote.remove:changed'`) != 1 {
		t.Fatal("a store that opens again was deleted")
	}
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" {
		t.Fatalf("with its settings back: %v", box)
	}
	f.store.set(folder+"/config", "")
	f.nextDay()
	is("remote_store_empty", true)
	before := f.store.under(other + "/")
	remove(http.StatusOK, "")
	f.steps()
	if box := f.box(t, "mailboxes", addressOne); box["state"] != "current" || box["copies"] != 1.0 || box["newest_at"] != mailNightStamp(f.now) {
		t.Fatalf("after the deletion: %v", box)
	}
	if got := f.store.under(other + "/"); !slices.Equal(got, before) {
		t.Fatalf("the other mailbox's store changed: %v", got)
	}
}

// The place loses its power and the deletion of a lock with it: the lock is
// there again although its run took it back.
func TestMailRemoteTakesAReturnedLockBack(t *testing.T) {
	f := startedMailRemote(t)
	folder := f.folder(t, nightBoxOne)
	mine, other := remoteCopyID("mine"), remoteCopyID("other")
	ask := f.asking(t)
	f.before = func(work transport.MailEngineRunRequest) {
		if work.Work == transport.MailEngineSend && work.Mailbox.AccountID == nightBoxOne {
			ask(context.Background(), http.MethodPost, "locks/"+mine, "mine")
			ask(context.Background(), http.MethodDelete, "locks/"+mine, "")
		}
	}
	f.nextDay()
	f.before = nil
	if got := f.store.under(folder + "/locks/"); len(got) != 0 {
		t.Fatalf("the run left %v", got)
	}
	f.store.set(folder+"/locks/"+mine, "mine")
	f.store.set(folder+"/locks/"+other, "other")
	f.now = f.now.Add(2 * time.Hour)
	f.nextDay()
	if got := f.store.under(folder + "/locks/"); !slices.Equal(got, []string{folder + "/locks/" + other}) {
		t.Fatalf("locks = %v, want only the one of another machine", got)
	}
}

// The newest copy was sent and the old ones cannot be cleared: that is what
// the page and "Problems now" say, not that nothing can be sent.
func TestMailRemoteSentButNotCleared(t *testing.T) {
	f := startedMailRemote(t)
	f.fail[transport.MailEngineKeep] = transport.MailEngineCodeLocked
	f.nextDay()
	box := f.box(t, "mailboxes", addressOne)
	if box["state"] != "problem" || box["code"] != transport.MailEngineCodeLocked || box["kept"] != true || box["newest_at"] != mailNightStamp(f.now) {
		t.Fatalf("box = %v", box)
	}
	problems, unknown := f.panel.mailRemoteProblems(context.Background())
	if unknown != nil || len(problems) != 1 || problems[0].Way != "kept" || problems[0].Reason != transport.MailEngineCodeLocked {
		t.Fatalf("problems = %+v, %v", problems, unknown)
	}
	// Sending itself does not work: today's heading.
	f.fail = map[string]string{transport.MailEngineSend: transport.MailEngineCodeLocked}
	f.nextDay()
	if box := f.box(t, "mailboxes", addressOne); box["kept"] == true || box["code"] != transport.MailEngineCodeLocked {
		t.Fatalf("box = %v", box)
	}
}

func TestMailRemoteSendNowSendsANewerNight(t *testing.T) {
	f := startedMailRemote(t)
	press := func(want int, code string) {
		t.Helper()
		wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/send", `{}`), want, code)
	}
	press(http.StatusConflict, errCodeMailRemoteNothing)
	newer := func() {
		f.now = f.now.Add(20 * time.Second)
		f.exec(t, `UPDATE mail_night_copies SET newest_at = ? WHERE account_id = ?`, mailNightStamp(f.now), nightBoxOne)
	}
	newer()
	press(http.StatusOK, "")
	f.steps()
	if got := f.works(); !slices.Equal(got, []string{"send 9931", "keep 9931"}) {
		t.Fatalf("within a minute: %v", got)
	}
	// Pressed while a send goes on, for a night made meanwhile.
	newer()
	press(http.StatusOK, "")
	pressed := false
	f.before = func(work transport.MailEngineRunRequest) {
		if work.Work == transport.MailEngineKeep && !pressed {
			pressed = true
			newer()
			f.exec(t, `UPDATE mail_remote_stores SET requested_at = ? WHERE account_id = ?`, mailNightStamp(f.now), nightBoxOne)
		}
	}
	f.steps()
	if got := f.works(); !slices.Equal(got, []string{"send 9931", "keep 9931", "send 9931", "keep 9931"}) {
		t.Fatalf("pressed meanwhile: %v", got)
	}
	// What failed a moment ago is not tried again at every press.
	f.before, f.fail = nil, map[string]string{transport.MailEngineSend: transport.MailEngineCodeFailed}
	newer()
	press(http.StatusOK, "")
	f.steps()
	f.exec(t, `UPDATE mail_night_copies SET newest_at = (SELECT night_at FROM mail_remote_stores s WHERE s.account_id = mail_night_copies.account_id AND retired = 0) WHERE account_id = ?`, nightBoxOne)
	press(http.StatusConflict, errCodeMailRemoteNothing)
}
