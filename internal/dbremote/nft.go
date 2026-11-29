package dbremote

import (
	"errors"
	"fmt"
	"net/netip"
	"path/filepath"
	"sort"
	"strings"
)

// The address filter of remote database access: an nftables table of its
// own, at a priority before the panel firewall (celikpanel_fw, priority 0).
// A drop is final in nftables, so packets to a database port from an address
// that is not listed never reach the engine, whatever other filter exists or
// is missing. Its accept does not pass a later drop, which is why the panel
// firewall also opens the port (firewall_handlers.go).
//
// Uzak veritabanı erişiminin adres süzgeci: kendi nftables tablosu, panel
// güvenlik duvarından önce. Listede olmayan adresten gelen paket motora
// ulaşmaz.
const (
	NFTTable    = "celikpanel_dbremote"
	NFTPath     = "/etc/celikpanel/database-remote.nft"
	NFTUnitName = "celikpanel-database-remote-firewall.service"
	NFTUnitPath = "/etc/systemd/system/" + NFTUnitName
	nftPriority = -10
)

// NFTPort is one engine port and the addresses allowed to reach it. A port
// with no address is dropped for everyone except this server: that is the
// state between the last rule's removal and the engine's restart onto the
// local address.
type NFTPort struct {
	Port int
	V4   []netip.Prefix
	V6   []netip.Prefix
}

func joinPrefixes(list []netip.Prefix) string {
	parts := make([]string, len(list))
	for i, prefix := range list {
		parts[i] = DisplayAddress(prefix)
	}
	return strings.Join(parts, ", ")
}

// NFTFile renders the file the boot unit loads with `nft -f`. Loading it
// replaces the table as one transaction (declare, delete, define). No ports:
// "" — the table is removed instead.
func NFTFile(ports []NFTPort) (string, error) {
	if len(ports) == 0 {
		return "", nil
	}
	sorted := append([]NFTPort(nil), ports...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Port < sorted[j].Port })
	var b strings.Builder
	b.WriteString("#!/usr/sbin/nft -f\n")
	b.WriteString("# CelikPanel: remote database access (docs/DATABASE-REMOTE-ACCESS.md).\n")
	b.WriteString("# Only the listed addresses reach these database ports. Loaded at boot by\n")
	b.WriteString("# " + NFTUnitName + "; rewritten from CelikPanel.\n")
	b.WriteString("table inet " + NFTTable + "\n")
	b.WriteString("delete table inet " + NFTTable + "\n")
	b.WriteString("table inet " + NFTTable + " {\n")
	b.WriteString("  chain input {\n")
	b.WriteString(fmt.Sprintf("    type filter hook input priority %d; policy accept;\n", nftPriority))
	b.WriteString("    iif \"lo\" accept\n")
	seen := map[int]bool{}
	for _, port := range sorted {
		if port.Port < 1 || port.Port > 65535 || seen[port.Port] {
			return "", fmt.Errorf("invalid or repeated port %d", port.Port)
		}
		seen[port.Port] = true
		for _, prefix := range port.V4 {
			if !prefix.Addr().Is4() || prefix.Bits() < MinIPv4Prefix {
				return "", fmt.Errorf("refused IPv4 range %s", prefix)
			}
		}
		for _, prefix := range port.V6 {
			if !prefix.Addr().Is6() || prefix.Addr().Is4In6() || prefix.Bits() < MinIPv6Prefix {
				return "", fmt.Errorf("refused IPv6 range %s", prefix)
			}
		}
		if len(port.V4) > 0 {
			b.WriteString(fmt.Sprintf("    tcp dport %d ip saddr { %s } accept\n", port.Port, joinPrefixes(port.V4)))
		}
		if len(port.V6) > 0 {
			b.WriteString(fmt.Sprintf("    tcp dport %d ip6 saddr { %s } accept\n", port.Port, joinPrefixes(port.V6)))
		}
		b.WriteString(fmt.Sprintf("    tcp dport %d drop\n", port.Port))
	}
	b.WriteString("  }\n}\n")
	return b.String(), nil
}

// The guard (alpha.129 review L2, the pattern of the site sandbox's SMTP
// block, internal/sitesandbox/egress.go): `nft flush ruleset` or a restart of
// nftables.service drops the table; the guard loads the file again when the
// table or its drop rule is gone. The unit runs it at boot before the network
// and the timer every 30 seconds, with or without CelikPanel.
const (
	NFTGuardPath = "/etc/celikpanel/database-remote-guard.sh"
	NFTTimerName = "celikpanel-database-remote-firewall.timer"
	NFTTimerPath = "/etc/systemd/system/" + NFTTimerName
	// NFTLockPath is the lock the guard and the Agent share (re-review LOW 2).
	NFTLockPath       = "/run/celikpanel-database-remote.lock"
	nftGuardIntervalS = "30s"
)

