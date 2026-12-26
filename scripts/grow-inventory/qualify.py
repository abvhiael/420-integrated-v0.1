#!/usr/bin/env python3
"""GROW-R01 exact-source CI scope, canonical records, and AST reconciliation."""
import argparse
import fnmatch
import json
import os
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[2]
POLICY = json.loads(r'''{"runtime":{"original":["scripts/verify-grow-01.py","scripts/verify-grow-02.py","scripts/verify-grow-06.py","scripts/verify-grow-07.py","scripts/verify-grow-08.py","scripts/verify-grow-09.py","scripts/verify-grow-10.py","grow/**","genesis/svc2/**","location/**","events/model/**","events/uikit/**","events/discovery/**","events/recurrence/**","go.mod","go.sum","config/genesis-applications.json","config/genesis-consumer-services.json","config/420location-events-genesis.json","contracts/src/libraries/ServiceIds420.sol"],"v2":["scripts/verify-grow-v2-*.py","grow/security/**","grow/facility/**","grow/plants/**","grow/telemetry/**","grow/equipment/**","grow/cultivation/**","grow/harvest/**","grow/inventory/**","grow/assistance/**","grow/integrations/**","grow/web/**","grow/dashboard/**","grow/cmd/private-server/**","grow/service/handler.go","go.mod","go.sum","grow/storage/**","scripts/grow-v2-migrate.py"]},"docs":{"original":["docs/audit/420GROW-GROW-01-PRODUCT-DEFINITION.md","docs/audit/420GROW-GROW-02-IDENTITY-DECISION.md","docs/audit/420GROW-GROW-03-LOCATION-CONSUMER.md","docs/audit/420GROW-GROW-04-UX.md","docs/audit/420GROW-GROW-05-SERVICE.md","docs/audit/420GROW-GROW-06-CONTRACT-DECISION.md","docs/audit/420GROW-GROW-07-CROSS-APP-MATRIX.md","docs/audit/420GROW-GROW-09-OPERATIONS-AND-USER-GUIDE.md","docs/audit/420GROW-GROW-10-STAGE-QUALIFICATION.md","docs/audit/420GROW-INITIAL-AUDIT-AND-REMEDIATION-ROADMAP.md","docs/420WALLET-W14.5-APP-CATALOG.md"],"v2":["docs/audit/420GROW-V2-01-EXPANDED-PRODUCT-DECISION.md","docs/audit/420GROW-V2-02-ARCHITECTURE-TENANCY-SECURITY.md","docs/audit/420GROW-V2-03-PERSISTENCE-SCHEMA-MIGRATIONS.md","docs/audit/420GROW-V2-04-FACILITY-ROOM-ZONE.md","docs/audit/420GROW-V2-05-PLANT-LIFECYCLE-GENETICS.md","docs/audit/420GROW-V2-06-TELEMETRY-HISTORY.md","docs/audit/420GROW-V2-07-EQUIPMENT-SAFETY.md","docs/audit/420GROW-V2-08-NUTRIENTS-IRRIGATION-HISTORY.md","docs/audit/420GROW-V2-09-HARVEST-ANALYTICS.md","docs/audit/420GROW-V2-10-INVENTORY-TRACEABILITY-EXPORTS.md","docs/audit/420GROW-V2-11-AI-ASSISTANCE.md","docs/audit/420GROW-V2-12-ECOSYSTEM-INTEGRATIONS.md","docs/audit/420GROW-V2-13-DASHBOARD-GAP-REGISTER.md","docs/audit/420GROW-V2-16-SECURE-TESTNET-ACCEPTANCE.md","docs/audit/420GROW-V2-ROADMAP.md","docs/audit/420GROW-GROW-01-PRODUCT-DEFINITION.md"]},"control":{"original":[".github/workflows/420grow-fast.yml","scripts/grow-inventory/qualify.py"],"v2":[".github/workflows/420grow-v2-fast.yml","scripts/grow-inventory/qualify.py"]}}''')
AUDIT = ROOT / "docs/audit"
MODULE = "github.com/420integrated/420-integrated/"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def matching(path, patterns):
    return any(fnmatch.fnmatchcase(path, p) for p in patterns)

def classify(mode, paths, manual=False, unknown=False):
    runtime = manual or unknown or any(matching(p, POLICY["runtime"][mode]) for p in paths)
    docs = any(matching(p, POLICY["docs"][mode]) for p in paths)
    return {"runtime": runtime, "docs": docs and not runtime}

def tree(commit):
    result = {}
    for record in git("ls-tree", "-r", "-l", "-z", commit).split(b"\0"):
        if record:
            meta, name = record.split(b"\t", 1)
            mode, kind, sha, size = meta.decode().split()
            if kind == "blob":
                result[name.decode()] = (sha, mode, int(size))
    return result

