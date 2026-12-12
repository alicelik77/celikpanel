package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN rules guard (alpha.165, a security correction; docs/VPN.md "The
// rules come back by themselves"). The VPN's table inet celikpanel_vpn (the
// masquerade chain and the filter's three chains) is made only by the lines
// CelikPanel writes into /etc/wireguard/wg0.conf, which wg-quick runs when
// the interface starts. "nft flush ruleset", and a start, stop, restart or
// reload of the distribution's nftables.service (its rule file begins with
// "flush ruleset"; Debian's package restarts the service when it is
// upgraded), take the table away while the interface stays up with its
// peers and forwarding stays on, and nothing put it back.
//
// The guard is a small shell script, a oneshot unit and a timer, native
// files the Agent writes like the other guards (the reach table's, the SMTP
// block's), so it keeps working without the panel and its Agent (D-022).
// Every 30 seconds, while the interface wg0 is up (and its wg-quick unit is
// not starting or stopping) and the VPN's rules were cleared as a whole (the
// table gone, or none of the limit's chains left), it runs again the PreUp
// filter line of the configuration that put the limit there. The PostUp
// masquerade line, which lets the devices out, runs ONLY in the same run
// right after the limit was put back and its three chains were read back,
// or in a later run while its state says that line is still owed from such
// a restore (refused, or the run was cut) and the limit's three chains are
// loaded: closed before open, never without the limit. A file without the
// filter's line (an earlier release's, or one whose owner changed or
// removed it) gets nothing put back, and the journal says that the devices
// are not let out to the internet without the limit. One or two of the
// limit's chains gone, or a masquerade chain gone or empty while the limit
// is whole and nothing is owed, is someone's selective change: left and
// named. It runs a line ONLY while the configuration's [Interface] section
// holds it byte for byte as CelikPanel renders it for this server's
// masquerade interface (the copy the script carries, vpnForwardFilterPreUp
// and vpnConfigPostUpLine): the configuration is the truth, so a line the
// owner changed or removed is not run (D-022), an owner's own WireGuard
// without CelikPanel's lines is never touched, and nothing read from the
// file is ever evaluated: what runs is the script's own copy of the line,
// which the file was just found to hold exactly. The file is never written.
// It writes a journal line every time it puts the rules back, and one line
// when it starts leaving something as it is, or cannot do something, and
// why (per change of finding and of its reason's class); a look that finds
// everything loaded or the VPN not up writes nothing. It keeps its finding
// in /run for the Agent's read, and ends with failure while nft does not
// take a line or the rules or the file cannot be read, so systemd and the
// panel see it (D-024).
//
// The Agent puts the guard in place in the filter's step
// (Agent.VPNForwardFilterV1, after every panel start and after a VPN setup
// from the panel) and at the end of a VPN setup, only where the
// configuration holds one of CelikPanel's lines; nothing is restarted (the
// timer is enabled and started once; the VPN, its interface and its devices
// are not touched). Its record says "placing" before the first file is
// written and "enabled once" only after the timer was enabled, so a
// placement that did not finish is finished at the next run and never read
// as the owner's choice. A guard file the owner changed is kept and named;
// after CelikPanel enabled the timer once, a guard file the owner removed is
// not made again and a timer that was disabled, stopped or masked stays so
// (the guard is read as on only while its timer runs); with no
// record while a guard file is there (the record was lost) nothing is
// written or enabled. The files are root's with their exact modes. The VPN's
// removal from the panel (the WireGuard component) removes the guard's
// unchanged files and its record.
//
// VPN kuralları koruyucusu: güvenlik duvarının kuralları silindiğinde VPN'in
// tablosu gider; koruyucu 30 saniyede bir, arayüz açıkken ve kurallar
// bütünüyle silinmişken, yapılandırmanın CelikPanel satırlarını (yalnız
// CelikPanel'in yazdığı biçimde duruyorlarsa) yeniden çalıştırır. Dosyadan
// okunan hiçbir şey çalıştırılmaz; dosya hiç yazılmaz.

const (
	vpnGuardUnit  = "celikpanel-vpn-guard.service"
	vpnGuardTimer = "celikpanel-vpn-guard.timer"
	// vpnGuardHeader is the digest line every guard file carries.
	vpnGuardHeader = "# Managed by CelikPanel: the VPN rules guard. sha256="
	// vpnGuardLineEnd ends the script's copies of the configuration's lines
	// (a line can never be exactly this word).
	vpnGuardLineEnd = "CELIKPANEL_VPN_LINE"
	// vpnGuardSettleSeconds: a gap the guard finds is looked at again after
	// this pause before anything runs, so a wg-quick start between its PreUp
	// and PostUp lines (run outside systemd) is not taken for a flush.
	vpnGuardSettleSeconds = "2"
)

// The guard's places (variables only so tests keep them in their folder).
var (
	vpnGuardScriptPath  = "/usr/local/libexec/celikpanel-vpn-guard"
	vpnGuardServicePath = "/etc/systemd/system/" + vpnGuardUnit
	vpnGuardTimerPath   = "/etc/systemd/system/" + vpnGuardTimer
	vpnGuardStatePath   = "/run/celikpanel-vpn-guard.state"
	vpnGuardRecordPath  = filepath.Join(hostingpath.ServiceMutationStateRoot(), "vpn-guard.json")
)

// renderVPNGuardScript is the guard's shell text for the masquerade
// interface wan (a valid interface name: validLinuxInterfaceName).
func renderVPNGuardScript(wan string) string {
	filterLine, masqueradeLine := vpnForwardFilterPreUp(wan), vpnConfigPostUpLine(wan)
	masqueradeRule := vpnGuardMasqueradeRule(wan)
	restart := "systemctl restart wg-quick@" + wgIface
	body := `# CelikPanel: puts the VPN's rules back after the server's firewall rules were cleared (docs/VPN.md).
# Run by ` + vpnGuardUnit + ` every 30 seconds; it works without CelikPanel.
# While the VPN interface ` + wgIface + ` is up and the VPN's rules were cleared as a whole (by "nft flush ruleset",
# or a start, stop, restart or reload of nftables.service), it runs again the lines CelikPanel wrote into
# ` + wgConfDir + `/` + wgIface + `.conf for ` + wan + `: the PreUp line that limits the VPN's devices first, then, only once
# the limit's three chains are read back, the PostUp line that takes their traffic to the internet. It
# runs a line only while that file holds it under [Interface] exactly as CelikPanel wrote it (the copies
# below): a line you changed or removed is not run, nothing else of the file is run, and the file is
# never changed. Without the limit's line nothing is put back: the devices are not let out to the
# internet without the limit. Only part of the rules gone (a chain deleted on its own) is left as it
# is. Restarting the VPN (` + restart + `) runs the whole file. It writes a journal line each
# time it puts the rules back, and one when it starts leaving something as it is or cannot do
# something, and why; none while everything is loaded or the VPN is not up. It ends with failure while
# nft does not take a line or the rules or the file cannot be read.
# Turning it off: systemctl disable --now ` + vpnGuardTimer + `
set -u
PATH=/usr/sbin:/usr/bin:/sbin:/bin
LC_ALL=C
export PATH LC_ALL
conf=` + wgConfDir + `/` + wgIface + `.conf
state=` + vpnGuardStatePath + `
filter_line=$(cat <<'` + vpnGuardLineEnd + `'
` + filterLine + `
` + vpnGuardLineEnd + `
)
masquerade_line=$(cat <<'` + vpnGuardLineEnd + `'
` + masqueradeLine + `
` + vpnGuardLineEnd + `
)
# The masquerade line's rule as nft lists it.
masquerade_rule=$(cat <<'` + vpnGuardLineEnd + `'
` + masqueradeRule + `
` + vpnGuardLineEnd + `
)
# What the two lines run, as wg-quick runs them.
run_filter() {
` + strings.TrimPrefix(filterLine, "PreUp = ") + `
}
run_masquerade() {
` + strings.TrimPrefix(masqueradeLine, "PostUp = ") + `
}
# The state file: the last finding (a journal line goes out only when it changes), then "yes" while
# the masquerade line is still owed from a restore of the limit (refused, or the run was cut).
finding=""
owed=""
if [ -f "$state" ]; then
	{ IFS= read -r finding; IFS= read -r owed; } < "$state" 2>/dev/null || true
fi
save() {
	printf '%s\n%s\n' "$finding" "$owed" > "$state" 2>/dev/null || true
}
owe() {
	[ "$owed" = "$1" ] && return 0
	owed=$1
	save
}
note() {
	[ "$finding" = "$1" ] && return 0
	finding=$1
	save
	[ -z "$2" ] || printf '%s\n' "celikpanel-vpn-guard: $2"
	return 0
}
# A put-back is an action, not a look: it writes its journal line every time.
did() {
	finding=$1
	save
	printf '%s\n' "celikpanel-vpn-guard: $2"
}
# The VPN is up: its interface exists and wg-quick is not starting or stopping it.
up() {
	case " $(wg show interfaces 2>/dev/null) " in
		*" ` + wgIface + ` "*) ;;
		*) return 1 ;;
	esac
	case "$(systemctl is-active wg-quick@` + wgIface + ` 2>/dev/null)" in
		activating|deactivating|reloading) return 1 ;;
	esac
	return 0
}
# The [Interface] section's lines (wg-quick reads PreUp and PostUp nowhere else; it reads a
# section's name without a comment and without spaces around it).
section() {
	awk '{ k = $0; sub(/#.*/, "", k); gsub(/^[ \t]+|[ \t]+$/, "", k) } substr(k, 1, 1) == "[" { s = (k == "[Interface]"); next } s' "$conf"
}
first() {
	printf '%s\n' "$1" | awk 'NR == 1'
}
holds() {
	printf '%s\n' "$sec" | grep -F -x -q -e "$1"
}
# One read of the file's section and one of the table: missing (nft's "No such file or directory"),
# unreadable, or present with how many of the limit's three chains it holds and whether its
# postrouting chain holds CelikPanel's masquerade rule.
look() {
	sec=$(section)
	filter_held=no; masquerade_held=no
	holds "$filter_line" && filter_held=yes
	holds "$masquerade_line" && masquerade_held=yes
	others=$(printf '%s\n' "$sec" | grep -E -i -c '^[[:space:]]*(PreUp|PostUp)[[:space:]]*=' || true)
	case "$others" in ''|*[!0-9]*) others=0 ;; esac
	table=present; chains=0; masquerade=no; said=""
	if ! listing=$(nft list table inet celikpanel_vpn 2>&1); then
		said=$listing
		case "$listing" in
			*'No such file or directory'*) table=missing ;;
			*) table=unreadable ;;
		esac
		return 0
	fi
	for name in forward output input; do
		printf '%s\n' "$listing" | grep -E -q "^[[:space:]]*chain $name [{]" && chains=$((chains + 1))
	done
	printf '%s\n' "$listing" | awk -v rule="$masquerade_rule" '
		{ k = $0; gsub(/^[ \t]+|[ \t]+$/, "", k) }
		k == "chain postrouting {" { inside = 1; next }
		inside && k == "}" { inside = 0; next }
		inside && k == rule { found = 1 }
		END { exit (found ? 0 : 1) }' && masquerade=yes
	return 0
}
cannot_read() {
	note unreadable:nft "nft could not read the VPN's rules (nft: $(first "$said")), so nothing was done; restarting the VPN loads them: ` + restart + `"
	exit 1
}
add_left() {
	left="$left$1"
	why="${why:+$why; }$2"
}
# What is put back. The limit only when the VPN's rules were cleared as a whole (the table gone, or
# none of the limit's chains left) and the file holds its line: one or two of its chains gone is
# someone's change, left as it is. The masquerade line, which lets the devices out, only right after
# the limit was put back (its three chains are read back before it runs), or in a later run while it
# is still owed from such a restore and the limit's three chains are loaded. In every other case it is
# left: never without the limit, whatever else the file holds.
decide() {
	want_filter=no; want_masquerade=no; left=""; why=""
	if [ "$chains" -eq 1 ] || [ "$chains" -eq 2 ]; then
		add_left p "only part of the chains that limit the VPN's devices is loaded (they were not cleared with the rest), so they were left as they are"
	elif [ "$chains" -eq 0 ]; then
		if [ "$filter_held" = yes ]; then
			want_filter=yes
		else
			add_left f "the chains that limit the VPN's devices are not loaded and $conf does not hold the PreUp line this guard carries for ` + wan + ` exactly, so they were left as they are"
		fi
	fi
	[ "$masquerade" = yes ] && return 0
	if [ "$want_filter" = yes ] || { [ "$owed" = yes ] && [ "$chains" -eq 3 ]; }; then
		if [ "$masquerade_held" = yes ]; then
			want_masquerade=yes
		else
			add_left m "the masquerade chain is not loaded and $conf does not hold the PostUp line this guard carries for ` + wan + ` exactly, so it was left as it is"
		fi
	elif [ "$chains" -eq 0 ]; then
		add_left n "the masquerade chain is not loaded and was not put back either: the VPN's devices are not let out to the internet without the limit"
	else
		add_left r "the masquerade chain is not loaded or holds no CelikPanel rule while the VPN's rules were not cleared as a whole, so it was left as it is"
	fi
}
# Nothing to put back: loaded, or left as it is (and named once).
settled() {
	if [ "$want_filter" = no ] && [ "$want_masquerade" = no ]; then
		if [ -n "$left" ]; then note "left:$left" "$why (restarting the VPN runs the file as it is)"; else note loaded ""; fi
		exit 0
	fi
}
[ -f "$conf" ] || { owe ""; note noconfig ""; exit 0; }
[ -r "$conf" ] || { note unreadable:file "$conf cannot be read, so nothing was done"; exit 1; }
up || { owe ""; note down ""; exit 0; }
command -v nft >/dev/null 2>&1 || { note no_nft "nft is not installed on this server, so the VPN's rules can be neither read nor loaded; nothing was done"; exit 1; }
look
[ "$table" = unreadable ] && cannot_read
[ "$masquerade" = yes ] && owe ""
decide
settled
# A gap is looked at once more after a pause: wg-quick may be between its lines.
sleep ` + vpnGuardSettleSeconds + `
up || { owe ""; note down ""; exit 0; }
look
[ "$table" = unreadable ] && cannot_read
[ "$masquerade" = yes ] && owe ""
decide
settled
# The limit first, and found whole; only then the masquerade line (closed before open).
[ "$want_masquerade" = yes ] && owe yes
if [ "$want_filter" = yes ]; then
	if ! said=$(run_filter 2>&1); then
		note failed:filter "the VPN's rules were cleared and nft did not take CelikPanel's PreUp line from $conf (nft: $(first "$said")), so the VPN's devices are not limited and the masquerade line was not run; it is tried again in 30 seconds, or run: ` + restart + `"
		exit 1
	fi
	look
	if [ "$chains" -ne 3 ]; then
		note failed:verify "the VPN's rules were cleared and the chains that limit the VPN's devices were not all back after CelikPanel's PreUp line of $conf ran, so the masquerade line was not run; it is tried again in 30 seconds, or run: ` + restart + `"
		exit 1
	fi
fi
if [ "$want_masquerade" = yes ]; then
	if ! said=$(run_masquerade 2>&1); then
		note failed:masquerade "nft did not take CelikPanel's PostUp masquerade line from $conf (nft: $(first "$said")), so the VPN's devices do not reach the internet; it is tried again in 30 seconds, or run: ` + restart + `"
		exit 1
	fi
	look
	if [ "$masquerade" != yes ]; then
		note failed:masquerade "CelikPanel's PostUp masquerade line of $conf ran but its rule is not loaded, so the VPN's devices do not reach the internet; it is tried again in 30 seconds, or run: ` + restart + `"
		exit 1
	fi
	owe ""
fi
ours=0
[ "$filter_held" = yes ] && ours=$((ours + 1))
[ "$masquerade_held" = yes ] && ours=$((ours + 1))
extra=""
[ "$others" -gt "$ours" ] && extra="; $((others - ours)) other PreUp or PostUp line(s) of $conf are not CelikPanel's and were not run (restarting the VPN runs them)"
did reloaded "the VPN's rules were cleared (the server's firewall rules were reloaded or flushed?); CelikPanel's lines of $conf put them back${why:+; $why}$extra"
exit 0
`
	return sealVPNGuard("#!/bin/sh\n", body)
}

// vpnGuardMasqueradeRule is the masquerade line's rule as nft lists it in
// the postrouting chain (vpnPostroutingOurs reads the same).
func vpnGuardMasqueradeRule(wan string) string {
	return fmt.Sprintf(`ip saddr %s oifname "%s" masquerade comment "%s"`, wgSubnet, wan, wgNFTMarker)
}

func renderVPNGuardService() string {
	return sealVPNGuard("", `# CelikPanel: puts the VPN's rules back after the server's firewall rules were cleared (docs/VPN.md).
# It works without CelikPanel. Turning it off: systemctl disable --now `+vpnGuardTimer+`
[Unit]
Description=CelikPanel: keeps the VPN's rules loaded

[Service]
Type=oneshot
TimeoutStartSec=60s
ExecStart=/bin/sh `+vpnGuardScriptPath+`
SyslogLevel=notice
LogLevelMax=notice
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
`)
}

func renderVPNGuardTimer() string {
	return sealVPNGuard("", `# CelikPanel: puts the VPN's rules back after the server's firewall rules were cleared (docs/VPN.md).
[Unit]
Description=CelikPanel: keeps the VPN's rules loaded

[Timer]
OnBootSec=20s
OnUnitActiveSec=30s
AccuracySec=5s

[Install]
WantedBy=timers.target
`)
}

// sealVPNGuard puts the digest line after an optional first line.
func sealVPNGuard(first, body string) string {
	sum := sha256.Sum256([]byte(body))
	return first + vpnGuardHeader + hex.EncodeToString(sum[:]) + "\n" + body
}

// vpnGuardIntact: the file is CelikPanel's text, unchanged.
func vpnGuardIntact(content []byte) bool {
	text := string(content)
	if strings.HasPrefix(text, "#!") {
		_, rest, ok := strings.Cut(text, "\n")
		if !ok {
			return false
		}
		text = rest
	}
	first, body, ok := strings.Cut(text, "\n")
	if !ok || !strings.HasPrefix(first, vpnGuardHeader) {
		return false
	}
	sum := sha256.Sum256([]byte(body))
	return strings.TrimPrefix(first, vpnGuardHeader) == hex.EncodeToString(sum[:])
}

// vpnGuardWAN is the masquerade interface the guard's copies are rendered
// for: the configuration carries CelikPanel's marker and its [Interface]
// section holds the current filter line (preferred: the line that limits)
// or the masquerade line exactly as CelikPanel renders them for some
// interface. ok is false for an owner's own WireGuard and for a
// configuration that holds neither line exactly: no guard there.
func vpnGuardWAN(config []byte) (string, bool) {
	if !vpnConfigCarriesOurMarker(config) {
		return "", false
	}
	if wan, ok := vpnConfigFilterWANAt(config, vpnForwardFilterVersion); ok {
		return wan, true
	}
	section := string(config)
	if index := strings.Index(section, "[Peer]"); index >= 0 {
		section = section[:index]
	}
	for _, line := range strings.Split(section, "\n") {
		if wan, ok := vpnWANOfPostUp(line); ok {
			return wan, true
		}
	}
	return "", false
}

type vpnGuardFile struct {
	path  string
	text  string
	mode  os.FileMode
	units bool
}

func vpnGuardFiles(wan string) []vpnGuardFile {
	return []vpnGuardFile{
		{vpnGuardScriptPath, renderVPNGuardScript(wan), 0o755, false},
		{vpnGuardServicePath, renderVPNGuardService(), 0o644, true},
		{vpnGuardTimerPath, renderVPNGuardTimer(), 0o644, true},
	}
}

// vpnGuardRecord is the Agent's record of the guard on this server: Placing
// from just before its first file is written until its timer was enabled,
// then EnabledOnce. After EnabledOnce a guard file the owner removed is not
// made again and a timer the owner disabled stays disabled.
type vpnGuardRecord struct {
	Version     int    `json:"version"`
	Placing     bool   `json:"placing,omitempty"`
	EnabledOnce bool   `json:"enabled_once"`
	At          string `json:"at,omitempty"`
}

// vpnGuardHost is what putting the guard in place and reading it do on the
// host (replaceable in tests).
type vpnGuardHost struct {
	readConfig func() ([]byte, error)
	systemctl  func(ctx context.Context, args ...string) ([]byte, error)
	// writeFile publishes a guard file root:root with exactly mode.
	writeFile func(path string, content []byte, mode os.FileMode) error
	// rootOwned: the file is root's (root:root), as the guard's files and its
	// state file must be.
	rootOwned func(os.FileInfo) bool
	now       func() time.Time
}

func vpnGuardLiveHost() vpnGuardHost {
	return vpnGuardHost{
		readConfig: readSecureVPNConfig,
		systemctl: func(ctx context.Context, args ...string) ([]byte, error) {
			systemctl, err := serviceMutationSystemctlResolver()
			if err != nil {
				return nil, err
			}
			return serviceMutationCommand(ctx, systemctl, args...).CombinedOutput()
		},
		writeFile: func(path string, content []byte, mode os.FileMode) error {
			return secureWriteConfigExactMode(path, content, mode, &secureConfigOwner{uid: 0, gid: 0})
		},
		rootOwned: func(info os.FileInfo) bool {
			uid, gid, ok := fileOwnerIDs(info)
			return ok && uid == 0 && gid == 0
		},
		now: time.Now,
	}
}

func loadVPNGuardRecord() (vpnGuardRecord, bool, error) {
	data, err := os.ReadFile(vpnGuardRecordPath)
	if errors.Is(err, os.ErrNotExist) {
		return vpnGuardRecord{}, false, nil
	}
	if err != nil {
		return vpnGuardRecord{}, false, fmt.Errorf("the record %s could not be read: %w", vpnGuardRecordPath, err)
	}
	var record vpnGuardRecord
	if len(data) > 4096 || json.Unmarshal(data, &record) != nil || record.Version != 1 || record.Placing == record.EnabledOnce {
		return vpnGuardRecord{}, false, fmt.Errorf("the record %s is not a record CelikPanel wrote", vpnGuardRecordPath)
	}
	return record, true, nil
}

func saveVPNGuardRecord(record vpnGuardRecord) error {
	record.Version = 1
	data, err := json.Marshal(record)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(vpnGuardRecordPath), 0o700)
	}
	if err == nil {
		err = writePrivateFileAtomic(vpnGuardRecordPath, data, ".vpn-guard-*")
	}
	if err != nil {
		return fmt.Errorf("the record %s could not be written: %w", vpnGuardRecordPath, err)
	}
	return nil
}

