package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/auth"
)

// The brake on the panel's own sign-in (25 December 2026).
//
// The limit per client address (loginLimiter) does not see one account being
// guessed from many addresses. The brake counts per user name, from
// everywhere, and only WRONG tries: a wrong password, a wrong second-step
// code, a wrong recovery code. After signinBrakeTries wrong ones within
// signinBrakeWindow that name is braked for one signinBrakeWindow and then
// free again by itself; nobody unlocks anything. A right sign-in clears
// nothing.
//
//   - A try is taken before it is checked and settled afterwards, so tries sent
//     together cannot pass the limit while the count is still low.
//   - An account's count is bound to its auth epoch, read with the user row the
//     sign-in loads anyway: a new password, whoever sets it (also the server
//     command, a process of its own), starts a new count.
//   - The count is on the name exactly as it was typed, because the lookup
//     compares it exactly (users.username, binary comparison): another
//     spelling never reaches the account. A name that belongs to nobody is
//     counted, braked and answered the same way.
//   - Counts live in a fixed number of places (signinBrakeSlots); a name's
//     place comes from a key made at start. So memory has a ceiling, invented
//     names never push a braked one out, and nobody can choose which names
//     share a place.
//   - The clock is the process's monotonic one: setting the server's clock
//     neither ends nor lengthens a brake.
//
// The counts live in this process only: restarting the panel clears them. That
// is accepted, and nothing is stored for it.
//
// A known browser (knownBrowser, below) is one that completed a full sign-in
// for the account before. It has a count of its own, so strangers cannot keep
// the account's owner out.
//
// Panelin kendi girişindeki fren: yalnız yanlış denemeler, kullanıcı adı başına
// ve her yerden sayılır. Süresi dolunca kendiliğinden biter. Sayaçlar yalnız
// bellektedir; panel yeniden başlayınca sıfırlanır.

const (
	signinBrakeTries  = 10
	signinBrakeWindow = 15 * time.Minute
	signinBrakeSlots  = 1 << 16
	// signinAddressKeys is how many addresses the limit per address keeps at
	// once. Beyond it a new address is not counted (rateLimiter.allowUpTo):
	// refusing it would let a flood shut everybody out, and the brake and the
	// password door still hold.
	signinAddressKeys = 100_000

	// The password door. One check takes 64 MiB, so only a few run at once, a
	// few more wait a moment, and the rest are told to come back.
	// One more place, with a queue of its own, is only for known browsers.
	signinDoorRunning = 3
	signinDoorKnown   = 1
	signinDoorWaiting = 24
	signinDoorWait    = 3 * time.Second
	// A reset or invitation link hashes the new password behind a door of its
	// own, so a flood of sign-ins cannot keep the holder of a link out, nor the
	// other way round. The links' own queue is as long as the sign-in's.
	linkDoorRunning = 2

	errCodeSigninBraked       = "SIGNIN_BRAKED"
	errCodeSigninAddressLimit = "SIGNIN_ADDRESS_LIMIT"
	errCodeSigninBusy         = "SIGNIN_BUSY"
)

// signinSlot is one place of the brake. Times are on the brake's clock.
type signinSlot struct {
	wrong   [signinBrakeTries]time.Duration
	count   int
	pending int
	until   time.Duration // braked until then; zero: not braked
}

type signinBrake struct {
	mu        sync.Mutex
	clock     func() time.Duration
	key       []byte
	places    uint32
	slots     map[uint32]*signinSlot
	lastSweep time.Duration
}

func newSigninBrake(places uint32) *signinBrake {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic("failed to make the sign-in brake's key: " + err.Error())
	}
	started := time.Now()
	return &signinBrake{
		clock:  func() time.Duration { return time.Since(started) },
		key:    key,
		places: places,
		slots:  map[uint32]*signinSlot{},
	}
}

func (b *signinBrake) place(who string) uint32 {
	mac := hmac.New(sha256.New, b.key)
	mac.Write([]byte(who))
	return binary.BigEndian.Uint32(mac.Sum(nil)) % b.places
}

// settle drops what is over: an ended brake, and wrong tries older than the
// window.
func (s *signinSlot) settle(now time.Duration) {
	if s.until > 0 && now >= s.until {
		s.until = 0
	}
	kept := 0
	for _, at := range s.wrong[:s.count] {
		if now-at < signinBrakeWindow {
			s.wrong[kept] = at
			kept++
		}
	}
	s.count = kept
}

