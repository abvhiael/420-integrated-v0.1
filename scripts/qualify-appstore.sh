#!/usr/bin/env bash
# Run the AppStore-owned repository gates on one checkout and package the original logs.
set -euo pipefail

expected_sha="${1:?expected candidate SHA required}"
output="${2:?output directory required}"
root="$(git rev-parse --show-toplevel)"
cd "$root"
test "$(git rev-parse HEAD)" = "$expected_sha"
mkdir "$output"
output="$(cd "$output" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT

contract() {
  python3 scripts/qualify-resource-solidity.py --stage "$scratch/contracts" \
    --owner test/AppStoreGenesis420.t.sol --owner test/VerifyGenesis420.t.sol
  forge test --root "$scratch/contracts" -v
}

consumers() {
  go test -race -count=1 ./appstore/... ./indexer/... ./verify/...
  go vet ./appstore/...
  go build -o "$scratch/appstore420" ./appstore/cmd/appstore420
}

recovery() {
  APPSTORE_QUALIFY_REGISTRY=1 go test -race -count=1 -v ./appstore/qualification
}

browser() {
  node --test appstore/web/catalogue.test.cjs wallet/web/test/appstore-launch.test.js
  node appstore/qualification/browser/launch.mjs
}

readiness() {
  python3 scripts/test-appstore-readiness.py -v
  python3 scripts/verify-420appstore-audit.py
}

for check in contract consumers recovery browser readiness; do
  "$check" 2>&1 | tee "$output/$check.log"
done

test "$(git rev-parse HEAD)" = "$expected_sha"
PYTHONPATH="$root/scripts" python3 - "$output" "$expected_sha" <<'PY'
import json
import subprocess
import sys
import zipfile
from pathlib import Path

from appstore_readiness import LOCAL_CHECKS, sha256, verified_archive, verify_report

directory, candidate = Path(sys.argv[1]), sys.argv[2]
schema = "420-appstore-repository-qualification-v1"
identity = {"candidate_sha": candidate, "scope": "REPOSITORY_LOCAL"}
toolchain = {
    name: subprocess.check_output(args, text=True).strip()
    for name, args in {
        "go": ["go", "version"], "foundry": ["forge", "--version"], "node": ["node", "--version"],
        "python": ["python3", "--version"],
        "playwright": ["node", "appstore/qualification/browser/node_modules/playwright/cli.js", "--version"],
    }.items()
}
checks = [{"id": name, "status": "PASS", "receipt": f"{name}.log"} for name in sorted(LOCAL_CHECKS)]
report = {"schema": schema, "identity": identity, "checks": checks, "toolchain": toolchain}
files = {check["receipt"]: (directory / check["receipt"]).read_bytes() for check in checks}
files["manifest.json"] = (json.dumps(report, indent=2, sort_keys=True) + "\n").encode()
sums = "".join(f"{sha256(data)}  {name}\n" for name, data in sorted(files.items()))
archive = directory / "appstore-qualification.zip"
with zipfile.ZipFile(archive, "x", zipfile.ZIP_DEFLATED) as zip_output:
    for name, data in files.items():
        zip_output.writestr(name, data)
    zip_output.writestr("SHA256SUMS", sums)
verify_report(verified_archive(archive.read_bytes()), schema, identity, LOCAL_CHECKS)
(directory / "SHA256SUMS").write_text(f"{sha256(archive.read_bytes())}  {archive.name}\n")
print(f"Verified archive for {candidate}: {archive}")
PY
