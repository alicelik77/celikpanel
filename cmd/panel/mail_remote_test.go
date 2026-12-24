package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/remotebackup"
	"github.com/alicelik/celikpanel/internal/secrets"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Remote copies of mailboxes: the Panel's half on the authz fixture, with a
// place in memory and an engine that only writes the names of its copies there.

const (
	remotePath     = "/api/v1/domains/9902/mail/remote"
	remoteTestPass = "Correct horse battery staple"
)

func (m *memStore) GetPart(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	body, err := m.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	data, _ := io.ReadAll(body)
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	if data = data[offset:]; length >= 0 && length < int64(len(data)) {
		data = data[:length]
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *memStore) RemoveFolder(context.Context, string) error { return nil }

func (m *memStore) RemovePartials(_ context.Context, prefix string, _ time.Duration) error {
	m.mu.Lock()
	m.tidied = append(m.tidied, prefix)
	m.mu.Unlock()
	return nil
}

func (m *memStore) under(prefix string) []string {
	found, _ := m.List(context.Background(), prefix)
	out := []string{}
	for _, one := range found {
		out = append(out, one.Key)
	}
	return out
}

func (m *memStore) set(key, content string) {
	m.mu.Lock()
	m.objects[key] = []byte(content)
	m.mu.Unlock()
}

type mailRemoteFixture struct {
	*mailBackFixture
	store         *memStore
	server, own   int64
	mu            sync.Mutex
	runs          []transport.MailEngineRunRequest
	state         transport.MailEngineState
	installs      int
	installAnswer transport.MailBackAnswer
	// fail names the reason a kind of work ends with; hold keeps one going.
	fail   map[string]string
	detail string
	hold   map[string]bool
	ended  map[string]transport.MailEngineRunState
	stops  int
	open   error
	// here are the copies the Agent finds among this server's nights; hangs is
	// how many of the next openings of the place never end by themselves;
	// before is asked when a run begins.
	here   map[string]bool
	hangs  atomic.Int32
	before func(transport.MailEngineRunRequest)
}

func newMailRemoteFixture(t *testing.T) *mailRemoteFixture {
	t.Helper()
	f := &mailRemoteFixture{mailBackFixture: newMailBackFixture(t), store: newMemStore(), fail: map[string]string{}, hold: map[string]bool{},
		ended: map[string]transport.MailEngineRunState{}, state: transport.MailEngineState{Name: "engine", Package: "engine", Available: true, Code: transport.MailEngineCodeMissing},
		installAnswer: transport.MailBackAnswer{Accepted: true}, here: map[string]bool{}}
	mailRemoteServed.order, mailRemoteServed.turns, mailRemoteServed.checks = map[int64]int{}, 0, 0
	key := make([]byte, 32)
	rand.Read(key)
	box, err := secrets.New(key)
	mustDo(t, err)
	f.panel.secrets = box
	mustDo(t, f.panel.setSetting(context.Background(), settingRemoteBackupServerTag, "panel.example"))
	oldOpen := openRemoteBackupStore
	openRemoteBackupStore = func(ctx context.Context, _ string, _ remoteDestinationConfig, _ remoteDestinationSecret, _ string, _ *netguard.Guard) (remotebackup.Store, error) {
		if f.hangs.Add(-1) >= 0 {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return f.store, f.open
	}
	withRemoteDestinationSeams(t, map[string][]string{"s3.example": {"203.0.114.20"}}, []string{"198.51.101.9"})
	place := remoteFixture{panel: f.panel, passphrase: remoteTestPass, secretKey: "very-secret-storage-key-123"}
	f.server, f.own = place.insertDestination(t, 0, false), place.insertDestination(t, authzMatrixCustomerID, false)

	sockets, err := os.MkdirTemp("", "mr") // a short path: a socket's name has a bound
	mustDo(t, err)
	savedAgent, savedPoll, savedLost, savedNow, savedRoot := mailRemoteAgent, mailRemotePoll, mailRemoteLost, mailRemoteNow, mailRemoteSocketRoot
	mailRemotePoll, mailRemoteLost, mailRemoteSocketRoot = time.Millisecond, 200*time.Millisecond, sockets
	mailRemoteNow = func() time.Time { return f.now }
	mailRemoteAgent = f.engine(t)
	t.Cleanup(func() {
		for _, one := range mailRemoteFetchesNow() {
			one.stop()
		}
		time.Sleep(20 * time.Millisecond)
		mailRemoteAgent, mailRemotePoll, mailRemoteLost, mailRemoteNow, mailRemoteSocketRoot = savedAgent, savedPoll, savedLost, savedNow, savedRoot
		openRemoteBackupStore = oldOpen
		os.RemoveAll(sockets)
		mailRemoteFetches.Lock()
		mailRemoteFetches.jobs, mailRemoteFetches.started = map[string]*mailRemoteFetch{}, nil
		mailRemoteFetches.Unlock()
	})
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/domains/", f.panel.handleDomainSubroute)
	mux.HandleFunc(mailRemotePath, f.panel.handleMailRemote)
	mux.HandleFunc(mailRemotePath+"/", f.panel.handleMailRemote)
	mux.HandleFunc(remoteBackupPathPrefix, f.panel.handleRemoteBackupRoutes)
	f.handler = provingAuth(f.panel, mux)
	return f
}

func mailRemoteFetchesNow() []*mailRemoteFetch {
	mailRemoteFetches.Lock()
	defer mailRemoteFetches.Unlock()
	out := []*mailRemoteFetch{}
	for _, one := range mailRemoteFetches.jobs {
		out = append(out, one)
	}
	return out
}

func mustDo(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// engine answers as the Agent does.
func (f *mailRemoteFixture) engine(t *testing.T) func(*Panel, context.Context, string, any, any) error {
	return func(p *Panel, ctx context.Context, call string, req, resp any) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch call {
		case "state":
			*resp.(*transport.MailEngineState) = f.state
		case "install":
			f.installs++
			*resp.(*transport.MailBackAnswer) = f.installAnswer
			if f.installAnswer.Accepted {
				f.state.Code, f.state.Installed, f.state.Version = "", true, "1.0"
			}
		case "run":
			work := *req.(*transport.MailEngineRunRequest)
			f.runs = append(f.runs, work)
			if work.Passphrase != remoteTestPass {
				t.Errorf("%s: another passphrase", work.Work)
			}
			if f.before != nil {
				f.before(work)
			}
			state := transport.MailEngineRunState{Known: true, Ended: true}
			if code := f.fail[work.Work]; code != "" {
				state.Code, state.Detail = code, f.detail
			} else if f.hold[work.Work] {
				state.Ended = false
			} else {
				f.work(t, p, work, &state)
			}
			f.ended[work.RunID] = state
			*resp.(*transport.MailBackAnswer) = transport.MailBackAnswer{Accepted: true}
		case "run-state":
			*resp.(*transport.MailEngineRunState) = f.ended[req.(*transport.MailEngineRunRef).RunID]
		case "stop":
			f.stops++
			id := req.(*transport.MailEngineStopRequest).RunID
			state, known := f.ended[id]
			if known {
				state.Ended = true
				f.ended[id] = state
			}
			*resp.(*transport.MailBackAnswer) = transport.MailBackAnswer{Accepted: known}
		default:
			return errors.New(call)
		}
		return nil
	}
}

func (f *mailRemoteFixture) work(t *testing.T, p *Panel, work transport.MailEngineRunRequest, state *transport.MailEngineRunState) {
	var folder string
	mustDo(t, p.db.GetDB().QueryRow(`SELECT folder FROM mail_remote_stores WHERE id = ?`, work.StoreNumber).Scan(&folder))
	copies := func() {
		state.Listed, state.Copies = true, nil
		for _, key := range f.store.under(folder + "/snapshots/") {
			body, err := f.store.Get(context.Background(), key)
			mustDo(t, err)
			at, _ := io.ReadAll(body)
			id := strings.TrimPrefix(key, folder+"/snapshots/")
			state.Copies = append(state.Copies, transport.MailEngineCopy{ID: id, At: string(at), Kind: transport.MailNightKindNight, Files: 3, Bytes: 100, Here: f.here[id]})
		}
		slices.SortFunc(state.Copies, func(a, b transport.MailEngineCopy) int { return strings.Compare(b.At, a.At) })
	}
	switch work.Work {
	case transport.MailEngineCreate:
		f.store.set(folder+"/config", "store "+work.RunID)
	case transport.MailEngineSend:
		mustDo(t, p.db.GetDB().QueryRow(`SELECT newest_at FROM mail_night_copies WHERE account_id = ?`, work.Mailbox.AccountID).Scan(&state.SentAt))
		state.Sent = f.put(folder, state.SentAt)
		copies()
	case transport.MailEngineKeep:
		copies()
		if slices.ContainsFunc(state.Copies, func(one transport.MailEngineCopy) bool {
			return one.ID != work.Newest && !slices.Contains(work.Known, one.ID)
		}) {
			state.Code = transport.MailEngineCodeForeign
			return
		}
		if state.Copies[0].ID != work.Newest {
			state.Code = transport.MailEngineCodeNotNewest
			return
		}
		for _, one := range state.Copies[min(len(state.Copies), max(work.KeepDaily, 1)):] {
			f.store.Delete(context.Background(), folder+"/snapshots/"+one.ID)
		}
		copies()
	case transport.MailEngineCheck:
		copies()
	}
}

// put lays a copy into a store, as this server or another one does.
func (f *mailRemoteFixture) put(folder, at string) string {
	f.store.set(folder+"/snapshots/"+remoteCopyID(at), at)
	return remoteCopyID(at)
}

func remoteCopyID(at string) string {
	sum := sha256.Sum256([]byte(at))
	return hex.EncodeToString(sum[:])
}

func (f *mailRemoteFixture) works() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []string{}
	for _, one := range f.runs {
		out = append(out, one.Work+" "+strconv.Itoa(one.Mailbox.AccountID))
	}
	f.runs = nil
	return out
}

func (f *mailRemoteFixture) steps() {
	for f.panel.mailRemoteStep(context.Background()) {
	}
}

// nextDay makes the next night's copies and lets the worker go on.
func (f *mailRemoteFixture) nextDay() {
	f.now = f.now.Add(24 * time.Hour)
	f.run()
	f.steps()
}

func (f *mailRemoteFixture) plan(t *testing.T, user int, body string) map[string]any {
	t.Helper()
	recorder := f.as(t, user, http.MethodPut, remotePath, body)
	wantStatus(t, recorder, http.StatusOK, "")
	return readRemoteAnswer(t, recorder.Body.Bytes())
}

func readRemoteAnswer(t *testing.T, body []byte) map[string]any {
	t.Helper()
	answer := map[string]any{}
	mustDo(t, json.Unmarshal(body, &answer))
	return answer
}

func (f *mailRemoteFixture) page(t *testing.T, user int, path string) map[string]any {
	t.Helper()
	recorder := f.as(t, user, http.MethodGet, path, "")
	wantStatus(t, recorder, http.StatusOK, "")
	for _, secret := range []string{remoteTestPass, "very-secret-storage-key-123", "AKIDTESTKEY1234"} {
		if strings.Contains(recorder.Body.String(), secret) {
			t.Fatalf("a secret of the place is in the answer: %s", recorder.Body.String())
		}
	}
	return readRemoteAnswer(t, recorder.Body.Bytes())
}

func boxOf(t *testing.T, page map[string]any, list, address string) map[string]any {
	t.Helper()
	for _, one := range page[list].([]any) {
		if box := one.(map[string]any); box["address"] == address {
			return box
		}
	}
	t.Fatalf("%s is not among %s: %v", address, list, page[list])
	return nil
}

func (f *mailRemoteFixture) body(destination int64, daily, weekly int, enabled bool) string {
	return fmt.Sprintf(`{"destination_id":%d,"keep_daily":%d,"keep_weekly":%d,"enabled":%t}`, destination, daily, weekly, enabled)
}

func (f *mailRemoteFixture) folder(t *testing.T, account int) string {
	t.Helper()
	var folder string
	mustDo(t, f.panel.db.GetDB().QueryRow(`SELECT folder FROM mail_remote_stores WHERE account_id = ? AND retired = 0 ORDER BY id DESC LIMIT 1`, account).Scan(&folder))
	return folder
}

func (f *mailRemoteFixture) code(t *testing.T, account int) string {
	t.Helper()
	var code string
	mustDo(t, f.panel.db.GetDB().QueryRow(`SELECT code FROM mail_remote_stores WHERE account_id = ? AND retired = 0`, account).Scan(&code))
	return code
}

func TestMailRemoteFromTurningOnToKeeping(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.steps()
	if len(f.works()) != 0 || f.installs != 0 {
		t.Fatal("something was sent or installed although nobody turned it on")
	}
	page := f.page(t, authzMatrixCustomerID, remotePath)
	if engine := page["engine"].(map[string]any); engine["state"] != "none" || engine["program"] != "engine" || page["accounts"] != 2.0 {
		t.Fatalf("before turning on: %v", page)
	}
	page = f.plan(t, authzMatrixCustomerID, f.body(f.own, 2, 1, true))
	if page["engine"].(map[string]any)["state"] != "installing" || boxOf(t, page, "mailboxes", "info@customer.matrix.test")["state"] != "waiting" {
		t.Fatalf("after turning on: %v", page)
	}
	f.steps()
	if f.installs != 1 {
		t.Fatalf("installed %d times", f.installs)
	}
	// Only the domain's own mailboxes, one after the other, the newest copy.
	if got := f.works(); !slices.Equal(got, []string{"create 9931", "send 9931", "keep 9931", "create 9932", "send 9932", "keep 9932"}) {
		t.Fatalf("worked %v", got)
	}
	folder := f.folder(t, nightBoxOne)
	if !strings.HasPrefix(folder, "panel.example/mail-") || !strings.HasSuffix(folder, "/customer.matrix.test-d9902/box-info-m9931") {
		t.Fatalf("folder %q", folder)
	}
	box := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", "info@customer.matrix.test")
	if box["state"] != "current" || box["copies"] != 1.0 || box["newest_at"] != mailNightStamp(f.now) || box["sent_at"] == nil || box["code"] != nil {
		t.Fatalf("box = %v", box)
	}
	// The same day nothing more; each day the new night; no more than asked is kept.
	f.steps()
	if got := f.works(); len(got) != 0 {
		t.Fatalf("the same day again: %v", got)
	}
	for range 4 {
		f.nextDay()
	}
	if got := len(f.store.under(folder + "/snapshots/")); got != 2 {
		t.Fatalf("%d copies kept, want 2", got)
	}
	if got := f.works(); slices.Contains(got, "create 9931") || !slices.Contains(got, "send 9931") {
		t.Fatalf("later days: %v", got)
	}
	// No new night for a week: the weekly check, once, one part further each time.
	f.now = f.now.Add(8 * 24 * time.Hour)
	f.steps()
	if got := f.works(); !slices.Equal(got, []string{"check 9931", "check 9932"}) {
		t.Fatalf("the weekly check: %v", got)
	}
	if n := f.count(t, `SELECT check_part FROM mail_remote_stores WHERE account_id = 9931`); n != 1 {
		t.Fatalf("the next part is %d", n+1)
	}
	// Turned off: nothing is sent, what is there stays and can be deleted.
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 2, 1, false))
	f.nextDay()
	if got := f.works(); len(got) != 0 || len(f.store.under(folder)) == 0 {
		t.Fatalf("after turning off: %v", got)
	}
	left := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "left", "info@customer.matrix.test")
	if left["state"] != "off" {
		t.Fatalf("left = %v", left)
	}
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%v}`, left["store"])), http.StatusOK, "")
	f.steps()
	if got := f.store.under(folder); len(got) != 0 {
		t.Fatalf("left at the place: %v", got)
	}
	if len(f.store.under(f.folder(t, nightBoxTwo))) == 0 {
		t.Fatal("another mailbox's copies were deleted too")
	}
	for _, action := range []string{"mail.remote.plan:on", "mail.remote.plan:off", "mail.remote.engine:installed", "mail.remote.remove", "mail.remote.removed"} {
		if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = ?`, action) == 0 {
			t.Errorf("%s is not in the activity log", action)
		}
	}
	if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE details LIKE ?`, "%"+remoteTestPass+"%") != 0 {
		t.Fatal("the passphrase is in the activity log")
	}
}

// A schedule that sends the site's backups already asks once whether mail
// goes there too; it never starts by itself, and "no" is remembered.
func TestMailRemoteAsksBesideAnExistingSchedule(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	if f.page(t, authzMatrixCustomerID, remotePath)["asks"] != nil {
		t.Fatal("asked without a schedule")
	}
	f.exec(t, `INSERT INTO remote_backup_policies (destination_id, domain_id, frequency, backup_type, keep_daily, keep_weekly, enabled, created_by)
		VALUES (?, 9902, 'daily', 'full', 5, 3, 1, 9703)`, f.own)
	f.steps()
	if len(f.works()) != 0 || f.installs != 0 {
		t.Fatal("mail joined an existing schedule by itself")
	}
	asks, _ := f.page(t, authzMatrixCustomerID, remotePath)["asks"].(map[string]any)
	if asks == nil || asks["destination_id"] != float64(f.own) || asks["mailboxes"] != 2.0 || asks["keep_daily"] != 5.0 || asks["keep_weekly"] != 3.0 || asks["bytes"] != -1.0 {
		t.Fatalf("asks = %v", asks)
	}
	if page := f.plan(t, authzMatrixCustomerID, f.body(f.own, 5, 3, false)); page["asks"] != nil {
		t.Fatal("asked again after a no")
	}
	f.steps()
	if len(f.works()) != 0 || f.installs != 0 {
		t.Fatal("a no turned it on")
	}
	// A new schedule may take mail along, with one Save.
	schedule := fmt.Sprintf(`{"destination_id":%d,"frequency":"daily","backup_type":"full","keep_daily":4,"keep_weekly":2,"mail":true}`, f.own)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPut, "/api/v1/domains/9902/backups/remote/policy", schedule), http.StatusOK, "")
	if n := f.count(t, `SELECT COUNT(*) FROM mail_remote_plans WHERE domain_id = 9902 AND enabled = 1 AND keep_daily = 4 AND keep_weekly = 2`); n != 1 {
		t.Fatal("the schedule did not take mail along")
	}
}

func TestMailRemoteFailuresSayWhoActsAndNothingIsMadeOver(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	f.works()
	folder := f.folder(t, nightBoxOne)
	problem := func(code, who string, renew bool) {
		t.Helper()
		box := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", "info@customer.matrix.test")
		if box["state"] != "problem" || box["code"] != code || box["who"] != who || (box["may_renew"] == true) != renew || box["detail"] != nil {
			t.Fatalf("box = %v; want %s, %s", box, code, who)
		}
	}
	// The place refuses the credentials: tried again later, by itself.
	f.open = &remotebackup.Error{Kind: remotebackup.KindCredentials, Op: "connect", Message: "refused"}
	f.nextDay()
	problem("REMOTE_CREDENTIALS", "place_owner", false)
	f.open = nil
	f.steps()
	if len(f.works()) != 0 {
		t.Fatal("tried again at once")
	}
	f.now = f.now.Add(11 * time.Minute)
	f.steps()
	if f.code(t, nightBoxOne) != "" {
		t.Fatal("the next try did not clear the reason")
	}
	// The store vanished: no new one by itself.
	kept, _ := f.store.Get(context.Background(), folder+"/config")
	settings, _ := io.ReadAll(kept)
	f.store.Delete(context.Background(), folder+"/config")
	f.works()
	f.nextDay()
	problem(transport.MailEngineCodeStoreOther, "mail_manager", true) // its copies are still there
	for _, key := range f.store.under(folder) {
		f.store.Delete(context.Background(), key)
	}
	f.now = f.now.Add(time.Hour)
	f.steps()
	problem(transport.MailEngineCodeStoreMissing, "mail_manager", true)
	// Another store in its place is not written to either.
	f.store.set(folder+"/config", "somebody else's")
	f.now = f.now.Add(3 * time.Hour)
	f.steps()
	problem(transport.MailEngineCodeStoreOther, "mail_manager", true)
	for _, one := range f.works() {
		if strings.HasSuffix(one, " 9931") {
			t.Fatalf("the engine worked on it: %s", one)
		}
	}
	// The store is back: goes on by itself.
	f.store.set(folder+"/config", string(settings))
	f.now = f.now.Add(6 * time.Hour)
	f.steps()
	if f.code(t, nightBoxOne) != "" {
		t.Fatal("did not go on with its store")
	}
	// The passphrase does not open it: no new store by itself; by the button
	// a new one beside it, and the old one stays.
	f.fail[transport.MailEngineSend] = transport.MailEngineCodePassphrase
	f.nextDay()
	problem(transport.MailEngineCodePassphrase, "place_owner", true)
	f.fail = map[string]string{}
	store := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", "info@customer.matrix.test")["store"]
	before := len(f.store.under(folder))
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/renew", fmt.Sprintf(`{"store":%v}`, store)), http.StatusOK, "")
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/renew", fmt.Sprintf(`{"store":%v}`, store)), http.StatusConflict, errCodeMailRemoteChanged)
	f.steps()
	if next := f.folder(t, nightBoxOne); next != folder+"-2" || len(f.store.under(next+"/snapshots/")) != 1 || len(f.store.under(folder+"/")) != before {
		t.Fatalf("the new store: %s", next)
	}
	if boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "left", "info@customer.matrix.test")["state"] != "retired" {
		t.Fatal("the earlier store is not listed")
	}
	// Into a damaged store nothing is added before it is found sound again.
	f.works()
	f.fail[transport.MailEngineKeep] = transport.MailEngineCodeDamaged
	f.nextDay()
	problem(transport.MailEngineCodeDamaged, "mail_manager", true)
	f.works()
	f.fail = map[string]string{transport.MailEngineCheck: transport.MailEngineCodeDamaged}
	f.nextDay()
	if got := f.works(); !slices.Contains(got, "check 9931") || slices.Contains(got, "send 9931") {
		t.Fatalf("a damaged store: %v", got)
	}
}

// Late copies are seen, with the reason and who acts, on the page and under
// "Problems now"; what the owner of a program removed does not come back.
func TestMailRemoteLateAndTheRemovedProgram(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	lines := func() []monitoringProblem {
		t.Helper()
		problems, unknown := f.panel.mailRemoteProblems(context.Background())
		if unknown != nil {
			t.Fatal(unknown)
		}
		return problems
	}
	if got := lines(); len(got) != 0 {
		t.Fatalf("problems on a good day: %+v", got)
	}
	// No night for two days.
	f.now = f.now.Add(49 * time.Hour)
	if got := lines(); len(got) != 1 || got[0].Reason != mailRemoteCodeNoNight || got[0].Value != 2 || got[0].Since == "" || got[0].Action.To != "/mail-backups" {
		t.Fatalf("late = %+v", got)
	}
	f.state = transport.MailEngineState{Name: "engine", Code: transport.MailEngineCodeMissing}
	f.run()
	f.steps()
	if got := lines(); f.installs != 1 || len(got) != 1 || got[0].Reason != transport.MailEngineCodeMissing || got[0].Actor != "administrator" {
		t.Fatalf("a removed program: installed %d times, %+v", f.installs, got)
	}
	if len(f.made) == 0 || f.row(t, nightBoxOne, "reason_code") != "" {
		t.Fatal("the nights stopped with the program")
	}
	page := f.page(t, authzMatrixCustomerID, remotePath)
	if engine := page["engine"].(map[string]any); engine["state"] != "missing" || engine["may_install"] == true {
		t.Fatalf("engine = %v", engine)
	}
	// Turning it off and on by the customer does not bring it back.
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, false))
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, mailRemotePath+"/install", `{}`), http.StatusForbidden, "")
	if f.installs != 1 {
		t.Fatal("a removed program came back without the administrator")
	}
	f.installAnswer = transport.MailBackAnswer{Code: transport.MailEngineCodeNoPackage, Detail: "no such package"}
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, mailRemotePath+"/install", `{}`), http.StatusOK, "")
	f.steps()
	f.now = f.now.Add(time.Hour)
	f.steps() // looked at again: why it could not be installed stays
	if engine := f.page(t, authzMatrixAdminID, mailRemotePath)["engine"].(map[string]any); engine["state"] != "failed" || engine["code"] != transport.MailEngineCodeNoPackage || engine["may_install"] != true {
		t.Fatalf("engine = %v", engine)
	}
	f.installAnswer = transport.MailBackAnswer{Accepted: true}
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, mailRemotePath+"/install", `{}`), http.StatusOK, "")
	f.steps()
	if got := lines(); len(got) != 0 {
		t.Fatalf("after installing again: %+v", got)
	}
	if _, ordered := problemKindOrder["mail_remote"]; !ordered {
		t.Fatal("the problem has no place in the order")
	}
}

func TestMailRemoteIsRefusedOnAnOlderSystem(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.state = transport.MailEngineState{Name: "engine", Code: transport.MailEngineCodeUnsupported, Detail: "0.14 is too old"}
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPut, remotePath, f.body(f.own, 7, 4, true)), http.StatusConflict, errCodeMailRemoteUnsupported)
	if f.count(t, `SELECT COUNT(*) FROM mail_remote_plans`) != 0 {
		t.Fatal("a refused plan was written")
	}
}

func TestMailRemoteRights(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	refused := func(who, token, method, path, body string) {
		t.Helper()
		if got := f.send(t, method, path, token, body); got.Code != http.StatusForbidden && got.Code != http.StatusNotFound {
			t.Fatalf("%s: %s %s answered %d %s", who, method, path, got.Code, got.Body.String())
		}
	}
	on := f.body(f.own, 7, 4, true)
	for _, path := range []string{remotePath, mailRemotePath} {
		refused("another customer", f.tokens[authzMatrixOutsiderID], http.MethodGet, path, "")
		refused("another customer", f.tokens[authzMatrixOutsiderID], http.MethodPut, path, on)
		refused("a member without a grant", f.memberToken, http.MethodGet, path, "")
	}
	refused("the customer", f.tokens[authzMatrixCustomerID], http.MethodGet, mailRemotePath, "")
	grantTeamMemberDomainCapability(t, &f.authzMatrixFixture, authzMatrixCustomerDomainID, core.TeamCapabilityMail, core.TeamPermissionManage)
	refused("a member with mail only", f.memberToken, http.MethodGet, remotePath, "")
	grantTeamMemberDomainCapability(t, &f.authzMatrixFixture, authzMatrixCustomerDomainID, core.TeamCapabilityBackups, core.TeamPermissionView)
	wantStatus(t, f.send(t, http.MethodGet, remotePath, f.memberToken, ""), http.StatusOK, "")
	refused("a member who may only view backups", f.memberToken, http.MethodPut, remotePath, on)
	refused("a member who may only view backups", f.memberToken, http.MethodPost, remotePath+"/send", `{}`)
	// A server-wide place that is not offered is not the customer's to choose.
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPut, remotePath, f.body(f.server, 7, 4, true)), http.StatusConflict, "DESTINATION_NOT_AVAILABLE")
	// What the administrator set, only the administrator changes.
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, remotePath, f.body(f.server, 7, 4, true)), http.StatusOK, "")
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPut, remotePath, f.body(f.server, 7, 4, false)), http.StatusForbidden, "REMOTE_SCHEDULE_ADMINISTRATOR")
	if page := f.page(t, authzMatrixCustomerID, remotePath); page["plan"].(map[string]any)["held"] != true {
		t.Fatalf("plan = %v", page["plan"])
	}
	// Every domain: a server-wide place only, and all mailboxes.
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailRemotePath, f.body(f.own, 7, 4, true)), http.StatusBadRequest, "")
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPut, mailRemotePath, f.body(f.server, 7, 4, true)), http.StatusOK, "")
	f.steps()
	if n := f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE sent_at <> ''`); n != 3 {
		t.Fatalf("%d mailboxes sent, want 3", n)
	}
	// A store of another domain is not named through this one.
	other := f.count(t, `SELECT id FROM mail_remote_stores WHERE domain_id = 9903`)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%d}`, other)), http.StatusNotFound, "")
	// The place is not removed while mail goes there.
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodDelete, fmt.Sprintf("/api/v1/remote-backup/destinations/%d", f.server), ""), http.StatusConflict, errCodeMailRemoteHoldsPlace)
}

// The passphrase is shown only to who manages the place, after the password.
func TestRemotePassphraseIsShownAfterThePassword(t *testing.T) {
	f := newMailRemoteFixture(t)
	hash, err := auth.HashPassword("the account password 1")
	mustDo(t, err)
	f.exec(t, `UPDATE users SET password_hash = ? WHERE id IN (9701, 9703)`, hash)
	f.panel.loginLimiter = newRateLimiter(10, time.Minute)
	path := func(id int64) string { return fmt.Sprintf("/api/v1/remote-backup/destinations/%d/passphrase", id) }
	right := `{"password":"the account password 1","code":""}`
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, path(f.own), `{"password":"another"}`), http.StatusForbidden, errCodePassphraseReauth)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, path(f.own), `{}`), http.StatusForbidden, errCodePassphraseReauth)
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, path(f.server), right), http.StatusNotFound, "")
	wantStatus(t, f.as(t, authzMatrixAdminID, http.MethodPost, path(f.own), right), http.StatusNotFound, "") // the customer's own place
	wantStatus(t, f.as(t, authzMatrixOutsiderID, http.MethodPost, path(f.own), right), http.StatusNotFound, "")
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodGet, path(f.own), ""), http.StatusMethodNotAllowed, "")
	got := f.as(t, authzMatrixCustomerID, http.MethodPost, path(f.own), right)
	wantStatus(t, got, http.StatusOK, "")
	if readRemoteAnswer(t, got.Body.Bytes())["passphrase"] != remoteTestPass || !strings.Contains(got.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("answer = %s, %v", got.Body.String(), got.Header())
	}
	if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'backup.remote.passphrase' AND user_id = 9703`) != 1 {
		t.Fatal("not in the activity log")
	}
	for range 20 {
		if got = f.as(t, authzMatrixCustomerID, http.MethodPost, path(f.own), `{"password":"guess"}`); got.Code == http.StatusTooManyRequests {
			return
		}
	}
	t.Fatal("guessing is not bounded")
}

