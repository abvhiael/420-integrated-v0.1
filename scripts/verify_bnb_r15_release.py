"""Verify a checkout of the immutable R15.1–6 evidence against the release manifest."""
import hashlib
import io
import json
import sys
import zipfile
from pathlib import Path

MANIFEST = Path(__file__).resolve().parents[1] / "docs/bnb/BNB-R15-RELEASE-EVIDENCE.json"


def require(condition, context):
    if not condition:
        raise ValueError(f"Evidence mismatch at {context}")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def verify_artifact(data, artifact, run):
    require(len(data) == artifact["size_in_bytes"] and
            "sha256:" + digest(data) == artifact["digest"], artifact["id"])
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        require(z.testzip() is None and len(set(z.namelist())) == len(z.namelist()), artifact["id"])
        if "R15 authenticated" not in run["name"]:
            return 0
        require(z.read("source.txt").decode().strip() == run["head_sha"], artifact["id"])
        if run["conclusion"] == "failure":
            require({n: digest(z.read(n)) for n in z.namelist()} == artifact["partial_members"], artifact["id"])
            return 0
        lines = z.read("SHA256SUMS").decode().splitlines()
        require(len(lines) == artifact["internal_checksums"] > 0, artifact["id"])
        for line in lines:
            expected, name = line.split()
            require(digest(z.read(name)) == expected, name)
        return len(lines)


def verify(root):
    manifest = json.loads(MANIFEST.read_bytes())
    archive = manifest.pop("archive")
    sums = (root / "SHA256SUMS").read_bytes()
    require(digest(sums) == archive["checksums_sha256"], "SHA256SUMS")
    hashes = {name: sha for sha, name in (line.split() for line in sums.decode().splitlines())}
    index = (root / "release.json").read_bytes()
    require(digest(index) == hashes.pop("release.json") and json.loads(index) == manifest, "index")
    stages = manifest["stages"]
    require([s["stage"] for s in stages] == [f"R15.{i}" for i in range(1, 7)], "stages")
    runs, logs, artifacts = set(), set(), set()
    failures = internal = 0
    for stage in stages:
        passed = {r["id"] for r in stage["runs"] if r["head_sha"] == stage["head"]
                  and r["conclusion"] == "success" and "R15 authenticated" in r["name"]}
        require(passed, stage["stage"])
        for run in stage["runs"]:
            rid = run["id"]
            name = f"run-{rid}.zip"
            require(rid not in runs and run["file"] == name, rid)
            runs.add(rid)
            data = (root / name).read_bytes()
            require(digest(data) == hashes.pop(name) == run["sha256"], name)
            if run["conclusion"] != "success":
                require(run["conclusion"] == "failure" and run["resolved_by"] in passed, rid)
                failures += 1
            with zipfile.ZipFile(io.BytesIO(data)) as z:
                receipt = json.loads(z.read(f"run-{rid}.json"))
                require(receipt["head_branch"] == stage["branch"] and receipt["event"] == "pull_request", rid)
                for key in ("id", "name", "head_sha", "run_attempt", "conclusion", "artifacts", "html_url"):
                    require(receipt[key] == run[key], key)
                jobs = [j for j in receipt["jobs"] if j["conclusion"] != "skipped"]
                require(jobs and [j["id"] for j in jobs] == run["logs"], rid)
                for job in jobs:
                    jid = job["id"]
                    require(jid not in logs and job["run_id"] == rid and job["status"] == "completed", jid)
                    require(digest(z.read(f"job-{jid}.txt")) == job["sha256"], jid)
                    logs.add(jid)
                for artifact in run["artifacts"]:
                    aid = artifact["id"]
                    require(aid not in artifacts, aid)
                    artifacts.add(aid)
                    internal += verify_artifact(z.read(f"artifact-{aid}.zip"), artifact, run)
    totals = dict(runs=len(runs), successful=len(runs) - failures, partial_failures=failures,
                  artifacts=len(artifacts), logs=len(logs), internal_checksums=internal)
    require(not hashes and totals == manifest["totals"], "totals")
    print("Verified", archive["commit"], json.dumps(totals, sort_keys=True))


if __name__ == "__main__":
    verify(Path(sys.argv[1]))
