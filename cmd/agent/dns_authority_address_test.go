package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// The alpha.163 lab's server: PowerDNS set up at 192.0.3.210, the VPN's
// 10.8.0.1 added later and sorting first.
const (
	dnsAuthorityLabVPN    = "10.8.0.1"
	dnsAuthorityLabPublic = "192.0.3.210"
)

func ssRow(protocol, endpoint, process string) string {
	state, peer := "UNCONN", "0.0.0.0:*"
	if protocol == "tcp" {
		state = "LISTEN"
	}
	if strings.HasPrefix(endpoint, "[") {
		peer = "[::]:*"
	}
	return protocol + " " + state + " 0 0 " + endpoint + " " + peer +
		` users:(("` + process + `",pid=812,fd=5))`
}

func ssRows(rows ...string) string { return strings.Join(rows, "\n") + "\n" }

// dnsAuthorityTwoUsersRow is one UDP socket at the VPN address shared by two
// processes of the same program, a row dnslistener.ParseRow refuses.
func dnsAuthorityTwoUsersRow(process string) string {
	return "udp UNCONN 0 0 " + dnsAuthorityLabVPN + ":53 0.0.0.0:* users:((\"" + process +
		"\",pid=10,fd=4),(\"" + process + "\",pid=11,fd=4))"
}

// dnsAuthorityLabPublicRows: PowerDNS bound at the public address for UDP and TCP.
var dnsAuthorityLabPublicRows = ssRow("udp", dnsAuthorityLabPublic+":53", "pdns_server") + "\n" +
	ssRow("tcp", dnsAuthorityLabPublic+":53", "pdns_server")