// What a guard file on the host is.
type vpnGuardFileKind int

const (
	vpnGuardFileAbsent vpnGuardFileKind = iota
	// vpnGuardFileSame: CelikPanel's current text.
	vpnGuardFileSame
	// vpnGuardFileEarlier: CelikPanel's text, unchanged, of another
	// rendering (another masquerade interface, an earlier build).
	vpnGuardFileEarlier
	// vpnGuardFileChanged: changed on the server (kept and named).
	vpnGuardFileChanged
	// vpnGuardFileMasked: the timer masked by the owner (a link to
	// /dev/null).
	vpnGuardFileMasked
	vpnGuardFileUnreadable
)

func inspectVPNGuardFile(path string) (vpnGuardFileKind, os.FileInfo, []byte) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return vpnGuardFileAbsent, nil, nil
	case err != nil:
		return vpnGuardFileUnreadable, nil, nil
	case info.Mode()&os.ModeSymlink != 0:
		if target, err := os.Readlink(path); err == nil && target == "/dev/null" {
			return vpnGuardFileMasked, info, nil
		}
		return vpnGuardFileChanged, info, nil
	case !info.Mode().IsRegular():
		return vpnGuardFileChanged, info, nil
	}
	content, err := os.ReadFile(path)
	switch {
	case err != nil:
		return vpnGuardFileUnreadable, info, nil
	case !vpnGuardIntact(content):
		return vpnGuardFileChanged, info, content
	}
	return vpnGuardFileEarlier, info, content
}

