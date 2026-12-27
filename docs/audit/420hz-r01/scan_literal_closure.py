#!/usr/bin/env python3
"""Audit literal repository references at a pinned commit; standard library only.
Does not claim compiler, dynamic, ABI, or live-service compatibility."""
import argparse
import collections
import json
import posixpath
import re
import subprocess

def git(*args):
    return subprocess.check_output(["git", *args])

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--baseline", required=True)
    p.add_argument("--inventory", required=True)
    args = p.parse_args()
    baseline = git("rev-parse", args.baseline + "^{commit}").decode().strip()
    with open(args.inventory, encoding="utf-8") as f:
        inv = json.load(f)
    if inv["baseline"] != baseline:
        raise SystemExit("inventory baseline mismatch")
    paths = {}
    for row in git("ls-tree", "-rz", baseline).split(b"\0"):
        if not row:
            continue
        meta, name = row.split(b"\t", 1)
        mode, kind, sha = meta.decode().split()
        if kind == "blob":
            paths[name.decode()] = sha
    roots = {f["path"] for f in inv["files"] + inv.get("sharedFiles", [])}
    mismatches = [f["path"] for f in inv["files"] + inv.get("sharedFiles", []) if paths.get(f["path"]) != f["blob"]]
    if mismatches:
        raise SystemExit("inventory blob mismatch: " + ", ".join(mismatches))
    rx = re.compile(r"\b(?:from\s*|import\s*(?:\(\s*)?|require\s*\(\s*)[\"']([^\"'\r\n]+)[\"']")
    suffixes = (".sol", ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx")
    edges, unresolved, external = [], [], []
    # Search all tracked source files, not just the owned roots. Git grep narrows
    # candidates without modifying the checkout or invoking a build/test.
    cmd = ["git", "grep", "-z", "-l", "-E", r"(^|[^[:alnum:]_])(import|from|require)[[:space:](]", baseline, "--"]
    result = subprocess.run(cmd, stdout=subprocess.PIPE, check=False)
    if result.returncode not in (0, 1):
        raise SystemExit("git grep failed")
    candidates = {x.decode().split(":", 1)[1] for x in result.stdout.split(b"\0") if x}
    candidates |= {x for x in roots if x.endswith(suffixes)}
    for source in sorted(candidates):
        if not source.endswith(suffixes):
            continue
        body = git("show", baseline + ":" + source).decode("utf-8", errors="replace")
        for spec in rx.findall(body):
            if not spec.startswith("."):
                external.append((source, spec))
                continue
            target = posixpath.normpath(posixpath.join(posixpath.dirname(source), spec))
            alternatives = [target, re.sub(r"\.js$", ".ts", target), target + ".js", target + ".ts", target + ".sol", target + "/index.js", target + "/index.ts"]
            actual = next((a for a in alternatives if a in paths), None)
            if actual:
                edges.append((source, actual))
            else:
                unresolved.append((source, spec))
    forward, reverse = collections.defaultdict(set), collections.defaultdict(set)
    for a, b in edges:
        forward[a].add(b)
        reverse[b].add(a)
    def closure(graph):
        visited = set(roots)
        pending = list(roots)
        while pending:
            for node in graph[pending.pop()]:
                if node not in visited:
                    visited.add(node)
                    pending.append(node)
        return visited
    fwd, rev = closure(forward), closure(reverse)
    scope = fwd | rev
    print(json.dumps({"baseline": baseline, "trackedBlobs": len(paths),
        "candidateSources": len(candidates), "forwardLiteralClosure": sorted(fwd),
        "reverseLiteralClosure": sorted(rev), "edges": sorted(set(e for e in edges if e[0] in scope or e[1] in scope)),
        "unresolved": sorted(set(e for e in unresolved if e[0] in scope)),
        "external": sorted(set(e for e in external if e[0] in scope)),
        "qualification": "literal-static-only; nonliteral, non-relative, ABI, workflow and live dependencies require separate disposition"}, indent=2))

if __name__ == "__main__":
    main()
