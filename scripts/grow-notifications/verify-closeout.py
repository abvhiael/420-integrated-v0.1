#!/usr/bin/env python3
"""Validate GROW-R12 integration against retained exact-source qualification."""
import hashlib
import json
import os
import re
import subprocess

BASELINE = "f0d4420c3e1f09e7d5959e4ae540fa5dd53e2454"
INITIAL = "6bce613d2b937fad0aabd282e738ba064256659f"
CORRECTIVE = "6b39688a36cd3e5d187a25d9cd214c0c71d4b52a"
QUALIFIED = "d9b207b84cdb870a2dd219bb377b70aa27bda228"
BRANCH = "implementation/grow-r12-notifications"
SHARED = ".github/workflows/420grow-r10-closeout-scope.yml"
WORKFLOW = ".github/workflows/420grow-r12-notifications.yml"
OWNERS = [".github/workflows/" + n + ".yml" for n in (
    "420grow-fast", "420grow-v2-fast", "auth-13-ecosystem", "docs-qualify",
    "resource-protocol-audit", "resource-8a8-capacity-manifest", "420indexer", "explorer-exp-2-1")]
NOTIFICATIONS = [".github/workflows/" + n + ".yml" for n in (
    "notifications-audit", "420notifications-native-api-level1")]
DOCS = {"docs/audit/" + n for n in (
    "420GROW-ACCEPTANCE-REGISTER.json", "420GROW-PRE-TESTNET-AUDIT.md",
    "420GROW-PRE-TESTNET-ROADMAP.md", "420GROW-R12-NOTIFICATION-DELIVERY.md",
    "420GROW-TESTNET-AND-DEFERRED-QUALIFICATION-ROADMAP.md", "420GROW-V2-ROADMAP.md")}
ARCHIVES = [
    (INITIAL, "fa6044ed38ec1af2831d580ee36190d0c2727808", 52049765072, 7, "failure"),
    (CORRECTIVE, "ef31e0231ce8caa6e7399c3312e3b5f0c9d048a1", 52060501961, 8, "failure"),
    (QUALIFIED, "4ca6c28b1ff586d34097ce5a770434ccd34838ed", 52064227095, 17, "success")]
INPUTS = ["grow", "notifications", "scripts/grow-admin", "scripts/grow-v2-migrate.py",
          "scripts/grow-identity", "go.mod", "go.sum", "services/420id/app-gateway",
          "services/420id/internal/browserorigin"]
GUARD = "always() && !cancelled() && (needs.grow-r10-scope.result == 'skipped' || (needs.grow-r10-scope.result == 'success' && needs.grow-r10-scope.outputs.isolated != 'true'))"
GATE = ("  grow-r10-scope:\n    if: github.event_name == 'pull_request' && github.head_ref == '"
        + BRANCH + "'\n    permissions:\n      contents: read\n      actions: read\n"
        "    uses: ./.github/workflows/420grow-r10-closeout-scope.yml\n")

def require(ok, msg):
    if not ok:
        raise ValueError(msg)

def raw(*args):
    return subprocess.check_output(["git", *args])

def git(*args):
    return raw(*args).decode().strip()

def read(ref, path):
    return raw("show", ref + ":" + path)

def changes(a, b):
    return {x.decode() for x in raw("diff", "--no-renames", "--name-only", "-z", a, b).split(b"\0") if x}

def verify_manifest(ref, root, count):
    rows = read(ref, root + "/SHA256SUMS").decode().splitlines()
    require(len(rows) == count, "manifest count: " + root)
    seen = set()
    for row in rows:
        digest, name = row.split("  ", 1)
        name = name.removeprefix("./")
        require(re.fullmatch(r"[a-f0-9]{64}", digest) and re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)?", name) and ".." not in name.split("/") and name not in seen, "manifest entry")
        seen.add(name)
        require(hashlib.sha256(read(ref, root + "/" + name)).hexdigest() == digest, "checksum: " + name)
    return count

def artifact(i, name):
    source, archive, *_ = ARCHIVES[i]
    return read(archive, "qualification/" + source + "/grow-r12-notifications/backend/" + name)

def events(i, name):
    return [json.loads(l) for l in artifact(i, name).decode().splitlines()]

