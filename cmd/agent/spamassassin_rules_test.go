package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// spamAssassinHost answers systemctl for the rules' timer: load is its
// LoadState, fail the sub-command that is refused.
func spamAssassinHost(t *testing.T, load, fail string) *[]string {
	t.Helper()
	saved := spamAssassinSystemctl
	t.Cleanup(func() { spamAssassinSystemctl = saved })
	calls := &[]string{}
	spamAssassinSystemctl = func(ctx context.Context, args ...string) ([]byte, error) {
		if _, bounded := ctx.Deadline(); !bounded {
			t.Errorf("systemctl %v runs without a time limit", args)
		}
		*calls = append(*calls, strings.Join(args, " "))
		if args[0] == fail {
			return []byte("refused by systemd\nmore\n"), errors.New("exit status 1")
		}
		if args[0] == "show" {
			return []byte(load + "\n"), nil
		}
		return nil, nil
	}
	return calls
}

// wireSpamAssassin writes the list the way the panel does and returns the note
// of the rules' step.
func wireSpamAssassin(t *testing.T, postfix *signingPostfix, spam string) string {
	t.Helper()
	_, written, _, err := composeAndWriteMilterChainWith(postfix.run, true, spam, mailVirusSMTPMilter, mailVirusLocalMilter)
	if err != nil {
		t.Fatal(err)
	}
	return renewSpamAssassinRulesOnFirstWiring(context.Background(), written, spam)
}

const (
	spamAssassinReads   = "show -p LoadState --value spamassassin-maintenance.timer"
	spamAssassinEnables = "enable --now spamassassin-maintenance.timer"
	spamAssassinStarts  = "start --no-block spamassassin-maintenance.service"
)

func TestSpamAssassinRulesAreRenewedFromTheFirstWiring(t *testing.T) {
	for _, before := range []string{"", opendkimMilter, rspamdMilter + ", " + opendkimMilter} {
		memoryPort25Record(t)
		postfix := newSigningPostfix()
		postfix.main["smtpd_milters"] = before
		calls := spamAssassinHost(t, "loaded", "")
		if note := wireSpamAssassin(t, postfix, packagedSpamassMilter); note != "" {
			t.Errorf("before %q: note = %q", before, note)
		}
		if want := []string{spamAssassinReads, spamAssassinEnables, spamAssassinStarts}; !slices.Equal(*calls, want) {
			t.Errorf("before %q: systemctl ran %q, want %q", before, *calls, want)
		}
		// The next start finds the filter listed: an owner who switched the
		// timer off meanwhile keeps it off, also when the list is rewritten.
		*calls = nil
		wireSpamAssassin(t, postfix, packagedSpamassMilter)
		postfix.main["smtpd_milters"] = opendkimMilter + ", " + packagedSpamassMilter
		wireSpamAssassin(t, postfix, packagedSpamassMilter)
		if len(*calls) != 0 {
			t.Errorf("before %q: the listed filter still ran %q", before, *calls)
		}
	}
}

func TestSpamAssassinRulesAreLeftAlone(t *testing.T) {
	owner := opendkimMilter + ", inet:127.0.0.1:10025"
	for _, test := range []struct{ name, before, spam string }{
		{"listed under the earlier name", legacySpamassMilter, packagedSpamassMilter},
		{"the owner's own list", owner, packagedSpamassMilter},
		{"Rspamd is the filter", "", rspamdMilter},
		{"no spam filter", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			memoryPort25Record(t)
			postfix := newSigningPostfix()
			postfix.main["smtpd_milters"] = test.before
			calls := spamAssassinHost(t, "loaded", "")
			if note := wireSpamAssassin(t, postfix, test.spam); note != "" || len(*calls) != 0 {
				t.Errorf("note %q, systemctl ran %q", note, *calls)
			}
		})
	}
	for _, load := range []string{"masked", "not-found"} {
		t.Run("timer "+load, func(t *testing.T) {
			memoryPort25Record(t)
			calls := spamAssassinHost(t, load, "")
			if note := wireSpamAssassin(t, newSigningPostfix(), packagedSpamassMilter); note != "" {
				t.Errorf("note = %q", note)
			}
			if !slices.Equal(*calls, []string{spamAssassinReads}) {
				t.Errorf("systemctl ran %q, want the read alone", *calls)
			}
		})
	}
}

// What cannot be done is said, with the owner's command, and mail keeps the
// filter.
func TestSpamAssassinRulesFailureIsANote(t *testing.T) {
	for _, test := range []struct {
		fail, says string
		calls      []string
	}{
		{"show", "the state of spamassassin-maintenance.timer could not be read", []string{spamAssassinReads}},
		{"enable", "spamassassin-maintenance.timer could not be enabled", []string{spamAssassinReads, spamAssassinEnables, spamAssassinStarts}},
		{"start", "the first renewal could not be started", []string{spamAssassinReads, spamAssassinEnables, spamAssassinStarts}},
	} {
		t.Run(test.fail, func(t *testing.T) {
			memoryPort25Record(t)
			postfix := newSigningPostfix()
			calls := spamAssassinHost(t, "loaded", test.fail)
			note := wireSpamAssassin(t, postfix, packagedSpamassMilter)
			for _, part := range []string{test.says + " (exit status 1: refused by systemd)", "systemctl enable --now spamassassin-maintenance.timer && systemctl start spamassassin-maintenance.service"} {
				if !strings.Contains(note, part) {
					t.Errorf("note %q does not say %q", note, part)
				}
			}
			if !slices.Equal(*calls, test.calls) {
				t.Errorf("systemctl ran %q, want %q", *calls, test.calls)
			}
			if !slices.Contains(milterEntries(postfix.main["smtpd_milters"]), packagedSpamassMilter) {
				t.Errorf("the filter left the list: %q", postfix.main["smtpd_milters"])
			}
		})
	}
}