func plainProgram(path string) error {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, " \t\n\"'\\$`;") {
		return errors.New("the nft program path must be absolute and plain")
	}
	return nil
}

// NFTGuardScript renders the guard's shell text.
func NFTGuardScript(nftProgram string) (string, error) {
	if err := plainProgram(nftProgram); err != nil {
		return "", err
	}
	return "# CelikPanel: remote database access (docs/DATABASE-REMOTE-ACCESS.md).\n" +
		"# Run by " + NFTUnitName + " at boot and by " + NFTTimerName + " every\n" +
		"# " + nftGuardIntervalS + ": loads the address filter again when it is missing. Works\n" +
		"# without CelikPanel. Removed with the last remote access rule.\n" +
		"set -u\n" +
		"nft=" + nftProgram + "\n" +
		"# The Agent holds the same lock while it writes or removes the filter;\n" +
		"# once the rule file is gone (closing) the guard loads nothing.\n" +
		"exec 9>" + NFTLockPath + "\n" +
		"flock 9 || exit 1\n" +
		"[ -f " + NFTPath + " ] || exit 0\n" +
		"if ! \"$nft\" list chain inet " + NFTTable + " input 2>/dev/null | grep -q ' drop'; then\n" +
		"\techo \"celikpanel-dbremote: the database port filter was missing; loading " + NFTPath + " again\"\n" +
		"\t\"$nft\" -f " + NFTPath + " || { echo \"celikpanel-dbremote: nft could not load the filter\"; exit 1; }\n" +
		"fi\n", nil
}

// NFTUnit renders the guard's unit: before the network at boot, so the
// filter is in place before an engine can be reached, and on the timer.
func NFTUnit(nftProgram string) (string, error) {
	if err := plainProgram(nftProgram); err != nil {
		return "", err
	}
	return "# CelikPanel: remote database access (docs/DATABASE-REMOTE-ACCESS.md).\n" +
		"# Loads the address filter of the database ports at boot and keeps it\n" +
		"# loaded (" + NFTTimerName + "). Removed with the last remote access rule.\n" +
		"[Unit]\n" +
		"Description=CelikPanel remote database access filter (nftables)\n" +
		"DefaultDependencies=no\n" +
		"Wants=network-pre.target\n" +
		"Before=network-pre.target shutdown.target\n" +
		"Conflicts=shutdown.target\n" +
		"ConditionPathExists=" + NFTPath + "\n" +
		"\n" +
		"[Service]\n" +
		"Type=oneshot\n" +
		"ExecStart=/bin/sh " + NFTGuardPath + "\n" +
		"\n" +
		"[Install]\n" +
		"WantedBy=sysinit.target\n", nil
}

// NFTTimer renders the guard's timer.
//
// alpha.151 (boot ordering): the timer turns off its default dependencies.
// A timer is ordered before the service it starts, and by default after
// sysinit.target; the service runs before network-pre.target. Where
// sysinit.target is itself ordered after the network (cloud-init on
// systemd-networkd: cloud-init-network.service is after
// systemd-networkd-wait-online.service and before sysinit.target), that
// closed an ordering cycle and systemd deleted a job of the boot to break
// it (the alpha.150 lab: cloud-init's, and the server stayed "starting").
// Without default dependencies nothing orders the timer after anything; it
// is stopped at shutdown like any early-boot unit (systemd.timer(5)).
//
// Zamanlayıcı varsayılan bağımlılıkları kapatır: açılışta sıralama döngüsü
// kurmaz; hizmet yine ağdan önce süzgeci yükler.
func NFTTimer() string {
	return "# CelikPanel: remote database access (docs/DATABASE-REMOTE-ACCESS.md).\n" +
		"# Keeps the database port filter loaded. Removed with the last rule.\n" +
		"# No default dependencies: its service runs before the network at boot, and a\n" +
		"# timer ordered after sysinit.target would close an ordering cycle there.\n" +
		"[Unit]\n" +
		"Description=CelikPanel remote database access filter guard\n" +
		"DefaultDependencies=no\n" +
		"Conflicts=shutdown.target\n" +
		"Before=shutdown.target\n" +
		"\n" +
		"[Timer]\n" +
		"OnBootSec=" + nftGuardIntervalS + "\n" +
		"OnUnitActiveSec=" + nftGuardIntervalS + "\n" +
		"AccuracySec=5s\n" +
		"Unit=" + NFTUnitName + "\n" +
		"\n" +
		"[Install]\n" +
		"WantedBy=timers.target\n"
}

