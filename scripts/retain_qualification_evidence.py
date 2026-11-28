#!/usr/bin/env python3
"""Retain original successful Actions evidence without modifying the qualified PR."""
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys
import zipfile

def gh(repo, endpoint, dest=None):
    cmd = ["gh", "api", "repos/" + repo + "/" + endpoint]
    if dest is None:
        return json.loads(subprocess.check_output(cmd))
    with dest.open("xb") as out:
        subprocess.run(cmd, stdout=out, check=True)

def pages(repo, endpoint, key):
    join = "&" if "?" in endpoint else "?"
    result = []
    for page in range(1, 1001):
        data = gh(repo, endpoint + join + "per_page=100&page=" + str(page))
        batch = data[key]
        result.extend(batch)
        if len(batch) < 100:
            if data.get("total_count", len(result)) != len(result):
                raise ValueError("incomplete or changing paginated result")
            return result
    raise ValueError("pagination limit exceeded")

def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()

def write_json(path, data):
    with path.open("x", encoding="utf-8") as f:
        json.dump(data, f, indent=2, sort_keys=True)
        f.write("\n")

def verify_zip(path, expected=None):
    if path.stat().st_size > 95 * 1024 * 1024:
        raise ValueError("artifact exceeds safe Git file size; durable external retention required")
    with zipfile.ZipFile(path) as archive:
        if archive.testzip() is not None:
            raise ValueError("invalid ZIP CRC")
    actual = digest(path)
    if expected and expected != "sha256:" + actual:
        raise ValueError("artifact digest mismatch")

def select_runs(runs, sha, expected):
    latest = {}
    for run in runs:
        if run["head_sha"] != sha:
            raise ValueError("wrong run HEAD")
        if run["event"] != "pull_request":
            continue
        workflow = run["workflow_id"]
        if workflow not in latest or run["id"] > latest[workflow]["id"]:
            latest[workflow] = run
    if set(latest) != expected:
        raise ValueError("observed PR workflow set differs from required workflow IDs")
    if any(r["status"] != "completed" or r["conclusion"] != "success" for r in latest.values()):
        raise ValueError("qualification incomplete or failed")
    return sorted(latest.values(), key=lambda r: r["id"])

def ensure_pr(repo, pr, sha):
    snapshot = gh(repo, "pulls/" + str(pr))
    if snapshot["state"] != "open" or snapshot["head"]["sha"] != sha:
        raise ValueError("PR closed or implementation HEAD changed")
    if snapshot["head"]["repo"]["full_name"].lower() != repo.lower():
        raise ValueError("external fork requires separate authorized archival")
    return snapshot

def main():
    repo, pr, sha, expected_raw, directory = sys.argv[1:]
    if not re.fullmatch(r"[0-9a-f]{40}", sha) or not pr.isdecimal():
        raise ValueError("invalid PR or qualified commit SHA")
    if not re.fullmatch(r"[0-9]+(?:,[0-9]+)*", expected_raw):
        raise ValueError("expected comma-separated numeric workflow IDs")
    expected = {int(x) for x in expected_raw.split(",")}
    snapshot = ensure_pr(repo, int(pr), sha)
    runs = select_runs(pages(repo, "actions/runs?head_sha=" + sha + "&event=pull_request", "workflow_runs"), sha, expected)
    root = pathlib.Path(directory).resolve() / "qualification" / sha
    root.mkdir(parents=True, exist_ok=False)
    write_json(root / "manifest.json", {"repository": repo, "pr": int(pr), "qualified_head": sha, "base_sha": snapshot["base"]["sha"], "required_workflow_ids": sorted(expected), "run_ids": [r["id"] for r in runs]})
    for run in runs:
        runid = run["id"]
        receipt = gh(repo, "actions/runs/" + str(runid))
        if receipt["head_sha"] != sha or receipt["conclusion"] != "success" or receipt["run_attempt"] != run["run_attempt"]:
            raise ValueError("run changed during archival")
        write_json(root / f"run-{runid}.json", receipt)
        log = root / f"logs-{runid}.zip"
        gh(repo, f"actions/runs/{runid}/attempts/{run['run_attempt']}/logs", log)
        verify_zip(log)
        for artifact in pages(repo, f"actions/runs/{runid}/artifacts", "artifacts"):
            aid = artifact["id"]
            if artifact["expired"]:
                raise ValueError("expired artifact")
            write_json(root / f"artifact-{aid}.json", artifact)
            archive = root / f"artifact-{aid}.zip"
            gh(repo, f"actions/artifacts/{aid}/zip", archive)
            verify_zip(archive, artifact.get("digest"))
    ensure_pr(repo, int(pr), sha)
    final = select_runs(pages(repo, "actions/runs?head_sha=" + sha + "&event=pull_request", "workflow_runs"), sha, expected)
    if [(r["id"], r["run_attempt"]) for r in final] != [(r["id"], r["run_attempt"]) for r in runs]:
        raise ValueError("qualification changed during archive")
    (root / "SHA256SUMS").write_text("".join(digest(p) + "  " + p.name + "\n" for p in sorted(root.iterdir())), encoding="utf-8")

if __name__ == "__main__":
    main()
