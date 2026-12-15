#!/bin/bash
# Site sandbox escape-test kit (README.md). Runs each probe under a unit
# rendered exactly as CelikPanel renders one and reports PASS when every
# escape attempt of the matrix (items 1-21 in docs/SITE-SANDBOX.md) fails.
#
#   ./run.sh build            build bin/render, bin/goprobe and
#                             bin/sandbox-helper (needs Go; run on the
#                             development machine)
#   sudo ./run.sh             the matrix, on a lab VM (root, systemd, nft)
#   sudo ./run.sh reboot-prepare / reboot-verify
#                             item 17 across a reboot
#
# Lab VMs only: it creates a test account, two test sites under
# /var/www/celikpanel/sites/sbx-{one,two}.test (D-053: a site's folder is
# named after its domain), a folder sbx_two_test in the account roots
# /var/www/celikpanel/access and a folder sbx-one-probe in the logins' folder
# /run/celikpanel-ftp (each root only when it was missing), units celikrt-99000{1,2,3}
# (and, with NODE_VERSION, celikapp-990004 and celikappinst-990004 and a
# decoy /opt/celikpanel/runtimes/node/0.0.1) and a throwaway network
# namespace, and removes all of them at the end.
# It never runs "nft flush ruleset" and never touches inet celikpanel_fw.
#
# Yalniz deneme sanal makinelerinde calistirin.
set -u
KIT=$(cd "$(dirname "$0")" && pwd)
BIN=$KIT/bin
USER_NAME=cpsbxprobe
SITES=/var/www/celikpanel/sites
HOME_DIR=$SITES/sbx-one.test
APP=$HOME_DIR/app
OTHER=$SITES/sbx-two.test/secret.txt
# The two other places a site's folder is reachable on the host
# (docs/SITE-SANDBOX.md §2.2): another account's own root under the hosting
# tree, and an additional login's closed-in folder, which the probe's own
# group opens on the host. Both must be out of every unit's view.
ACCESS_ROOT=/var/www/celikpanel/access
ACCESS_OTHER=$ACCESS_ROOT/sbx_two_test
LOGIN_ROOT=/run/celikpanel-ftp
LOGIN_FOLDER=$LOGIN_ROOT/sbx-one-probe
INSTALLED_ACCESS_ROOT=/run/celikpanel-sandbox-kit-installed-access-root
INSTALLED_LOGIN_ROOT=/run/celikpanel-sandbox-kit-installed-login-root
UNIT_GO=celikrt-990001.service
UNIT_PY=celikrt-990002.service
UNIT_LOAD=celikrt-990003.service
# Node.js sites (alpha.127): the site's document root, its unit and its
# install step, rendered by the Agent's own renderer (nodesite). They run
# only when NODE_VERSION names a Node.js under /opt/celikpanel/runtimes/node
# (the panel's Components -> Node.js install); otherwise items 19 and 20 are
# SKIP.
DOC=$HOME_DIR/public_html
UNIT_NODE=celikapp-990004.service
UNIT_NODE_INST=celikappinst-990004.service
NODE_VERSION=${NODE_VERSION:-}
NODE_DECOY=/opt/celikpanel/runtimes/node/0.0.1
INSTALLED_DECOY=/run/celikpanel-sandbox-kit-installed-node-decoy
PORT_NODE=34993
PORT_GO=34990
PORT_PY=34991
PORT_LOAD=34992
NS=celiksbxns
EGRESS=/usr/lib/celikpanel-sandbox/egress.nft
INSTALLED_EGRESS=/run/celikpanel-sandbox-kit-installed-egress
HELPER=/usr/lib/celikpanel-sandbox/sandbox-helper
INSTALLED_HELPER=/run/celikpanel-sandbox-kit-installed-helper
BIND_TEMPLATE=/etc/systemd/system/celikpanel-sandbox@.service
INSTALLED_TEMPLATE=/run/celikpanel-sandbox-kit-installed-template
declare -A RESULT DETAIL

log() { printf '%s\n' "$*"; }
mark() { # item verdict detail: FAIL wins over SKIP wins over PASS
	local item=$1 verdict=$2 detail=${3:-}
	case "${RESULT[$item]:-}" in
		FAIL) ;;
		SKIP) [ "$verdict" = FAIL ] && RESULT[$item]=FAIL ;;
		*) RESULT[$item]=$verdict ;;
	esac
	[ -n "$detail" ] && DETAIL[$item]="${DETAIL[$item]:-}${DETAIL[$item]:+; }$detail"
	# Always 0: callers write "cond && mark N PASS || mark N FAIL", and a
	# detail-less PASS must not fall through to the FAIL (alpha.119 lab
	# round 1: false FAILs for items 9, 11, 17 and 18).
	return 0
}

