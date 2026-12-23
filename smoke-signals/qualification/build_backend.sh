#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
if [ "$#" -ne 1 ]; then echo "usage: build_backend.sh OUTPUT" >&2; exit 2; fi
export GOTOOLCHAIN=go1.26.12
test "$(go env GOVERSION)" = go1.26.12
source=$(git rev-parse HEAD)
go build -trimpath -ldflags "-X main.releaseCommit=$source" -o "$1" ./cmd/smoke-signals
go version "$1" | grep -E ': go1\.26\.12$'
