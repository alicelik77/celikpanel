#!/usr/bin/env bash
# The member service (internal/membership, cmd/membership): its tests on a PostgreSQL of
# their own, and portal-membership's page and API flow test against the running program.
# Throwaway keys and accounts only; the database listens on a socket in a private folder and
# nothing leaves the machine.
#
# Uye hizmeti: testleri kendi PostgreSQL'i uzerinde kosar, sonra portal-membership'in sayfa ve
# API akis testi calisan programa karsi kosar. Yalniz atilacak anahtarlar ve hesaplar.
set -euo pipefail
repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo"
if [[ $EUID == 0 ]]; then
    printf '%s\n' 'PostgreSQL does not run as root: run this as an ordinary user.' >&2
    exit 1
fi
tools=$(ls -d /usr/lib/postgresql/*/bin 2>/dev/null | sort -V | tail -1 || true)
if [[ -n "$tools" ]]; then PATH="$tools:$PATH"; fi
command -v initdb >/dev/null && command -v pg_ctl >/dev/null || {
    printf '%s\n' 'PostgreSQL is needed for these tests: initdb and pg_ctl were not found.' >&2
    exit 1
}
work=$(mktemp -d /tmp/celikpanel-membership-go.XXXXXXXX)
server_pid=
cleanup() {
    if [[ -n "$server_pid" ]]; then kill "$server_pid" 2>/dev/null || true; wait "$server_pid" 2>/dev/null || true; fi
    if [[ -f "$work/data/postmaster.pid" ]]; then pg_ctl -D "$work/data" -m immediate -s stop || true; fi
    case "$work" in /tmp/celikpanel-membership-go.*) rm -rf -- "$work" ;; esac
}
trap cleanup EXIT

initdb -D "$work/data" -U members -A trust --no-sync >/dev/null
pg_ctl -D "$work/data" -s -w -l "$work/postgresql.log" -o "-k '$work' -c listen_addresses='' -c fsync=off" start
export PGHOST="$work" PGUSER=members PGDATABASE=postgres
printf 'PostgreSQL %s\n' "$(psql -XAtqc 'SHOW server_version')"

# Without cgo, as the program is published; the tests of the two parts (site_linux_test.go) need it so.
export CGO_ENABLED=0
MEMBERSHIP_TEST_POSTGRESQL=1 go test -count=1 -v ./internal/membership ./cmd/membership >"$work/go-test.log" 2>&1 || {
    grep -vE '^(=== |--- PASS|    --- PASS)' "$work/go-test.log" >&2
    exit 1
}
if grep -E -- '--- SKIP' "$work/go-test.log"; then
    printf '%s\n' 'A test was skipped although its database is here.' >&2
    exit 1
fi
grep -E '^ok' "$work/go-test.log"

go build -o "$work/membership" ./cmd/membership
mkdir -m 700 "$work/private" "$work/private/mail"
python3 - "$work/private/signing.key" "$work/public" <<'PY'
import base64, os, subprocess, sys
# A throwaway Ed25519 key in the stored form: seed, then the public half.
pem = subprocess.run(["openssl", "genpkey", "-algorithm", "ed25519"], check=True, capture_output=True).stdout
der = lambda *args: subprocess.run(["openssl", "pkey", "-outform", "DER", *args], input=pem, check=True, capture_output=True).stdout
seed, public = der()[-32:], der("-pubout")[-32:]
with os.fdopen(os.open(sys.argv[1], os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), "w") as f:
    f.write(base64.b64encode(seed + public).decode())
with open(sys.argv[2], "w") as f:
    f.write(public.hex())
PY
createdb members_flow
export PGDATABASE=members_flow
SITE_ORIGIN=http://127.0.0.1:8379 MAIL_SENDER=noreply@example.test PORT=8379 "$work/membership" serve -private="$work/private" \
    -create-tables -behind-web-server -test-mail-dir="$work/private/mail" \
    -test-signing-public-key="$(cat "$work/public")" >"$work/server.log" 2>&1 &
server_pid=$!
for _ in {1..50}; do
    kill -0 "$server_pid" || { cat "$work/server.log" >&2; exit 1; }
    if curl -fsS http://127.0.0.1:8379/account/ >/dev/null 2>&1; then break; fi
    sleep 0.1
done
# Another program on that port would have answered in its place.
grep -q 'listening on' "$work/server.log" || { cat "$work/server.log" >&2; exit 1; }
MEMBERSHIP_PSQL=1 python3 portal-membership/tests/http_flow_test.py "$work/private"
kill "$server_pid"
wait "$server_pid"
server_pid=
printf '%s\n' 'membership: ended cleanly on request'
