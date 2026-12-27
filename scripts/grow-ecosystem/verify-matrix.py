#!/usr/bin/env python3
"""Verify the exact-source R13 matrix, source dependencies and retained authority proofs."""
import hashlib
import json
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
BASE = "7f1733b30f968098cba011a0940b5c688fe1f464"
MODULE = "github.com/420integrated/420-integrated/"
MATRIX = "docs/audit/420GROW-R13-ECOSYSTEM-PRIVACY.json"
REGISTER = "docs/audit/420GROW-ACCEPTANCE-REGISTER.json"

def require(ok, message):
    if not ok:
        raise AssertionError(message)

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def read(ref, path):
    return git("show", ref + ":" + path)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def closure(graph, roots):
    seen = set()
    pending = list(roots)
    while pending:
        node = pending.pop()
        if node in seen:
            continue
        seen.add(node)
        pending.extend(graph.get(node, []))
    return seen

def main():
    head, inventory_path, evidence_path = sys.argv[1:]
    require(head == git("rev-parse", "HEAD").decode().strip(), "exact head mismatch")
    git("merge-base", "--is-ancestor", BASE, head)
    matrix = json.loads(read(head, MATRIX))
    require(matrix["schema"] == "420grow-ecosystem-privacy-contract-v1" and matrix["baseline"] == BASE and matrix["release"] == "NO_GO", "matrix identity")
    require(matrix["authority"] == "CONSUMER_ONLY_NO_NEW_PROTOCOL_SERVICE_ID", "authority drift")
    services = {"Identity", "Wallet", "Registry", "Verify", "Location", "Notifications", "AI", "Compute", "Media", "Storage", "Search", "Indexer", "Compliance", "Commerce"}
    rows = matrix["interactions"]
    require(len(rows) == 14 and {r["service"] for r in rows} == services, "incomplete interaction matrix")
    for r in rows:
        for key in ("contract", "direction", "disposition", "allowed", "excluded", "failure", "sources", "retained"):
            require(bool(r[key]), r["service"] + ": missing " + key)
        for path in r["sources"]:
            read(head, path)
    by_service = {r["service"]: r for r in rows}
    for service in ("Wallet", "Verify", "Compliance", "Commerce"):
        require(by_service[service]["direction"] == "NONE" and by_service[service]["disposition"] == "DENIED", "unapproved authority: " + service)
    for service in ("AI", "Compute", "Media", "Storage"):
        require(by_service[service]["disposition"] == "DEFERRED_FAIL_CLOSED", "unapproved activation: " + service)
    for service in ("Search", "Indexer"):
        require(by_service[service]["direction"] == "NONE" and by_service[service]["disposition"] == "PUBLIC_PRIVATE_EXCLUSION", "private indexing: " + service)
    # Reuse the established authority guards, not their historical application suites.
    for path in ("scripts/verify-grow-02.py", "scripts/verify-grow-06.py", "scripts/verify-grow-07.py"):
        subprocess.run([sys.executable, str(ROOT / path)], cwd=ROOT, check=True)
    inv = json.loads(pathlib.Path(inventory_path).read_text())
    require(inv["commit"] == head, "AST exact source mismatch")
    graph = inv["production_imports"]
    roots = {MODULE + "grow/cmd/server", MODULE + "genesis/svc2/httpapi", MODULE + "search/runtime"}
    require(roots <= set(graph), "public route graph incomplete")
    public_closure = closure(graph, roots)
    permitted = {MODULE + "grow/cmd/server", MODULE + "grow/service", MODULE + "grow/location"}
    require(not {p for p in public_closure if p.startswith(MODULE + "grow/")} - permitted, "private package reachable from public routes")
    require("database/sql" not in closure(graph, {MODULE + "grow/cmd/server"}), "public Grow database dependency")
    # No outside production package imports Grow-owned code; the R13 test-only
    # Search fixture must not introduce a production reverse dependency.
    outside = [p for p in inv["reverse_production_import_closure"] if not p.startswith(MODULE + "grow/")]
    require(not outside, "external production Grow dependency: " + str(outside))
    direct = {p: graph[p] for p in graph if p.startswith(MODULE + "grow/")}
    denied = ("wallet/", "registry/", "verify/", "search/", "indexer/", "compliance/", "commerce/", "media/", "storage/", "compute/", "ai/")
    for p, imports in direct.items():
        require(not any(x.startswith(MODULE + d) for x in imports for d in denied), "unapproved Grow production adapter: " + p)
    require(MODULE + "notifications/grownotice" in direct[MODULE + "grow/integrations"], "notification adapter missing")
    require(MODULE + "services/420id/app-gateway" in direct[MODULE + "grow/dashboard"], "pinned identity gateway missing")
    # The Indexer API/ABI inventory is chain-based and has no Grow admission.
    for path in ("420-indexer/src/api-contract.ts", "420-indexer/src/abi-manifest.ts"):
        require(not re.search(rb"(?i)420grow|grow_private|/v1/grow/", read(head, path)), "Grow public Indexer admission")
    # Scope proof: no new external application, contract, database or browser
    # adapter is changed in R13. Preserve all existing private data boundaries.
    diff = set(git("diff", "--name-only", BASE, head).decode().splitlines())
    permitted_changes = {
        "grow/dashboard/private_server.go", "grow/dashboard/privacy_r13_test.go",
        "grow/ecosystem/privacy_r13_test.go", MATRIX,
        "scripts/grow-ecosystem/verify-matrix.py", ".github/workflows/420grow-r13-ecosystem.yml",
        "docs/audit/420GROW-R13-ECOSYSTEM-PRIVACY.md",
    }
    require(diff == permitted_changes, "qualification path inventory: " + str(sorted(diff ^ permitted_changes)))
    original = read(BASE, "grow/dashboard/private_server.go").decode()
    changed = read(head, "grow/dashboard/private_server.go").decode()
    # The only executable delta is the explicit private read-origin restriction.
    require("Cross-Origin-Resource-Policy" in changed and "privateReadOrigin(r)" in changed, "read-origin enforcement missing")
    require(original.count("localAction(") == changed.count("localAction("), "local action authority changed")
    reg = json.loads(read(BASE, REGISTER))
    milestones = {m["id"]: m for m in reg["milestones"]}
    retained = sorted({m for r in rows for m in r["retained"]})
    git("fetch", "--no-tags", "origin", "refs/heads/qualification-evidence")
    receipts = []
    for ident in retained:
        m = milestones[ident]
        require(m["status"] == "CLOSED" and m["qualification_status"] == "PASS", "unqualified retained authority: " + ident)
        c = m["closeout"]
        e = c["evidence"]
        git("merge-base", "--is-ancestor", c["merge_sha"], BASE)
        git("merge-base", "--is-ancestor", e["pr_archive_commit"], "FETCH_HEAD")
        manifest = read(e["pr_archive_commit"], e["pr_archive_path"] + "/SHA256SUMS")
        if "pr_manifest_sha256" in e:
            require(sha(manifest) == e["pr_manifest_sha256"], "prior manifest digest: " + ident)
        for line in manifest.decode().splitlines():
            digest, name = line.split("  ", 1)
            name = name.removeprefix("./")
            require(re.fullmatch(r"[a-f0-9]{64}", digest) and ".." not in name.split("/") and not name.startswith("/"), "prior manifest entry")
            require(sha(read(e["pr_archive_commit"], e["pr_archive_path"] + "/" + name)) == digest, "prior receipt mismatch: " + ident)
        receipts.append({"id": ident, "qualified_source": c["qualified_source"], "merge": c["merge_sha"], "archive": e["pr_archive_commit"], "manifest_entries": len(manifest.decode().splitlines()), "manifest_sha256": sha(manifest)})
    # Record current exact blob identity for every versioned source and the
    # historical comparison; changed inputs are not represented as historical
    # current-source passes. R13 tests cover the new boundary.
    sources = sorted({p for r in rows for p in r["sources"]})
    blobs = {p: git("rev-parse", head + ":" + p).decode().strip() for p in sources}
    report = {"schema": matrix["schema"], "head": head, "baseline": BASE, "interactions": len(rows),
              "source_blobs": blobs, "public_dependency_closure": sorted(public_closure),
              "outside_production_grow_consumers": outside, "retained_authority_receipts": receipts,
              "changed_paths": sorted(diff), "release": "NO_GO", "result": "PASS"}
    pathlib.Path(evidence_path).write_text(json.dumps(report, indent=2) + "\n")
    print("PASS: 14 versioned interaction boundaries; public dependency isolation; no Grow Indexer admission; retained authority receipts verified")

if __name__ == "__main__":
    main()
