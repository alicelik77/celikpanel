package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	paneldb "github.com/alicelik/celikpanel/internal/db"
)

const (
	brakeTestRight = `Correct horse battery staple`
	brakeTestWrong = `Wrong horse battery staple`
)

// brakeTestClock is a clock a test moves by hand.
type brakeTestClock struct{ now atomic.Int64 }

func (c *brakeTestClock) read() time.Duration     { return time.Duration(c.now.Load()) }
func (c *brakeTestClock) advance(d time.Duration) { c.now.Add(int64(d)) }

func newBrakeTestPanel(t *testing.T) (*Panel, *paneldb.SQLiteDB, *core.User, *brakeTestClock) {
	t.Helper()
	panel, database, user := newTOTPSecurityPanel(t)
	clock := &brakeTestClock{}
	clock.advance(time.Hour)
	panel.signin.ready().strangers.clock = clock.read
	panel.signin.ready().known.clock = clock.read
	return panel, database, user, clock
}

// brakeTestAddress is a different address for every try, so that only the
// brake can refuse one.
var brakeTestAddress atomic.Int64

func nextBrakeTestAddress() string {
	n := brakeTestAddress.Add(1)
	return fmt.Sprintf("198.18.%d.%d:4000", n/250, n%250+1)
}

func brakeTestRequest(path, body string, cookies ...*http.Cookie) *http.Request {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.RemoteAddr = nextBrakeTestAddress()
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	return request
}

func brakeTestLogin(panel *Panel, username, password string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	body, _ := json.Marshal(loginRequest{Username: username, Password: password})
	recorder := httptest.NewRecorder()
	panel.handleLogin(recorder, brakeTestRequest("/api/v1/auth/login", string(body), cookies...))
	return recorder
}

func brakeAccount(t *testing.T, panel *Panel, username string) {
	t.Helper()
	for i := 0; i < signinBrakeTries; i++ {
		if got := brakeTestLogin(panel, username, brakeTestWrong); got.Code != http.StatusUnauthorized {
			t.Fatalf("wrong try %d: %d %s", i+1, got.Code, got.Body)
		}
	}
}

func requireBraked(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	if recorder.Code != http.StatusTooManyRequests || apiErrorCode(t, recorder) != errCodeSigninBraked {
		t.Fatalf("not braked: %d %s", recorder.Code, recorder.Body)
	}
	seconds, err := strconv.Atoi(recorder.Header().Get("Retry-After"))
	if err != nil || seconds < 1 || seconds > int(signinBrakeWindow/time.Second) {
		t.Fatalf("Retry-After %q", recorder.Header().Get("Retry-After"))
	}
	if len(recorder.Result().Cookies()) != 0 {
		t.Fatal("a braked sign-in set a cookie")
	}
}

func brakeAuditRows(t *testing.T, database *paneldb.SQLiteDB) (rows int, details string) {
	t.Helper()
	if err := database.GetDB().QueryRow(
		`SELECT COUNT(*), COALESCE(MAX(details), '') FROM audit_logs WHERE action = 'auth.login.braked'`).Scan(&rows, &details); err != nil {
		t.Fatal(err)
	}
	return rows, details
}

func waitForBrakeAudit(t *testing.T, database *paneldb.SQLiteDB, want int) string {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		rows, details := brakeAuditRows(t, database)
		if rows == want {
			return details
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d brake rows, want %d", rows, want)
		}
	}
}

// Many addresses against one account: the right password is refused too while
// the brake holds, the brake ends by itself, and it is recorded once.
func TestSigninBrakeHoldsOneAccountFromManyAddresses(t *testing.T) {
	panel, database, user, clock := newBrakeTestPanel(t)
	brakeAccount(t, panel, user.Username)
	for i := 0; i < 3; i++ {
		requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestWrong))
	}
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))
	details := waitForBrakeAudit(t, database, 1)
	if strings.Contains(details, "horse") || !strings.Contains(details, `"minutes":15`) {
		t.Fatalf("details %s", details)
	}

	clock.advance(signinBrakeWindow - time.Second)
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))
	clock.advance(time.Second)
	if got := brakeTestLogin(panel, user.Username, brakeTestRight); got.Code != http.StatusOK {
		t.Fatalf("after the brake: %d %s", got.Code, got.Body)
	}
	time.Sleep(50 * time.Millisecond)
	if rows, _ := brakeAuditRows(t, database); rows != 1 {
		t.Fatalf("%d brake rows, want 1", rows)
	}
}

// Only wrong tries count, they leave the count after the window, and a right
// sign-in neither counts nor clears.
func TestSigninBrakeCountsOnlyWrongTries(t *testing.T) {
	panel, _, user, clock := newBrakeTestPanel(t)
	for i := 0; i < signinBrakeTries-1; i++ {
		brakeTestLogin(panel, user.Username, brakeTestWrong)
	}
	for i := 0; i < 3; i++ {
		if got := brakeTestLogin(panel, user.Username, brakeTestRight); got.Code != http.StatusOK {
			t.Fatalf("right sign-in: %d %s", got.Code, got.Body)
		}
	}
	if got := brakeTestLogin(panel, user.Username, brakeTestWrong); got.Code != http.StatusUnauthorized {
		t.Fatalf("tenth wrong try: %d", got.Code)
	}
	// The right sign-ins did not clear the nine before them.
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))

	clock.advance(signinBrakeWindow)
	for i := 0; i < signinBrakeTries-1; i++ {
		brakeTestLogin(panel, user.Username, brakeTestWrong)
	}
	clock.advance(signinBrakeWindow)
	for i := 0; i < signinBrakeTries-1; i++ {
		if got := brakeTestLogin(panel, user.Username, brakeTestWrong); got.Code != http.StatusUnauthorized {
			t.Fatalf("old tries were still counted: %d", got.Code)
		}
	}
}

