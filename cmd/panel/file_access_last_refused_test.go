package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheLastRefusedChangeIsTheAdministratorsNote (lab fix round, 15 December
// 2026, F6): the reason of the account's last change that the server refused
// reaches the administrator's page as a standing note, also when the customer
// pressed; a customer or a reseller reads a refusal in the answer only.
func TestTheLastRefusedChangeIsTheAdministratorsNote(t *testing.T) {
	state := transport.FileAccessStateResponse{Account: transport.FileAccessAccount{LastRefused: transport.FileAccessRefusedSSHDRejected}}
	if got := fileAccessStateFor(state, true).Account.LastRefused; got != transport.FileAccessRefusedSSHDRejected {
		t.Fatalf("the administrator reads %q", got)
	}
	if got := fileAccessStateFor(state, false).Account.LastRefused; got != "" {
		t.Fatalf("a customer reads %q", got)
	}
}
