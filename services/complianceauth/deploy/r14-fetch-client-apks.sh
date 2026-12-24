#!/usr/bin/env bash
set -euo pipefail
# Network access is restricted to a separate, digest-pinned dependency-fetch
# stage. Never disable Alpine signature validation. The signed APK bytes and
# their SHA-256 lock become immutable release inputs for subsequent offline builds.
out="$(realpath -m "${1:?new APK lock directory required}")"
test ! -e "$out"
mkdir -p "$out"
base='alpine:3.24.4@sha256:0f49f331d9212aff11b932863be4eb01cdf962969aa86dab7d1ee21ac6f5f52b'
docker pull "$base"
docker run --rm --mount "type=bind,src=$out,dst=/out" --entrypoint /bin/sh "$base" -ec '
  printf "%s\n" https://dl-cdn.alpinelinux.org/alpine/v3.24/main https://dl-cdn.alpinelinux.org/alpine/v3.24/community > /etc/apk/repositories
  apk update
  # Resolve all base packages as well as client dependencies to pick up
  # current branch security fixes. The resulting entire closure is archived.
  apk fetch --recursive --output /out $(apk info | grep -v -E "^(libssl3|libcrypto3|libpq|postgresql16-client)$") postgresql16-client=16.16-r0 libpq=18.7-r0 libssl3=3.5.10-r0 libcrypto3=3.5.10-r0 ca-certificates
  cd /out
  test -f postgresql16-client-16.16-r0.apk
  test -f libpq-18.7-r0.apk
  test -f libssl3-3.5.10-r0.apk
  test -f libcrypto3-3.5.10-r0.apk
  LC_ALL=C sha256sum *.apk > SHA256SUMS
  sha256sum -c SHA256SUMS
'
