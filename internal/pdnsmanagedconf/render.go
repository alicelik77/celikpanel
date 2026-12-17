// Package pdnsmanagedconf renders the PowerDNS drop-ins CelikPanel writes in
// the main configuration's include-dir. The Agent writes exactly these bytes;
// the owner's pdns-peer-inspect recognises a CelikPanel-managed secondary by
// rendering them again from the values it reads and comparing directives.
// Keeping one renderer means the inspector cannot drift from the product.
package pdnsmanagedconf

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	// IncludeDir is the directory the main pdns.conf must load exactly once.
	IncludeDir = "/etc/powerdns/pdns.d"
	// ManagedFile holds the backend, database and listener drop-in.
	ManagedFile = "celikpanel.conf"
	// ClusterFile holds the DNS pair drop-in.
	ClusterFile = "celikpanel-cluster.conf"
	// JournalMode is the SQLite journal mode PowerDNS sets on every
	// connection it opens (gsqlite3-pragma-journal-mode, known since
	// PowerDNS 4.2; vendor documentation: "The default is WAL. Set to empty
	// to leave the journal mode alone"). The Agent creates the database in
	// DELETE mode and proves it, while PowerDNS serves, as one file without
	// -wal, -shm or -journal beside it (cmd/agent requireNoPDNSDatabaseSidecars).
	// Under PowerDNS's WAL default those files sit beside the database for as
	// long as PowerDNS runs, so the switch from PowerDNS to BIND was refused on
	// every system (lab of 17 Dec 2026: pdns 4.9.20 on Debian 13 and 5.0.2 on
	// Ubuntu 26.04). SQLite returns a database already in WAL mode to DELETE,
	// removing -wal and -shm, when the connection that sets DELETE is the only
	// one open (tested with SQLite; on PowerDNS itself it is measured on real
	// machines before the beta).
	//
	// Veritabanı her an Agent'ın tasarımının varsaydığı gibidir: tek dosya,
	// DELETE günlüğü. PowerDNS'in WAL varsayılanında yan dosyalar PowerDNS
	// çalıştıkça durur ve PowerDNS'ten BIND'a geçiş her sistemde reddediliyordu.
	JournalMode = "DELETE"
	// JournalModeKey is the directive that carries JournalMode.
	JournalModeKey = "gsqlite3-pragma-journal-mode"
)

// Standalone is the managed backend drop-in (IncludeDir/ManagedFile) for the
// given SQLite database and canonical public listen addresses.
func Standalone(databasePath string, addresses []string) ([]byte, error) {
	return standalone(databasePath, addresses, true)
}

// StandaloneWithoutJournalMode is the earlier rendering of the same drop-in,
// as the published v0.1.0-alpha.170 wrote it: every directive of Standalone
// except the journal-mode line. The Agent never writes it again, and nothing
// rewrites the file at an update, so a server whose PowerDNS alpha.170
// installed keeps it until an operation writes the drop-in again. It exists
// only so the Agent's validator and the owner's inspector recognise this
// product's own earlier output as managed; exactly these two forms are.
//
// alpha.170'in yazdığı biçim: günlük kipi satırı dışında aynı yönergeler.
// Agent onu bir daha yazmaz; yalnız ürünün kendi eski çıktısı yönetilen
// sayılsın diye vardır.
func StandaloneWithoutJournalMode(databasePath string, addresses []string) ([]byte, error) {
	return standalone(databasePath, addresses, false)
}

func standalone(databasePath string, addresses []string, journalMode bool) ([]byte, error) {
	if len(addresses) == 0 {
		return nil, errors.New("managed PowerDNS requires at least one listen address")
	}
	seen := make(map[string]struct{}, len(addresses))
	for _, address := range addresses {
		parsed := net.ParseIP(address)
		if parsed == nil || parsed.String() != address || !parsed.IsGlobalUnicast() ||
			parsed.IsUnspecified() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast() {
			return nil, errors.New("managed PowerDNS listen address is not canonical global unicast")
		}
		if _, duplicate := seen[address]; duplicate {
			return nil, errors.New("managed PowerDNS listen addresses contain a duplicate")
		}
		seen[address] = struct{}{}
	}
	journal := ``
	if journalMode {
		journal = JournalModeKey + `=` + JournalMode + string('\n')
	}
	return []byte(fmt.Sprintf(`# Managed by CelikPanel; do not edit by hand.
launch=gsqlite3
gsqlite3-dnssec=yes
gsqlite3-database=%s
%slocal-address=%s
zone-cache-refresh-interval=0
webserver=no
api=no
`, databasePath, journal, strings.Join(addresses, ","))), nil
}

// DirectionalCluster is the directional pair drop-in (IncludeDir/ClusterFile)
// for a primary or secondary pair role, as the Agent writes it today
// (v0.1.0-alpha.39 onward).
func DirectionalCluster(pairRole, localIP, peerIP string) (string, error) {
	return directionalCluster(pairRole, localIP, peerIP, false)
}

// DirectionalClusterAutosecondary is the earlier rendering of the same
// drop-in (v0.1.0-alpha.29 to alpha.38), which also carried
// autosecondary=yes. The Agent never writes it again; it exists only so the
// owner's inspector recognises this product's own earlier output on a
// secondary that CelikPanel has not reconfigured since.
func DirectionalClusterAutosecondary(pairRole, localIP, peerIP string) (string, error) {
	return directionalCluster(pairRole, localIP, peerIP, true)
}

func directionalCluster(pairRole, localIP, peerIP string, autosecondary bool) (string, error) {
	if pairRole != transport.DNSPairRolePrimary &&
		pairRole != transport.DNSPairRoleSecondary {
		return ``, errors.New(`PowerDNS pair role must be primary or secondary`)
	}
	parsedLocal := net.ParseIP(localIP)
	parsedPeer := net.ParseIP(peerIP)
	if parsedLocal == nil || parsedLocal.To4() == nil || parsedLocal.String() != localIP ||
		!parsedLocal.IsGlobalUnicast() || parsedPeer == nil || parsedPeer.To4() == nil ||
		parsedPeer.String() != peerIP || !parsedPeer.IsGlobalUnicast() ||
		parsedLocal.Equal(parsedPeer) {
		return ``, errors.New(`PowerDNS pair addresses must be canonical and distinct`)
	}
	allowAXFR := peerIP
	notify := ``
	if pairRole == transport.DNSPairRolePrimary {
		allowAXFR = localIP + `,` + peerIP
		notify = `also-notify=` + peerIP + string('\n')
	}
	automatic := ``
	if autosecondary {
		automatic = `autosecondary=yes` + string('\n')
	}
	return fmt.Sprintf(`# Managed by CelikPanel - do not edit by hand / elle duzenlemeyin
# Directional DNS pair: AXFR is restricted to the trusted local proof and exact peer.
# Yonlu DNS cifti: AXFR guvenilir yerel kanit ve tam es ile sinirlidir.
primary=yes
secondary=yes
%sallow-axfr-ips=%s
%s`, automatic, allowAXFR, notify), nil
}
