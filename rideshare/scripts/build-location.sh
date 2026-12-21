#!/usr/bin/env bash
set -euo pipefail
# Scoped executable security baseline; do not alter the shared module toolchain.
cd "$(dirname "$0")/../.."
export GOTOOLCHAIN=go1.26.12
out="${1:?output executable path required}"
go version
go build -trimpath -o "$out" ./cmd/liftd-location
go version -m "$out"
