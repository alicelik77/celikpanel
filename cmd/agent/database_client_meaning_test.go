package main

import (
	"strings"
	"testing"
)

// Lab, 1 Dec 2026: MariaDB's refusal of the address a client came from
// (ERROR 1130, inside the client's TLS ERROR 2002) is said as what it is, not
// as "nothing answered"; a true "cannot connect" still is.
func TestDatabaseClientMeaningTellsARefusedHostFromNoAnswer(t *testing.T) {
	refused := databaseClientMeaning("ERROR 2002 (HY000): Received error packet before completion of TLS handshake. The authenticity of the following error cannot be verified: 1130 - Host '::1' is not allowed to connect to this MariaDB server")
	if !strings.Contains(refused, "refused the address") || strings.Contains(refused, "nothing answered") {
		t.Fatalf("refused address = %q", refused)
	}
	down := databaseClientMeaning("ERROR 2002 (HY000): Can't connect to local server through socket '/run/mysqld/mysqld.sock' (2)")
	if down != "nothing answered at this server's database engine" {
		t.Fatalf("no engine = %q", down)
	}
}
