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
	got := postfixVirtualLines(state)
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
	got := postfixVirtualLines(state)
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
