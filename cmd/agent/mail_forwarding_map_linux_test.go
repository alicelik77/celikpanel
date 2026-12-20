//go:build linux

package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 20 Dec 2026: the RPCs write the forwarding map only through its one place.
func TestUpdateMailForwardingWritesSeveralDestinationsAndKeep(t *testing.T) {
	configureMailMutationTest(t)
	writeMailTestFile(t, postfixVirtualPath, "old@example.com target@example.net\n", 0o644)
	request := transport.UpdateMailForwardingRequest{Forwardings: []transport.MailForwarding{
		{Source: "sales@example.com", Destinations: []string{"a@example.net", "b@example.net"}},
		{Source: "info@example.com", Destinations: []string{"x@example.net"}, KeepInMailbox: true},
	}}
	response := transport.MailMutationResponse{}
	if err := (&Agent{}).UpdateMailForwarding(&request, &response); err != nil {
		t.Fatal(err)
	}
	if !response.Applied {
		t.Fatal("not applied")
	}
	want := "info@example.com info@example.com,x@example.net\nsales@example.com a@example.net,b@example.net\n"
	if got := readMailTestFile(t, postfixVirtualPath); got != want {
		t.Fatalf("virtual map = %q", got)
	}
}

func TestUpdateMailForwardingRefusesTooManyDestinationsWithoutWriting(t *testing.T) {
	configureMailMutationTest(t)
	writeMailTestFile(t, postfixVirtualPath, "old@example.com target@example.net\n", 0o644)
	many := make([]string, 0, transport.MaxForwardDestinations+1)
	for i := 0; i <= transport.MaxForwardDestinations; i++ {
		many = append(many, "t"+string(rune('a'+i))+"@example.net")
	}
	request := transport.UpdateMailForwardingRequest{Forwardings: []transport.MailForwarding{
		{Source: "sales@example.com", Destinations: many},
	}}
	response := transport.MailMutationResponse{}
	if err := (&Agent{}).UpdateMailForwarding(&request, &response); err == nil || response.Applied {
		t.Fatalf("accepted: %v %+v", err, response)
	}
	if got := readMailTestFile(t, postfixVirtualPath); got != "old@example.com target@example.net\n" {
		t.Fatalf("virtual map changed: %q", got)
	}
}

// Deleting a mailbox whose forwarding kept its mail: the mail goes on to the
// other destinations, and no copy is addressed to the mailbox that is gone.
func TestDeleteMailAccountTakesTheMailboxOutOfItsOwnForwarding(t *testing.T) {
	configureMailMutationTest(t)
	writeMailTestFile(t, dovecotUsersPath, "info@example.com:{CRYPT}hash::::::userdb_quota_rule=*:storage=10M\n", 0o640)
	writeMailTestFile(t, postfixVBoxPath, "info@example.com example.com/info/\n", 0o644)
	writeMailTestFile(t, postfixVirtualPath, "info@example.com info@example.com,x@example.net\nsales@example.com a@example.net\n", 0o644)
	var resp transport.MailMutationResponse
	if err := (&Agent{}).DeleteMailAccount(&transport.DeleteMailAccountRequest{Email: "info@example.com"}, &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Applied {
		t.Fatal("not applied")
	}
	if got := readMailTestFile(t, postfixVirtualPath); got != "info@example.com x@example.net\nsales@example.com a@example.net\n" {
		t.Fatalf("virtual map = %q", got)
	}
}

// 21 Dec 2026: the whole map written from the Panel's state gives the
// mailboxes of a catch-all's domain their own line (the mailbox map's keys),
// and takes them away again with the catch-all.
func TestUpdateMailForwardingKeepsMailboxesUnderACatchAll(t *testing.T) {
	configureMailMutationTest(t)
	writeMailTestFile(t, postfixVBoxPath, "plain@example.com example.com/plain/\nlone@other.test other.test/lone/\n", 0o644)
	writeMailTestFile(t, postfixVirtualPath, "", 0o644)
	update := func(forwardings ...transport.MailForwarding) string {
		t.Helper()
		response := transport.MailMutationResponse{}
		if err := (&Agent{}).UpdateMailForwarding(&transport.UpdateMailForwardingRequest{Forwardings: forwardings}, &response); err != nil || !response.Applied {
			t.Fatalf("update: %v %+v", err, response)
		}
		return readMailTestFile(t, postfixVirtualPath)
	}
	sales := transport.MailForwarding{Source: "sales@example.com", Destinations: []string{"a@example.net"}}
	catchAll := transport.MailForwarding{Source: "@example.com", Destinations: []string{"catch@example.net"}}
	if got := update(sales, catchAll); got != "@example.com catch@example.net\nplain@example.com plain@example.com\nsales@example.com a@example.net\n" {
		t.Fatalf("with the catch-all: %q", got)
	}
	if got := update(sales); got != "sales@example.com a@example.net\n" {
		t.Fatalf("catch-all removed: %q", got)
	}
}

func TestMailboxMadeAndDeletedUnderACatchAllKeepsItsMail(t *testing.T) {
	configureLeftMailTest(t)
	writeMailTestFile(t, postfixVirtualPath, "@example.com catch@example.net\n", 0o644)
	if resp, err := addMailbox(t, "new@example.com", 0); err != nil || !resp.Applied {
		t.Fatalf("add: %v %+v", err, resp)
	}
	if got := readMailTestFile(t, postfixVirtualPath); got != "@example.com catch@example.net\nnew@example.com new@example.com\n" {
		t.Fatalf("after making the mailbox: %q", got)
	}
	var resp transport.MailMutationResponse
	if err := (&Agent{}).DeleteMailAccount(&transport.DeleteMailAccountRequest{Email: "new@example.com"}, &resp); err != nil || !resp.Applied {
		t.Fatalf("delete: %v %+v", err, resp)
	}
	if got := readMailTestFile(t, postfixVirtualPath); got != "@example.com catch@example.net\n" {
		t.Fatalf("after deleting the mailbox: %q", got)
	}
}