// Bringing back from the place: what is missing is fetched, then slice 2's
// one path goes on under the same job.
func TestMailBackFromTheRemotePlace(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	f.nextDay()
	f.works()
	list := func(place int64, mailbox int) map[string]any {
		return f.page(t, authzMatrixCustomerID, fmt.Sprintf("%s?mailbox=%d&place=%d", backPath, mailbox, place))
	}
	page := list(f.own, nightBoxOne)
	copies := page["copies"].([]any)
	if len(copies) != 2 || copies[0].(map[string]any)["at"] != mailNightStamp(f.now) || page["places"].([]any)[0].(map[string]any)["id"] != float64(f.own) {
		t.Fatalf("copies = %v", page)
	}
	if got := list(0, nightBoxOne); len(got["copies"].([]any)) != 1 || len(got["places"].([]any)) != 1 {
		t.Fatalf("this server's copies = %v", got)
	}
	if got := list(f.server, nightBoxOne); len(got["copies"].([]any)) != 0 {
		t.Fatalf("copies of a place without any: %v", got)
	}
	first := mailNightStamp(f.now.Add(-24 * time.Hour))
	f.hold[transport.MailEngineFetch] = true
	job := f.start(t, authzMatrixCustomerID, fmt.Sprintf(`{"mailbox":9931,"until":%q,"place":%d}`, first, f.own))
	status := func() map[string]any {
		return f.page(t, authzMatrixCustomerID, backPath+"/status?job="+job)
	}
	wait := func(what string, done func() bool) {
		t.Helper()
		for i := 0; !done(); i++ {
			if i > 400 {
				t.Fatalf("%s did not happen", what)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	wait("fetching", func() bool { return status()["state"] == transport.MailBackFetching })
	var fetch transport.MailEngineRunRequest
	wait("the run", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		if len(f.runs) > 0 {
			fetch = f.runs[len(f.runs)-1]
		}
		return len(f.runs) > 0
	})
	if fetch.Work != transport.MailEngineFetch || fetch.Copy != remoteCopyID(first) || fetch.At != first || fetch.BackJob != job || fetch.Mailbox.AccountID != nightBoxOne {
		t.Fatalf("fetch = %+v", fetch)
	}
	f.set(func() { f.look = transport.MailBackLookRequest{} })
	f.mu.Lock()
	done := f.ended[fetch.RunID]
	done.Ended = true
	f.ended[fetch.RunID] = done
	f.hold = map[string]bool{}
	f.mu.Unlock()
	wait("the comparison", func() bool { return status()["state"] == transport.MailBackReady })
	f.set(func() {
		if f.look.JobID != job || !f.look.Fetched || len(f.look.Mailboxes) != 1 || f.look.Mailboxes[0].AccountID != nightBoxOne {
			t.Errorf("look = %+v", f.look)
		}
	})
	// Stopped while it is fetched.
	f.mu.Lock()
	f.hold[transport.MailEngineFetch] = true
	f.mu.Unlock()
	job = f.start(t, authzMatrixCustomerID, fmt.Sprintf(`{"mailbox":9931,"until":%q,"place":%d}`, first, f.own))
	wait("fetching", func() bool { return status()["state"] == transport.MailBackFetching })
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, backPath+"/stop", `{"job":"`+job+`"}`), http.StatusOK, "")
	wait("the stop", func() bool { return status()["code"] == transport.MailBackCodePerson })
	// The store is free again.
	if !holdMailRemoteStore(fetch.StoreNumber) {
		t.Fatal("the store is still held")
	}
	freeMailRemoteStore(fetch.StoreNumber)
	// A place the customer may not use is not named.
	got := f.as(t, authzMatrixCustomerID, http.MethodPost, backPath, fmt.Sprintf(`{"mailbox":9931,"until":%q,"place":%d}`, first, f.server))
	if !strings.Contains(got.Body.String(), transport.MailBackCodeNoCopy) {
		t.Fatalf("another place: %s", got.Body.String())
	}
}

