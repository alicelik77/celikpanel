#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
HELPER=$ROOT/deploy/panel-tls-snapshot.sh
INSTALL=$ROOT/install.sh
UPDATE=$ROOT/update.sh
ROLLBACK=$ROOT/rollback.sh
FINALIZER=$ROOT/deploy/finalize-pending-update.sh

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

expect_tls_failure_with_stderr() {
    local description=$1 error_file=$TEST_ROOT/expected-error.log
    shift
    : >"$error_file"
    if ( "$@" ) 2>"$error_file"; then
        fail "$description"
    fi
    [[ -s "$error_file" ]] || fail "$description did not report an error"
}

expect_tls_success_without_stderr() {
    local description=$1 error_file=$TEST_ROOT/unexpected-error.log
    shift
    : >"$error_file"
    if ! ( "$@" ) 2>"$error_file"; then
        cat -- "$error_file" >&2
        fail "$description"
    fi
    [[ ! -s "$error_file" ]] || {
        cat -- "$error_file" >&2
        fail "$description emitted hidden errors"
    }
}

for script in "$HELPER" "$INSTALL" "$UPDATE" "$ROLLBACK" "$FINALIZER"; do
    bash -n "$script" || fail "syntax: $script"
done

grep -Fq 'SNAPSHOT_VERSION=6' "$UPDATE" || fail 'update snapshot version is not 6'
grep -Fq 'SUPPORTED_SNAPSHOT_VERSION=6' "$ROLLBACK" || fail 'rollback snapshot version is not 6'
grep -Fq 'SNAPSHOT_VERSION=6' "$FINALIZER" || fail 'finalizer snapshot version is not 6'
grep -Fq 'panel_tls_snapshot_capture' "$UPDATE" || fail 'update does not capture panel TLS state'
grep -Fq 'panel_tls_normalize_legacy_self_signed' "$INSTALL" || fail 'install does not protect its initial self-signed TLS pair'
grep -Fq 'panel_tls_normalize_legacy_self_signed' "$UPDATE" || fail 'update does not normalize the narrowly defined legacy TLS pair'
grep -Fq 'panel_tls_snapshot_validate' "$ROLLBACK" || fail 'rollback does not validate panel TLS state'
grep -Fq 'panel_tls_quiesce_certbot_scheduler' "$ROLLBACK" || fail 'rollback does not quiesce Certbot timers'
grep -Fq 'panel_tls_restore_snapshot' "$ROLLBACK" || fail 'rollback does not restore panel TLS state'
grep -Fq 'panel_tls_restore_certbot_scheduler' "$ROLLBACK" || fail 'rollback does not restore Certbot timers'
grep -Fq 'panel_tls_snapshot_validate "$pending_snapshot_path/panel-tls"' "$FINALIZER" \
    || fail 'pending finalizer does not enforce the v5 TLS payload'
grep -Fq 'panel_tls_capture_scheduler_states_to_service_ledger' "$UPDATE" \
    || fail 'update does not bind Certbot scheduler state to the service ledger'
grep -Fq 'panel_tls_snapshot_assert_source_unchanged' "$UPDATE" \
    || fail 'update does not prove the captured TLS source remained unchanged'
grep -Fq 'snapshot version 4 predates exact panel TLS rollback state' "$ROLLBACK" \
    || fail 'legacy v4 snapshots are not rejected with an actionable fail-closed reason'

line_of() {
    grep -n -m1 -F "$2" "$1" | cut -d: -f1
}
capture_line=$(line_of "$UPDATE" 'panel_tls_snapshot_capture')
manifest_line=$(line_of "$UPDATE" 'xargs -0 sha256sum > SHA256SUMS')
[[ "$capture_line" -lt "$manifest_line" ]] || fail 'TLS capture is outside the signed snapshot boundary'
manifest_verify_line=$(line_of "$ROLLBACK" 'snapshot checksum verification failed')
tls_validate_line=$(line_of "$ROLLBACK" 'panel TLS compatibility snapshot is missing or invalid')
[[ "$manifest_verify_line" -lt "$tls_validate_line" ]] \
    || fail 'rollback interprets TLS payload before the outer manifest is verified'
quiesce_line=$(line_of "$ROLLBACK" 'panel_tls_quiesce_certbot_scheduler')
restore_line=$(line_of "$ROLLBACK" 'panel_tls_restore_snapshot')
first_install_line=$(line_of "$ROLLBACK" '    restore_product_resources')
[[ "$quiesce_line" -lt "$restore_line" && "$restore_line" -lt "$first_install_line" ]] \
    || fail 'TLS restore ordering is not fail-closed before release byte restore'

# Path-based staging never accepts a service-owned parent. Production rollback
# must temporarily secure the exact data-parent inode as root and restore the
# normal service ownership only after TLS publication is complete.
(
    unset CELIKPANEL_TLS_SNAPSHOT_TEST_ROOT
    # shellcheck source=deploy/panel-tls-snapshot.sh
    source "$HELPER"
    if _panel_tls_safe_parent_component_metadata /var/lib/celikpanel 1 '' 991 992 750; then
        fail 'production service-owned data leaf was accepted for path-based staging'
    fi
    _panel_tls_safe_parent_component_metadata /var/lib/celikpanel 1 '' 0 0 750 \
        || fail 'root-owned production data leaf was rejected'
    if _panel_tls_safe_parent_component_metadata /var/lib 0 '' 991 992 750; then
        fail 'service ownership escaped the exact production leaf'
    fi
    _panel_tls_safe_parent_component_metadata /var/lib 0 '' 0 0 755 \
        || fail 'root-owned production ancestor was rejected'
    if _panel_tls_safe_parent_component_metadata /tmp/test-root 1 /tmp/test-root 991 992 750; then
        fail 'test-mode path received the production service-owner exception'
    fi
)
grep -Fq 'panel_tls_secure_restore_parent "$PANEL_TLS_DIR"' "$ROLLBACK" \
    || fail 'rollback does not secure the TLS data parent before restore'
