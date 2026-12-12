#!/usr/bin/env bash
# The database tool's program on a return (docs/DBMANAGER-JOIN-DESIGN.md D.8,
# E.6; slice S2a part E). Shell glue only: the recovery publication's own Go
# tests (internal/recoverypublication/dbmanager_program_linux_test.go) prove
# the whole-bin exchange with SIGKILL at every checkpoint.
#
# 1. An earlier release's own rollback.sh (the file given as $1, taken from
#    that release, e.g. `git show v0.1.0-alpha.165:rollback.sh`) restores the
#    bin only through the selected recovery publisher, and its after-restore
#    check reads the panel and the Agent only: it does nothing with an extra
#    program file by itself. Run against a publisher that restores the
#    snapshot's bin exactly, as the recovery publication does, it ends with
#    no program; its check would also pass with one left over.
# 2. This release's rollback.sh check requires the program exactly as the
#    snapshot holds it: equal bytes, or absent.
# 3. update.sh's check of an installed release requires the program exactly
#    as the trusted release holds it, as a root-owned 0755 file with one link:
#    a 0644 copy and a second hard link are refused (real files; without
#    root only the owner is answered by a stand-in, see part 3).
# 4. The pending update and rollback finalizers require it exactly as the
#    target release or the rollback snapshot holds it (type and bytes).
# 5. update.sh, rollback.sh and the two finalizers are valid UTF-8.
# 6. install.sh's fresh install places the carried program 0755 with the
#    release's bytes, removes a program file no release carries with one
#    line, and stops with a sentence at a folder or link in its place.
#
# usage: test-dbmanager-carried-return.sh [EARLIER_ROLLBACK_SH]
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
TEST_ROOT=$(mktemp -d)
trap 'rm -rf -- "$TEST_ROOT"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
die() { echo "$*" >&2; exit 71; }
extract_function() { sed -n "/^$2() {$/,/^}$/p" "$1"; }
# The top-level after-restore check of rollback.sh: from the binaries' check
# to the release updater's case.
extract_restored_check() {
    awk '/^\[\[ -f "\$BIN_DIR\/panel" && ! -L "\$BIN_DIR\/panel"/{p=1} /^case "\$release_updater_state" in/{p=0} p' "$1"
}

fixture() {
    rm -rf -- "$TEST_ROOT/f"
    mkdir -p "$TEST_ROOT/f/snap/bin" "$TEST_ROOT/f/bin" "$TEST_ROOT/f/release/bin"
    printf 'old-panel' > "$TEST_ROOT/f/snap/bin/panel"
    printf 'old-agent' > "$TEST_ROOT/f/snap/bin/agent"
    printf 'new-panel' > "$TEST_ROOT/f/bin/panel"
    printf 'new-agent' > "$TEST_ROOT/f/bin/agent"
    printf 'new-program' > "$TEST_ROOT/f/bin/celikdbmanager"
    chmod 0755 "$TEST_ROOT/f/snap/bin/"* "$TEST_ROOT/f/bin/"*
    snap=$TEST_ROOT/f/snap BIN_DIR=$TEST_ROOT/f/bin
}

run_check() { # $1: the check's text; runs it in a subshell, returns its status
    local status=0
    ( eval "$1" ) > "$TEST_ROOT/check.out" 2>&1 || status=$?
    return "$status"
}

passed=0
# --- 1. the earlier release's own rollback.sh -------------------------------
earlier=${1:-}
if [[ -z "$earlier" || ! -f "$earlier" ]]; then
    echo "skipped: the earlier release's rollback.sh was not given (part 1)"
else
    restore=$(extract_function "$earlier" restore_product_resources)
    [[ -n "$restore" ]] || fail "the earlier rollback.sh has no restore_product_resources"
    grep -Fq 'publisher=/usr/libexec/celikpanel/recovery' <<< "$restore" \
        || fail "the earlier rollback.sh does not restore through the selected recovery publisher"
    grep -Fq 'publisher=$CODE_ROOT/bin/recovery' <<< "$restore" \
        || fail "the earlier rollback.sh does not use the selected kit in recovery mode"
    if grep -Eq '(^|[[:space:];|&(])(rm|cp|mv|install)[[:space:]]' <<< "$restore"; then
        fail "the earlier rollback.sh writes the bin outside the publisher"
    fi
    earlier_check=$(extract_restored_check "$earlier")
    [[ -n "$earlier_check" ]] || fail "the earlier rollback.sh has no after-restore check"
    grep -Fq celikdbmanager <<< "$earlier_check" && fail "the earlier check unexpectedly reads the program"
    # A publisher that restores the snapshot's bin exactly (the recovery
    # publication's whole-tree exchange, proven by its Go tests).
    fixture
    mkdir -p "$TEST_ROOT/kit/bin"
    cat > "$TEST_ROOT/kit/bin/recovery" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ $1 == restore-resource && $2 == --resource ]] || exit 81