// signinTry is one admitted try. It must be settled: wrong when it was wrong,
// release otherwise (a right one, or one that could not be checked).
type signinTry struct {
	brake *signinBrake
	place uint32
	done  bool
}

// take admits one try for who, or answers how long to wait.
func (b *signinBrake) take(who string) (*signinTry, time.Duration) {
	place := b.place(who)
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.clock()
	if now-b.lastSweep >= signinBrakeWindow {
		b.lastSweep = now
		for key, slot := range b.slots {
			if slot.settle(now); slot.count == 0 && slot.pending == 0 && slot.until == 0 {
				delete(b.slots, key)
			}
		}
	}
	slot := b.slots[place]
	if slot == nil {
		slot = &signinSlot{}
		b.slots[place] = slot
	}
	slot.settle(now)
	if slot.until > 0 {
		return nil, slot.until - now
	}
	if slot.count+slot.pending >= signinBrakeTries {
		// Tries still being checked hold the last places; they settle at once.
		return nil, signinDoorWait
	}
	slot.pending++
	return &signinTry{brake: b, place: place}, 0
}

// wrong counts the try and reports whether it began a brake.
func (t *signinTry) wrong() bool { return t.settle(true) }

// release gives the try back; after wrong it does nothing.
func (t *signinTry) release() { t.settle(false) }

func (t *signinTry) settle(wrong bool) bool {
	b := t.brake
	b.mu.Lock()
	defer b.mu.Unlock()
	if t.done {
		return false
	}
	t.done = true
	slot := b.slots[t.place] // kept while a try is pending
	slot.pending--
	now := b.clock()
	slot.settle(now)
	if !wrong || slot.until > 0 {
		return false
	}
	slot.wrong[slot.count] = now
	slot.count++
	if slot.count < signinBrakeTries {
		return false
	}
	slot.count, slot.until = 0, now+signinBrakeWindow
	return true
}

// signinDoor lets a few password checks run at once.
type signinDoor struct {
	places, reserved           chan struct{}
	waiting, waitingAtReserved chan struct{}
	wait                       time.Duration
}

func newSigninDoor(places, reserved, waiting int, wait time.Duration) *signinDoor {
	return &signinDoor{
		places: make(chan struct{}, places), reserved: make(chan struct{}, reserved),
		waiting: make(chan struct{}, waiting), waitingAtReserved: make(chan struct{}, waiting),
		wait: wait,
	}
}

// enter takes a place at the door, for a known browser also the reserved one.
// It returns how to give the place back, or nil when none came free in time.
func (d *signinDoor) enter(ctx context.Context, known bool) (leave func()) {
	queue := d.waiting
	var reserved chan struct{} // nil: never free
	if known {
		queue, reserved = d.waitingAtReserved, d.reserved
	}
	leavePlace, leaveReserved := func() { <-d.places }, func() { <-d.reserved }
	select {
	case d.places <- struct{}{}:
		return leavePlace
	case reserved <- struct{}{}:
		return leaveReserved
	default:
	}
	select {
	case queue <- struct{}{}:
	default:
		return nil
	}
	defer func() { <-queue }()
	timer := time.NewTimer(d.wait)
	defer timer.Stop()
	select {
	case d.places <- struct{}{}:
		return leavePlace
	case reserved <- struct{}{}:
		return leaveReserved
	case <-timer.C:
	case <-ctx.Done():
	}
	return nil
}

// signinGuard is what the panel keeps in memory for its sign-in: the brake for
// strangers' browsers, by user name and auth epoch; the brake for known
// browsers, by account and browser number; and the password door. Both brakes
// have the same fixed number of places, so signinBrakeSlots is the ceiling of
// the known browsers' counts too, and no stranger's try ever touches those.
// The zero value is ready to use.
type signinGuard struct {
	once      sync.Once
	strangers *signinBrake
	known     *signinBrake
	door      *signinDoor
	linkDoor  *signinDoor      // for a password set through a link
	wallClock func() time.Time // for the known-browser cookie's end
}

func (g *signinGuard) ready() *signinGuard {
	g.once.Do(func() {
		g.strangers = newSigninBrake(signinBrakeSlots)
		g.known = newSigninBrake(signinBrakeSlots)
		g.door = newSigninDoor(signinDoorRunning, signinDoorKnown, signinDoorWaiting, signinDoorWait)
		g.linkDoor = newSigninDoor(linkDoorRunning, 0, signinDoorWaiting, signinDoorWait)
		g.wallClock = time.Now
	})
	return g
}

var errSigninBusy = errors.New("too many password checks at once")

