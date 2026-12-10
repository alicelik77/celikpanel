package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN's filter (8 December 2026; first fix round 10 December 2026;
// docs/VPN.md "What a VPN client reaches"). In the VPN's own table
// (inet celikpanel_vpn), besides the masquerade chain, three chains drop and
// count:
//
//   - forward: a device's packet to another device, any IPv6 packet from a
//     device, a device's packet to an address that is not a public address of
//     another machine (netguard.InternalIPv4Prefixes, the one rule), a
//     device's packet out of any interface but the masquerade one, a device's
//     TCP to port 25, and a new flow towards the VPN interface from any other
//     interface;
//   - output: a new flow towards the VPN interface opened by any account of
//     this server other than root (a hosted site's or program's code);
//   - input: from the VPN interface, IPv6, and IPv4 to an address that is not
//     public other than the tunnel's own server address (a service that
//     listens only on the server's private-network address).
//
// Every rule names the VPN interface on its way in or out, so nothing that
// neither enters nor leaves the VPN is matched. Every rule carries the
// marker comment with the filter's version (vpnForwardFilterVersion).
//
// The configuration holds the filter as one PostUp line after the masquerade
// line (which stays byte for byte): one nft transaction that adds the table
// if needed, and for each chain adds it, flushes it and adds its rules, so it
// is safe at every start, also in a configuration without CelikPanel's
// PostDown. A server that already runs the VPN gets it from
// Agent.VPNForwardFilterV1: the running table gets the chains without the
// interface going down (a transaction without "add table": if the VPN is
// restarting and the table is gone, nothing is created), then the
// configuration gets the line. A configuration or table that is not what
// CelikPanel wrote is left alone and named. The Agent keeps a record of
// having written the line, so an owner who removed it is not overruled
// (D-022).
//
// VPN'in süzgeci: VPN tablosunda üç zincir; cihazlar yalnız başka makinelerin
// kamusal adreslerine ulaşır, sunucudaki programlar cihazlara bağlantı açamaz,
// cihazlar sunucunun özel ağ adresindeki hizmetlere ulaşamaz.

const (
	// vpnForwardFilterVersion is the filter's version, carried in every
	// rule's marker comment. Any change of the rendered line or rules is a
	// new version (TestVPNForwardFilterRenderedLineIsPinned); a line of an
	// earlier version is replaced by the step.
	vpnForwardFilterVersion = 1
	// wgFilterMarkerPrefix is the marker comment's prefix; the version
	// follows it.
	wgFilterMarkerPrefix = "celikpanel-vpn-filter-v"

	vpnConfigHeader   = "# CelikPanel VPN server - managed by the panel."
	vpnConfigPostDown = "PostDown = nft delete table inet celikpanel_vpn"

	vpnForwardFilterRecordName = "vpn-forward-filter.json"
)

// vpnFilterChainNames are the filter's chains, in the order they are added.
var vpnFilterChainNames = []string{"forward", "output", "input"}

func vpnFilterMarker(version int) string { return wgFilterMarkerPrefix + strconv.Itoa(version) }

// vpnMasqueradePostUp is the masquerade line every release since alpha.1
// writes (SetupVPN); its bytes never change, so an earlier release keeps
// recognising the configuration.
func vpnMasqueradePostUp(wan string) string {
	return fmt.Sprintf(
		`nft add table inet celikpanel_vpn '{ comment "%s"; }'; nft add chain inet celikpanel_vpn postrouting '{ type nat hook postrouting priority 100 ; }'; nft add rule inet celikpanel_vpn postrouting ip saddr %s oifname "%s" masquerade comment "%s"`,
		wgNFTMarker, wgSubnet, wan, wgNFTMarker,
	)
}

// vpnFilterRanges is the set every "not public" rule holds: the one rule's
// IPv4 prefixes (internal/netguard), as nft reads them.
func vpnFilterRanges() []netip.Prefix { return netguard.InternalIPv4Prefixes() }