[[ $3 == bin ]] || exit 0
rm -rf -- "$FIXTURE_BIN.next"
cp -a -- "$FIXTURE_SNAP/bin" "$FIXTURE_BIN.next"
rm -rf -- "$FIXTURE_BIN"
mv -- "$FIXTURE_BIN.next" "$FIXTURE_BIN"
SH
    chmod 0755 "$TEST_ROOT/kit/bin/recovery"
    exec {lock_fd}<>"$TEST_ROOT/transaction.lock"
    (
        export FIXTURE_BIN=$BIN_DIR FIXTURE_SNAP=$snap
        RELEASE_TRANSACTION_FD=$lock_fd CODE_ROOT=$TEST_ROOT/kit RECOVERY_RUNTIME_ROOT=$TEST_ROOT/kit
        snapshot_name=fixture rollback_snapshot_manifest_sha=a rollback_candidate_manifest_sha=b rollback_candidate_root=c
        eval "$restore"
        restore_product_resources
    ) || fail "the earlier restore failed against an exact publisher"
    [[ ! -e "$BIN_DIR/celikdbmanager" ]] || fail "the program survived the earlier release's return"
    run_check "$earlier_check" || fail "the earlier check refused the exactly restored bin: $(cat "$TEST_ROOT/check.out")"
    passed=$((passed + 1))
    # Its check by itself ignores a program left over (what D.8 feared).
    fixture
    cp "$snap/bin/panel" "$snap/bin/agent" "$BIN_DIR/"
    run_check "$earlier_check" || fail "the earlier check should not read the program"
    passed=$((passed + 1))
fi

# --- 2. this release's rollback.sh check -----------------------------------
check=$(extract_restored_check "$ROOT/rollback.sh")
grep -Fq 'celikdbmanager' <<< "$check" || fail "this rollback.sh does not check the program"
fixture
cp "$snap/bin/panel" "$snap/bin/agent" "$BIN_DIR/"
run_check "$check" && fail "a program left after a return to a snapshot without one was accepted"
grep -Fq 'a database tool program remains although the snapshot holds none' "$TEST_ROOT/check.out" || fail "wrong refusal: $(cat "$TEST_ROOT/check.out")"
rm "$BIN_DIR/celikdbmanager"
run_check "$check" || fail "an exact return without the program was refused: $(cat "$TEST_ROOT/check.out")"
printf 'old-program' > "$snap/bin/celikdbmanager"
run_check "$check" && fail "a return that lost the snapshot's program was accepted"
printf 'other-program' > "$BIN_DIR/celikdbmanager"
run_check "$check" && fail "a return with another program was accepted"
cp "$snap/bin/celikdbmanager" "$BIN_DIR/celikdbmanager"
run_check "$check" || fail "an exact return with the program was refused: $(cat "$TEST_ROOT/check.out")"
rm "$BIN_DIR/celikdbmanager"
ln -s "$snap/bin/celikdbmanager" "$BIN_DIR/celikdbmanager"
run_check "$check" && fail "a symbolic link in place of the program was accepted"
passed=$((passed + 5))

# --- 3. update.sh's check of the installed release --------------------------
eval "$(extract_function "$ROOT/update.sh" verify_installed_dbmanager_program)"
declare -F verify_installed_dbmanager_program >/dev/null || fail "update.sh lost verify_installed_dbmanager_program"
fixture
TRUSTED_RELEASE_ROOT=$TEST_ROOT/f/release
# The owner part of the check (0:0) needs root. Run without root (a test
# guest, the CI's unprivileged step), this one stand-in answers the owner as
# root and takes the mode and the link count from the real file, so the
# mode and link refusals below are real; as root no stand-in is used and the
# owner refusal is tried too.
if (( EUID != 0 )); then
    stat() {
        if [[ $1 == -Lc && $2 == '%u:%g:%a:%h' && $3 == -- ]]; then
            printf '0:0:%s\n' "$(command stat -Lc '%a:%h' -- "$4")"
        else
            command stat "$@"
        fi
    }
