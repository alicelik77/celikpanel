package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 20 Dec 2026: the mail server's forwarding map in one place. These are the
// rendered lines a Panel's state becomes; delivery on a real Postfix is the
// release's real-system check, not these tests.

func TestForwardingMapRendersSeveralDestinationsAndKeep(t *testing.T) {
	state, err := canonicalAgentForwardings([]transport.MailForwarding{
		// What an earlier Panel sends, and what every stored forwarder was.
		{Source: "old@example.com", Destination: "Archive@Example.net"},
		{Source: "sales@example.com", Destinations: []string{"a@example.net", "B@example.org"}},
		{Source: "info@example.com", Destinations: []string{"x@example.net", "y@example.net"}, KeepInMailbox: true},
		// Keep with the source also typed among the destinations: listed once.
		{Source: "boss@example.com", Destinations: []string{"boss@example.com", "z@example.net"}, KeepInMailbox: true},
		{Source: "@example.com", Destinations: []string{"catch@example.net"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := postfixVirtualLines(state, nil)
	want := []string{
		"@example.com catch@example.net",
		"boss@example.com boss@example.com,z@example.net",
		"info@example.com info@example.com,x@example.net,y@example.net",
		"old@example.com archive@example.net",
		"sales@example.com a@example.net,b@example.org",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %q", got)
	}
}

// What a forwarder meant before 20 Dec 2026 it still means: one target, the
// mail taken away from a mailbox of that address, the same line as before.
func TestForwardingMapKeepsTheMeaningOfAnEarlierForwarder(t *testing.T) {
	state, err := canonicalAgentForwardings([]transport.MailForwarding{
		{Source: "box@example.com", Destination: "elsewhere@example.net"},
		{Source: "self@example.com", Destination: "self@example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := postfixVirtualLines(state, nil)
	want := []string{"box@example.com elsewhere@example.net", "self@example.com self@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %q", got)
	}
}

func TestForwardingMapRefusesWhatItCannotWrite(t *testing.T) {
	many := make([]string, 0, transport.MaxForwardDestinations+1)
	for i := 0; i <= transport.MaxForwardDestinations; i++ {
		many = append(many, fmt.Sprintf("t%d@example.net", i))
	}
	cases := map[string][]transport.MailForwarding{
		"no destination":    {{Source: "a@example.com"}},
		"too many":          {{Source: "a@example.com", Destinations: many}},
		"listed twice":      {{Source: "a@example.com", Destinations: []string{"x@example.net", "X@example.net"}}},
		"invalid":           {{Source: "a@example.com", Destinations: []string{"x@example.net", "not an address"}}},
		"both forms":        {{Source: "a@example.com", Destination: "x@example.net", Destinations: []string{"y@example.net"}}},
		"keep on catch-all": {{Source: "@example.com", Destinations: []string{"x@example.net"}, KeepInMailbox: true}},
		"source twice": {
			{Source: "a@example.com", Destinations: []string{"x@example.net"}},
			{Source: "A@example.com", Destinations: []string{"y@example.net"}},
		},
		"line break in a destination": {{Source: "a@example.com", Destinations: []string{"x@example.net\nevil@example.net"}}},
	}
	for name, state := range cases {
		if _, err := canonicalAgentForwardings(state); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := canonicalAgentForwardings([]transport.MailForwarding{{Source: "a@example.com", Destinations: many[:transport.MaxForwardDestinations]}}); err != nil {
		t.Fatalf("the cap itself was refused: %v", err)
	}
}

func TestForwardingMapReadsItsOwnLinesBack(t *testing.T) {
	content := []byte("# kept\ninfo@example.com info@example.com,x@example.net\n@example.com catch@example.net\nbroken\n")
	got := forwardingsFromPostfixVirtual(content)
	if len(got) != 2 || got[0].Source != "info@example.com" ||
		!reflect.DeepEqual(got[0].Targets(), []string{"info@example.com", "x@example.net"}) ||
		!reflect.DeepEqual(got[1].Targets(), []string{"catch@example.net"}) {
		t.Fatalf("read back = %+v", got)
	}
}

func TestForwardingMapDropsADeletedMailboxFromItsOwnForwarding(t *testing.T) {
	content := []byte("info@example.com info@example.com,x@example.net,y@example.net\nother@example.com other@example.com,info@example.com\n")
	next, changed := withoutMailboxInPostfixVirtual(content, "info@example.com")
	if !changed {
		t.Fatal("not changed")
	}
	// Only its own line loses only its own address; another forwarding that
	// sends to it is left as the Panel wrote it.
	want := "info@example.com x@example.net,y@example.net\nother@example.com other@example.com,info@example.com\n"
	if string(next) != want {
		t.Fatalf("next = %q", next)
	}
	for _, unchanged := range []string{
		"info@example.com x@example.net\n",                // no keep: nothing to take out
		"info@example.com info@example.com\n",             // maps only to itself: as before
		"someone@example.com someone@example.com,a@b.c\n", // another address
	} {
		if next, changed := withoutMailboxInPostfixVirtual([]byte(unchanged), "info@example.com"); changed || string(next) != unchanged {
			t.Errorf("%q changed to %q", unchanged, next)
		}
	}
	if strings.Contains(string(next), "\n\n") {
		t.Fatal("empty line written")
	}
}

// 21 Dec 2026: a catch-all must not take the mail of its domain's mailboxes.
// While a domain has one, every mailbox of it without a line of its own gets
// "box box"; a domain without one is written exactly as before.
func TestForwardingMapGivesMailboxesUnderACatchAllTheirOwnLine(t *testing.T) {
	state, err := canonicalAgentForwardings([]transport.MailForwarding{
		{Source: "@example.com", Destinations: []string{"catch@example.net"}},
		{Source: "forwarded@example.com", Destinations: []string{"z@example.net"}},
		{Source: "kept@example.com", Destinations: []string{"y@example.net"}, KeepInMailbox: true},
		{Source: "alias@example.com", Destinations: []string{"plain@example.com"}},
		{Source: "o@other.test", Destinations: []string{"p@example.net"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	mailboxes := []string{"plain@example.com", "forwarded@example.com", "kept@example.com", "Plain@example.com", "lone@other.test"}
	got := postfixVirtualLines(state, mailboxes)
	want := []string{
		"@example.com catch@example.net",
		"alias@example.com plain@example.com",
		// (b) forwarded without keep and (c) with keep have their own lines.
		"forwarded@example.com z@example.net",
		"kept@example.com kept@example.com,y@example.net",
		"o@other.test p@example.net",
		// (a) a plain mailbox, also (d) the target of an alias.
		"plain@example.com plain@example.com",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %q", got)
	}
	// (e) A domain without a catch-all: the map is what it was without mailboxes.
	other := state[len(state)-1:]
	if !reflect.DeepEqual(postfixVirtualLines(other, mailboxes), postfixVirtualLines(other, nil)) {
		t.Fatalf("a domain without a catch-all got identity lines: %q", postfixVirtualLines(other, mailboxes))
	}
	// Without the catch-all the identity lines go.
	if lines := postfixVirtualLines(state[1:], mailboxes); strings.Contains(strings.Join(lines, "\n"), "plain@example.com plain@example.com") {
		t.Fatalf("identity line without a catch-all: %q", lines)
	}
}

func TestForwardingMapNeverReadsAnIdentityLineAsAForwarder(t *testing.T) {
	content := []byte("@example.com catch@example.net\nplain@example.com plain@example.com\nkept@example.com kept@example.com,y@example.net\n")
	got := forwardingsFromPostfixVirtual(content)
	if len(got) != 2 || got[0].Source != "@example.com" || got[1].Source != "kept@example.com" {
		t.Fatalf("read back = %+v", got)
	}
	// The out-of-office rule: the plain mailbox stays its own, not the catch-all's.
	foreign := transport.ForeignAutoresponderAddresses("catch@example.com", []string{"plain@example.com"}, []string{"example.com"}, got,
		func(address string) bool { return address == "plain@example.com" || address == "catch@example.com" })
	if !reflect.DeepEqual(foreign, []string{"plain@example.com"}) {
		t.Fatalf("foreign = %q", foreign)
	}
	if got := mailboxesInPostfixMailboxMap([]byte("# c\nInfo@example.com example.com/info/\nexample.com OK\n")); !reflect.DeepEqual(got, []string{"info@example.com"}) {
		t.Fatalf("mailboxes = %q", got)
	}
}

func TestForwardingMapFollowsMailboxesMadeAndDeletedUnderACatchAll(t *testing.T) {
	withCatchAll := []byte("@example.com catch@example.net\nsales@example.com a@example.net\n")
	next, changed := withMailboxInPostfixVirtual(withCatchAll, "new@example.com")
	if !changed || string(next) != "@example.com catch@example.net\nnew@example.com new@example.com\nsales@example.com a@example.net\n" {
		t.Fatalf("made: %v %q", changed, next)
	}
	back, changed := withoutMailboxInPostfixVirtual(next, "new@example.com")
	if !changed || string(back) != string(withCatchAll) {
		t.Fatalf("deleted: %v %q", changed, back)
	}
	for _, unchanged := range []struct{ content, email string }{
		{"sales@example.com a@example.net\n", "new@example.com"},                               // no catch-all
		{"@example.com catch@example.net\nnew@example.com x@example.net\n", "new@example.com"}, // a line of its own
		{"@other.test catch@example.net\n", "new@example.com"},                                 // another domain's catch-all
	} {
		if next, changed := withMailboxInPostfixVirtual([]byte(unchanged.content), unchanged.email); changed || string(next) != unchanged.content {
			t.Errorf("%q changed to %q", unchanged.content, next)
		}
	}
}
