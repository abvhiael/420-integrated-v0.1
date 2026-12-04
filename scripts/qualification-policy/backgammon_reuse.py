"""Reuse only successful same-workflow, trusted merged-PR or same-PR lane evidence with exact fingerprints.
The artifact is never executed. Missing, expired, inaccessible or malformed evidence runs tests.
Manual dispatch deliberately runs fresh qualification.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import re
import sys
import urllib.request
import zipfile

def find_match(job, expected, runs, get_jobs, get_artifacts, get_zip, current, pr, trusted=lambda run: False):
    for run in runs:
        if str(run.get("id")) == current or run.get("status") != "completed":
            continue
        if run.get("event") != "pull_request" or not (any(str(p.get("number")) == pr for p in run.get("pull_requests", [])) or trusted(run)):
            continue
        # The run may have another failed lane; the matching lane itself must succeed.
        if not any(j.get("name") == job and j.get("conclusion") == "success" for j in get_jobs(run["id"])):
            continue
        for artifact in get_artifacts(run["id"]):
            if artifact.get("name") != f"backgammon-{job}-qualification" or artifact.get("expired") or artifact.get("size_in_bytes", 0) > 100_000_000:
                continue
            try:
                data = get_zip(artifact["id"])
                if len(data) > 100_000_000 or artifact.get("digest") != "sha256:" + hashlib.sha256(data).hexdigest():
                    continue
                with zipfile.ZipFile(io.BytesIO(data)) as z:
                    if len(z.namelist()) != len(set(z.namelist())) or z.testzip() is not None:
                        continue
                    if z.read(f"{job}.status").decode("ascii").strip() != "executed":
                        continue
                    entry = z.getinfo(f"{job}.sha256")
                    if entry.file_size > 128 or z.read(entry).decode("ascii").strip() != expected:
                        continue
                    # Do not chain a reuse receipt; continue looking for original evidence.
                    if f"{job}.reuse.json" in z.namelist():
                        continue
                return {"run_id":run["id"],"artifact_id":artifact["id"],"head_sha":run.get("head_sha"),"fingerprint":expected}
            except (ValueError, KeyError, OSError, UnicodeError, zipfile.BadZipFile):
                continue
    return None

def main():
    job = sys.argv[1]
    fingerprint = Path(f"qualification/{job}.sha256").read_text().strip()
    result = None
    if os.environ.get("EVENT") == "pull_request" and os.environ.get("PR_NUMBER") and re.fullmatch(r"[a-f0-9]{64}",fingerprint):
        try:
            base = "https://api.github.com/repos/" + os.environ["REPOSITORY"]
            headers = {"Authorization":"Bearer "+os.environ["GH_TOKEN"],"Accept":"application/vnd.github+json","X-GitHub-Api-Version":"2022-11-28"}
            def get(path):
                with urllib.request.urlopen(urllib.request.Request(base+path,headers=headers),timeout=30) as response:
                    return response.read()
            def payload(path):
                return json.loads(get(path))
            def trusted(run):
                # Only an exact tested head of a merged PR into main in this repository.
                # Never trust a fork, a different base, or a subsequently modified PR.
                for p in run.get("pull_requests", []):
                    detail = payload(f"/pulls/{p['number']}")
                    if (detail.get("merged") and detail.get("base", {}).get("ref") == "main"
                        and detail.get("base", {}).get("repo", {}).get("full_name") == os.environ["REPOSITORY"]
                        and detail.get("head", {}).get("repo", {}).get("full_name") == os.environ["REPOSITORY"]
                        and detail.get("head", {}).get("sha") == run.get("head_sha")):
                        return True
                return False
            runs=payload("/actions/workflows/bg-backgammon-qualification.yml/runs?event=pull_request&status=completed&per_page=50")["workflow_runs"]
            result=find_match(job,fingerprint,runs,
                lambda run:payload(f"/actions/runs/{run}/jobs?per_page=100")["jobs"],
                lambda run:payload(f"/actions/runs/{run}/artifacts?per_page=100")["artifacts"],
                lambda aid:get(f"/actions/artifacts/{aid}/zip"),
                os.environ["RUN_ID"],os.environ["PR_NUMBER"],trusted)
        except Exception as error:
            print("Evidence unavailable; execute qualification:",type(error).__name__)
    if result:
        Path(f"qualification/{job}.reuse.json").write_text(json.dumps(result,indent=2)+"\n")
        print("Reusing verified original evidence:",json.dumps(result))
    with open(os.environ["GITHUB_OUTPUT"],"a") as out:
        out.write("reused="+str(result is not None).lower()+"\n")

if __name__=="__main__":
    main()
