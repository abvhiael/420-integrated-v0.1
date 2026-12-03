#!/usr/bin/env python3
"""Conservative, job-scoped qualification decisions from exact Git trees."""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

from content_gate import tree, fingerprint, api, SHA

# Broad dependency boundaries deliberately include all Solidity imports,
# compiler settings, deployment manifests, policy verification scripts.
# Unknown paths cannot be classified as harmless.
def domains(path):
    if path.startswith("scripts/qualification-policy/"):
        return set()  # scheduler code is independently qualified, not an input to Solidity or Go tests
    if path.startswith("contracts/") or path.startswith("scripts/") or path in ("foundry.toml", "remappings.txt"):
        return {"contract", "runtime"}
    if path.startswith(("execution/", "sdk/")) or path in ("go.mod", "go.sum", "go.work", "go.work.sum"):
        return {"runtime"}
    if path.startswith(".github/"):
        return {"contract", "runtime"}
    return {"contract", "runtime"}

# Runtime-only changes may inherit Solidity evidence if all remaining tree
# entries (including workflows' actual test bodies) match. We intentionally
# do not exclude arbitrary documentation or unrecognized dependencies.
def scope(entries, domain, workflow_path):
    result = {}
    for path, meta in entries.items():
        if path == workflow_path:
            continue
        if domain in domains(path):
            result[path] = meta
    return result

def workflow_body(ref, path, job):
    # Preserve exact executable job text; ignore only scheduler wiring.
    text = subprocess.check_output(["git", "show", ref + ":" + path], text=True)
    match = re.search(r"(?m)^  " + re.escape(job) + r":\s*\n", text)
    if not match:
        raise ValueError("missing job")
    body = text[match.end():]
    body = re.split(r"(?m)^  [A-Za-z0-9_-]+:\s*\n", body, maxsplit=1)[0]
    return "\n".join(line for line in body.splitlines() if not re.match(r"^    (needs|if):", line))

def same_job_inputs(old, new, source, head, path, job, domain):
    return (fingerprint(scope(old, domain, path)) == fingerprint(scope(new, domain, path))
            and workflow_body(source,path,job) == workflow_body(head,path,job))

def decide(repo, workflow, path, head, base, pr, event, jobs):
    result = {job: {"required": True, "reason": "no matching successful evidence"} for job in jobs}
    if event != "pull_request" or not SHA.fullmatch(head) or not SHA.fullmatch(base):
        return result
    new = tree(head)
    # Previous successful runs on this PR only. Do not reuse a skipped job,
    # or accept a result merely because its workflow conclusion was success.
    runs = api(f"repos/{repo}/actions/workflows/{workflow}/runs?event=pull_request&status=success&per_page=100")["workflow_runs"]
    for run in runs:
        source = run["head_sha"]
        if source == head or not SHA.fullmatch(source):
            continue
        if not any(p["number"] == pr and p["base"]["sha"] == base for p in run["pull_requests"]):
            continue
        if subprocess.run(["git","merge-base","--is-ancestor",source,head]).returncode:
            continue
        old = tree(source)
        actual = api(f"repos/{repo}/actions/runs/{run['id']}/jobs?per_page=100")["jobs"]
        for job,domain in jobs.items():
            if not result[job]["required"]:
                continue
            matched = [j for j in actual if j["name"] == job or j["name"].startswith(job+" (")]
            # Matrix custody has exactly ci and hardening profiles.
            expected = 2 if job == "custody" else 1
            if len(matched)!=expected or any(j["status"]!="completed" or j["conclusion"]!="success" for j in matched):
                continue
            if same_job_inputs(old,new,source,head,path,job,domain):
                result[job] = {"required":False,"source_run":run["id"],"source_sha":source,
                               "source_jobs":[j["id"] for j in matched],
                               "fingerprint":fingerprint(scope(new,domain,path)),
                               "reason":"identical dependency fingerprint and executable job"}
        if all(not v["required"] for v in result.values()):
            break
    return result

def main():
    repo,workflow,path,head,base,pr,event,*specs = sys.argv[1:]
    jobs = dict(s.split("=",1) for s in specs)
    try:
        result=decide(repo,workflow,path,head,base,int(pr or "0"),event,jobs)
    except (ValueError,OSError,KeyError,TypeError,subprocess.CalledProcessError):
        result={job:{"required":True,"reason":"comparison or evidence unavailable"} for job in jobs}
    Path("resource-job-scope.json").write_text(json.dumps({"head":head,"base":base,"jobs":result},indent=2))
    with open(os.environ["GITHUB_OUTPUT"],"a") as out:
        for job,value in result.items():
            out.write(job+"="+str(value["required"]).lower()+"\n")
    print(json.dumps(result,indent=2))

if __name__ == "__main__":
    main()
