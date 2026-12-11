package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/dnslistener"
)

// The address a check of this server's own DNS zones asks (alpha.164, the
// alpha.163 lab's hold on Debian with PowerDNS): the first of the machine's
// global addresses, in publicListenAddresses' order, at which the server's
// DNS service (named or pdns_server) is bound on port 53 for both UDP and
// TCP, either to that address or to the wildcard of its family. It is
// established by reading the listening sockets with the trusted ss (the same
// read the package guards use), never by sending a query. Before alpha.164
// the first address was taken whether the DNS service listened there or not:
// a VPN address (10.8.0.1) that sorts before the address PowerDNS was set up
// with made every check ask an address nobody answers at, and the Agent then
// held every change on the server.
//
// Engine-neutral: BIND binds every address it is configured for, PowerDNS
// the addresses of its managed configuration or the ones the owner wrote
// there by hand (D-022: the owner's configuration is read, not assumed).
// Only the choice changes; every proof that uses it keeps its own rules
// (UDP and TCP, the exact answers, the exact local address of a deletion
// proof). Never loopback, link-local or unspecified.
//
// Kendi DNS bölgelerimizin denetiminin sorduğu adres: makinenin genel
// adreslerinden, DNS hizmetinin (named ya da pdns_server) 53. portta hem UDP
// hem TCP için dinlediği ilki (adresin kendisine ya da ailesinin joker
// adresine bağlı). Dinleyen soketler okunarak bulunur, sorgu gönderilmez.

// dnsAuthorityProcesses are the DNS services whose sockets count.
var dnsAuthorityProcesses = map[string]bool{"named": true, "pdns_server": true}

// dnsAuthorityListenerTimeout bounds the one ss read of a choice.
const dnsAuthorityListenerTimeout = 10 * time.Second

// Test seams: the machine's addresses and the port-53 listener inventory.
var (
	dnsAuthorityHostAddresses     = publicListenAddresses
	dnsAuthorityListenerInventory = readDNSPort53ListenerInventory
)

// dnsZoneAuthorityAnswerAddress is the one choice every caller uses; tests
// replace it where they do not test the choice itself.
var dnsZoneAuthorityAnswerAddress = chooseDNSZoneAuthorityAnswerAddress

// errDNSAuthorityNotListening: the DNS service is bound at none of the
// machine's global addresses. An unmet prerequisite, not an unknown result.
var errDNSAuthorityNotListening = errors.New(
	"the DNS service does not listen on port 53 for both UDP and TCP at any of this server's global addresses",
)

// dnsAuthorityNotListening reports the unmet prerequisite, through wrapping.
func dnsAuthorityNotListening(err error) bool {
	return errors.Is(err, errDNSAuthorityNotListening)
}

func chooseDNSZoneAuthorityAnswerAddress(ctx context.Context) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	addresses, err := dnsAuthorityHostAddresses(ctx)
	if err != nil {
		return "", fmt.Errorf("discover this server's addresses: %w", err)
	}
	readCtx, cancel := context.WithTimeout(ctx, dnsAuthorityListenerTimeout)
	defer cancel()
	inventory, err := dnsAuthorityListenerInventory(readCtx)
	if err != nil {
		return "", fmt.Errorf("read the DNS service's listening sockets: %w", err)
	}
	return pickDNSAuthorityAnswerAddress(addresses, string(inventory))
}

// pickDNSAuthorityAnswerAddress is the choice on read facts: the first
// address of addresses (kept in their order) at which a DNS service socket is
// bound for UDP and for TCP. A malformed row that names a DNS service's
// process makes the read unknown (an error), never a guess. A malformed row of
// any other program is skipped: only the DNS services' rows can make an
// address chosen, so skipping it neither chooses nor hides one. The choice
// only names the address the proof asks; the proof itself is unchanged and
// strict.
func pickDNSAuthorityAnswerAddress(addresses []string, inventory string) (string, error) {
	type bound struct{ udp, tcp bool }
	exact := map[string]*bound{}
	wildcard := map[string]*bound{"4": {}, "6": {}}
	for _, line := range strings.Split(inventory, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row, err := dnslistener.ParseRow(line)
		if err != nil {
			if namesDNSAuthorityProcess(line) {
				return "", fmt.Errorf("read the DNS service's listening sockets: %w", err)
			}
			continue
		}
		if !dnsAuthorityProcesses[row.Process] {
			continue
		}
		var target *bound
		switch {
		case row.Address.IsUnspecified() && row.Address.To4() != nil:
			target = wildcard["4"]
		case row.Address.IsUnspecified():
			target = wildcard["6"]
		default:
			key := canonicalDNSAuthorityIP(row.Address)
			if exact[key] == nil {
				exact[key] = &bound{}
			}
			target = exact[key]
		}
		if row.Protocol == "udp" {
			target.udp = true
		} else {
			target.tcp = true
		}
	}
	for _, candidate := range addresses {
		address := strings.TrimSpace(candidate)
		if !canonicalDNSDeletionProofIP(address) {
			continue
		}
		parsed := net.ParseIP(address)
		if parsed == nil || parsed.IsLoopback() || parsed.IsLinkLocalUnicast() || parsed.IsUnspecified() {
			continue
		}
		family := "6"
		if parsed.To4() != nil {
			family = "4"
		}
		own := exact[address]
		wild := wildcard[family]
		udp := wild.udp || (own != nil && own.udp)
		tcp := wild.tcp || (own != nil && own.tcp)
		if udp && tcp {
			return address, nil
		}
	}
	return "", errDNSAuthorityNotListening
}

// namesDNSAuthorityProcess reports whether an ss row's text names one of
// dnsAuthorityProcesses as a socket user, as `("named",` or `("pdns_server",`.
func namesDNSAuthorityProcess(line string) bool {
	for process := range dnsAuthorityProcesses {
		if strings.Contains(line, `("`+process+`",`) {
			return true
		}
	}
	return false
}

func canonicalDNSAuthorityIP(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.String()
}

// requireDNSZoneAuthorityAnswerAddress is the check made BEFORE a zone change
// whose result is proved at the chosen address: when the DNS service answers
// at none of the server's addresses, nothing is changed and the refusal is
// the unmet prerequisite, not a hold of every other change. Any other failure
// of the read is returned as it is, also before anything is changed.
func requireDNSZoneAuthorityAnswerAddress(ctx context.Context) error {
	if _, err := dnsZoneAuthorityAnswerAddress(ctx); err != nil {
		return fmt.Errorf("choose the address this server's DNS answers at: %w", err)
	}
	return nil
}
