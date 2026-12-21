#!/usr/bin/env bash
# Build only the BongGoggles account/social service with the patched toolchain.
set -euo pipefail
cd "$(dirname "$0")/../.."
export GOTOOLCHAIN=go1.26.12
test "$(go env GOVERSION)" = "$GOTOOLCHAIN"
go build -trimpath -o "${1:-bg-social}" ./cmd/bong-goggles-social