// ensureVPNRulesGuard puts the guard in place where the VPN configuration
// holds one of CelikPanel's lines, and answers its state (one of
// transport.VPNRulesGuardStates; "" where it does not concern the guard or
// the configuration could not be read) with a sentence for the log when
// something is the owner's or could not be done. It restarts nothing: the
// files are written, systemd reads them again, and the timer is enabled and
// started only while the record says "placing" (the first placement, or one
// that did not finish).
func ensureVPNRulesGuard(ctx context.Context, host vpnGuardHost) (string, string) {
	config, err := host.readConfig()
	if err != nil {
		return "", ""
	}
	wan, ok := vpnGuardWAN(config)
	if !ok {
		return "", ""
	}
	finish := func(notes []string) (string, string) {
		state := vpnGuardObserved(ctx, host, wan)
		if state == transport.VPNRulesGuardOff {
			notes = append(notes, vpnGuardTimer+" is not running or not enabled on this server; it stays as it was found")
		}
		note := strings.Join(notes, "; ")
		if note != "" {
			log.Printf("vpn rules guard: %s", note)
		}
		return state, note
	}
	record, recorded, err := loadVPNGuardRecord()
	if err != nil {
		// Unknown whether the owner turned it off: nothing is written.
		return finish([]string{err.Error() + "; nothing was written for the VPN rules guard"})
	}
	files := vpnGuardFiles(wan)
	kinds := make([]vpnGuardFileKind, len(files))
	infos := make([]os.FileInfo, len(files))
	anyPresent, masked := false, false
	for index, file := range files {
		kind, info, content := inspectVPNGuardFile(file.path)
		if kind == vpnGuardFileEarlier && bytes.Equal(content, []byte(file.text)) {
			kind = vpnGuardFileSame
		}
		kinds[index], infos[index] = kind, info
		anyPresent = anyPresent || kind != vpnGuardFileAbsent
		masked = masked || kind == vpnGuardFileMasked
	}
	if !recorded {
		if anyPresent {
			// The record was lost (or the files came from elsewhere): nothing
			// is written or enabled, and a removed file is not made again.
			return finish([]string{"the record " + vpnGuardRecordPath + " is missing while some of the guard's files are on this server, so nothing was written or turned on for the VPN rules guard"})
		}
		// A fresh placement: the record says "placing" before the first file.
		record = vpnGuardRecord{Placing: true, At: host.now().UTC().Format(time.RFC3339)}
		if err := saveVPNGuardRecord(record); err != nil {
			return finish([]string{err.Error() + "; nothing was written for the VPN rules guard"})
		}
	}
	var notes []string
	unitsWritten := false
	for index, file := range files {
		write := false
		switch kinds[index] {
		case vpnGuardFileSame:
			if !host.rootOwned(infos[index]) || infos[index].Mode().Perm() != file.mode {
				// CelikPanel's own text with another owner or mode: put back
				// root:root with its exact mode (not an owner's change of
				// content).
				notes = append(notes, fmt.Sprintf("%s had mode %04o or an owner other than root; it was written again as root's with mode %04o", file.path, infos[index].Mode().Perm(), file.mode))
				write = true
			}
		case vpnGuardFileEarlier:
			write = true
		case vpnGuardFileChanged:
			notes = append(notes, file.path+" was changed on this server and is kept as it is")
		case vpnGuardFileMasked:
			notes = append(notes, file.path+" is masked on this server and is kept so")
		case vpnGuardFileUnreadable:
			notes = append(notes, file.path+" could not be read")
		case vpnGuardFileAbsent:
			if record.Placing {
				write = true
			} else {
				notes = append(notes, file.path+" was removed on this server after CelikPanel put the guard in place; it is not made again")
			}
		}
		if !write {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(file.path), 0o755); err != nil {
			notes = append(notes, file.path+" could not be written: "+err.Error())
			continue
		}
		if err := host.writeFile(file.path, []byte(file.text), file.mode); err != nil {
			notes = append(notes, file.path+" could not be written: "+err.Error())
			continue
		}
		unitsWritten = unitsWritten || file.units
	}
	if record.Placing || unitsWritten {
		if out, err := host.systemctl(ctx, "daemon-reload"); err != nil {
			notes = append(notes, "systemctl daemon-reload: "+strings.TrimSpace(string(out)))
		}
	}
	if record.Placing && !masked {
		// Only after the timer was enabled is "enabled once" saved; a failure
		// keeps "placing", and the next run of the step tries again.
		if out, err := host.systemctl(ctx, "enable", "--now", vpnGuardTimer); err != nil {
			notes = append(notes, "the VPN rules guard's timer could not be turned on ("+strings.TrimSpace(string(out))+"); CelikPanel tries again at its next start, or the administrator runs: systemctl enable --now "+vpnGuardTimer)
		} else if err := saveVPNGuardRecord(vpnGuardRecord{EnabledOnce: true, At: host.now().UTC().Format(time.RFC3339)}); err != nil {
			notes = append(notes, err.Error())
		}
	}
	return finish(notes)
}

