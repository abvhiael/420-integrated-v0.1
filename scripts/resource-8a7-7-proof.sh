#!/usr/bin/env bash
set -euo pipefail
test "$#" = 10
export ECON_CHAIN="$1" ECON_SCHEDULER="$2" ECON_AGREEMENT="$3" ECON_PROVIDER="$4" ECON_COMMITMENT="$5" ECON_SCHEME="$6" ECON_INDEX="$7" ECON_CHALLENGE="$8" ECON_EPOCH="$9" ECON_DEADLINE="${10}"
export STORAGE_ECON_MODE=proof
cd "$STORAGE_ECON_GO_DIR"
go test -mod=readonly -count=1 -run '^TestRetainedEconomicProof$' -v >&2
cat "$STORAGE_ECON_OUTPUT"