grep -Fq 'panel_tls_restore_service_parent "$PANEL_TLS_DIR"' "$ROLLBACK" \
    || fail 'rollback does not restore the TLS data parent ownership'
secure_line=$(line_of "$ROLLBACK" 'panel_tls_secure_restore_parent "$PANEL_TLS_DIR"')
restore_owner_line=$(line_of "$ROLLBACK" 'panel_tls_restore_service_parent "$PANEL_TLS_DIR"')
[[ "$secure_line" -lt "$restore_line" && "$restore_line" -lt "$restore_owner_line" ]] \
    || fail 'rollback TLS parent ownership transition does not surround publication'

[[ $(id -u) -eq 0 ]] || {
    printf 'SKIP: functional TLS filesystem contract requires root\n'
    exit 0
}

TEST_ROOT=$(mktemp -d /tmp/celikpanel-tls-contract.XXXXXXXX)
trap 'rm -rf -- "$TEST_ROOT"' EXIT
chmod 0700 "$TEST_ROOT"
export CELIKPANEL_TLS_SNAPSHOT_TEST_ROOT=$TEST_ROOT

TLS_DIR=$TEST_ROOT/tls
PENDING=$TEST_ROOT/agent/panel-certificate-activation.json
HOOK=$TEST_ROOT/etc/letsencrypt/renewal-hooks/deploy/celikpanel-panel-cert
SNAPSHOT=$TEST_ROOT/snapshot
TLS_SNAPSHOT=$SNAPSHOT/panel-tls
LEDGER=$SNAPSHOT/service-states.tsv
VERSION=.panel-cert-0123456789abcdef0123456789abcdef

install -d -m 0700 "$TEST_ROOT/agent" "$SNAPSHOT" "$TLS_SNAPSHOT"
printf '%s\t%s\t%s\n' \
    celikpanel-agent.service enabled active \
    celikpanel-panel.service enabled active \
    celikpanel-firewall-restore.service enabled inactive >"$LEDGER"
chmod 0600 "$LEDGER"
install -d -m 0755 "$TEST_ROOT/etc" "$TEST_ROOT/etc/letsencrypt" \
    "$TEST_ROOT/etc/letsencrypt/renewal-hooks" \
    "$TEST_ROOT/etc/letsencrypt/renewal-hooks/deploy"
install -d -m 0750 "$TLS_DIR" "$TLS_DIR/$VERSION"
printf 'CERT-A\n' > "$TLS_DIR/$VERSION/panel.crt"
printf 'KEY-A\n' > "$TLS_DIR/$VERSION/panel.key"
printf 'boston.celikhost.com\n' > "$TLS_DIR/$VERSION/panel.domain"
chmod 0640 "$TLS_DIR/$VERSION/panel.crt" "$TLS_DIR/$VERSION/panel.key"
chmod 0600 "$TLS_DIR/$VERSION/panel.domain"
ln -s "$VERSION" "$TLS_DIR/current"
printf '#!/bin/sh\nexit 0\n' > "$HOOK"
chmod 0755 "$HOOK"
printf '{"version":1,"phase":"pending_source"}\n' > "$PENDING"
chmod 0600 "$PENDING"

TIMER_CONTENT='[Timer]\nOnCalendar=*-*-* 00,12:00:00\n'
TIMER_ACTIVE=active
TIMER_ENABLED=enabled
systemctl() {
    local command=$1
    shift
    case "$command" in
        show)
            local property= unit=${*: -1}
            for argument in "$@"; do
                case "$argument" in --property=*) property=${argument#--property=} ;; esac
            done
            case "$property:$unit" in
                LoadState:certbot.timer) printf 'loaded\n' ;;
                LoadState:certbot-renew.timer) printf 'not-found\n' ;;
                LoadState:certbot.service) printf 'not-found\n' ;;
                LoadState:certbot-renew.service) printf 'not-found\n' ;;
                *) return 1 ;;
            esac
            ;;
        is-enabled)
            # LEGACY_IS_ENABLED=1: systemd before 253 (Debian 12, Ubuntu 22.04)
            # prints nothing for a unit that does not exist and exits 1.
            case "${*: -1}" in
                certbot.timer) printf '%s\n' "$TIMER_ENABLED" ;;
                *) [[ ${LEGACY_IS_ENABLED:-0} == 1 ]] || printf 'not-found\n'; return 1 ;;
            esac
            ;;
        is-active)
            case "${*: -1}" in
                certbot.timer) printf '%s\n' "$TIMER_ACTIVE" ;;
                certbot-renew.timer) printf '%s\n' "${RENEW_ACTIVE:-inactive}"; return 3 ;;
                certbot-renew.timer|certbot.service|certbot-renew.service) printf 'inactive\n'; return 3 ;;
                *) return 4 ;;
            esac
            ;;
        cat)
            [[ "${*: -1}" == certbot.timer ]] || return 1
            printf '%b' "$TIMER_CONTENT"
            ;;
        stop) [[ "${*: -1}" != certbot.timer ]] || TIMER_ACTIVE=inactive ;;
        start) [[ "${*: -1}" != certbot.timer ]] || TIMER_ACTIVE=active ;;
        enable) TIMER_ENABLED=enabled ;;
        disable) TIMER_ENABLED=disabled ;;
        unmask) : ;;
        mask) TIMER_ENABLED=masked ;;
        *) return 1 ;;
    esac
}

# shellcheck source=deploy/panel-tls-snapshot.sh
source "$HELPER"

