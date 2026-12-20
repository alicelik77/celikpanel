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
