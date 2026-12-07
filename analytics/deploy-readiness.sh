#!/usr/bin/env bash
set -euo pipefail

network=developer-hub/manifests/testnet.json
manifest=testnet/public-services/analytics/evidence/deployment.json
report=testnet/public-services/analytics/evidence/live-report.json

state=$(python3 - <<'PY'
import json
from pathlib import Path

root = Path("testnet/public-services/analytics")
readiness = json.loads((root / "readiness.json").read_text())
qualification = json.loads((root / "qualification.json").read_text())
network = Path("developer-hub/manifests/testnet.json")
manifest = root / "evidence/deployment.json"
report = root / "evidence/live-report.json"
assert readiness["phase"] == qualification["phase"] == "ANALYTICS-9"
assert readiness["launchScope"] == qualification["launchScope"] == "network-overview"
if manifest.exists() or report.exists():
    assert network.is_file() and manifest.is_file() and report.is_file(), "incomplete live release evidence"
    state = "LIVE_QUALIFIED"
elif network.exists():
    published = json.loads(network.read_text())
    assert published["schemaVersion"] == "1.0.0" and published["network"]["environment"] == "testnet"
    assert int(published["network"]["chainId"]) > 0
    state = "NETWORK_PUBLISHED_ANALYTICS_PENDING"
else:
    state = "MANIFEST_ABSENT"
assert readiness["status"] == state, f"readiness must reflect {state}"
assert readiness["gates"]["liveTestnetEvidence"] is (state == "LIVE_QUALIFIED")
print(state)
PY
)
if [[ $state == LIVE_QUALIFIED ]]; then
  ANALYTICS_RELEASE_MANIFEST=$manifest ANALYTICS_NETWORK_MANIFEST=$network ANALYTICS_RETAINED_REPORT=$report \
    go run ./analytics/cmd/analyticslivevalidate
fi
printf '420Analytics readiness %s\n' "$state"
