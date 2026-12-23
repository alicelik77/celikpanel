package main

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	testMailIPv4 = "192.0.2.15"
	testMailIPv6 = "2001:db8::15"
)

// Which addresses mail leaves from is the mail server role's answer.
func TestSendingAddressesFollowTheMailServersOwnSettings(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings map[string]string
		ipv6     string
		want     []smtpSendingAddress
	}{
		{"both families", map[string]string{"inet_protocols": "all"}, testMailIPv6, []smtpSendingAddress{{"ipv4", testMailIPv4}, {"ipv6", testMailIPv6}}},
		{"both, listed", map[string]string{"inet_protocols": "ipv4, ipv6"}, testMailIPv6, []smtpSendingAddress{{"ipv4", testMailIPv4}, {"ipv6", testMailIPv6}}},
		{"IPv4 only", map[string]string{"inet_protocols": "ipv4"}, testMailIPv6, []smtpSendingAddress{{"ipv4", testMailIPv4}}},
		{"no IPv6 on the server", map[string]string{"inet_protocols": "all"}, "", []smtpSendingAddress{{"ipv4", testMailIPv4}}},
		{"a private IPv6 address", map[string]string{"inet_protocols": "all"}, "fd00::15", []smtpSendingAddress{{"ipv4", testMailIPv4}}},
		{"chosen source addresses", map[string]string{"inet_protocols": "all", "smtp_bind_address": "192.0.2.77", "smtp_bind_address6": "2001:db8::77"}, testMailIPv6, []smtpSendingAddress{{"ipv4", "192.0.2.77"}, {"ipv6", "2001:db8::77"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := smtpSendingHost{
				postconf: func(_ context.Context, name string) (string, error) { return tc.settings[name], nil },
				source: func(_ context.Context, family string) string {
					if family == transport.MailFamilyIPv6 {
						return tc.ipv6
					}
					return testMailIPv4
				},
			}
			if got := host.addresses(context.Background()); !slices.Equal(got, tc.want) {
				t.Fatalf("addresses = %+v, want %+v", got, tc.want)
			}
		})
	}
	unread := smtpSendingHost{postconf: func(context.Context, string) (string, error) { return "", errors.New("not installed") }}
	if got := unread.addresses(context.Background()); got != nil {
		t.Fatalf("a mail server that cannot be read has no answer: %+v", got)
	}
}

