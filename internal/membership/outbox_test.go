package membership

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func (h *serviceHarness) sendWith(send Sender) { h.s.send = send }

func (h *serviceHarness) owed() int64 {
	h.t.Helper()
	return h.count("SELECT COUNT(*) FROM mail_outbox")
}

// A mail server that is away: the request is answered the same for every address, the mail
// waits longer after each try, survives a restart, and is given up after the last one.
func TestTheOutboxWaitsForTheMailServer(t *testing.T) {
	h := newHarness(t)
	h.member("known@example.com", "known-password-1")
	sent := h.s.send
	tries, answerWith := 0, errors.New("away")
	h.sendWith(func(string, string, string, string) error { tries++; return answerWith })

	for _, address := range []string{"known@example.com", "nobody@example.com"} {
		if err := h.s.RequestToken(address, "reset", "tr"); err != nil {
			t.Fatalf("%s: %v", address, err)
		}
	}
	h.exec("UPDATE mail_outbox SET purpose='changed'") // the kind that waits a whole day
	h.deliver()
	h.deliver()
	if tries != 1 || h.owed() != 1 {
		t.Fatalf("%d tries at one moment, %d owed", tries, h.owed())
	}
	for i, wait := range mailWaits {
		h.now += wait - 1
		h.deliver()
		if tries != i+1 {
			t.Fatalf("try %d came before its pause of %d s ended", tries, wait)
		}
		if i == 2 { // another process finds what this one owed
			send := h.s.send
			h.s = h.open()
			h.sendWith(send)
		}
		h.now++
		h.deliver()
		if tries != i+2 {
			t.Fatalf("%d tries after pause %d", tries, i+1)
		}
	}
	if h.owed() != 0 {
		t.Fatal("the mail is still owed after its last try")
	}

	// The server is back before the end: one mail, whose link works from then for half an hour.
	h.now += 3600
	if err := h.s.RequestToken("known@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	h.deliver()
	h.now += 60
	h.sendWith(sent)
	token := h.lastMail().Token
	h.now += 1799
	if err := h.s.ConsumeToken(token, "reset", "after-the-wait-1", "8.8.8.8", "tr"); err != nil {
		t.Fatal(err)
	}

	// Refused for good: not tried again. Nobody waits for a reset asked half an hour ago.
	h.deliver()
	tries, answerWith = 0, errors.Join(ErrMailUnavailable, errMailRefused)
	h.sendWith(func(string, string, string, string) error { tries++; return answerWith })
	h.now += 3600
	_ = h.s.RequestToken("known@example.com", "reset", "tr")
	h.deliver()
	if tries != 1 || h.owed() != 0 {
		t.Fatalf("a refused mail: %d tries, %d owed", tries, h.owed())
	}
	_ = h.s.RequestToken("known@example.com", "reset", "tr")
	h.now += 1800
	h.deliver()
	if tries != 1 || h.owed() != 0 {
		t.Fatalf("an old reset mail: %d tries, %d owed", tries, h.owed())
	}
}

func TestOneMailIsSentOnce(t *testing.T) {
	h := newHarness(t)
	h.member("once@example.com", "once-password-12")
	before := len(h.mail)
	if err := h.s.RequestToken("once@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	h.want("workers at once", atOnce(6, func(int) error { _, err := h.s.deliverNext(nil); return err }), map[string]int{"": 6})
	if got := len(h.mail) - before; got != 1 || h.owed() != 0 {
		t.Fatalf("%d mails, %d owed", got, h.owed())
	}

	h.now += 3601 // three mails an hour to one address
	// Asked again while the first is on its way: the second is still owed afterwards.
	inner := h.s.send
	again := sync.OnceFunc(func() {
		h.now++
		if err := h.s.RequestToken("once@example.com", "reset", "tr"); err != nil {
			t.Error(err)
		}
	})
	h.sendWith(func(email, purpose, token, lang string) error { again(); return inner(email, purpose, token, lang) })
	if err := h.s.RequestToken("once@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	must(h.s.deliverNext(nil))
	if h.owed() != 1 {
		t.Fatalf("%d mails owed after the second request", h.owed())
	}

	// DeliverMail wakes on a request and ends with its context.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { h.s.DeliverMail(ctx, nil); close(done) }()
	for range 100 {
		if h.owed() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if h.owed() != 0 {
		t.Fatal("DeliverMail left the mail")
	}
	cancel()
	<-done
}

func TestWithoutAMailServerNobodyIsToldAMailIsComing(t *testing.T) {
	h := newHarness(t)
	h.sendWith(nil)
	if err := h.s.Register("nomail@example.com", "tr"); !errors.Is(err, ErrMailUnavailable) {
		t.Fatal(err)
	}
	if MailSender(Config{Origin: "https://example.test"}, nil) != nil {
		t.Fatal("a sender without SMTP settings")
	}
}

func TestThePasswordRule(t *testing.T) {
	for password, good := range map[string]bool{
		"abcdefg1": true, "şifrem12": true, "a1" + strings.Repeat("ğ", 126): true, "1234567x": true,
		"abcdef1": false, "abcdefgh": false, "12345678": false, "a1" + strings.Repeat("ğ", 127): false, "abcdefg1\x00": false, "": false,
	} {
		if err := checkPassword(password); (err == nil) != good {
			t.Errorf("%q: %v", password, err)
		}
	}
}

// Wrong passwords: an outsider at one address spends his own tries; from many addresses he
// pauses the account for at most a quarter of an hour, and a new password opens it at once.
func TestWrongPasswordsAreHeldBackWithoutLockingTheOwnerOut(t *testing.T) {
	h := newHarness(t)
	const email, password = "owner@example.com", "owner-password-1"
	h.member(email, password)
	try := func(address, email, password string) error { _, err := h.s.Login(email, password, address); return err }
	outsider := func(i int) string { return fmt.Sprintf("2001:db8:0:%x::1", i) }

	for range 9 {
		if err := try("2001:db8:0:1::5", email, "wrong"); !errors.Is(err, ErrInvalidLogin) {
			t.Fatal(err)
		}
	}
	if err := try("2001:db8:0:1::6", email, "wrong"); !errors.Is(err, ErrInvalidLogin) {
		t.Fatal(err)
	}
	if err := try("2001:db8:0:1:ffff::7", email, "wrong"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("the same network, other address: %v", err)
	}
	if err := try("8.8.8.8", email, password); err != nil {
		t.Fatalf("the owner, from his own address: %v", err)
	}

	for _, address := range []string{email, "unknown@example.com"} {
		for i := range maxWrongPasswords {
			if err := try(outsider(100+i/5), address, "wrong"); !errors.Is(err, ErrInvalidLogin) {
				t.Fatalf("%s, try %d: %v", address, i, err)
			}
		}
		if err := try("9.9.9.9", address, password); !errors.Is(err, ErrSignInPaused) {
			t.Fatalf("%s after %d wrong ones: %v", address, maxWrongPasswords, err)
		}
	}
	if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	if err := h.s.ConsumeToken(h.lastMail().Token, "reset", "owner-password-2", "8.8.8.8", "tr"); err != nil {
		t.Fatal(err)
	}
	if err := try("9.9.9.9", email, "owner-password-2"); err != nil {
		t.Fatalf("after a new password: %v", err)
	}

	for i := range maxWrongPasswords + 1 {
		_ = try(outsider(200+i/5), email, "wrong")
	}
	if err := try("9.9.9.9", email, "owner-password-2"); !errors.Is(err, ErrSignInPaused) {
		t.Fatal(err)
	}
	h.now += wrongPasswordWindow
	if err := try("9.9.9.9", email, "owner-password-2"); err != nil {
		t.Fatalf("after the pause: %v", err)
	}
}

func TestChangingThePasswordAndSigningOutEverywhere(t *testing.T) {
	h := newHarness(t)
	const email, first, second = "change@example.com", "first-password-1", "second-password-2"
	m := h.member(email, first)
	if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	oldLink := h.lastMail().Token

	for what, c := range map[string]struct {
		present, next string
		want          Problem
	}{
		"a wrong present one": {"not-the-password-1", second, ErrInvalidLogin},
		"a weak new one":      {first, "short1", ErrPasswordLength},
	} {
		if _, err := h.s.ChangePassword(m.ID, c.present, c.next, "tr"); !errors.Is(err, c.want) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	if must(h.s.MemberByEpoch(m.ID, m.Epoch)) == nil {
		t.Fatal("a refused change ended the session")
	}
	// A second reset mail is still waiting when the password changes.
	if err := h.s.RequestToken(email, "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	epoch := must(h.s.ChangePassword(m.ID, first, second, "tr"))
	if must(h.s.MemberByEpoch(m.ID, m.Epoch)) != nil || must(h.s.MemberByEpoch(m.ID, epoch)) == nil {
		t.Fatal("the old sessions must end and the caller's go on")
	}
	if err := h.s.ConsumeToken(oldLink, "reset", "stolen-password-3", "8.8.8.8", "tr"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("a reset link from before the change: %v", err)
	}
	before := len(h.mail)
	h.deliver()
	if sent := h.mail[before:]; len(sent) != 1 || sent[0] != (sentMail{email, "changed", ""}) {
		t.Fatalf("after the change: %v", sent)
	}
	if _, err := h.s.Login(email, first, "8.8.8.8"); !errors.Is(err, ErrInvalidLogin) {
		t.Fatalf("the old password: %v", err)
	}
	must(h.s.Login(email, second, "8.8.8.8"))

	h.want("changes at once", atOnce(4, func(i int) error {
		_, err := h.s.ChangePassword(m.ID, second, fmt.Sprintf("racing-password-%d", i), "tr")
		return err
	}), map[string]int{"": 1, "invalid_login": 3})

	now := h.count("SELECT epoch FROM members WHERE id=$1", m.ID)
	if err := h.s.SignOutEverywhere(m.ID); err != nil {
		t.Fatal(err)
	}
	if must(h.s.MemberByEpoch(m.ID, now)) != nil {
		t.Fatal("a session outlived signing out everywhere")
	}
}
