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
// offered there where Ubuntu 24.04 has it: the backup role, the join by code
// and Server -> DNS; and, since the owner's decision of 17 December 2026, as
// the own DNS server of one server in the first setup (the same install as
// Server -> DNS's). As the main DNS server of a pair it stays refused, with
// its own sentence. The other systems keep their rule.
func TestPowerDNSOnUbuntu2604HasUbuntu2404sRolesAndOthersKeepTheirRule(t *testing.T) {
	resolute := ubuntu2604RulesHost("ubuntu", "26.04")
	noble := ubuntu2604RulesHost("ubuntu", "24.04")
	if !pdnsSystemCertified(resolute) {
		t.Fatal("PowerDNS is not certified on Ubuntu 26.04, whose unit is the measured Debian 13 unit")
	}
	if serverSetupPDNSMainSystemTested(resolute) {
		t.Fatal("Ubuntu 26.04 was opened as the setup's main PowerDNS server, which is measured only on Debian 13 and Arch")
	}
	for role, want := range map[string]string{"backup": ""} {
		if got := serverSetupPDNSSystemBlocker(resolute, role); got != want || got != serverSetupPDNSSystemBlocker(noble, role) {
			t.Fatalf("Ubuntu 26.04 %s: blocker %q, want %q (Ubuntu 24.04's)", role, got, want)
		}
	}
	for role, want := range map[string][2]string{
		"main": {"server_setup_pdns_pair_main_untested_system", "server_setup_pdns_main_untested_system"},
		"own":  {"", "server_setup_pdns_main_untested_system"},
	} {
		if got := [2]string{serverSetupPDNSSystemBlocker(resolute, role), serverSetupPDNSSystemBlocker(noble, role)}; got != want {
			t.Fatalf("%s role: Ubuntu 26.04 %q, Ubuntu 24.04 %q; want %q", role, got[0], got[1], want)
		}
	}
	for _, draft := range []serverSetupDraft{
		{DNSEngine: "pdns", DNSRole: transport.DNSPairRoleSecondary},
		{DNSEngine: "pdns", DNSRole: transport.DNSPairRoleSecondary, DNSMode: setupDNSModeLocal, ServerCount: 2},
		{DNSEngine: "bind"},
		{DNSEngine: "bind", DNSRole: transport.DNSPairRolePrimary, DNSMode: setupDNSModeLocal, ServerCount: 1},
	} {
		if got, want := setupPDNSSystemBlocker(draft, resolute), setupPDNSSystemBlocker(draft, noble); got != want {
			t.Fatalf("setup draft %+v: Ubuntu 26.04 %q, Ubuntu 24.04 %q", draft, got, want)
		}
	}
	for _, c := range []struct {
		draft           serverSetupDraft
		resolute, noble string
	}{
		{serverSetupDraft{DNSEngine: "pdns", DNSRole: transport.DNSPairRolePrimary, DNSMode: setupDNSModeLocal, ServerCount: 1}, "", "server_setup_pdns_main_untested_system"},
		{serverSetupDraft{DNSEngine: "pdns", DNSRole: transport.DNSPairRolePrimary, DNSMode: setupDNSModeLocal, ServerCount: 2}, "server_setup_pdns_pair_main_untested_system", "server_setup_pdns_main_untested_system"},
		{serverSetupDraft{DNSEngine: "pdns", DNSRole: transport.DNSPairRolePrimary}, "server_setup_pdns_pair_main_untested_system", "server_setup_pdns_main_untested_system"},
		{serverSetupDraft{DNSEngine: "pdns"}, "server_setup_pdns_pair_main_untested_system", "server_setup_pdns_main_untested_system"},
	} {
		if got, want := setupPDNSSystemBlocker(c.draft, resolute), c.resolute; got != want {
			t.Fatalf("setup draft %+v on Ubuntu 26.04: %q, want %q", c.draft, got, want)
		}
		if got, want := setupPDNSSystemBlocker(c.draft, noble), c.noble; got != want {
			t.Fatalf("setup draft %+v on Ubuntu 24.04: %q, want %q", c.draft, got, want)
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
	// The setup catalogue's DNS software choices are Ubuntu 24.04's, role by
	// role, except PowerDNS as a pair's main (its own sentence) and as one
	// server's own DNS server (offered).
	inputs := func(host core.ManagedServiceHostProfile) serverSetupCatalogInputs {
		return serverSetupCatalogInputs{Host: host, InventoryReady: true, DNSState: &dnsEngineDBState{}}
	}
	got, want := serverSetupDNSEngineChoices(inputs(resolute)), serverSetupDNSEngineChoices(inputs(noble))
	if len(got) != 6 || len(want) != 6 {
		t.Fatalf("choices: %d and %d rows, want 6", len(got), len(want))
	}
	for index := range want {
		if want[index].ID == "pdns" && want[index].Role == "main" {
			want[index].Reason = "server_setup_pdns_pair_main_untested_system"
		}
		if want[index].ID == "pdns" && want[index].Role == "own" {
			want[index].Offered, want[index].Reason = true, ""
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DNS software choices differ:\nUbuntu 26.04 %+v\nexpected     %+v", got, want)
	}

	for _, c := range []struct {
		id, version string
		certified   bool
		main        bool
		// The setup's blocker for each role: main of a pair, one server's
		// own DNS server, backup.
		blockMain, blockOwn, blockBackup string
	}{
		{"debian", "13", true, true, "", "", ""},
		{"ubuntu", "24.04", true, false, "server_setup_pdns_main_untested_system", "server_setup_pdns_main_untested_system", ""},
		{"ubuntu", "26.04", true, false, "server_setup_pdns_pair_main_untested_system", "", ""},
		{"ubuntu", "22.04", false, false, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode},
		{"ubuntu", "25.10", false, false, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode},
		{"ubuntu", "26.10", false, false, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode},
		{"debian", "12", false, false, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode, serverSetupPDNSUntestedSystemCode},
		{"arch", "", true, true, "", "", ""},
	} {
		h := ubuntu2604RulesHost(c.id, c.version)
		if pdnsSystemCertified(h) != c.certified || serverSetupPDNSMainSystemTested(h) != c.main {
			t.Fatalf("%s %s: certified %v main %v, want %v %v", c.id, c.version,
				pdnsSystemCertified(h), serverSetupPDNSMainSystemTested(h), c.certified, c.main)
		}
		for role, want := range map[string]string{"main": c.blockMain, "own": c.blockOwn, "backup": c.blockBackup} {
			if got := serverSetupPDNSSystemBlocker(h, role); got != want {
				t.Fatalf("%s %s %s: %q, want %q", c.id, c.version, role, got, want)
			}
		}
	}
	// Only amd64 was measured on Ubuntu 26.04.
	arm := ubuntu2604RulesHost("ubuntu", "26.04")
	arm.Architecture = "arm64"
	if got := serverSetupPDNSSystemBlocker(arm, "own"); got != "server_setup_pdns_main_untested_system" {
		t.Fatalf("Ubuntu 26.04 arm64 own role: %q", got)
	}
}

// The build the server would install, for one server's own PowerDNS on
// Ubuntu 26.04: the measured pdns-server 5.0.2-1build1
// (.claude/handover/pd26-evidence/20-pdns-identity-on-machine.txt) and a later
// patch of the 5.0 series from Ubuntu's own archive are offered; another
// series, an epoch, a PPA, a vendor or backport build, or another origin is
// refused with the build it found. Debian 13 and Arch keep their rule.
func TestPowerDNSOwnDNSOnUbuntu2604TakesUbuntusOwnBuildOnly(t *testing.T) {
	resolute := ubuntu2604RulesHost("ubuntu", "26.04")
	known := func(version string, official bool) *transport.PDNSFreshPrimaryCandidateResponse {
		return &transport.PDNSFreshPrimaryCandidateResponse{State: "known", Version: version, Official: official}
	}
	for _, c := range []struct {
		candidate *transport.PDNSFreshPrimaryCandidateResponse
		want      string
	}{
		{known("5.0.2-1build1", true), ""},
		{known("5.0.3-0ubuntu0.26.04.1", true), ""},
		{known("5.0.2-1ubuntu0.1", true), ""},
		{nil, ""},
		{&transport.PDNSFreshPrimaryCandidateResponse{State: "unknown"}, ""},
		{known("5.0.2-1build1", false), "server_setup_pdns_own_not_ubuntu_archive"},
		{known("5.1.0-1build1", true), "server_setup_pdns_own_untested_version"},
		{known("4.9.18-0+deb13u1", true), "server_setup_pdns_own_untested_version"},
		{known("1:5.0.2-1build1", true), "server_setup_pdns_own_untested_version"},
		{known("5.0.2-1~ppa1", true), "server_setup_pdns_own_untested_version"},
		{known("5.0.2-1pdns.resolute", true), "server_setup_pdns_own_untested_version"},
		{known("5.0.2-1build1~26.04.1", true), "server_setup_pdns_own_untested_version"},
		{known("5.0.0~rc1-1", true), "server_setup_pdns_own_untested_version"},
	} {
		if got := serverSetupPDNSCandidateBlocker(resolute, c.candidate); got != c.want {
			t.Fatalf("candidate %+v: %q, want %q", c.candidate, got, c.want)
		}
	}
	// Debian 13 and Arch: exactly the family rule, as before.
	for _, h := range []core.ManagedServiceHostProfile{ubuntu2604RulesHost("debian", "13"), ubuntu2604RulesHost("arch", "")} {
		for _, candidate := range []*transport.PDNSFreshPrimaryCandidateResponse{
			known("4.9.18-0+deb13u1", true), known("5.0.2-1build1", true), known("5.1.5-1", true), known("5.1.5-1", false), nil,
		} {
			if got, want := serverSetupPDNSCandidateBlocker(h, candidate), serverSetupPDNSMainCandidateBlockerFor(h.PackageFamily, candidate); got != want {
				t.Fatalf("%s %+v: %q, want the family rule's %q", h.DistroID, candidate, got, want)
			}
		}
	}
	// The catalogue's own row names the build it refused.
	inputs := serverSetupCatalogInputs{Host: resolute, InventoryReady: true, DNSState: &dnsEngineDBState{}, PDNSCandidate: known("5.0.2-1~ppa1", false)}
	for _, choice := range serverSetupDNSEngineChoices(inputs) {
		if choice.ID == "pdns" && choice.Role == "own" && (choice.Offered || choice.Reason != "server_setup_pdns_own_not_ubuntu_archive" || choice.CandidateVersion != "5.0.2-1~ppa1") {
			t.Fatalf("own row with a PPA build: %+v", choice)
		}
		if choice.ID == "pdns" && choice.Role == "main" && choice.Reason != "server_setup_pdns_pair_main_untested_system" {
			t.Fatalf("main row: %+v", choice)
		}
	}
	inputs.PDNSCandidate = known("5.0.2-1build1", true)
	for _, choice := range serverSetupDNSEngineChoices(inputs) {
		if choice.ID == "pdns" && choice.Role == "own" && !choice.Offered {
			t.Fatalf("own row with Ubuntu's measured build: %+v", choice)
		}
	}
}