// A mailbox that was deleted and made again at the same address starts with a
// store of its own; the earlier copies stay until a person removes them.
func TestMailRemoteCopiesOfADeletedMailboxStay(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	earlier := f.folder(t, nightBoxOne)
	f.exec(t, `DELETE FROM email_accounts WHERE id = ?`, nightBoxOne)
	f.exec(t, `INSERT INTO email_accounts (id, domain_id, address, password_hash, created_at) VALUES (9950, 9902, 'info@customer.matrix.test', 'x', '2026-12-24 10:00:00')`)
	f.nextDay()
	if next := f.folder(t, 9950); next == earlier || len(f.store.under(next+"/snapshots/")) != 1 || len(f.store.under(earlier+"/snapshots/")) != 1 {
		t.Fatalf("folders %s and %s", earlier, f.folder(t, 9950))
	}
	page := f.page(t, authzMatrixCustomerID, remotePath)
	if box := boxOf(t, page, "left", "info@customer.matrix.test"); box["state"] != "deleted" || box["copies"] != 1.0 {
		t.Fatalf("left = %v", box)
	}
	// "Bring mail back" of the new mailbox does not offer the earlier one's.
	if got := f.page(t, authzMatrixCustomerID, fmt.Sprintf("%s?mailbox=9950&place=%d", backPath, f.own)); len(got["copies"].([]any)) != 1 {
		t.Fatalf("copies = %v", got)
	}
	// One in use is not removed.
	living := boxOf(t, page, "mailboxes", "info@customer.matrix.test")["store"]
	wantStatus(t, f.as(t, authzMatrixCustomerID, http.MethodPost, remotePath+"/remove", fmt.Sprintf(`{"store":%v}`, living)), http.StatusConflict, errCodeMailRemoteInUse)
}