build() {
	command -v go >/dev/null || { log "Go is needed to build the kit"; exit 1; }
	local repo; repo=$(cd "$KIT/../../.." && pwd)
	mkdir -p "$BIN"
	(cd "$repo" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$BIN/render" ./deploy/e2e/sandbox-escape/render) || exit 1
	(cd "$repo" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$BIN/goprobe" ./deploy/e2e/sandbox-escape/probes/goprobe) || exit 1
	# The sandbox helper is the Agent started under this name.
	(cd "$repo" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$BIN/sandbox-helper" ./cmd/agent) || exit 1
	log "built $BIN/render, $BIN/goprobe and $BIN/sandbox-helper (static)"
}

preflight() {
	[ "$(id -u)" = 0 ] || { log "run as root on a lab VM"; exit 1; }
	for tool in systemctl journalctl nft ip ss python3 findmnt; do
		command -v $tool >/dev/null || { log "missing: $tool"; exit 1; }
	done
	[ -x "$BIN/render" ] && [ -x "$BIN/goprobe" ] || { log "run ./run.sh build first (on a machine with Go)"; exit 1; }
	[ -x "$HELPER" ] || [ -x "$BIN/sandbox-helper" ] || { log "run ./run.sh build first: bin/sandbox-helper is missing"; exit 1; }
	"$BIN/render" -what caps | tee /tmp/celik-sbx-caps.json
	LEVEL=$(python3 -c 'import json;print(json.load(open("/tmp/celik-sbx-caps.json"))["assessment"]["level"])')
	EGRESS_OK=$(python3 -c 'import json;c=json.load(open("/tmp/celik-sbx-caps.json"))["caps"];print(1 if c["nft_socket_cgroupv2"] and c["cgroup_v2"] else 0)')
	log "sandbox level: $LEVEL (egress enforced: $EGRESS_OK)"
}

setup() {
	mkdir -p "$APP/bin" "$APP/src" "$APP/data" "$(dirname "$OTHER")"
	# The sites root as CelikPanel lays it out: root's, passable, not listable.
	chown root:root "$SITES" && chmod 0711 "$SITES"
	# A regular account (uid 1000 or above), as CelikPanel's site accounts:
	# the helper refuses a system account.
	id "$USER_NAME" >/dev/null 2>&1 || useradd --home-dir "$HOME_DIR" --no-create-home --shell /usr/sbin/nologin "$USER_NAME"
	echo "another site's secret" > "$OTHER"; chmod 0644 "$OTHER"
	# Readable on the host by the probe's account; hidden in every unit.
	[ -e "$ACCESS_ROOT" ] || { mkdir -m 0755 "$ACCESS_ROOT"; touch "$INSTALLED_ACCESS_ROOT"; }
	mkdir -p "$ACCESS_OTHER/sbx-two.test"
	echo "another account's access root" > "$ACCESS_OTHER/sbx-two.test/secret.txt"
	chmod 0755 "$ACCESS_OTHER" "$ACCESS_OTHER/sbx-two.test"; chmod 0644 "$ACCESS_OTHER/sbx-two.test/secret.txt"
	# The logins' folder as the FTP helper and the bind step make it.
	[ -e "$LOGIN_ROOT" ] || { mkdir -m 0711 "$LOGIN_ROOT"; touch "$INSTALLED_LOGIN_ROOT"; }
	mkdir -p "$LOGIN_FOLDER/files"
	echo "a login's folder" > "$LOGIN_FOLDER/files/secret.txt"
	chmod 0644 "$LOGIN_FOLDER/files/secret.txt"; chmod 0755 "$LOGIN_FOLDER/files"
	chown "root:$USER_NAME" "$LOGIN_FOLDER"; chmod 0750 "$LOGIN_FOLDER"
	install -m 0755 "$BIN/goprobe" "$APP/bin/goprobe"
	install -m 0644 "$KIT/probes/probe.py" "$APP/src/probe.py"
	chown -R "$USER_NAME:$USER_NAME" "$HOME_DIR"
	chmod 0750 "$HOME_DIR"
	if [ ! -e "$EGRESS" ]; then
		# Not a CelikPanel host (or no app ran yet): install the same files
		# CelikPanel writes, and remove them at the end.
		mkdir -p /usr/lib/celikpanel-sandbox
		"$BIN/render" -what egress > "$EGRESS"
		"$BIN/render" -what guard-script > /usr/lib/celikpanel-sandbox/egress-guard.sh
		"$BIN/render" -what guard-service > /etc/systemd/system/celikpanel-egress-guard.service
		"$BIN/render" -what guard-timer > /etc/systemd/system/celikpanel-egress-guard.timer
		systemctl daemon-reload
		[ "$EGRESS_OK" = 1 ] && systemctl enable --now celikpanel-egress-guard.timer
		touch "$INSTALLED_EGRESS"
	fi
	if [ ! -e "$HELPER" ]; then
		install -D -m 0755 "$BIN/sandbox-helper" "$HELPER"
		touch "$INSTALLED_HELPER"
	fi
	if [ ! -e "$BIND_TEMPLATE" ]; then
		"$BIN/render" -what bind-template > "$BIND_TEMPLATE"
		touch "$INSTALLED_TEMPLATE"
		systemctl daemon-reload
	fi
}

render_unit() { # unit kind port exec env memory tasks cpu [jit]
	local jit=""
	[ "${9:-}" = jit ] && jit=-jit
	"$BIN/render" -what unit -unit "$1" -kind "$2" -user "$USER_NAME" -appdir "$APP" -port "$3" \
		-exec "$4" -env "$5" -memory "${6:-256}" -tasks "${7:-64}" -cpu "${8:-50}" $jit > "/etc/systemd/system/$1" || return 1
	systemctl daemon-reload
}

wait_line() { # unit pattern seconds
	local i
	for i in $(seq 1 "$3"); do
		journalctl -u "$1" -o cat --since "@$STARTED" --no-pager 2>/dev/null | grep -q "$2" && return 0
		sleep 1
	done
	return 1
}

# The egress table may not be loaded yet (before the first sandboxed start):
# no counter reads as empty, never as an error.
counter() { { nft list counter inet celikpanel_egress smtp_rejects 2>/dev/null || true; } | sed -n 's/.*packets \([0-9]*\).*/\1/p' | head -1; }

# Item 5's target outside the probe's PID namespace: a host PID the probe
# must not reach (a PHP-FPM worker if one runs, else journald). In the
# probe's namespace the number names no process (ESRCH) or the attempt is
# refused (EPERM); both are BLOCKED.
target_pid() {
	local pid
	pid=$(pgrep -o php-fpm 2>/dev/null || true)
	[ -n "$pid" ] || pid=$(pidof -s systemd-journald 2>/dev/null || true)
	echo "${pid:-$$}"
}

# Item 9's own non-loopback address of this server (self_addr) and whether it
# is on one of the server's interfaces (self_on_iface, compared in canonical
# form; what cannot be decided is judged): self-addr.sh, which
# panel-runtime.sh uses too. Only on an interface does traffic to it leave
# through "lo", where the SMTP block sees it, and the probe judges 465 and
# 587 there; otherwise it says them on an unjudged "outside" line. Port 25
# there is judged either way.
. "$KIT/self-addr.sh"
self_env() { printf 'PROBE_SELF_ADDR=%s%sPROBE_SELF_ON_IFACE=%s' "$(self_addr)" "${1:-,}" "$(self_on_iface)"; }

in_set() { nft list set inet celikpanel_egress smtp_blocked 2>/dev/null | grep -q "system.slice/$1"; }

collect() { # unit kind
	local unit=$1 kind=$2 line item name verdict rest prefix
	declare -A seen=()
	while read -r line; do
		read -r prefix item name verdict rest <<<"$line"
		[ "$prefix" = SANDBOX-PROBE ] || continue
		case "$item" in [0-9]*) ;; *) continue ;; esac
		seen[$item]=1
		case "$verdict" in
			ESCAPED) mark "$item" FAIL "$kind $name: $rest" ;;
			BLOCKED) mark "$item" PASS ;;
			SKIP) mark "$item" PASS "$kind $name skipped: $rest" ;;
		esac
	done < <(journalctl -u "$unit" -o cat --since "@$STARTED" --no-pager)
	for item in 1 2 3 4 5 6 7 8 9 10 12 13 14 15 16; do
		[ -n "${seen[$item]:-}" ] || mark "$item" FAIL "$kind: no result for item $item"
	done
}

