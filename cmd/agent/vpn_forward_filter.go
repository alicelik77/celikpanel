package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN's forward filter (8 December 2026, docs/VPN.md "What a VPN client
// reaches"). A packet that arrives on the VPN interface is forwarded only to a
// public address of another machine, out of the interface the masquerade rule
// uses. Dropped and counted, in the VPN's own table (inet celikpanel_vpn,
// chain forward): one client to another, any IPv6 packet, an IPv4 address in
// sitesandbox.NotPublicIPv4 (private, shared, link-local with the cloud
// metadata addresses, loopback, multicast, reserved), and anything that would
// leave through another interface of this server. Packets to this server
// itself (input) and every packet that did not arrive on the VPN interface
// are not touched.
//
// The filter is one nft transaction, written as a second PostUp line after
// the masquerade line of an earlier release, which stays byte for byte; so a
// new setup brings it up and PostDown takes it down with the table, and the
// VPN works the same without CelikPanel (D-022). A server that already runs
// the VPN gets it from Agent.VPNForwardFilterV1: the running table gets the
// chain without the interface going down, then the configuration gets the
// line. A configuration or table that is not exactly what CelikPanel wrote is
// left alone and named.
//
// VPN'in yönlendirme süzgeci: VPN arayüzünden gelen paket yalnız başka bir
// makinenin kamusal adresine yönlendirilir; geri kalanı sayılarak düşürülür.

const (
	// wgFilterMarker is the comment on every rule of the filter.
	wgFilterMarker = "celikpanel-vpn-filter"

	vpnConfigHeader   = "# CelikPanel VPN server - managed by the panel."
	vpnConfigPostDown = "PostDown = nft delete table inet celikpanel_vpn"
)

// vpnMasqueradePostUp is the masquerade line every release since alpha.1
// writes (SetupVPN); its bytes never change, so an earlier release keeps
// recognising the configuration.
func vpnMasqueradePostUp(wan string) string {
	return fmt.Sprintf(
		`nft add table inet celikpanel_vpn '{ comment "%s"; }'; nft add chain inet celikpanel_vpn postrouting '{ type nat hook postrouting priority 100 ; }'; nft add rule inet celikpanel_vpn postrouting ip saddr %s oifname "%s" masquerade comment "%s"`,
		wgNFTMarker, wgSubnet, wan, wgNFTMarker,
	)
}

// vpnForwardFilterRules are the filter's four matches, in their order.
func vpnForwardFilterRules(wan string) []string {
	ranges := sitesandbox.NotPublicIPv4()
	parts := make([]string, len(ranges))
	for index, prefix := range ranges {
		parts[index] = prefix.String()
	}
	return []string{
		fmt.Sprintf(`oifname "%s"`, wgIface),
		"meta nfproto ipv6",
		"ip daddr { " + strings.Join(parts, ", ") + " }",
		fmt.Sprintf(`oifname != "%s"`, wan),
	}
}

// vpnForwardFilterScript is the filter as one nft command line: one
// transaction, so either all of it is in the table or none of it. It begins
// with "add table", which changes nothing on an existing table, so the line
// also stands on its own in a configuration the owner wrote.
func vpnForwardFilterScript(wan string) string {
	var script strings.Builder
	script.WriteString("add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }")
	for _, match := range vpnForwardFilterRules(wan) {
		fmt.Fprintf(&script, `; add rule inet celikpanel_vpn forward iifname "%s" %s counter drop comment "%s"`, wgIface, match, wgFilterMarker)
	}
	return script.String()
}

// vpnForwardFilterPostUp is the configuration's filter line; wg-quick runs it
// through bash, so the script is in single quotes (it holds none itself, nor
// a '#', which wg-quick reads as a comment).
func vpnForwardFilterPostUp(wan string) string {
	return "PostUp = nft '" + vpnForwardFilterScript(wan) + "'"
}

type vpnConfigForm int

const (
	vpnConfigOther vpnConfigForm = iota
	vpnConfigEarlier
	vpnConfigFiltered
)

