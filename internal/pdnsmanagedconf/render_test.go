package pdnsmanagedconf

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The batch 6b native run (deploy/e2e/dns-kill-matrix/evidence/
// batch6b-pdns-secondary-20260930, c1 post-state) measured a CelikPanel-managed
// Debian 13 PowerDNS secondary 192.0.2.10 of primary 192.0.2.11 with these
// drop-in digests. The shared renderer must reproduce them byte for byte.
func TestRendererReproducesMeasuredManagedSecondaryDropIns(t *testing.T) {
	managed, err := Standalone("/var/lib/powerdns/pdns.sqlite3", []string{"10.0.2.15", "192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	cluster, err := DirectionalCluster(transport.DNSPairRoleSecondary, "192.0.2.10", "192.0.2.11")
	if err != nil {
		t.Fatal(err)
	}
	// 17 Dec 2026: the backend drop-in gains exactly one line, the SQLite
	// journal mode (JournalMode). Without that line it is still the measured
	// drop-in byte for byte.
	const journalLine = "gsqlite3-pragma-journal-mode=DELETE\n"
	if strings.Count(string(managed), journalLine) != 1 {
		t.Fatalf("backend drop-in does not set the journal mode once:\n%s", managed)
	}
	measured := []byte(strings.Replace(string(managed), journalLine, "", 1))
	for name, got := range map[string][]byte{
		"0485300f3503e60e09a5ec29a43483c29faf4506c91dd3ee44935367307bde69": measured,
		"84bf02538a5efc4f5a4ef1a16775165fb6a6a3001b4feb2890c636f4a675c970": []byte(cluster),
	} {
		sum := sha256.Sum256(got)
		if hex.EncodeToString(sum[:]) != name {
			t.Fatalf("rendering differs from the measured drop-in %s:\n%s", name, got)
		}
	}
}

// The backend drop-in pins PowerDNS's SQLite journal mode to DELETE, so the
// database is one file while PowerDNS runs (lab of 17 Dec 2026: under
// PowerDNS's WAL default the switch to BIND was refused on every system).
func TestStandaloneSetsDeleteJournalMode(t *testing.T) {
	managed, err := Standalone("/var/lib/powerdns/pdns.sqlite3", []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	want := "# Managed by CelikPanel; do not edit by hand.\n" +
		"launch=gsqlite3\n" +
		"gsqlite3-dnssec=yes\n" +
		"gsqlite3-database=/var/lib/powerdns/pdns.sqlite3\n" +
		"gsqlite3-pragma-journal-mode=DELETE\n" +
		"local-address=192.0.2.10\n" +
		"zone-cache-refresh-interval=0\n" +
		"webserver=no\n" +
		"api=no\n"
	if string(managed) != want {
		t.Fatalf("backend drop-in differs:\n%s", managed)
	}
}

// alpha170StandaloneTemplate is the backend drop-in's format string exactly as
// the published tag renders it (git show
// v0.1.0-alpha.170:internal/pdnsmanagedconf/render.go, func Standalone):
// database path, then the comma-joined listen addresses.
const alpha170StandaloneTemplate = `# Managed by CelikPanel; do not edit by hand.
launch=gsqlite3
gsqlite3-dnssec=yes
gsqlite3-database=%s
local-address=%s
zone-cache-refresh-interval=0
webserver=no
api=no
`

// A server whose PowerDNS the published alpha.170 installed keeps that
// release's drop-in after the update: the earlier rendering must be those
// bytes, and differ from this release's by the journal line alone.
func TestStandaloneWithoutJournalModeIsTheAlpha170Bytes(t *testing.T) {
	for _, addresses := range [][]string{{"192.0.2.10"}, {"10.0.2.15", "192.0.2.10"}} {
		earlier, err := StandaloneWithoutJournalMode("/var/lib/powerdns/pdns.sqlite3", addresses)
		if err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf(alpha170StandaloneTemplate, "/var/lib/powerdns/pdns.sqlite3", strings.Join(addresses, ","))
		if string(earlier) != want {
			t.Fatalf("earlier rendering differs from alpha.170:\n%s", earlier)
		}
		current, err := Standalone("/var/lib/powerdns/pdns.sqlite3", addresses)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Replace(string(current), JournalModeKey+"="+JournalMode+"\n", "", 1) != want {
			t.Fatalf("the two forms differ by more than the journal line:\n%s", current)
		}
	}
	if _, err := StandaloneWithoutJournalMode("/var/lib/powerdns/pdns.sqlite3", []string{"127.0.0.1"}); err == nil {
		t.Fatal("earlier rendering accepted a loopback listen address")
	}
}

// v0.1.0-alpha.29 to alpha.38 (commit 4be98fc9) rendered this drop-in with
// autosecondary=yes; the historical bytes are pinned here.
func TestAutosecondaryRenderingIsTheEarlierProductBytes(t *testing.T) {
	secondary, err := DirectionalClusterAutosecondary(transport.DNSPairRoleSecondary, "192.0.2.10", "192.0.2.11")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Managed by CelikPanel - do not edit by hand / elle duzenlemeyin\n" +
		"# Directional DNS pair: AXFR is restricted to the trusted local proof and exact peer.\n" +
		"# Yonlu DNS cifti: AXFR guvenilir yerel kanit ve tam es ile sinirlidir.\n" +
		"primary=yes\nsecondary=yes\nautosecondary=yes\nallow-axfr-ips=192.0.2.11\n"
	if secondary != want {
		t.Fatalf("historical secondary rendering differs:\n%s", secondary)
	}
	primary, err := DirectionalClusterAutosecondary(transport.DNSPairRolePrimary, "192.0.2.11", "192.0.2.10")
	if err != nil {
		t.Fatal(err)
	}
	wantPrimary := "# Managed by CelikPanel - do not edit by hand / elle duzenlemeyin\n" +
		"# Directional DNS pair: AXFR is restricted to the trusted local proof and exact peer.\n" +
		"# Yonlu DNS cifti: AXFR guvenilir yerel kanit ve tam es ile sinirlidir.\n" +
		"primary=yes\nsecondary=yes\nautosecondary=yes\nallow-axfr-ips=192.0.2.11,192.0.2.10\nalso-notify=192.0.2.10\n"
	if primary != wantPrimary {
		t.Fatalf("historical primary rendering differs:\n%s", primary)
	}
}

func TestRendererRefusesNonCanonicalInput(t *testing.T) {
	for _, addresses := range [][]string{nil, {"127.0.0.1"}, {"0.0.0.0"}, {"192.0.2.10", "192.0.2.10"}, {"192.000.2.10"}} {
		if _, err := Standalone("/var/lib/powerdns/pdns.sqlite3", addresses); err == nil {
			t.Fatalf("accepted listen addresses %v", addresses)
		}
	}
	for _, args := range [][3]string{
		{"standalone", "192.0.2.10", "192.0.2.11"},
		{transport.DNSPairRoleSecondary, "192.0.2.10", "192.0.2.10"},
		{transport.DNSPairRoleSecondary, "192.0.2.10", "::1"},
	} {
		if _, err := DirectionalCluster(args[0], args[1], args[2]); err == nil {
			t.Fatalf("accepted pair %v", args)
		}
	}
}