// Each address gets its own answer from public DNS.
func TestEverySendingAddressIsLookedUpByItself(t *testing.T) {
	const host = "mail.example.test"
	v4Reverse := "15.2.0.192.in-addr.arpa"
	type zone struct {
		ptr4, ptr6 string
		a, aaaa    map[string]string
	}
	good := map[string]string{host: testMailIPv4}
	good6 := map[string]string{host: testMailIPv6}
	for _, tc := range []struct {
		name string
		zone zone
		want transport.MailSendingAddress // IPv6; the IPv4 answer is right in every case
	}{
		{"both right", zone{host, host, good, good6}, transport.MailSendingAddress{PTR: host, PTRAligned: true, LeadsBack: "yes", HostAddresses: []string{testMailIPv6}}},
		{"no reverse name", zone{host, "", good, good6}, transport.MailSendingAddress{HostAddresses: []string{testMailIPv6}}},
		{"reverse name that does not exist", zone{host, "old.example.test", good, good6}, transport.MailSendingAddress{PTR: "old.example.test", LeadsBack: "no", HostAddresses: []string{testMailIPv6}}},
		{"another name that leads back", zone{host, "vps.example.test", good, map[string]string{host: testMailIPv6, "vps.example.test": testMailIPv6}}, transport.MailSendingAddress{PTR: "vps.example.test", LeadsBack: "yes", HostAddresses: []string{testMailIPv6}}},
		{"no AAAA", zone{host, host, good, nil}, transport.MailSendingAddress{PTR: host, PTRAligned: true, LeadsBack: "no"}},
		{"another AAAA", zone{host, host, good, map[string]string{host: "2001:db8::99"}}, transport.MailSendingAddress{PTR: host, PTRAligned: true, LeadsBack: "no", HostAddresses: []string{"2001:db8::99"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := mailDNSFixture(t, func(name string, kind uint16) []byte {
				switch kind {
				case dnsTypePTR:
					target := tc.zone.ptr6
					if name == v4Reverse {
						target = tc.zone.ptr4
					}
					if target == "" {
						return nil
					}
					data, _ := encodeDNSName(target)
					return data
				case 28:
					if ip := net.ParseIP(tc.zone.aaaa[name]); ip != nil {
						return ip.To16()
					}
				case 1:
					if ip := net.ParseIP(tc.zone.a[name]); ip != nil {
						return ip.To4()
					}
				}
				return nil
			})
			resp := &MailHealthResponse{ServerIP: testMailIPv4, Myhostname: host}
			recordMailSendingAddresses(context.Background(), resp, []smtpSendingAddress{{"ipv4", testMailIPv4}, {"ipv6", testMailIPv6}}, []string{server})
			if len(resp.Addresses) != 2 {
				t.Fatalf("addresses = %+v", resp.Addresses)
			}
			if !resp.FCrDNS || resp.PTR != host {
				t.Fatalf("the fields an older Panel reads changed: %+v", resp)
			}
			if four := resp.Addresses[0]; four.PTR != host || four.LeadsBack != "yes" || four.IP != testMailIPv4 {
				t.Fatalf("IPv4 = %+v", four)
			}
			got := resp.Addresses[1]
			if got.Family != "ipv6" || got.IP != testMailIPv6 || got.Lookup != transport.MailDNSLookupDone || got.HostLookup != transport.MailDNSLookupDone ||
				got.PTR != tc.want.PTR || got.PTRAligned != tc.want.PTRAligned || got.LeadsBack != tc.want.LeadsBack || !slices.Equal(got.HostAddresses, tc.want.HostAddresses) {
				t.Fatalf("IPv6 = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestAnUnansweredSendingAddressIsFailedNotMissing(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := listener.Addr().String()
	_ = listener.Close()
	got := mailSendingAddressFacts(context.Background(), "ipv6", testMailIPv6, "mail.example.test", []string{closed})
	if got.Lookup != transport.MailDNSLookupFailed || got.HostLookup != transport.MailDNSLookupFailed || got.LookupError != transport.MailDNSLookupErrorRefused {
		t.Fatalf("facts = %+v", got)
	}
	if got := mailSendingAddressFacts(context.Background(), "ipv6", testMailIPv6, "web1", []string{closed}); got.Lookup != "" {
		t.Fatalf("a host name that cannot be looked up: %+v", got)
	}
}

func TestMailPortsOnIPv6(t *testing.T) {
	const any4, any6 = "00000000", "00000000000000000000000000000000"
	table := func(entries ...string) string {
		out := "  sl  local_address rem_address   st\n"
		for _, entry := range entries {
			out += "   0: " + entry + " 00000000:0000 0A 0 0\n"
		}
		return out
	}
	for _, tc := range []struct{ name, tcp, tcp6, want string }{
		{"separate sockets", table(any4+":0019", any4+":03E1"), table(any6+":0019", any6+":03E1"), "listen"},
		{"one socket for both", "", table(any6+":0019", any6+":024B"), "listen"},
		{"a service that is off", table(any4 + ":0019"), table(any6 + ":0019"), "listen"},
		{"IMAPS on IPv4 only", table(any4+":0019", any4+":03E1"), table(any6 + ":0019"), "missing"},
		{"465 on IPv4 only", table(any4+":0019", any4+":01D1"), table(any6 + ":0019"), "missing"},
		{"587 on the loopback only", table(any4 + ":0019"), table(any6+":0019", "00000000000000000000000001000000:024B"), "missing"},
		{"nothing on 25", "", "", "missing"},
	} {
		if got := mailPortsIPv6(tc.tcp, tc.tcp6); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}