def scope(mode):
    event = os.environ["EVENT"]
    head = os.environ["HEAD_SHA"]
    base = os.environ.get("BASE_SHA", "")
    require(re.fullmatch("[0-9a-f]{40}", head) and git("rev-parse", "HEAD").decode().strip() == head, "exact checkout mismatch")
    unknown = False
    paths = []
    if event != "workflow_dispatch":
        try:
            require(re.fullmatch("[0-9a-f]{40}", base) and base != "0" * 40, "missing base")
            if event == "pull_request":
                base = git("merge-base", base, head).decode().strip()
            paths = [p.decode() for p in git("diff", "--no-renames", "--name-only", "-z", base, head).split(b"\0") if p]
        except (ValueError, subprocess.CalledProcessError):
            unknown = True
    result = classify(mode, paths, event == "workflow_dispatch", unknown)
    print(json.dumps({"head": head, "base": base, "event": event, "changed": paths, "unknown": unknown, **result}, sort_keys=True))
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        for key, value in result.items():
            out.write(f"{key}={str(value).lower()}\n")

def static_checks():
    for mode in ("original", "v2"):
        expected = POLICY["runtime"][mode] + POLICY["docs"][mode] + POLICY["control"][mode]
        workflow = (ROOT / POLICY["control"][mode][0]).read_text()
        for event in ("pull_request", "push"):
            section = re.search(r"(?m)^  " + event + r":\n    paths:\n((?:      - '[^'\n]+'\n)+)", workflow)
            require(section, f"{mode} {event} path list")
            paths = re.findall(r"      - '([^']+)'", section.group(1))
            require(paths == expected and len(paths) == len(set(paths)), f"{mode} {event} path parity")
        require("needs: scope" in workflow and "needs.scope.outputs.runtime == 'true'" in workflow, "missing runtime scope gate")
        require("git rev-parse HEAD" in workflow and "github.event.pull_request.head.sha || github.sha" in workflow, "exact-source checkout missing")
        require("workflow_dispatch:" in workflow, "manual full qualification removed")
        require(not classify(mode, ["docs/audit/420GROW-V2-15-LEVEL-3-GATE-AND-RECONCILIATION.md"])["runtime"], "historical evidence triggered runtime")
        require(not classify(mode, ["docs/audit/420GROW-ACCEPTANCE-REGISTER.json", "qualification/x/log"])["runtime"], "archive triggered runtime")
        require(not classify(mode, POLICY["control"][mode])["runtime"], "CI-only change triggered runtime")
        require(classify(mode, [POLICY["docs"][mode][0]]) == {"runtime": False, "docs": True}, "canonical doc check lost")
        require(classify(mode, [POLICY["docs"][mode][0], "go.mod"])["runtime"], "mixed runtime change skipped")
        require(classify(mode, [], manual=True)["runtime"] and classify(mode, [], unknown=True)["runtime"], "fail-closed or manual gate lost")
        require(classify(mode, ["grow/web/app.js"])["runtime"], "Grow frontend skipped")
    for p in ("plants", "telemetry", "equipment", "cultivation", "storage"):
        require(classify("v2", [f"grow/{p}/changed.go"])["runtime"], "V2 source excluded: " + p)
    for p in ("events/model/model.go", "events/discovery/index.go", "location/privacy/policy.go", "genesis/svc2/sdk/client.go"):
        require(classify("original", [p])["runtime"], "shared source excluded: " + p)
    print("GROW-R01 CI scope and path parity: PASS")

def load(name):
    return json.loads((AUDIT / name).read_text())

