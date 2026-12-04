#!/usr/bin/env python3
"""Reproducible Randomness reconciliation, not a live release authorization."""
import hashlib
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BASE = "e94efce289c43f353ada9851936928eb8f80612f"
HIST = "c867398cfe640064f09e0fac65f83f4551ab59de"
MANIFEST = ROOT / "contracts/config/randomness/random-audit-5-1-baseline.json"

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def require(condition, message):
    if not condition:
        raise ValueError(message)

def files(ref):
    return set(git("ls-tree", "-r", "--name-only", ref).decode().splitlines())

def relevant(path):
    return bool(re.search(r"randomness|random-audit|genesis.*(?:v4|namespace|commitment)|storageproofchallengeregistry|seedpackopening|canonicalbreedingrandomness|bonggogglesgamesessionregistry|foundry\.toml", path, re.I)) and not path.startswith("qualification/")

def digest(ref, path):
    data = git("show", ref + ":" + path)
    return {"blob": git("rev-parse", ref + ":" + path).decode().strip(), "sha256": hashlib.sha256(data).hexdigest()}

def inventory():
    old, new = files(HIST), files(BASE)
    return {p: {"historical": digest(HIST,p) if p in old else None, "baseline": digest(BASE,p) if p in new else None}
            for p in sorted(old | new) if relevant(p)}

def main():
    import argparse
    parser = argparse.ArgumentParser()
    parser.add_argument("--generate", action="store_true")
    args = parser.parse_args()
    observed = inventory()
    scope = json.loads((MANIFEST.parent / "random-audit-5-1-scope.json").read_text())
    require(scope["baseline"] == BASE and scope["historical"] == HIST, "scope authority mismatch")
    for group in scope["consumers"].values():
        for path in group:
            require((ROOT / path).is_file(), "missing consumer: " + path)
    delta = {p: ("added" if v["historical"] is None else "removed" if v["baseline"] is None else "modified") for p,v in observed.items() if v["historical"] != v["baseline"]}
    refs = git("grep", "-l", "-E", "IRandomnessRouter420|RandomnessRouter420|RandomnessRegistry|420/service/randomness/v1|randomnessRef", "HEAD", "--", "contracts/src", "420-indexer/src", "services", "420-sdk", "420-explorer").decode().splitlines()
    report = {"baseline":BASE,"historical":HIST,"files":observed,"delta":delta,"consumerReferences":refs}

    if args.generate:
        MANIFEST.write_text(json.dumps(report, indent=2, sort_keys=True)+"\n")
    else:
        require(json.loads(MANIFEST.read_text()) == report, "baseline fingerprint mismatch")
    subprocess.run(["python3", "scripts/verify-420randomness-audit.py"], cwd=ROOT, check=True)
    subprocess.run(["python3", "scripts/verify-random-audit-4-deployment.py"], cwd=ROOT, check=True)
    subprocess.run(["python3", "scripts/verify-genesis-v4-authority-history.py"], cwd=ROOT, check=True)
    interface = (ROOT / "contracts/src/interfaces/IRandomnessRouter420.sol").read_text()
    require(all(x in interface for x in ["requestPersistentRandomness", "persistentRequest", "PersistentRandomnessRequested", "PersistentRequestCannotVoid"]), "persistent ABI incomplete")
    descriptor = json.loads((ROOT / "420-indexer/descriptors/randomness-v1.json").read_text())
    events = [e["signature"] for c in descriptor["contracts"] for e in c["events"]]
    require(events.count("PersistentRandomnessRequested(bytes32)") == 1, "persistent descriptor drift")
    readme = (ROOT / "docs/apps/randomness/README.md").read_text()
    require(readme.index("Publish canonical router/component") < readme.index("Governance calls"), "deployment sequence drift")
    print("RANDOM-AUDIT-5.1 reconciliation passed")

if __name__ == "__main__":
    main()