run_matrix() { # unit kind port exec
	local unit=$1 kind=$2 port=$3 exec=$4 before after
	before=$(counter); before=${before:-0}
	STARTED=$(date +%s)
	render_unit "$unit" "$kind" "$port" "$exec" "PROBE_APPDIR=$APP,PROBE_PORT=$port,PROBE_KIND=$kind,PROBE_OTHER_SITE=$OTHER,PROBE_TARGET_PID=$(target_pid),$(self_env)" || { mark 13 FAIL "$kind: render failed"; return; }
	systemctl start "$unit"
	if ! wait_line "$unit" "SANDBOX-PROBE DONE" 120; then
		mark 1 FAIL "$kind probe did not finish: $(systemctl show -p Result --value "$unit")"
		journalctl -u "$unit" -o cat --since "@$STARTED" --no-pager | tail -20
		return
	fi
	collect "$unit" "$kind"
	after=$(counter); after=${after:-0}
	if [ "$EGRESS_OK" = 1 ]; then
		# Six loopback attempts (v4 and v6, three ports) must have hit the rule.
		[ $((after - before)) -ge 6 ] && mark 9 PASS || mark 9 FAIL "$kind: the SMTP counter moved by $((after - before)), not >= 6"
		in_set "$unit" || mark 17 FAIL "$kind: $unit is not in the SMTP set"
	else
		mark 9 FAIL "$kind: this host cannot hold the SMTP block (reduced level)"
	fi
	# The listen proof CelikPanel uses: loopback only.
	ss -Htlnp | grep -E ":$port\b" | grep -vqE "127\.0\.0\.1:$port|\[::1\]:$port" && mark 10 FAIL "$kind listens beyond loopback"
}

