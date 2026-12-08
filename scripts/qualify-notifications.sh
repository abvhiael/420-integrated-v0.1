#!/usr/bin/env bash
set -euo pipefail

expected="${1:?expected candidate SHA required}"
out="${2:?new evidence directory required}"
cd "$(git rev-parse --show-toplevel)"
test "$(git rev-parse HEAD)" = "$expected"
mkdir "$out"
out="$(cd "$out" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

contract() {
  python3 scripts/qualify-resource-solidity.py --stage "$work/contracts" --owner test/NotificationsGenesis420.t.sol
  forge test --root "$work/contracts" -v
}
consumers() {
  go test -race -count=1 ./notifications/... ./indexer/... ./appstore/registry ./appstore/wallet
  go vet ./notifications/...
  go build -o "$work" ./indexer/cmd/indexer420 ./notifications/cmd/notifications420
  npm ci --prefix 420-indexer --ignore-scripts --no-audit --no-fund
  npm run --prefix 420-indexer build
  node --test 420-indexer/dist/test/notifications-adapter.test.js 420-indexer/dist/test/bridge-notifications.test.js
  node --test wallet/web/test/appstore-launch.test.js
}
browser_recovery() {
  NOTIFICATIONS_BROWSER=1 python3 notifications/qualification/stack.py "$work/indexer420" "$work/notifications420" "$work/stack"
}
readiness() {
  python3 scripts/test-notifications-readiness.py
  python3 scripts/verify-notifications-readiness.py
  python3 scripts/verify-genesis-dapps.py
}
for gate in contract consumers browser_recovery readiness; do
  "$gate" 2>&1 | tee "$out/$gate.log"
done
test "$(git rev-parse HEAD)" = "$expected"
PYTHONPATH="$PWD/scripts" python3 - "$out" "$expected" <<'PY'
import json
import sys
import zipfile
from pathlib import Path
from appstore_readiness import verified_archive, verify_report, sha256

directory, candidate = Path(sys.argv[1]), sys.argv[2]
checks = {"contract", "consumers", "browser_recovery", "readiness"}
identity = {"candidate_sha": candidate, "scope": "REPOSITORY_LOCAL"}
schema = "420-notifications-repository-qualification-v1"
records = [{"id": name, "status": "PASS", "receipt": f"{name}.log"} for name in sorted(checks)]
files = {record["receipt"]: (directory / record["receipt"]).read_bytes() for record in records}
files["manifest.json"] = (json.dumps({"schema": schema, "identity": identity, "checks": records}, indent=2) + "\n").encode()
archive = directory / "notifications-qualification.zip"
with zipfile.ZipFile(archive, "x", zipfile.ZIP_DEFLATED) as z:
    for name, content in files.items():
        z.writestr(name, content)
    z.writestr("SHA256SUMS", "".join(f"{sha256(data)}  {name}\n" for name, data in sorted(files.items())))
raw = archive.read_bytes()
verify_report(verified_archive(raw), schema, identity, checks)
(directory / "SHA256SUMS").write_text(f"{sha256(raw)}  {archive.name}\n")
print(f"Verified Notifications evidence archive for {candidate}")
PY