// classifyVPNConfig tells the configuration an earlier release wrote
// (vpnConfigEarlier), the one with the filter (vpnConfigFiltered) and any
// other (vpnConfigOther: the owner's, or changed by the owner). Only the
// interface section is read; the peers are the panel's ledger. wan is the
// masquerade rule's interface.
func classifyVPNConfig(config []byte) (vpnConfigForm, string) {
	section := string(config)
	if index := strings.Index(section, "[Peer]"); index >= 0 {
		section = section[:index]
	}
	var lines []string
	for _, line := range strings.Split(section, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	if n := len(lines); n > 0 && strings.HasPrefix(lines[n-1], vpnPeerSyncReceiptMarkerPrefix) {
		if _, _, found, err := parseVPNPeerSyncReceiptMarker([]byte(lines[n-1])); err != nil || !found {
			return vpnConfigOther, ""
		}
		lines = lines[:n-1]
	}
	if len(lines) < 7 || lines[0] != "[Interface]" || lines[1] != vpnConfigHeader ||
		lines[2] != "Address = "+wgServerIP+"/24" || lines[3] != fmt.Sprintf("ListenPort = %d", wgDefaultPt) ||
		!vpnPrivateKeyLine(lines[4]) {
		return vpnConfigOther, ""
	}
	wan, ok := vpnWANOfPostUp(lines[5])
	if !ok {
		return vpnConfigOther, ""
	}
	switch {
	case len(lines) == 7 && lines[6] == vpnConfigPostDown:
		return vpnConfigEarlier, wan
	case len(lines) == 8 && lines[6] == vpnForwardFilterPostUp(wan) && lines[7] == vpnConfigPostDown:
		return vpnConfigFiltered, wan
	}
	return vpnConfigOther, ""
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

type vpnTableFilter int

const (
	vpnTableFilterAbsent vpnTableFilter = iota
	vpnTableFilterOurs
	vpnTableFilterOther
)

// classifyVPNTable reads `nft list table inet celikpanel_vpn`. earlier is
// true when everything outside a forward chain is exactly the table an
// earlier release brings up for wan; filter says whether the forward chain is
// absent, the filter (counters may hold any value) or something else. An
// empty wan accepts the filter for any interface (the read that only looks).
func classifyVPNTable(table, wan string) (earlier bool, filter vpnTableFilter) {
	var rest, forward []string
	inForward := false
	for _, raw := range strings.Split(table, "\n") {
		line := strings.Join(strings.Fields(raw), " ")
		switch {
		case line == "":
			continue
		case inForward:
			forward = append(forward, line)
			inForward = line != "}"
		case line == "chain forward {":
			if forward != nil {
				return false, vpnTableFilterOther
			}
			forward = append(forward, line)
			inForward = true
		default:
			rest = append(rest, line)
		}
	}
	switch {
	case forward == nil:
		filter = vpnTableFilterAbsent
	case vpnFilterChainOurs(forward, wan):
		filter = vpnTableFilterOurs
	default:
		filter = vpnTableFilterOther
	}
	if len(rest) > 0 && rest[0] == "table inet celikpanel_vpn {" && len(rest) > 1 && rest[1] == `comment "`+wgNFTMarker+`"` {
		rest = append(rest[:1:1], rest[2:]...)
	}
	if len(rest) != 6 || rest[0] != "table inet celikpanel_vpn {" || rest[1] != "chain postrouting {" ||
		(rest[2] != "type nat hook postrouting priority srcnat; policy accept;" &&
			rest[2] != "type nat hook postrouting priority 100; policy accept;") ||
		rest[4] != "}" || rest[5] != "}" {
		return false, filter
	}
	if wan == "" {
		return strings.HasPrefix(rest[3], "ip saddr "+wgSubnet+` oifname "`), filter
	}
	return rest[3] == fmt.Sprintf(`ip saddr %s oifname "%s" masquerade comment "%s"`, wgSubnet, wan, wgNFTMarker), filter
}

func vpnFilterChainOurs(chain []string, wan string) bool {
	rules := vpnForwardFilterRules(wan)
	if len(chain) != len(rules)+3 || chain[len(chain)-1] != "}" ||
		(chain[1] != "type filter hook forward priority filter; policy accept;" &&
			chain[1] != "type filter hook forward priority 0; policy accept;") {
		return false
	}
	for index, match := range rules {
		line := chain[index+2]
		lead := `iifname "` + wgIface + `" `
		if wan == "" && index == 3 {
			match = `oifname != "`
		}
		if index == 2 {
			// nft may print the set's ranges in its own form; the rule's kind
			// and comment are what is held here.
			match = "ip daddr {"
		}
		if !strings.HasPrefix(line, lead+match) || !strings.Contains(line, " counter packets ") ||
			!strings.HasSuffix(line, ` drop comment "`+wgFilterMarker+`"`) {
			return false
		}
	}
	return true
}

// vpnForwardFilterHost is what the step does on the host, replaceable in
// tests.
type vpnForwardFilterHost struct {
	readConfig   func() ([]byte, error)
	interfaceUp  func(context.Context) (bool, error)
	inspectTable func(context.Context) (bool, string, error)
	apply        func(context.Context, string) error
	defaultRoute func(context.Context) (string, error)
	// writeConfig replaces the configuration only while it still holds
	// exactly before.
	writeConfig func(before, after []byte) error
	now         func() time.Time
}

func vpnForwardFilterLiveHost() vpnForwardFilterHost {
	return vpnForwardFilterHost{
		readConfig:   readSecureVPNConfig,
		interfaceUp:  probeWireGuardInterface,
		inspectTable: inspectVPNNFTTable,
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
				return errors.New("the VPN configuration changed while the filter was being added")
			}
			return writeSecureRootFile(wgConfPath(), after, 0o600)
		},
		now: time.Now,
	}
}

