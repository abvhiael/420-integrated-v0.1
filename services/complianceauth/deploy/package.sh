#!/usr/bin/env bash
set -euo pipefail
# Invoke from repository root with the approved Go toolchain.
out="$(realpath -m "${1:?staging path required}")"
test ! -e "$out"
test "$(go env GOVERSION)" = go1.27.2
mkdir -p "$out/public"
export GOTOOLCHAIN=local GOFLAGS=-mod=readonly CGO_ENABLED=0
export GOOS=linux GOARCH=amd64
profile=services/complianceauth/deploy/strict-postgres.mod
go mod verify -modfile="$profile"
go build -modfile="$profile" -tags=compliance_strict_postgres -trimpath -buildvcs=false -ldflags=-buildid= -o "$out/420compliance" ./cmd/420compliance
for name in index.html browser.html scenarios.html jurisdiction-british-columbia.html jurisdiction-federal.html jurisdiction-vancouver.html rule-bc-delivery.html rule-bc-travel.html rule-federal-product.html rule-vancouver-business.html topic-business.html topic-delivery.html topic-product.html topic-travel.html logo-mark.svg logo-wordmark.svg guidance-ui.js scenarios-ui.js scenarios.js styles.css; do
  install -m 0444 "compliance/web/$name" "$out/public/$name"
done
install -m 0444 services/complianceauth/deploy/public-only.json "$out/public-only.json"
install -m 0444 services/complianceauth/deploy/Dockerfile "$out/Dockerfile"
install -m 0444 /etc/ssl/certs/ca-certificates.crt "$out/ca-certificates.crt"
chmod 0555 "$out/420compliance"
(cd "$out" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS && sha256sum -c SHA256SUMS)
