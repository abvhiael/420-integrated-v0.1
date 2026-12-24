#!/usr/bin/env bash
set -euo pipefail
out="$(realpath -m "${1:?release directory}")"
test ! -e "$out"
apks="$(realpath "${2:?approved signed APK lock directory required}")"
(cd "$apks"; sha256sum -c SHA256SUMS; test -f postgresql16-client-16.16-r0.apk; test -f libpq-18.7-r0.apk; test -f libssl3-3.5.10-r0.apk; test -f libcrypto3-3.5.10-r0.apk)
test "$(go env GOVERSION)" = go1.27.5
sha="$(git rev-parse HEAD)"
test -z "$(git status --porcelain --untracked-files=no)"
export SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)" GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0 GOOS=linux GOARCH=amd64
mkdir -p "$out/maintenance"
bash services/complianceauth/deploy/package.sh "$out/runtime"
profile=services/complianceauth/deploy/strict-postgres.mod
for tool in maintain recover; do
  go build -modfile="$profile" -tags=compliance_strict_postgres -trimpath -buildvcs=false -ldflags=-buildid= -o "$out/maintenance/420compliance-$tool" "./cmd/420compliance-$tool"
done
install -m 0444 services/complianceauth/deploy/r14-maintenance.Dockerfile "$out/maintenance/Dockerfile"
mkdir "$out/maintenance/apk"
install -m 0444 "$apks"/*.apk "$apks/SHA256SUMS" "$out/maintenance/apk/"
(cd "$out/maintenance/apk"; sha256sum -c SHA256SUMS)
"$out/maintenance/420compliance-maintain" migration-inventory > "$out/migration-inventory.json"
printf '%s\n' "$sha" > "$out/implementation-sha.txt"
# Go prints the supplied filename in the first inventory line; use a
# canonical relative filename without deleting any build/dependency metadata.
(cd "$out"
  go version -m runtime/420compliance > runtime-inventory.txt
  go version -m maintenance/420compliance-maintain > maintenance-inventory.txt
  go version -m maintenance/420compliance-recover > recovery-inventory.txt
)
mkdir "$out/deployment"
cp services/complianceauth/deploy/r14-{render.py,release.schema.json,runtime.schema.json,monitor.example.json} "$out/deployment/"
# Canonical staging bytes with no local timestamps in the package manifest.
(cd "$out"; find . -type f ! -path './SHA256SUMS' -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS; sha256sum -c SHA256SUMS)
# Normalize all staging timestamps after writing manifests, including directories.
find "$out" -depth -exec touch -d "@$SOURCE_DATE_EPOCH" {} +
