package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
)

// Ubuntu 26.04 ships PowerDNS 5.0 (pdns-server 5.0.2-1build1, read from its
// package index on 2026-12-16), a build whose service unit the Agent has not
// certified. PowerDNS is therefore refused there for both setup roles, before
// anything is installed, and BIND is the way; the systems that were measured
// keep their rule.
func TestPowerDNSIsRefusedOnUbuntu2604AndOthersKeepTheirRule(t *testing.T) {
	host := func(id, version string) core.ManagedServiceHostProfile {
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
	resolute := host("ubuntu", "26.04")
	if pdnsSystemCertified(resolute) {
		t.Fatal("PowerDNS is certified on Ubuntu 26.04, whose unit was never measured")
	}
	for _, role := range []string{"main", "backup"} {
		if got := serverSetupPDNSSystemBlocker(resolute, role); got != serverSetupPDNSUntestedSystemCode {
			t.Fatalf("Ubuntu 26.04 %s: blocker %q, want %q", role, got, serverSetupPDNSUntestedSystemCode)
		}
	}
	for _, c := range []struct {
		id, version string
		certified   bool
		main        bool
	}{
		{"debian", "13", true, true},
		{"ubuntu", "24.04", true, false},
		{"ubuntu", "22.04", false, false},
		{"debian", "12", false, false},
		{"arch", "", true, true},
	} {
		h := host(c.id, c.version)
		if pdnsSystemCertified(h) != c.certified || serverSetupPDNSMainSystemTested(h) != c.main {
			t.Fatalf("%s %s: certified %v main %v, want %v %v", c.id, c.version,
				pdnsSystemCertified(h), serverSetupPDNSMainSystemTested(h), c.certified, c.main)
		}
	}
}