# A fresh install historically created this exact two-file layout as the panel
# service user. Reject any extra object, then prove normalization changes only
# metadata, preserves bytes, and is safe to repeat after an interrupted retry.
ATOMIC_TLS_DIR=$TEST_ROOT/atomic-tls
mv -- "$TLS_DIR" "$ATOMIC_TLS_DIR"
install -d -m 0700 "$TLS_DIR"
printf 'FRESH-CERT\n' >"$TLS_DIR/panel.crt"
printf 'FRESH-KEY\n' >"$TLS_DIR/panel.key"
chmod 0600 "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
chown -R 65534:65534 -- "$TLS_DIR"
printf 'unexpected\n' >"$TLS_DIR/unexpected"
chown 65534:65534 "$TLS_DIR/unexpected"
chmod 0600 "$TLS_DIR/unexpected"
expect_tls_failure_with_stderr 'legacy TLS normalization accepted an extra object' panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 65534
[[ $(stat -Lc '%u:%g:%a' "$TLS_DIR") == 65534:65534:700 ]] || fail 'rejected legacy TLS normalization changed root metadata'
rm -f -- "$TLS_DIR/unexpected"
LEGACY_CERT_SHA=$(sha256sum "$TLS_DIR/panel.crt")
LEGACY_CERT_SHA=${LEGACY_CERT_SHA%% *}
LEGACY_KEY_SHA=$(sha256sum "$TLS_DIR/panel.key")
LEGACY_KEY_SHA=${LEGACY_KEY_SHA%% *}
panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 65534 || fail 'fresh legacy TLS normalization failed'
[[ $(stat -Lc '%u:%g:%a' "$TLS_DIR") == 0:65534:750 ]] || fail 'normalized legacy TLS root metadata is wrong'
[[ $(stat -Lc '%u:%g:%a' "$TLS_DIR/panel.crt") == 0:65534:640 ]] || fail 'normalized legacy certificate metadata is wrong'
[[ $(stat -Lc '%u:%g:%a' "$TLS_DIR/panel.key") == 0:65534:640 ]] || fail 'normalized legacy key metadata is wrong'
NORMALIZED_CERT_SHA=$(sha256sum "$TLS_DIR/panel.crt")
NORMALIZED_CERT_SHA=${NORMALIZED_CERT_SHA%% *}
NORMALIZED_KEY_SHA=$(sha256sum "$TLS_DIR/panel.key")
NORMALIZED_KEY_SHA=${NORMALIZED_KEY_SHA%% *}
[[ $NORMALIZED_CERT_SHA == "$LEGACY_CERT_SHA" && $NORMALIZED_KEY_SHA == "$LEGACY_KEY_SHA" ]] || fail 'legacy TLS normalization changed certificate bytes'
panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 65534 || fail 'legacy TLS normalization is not retry-safe'
LEGACY_TLS_SNAPSHOT=$SNAPSHOT/legacy-panel-tls
install -d -m 0700 "$LEGACY_TLS_SNAPSHOT"
panel_tls_snapshot_capture "$LEGACY_TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" \
    || fail 'normalized legacy TLS snapshot capture failed'
[[ $(stat -Lc '%u:%g' "$LEGACY_TLS_SNAPSHOT/managed/panel.crt") == 0:65534 ]] \
    || fail 'legacy certificate snapshot did not preserve its trusted group'
[[ $(stat -Lc '%u:%g' "$LEGACY_TLS_SNAPSHOT/managed/panel.key") == 0:65534 ]] \
    || fail 'legacy key snapshot did not preserve its trusted group'
grep -Fq $'F\tpanel.key\t0\t65534\t640\t' "$LEGACY_TLS_SNAPSHOT/managed.manifest" \
    || fail 'legacy key source ownership was not preserved in the manifest'
rm -rf -- "$LEGACY_TLS_SNAPSHOT"
rm -rf -- "$TLS_DIR"
mv -- "$ATOMIC_TLS_DIR" "$TLS_DIR"

# Exercise the updater's normalization entry point before snapshot capture.
# Güncelleyicinin normalleştirme girişini snapshot kaydından önce sına.
tls_tree_proof() {
    find "$TLS_DIR" -printf '%y %m %U %G %i %n %T@ %p %l\n' | LC_ALL=C sort
    find "$TLS_DIR" -type f -exec sha256sum -- {} + | LC_ALL=C sort
}
ATOMIC_BEFORE=$(tls_tree_proof)
panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0 || fail 'atomic-only TLS normalization failed'
[[ $(tls_tree_proof) == "$ATOMIC_BEFORE" ]] || fail 'atomic-only TLS tree changed'
printf 'BOOTSTRAP-CERT\n' >"$TLS_DIR/panel.crt"
printf 'BOOTSTRAP-KEY\n' >"$TLS_DIR/panel.key"
chmod 0640 "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
MIXED_BEFORE=$(tls_tree_proof)
for retry in 1 2; do
    panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0 || fail 'mixed atomic/bootstrap TLS normalization failed'
    [[ $(tls_tree_proof) == "$MIXED_BEFORE" ]] || fail 'mixed atomic/bootstrap tree changed'
done
printf 'unrecognized\n' >"$TLS_DIR/unexpected"
REJECT_BEFORE=$(tls_tree_proof)
expect_tls_failure_with_stderr 'mixed TLS tree accepted an unexpected entry' panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
[[ $(tls_tree_proof) == "$REJECT_BEFORE" ]] || fail 'invalid mixed TLS tree was mutated'
rm -- "$TLS_DIR/unexpected"
chown 65534 "$TLS_DIR/$VERSION/panel.key"
REJECT_BEFORE=$(tls_tree_proof)
expect_tls_failure_with_stderr 'atomic service-owned key was silently repaired' panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
[[ $(tls_tree_proof) == "$REJECT_BEFORE" ]] || fail 'unsafe atomic key was mutated'
chown 0 "$TLS_DIR/$VERSION/panel.key"
rm -- "$TLS_DIR/current"
ln -s ../outside "$TLS_DIR/current"
REJECT_BEFORE=$(tls_tree_proof)
expect_tls_failure_with_stderr 'escaping current symlink was accepted' panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
[[ $(tls_tree_proof) == "$REJECT_BEFORE" ]] || fail 'escaping symlink was mutated'
rm -- "$TLS_DIR/current" "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
ln -s "$VERSION" "$TLS_DIR/current"