// TestDNSAuthorityAnswerAddressChoice: the address a check asks is the first
// of the machine's addresses (in their order) where the DNS service is bound
// for UDP and TCP; never one where it is not, never one the machine no longer
// holds; no address is the unmet prerequisite.
func TestDNSAuthorityAnswerAddressChoice(t *testing.T) {
	resolverStub := ssRow("udp", "127.0.0.53%lo:53", "systemd-resolve")
	for _, tc := range []struct {
		name      string
		addresses []string
		inventory string
		want      string
		unmet     bool
		unknown   bool
	}{
		{
			name:      "VPN address first in text order and not bound",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(resolverStub,
				ssRow("udp", dnsAuthorityLabPublic+":53", "pdns_server"),
				ssRow("tcp", dnsAuthorityLabPublic+":53", "pdns_server")),
			want: dnsAuthorityLabPublic,
		},
		{
			name:      "IPv6 first and bound",
			addresses: []string{"2001:db8::5", "203.0.113.4"},
			inventory: ssRows(
				ssRow("udp", "[2001:db8::5]:53", "named"), ssRow("tcp", "[2001:db8::5]:53", "named"),
				ssRow("udp", "203.0.113.4:53", "named"), ssRow("tcp", "203.0.113.4:53", "named")),
			want: "2001:db8::5",
		},
		{
			name:      "wildcard bind answers at the first address of its family",
			addresses: []string{"2001:db8::5", dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(ssRow("udp", "0.0.0.0:53", "pdns_server"), ssRow("tcp", "0.0.0.0:53", "pdns_server")),
			want:      dnsAuthorityLabVPN,
		},
		{
			name:      "the IPv6 wildcard does not count for IPv4",
			addresses: []string{dnsAuthorityLabVPN},
			inventory: ssRows(ssRow("udp", "[::]:53", "pdns_server"), ssRow("tcp", "[::]:53", "pdns_server")),
			unmet:     true,
		},
		{
			name:      "only UDP bound",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(ssRow("udp", dnsAuthorityLabPublic+":53", "pdns_server")),
			unmet:     true,
		},
		{
			name:      "UDP on the wildcard and TCP on the address",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(ssRow("udp", "0.0.0.0:53", "named"), ssRow("tcp", dnsAuthorityLabPublic+":53", "named")),
			want:      dnsAuthorityLabPublic,
		},
		{
			name:      "nothing bound",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(resolverStub),
			unmet:     true,
		},
		{
			name:      "bound only at an address the machine no longer holds",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(ssRow("udp", "198.51.100.9:53", "pdns_server"), ssRow("tcp", "198.51.100.9:53", "pdns_server")),
			unmet:     true,
		},
		{
			name:      "another program's port 53 does not count",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(
				ssRow("udp", dnsAuthorityLabVPN+":53", "dnsmasq"), ssRow("tcp", dnsAuthorityLabVPN+":53", "dnsmasq"),
				ssRow("udp", dnsAuthorityLabPublic+":53", "pdns_server"), ssRow("tcp", dnsAuthorityLabPublic+":53", "pdns_server")),
			want: dnsAuthorityLabPublic,
		},
		{
			name:      "a malformed listener row is unknown, not a choice",
			addresses: []string{dnsAuthorityLabPublic},
			inventory: "udp UNCONN 0 0 *:53 *:* users:((\"pdns_server\",pid=812,fd=5))\n",
			unknown:   true,
		},
		{
			name:      "another program's socket with two users is skipped",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(dnsAuthorityTwoUsersRow("dnsmasq"), dnsAuthorityLabPublicRows),
			want:      dnsAuthorityLabPublic,
		},
		{
			name:      "a row without a users column is skipped",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows("udp UNCONN 0 0 "+dnsAuthorityLabVPN+":53 0.0.0.0:*", dnsAuthorityLabPublicRows),
			want:      dnsAuthorityLabPublic,
		},
		{
			name:      "another program's row at an address spelling the parser refuses is skipped",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows("udp UNCONN 0 0 *:53 *:* users:((\"dnsmasq\",pid=10,fd=4))", dnsAuthorityLabPublicRows),
			want:      dnsAuthorityLabPublic,
		},
		{
			name:      "a malformed row of pdns_server is unknown",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(dnsAuthorityTwoUsersRow("pdns_server"), dnsAuthorityLabPublicRows),
			unknown:   true,
		},
		{
			name:      "a malformed row of named is unknown",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(dnsAuthorityTwoUsersRow("named"), dnsAuthorityLabPublicRows),
			unknown:   true,
		},
		{
			name:      "only unrelated rows, parsed or not",
			addresses: []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic},
			inventory: ssRows(resolverStub,
				ssRow("tcp", dnsAuthorityLabPublic+":53", "dnsmasq"),
				dnsAuthorityTwoUsersRow("dnsmasq"),
				"udp UNCONN 0 0 "+dnsAuthorityLabVPN+":53 0.0.0.0:*",
				"udp UNCONN 0 0 *:53 *:* users:((\"dnsmasq\",pid=10,fd=4))"),
			unmet: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pickDNSAuthorityAnswerAddress(tc.addresses, tc.inventory)
			switch {
			case tc.unmet:
				if !dnsAuthorityNotListening(err) || got != "" {
					t.Fatalf("got %q err=%v, want the unmet prerequisite", got, err)
				}
			case tc.unknown:
				if err == nil || dnsAuthorityNotListening(err) || got != "" {
					t.Fatalf("got %q err=%v, want an unknown read", got, err)
				}
			default:
				if err != nil || got != tc.want {
					t.Fatalf("got %q err=%v, want %q", got, err, tc.want)
				}
			}
		})
	}
}

// useDNSAuthorityLabHost puts the lab's server behind the choice's seams:
// the VPN address first, PowerDNS bound only at the public address.
func useDNSAuthorityLabHost(t *testing.T, inventory string) {
	t.Helper()
	previousAddresses, previousInventory := dnsAuthorityHostAddresses, dnsAuthorityListenerInventory
	t.Cleanup(func() {
		dnsAuthorityHostAddresses, dnsAuthorityListenerInventory = previousAddresses, previousInventory
	})
	dnsAuthorityHostAddresses = func(context.Context) ([]string, error) {
		return []string{dnsAuthorityLabVPN, dnsAuthorityLabPublic}, nil
	}
	dnsAuthorityListenerInventory = func(context.Context) ([]byte, error) { return []byte(inventory), nil }
}

