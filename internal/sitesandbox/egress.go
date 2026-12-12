package sitesandbox

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// The SMTP egress block: what a program or task in the sandbox may do with
// the mail ports (the owner's decision of 2 December 2026).
//
//   - Port 25 is refused on every address, loopback included (Postfix
//     relayed from 127.0.0.1 without a password before alpha.125's
//     permit_mynetworks change, and port 25 is where mail is handed on
//     without a login).
//   - Ports 465 and 587 at this server's own addresses are refused, with one
//     exception (S4 R2b, 22 Nov 2026; narrowed in its fix round): this
//     server's own submission services. Traffic to an address configured on
//     one of this server's interfaces leaves through the loopback interface,
//     so `oifname "lo"` covers 127.0.0.1, ::1 and the server's configured
//     public addresses, IPv4 and IPv6 alike, and a task that connects to the
//     server's host name reaches the name its certificate carries. A public
//     address that is not on an interface (a cloud address the provider maps
//     one-to-one onto a private one) and a host that routes local traffic
//     through a VRF are not covered: there a site reaches this server's 465
//     and 587 the way any internet client does, with or without the
//     exception, except that its connection comes back through the
//     provider's one-to-one NAT with THIS SERVER'S OWN public address as its
//     source, so a mail service or firewall that trusts the server's own
//     address (mynetworks, an allow-list) trusts sites too on 465 and 587
//     there (the owner does not list that address as trusted); port 25 stays
//     refused. The rendered file's "sites stay refused there" holds only for
//     the addresses configured on an interface. The Agent writes the exception ONLY while the
//     listeners on 465 and 587 are CelikPanel's own unchanged submission
//     entries that take nothing but SASL-authenticated clients
//     (smtpd_client_restrictions=permit_sasl_authenticated,reject,
//     mail_submission_rpc.go; cmd/agent/site_tasks_mail.go checks it); with
//     an owner's own entry or another program there, the file has no
//     exception and the screens say that CelikPanel opened nothing there for
//     sites. A port a container publishes on this server is not refused at
//     the bridge's or the server's public address: the runtime's own output
//     NAT (priority -100) sends the connection to the container through the
//     bridge before this table's filter sees it, so only what the runtime
//     does not rewrite (with Docker's default proxy, 127.0.0.1 and ::1
//     through "lo") is refused; the container's own login keeps it
//     (docs/SITE-SANDBOX.md section 3).
//   - Ports 465 and 587 at every other server are allowed (new on 2 December
//     2026; before, they were refused). This is what lets a site (a WordPress
//     SMTP plugin, a task) send through an outside mail provider, signing in
//     with an account of its own there. This server's own mail service still
//     takes no mail from a site without a mailbox's login. Another server
//     that accepts mail from this server's address WITHOUT a login on 465 or
//     587 (a mail container on this machine reached over its bridge, a relay
//     on the local network, a provider that authorises by address) lets
//     sites send through it; its owner gives such a relay a login
//     requirement. The rule names no outside address, so nothing has to be
//     kept current.
//
// The rule is written so that the two forms differ by one line, the accept
// of this server's own 465 and 587, which an owner deletes by hand to close
// them again; the refusals are counted in smtp_rejects.
//
// It is a separate nftables table (inet celikpanel_egress), never the
// firewall's own inet celikpanel_fw: the firewall policy (V2) is input-only
// and refuses anything else. The table holds one set of cgroups; every
// sandboxed unit's helper (helper.go, ExecStartPre=+, as root, outside the
// sandbox) loads the table and adds the unit's cgroup before it starts, and
// removes it after it stops. If nft fails, the unit does not start (fail
// closed). The table, its guard timer, the helper and the units are native
// files and keep working without CelikPanel (D-022).
//
// Not covered, and the screen says so: other mail ports (2525), mail sent
// over HTTP APIs, and the program's own outbound traffic in general.

const (
	// EgressDir holds the egress table and its guard script.
	EgressDir = "/usr/lib/celikpanel-sandbox"
	// EgressFile is the table definition every unit loads.
	EgressFile = EgressDir + "/egress.nft"
	// EgressGuardScript re-loads the table and re-adds running units.
	EgressGuardScript = EgressDir + "/egress-guard.sh"
	// EgressGuardUnit and EgressGuardTimer run the guard every 30 seconds.
	EgressGuardUnit  = "celikpanel-egress-guard.service"
	EgressGuardTimer = "celikpanel-egress-guard.timer"
	// EgressTable, EgressSet, EgressCounter name the nftables objects.
	EgressTable   = "celikpanel_egress"
	EgressSet     = "smtp_blocked"
	EgressCounter = "smtp_rejects"
	// NFT is the nft program (on Arch /usr/sbin is /usr/bin).
	NFT = "/usr/sbin/nft"
)