// setupVPNPlaceGuard is how SetupVPN puts the guard in place once the VPN
// is up (a variable only so a test sees the call and no test writes the
// server's own folders).
var setupVPNPlaceGuard = func(ctx context.Context) {
	ensureVPNRulesGuard(ctx, vpnGuardLiveHost())
}

// vpnGuardObserved reads the guard's state for the masquerade interface
// wan (read only): its files and record, whether its timer runs now, and
// its own last finding. The finding decides only while the timer runs
// ("systemctl is-active" answering "active"), enabled or not: a timer that
// does not run puts nothing back, so with the files in place, unchanged and
// not masked, and the record saying "enabled once", it is off (disabled,
// stopped, or both); it is not started or enabled because of that.
func vpnGuardObserved(ctx context.Context, host vpnGuardHost, wan string) string {
	record, recorded, recordErr := loadVPNGuardRecord()
	present, changed, masked := 0, false, false
	for _, file := range vpnGuardFiles(wan) {
		switch kind, _, _ := inspectVPNGuardFile(file.path); kind {
		case vpnGuardFileAbsent:
		case vpnGuardFileMasked:
			present++
			masked = true
		case vpnGuardFileEarlier:
			present++
		default:
			present++
			changed = true
		}
	}
	running := false
	if present == 3 && !masked {
		out, _ := host.systemctl(ctx, "is-active", vpnGuardTimer)
		running = strings.TrimSpace(firstLine(string(out))) == "active"
	}
	switch {
	case changed:
		return transport.VPNRulesGuardChanged
	case running:
		return vpnGuardFindingState(host)
	case recordErr != nil || !recorded:
		if present == 0 && recordErr == nil {
			return transport.VPNRulesGuardNotPlaced
		}
		return transport.VPNRulesGuardRecordLost
	case masked:
		return transport.VPNRulesGuardOff
	case record.Placing:
		return transport.VPNRulesGuardPlacing
	case present < 3:
		return transport.VPNRulesGuardRemoved
	}
	return transport.VPNRulesGuardOff
}