// runVPNForwardFilter is the step. It never takes the interface down, never
// touches the masquerade rule, and changes nothing that is not exactly what
// CelikPanel wrote; a second run changes nothing.
func runVPNForwardFilter(ctx context.Context, host vpnForwardFilterHost) transport.VPNForwardFilterResponse {
	answer := transport.VPNForwardFilterResponse{CheckedAt: host.now().UTC().Format(time.RFC3339)}
	result := func(state, part, detail string) transport.VPNForwardFilterResponse {
		answer.State, answer.Part, answer.Detail = state, part, detail
		return answer
	}
	config, err := host.readConfig()
	if vpnConfigurationAbsent(err) {
		return result(transport.VPNForwardFilterNone, "", "")
	}
	if err != nil {
		return result(transport.VPNForwardFilterFailed, "read", "the VPN configuration could not be read")
	}
	form, wan := classifyVPNConfig(config)
	if form == vpnConfigOther {
		wan = vpnWANOfAnyConfig(config)
		if wan == "" {
			wan, _ = host.defaultRoute(ctx)
		}
	}
	if wan != "" {
		answer.Line = vpnForwardFilterPostUp(wan)
	}
	if form == vpnConfigOther {
		return result(transport.VPNForwardFilterOwnerChanged, "config", "")
	}
	up, err := host.interfaceUp(ctx)
	if err != nil {
		return result(transport.VPNForwardFilterFailed, "interface", "the VPN interface could not be checked")
	}
	bringForward := func() transport.VPNForwardFilterResponse {
		if form == vpnConfigFiltered {
			return result(transport.VPNForwardFilterFiltered, "", "")
		}
		earlier := vpnConfigPostUpLine(wan)
		after := strings.Replace(string(config), "\n"+earlier+"\n", "\n"+earlier+"\n"+vpnForwardFilterPostUp(wan)+"\n", 1)
		if after == string(config) {
			return result(transport.VPNForwardFilterFailed, "write", "the masquerade line was not found")
		}
		if err := host.writeConfig(config, []byte(after)); err != nil {
			return result(transport.VPNForwardFilterFailed, "write", err.Error())
		}
		return result(transport.VPNForwardFilterApplied, "", "")
	}
	if !up {
		// Nothing runs: the configuration alone is brought forward, and the
		// filter comes up with the interface.
		return bringForward()
	}
	exists, table, err := host.inspectTable(ctx)
	if err != nil {
		return result(transport.VPNForwardFilterFailed, "table", "the VPN's nftables table could not be read")
	}
	if !exists {
		return result(transport.VPNForwardFilterOwnerChanged, "table", "")
	}
	earlier, filter := classifyVPNTable(table, wan)
	if !earlier || filter == vpnTableFilterOther || (filter == vpnTableFilterAbsent && form == vpnConfigFiltered) {
		return result(transport.VPNForwardFilterOwnerChanged, "table", "")
	}
	if filter == vpnTableFilterAbsent {
		if err := host.apply(ctx, vpnForwardFilterScript(wan)); err != nil {
			return result(transport.VPNForwardFilterFailed, "apply", err.Error())
		}
		exists, table, err := host.inspectTable(ctx)
		if err != nil || !exists {
			return result(transport.VPNForwardFilterFailed, "verify", "the VPN's nftables table could not be read after the filter was added")
		}
		if _, filter := classifyVPNTable(table, wan); filter != vpnTableFilterOurs {
			return result(transport.VPNForwardFilterFailed, "verify", "the filter was not found in the VPN's nftables table after it was added")
		}
	}
	return bringForward()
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

// observeVPNForwardFilter is the read Agent.VPNStatus makes: whether the
// running table holds the filter, for any interface (so the owner's own
// line counts too). Nothing is changed. It reads through the same launcher as
// the step (inspectVPNNFTTable); an unreadable or missing table answers "".
func observeVPNForwardFilter() string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, table, err := inspectVPNNFTTable(ctx)
	if err != nil || !exists {
		return ""
	}
	if _, filter := classifyVPNTable(table, ""); filter == vpnTableFilterOurs {
		return transport.VPNForwardFilterSeen
	}
	return transport.VPNForwardFilterNotSeen
}
