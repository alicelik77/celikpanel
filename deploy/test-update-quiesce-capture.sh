#!/bin/bash
# Exercise the real pre-quiesce capture without systemd or live service changes.
# Gerçek quiesce-öncesi kaydı systemd veya canlı servis değişikliği olmadan sınar.
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
case_root=$(mktemp -d)
trap 'rm -rf -- "$case_root"' EXIT
extract_function() {
    awk -v header="$1() {" '
        $0 == header { inside=1 }
        inside { print }
        inside && $0 == "}" { exit }
    ' "$ROOT/update.sh"
}
for fn in service_state_is_active_like coordinator_cgroup_matches_pid \
    quiesce_capture_identity_unchanged wait_for_quiesce_cgroup_capture \
    process_parent_and_start_time read_left_behind_processes process_is_in_scope \
    move_left_behind_processes refuse_extra_agent_processes \
    begin_agent_helper_wait wait_for_agent_helpers_to_end \
    update_probe_diagnostic fail_update_preflight capture_quiesce_coordinator_identity; do
    eval "$(extract_function "$fn")"
    declare -F "$fn" >/dev/null || { echo "updater function $fn is missing" >&2; exit 1; }
done

# The real parent and start-time reader, before the cases replace it.
# Gerçek üst süreç ve başlangıç zamanı okuyucusu, vakalar yerine geçmeden önce.
UPDATE_AGENT_HELPER_WAIT_SECONDS=30
[[ "$(process_parent_and_start_time "$$")" =~ ^$PPID\ [0-9]+$ ]] || { echo 'parent reader differs from the shell' >&2; exit 1; }
if process_parent_and_start_time 1 || process_parent_and_start_time 4x || process_parent_and_start_time 999999999; then
    echo 'parent reader accepted a process it cannot read' >&2; exit 1
fi

