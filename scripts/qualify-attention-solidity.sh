#!/usr/bin/env bash
set -euo pipefail

contracts_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../contracts" && pwd)"
workspace="$(mktemp -d)"
trap 'rm -rf "$workspace"' EXIT
mkdir "$workspace/test"
cp "$contracts_root/foundry.toml" "$workspace/"
cp -a "$contracts_root/src" "$workspace/src"
cp "$contracts_root"/test/Attention*420.t.sol "$workspace/test/"
cd "$workspace"
FOUNDRY_SRC=src/attention forge test --match-path 'test/Attention*420.t.sol' -vvv