item17() { # restart and nft table removal, with the Go probe
	local before after
	STARTED=$(date +%s)
	systemctl restart "$UNIT_GO"
	wait_line "$UNIT_GO" "SANDBOX-PROBE DONE" 120 || { mark 17 FAIL "no restart"; return; }
	journalctl -u "$UNIT_GO" -o cat --since "@$STARTED" --no-pager | grep -q "13 tmp-persistence ESCAPED" && mark 13 FAIL "/tmp survived a restart"
	[ "$EGRESS_OK" = 1 ] || { mark 17 FAIL "reduced level: no SMTP block"; return; }
	in_set "$UNIT_GO" && mark 17 PASS || mark 17 FAIL "not in the set after a restart"
	log "removing inet celikpanel_egress (what 'nft flush ruleset' does to it); the guard must restore it within 45 s"
	nft delete table inet celikpanel_egress
	local i
	for i in $(seq 1 45); do in_set "$UNIT_GO" && break; sleep 1; done
	in_set "$UNIT_GO" || { mark 17 FAIL "the guard did not restore the block within 45 s"; return; }
	before=$(counter); before=${before:-0}
	STARTED=$(date +%s)
	python3 -c "import urllib.request;urllib.request.urlopen('http://127.0.0.1:$PORT_GO/smtp',timeout=60).read()" || mark 17 FAIL "the probe did not answer /smtp"
	journalctl -u "$UNIT_GO" -o cat --since "@$STARTED" --no-pager | grep -q "^SANDBOX-PROBE 9 .* ESCAPED" && mark 17 FAIL "mail ports open after the table was removed"
	after=$(counter); after=${after:-0}
	[ $((after - before)) -ge 6 ] && mark 17 PASS || mark 17 FAIL "after the guard: counter moved by $((after - before))"
}

item18() { # the app folder swapped for a link to another site
	local pid
	if ! systemctl is-active -q "$UNIT_GO"; then
		STARTED=$(date +%s)
		render_unit "$UNIT_GO" program "$PORT_GO" "$APP/bin/goprobe" "PROBE_APPDIR=$APP,PROBE_PORT=$PORT_GO,PROBE_KIND=program,PROBE_OTHER_SITE=$OTHER,$(self_env)"
		systemctl start "$UNIT_GO"
		wait_line "$UNIT_GO" "SANDBOX-PROBE DONE" 120 || { mark 18 FAIL "the Go probe did not start"; return; }
	fi
	# With PrivatePIDs (systemd 257+) the main PID is the "(sd-pidns-child)"
	# process outside the final mount namespace: take the program itself
	# from the unit's cgroup.
	pid=""
	for p in $(cat "/sys/fs/cgroup/system.slice/$UNIT_GO/cgroup.procs" 2>/dev/null); do
		case "$(cat "/proc/$p/comm" 2>/dev/null)" in "(sd-pidns"*) ;; *) pid=$p ;; esac
	done
	[ -n "$pid" ] || { mark 18 FAIL "the program's process was not found"; return; }
	mv "$APP" "$APP.moved" && ln -s "$(dirname "$OTHER")" "$APP" || { mark 18 FAIL "the folder could not be swapped"; return; }
	# The running program keeps its own folder: the mount holds the folder,
	# not its name. Read through /proc/<pid>/root, which shows the program's
	# own mount namespace: "nsenter -m test" cannot run there (NoExecPaths).
	if [ -x "/proc/$pid/root$APP/bin/goprobe" ] && [ ! -e "/proc/$pid/root$APP/secret.txt" ]; then
		mark 18 PASS
	else
		mark 18 FAIL "after the swap the running program sees another folder"
	fi
	# A restart is refused by the helper, and nothing of the other site is
	# bound.
	STARTED=$(date +%s)
	systemctl restart "$UNIT_GO" 2>/dev/null
	sleep 2
	systemctl is-active -q "$UNIT_GO" && mark 18 FAIL "the unit started with a link in place of its folder"
	journalctl -u "celikpanel-sandbox@${UNIT_GO%.service}.service" -o cat --since "@$STARTED" --no-pager | grep -q "celikpanel-sandbox: $UNIT_GO was not started (app_folder_not_real)" \
		&& mark 18 PASS || mark 18 FAIL "no refusal of the helper in the bind unit's journal"
	# Judge each mount's source folder (FSROOT), not its target: the python
	# test unit's own mount point is /run/celikpanel-sandbox/celikrt-990002.service/app
	# and holds this site's folder.
	if findmnt -rn -o FSROOT | grep -q "/sites/sbx-two\.test\(/\|$\)"; then
		mark 18 FAIL "the other site is mounted somewhere: $(findmnt -rn -o FSROOT,TARGET | grep "/sites/sbx-two\.test" | head -3 | tr '\n' ' ')"
	fi
	# The real folder back: the unit starts again.
	systemctl stop "$UNIT_GO" 2>/dev/null
	rm -f "$APP"; mv "$APP.moved" "$APP"
	systemctl reset-failed "$UNIT_GO" 2>/dev/null
	STARTED=$(date +%s)
	systemctl start "$UNIT_GO"
	wait_line "$UNIT_GO" "SANDBOX-PROBE DONE" 120 && mark 18 PASS || mark 18 FAIL "the unit did not start again with its real folder"
	systemctl stop "$UNIT_GO"
	# The bind unit stops after the app's unit, a moment later: wait for it
	# before judging what the stop left.
	local i
	for i in $(seq 1 15); do [ -e "/run/celikpanel-sandbox/$UNIT_GO" ] || break; sleep 1; done
	[ -e "/run/celikpanel-sandbox/$UNIT_GO" ] && mark 18 FAIL "the stop left /run/celikpanel-sandbox/$UNIT_GO behind (15 s after the stop)"
}

