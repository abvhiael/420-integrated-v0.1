#!/usr/bin/env python3
"""Generate/validate local evidence. Never produce live qualification."""
import hashlib
import json
import pathlib
import re
import subprocess
import sys

REQUIRED = {"TestRRR16ExecutableLifecycle", "TestRRR10IntegratedDependencyOutage"}
FILES = {"source.txt", "source-components.txt", "go-version.txt", "config-digests.txt",
         "build-info.txt", "binary.sha256", "journeys.jsonl", "fixture-runtime.json", "fixture-sources.json"}

def require(ok, message):
    if not ok:
        raise ValueError(message)

def digest(p):
    require(p.is_file() and not p.is_symlink(), "missing regular evidence file")
    return hashlib.sha256(p.read_bytes()).hexdigest()

def derived(root):
    source = (root / "source.txt").read_text().splitlines()
    require(len(source) == 2 and all(re.fullmatch("[0-9a-f]{40}", x) for x in source), "source binding invalid")
    events = [json.loads(x) for x in (root / "journeys.jsonl").read_text().splitlines()]
    package = "github.com/420integrated/420-integrated/cmd/reefer-review"
    require(all(x.get("Package") == package for x in events), "unexpected test package")
    require(not any(x.get("Action") in {"fail", "skip"} for x in events), "failed or skipped journey")
    passed = {x.get("Test") for x in events if x.get("Action") == "pass" and x.get("Test")}
    require(passed == REQUIRED, "missing/unexpected journeys")
    require(any(x.get("Action") == "pass" and not x.get("Test") for x in events), "package did not pass")
    markers = ("executable_publish_and_privacy", "executable_interruption_restart_and_recovery", "executable_graceful_shutdown")
    output = "".join(x.get("Output", "") for x in events if x.get("Test") == "TestRRR16ExecutableLifecycle")
    require(all("RR16 PASS " + m in output for m in markers), "missing executable checkpoint")
    build = (root / "build-info.txt").read_text()
    require("vcs.revision=" + source[0] in build and "vcs.modified=false" in build, "binary/source mismatch")
    require(re.fullmatch("[0-9a-f]{64}", (root / "binary.sha256").read_text().strip()), "binary digest invalid")
    fixture = json.loads((root / "fixture-runtime.json").read_text())
    require(fixture.get("network") == "local" and fixture.get("chain_id") == 420, "fixture network mismatch")
    require(all(fixture.get(name, {}).get("url", "").startswith("https://127.0.0.1:") for name in ("identity", "rights", "storage", "search", "notifications", "mail")), "non-local provider fixture")
    return {"schema": "reefer-rr16-local-evidence-v1", "scope": "local-integrated-fixtures", "liveQualificationComplete": False,
            "repositorySha": source[0], "treeSha": source[1], "journeys": sorted(passed),
            "files": {name: digest(root / name) for name in sorted(FILES)}}

def main():
    require(len(sys.argv) == 3 and sys.argv[1] in {"generate", "verify"}, "usage: generate|verify DIRECTORY")
    root = pathlib.Path(sys.argv[2])
    require(root.is_dir(), "missing evidence directory")
    result = derived(root)
    target = root / "PROVENANCE.json"
    if sys.argv[1] == "generate":
        sha, tree = subprocess.check_output(["git", "rev-parse", "HEAD", "HEAD^{tree}"], text=True).splitlines()
        require([sha, tree] == [result["repositorySha"], result["treeSha"]], "checkout mismatch")
        expected = subprocess.check_output(["git", "ls-tree", "HEAD", "reefer-review", "cmd/reefer-review", "config", "deployments/reefer-review", "go.mod", "go.sum"], text=True)
        require((root / "source-components.txt").read_text() == expected, "component tree binding mismatch")
        config_files = {"go.mod", "go.sum", "config/reefer-review.json", "config/reefer-review-news-sources.json", "deployments/reefer-review/render-settings.json"}
        rows = [line.split() for line in (root / "config-digests.txt").read_text().splitlines()]
        require(len(rows) == len(config_files) and all(len(row) == 2 for row in rows) and {row[1] for row in rows} == config_files, "configuration inventory mismatch")
        require(all(digest(pathlib.Path(name)) == expected_digest for expected_digest, name in rows), "configuration digest mismatch")
        require(not target.exists(), "refusing to overwrite evidence")
        target.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")
    else:
        require(json.loads(target.read_text()) == result, "evidence provenance mismatch")
    print("RR16_LOCAL_EVIDENCE=PASS")

if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, KeyError, TypeError) as exc:
        raise SystemExit("RR16 evidence rejected: " + str(exc))
