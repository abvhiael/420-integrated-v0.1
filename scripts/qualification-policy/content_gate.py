#!/usr/bin/env python3
"""Content qualification fingerprints and conservative evidence inheritance."""
import hashlib
import json
import os
import re
import subprocess
import sys
from pathlib import Path

SHA = re.compile(r"[0-9a-f]{40}")
ARCHIVE = re.compile(r"docs/audit/420RESOURCE-[A-Za-z0-9.-]+-original-evidence/(?:SHA256SUMS|[A-Za-z0-9._-]+\.(?:zip|json))")

def git(*args):
    return subprocess.check_output(["git", *args])

def tree(ref):
    if not SHA.fullmatch(ref):
        raise ValueError("full commit required")
    result = {}
    for entry in git("ls-tree", "-r", "-z", ref).split(b"\0"):
        if entry:
            meta, name = entry.split(b"\t", 1)
            result[os.fsdecode(name)] = meta
    return result

def fingerprint(entries, excluded=()):
    excluded = set(excluded)
    h = hashlib.sha256(b"qualification-content-v1\0")
    for name, meta in sorted(entries.items()):
        if name not in excluded:
            h.update(os.fsencode(name) + b"\0" + meta + b"\0")
    return h.hexdigest()

def evidence_delta(old, new):
    """Only append-only original archive files; never exclude edited files."""
    changes = {p for p in old.keys() | new.keys() if old.get(p) != new.get(p)}
    if not changes or any(p in old or not ARCHIVE.fullmatch(p) for p in changes):
        return None
    # A regular Git blob, not a symlink or submodule.
    if any(not new[p].startswith(b"100644 blob ") for p in changes):
        return None
    return changes

def verify_archive(head, paths):
    directories = {p.rsplit("/", 1)[0] for p in paths}
    for directory in directories:
        manifest = directory + "/SHA256SUMS"
        if manifest not in paths:
            raise ValueError("missing new checksum manifest")
        expected = {p for p in paths if p.startswith(directory + "/")} - {manifest}
        observed = set()
        for line in git("show", head + ":" + manifest).decode().splitlines():
            match = re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9._-]+)", line)
            if not match:
                raise ValueError("invalid checksum entry")
            digest, filename = match.groups()
            name = directory + "/" + filename
            if name not in expected or name in observed:
                raise ValueError("unexpected or repeated checksum entry")
            if hashlib.sha256(git("show", head + ":" + name)).hexdigest() != digest:
                raise ValueError("archive digest mismatch")
            observed.add(name)
        if observed != expected:
            raise ValueError("incomplete archive checksum inventory")

def api(endpoint):
    return json.loads(subprocess.check_output(["gh", "api", endpoint]))

def prior_success(repo, workflow, sha, pr):
    endpoint = f"repos/{repo}/actions/workflows/{workflow}/runs?head_sha={sha}&event=pull_request&per_page=100"
    data = api(endpoint)
    if data["total_count"] > len(data["workflow_runs"]):
        return None
    runs = [r for r in data["workflow_runs"] if r["head_sha"] == sha and any(p["number"] == pr for p in r["pull_requests"])]
    if not runs:
        return None
    run = max(runs, key=lambda r: r["id"])
    if run["status"] != "completed" or run["conclusion"] != "success":
        return None
    return run["id"]

def decide(repo, workflow, head, base, pr, event):
    if event != "pull_request" or not SHA.fullmatch(base) or not SHA.fullmatch(head):
        return {"required": True, "reason": "manual, release, or unavailable comparison"}
    # Only inherit a successful direct parent with an identical implementation
    # tree and unchanged base. No arbitrary caller-selected ancestor.
    parents = git("rev-list", "--parents", "-n", "1", head).decode().split()
    if len(parents) != 2:
        return {"required": True, "reason": "merge or unavailable parent"}
    parent = parents[1]
    old, new = tree(parent), tree(head)
    paths = evidence_delta(old, new)
    if paths is None:
        return {"required": True, "reason": "implementation or unclassified change"}
    verify_archive(head, paths)
    if fingerprint(old) != fingerprint(new, paths):
        raise ValueError("implementation fingerprint changed")
    if subprocess.run(["git", "merge-base", "--is-ancestor", base, parent]).returncode:
        return {"required": True, "reason": "base advanced or diverged"}
    run = prior_success(repo, workflow, parent, pr)
    if run is None:
        return {"required": True, "reason": "no successful prior workflow"}
    receipt = api(f"repos/{repo}/actions/runs/{run}")
    if not any(p["number"] == pr and p["base"]["sha"] == base for p in receipt["pull_requests"]):
        return {"required": True, "reason": "prior base not confirmed"}
    return {"required": False, "reason": "verified append-only archive", "source_run": run,
            "source_sha": parent, "fingerprint": fingerprint(old), "head": head, "base": base}

def main():
    repo, workflow, head, base, pr, event = sys.argv[1:]
    try:
        decision = decide(repo, workflow, head, base, int(pr or "0"), event)
    except (ValueError, OSError, subprocess.CalledProcessError, KeyError):
        decision = {"required": True, "reason": "comparison or verification failed"}
    print(json.dumps(decision, sort_keys=True))
    Path("qualification-content-decision.json").write_text(json.dumps(decision, indent=2))
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        out.write("required=" + str(decision["required"]).lower() + "\n")

if __name__ == "__main__":
    main()
