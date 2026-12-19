package core

import (
	"slices"
	"testing"
)

// D-055 slice S1: the one answer for the SMTP-server seat. Only postfix can
// be installed as an SMTP server CelikPanel manages mail for, so every answer
// is today's: postfix when it is installed, "" for the holder when it is not,
// and postfix for what a setup installs.
func TestSMTPServerSeatAnswersAreTodays(t *testing.T) {
	if got := MailSMTPServers(); !slices.Equal(got, []string{"postfix"}) {
		t.Fatalf("MailSMTPServers = %v, want [postfix]", got)
	}
	for id, want := range map[string]bool{"postfix": true, "exim": false, "dovecot": false, SeatSMTPServer: false, "": false} {
		if ManagesMailFor(id) != want {
			t.Errorf("ManagesMailFor(%q) = %v, want %v", id, !want, want)
		}
	}
	installed := func(ids ...string) func(string) bool {
		return func(id string) bool { return slices.Contains(ids, id) }
	}
	cases := []struct {
		name       string
		installed  func(string) bool
		holder     string
		seatFilled string
	}{
		{"nothing known", nil, "", "postfix"},
		{"none installed", installed(), "", "postfix"},
		{"postfix installed", installed("postfix", "dovecot"), "postfix", "postfix"},
		// A stray Exim (Debian brings one) is not an SMTP server CelikPanel
		// manages mail for.
		{"only exim installed", installed("exim", "dovecot"), "", "postfix"},
	}
	for _, c := range cases {
		if got := SMTPServerSeatHolder(c.installed); got != c.holder {
			t.Errorf("%s: SMTPServerSeatHolder = %q, want %q", c.name, got, c.holder)
		}
		if got := SMTPServerForSeat(c.installed); got != c.seatFilled {
			t.Errorf("%s: SMTPServerForSeat = %q, want %q", c.name, got, c.seatFilled)
		}
	}
	// Every mail profile still installs postfix as its SMTP server.
	for _, profile := range []string{MailProfileCore, MailProfileWebmail, MailProfileProtected} {
		if !MailProfileContainsService(profile, "postfix") || MailProfileContainsService(profile, "exim") {
			t.Errorf("mail profile %s must install postfix and never exim", profile)
		}
	}
	// The list is a copy: a caller cannot change the answer.
	list := MailSMTPServers()
	list[0] = "exim"
	if !ManagesMailFor("postfix") || ManagesMailFor("exim") {
		t.Error("MailSMTPServers must return a copy")
	}
}