// A name that belongs to nobody answers exactly as an account's does, before
// and during the brake, and is not written to the record.
func TestSigninBrakeUnknownNameIsTheSame(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	answer := func(name string) (answers []string) {
		for i := 0; i < signinBrakeTries+2; i++ {
			got := brakeTestLogin(panel, name, brakeTestWrong)
			answers = append(answers, fmt.Sprint(got.Code, got.Header(), got.Body.String()))
		}
		return answers
	}
	known, unknown := answer(user.Username), answer("nobody-here")
	for i := range known {
		if known[i] != unknown[i] {
			t.Fatalf("try %d differs:\n%s\n%s", i+1, known[i], unknown[i])
		}
	}
	if !strings.Contains(unknown[signinBrakeTries], errCodeSigninBraked) {
		t.Fatalf("the unknown name was not braked: %s", unknown[signinBrakeTries])
	}
	waitForBrakeAudit(t, database, 1)
	time.Sleep(50 * time.Millisecond)
	if rows, _ := brakeAuditRows(t, database); rows != 1 {
		t.Fatalf("%d brake rows, want the account's one", rows)
	}
}

// Another spelling never reaches the account, so it gives no extra try.
func TestSigninBrakeSpellingGivesNoExtraTry(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	brakeAccount(t, panel, user.Username)
	for _, name := range []string{strings.ToUpper(user.Username), " " + user.Username, user.Username + " ", user.Username + "\x00", user.Username + "\t"} {
		if got := brakeTestLogin(panel, name, brakeTestRight); got.Code != http.StatusUnauthorized {
			t.Fatalf("%q with the right password: %d", name, got.Code)
		}
	}
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))
}

// Wrong tries sent together never pass the limit.
func TestSigninBrakeParallelTriesDoNotPassTheLimit(t *testing.T) {
	brake := newSigninBrake(signinBrakeSlots)
	var admitted, began atomic.Int64
	var wait sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 200; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			if try, _ := brake.take("someone"); try != nil {
				admitted.Add(1)
				time.Sleep(time.Millisecond)
				if try.wrong() {
					began.Add(1)
				}
				try.release()
			}
		}()
	}
	close(start)
	wait.Wait()
	if admitted.Load() != signinBrakeTries || began.Load() != 1 {
		t.Fatalf("admitted %d, brakes begun %d", admitted.Load(), began.Load())
	}
}

// Every place filled with invented names: memory stays at its ceiling and the
// braked name stays braked.
func TestSigninBrakeFullTableKeepsTheBraked(t *testing.T) {
	const places = 64
	brake := newSigninBrake(places)
	for i := 0; i < signinBrakeTries; i++ {
		try, _ := brake.take("real")
		try.wrong()
	}
	for i := 0; i < 20*places; i++ {
		if try, _ := brake.take(fmt.Sprint("invented-", i)); try != nil {
			try.wrong()
		}
	}
	if len(brake.slots) > places {
		t.Fatalf("%d places kept, the ceiling is %d", len(brake.slots), places)
	}
	if try, wait := brake.take("real"); try != nil || wait <= 0 {
		t.Fatal("invented names freed the braked one")
	}
	// What is over is forgotten.
	clock := &brakeTestClock{}
	clock.advance(24 * time.Hour)
	brake.clock = clock.read
	try, _ := brake.take("real")
	try.release()
	if len(brake.slots) > 1 {
		t.Fatalf("%d places kept after the window", len(brake.slots))
	}
}

// The address limit's table has a ceiling too: a new address then passes
// uncounted, and one at its limit stays refused.
func TestSigninAddressLimitCeiling(t *testing.T) {
	limiter := newRateLimiter(2, time.Minute)
	for i := 0; i < 2; i++ {
		if !limiter.allowUpTo(3, "busy") {
			t.Fatal("refused early")
		}
	}
	for i := 0; i < 50; i++ {
		if !limiter.allowUpTo(3, fmt.Sprint("other-", i)) {
			t.Fatal("a new address was refused")
		}
	}
	if len(limiter.hits) != 3 || limiter.allowUpTo(3, "busy") {
		t.Fatalf("%d addresses kept; or the busy one was freed", len(limiter.hits))
	}
}

