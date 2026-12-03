#!/usr/bin/env python3
"""Fail-closed acceptance gates for Resource 8A.11 qualification."""
import hashlib
import json
import re
import sys
from pathlib import Path

def load(path):
    return json.loads(Path(path).read_text())

def write(path, data):
    Path(path).write_text(json.dumps(data, indent=2, sort_keys=True)+"\n")

def cases_discovered(data):
    cases=set()
    for path, contracts in data.items():
        for contract, tests in contracts.items():
            for test in tests:
                key = (path+":"+contract, test.split("(", 1)[0])
                if key in cases:
                    raise ValueError(f"ambiguous discovered test identity: {key}")
                cases.add(key)
    if not cases:
        raise ValueError("no hardening tests discovered")
    return cases

def verify_results(discovery, results):
    expected=cases_discovered(discovery)
    actual=set()
    for suite, body in results.items():
        for test, result in body["test_results"].items():
            # Foundry --list emits names; --json emits canonical signatures.
            name = test.split("(", 1)[0]
            key = (suite, name)
            if key in actual:
                raise ValueError(f"ambiguous overloaded test identity: {suite}:{test}")
            actual.add(key)
            if result["status"] != "Success":
                raise ValueError(f"non-passing test {suite}:{test}: {result['status']}")
    if expected != actual:
        raise ValueError(f"test discovery/execution mismatch: missing={expected-actual}; unexpected={actual-expected}")
    print(f"Passed {len(actual)} discovered hardening tests")

IMPORT = re.compile(r"""\bimport\s+(?:[^;"']*?\s+from\s+)?["']([^"']+)["']\s*;""",re.S)
def target(output):
    root=Path.cwd().resolve()
    sources=sorted((root/"src/resource").glob("*.sol"))
    if not sources:
        raise ValueError("Resource family missing")
    seen=set()
    queue=list(sources)
    while queue:
        path=queue.pop().resolve()
        if path in seen:
            continue
        if not path.is_relative_to(root) or not path.is_file():
            raise ValueError(f"unresolved production dependency: {path}")
        seen.add(path)
        for dependency in IMPORT.findall(path.read_text()):
            if dependency.startswith("."):
                candidate=path.parent/dependency
            elif dependency.startswith(("@","solidity-bytes-utils/")):
                candidate=root/"test/fixtures/cadc/upstream"/dependency
            else:
                candidate=root/dependency
            queue.append(candidate)
    closure={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted(seen)}
    write(output,closure)
    Path("Resource8A11SlitherTarget.sol").write_text("// SPDX-License-Identifier: GPL-3.0\npragma solidity ^0.8.24;\n"+"".join(f'import "./{p.relative_to(root)}";\n' for p in sources))
    print(f"Analyzing {len(sources)} Resource sources and {len(closure)} source dependencies")

def slither(report_path, closure_path, output):
    report=load(report_path)
    if report.get("success") is not True:
        raise ValueError(f"Slither analysis failed: {report.get('error')}")
    closure=load(closure_path)
    if not closure:
        raise ValueError("empty dependency closure")
    findings=[]
    blockers=[]
    for detector in report["results"].get("detectors",[]):
        item=dict(detector)
        locations=[]
        for element in detector.get("elements",[]):
            source=element.get("source_mapping",{})
            path=source.get("filename_relative","").removeprefix("./")
            if path.startswith("contracts/"):
                path=path.removeprefix("contracts/")
            if path:
                locations.append(path)
        in_scope=any(p in closure for p in locations)
        # Target only imports production closure; an unmapped high finding cannot be silently excluded.
        blocking=detector.get("impact") in ("Critical","High")
        item["disposition"]="blocking-unresolved" if blocking else "recorded-for-review"
        item["closure_match"]=in_scope
        findings.append(item)
        if blocking:
            blockers.append(item)
    write(output,{"source_sha256":closure,"findings":findings,"blocking":len(blockers)})
    if blockers:
        raise ValueError(f"{len(blockers)} unresolved critical/high static-analysis findings")
    print(f"Recorded {len(findings)} findings; no critical/high findings")

if __name__=="__main__":
    mode,*args=sys.argv[1:]
    if mode=="results":
        verify_results(*(load(x) for x in args))
    elif mode=="target":
        target(*args)
    elif mode=="slither":
        slither(*args)
    else:
        raise ValueError("unknown qualification operation")
