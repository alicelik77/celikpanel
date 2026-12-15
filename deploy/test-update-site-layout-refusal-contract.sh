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
#  - a folder that cannot be listed is refused (review A-M4 b);
#  - the check runs before anything is prepared (before the recovery runtime
#    is prepared and before the other first checks) and only on a new update;
#  - install.sh refuses the same server the same way, right after its root
#    check and before its first step, in plain words (review A-M4 c).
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
    # A folder that cannot be read: root reads every folder, so for root the
    # listing's failure is a stand-in (the real permission case runs below
    # for any other user).
    if [[ ${LAYOUT_FIND_FAILS:-0} == 1 ]]; then
        find() { echo "find: '$EARLIER_SITES_ROOT': Permission denied" >&2; return 1; }
    fi
    preflight_site_layout_before_recovery_runtime
    echo 'layout admitted' >&2
)
want='!! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged reason=update preflight step=site_layout class=check_failed: this version keeps websites in a new place and is installed on a newly installed server; this server holds folders of an earlier version, so the update did not start; the installed version and websites run unchanged; install the server anew detail='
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
# Review A-M4 (b): a folder whose listing fails is refused, never admitted.
mkdir "$work/unreadable"
LAYOUT_FIND_FAILS=1 refused "$work/unreadable" 'an earlier folder that cannot be listed'
if [[ $EUID -ne 0 ]]; then
    mkdir "$work/locked" && : > "$work/locked/.kept" && chmod 000 "$work/locked"
    refused "$work/locked" 'an earlier folder this user cannot read'
    chmod 700 "$work/locked"
else
    echo 'note: run as root; the real permission case runs for any other user' >&2
fi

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

# Review A-M4 (c): install.sh started on a server that still has the earlier
# folder refuses the same way, before it changes anything, in plain words
# (English and Turkish) with no path.
installer="$repo_root/install.sh"
grep -qx 'EARLIER_SITES_ROOT=/var/www/celikpanel/subscriptions' "$installer" ||
    fail 'the installer does not name the same earlier folder'
install_fixture() (
    set -euo pipefail
    source <(grep -E '^(c|die)\(\) \{.*\}$' "$installer")
    source <(awk -v header='bilingual() {' '$0 == header { inside=1 } inside { print } inside && $0 == "}" { exit }' "$installer")
    source <(awk -v header='refuse_earlier_site_layout() {' '$0 == header { inside=1 } inside { print } inside && $0 == "}" { exit }' "$installer")
    for name in c die bilingual refuse_earlier_site_layout; do
        declare -F "$name" >/dev/null || { echo "installer function $name is missing" >&2; exit 2; }
    done
    EARLIER_SITES_ROOT=$1
    if [[ ${LAYOUT_FIND_FAILS:-0} == 1 ]]; then
        find() { return 1; }
    fi
    refuse_earlier_site_layout
    echo 'install admitted' >&2
)
install_en='this version keeps websites in a new place and is installed on a newly installed server; this server was set up by an earlier version and still holds its earlier folders, so the installation did not start and nothing was changed; install the server anew'
install_tr='bu sürüm siteleri yeni bir yerde tutar ve yeni kurulmuş bir sunucuya kurulur; bu sunucuyu daha önceki bir sürüm kurdu ve onun eski klasörleri hâlâ duruyor, bu yüzden kurulum başlamadı ve hiçbir şey değiştirilmedi; sunucuyu yeniden kurun'
install_refused() {
    local status=0 output
    output=$(install_fixture "$1" 2>&1) || status=$?
    [[ $status == 1 && $output != *'install admitted'* ]] || fail "installer: $2 was admitted ($status): $output"
    [[ $output == *"ERROR / HATA: $install_en / $install_tr"* ]] || fail "installer: $2: the reason is not the plain one: $output"
    [[ $output != *"$work"* && $output != */var/www* ]] || fail "installer: $2: a path is in the refusal: $output"
}
install_admitted() {
    local output
    output=$(install_fixture "$1" 2>&1) || fail "installer: $2 was refused: $output"
    [[ $output == 'install admitted' ]] || fail "installer: $2: $output"
}
install_admitted "$work/absent" 'a server without the earlier folder'
install_admitted "$work/empty" 'an empty earlier folder'
install_refused "$work/numbered" 'a subscription folder'
install_refused "$work/hidden" 'a hidden entry'
[[ ! -L $work/link ]] || install_refused "$work/link" 'a link at the earlier name'
[[ ! -L $work/dangling ]] || install_refused "$work/dangling" 'a dangling link at the earlier name'
install_refused "$work/file" 'a file at the earlier name'
LAYOUT_FIND_FAILS=1 install_refused "$work/unreadable" 'an earlier folder that cannot be listed'
# Wiring: right after the root check, before the first step of the installer
# (the platform check, the signed-release lock, packages, users, folders).
root_check=$(grep -nxF '[ "$(/usr/bin/id -u)" -eq 0 ] || die "root olarak çalıştırın (sudo ./install.sh)"' "$installer" | cut -d: -f1)
install_call=$(grep -nx 'refuse_earlier_site_layout' "$installer" | cut -d: -f1)
[[ -n $root_check && $(grep -cx 'refuse_earlier_site_layout' "$installer") == 1 ]] || fail 'the installer check is not wired once'
[[ $install_call == $((root_check + 1)) ]] || fail "the installer check is not right after the root check: root=$root_check call=$install_call"
first_change=$(grep -nE '^(install |mkdir |useradd |acquire_first_install_signed_update_lock$|bootstrap_machine=)' "$installer" | head -1 | cut -d: -f1)
[[ -n $first_change && $install_call -lt $first_change ]] || fail "the installer check is not before the first step: call=$install_call first=$first_change"
if grep -nE 'EARLIER_SITES_ROOT' "$installer" | grep -vE '^[0-9]+:(EARLIER_SITES_ROOT=|    if \[\[ -L \$EARLIER_SITES_ROOT|    elif \[\[ -e \$EARLIER_SITES_ROOT|        entry=\$\(find "\$EARLIER_SITES_ROOT"|        \[\[ -d \$EARLIER_SITES_ROOT)'; then
    fail 'the installer uses the earlier folder beyond the refusal'
fi

echo 'PASS: an earlier numbered site folder refuses the update and the installer, typed and unchanged, before anything is prepared; nothing is converted'
