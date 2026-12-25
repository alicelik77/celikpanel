#!/usr/bin/env bash
# Download the pinned database tool release from CelikPanel's own copy, the
# release tag carried-celikdbmanager-<version> of its repository, into DIR
# with the GitHub command line program and the sign-in that program has: the
# job's token in CI (GH_TOKEN), a person's own on a computer. The plain
# address of make dbmanager-fetch answers only while the repository is public;
# this way answers in both cases.
#
# Nothing is trusted here. The files count only after
# internal/dbmanagerrelease verified them against the pin and the key.
#
# Veritabanı aracının sabitlenmiş dosyalarını gh oturumuyla indirir; dosyalara
# yalnız sonraki doğrulama güven verir.
set -euo pipefail

[[ $# -eq 1 && -n "$1" ]] || { printf 'usage: %s DIR\n' "$0" >&2; exit 2; }
target=$1
repository=alicelik77/celikpanel
pin="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/PIN"

value() { sed -n "s/^$1=//p" "$pin"; }
version=$(value version)
archive=$(value archive)
manifest="celikdbmanager-$version-$(value os)-$(value arch).manifest"
[[ "$version" =~ ^v[0-9A-Za-z.-]+$ && "$archive" =~ ^[0-9A-Za-z._-]+$ && "$manifest" =~ ^[0-9A-Za-z._-]+$ ]] || {
  printf 'the pin %s does not name a release\n' "$pin" >&2
  exit 1
}
command -v gh >/dev/null 2>&1 || {
  printf 'the GitHub command line program (gh) is not installed: install it and sign in with gh auth login, or set DBM_FILES to a folder that holds %s, %s and %s.sig\n' \
    "$archive" "$manifest" "$manifest" >&2
  exit 1
}
mkdir -p -- "$target"
gh release download "carried-celikdbmanager-$version" --repo "$repository" --dir "$target" \
  --pattern "$archive" --pattern "$manifest" --pattern "$manifest.sig" || {
  printf 'gh could not download the database tool %s from %s: sign in with gh auth login as somebody who may read that repository, or set DBM_FILES to a folder that holds the three files\n' \
    "$version" "$repository" >&2
  exit 1
}
for file in "$archive" "$manifest" "$manifest.sig"; do
  [[ -s "$target/$file" ]] || { printf 'the release has no file %s\n' "$file" >&2; exit 1; }
done
printf 'downloaded the database tool %s into %s; not verified yet\n' "$version" "$target"