// signinPassword is auth.VerifyPassword behind the password door.
func (p *Panel) signinPassword(ctx context.Context, password, hash string, browser *knownBrowser) (bool, error) {
	leave := p.signin.ready().door.enter(ctx, browser != nil)
	if leave == nil {
		return false, errSigninBusy
	}
	defer leave()
	return auth.VerifyPassword(password, hash)
}

// linkPasswordHash is auth.HashPassword behind the links' door: the one place
// where somebody without a session makes the panel hash a new password. A
// signed-in person's own password change stands at neither door: its limit is
// per account (allowSensitiveAuthAttempt), and strangers cannot fill it.
func (p *Panel) linkPasswordHash(ctx context.Context, password string) (string, error) {
	leave := p.signin.ready().linkDoor.enter(ctx, false)
	if leave == nil {
		return "", errSigninBusy
	}
	defer leave()
	return auth.HashPassword(password)
}

// takeSigninTry admits one sign-in try for the user name (epoch: the account's
// auth epoch, 0 for a name that belongs to nobody), or writes the 429 and
// answers nil. A known browser of the account is counted by itself.
func (p *Panel) takeSigninTry(w http.ResponseWriter, username string, epoch int64, browser *knownBrowser) *signinTry {
	guard := p.signin.ready()
	brake, who := guard.strangers, strconv.FormatInt(epoch, 10)+":"+username
	if browser != nil {
		brake, who = guard.known, browser.who()
	}
	try, wait := brake.take(who)
	if try == nil {
		writeSigninRefusal(w, http.StatusTooManyRequests, errCodeSigninBraked, wait)
	}
	return try
}

// wrongSigninTry counts a wrong try. The one that begins a brake is written
// once to the record of actions, when the name is an account's (userID > 0). A
// name that belongs to nobody is not recorded: it may be a password typed into
// the wrong field, and a flood of them would fill the record. The row is
// written beside the answer, so the answer's time does not tell the two apart.
func (p *Panel) wrongSigninTry(r *http.Request, try *signinTry, userID int, browser *knownBrowser) {
	if !try.wrong() || userID <= 0 {
		return
	}
	background := r.Clone(context.WithoutCancel(r.Context()))
	go p.auditAsDetailed(background, userID, "auth.login.braked", "user", userID, map[string]any{
		"wrong_tries": signinBrakeTries, "minutes": int(signinBrakeWindow / time.Minute), "known_browser": browser != nil,
	})
}

// allowSigninAddress is the limit per client address on the sign-in and its
// second step; it writes the 429 when the address is over it. A known browser
// of the account named in the request is counted by itself instead: somebody
// else behind its address must not keep it out.
func (p *Panel) allowSigninAddress(w http.ResponseWriter, r *http.Request, browser *knownBrowser) bool {
	key := signinAddressKey(r)
	if browser != nil {
		key = "browser:" + browser.who()
	}
	if p.loginLimiter.allowUpTo(signinAddressKeys, key) {
		return true
	}
	writeSigninRefusal(w, http.StatusTooManyRequests, errCodeSigninAddressLimit, p.loginLimiter.retryAfter(key))
	return false
}

// signinAddressKey is what the limits of the sign-in, of "forgot password" and
// of the account and mailbox links count an address by: an IPv4
// address whole (also written as IPv6), an IPv6 address by its /64, because one
// connection commands a whole /64. clientIP itself stays as it is for the
// record of actions and the listed addresses.
func signinAddressKey(r *http.Request) string {
	raw := clientIP(r)
	address, err := netip.ParseAddr(raw)
	if err != nil {
		return raw
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, 64).Masked().String()
}