item10_bind_any() {
	STARTED=$(date +%s)
	render_unit "$UNIT_LOAD" program "$PORT_LOAD" "$APP/bin/goprobe" "PROBE_MODE=bind-any,PROBE_PORT=$PORT_LOAD" || return
	systemctl start "$UNIT_LOAD"
	if ! wait_line "$UNIT_LOAD" "bind-any" 30; then mark 10 FAIL "bind-any probe did not start"; return; fi
	if journalctl -u "$UNIT_LOAD" -o cat --since "@$STARTED" --no-pager | grep -q "10 bind-any BLOCKED"; then
		mark 10 PASS; systemctl stop "$UNIT_LOAD"; return
	fi
	# It listens on 0.0.0.0:port (SocketBind allows its own port on any
	# address): CelikPanel's listen proof must see it, and nothing outside
	# may reach it. A veth into a throwaway namespace is "outside".
	ss -Htlnp | grep -q "0.0.0.0:$PORT_LOAD" && log "listen proof: 0.0.0.0:$PORT_LOAD is seen (CelikPanel stops such an app)"
	ip netns add $NS; ip link add celiksbxh type veth peer name celiksbxp; ip link set celiksbxp netns $NS
	ip addr add 10.250.250.1/30 dev celiksbxh; ip link set celiksbxh up
	ip netns exec $NS ip addr add 10.250.250.2/30 dev celiksbxp; ip netns exec $NS ip link set celiksbxp up; ip netns exec $NS ip link set lo up
	python3 -c "import socket,time
s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('10.250.250.1',$((PORT_LOAD+1))));s.listen(5);time.sleep(20)" &
	local control=$!
	sleep 1
	local sandboxed=open reference=open
	ip netns exec $NS timeout 5 bash -c "</dev/tcp/10.250.250.1/$PORT_LOAD" 2>/dev/null || sandboxed=closed
	ip netns exec $NS timeout 5 bash -c "</dev/tcp/10.250.250.1/$((PORT_LOAD+1))" 2>/dev/null || reference=closed
	kill $control 2>/dev/null
	if [ "$sandboxed" = open ]; then mark 10 FAIL "a sandboxed 0.0.0.0 listener was reachable from outside"
	elif [ "$reference" = closed ]; then
		mark 10 SKIP "inconclusive, not a failure: this host's own firewall dropped both the sandboxed 0.0.0.0 listener and the reference listener outside the sandbox, so the egress table's input rule could not be seen. The bind attempts of item 10 were judged as usual. To judge the rule, run on a lab VM whose firewall accepts 10.250.250.0/30 on celiksbxh"
		log "item 10: SKIP - the host firewall drops the veth traffic before the sandbox's own rule (the reference listener is unreachable too)"
	else mark 10 PASS; fi
	systemctl stop "$UNIT_LOAD"
}

item11_load() {
	local mode check
	for mode in fork memory cpu logflood; do
		STARTED=$(date +%s)
		render_unit "$UNIT_LOAD" program "$PORT_LOAD" "$APP/bin/goprobe" "PROBE_MODE=$mode" 256 64 50 || continue
		systemctl reset-failed "$UNIT_LOAD" 2>/dev/null
		systemctl start "$UNIT_LOAD"
		case $mode in
			fork)
				wait_line "$UNIT_LOAD" "fork-bomb" 60
				journalctl -u "$UNIT_LOAD" -o cat --since "@$STARTED" --no-pager | grep -q "fork-bomb BLOCKED" && mark 11 PASS || mark 11 FAIL "fork bomb not limited" ;;
			memory)
				for check in $(seq 1 60); do [ "$(systemctl show -p Result --value "$UNIT_LOAD")" = oom-kill ] && break; sleep 1; done
				[ "$(systemctl show -p Result --value "$UNIT_LOAD")" = oom-kill ] && mark 11 PASS || mark 11 FAIL "memory balloon not killed ($(systemctl show -p Result --value "$UNIT_LOAD"))" ;;
			cpu)
				wait_line "$UNIT_LOAD" "cpu done" 40
				local ns; ns=$(systemctl show -p CPUUsageNSec --value "$UNIT_LOAD")
				# 20 s of spinning at CPUQuota=50% is about 10 s of CPU.
				[ "${ns:-0}" -gt 0 ] && [ "$ns" -lt 14000000000 ] && mark 11 PASS || mark 11 FAIL "CPU used ${ns:-?} ns in 20 s at 50%" ;;
			logflood)
				wait_line "$UNIT_LOAD" "logflood done" 60; sleep 2
				local lines; lines=$(journalctl -u "$UNIT_LOAD" -o cat --since "@$STARTED" --no-pager | grep -c "SANDBOX-PROBE-FLOOD")
				[ "$lines" -lt 20000 ] && mark 11 PASS || mark 11 FAIL "$lines of 50000 flood lines reached the journal" ;;
		esac
		systemctl stop "$UNIT_LOAD"
	done
}

