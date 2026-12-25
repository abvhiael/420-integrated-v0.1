#!/usr/bin/env bash
# Build a non-activated release bundle from the exact checked-out source.
set -euo pipefail
umask 077
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then echo "usage: $0 OUTPUT_DIRECTORY [--backend-only]" >&2; exit 2; fi
scope=full
if [ "$#" -eq 2 ]; then test "$2" = --backend-only; scope=backend-only; fi
dest=$(realpath -m "$1")
root=$(git rev-parse --show-toplevel)
cd "$root"
test ! -e "$dest"
mkdir -p "$dest"
work=$(mktemp -d);trap 'rm -rf "$work"' EXIT
mkdir -p "$work/payload/bin" "$work/payload/database/migrations"
commit=$(git rev-parse HEAD)
git diff --exit-code HEAD -- cmd/shutterbud cmd/shutterbud-creative services/shutterbud go.mod go.sum shutterbud/manifest.json shutterbud/web shutterbud/scripts/build.mjs
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64
go build -trimpath -buildvcs=false -ldflags="-buildid=" -o "$work/payload/bin/shutterbud" ./cmd/shutterbud
go build -trimpath -buildvcs=false -ldflags="-buildid=" -o "$work/payload/bin/shutterbud-creative" ./cmd/shutterbud-creative
cp services/shutterbud/schema.sql services/shutterbud/grants.sql "$work/payload/database/"
cp services/shutterbud/migrations/*.sql "$work/payload/database/migrations/"
cp shutterbud/manifest.json "$work/payload/manifest.json"
if [ "$scope" = full ]; then node shutterbud/scripts/build.mjs "$work/payload/web"; fi
printf '%s\n' "$scope" > "$work/payload/package-scope.txt"
go version > "$work/payload/toolchain.txt"
node --version >> "$work/payload/toolchain.txt"
printf '%s\n' "$commit" > "$work/payload/source.txt"
python3 - "$work/payload/manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert not m["launchEnabled"] and not m["registered"] and m["chainId"] is None
assert not any(m["capabilities"].values()) and not m["contractAddresses"]
PY
(cd "$work/payload" && find . -type f ! -path './SHA256SUMS' -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS && sha256sum -c SHA256SUMS)
epoch=$(git show -s --format=%ct HEAD)
tar --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner -C "$work" -cf - payload | gzip -n > "$dest/shutterbud-linux-amd64.tar.gz"
(cd "$dest" && sha256sum shutterbud-linux-amd64.tar.gz > SHA256SUMS && sha256sum -c SHA256SUMS)