// writeSigninRefusal answers a sign-in that was not tried: the reason's code
// and, in Retry-After, how long to wait. The screen has its own words
// (web/src/components/SigninPaused.tsx).
func writeSigninRefusal(w http.ResponseWriter, status int, code string, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	minutes := (seconds + 59) / 60
	message := "The server is checking many sign-ins at this moment, so yours was not checked. Try again in a few seconds."
	switch code {
	case errCodeSigninBraked:
		message = fmt.Sprintf("There were too many wrong sign-in tries for this user name, so it cannot be used from this browser for now. This ends by itself: try again in %d min.", minutes)
	case errCodeSigninAddressLimit:
		message = fmt.Sprintf("There were too many sign-in tries from this address, so this one was not checked. This ends by itself: try again in %d min.", minutes)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeCodedError(w, status, code, message, "")
}

// The known-browser cookie. A browser that completed a full sign-in for an
// account carries a signed mark of it. The mark is never a sign-in: the
// password, the second step and the listed addresses are asked as always. It
// only gives the browser its own count at the brake and at the limit per
// address, and the reserved place at the password door.
//
// A mark is "account.epoch.end.number.mac". The MAC is made with a key derived
// from secret.key, so a mark cannot be made or changed outside the panel. It is
// valid for exactly that account, while the account is at that auth epoch (a
// new password and every other change that ends the account's sign-ins end it),
// and for knownBrowserLife. The number is random and new with every mark, so a
// copied cookie uses up only its own tries. One cookie holds the marks of the
// last few accounts used in the browser. Signing out keeps it; "Log in as"
// never gives one.
//
// Tanınan tarayıcı çerezi: hesaba daha önce tam giriş yapmış tarayıcının imzalı
// işaretidir. Asla oturum yerine geçmez; yalnız kendi deneme sayacını verir.
const (
	knownBrowserCookieName     = "celikpanel_known_browser"
	hostKnownBrowserCookieName = "__Host-celikpanel_known_browser"
	knownBrowserLabel          = "celikpanel-known-browser/v1"
	knownBrowserLife           = 180 * 24 * time.Hour
	knownBrowserMarks          = 4
)

type knownBrowser struct {
	userID int
	epoch  int64
	number string
	mark   string
}

func (b *knownBrowser) who() string { return strconv.Itoa(b.userID) + ":" + b.number }

func (p *Panel) knownBrowserCookieNameInUse() string {
	if p.secureCookies {
		return hostKnownBrowserCookieName
	}
	return knownBrowserCookieName
}

// knownBrowsers are the marks the request carries that this panel signed and
// that have not ended. Whether one is of the account named in the request, at
// its current epoch, is knownBrowserOf's question. A cookie that arrives twice
// counts as none.
func (p *Panel) knownBrowsers(r *http.Request) []knownBrowser {
	values := cookieValues(r, p.knownBrowserCookieNameInUse())
	if len(values) != 1 || values[0] == "" || p.secrets == nil {
		return nil
	}
	now := p.signin.ready().wallClock().Unix()
	var known []knownBrowser
	for _, mark := range strings.SplitN(values[0], "~", knownBrowserMarks+1) {
		cut := strings.LastIndexByte(mark, '.')
		if cut < 0 || len(known) == knownBrowserMarks ||
			!hmac.Equal([]byte(mark[cut+1:]), []byte(p.secrets.MAC(knownBrowserLabel, mark[:cut]))) {
			continue
		}
		fields := strings.Split(mark[:cut], ".")
		if len(fields) != 4 {
			continue
		}
		userID, err1 := strconv.Atoi(fields[0])
		epoch, err2 := strconv.ParseInt(fields[1], 10, 64)
		end, err3 := strconv.ParseInt(fields[2], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil || userID <= 0 || now >= end {
			continue
		}
		known = append(known, knownBrowser{userID: userID, epoch: epoch, number: fields[3], mark: mark})
	}
	return known
}

// knownBrowserOf is the mark of this account at this epoch, or nil.
func knownBrowserOf(known []knownBrowser, userID int, epoch int64) *knownBrowser {
	for i := range known {
		if known[i].userID == userID && known[i].epoch == epoch {
			return &known[i]
		}
	}
	return nil
}

// markKnownBrowser gives the browser a new mark for the account at this epoch:
// after a full sign-in, after a link that set the password, and where a change
// the person made in this browser raised the epoch. Not inside "Log in as":
// that browser is the operator's.
func (p *Panel) markKnownBrowser(w http.ResponseWriter, r *http.Request, userID int, epoch int64) {
	if caller := currentCaller(r); p.secrets == nil || (caller != nil && caller.ImpersonatorID > 0) {
		return
	}
	end := p.signin.ready().wallClock().Add(knownBrowserLife).Unix()
	body := fmt.Sprintf("%d.%d.%d.%s", userID, epoch, end, rand.Text())
	marks := []string{body + "." + p.secrets.MAC(knownBrowserLabel, body)}
	for _, other := range p.knownBrowsers(r) {
		if other.userID != userID && len(marks) < knownBrowserMarks {
			marks = append(marks, other.mark)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: p.knownBrowserCookieNameInUse(), Value: strings.Join(marks, "~"),
		Path: "/", HttpOnly: true, Secure: p.secureCookies, SameSite: http.SameSiteLaxMode,
		MaxAge: int(knownBrowserLife / time.Second),
	})
}