# A slow first start: the panel created its first pair (its own user, 0600)
# after install's normalization had nothing to do, and a certificate was then
# issued beside it. The update repairs only that top-level pair, byte for
# byte, and refuses every unsafe variant with the tree unchanged.
# Yavaş ilk açılış: panelin kendi oluşturduğu ilk çift, verilen sertifikanın
# yanında yalnız üst düzeyde onarılır; güvensiz her biçim ağacı değiştirmeden reddedilir.
PAIR_SAVED=$TEST_ROOT/pair-saved
install -d -m 0700 "$PAIR_SAVED"
printf 'SLOW-START-CERT\n' >"$PAIR_SAVED/panel.crt"
printf 'SLOW-START-KEY\n' >"$PAIR_SAVED/panel.key"
put_panel_owned_pair() {
    rm -f -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
    cp -- "$PAIR_SAVED/panel.crt" "$PAIR_SAVED/panel.key" "$TLS_DIR/"
    chown 65534:0 -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
    chmod 0600 -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
}
tls_tree_proof_without_pair() {
    find "$TLS_DIR" ! -path "$TLS_DIR/panel.crt" ! -path "$TLS_DIR/panel.key" \
        -printf '%y %m %U %G %i %n %T@ %C@ %p %l\n' | LC_ALL=C sort
    find "$TLS_DIR" -type f ! -path "$TLS_DIR/panel.crt" ! -path "$TLS_DIR/panel.key" \
        -exec sha256sum -- {} + | LC_ALL=C sort
}
for fault in symlink hardlink group-writable other-group root-panel-owned versioned-key; do
    put_panel_owned_pair
    case "$fault" in
        symlink) rm -- "$TLS_DIR/panel.key"; ln -s "$PAIR_SAVED/panel.key" "$TLS_DIR/panel.key" ;;
        hardlink) ln -- "$TLS_DIR/panel.key" "$TEST_ROOT/pair-hardlink" ;;
        group-writable) chmod 0620 -- "$TLS_DIR/panel.key" ;;
        other-group) chgrp 65534 -- "$TLS_DIR/panel.key" ;;
        root-panel-owned) chown 65534 -- "$TLS_DIR" ;;
        versioned-key) chown 65534 -- "$TLS_DIR/$VERSION/panel.key" ;;
    esac
    REJECT_BEFORE=$(tls_tree_proof)
    expect_tls_failure_with_stderr "unsafe panel-owned pair beside issued certificates ($fault) was accepted" \
        panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
    [[ $(tls_tree_proof) == "$REJECT_BEFORE" ]] || fail "refused panel-owned pair ($fault) changed the TLS tree"
    rm -f -- "$TEST_ROOT/pair-hardlink"
    chown 0 -- "$TLS_DIR" "$TLS_DIR/$VERSION/panel.key"
done
put_panel_owned_pair
PAIR_REST_BEFORE=$(tls_tree_proof_without_pair)
PAIR_INODES_BEFORE=$(stat -c '%i' -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key")
expect_tls_success_without_stderr 'panel-owned first pair beside issued certificates was not repaired' \
    panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
for pair_file in panel.crt panel.key; do
    [[ $(stat -c '%F:%u:%g:%a:%h' -- "$TLS_DIR/$pair_file") == 'regular file:0:0:640:1' ]] \
        || fail "repaired $pair_file beside issued certificates is not root:<panel gid> 0640"
    cmp -s -- "$PAIR_SAVED/$pair_file" "$TLS_DIR/$pair_file" || fail "repair changed the bytes of $pair_file"
done
[[ $(stat -c '%i' -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key") == "$PAIR_INODES_BEFORE" ]] \
    || fail 'repair replaced the pair files instead of changing their metadata'
[[ $(tls_tree_proof_without_pair) == "$PAIR_REST_BEFORE" ]] || fail 'pair repair changed the rest of the TLS tree'
PAIR_REPAIRED=$(tls_tree_proof)
expect_tls_success_without_stderr 'repaired pair beside issued certificates was refused on the second run' \
    panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
[[ $(tls_tree_proof) == "$PAIR_REPAIRED" ]] || fail 'second run changed the repaired TLS tree'
# An interrupted repair (one file done, one still panel-owned) finishes on retry.
chown 65534:0 -- "$TLS_DIR/panel.key"; chmod 0600 -- "$TLS_DIR/panel.key"
panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0 || fail 'half-repaired pair was not finished on retry'
[[ $(stat -c '%u:%g:%a' -- "$TLS_DIR/panel.key") == 0:0:640 ]] || fail 'retry did not finish the half-repaired pair'
rm -rf -- "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key" "$PAIR_SAVED"

# A successful issuance retains a fourth, root-only recovery receipt even
# after renewal makes a different three-file version current.
# Sertifika işlem kaydı, yenileme yeni sürümü etkinleştirse de eski sürümde kalır.
ISSUE_VERSION=.panel-cert-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
RECEIPT_NAME=.panel-certificate-issue-receipt.json
RECEIPT_PATH=$TLS_DIR/$ISSUE_VERSION/$RECEIPT_NAME
cp -a -- "$TLS_DIR/$VERSION" "$TLS_DIR/$ISSUE_VERSION"
printf '{"schema":"panel-certificate-issue-receipt/v1","request_id":"%032d","qualifier":"panel-certificate-issue/v1:sha256:%064d","domain":"boston.celikhost.com","leaf_sha256":"%064d"}\n' 1 2 3 >"$RECEIPT_PATH"
chmod 0600 "$RECEIPT_PATH"
RECEIPT_SAVED=$TEST_ROOT/receipt-saved
cp -a -- "$RECEIPT_PATH" "$RECEIPT_SAVED"
RECEIPT_META=$(stat -Lc '%u:%g:%a:%h:%s:%y' "$RECEIPT_PATH")
ISSUE_BEFORE=$(tls_tree_proof)
panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0 || fail 'retained issuance receipt was rejected beside renewed current version'
[[ $(tls_tree_proof) == "$ISSUE_BEFORE" ]] || fail 'issuance receipt normalization changed the TLS tree'
for fault in mode owner group hardlink empty oversize symlink unknown; do
    case "$fault" in
        mode) chmod 0640 "$RECEIPT_PATH" ;;
        owner) chown 65534 "$RECEIPT_PATH" ;;
        group) chown :65534 "$RECEIPT_PATH" ;;
        hardlink) ln -- "$RECEIPT_PATH" "$TEST_ROOT/receipt-hardlink" ;;
        empty) : >"$RECEIPT_PATH" ;;
        oversize) printf '%01025d' 0 >"$RECEIPT_PATH" ;;
        symlink) rm -- "$RECEIPT_PATH"; ln -s "$RECEIPT_SAVED" "$RECEIPT_PATH" ;;
        unknown) printf 'unexpected\n' >"$TLS_DIR/$ISSUE_VERSION/receipt-extra.json" ;;
    esac
    REJECT_BEFORE=$(tls_tree_proof)
    expect_tls_failure_with_stderr "unsafe issuance receipt ($fault) was accepted" \
        panel_tls_normalize_legacy_self_signed "$TLS_DIR" 65534 0
    [[ $(tls_tree_proof) == "$REJECT_BEFORE" ]] || fail "receipt rejection ($fault) changed the TLS tree"
    rm -f -- "$RECEIPT_PATH" "$TEST_ROOT/receipt-hardlink" "$TLS_DIR/$ISSUE_VERSION/receipt-extra.json"
    cp -a -- "$RECEIPT_SAVED" "$RECEIPT_PATH"