func TestSigninPasswordDoorIsBounded(t *testing.T) {
	door := newSigninDoor(2, 0, 1, 20*time.Millisecond)
	leave := door.enter(t.Context(), false)
	if leave == nil || door.enter(t.Context(), false) == nil {
		t.Fatal("the door refused a free place")
	}
	if door.enter(t.Context(), false) != nil {
		t.Fatal("a third check ran")
	}
	door.wait = time.Minute
	entered := make(chan bool)
	go func() { entered <- door.enter(t.Context(), false) != nil }()
	for len(door.waiting) == 0 {
		time.Sleep(time.Millisecond)
	}
	if door.enter(t.Context(), false) != nil { // the queue is full: refused at once
		t.Fatal("the queue has no bound")
	}
	leave()
	if !<-entered {
		t.Fatal("the waiting check did not get the free place")
	}
}

// A sign-in the server had no room to check answers 503 and costs no try.
func TestSigninBusyIsNotAWrongTry(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	guard := panel.signin.ready()
	open := guard.door
	guard.door = newSigninDoor(0, 0, 0, time.Millisecond)
	for i := 0; i < signinBrakeTries+2; i++ {
		got := brakeTestLogin(panel, user.Username, brakeTestWrong)
		if got.Code != http.StatusServiceUnavailable || apiErrorCode(t, got) != errCodeSigninBusy || got.Header().Get("Retry-After") != "3" {
			t.Fatalf("busy: %d %s", got.Code, got.Body)
		}
	}
	guard.door = open
	if got := brakeTestLogin(panel, user.Username, brakeTestRight); got.Code != http.StatusOK {
		t.Fatalf("a busy door cost a try: %d", got.Code)
	}
}

func TestSigninAddressLimitAnswersWithTheWait(t *testing.T) {
	panel, _, _, _ := newBrakeTestPanel(t)
	panel.loginLimiter = newRateLimiter(1, 5*time.Minute)
	try := func(address string) *httptest.ResponseRecorder {
		request := brakeTestRequest("/api/v1/auth/login", `{"username":"a","password":"b"}`)
		request.RemoteAddr = address
		recorder := httptest.NewRecorder()
		panel.handleLogin(recorder, request)
		return recorder
	}
	try("[2001:db8:1:2::1]:1000")
	got := try("[2001:db8:1:2:ffff::9]:2000") // the same /64
	if got.Code != http.StatusTooManyRequests || apiErrorCode(t, got) != errCodeSigninAddressLimit {
		t.Fatalf("same /64: %d %s", got.Code, got.Body)
	}
	if seconds, _ := strconv.Atoi(got.Header().Get("Retry-After")); seconds < 295 || seconds > 300 {
		t.Fatalf("Retry-After %q", got.Header().Get("Retry-After"))
	}
	if got := try("[2001:db8:1:3::1]:1000"); got.Code != http.StatusUnauthorized {
		t.Fatalf("another /64: %d", got.Code)
	}
}

func TestSigninAddressKey(t *testing.T) {
	for remote, want := range map[string]string{
		"192.0.2.7:1234":                 "192.0.2.7",
		"[::ffff:192.0.2.7]:1234":        "192.0.2.7",
		"[2001:db8:1:2:3:4:5:6]:1234":    "2001:db8:1:2::/64",
		"[2001:db8:1:2:ffff::1]:1234":    "2001:db8:1:2::/64",
		"[2001:db8:1:3::1]:1234":         "2001:db8:1:3::/64",
		"[fe80::1%eth0]:1234":            "fe80::/64",
		"something that is no address:1": "something that is no address",
	} {
		request := httptest.NewRequest(http.MethodPost, "/", nil)
		request.RemoteAddr = remote
		if got := signinAddressKey(request); got != want {
			t.Errorf("%s: %q, want %q", remote, got, want)
		}
	}
	// The record of actions keeps the whole address.
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.RemoteAddr = "[2001:db8:1:2:3:4:5:6]:1234"
	if got := clientIP(request); got != "2001:db8:1:2:3:4:5:6" {
		t.Fatalf("clientIP changed: %q", got)
	}
}