// What a restart of the panel left: its run is ended, its own lock taken
// back, another's left alone.
func TestMailRemoteAfterARestart(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.steps()
	folder := f.folder(t, nightBoxOne)
	mine, other := remoteCopyID("mine"), remoteCopyID("other")
	f.store.set(folder+"/locks/"+mine, "x")
	f.store.set(folder+"/locks/"+other, "x")
	f.exec(t, `UPDATE mail_remote_stores SET locks = ? WHERE account_id = ?`, mine, nightBoxOne)
	f.panel.noteMailEngineRun("abc", true)
	f.panel.noteMailEngineRun("def", true)
	f.panel.endEarlierMailEngineRuns(context.Background())
	if engine, err := f.panel.readMailRemoteEngine(context.Background()); err != nil || engine.Runs != "" || f.stops != 2 {
		t.Fatalf("runs %q, %d stops, %v", engine.Runs, f.stops, err)
	}
	f.nextDay()
	if got := f.store.under(folder + "/locks/"); !slices.Equal(got, []string{folder + "/locks/" + other}) {
		t.Fatalf("locks = %v", got)
	}
	if f.count(t, `SELECT COUNT(*) FROM mail_remote_stores WHERE account_id = ? AND locks = ? || '@' || ?`, nightBoxOne, mine, mailNightStamp(f.now)) != 1 {
		t.Fatal("the lock is not noted as taken back")
	}
}