func vpnFilterSet() string {
	ranges := vpnFilterRanges()
	parts := make([]string, len(ranges))
	for index, prefix := range ranges {
		parts[index] = prefix.String()
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// vpnFilterChainRules are each chain's matches, in their order (without the
// counter, the verdict and the comment, which every rule shares).
func vpnFilterChainRules(wan string) map[string][]string {
	set := vpnFilterSet()
	iif, oif := fmt.Sprintf(`iifname "%s"`, wgIface), fmt.Sprintf(`oifname "%s"`, wgIface)
	notReply := "ct state != { established, related }"
	return map[string][]string{
		"forward": {
			iif + " " + oif,
			iif + " meta nfproto ipv6",
			iif + " ip daddr " + set,
			iif + fmt.Sprintf(` oifname != "%s"`, wan),
			iif + " tcp dport 25",
			oif + " " + notReply,
		},
		"output": {
			oif + " meta skuid != 0 " + notReply,
		},
		"input": {
			iif + " meta nfproto ipv6",
			iif + " ip daddr != " + wgServerIP + " ip daddr " + set,
		},
	}
}

// renderVPNFilterScript is the filter as one nft command line at a version:
// one transaction. The configuration's line begins with "add table" so it
// stands alone; the live add (live) does not, so it fails as a whole when the
// table is gone.
func renderVPNFilterScript(wan string, live bool, version int) string {
	var commands []string
	if !live {
		commands = append(commands, "add table inet celikpanel_vpn")
	}
	rules := vpnFilterChainRules(wan)
	for _, chain := range vpnFilterChainNames {
		commands = append(commands,
			fmt.Sprintf("add chain inet celikpanel_vpn %s { type filter hook %s priority 0; policy accept; }", chain, chain),
			"flush chain inet celikpanel_vpn "+chain)
		for _, match := range rules[chain] {
			commands = append(commands, fmt.Sprintf(`add rule inet celikpanel_vpn %s %s counter drop comment "%s"`, chain, match, vpnFilterMarker(version)))
		}
	}
	return strings.Join(commands, "; ")
}

// vpnForwardFilterScript is the current version's script.
func vpnForwardFilterScript(wan string, live bool) string {
	return renderVPNFilterScript(wan, live, vpnForwardFilterVersion)
}

// vpnForwardFilterPostUp is the configuration's filter line; wg-quick runs it
// through bash, so the script is in single quotes (it holds none itself, nor
// a '#', which wg-quick reads as a comment, nor a '%').
func vpnForwardFilterPostUp(wan string) string {
	return vpnFilterPostUpAt(wan, vpnForwardFilterVersion)
}

func vpnFilterPostUpAt(wan string, version int) string {
	return "PostUp = nft '" + renderVPNFilterScript(wan, false, version) + "'"
}

// splitNFTCommands cuts a script at the semicolons that are not inside
// braces.
func splitNFTCommands(script string) []string {
	var commands []string
	depth, start := 0, 0
	for index, char := range script {
		switch char {
		case '{':
			depth++
		case '}':
			depth--
		case ';':
			if depth == 0 {
				commands = append(commands, strings.TrimSpace(script[start:index]))
				start = index + 1
			}
		}
	}
	return append(commands, strings.TrimSpace(script[start:]))
}

// vpnFilterLineVersion answers the version of a filter line of ours, by its
// structure: `PostUp = nft '<script>'`, every command of the script works on
// the table inet celikpanel_vpn and its filter chains, and every rule carries
// the marker of one version. A line without a versioned marker (the
// unreleased form of 8 December 2026) is not ours.
func vpnFilterLineVersion(line string) (int, bool) {
	script, ok := strings.CutPrefix(line, "PostUp = nft '")
	if !ok {
		return 0, false
	}
	script, ok = strings.CutSuffix(script, "'")
	if !ok || strings.ContainsAny(script, "'#%") {
		return 0, false
	}
	version := 0
	for _, command := range splitNFTCommands(script) {
		if command == "add table inet celikpanel_vpn" {
			continue
		}
		var rest string
		switch {
		case strings.HasPrefix(command, "add chain inet celikpanel_vpn "):
			rest = strings.TrimPrefix(command, "add chain inet celikpanel_vpn ")
		case strings.HasPrefix(command, "flush chain inet celikpanel_vpn "):
			rest = strings.TrimPrefix(command, "flush chain inet celikpanel_vpn ")
		case strings.HasPrefix(command, "add rule inet celikpanel_vpn "):
			rest = strings.TrimPrefix(command, "add rule inet celikpanel_vpn ")
			found, ok := vpnFilterRuleVersion(rest)
			if !ok || (version != 0 && found != version) {
				return 0, false
			}
			version = found
		default:
			return 0, false
		}
		chain, _, _ := strings.Cut(rest, " ")
		if !vpnFilterChainName(chain) {
			return 0, false
		}
	}
	return version, version > 0
}

var vpnFilterMarkerPattern = regexp.MustCompile(` drop comment "` + regexp.QuoteMeta(wgFilterMarkerPrefix) + `([1-9][0-9]{0,3})"$`)

func vpnFilterRuleVersion(rule string) (int, bool) {
	match := vpnFilterMarkerPattern.FindStringSubmatch(rule)
	if match == nil {
		return 0, false
	}
	version, err := strconv.Atoi(match[1])
	return version, err == nil
}

func vpnFilterChainName(name string) bool {
	for _, known := range vpnFilterChainNames {
		if name == known {
			return true
		}
	}
	return false
}

type vpnConfigForm int

const (
	vpnConfigOther vpnConfigForm = iota
	// vpnConfigEarlier: CelikPanel's configuration without a filter line.
	vpnConfigEarlier
	// vpnConfigFilterEarlier: CelikPanel's configuration with the filter
	// line of an earlier version.
	vpnConfigFilterEarlier
	// vpnConfigFiltered: CelikPanel's configuration with the current line.
	vpnConfigFiltered
)

// classifyVPNConfig tells CelikPanel's configuration without the filter,
// with an earlier version's line, with the current line, and any other (the
// owner's, or changed by the owner). Only the interface section is read; the
// peers are the panel's ledger. wan is the masquerade rule's interface;
// filterLine is the configuration's filter line (empty without one).
func classifyVPNConfig(config []byte) (vpnConfigForm, string, string) {
	return classifyVPNConfigAt(config, vpnForwardFilterVersion)
}

func classifyVPNConfigAt(config []byte, current int) (vpnConfigForm, string, string) {
	lines := vpnInterfaceLines(config)
	if lines == nil {
		return vpnConfigOther, "", ""
	}
	if len(lines) < 7 || lines[0] != "[Interface]" || lines[1] != vpnConfigHeader ||
		lines[2] != "Address = "+wgServerIP+"/24" || lines[3] != fmt.Sprintf("ListenPort = %d", wgDefaultPt) ||
		!vpnPrivateKeyLine(lines[4]) {
		return vpnConfigOther, "", ""
	}
	wan, ok := vpnWANOfPostUp(lines[5])
	if !ok {
		return vpnConfigOther, "", ""
	}
	switch {
	case len(lines) == 7 && lines[6] == vpnConfigPostDown:
		return vpnConfigEarlier, wan, ""
	case len(lines) == 8 && lines[7] == vpnConfigPostDown && lines[6] == vpnFilterPostUpAt(wan, current):
		return vpnConfigFiltered, wan, lines[6]
	case len(lines) == 8 && lines[7] == vpnConfigPostDown:
		if version, ok := vpnFilterLineVersion(lines[6]); ok && version < current {
			return vpnConfigFilterEarlier, wan, lines[6]
		}
	}
	return vpnConfigOther, "", ""
}

// vpnInterfaceLines are the non-empty lines before the first peer, without
// the peer sync's receipt marker; nil when that marker is not well formed.
func vpnInterfaceLines(config []byte) []string {
	section := string(config)
	if index := strings.Index(section, "[Peer]"); index >= 0 {
		section = section[:index]
	}
	lines := []string{}
	for _, line := range strings.Split(section, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	if n := len(lines); n > 0 && strings.HasPrefix(lines[n-1], vpnPeerSyncReceiptMarkerPrefix) {
		if _, _, found, err := parseVPNPeerSyncReceiptMarker([]byte(lines[n-1])); err != nil || !found {
			return nil
		}
		lines = lines[:n-1]
	}
	return lines
}

func vpnPrivateKeyLine(line string) bool {
	value, ok := strings.CutPrefix(line, "PrivateKey = ")
	if !ok {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(value)
	return err == nil && len(raw) == 32 && base64.StdEncoding.EncodeToString(raw) == value
}

// vpnWANOfPostUp reads the interface of the masquerade line and answers it
// only when the line is exactly the one SetupVPN writes for it.
func vpnWANOfPostUp(line string) (string, bool) {
	value, ok := strings.CutPrefix(line, "PostUp = ")
	if !ok {
		return "", false
	}
	_, rest, ok := strings.Cut(value, `oifname "`)
	if !ok {
		return "", false
	}
	wan, _, ok := strings.Cut(rest, `"`)
	if !ok || !validLinuxInterfaceName(wan) || value != vpnMasqueradePostUp(wan) {
		return "", false
	}
	return wan, true
}

// vpnWANOfAnyConfig finds a masquerade rule's interface in any configuration
// (the owner's included), for the line the Problems now entry names.
func vpnWANOfAnyConfig(config []byte) string {
	for _, line := range strings.Split(string(config), "\n") {
		_, rest, ok := strings.Cut(line, `oifname "`)
		if !ok || !strings.Contains(line, "masquerade") {
			continue
		}
		if wan, _, ok := strings.Cut(rest, `"`); ok && validLinuxInterfaceName(wan) && wan != wgIface {
			return wan
		}
	}
	return ""
}

// vpnConfigHoldsFilter: a line of the configuration's interface section is
// the current filter line, for the interface it names (the owner's own
// configuration included).
func vpnConfigHoldsFilter(config []byte) bool {
	section := string(config)
	if index := strings.Index(section, "[Peer]"); index >= 0 {
		section = section[:index]
	}
	for _, line := range strings.Split(section, "\n") {
		_, rest, ok := strings.Cut(line, `oifname != "`)
		if !ok {
			continue
		}
		if wan, _, ok := strings.Cut(rest, `"`); ok && validLinuxInterfaceName(wan) && line == vpnForwardFilterPostUp(wan) {
			return true
		}
	}
	return false
}

// vpnConfigCarriesOurMarker: the configuration holds anything CelikPanel
// writes (its header, its table, its markers). A WireGuard configuration
// with none of them is the owner's own VPN: the filter step leaves it alone
// and says nothing about it.
func vpnConfigCarriesOurMarker(config []byte) bool {
	value := string(config)
	for _, marker := range []string{vpnConfigHeader, wgNFTMarker, "celikpanel_vpn", "celikpanel-vpn-filter"} {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}

type vpnTableFilter int

const (
	vpnTableFilterAbsent vpnTableFilter = iota
	vpnTableFilterOurs
	// vpnTableFilterEarlier: the filter chains of an earlier version.
	vpnTableFilterEarlier
	vpnTableFilterOther
)

// vpnTableListing is `nft list table inet celikpanel_vpn`, read by its
// structure: the table's comment line and each chain's lines (its type line
// first), with a rule that nft wraps over several lines joined.
type vpnTableListing struct {
	comment string
	chains  map[string][]string
}

func parseVPNTableListing(table string) (vpnTableListing, bool) {
	listing := vpnTableListing{chains: map[string][]string{}}
	var lines []string
	pending := ""
	for _, raw := range strings.Split(table, "\n") {
		line := strings.Join(strings.Fields(raw), " ")
		if line == "" {
			continue
		}
		if pending != "" {
			line, pending = pending+" "+line, ""
		}
		if !strings.HasPrefix(line, "table ") && !strings.HasPrefix(line, "chain ") &&
			strings.Count(line, "{") > strings.Count(line, "}") {
			pending = line
			continue
		}
		lines = append(lines, line)
	}
	if pending != "" || len(lines) < 2 || lines[0] != "table inet celikpanel_vpn {" || lines[len(lines)-1] != "}" {
		return listing, false
	}
	body := lines[1 : len(lines)-1]
	index := 0
	if index < len(body) && strings.HasPrefix(body[index], "comment ") {
		listing.comment = body[index]
		index++
	}
	for index < len(body) {
		name, ok := strings.CutPrefix(body[index], "chain ")
		if !ok {
			return listing, false
		}
		name, ok = strings.CutSuffix(name, " {")
		if _, seen := listing.chains[name]; !ok || seen || strings.Contains(name, " ") {
			return listing, false
		}
		index++
		chain := []string{}
		for index < len(body) && body[index] != "}" {
			chain = append(chain, body[index])
			index++
		}
		if index == len(body) {
			return listing, false
		}
		index++
		listing.chains[name] = chain
	}
	return listing, true
}

// classifyVPNTable reads `nft list table inet celikpanel_vpn`. earlier is
// true when everything outside the filter's chains is exactly the table an
// earlier release brings up for wan; filter says whether the filter's chains
// are absent, the current filter (every rule and the set's contents; the
// counters may hold any value), an earlier version's, or something else. An
// empty wan accepts the filter and the masquerade rule for any interface
// (the read that only looks).
func classifyVPNTable(table, wan string) (earlier bool, filter vpnTableFilter) {
	return classifyVPNTableAt(table, wan, vpnForwardFilterVersion)
}

func classifyVPNTableAt(table, wan string, current int) (earlier bool, filter vpnTableFilter) {
	listing, ok := parseVPNTableListing(table)
	if !ok {
		return false, vpnTableFilterOther
	}
	earlier = (listing.comment == "" || listing.comment == `comment "`+wgNFTMarker+`"`) &&
		vpnPostroutingOurs(listing.chains["postrouting"], wan)
	for name := range listing.chains {
		if name != "postrouting" && !vpnFilterChainName(name) {
			earlier = false
		}
	}
	return earlier, vpnFilterChainsState(listing, wan, current)
}

func vpnPostroutingOurs(chain []string, wan string) bool {
	if len(chain) != 2 || (chain[0] != "type nat hook postrouting priority srcnat; policy accept;" &&
		chain[0] != "type nat hook postrouting priority 100; policy accept;") {
		return false
	}
	if wan == "" {
		_, rest, ok := strings.Cut(chain[1], "ip saddr "+wgSubnet+` oifname "`)
		named, _, found := strings.Cut(rest, `"`)
		return ok && found && validLinuxInterfaceName(named) &&
			chain[1] == fmt.Sprintf(`ip saddr %s oifname "%s" masquerade comment "%s"`, wgSubnet, named, wgNFTMarker)
	}
	return chain[1] == fmt.Sprintf(`ip saddr %s oifname "%s" masquerade comment "%s"`, wgSubnet, wan, wgNFTMarker)
}

func vpnFilterChainsState(listing vpnTableListing, wan string, current int) vpnTableFilter {
	present := 0
	for _, name := range vpnFilterChainNames {
		if _, ok := listing.chains[name]; ok {
			present++
		}
	}
	if present == 0 {
		return vpnTableFilterAbsent
	}
	if present == len(vpnFilterChainNames) {
		ours := true
		for _, name := range vpnFilterChainNames {
			ours = ours && vpnFilterChainOurs(name, listing.chains[name], wan, current)
		}
		if ours {
			return vpnTableFilterOurs
		}
	}
	// An earlier version's chains: every rule of every filter chain carries
	// the marker of one version below the current one.
	version := 0
	for _, name := range vpnFilterChainNames {
		chain, ok := listing.chains[name]
		if !ok {
			continue
		}
		if len(chain) == 0 || !vpnFilterTypeLine(name, chain[0]) {
			return vpnTableFilterOther
		}
		for _, rule := range chain[1:] {
			found, ok := vpnFilterRuleVersion(rule)
			if !ok || found >= current || (version != 0 && found != version) {
				return vpnTableFilterOther
			}
			version = found
		}
	}
	if version == 0 {
		return vpnTableFilterOther
	}
	return vpnTableFilterEarlier
}

func vpnFilterTypeLine(chain, line string) bool {
	return line == "type filter hook "+chain+" priority filter; policy accept;" ||
		line == "type filter hook "+chain+" priority 0; policy accept;"
}

// vpnFilterChainOurs compares a chain as nft prints it with the current
// filter: the type line, then every rule in order, each with its counter
// (any value), its verdict and its marker; a set is compared by the
// addresses it holds (nft prints a /32 as an address and merges adjacent
// ranges).
func vpnFilterChainOurs(name string, chain []string, wan string, current int) bool {
	rules := vpnFilterChainRules(wan)[name]
	if len(chain) != len(rules)+1 || !vpnFilterTypeLine(name, chain[0]) {
		return false
	}
	for index, match := range rules {
		want := match + ` counter drop comment "` + vpnFilterMarker(current) + `"`
		got, ok := normaliseVPNFilterRule(chain[index+1], wan == "")
		if !ok {
			return false
		}
		want, _ = normaliseVPNFilterRule(want, wan == "")
		if got != want {
			return false
		}
	}
	return true
}

var (
	vpnFilterCounterPattern = regexp.MustCompile(` counter packets [0-9]+ bytes [0-9]+ `)
	vpnFilterSetPattern     = regexp.MustCompile(`ip daddr \{ ([^{}]*) \}`)
	vpnFilterWANPattern     = regexp.MustCompile(`oifname != "([^"]*)"`)
)

// normaliseVPNFilterRule: the counter without its values, a set of the one
// rule's addresses as {SET} (any other set fails), and with anyWAN the
// masquerade interface as WAN.
func normaliseVPNFilterRule(rule string, anyWAN bool) (string, bool) {
	rule = vpnFilterCounterPattern.ReplaceAllString(rule, " counter ")
	ok := true
	rule = vpnFilterSetPattern.ReplaceAllStringFunc(rule, func(found string) string {
		elements := vpnFilterSetPattern.FindStringSubmatch(found)[1]
		if !vpnFilterSetIsTheRule(elements) {
			ok = false
		}
		return "ip daddr {SET}"
	})
	if anyWAN {
		rule = vpnFilterWANPattern.ReplaceAllStringFunc(rule, func(found string) string {
			if !validLinuxInterfaceName(vpnFilterWANPattern.FindStringSubmatch(found)[1]) {
				ok = false
			}
			return `oifname != "WAN"`
		})
	}
	return rule, ok
}

type ipv4Span struct{ first, last uint32 }

// vpnFilterSetIsTheRule: the set's elements (a.b.c.d, a.b.c.d/n or
// a.b.c.d-e.f.g.h) cover exactly the addresses of the one rule's prefixes.
func vpnFilterSetIsTheRule(elements string) bool {
	var got []ipv4Span
	for _, element := range strings.Split(elements, ",") {
		element = strings.TrimSpace(element)
		var span ipv4Span
		if low, high, isRange := strings.Cut(element, "-"); isRange {
			first, err1 := netip.ParseAddr(low)
			last, err2 := netip.ParseAddr(high)
			if err1 != nil || err2 != nil || !first.Is4() || !last.Is4() {
				return false
			}
			span = ipv4Span{ipv4Value(first), ipv4Value(last)}
		} else {
			prefix, err := netip.ParsePrefix(element)
			if err != nil {
				addr, addrErr := netip.ParseAddr(element)
				if addrErr != nil {
					return false
				}
				prefix = netip.PrefixFrom(addr, 32)
			}
			if !prefix.Addr().Is4() || prefix != prefix.Masked() {
				return false
			}
			span = prefixSpan(prefix)
		}
		if span.first > span.last {
			return false
		}
		got = append(got, span)
	}
	var want []ipv4Span
	for _, prefix := range vpnFilterRanges() {
		want = append(want, prefixSpan(prefix))
	}
	return equalSpans(mergeSpans(got), mergeSpans(want))
}

func ipv4Value(addr netip.Addr) uint32 {
	raw := addr.As4()
	return uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
}

func prefixSpan(prefix netip.Prefix) ipv4Span {
	first := ipv4Value(prefix.Masked().Addr())
	last := first
	if host := 32 - prefix.Bits(); host > 0 {
		last |= (uint32(1) << host) - 1
	}
	return ipv4Span{first, last}
}

func mergeSpans(spans []ipv4Span) []ipv4Span {
	sort.Slice(spans, func(i, j int) bool { return spans[i].first < spans[j].first })
	var merged []ipv4Span
	for _, span := range spans {
		if n := len(merged); n > 0 && (merged[n-1].last == ^uint32(0) || span.first <= merged[n-1].last+1) {
			if span.last > merged[n-1].last {
				merged[n-1].last = span.last
			}
			continue
		}
		merged = append(merged, span)
	}
	return merged
}

func equalSpans(a, b []ipv4Span) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

// vpnForwardFilterRecord is the Agent's record (in its private state) of
// having written the filter line into the configuration: Written is the
// version written. With a record, a configuration back in the form without
// the line was changed by its owner, and the step leaves it so (D-022).
type vpnForwardFilterRecord struct {
	Version int    `json:"version"`
	Written int    `json:"written,omitempty"`
	At      string `json:"at,omitempty"`
}

func loadVPNForwardFilterRecord(path string) vpnForwardFilterRecord {
	data, err := os.ReadFile(path)
	var record vpnForwardFilterRecord
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &record) != nil || record.Version != 1 {
		return vpnForwardFilterRecord{Version: 1}
	}
	return record
}

func saveVPNForwardFilterRecord(path string, record vpnForwardFilterRecord) error {
	record.Version = 1
	data, err := json.Marshal(record)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = writePrivateFileAtomic(path, data, ".vpn-forward-filter-*")
	}
	return err
}

// vpnForwardFilterHost is what the step does on the host, replaceable in
// tests.
type vpnForwardFilterHost struct {
	readConfig func() ([]byte, error)
	// configPermissionsChanged: after a read error, the file or its folder
	// does not carry the owner and mode CelikPanel set (root, 0600 / 0700).
	configPermissionsChanged func() bool
	interfaceUp              func(context.Context) (bool, error)
	inspectTable             func(context.Context) (bool, string, error)
	apply                    func(context.Context, string) error
	defaultRoute             func(context.Context) (string, error)
	// writeConfig replaces the configuration only while it still holds
	// exactly before.
	writeConfig func(before, after []byte) error
	loadRecord  func() vpnForwardFilterRecord
	saveRecord  func(vpnForwardFilterRecord) error
	now         func() time.Time
}

func vpnForwardFilterRecordPath() string {
	return filepath.Join(hostingpath.ServiceMutationStateRoot(), vpnForwardFilterRecordName)
}

func vpnForwardFilterLiveHost() vpnForwardFilterHost {
	return vpnForwardFilterHost{
		readConfig:               readSecureVPNConfig,
		configPermissionsChanged: vpnConfigPermissionsChanged,
		interfaceUp:              probeWireGuardInterface,
		inspectTable:             inspectVPNNFTTable,
		apply: func(ctx context.Context, script string) error {
			output, err := serviceMutationCommand(ctx, "nft", script).CombinedOutput()
			if err != nil {
				return newVPNHostError("nftables did not take the filter", output, err)
			}
			return nil
		},
		defaultRoute: defaultRouteIface,
		writeConfig: func(before, after []byte) error {
			current, err := readSecureVPNConfig()
			if err != nil {
				return err
			}
			if !bytes.Equal(current, before) {
				return errVPNConfigChangedMeanwhile
			}
			return writeSecureRootFile(wgConfPath(), after, 0o600)
		},
		loadRecord: func() vpnForwardFilterRecord { return loadVPNForwardFilterRecord(vpnForwardFilterRecordPath()) },
		saveRecord: func(record vpnForwardFilterRecord) error {
			return saveVPNForwardFilterRecord(vpnForwardFilterRecordPath(), record)
		},
		now: time.Now,
	}
}

var errVPNConfigChangedMeanwhile = errors.New("the VPN configuration changed while the filter was being added")

// vpnConfigPermissionsChanged: the configuration's folder or file is not
// root's with the mode CelikPanel set (0700 / 0600). Read only.
func vpnConfigPermissionsChanged() bool {
	if err := validateVPNDirectory(wgConfDir); err != nil {
		return !vpnConfigurationAbsent(err)
	}
	info, err := os.Lstat(wgConfPath())
	if err != nil {
		return false
	}
	return !info.Mode().IsRegular() || validateRepoFileMetadata(info, 0o600) != nil
}

// runVPNForwardFilter is the step. It never takes the interface down, never
// touches the masquerade rule, and changes nothing that is not exactly what
// CelikPanel wrote; a second run changes nothing.
func runVPNForwardFilter(ctx context.Context, host vpnForwardFilterHost) transport.VPNForwardFilterResponse {
	return runVPNForwardFilterAt(ctx, host, vpnForwardFilterVersion)
}

// runVPNForwardFilterAt is the step at a version of the filter (a test runs
// a later version over this one's line and chains).
func runVPNForwardFilterAt(ctx context.Context, host vpnForwardFilterHost, current int) transport.VPNForwardFilterResponse {
	answer := transport.VPNForwardFilterResponse{CheckedAt: host.now().UTC().Format(time.RFC3339)}
	result := func(state, part, detail string) transport.VPNForwardFilterResponse {
		answer.State, answer.Part, answer.Detail = state, part, detail
		return answer
	}
	lineFor := func(wan string) string { return vpnFilterPostUpAt(wan, current) }
	lineFromRoute := func() {
		if wan, err := host.defaultRoute(ctx); err == nil && wan != "" {
			answer.Line = lineFor(wan)
		}
	}
	config, err := host.readConfig()
	if vpnConfigurationAbsent(err) {
		if record := host.loadRecord(); record.Written != 0 {
			// No VPN any more: a later setup starts without the record.
			_ = host.saveRecord(vpnForwardFilterRecord{})
		}
		return result(transport.VPNForwardFilterNone, "", "")
	}
	if err != nil {
		lineFromRoute()
		if host.configPermissionsChanged() {
			return result(transport.VPNForwardFilterOwnerChanged, "permissions", "")
		}
		return result(transport.VPNForwardFilterFailed, "read", "the VPN configuration could not be read")
	}
	if !vpnConfigCarriesOurMarker(config) {
		// The owner's own WireGuard: not CelikPanel's VPN.
		return result(transport.VPNForwardFilterNone, "", "")
	}
	form, wan, oldLine := classifyVPNConfigAt(config, current)
	if form == vpnConfigOther {
		if wan = vpnWANOfAnyConfig(config); wan != "" {
			answer.Line = lineFor(wan)
		} else {
			lineFromRoute()
		}
		return result(transport.VPNForwardFilterOwnerChanged, "config", "")
	}
	answer.Line = lineFor(wan)
	record := host.loadRecord()
	if form == vpnConfigEarlier && record.Written != 0 {
		// CelikPanel wrote the line and it is gone: the owner removed it.
		return result(transport.VPNForwardFilterOwnerChanged, "removed", "")
	}
	keepRecord := func() {
		if record.Written == current {
			return
		}
		if err := host.saveRecord(vpnForwardFilterRecord{Written: current, At: answer.CheckedAt}); err != nil {
			// The next run writes it again (the configuration holds the line).
			log.Printf("vpn forward filter: the record could not be written: %v", err)
		}
	}
	// bringForward writes the current line into the configuration (after the
	// masquerade line, or in place of an earlier version's line).
	bringForward := func() (transport.VPNForwardFilterResponse, bool) {
		if form == vpnConfigFiltered {
			keepRecord()
			return answer, true
		}
		earlierLine := vpnConfigPostUpLine(wan)
		after := strings.Replace(string(config), "\n"+earlierLine+"\n", "\n"+earlierLine+"\n"+lineFor(wan)+"\n", 1)
		if form == vpnConfigFilterEarlier {
			after = strings.Replace(string(config), "\n"+oldLine+"\n", "\n"+lineFor(wan)+"\n", 1)
		}
		if after == string(config) {
			return result(transport.VPNForwardFilterFailed, "write", "the masquerade line was not found"), false
		}
		if err := host.writeConfig(config, []byte(after)); err != nil {
			return result(transport.VPNForwardFilterFailed, "write", err.Error()), false
		}
		keepRecord()
		return answer, true
	}
	up, err := host.interfaceUp(ctx)
	if err != nil {
		return result(transport.VPNForwardFilterFailed, "interface", "the VPN interface could not be checked")
	}
	if !up {
		// Nothing runs: the configuration alone is brought forward, and the
		// filter comes up with the interface.
		if _, ok := bringForward(); !ok {
			return answer
		}
		if form == vpnConfigFiltered {
			return result(transport.VPNForwardFilterFiltered, "", "")
		}
		return result(transport.VPNForwardFilterApplied, "", "")
	}
	exists, table, err := host.inspectTable(ctx)
	if err != nil {
		return result(transport.VPNForwardFilterFailed, "table", "the VPN's nftables table could not be read")
	}
	if !exists {
		// The interface is up without its table (a firewall service that
		// cleared every table, or a restart in progress): the configuration
		// is brought forward, and restarting the VPN loads both again.
		if _, ok := bringForward(); !ok {
			return answer
		}
		return result(transport.VPNForwardFilterUnloaded, "", "")
	}
	earlier, filter := classifyVPNTableAt(table, wan, current)
	if !earlier || filter == vpnTableFilterOther {
		return result(transport.VPNForwardFilterOwnerChanged, "table", "")
	}
	if filter == vpnTableFilterAbsent && form == vpnConfigFiltered {
		// The configuration holds the line, the running table not: the VPN's
		// rules were loaded without it (a restart that raced the step);
		// restarting the VPN loads them again.
		keepRecord()
		return result(transport.VPNForwardFilterUnloaded, "", "")
	}
	if filter != vpnTableFilterOurs {
		if err := host.apply(ctx, renderVPNFilterScript(wan, true, current)); err != nil {
			if exists, _, readErr := host.inspectTable(ctx); readErr == nil && !exists {
				return result(transport.VPNForwardFilterFailed, "restarting", "")
			}
			return result(transport.VPNForwardFilterFailed, "apply", err.Error())
		}
		exists, table, err := host.inspectTable(ctx)
		if err == nil && !exists {
			return result(transport.VPNForwardFilterFailed, "restarting", "")
		}
		if err != nil {
			return result(transport.VPNForwardFilterFailed, "verify", "the VPN's nftables table could not be read after the filter was added")
		}
		if earlier, filter := classifyVPNTableAt(table, wan, current); !earlier || filter != vpnTableFilterOurs {
			return result(transport.VPNForwardFilterFailed, "verify", "the filter was not found in the VPN's nftables table after it was added")
		}
	}
	if _, ok := bringForward(); !ok {
		return answer
	}
	if form == vpnConfigFiltered && filter == vpnTableFilterOurs {
		return result(transport.VPNForwardFilterFiltered, "", "")
	}
	// The configuration was written: the running table is read once more, so
	// a VPN restart between the live add and the write is not taken for
	// done.
	exists, table, err = host.inspectTable(ctx)
	switch {
	case err != nil:
		return result(transport.VPNForwardFilterFailed, "verify", "the VPN's nftables table could not be read after the configuration was written")
	case !exists:
		return result(transport.VPNForwardFilterFailed, "restarting", "")
	}
	if _, filter := classifyVPNTableAt(table, wan, current); filter != vpnTableFilterOurs {
		return result(transport.VPNForwardFilterUnloaded, "", "")
	}
	return result(transport.VPNForwardFilterApplied, "", "")
}

func vpnConfigPostUpLine(wan string) string { return "PostUp = " + vpnMasqueradePostUp(wan) }

// renderVPNServerConfig is a new setup's configuration: the lines an earlier
// release writes, with the filter line after the masquerade line.
func renderVPNServerConfig(privateKey, wan string) []byte {
	return []byte(fmt.Sprintf("[Interface]\n%s\nAddress = %s/24\nListenPort = %d\nPrivateKey = %s\n%s\n%s\n%s\n",
		vpnConfigHeader, wgServerIP, wgDefaultPt, privateKey, vpnConfigPostUpLine(wan), vpnForwardFilterPostUp(wan), vpnConfigPostDown))
}

// VPNForwardFilterV1 is the step, in its own job (vpn_forward_filter).
func (a *Agent) VPNForwardFilterV1(request *transport.VPNForwardFilterRequest, response *transport.VPNForwardFilterResponse) error {
	*response = transport.VPNForwardFilterResponse{}
	if request == nil {
		return errors.New("VPN forward filter request is required")
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		request.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepVPNForwardFilter, "wireguard", "", "filter"),
	)
	if err != nil {
		response.Error = err.Error()
		return nil
	}
	defer finishStep()
	for _, command := range []string{"wg", "nft"} {
		if _, err := exec.LookPath(command); err != nil {
			response.State = transport.VPNForwardFilterNone
			response.CheckedAt = time.Now().UTC().Format(time.RFC3339)
			return nil
		}
	}
	*response = runVPNForwardFilter(ctx, vpnForwardFilterLiveHost())
	return nil
}

// observeVPNForwardFilter is the read Agent.VPNStatus makes of the running
// table: "on" when it holds the current filter (for any interface, so the
// owner's own line counts too); "off" when it does not, or when the VPN
// interface is up without the table (a firewall service that cleared every
// table); "" when the VPN is not running or nothing could be read. Nothing
// is changed; it reads through the same launcher as the step.
func observeVPNForwardFilter() string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, table, err := inspectVPNNFTTable(ctx)
	if err != nil {
		return ""
	}
	if !exists {
		if up, err := probeWireGuardInterface(ctx); err == nil && up {
			return transport.VPNForwardFilterNotSeen
		}
		return ""
	}
	if _, filter := classifyVPNTable(table, ""); filter == vpnTableFilterOurs {
		return transport.VPNForwardFilterSeen
	}
	return transport.VPNForwardFilterNotSeen
}

// observeVPNForwardFilterConfig is the read Agent.VPNStatus makes of the
// configuration: whether it holds the current filter line ("on"), CelikPanel's
// VPN without it ("off", with the line to add), or a WireGuard configuration
// with no marker of CelikPanel at all ("foreign"). Nothing is changed.
func observeVPNForwardFilterConfig(config []byte) (state, line string) {
	switch {
	case !vpnConfigCarriesOurMarker(config):
		return transport.VPNForwardFilterConfigForeign, ""
	case vpnConfigHoldsFilter(config):
		return transport.VPNForwardFilterSeen, ""
	}
	wan := vpnWANOfAnyConfig(config)
	if wan == "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		wan, _ = defaultRouteIface(ctx)
		cancel()
	}
	if wan != "" {
		line = vpnForwardFilterPostUp(wan)
	}
	return transport.VPNForwardFilterNotSeen, line
}
