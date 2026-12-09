#!/usr/bin/env python3
"""Verify the immutable V3 snapshot and separate unsigned V4 source authority."""
import hashlib
import json
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
HISTORY = ROOT / "contracts/config/history"
V3 = "0x94321abcd7016ec0494a2c616fdf55bf4e8815dcc0f92d03933b335630e25d6d"
V4 = "0x4ff311153ce242a487cadd745b53c98172d73f1c188aad1176e9d99566f878f5"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()

def commitment(payload):
    raw = json.dumps(payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode()
    return subprocess.check_output(["cast", "keccak", "0x" + raw.hex()], text=True).strip().lower()

def verify():
    historical = (HISTORY / "genesis-config-commitment-v3.json").read_bytes()
    require(blob(historical) == "e01538725780ab81c3667374e8c9bcdb3592c674", "historical V3 commitment bytes changed")
    require(historical == (ROOT / "contracts/config/genesis-config-commitment.json").read_bytes(), "active historical commitment changed")
    v3 = json.loads(historical)
    v4 = json.loads((ROOT / "contracts/config/candidates/genesis-config-commitment-v4-unsigned.json").read_bytes())
    require(v3["status"] == "FROZEN_V3" and v3["genesisConfigHash"] == V3 and commitment(v3["commitmentPayload"]) == V3, "V3 commitment mismatch")
    require(v4["status"] == "UNAPPROVED_NOT_FOR_GENESIS_EXECUTION" and v4["genesisConfigHash"] == V4 and commitment(v4["commitmentPayload"]) == V4, "V4 commitment mismatch")
    require(v4["approvals"] == {"founderProofs": 0, "independentGenesisApproval": False, "exactRuntimeAndStorageMaterialized": False, "liveDeploymentReceiptsVerified": False}, "unapproved source represented as release")
    old = {i["path"]: i["gitBlobSha1"] for i in v3["commitmentPayload"]["authorityInputs"]}
    new = {i["path"]: i["gitBlobSha1"] for i in v4["commitmentPayload"]["authorityInputs"]}
    require(len(old) == 6 and len(new) == 8 and set(old) < set(new), "authority input set drift")
    require(set(new) - set(old) == {"contracts/config/founder-wallet-reservations.json", "contracts/config/founding-genesis-integration-v1.json"}, "unexpected new authority")
    require({p for p in old if old[p] != new[p]} == {"contracts/config/system-addresses.json", "config/genesis-allocations.json"}, "unexpected amendment")
    sums = {}
    for path, expected in old.items():
        archived = HISTORY / "v3-authority" / path
        data = archived.read_bytes()
        require(blob(data) == expected, "historical authority blob mismatch: " + path)
        sums[str(archived.relative_to(ROOT))] = hashlib.sha256(data).hexdigest()
    for path, expected in new.items():
        require(blob((ROOT / path).read_bytes()) == expected, "V4 source authority drift: " + path)
    sums[str((HISTORY / "genesis-config-commitment-v3.json").relative_to(ROOT))] = hashlib.sha256(historical).hexdigest()
    print(json.dumps({"historicalV3": V3, "unsignedV4": V4, "historicalSHA256": sums, "liveDeploymentAllowed": False}, indent=2, sort_keys=True))

if __name__ == "__main__":
    verify()