fi
refused_unsafe() { # $1: what is tried; the check must refuse it as unsafe
    local status=0
    ( verify_installed_dbmanager_program ) > "$TEST_ROOT/check.out" 2>&1 || status=$?
    (( status != 0 )) || fail "$1 was accepted"
    grep -Fq 'installed database tool program is missing or unsafe' "$TEST_ROOT/check.out" \
        || fail "$1: wrong refusal: $(cat "$TEST_ROOT/check.out")"
}
( verify_installed_dbmanager_program ) 2>/dev/null && fail "a program installed beside a release that carries none was accepted"
rm "$BIN_DIR/celikdbmanager"
( verify_installed_dbmanager_program ) || fail "no program beside a release that carries none was refused"
printf 'new-program' > "$TRUSTED_RELEASE_ROOT/bin/celikdbmanager"
refused_unsafe "a missing program"
printf 'other' > "$BIN_DIR/celikdbmanager"
chmod 0755 "$BIN_DIR/celikdbmanager"
( verify_installed_dbmanager_program ) 2>/dev/null && fail "another program was accepted"
cp "$TRUSTED_RELEASE_ROOT/bin/celikdbmanager" "$BIN_DIR/celikdbmanager"
chmod 0755 "$BIN_DIR/celikdbmanager"
( verify_installed_dbmanager_program ) || fail "the release's own program was refused: $(cat "$TEST_ROOT/check.out")"
passed=$((passed + 5))
# The metadata part, with real files: the right bytes as a 0644 copy, and the
# right bytes, 0755, with a second hard link, are both refused.
chmod 0644 "$BIN_DIR/celikdbmanager"
refused_unsafe "the right bytes as a 0644 copy"
chmod 0755 "$BIN_DIR/celikdbmanager"
ln -- "$BIN_DIR/celikdbmanager" "$TEST_ROOT/f/second-link"
refused_unsafe "the right bytes with a second hard link"
rm -- "$TEST_ROOT/f/second-link"
( verify_installed_dbmanager_program ) || fail "the release's own program was refused after the link was removed"
passed=$((passed + 3))
if (( EUID == 0 )); then
    chown 1:1 "$BIN_DIR/celikdbmanager"
    refused_unsafe "the right bytes owned by another account"
    chown 0:0 "$BIN_DIR/celikdbmanager"
    ( verify_installed_dbmanager_program ) || fail "the release's own program was refused after its owner was restored"
    passed=$((passed + 1))
else
    echo "skipped: the owner refusal needs root (the mode and link refusals above ran on real files)"
fi
unset -f stat

# --- 4. the two pending finalizers' checks ---------------------------------
for finalizer in finalize-pending-update finalize-pending-rollback; do
    unset -f verify_installed_dbmanager_program
    eval "$(extract_function "$ROOT/deploy/$finalizer.sh" verify_installed_dbmanager_program)"
    declare -F verify_installed_dbmanager_program >/dev/null || fail "$finalizer.sh lost verify_installed_dbmanager_program"
    grep -Eq '^    verify_installed_dbmanager_program "\$(TRUSTED_TARGET_RELEASE|pending_snapshot_path)"$' "$ROOT/deploy/$finalizer.sh" \
        || fail "$finalizer.sh does not call its program check"
    fixture
    held=$TEST_ROOT/f/release
    ( verify_installed_dbmanager_program "$held" ) 2>/dev/null && fail "$finalizer: a program beside a release or snapshot without one was accepted"
    rm "$BIN_DIR/celikdbmanager"
    ( verify_installed_dbmanager_program "$held" ) || fail "$finalizer: no program beside one without it was refused"
    printf 'new-program' > "$held/bin/celikdbmanager"
    ( verify_installed_dbmanager_program "$held" ) 2>/dev/null && fail "$finalizer: a missing program was accepted"
    printf 'other' > "$BIN_DIR/celikdbmanager"
    ( verify_installed_dbmanager_program "$held" ) 2>/dev/null && fail "$finalizer: another program was accepted"
    cp "$held/bin/celikdbmanager" "$BIN_DIR/celikdbmanager"
    ( verify_installed_dbmanager_program "$held" ) || fail "$finalizer: the exact program was refused"
    passed=$((passed + 5))
done

