#!/usr/bin/env python3
"""Verify exact ABL-GFX-01 correction and retained qualification; no application suites."""
import hashlib
import importlib.util
import json
import os
import pathlib
import re
import subprocess

ORIGINAL = "dec96bf07bc794d08bd48b38652ce7b4180db1c2"
BASELINE = "f34de3d7c8857d25be45f27b281644ce3e21bf62"
QUALIFIED = "9a02dfd706be241cfbef78d20ec42da0bd6a4802"
ARCHIVE = "qualification/abl-gfx01/final/exact-source.json"
READBACK = "qualification/abl-gfx01/final/independent-readback.json"
EXPECTED_ARCHIVE_HASH = "d74e1ccaa550a1cfc0057ec7ee680b2c7b54335b9e5b21b763721385d97372d7"
CORRECTIVE = set(["scripts/validate-doc-pages-publication.py","scripts/abl-gfx/verify-gfx01-closeout.py",".github/workflows/420grow-r10-closeout-scope.yml",".github/workflows/docs-qualify.yml",".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml"])
OWNERS = [".github/workflows/docs-qualify.yml",".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/420indexer.yml",".github/workflows/explorer-exp-2-1.yml"]
SHARED = ".github/workflows/420grow-r10-closeout-scope.yml"
VALIDATOR = "scripts/validate-doc-pages-publication.py"
BRANCH = "abl-gfx-01-visual-style"

def git(*args):
    return subprocess.check_output(["git", *args])

def read(ref, path):
    return git("show", ref + ":" + path)

def changed(a, b):
    return {os.fsdecode(p) for p in git("diff", "--no-renames", "--name-only", "-z", a, b).split(b"\0") if p}

def require(ok, message):
    if not ok:
        raise AssertionError(message)

def main():
    head, base = os.environ["HEAD"], os.environ["BASE"]
    require(os.environ["HEAD_REF"] == BRANCH, "branch identity")
    require(git("rev-parse", "HEAD").decode().strip() == head, "exact checkout")
    require(git("merge-base", base, head).decode().strip() == BASELINE, "base identity")
    git("merge-base", "--is-ancestor", ORIGINAL, head)
    original_paths = changed(BASELINE, ORIGINAL)
    require(len(original_paths) == 18 and all(p.startswith(("docs/games/a-buds-life/", "qualification/abl-gfx01/")) for p in original_paths), "original scope")
    require(changed(ORIGINAL, head) == CORRECTIVE, "corrective scope")
    require(changed(BASELINE, head) == original_paths | CORRECTIVE, "complete PR scope")
    require(not changed(BASELINE, base) & (original_paths | CORRECTIVE | {".github/workflows/docs-pages.yml", "scripts/validate-doc-publication-health.py", "docs/publication/publication-health.json"}), "concurrent overlap")
    for p in original_paths:
        require(read(head, p) == read(ORIGINAL, p), "foundation changed: " + p)
    for p in OWNERS:
        before = read(ORIGINAL, p).decode()
        line = re.search(r"  grow-r10-scope:\n(    if: [^\n]+)", before)[1]
        require(line.endswith(")"), "scope layout")
        wanted = before.replace(line, line[:-1] + " || github.head_ref == '" + BRANCH + "')", 1)
        require(read(head, p).decode() == wanted, "non-scope workflow change: " + p)
    require(read(head, ".github/workflows/docs-pages.yml") == read(ORIGINAL, ".github/workflows/docs-pages.yml"), "deployment workflow changed")
    raw = read(head, ARCHIVE)
    require(hashlib.sha256(raw).hexdigest() == EXPECTED_ARCHIVE_HASH, "archive hash")
    archive = json.loads(raw)
    receipt = json.loads(read(head, READBACK))
    require(archive["qualifiedSourceCommit"] == QUALIFIED and len(archive["checks"]) == 18 and all(archive["checks"].values()), "qualified source")
    require(receipt["archiveSha256"] == EXPECTED_ARCHIVE_HASH and len(receipt["files"]) == 15 and all(x["match"] for x in receipt["files"]), "independent evidence")
    for f in archive["files"]:
        require(hashlib.sha256(read(QUALIFIED, f["path"])).hexdigest() == f["sha256"], "retained source checksum: " + f["path"])
    spec = importlib.util.spec_from_file_location("pages_validator", VALIDATOR)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    tests = [
        ({"needs": "build"}, True),
        ({"needs": ["scope", "build"]}, True),
        ({"needs": ["scope"]}, False),
        ({"needs": ["build", 7]}, False),
        ({"needs": "scope"}, False),
        ({}, False),
        ({"needs": ["build"], "if": "always()"}, False),
        ({"needs": ["build"], "if": "always() && needs.build.result == 'success'"}, True),
        ({"needs": ["build"], "if": "always() && (needs.build.result == 'success' || true)"}, False),
        ({"needs": ["build"], "if": "always() && (needs.scope.result == 'skipped' || needs.scope.result == 'success') && (needs.build.result == 'success' && true)"}, True),
        ({"needs": ["build"], "if": "always() && !(needs.build.result == 'success')"}, False),
        ({"needs": ["build"], "if": "failure()"}, False),
        ({"needs": ["build"], "if": "always() && needs.build.result == 'failure'"}, False),
    ]
    for n, (fixture, expected) in enumerate(tests, 1):
        require(module.deploy_requires_successful_build(fixture) == expected, "fixture " + str(n))
    require(module.main() == 0, "actual Pages publication contract")
    print("ABL-GFX-01: 13 corrective fixtures, actual Pages contract, 18 original paths, 15 source hashes and retained foundation archive PASS")
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as out:
        out.write("isolated=true\n")

if __name__ == "__main__":
    main()
