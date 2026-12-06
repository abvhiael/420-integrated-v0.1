#!/usr/bin/env python3
"""Verify the committed Genesis inputs and execute the isolated Randomness rehearsal."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
CONFIG = ROOT / "contracts/config"
BUNDLE = CONFIG / "randomness/random-audit-4-deployment-bundle.json"
TEST = "script/randomness/GenesisDeploymentRehearsal.t.sol"
PREDEPLOYS = {
    "RandomnessRegistry": "randomness_registry",
    "GovernanceTimelock": "governance_timelock",
    "ProtocolRegistry": "protocol_registry",
}


def result(*command):
    return subprocess.check_output(command, text=True).strip()


def require(condition, message):
    if not condition:
        raise ValueError(message)


def copy_closure(project):
    contracts = ROOT / "contracts"
    pending = [contracts / TEST]
    copied = set()
    while pending:
        path = pending.pop().resolve()
        if path in copied:
            continue
        relative = path.relative_to(contracts)
        copied.add(path)
        target = project / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        source = path.read_text()
        target.write_text(source)
        for imported in re.findall(r'import\s+(?:[^";]*?\s+from\s+)?["\']([^"\']+)["\']', source):
            require(imported.startswith("."), "rehearsal dependency needs an explicit relative import")
            pending.append(path.parent / imported)
    config = (contracts / "foundry.toml").read_text()
    (project / "foundry.toml").write_text(config + """
[profile.randomness_rehearsal]
test = "script/randomness"
script = "__unused"
fs_permissions = [{ access = "read", path = "./rehearsal" }]
""")


def prepare_predeploys(bundle, fixtures):
    for name, key in PREDEPLOYS.items():
        entry = bundle["canonical_dependencies"][key]
        state = json.loads((CONFIG / f"predeploy/{name}-predeploy-state.json").read_text())
        path = ROOT / state["runtimeArtifact"]
        artifact = json.loads(path.read_text())
        source_blob = result("git", "-C", str(ROOT), "hash-object", str(ROOT / artifact["source"]))
        compiler = artifact["compiler"]
        foundry_blob = result("git", "-C", str(ROOT), "hash-object", str(ROOT / "contracts/foundry.toml"))
        require(compiler["foundryConfigBlobSha1"] == foundry_blob, f"{name} compiler settings drift")
        require(source_blob == artifact["sourceBlobSha1"], f"{name} artifact source drift")
        runtime_hash = result("cast", "keccak", artifact["deployedBytecode"])
        require(
            runtime_hash == artifact["runtimeCodeHash"] == state["runtimeCodeHash"] == entry["runtime_code_hash"],
            f"{name} runtime identity drift",
        )
        require(state["address"] == entry["address"], f"{name} address drift")
        expected_storage = {}
        if name == "GovernanceTimelock":
            expected_storage["0x" + "0" * 64] = "0x" + "0" * 61 + "437"
        require(state["storage"] == expected_storage, f"{name} storage drift")
        shutil.copyfile(path, fixtures / f"{name}.json")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--print-interface-hash", action="store_true")
    args = parser.parse_args()
    bundle = json.loads(BUNDLE.read_text())
    env = dict(os.environ, FOUNDRY_PROFILE="randomness_rehearsal")
    with tempfile.TemporaryDirectory(prefix="randomness-genesis-") as work:
        project = Path(work)
        copy_closure(project)
        abi = subprocess.check_output(
            ["forge", "inspect", "--root", work, "IRandomnessRouter420", "abi", "--json"], env=env, text=True,
        )
        encoded = json.dumps(json.loads(abi), sort_keys=True, separators=(",", ":")).encode()
        abi_hash = result("cast", "keccak", "0x" + encoded.hex())
        if args.print_interface_hash:
            print(abi_hash)
            return
        authority = json.loads(result(sys.executable, str(ROOT / "scripts/verify-genesis-v4-authority-history.py")))
        expected = bundle["genesis_authority"]
        require(authority["historicalV3"] == expected["frozen_v3_commitment"], "V3 authority changed")
        require(authority["unsignedV4"] == expected["unsigned_v4_candidate_commitment"], "V4 authority changed")
        require(authority["liveDeploymentAllowed"] is False, "unexpected authority state")
        require(abi_hash == bundle["protocol_registry_identity"]["router_interface_abi_hash"], "router ABI drift")
        fixtures = project / "rehearsal"
        fixtures.mkdir()
        shutil.copyfile(BUNDLE, fixtures / "bundle.json")
        prepare_predeploys(bundle, fixtures)
        summary = {
            "chain": "local-foundry-31337",
            "authority": authority,
            "canonicalDependencies": bundle["canonical_dependencies"],
            "interfaceAbiHash": abi_hash,
            "manifestHash": result("cast", "keccak", "0x" + BUNDLE.read_bytes().hex()),
        }
        print(json.dumps(summary, indent=2), flush=True)
        subprocess.run(["forge", "test", "--root", work, "--match-contract", "GenesisDeploymentRehearsal420Test", "-vv"],
                       cwd=project, env=env, check=True)


if __name__ == "__main__":
    main()