run_case() {
    local scenario=$1 expected_status=$2 expected_reads=$3 actual_status
    local unit=${4:-celikpanel-agent.service}
    local result="$case_root/$scenario"
    mkdir "$result"
    printf '0\n' > "$result/reads"
    : > "$result/sleeps"
    : > "$result/actions"
    set +e
    (
        set -euo pipefail
        update_failure_detail=
        BOOTSTRAP_PRE_LEDGER=0 AGENT_STATE_DIR=/fixture/state MUTATION_LOCK=/fixture/lock
        MUTATION_LOCK_FD= PREFLIGHT_AGENT=/fixture/agent
        [[ "$scenario" != pre-ledger ]] || BOOTSTRAP_PRE_LEDGER=1
        # The left-behind step: its lock, idle proof, process facts and systemd.
        # Geride kalan süreç adımının kilidi, boşta kanıtı, süreçleri ve systemd'si.
        acquire_release_mutation_lock() {
            [[ "$scenario" != lock-busy ]] || die "a service/package mutation is active; update refused"
            echo lock >> "$result/actions"; MUTATION_LOCK_FD=9
        }
        release_release_mutation_lock() { echo unlock >> "$result/actions"; MUTATION_LOCK_FD=; }
        run_update_idle_probe() {
            update_failure_detail=
            echo 'idle proof output'
            [[ "$*" == '/fixture/agent --check-service-mutation-idle-under-external-lock' && "$MUTATION_LOCK_FD" == 9 &&
               "$CELIKPANEL_MUTATION_LOCK_FD" == 9 ]] || exit 98
            echo proof >> "$result/actions"
            [[ "$scenario" != mutation-running ]] || {
                update_failure_detail='Service mutation idle check: service mutation state is not idle: operation abc is running'; return 1; }
        }
        process_parent_and_start_time() {
            local count parent=1 start=500
            count=$(<"$result/reads")
            case "$scenario:$1" in
                persistent:*|child:*|slow-helper:*|changed-while-waiting:*) parent=4242 ;;
                grandchild:4444) parent=4343 ;;
                grandchild:4343) parent=4242 ;;
                daemon-with-child:4444) parent=4343 ;;
                parent-unreadable:*) return 1 ;;
                left-behind-start-changed:*) [[ "$count" -lt 22 ]] || start=501 ;;
                reused-during-move:*) [[ ! -e "$result/moved" ]] || start=501 ;;
            esac
            printf '%s %s\n' "$parent" "$start"
        }
        busctl() {
            printf '%s\n' "$*" >> "$result/actions"
            [[ "$MUTATION_LOCK_FD" == 9 ]] || exit 97
            [[ "$scenario" != move-refused ]] || return 1
            [[ "$scenario" == move-not-seen ]] || : > "$result/moved"
            echo 'o "/org/freedesktop/systemd1/job/1"'
        }
        process_is_in_scope() { [[ -e "$result/moved" && "$2" == left-behind-4343-500.scope ]]; }
        die() { printf '%s detail=%s\nsummary=%s\n' "$*" "$update_failure_detail" "${update_failure_reason:-$*}" >&2; exit 41; }
        service_cgroup_pids() {
            local count
            count=$(<"$result/reads")
            count=$((count + 1))
            printf '%s\n' "$count" > "$result/reads"
            case "$scenario" in
                unreadable) return 1 ;;
                empty) return 0 ;;
                inactive) return 0 ;;
                transient)
                    printf '4242\n'
                    [[ "$count" -gt 3 ]] || printf '4343\n'
                    ;;
                clean) printf '4242\n' ;;
                # The Agent's own work: longer than the first two seconds.
                slow-helper) printf '4242\n'; [[ "$count" -gt 40 ]] || printf '4343\n' ;;
                new-after-move)
                    if [[ -e "$result/moved" ]]; then printf '4242\n4545\n'; else printf '4242\n4343\n'; fi
                    ;;
                left-behind|coordinator-changed-after-move)
                    if [[ -e "$result/moved" ]]; then printf '4242\n'; else printf '4242\n4343\n'; fi
                    ;;
                two-left-behind)
                    if [[ -e "$result/moved" ]]; then printf '4242\n'; else printf '4444\n4242\n4343\n'; fi
                    ;;
                grandchild) printf '4242\n4444\n4343\n' ;;
                daemon-with-child) printf '4242\n4343\n4444\n' ;;
                new-before-move) printf '4242\n4343\n'; [[ "$count" -lt 22 ]] || printf '4545\n' ;;
                second-reading-unreadable) [[ "$count" -lt 22 ]] || return 1; printf '4242\n4343\n' ;;
                coordinator-missing) printf '4343\n' ;;
                *) printf '4242\n4343\n' ;;
            esac
        }
        systemctl() {
            local count
            count=$(<"$result/reads")
            case "$*" in
                "show --property=ActiveState --value $unit")
                    if [[ "$scenario" == inactive ]]; then printf 'inactive\n'
                    elif [[ "$scenario" == state-changed && "$count" -ge 2 ]]; then printf 'reloading\n'
                    else printf 'active\n'; fi
                    ;;
                "show --property=MainPID --value $unit")
                    if [[ "$scenario" == inactive ]]; then printf '0\n'
                    elif [[ "$scenario" == pid-changed && "$count" -ge 2 ]]; then printf '4444\n'
                    else printf '4242\n'; fi
                    ;;
                *) printf 'unexpected systemctl mutation: %s\n' "$*" >&2; exit 99 ;;
            esac
        }
        coordinator_process_start_time() {
            local count
            count=$(<"$result/reads")
            if [[ "$scenario" == start-changed && "$count" -ge 2 ]]; then printf '200\n'
            elif [[ "$scenario" == changed-while-waiting && "$count" -ge 30 ]]; then printf '200\n'
            elif [[ "$scenario" == coordinator-changed-after-move && -e "$result/moved" ]]; then printf '200\n'
            else printf '100\n'; fi
        }
        awk() {
            local count
            count=$(<"$result/reads")
            if [[ "$scenario" == frozen && "$count" -ge 2 ]]; then printf 'T\n'
            elif [[ "$scenario" == traced && "$count" -ge 2 ]]; then printf 't\n'
            elif [[ "$scenario" == vanished && "$count" -ge 2 ]]; then return 1
            else printf 'S\n'; fi
        }
        sleep() { printf '%s\n' "$*" >> "$result/sleeps"; }
        if [[ "$scenario" == inactive ]]; then
            capture_quiesce_coordinator_identity celikpanel-agent.service inactive
        else
            capture_quiesce_coordinator_identity "$unit" active
        fi
    ) > "$result/stdout" 2> "$result/stderr"
    actual_status=$?
    set -e
    [[ "$actual_status" == "$expected_status" ]] || {
        cat "$result/stderr" >&2
        echo "$scenario: status $actual_status, expected $expected_status" >&2; exit 1;
    }
    [[ "$(<"$result/reads")" == "$expected_reads" ]] || {
        echo "$scenario: unexpected observation count" >&2; exit 1;
    }
    if [[ "$expected_status" == 0 ]]; then
        if [[ "$scenario" == inactive ]]; then
            printf 'celikpanel-agent.service\tinactive\t0\t0\n' | cmp -s - "$result/stdout"
        else
            printf 'celikpanel-agent.service\tactive\t4242\t100\n' | cmp -s - "$result/stdout"
        fi
    else
        [[ ! -s "$result/stdout" ]] || { echo "$scenario published an identity" >&2; exit 1; }
    fi
    case "$scenario" in
        persistent)
            grep -Fq 'expected_pid=4242 observed_pids=4242,4343' "$result/stderr"
            grep -Fq 'coordinator cgroup changed during quiesce capture: celikpanel-agent.service' "$result/stderr"
            # A panel with no words for the step shows this sentence as it is.
            # Bu adım için sözü olmayan panel bu cümleyi olduğu gibi gösterir.
            grep -Fq "summary=update preflight step=agent_processes class=check_failed: coordinator cgroup changed" "$result/stderr"
            grep -Fq "detail=Another program is still running under the panel's Agent and nothing was changed. Wait a few minutes and start the update again, or restart the server first (processes in its group: 4242,4343)." "$result/stderr"
            # Two seconds, then up to thirty more; nothing is stopped by force.
            [[ "$(grep -cx 0.1 "$result/sleeps")" == 19 && "$(grep -cx 0.5 "$result/sleeps")" == 60 ]]
            ;;
        unreadable)
            grep -Fq 'observed_pids=unavailable' "$result/stderr"
            [[ ! -s "$result/sleeps" ]]
            ;;
        clean|inactive) [[ ! -s "$result/sleeps" ]] ;;
    esac
    # What the left-behind step did. Everything refused is refused before a
    # move, except where the case itself is about the move.
    # Geride kalan süreç adımının yaptıkları; reddedilen vakada taşıma yoktur.
    local call='--system --timeout=10 call org.freedesktop.systemd1 /org/freedesktop/systemd1 org.freedesktop.systemd1.Manager StartTransientUnit ssa(sv)a(sa(sv)) left-behind-4343-500.scope fail 3 Description s Programs a package left running, moved out of celikpanel-agent.service CollectMode s inactive-or-failed PIDs au'
    local expected=
    case "$scenario" in
        left-behind|move-refused|move-not-seen|new-after-move|coordinator-changed-after-move|reused-during-move)
            expected=$'lock\nproof\n'"$call 1 4343 0"$'\nunlock' ;;
        two-left-behind) expected=$'lock\nproof\n'"$call 2 4343 4444 0"$'\nunlock' ;;
        mutation-running|left-behind-start-changed|new-before-move|second-reading-unreadable) expected=$'lock\nproof\nunlock' ;;
    esac
    [[ "$(<"$result/actions")" == "$expected" ]] || { cat "$result/actions" >&2; echo "$scenario: unexpected actions" >&2; exit 1; }
    case "$scenario" in
        left-behind) grep -Fq 'pids=4343 scope=left-behind-4343-500.scope' "$result/stderr" ;;
        two-left-behind) grep -Fq 'pids=4343,4444 scope=left-behind-4343-500.scope' "$result/stderr" ;;
        mutation-running) grep -Fq 'operation abc is running' "$result/stderr" ;;
        lock-busy) grep -Fq 'a service/package mutation is active; update refused' "$result/stderr" ;;
        new-after-move) grep -Fq 'expected_pid=4242 observed_pids=4242,4545' "$result/stderr" ;;
        panel-left-behind) grep -Fq 'coordinator cgroup changed during quiesce capture: celikpanel-panel.service detail=expected_pid=4242 observed_pids=4242,4343' "$result/stderr" ;;
    esac
    printf 'PASS: %s\n' "$scenario"
}
run_case clean 0 1
run_case transient 0 4
run_case persistent 41 82
run_case slow-helper 0 42
run_case changed-while-waiting 41 30
run_case unreadable 41 1
run_case empty 41 20
run_case pid-changed 41 2
run_case start-changed 41 2
run_case state-changed 41 2
run_case frozen 41 2
run_case traced 41 2
run_case vanished 41 2
run_case inactive 0 1
# Left behind by a package: moved out, still running, then asked again once.
# Paketten geride kalan: çalışır durumda ayrılır, soru bir kez daha sorulur.
run_case left-behind 0 23
run_case two-left-behind 0 23
# Not left behind, or not proven: nothing is moved.
# Geride kalmamış ya da kanıtlanmamış: hiçbir şey taşınmaz.
run_case child 41 82
run_case grandchild 41 82
run_case daemon-with-child 41 82
run_case coordinator-missing 41 20
run_case parent-unreadable 41 82
run_case left-behind-start-changed 41 83
run_case new-before-move 41 83
run_case second-reading-unreadable 41 23
run_case lock-busy 41 21
run_case mutation-running 41 21
run_case pre-ledger 41 81
run_case panel-left-behind 41 20 celikpanel-panel.service
# A move that fails, is not seen or does not leave the coordinator alone.
# Başarısız, görülmeyen ya da koordinatörü tek bırakmayan taşıma.
run_case move-refused 41 83
run_case move-not-seen 41 83
run_case reused-during-move 41 83
run_case new-after-move 41 23
run_case coordinator-changed-after-move 41 23

# Frozen and inactive verification still uses the strict matcher, without waits.
# Donmuş ve pasif doğrulama beklemeden katı eşleştirmeyi kullanmaya devam eder.
service_cgroup_pids() { printf '4242\n4343\n'; }
if coordinator_cgroup_matches_pid celikpanel-agent.service 4242; then exit 1; fi
if coordinator_cgroup_matches_pid celikpanel-agent.service 0; then exit 1; fi
printf 'PASS: strict matcher rejects extra and residual processes\n'
echo 'update quiesce capture: ok'