// Turning off ends the run that goes on, and what is stored stays.
func TestMailRemoteTurningOffEndsTheRun(t *testing.T) {
	f := newMailRemoteFixture(t)
	f.run()
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
	f.hold[transport.MailEngineSend] = true
	ended := make(chan struct{})
	go func() { defer close(ended); f.steps() }()
	for i := 0; mailRemoteWorkNow().Work != transport.MailEngineSend; i++ {
		if i > 400 {
			t.Fatal("nothing is sent")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if box := boxOf(t, f.page(t, authzMatrixCustomerID, remotePath), "mailboxes", "info@customer.matrix.test"); box["state"] != "working" || box["work"] != transport.MailEngineSend {
		t.Fatalf("box = %v", box)
	}
	f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, false))
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the run goes on")
	}
	if f.stops == 0 {
		t.Fatal("the program was not ended")
	}
}

// Two servers with one place: each has its own folder, whatever their names.
func TestMailRemoteServersNeverShareAFolder(t *testing.T) {
	one, two := newMailRemoteFixture(t), newMailRemoteFixture(t)
	folders := []string{}
	for _, f := range []*mailRemoteFixture{one, two} {
		f.run()
		f.plan(t, authzMatrixCustomerID, f.body(f.own, 7, 4, true))
		folders = append(folders, f.folder(t, nightBoxOne))
	}
	if folders[0] == folders[1] {
		t.Fatalf("both use %s", folders[0])
	}
}

