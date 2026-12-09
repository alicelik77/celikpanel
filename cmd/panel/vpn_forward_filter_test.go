package main

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/netip"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

const testVPNFilterLine = `PostUp = nft 'add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }'`

func vpnFilterAnswer(t *testing.T, answer transport.VPNForwardFilterResponse) string {
	t.Helper()
	raw, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestVPNForwardFilterProblemLines: an owner's configuration or table and a
// step that did not finish are one line each, with the exact line to add;
// every other answer is none.
func TestVPNForwardFilterProblemLines(t *testing.T) {
	for _, tc := range []struct {
		answer             transport.VPNForwardFilterResponse
		kind, actor, named string
	}{
		{transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterOwnerChanged, Part: "config", Line: testVPNFilterLine},
			"vpn_forward_owner_changed", "server_owner", "/etc/wireguard/wg0.conf"},
		{transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterOwnerChanged, Part: "table", Line: testVPNFilterLine},
			"vpn_forward_owner_changed", "server_owner", "nft list table inet celikpanel_vpn"},
		{transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterFailed, Part: "apply", Line: testVPNFilterLine, Detail: "nftables did not take the filter"},
			"vpn_forward_failed", "administrator", "nftables did not take the filter"},
	} {
		lines := vpnForwardFilterProblems(vpnFilterAnswer(t, tc.answer))
		if len(lines) != 1 || lines[0].Kind != tc.kind || lines[0].Actor != tc.actor || lines[0].Name != tc.named ||
			lines[0].Subject != testVPNFilterLine || lines[0].Action.To != "/vpn" {
			t.Errorf("%+v: lines=%+v", tc.answer, lines)
		}
		if _, ordered := problemKindOrder[tc.kind]; !ordered {
			t.Errorf("%s has no place in the problem order", tc.kind)
		}
		if en, tr := alertLine(pendingAlertMail{kind: tc.kind}); strings.HasPrefix(en, "A monitored problem") || tr == "" {
			t.Errorf("%s has no alert line", tc.kind)
		}
	}
	for _, state := range []string{transport.VPNForwardFilterNone, transport.VPNForwardFilterFiltered, transport.VPNForwardFilterApplied} {
		if lines := vpnForwardFilterProblems(vpnFilterAnswer(t, transport.VPNForwardFilterResponse{State: state})); len(lines) != 0 {
			t.Errorf("%s makes a line", state)
		}
	}
}

// TestVPNForwardFilterStepAfterTheStart: the step's answer is kept, an
// owner change stands as a line until a read sees the filter, an Agent older
// than the Panel ends the step, and a busy server asks for a later attempt.
func TestVPNForwardFilterStepAfterTheStart(t *testing.T) {
	p := newDNSPanelForTest(t)
	ctx := context.Background()
	previousBegin, previousAgent := vpnForwardFilterBegin, vpnForwardFilterThroughAgent
	t.Cleanup(func() { vpnForwardFilterBegin, vpnForwardFilterThroughAgent = previousBegin, previousAgent })
	released := 0
	vpnForwardFilterBegin = func(*Panel, context.Context) (func(), bool) { return func() { released++ }, true }
	calls := 0
	answer := transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterOwnerChanged, Part: "config", Line: testVPNFilterLine}
	var agentErr error
	vpnForwardFilterThroughAgent = func(*Panel, context.Context) (transport.VPNForwardFilterResponse, error) {
		calls++
		return answer, agentErr
	}
	if !p.vpnForwardFilterOnce(ctx) || calls != 1 || released != 1 {
		t.Fatalf("calls=%d released=%d", calls, released)
	}
	if !vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the owner's change is not a line")
	}
	p.noteVPNForwardFilterSeen(ctx, transport.VPNForwardFilterNotSeen)
	p.noteVPNForwardFilterSeen(ctx, "")
	if !vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("a read that does not see the filter ended the line")
	}
	p.noteVPNForwardFilterSeen(ctx, transport.VPNForwardFilterSeen)
	if vpnForwardFilterLineStands(p.setting(ctx, settingVPNForwardFilter)) {
		t.Fatal("the line stays after the filter was seen")
	}
	agentErr = errors.New("rpc: can't find method Agent.VPNForwardFilterV1")
	if !p.vpnForwardFilterOnce(ctx) {
		t.Fatal("an earlier Agent keeps the step retrying")
	}
	agentErr = errors.New("the agent is not connected")
	if p.vpnForwardFilterOnce(ctx) {
		t.Fatal("an Agent that did not answer ends the step")
	}
	vpnForwardFilterBegin = func(*Panel, context.Context) (func(), bool) { return nil, false }
	before := calls
	if p.vpnForwardFilterOnce(ctx) || calls != before {
		t.Fatal("a busy server ran the step")
	}
}

// TestProxyCheckAndVPNFilterReadOneList: the proxy site's check and the
// VPN's forward filter judge every IPv4 address alike: at each edge of every
// range of the one list and of the proxy check's own prefixes, and at a
// sample of addresses.
func TestProxyCheckAndVPNFilterReadOneList(t *testing.T) {
	list := sitesandbox.NotPublicIPv4()
	inList := func(addr netip.Addr) bool {
		for _, prefix := range list {
			if prefix.Contains(addr) {
				return true
			}
		}
		return false
	}
	var probes []netip.Addr
	edges := append(append([]netip.Prefix{}, list...), proxyTargetInternalPrefixes...)
	for _, prefix := range edges {
		if !prefix.Addr().Is4() {
			continue
		}
		first := prefix.Masked().Addr()
		raw := first.As4()
		value := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
		if host := 32 - prefix.Bits(); host > 0 {
			value |= (uint32(1) << host) - 1
		}
		last := netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
		probes = append(probes, first, last, first.Prev(), last.Next())
	}
	random := rand.New(rand.NewSource(8122026))
	for range 200000 {
		value := random.Uint32()
		probes = append(probes, netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)}))
	}
	for _, addr := range probes {
		if !addr.IsValid() || !addr.Is4() {
			continue
		}
		if inList(addr) != proxyTargetAddressInternal(addr) {
			t.Fatalf("%s: the VPN's filter says %v, the proxy check %v", addr, inList(addr), proxyTargetAddressInternal(addr))
		}
	}
}
