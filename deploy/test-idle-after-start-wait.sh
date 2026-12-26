#!/usr/bin/env bash
# Real-system re-try of 26 December 2026: an update whose new panel already
# answered stopped at its last check, because one question was asked while a
# short package command ran, and the record named the Agent's ledger instead.
# After a controlled start the update, the rollback and both finalizers now ask
# through one shared rule: checker status 75 (package activity is the only
# reason) is waited for within one bound, everything else refuses at once, and
# the checker's own words are kept. The real functions run with a stand-in
# checker; the real checker is run by TestRecoveryAgentCheckerStandalone.
# Başlatma sonrası boşta kanıtı tek ortak kuraldan geçer; gerçek işlevler sahte
# denetleyiciyle çalıştırılır.
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
extract() {
    awk -v header="$2() {" '$0 == header { inside=1 } inside { print } inside && $0 == "}" { exit }' "$repo_root/$1"
}
guard=deploy/release-transaction-guard.sh
eval "$(extract "$guard" release_txn_prove_idle_after_start)"
declare -F release_txn_prove_idle_after_start >/dev/null || fail "the shared rule is missing"
eval "$(grep -E '^(RELEASE_TXN_PACKAGE_(WAIT|POLL)_SECONDS|release_txn_(package_waited|idle_refusal|idle_refused_because))=' "$repo_root/$guard")"
[[ $RELEASE_TXN_PACKAGE_WAIT_SECONDS -eq 60 && $RELEASE_TXN_PACKAGE_POLL_SECONDS -eq 2 ]] ||
    fail "the bound is not 60 s, asked every 2 s"

# Static: after the start authorization no script asks the single question itself.
for script in deploy/finalize-pending-update.sh deploy/finalize-pending-rollback.sh; do
    tail=$(awk '/^release_txn_create_start_authorization/ { seen=1 } seen' "$repo_root/$script")
    grep -Fq 'prove_target_agent_idle_after_start' <<< "$tail" || fail "$script: no check after the starts"
    ! grep -Fq 'run_target_agent_idle' <<< "$tail" || fail "$script: a check after the starts asks only once"
    grep -Fq 'release_txn_prove_idle_after_start' <<< "$(extract "$script" prove_target_agent_idle_after_start)" ||
        fail "$script: its check after the starts does not use the shared rule"
done
[[ $(grep -c '^ *prove_agent_idle_after_start "' "$repo_root/update.sh") -eq 6 ]] || fail "update.sh: not all six checks use the shared rule"
[[ $(extract rollback.sh verify_restored_agent_idle_under_release_lock | grep -c 'release_txn_prove_idle_after_start "$PREFLIGHT_AGENT"') -eq 2 ]] ||
    fail "rollback.sh: its check after the starts does not use the shared rule"
! grep -n 'ledger changed during controlled\|ledger is not ready before completion' "$repo_root/update.sh" "$repo_root/rollback.sh" ||
    fail "a stop still names the ledger without knowing it"

# A checker that ends with the listed statuses, one per question.
checker() {
    local count status
    count=$(($(<"$work/count") + 1))
    printf '%s\n' "$count" > "$work/count"
    status=$(sed -n "${count}p" "$work/answers")
    [[ -n $status ]] || status=$(tail -n 1 "$work/answers")
    case $status in
        0) echo '2026/12/26 19:30:00 Service mutation state is idle under the external lock' ;;
        75) echo '2026/12/26 19:30:00 Service mutation external-lock check failed: service mutation state is not idle: the host package manager is active' ;;
        *) echo "2026/12/26 19:30:00 Service mutation external-lock check failed: ${words:-service mutation state is not idle: privileged mutation abc is active}" ;;
    esac
    return "$status"
}
ask() { printf '0\n' > "$work/count"; printf '%s\n' "$@" > "$work/answers"; release_txn_package_waited=0; }
asked() { [[ $(<"$work/count") -eq $1 ]] || fail "$2: asked $(<"$work/count") times, expected $1"; }

ask 0
out=$(release_txn_prove_idle_after_start checker) || fail "an idle server was refused"
asked 1 "idle server"
[[ $out == *'idle under the external lock'* && $out != *'package manager'* ]] || fail "idle server: $out"

RELEASE_TXN_PACKAGE_POLL_SECONDS=1
ask 75 75 0
out=$(release_txn_prove_idle_after_start checker) || fail "short package activity still stops the check"
asked 3 "short package activity"
[[ $out == *'package manager is working'*'paket yöneticisi çalışıyor'*'the check passed'* ]] || fail "the wait is not announced: $out"

ask 1
release_txn_prove_idle_after_start checker > "$work/out" 2> "$work/err" && fail "an active operation was accepted"
asked 1 "active operation"
[[ $release_txn_idle_refused_because == *'privileged mutation abc is active' && $release_txn_idle_refused_because != 2026* ]] ||
    fail "active operation: $release_txn_idle_refused_because"
grep -Fq 'privileged mutation abc is active' "$work/err" || fail "the checker's words are not in the log"

# Package activity first, then a real refusal: refused at that moment.
ask 75 1 0
release_txn_prove_idle_after_start checker > /dev/null 2>&1 && fail "a refusal after a wait was accepted"
asked 2 "refusal after a wait"

# An earlier checker says the same words with status 1: as today, at once.
ask 1
words='service mutation state is not idle: the host package manager is active' \
    release_txn_prove_idle_after_start checker > /dev/null 2>&1 && fail "an earlier checker's refusal was accepted"
asked 1 "earlier checker"

# The bound holds for all questions of one run together.
RELEASE_TXN_PACKAGE_WAIT_SECONDS=3
ask 75
start=$SECONDS
release_txn_prove_idle_after_start checker > /dev/null 2>&1 && fail "endless package activity was accepted"
(( SECONDS - start <= 6 )) || fail "the wait ran past its bound"
[[ $release_txn_idle_refused_because == "the server's package manager was still working after "*' s of waiting' ]] ||
    fail "the bound's reason: $release_txn_idle_refused_because"
printf '0\n' > "$work/count"
release_txn_prove_idle_after_start checker > /dev/null 2>&1 && fail "a second question got a bound of its own"
asked 1 "second question after the bound"

# update.sh: the reason reaches the stop's text and the record's detail.
eval "$(extract update.sh prove_agent_idle_after_start)"
stop=$(
    set +e
    die() { printf '%s|%s\n' "$*" "$update_failure_detail"; exit 1; }
    MUTATION_LOCK_FD=9 AGENT_STATE_DIR=/fixture/state MUTATION_LOCK=/fixture/lock BIN_DIR=/fixture RECOVERY_AGENT_CHECKER=checker
    release_txn_prove_idle_after_start() {
        [[ "$*" == 'checker --check-service-mutation-idle-under-external-lock' && $CELIKPANEL_MUTATION_LOCK_FD == 9 ]] || exit 98
        release_txn_idle_refusal='own words' release_txn_idle_refused_because='the reason'; return 1
    }
    prove_agent_idle_after_start 'the update stopped at its last check before completion'
) || true
[[ $stop == 'the update stopped at its last check before completion: the reason|own words' ]] || fail "update.sh stop: $stop"

echo "idle proof after a controlled start: ok"
