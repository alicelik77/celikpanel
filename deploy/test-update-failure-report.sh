#!/usr/bin/env bash
# Exercise real updater error/EXIT functions without invoking an installed update.
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
candidate="$repo_root/update.sh"
extract() {
    awk -v header="$1() {" '$0 == header { inside=1 } inside { print } inside && $0 == "}" { exit }' "$candidate"
}
for name in die run_update_idle_probe update_probe_diagnostic fail_update_preflight check_bind_update_compatibility preflight_bind_before_quiesce report_update_failure on_exit fail_before_active; do
    source <(extract "$name")
done
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

# Stand-ins only for host/recovery actions; the production error and cleanup
# decision path is executed unchanged. No systemctl, installer or host lock.
classify_durable_update_marker() { printf '%s\n' "$fixture_marker"; }
cleanup_incomplete() { echo 'fixture cleanup complete' >&2; }
restart_previous_services() { echo '!! Kurulu baytlar değişmeden önce güncelleme durdu.' >&2; }
stop_release_coordinators_fail_closed() { :; }
abort_quiesce_before_active() {
    transaction_started=0
    transaction_phase=quiesce-removed
    fixture_marker=none
}
release_release_mutation_lock() { :; }
busy_probe() {
    [[ "${CELIKPANEL_MUTATION_LOCK_FD:-}" == 19 ]] || return 2
    printf 'Service mutation idle check: service mutation state is not idle: the host package manager is active\n' >&2
    return 1
}
fixture() (
    set -euo pipefail
    mutation_started=0 transaction_started=1 quiesce_abort_failed=0
    transaction_phase=quiesce fixture_marker=quiesce
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail=
    trap on_exit EXIT
    printf '%05000d\n' 0
    if ! CELIKPANEL_MUTATION_LOCK_FD=19 run_update_idle_probe busy_probe; then
        fail_before_active 'agent/package state changed before freeze'
    fi
    fail 'busy package manager was admitted'
)
set +e
output=$(fixture 2>&1)
status=$?
set -e
[[ "$status" == 1 ]] || fail 'busy probe must fail'
last=${output##*$'\n'}
[[ "$last" == '!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the host package manager is active detail='* ]] || fail "cause/outcome lost: $last"
[[ "$last" == *'the host package manager is active'* ]] || fail 'underlying cause lost'
[[ ${#last} -lt 190 && "$last" != */* && "$last" != *\\* ]] || fail 'summary exceeds legacy panel contract'

# Recovery trouble must not receive the ordinary retry message.
for fixture_marker in active ambiguous; do
    output=$(mutation_started=0; transaction_started=1; quiesce_abort_failed=1; update_failure_reason='original failure'; update_failure_detail='idle: the host package manager is active'; report_update_failure 1 "$fixture_marker" 2>&1)
    [[ "$output" == *'state=recovery_required'* ]] || fail 'unsafe recovery classified unchanged'
done
output=$(mutation_started=1; transaction_started=0; quiesce_abort_failed=0; report_update_failure 1 none 2>&1)
[[ "$output" == *'state=recovery_required'* ]] || fail 'changed installation classified unchanged'
output=$(transaction_completion_verified=1; mutation_started=0; transaction_started=0; quiesce_abort_failed=0; report_update_failure 1 none 2>&1)
[[ "$output" == *'state=recovery_required'* ]] || fail 'completed installation classified unchanged'

# A successful later probe must clear stale failure details and never emit a
# failure summary. Long/multiline diagnostics remain one bounded final line.
update_failure_detail='idle: the host package manager is active'
run_update_idle_probe true >/dev/null
[[ -z "$update_failure_detail" ]] || fail 'stale diagnostic retained'
[[ -z "$(report_update_failure 0 none 2>&1)" ]] || fail 'success emits failure'
output=$(update_failure_reason=$(printf '%03000d' 0); update_failure_detail=$'first\nsecond\rthird'; report_update_failure 1 none 2>&1)
[[ "$output" != *$'\n'* && "$output" != *$'\r'* && ${#output} -lt 940 ]] || fail 'summary not bounded single line'
# Exercise the actual early BIND shell probe and EXIT path. The target-agent
# stand-in checks the clean environment and mode; real host proofs run in Go.
# Gerçek erken BIND çağrısını ve EXIT yolunu sına; host kanıtları Go testindedir.
bind_fixture=$(mktemp -d)
trap 'rm -rf -- "$bind_fixture"' EXIT
cat > "$bind_fixture/fail-agent" <<'AGENT'
#!/usr/bin/env bash
set -euo pipefail
[[ $# == 1 && $CELIKPANEL_AGENT_STATE_DIR == /fixture/agent-private &&
   $CELIKPANEL_MUTATION_LOCK == /fixture/mutation.lock &&
   $CELIKPANEL_MUTATION_LOCK_FD == 19 && $HOME == /root && $LC_ALL == C &&
   -z ${CELIKPANEL_PREFLIGHT_UNTRUSTED:-} ]] || exit 92
case $1 in
    --check-bind-signed-update-compatible-under-external-lock|--check-pre-ledger-bind-signed-update-compatible-under-external-lock) ;;
    *) exit 93 ;;
esac
if [[ ${0##*/} == fail-agent ]]; then
    echo 'BIND state and ownership receipts disagree' >&2
    exit 1
fi
printf 'verified:%s\n' "$1"
AGENT
cp "$bind_fixture/fail-agent" "$bind_fixture/ok-agent"
chmod 0700 "$bind_fixture/fail-agent" "$bind_fixture/ok-agent"
bind_preflight_fixture() (
    set -euo pipefail
    mutation_started=0 transaction_started=0 quiesce_abort_failed=0
    transaction_phase=none fixture_marker=none
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail=
    BOOTSTRAP_PRE_LEDGER=$1
    PREFLIGHT_AGENT="$bind_fixture/$2-agent"
    AGENT_STATE_DIR=/fixture/agent-private MUTATION_LOCK=/fixture/mutation.lock
    MUTATION_LOCK_FD=
    export CELIKPANEL_PREFLIGHT_UNTRUSTED=must-not-reach-agent
    prepare_runtime_mutation_lock_dir() { echo prepare >> "$bind_fixture/trace"; }
    acquire_release_mutation_lock() { MUTATION_LOCK_FD=19; echo acquire >> "$bind_fixture/trace"; }
    release_release_mutation_lock() { MUTATION_LOCK_FD=; echo release >> "$bind_fixture/trace"; }
    trap on_exit EXIT
    preflight_bind_before_quiesce
    echo 'preflight admitted' >> "$bind_fixture/trace"
)
for mode in 0 1; do
    : > "$bind_fixture/trace"
    status=0
    output=$(bind_preflight_fixture "$mode" fail 2>&1) || status=$?
    [[ $status == 1 ]] || fail "BIND preflight status=$status mode=$mode"
    [[ $(cat "$bind_fixture/trace") == $'prepare\nacquire\nrelease' ]] ||
        fail 'failed BIND preflight did not release its lock before refusal'
    last=${output##*$'\n'}
    # upd4: a refused read-only check before the freeze is typed and unchanged.
    [[ $last == *'code=update_preflight_refused state=unchanged'* &&
       $last == *'reason=update preflight step=bind_compatibility class=check_failed: managed BIND compatibility check failed before stopping panel services'* &&
       $last == *'BIND state and ownership receipts disagree'* ]] ||
        fail "BIND cause or unchanged outcome lost: $last"

    : > "$bind_fixture/trace"
    output=$(bind_preflight_fixture "$mode" ok 2>&1) || fail 'compatible BIND preflight rejected'
    [[ $(cat "$bind_fixture/trace") == $'prepare\nacquire\nrelease\npreflight admitted' ]] ||
        fail 'successful BIND preflight did not release its lock before proceeding'
    flag=--check-bind-signed-update-compatible-under-external-lock
    [[ $mode == 0 ]] || flag=--check-pre-ledger-bind-signed-update-compatible-under-external-lock
    [[ $output == *"verified:$flag"* && $output != *CELIKPANEL_UPDATE_FAILURE* ]] ||
        fail 'BIND preflight used wrong mode or reported a failure on success'
done

# F1 (upd3): the selected recovery runtime's read-only preflight fails before
# the EXIT trap exists. The typed step and the checker's first diagnostic line
# reach the one summary line older workers keep, the outcome is unchanged, and
# the request's failure sidecar names the terminal preflight stop.
for name in fail_recovery_runtime_preflight publish_update_failure_observation; do
    source <(extract "$name")
done
preflight_fixture() (
    set -euo pipefail
    mutation_started=0 transaction_started=0 quiesce_abort_failed=0
    transaction_completion_verified=0 scheduler_restore_verified=0
    recovery_runtime_preparation_attempted=1 recovery_runtime_preparation_verified=1
    firewall_runtime_preparation_attempted=1 firewall_runtime_preparation_verified=1
    update_failure_reason= update_failure_detail= update_failure_code= snapshot_name=
    trusted_release_commit=3333333333333333333333333333333333333333
    release_observation_worker_request() { printf '%s\n' 44444444444444444444444444444444; }
    release_observation_publish_failure() { printf 'sidecar %s %s %s\n' "$1" "$2" "$3" >> "$bind_fixture/sidecar"; }
    compat_probe() { printf '%s\n' "$1" >&2; return 3; }
    run_update_idle_probe compat_probe "$1" || fail_recovery_runtime_preflight "$2"
    echo 'preflight admitted' >&2
)
compat_line='The selected recovery runtime cannot verify this installation. The update has not stopped the panel. step=panel_database_check: Recovery database check: service operations are not idle: SQLite sidecar -wal changed after pinning'
: > "$bind_fixture/sidecar"
status=0
output=$(preflight_fixture "$compat_line" compatibility 2>&1) || status=$?
[[ $status == 1 && $output != *'preflight admitted'* ]] || fail "preflight failure did not stop the update: $status"
last=${output##*$'\n'}
[[ $last == '!! CELIKPANEL_UPDATE_FAILURE code=recovery_runtime_preflight_failed state=unchanged reason=recovery runtime preflight step=panel_database_check: Recovery database check: service operations are not idle: SQLite sidecar -wal changed after pinning detail=' ]] ||
    fail "typed preflight cause or unchanged outcome lost: $last"
[[ $(cat "$bind_fixture/sidecar") == 'sidecar 44444444444444444444444444444444 3333333333333333333333333333333333333333 recovery_runtime_preflight_failed' ]] ||
    fail 'preflight stop was not recorded for the exact request and target'
[[ $output == *'!! recovery runtime preflight step=panel_database_check: '*'the installed release and its data were not changed'* &&
   $output == *'kurulu sürüm ve verileri değiştirilmedi'* ]] ||
    fail 'preflight die line does not say exactly what was not changed'

# A host package-manager refusal keeps its reviewed retry guidance.
: > "$bind_fixture/sidecar"
output=$(preflight_fixture 'The selected recovery runtime cannot verify this installation. The update has not stopped the panel. step=agent_ledger_check: Service mutation idle check: service mutation state is not idle: the host package manager is active' compatibility 2>&1) || true
last=${output##*$'\n'}
[[ $last == '!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the host package manager is active detail=' ]] ||
    fail "busy package manager in preflight lost its reviewed summary: $last"
grep -Fq 'recovery_runtime_preflight_failed' "$bind_fixture/sidecar" || fail 'busy preflight stop was not recorded as terminal'

# Steps without a typed checker line keep the updater's own step and the last
# printable diagnostic, bounded and without control bytes.
: > "$bind_fixture/sidecar"
output=$(preflight_fixture $'first line\n\x1b[1mRecovery material support could not be verified.' material_support 2>&1) || true
last=${output##*$'\n'}
[[ $last == '!! CELIKPANEL_UPDATE_FAILURE code=recovery_runtime_preflight_failed state=unchanged reason=recovery runtime preflight step=material_support: [1mRecovery material support could not be verified. detail=' ]] ||
    fail "untyped preflight step lost: $last"
output=$(preflight_fixture '' database_metadata 2>&1) || true
last=${output##*$'\n'}
[[ $last == *'reason=recovery runtime preflight step=database_metadata: no diagnostic was recorded detail=' ]] ||
    fail "empty preflight diagnostic not explained: $last"

# Unverified kit preparation is never reported as unchanged or as a terminal
# preflight stop, even with the preflight code set.
: > "$bind_fixture/sidecar"
output=$(update_failure_code=recovery_runtime_preflight_failed; recovery_runtime_preparation_attempted=1; recovery_runtime_preparation_verified=0; mutation_started=0; transaction_started=0; quiesce_abort_failed=0; transaction_completion_verified=0; scheduler_restore_verified=0; trusted_release_commit=3333333333333333333333333333333333333333; release_observation_worker_request() { echo 44444444444444444444444444444444; }; release_observation_publish_failure() { echo sidecar >> "$bind_fixture/sidecar"; }; report_update_failure 1 none 2>&1)
[[ $output == *'code=recovery_runtime_preparation_unconfirmed state=recovery_required'* && ! -s "$bind_fixture/sidecar" ]] ||
    fail "unverified kit preparation classified as a terminal preflight stop: $output"

# Candidate review F1: a historical Agent's worker (v0.1.0-alpha.80) writes no
# status record. The updater writes the initial running record only for its own
# worker request and only when none exists (initial publisher status 0), and
# then also records the failed transition that worker never writes.
source <(extract publish_update_initial_observation)
initial_case() (
    set -euo pipefail
    worker=$1 initial=$2 exit_status=$3
    update_observation_self_produced=0 update_observation_request= update_observation_commit=
    target_release_commit=3333333333333333333333333333333333333333
    trusted_release_commit=$target_release_commit
    release_observation_worker_request() { [[ $worker == yes ]] || return 1; printf '%s\n' 44444444444444444444444444444444; }
    release_observation_publish_initial() { printf 'initial %s %s\n' "$1" "$2" >> "$bind_fixture/observed"; return "$initial"; }
    release_observation_publish() { printf 'publish %s\n' "$*" >> "$bind_fixture/observed"; }
    release_observation_publish_failure() { printf 'sidecar %s\n' "$*" >> "$bind_fixture/observed"; }
    publish_update_initial_observation
    mutation_started=0 transaction_started=0 quiesce_abort_failed=0
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason='fixture refusal' update_failure_detail= snapshot_name=
    update_failure_code=update_preflight_refused
    report_update_failure "$exit_status" none
)
: > "$bind_fixture/observed"
output=$(initial_case yes 0 1 2>&1)
[[ $(cat "$bind_fixture/observed") == $'initial 44444444444444444444444444444444 3333333333333333333333333333333333333333\npublish 44444444444444444444444444444444 3333333333333333333333333333333333333333 failed none update_failed\nsidecar 44444444444444444444444444444444 3333333333333333333333333333333333333333 update_preflight_refused' ]] ||
    fail "self-produced record did not receive the failed transition and cause: $(cat "$bind_fixture/observed")"
[[ $output == *'the updater recorded it for request 44444444444444444444444444444444'* &&
   ${output##*$'\n'} == '!! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged '* ]] ||
    fail "initial record not explained or summary not last: $output"
: > "$bind_fixture/observed"
initial_case yes 0 0 >/dev/null 2>&1
[[ $(cat "$bind_fixture/observed") == 'initial 44444444444444444444444444444444 3333333333333333333333333333333333333333' ]] ||
    fail 'a successful update recorded a failure'
# The current Agent's record exists (status 3) or the publisher refused:
# nothing more is written by the updater for the worker.
for refused in 3 1; do
    : > "$bind_fixture/observed"
    initial_case yes "$refused" 1 >/dev/null 2>&1 || true
    [[ $(cat "$bind_fixture/observed") == $'initial 44444444444444444444444444444444 3333333333333333333333333333333333333333\nsidecar 44444444444444444444444444444444 3333333333333333333333333333333333333333 update_preflight_refused' ]] ||
        fail "existing or refused record received a failed transition ($refused): $(cat "$bind_fixture/observed")"
done
# Outside a worker (an owner's own run, an unsupported cgroup layout) no
# identity exists and nothing is written.
: > "$bind_fixture/observed"
initial_case no 0 1 >/dev/null 2>&1 || true
[[ $(cat "$bind_fixture/observed") != *initial* && $(cat "$bind_fixture/observed") != *publish* ]] ||
    fail "a record was invented without a worker identity: $(cat "$bind_fixture/observed")"
grep -Fq 'sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50' "$candidate" ||
    fail 'unbound update does not name the recovery journal'

# Frankfurt 2026-10-16: the new version is installed and verified, and only
# turning Certbot renewal back on did not confirm. The durable scheduler marker
# makes recovery repeat that step, so the summary is typed as "finishing", the
# sidecar names it for the exact request and target, and the state stays
# recovery_required (recovery still owns the request).
# Yalnız yenileme zamanlayıcısını yeniden açma adımı kaldıysa kod tiplidir.
scheduler_case() (
    set -euo pipefail
    completion=$1 restored=$2
    mutation_started=0 transaction_started=0 quiesce_abort_failed=0
    transaction_completion_verified=$completion scheduler_restore_verified=$restored
    update_failure_code= update_failure_detail=
    update_failure_reason='Certbot renewal scheduler state could not be restored'
    snapshot_name=20261016T150000Z-from-1111111111111111111111111111111111111111-to-3333333333333333333333333333333333333333-55555555555555555555555555555555
    release_observation_worker_request() { printf '%s\n' 44444444444444444444444444444444; }
    release_observation_publish_failure() { printf 'sidecar %s %s %s\n' "$1" "$2" "$3" >> "$bind_fixture/sidecar"; }
    report_update_failure 1 scheduler
)
: > "$bind_fixture/sidecar"
output=$(scheduler_case 1 0 2>&1)
[[ ${output##*$'\n'} == '!! CELIKPANEL_UPDATE_FAILURE code=update_finishing_scheduler state=recovery_required reason=Certbot renewal scheduler state could not be restored detail=' ]] ||
    fail "installed update finishing its scheduler step was not typed: $output"
[[ $(cat "$bind_fixture/sidecar") == 'sidecar 44444444444444444444444444444444 3333333333333333333333333333333333333333 update_finishing_scheduler' ]] ||
    fail "finishing step not recorded for the exact request and target: $(cat "$bind_fixture/sidecar")"
# Negative controls: before completion was verified (or after the scheduler was
# verified) the same phase keeps the plain failure and writes no sidecar.
for pair in '0 0' '1 1'; do
    : > "$bind_fixture/sidecar"
    output=$(scheduler_case ${pair% *} ${pair#* } 2>&1)
    [[ $output == *'code=update_failed state=recovery_required'* && ! -s "$bind_fixture/sidecar" ]] ||
        fail "scheduler phase typed without a verified installation ($pair): $output"
done
grep -Fq 'candidate_panel_startup_check_failed|panel_start_unverified|recovery_runtime_preflight_failed|update_preflight_refused|update_finishing_scheduler) ;;' \
    "$repo_root/deploy/release-recovery-observation.sh" || fail 'observation library refuses the finishing code'

# alpha.114 lab E-new-5: the staged installer stopped on an unknown panel.env
# key while the active marker selected automatic rollback. update.sh ran it
# without a die, so set -e ended the updater and the summary carried only the
# generic reason with an empty detail. The installer's own error line is the
# cause now, short and path-free for older panels, whole in the detail. A step
# that still fails without a die is named by its line.
# Kurucunun kendi hata satırı neden olur; die'siz adım satırıyla adlandırılır.
for name in installer_failure_reason run_staged_installer; do
    source <(extract "$name")
done
cat > "$bind_fixture/install.sh" <<'INSTALLER'
#!/usr/bin/env bash
c() { printf '\033[%sm%s\033[0m\n' "$1" "$2"; }
echo '==> Re-running / progress'
c '33' '    a warning on stderr' >&2
c '1;31' 'ERROR / HATA: panel.env line 3 has an unsupported key: CELIKPANEL_LAB_ROLLBACK_PROBE (remove the line, then retry) / panel.env:3 desteklenmeyen anahtar: CELIKPANEL_LAB_ROLLBACK_PROBE (satırı silin, sonra yeniden deneyin)' >&2
exit 1
INSTALLER
installer_case() (
    set -euo pipefail
    mutation_started=1 transaction_started=1 quiesce_abort_failed=0
    transaction_phase=active fixture_marker=active
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail= update_failure_code=
    trap on_exit EXIT
    set -E
    trap 'update_unhandled_status=$? update_unhandled_line=$LINENO' ERR
    run_staged_installer env -i PATH=/usr/bin:/bin /bin/bash "$1"
    echo 'installer admitted' >&2
)
status=0
output=$(installer_case "$bind_fixture/install.sh" 2>&1) || status=$?
last=${output##*$'\n'}
[[ $status == 1 && $output != *'installer admitted'* ]] || fail "failed installer did not stop the update: $status"
[[ $output == *'a warning on stderr'* && $output == *'desteklenmeyen anahtar'* ]] || fail 'installer stderr was not passed to the worker log'
[[ $last == '!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=installer stopped: panel.env line 3 has an unsupported key: CELIKPANEL_LAB_ROLLBACK_PROBE (remove the line, then retry) detail=ERROR / HATA: panel.env line 3 has an unsupported key: CELIKPANEL_LAB_ROLLBACK_PROBE'* ]] ||
    fail "installer cause lost: $last"
reason=${last#*reason=}; reason=${reason%% detail=*}
[[ ${#reason} -le 120 && $reason != */* && $reason != *\* ]] || fail "installer reason exceeds the legacy panel contract: $reason"
[[ $last != *$'\e'* ]] || fail 'colour codes reached the summary'
# A path in the installer's line keeps only its file name in the reason.
printf '%s\n' '#!/usr/bin/env bash' "printf '\033[1;31m%s\033[0m\n' 'ERROR / HATA: the panel environment file is missing or unsafe: /etc/celikpanel/panel.env / panel ortam dosyası eksik veya güvensiz: /etc/celikpanel/panel.env' >&2" 'exit 1' > "$bind_fixture/install-path.sh"
output=$(installer_case "$bind_fixture/install-path.sh" 2>&1) || true
[[ ${output##*$'\n'} == *'reason=installer stopped: the panel environment file is missing or unsafe: panel.env detail='* ]] ||
    fail "installer path not reduced: ${output##*$'\n'}"
# No error line at all still says that it was the installer.
printf '%s\n' '#!/usr/bin/env bash' 'exit 7' > "$bind_fixture/install-silent.sh"
output=$(installer_case "$bind_fixture/install-silent.sh" 2>&1) || true
[[ ${output##*$'\n'} == *'reason=installer stopped: it printed no error line; the update worker log has its output detail=the installer exited with status 7 without an error line' ]] ||
    fail "silent installer not explained: ${output##*$'\n'}"
# A successful installer passes through and leaves no failure.
printf '%s\n' '#!/usr/bin/env bash' 'echo installed' > "$bind_fixture/install-ok.sh"
output=$(installer_case "$bind_fixture/install-ok.sh" 2>&1) || true
[[ $output == *'installer admitted'* ]] || fail "successful installer was not admitted: $output"
# Any other step that ends the updater without a die is named by its line,
# and die's own cause still wins over that record.
unhandled_case() (
    set -euo pipefail
    mutation_started=1 transaction_started=1 quiesce_abort_failed=0
    transaction_phase=active fixture_marker=active
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail= update_failure_code=
    trap on_exit EXIT
    set -E
    trap 'update_unhandled_status=$? update_unhandled_line=$LINENO' ERR
    guarded() { false; }
    if ! guarded; then :; fi
    [[ $1 == die ]] && die 'the exact cause'
    ( exit 4 )
)
# Not in an || list: set -e (and the ERR trap) must be live inside, as in update.sh.
set +e
output=$(unhandled_case plain 2>&1)
set -e
[[ ${output##*$'\n'} =~ reason=an\ update\ step\ stopped\ at\ update\.sh\ line\ [0-9]+\ \(exit\ status\ 4\)\ without\ its\ own\ message\ detail=the\ update\ worker\ log\ has\ the\ output\ of\ that\ step$ ]] ||
    fail "unhandled step not named: ${output##*$'\n'}"
set +e
output=$(unhandled_case die 2>&1)
set -e
[[ ${output##*$'\n'} == *'reason=the exact cause detail='* ]] || fail "die cause replaced by the unhandled record: ${output##*$'\n'}"
installer_calls=$(grep -c '/bin/bash "$TRUSTED_RELEASE_ROOT/install.sh"$' "$candidate")
[[ $installer_calls -ge 1 && $(grep -c '^    run_staged_installer env -i ' "$candidate") == "$installer_calls" ]] ||
    fail 'an installer call in update.sh does not keep its cause'

echo 'PASS: causal failure survives cleanup; legacy worker bound; busy/unsafe outcomes; typed preflight stop; initial record for a historical worker; typed scheduler finishing step; installer cause kept; unhandled step named; no retry or host mutation'

# The steps between the published snapshot and the installer (real-system check,
# 25 December 2026: an update stopped there and the panel knew no cause). The
# real lines run here; only the recovery program and the lock are stand-ins.
steps_root=$(mktemp -d)
trap 'rm -rf -- "$steps_root"' EXIT
sed -n '/^begin_update_step$/,/^if \[\[ \$BOOTSTRAP_PRE_LEDGER -eq 1 \]\]; then$/p' "$candidate" | sed -e '$d' \
    -e "s#^/usr/libexec/celikpanel/recovery #recovery #" > "$steps_root/steps.sh"
[[ $(grep -c '^ *|| fail_update_step ' "$steps_root/steps.sh") == 4 ]] || fail 'the steps before the installer were not found'
for name in begin_update_step end_update_step fail_update_step update_step_error_line read_database_migration_policy; do
    source <(extract "$name")
done
good_work=/var/lib/celikpanel/.release-db-migrations/$(printf 'c%.0s' {1..64})/work
long_token=$(printf 'Ab3%.0s' {1..14})
recovery() {
    local advice='The database transition could not be verified. Preserve this operation and its database evidence. The server owner can inspect the recovery runtime with sudo /usr/libexec/celikpanel/recovery runtime-status, then resume this same operation with sudo /usr/libexec/celikpanel/recovery recover. '
    case "$step:$1" in
        material:prepare-recovery-material)
            echo 'Recovery material could not be verified. Preserve this operation and its evidence; no alternative data was adopted.' >&2; return 4;;
        policy:database-policy) echo 'Recovery material could not be verified. Preserve this operation and its evidence; no alternative data was adopted.' >&2; return 4;;
        checker:prepare-update-database)
            echo 'Recovery database check: run snapshot quick check: context deadline exceeded' >&2
            echo "${advice}exit status 1" >&2; return 4;;
        killed:prepare-update-database) echo "${advice}the database step did not finish within 3 minutes and was stopped: signal: killed" >&2; return 4;;
        secret:prepare-update-database) echo "2026/12/25 10:00:00 refused: password=hunter2 for $long_token" >&2; return 4;;
        silent:prepare-update-database) return 4;;
        folder:prepare-update-database) echo /tmp/work;;
        *:database-policy) echo required;;
        *:prepare-update-database) echo "a note that is not an error" >&2; echo "$good_work";;
    esac
}
run_database_recovery_command() { recovery "$@"; }
publish_update_failure_observation() { :; }
run_steps() (
    set -euo pipefail
    step=$1 TMPDIR=$steps_root/tmp
    mkdir -p "$TMPDIR"
    export TMPDIR
    mutation_started=0 transaction_started=1 quiesce_abort_failed=0
    transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail= update_failure_code= update_step_errors=
    snapshot_name=fixture recovery_snapshot_manifest_sha=a recovery_candidate_manifest_sha=b TRUSTED_RELEASE_ROOT=/release
    exec {RELEASE_TRANSACTION_FD}</dev/null
    trap 'report_update_failure "$?" active' EXIT
    source "$steps_root/steps.sh"
    printf 'WORK=%s\n' "$isolated_database_work"
)
while IFS='|' read -r step reason detail; do
    status=0
    output=$(run_steps "$step" 2>&1) || status=$?
    [[ $status -ne 0 ]] || fail "$step: a failed step let the update go on"
    last=${output##*$'\n'}
    [[ $last == "!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=$reason"*" detail=the step (exit status "*") reported: $detail" ]] \
        || fail "$step: cause lost: $last"
    [[ -z $(ls -A "$steps_root/tmp") ]] || fail "$step: its error file stayed"
done <<'CASES'
material|recovery material could not be committed|Recovery material could not be verified. Preserve this operation and its evidence; no alternative data was adopted.
policy|database transition policy is unverified|Recovery material could not be verified. Preserve this operation and its evidence; no alternative data was adopted.
checker|isolated database preparation was not confirmed|run snapshot quick check: context deadline exceeded
killed|isolated database preparation was not confirmed|the database step did not finish within 3 minutes and was stopped: signal: killed
secret|isolated database preparation was not confirmed|refused: password=[hidden] for [hidden]
silent|isolated database preparation was not confirmed|no reason; the update worker log has its output
folder|isolated database preparation returned an invalid workspace|no reason; the update worker log has its output
CASES
output=$(run_steps good 2>&1) || fail "good steps were refused: $output"
[[ $output == *"WORK=$good_work"* && $output == *'a note that is not an error'* && $output != *CELIKPANEL_UPDATE_FAILURE* ]] || fail "good steps: $output"
[[ $(run_steps secret 2>&1 || true) == *'password=hunter2'* ]] || fail "the worker log lost the step's own output"
printf 'PASS: a step before the installer names its own cause\n'