# --- 5. the four scripts that carry these checks are UTF-8 -------------------
# Their Turkish comment lines were once written in another encoding; some
# tools then read a script as binary (grep hides such lines).
command -v iconv >/dev/null || fail "iconv is needed to read the scripts' encoding"
for script in update.sh rollback.sh deploy/finalize-pending-update.sh deploy/finalize-pending-rollback.sh; do
    iconv -f UTF-8 -t UTF-8 -- "$ROOT/$script" > /dev/null 2>&1 || fail "$script is not valid UTF-8"
    passed=$((passed + 1))
done

# --- 6. install.sh's fresh-install placement --------------------------------
(
    unset -f die
    eval "$(grep -E '^(c|ok|die)\(\) \{' "$ROOT/install.sh")"
    eval "$(extract_function "$ROOT/install.sh" bilingual)"
    eval "$(extract_function "$ROOT/install.sh" place_dbmanager_program)"
    declare -F place_dbmanager_program >/dev/null || fail "install.sh lost place_dbmanager_program"
    grep -Eq '^place_dbmanager_program$' "$ROOT/install.sh" || fail "install.sh does not call place_dbmanager_program"
    SRC=$TEST_ROOT/i/src PREFIX=$TEST_ROOT/i/prefix
    target=$PREFIX/bin/celikdbmanager
    place() { # $1: carried (1/0); output in place.out, status returned
        local status=0
        ( DBM_PROGRAM_CARRIED=$1; place_dbmanager_program ) > "$TEST_ROOT/place.out" 2>&1 || status=$?
        return "$status"
    }
    refused_kind() { # $1: what is at the path; $2: carried
        place "$2" && fail "install: $1 at the program's path was accepted (carried=$2)"
        grep -Fq "$target is not a regular file" "$TEST_ROOT/place.out" \
            && grep -Fq "Move that item out of $PREFIX/bin yourself, then run the installer again" "$TEST_ROOT/place.out" \
            || fail "install: $1: the sentence does not name the path and the owner's step: $(cat "$TEST_ROOT/place.out")"
    }
    rm -rf -- "$TEST_ROOT/i"
    mkdir -p "$SRC/bin" "$PREFIX/bin"
    printf 'release-program' > "$SRC/bin/celikdbmanager"
    chmod 0700 "$SRC/bin/celikdbmanager"
    # Carried: placed 0755 with the release's bytes, and an older file replaced.
    place 1 || fail "install: the carried program was not placed: $(cat "$TEST_ROOT/place.out")"
    [[ -f "$target" && ! -L "$target" && "$(stat -c %a -- "$target")" == 755 ]] && cmp -s -- "$SRC/bin/celikdbmanager" "$target" \
        || fail "install: the carried program is not the release's bytes at 0755"
    printf 'older' > "$target"
    place 1 && cmp -s -- "$SRC/bin/celikdbmanager" "$target" || fail "install: an older program was not replaced"
    # Not carried: an existing file is removed with one line; none, no line.
    place 0 || fail "install: removing a program no release carries failed: $(cat "$TEST_ROOT/place.out")"
    [[ ! -e "$target" && ! -L "$target" ]] || fail "install: the program no release carries was kept"
    [[ $(grep -c . "$TEST_ROOT/place.out") -eq 1 ]] && grep -Fq "Removed $target: this installation carries no database tool program" "$TEST_ROOT/place.out" \
        || fail "install: the removal was not said in one line: $(cat "$TEST_ROOT/place.out")"
    place 0 || fail "install: no program and none carried failed"
    [[ ! -s "$TEST_ROOT/place.out" ]] || fail "install: a line was printed although nothing was removed: $(cat "$TEST_ROOT/place.out")"
    # Not a regular file: a folder and a link stop the installer, untouched.
    mkdir "$target"
    printf 'owner data' > "$target/keep"
    for carried in 1 0; do
        refused_kind "a folder" "$carried"
        [[ -d "$target" && "$(cat "$target/keep")" == "owner data" && ! -e "$target/celikdbmanager" ]] \
            || fail "install: the folder at the program's path was changed (carried=$carried)"
    done
    rm -rf -- "$target"
    printf 'owner file' > "$TEST_ROOT/i/elsewhere"
    ln -s -- "$TEST_ROOT/i/elsewhere" "$target"
    for carried in 1 0; do
        refused_kind "a symbolic link" "$carried"
        [[ -L "$target" && "$(cat "$TEST_ROOT/i/elsewhere")" == "owner file" ]] \
            || fail "install: the link or what it names was changed (carried=$carried)"
    done
) || exit 1
passed=$((passed + 10))

printf 'PASS: database tool program on a return and after an update (%d checks)\n' "$passed"
