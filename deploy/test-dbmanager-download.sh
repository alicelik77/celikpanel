#!/usr/bin/env bash
# deploy/dbmanager/download.sh with a stand-in gh: it asks for exactly the
# three pinned files of our own release, says what to do when gh is missing or
# refused, and fails when a file did not come.
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
fail() { printf 'database tool download test failed: %s\n' "$1" >&2; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
version=$(sed -n 's/^version=//p' "$root/deploy/dbmanager/PIN")
name="celikdbmanager-$version-linux-amd64"
mkdir "$tmp/bin"
cat > "$tmp/bin/gh" <<'GH'
#!/usr/bin/env bash
printf '%s\n' "$*" > "$GH_CALL"
[[ "$GH_MODE" != refuse ]] || { printf 'release not found\n' >&2; exit 1; }
while (( $# )); do
  case "$1" in
    --dir) dir=$2; shift ;;
    --pattern) [[ "$GH_MODE" == short && "$2" == *.sig ]] || printf 'x' > "$dir/$2"; shift ;;
  esac
  shift
done
GH
chmod 0755 "$tmp/bin/gh"
run() { GH_CALL="$tmp/call" GH_MODE=$1 PATH="$tmp/bin:$PATH" bash "$root/deploy/dbmanager/download.sh" "$2" > "$tmp/out" 2>&1; }

run good "$tmp/files" || fail "a good download was refused: $(cat "$tmp/out")"
[[ "$(cat "$tmp/call")" == "release download carried-celikdbmanager-$version --repo alicelik77/celikpanel --dir $tmp/files --pattern $name.tar.gz --pattern $name.manifest --pattern $name.manifest.sig" ]] \
  || fail "gh was called otherwise: $(cat "$tmp/call")"
[[ "$(ls "$tmp/files" | wc -l)" -eq 3 ]] || fail "not exactly three files"
! run refuse "$tmp/refused" || fail "a refused download passed"
grep -Fq 'gh auth login' "$tmp/out" && grep -Fq 'DBM_FILES' "$tmp/out" || fail "a refusal does not say what to do"
! run short "$tmp/short" || fail "a missing signature passed"
grep -Fq "$name.manifest.sig" "$tmp/out" || fail "the missing file is not named"
printf 'database tool download test passed\n'