done

# a125 lab (Debian 12, systemd 252): a missing certbot-renew.timer reads as
# not-found from LoadState although is-enabled prints nothing.
LEGACY_LEDGER=$TEST_ROOT/legacy-service-states.tsv
cp -- "$LEDGER" "$LEGACY_LEDGER"; chmod 0600 "$LEGACY_LEDGER"
LEGACY_IS_ENABLED=1
panel_tls_capture_scheduler_states_to_service_ledger "$LEGACY_LEDGER" \
    || fail 'scheduler ledger capture failed on systemd before 253'
LEGACY_IS_ENABLED=0
[[ $(wc -l <"$LEGACY_LEDGER") -eq 5 ]] || fail 'legacy scheduler ledger is not canonical five rows'
grep -Fxq "$(printf 'certbot-renew.timer\tnot-found\tinactive')" "$LEGACY_LEDGER" \
    || fail 'legacy scheduler ledger did not record the missing timer as not-found'
# A refused second row writes nothing: the ledger keeps the three rows the
# recovery guard accepts (four rows left the panel down with recovery refused).
REFUSED_LEDGER=$TEST_ROOT/refused-service-states.tsv
cp -- "$LEDGER" "$REFUSED_LEDGER"; chmod 0600 "$REFUSED_LEDGER"
RENEW_ACTIVE=activating
expect_tls_failure_with_stderr 'an unstable second scheduler row was accepted' \
    panel_tls_capture_scheduler_states_to_service_ledger "$REFUSED_LEDGER"
RENEW_ACTIVE=inactive
cmp -s -- "$LEDGER" "$REFUSED_LEDGER" || fail 'a refused scheduler capture changed the three-row ledger'
rm -f -- "$LEGACY_LEDGER" "$REFUSED_LEDGER"

panel_tls_capture_scheduler_states_to_service_ledger "$LEDGER" \
    || fail 'scheduler ledger capture failed'
[[ $(wc -l <"$LEDGER") -eq 5 ]] || fail 'scheduler ledger is not canonical five rows'
panel_tls_snapshot_capture "$TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" "$LEDGER" \
    || fail 'atomic TLS snapshot capture failed'
panel_tls_snapshot_scheduler_matches_service_ledger "$TLS_SNAPSHOT" "$LEDGER" \
    || fail 'scheduler snapshot/ledger mismatch'
[[ ! -L "$TLS_SNAPSHOT/managed/$VERSION" ]] || fail 'snapshot encoded a managed version as a symlink'
[[ "$(cat "$TLS_SNAPSHOT/layout.state")" == atomic ]] || fail 'atomic layout marker missing'
cmp -s -- "$RECEIPT_SAVED" "$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME" \
    || fail 'snapshot dropped or changed the retained issuance receipt'
[[ $(stat -Lc '%u:%g:%a:%h:%s:%y' "$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME") == "$RECEIPT_META" ]] \
    || fail 'snapshot changed issuance receipt metadata'
grep -Fq "$(printf 'F\t%s/%s\t0\t0\t600\t' "$ISSUE_VERSION" "$RECEIPT_NAME")" "$TLS_SNAPSHOT/managed.manifest" \
    || fail 'snapshot manifest omitted issuance receipt provenance'
chmod 0640 "$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME"
expect_tls_failure_with_stderr 'snapshot accepted group-readable issuance receipt' panel_tls_snapshot_validate "$TLS_SNAPSHOT"
chmod 0600 "$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME"
printf 'changed-receipt\n' >"$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME"
expect_tls_failure_with_stderr 'snapshot accepted changed issuance receipt bytes' panel_tls_snapshot_validate "$TLS_SNAPSHOT"
cp -a -- "$RECEIPT_SAVED" "$TLS_SNAPSHOT/managed/$ISSUE_VERSION/$RECEIPT_NAME"
HOOK_META=$(stat -Lc '%u:%g:%a:%Y:%y' "$HOOK")
PENDING_META=$(stat -Lc '%u:%g:%a:%Y:%y' "$PENDING")