// brakeTestSecondStep signs in with the right password and sends the body made
// from the pending token to the second step.
func brakeTestSecondStep(t *testing.T, panel *Panel, username, field, code string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	first := brakeTestLogin(panel, username, brakeTestRight, cookies...)
	if first.Code != http.StatusOK {
		return first
	}
	var answer struct {
		PendingToken string `json:"pending_token"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &answer); err != nil || answer.PendingToken == "" {
		t.Fatalf("no second step: %s", first.Body)
	}
	recorder := httptest.NewRecorder()
	panel.handleLoginTOTP(recorder, brakeTestRequest("/api/v1/auth/login/totp",
		fmt.Sprintf(`{"pending_token":%q,%q:%q}`, answer.PendingToken, field, code), cookies...))
	return recorder
}

// Wrong second-step codes and wrong recovery codes count together with wrong
// passwords; a pending second step is refused while the brake holds.
func TestSigninBrakeCountsTheSecondStep(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	isolatePendingLogins(t)
	state, secret := enableTOTPForSecurityTest(t, panel, database, user.ID)
	pending, err := newPendingToken(state)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		if got := brakeTestSecondStep(t, panel, user.Username, "code", "abcdef"); got.Code != http.StatusUnauthorized {
			t.Fatalf("wrong code: %d %s", got.Code, got.Body)
		}
	}
	for i := 0; i < 4; i++ {
		if got := brakeTestSecondStep(t, panel, user.Username, "recovery_code", "AAAA-AAAA-AAAA-AAAA"); got.Code != http.StatusUnauthorized {
			t.Fatalf("wrong recovery code: %d %s", got.Code, got.Body)
		}
	}
	for i := 0; i < 2; i++ {
		brakeTestLogin(panel, user.Username, brakeTestWrong)
	}
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))
	requireBraked(t, completePendingTOTPForSecurityTest(panel, pending, totpCodeForSecurityTest(t, secret)))
	waitForBrakeAudit(t, database, 1)
}

// knownBrowserCookie is the known-browser cookie an answer set, or nil.
func knownBrowserCookie(panel *Panel, recorder *httptest.ResponseRecorder) *http.Cookie {
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == panel.knownBrowserCookieNameInUse() && cookie.Value != "" {
			return cookie
		}
	}
	return nil
}

func brakeTestKnownBrowser(t *testing.T, panel *Panel, username string) *http.Cookie {
	t.Helper()
	got := brakeTestLogin(panel, username, brakeTestRight)
	cookie := knownBrowserCookie(panel, got)
	if got.Code != http.StatusOK || cookie == nil {
		t.Fatalf("a full sign-in gave no known-browser cookie: %d %s", got.Code, got.Body)
	}
	return cookie
}

// While strangers are braked a known browser gets in with the right password
// only, and it has the same limit, by itself: one copied cookie uses up its own
// tries and no other browser's.
func TestKnownBrowserGetsInWhileStrangersAreBraked(t *testing.T) {
	panel, database, user, clock := newBrakeTestPanel(t)
	first := brakeTestKnownBrowser(t, panel, user.Username)
	second := brakeTestKnownBrowser(t, panel, user.Username)
	brakeAccount(t, panel, user.Username)
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))

	if got := brakeTestLogin(panel, user.Username, brakeTestRight, first); got.Code != http.StatusOK {
		t.Fatalf("known browser: %d %s", got.Code, got.Body)
	}
	panel.loginLimiter = newRateLimiter(1000, time.Minute)
	for i := 0; i < signinBrakeTries; i++ {
		if got := brakeTestLogin(panel, user.Username, brakeTestWrong, first); got.Code != http.StatusUnauthorized {
			t.Fatalf("known browser, wrong try %d: %d", i+1, got.Code)
		}
	}
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight, first))
	if got := brakeTestLogin(panel, user.Username, brakeTestRight, second); got.Code != http.StatusOK {
		t.Fatalf("the other known browser: %d", got.Code)
	}
	waitForBrakeAudit(t, database, 2)
	clock.advance(signinBrakeWindow)
	if got := brakeTestLogin(panel, user.Username, brakeTestRight, first); got.Code != http.StatusOK {
		t.Fatalf("known browser after its brake: %d", got.Code)
	}
}

// A mark that is not this account's, not of this epoch, not signed by this
// panel, ended, or sent twice is no mark.
func TestKnownBrowserMarkThatDoesNotCount(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	good := brakeTestKnownBrowser(t, panel, user.Username)
	other := &core.User{Username: "other-user", PasswordHash: user.PasswordHash, Email: "other@example.test", Role: "customer", Status: "active"}
	if err := panel.users.Create(t.Context(), other); err != nil {
		t.Fatal(err)
	}
	brakeAccount(t, panel, user.Username)
	brakeAccount(t, panel, other.Username)
	changed := func(change func(string) string) *http.Cookie {
		return &http.Cookie{Name: good.Name, Value: change(good.Value)}
	}
	forOther := changed(func(v string) string {
		_, rest, _ := strings.Cut(v, ".")
		return fmt.Sprintf("%d.%s", other.ID, rest)
	})
	// The attempts below would end at the address limit, not at the brake, if
	// they were counted as one address; every one has its own.
	for name, try := range map[string]struct {
		username string
		cookies  []*http.Cookie
	}{
		"another account's":     {other.Username, []*http.Cookie{good}},
		"rewritten for another": {other.Username, []*http.Cookie{forOther}},
		"mac changed":           {user.Username, []*http.Cookie{changed(func(v string) string { return v[:len(v)-1] + "x" })}},
		"end changed":           {user.Username, []*http.Cookie{changed(func(v string) string { return strings.Replace(v, ".0.", ".0.9", 1) })}},
		"no mac":                {user.Username, []*http.Cookie{changed(func(v string) string { return v[:strings.LastIndex(v, ".")] })}},
		"nonsense":              {user.Username, []*http.Cookie{changed(func(string) string { return "~~.~1.2.3.4" })}},
		"sent twice":            {user.Username, []*http.Cookie{good, good}},
		"two of the name":       {user.Username, []*http.Cookie{{Name: good.Name, Value: "planted"}, good}},
	} {
		t.Run(name, func(t *testing.T) {
			requireBraked(t, brakeTestLogin(panel, try.username, brakeTestRight, try.cookies...))
		})
	}
	if got := brakeTestLogin(panel, user.Username, brakeTestRight, good); got.Code != http.StatusOK {
		t.Fatalf("the good mark: %d", got.Code)
	}

	guard := panel.signin.ready()
	guard.wallClock = func() time.Time { return time.Now().Add(knownBrowserLife - time.Minute) }
	if len(panel.knownBrowsers(brakeTestRequest("/", "", good))) != 1 {
		t.Fatal("the mark ended early")
	}
	guard.wallClock = func() time.Time { return time.Now().Add(knownBrowserLife + time.Second) }
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight, good))
	guard.wallClock = time.Now

	if _, err := database.GetDB().Exec(`UPDATE users SET auth_epoch = auth_epoch + 1 WHERE id = ?`, user.ID); err != nil {
		t.Fatal(err)
	}
	brakeAccount(t, panel, user.Username)
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight, good))
}

// A cookie sent twice never refuses a sign-in that is otherwise fine.
func TestKnownBrowserCookieTwiceStillSignsIn(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	good := brakeTestKnownBrowser(t, panel, user.Username)
	if got := brakeTestLogin(panel, user.Username, brakeTestRight, good, good); got.Code != http.StatusOK {
		t.Fatalf("sent twice: %d %s", got.Code, got.Body)
	}
}

// The cookie's form, and that it is never a sign-in: neither alone nor in
// place of the second step.
func TestKnownBrowserCookieIsNoSignin(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	isolatePendingLogins(t)
	panel.secureCookies = true
	cookie := brakeTestKnownBrowser(t, panel, user.Username)
	if cookie.Name != "__Host-celikpanel_known_browser" || !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" ||
		cookie.Domain != "" || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 180*24*3600 {
		t.Fatalf("cookie %+v", cookie)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	panel.requireAuth(http.HandlerFunc(panel.handleMe)).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("the cookie alone: %d", recorder.Code)
	}

	_, secret := enableTOTPForSecurityTest(t, panel, database, user.ID)
	first := brakeTestLogin(panel, user.Username, brakeTestRight, cookie)
	if !strings.Contains(first.Body.String(), "totp_required") || len(first.Result().Cookies()) != 0 {
		t.Fatalf("the second step was skipped, or half a sign-in was marked: %s %v", first.Body, first.Result().Cookies())
	}
	if got := brakeTestSecondStep(t, panel, user.Username, "code", "abcdef", cookie); knownBrowserCookie(panel, got) != nil {
		t.Fatal("a wrong code was marked")
	}
	got := brakeTestSecondStep(t, panel, user.Username, "code", totpCodeForSecurityTest(t, secret))
	if got.Code != http.StatusOK || knownBrowserCookie(panel, got) == nil {
		t.Fatalf("a full two-step sign-in was not marked: %d %s", got.Code, got.Body)
	}
}

// Both steps let the known browser through while strangers are braked.
func TestKnownBrowserPassesBothSteps(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	isolatePendingLogins(t)
	_, secret := enableTOTPForSecurityTest(t, panel, database, user.ID)
	cookie := knownBrowserCookie(panel, brakeTestSecondStep(t, panel, user.Username, "code", totpCodeForSecurityTest(t, secret)))
	brakeAccount(t, panel, user.Username)
	if got := brakeTestSecondStep(t, panel, user.Username, "code", totpCodeForSecurityTest(t, secret), cookie); got.Code != http.StatusOK {
		t.Fatalf("known browser: %d %s", got.Code, got.Body)
	}
}

// The cookie keeps the marks of the last few accounts, never two of one.
func TestKnownBrowserCookieHoldsSeveralAccounts(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	cookie := brakeTestKnownBrowser(t, panel, user.Username)
	for i := 0; i < knownBrowserMarks+2; i++ {
		request := brakeTestRequest("/", "", cookie)
		recorder := httptest.NewRecorder()
		panel.markKnownBrowser(recorder, request, 1000+i%5, 7)
		cookie = knownBrowserCookie(panel, recorder)
		known := panel.knownBrowsers(brakeTestRequest("/", "", cookie))
		if len(known) != min(i+2, knownBrowserMarks) || known[0].userID != 1000+i%5 {
			t.Fatalf("after %d: %+v", i, known)
		}
		if (i < knownBrowserMarks-1) != (knownBrowserOf(known, user.ID, 0) != nil) {
			t.Fatalf("after %d the first account's mark is wrong: %+v", i, known)
		}
	}
}

// A new password set outside this process, as the server command does
// (admin_cli.go), ends the strangers' brake: the new password works at once
// from a browser the account does not know.
func TestNewPasswordEndsTheOldCount(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	brakeAccount(t, panel, user.Username)
	requireBraked(t, brakeTestLogin(panel, user.Username, brakeTestRight))
	const fresh = `Another horse battery staple`
	hash, err := auth.HashPassword(fresh)
	if err != nil {
		t.Fatal(err)
	}
	user.PasswordHash = hash
	if err := panel.users.UpdateAndRevokeSessions(t.Context(), user); err != nil {
		t.Fatal(err)
	}
	if got := brakeTestLogin(panel, user.Username, fresh); got.Code != http.StatusOK {
		t.Fatalf("the new password: %d %s", got.Code, got.Body)
	}
	// The new count is a full one.
	brakeAccount(t, panel, user.Username)
	requireBraked(t, brakeTestLogin(panel, user.Username, fresh))
	waitForBrakeAudit(t, database, 2)
}

// Every one-use link that sets a password makes the browser a known one, so
// it gets in during an attack that starts again at once.
func TestPasswordLinkMakesTheBrowserKnown(t *testing.T) {
	for _, purpose := range []string{accountLinkPasswordReset, accountLinkInvitation} {
		for _, delivery := range []string{accountLinkDeliveryEmail, accountLinkDeliveryLink} {
			t.Run(purpose+" "+delivery, func(t *testing.T) {
				panel, database, user, _ := newBrakeTestPanel(t)
				resetAccountRecoveryLimiters()
				t.Cleanup(resetAccountRecoveryLimiters)
				token, _, _, err := issueAccountLink(t.Context(), database.GetDB(), purpose, user.ID, user.Email, 0, delivery, 0, time.Hour)
				if err != nil {
					t.Fatal(err)
				}
				brakeAccount(t, panel, user.Username)
				const fresh = `Another horse battery staple!`
				recorder := httptest.NewRecorder()
				panel.handleSetPasswordByLink(recorder, brakeTestRequest("/", fmt.Sprintf(`{"token":%q,"new_password":%q}`, token, fresh)), purpose)
				cookie := knownBrowserCookie(panel, recorder)
				if recorder.Code != http.StatusOK || cookie == nil {
					t.Fatalf("link: %d %s", recorder.Code, recorder.Body)
				}
				brakeAccount(t, panel, user.Username)
				requireBraked(t, brakeTestLogin(panel, user.Username, fresh))
				if got := brakeTestLogin(panel, user.Username, fresh, cookie); got.Code != http.StatusOK {
					t.Fatalf("the browser that finished the link: %d %s", got.Code, got.Body)
				}
			})
		}
	}
}

// Setting a password through a link: a link that opens nothing never makes the
// panel hash one, a full door answers "busy" and leaves the link as it was, and
// neither the sign-in's load nor the links' keeps the other out. A signed-in
// person's own password change stands at neither door.
func TestPasswordLinkHashesBehindItsOwnDoor(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	resetAccountRecoveryLimiters()
	t.Cleanup(resetAccountRecoveryLimiters)
	guard := panel.signin.ready()
	open := guard.linkDoor
	if cap(open.places) != linkDoorRunning || cap(open.waiting) != signinDoorWaiting || cap(open.reserved) != 0 || open.wait != signinDoorWait {
		t.Fatalf("the links' door: %d %d %d %s", cap(open.places), cap(open.waiting), cap(open.reserved), open.wait)
	}
	full := func() *signinDoor { return newSigninDoor(0, 0, 0, time.Millisecond) }
	const fresh = `Another horse battery staple!`
	set := func(purpose, token string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		panel.handleSetPasswordByLink(recorder, brakeTestRequest("/", fmt.Sprintf(`{"token":%q,"new_password":%q}`, token, fresh)), purpose)
		return recorder
	}
	for _, purpose := range []string{accountLinkPasswordReset, accountLinkInvitation} {
		var epoch int64
		if err := database.GetDB().QueryRow(`SELECT auth_epoch FROM users WHERE id = ?`, user.ID).Scan(&epoch); err != nil {
			t.Fatal(err)
		}
		token, _, _, err := issueAccountLink(t.Context(), database.GetDB(), purpose, user.ID, user.Email, epoch, accountLinkDeliveryLink, 0, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		guard.linkDoor = full()
		// A made-up link is refused as one, before the door.
		if got := set(purpose, strings.Repeat("A", 43)); got.Code != http.StatusGone {
			t.Fatalf("%s: a made-up link came to the door: %d %s", purpose, got.Code, got.Body)
		}
		got := set(purpose, token)
		if got.Code != http.StatusServiceUnavailable || apiErrorCode(t, got) != errCodeAccountPasswordBusy ||
			got.Header().Get("Retry-After") != "3" || got.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: busy: %d %v %s", purpose, got.Code, got.Header(), got.Body)
		}
		// The sign-in is not touched by it.
		if got := brakeTestLogin(panel, user.Username, brakeTestWrong); got.Code != http.StatusUnauthorized {
			t.Fatalf("%s: a sign-in beside full links: %d", purpose, got.Code)
		}
		// The link still works, also while the sign-in's door is full.
		signins := guard.door
		guard.linkDoor, guard.door = open, full()
		if got := set(purpose, token); got.Code != http.StatusOK {
			t.Fatalf("%s: the link after busy: %d %s", purpose, got.Code, got.Body)
		}
		guard.door = signins
	}

	// Both doors full of strangers: the own password still changes.
	guard.door, guard.linkDoor = full(), full()
	request := brakeTestRequest("/", fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, fresh, `Yet another horse battery!`))
	request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: user.ID}))
	recorder := httptest.NewRecorder()
	panel.handleChangeOwnPassword(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("own password under load: %d %s", recorder.Code, recorder.Body)
	}
}

// "Forgot password" and the links, of accounts and of mailboxes, count an IPv6
// address by its /64, as the sign-in does.
func TestRecoveryLimitsCountTheAddressBlock(t *testing.T) {
	panel, _, _, _ := newBrakeTestPanel(t)
	resetAccountRecoveryLimiters()
	resetMailboxRecoveryLimiters()
	t.Cleanup(resetAccountRecoveryLimiters)
	t.Cleanup(resetMailboxRecoveryLimiters)
	ask := func(handler http.HandlerFunc, method, address string) int {
		request := httptest.NewRequest(method, "/", strings.NewReader("{"))
		request.RemoteAddr = address
		recorder := httptest.NewRecorder()
		handler(recorder, request)
		return recorder.Code
	}
	for name, one := range map[string]struct {
		method  string
		handler http.HandlerFunc
		limiter *rateLimiter
	}{
		"mail status":     {http.MethodGet, panel.handleAccountMailStatus, recoveryLinkLimiter},
		"forgot password": {http.MethodPost, panel.handleRecoveryRequest, recoveryRequestLimiter},
		"link":            {http.MethodPost, panel.handleRecoveryLink, recoveryLinkLimiter},
		"reset":           {http.MethodPost, panel.handleRecoveryReset, recoveryLinkLimiter},
		"invitation":      {http.MethodPost, panel.handleRecoveryAcceptInvitation, recoveryLinkLimiter},
		"confirm address": {http.MethodPost, panel.handleRecoveryVerifyEmail, recoveryLinkLimiter},
		"mailbox forgot":  {http.MethodPost, panel.handleMailboxRecoveryRequest, mailboxRecoveryRequestLimiter},
		"mailbox confirm": {http.MethodPost, panel.handleMailboxRecoveryConfirm, mailboxRecoveryLinkLimiter},
		"mailbox link":    {http.MethodPost, panel.handleMailboxRecoveryLink, mailboxRecoveryLinkLimiter},
		"mailbox reset":   {http.MethodPost, panel.handleMailboxRecoveryReset, mailboxRecoveryLinkLimiter},
	} {
		one.limiter.reset()
		for i := 0; i < one.limiter.limit; i++ {
			if got := ask(one.handler, one.method, fmt.Sprintf("[2001:db8:1:2::%x]:1000", i+1)); got == http.StatusTooManyRequests {
				t.Fatalf("%s: refused at %d", name, i+1)
			}
		}
		if got := ask(one.handler, one.method, "[2001:db8:1:2:ffff::9]:2000"); got != http.StatusTooManyRequests {
			t.Errorf("%s: a new address of the same /64 passed: %d", name, got)
		}
		if got := ask(one.handler, one.method, "[2001:db8:1:3::1]:1000"); got == http.StatusTooManyRequests {
			t.Errorf("%s: another /64 was refused", name)
		}
	}
}

// The limit per address and the password door keep a place for the known
// browser; for everybody else, also with a mark that does not count, the limit
// per address still comes before the password check.
func TestKnownBrowserPassesTheAddressLimitAndTheDoor(t *testing.T) {
	panel, database, user, _ := newBrakeTestPanel(t)
	cookie := brakeTestKnownBrowser(t, panel, user.Username)
	panel.loginLimiter = newRateLimiter(3, time.Minute)
	from := func(username, password string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		body, _ := json.Marshal(loginRequest{Username: username, Password: password})
		request := brakeTestRequest("/api/v1/auth/login", string(body), cookies...)
		request.RemoteAddr = "192.0.2.50:4000"
		recorder := httptest.NewRecorder()
		panel.handleLogin(recorder, request)
		return recorder
	}
	limited := func(got *httptest.ResponseRecorder) {
		t.Helper()
		if got.Code != http.StatusTooManyRequests || apiErrorCode(t, got) != errCodeSigninAddressLimit {
			t.Fatalf("the address limit did not hold: %d %s", got.Code, got.Body)
		}
	}
	for i := 0; i < 3; i++ {
		from("somebody", brakeTestWrong)
	}
	limited(from(user.Username, brakeTestRight))
	if got := from(user.Username, brakeTestRight, cookie); got.Code != http.StatusOK {
		t.Fatalf("known browser behind a used-up address: %d %s", got.Code, got.Body)
	}

	// All ordinary places at the door are taken: no stranger is checked. The
	// limited ones are refused before they ever come to the door.
	guard := panel.signin.ready()
	guard.door = newSigninDoor(1, 1, 1, 20*time.Millisecond)
	if guard.door.enter(t.Context(), false) == nil {
		t.Fatal("no place")
	}
	limited(from(user.Username, brakeTestRight))
	limited(from("nobody-here", brakeTestRight, cookie)) // a mark, but not of that name
	forged := &http.Cookie{Name: cookie.Name, Value: cookie.Value + "0"}
	limited(from(user.Username, brakeTestRight, forged))
	if got := brakeTestLogin(panel, user.Username, brakeTestRight); got.Code != http.StatusServiceUnavailable {
		t.Fatalf("stranger at the full door: %d", got.Code)
	}
	if got := from(user.Username, brakeTestRight, cookie); got.Code != http.StatusOK {
		t.Fatalf("known browser at the full door: %d %s", got.Code, got.Body)
	}
	// Its own limit is the same three.
	if got := from(user.Username, brakeTestRight, cookie); got.Code != http.StatusOK {
		t.Fatalf("known browser, third: %d", got.Code)
	}
	limited(from(user.Username, brakeTestRight, cookie))

	// An older epoch's mark is no mark either.
	if _, err := database.GetDB().Exec(`UPDATE users SET auth_epoch = auth_epoch + 1`); err != nil {
		t.Fatal(err)
	}
	limited(from(user.Username, brakeTestRight, cookie))
}

// With a mark of some account in the browser, an unknown name still answers as
// a known one does.
func TestKnownBrowserOfAnotherAccountTellsNothing(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	other := &core.User{Username: "other-user", PasswordHash: user.PasswordHash, Email: "other@example.test", Role: "customer", Status: "active"}
	if err := panel.users.Create(t.Context(), other); err != nil {
		t.Fatal(err)
	}
	cookie := brakeTestKnownBrowser(t, panel, user.Username)
	for i := 0; i < signinBrakeTries+2; i++ {
		known := brakeTestLogin(panel, other.Username, brakeTestWrong, cookie)
		unknown := brakeTestLogin(panel, "nobody-here", brakeTestWrong, cookie)
		if known.Code != unknown.Code || known.Body.String() != unknown.Body.String() || fmt.Sprint(known.Header()) != fmt.Sprint(unknown.Header()) {
			t.Fatalf("try %d: %d %s / %d %s", i+1, known.Code, known.Body, unknown.Code, unknown.Body)
		}
	}
}

// A change the person makes in this browser that raises the epoch gives it a
// new mark; "Log in as" never does.
func TestKnownBrowserIsRenewedWithTheEpoch(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	cookie := brakeTestKnownBrowser(t, panel, user.Username)
	caller := &Caller{ID: user.ID, Role: roleCustomer}
	send := func(handler func(http.ResponseWriter, *http.Request), body string) *httptest.ResponseRecorder {
		t.Helper()
		request := brakeTestRequest("/", body, cookie)
		request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		recorder := httptest.NewRecorder()
		handler(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%d %s", recorder.Code, recorder.Body)
		}
		return recorder
	}
	renewed := func(recorder *httptest.ResponseRecorder) {
		t.Helper()
		row, err := panel.users.GetByID(t.Context(), user.ID)
		if err != nil {
			t.Fatal(err)
		}
		if knownBrowserOf(panel.knownBrowsers(brakeTestRequest("/", "", cookie)), user.ID, row.AuthEpoch) != nil {
			t.Fatal("the epoch did not rise")
		}
		cookie = knownBrowserCookie(panel, recorder)
		if cookie == nil || knownBrowserOf(panel.knownBrowsers(brakeTestRequest("/", "", cookie)), user.ID, row.AuthEpoch) == nil {
			t.Fatal("no mark at the new epoch")
		}
	}
	twoStep := func(handle func(http.ResponseWriter, *http.Request, int)) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) { handle(w, r, user.ID) }
	}
	setup := send(twoStep(panel.handle2FASetup), fmt.Sprintf(`{"password":%q}`, brakeTestRight))
	renewed(setup)
	var made struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(setup.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	withCode := func() string {
		return fmt.Sprintf(`{"password":%q,"code":%q}`, brakeTestRight, totpCodeForSecurityTest(t, made.Secret))
	}
	renewed(send(twoStep(panel.handle2FAEnable), withCode()))
	renewed(send(twoStep(panel.handle2FADisable), withCode()))
	caller.ImpersonatorID = 99
	if got := send(twoStep(panel.handle2FASetup), fmt.Sprintf(`{"password":%q}`, brakeTestRight)); knownBrowserCookie(panel, got) != nil {
		t.Fatal(`"Log in as" marked the operator's browser`)
	}
	caller.ImpersonatorID = 0
	const fresh = `Another horse battery staple!`
	renewed(send(panel.handleChangeOwnPassword, fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, brakeTestRight, fresh)))
	if got := brakeTestLogin(panel, user.Username, fresh, cookie); got.Code != http.StatusOK {
		t.Fatalf("after the change: %d", got.Code)
	}
}

// Opening "Log in as" gives the operator's browser no mark of the customer.
func TestLogInAsDoesNotMarkTheBrowser(t *testing.T) {
	panel, _, user, _ := newBrakeTestPanel(t)
	operator := &core.User{Username: "operator", PasswordHash: user.PasswordHash, Email: "operator@example.test", Role: "admin", Status: "active"}
	if err := panel.users.Create(t.Context(), operator); err != nil {
		t.Fatal(err)
	}
	cookie := brakeTestKnownBrowser(t, panel, operator.Username)
	request := brakeTestRequest("/", "", cookie)
	recorder := httptest.NewRecorder()
	panel.handleImpersonate(recorder, request, &Caller{ID: operator.ID, Role: roleAdmin}, user)
	if recorder.Code != http.StatusOK {
		t.Fatalf("log in as: %d %s", recorder.Code, recorder.Body)
	}
	for _, set := range recorder.Result().Cookies() {
		if set.Name == panel.knownBrowserCookieNameInUse() {
			t.Fatalf("the browser was marked: %v", set)
		}
	}
	if knownBrowserOf(panel.knownBrowsers(request), user.ID, 0) != nil {
		t.Fatal("the operator's mark counts for the customer")
	}
}
