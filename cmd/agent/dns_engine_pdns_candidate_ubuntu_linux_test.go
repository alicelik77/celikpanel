//go:build linux

package main

import "testing"

// On Ubuntu the wizard's read of the PowerDNS build applies Ubuntu's archive
// rule (the setup's own-DNS role on Ubuntu 26.04); on Debian, Debian's, as
// before. The version is the one measured on Ubuntu 26.04
// (.claude/handover/pd26-evidence/20-pdns-identity-on-machine.txt); the
// archive names follow APT's simulation form (aptInstOrigins), not a capture.
func TestPDNSCandidateReadsTheDistributionsOwnArchive(t *testing.T) {
	read := func(lines, distro string) (string, string, bool) {
		got := pdnsFreshCandidateForDistro(parseAptSimulation([]byte(lines)), distro)
		return got.State, got.Version, got.Official
	}
	ubuntu := "Inst pdns-server (5.0.2-1build1 Ubuntu:26.04/resolute [amd64])\nInst pdns-backend-sqlite3 (5.0.2-1build1 Ubuntu:26.04/resolute [amd64])\n"
	if state, version, official := read(ubuntu, "ubuntu"); state != "known" || version != "5.0.2-1build1" || !official {
		t.Fatalf("Ubuntu's build on Ubuntu: %s %s %v", state, version, official)
	}
	if _, _, official := read(ubuntu, "debian"); official {
		t.Fatal("an Ubuntu archive read as Debian's own on Debian")
	}
	updates := "Inst pdns-server (5.0.3-0ubuntu0.26.04.1 Ubuntu:26.04/resolute-updates, Ubuntu:26.04/resolute-security [amd64])\nInst pdns-backend-sqlite3 (5.0.3-0ubuntu0.26.04.1 Ubuntu:26.04/resolute-updates [amd64])\n"
	if state, _, official := read(updates, "ubuntu"); state != "known" || !official {
		t.Fatalf("Ubuntu's stable update: %s %v", state, official)
	}
	for name, lines := range map[string]string{
		"proposed":  "Inst pdns-server (5.0.3-0ubuntu0.26.04.1 Ubuntu:26.04/resolute-proposed [amd64])\nInst pdns-backend-sqlite3 (5.0.3-0ubuntu0.26.04.1 Ubuntu:26.04/resolute-proposed [amd64])\n",
		"backports": "Inst pdns-server (5.0.2-1build1 Ubuntu:26.04/resolute-backports [amd64])\nInst pdns-backend-sqlite3 (5.0.2-1build1 Ubuntu:26.04/resolute-backports [amd64])\n",
		"PPA":       "Inst pdns-server (5.0.2-1~ppa1 LP-PPA-someone-pdns:26.04/resolute [amd64])\nInst pdns-backend-sqlite3 (5.0.2-1~ppa1 LP-PPA-someone-pdns:26.04/resolute [amd64])\n",
		"vendor":    "Inst pdns-server (5.0.2-1pdns.resolute PowerDNS:resolute-auth-50 [amd64])\nInst pdns-backend-sqlite3 (5.0.2-1pdns.resolute PowerDNS:resolute-auth-50 [amd64])\n",
		"mixed":     "Inst pdns-server (5.0.2-1build1 Ubuntu:26.04/resolute, PowerDNS:resolute-auth-50 [amd64])\nInst pdns-backend-sqlite3 (5.0.2-1build1 Ubuntu:26.04/resolute [amd64])\n",
	} {
		if state, _, official := read(lines, "ubuntu"); state != "known" || official {
			t.Fatalf("%s read as Ubuntu's own archive: %s %v", name, state, official)
		}
	}
	// Debian 13's read is unchanged.
	debian := "Inst pdns-server (4.9.18-0+deb13u1 Debian:13.2/stable, Debian-Security:13/stable-security [amd64])\nInst pdns-backend-sqlite3 (4.9.18-0+deb13u1 Debian:13.2/stable [amd64])\n"
	if _, _, official := read(debian, "debian"); !official {
		t.Fatal("Debian's build on Debian")
	}
	if _, _, official := read(debian, "ubuntu"); official {
		t.Fatal("a Debian archive read as Ubuntu's own on Ubuntu")
	}
}