panel_tls_certbot_scheduler_matches_snapshot "$TLS_SNAPSHOT" || fail 'recorded Certbot scheduler state was not recognised'
panel_tls_quiesce_certbot_scheduler "$TLS_SNAPSHOT" || fail 'Certbot scheduler quiesce failed'
[[ "$TIMER_ACTIVE" == inactive ]] || fail 'Certbot timer remained active'
# F2 (upd3): a paused scheduler is not its recorded state; the read-only check
# changes nothing and the recovery runner restores only on this answer.
if panel_tls_certbot_scheduler_matches_snapshot "$TLS_SNAPSHOT" 2>/dev/null; then
    fail 'paused Certbot scheduler was reported as its recorded state'
fi
[[ "$TIMER_ACTIVE" == inactive ]] || fail 'read-only scheduler check changed the timer'
expect_tls_success_without_stderr 'unchanged published TLS source proof' panel_tls_snapshot_assert_source_unchanged "$TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" quiesced

fail_find_validation() {
    CELIKPANEL_TLS_SNAPSHOT_TEST_FAIL_FIND=1 panel_tls_snapshot_validate "$TLS_SNAPSHOT"
}
fail_mountinfo_source_proof() {
    CELIKPANEL_TLS_SNAPSHOT_TEST_FAIL_MOUNTINFO=1 panel_tls_snapshot_assert_source_unchanged "$TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" quiesced
}
expect_tls_failure_with_stderr 'injected find failure was accepted' fail_find_validation
expect_tls_failure_with_stderr 'injected mountinfo failure was accepted' fail_mountinfo_source_proof
expect_tls_failure_with_stderr 'not-found active tuple was accepted' _panel_tls_validate_unit_state_tuple scheduler certbot.timer not-found not-found active
expect_tls_failure_with_stderr 'masked enabled tuple was accepted' _panel_tls_validate_unit_state_tuple scheduler certbot.timer masked enabled inactive
# Replace all managed state with a legacy/different view, then prove exact
# rollback and scheduler restoration.
rm -rf -- "$TLS_DIR"
install -d -m 0750 "$TLS_DIR"
printf 'CERT-B\n' > "$TLS_DIR/panel.crt"
printf 'KEY-B\n' > "$TLS_DIR/panel.key"
chmod 0640 "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
printf '#!/bin/sh\nexit 9\n' > "$HOOK"
chmod 0755 "$HOOK"
printf '{"version":1,"phase":"pending_verify"}\n' > "$PENDING"
chmod 0600 "$PENDING"

expect_tls_failure_with_stderr 'mutated TLS source was accepted' panel_tls_snapshot_assert_source_unchanged "$TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" quiesced
panel_tls_restore_snapshot "$TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" \
    || fail 'TLS snapshot restore failed'
[[ "$(readlink "$TLS_DIR/current")" == "$VERSION" ]] || fail 'atomic current link was not restored'
cmp -s -- "$RECEIPT_SAVED" "$RECEIPT_PATH" || fail 'restore dropped or changed retained issuance receipt'
[[ $(stat -Lc '%u:%g:%a:%h:%s:%y' "$RECEIPT_PATH") == "$RECEIPT_META" ]] \
    || fail 'restore changed issuance receipt metadata'
cmp -s "$TLS_DIR/$VERSION/panel.crt" "$TLS_SNAPSHOT/managed/$VERSION/panel.crt" \
    || fail 'active certificate bytes differ after restore'
cmp -s "$PENDING" "$TLS_SNAPSHOT/pending/panel-certificate-activation.json" \
    || fail 'pending activation bytes differ after restore'
cmp -s "$HOOK" "$TLS_SNAPSHOT/hook/celikpanel-panel-cert" \
    || fail 'deploy hook bytes differ after restore'
[[ "$(stat -Lc '%u:%g:%a:%Y:%y' "$HOOK")" == "$HOOK_META" ]] \
    || fail 'deploy hook metadata differs after restore'
[[ "$(stat -Lc '%u:%g:%a:%Y:%y' "$PENDING")" == "$PENDING_META" ]] \
    || fail 'pending activation metadata differs after restore'
panel_tls_restore_certbot_scheduler "$TLS_SNAPSHOT" \
    || fail 'Certbot scheduler restore failed'
[[ "$TIMER_ACTIVE" == active && "$TIMER_ENABLED" == enabled ]] \
    || fail 'Certbot timer state differs after restore'
panel_tls_certbot_scheduler_matches_snapshot "$TLS_SNAPSHOT" || fail 'restored Certbot scheduler was not recognised'

TIMER_CONTENT='[Timer]\nOnCalendar=hourly\n'
if panel_tls_quiesce_certbot_scheduler "$TLS_SNAPSHOT" 2>/dev/null; then
    fail 'effective Certbot timer content drift was accepted'
fi

# Absence is state, not an instruction to leave whatever a newer release
# created behind. Prove rollback removes a new TLS tree, hook and pending file.
TIMER_CONTENT='[Timer]\nOnCalendar=*-*-* 00,12:00:00\n'
ABSENT_SNAPSHOT=$TEST_ROOT/absent-snapshot
ABSENT_TLS_SNAPSHOT=$ABSENT_SNAPSHOT/panel-tls
ABSENT_LEDGER=$ABSENT_SNAPSHOT/service-states.tsv
rm -rf -- "$TLS_DIR"
rm -f -- "$HOOK" "$PENDING"
rm -rf -- "$TEST_ROOT/etc/letsencrypt"
install -d -m 0700 "$ABSENT_SNAPSHOT" "$ABSENT_TLS_SNAPSHOT"
cp -- "$LEDGER" "$ABSENT_LEDGER"
chmod 0600 "$ABSENT_LEDGER"
panel_tls_snapshot_capture "$ABSENT_TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" "$ABSENT_LEDGER" \
    || fail 'absent TLS snapshot capture failed'
