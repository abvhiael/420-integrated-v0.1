"""Verify the complete local R15 release inventory without rerunning functional suites."""
import hashlib
import json
import re
import sys
import zipfile
from pathlib import Path
from verify_bnb_r15_release import verify, verify_artifact, require

ROOT = Path(__file__).resolve().parents[1]
FINAL = ROOT / "docs/bnb/BNB-R15-FINAL-EVIDENCE.json"
INHERITED = ROOT / "docs/bnb/BNB-R15-RELEASE-EVIDENCE.json"


def git_blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def verify_final(inherited_root, supplement_root):
    verify(inherited_root)
    old = json.loads(INHERITED.read_bytes())
    final = json.loads(FINAL.read_bytes())
    archive = final.pop("archive")
    scenarios = final.pop("scenarios")
    raw = (supplement_root / "supplement.json").read_bytes()
    require(git_blob(raw) == archive["manifest_blob"] and json.loads(raw) == final, "supplement index")
    require(final["inherited"]["totals"] == old["totals"], "inherited totals")
    require(all(final["inherited"][k] == old["archive"][k] for k in ("commit", "path")), "inherited identity")
    runs = {r["id"] for s in old["stages"] for r in s["runs"]}
    jobs = {j for s in old["stages"] for r in s["runs"] for j in r["logs"]}
    artifacts = {a["id"] for s in old["stages"] for r in s["runs"] for a in r["artifacts"]}
    totals = dict(old["totals"])
    expected = {"supplement.json"}
    for run in final["runs"]:
        rid, jid = run["id"], run["job"]["id"]
        require(rid not in runs and jid not in jobs and run["conclusion"] == "success", rid)
        require(re.fullmatch(r"[0-9a-f]{40}", run["head_sha"]), rid)
        runs.add(rid)
        jobs.add(jid)
        name = f"job-{jid}.txt"
        expected.add(name)
        data = (supplement_root / name).read_bytes()
        require(bool(data) and git_blob(data) == run["job"]["blob"], name)
        totals["runs"] += 1
        totals["successful"] += 1
        totals["logs"] += 1
        for a in run["artifacts"]:
            aid = a["id"]
            require(aid not in artifacts, aid)
            artifacts.add(aid)
            name = f"artifact-{aid}.zip"
            expected.add(name)
            data = (supplement_root / name).read_bytes()
            require(git_blob(data) == a["blob"], name)
            count = verify_artifact(data, a, run)
            if run["name"] == "420BnB R15 evidence integrity":
                with zipfile.ZipFile(supplement_root / name) as z:
                    require(z.read("source.txt").decode().strip() == run["head_sha"], aid)
                    lines = z.read("SHA256SUMS").decode().splitlines()
                    require(len(lines) == a["internal_checksums"], aid)
                    for line in lines:
                        sha, member = line.split()
                        require(hashlib.sha256(z.read(member)).hexdigest() == sha, member)
                    count = len(lines)
            require(count == a["internal_checksums"], aid)
            totals["artifacts"] += 1
            totals["internal_checksums"] += count
    require({p.name for p in supplement_root.iterdir()} == expected, "archive contents")
    require(totals == final["totals"], "final totals")
    require(set(scenarios) == {f"{n:02}" for n in range(1, 26)}, "scenario IDs")
    require(all(ids and len(ids) == len(set(ids)) and set(ids) <= runs for ids in scenarios.values()), "scenario run references")
    print("Verified final evidence", archive["commit"], json.dumps(totals, sort_keys=True), "25 scenario references")


if __name__ == "__main__":
    verify_final(Path(sys.argv[1]), Path(sys.argv[2]))