var dnsAuthorityLabInventory = ssRows(
	ssRow("udp", dnsAuthorityLabPublic+":53", "pdns_server"),
	ssRow("tcp", dnsAuthorityLabPublic+":53", "pdns_server"))

// TestEveryDNSCheckAsksTheBoundAddress: the four places that took the first
// address now ask where the DNS service is bound.
func TestEveryDNSCheckAsksTheBoundAddress(t *testing.T) {
	useDNSAuthorityLabHost(t, dnsAuthorityLabInventory)
	previousProbe := probeDNSZoneSOA
	t.Cleanup(func() { probeDNSZoneSOA = previousProbe })
	var asked []string
	probeDNSZoneSOA = func(_ context.Context, network, address, _ string) (dnsSOAProbeResult, error) {
		asked = append(asked, network+" "+address)
		if address != dnsAuthorityLabPublic {
			return dnsSOAProbeResult{}, errors.New("connection refused")
		}
		return dnsSOAProbeResult{LocalIP: address, Authoritative: true, RCode: dnsRCodeNoError, SOASerials: []uint32{7}}, nil
	}
	expected := []expectedDNSZoneAuthority{{Domain: "a163n.test", Serial: 7}}
	ctx := context.Background()
	if err := verifyDNSZoneAuthorities(ctx, expected); err != nil {
		t.Fatalf("zone check: %v", err)
	}
	if err := verifyBINDV3Authorities(ctx, expected); err != nil {
		t.Fatalf("BIND zone check: %v", err)
	}
	for _, want := range []string{"udp " + dnsAuthorityLabPublic, "tcp " + dnsAuthorityLabPublic} {
		found := false
		for _, got := range asked {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("asked %v, missing %q", asked, want)
		}
	}
	for _, got := range asked {
		if strings.HasSuffix(got, " "+dnsAuthorityLabVPN) {
			t.Fatalf("a check asked the VPN address: %v", asked)
		}
	}
	if address, err := standalonePDNSDeletionProofAddress(ctx); err != nil || address != dnsAuthorityLabPublic {
		t.Fatalf("deletion proof address %q err=%v", address, err)
	}
	if address, err := bindLocalProofAddress(); err != nil || address != dnsAuthorityLabPublic {
		t.Fatalf("pair proof address %q err=%v", address, err)
	}
}

// TestNoBoundAddressIsTheUnmetPrerequisite: the check made before a change
// refuses with the unmet prerequisite; the proofs return it, never a pass.
func TestNoBoundAddressIsTheUnmetPrerequisite(t *testing.T) {
	useDNSAuthorityLabHost(t, "")
	previousProbe := probeDNSZoneSOA
	t.Cleanup(func() { probeDNSZoneSOA = previousProbe })
	probeDNSZoneSOA = func(context.Context, string, string, string) (dnsSOAProbeResult, error) {
		t.Fatal("a probe was sent although no address qualifies")
		return dnsSOAProbeResult{}, nil
	}
	ctx := context.Background()
	if err := requireDNSZoneAuthorityAnswerAddress(ctx); !dnsAuthorityNotListening(err) {
		t.Fatalf("pre-change check: %v", err)
	}
	expected := []expectedDNSZoneAuthority{{Domain: "a163n.test", Serial: 7}}
	if err := verifyDNSZoneAuthorities(ctx, expected); !dnsAuthorityNotListening(err) {
		t.Fatalf("zone check: %v", err)
	}
	if err := verifyBINDV3Authorities(ctx, expected); !dnsAuthorityNotListening(err) {
		t.Fatalf("BIND zone check: %v", err)
	}
	if _, err := standalonePDNSDeletionProofAddress(ctx); !dnsAuthorityNotListening(err) {
		t.Fatalf("deletion proof: %v", err)
	}
	// A read that fails is not the unmet prerequisite.
	dnsAuthorityListenerInventory = func(context.Context) ([]byte, error) { return nil, errors.New("ss failed") }
	if err := requireDNSZoneAuthorityAnswerAddress(ctx); err == nil || dnsAuthorityNotListening(err) {
		t.Fatalf("failed read: %v", err)
	}
}