[[ ! -e "$TEST_ROOT/etc/letsencrypt" && ! -L "$TEST_ROOT/etc/letsencrypt" ]] \
    || fail 'absent renewal-hook snapshot created its missing parent hierarchy'
panel_tls_snapshot_scheduler_matches_service_ledger "$ABSENT_TLS_SNAPSHOT" "$ABSENT_LEDGER" \
    || fail 'absent scheduler snapshot/ledger mismatch'
[[ "$(cat "$ABSENT_TLS_SNAPSHOT/layout.state")" == absent ]] \
    || fail 'absent TLS layout marker missing'
panel_tls_quiesce_certbot_scheduler "$ABSENT_TLS_SNAPSHOT" \
    || fail 'missing-parent scheduler quiesce failed'
panel_tls_snapshot_assert_source_unchanged \
    "$ABSENT_TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" quiesced \
    || fail 'missing renewal-hook parent was rejected after snapshot'
panel_tls_restore_snapshot "$ABSENT_TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" \
    || fail 'missing-parent absent TLS snapshot restore failed'
[[ ! -e "$TEST_ROOT/etc/letsencrypt" && ! -L "$TEST_ROOT/etc/letsencrypt" ]] \
    || fail 'absent rollback created the missing renewal-hook parent hierarchy'
panel_tls_restore_certbot_scheduler "$ABSENT_TLS_SNAPSHOT" \
    || fail 'missing-parent scheduler restore failed'

SYMLINK_SNAPSHOT=$TEST_ROOT/symlink-parent-snapshot
install -d -m 0700 "$SYMLINK_SNAPSHOT" "$TEST_ROOT/redirected-letsencrypt"
ln -s "$TEST_ROOT/redirected-letsencrypt" "$TEST_ROOT/etc/letsencrypt"
expect_tls_failure_with_stderr 'symlinked missing renewal-hook ancestor was accepted' \
    panel_tls_snapshot_capture "$SYMLINK_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" "$ABSENT_LEDGER"
rm -f -- "$TEST_ROOT/etc/letsencrypt"
rm -rf -- "$SYMLINK_SNAPSHOT" "$TEST_ROOT/redirected-letsencrypt"

install -d -m 0755 "$TEST_ROOT/etc/letsencrypt" \
    "$TEST_ROOT/etc/letsencrypt/renewal-hooks" \
    "$TEST_ROOT/etc/letsencrypt/renewal-hooks/deploy"
install -d -m 0750 "$TLS_DIR"
printf 'NEW-CERT\n' > "$TLS_DIR/panel.crt"
printf 'NEW-KEY\n' > "$TLS_DIR/panel.key"
chmod 0640 "$TLS_DIR/panel.crt" "$TLS_DIR/panel.key"
printf '#!/bin/sh\nexit 7\n' > "$HOOK"
chmod 0755 "$HOOK"
printf '{"version":1,"phase":"pending_publish"}\n' > "$PENDING"
chmod 0600 "$PENDING"
panel_tls_quiesce_certbot_scheduler "$ABSENT_TLS_SNAPSHOT" \
    || fail 'absent-state scheduler quiesce failed'
panel_tls_restore_snapshot "$ABSENT_TLS_SNAPSHOT" "$TLS_DIR" "$PENDING" "$HOOK" \
    || fail 'absent TLS snapshot restore failed'
[[ ! -e "$TLS_DIR" && ! -L "$TLS_DIR" ]] || fail 'new TLS tree survived absent-state rollback'
[[ ! -e "$HOOK" && ! -L "$HOOK" ]] || fail 'new deploy hook survived absent-state rollback'
[[ ! -e "$PENDING" && ! -L "$PENDING" ]] || fail 'new pending state survived absent-state rollback'
panel_tls_restore_certbot_scheduler "$ABSENT_TLS_SNAPSHOT" \
    || fail 'absent-state scheduler restore failed'

# Frankfurt 2026-10-16: the owner's native renewal units, not a fixed idle
# picture. Turning certbot.timer (Persistent=true, randomized delay) back on
# may start certbot.service at once; a renewal may also be running or have
# failed before the update. None of these is an update failure, and the
# updater never stops, starts or resets the owner's renewal run (D-022, D-025).
# Frankfurt 2026-10-16: zamanlayıcı yeniden açılınca hemen başlayan yenileme,
# önceden başarısız ya da süren yenileme güncelleme hatası değildir.
# shellcheck source=deploy/test-fixture-certbot-renewal.sh
source "$ROOT/deploy/test-fixture-certbot-renewal.sh"
export CELIKPANEL_CERTBOT_RUN_WAIT_SECONDS=3
RENEWAL_ERR=$TEST_ROOT/renewal.err
expect_no_renewal_violation() {
    [[ -z $(certbot_fixture_violations) ]] || fail "$1: the owner's renewal was touched: $(certbot_fixture_violations)"
}