def main():
    head, base = os.environ["HEAD"], os.environ["BASE"]
    require(head == git("rev-parse", "HEAD") and git("merge-base", base, head) == BASELINE, "head/base mismatch")
    original = changes(BASELINE, QUALIFIED)
    require(len(original) == 21 and WORKFLOW in original, "qualified inventory")
    expected = original | DOCS | set(OWNERS + NOTIFICATIONS) | {SHARED, "scripts/grow-notifications/verify-closeout.py"}
    actual = changes(BASELINE, head)
    require(len(expected) == 39 and actual == expected, "unexpected paths: " + str(sorted(actual ^ expected)))
    concurrent = changes(BASELINE, base)
    require(not concurrent & expected, "concurrent overlap")
    require(not any(p.startswith(("grow/", "notifications/", "internal/bnbnotice/", "scripts/grow", "services/420id/", "docs/audit/420GROW")) or p in ("go.mod", "go.sum") for p in concurrent), "concurrent dependency drift")
    for p in original:
        require(read(head, p) == read(QUALIFIED, p), "qualified file changed: " + p)
    count = 0
    for p in OWNERS:
        before = read(QUALIFIED, p).decode()
        line = re.search(r"  grow-r10-scope:\n(    if: [^\n]+)", before)[1]
        require(line.endswith(")"), "gate layout")
        wanted = before.replace(line, line[:-1] + " || github.head_ref == '" + BRANCH + "')", 1)
        require(read(head, p).decode() == wanted and read(base, p) == read(BASELINE, p), "scheduler drift: " + p)
        count += sum(bool(re.fullmatch(r"  [\w-]+:", l)) for l in before.split("jobs:\n", 1)[1].splitlines()) - 1
    for p in NOTIFICATIONS:
        before = read(QUALIFIED, p).decode()
        line = re.search(r"  hsm-r11-scope:\n    if: ([^\n]+)", before)[1]
        wanted = before.replace("jobs:\n", "jobs:\n" + GATE, 1)
        wanted = wanted.replace("  hsm-r11-scope:\n    if: " + line, "  hsm-r11-scope:\n    needs: [grow-r10-scope]\n    if: " + GUARD + " && (" + line + ")", 1)
        wanted = wanted.replace("    needs: [hsm-r11-scope]", "    needs: [hsm-r11-scope, grow-r10-scope]", 1)
        wanted = wanted.replace("    if: always() && !cancelled() && (needs.hsm-r11-scope.result", "    if: " + GUARD + " && (always() && !cancelled() && (needs.hsm-r11-scope.result", 1).replace("&& ((true))\n", "&& ((true)))\n", 1)
        require(read(head, p).decode() == wanted and read(base, p) == read(BASELINE, p), "scheduler drift: " + p)
        count += sum(bool(re.fullmatch(r"  [\w-]+:", l)) for l in before.split("jobs:\n", 1)[1].splitlines())
    require(count == 143, "historical job topology")
    prior = read(QUALIFIED, SHARED).decode()
    wanted = prior.replace("            /scripts/grow-provider/", "            /scripts/grow-provider/\n            /scripts/grow-notifications/").replace("            implementation/grow-r11-provider-boundaries) python3 scripts/grow-provider/verify-closeout.py ;;", "            implementation/grow-r11-provider-boundaries) python3 scripts/grow-provider/verify-closeout.py ;;\n            implementation/grow-r12-notifications) python3 scripts/grow-notifications/verify-closeout.py ;;")
    require(read(head, SHARED).decode() == wanted and read(base, SHARED) == read(BASELINE, SHARED), "shared workflow drift")
    require(changes(INITIAL, CORRECTIVE) == {WORKFLOW, "grow/integrations/authority_r02_test.go", "grow/integrations/notification_r12_integration_test.go", "notifications/grownotice/notice.go"}, "corrective delta")
    require(changes(CORRECTIVE, QUALIFIED) == {WORKFLOW}, "final source delta")
    for p in ("notifications/grownotice/notice.go", "grow/integrations/notification_r12_integration_test.go"):
        require(re.sub(rb"\s+", b" ", read(INITIAL, p)) == re.sub(rb"\s+", b" ", read(QUALIFIED, p)), "format-only source drift")
    reg = json.loads(read(head, "docs/audit/420GROW-ACCEPTANCE-REGISTER.json"))
    q = next(x for x in reg["milestones"] if x["id"] == "GROW-R12")
    require(reg["release"] == "NO_GO" and q["qualification_status"] == "PASS_INTEGRATION_PENDING" and q["qualified_sha"] == QUALIFIED, "register drift")
    raw("fetch", "--no-tags", "origin", "refs/heads/qualification-evidence")
    total = 0
    for source, archive, run, n, result in ARCHIVES:
        raw("merge-base", "--is-ancestor", archive, "FETCH_HEAD")
        root = "qualification/" + source + "/grow-r12-notifications"
        require(json.loads(read(archive, root + "/RESULTS.json")) == {"backend": result}, "result disposition")
        total += verify_manifest(archive, root, 2) + verify_manifest(archive, root + "/backend", n)
        require(read(archive, root + "/backend/SOURCE").decode().strip() == source, "source identity")
        require(read(archive, root + "/backend/RUN-ID").decode().strip() == str(run), "run identity")
        require(read(archive, root + "/backend/TREE").decode().strip() == git("rev-parse", source + "^{tree}"), "tree identity")
        require(read(archive, root + "/backend/source-blobs.txt") == raw("ls-tree", "-r", source, "--", *INPUTS), "source inventory")
    require(total == 38 and q["evidence"]["manifest_entries_expected"] == total, "manifest total")
    dirs = artifact(2, "dependency-directories.txt").decode().splitlines()
    require({"internal/bnbnotice", "notifications/runtime", "grow/integrations"} <= set(dirs), "dependency inventory")
    require(all(re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*", p) and ".." not in p.split("/") for p in dirs), "dependency path")
    blobs = set()
    for p in dirs:
        blobs.update(raw("ls-tree", "-r", QUALIFIED, "--", p).splitlines())
    require(set(artifact(2, "dependency-blobs.txt").splitlines()) == blobs, "dependency blob inventory")
    require(not any(p == d or p.startswith(d + "/") for p in concurrent for d in dirs), "concurrent dependency changed")
    owner = events(0, "notification-unit.jsonl")
    require(any(e.get("Action") == "pass" and e.get("Test") == "TestR12OwnerReceiptAndIdempotency" for e in owner), "owner receipt result")
    require(any(e.get("Action") == "pass" and e.get("Package", "").endswith("/notifications/grownotice") and "Test" not in e for e in owner), "owner package result")
    unit = events(1, "notification-unit.jsonl")
    require(any(e.get("Action") == "pass" and e.get("Test") == "TestR02DispatchRejectsAuthorityBearingStoredEvents" for e in unit), "authority result")
    require(any(e.get("Action") == "pass" and "Test" not in e for e in unit) and not any(e.get("Action") == "fail" for e in unit), "unit result")
    require(artifact(1, "format.log") == b"", "format result")
    route = events(2, "route.jsonl")
    require(any(e.get("Action") == "pass" and e.get("Test") == "TestR12GrowNoticeRouteFailClosed" for e in route) and not any(e.get("Action") == "fail" for e in route), "route result")
    pg = events(2, "postgres.jsonl")
    names = {e.get("Test") for e in pg if e.get("Action") == "pass" and "Test" in e}
    required = {"concurrent_claim_and_expired_fencing", "completion_must_be_current_and_in_same_transaction", "crash_after_external_delivery_and_restart", "revocation_and_independent_consent", "terminal_provider_failure_and_bounded_retries"}
    require({"TestR12DurableNotificationDelivery/" + n for n in required} <= names and not any(e.get("Action") == "fail" for e in pg), "PostgreSQL result")
    require(artifact(2, "build.txt").strip() == b"PASS" and artifact(2, "vet.log") == b"", "build and vet")
    require(sum(l.startswith(b"PASS:") for l in artifact(2, "migration.log").splitlines()) == 6, "migration results")
    print(json.dumps({"scope": "PASS", "head": head, "base": base, "qualified_source": QUALIFIED, "manifest_entries_verified": total, "durable_scenarios_passed": 5, "unchanged_existing_jobs": count, "exact_paths": sorted(expected), "concurrent_disjoint_paths": len(concurrent)}, indent=2))
    with open(os.environ["GITHUB_OUTPUT"], "a") as f:
        f.write("isolated=true\n")

if __name__ == "__main__":
    main()

# Activate the exact-source PR evidence verification; no application tests are repeated.