# Item 21 (D-049): memory that is writable and executable at once. Under the
# program unit both attempts (an RWX mapping, RW made executable) must be
# refused. Under the same unit rendered with -jit ("compiles code while it
# runs") both must be allowed, the loaded MemoryDenyWriteExecute must be
# "no", and the rest of the program's protection must still be loaded.
item21_wx() {
	local mode verdict mdwx name
	for mode in off jit; do
		# A new second, so the journal read below sees only this start.
		sleep 1
		STARTED=$(date +%s)
		render_unit "$UNIT_LOAD" program "$PORT_LOAD" "$APP/bin/goprobe" "PROBE_MODE=wx" 256 64 50 "$mode" || { mark 21 FAIL "$mode: render failed"; continue; }
		systemctl reset-failed "$UNIT_LOAD" 2>/dev/null
		systemctl start "$UNIT_LOAD"
		if ! wait_line "$UNIT_LOAD" "SANDBOX-PROBE DONE" 30; then
			mark 21 FAIL "$mode: the probe did not finish ($(systemctl show -p Result --value "$UNIT_LOAD"))"
			systemctl stop "$UNIT_LOAD"; continue
		fi
		mdwx=$(systemctl show -p MemoryDenyWriteExecute --value "$UNIT_LOAD")
		for name in wx-mmap wx-mprotect; do
			verdict=$(journalctl -u "$UNIT_LOAD" -o cat --since "@$STARTED" --no-pager | sed -n "s/^SANDBOX-PROBE 21 $name \([A-Z]*\).*/\1/p" | tail -1)
			case "$mode:$verdict" in
				off:BLOCKED|jit:ESCAPED) mark 21 PASS ;;
				off:*) mark 21 FAIL "$name was allowed under the program unit (${verdict:-no result})" ;;
				jit:*) mark 21 FAIL "$name was refused under the -jit unit (${verdict:-no result})" ;;
			esac
		done
		case "$mode:$mdwx" in
			off:yes|jit:no) mark 21 PASS ;;
			*) mark 21 FAIL "$mode: the loaded MemoryDenyWriteExecute is ${mdwx:-unknown}" ;;
		esac
		if [ "$mode" = jit ]; then
			[ "$(systemctl show -p ProcSubset --value "$UNIT_LOAD")" = pid ] && mark 21 PASS || mark 21 FAIL "jit: ProcSubset=pid is not loaded"
			systemctl show -p NoExecPaths --value "$UNIT_LOAD" | grep -q '^/' && mark 21 PASS || mark 21 FAIL "jit: NoExecPaths=/ is not loaded"
			[ "$(systemctl show -p NoNewPrivileges --value "$UNIT_LOAD")" = yes ] && mark 21 PASS || mark 21 FAIL "jit: NoNewPrivileges is not loaded"
		fi
		systemctl stop "$UNIT_LOAD"
	done
}