for trigger in activating active finished-ok finished-failed; do
    certbot_fixture_init "$TEST_ROOT/renewal-fixture"
    certbot_fixture_set trigger "$trigger"
    snap=$(certbot_fixture_capture "$TEST_ROOT" "trigger-$trigger") || fail "capture before a triggering timer ($trigger) failed"
    panel_tls_quiesce_certbot_scheduler "$snap" || fail "quiesce before a triggering timer ($trigger) failed"
    [[ $(certbot_fixture_get timer-active) == inactive ]] || fail "timer stayed active while paused ($trigger)"
    invocation_before=$(certbot_fixture_get invocation)
    panel_tls_restore_certbot_scheduler "$snap" 2>"$RENEWAL_ERR" ||
        { cat -- "$RENEWAL_ERR" >&2; fail "a timer start that starts its renewal ($trigger) failed the scheduler restore"; }
    [[ $(certbot_fixture_get invocation) != "$invocation_before" ]] || fail "fixture: the timer start did not start its renewal ($trigger)"
    [[ $(certbot_fixture_get timer-active) == active && $(certbot_fixture_get timer-enabled) == enabled ]] ||
        fail "timer not restored when its renewal started ($trigger)"
    case "$trigger" in
        activating|active) expected_run=$trigger; expected_note='is running now' ;;
        finished-ok) expected_run=inactive; expected_note='ran when its timer was turned back on and finished' ;;
        finished-failed) expected_run=failed; expected_note='not an update failure' ;;
    esac
    [[ $(certbot_fixture_get run) == "$expected_run" ]] || fail "restore changed the renewal run ($trigger)"
    grep -Fq -- "$expected_note" "$RENEWAL_ERR" || fail "renewal run after the timer start not explained ($trigger)"
    expect_no_renewal_violation "timer start ($trigger)"
    panel_tls_certbot_scheduler_matches_snapshot "$snap" ||
        fail "restored scheduler with a started renewal ($trigger) was not recognised as its recorded state"
    # A recovery attempt that repeats the restore pauses again first: it waits
    # for the started renewal instead of stopping it.
    if [[ $trigger == activating ]]; then
        certbot_fixture_set finish-after 2
        certbot_fixture_set finish-state inactive
        panel_tls_quiesce_certbot_scheduler "$snap" 2>"$RENEWAL_ERR" || fail 'repeated pause did not wait for the started renewal'
        grep -Fq 'waiting up to 3s' "$RENEWAL_ERR" || fail 'waiting for a running renewal is not explained'
        [[ $(certbot_fixture_get run) == inactive ]] || fail 'repeated pause did not let the renewal finish by itself'
        certbot_fixture_set trigger none
        panel_tls_restore_certbot_scheduler "$snap" 2>/dev/null || fail 'repeated restore failed'
        expect_no_renewal_violation 'repeated pause'
    fi
done

# The renewal's last run failed before the update: capture, pause and restore
# all accept it as the owner's state and leave it failed.
certbot_fixture_init "$TEST_ROOT/renewal-fixture"
certbot_fixture_set run failed
snap=$(certbot_fixture_capture "$TEST_ROOT" failed-before 2>"$RENEWAL_ERR") ||
    { cat -- "$RENEWAL_ERR" >&2; fail 'a failed renewal before the update stopped the TLS capture'; }
grep -Fq 'before this update, failed' "$RENEWAL_ERR" || fail 'failed renewal before the update not reported as the owner result'
grep -Fqx "$(printf 'certbot.service\tloaded\tstatic\tinactive')" "$snap/certbot-services.tsv" ||
    fail 'failed renewal was not recorded as a renewal that is not running'
panel_tls_quiesce_certbot_scheduler "$snap" || fail 'a failed renewal before the update stopped the pause'
panel_tls_snapshot_assert_source_unchanged "$snap" "$TLS_DIR" "$PENDING" "$HOOK" quiesced ||
    fail 'a failed renewal made the paused source proof fail'
panel_tls_restore_certbot_scheduler "$snap" 2>"$RENEWAL_ERR" ||
    { cat -- "$RENEWAL_ERR" >&2; fail 'a failed renewal before the update stopped the scheduler restore'; }
[[ $(certbot_fixture_get run) == failed ]] || fail "the owner's failed renewal result was reset"
grep -Fq 'not an update failure' "$RENEWAL_ERR" || fail 'failed renewal at restore not explained as the owner result'
panel_tls_certbot_scheduler_matches_snapshot "$snap" || fail 'failed renewal hid the restored scheduler state'
expect_no_renewal_violation 'failed before the update'

# A renewal is running when the update captures and pauses: both wait for it,
# bounded and read-only; one that outlasts the bound is refused, not stopped.
certbot_fixture_init "$TEST_ROOT/renewal-fixture"
certbot_fixture_running activating 2 inactive
snap=$(certbot_fixture_capture "$TEST_ROOT" running-at-capture 2>"$RENEWAL_ERR") ||
    { cat -- "$RENEWAL_ERR" >&2; fail 'capture did not wait for a running renewal'; }
[[ $(certbot_fixture_get run) == inactive ]] || fail 'capture changed the running renewal'
certbot_fixture_running activating 2 failed
panel_tls_quiesce_certbot_scheduler "$snap" 2>"$RENEWAL_ERR" || fail 'pause did not wait for a running renewal'
[[ $(certbot_fixture_get run) == failed ]] || fail 'pause interrupted the running renewal'
certbot_fixture_running activating 0 inactive
if panel_tls_quiesce_certbot_scheduler "$snap" 2>"$RENEWAL_ERR"; then
    fail 'pause accepted a renewal that was still running after its bound'
fi
grep -Fq 'it was not interrupted' "$RENEWAL_ERR" || fail 'refused pause did not say the renewal was left running'
[[ $(certbot_fixture_get run) == activating ]] || fail 'refused pause stopped the running renewal'
panel_tls_restore_certbot_scheduler "$snap" 2>"$RENEWAL_ERR" ||
    { cat -- "$RENEWAL_ERR" >&2; fail 'restore refused while the owner renewal was still running'; }
[[ $(certbot_fixture_get run) == activating && $(certbot_fixture_get timer-active) == active ]] ||
    fail 'restore did not turn the timer back on beside the running renewal'
expect_no_renewal_violation 'running renewal'
# Owner changes stay refused: a disabled timer is not overwritten.
certbot_fixture_set run inactive
panel_tls_quiesce_certbot_scheduler "$snap" 2>/dev/null || fail 'pause before owner change failed'
certbot_fixture_set timer-enabled disabled
if panel_tls_restore_certbot_scheduler "$snap" 2>/dev/null; then
    fail 'restore overwrote an owner change of the timer enablement'
fi
[[ $(certbot_fixture_get timer-enabled) == disabled ]] || fail 'refused restore changed the owner timer enablement'
unset CELIKPANEL_CERTBOT_RUN_WAIT_SECONDS

printf 'PASS: panel TLS snapshot/rollback contract\n'