// Every reason belongs to a class and to somebody, and only what a new store
// can help offers one.
func TestMailRemoteReasons(t *testing.T) {
	for _, code := range []string{transport.MailEngineCodeMissing, transport.MailEngineCodeUnsupported, transport.MailEngineCodeNoPackage, transport.MailEngineCodeInstall,
		transport.MailEngineCodeBox, transport.MailEngineCodeMemory, transport.MailEngineCodeFailed} {
		if mailRemoteWho(code, false) != "administrator" || mailRemoteMayRenew(code) {
			t.Errorf("%s: %s", code, mailRemoteWho(code, false))
		}
	}
	for _, code := range []string{"REMOTE_CREDENTIALS", "REMOTE_FULL", transport.MailEngineCodePassphrase, transport.MailEngineCodeLocked} {
		if mailRemoteWho(code, false) != "place_owner" || mailRemoteWho(code, true) != "administrator" {
			t.Errorf("%s: %s", code, mailRemoteWho(code, false))
		}
	}
	for _, code := range []string{"REMOTE_CREDENTIALS", "REMOTE_UNREACHABLE", "REMOTE_INTEGRITY", mailRemoteCodeWaiting, mailRemoteCodeNoNight, transport.MailEngineCodeLocked} {
		if mailRemoteClass(code) == "" {
			t.Errorf("%s has no class", code)
		}
	}
}
