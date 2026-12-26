#!/usr/bin/env bash
# Recover only an already-published, durable CelikPanel release transaction.
# This helper never creates a transaction and never removes a marker itself.
set -Eeuo pipefail

PATH=/usr/sbin:/usr/bin:/sbin:/bin
export PATH
umask 077

# Idle fast path (alpha.126; D-025 P0.2/P0.3). The native timer starts this
# runner about every 30 seconds. With nothing pending, the full path below
# verifies the selected recovery kit (several SHA-256 passes over ~45 MB, two
# Go and two bash starts) only to reach the same exit 0 as its "nothing
# pending" branch. Skip that work, using bash builtins only, when every
# condition below holds:
#   * a plain timer/boot run: no arguments, not the kit entry, root, and no
#     test switch other than the isolated contract root;
#   * the full path verified this boot, for this exact selected kit, less than
#     an hour ago (a stamp under /run that only the full path writes; /run is
#     empty after every boot, so each boot starts with a full verification);
#   * the release transaction root is absent, or holds exactly one regular
#     transaction.lock (no marker, no other name, no symbolic link);
#   * no runtime promotion is unfinished: recovery-promotions/v1/current is
#     absent, or holds exactly the committed intent.json and committed.json.
# Anything else, including unreadable or unexpected entries, falls through to
# the unchanged full path below (toward recovery, never away from it). The fast
# path never writes, never takes the lock and never starts a child.
# Boşta hızlı yol: bekleyen işlem yoksa ve tam doğrulama bu açılışta, bu kit için
# son bir saat içinde yapıldıysa yalnız bash yerleşikleriyle çıkılır; başka her
# durum değişmeyen tam yola düşer.
release_recovery_idle_fast_path() {
    local arguments=$1 testing=${CELIKPANEL_RELEASE_RECOVERY_TESTING:-0}
    local prefix= stamp_root stamp boot now format stamp_boot stamp_uptime
    local stamp_selection extra selection header line selected=none
    local transaction promotion entry
    local -a entries=()
    [[ $arguments -eq 0 && -z ${CELIKPANEL_RECOVERY_RUNTIME_ROOT:-} && $EUID -eq 0 ]] ||
        return 1
    case "$testing" in
        0|'') ;;
        1)
            prefix=${CELIKPANEL_RELEASE_RECOVERY_TEST_ROOT:-}
            [[ $prefix == /?* && $prefix != */ && $prefix != *'/../'* &&
               $prefix != */.. && $prefix != *'/./'* && -d $prefix && ! -L $prefix ]] ||
                return 1
            ;;
        *) return 1 ;;
    esac

    stamp_root=$prefix/run/celikpanel-release-recovery
    stamp=$stamp_root/idle-verified
    [[ -d $stamp_root && ! -L $stamp_root && -O $stamp_root &&
       -f $stamp && ! -L $stamp && -O $stamp ]] || return 1
    read -r boot < /proc/sys/kernel/random/boot_id || return 1
    read -r now extra < /proc/uptime || return 1
    now=${now%%.*}
    extra=
    read -r format stamp_boot stamp_uptime stamp_selection extra < "$stamp" || return 1
    [[ $format == celikpanel-release-recovery-idle-v1 && -z $extra &&
       $boot =~ ^[0-9a-f-]{36}$ && $stamp_boot == "$boot" &&
       $now =~ ^[0-9]{1,12}$ && $stamp_uptime =~ ^[0-9]{1,12}$ ]] || return 1
    (( 10#$now >= 10#$stamp_uptime && 10#$now - 10#$stamp_uptime < 3600 )) || return 1

    selection=$prefix/var/lib/celikpanel-release-state/recovery-runtime.v1
    if [[ -e $selection || -L $selection ]]; then
        [[ -f $selection && ! -L $selection ]] || return 1
        { read -r header && read -r line; } < "$selection" || return 1
        [[ $header == format=celikpanel-recovery-selection-v1 &&
           $line =~ ^runtime=[0-9a-f]{64}$ ]] || return 1
        selected=${line#runtime=}
    fi
    [[ $stamp_selection == "$selected" ]] || return 1

    shopt -s nullglob dotglob
    transaction=$prefix/var/lib/celikpanel-release-transaction
    if [[ -e $transaction || -L $transaction ]]; then
        [[ -d $transaction && ! -L $transaction ]] || return 1
        entries=("$transaction"/*)
        [[ ${#entries[@]} -eq 1 && ${entries[0]} == "$transaction/transaction.lock" &&
           -f ${entries[0]} && ! -L ${entries[0]} ]] || return 1
    fi
    promotion=$prefix/var/lib/celikpanel-release-state/recovery-promotions/v1/current
    if [[ -e $promotion || -L $promotion ]]; then
        # A committed promotion stays in "current" until the next promotion
        # archives it, and the full path reports it as not pending. A receipt
        # temporary, a missing receipt or any other name is unfinished.
        [[ -d $promotion && ! -L $promotion ]] || return 1
        entries=("$promotion"/*)
        [[ ${#entries[@]} -eq 2 ]] || return 1
        for entry in committed.json intent.json; do
            [[ ${entries[0]} == "$promotion/$entry" || ${entries[1]} == "$promotion/$entry" ]] ||
                return 1
            [[ -f $promotion/$entry && ! -L $promotion/$entry ]] || return 1
        done
    fi
    return 0
}
if release_recovery_idle_fast_path "$#"; then
    exit 0
fi
shopt -u nullglob dotglob
unset -f release_recovery_idle_fast_path

TRANSACTION_ROOT=/var/lib/celikpanel-release-transaction
RELEASES_ROOT=/var/backups/celikpanel/releases
SNAPSHOT_ROOT=/var/backups/celikpanel/update-snapshots
TRUST_ANCHOR=/
EXPECTED_UID=0
EXPECTED_GID=0
TEST_ROOT=
RECOVERY_RUNNER=/usr/libexec/celikpanel/release-recovery
RECOVERY_SERVICE=/etc/systemd/system/celikpanel-release-recovery.service
RECOVERY_TIMER=/etc/systemd/system/celikpanel-release-recovery.timer
START_GUARD=/usr/libexec/celikpanel/release-transaction-start-guard
AGENT_DROPIN=/etc/systemd/system/celikpanel-agent.service.d/10-release-transaction-guard.conf
PANEL_DROPIN=/etc/systemd/system/celikpanel-panel.service.d/10-release-transaction-guard.conf
FOUNDATION_MANIFEST=/var/lib/celikpanel-release-state/recovery-foundation.v1
SYSTEMCTL_BIN=/usr/bin/systemctl
JOURNALCTL_BIN=/usr/bin/journalctl
VERIFY_FINAL_STATE=0
EXPECTED_FINAL_VERSION=
EXPECTED_FINAL_COMMIT=
EXPECTED_FINAL_SEQUENCE=
OWNER_RETRY_SNAPSHOT=
DISPATCH_BUDGET_ROOT=/var/lib/celikpanel-release-state/recovery-dispatch/v1
# The admitted attempt of this invocation (1-3 or owner) and whether the timer
# admits another automatic one after it fails. Guidance only, never authority.
DISPATCH_ATTEMPT=
# Automatic receipts (0-3) that existed when this invocation was admitted.
DISPATCH_AUTOMATIC_USED=
RECOVERY_RETRY_SCHEDULED=0
# The last admitted attempt (the third automatic one or an owner retry) failed:
# the next timer run records the pause and prints the owner's retry command.
RECOVERY_PAUSE_PENDING=0

case $# in
    0) ;;
    3)
        [[ $1 == --owner-retry && $2 == --snapshot &&
           $3 =~ ^[0-9]{8}T[0-9]{6}Z-from-unknown-to-[0-9a-f]{40}-[0-9a-f]{32}$ ]] || {
            echo "!! unsupported owner recovery retry" >&2; exit 1;
        }
        OWNER_RETRY_SNAPSHOT=$3
        ;;
    7)
        [[ $1 == --verify-final-state && $2 == --expected-version &&
           $4 == --expected-commit && $6 == --expected-sequence ]] || {
            echo '!! unsupported release recovery argument tuple' >&2
            exit 1
        }
        VERIFY_FINAL_STATE=1
        EXPECTED_FINAL_VERSION=$3
        EXPECTED_FINAL_COMMIT=$5
        EXPECTED_FINAL_SEQUENCE=$7
        ;;
    *)
        echo '!! release recovery accepts only its fixed recovery or final-proof arguments' >&2
        exit 1
        ;;
esac
if [[ $VERIFY_FINAL_STATE == 1 ]]; then
    [[ $EXPECTED_FINAL_VERSION =~ ^v[0-9A-Za-z.-]+$ &&
       $EXPECTED_FINAL_COMMIT =~ ^[0-9a-f]{40}$ &&
       $EXPECTED_FINAL_SEQUENCE =~ ^[1-9][0-9]*$ &&
       ${#EXPECTED_FINAL_SEQUENCE} -le 19 ]] || {
        echo '!! release recovery final-proof identity is invalid' >&2
        exit 1
    }
fi

# A selected independent kit is a durable capability, not an optional hint.
# Corrupt/missing selected material must not fall back to candidate scripts.
# Before first enrollment historical installations retain their exact runner.
RECOVERY_CODE_ROOT=${CELIKPANEL_RECOVERY_RUNTIME_ROOT:-}
if [[ -z $RECOVERY_CODE_ROOT && ${CELIKPANEL_RELEASE_RECOVERY_TESTING:-0} != 1 &&
      ( -e /var/lib/celikpanel-release-state/recovery-runtime.v1 ||
        -L /var/lib/celikpanel-release-state/recovery-runtime.v1 ) ]]; then
    if [[ $VERIFY_FINAL_STATE == 1 ]]; then
        exec /usr/libexec/celikpanel/recovery "$@"
    fi
    if [[ -n $OWNER_RETRY_SNAPSHOT ]]; then
        exec /usr/libexec/celikpanel/recovery recover --retry --snapshot "$OWNER_RETRY_SNAPSHOT"
    fi
    exec /usr/libexec/celikpanel/recovery recover
fi
if [[ -n $RECOVERY_CODE_ROOT ]]; then
    [[ $RECOVERY_CODE_ROOT =~ ^/usr/libexec/celikpanel/recovery-runtimes/v1/[0-9a-f]{64}$ &&
       $(readlink -e -- "${BASH_SOURCE[0]}") == "$RECOVERY_CODE_ROOT/deploy/recovery/runtime-entry.sh" ]] || {
        echo '!! independent recovery entry is not the selected installed kit' >&2
        exit 1
    }
fi
readonly RECOVERY_CODE_ROOT

# Tests exercise the real classifier and dispatcher in an isolated root.  The
# installed systemd unit has a fixed, empty environment and can never select it.
if [[ ${CELIKPANEL_RELEASE_RECOVERY_TESTING:-0} == 1 ]]; then
    TEST_ROOT=${CELIKPANEL_RELEASE_RECOVERY_TEST_ROOT:-}
    [[ $TEST_ROOT == /* && $TEST_ROOT != / && $TEST_ROOT != *'/../'* &&
       $TEST_ROOT != */.. && -d $TEST_ROOT && ! -L $TEST_ROOT ]] \
        || { echo '!! unsafe release recovery test root' >&2; exit 1; }
    TEST_ROOT=$(readlink -e -- "$TEST_ROOT") \
        || { echo '!! cannot canonicalize release recovery test root' >&2; exit 1; }
    TRANSACTION_ROOT=$TEST_ROOT/var/lib/celikpanel-release-transaction
    DISPATCH_BUDGET_ROOT=$TEST_ROOT$DISPATCH_BUDGET_ROOT
    RELEASES_ROOT=$TEST_ROOT/var/backups/celikpanel/releases
    SNAPSHOT_ROOT=$TEST_ROOT/var/backups/celikpanel/update-snapshots
    TRUST_ANCHOR=$TEST_ROOT
    EXPECTED_UID=$(id -u)
    EXPECTED_GID=$(id -g)
    RECOVERY_RUNNER=$TEST_ROOT$RECOVERY_RUNNER
    RECOVERY_SERVICE=$TEST_ROOT$RECOVERY_SERVICE
    RECOVERY_TIMER=$TEST_ROOT$RECOVERY_TIMER
    START_GUARD=$TEST_ROOT$START_GUARD
    AGENT_DROPIN=$TEST_ROOT$AGENT_DROPIN
    PANEL_DROPIN=$TEST_ROOT$PANEL_DROPIN
    FOUNDATION_MANIFEST=$TEST_ROOT$FOUNDATION_MANIFEST
    SYSTEMCTL_BIN=$TEST_ROOT/usr/bin/systemctl
    JOURNALCTL_BIN=$TEST_ROOT/usr/bin/journalctl
fi
unset CELIKPANEL_RELEASE_RECOVERY_TESTING CELIKPANEL_RELEASE_RECOVERY_TEST_ROOT
readonly PATH TRANSACTION_ROOT RELEASES_ROOT SNAPSHOT_ROOT TRUST_ANCHOR \
    EXPECTED_UID EXPECTED_GID TEST_ROOT RECOVERY_RUNNER RECOVERY_SERVICE \
    RECOVERY_TIMER START_GUARD AGENT_DROPIN PANEL_DROPIN FOUNDATION_MANIFEST \
    SYSTEMCTL_BIN JOURNALCTL_BIN VERIFY_FINAL_STATE EXPECTED_FINAL_VERSION \
    EXPECTED_FINAL_COMMIT EXPECTED_FINAL_SEQUENCE OWNER_RETRY_SNAPSHOT DISPATCH_BUDGET_ROOT

die() {
    echo "!! $*" >&2
    exit 1
}

# Called only where the full path has just verified "nothing pending" for a
# plain timer/boot run. It records this boot, the uptime and the selected kit
# that the Go launcher verified before this entry ran, so the idle fast path
# above can skip the next runs for up to an hour. Writing is best effort: a
# missing or unwritable stamp only means the next run is a full one again. A
# full verification that fails writes nothing, so every following run stays a
# full, failing one (the unit stays failed) until the cause is fixed.
# Tam yol "bekleyen işlem yok" sonucunu doğruladığında /run altına damga yazar;
# başarısız doğrulama damga yazmaz, birim her çalışmada başarısız kalır.
record_idle_verification() {
    local root=$TEST_ROOT/run/celikpanel-release-recovery selection selected=none
    local boot now header line tmp
    [[ $VERIFY_FINAL_STATE == 0 && -z $OWNER_RETRY_SNAPSHOT && $EUID -eq 0 ]] || return 0
    selection=$TEST_ROOT/var/lib/celikpanel-release-state/recovery-runtime.v1
    if [[ -e $selection || -L $selection ]]; then
        [[ -f $selection && ! -L $selection ]] || return 0
        { read -r header && read -r line; } < "$selection" 2>/dev/null || return 0
        [[ $header == format=celikpanel-recovery-selection-v1 &&
           $line =~ ^runtime=[0-9a-f]{64}$ ]] || return 0
        selected=${line#runtime=}
    fi
    # The kit entry stamps only the kit that the launcher verified and executed.
    # Historical runners without a kit stamp only a state without a selection.
    if [[ -n $RECOVERY_CODE_ROOT ]]; then
        [[ ${RECOVERY_CODE_ROOT##*/} == "$selected" ]] || return 0
    elif [[ -z $TEST_ROOT && $selected != none ]]; then
        return 0
    fi
    read -r boot < /proc/sys/kernel/random/boot_id 2>/dev/null || return 0
    read -r now _ < /proc/uptime 2>/dev/null || return 0
    now=${now%%.*}
    [[ $boot =~ ^[0-9a-f-]{36}$ && $now =~ ^[0-9]{1,12}$ ]] || return 0
    if [[ ! -e $root && ! -L $root ]]; then
        mkdir -m 0700 -- "$root" 2>/dev/null || return 0
    fi
    [[ -d $root && ! -L $root && -O $root ]] || return 0
    tmp=$root/.idle-verified.$BASHPID
    if ! printf '%s %s %s %s\n' celikpanel-release-recovery-idle-v1 \
            "$boot" "$now" "$selected" 2>/dev/null >"$tmp" ||
       ! mv -fT -- "$tmp" "$root/idle-verified" 2>/dev/null; then
        rm -f -- "$tmp" 2>/dev/null || true
    fi
    return 0
}

validate_trusted_directory_chain() {
    local path=$1 current parent canonical owner group mode permissions
    [[ $path == /* ]] || die "trusted path must be absolute: $path"
    current=$path
    while true; do
        [[ -d $current && ! -L $current ]] \
            || die "trusted directory is missing or symbolic: $current"
        canonical=$(readlink -e -- "$current") \
            || die "cannot canonicalize trusted directory: $current"
        [[ $canonical == "$current" ]] \
            || die "trusted directory contains an alias: $current"
        read -r owner group mode < <(stat -Lc '%u %g %a' -- "$current") \
            || die "cannot inspect trusted directory: $current"
        [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" ]] \
            || die "trusted directory has an unexpected owner: $current"
        permissions=$((8#$mode))
        (( (permissions & 0022) == 0 )) \
            || die "trusted directory is group/other writable: $current"
        [[ $current == "$TRUST_ANCHOR" ]] && break
        parent=$(dirname -- "$current")
        [[ $parent != "$current" ]] \
            || die "trusted directory escaped its anchor: $path"
        case "$TRUST_ANCHOR" in
            /) [[ $parent == /* ]] || die "trusted directory escaped root: $path" ;;
            *) [[ $parent == "$TRUST_ANCHOR" || $parent == "$TRUST_ANCHOR/"* ]] \
                   || die "trusted directory escaped its test anchor: $path" ;;
        esac
        current=$parent
    done
}

validate_transaction_root_and_lock() {
    local owner group mode links size
    validate_trusted_directory_chain "$TRANSACTION_ROOT"
    read -r owner group mode < <(stat -Lc '%u %g %a' -- "$TRANSACTION_ROOT") \
        || die 'cannot inspect release transaction root'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" && $mode == 700 ]] \
        || die 'release transaction root must be owned by the trusted principal and mode 0700'
    [[ -f $TRANSACTION_ROOT/transaction.lock &&
       ! -L $TRANSACTION_ROOT/transaction.lock ]] \
        || die 'release transaction lock is missing or unsafe'
    read -r owner group mode links size \
        < <(stat -Lc '%u %g %a %h %s' -- "$TRANSACTION_ROOT/transaction.lock") \
        || die 'cannot inspect release transaction lock'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" &&
       $mode == 600 && $links == 1 && $size == 0 ]] \
        || die 'release transaction lock metadata is unsafe'
}

acquire_transaction_lock() {
    local path_identity fd_identity
    [[ ! -e "/proc/$BASHPID/fd/9" ]] \
        || die 'release recovery fixed transaction descriptor is already open'
    path_identity=$(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") \
        || die 'cannot identify release transaction lock'
    exec 9<>"$TRANSACTION_ROOT/transaction.lock"
    TRANSACTION_FD=9
    fd_identity=$(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/9") \
        || die 'cannot identify opened release transaction lock'
    [[ $path_identity == "$fd_identity" ]] \
        || die 'release transaction lock changed while opening'
    if ! flock -n -x "$TRANSACTION_FD"; then
        exec 9>&-
        unset TRANSACTION_FD
        return 1
    fi
}

verify_held_transaction_lock() {
    local path_identity fd_identity probe_fd probe_rc
    local label sequence kind advisory access remainder
    local -a lock_rows=()
    path_identity=$(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") ||
        die 'cannot identify fixed transaction lock path'
    fd_identity=$(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/$TRANSACTION_FD") ||
        die 'cannot identify held transaction lock descriptor'
    [[ $path_identity == "$fd_identity" ]] ||
        die 'held descriptor does not name the fixed transaction lock'
    mapfile -t lock_rows < <(grep '^lock:' "/proc/$BASHPID/fdinfo/$TRANSACTION_FD" 2>/dev/null || true)
    [[ ${#lock_rows[@]} -eq 1 ]] || die 'held descriptor has no exact single flock record'
    read -r label sequence kind advisory access remainder <<< "${lock_rows[0]}"
    [[ $label == lock: && $sequence =~ ^[0-9]+:$ && $kind == FLOCK &&
       $advisory == ADVISORY && $access == WRITE && -n $remainder ]] ||
        die 'held descriptor flock record is not exclusive'
    exec {probe_fd}<>"$TRANSACTION_ROOT/transaction.lock" ||
        die 'cannot open independent transaction lock probe'
    probe_rc=0
    flock -n -x "$probe_fd" || probe_rc=$?
    exec {probe_fd}>&-
    [[ $probe_rc -eq 1 ]] || die 'held transaction lock is not independently exclusive'
}

release_transaction_lock() {
    flock -u "$TRANSACTION_FD" || die 'cannot release transaction lock'
    exec 9>&-
    unset TRANSACTION_FD
}

read_canonical_marker() {
    local marker_name=$1 marker owner group mode links size token operation snapshot
    local -a lines=()
    marker=$TRANSACTION_ROOT/$marker_name
    [[ -f $marker && ! -L $marker ]] \
        || die "transaction marker is missing or unsafe: $marker_name"
    read -r owner group mode links size < <(stat -Lc '%u %g %a %h %s' -- "$marker") \
        || die "cannot inspect transaction marker: $marker_name"
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" &&
       $mode == 600 && $links == 1 && $size -gt 0 && $size -le 512 ]] \
        || die "transaction marker metadata is unsafe: $marker_name"
    mapfile -t lines < "$marker"
    [[ ${#lines[@]} -eq 4 && ${lines[0]} == version=1 ]] \
        || die "transaction marker is not canonical: $marker_name"
    token=${lines[1]#token=}
    operation=${lines[2]#operation=}
    snapshot=${lines[3]#snapshot=}
    [[ ${lines[1]} == "token=$token" && $token =~ ^[0-9a-f]{64}$ ]] \
        || die "transaction marker token is malformed: $marker_name"
    [[ ${lines[2]} == "operation=$operation" &&
       ( $operation == update || $operation == rollback ) ]] \
        || die "transaction marker operation is malformed: $marker_name"
    [[ ${lines[3]} == "snapshot=$snapshot" &&
       $snapshot =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$ ]] \
        || die "transaction marker snapshot is malformed: $marker_name"
    cmp -s -- "$marker" <(printf 'version=1\ntoken=%s\noperation=%s\nsnapshot=%s\n' \
        "$token" "$operation" "$snapshot") \
        || die "transaction marker bytes are not canonical: $marker_name"
    MARKER_TOKEN=$token
    MARKER_OPERATION=$operation
    MARKER_SNAPSHOT=$snapshot
}

classify_transaction() {
    local entry name marker_count=0
    local quiesce=0 active=0 completion=0 scheduler=0
    while IFS= read -r -d '' entry; do
        name=$(basename -- "$entry")
        case "$name" in
            transaction.lock) ;;
            quiesce.pending) quiesce=1; marker_count=$((marker_count + 1)) ;;
            active) active=1; marker_count=$((marker_count + 1)) ;;
            completion.pending) completion=1; marker_count=$((marker_count + 1)) ;;
            scheduler-restore.pending) scheduler=1; marker_count=$((marker_count + 1)) ;;
            *) die "unexpected release transaction entry: $name" ;;
        esac
    done < <(find "$TRANSACTION_ROOT" -xdev -mindepth 1 -maxdepth 1 -print0)

    if [[ $marker_count -eq 0 ]]; then
        TRANSACTION_PHASE=none
        MARKER_TOKEN=
        MARKER_OPERATION=
        MARKER_SNAPSHOT=
        return 0
    fi
    if [[ $quiesce -eq 1 && $marker_count -eq 1 ]]; then
        TRANSACTION_PHASE=quiesce
        read_canonical_marker quiesce.pending
        [[ $MARKER_OPERATION == update ]] \
            || die 'quiesce recovery is defined only for updates'
        return 0
    fi
    if [[ $active -eq 1 && $marker_count -eq 1 ]]; then
        TRANSACTION_PHASE=active
        read_canonical_marker active
        return 0
    fi
    if [[ $completion -eq 1 && $marker_count -eq 1 ]]; then
        TRANSACTION_PHASE=completion
        read_canonical_marker completion.pending
        return 0
    fi
    if [[ $completion -eq 1 && $scheduler -eq 1 && $marker_count -eq 2 ]]; then
        TRANSACTION_PHASE=completion-scheduler
        cmp -s -- "$TRANSACTION_ROOT/completion.pending" \
            "$TRANSACTION_ROOT/scheduler-restore.pending" \
            || die 'completion and scheduler markers do not describe the same transaction'
        read_canonical_marker completion.pending
        return 0
    fi
    if [[ $scheduler -eq 1 && $marker_count -eq 1 ]]; then
        TRANSACTION_PHASE=scheduler
        read_canonical_marker scheduler-restore.pending
        return 0
    fi
    die 'durable release transaction topology is ambiguous'
}

validate_immutable_release() {
    local root=$1 expected_commit=$2 canonical relative entry owner group mode links permissions
    local version commit tree
    canonical=$(readlink -e -- "$root") || die 'retained recovery release is unavailable'
    [[ $canonical == "$root" && $canonical == "$RELEASES_ROOT/"* ]] \
        || die 'retained recovery release is outside immutable storage'
    relative=${canonical#"$RELEASES_ROOT/"}
    [[ $relative =~ ^[0-9a-f]{12}-[0-9a-f]{24}$ &&
       ${relative:0:12} == "${expected_commit:0:12}" ]] \
        || die 'retained recovery release basename does not match the transaction target'
    validate_trusted_directory_chain "$canonical"
    read -r owner group mode < <(stat -Lc '%u %g %a' -- "$canonical") \
        || die 'cannot inspect retained recovery release root'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" && $mode == 700 ]] \
        || die 'retained recovery release root metadata is unsafe'
    if find "$canonical" -xdev -type l -print -quit | grep -q .; then
        die 'retained recovery release contains a symbolic link'
    fi
    if find "$canonical" -xdev ! -type d ! -type f -print -quit | grep -q .; then
        die 'retained recovery release contains a special filesystem object'
    fi
    while IFS= read -r -d '' entry; do
        read -r owner group mode links < <(stat -Lc '%u %g %a %h' -- "$entry") \
            || die "cannot inspect retained recovery release entry: $entry"
        [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" ]] \
            || die "retained recovery release entry has an unexpected owner: $entry"
        permissions=$((8#$mode))
        (( (permissions & 0022) == 0 )) \
            || die "retained recovery release entry is group/other writable: $entry"
        [[ -d $entry || $links == 1 ]] \
            || die "retained recovery release file has multiple links: $entry"
    done < <(find "$canonical" -xdev -mindepth 1 -print0)
    [[ ! -e $canonical/.git && ! -L $canonical/.git ]] \
        || die 'retained recovery release is a mutable checkout'
    [[ -f $canonical/SHA256SUMS && ! -L $canonical/SHA256SUMS ]] \
        || die 'retained recovery release checksum manifest is missing'
    (
        cd "$canonical"
        LC_ALL=C find . -xdev -type f ! -path './SHA256SUMS' -print0 \
            | LC_ALL=C sort -z \
            | xargs -0 sha256sum \
            | cmp -s - SHA256SUMS
    ) || die 'retained recovery release checksum verification failed'
    for entry in release.version release.commit release.tree install.sh update.sh rollback.sh \
        bin/panel bin/agent deploy/release-transaction-guard.sh \
        deploy/release-transaction-start-guard.sh deploy/panel-tls-snapshot.sh \
        deploy/release-recovery-runner.sh deploy/release-recovery-foundation.sh \
        deploy/release-recovery.protocol deploy/release-sequence-policy \
        deploy/systemd/celikpanel-release-recovery.service \
        deploy/systemd/celikpanel-release-recovery.timer; do
        [[ -f $canonical/$entry && ! -L $canonical/$entry ]] \
            || die "retained recovery release is missing $entry"
    done
    cmp -s -- "$canonical/deploy/release-recovery.protocol" \
        <(printf '%s\n' format=celikpanel-release-recovery-protocol-v1 protocol=1) \
        || die 'retained recovery release protocol is unsupported or noncanonical'
    [[ -x $canonical/install.sh && -x $canonical/update.sh &&
       -x $canonical/rollback.sh && -x $canonical/bin/panel &&
       -x $canonical/bin/agent ]] \
        || die 'retained recovery release executables are unsafe'
    version=$(tr -d '[:space:]' < "$canonical/release.version")
    commit=$(tr -d '[:space:]' < "$canonical/release.commit")
    tree=$(tr -d '[:space:]' < "$canonical/release.tree")
    [[ $version == 1 && $commit == "$expected_commit" &&
       ( $tree =~ ^[0-9a-f]{40}$ || $tree =~ ^[0-9a-f]{64}$ ) ]] \
        || die 'retained recovery release provenance does not match the transaction'
    VALIDATED_RELEASE_TREE=$tree
    # SHA256SUMS was just regenerated from every payload byte and compared
    # exactly. Bind duplicate retained releases from that canonical manifest
    # without rereading the archive-sized payload a second or third time.
    VALIDATED_RELEASE_PAYLOAD_DIGEST=$(
        sed '/  \.\/release\.created-at-utc$/d' "$canonical/SHA256SUMS" | sha256sum
    ) || die 'cannot bind retained recovery release payload'
    VALIDATED_RELEASE_PAYLOAD_DIGEST=${VALIDATED_RELEASE_PAYLOAD_DIGEST%% *}
    [[ $VALIDATED_RELEASE_PAYLOAD_DIGEST =~ ^[0-9a-f]{64}$ ]] \
        || die 'retained recovery release payload digest is invalid'
}

find_exact_release() {
    local target_commit=$1 candidate selected= expected_tree= expected_payload=
    local -a candidates=()
    [[ -d $RELEASES_ROOT && ! -L $RELEASES_ROOT ]] \
        || die 'retained release storage is missing or unsafe'
    validate_trusted_directory_chain "$RELEASES_ROOT"
    while IFS= read -r -d '' candidate; do
        candidates+=("$candidate")
    done < <(find "$RELEASES_ROOT" -xdev -mindepth 1 -maxdepth 1 \
        -name "${target_commit:0:12}-*" -print0 | LC_ALL=C sort -z)
    [[ ${#candidates[@]} -gt 0 ]] \
        || die 'no retained release matches the transaction target'
    for candidate in "${candidates[@]}"; do
        [[ -d $candidate && ! -L $candidate ]] \
            || die 'matching retained release candidate is not a safe directory'
        validate_immutable_release "$candidate" "$target_commit"
        if [[ -z $selected ]]; then
            selected=$candidate
            expected_tree=$VALIDATED_RELEASE_TREE
            expected_payload=$VALIDATED_RELEASE_PAYLOAD_DIGEST
        else
            [[ $VALIDATED_RELEASE_TREE == "$expected_tree" &&
               $VALIDATED_RELEASE_PAYLOAD_DIGEST == "$expected_payload" ]] \
                || die 'retained releases for the target have conflicting payloads'
        fi
    done
    RECOVERY_RELEASE=$selected
}

read_foundation_manifest() {
    local owner group mode links size protocol_sha
    local -a lines=()
    validate_trusted_directory_chain "$(dirname -- "$FOUNDATION_MANIFEST")"
    [[ -f $FOUNDATION_MANIFEST && ! -L $FOUNDATION_MANIFEST ]] \
        || die 'recovery foundation manifest is missing or unsafe'
    read -r owner group mode links size \
        < <(stat -Lc '%u %g %a %h %s' -- "$FOUNDATION_MANIFEST") \
        || die 'cannot inspect recovery foundation manifest'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" &&
       $mode == 600 && $links == 1 && $size -gt 0 && $size -le 2048 ]] \
        || die 'recovery foundation manifest metadata is unsafe'
    mapfile -t lines < "$FOUNDATION_MANIFEST"
    [[ ${#lines[@]} -eq 12 &&
       ${lines[0]} == format=celikpanel-release-recovery-foundation-v1 &&
       ${lines[1]} == protocol=1 &&
       ${lines[2]} =~ ^sequence=[1-9][0-9]*$ &&
       ${lines[3]} =~ ^release-version=v[0-9A-Za-z.-]+$ &&
       ${lines[4]} =~ ^release-commit=[0-9a-f]{40}$ &&
       ${lines[5]} =~ ^runner-sha256=[0-9a-f]{64}$ &&
       ${lines[6]} =~ ^service-sha256=[0-9a-f]{64}$ &&
       ${lines[7]} =~ ^timer-sha256=[0-9a-f]{64}$ &&
       ${lines[8]} =~ ^start-guard-sha256=[0-9a-f]{64}$ &&
       ${lines[9]} =~ ^agent-dropin-sha256=[0-9a-f]{64}$ &&
       ${lines[10]} =~ ^panel-dropin-sha256=[0-9a-f]{64}$ &&
       ${lines[11]} =~ ^protocol-sha256=[0-9a-f]{64}$ ]] \
        || die 'recovery foundation manifest identity is noncanonical'
    FOUNDATION_TARGET_SEQUENCE=${lines[2]#sequence=}
    FOUNDATION_TARGET_VERSION=${lines[3]#release-version=}
    FOUNDATION_TARGET_COMMIT=${lines[4]#release-commit=}
    FOUNDATION_RUNNER_SHA=${lines[5]#runner-sha256=}
    FOUNDATION_SERVICE_SHA=${lines[6]#service-sha256=}
    FOUNDATION_TIMER_SHA=${lines[7]#timer-sha256=}
    FOUNDATION_GUARD_SHA=${lines[8]#start-guard-sha256=}
    FOUNDATION_AGENT_DROPIN_SHA=${lines[9]#agent-dropin-sha256=}
    FOUNDATION_PANEL_DROPIN_SHA=${lines[10]#panel-dropin-sha256=}
    FOUNDATION_PROTOCOL_SHA=${lines[11]#protocol-sha256=}
    protocol_sha=$(printf '%s\n' format=celikpanel-release-recovery-protocol-v1 protocol=1 | sha256sum) ||
        die 'cannot identify the fixed recovery protocol'
    protocol_sha=${protocol_sha%% *}
    [[ $FOUNDATION_PROTOCOL_SHA == "$protocol_sha" ]] ||
        die 'foundation protocol digest is unsupported'
}

verify_installed_foundation_file() {
    local path=$1 expected_mode=$2 expected_sha=$3 owner group mode links actual_sha
    validate_trusted_directory_chain "$(dirname -- "$path")"
    [[ -f $path && ! -L $path ]] || die "installed foundation file is missing or unsafe: $path"
    read -r owner group mode links < <(stat -Lc '%u %g %a %h' -- "$path") ||
        die "cannot inspect installed foundation file: $path"
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" &&
       $mode == "${expected_mode#0}" && $links == 1 ]] ||
        die "installed foundation file metadata mismatch: $path"
    actual_sha=$(sha256sum -- "$path") || die "cannot hash installed foundation file: $path"
    actual_sha=${actual_sha%% *}
    [[ $actual_sha == "$expected_sha" ]] || die "installed foundation file digest mismatch: $path"
}

verify_installed_foundation_systemd() {
    local unit path expected reload dropins
    for unit in celikpanel-release-recovery.service celikpanel-release-recovery.timer; do
        [[ $("$SYSTEMCTL_BIN" show --property=LoadState --value "$unit") == loaded ]] ||
            die "$unit is not loaded"
        path=$("$SYSTEMCTL_BIN" show --property=FragmentPath --value "$unit") ||
            die "cannot inspect $unit fragment path"
        if [[ $unit == *.service ]]; then expected=$RECOVERY_SERVICE; else expected=$RECOVERY_TIMER; fi
        [[ $path == "$expected" ]] || die "$unit fragment path is not exact"
        reload=$("$SYSTEMCTL_BIN" show --property=NeedDaemonReload --value "$unit") ||
            die "cannot inspect $unit reload state"
        [[ $reload == no ]] || die "$unit has unconsumed on-disk changes"
        dropins=$("$SYSTEMCTL_BIN" show --property=DropInPaths --value "$unit") ||
            die "cannot inspect $unit drop-in paths"
        [[ -z $dropins ]] || die "$unit has an unverified systemd drop-in"
    done
    [[ $("$SYSTEMCTL_BIN" is-enabled celikpanel-release-recovery.service 2>/dev/null || true) == enabled &&
       $("$SYSTEMCTL_BIN" is-enabled celikpanel-release-recovery.timer 2>/dev/null || true) == enabled ]] ||
        die 'recovery units are not durably enabled'
    "$SYSTEMCTL_BIN" is-active --quiet celikpanel-release-recovery.timer ||
        die 'recovery timer is not active'
}

verify_installed_foundation_final() {
    [[ ! -e ${FOUNDATION_MANIFEST}.intent && ! -L ${FOUNDATION_MANIFEST}.intent ]] ||
        die 'foundation publication intent is still pending'
    read_foundation_manifest
    [[ $FOUNDATION_TARGET_VERSION == "$EXPECTED_FINAL_VERSION" &&
       $FOUNDATION_TARGET_COMMIT == "$EXPECTED_FINAL_COMMIT" &&
       $FOUNDATION_TARGET_SEQUENCE == "$EXPECTED_FINAL_SEQUENCE" ]] ||
        die 'foundation identity does not match the requested update target'
    verify_installed_foundation_file "$RECOVERY_RUNNER" 0755 "$FOUNDATION_RUNNER_SHA"
    verify_installed_foundation_file "$RECOVERY_SERVICE" 0644 "$FOUNDATION_SERVICE_SHA"
    verify_installed_foundation_file "$RECOVERY_TIMER" 0644 "$FOUNDATION_TIMER_SHA"
    verify_installed_foundation_file "$START_GUARD" 0755 "$FOUNDATION_GUARD_SHA"
    verify_installed_foundation_file "$AGENT_DROPIN" 0644 "$FOUNDATION_AGENT_DROPIN_SHA"
    verify_installed_foundation_file "$PANEL_DROPIN" 0644 "$FOUNDATION_PANEL_DROPIN_SHA"
    verify_installed_foundation_systemd
}

# Complete-snapshot recovery consumes independently retained data. For forward
# completion only a proven absent record (3) or a fully verified legacy v1 (6)
# permits retained candidate lookup; invalid evidence can never downgrade.
select_recovery_data() {
    RECOVERY_MATERIAL_ROOT=
    local material_command=material-root material_status=0
    if [[ -n $RECOVERY_CODE_ROOT && $ACTION == update &&
          ( $TRANSACTION_PHASE == completion || $TRANSACTION_PHASE == completion-scheduler ||
            $TRANSACTION_PHASE == scheduler ) ]]; then
        material_command=completion-material-root
    elif [[ -z $RECOVERY_CODE_ROOT || $ACTION != rollback ]]; then
        find_exact_release "$TARGET_COMMIT"
        return 0
    fi
    RECOVERY_MATERIAL_ROOT=$("$RECOVERY_CODE_ROOT/bin/recovery" "$material_command" \
        --snapshot "$MARKER_SNAPSHOT" 9<&"$TRANSACTION_FD") || material_status=$?
    case "$material_status" in
        0) [[ $RECOVERY_MATERIAL_ROOT =~ ^/var/lib/celikpanel-release-state/recovery-material/v1/[0-9a-f]{64}/data$ ]] \
               || die 'independent recovery data root is noncanonical'
           RECOVERY_RELEASE=$RECOVERY_MATERIAL_ROOT ;;
        3) [[ -z $RECOVERY_MATERIAL_ROOT ]] || die 'absent recovery material returned data'
           find_exact_release "$TARGET_COMMIT" ;;
        6) [[ $material_command == completion-material-root && -z $RECOVERY_MATERIAL_ROOT ]] \
               || die 'legacy material result is not valid for this recovery action'
           find_exact_release "$TARGET_COMMIT" ;;
        *) die 'independent recovery material is invalid; preserve it without candidate fallback' ;;
    esac
}

validate_snapshot_storage() {
    local owner group mode
    [[ -d $SNAPSHOT_ROOT && ! -L $SNAPSHOT_ROOT ]] \
        || die 'snapshot storage is missing or unsafe'
    validate_trusted_directory_chain "$SNAPSHOT_ROOT"
    read -r owner group mode < <(stat -Lc '%u %g %a' -- "$SNAPSHOT_ROOT") \
        || die 'cannot inspect snapshot storage'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" && $mode == 700 ]] \
        || die 'snapshot storage metadata is unsafe'
}

read_transition_mode() {
    local snapshot=$1 transition stage nonce owner group mode links size value
    local -a stages=()
    if [[ -d $SNAPSHOT_ROOT/$snapshot && ! -L $SNAPSHOT_ROOT/$snapshot ]]; then
        transition=$SNAPSHOT_ROOT/$snapshot/snapshot-transition.state
    else
        nonce=${snapshot##*-}
        while IFS= read -r -d '' stage; do
            stages+=("$stage")
        done < <(find "$SNAPSHOT_ROOT" -xdev -mindepth 1 -maxdepth 1 \
            -name ".release-snapshot.incomplete.*.$nonce" -print0)
        [[ ${#stages[@]} -eq 1 && -d ${stages[0]} && ! -L ${stages[0]} ]] \
            || die 'exactly one durable staged snapshot is required for update recovery'
        transition=${stages[0]}/$snapshot/snapshot-transition.state
    fi
    validate_trusted_directory_chain "$(dirname -- "$transition")"
    RECOVERY_SNAPSHOT_DIR=$(dirname -- "$transition")
    [[ -f $transition && ! -L $transition ]] \
        || die 'snapshot transition state is missing or unsafe'
    read -r owner group mode links size < <(stat -Lc '%u %g %a %h %s' -- "$transition") \
        || die 'cannot inspect snapshot transition state'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" &&
       $mode == 600 && $links == 1 && $size -gt 0 && $size -le 32 ]] \
        || die 'snapshot transition state metadata is unsafe'
    value=$(tr -d '\n' < "$transition")
    case "$value" in
        normal) UPDATE_MODE=--normal ;;
        pre-ledger) UPDATE_MODE=--bootstrap-pre-ledger ;;
        schema17) UPDATE_MODE=--bootstrap-schema17 ;;
        *) die 'snapshot transition state is not canonical' ;;
    esac
    printf '%s\n' "$value" | cmp -s - "$transition" \
        || die 'snapshot transition state has noncanonical bytes'
}

markers_still_present() {
    local marker
    for marker in quiesce.pending active completion.pending scheduler-restore.pending; do
        [[ ! -e $TRANSACTION_ROOT/$marker && ! -L $TRANSACTION_ROOT/$marker ]] \
            || return 0
    done
    return 1
}

state_is_active_like() {
    case "$1" in
        active|activating|reloading|refreshing) return 0 ;;
        *) return 1 ;;
    esac
}

verify_coordinator_result() {
    local unit=$1 expected=$2 actual
    actual=$("$SYSTEMCTL_BIN" show --property=ActiveState --value "$unit") ||
        die "cannot inspect recovered coordinator: $unit"
    if state_is_active_like "$expected"; then
        [[ $actual == active ]] ||
            die "recovered active-like coordinator is not active: $unit"
    else
        ! state_is_active_like "$actual" ||
            die "recovered inactive-like coordinator is unexpectedly active: $unit"
    fi
}

# Durable admission receipts are separate from observations and strict native
# transaction markers. Count before dispatch, including uncertain interrupted
# attempts. Waiting/lock contention/read-only proof never consumes a slot.
recovery_budget_directory() {
    local path=$1 mode
    if [[ ! -e $path && ! -L $path ]]; then
        validate_trusted_directory_chain "$(dirname -- "$path")"
        mkdir -m 0700 -- "$path" || die 'cannot create recovery attempt directory'
        sync -f -- "$(dirname -- "$path")" || die 'cannot persist recovery attempt directory'
    fi
    validate_trusted_directory_chain "$path"
    mode=$(stat -Lc '%a' -- "$path") || die 'cannot inspect recovery attempt directory'
    [[ $mode == 700 ]] || die 'recovery attempt directory must be mode 0700'
}

recovery_budget_read() {
    local path=$1 number=$2 owner group mode links size
    local -a rows=()
    [[ -f $path && ! -L $path ]] || die 'recovery attempt receipt is not a regular file'
    read -r owner group mode links size < <(stat -Lc '%u %g %a %h %s' -- "$path") ||
        die 'cannot inspect recovery attempt receipt'
    [[ $owner == "$EXPECTED_UID" && $group == "$EXPECTED_GID" && $mode == 600 &&
       $links == 1 && $size -gt 0 && $size -le 1024 ]] || die 'unsafe recovery attempt receipt'
    mapfile -t rows < "$path"
    [[ ${#rows[@]} == 6 && ${rows[0]} == schema=celikpanel-recovery-dispatch/v1 &&
       ${rows[1]} == "snapshot=$MARKER_SNAPSHOT" && ${rows[2]} == "attempt=$number" &&
       ${rows[3]} =~ ^token_sha256=[0-9a-f]{64}$ &&
       ${rows[4]} =~ ^operation=(update|rollback)$ &&
       ${rows[5]} =~ ^phase=(quiesce|active|completion|completion-scheduler|scheduler)$ ]] ||
        die 'recovery attempt receipt is incompatible or belongs to another operation'
    cmp -s -- "$path" <(printf '%s\n' "${rows[@]}") || die 'noncanonical recovery attempt receipt'
}

# Why the last automatic attempt stopped, in one line for the pause below: the
# database check's own reason, otherwise the first error of that attempt (the
# later ones are its consequences). Read once from this service's journal when
# the pause begins and kept beside the receipts, because the attempt's own
# lines soon leave the part of the journal the owner is shown. It is guidance
# only: nothing here decides whether recovery runs.
# Son denemenin durma nedeni, duraklama başlarken günlükten bir kez okunur.
RECOVERY_CAUSE_UNREAD='not found in the journal; read further back with sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 400'
recovery_pause_cause() {
    local file=$1/last-cause lines cause= stage
    if [[ -f $file && ! -L $file && -O $file ]] && IFS= read -r cause < "$file" && [[ -n $cause ]]; then
        printf '%.300s\n' "$cause"
        return 0
    fi
    lines=$(/usr/bin/timeout --kill-after=1s 20s "$JOURNALCTL_BIN" \
        -u celikpanel-release-recovery.service --no-pager -o cat -n 2000 2>/dev/null) || lines=
    lines=$(printf '%s\n' "$lines" | tr -d '\000-\010\013-\037\177' \
        | awk '/^Recovery dispatch admitted: / { kept = ""; next } { kept = kept $0 "\n" } END { printf "%s", kept }') || lines=
    cause=$(grep -E '^Recovery database check: ' <<< "$lines" | tail -n 1) || cause=
    cause=${cause#Recovery database check: }
    [[ -n $cause ]] || cause=$(grep -E '^!! ' <<< "$lines" | head -n 1) || cause=
    cause=${cause#!! }
    cause=$(sed -E -e 's/(password|passwd|secret|token|key)([=:] *)[^ ]+/\1\2[hidden]/Ig' <<< "${cause:0:300}") || cause=
    if [[ -z $cause ]]; then
        printf '%s\n' "$RECOVERY_CAUSE_UNREAD"
        return 0
    fi
    if stage=$(mktemp "$1/.cause.XXXXXXXX" 2>/dev/null) && { ! printf '%s\n' "$cause" > "$stage" ||
            ! mv -fT -- "$stage" "$file"; } 2>/dev/null; then
        rm -f -- "$stage"
    fi
    printf '%s\n' "$cause"
}

# The timer comes back about every 30 seconds and systemd writes four lines each
# time. The pause is said every 150 seconds, so the 50 lines the owner is told
# to read always hold it; said each time, it pushed the attempt out after three
# minutes. Without a readable note under /run it is said each time.
say_recovery_paused() {
    local root=$TEST_ROOT/run/celikpanel-release-recovery boot= now= said_boot= said_at= said_for= cause tmp
    read -r boot < /proc/sys/kernel/random/boot_id 2>/dev/null || boot=
    read -r now _ < /proc/uptime 2>/dev/null || now=
    now=${now%%.*}
    if [[ -n $boot && $now =~ ^[0-9]{1,12}$ && -d $root && ! -L $root && -O $root &&
          -f $root/pause-said && ! -L $root/pause-said ]]; then
        read -r said_boot said_at said_for _ < "$root/pause-said" 2>/dev/null || said_boot=
        if [[ $said_boot == "$boot" && $said_for == "$MARKER_SNAPSHOT" && $said_at =~ ^[0-9]{1,12}$ ]] &&
           (( 10#$now >= 10#$said_at && 10#$now - 10#$said_at < 150 )); then
            return 0
        fi
    fi
    cause=$(recovery_pause_cause "$1")
    printf '%s\n' \
        "Automatic recovery paused after three admitted attempts. No recovery child was started. The last automatic attempt stopped at: $cause. After resolving the cause, the owner may authorize one same-snapshot retry: sudo /usr/libexec/celikpanel/recovery recover --retry --snapshot $MARKER_SNAPSHOT" \
        "Otomatik kurtarma, izin verilen üç denemeden sonra durdu. Kurtarma alt işlemi başlatılmadı. Son otomatik denemenin durduğu yer: $cause. Neden giderildikten sonra sunucu sahibi aynı işlem için bir kez yeniden deneyebilir: sudo /usr/libexec/celikpanel/recovery recover --retry --snapshot $MARKER_SNAPSHOT" >&2
    if [[ ! -e $root && ! -L $root ]]; then
        mkdir -m 0700 -- "$root" 2>/dev/null || return 0
    fi
    [[ -d $root && ! -L $root && -O $root ]] || return 0
    tmp=$root/.pause-said.$BASHPID
    if ! { printf '%s %s %s\n' "$boot" "$now" "$MARKER_SNAPSHOT" > "$tmp" &&
           mv -fT -- "$tmp" "$root/pause-said"; } 2>/dev/null; then
        rm -f -- "$tmp" 2>/dev/null || true
    fi
    return 0
}

recovery_budget_reserve() {
    local check_only=${1:-0} directory parent n count=0 gap=0 token_hash stage destination directory_identity
    # The existing release lock is still held; no observer can authorize this.
    verify_held_transaction_lock
    [[ -z $OWNER_RETRY_SNAPSHOT || $OWNER_RETRY_SNAPSHOT == "$MARKER_SNAPSHOT" ]] ||
        die 'owner retry names a different pending snapshot'
    parent=$(dirname -- "$DISPATCH_BUDGET_ROOT")
    recovery_budget_directory "$(dirname -- "$parent")"
    recovery_budget_directory "$parent"
    recovery_budget_directory "$DISPATCH_BUDGET_ROOT"
    directory=$DISPATCH_BUDGET_ROOT/$MARKER_SNAPSHOT
    recovery_budget_directory "$directory"
    directory_identity=$(stat -Lc '%d:%i' -- "$directory") || die 'cannot identify attempt directory'
    for n in 1 2 3; do
        if [[ -e $directory/$n || -L $directory/$n ]]; then
            [[ $gap == 0 ]] || die 'recovery attempt sequence has a missing receipt'
            recovery_budget_read "$directory/$n" "$n"
            count=$n
        else
            gap=1
        fi
    done
    DISPATCH_AUTOMATIC_USED=$count
    if [[ -z $OWNER_RETRY_SNAPSHOT && $count == 3 ]]; then
        # Stop publishing recovering on every timer tick. Keep the known failure
        # while recording that unverified recovery needs explicit owner action.
        if [[ -n $RECOVERY_OBSERVATION_REQUEST ]]; then
            release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" recovery_required none recovery_incomplete "" paused_retry_limit || true
        fi
        trap - EXIT
        release_transaction_lock
        say_recovery_paused "$directory"
        return 1
    fi
    [[ $check_only == 0 ]] || return 0
    token_hash=$(printf '%s' "$MARKER_TOKEN" | sha256sum) || die 'cannot bind recovery attempt token'
    token_hash=${token_hash%% *}
    stage=$(mktemp "$directory/.pending.XXXXXXXX") || die 'cannot stage recovery attempt'
    if [[ -n $OWNER_RETRY_SNAPSHOT ]]; then
        # Explicit owner attempts are retained, but never replenish automatic slots.
        destination=$directory/owner.${stage##*.}
        n=owner
    else
        n=$((count + 1))
        destination=$directory/$n
    fi
    printf '%s\n' schema=celikpanel-recovery-dispatch/v1 "snapshot=$MARKER_SNAPSHOT" \
        "attempt=$n" "token_sha256=$token_hash" "operation=$MARKER_OPERATION" \
        "phase=$TRANSACTION_PHASE" > "$stage" || die 'cannot write recovery attempt'
    chmod 0600 -- "$stage" || die 'cannot protect recovery attempt'
    sync -f -- "$stage" || die 'cannot persist recovery attempt'
    [[ ! -e $destination && ! -L $destination ]] || die 'recovery attempt destination exists'
    mv -T -n -- "$stage" "$destination" || die 'cannot publish recovery attempt'
    [[ ! -e $stage && ! -L $stage ]] || die 'recovery attempt destination changed'
    sync -f -- "$directory" || die 'cannot persist recovery admission'
    validate_trusted_directory_chain "$directory"
    [[ $(stat -Lc '%d:%i' -- "$directory") == "$directory_identity" ]] || die 'attempt directory changed'
    recovery_budget_read "$destination" "$n"
    verify_held_transaction_lock
    DISPATCH_ATTEMPT=$n
    # A new attempt has its own cause, and its pause is said at once.
    rm -f -- "$directory/last-cause" "$TEST_ROOT/run/celikpanel-release-recovery/pause-said" 2>/dev/null || true
    printf 'Recovery dispatch admitted: attempt=%s snapshot=%s\n' "$n" "$MARKER_SNAPSHOT"
}

# Certbot renewal is an owner workload (D-022). The update stops its scheduler
# for the whole transaction. After the last admitted attempt of a forward
# completion fails, return it to the recorded pre-update state: that retry
# neither restores nor compares the panel certificate files, and it pauses the
# scheduler again before continuing. A rollback restores those files from the
# snapshot, so a renewal before its retry would be undone: renewal stays paused
# there. This runs once per failed final attempt, never on a status tick, so a
# later owner change of the scheduler is not overwritten.
# Yenileme sahibin iş yüküdür; ileri tamamlamada son deneme başarısız olunca
# zamanlayıcı kayıtlı hâline döner. Geri almada yenileme duraklatılmış kalır.
restore_renewal_after_final_attempt() {
    local tls=${RECOVERY_SNAPSHOT_DIR:-}/panel-tls forward=0
    case "$MARKER_OPERATION:$TRANSACTION_PHASE" in
        update:completion|update:completion-scheduler|update:scheduler) forward=1 ;;
        # The scheduler is stopped only after the active marker exists.
        update:active|rollback:*) ;;
        *) return 0 ;;
    esac
    if declare -F panel_tls_certbot_scheduler_matches_snapshot >/dev/null &&
       panel_tls_certbot_scheduler_matches_snapshot "$tls" 2>/dev/null; then
        printf '%s\n' \
            'Automatic certificate renewal (Certbot) is already in its state from before the update.' \
            'Otomatik sertifika yenileme (Certbot) zaten güncellemeden önceki durumunda.' >&2
        return 0
    fi
    if [[ $forward != 1 ]]; then
        printf '%s\n' \
            'Automatic certificate renewal (Certbot) is not confirmed in its state from before the update and stays paused until this operation is retried and finishes: its rollback restores the panel certificate files from the update snapshot, so a renewal before then would be undone.' \
            'Otomatik sertifika yenileme (Certbot) güncellemeden önceki durumunda doğrulanmadı ve bu işlem yeniden denenip tamamlanana kadar duraklatılmış kalır: geri alma panel sertifika dosyalarını güncelleme anlık görüntüsünden geri yükler; bundan önceki bir yenileme geri alınırdı.' >&2
        return 0
    fi
    if ! declare -F panel_tls_restore_certbot_scheduler >/dev/null ||
       ! declare -F panel_tls_certbot_scheduler_matches_snapshot >/dev/null; then
        printf '%s\n' \
            'Automatic certificate renewal (Certbot) stays paused until this operation finishes: this recovery code cannot restore it.' \
            'Otomatik sertifika yenileme (Certbot) bu işlem bitene kadar duraklatılmış kalır: bu kurtarma kodu onu geri yükleyemez.' >&2
        return 0
    fi
    if ( panel_tls_restore_certbot_scheduler "$tls" ); then
        printf '%s\n' \
            'Automatic certificate renewal (Certbot) was returned to its state from before the update while this operation waits; the retry pauses it again before it continues.' \
            'Otomatik sertifika yenileme (Certbot) bu işlem beklerken güncellemeden önceki durumuna döndürüldü; yeniden deneme devam etmeden önce onu yeniden duraklatır.' >&2
    else
        printf '%s\n' \
            'Automatic certificate renewal (Certbot) could not be returned to its state from before the update (the line above names why) and stays as it is until this operation finishes; nothing else was changed.' \
            'Otomatik sertifika yenileme (Certbot) güncellemeden önceki durumuna döndürülemedi (nedeni yukarıdaki satırdadır) ve bu işlem bitene kadar olduğu gibi kalır; başka bir şey değiştirilmedi.' >&2
    fi
    return 0
}

after_failed_recovery_attempt() {
    case "$DISPATCH_ATTEMPT" in
        1|2)
            [[ -n $OWNER_RETRY_SNAPSHOT ]] || RECOVERY_RETRY_SCHEDULED=1
            printf 'Automatic recovery attempt %s of 3 did not finish; the native timer admits the next attempt for this same operation. No owner action is needed yet.\n' "$DISPATCH_ATTEMPT" >&2
            printf 'Otomatik kurtarma denemesi %s/3 tamamlanmadı; yerel zamanlayıcı aynı işlem için sonraki denemeyi başlatır. Henüz kullanıcı işlemi gerekmiyor.\n' "$DISPATCH_ATTEMPT" >&2
            ;;
        3|owner)
            # An owner retry admitted before the automatic budget was used up
            # leaves the remaining automatic attempts to the timer: no pause
            # follows and renewal is not touched yet.
            # Otomatik deneme hakkı kalmışken sahibin denemesi duraklama başlatmaz.
            if [[ $DISPATCH_ATTEMPT == owner && ${DISPATCH_AUTOMATIC_USED:-3} =~ ^[0-2]$ ]]; then
                RECOVERY_RETRY_SCHEDULED=1
                printf 'The recovery attempt the owner started did not finish; %s of 3 automatic attempts remain, and the native timer admits the next one for this same operation. No owner action is needed yet.\n' "$((3 - DISPATCH_AUTOMATIC_USED))" >&2
                printf 'Sahibin başlattığı kurtarma denemesi tamamlanmadı; 3 otomatik denemeden %s tanesi kaldı ve yerel zamanlayıcı aynı işlem için sonrakini başlatır. Henüz kullanıcı işlemi gerekmiyor.\n' "$((3 - DISPATCH_AUTOMATIC_USED))" >&2
                return 0
            fi
            RECOVERY_PAUSE_PENDING=1
            restore_renewal_after_final_attempt
            printf '%s\n' \
                'The last admitted recovery attempt did not finish. The next run of the recovery timer records the pause and prints the one-time retry command for this operation.' \
                'İzin verilen son kurtarma denemesi tamamlanmadı. Kurtarma zamanlayıcısının sonraki çalışması duraklamayı kaydeder ve bu işlem için tek seferlik yeniden deneme komutunu yazdırır.' >&2
            ;;
    esac
}

# A failed child that left no marker ended the operation itself, so the timer
# has nothing to retry: no retry hint, no pause and no renewal restore follow.
# A quiesce recovery does this by design: it resumes the exact coordinators,
# removes the quiesce marker last and exits 1 so the update is started again.
# That update ended before the release or its data changed; the existing
# failed record says so. In any other phase the end is unverified: the exit
# hook records the plain recovery failure, without a retry or pause hint.
# İşaretçi bırakmayan başarısız alt işlem işlemi bitirmiştir: yeniden deneme,
# duraklama veya yenileme geri yüklemesi yoktur. Yalnız quiesce iptali failed kaydı alır.
end_after_failed_child_without_marker() {
    if [[ $MARKER_OPERATION:$TRANSACTION_PHASE == update:quiesce ]]; then
        trap - EXIT
        if [[ -n $RECOVERY_OBSERVATION_REQUEST ]]; then
            release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" failed none update_failed ||
                printf '%s\n' 'CelikPanel recovery observation is unavailable' >&2
        fi
        printf '%s\n' \
            'The interrupted update was stopped before the installed release or its data changed: the panel and Agent were returned to their state from before the update and its pending phase was removed. Nothing more happens for this update and no owner action is needed; start the update again from the panel when convenient.' \
            'Yarım kalan güncelleme, kurulu sürüm veya verileri değişmeden durduruldu: panel ve Agent güncellemeden önceki durumlarına döndürüldü, bekleyen aşaması kaldırıldı. Bu güncelleme için başka bir şey olmayacak ve kullanıcı işlemi gerekmiyor; uygun olduğunda güncellemeyi panelden yeniden başlatın.' >&2
    else
        printf '%s\n' \
            'The recovery attempt did not finish, but it left no pending operation, so automatic recovery has nothing more to do for it. Its result is not verified: the server owner should read this journal above and check that the panel opens.' \
            'Kurtarma denemesi tamamlanmadı, ancak bekleyen bir işlem bırakmadı; otomatik kurtarmanın bunun için yapacağı başka bir şey yok. Sonucu doğrulanmadı: sunucu sahibi bu günlüğün yukarısını okumalı ve panelin açıldığını kontrol etmelidir.' >&2
    fi
    release_transaction_lock
    die "release recovery child failed with status $child_status and left no pending transaction"
}

[[ $EUID -eq 0 ]] || die 'release recovery must run as root'

# Absence is the normal steady state.  Do not create coordination storage merely
# because the boot unit ran.
if [[ ! -e $TRANSACTION_ROOT && ! -L $TRANSACTION_ROOT ]]; then
    [[ -z $OWNER_RETRY_SNAPSHOT ]] || die 'owner retry requires an existing pending transaction'
    [[ $VERIFY_FINAL_STATE == 0 ]] ||
        die 'final-state proof requires the exact persistent transaction root and lock'
    record_idle_verification
    exit 0
fi
validate_transaction_root_and_lock
if ! acquire_transaction_lock; then
    [[ -z $OWNER_RETRY_SNAPSHOT ]] || die 'existing operation is busy; no owner retry was started'
    # A live updater owns the exact fixed flock. Never wait here: otherwise a
    # recovery job can delay the updater's controlled agent/panel starts. The
    # 30-second timer retries after the holder exits or is killed; future
    # transient workers additionally trigger this unit via OnFailure.
    [[ $VERIFY_FINAL_STATE == 0 ]] \
        || die 'final-state proof cannot acquire the exact free transaction lock'
    exit 0
fi
verify_held_transaction_lock
DISPATCH_ROOT_IDENTITY=$(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT") ||
    die 'cannot identify dispatch transaction root'
DISPATCH_LOCK_IDENTITY=$(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") ||
    die 'cannot identify dispatch transaction lock'
DISPATCH_FD_IDENTITY=$(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/$TRANSACTION_FD") ||
    die 'cannot identify dispatch transaction descriptor'
[[ $DISPATCH_LOCK_IDENTITY == "$DISPATCH_FD_IDENTITY" ]] ||
    die 'dispatch descriptor does not name the fixed transaction lock'
classify_transaction
[[ -z $OWNER_RETRY_SNAPSHOT || ( $TRANSACTION_PHASE != none && $MARKER_SNAPSHOT == "$OWNER_RETRY_SNAPSHOT" ) ]] ||
    die 'owner retry requires the exact pending snapshot'
# Final proof is read-only: neither deferred dispatch nor a child that repairs
# an active transaction may be interpreted as an already-completed operation.
[[ $VERIFY_FINAL_STATE == 0 || $TRANSACTION_PHASE == none ]] ||
    die 'final-state proof requires no pending transaction markers'
if [[ $TRANSACTION_PHASE == none ]]; then
    if [[ $VERIFY_FINAL_STATE == 1 ]]; then
        verify_installed_foundation_final
        verify_coordinator_result celikpanel-agent.service active
        verify_coordinator_result celikpanel-panel.service active
        validate_transaction_root_and_lock
        [[ $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT") == "$DISPATCH_ROOT_IDENTITY" &&
           $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") == "$DISPATCH_LOCK_IDENTITY" &&
           $(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/$TRANSACTION_FD") == "$DISPATCH_FD_IDENTITY" ]] ||
            die 'final-state transaction identity changed during proof'
        verify_held_transaction_lock
        classify_transaction
        [[ $TRANSACTION_PHASE == none ]] || die 'a transaction marker appeared during final proof'
    fi
    # Still under the exact lock, so no promotion can change the selection.
    record_idle_verification
    release_transaction_lock
    exit 0
fi

snapshot_pattern='^([0-9]{8}T[0-9]{6}Z)-from-unknown-to-([0-9a-f]{40})-([0-9a-f]{32})$'
[[ $MARKER_SNAPSHOT =~ $snapshot_pattern ]] \
    || die 'transaction snapshot name does not bind a canonical target commit'
TARGET_COMMIT=${BASH_REMATCH[2]}
validate_snapshot_storage

ACTION=
UPDATE_MODE=
RECOVERY_SNAPSHOT_DIR=
case "$MARKER_OPERATION:$TRANSACTION_PHASE" in
    update:quiesce)
        [[ ! -e $SNAPSHOT_ROOT/$MARKER_SNAPSHOT &&
           ! -L $SNAPSHOT_ROOT/$MARKER_SNAPSHOT ]] \
            || die 'quiesce marker unexpectedly coexists with a final snapshot'
        read_transition_mode "$MARKER_SNAPSHOT"
        ACTION=update
        ;;
    update:active)
        if [[ -d $SNAPSHOT_ROOT/$MARKER_SNAPSHOT &&
              ! -L $SNAPSHOT_ROOT/$MARKER_SNAPSHOT ]]; then
            RECOVERY_SNAPSHOT_DIR=$SNAPSHOT_ROOT/$MARKER_SNAPSHOT
            ACTION=rollback
        else
            read_transition_mode "$MARKER_SNAPSHOT"
            ACTION=update
        fi
        ;;
    update:completion|update:completion-scheduler|update:scheduler)
        [[ -d $SNAPSHOT_ROOT/$MARKER_SNAPSHOT &&
           ! -L $SNAPSHOT_ROOT/$MARKER_SNAPSHOT ]] \
            || die 'completed update recovery requires its final snapshot'
        read_transition_mode "$MARKER_SNAPSHOT"
        ACTION=update
        ;;
    rollback:active|rollback:completion|rollback:completion-scheduler|rollback:scheduler)
        [[ -d $SNAPSHOT_ROOT/$MARKER_SNAPSHOT &&
           ! -L $SNAPSHOT_ROOT/$MARKER_SNAPSHOT ]] \
            || die 'rollback recovery requires its exact final snapshot'
        RECOVERY_SNAPSHOT_DIR=$SNAPSHOT_ROOT/$MARKER_SNAPSHOT
        ACTION=rollback
        ;;
    *) die 'transaction operation and durable phase cannot be recovered automatically' ;;
esac

[[ -n $RECOVERY_SNAPSHOT_DIR ]] ||
    die 'recovery did not bind an exact snapshot directory'

select_recovery_data
TRUSTED_RELEASE_ROOT=$RECOVERY_RELEASE
RECOVERY_EXEC_ROOT=${RECOVERY_CODE_ROOT:-$RECOVERY_RELEASE}
CODE_ROOT=$RECOVERY_EXEC_ROOT
RECOVERY_RESULT_ACTION=$ACTION
# Incomplete capture can only publish a snapshot and roll it back in kit mode.
if [[ -n $RECOVERY_CODE_ROOT && $ACTION == update && $TRANSACTION_PHASE == active ]]; then
    RECOVERY_RESULT_ACTION=rollback
fi
source "$RECOVERY_EXEC_ROOT/deploy/release-transaction-guard.sh"
source "$RECOVERY_EXEC_ROOT/deploy/release-recovery-foundation.sh"
# The Certbot scheduler helpers call systemctl by name; bind it to the exact
# binary this runner already uses. Historical code without them stays paused.
systemctl() { "$SYSTEMCTL_BIN" "$@"; }
if [[ -f $RECOVERY_EXEC_ROOT/deploy/panel-tls-snapshot.sh && ! -L $RECOVERY_EXEC_ROOT/deploy/panel-tls-snapshot.sh ]]; then
    source "$RECOVERY_EXEC_ROOT/deploy/panel-tls-snapshot.sh"
fi
# After a rollback this runner verified and recorded durably (the recovered
# observation is synced before this is called), the stopped update's own
# transient worker unit is the only thing still saying "failed": systemd
# keeps it under systemctl --failed and the server reads as degraded
# (alpha.171 pre-candidate, Ubuntu 26.04). Exactly that one unit is cleared,
# named from the bound request id, and only while systemd reports it failed;
# its journal and the update's own record are kept. A unit that is running,
# gone or anything else is left alone, and a refusal changes no result.
# Doğrulanıp kalıcı kaydedilen geri almadan sonra yalnız durdurulan
# güncellemenin kendi işçi biriminin hata işareti temizlenir.
clear_rolled_back_worker_unit() {
    local request=$1 unit state
    [[ $request =~ ^[0-9a-f]{32}$ ]] || return 0
    unit=celikpanel-self-update-$request.service
    state=$("$SYSTEMCTL_BIN" show --property=ActiveState --value "$unit" 2>/dev/null) || return 0
    [[ $state == failed ]] || return 0
    if "$SYSTEMCTL_BIN" reset-failed "$unit" >/dev/null 2>&1; then
        printf '%s\n' \
            "==> The stopped update's worker unit $unit no longer shows as failed; the update's record and its journal are kept" \
            "==> Durdurulan güncellemenin işçi birimi $unit artık hatalı görünmüyor; güncellemenin kaydı ve günlüğü korunuyor"
    else
        printf '%s\n' \
            "CelikPanel could not clear the failed mark of the stopped update's worker unit $unit; the rollback is verified and recorded, and systemctl --failed lists that unit until the next successful update" \
            "CelikPanel durdurulan güncellemenin işçi birimi $unit için hata işaretini temizleyemedi; geri alma doğrulandı ve kaydedildi, systemctl --failed bu birimi bir sonraki başarılı güncellemeye kadar listeler" >&2
    fi
    return 0
}
# Only the exact retained release may provide this optional, non-authorizing
# observer. Historical releases without a request binding remain unavailable.
RECOVERY_OBSERVATION_REQUEST=
RECOVERY_OBSERVATION_COMMIT=
recovery_observation_exit() {
    local original_status=$?
    if [[ $original_status -ne 0 && -n $RECOVERY_OBSERVATION_REQUEST ]]; then
        # A scheduled automatic retry or a pending pause is an optional hint; an
        # older observer library that refuses it still records the verified failure.
        if [[ $RECOVERY_RETRY_SCHEDULED == 1 ]] &&
           release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
               "$RECOVERY_OBSERVATION_COMMIT" recovery_required none recovery_failed "" retry_scheduled; then
            :
        elif [[ $RECOVERY_PAUSE_PENDING == 1 ]] &&
           release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
               "$RECOVERY_OBSERVATION_COMMIT" recovery_required none recovery_failed "" pause_pending; then
            :
        else
            release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" recovery_required none recovery_failed ||
                printf '%s\n' 'CelikPanel recovery observation is unavailable' >&2
        fi
    fi
    return "$original_status"
}
if [[ -f $RECOVERY_EXEC_ROOT/deploy/release-recovery-observation.sh ]]; then
    source "$RECOVERY_EXEC_ROOT/deploy/release-recovery-observation.sh"
    if [[ -n $TEST_ROOT ]]; then
        RELEASE_OBSERVATION_ROOT=$TEST_ROOT/var/lib/celikpanel-recovery-observations
        RELEASE_OBSERVATION_BINDINGS=$TEST_ROOT/var/lib/celikpanel-release-state/recovery-observation-bindings
    fi
    if release_observation_bind_recovery "$TRANSACTION_ROOT" "$TRANSACTION_FD" \
        "$MARKER_TOKEN" "$MARKER_OPERATION" "$MARKER_SNAPSHOT" "$TARGET_COMMIT"; then
        RECOVERY_OBSERVATION_REQUEST=$OBSERVATION_REQUEST
        RECOVERY_OBSERVATION_COMMIT=$OBSERVATION_BINDING_COMMIT
        trap recovery_observation_exit EXIT
    else
        printf '%s\n' \
            'CelikPanel recovery observation is unavailable: the recovery status command shows this operation as unknown. This journal records each attempt and, if automatic recovery pauses, the one-time retry command.' \
            'CelikPanel kurtarma gözlemi kullanılamıyor: kurtarma durum komutu bu işlemi bilinmiyor olarak gösterir. Bu günlük her denemeyi ve otomatik kurtarma durursa tek seferlik yeniden deneme komutunu kaydeder.' >&2
    fi
fi
release_txn_verify_inherited_lock "$TRANSACTION_ROOT" "$TRANSACTION_FD" ||
    die 'dispatch transaction lock proof failed'
release_txn_validate_service_states "$RECOVERY_SNAPSHOT_DIR/service-states.tsv" ||
    die 'recovery service-state ledger is invalid'
IFS=$'\t' read -r _ _ EXPECTED_AGENT_STATE _ \
    < "$RECOVERY_SNAPSHOT_DIR/service-states.tsv"
IFS=$'\t' read -r _ _ EXPECTED_PANEL_STATE _ \
    < <(sed -n '2p' "$RECOVERY_SNAPSHOT_DIR/service-states.tsv")
[[ -n $EXPECTED_AGENT_STATE && -n $EXPECTED_PANEL_STATE ]] ||
    die 'recovery coordinator expectations are missing'

recovery_budget_reserve 1 || exit 0

# The boot-enabled oneshot participates in reaching multi-user.target. Waiting
# here for systemd to become running would therefore hold up the very boot we
# need. Probe once, yield on a verified transition, and let the existing native
# timer retry the same durable transaction after this invocation has exited.
# Unknown/error output is never permission to dispatch privileged recovery.
systemd_readiness_status=0
systemd_readiness=$(/usr/bin/timeout --signal=TERM --kill-after=1s 5s \
    "$SYSTEMCTL_BIN" is-system-running 2>/dev/null) || systemd_readiness_status=$?
case "$systemd_readiness:$systemd_readiness_status" in
    running:0|degraded:0|degraded:1) ;;
    initializing:1|starting:1|stopping:1)
        if [[ -n $RECOVERY_OBSERVATION_REQUEST ]]; then
            release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" recovering none recovery_running "$systemd_readiness" ||
                printf '%s\n' 'CelikPanel recovery waiting observation is unavailable' >&2
        fi
        release_transaction_lock
        printf '%s\n' \
            'Recovery waiting for the operating system transition; no owner action is needed. The native recovery timer will retry this same operation. Recovery is not yet complete.' \
            'Kurtarma işletim sistemi geçişini bekliyor; kullanıcı işlemi gerekmiyor. Yerel kurtarma zamanlayıcısı aynı işlemi yeniden deneyecek. Kurtarma henüz tamamlanmadı.'
        exit 0
        ;;
    *) die 'Cannot verify operating system readiness for recovery; no recovery child was started. Inspect this service journal and systemctl is-system-running; the native timer will recheck the same operation.' ;;
esac

recovery_budget_reserve || exit 0
if [[ -n $RECOVERY_OBSERVATION_REQUEST ]]; then
    release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
        "$RECOVERY_OBSERVATION_COMMIT" recovering none recovery_running ||
        printf '%s\n' 'CelikPanel recovery observation is unavailable' >&2
fi

# Keep fixed descriptor 9 and the same locked open file description
# continuously across dispatch.  The signed target updater/rollback entrypoint
# accepts only that descriptor and re-proves its inode, fdinfo flock ownership,
# independent exclusion and exact durable transaction tuple before recovery.
child_status=0
lock_identity=$(stat -Lc '%d:%i' -- \
    "/proc/$BASHPID/fd/$TRANSACTION_FD") \
    || die 'cannot identify held recovery transaction lock'
common_env=(
    PATH=/usr/sbin:/usr/bin:/sbin:/bin HOME=/root USER=root LOGNAME=root
    SHELL=/bin/bash LANG=C LC_ALL=C CELIKPANEL_RECOVER_EXISTING_TRANSACTION=1
    CELIKPANEL_RELEASE_TRANSACTION_FD=9
    CELIKPANEL_RECOVERY_LOCK_IDENTITY="$lock_identity"
    CELIKPANEL_RECOVERY_EXPECTED_TOKEN="$MARKER_TOKEN"
    CELIKPANEL_RECOVERY_EXPECTED_OPERATION="$MARKER_OPERATION"
    CELIKPANEL_RECOVERY_EXPECTED_SNAPSHOT="$MARKER_SNAPSHOT"
    CELIKPANEL_RECOVERY_EXPECTED_PHASE="$TRANSACTION_PHASE"
)
if [[ -n $RECOVERY_CODE_ROOT ]]; then
    common_env+=(CELIKPANEL_RECOVERY_RUNTIME_ROOT="$RECOVERY_CODE_ROOT"
        CELIKPANEL_TRUSTED_RELEASE_ROOT="$RECOVERY_RELEASE"
        CELIKPANEL_RECOVERY_MATERIAL_ROOT="$RECOVERY_MATERIAL_ROOT")
fi
if [[ -n $TEST_ROOT ]]; then
    common_env+=(CELIKPANEL_RELEASE_RECOVERY_TEST_ROOT="$TEST_ROOT")
fi
RECOVERY_PANEL_CHECKER=$RECOVERY_RELEASE/bin/panel
RECOVERY_AGENT_CHECKER=$RECOVERY_RELEASE/bin/agent
if [[ -n $RECOVERY_CODE_ROOT ]]; then
    RECOVERY_PANEL_CHECKER=$RECOVERY_CODE_ROOT/bin/panel-checker
    RECOVERY_AGENT_CHECKER=$RECOVERY_CODE_ROOT/bin/agent-checker
fi
if [[ $ACTION == update ]]; then
    env -i "${common_env[@]}" \
        CELIKPANEL_TRUSTED_RELEASE_ROOT="$RECOVERY_RELEASE" \
        CELIKPANEL_PREFLIGHT_PANEL="$RECOVERY_PANEL_CHECKER" \
        CELIKPANEL_PREFLIGHT_AGENT="$RECOVERY_AGENT_CHECKER" \
        /bin/bash "$RECOVERY_EXEC_ROOT/update.sh" "$UPDATE_MODE" || child_status=$?
else
    env -i "${common_env[@]}" /bin/bash "$RECOVERY_EXEC_ROOT/rollback.sh" \
        "$SNAPSHOT_ROOT/$MARKER_SNAPSHOT" || child_status=$?
fi

# The runner retained the same OFD while waiting for the child.
validate_transaction_root_and_lock
[[ $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT") == "$DISPATCH_ROOT_IDENTITY" ]] ||
    die 'transaction root identity changed during recovery'
[[ $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") == "$DISPATCH_LOCK_IDENTITY" ]] ||
    die 'transaction lock path identity changed during recovery'
[[ $(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/$TRANSACTION_FD") == "$DISPATCH_FD_IDENTITY" &&
   $DISPATCH_FD_IDENTITY == "$DISPATCH_LOCK_IDENTITY" ]] ||
    die 'transaction descriptor identity changed during recovery'
release_txn_verify_inherited_lock "$TRANSACTION_ROOT" "$TRANSACTION_FD" ||
    die 'final transaction flock proof failed'
verify_held_transaction_lock
if [[ $child_status -ne 0 ]] && ! markers_still_present; then
    end_after_failed_child_without_marker
fi
if [[ $child_status -ne 0 ]]; then
    after_failed_recovery_attempt
    release_transaction_lock
    die "release recovery child failed with status $child_status"
fi
classify_transaction
if [[ $TRANSACTION_PHASE == none ]]; then
    release_recovery_verify_foundation "$RECOVERY_RELEASE" \
        "$RECOVERY_RUNNER" "$RECOVERY_SERVICE" "$RECOVERY_TIMER" \
        "$START_GUARD" "$AGENT_DROPIN" "$PANEL_DROPIN" \
        "$FOUNDATION_MANIFEST" "$SYSTEMCTL_BIN" ||
        die 'recovery foundation final proof failed'
    verify_coordinator_result celikpanel-agent.service "$EXPECTED_AGENT_STATE"
    verify_coordinator_result celikpanel-panel.service "$EXPECTED_PANEL_STATE"
    validate_transaction_root_and_lock
    [[ $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT") == "$DISPATCH_ROOT_IDENTITY" ]] ||
        die 'transaction root identity changed during final recovery verification'
    [[ $(stat -Lc '%d:%i' -- "$TRANSACTION_ROOT/transaction.lock") == "$DISPATCH_LOCK_IDENTITY" ]] ||
        die 'transaction lock path identity changed during final recovery verification'
    [[ $(stat -Lc '%d:%i' -- "/proc/$BASHPID/fd/$TRANSACTION_FD") == "$DISPATCH_FD_IDENTITY" &&
       $DISPATCH_FD_IDENTITY == "$DISPATCH_LOCK_IDENTITY" ]] ||
        die 'transaction descriptor identity changed during final recovery verification'
    release_txn_verify_inherited_lock "$TRANSACTION_ROOT" "$TRANSACTION_FD" ||
        die 'final transaction flock proof changed during final recovery verification'
    verify_held_transaction_lock
    classify_transaction
    [[ $TRANSACTION_PHASE == none ]] ||
        die 'a release transaction marker appeared during final recovery verification'
    # Success is published only after the native child and the runner's final
    # foundation, coordinator, transaction-root and empty-marker proofs agree.
    # Material-v2 update completion checks exact installed payload plus saved
    # enablement/runtime after controlled starts and scheduler restoration, while
    # its last marker still exists. A failed proof must leave that marker and a
    # nonzero child result; a marker-gated proof cannot be deferred to this point.
    # This records completion at those checks, not continuous runtime health.
    rolled_back_request=
    if [[ -n $RECOVERY_OBSERVATION_REQUEST ]]; then
        if [[ $RECOVERY_RESULT_ACTION == rollback ]]; then
            if release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" recovered rollback_verified rollback_verified; then
                rolled_back_request=$RECOVERY_OBSERVATION_REQUEST
            else
                printf '%s\n' 'CelikPanel recovery observation is unavailable' >&2
            fi
        else
            release_observation_publish "$RECOVERY_OBSERVATION_REQUEST" \
                "$RECOVERY_OBSERVATION_COMMIT" succeeded update_verified update_verified ||
                printf '%s\n' 'CelikPanel recovery observation is unavailable' >&2
        fi
    fi
    release_transaction_lock
    [[ -z $rolled_back_request ]] || clear_rolled_back_worker_unit "$rolled_back_request"
    exit 0
fi
release_transaction_lock
die 'release recovery child returned success while a verified marker remains'