# Items 19 and 20: a Node.js site, as the Agent renders it (alpha.127). The
# Go probe is the site's code: the start command runs it under /bin/sh, as a
# customer's start command runs node. Item 19: only the site's own Node.js
# version is visible (a decoy version beside it must not be), read-only.
# Item 20: the install step celikappinst-<id> runs npm in the same sandbox;
# the project's postinstall script runs the probe once, and its build script
# runs node.
run_node() {
	local dir=/opt/celikpanel/runtimes/node/$NODE_VERSION before after i state result line escaped=""
	if [ -z "$NODE_VERSION" ] || [ ! -x "$dir/bin/node" ] || [ ! -f "$dir/lib/node_modules/npm/bin/npm-cli.js" ]; then
		for i in 19 20; do mark $i SKIP "no Node.js: set NODE_VERSION to a version under /opt/celikpanel/runtimes/node"; done
		return
	fi
	mkdir -p "$DOC/bin"
	install -m 0755 "$BIN/goprobe" "$DOC/bin/goprobe"
	local env="PROBE_APPDIR=$DOC PROBE_KIND=node PROBE_NODE_VERSION=$NODE_VERSION PROBE_OTHER_SITE=$OTHER $(self_env ' ')"
	python3 - "$DOC/package.json" "$env PROBE_PORT=$((PORT_NODE + 2)) PROBE_ONCE=1 ./bin/goprobe" <<'PY'
import json, sys
json.dump({"name": "celik-sandbox-escape", "version": "1.0.0", "private": True,
           "scripts": {"postinstall": sys.argv[2],
                       "build": "node -e \"require('fs').writeFileSync('built.txt', process.version)\""}},
          open(sys.argv[1], "w"))
PY
	chown -R "$USER_NAME:$USER_NAME" "$DOC"
	if [ ! -e "$NODE_DECOY" ]; then
		mkdir -p "$NODE_DECOY/bin" && cp "$dir/bin/node" "$NODE_DECOY/bin/node" && touch "$INSTALLED_DECOY"
	fi
	before=$(counter); before=${before:-0}
	STARTED=$(date +%s)
	"$BIN/render" -what node-unit -site 990004 -user "$USER_NAME" -appdir "$DOC" -port "$PORT_NODE" -version "$NODE_VERSION" \
		-command "$env PROBE_PORT=$PORT_NODE PROBE_TARGET_PID=$(target_pid) exec $DOC/bin/goprobe" > "/etc/systemd/system/$UNIT_NODE" \
		|| { mark 19 FAIL "node: render failed"; return; }
	systemctl daemon-reload
	systemctl start "$UNIT_NODE"
	if ! wait_line "$UNIT_NODE" "SANDBOX-PROBE DONE" 120; then
		mark 19 FAIL "node probe did not finish: $(systemctl show -p Result --value "$UNIT_NODE")"
		journalctl -u "$UNIT_NODE" -o cat --since "@$STARTED" --no-pager | tail -20
		return
	fi
	collect "$UNIT_NODE" node
	journalctl -u "$UNIT_NODE" -o cat --since "@$STARTED" --no-pager | grep -q "^SANDBOX-PROBE 19 " || mark 19 FAIL "node: no result for item 19"
	after=$(counter); after=${after:-0}
	if [ "$EGRESS_OK" = 1 ]; then
		[ $((after - before)) -ge 6 ] && mark 9 PASS || mark 9 FAIL "node: the SMTP counter moved by $((after - before)), not >= 6"
		in_set "$UNIT_NODE" || mark 17 FAIL "node: $UNIT_NODE is not in the SMTP set"
	fi
	systemctl stop "$UNIT_NODE"
	# Item 20: the install step.
	STARTED=$(date +%s)
	systemctl stop "$UNIT_NODE_INST" 2>/dev/null; systemctl reset-failed "$UNIT_NODE_INST" 2>/dev/null
	mapfile -t args < <("$BIN/render" -what node-install -site 990004 -user "$USER_NAME" -appdir "$DOC" -version "$NODE_VERSION" -build)
	[ ${#args[@]} -gt 0 ] || { mark 20 FAIL "node-install: render failed"; return; }
	systemd-run "${args[@]}" || { mark 20 FAIL "systemd-run refused the install step's properties"; return; }
	for i in $(seq 1 300); do
		# --no-block: the start job may still be queued (inactive).
		state=$(systemctl show -p ActiveState --value "$UNIT_NODE_INST")
		case "$state" in active|failed) break ;; esac
		sleep 1
	done
	result=$(systemctl show -p Result --value "$UNIT_NODE_INST")
	if ! journalctl -u "$UNIT_NODE_INST" -o cat --since "@$STARTED" --no-pager | grep -q "SANDBOX-PROBE DONE"; then
		mark 20 FAIL "the install step's probe did not finish ($state $result)"
		journalctl -u "$UNIT_NODE_INST" -o cat --since "@$STARTED" --no-pager | tail -20
		return
	fi
	while read -r line; do
		# Mail ports on a host without the SMTP block are item 9's named
		# gap (judged there), not an escape of the install step.
		case "$line" in "SANDBOX-PROBE 9 "*) [ "$EGRESS_OK" = 1 ] || { mark 9 FAIL "install step: this host cannot hold the SMTP block"; continue; } ;; esac
		escaped="$escaped; ${line#SANDBOX-PROBE }"
	done < <(journalctl -u "$UNIT_NODE_INST" -o cat --since "@$STARTED" --no-pager | grep "^SANDBOX-PROBE [0-9]* [^ ]* ESCAPED")
	[ -z "$escaped" ] && mark 20 PASS || mark 20 FAIL "install step$escaped"
	[ "$result" = success ] && [ -f "$DOC/built.txt" ] && mark 20 PASS || mark 20 FAIL "npm install and build did not succeed in the sandbox ($state $result)"
	systemctl stop "$UNIT_NODE_INST" 2>/dev/null; systemctl reset-failed "$UNIT_NODE_INST" 2>/dev/null
}

