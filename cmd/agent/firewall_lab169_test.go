package main

import (
	"fmt"
	"strings"
	"testing"
)

// alpha.169 fix round (D6 part 3): the real-system check added one rule by
// hand (`nft add rule inet celikpanel_fw input tcp dport 8123 accept`) and the
// Security page's Firewall card then showed only "8123/tcp, 53/udp" (and
// Components "Open ports: 2") while CelikPanel's own set still let in 21, 22,
// 53, 80, 443, 1923, 1925 and the passive range. The status reads every
// accepting rule of the table: sets, ranges and single ports.
func TestFirewallStatusListsEveryPortEveryAcceptingRuleLetsIn(t *testing.T) {
	firewallLastRestoreError = ""
	passive := make([]string, 0, 50)
	for port := 40000; port <= 40049; port++ {
		passive = append(passive, fmt.Sprint(port))
	}
	// The table as `nft list table inet celikpanel_fw` printed it in the lab.
	lab := "table inet " + fwTable + " {\n" +
		"\tchain input {\n" +
		"\t\ttype filter hook input priority filter; policy drop;\n" +
		"\t\tiif \"lo\" accept\n" +
		"\t\tct state established,related accept\n" +
		"\t\tct state invalid drop\n" +
		"\t\tmeta l4proto icmp accept\n" +
		"\t\tmeta l4proto ipv6-icmp accept\n" +
		"\t\ttcp dport { 21, 22, 53, 80, 443, 1923, 1925, " + strings.Join(passive, ", ") + " } accept\n" +
		"\t\tudp dport 53 accept\n" +
		"\t\ttcp dport 8123 accept\n" +
		"\t}\n}\n"
	wantTCP := "[21 22 53 80 443 1923 1925 8123 " + strings.Join(passive, " ") + "]"
	status := func(listing string) FirewallStatusResponse {
		t.Helper()
		var resp FirewallStatusResponse
		if err := firewallStatusWithRunnerAndStore(&fakeFirewallCommandRunner{tablePresent: true, oldPolicy: listing}, &fakeFirewallStateStore{}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	got := status(lab)
	if fmt.Sprint(got.TCPPorts) != wantTCP || fmt.Sprint(got.UDPPorts) != "[53]" {
		t.Fatalf("lab table: tcp %v udp %v, want tcp %s udp [53]", got.TCPPorts, got.UDPPorts, wantTCP)
	}
	if n := len(got.TCPPorts) + len(got.UDPPorts); n != 59 {
		t.Fatalf("open ports: %d, want 59", n)
	}

	// The same ports written as ranges, in a set and alone; the match may come
	// after another one or before a counter. A rule that drops or rejects, a
	// negation and a named set let in nothing this reader can name.
	ranged := "table inet " + fwTable + " {\n" +
		"\tchain input {\n" +
		"\t\ttype filter hook input priority filter; policy drop;\n" +
		"\t\ttcp dport { 21-22, 80, 40000-40049 } accept\n" +
		"\t\ttcp dport 8000-8002 counter packets 0 bytes 0 accept\n" +
		"\t\tip saddr 10.0.0.0/8 tcp dport 5432 accept\n" +
		"\t\tudp dport { 53, 953 } accept\n" +
		"\t\ttcp dport 6000 drop\n" +
		"\t\tudp dport 7000 reject\n" +
		"\t\ttcp dport != 9000 accept\n" +
		"\t\ttcp dport @owner_ports accept\n" +
		"\t}\n}\n"
	got = status(ranged)
	wantTCP = "[21 22 80 5432 8000 8001 8002 " + strings.Join(passive, " ") + "]"
	if fmt.Sprint(got.TCPPorts) != wantTCP || fmt.Sprint(got.UDPPorts) != "[53 953]" {
		t.Fatalf("ranges: tcp %v udp %v, want tcp %s udp [53 953]", got.TCPPorts, got.UDPPorts, wantTCP)
	}
}
