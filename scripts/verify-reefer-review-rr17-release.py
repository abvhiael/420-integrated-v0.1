#!/usr/bin/env python3
"""Verify release continuity and retained evidence without live operations."""
import base64
import hashlib
import json
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[1]
REPO = "abvhiael/420-integrated-v0.1"
REGISTER = ROOT / "docs/reefer-review/RR-R17-RELEASE.json"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()

def api(path):
    return json.loads(subprocess.check_output(["gh", "api", "/repos/" + REPO + "/" + path], text=True))

def read_file(commit, path):
    obj = api("contents/" + path + "?ref=" + commit)
    require(obj.get("type") == "file" and obj.get("encoding") == "base64", "missing evidence file: " + path)
    raw = base64.b64decode(obj["content"])
    blob = hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()
    require(blob == obj.get("sha"), "evidence blob mismatch: " + path)
    return raw, blob

def allowed(path, rules):
    return any(path.startswith(x) if x.endswith("/") else path == x for x in rules)

def main():
    require(len(sys.argv) == 2, "usage: verify-reefer-review-rr17-release.py OUTPUT")
    output = pathlib.Path(sys.argv[1])
    require(not output.exists(), "refusing to overwrite release evidence")
    r = json.loads(REGISTER.read_text())
    require(r["schema"] == "reefer-rr17-pretestnet-release-register-v1" and r["checkpoint"] == "A", "wrong register")
    require(all(r[k] is False for k in ("liveQualificationComplete", "launchAuthority", "additionalPaidResourcesAuthorized")), "scope exceeded")
    require(not (ROOT / r["officialManifest"]).exists(), "official manifest state changed; reconcile live scope")
    sha, tree = git("rev-parse", "HEAD"), git("rev-parse", "HEAD^{tree}")
    baseline = r["functionalReferenceSha"]
    require(api("git/commits/" + baseline)["tree"]["sha"] == r["functionalReferenceTree"], "reference tree mismatch")
    require(api("git/commits/" + sha)["tree"]["sha"] == tree, "checkout mismatch")
    delta = api("compare/" + baseline + "..." + sha)
    require(delta["status"] == "ahead" and delta["behind_by"] == 0, "candidate ancestry mismatch")
    files = delta["files"]
    require(len(files) < 300, "comparison truncated; independent reconciliation required")
    require(all(allowed(f["filename"], r["allowedNonfunctionalDelta"]) and ("previous_filename" not in f or allowed(f["previous_filename"], r["allowedNonfunctionalDelta"])) for f in files), "qualification-relevant source delta requires affected tests")
    old = {x["path"]: x["sha"] for x in api("git/trees/" + r["functionalReferenceTree"])["tree"]}
    new = {x["path"]: x["sha"] for x in api("git/trees/" + tree)["tree"]}
    root_changes = sorted(k for k in old.keys() | new.keys() if old.get(k) != new.get(k))
    require(set(root_changes) <= {"bong-goggles", "docs", "scripts"}, "unexpected dependency/source tree change")
    expected = {f"RR-R{i:02d}" for i in range(1, 17)}
    covered = [m for e in r["evidence"] for m in e["milestones"]]
    require(set(covered) == expected and len(covered) == len(expected), "incomplete milestone evidence")
    checks = []
    for e in r["evidence"]:
        commit, path = e["archiveCommit"], e["archivePath"]
        meta, blob = read_file(commit, path + "/" + e["metadata"])
        sums, sumblob = read_file(commit, path + "/SHA256SUMS")
        rows = [line.split(maxsplit=1) for line in sums.decode().splitlines() if line.strip()]
        require(len(rows) == e["manifestEntries"] and blob == e["metadataBlob"] and sumblob == e["manifestBlob"] and all(len(row) == 2 and re.fullmatch("[0-9a-f]{64}", row[0]) for row in rows), "invalid checksum manifest")
        hashes = {name.lstrip("*").removeprefix("./"): value for value, name in rows}
        require(hashes.get(e["metadata"]) == hashlib.sha256(meta).hexdigest(), "metadata checksum mismatch: " + path)
        data = json.loads(meta)
        require(data.get(e["metadataSourceKey"]) == e["sourceSha"], "qualified source binding mismatch")
        merge = api("compare/" + e["mergeSha"] + "..." + sha + "?per_page=1")
        require(merge["status"] in ("ahead", "identical") and merge["behind_by"] == 0, "retained milestone not in release ancestry")
        if e.get("pr"):
            p = api("pulls/" + str(e["pr"]))
            require(p["merged"] and p["merge_commit_sha"] == e["mergeSha"], "early PR merge not verified")
            receipt, receiptblob = read_file(commit, path + "/" + e["closure"])
            closure_sums, _ = read_file(commit, path + "/closure/SHA256SUMS")
            require(any(line.split()[0] == hashlib.sha256(receipt).hexdigest() and line.split()[-1].endswith("receipt.json") for line in closure_sums.decode().splitlines() if line.strip()), "early closure checksum mismatch")
            c = json.loads(receipt)
            require(c["status"] in ("CLOSED", "CLOSED_REPOSITORY_LOCAL") and (c.get("merged_sha") or c.get("merge_sha")) == e["mergeSha"], "early closure mismatch")
        else:
            require((ROOT / e["closure"]).is_file() and e["mergeSha"] in (ROOT / e["closure"]).read_text(), "closure receipt missing")
            receiptblob = git("rev-parse", "HEAD:" + e["closure"])
        checks.append({"milestones": e["milestones"], "sourceSha": e["sourceSha"], "mergeSha": e["mergeSha"], "archiveCommit": commit, "manifestBlob": sumblob, "manifestEntries": len(rows), "metadataBlob": blob, "closureBlob": receiptblob})
    config = json.loads((ROOT / "config/reefer-review.json").read_text())
    deps = r["dependencies"]
    require({d["name"] for d in deps} == set(config["dependencies"]) and len(deps) == 6, "dependency registry mismatch")
    require(all(d["repositoryStatus"] == "RETAINED_LOCAL_QUALIFICATION" and d["liveStatus"] == "NOT_RUN" and d["qualification"] in expected for d in deps), "incorrect dependency disposition")
    runtime_config = (ROOT / "cmd/reefer-review/runtime_config.go").read_text()
    require(all(d["serviceId"] in runtime_config for d in deps), "runtime service identity mismatch")
    security = (ROOT / r["security"]["repositoryRegister"]).read_text()
    require("CLOSED — repository/local qualification" in security and "Live and independent security acceptance remains open" in security, "security acceptance missing")
    for name in ("RR-R17-RUNBOOK.md", "RR-R17-LIVE-HANDOFF.md"):
        require((REGISTER.parent / name).is_file(), "missing handoff document")
    readiness = subprocess.check_output([sys.executable, str(ROOT / "scripts/verify-reefer-audit-7-testnet-readiness.py")], cwd=ROOT, text=True)
    require("REEFER_AUDIT_7_READINESS=BLOCKED_OFFICIAL_TESTNET_MANIFEST" in readiness and "liveQualificationComplete=false" in readiness, "unexpected live readiness")
    report = {"schema":"reefer-rr17-verification-v1", "checkpoint":"A", "status":"PASS", "repositorySha":sha, "treeSha":tree, "functionalReferenceSha":baseline, "rootChanges":root_changes, "nonfunctionalPaths":[f["filename"] for f in files], "retainedEvidence":checks, "dependencyCount":len(deps), "liveQualificationComplete":False, "launchAuthority":False, "readiness":readiness.strip(), "verificationScope":"prior independently verified archive manifests and metadata readback, merge ancestry, exact release source continuity, register and live gate consistency; no repeated functional qualification"}
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    print("RR17_CHECKPOINT_A_VERIFICATION=PASS")

if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, KeyError, TypeError, subprocess.CalledProcessError) as exc:
        raise SystemExit("RR17 release rejected: " + str(exc))