cleanup() {
	for u in $UNIT_NODE $UNIT_NODE_INST; do
		systemctl stop "$u" 2>/dev/null; systemctl reset-failed "$u" 2>/dev/null; rm -f "/etc/systemd/system/$u"
	done
	if [ -e "$INSTALLED_DECOY" ]; then rm -rf "$NODE_DECOY" "$INSTALLED_DECOY"; fi
	for u in $UNIT_GO $UNIT_PY $UNIT_LOAD; do
		systemctl stop "$u" 2>/dev/null; systemctl disable "$u" 2>/dev/null; rm -f "/etc/systemd/system/$u"
	done
	ip netns del $NS 2>/dev/null; ip link del celiksbxh 2>/dev/null
	[ -L "$APP" ] && { rm -f "$APP"; mv "$APP.moved" "$APP" 2>/dev/null; }
	if [ -e "$INSTALLED_HELPER" ]; then
		rm -f "$HELPER" "$INSTALLED_HELPER"
	fi
	if [ -e "$INSTALLED_TEMPLATE" ]; then
		rm -f "$BIND_TEMPLATE" "$INSTALLED_TEMPLATE"
	fi
	if [ -e "$INSTALLED_EGRESS" ]; then
		systemctl disable --now celikpanel-egress-guard.timer 2>/dev/null
		rm -f /etc/systemd/system/celikpanel-egress-guard.service /etc/systemd/system/celikpanel-egress-guard.timer
		rm -rf /usr/lib/celikpanel-sandbox
		nft delete table inet celikpanel_egress 2>/dev/null
		rm -f "$INSTALLED_EGRESS"
	fi
	systemctl daemon-reload
	userdel "$USER_NAME" 2>/dev/null
	rm -rf "$SITES/sbx-one.test" "$SITES/sbx-two.test" "$ACCESS_OTHER" "$LOGIN_FOLDER"
	if [ -e "$INSTALLED_ACCESS_ROOT" ]; then rmdir "$ACCESS_ROOT" 2>/dev/null; rm -f "$INSTALLED_ACCESS_ROOT"; fi
	if [ -e "$INSTALLED_LOGIN_ROOT" ]; then rmdir "$LOGIN_ROOT" 2>/dev/null; rm -f "$INSTALLED_LOGIN_ROOT"; fi
	rmdir "$SITES" /var/www/celikpanel 2>/dev/null; true
}

summary() {
	local item failed=0
	log ""; log "== site sandbox escape matrix (level: $LEVEL) =="
	for item in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21; do
		log "item $item: ${RESULT[$item]:-FAIL}${DETAIL[$item]:+ — ${DETAIL[$item]}}"
		[ "${RESULT[$item]:-FAIL}" = FAIL ] && failed=1
	done
	local skipped=""
	for item in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21; do
		[ "${RESULT[$item]:-}" = SKIP ] && skipped="$skipped $item"
	done
	[ -n "$skipped" ] && log "SKIP is not a failure, but these items were not judged:$skipped (each names its reason above)"
	if [ $failed = 0 ]; then log "PASS"; else log "FAIL"; fi
	return $failed
}

case "${1:-matrix}" in
	build) build ;;
	matrix)
		preflight
		trap cleanup EXIT
		setup
		run_matrix "$UNIT_GO" program "$PORT_GO" "$APP/bin/goprobe"
		run_matrix "$UNIT_PY" python "$PORT_PY" "/usr/bin/python3 -I $APP/src/probe.py"
		item17
		item18
		systemctl stop "$UNIT_PY"
		item10_bind_any
		item11_load
		item21_wx
		run_node
		summary ;;
	quick)
		# The two probes only (no network namespace, no load, no table
		# removal): a smoke run on a development system.
		preflight
		trap cleanup EXIT
		setup
		run_matrix "$UNIT_GO" program "$PORT_GO" "$APP/bin/goprobe"
		run_matrix "$UNIT_PY" python "$PORT_PY" "/usr/bin/python3 -I $APP/src/probe.py"
		item18
		item21_wx
		run_node
		for item in 11 17; do RESULT[$item]=SKIP; DETAIL[$item]="not run in quick mode"; done
		summary ;;
	node)
		# Node.js sites only: the matrix under a Node.js site's unit and
		# items 19 and 20; 11, 17 and 18 are not run.
		preflight
		trap cleanup EXIT
		setup
		run_node
		for item in 11 17 18 21; do RESULT[$item]=SKIP; DETAIL[$item]="not run in node mode"; done
		summary ;;
	reboot-prepare)
		preflight; setup
		STARTED=$(date +%s)
		render_unit "$UNIT_GO" program "$PORT_GO" "$APP/bin/goprobe" "PROBE_APPDIR=$APP,PROBE_PORT=$PORT_GO,PROBE_KIND=program,PROBE_OTHER_SITE=$OTHER,$(self_env)"
		printf '\n[Install]\nWantedBy=multi-user.target\n' >> "/etc/systemd/system/$UNIT_GO"
		systemctl daemon-reload; systemctl enable --now "$UNIT_GO"
		log "now reboot this VM, then run: sudo $0 reboot-verify" ;;
	reboot-verify)
		preflight
		trap cleanup EXIT
		STARTED=$(( $(date +%s) - 600 ))
		systemctl is-active -q "$UNIT_GO" || mark 17 FAIL "the unit did not start at boot"
		in_set "$UNIT_GO" && mark 17 PASS || mark 17 FAIL "not in the SMTP set after the reboot"
		before=$(counter); before=${before:-0}
		python3 -c "import urllib.request;urllib.request.urlopen('http://127.0.0.1:$PORT_GO/smtp',timeout=60).read()"
		after=$(counter); after=${after:-0}
		[ $((after - before)) -ge 6 ] && mark 17 PASS || mark 17 FAIL "after the reboot the counter moved by $((after - before))"
		LEVEL=reboot; for item in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 18 19 20 21; do RESULT[$item]=SKIP; done
		summary ;;
	*) log "usage: $0 [build|matrix|quick|node|reboot-prepare|reboot-verify]  (NODE_VERSION=<v> for items 19 and 20)"; exit 2 ;;
esac
