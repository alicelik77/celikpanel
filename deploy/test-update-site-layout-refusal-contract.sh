#!/usr/bin/env bash
# D-053: this version keeps every website in /var/www/celikpanel/sites/<domain>
# and is installed on a newly installed server; it converts nothing. Exercise
# the updater's real site-layout preflight with stand-ins for host actions
# only:
#  - a server whose earlier numbered folder has any entry (a folder, a hidden
#    file), is a link, or is not a folder is refused: typed
#    update_preflight_refused, step site_layout, state=unchanged, the failure
#    record written, no path in the line;
#  - a server without that folder, or with it empty, is admitted;
#  - the check runs before anything is prepared (before the recovery runtime
#    is prepared and before the other first checks) and only on a new update.
# Güncelleyicinin eski site düzeni ön denetimini sına: eski klasörde bir şey
# varsa tipli, değişmemiş ret; yoksa geçer; her şeyden önce çalışır.
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
candidate="$repo_root/update.sh"
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
extract() {
    awk -v header="$1() {" '$0 == header { inside=1 } inside { print } inside && $0 == "}" { exit }' "$candidate"
}
for name in die update_probe_diagnostic fail_update_preflight fail_before_active report_update_failure \
    publish_update_failure_observation preflight_site_layout_before_recovery_runtime; do
    source <(extract "$name")
    declare -F "$name" >/dev/null || fail "updater function $name is missing"
done
grep -qx 'EARLIER_SITES_ROOT=/var/www/celikpanel/subscriptions' "$candidate" ||
    fail 'the earlier folder is not the fixed numbered tree'
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

# Stand-ins for host actions only.
classify_durable_update_marker() { printf '%s\n' none; }
release_observation_worker_request() { printf '%s\n' 44444444444444444444444444444444; }
release_observation_publish_failure() { printf 'sidecar %s %s %s\n' "$1" "$2" "$3" >> "$work/trace"; }

layout_fixture() (
    set -euo pipefail
    EARLIER_SITES_ROOT=$1
    mutation_started=0 transaction_started=0 quiesce_abort_failed=0
    transaction_phase=none transaction_completion_verified=0 scheduler_restore_verified=0
    update_failure_reason= update_failure_detail='left over' update_failure_code= update_idle_probe_status=9 snapshot_name=
    trusted_release_commit=3333333333333333333333333333333333333333
    preflight_site_layout_before_recovery_runtime
    echo 'layout admitted' >&2
)
want='!! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged reason=update preflight step=site_layout class=check_failed: this version keeps websites in a new place and is installed on a newly installed server; this server still has websites in the earlier place, so nothing was changed and the websites keep running on the current version detail='
refused() {
    : > "$work/trace"
    local status=0 output last
    output=$(layout_fixture "$1" 2>&1) || status=$?
    last=${output##*$'\n'}
    [[ $status == 1 && $output != *'layout admitted'* ]] || fail "$2 was admitted: $output"
    [[ $last == "$want" ]] || fail "$2: typed refusal lost: $last"
    [[ $output != *"$work"* && $last != */var/www* ]] || fail "$2: a path is in the refusal: $output"
    [[ $(cat "$work/trace") == 'sidecar 44444444444444444444444444444444 3333333333333333333333333333333333333333 update_preflight_refused' ]] ||
        fail "$2: refusal not recorded: $(cat "$work/trace")"
}
admitted() {
    : > "$work/trace"
    local output
    output=$(layout_fixture "$1" 2>&1) || fail "$2 was refused: $output"
    [[ $output == 'layout admitted' && ! -s $work/trace ]] || fail "$2: $output / $(cat "$work/trace")"
}

admitted "$work/absent" 'a server without the earlier folder'
mkdir "$work/empty"
admitted "$work/empty" 'an empty earlier folder'
mkdir -p "$work/numbered/3/sites/7"
refused "$work/numbered" 'a subscription folder'
mkdir "$work/hidden" && : > "$work/hidden/.kept"
refused "$work/hidden" 'a hidden entry'
ln -s "$work/empty" "$work/link" 2>/dev/null || true
if [[ -L $work/link ]]; then
    refused "$work/link" 'a link at the earlier name'
    ln -s "$work/missing" "$work/dangling"
    refused "$work/dangling" 'a dangling link at the earlier name'
else
    # Git Bash on Windows copies instead of linking; the link cases run on Linux.
    echo 'note: this shell cannot make a symbolic link; the link cases were not run here' >&2
fi
: > "$work/file"
refused "$work/file" 'a file at the earlier name'

# Wiring: the check runs on a new update only, first, before the recovery
# runtime is prepared and before the other first checks.
line_of() { grep -nF -- "$1" "$candidate" | head -1 | cut -d: -f1; }
layout=$(line_of '    preflight_site_layout_before_recovery_runtime')
idle=$(line_of '    preflight_host_idle_before_recovery_runtime')
prepare=$(line_of '    prepare_independent_recovery_runtime')
marker=$(line_of 'if [[ $release_marker_count -eq 0 ]]; then')
[[ -n $layout && -n $idle && -n $prepare && -n $marker ]] || fail 'site layout check is not wired'
[[ $marker -lt $layout && $layout -lt $idle && $idle -lt $prepare ]] ||
    fail "site layout check is not first on a new update: marker=$marker layout=$layout idle=$idle prepare=$prepare"
[[ $(grep -c '^    preflight_site_layout_before_recovery_runtime$' "$candidate") == 1 ]] || fail 'site layout check wired more than once'
# Nothing in the updater converts or moves the earlier folders.
if grep -nE 'EARLIER_SITES_ROOT' "$candidate" | grep -vE '^[0-9]+:(EARLIER_SITES_ROOT=|    if \[\[ -L \$EARLIER_SITES_ROOT|    elif \[\[ -e \$EARLIER_SITES_ROOT|        entry=\$\(find "\$EARLIER_SITES_ROOT"|        \[\[ -d \$EARLIER_SITES_ROOT)'; then
    fail 'the earlier folder is used beyond the refusal'
fi

echo 'PASS: an earlier numbered site folder refuses the update, typed and unchanged, before anything is prepared; nothing is converted'