def validate_records(ast_path=None):
    inventory = load("420GROW-DEPENDENCY-INVENTORY.json")
    register = load("420GROW-ACCEPTANCE-REGISTER.json")
    baseline = inventory["baseline"]
    require(register["baseline"] == baseline, "register baseline mismatch")
    require(git("rev-parse", baseline + "^{tree}").decode().strip() == inventory["baseline_tree"], "baseline tree mismatch")
    tracked = tree(baseline)
    owned = inventory["grow_files"]
    shared = inventory["shared_and_integration_inventory"]
    for group in (owned, shared):
        require(len({x["path"] for x in group}) == len(group), "duplicate inventory path")
        for x in group:
            require(tracked.get(x["path"]) == (x["git_blob_sha"], x["mode"], x["bytes"]), "source mismatch: " + x["path"])
    require({x["path"] for x in owned} == {p for p in tracked if p.startswith("grow/")}, "incomplete Grow tree")
    require(set(inventory["migrations"]) == {p for p in tracked if p.startswith("grow/storage/migrations/") and p.endswith(".sql")}, "migration inventory mismatch")
    milestones = {x["id"]: x for x in register["milestones"]}
    expected = {f"GROW-R{i:02}" for i in range(1, 19)}
    require(set(milestones) == expected and len(register["milestones"]) == 18, "milestone IDs")
    findings = register["findings"]
    require({x["id"] for x in findings} == {f"GROW-AUD-{i:03}" for i in range(1, 19)} and len(findings) == 18, "finding IDs")
    require(all(set(x["remediation"]) <= expected and x["remediation"] and x["status"] == "OPEN" for x in findings), "finding assignments")
    roadmap = (AUDIT / "420GROW-PRE-TESTNET-ROADMAP.md").read_text()
    rows = dict(re.findall(r"(?m)^\| (GROW-R\d\d) \| ([^|]+) \|", roadmap))
    require(set(rows) == expected and all(rows[k].strip() == v["title"] for k,v in milestones.items()), "roadmap mismatch")
    require(baseline in roadmap and register["release"] == "NO_GO" and milestones["GROW-R01"]["status"] == "IN_PROGRESS", "premature promotion")
    for name in ("420GROW-V2-ROADMAP.md", "420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md", "420GROW-PRE-TESTNET-AUDIT.md"):
        content = (AUDIT / name).read_text()
        require("420GROW-PRE-TESTNET-ROADMAP.md" in content, "missing cross-reference: " + name)
    require(len(inventory["historical_evidence"]) == 6 and all(x["recorded_result"] == "PASS" and x["independent_receipt"] == "HTTP_404" for x in inventory["historical_evidence"]), "historical disposition mismatch")
    report = {"baseline": baseline, "grow_files": len(owned), "shared_files": len(shared), "migrations": len(inventory["migrations"]), "findings": len(findings), "milestones": len(milestones), "historical_receipts_unavailable": 6, "documentation": "PASS"}
    if ast_path:
        ast = json.loads(Path(ast_path).read_text())
        require(ast["commit"] == baseline, "AST baseline mismatch")
        files = ast["files"]
        scanned = {x["path"]: x["blob"] for x in files}
        excluded = set(ast["excluded_go_files"])
        all_go = {p for p in tracked if p.endswith(".go")}
        require(len(scanned) == len(files) and not (set(scanned) & excluded) and set(scanned) | excluded == all_go, "Go file accounting incomplete")
        require(all(tracked[p][0] == sha for p,sha in scanned.items()), "AST blob mismatch")
        require(all(p in scanned for p in all_go if p.startswith("grow/")), "Grow Go file not scanned")
        prod = ast["production_imports"]
        tests = ast["test_imports"]
        def qualified(p):
            return p if p.startswith("github.com/") else MODULE + p
        differences = {}
        for p, deps in inventory["go_package_production_imports_nonstdlib"].items():
            actual = {x for x in prod.get(qualified(p), []) if "." in x.split("/")[0]}
            expected_deps = {qualified(x) for x in deps}
            if actual != expected_deps:
                differences[p] = {"previous_only": sorted(expected_deps-actual), "ast_only": sorted(actual-expected_deps)}
        def closure(roots, graph):
            result = set(roots)
            queue = list(roots)
            while queue:
                for item in graph.get(queue.pop(), []):
                    if item not in result:
                        result.add(item)
                        queue.append(item)
            return result
        def reverse(*graphs):
            result = {}
            for graph in graphs:
                for p, deps in graph.items():
                    for d in deps:
                        result.setdefault(d, set()).add(p)
            return result
        roots = set(ast["grow_packages"])
        forward = closure(roots, prod)
        require(forward == set(ast["forward_production_import_closure"]), "forward closure mismatch")
        require(closure(roots, reverse(prod)) == set(ast["reverse_production_import_closure"]), "reverse closure mismatch")
        require(closure(roots, reverse(prod,tests)) == set(ast["reverse_production_and_test_import_closure"]), "test reverse closure mismatch")
        internal = {p for p in forward if p in prod or p in tests}
        all_reverse = closure(internal, reverse(prod, tests))
        report.update({"ast": "PASS", "tracked_go": len(all_go), "scanned_go": len(scanned), "excluded_go": sorted(excluded), "modules": ast["modules"], "production_packages": len(prod), "test_packages": len(tests), "grow_packages": sorted(roots), "forward_import_closure": sorted(forward), "grow_reverse_production": ast["reverse_production_import_closure"], "grow_reverse_including_tests": ast["reverse_production_and_test_import_closure"], "shared_reverse_including_tests": sorted(all_reverse), "manual_graph_differences": differences, "method": "conservative syntactic AST imports, all build tags; repeated module paths union edges; file-level paths remain distinct; external transitive modules not resolved by source AST"})
    print(json.dumps(report, indent=2, sort_keys=True))

if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=["scope", "static", "records"])
    parser.add_argument("--mode", choices=["original", "v2"])
    parser.add_argument("--ast")
    args = parser.parse_args()
    if args.action == "scope":
        static_checks()
        scope(args.mode)
    elif args.action == "static":
        static_checks()
    else:
        validate_records(args.ast)