// RelayPorts are the mail ports the block refuses on every address.
var RelayPorts = []int{25}

// SubmissionPorts are the mail ports the block refuses only at this server's
// own addresses (traffic that leaves through "lo"), and not there either when
// the exception is written: this server's own submission services, which
// take only clients that log in with a mailbox's password (S4 R2b). At every
// other server they are allowed.
var SubmissionPorts = []int{465, 587}

// EgressSubmissionAccept is the exception's one line (as the file has it):
// this server's own 465 and 587 accepted for everyone. Deleting it closes
// them to members again.
func EgressSubmissionAccept() string {
	return `oifname "lo" tcp dport ` + nftPorts(SubmissionPorts) + ` accept`
}

// nftPorts renders ports as nft's port match: one port alone, several as an
// anonymous set.
func nftPorts(ports []int) string {
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.Itoa(p)
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// EgressRuleset is the text of EgressFile without the submission exception
// (without CelikPanel's header): port 25 refused everywhere, 465 and 587
// refused at this server's own addresses, for members.
func EgressRuleset() string { return EgressRulesetWith(false) }

// EgressRulesetWith is the text of EgressFile; submission adds the accept
// rule for this server's own submission services (see above). Loading it
// again is harmless and atomic: the table, set, counter and chains are
// declared (an existing one is kept with its elements and its count), the
// two chains are flushed and their rules added in the same transaction.
// Running units therefore stay in the set across every reload, and the
// exception comes or goes at once.
func EgressRulesetWith(submission bool) string {
	reject := ` socket cgroupv2 level 2 @` + EgressSet + ` counter name "` + EgressCounter + `" reject with tcp reset`
	mailSentence := `# They cannot connect to port 25 on any address, 127.0.0.1 included, nor to ports 465
# and 587 at this server's own addresses (traffic to a local address leaves through "lo"),
# so sites cannot send mail through this server: CelikPanel opens those to them only while
# they are its own submission services that take a mailbox's name and password, and when it
# last checked they were not. They can reach ports 465 and 587 of every other server, where
# they sign in with an account of their own at that mail provider. Another program of yours
# on 465 or 587 here needs nothing: sites stay refused there.`
	mailSentenceTR := `# CelikPanel site korumasi: korumadaki programlar 25 numarali porta hicbir adrese
# (127.0.0.1 dahil) baglanamaz; 465 ve 587'ye bu sunucunun kendi adreslerinde baglanamaz,
# baska her sunucuda (o posta saglayicisindaki kendi hesaplariyla) baglanabilir.`
	acceptRule := ""
	if submission {
		mailSentence = `# They cannot connect to port 25 on any address, 127.0.0.1 included. They can reach
# ports 465 and 587 of every other server, where they sign in with an account of their own
# at that mail provider, and at this server's own addresses (traffic to a local address
# leaves through "lo") its own submission services, which take only a mailbox's name and
# password. CelikPanel decided this when it last checked those services (at the panel's
# start and after its mail sending step); it stays so until the panel's next start, and for good
# without the panel. If you put another program on 465 or 587 here, delete the line
# '` + EgressSubmissionAccept() + `' below and run: nft -f ` + EgressFile
		mailSentenceTR = `# CelikPanel site korumasi: korumadaki programlar 25 numarali porta hicbir adrese
# (127.0.0.1 dahil) baglanamaz; 465 ve 587'ye baska her sunucuda (o posta saglayicisindaki
# kendi hesaplariyla) ve bu sunucunun kendi posta hizmetine (posta kutusu parolasiyla)
# baglanabilir.`
		acceptRule = "\t\t" + EgressSubmissionAccept() + "\n"
	}
	return `# CelikPanel site sandbox: SMTP egress block (docs/SITE-SANDBOX.md).
# Members of @smtp_blocked are the cgroups of sandboxed programs (celiksvc-*,
# celiksvcinst-*, celikrt-*, celikrtbuild-*, celikapp-*, celikappinst-*, celikgit-*), of
# sites' own PHP services (celikphp-*) and the panel's steps for a site (celiktool-*), of
# sites' scheduled tasks (celikcron-*), and of the database tool's instances where they
# have a network (celikpanel-dbmanager@*).
` + mailSentence + `
# Nothing outside reaches a port they opened on another address than loopback. Each unit
# adds its own cgroup before it starts and removes it after it stops (a task's cgroup stays
# while processes it left run in it); celikpanel-egress-guard.timer loads this file again
# and re-adds running units every 30 seconds.
# It works without CelikPanel. Removing it: nft delete table inet celikpanel_egress
#
` + mailSentenceTR + `
table inet ` + EgressTable + ` {
	set ` + EgressSet + ` {
		typeof socket cgroupv2 level 2
	}
	counter ` + EgressCounter + ` {
	}
	chain output {
		type filter hook output priority filter; policy accept;
	}
	chain input {
		type filter hook input priority filter; policy accept;
	}
}
flush chain inet ` + EgressTable + ` output
flush chain inet ` + EgressTable + ` input
table inet ` + EgressTable + ` {
	chain output {
		meta l4proto tcp tcp dport ` + nftPorts(RelayPorts) + reject + `
` + acceptRule + `		oifname "lo" meta l4proto tcp tcp dport ` + nftPorts(SubmissionPorts) + reject + `
	}
	chain input {
		iifname != "lo" tcp flags & (fin | syn | rst | ack) == syn socket cgroupv2 level 2 @` + EgressSet + ` drop
	}
}
`
}

// EgressGuardScriptText is the guard's shell text (run by EgressGuardUnit
// with /bin/sh, so the header CelikPanel puts on line one is a comment). It
// loads the table only when it is missing or its rule is gone (someone ran
// "nft flush ruleset" or restarted nftables.service), then adds the cgroup
// of every running sandboxed unit whose helper loads the block (its
// ExecStartPre runs the helper's egress-add) again. A unit whose cgroup is not
// /system.slice/<unit> or /celiksite_<site id>.slice/<unit> (its site's slice,
// S4 R2a) is named in the journal and left out. Each release writes the
// guard in its own text at its first sandboxed write (ensureSandboxEgress).
// A finished install step that stays "active (exited)" has no cgroup and is skipped
// (alpha.127 lab: after a Node.js "Install packages and build" the guard
// failed every 30 seconds on celikappinst-N, "runs in , not ...").
//
// It also takes sites' scheduled tasks (celikcron-* units, their own helper
// path TaskHelperPath) and every task cgroup in a site's slice that still
// holds a process (S4 R2a third fix round wrote those parts into alpha.148's
// and alpha.149's guard already).
//
// R3a fix round: a site's own PHP service and its tool steps call their own
// helper copy, SiteHelperPath (L-B2), so the guard takes a unit whose
// ExecStartPre names that copy too.
//
// alpha.150 (S4 R2b): every reading that decides "not in use, leave it out"
// fails towards "in use, keep it blocked": a unit whose ExecStartPre cannot
// be read is added as if its helper loaded the block, and a task cgroup whose
// cgroup.procs cannot be read is added as if a process ran there (an empty
// one is not). A list of units or a place that cannot be read is said in the
// journal and fails the run, so it is seen; nothing already in the set is
// ever taken out by the guard. A return to alpha.149 writes that release's
// guard back (it differs only in those readings).
//
// Part D of the database tool's join (11 December 2026): the guard also lists
// the tool's running instances, celikpanel-dbmanager@<subscription>.service
// (one to sixteen digits, nothing else), and re-adds each whose helper loads
// the block, only from exactly /celikpanel_dbmanager.slice/<unit>; an
// instance found anywhere else is named and left out, as a site's unit is.
// The three parts are guardToolList, guardToolName and guardToolPlace; the
// text without them is the R3a fix round's, byte for byte
// (TestTheGuardIsTheNextReleasesByteForByte).
func EgressGuardScriptText() string {
	return `# CelikPanel site sandbox: SMTP egress guard (docs/SITE-SANDBOX.md).
# Run by ` + EgressGuardUnit + ` every 30 seconds; works without CelikPanel.
set -u
nft=` + NFT + `
if ! "$nft" list chain inet ` + EgressTable + ` output 2>/dev/null | grep -q '@` + EgressSet + `'; then
	echo "celikpanel-egress: the SMTP block was missing; loading ` + EgressFile + ` again"
	"$nft" -f ` + EgressFile + ` || { echo "celikpanel-egress: nft could not load the SMTP block"; exit 1; }
fi
status=0
# A list that cannot be read is said and fails the run; what is in the set stays.
if ! listed=$(systemctl list-units --type=service --state=active,activating,reloading --plain --no-legend --no-pager 'celiksvc-*.service' 'celiksvcinst-*.service' 'celikrt-*.service' 'celikrtbuild-*.service' 'celikapp-*.service' 'celikappinst-*.service' 'celikgit-*.service' 'celikphp-*.service' 'celiktool-*.service' 'celikcron-*.service'` + guardToolList + `); then
	echo "celikpanel-egress: the running sandboxed units could not be listed; those already in the SMTP block stay in it"
	status=1
fi
for unit in $(printf '%s\n' "$listed" | awk '{print $1}'); do
	case "$unit" in
		celiksvc-[0-9]*.service|celiksvcinst-[0-9]*.service|celikrt-[0-9]*.service|celikrtbuild-[0-9]*.service|celikapp-[0-9]*.service|celikappinst-[0-9]*.service|celikgit-[0-9]*.service|celikphp-[0-9]*.service|celiktool-[0-9]*.service|celikcron-[0-9]*-[0-9]*.service) ;;
` + guardToolName + `		*) continue ;;
	esac
	# Whether its helper loads the block: a reading that fails counts as yes.
	if pre=$(systemctl show -P ExecStartPre "$unit"); then
		printf '%s\n' "$pre" | grep -q -F -e 'argv[]=` + HelperPath + ` egress-add ' -e 'argv[]=` + TaskHelperPath + ` egress-add ' -e 'argv[]=` + SiteHelperPath + ` egress-add ' || continue
	fi
	if ! cgroup=$(systemctl show -P ControlGroup "$unit"); then
		echo "celikpanel-egress: where $unit runs could not be read; it is added at the next run"
		status=1
		continue
	fi
	# A finished install step (RemainAfterExit, "active (exited)") has no
	# cgroup any more: nothing runs there, so there is nothing to block.
	[ -n "$cgroup" ] || continue
` + guardToolPlace + `	# The system slice, or the site's own slice celiksite_<site id>.slice
	# (docs/SITE-SANDBOX.md section 8): both are depth two, as the set matches.
	allowed=no
	case "$cgroup" in
		"/system.slice/$unit") allowed=yes ;;
		/celiksite_*.slice/"$unit")
			site=${cgroup#/celiksite_}
			site=${site%%.slice/*}
			case "$site" in
				''|0*|*[!0-9]*) ;;
				*) [ "$cgroup" = "/celiksite_$site.slice/$unit" ] && allowed=yes ;;
			esac
			;;
	esac
	if [ "$allowed" != yes ]; then
		echo "celikpanel-egress: $unit runs in $cgroup, not /system.slice/$unit or its site's slice; it is not blocked"
		status=1
		continue
	fi
	"$nft" add element inet ` + EgressTable + ` ` + EgressSet + ` "{ \"${cgroup#/}\" }" || { echo "celikpanel-egress: $unit could not be added"; status=1; }
done
# A site's task whose run ended can leave processes running in its cgroup
# (KillMode=process, as under cron); the unit is inactive then, so the loop
# above does not see it. Every task cgroup in a site's slice that still holds
# a process is added too, by its path alone: celikcron-<site>-<n>.service in
# celiksite_<site>.slice can only be a task's, also after its unit file was
# removed (systemd then shows no ExecStartPre for it).
for dir in /sys/fs/cgroup/celiksite_*.slice/celikcron-*-*.service; do
	[ -d "$dir" ] || continue
	# Its processes; a list that cannot be read counts as "one runs there"
	# (unless the cgroup has gone meanwhile), an empty one as none.
	if ! procs=$(cat "$dir/cgroup.procs" 2>/dev/null); then
		[ -d "$dir" ] || continue
		procs=unreadable
	fi
	[ -n "$procs" ] || continue
	unit=${dir##*/}
	slice=${dir%/*}
	slice=${slice##*/}
	site=${slice#celiksite_}
	site=${site%.slice}
	case "$site" in
		''|0*|*[!0-9]*) continue ;;
	esac
	case "$unit" in
		celikcron-"$site"-[0-9]*.service) ;;
		*) continue ;;
	esac
	case "${unit#celikcron-$site-}" in
		*[!0-9]*.service|0*) continue ;;
	esac
	"$nft" add element inet ` + EgressTable + ` ` + EgressSet + ` "{ \"$slice/$unit\" }" || { echo "celikpanel-egress: the processes $unit left could not be added"; status=1; }
done
exit $status
`
}

// The guard's three parts for the database tool's instances (part D, 11
// December 2026). guardToolList adds their pattern to the listed units;
// guardToolName takes only celikpanel-dbmanager@<N>.service with N one to
// sixteen digits without a leading zero (DBManagerInstanceName);
// guardToolPlace re-adds such an instance only from exactly
// /celikpanel_dbmanager.slice/<unit> (depth two, where the set matches) and
// names it in the journal anywhere else. The tool's instances never reach the
// sites' place check below it, and no site unit reaches this one. The element
// is quoted as every other element: nft reads a quoted string with "@" in it
// as a cgroup path (the "@" names a set only outside quotes).
const (
	guardToolList = ` 'celikpanel-dbmanager@*.service'`
	guardToolName = `		celikpanel-dbmanager@[1-9]*.service)
			# The database tool's instance (docs/DBMANAGER-JOIN-DESIGN.md section D):
			# its subscription's number, one to sixteen digits, and nothing else.
			sub=${unit#celikpanel-dbmanager@}
			sub=${sub%.service}
			case "$sub" in
				''|*[!0-9]*) continue ;;
			esac
			[ "${#sub}" -le 16 ] || continue
			;;
`
	guardToolPlace = `	# The database tool's instance runs only in its own slice, depth two.
	case "$unit" in
		celikpanel-dbmanager@*)
			if [ "$cgroup" != "/` + DBManagerSlice + `/$unit" ]; then
				echo "celikpanel-egress: $unit runs in $cgroup, not /` + DBManagerSlice + `/$unit; it is not blocked"
				status=1
				continue
			fi
			"$nft" add element inet ` + EgressTable + ` ` + EgressSet + ` "{ \"${cgroup#/}\" }" || { echo "celikpanel-egress: $unit could not be added"; status=1; }
			continue
			;;
	esac
`
)

// EgressGuardServiceText is the guard's oneshot unit.
func EgressGuardServiceText() string {
	return `# CelikPanel site sandbox: keeps the SMTP egress block in place (docs/SITE-SANDBOX.md).
[Unit]
Description=CelikPanel site sandbox SMTP egress guard
After=network-pre.target

[Service]
Type=oneshot
ExecStart=/bin/sh ` + EgressGuardScript + `
LogLevelMax=notice
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
`
}

// EgressGuardTimerText runs the guard at boot and every 30 seconds.
func EgressGuardTimerText() string {
	return `# CelikPanel site sandbox: keeps the SMTP egress block in place (docs/SITE-SANDBOX.md).
[Unit]
Description=CelikPanel site sandbox SMTP egress guard

[Timer]
OnBootSec=20s
OnUnitActiveSec=30s
AccuracySec=5s

[Install]
WantedBy=timers.target
`
}

// cgroupElement is the set element of a unit: its cgroup path under the
// hierarchy root. "socket cgroupv2 level 2" compares the socket's ancestor
// at depth two, which is exactly /system.slice/<unit>.
func cgroupElement(unit string) string { return "system.slice/" + unit }

// CgroupElement is the set element of a unit, as the helper and the guard
// add it: '{ "system.slice/<unit>" }' in nft's syntax.
func CgroupElement(unit string) (string, error) {
	if !ValidUnitName(unit) {
		return "", errors.New("not a sandboxed unit name")
	}
	return `{ "` + cgroupElement(unit) + `" }`, nil
}

var setElementToken = regexp.MustCompile(`"([^"]*)"|\b([0-9]+)\b`)

// ParseSetElements reads `nft list set inet celikpanel_egress smtp_blocked`:
// the cgroup paths (nft prints a live cgroup as its path, a vanished one as
// its number). It returns nil when the output has no set.
func ParseSetElements(output string) []string {
	start := strings.Index(output, "elements = {")
	if start < 0 {
		if strings.Contains(output, "set "+EgressSet) {
			return []string{}
		}
		return nil
	}
	rest := output[start+len("elements = {"):]
	end := strings.Index(rest, "}")
	if end < 0 {
		return nil
	}
	out := []string{}
	for _, m := range setElementToken.FindAllStringSubmatch(rest[:end], -1) {
		if m[1] != "" {
			out = append(out, m[1])
		} else {
			out = append(out, m[2])
		}
	}
	return out
}

// InSet reports whether unit's cgroup in the system slice is among the
// elements.
func InSet(elements []string, unit string) bool {
	return InSetCgroup(elements, "/"+cgroupElement(unit))
}

// InSetCgroup reports whether a unit's cgroup (its ControlGroup=, with the
// leading "/") is among the elements (S4 R2a: the system slice or the site's
// slice).
func InSetCgroup(elements []string, cgroup string) bool {
	want := strings.TrimPrefix(cgroup, "/")
	if want == "" {
		return false
	}
	for _, e := range elements {
		if e == want || e == "/"+want {
			return true
		}
	}
	return false
}

var counterPackets = regexp.MustCompile(`packets ([0-9]+) bytes ([0-9]+)`)

// ParseCounter reads `nft list counter inet celikpanel_egress smtp_rejects`:
// the number of refused mail connection attempts since the table was made
// (-1: no counter in the output).
func ParseCounter(output string) int64 {
	m := counterPackets.FindStringSubmatch(output)
	if m == nil {
		return -1
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return -1
	}
	return n
}