// vpnGuardFindingKeys are every finding the guard's script writes into its
// state file, and what each says of the guard (on: nothing failed).
func vpnGuardFindingKeys() map[string]string {
	keys := map[string]string{
		"noconfig": transport.VPNRulesGuardOn, "down": transport.VPNRulesGuardOn,
		"loaded": transport.VPNRulesGuardOn, "reloaded": transport.VPNRulesGuardOn,
		"unreadable:file": transport.VPNRulesGuardCouldNot, "unreadable:nft": transport.VPNRulesGuardCouldNot,
		"no_nft": transport.VPNRulesGuardCouldNot, "failed:filter": transport.VPNRulesGuardCouldNot,
		"failed:verify": transport.VPNRulesGuardCouldNot, "failed:masquerade": transport.VPNRulesGuardCouldNot,
	}
	// left:<the limit: p part, f its line> then <the masquerade: n not
	// without the limit, r not cleared, m its line>.
	for _, limit := range []string{"", "p", "f"} {
		for _, masquerade := range []string{"", "n", "r", "m"} {
			if limit+masquerade != "" {
				keys["left:"+limit+masquerade] = transport.VPNRulesGuardLeft
			}
		}
	}
	return keys
}

// vpnGuardFindingState reads the guard's own last finding: the first line
// of its state file in /run, root's and written by no one else, compared
// only against the fixed keys; no file yet (the guard has not looked since
// the server started or since it was turned on) is not a failure; anything
// else, or a file that cannot be read, is "could not". The value is never
// shown or logged.
func vpnGuardFindingState(host vpnGuardHost) string {
	info, err := os.Lstat(vpnGuardStatePath)
	if errors.Is(err, os.ErrNotExist) {
		return transport.VPNRulesGuardOn
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 || info.Mode().Perm()&0o022 != 0 || !host.rootOwned(info) {
		return transport.VPNRulesGuardCouldNot
	}
	data, err := os.ReadFile(vpnGuardStatePath)
	if err != nil {
		return transport.VPNRulesGuardCouldNot
	}
	key, _, _ := strings.Cut(string(data), "\n")
	if state, ok := vpnGuardFindingKeys()[key]; ok {
		return state
	}
	return transport.VPNRulesGuardCouldNot
}

// observeVPNRulesGuard is Agent.VPNRulesGuardV1's read for a configuration
// CelikPanel's guard concerns; "" for any other.
func observeVPNRulesGuard(config []byte, host vpnGuardHost) string {
	wan, ok := vpnGuardWAN(config)
	if !ok {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return vpnGuardObserved(ctx, host, wan)
}

// VPNRulesGuardV1 reads the VPN rules guard's state (alpha.165), only where
// it is shown: the Panel's read of the VPN that finds the rules not loaded.
// Nothing is changed.
func (a *Agent) VPNRulesGuardV1(_ *transport.Empty, response *transport.VPNRulesGuardResponse) error {
	*response = transport.VPNRulesGuardResponse{}
	config, err := readSecureVPNConfig()
	if err != nil {
		return nil
	}
	response.State = observeVPNRulesGuard(config, vpnGuardLiveHost())
	return nil
}

// vpnGuardRemovalFiles are what the VPN's removal (the WireGuard
// component) takes along: the guard's files while they are CelikPanel's
// unchanged text, its state in /run and the Agent's record of it.
func vpnGuardRemovalFiles() []ownedRemovalFile {
	return []ownedRemovalFile{
		{path: vpnGuardTimerPath, owned: vpnGuardIntact, unit: vpnGuardTimer},
		{path: vpnGuardServicePath, owned: vpnGuardIntact, unit: vpnGuardUnit},
		{path: vpnGuardScriptPath, owned: vpnGuardIntact},
		{path: vpnGuardStatePath},
		{path: vpnGuardRecordPath},
	}
}