// NFTTimerAlpha129 is the timer's text as alpha.129 to alpha.150 wrote it
// (internal/dbremote/nft.go of 667dba6ba, unchanged until alpha.151): with
// default dependencies, so after sysinit.target. It is the only earlier
// rendering: the function took no argument and its text never changed.
const NFTTimerAlpha129 = "# CelikPanel: remote database access (docs/DATABASE-REMOTE-ACCESS.md).\n" +
	"# Keeps the database port filter loaded. Removed with the last rule.\n" +
	"[Unit]\n" +
	"Description=CelikPanel remote database access filter guard\n" +
	"\n" +
	"[Timer]\n" +
	"OnBootSec=30s\n" +
	"OnUnitActiveSec=30s\n" +
	"AccuracySec=5s\n" +
	"Unit=celikpanel-database-remote-firewall.service\n" +
	"\n" +
	"[Install]\n" +
	"WantedBy=timers.target\n"

// NFTTimerEarlierRenderings are every text an earlier CelikPanel wrote to
// NFTTimerPath. Only a file byte-identical to one of them is CelikPanel's to
// replace by itself; any other text is the owner's (D-022).
func NFTTimerEarlierRenderings() []string { return []string{NFTTimerAlpha129} }

// The timer file as it was found (ClassifyNFTTimer).
const (
	// NFTTimerCurrent: this release's text.
	NFTTimerCurrent = "current"
	// NFTTimerEarlier: an earlier release's text, unchanged; CelikPanel
	// replaces it.
	NFTTimerEarlier = "earlier"
	// NFTTimerOwnerSafe: another text that turns off the default
	// dependencies (the owner's own correction) and holds no After= and no
	// line ending in a backslash (UnitMayOrderAfter); left alone, no problem.
	NFTTimerOwnerSafe = "owner_safe"
	// NFTTimerOwnerCycle: another text (the owner changed it) that keeps the
	// default dependencies: left alone, and the administrator is told.
	NFTTimerOwnerCycle = "owner_cycle"
)

// ClassifyNFTTimer says whose text the timer file holds. An empty text (an
// empty file, or a symlink to /dev/null read through) is NFTTimerMasked.
func ClassifyNFTTimer(text []byte) string {
	if len(text) == 0 {
		return NFTTimerMasked
	}
	s := string(text)
	if s == NFTTimer() {
		return NFTTimerCurrent
	}
	for _, earlier := range NFTTimerEarlierRenderings() {
		if s == earlier {
			return NFTTimerEarlier
		}
	}
	if UnitTurnsOffDefaultDependencies(s) && !UnitMayOrderAfter(s) {
		return NFTTimerOwnerSafe
	}
	return NFTTimerOwnerCycle
}

// UnitTurnsOffDefaultDependencies reads whether a unit file's [Unit] section
// sets DefaultDependencies to false (the last assignment counts, as in
// systemd). Drop-in files are not read here (UnitDefaultDependencies).
func UnitTurnsOffDefaultDependencies(text string) bool {
	set, off := UnitDefaultDependencies(text)
	return set && off
}

// UnitMayOrderAfter reads whether an owner's unit text or drop-in may still
// order the timer after something although its default dependencies are
// off, or may be read by systemd otherwise than here (second fix round,
// review finding 2): it holds an After= assignment (in any section, with any
// value: an After= that names sysinit.target, or anything ordered after the
// network, closes the cycle again), or a line ending in a backslash, which
// systemd joins with the next line (src/shared/conf-parser.c config_parse:
// "Description=x \" followed by "DefaultDependencies=no" is one Description
// for systemd). Either makes the text "may close the cycle", so this can
// fail only towards showing the line. A comment ending in a backslash counts
// too (systemd skips it), on the same side.
func UnitMayOrderAfter(text string) bool {
	for _, raw := range strings.Split(text, "\n") {
		if strings.HasSuffix(strings.TrimRight(raw, " \t\r"), "\\") {
			return true
		}
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if key, _, ok := strings.Cut(line, "="); ok && strings.TrimSpace(key) == "After" {
			return true
		}
	}
	return false
}

// UnitDefaultDependencies reads the last DefaultDependencies assignment of a
// unit file's or a drop-in's [Unit] section: set when there is one, off when
// it is false. A value that is not a boolean counts as on (the line rather
// than silence; systemd would ignore it and keep the earlier value).
func UnitDefaultDependencies(text string) (set, off bool) {
	section := ""
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || section != "[Unit]" || strings.TrimSpace(key) != "DefaultDependencies" {
			continue
		}
		set = true
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "no", "false", "0", "off", "n", "f":
			off = true
		default:
			off = false
		}
	}
	return set, off
}

// NFTTimerMasked: the timer file is a symlink to /dev/null or empty, which
// systemd loads as "masked" (systemd.unit(5)): the server's owner switched
// the guard off; it closes no cycle and is left as it is (D-022).
const NFTTimerMasked = "masked"
