#!/usr/bin/env bash
# The return's stop of the database tool's units (rollback.sh,
# stop_dbmanager_units; docs/DBMANAGER-JOIN-DESIGN.md D.8): with no unit of the
# tool on the server, or none running, it runs no stop at all and lets the
# return go on; a running unit is stopped; a unit still running after the stop,
# or a listing that cannot be read, refuses the return; a stop that answers an
# error while nothing is left running does not. A stand-in systemctl answers;
# nothing is stopped on this host. The real return on Debian 13 and Ubuntu
# 24.04 is the real-system step's.
# Geri dönüşte veritabanı aracının birimlerinin durdurulması: hiçbiri
# çalışmıyorsa durdurma komutu çalışmaz; durdurmadan sonra hâlâ çalışan bir
# birim ya da okunamayan liste geri dönüşü reddeder.
set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
fail() { printf 'FAIL: %s\n' "$1" >&2; exit 1; }

function_source=$(sed -n '/^stop_dbmanager_units() {$/,/^}$/p' "$ROOT/rollback.sh")
[[ -n "$function_source" ]] || fail "stop_dbmanager_units is missing from rollback.sh"
grep -Fxq 'stop_dbmanager_units' "$ROOT/rollback.sh" || fail "rollback.sh no longer calls stop_dbmanager_units"

tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
mkdir -p -- "$tmp/bin"
cat > "$tmp/bin/systemctl" <<'STUB'
#!/usr/bin/env bash
# Stand-in: list-units prints $STUB/active; stop replaces it with
# $STUB/after-stop (or nothing) and fails when $STUB/stop-fails exists.
printf '%s\n' "$*" >> "$STUB/log"
case "$1" in
    list-units)
        [[ ! -e "$STUB/list-fails" ]] || exit 1
        cat -- "$STUB/active" 2>/dev/null || true
        ;;
    stop)
        if [[ -e "$STUB/after-stop" ]]; then cp -- "$STUB/after-stop" "$STUB/active"; else : > "$STUB/active"; fi
        [[ ! -e "$STUB/stop-fails" ]] || exit 1
        ;;
    *) exit 3 ;;
esac
STUB
chmod +x "$tmp/bin/systemctl"

# run CASE: the function in a shell of its own with the stand-in first on PATH;
# prints its exit status.
run() {
    local stub=$tmp/$1
    PATH="$tmp/bin:$PATH" STUB=$stub bash -c '
        set -euo pipefail
        die() { echo "!! $*" >&2; exit 1; }
        eval "$1"
        stop_dbmanager_units
    ' _ "$function_source" >"$stub/out" 2>&1 && echo 0 || echo 1
}
setup() {
    rm -rf -- "${tmp:?}/$1"
    mkdir -p -- "$tmp/$1"
    : > "$tmp/$1/log"
}
running='celikpanel-dbmanager-http@7.socket loaded active listening CelikPanel database tool, web socket of subscription 7'
instance='celikpanel-dbmanager@7.service loaded active running CelikPanel database tool of subscription 7'

# 1. No unit of the tool on the server at all: nothing is stopped.
setup none
[[ "$(run none)" == 0 ]] || fail "no unit of the tool: the return was refused: $(cat "$tmp/none/out")"
! grep -q '^stop' "$tmp/none/log" || fail "no unit of the tool: systemctl stop was run"
grep -Fq -- "list-units --plain --no-legend --no-pager --state=active,activating,deactivating,reloading celikpanel-dbmanager@*.service celikpanel-dbmanager-http@*.socket celikpanel-dbmanager-control@*.socket" "$tmp/none/log" \
    || fail "the listing does not name the tool's three patterns: $(cat "$tmp/none/log")"

# 2. Units of the tool, none running (a failed one is not running): nothing is stopped.
setup idle
: > "$tmp/idle/active"
[[ "$(run idle)" == 0 ]] || fail "none running: the return was refused"
! grep -q '^stop' "$tmp/idle/log" || fail "none running: systemctl stop was run"

# 3. One running and stopped: the return goes on.
setup one
printf '%s\n%s\n' "$running" "$instance" > "$tmp/one/active"
[[ "$(run one)" == 0 ]] || fail "a unit stopped: the return was refused: $(cat "$tmp/one/out")"
grep -Fxq "stop celikpanel-dbmanager@*.service celikpanel-dbmanager-http@*.socket celikpanel-dbmanager-control@*.socket" "$tmp/one/log" \
    || fail "the stop does not name exactly the tool's three patterns: $(cat "$tmp/one/log")"

# 4. One left running after the stop: the return is refused and names it.
setup left
printf '%s\n' "$running" > "$tmp/left/active"
printf '%s\n' "$running" > "$tmp/left/after-stop"
[[ "$(run left)" == 1 ]] || fail "a unit left running: the return was not refused"
grep -Fq 'celikpanel-dbmanager-http@7.socket' "$tmp/left/out" || fail "the refusal does not name the unit left running"

# 5. A stop that fails while nothing is left running: the return goes on.
setup stopfails
printf '%s\n' "$instance" > "$tmp/stopfails/active"
: > "$tmp/stopfails/stop-fails"
[[ "$(run stopfails)" == 0 ]] || fail "a failing stop with nothing left running refused the return"
grep -Fq 'answered an error' "$tmp/stopfails/out" || fail "a failing stop is not said"

# 6. A stop that fails and leaves a unit running: refused.
setup stopfailsleft
printf '%s\n' "$instance" > "$tmp/stopfailsleft/active"
printf '%s\n' "$instance" > "$tmp/stopfailsleft/after-stop"
: > "$tmp/stopfailsleft/stop-fails"
[[ "$(run stopfailsleft)" == 1 ]] || fail "a failing stop that left a unit running did not refuse the return"

# 7. A listing that cannot be read: refused, and nothing is stopped.
setup unreadable
: > "$tmp/unreadable/list-fails"
[[ "$(run unreadable)" == 1 ]] || fail "an unreadable listing did not refuse the return"
! grep -q '^stop' "$tmp/unreadable/log" || fail "an unreadable listing still ran a stop"

printf 'PASS: the return stops the database tool only where a unit runs, and refuses only when one is left running or cannot be listed\n'
