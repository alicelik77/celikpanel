package main

import (
	"reflect"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

func ubuntu2604RulesHost(id, version string) core.ManagedServiceHostProfile {
	family := "apt"
	if id == "arch" {
		family = "pacman"
	}
	return core.ManagedServiceHostProfile{
		DistroFamily:  map[string]string{"debian": "debian", "ubuntu": "debian", "arch": "arch"}[id],
		PackageFamily: family, ServiceManager: "systemd",
		DistroID: id, VersionID: version, Architecture: "amd64",
	}
}

// Ubuntu 26.04 ships PowerDNS 5.0 (pdns-server 5.0.2-1build1, read from its
// package index on 2026-12-16), whose service unit is Debian 13's certified
// unit byte for byte (internal/pdnsvendor, measured 17 Dec 2026). PowerDNS is
// offered there exactly where Ubuntu 24.04 has it: the backup role, the join
// by code and Server -> DNS; the setup's main DNS server stays refused, as on
// 24.04. The other systems keep their rule.
func TestPowerDNSOnUbuntu2604HasUbuntu2404sRolesAndOthersKeepTheirRule(t *testing.T) {
	resolute := ubuntu2604RulesHost("ubuntu", "26.04")
	noble := ubuntu2604RulesHost("ubuntu", "24.04")
	if !pdnsSystemCertified(resolute) {
		t.Fatal("PowerDNS is not certified on Ubuntu 26.04, whose unit is the measured Debian 13 unit")
	}
	if serverSetupPDNSMainSystemTested(resolute) {
		t.Fatal("Ubuntu 26.04 was opened as the setup's main PowerDNS server, which is measured only on Debian 13 and Arch")
	}
	for role, want := range map[string]string{"main": "server_setup_pdns_main_untested_system", "backup": ""} {
		if got := serverSetupPDNSSystemBlocker(resolute, role); got != want || got != serverSetupPDNSSystemBlocker(noble, role) {
			t.Fatalf("Ubuntu 26.04 %s: blocker %q, want %q (Ubuntu 24.04's)", role, got, want)
		}
	}
	for _, draft := range []serverSetupDraft{
		{DNSEngine: "pdns", DNSRole: transport.DNSPairRoleSecondary},
		{DNSEngine: "pdns", DNSRole: transport.DNSPairRolePrimary},
		{DNSEngine: "pdns"},
		{DNSEngine: "bind"},
	} {
		if got, want := setupPDNSSystemBlocker(draft, resolute), setupPDNSSystemBlocker(draft, noble); got != want {
			t.Fatalf("setup draft %+v: Ubuntu 26.04 %q, Ubuntu 24.04 %q", draft, got, want)
		}
	}
	// Server -> DNS: a first install, a switch and a reinstall, as on 24.04.
	bind, powerdns := transport.DNSEngineBIND, transport.DNSEnginePowerDNS
	for _, snapshot := range []dnsEngineSnapshot{
		{Topology: transport.DNSTopologyStandalone, State: dnsEngineStateUnconfigured},
		{Topology: transport.DNSTopologyStandalone, State: dnsEngineStateReady, ActiveEngine: &bind, EngineEpoch: 1},
		{Topology: transport.DNSTopologyStandalone, State: dnsEngineStateReady, ActiveEngine: &powerdns, EngineEpoch: 2},
	} {
		for _, target := range []transport.DNSEngine{transport.DNSEnginePowerDNS, transport.DNSEngineBIND} {
			got, want := pdnsUntestedSystemBlocker(resolute, snapshot, target), pdnsUntestedSystemBlocker(noble, snapshot, target)
			if got != "" || got != want {
				t.Fatalf("Server -> DNS %s from %+v: Ubuntu 26.04 %q, Ubuntu 24.04 %q", target, snapshot, got, want)
			}
		}
	}
	// The join by code (the second server reports "<distro> <version>").
	pdns := serverSetupDraft{DNSMode: setupDNSModeLocal, DNSEngine: "pdns"}
	if serverSetupJoinPDNSUntested(pdns, "ubuntu 26.04") || serverSetupJoinPDNSUntested(pdns, "Ubuntu 26.04") {
		t.Fatal("a PowerDNS join from Ubuntu 26.04 is refused while Ubuntu 24.04 joins")
	}
	// The setup catalogue's DNS software choices are Ubuntu 24.04's, role by role.
	inputs := func(host core.ManagedServiceHostProfile) serverSetupCatalogInputs {
		return serverSetupCatalogInputs{Host: host, InventoryReady: true, DNSState: &dnsEngineDBState{}}
	}
	if got, want := serverSetupDNSEngineChoices(inputs(resolute)), serverSetupDNSEngineChoices(inputs(noble)); !reflect.DeepEqual(got, want) {
		t.Fatalf("DNS software choices differ:\nUbuntu 26.04 %+v\nUbuntu 24.04 %+v", got, want)
	}

	for _, c := range []struct {
		id, version string
		certified   bool
		main        bool
	}{
		{"debian", "13", true, true},
		{"ubuntu", "24.04", true, false},
		{"ubuntu", "26.04", true, false},
		{"ubuntu", "22.04", false, false},
		{"ubuntu", "25.10", false, false},
		{"ubuntu", "26.10", false, false},
		{"debian", "12", false, false},
		{"arch", "", true, true},
	} {
		h := ubuntu2604RulesHost(c.id, c.version)
		if pdnsSystemCertified(h) != c.certified || serverSetupPDNSMainSystemTested(h) != c.main {
			t.Fatalf("%s %s: certified %v main %v, want %v %v", c.id, c.version,
				pdnsSystemCertified(h), serverSetupPDNSMainSystemTested(h), c.certified, c.main)
		}
	}
}
