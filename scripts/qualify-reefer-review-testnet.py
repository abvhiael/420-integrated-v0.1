#!/usr/bin/env python3
"""Validate reviewed live evidence; local tests cannot grant launch authority."""
import argparse
import hashlib
import json
import pathlib
import re
import shutil
import urllib.parse

DEPENDENCIES = {
    "420 Identity": "420/service/identity/v1",
    "420 Rights": "420/service/rights/v1",
    "420 Storage": "420/service/resource-protocol/v1",
    "420 Search": "420/service/search/v1",
    "420 Notifications": "420/service/notifications/v1",
    "420Mail": "420/service/mail/v1",
}
REQUIRED_JOURNEYS = {
    "identity_authorization", "rights_assertion", "storage_roundtrip",
    "public_search_projection", "notification_delivery", "mail_delivery",
    "private_visibility_negative", "dependency_failure_recovery", "restart_idempotency",
}
BLOCKS = ("networkIdentity", "deploymentIdentity", "restartRecovery", "privacyBoundary")
OFFICIAL = pathlib.Path(__file__).resolve().parents[1] / "developer-hub/manifests/testnet.json"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def load(path):
    return json.loads(pathlib.Path(path).read_text())

def sha256(path):
    return hashlib.sha256(pathlib.Path(path).read_bytes()).hexdigest()

def hex_digest(value, length=64):
    return isinstance(value, str) and re.fullmatch("[0-9a-f]{" + str(length) + "}", value) is not None

def clean_https(value):
    require(isinstance(value, str) and not any(x in value.upper() for x in ("REPLACE_", "PLACEHOLDER", ".EXAMPLE")), "unresolved endpoint")
    p = urllib.parse.urlparse(value)
    require(p.scheme == "https" and p.hostname and not p.username and not p.password and not p.query and not p.fragment, "credential-free approved HTTPS required")
    require(p.hostname not in ("localhost", "127.0.0.1", "::1") and not p.hostname.endswith(".local"), "local endpoint not live")
    return value

def indexed(rows, field, expected):
    require(isinstance(rows, list) and all(isinstance(x, dict) for x in rows), "invalid evidence collection")
    keys = [x.get(field) for x in rows]
    require(len(keys) == len(set(keys)) and set(keys) == set(expected), "missing, duplicate or unexpected evidence entries")
    return {x[field]: x for x in rows}

def verify_receipt(item, label, binding, evidence_dir, seen):
    require(item.get("status") == "PASS", label + " not passed")
    refs = item.get("evidence")
    require(isinstance(refs, list) and len(refs) > 0, label + " missing retained receipts")
    for ref in refs:
        require(isinstance(ref, dict) and set(ref) == {"path", "sha256"} and hex_digest(ref["sha256"]), label + " invalid receipt reference")
        require(isinstance(ref["path"], str), label + " invalid receipt path")
        relative = pathlib.PurePosixPath(ref["path"])
        require(not relative.is_absolute() and ".." not in relative.parts and len(relative.parts) >= 2 and relative.parts[0] == "live-receipts", label + " receipt must be retained under live-receipts")
        path = evidence_dir.joinpath(*relative.parts)
        require(path.is_file() and not path.is_symlink() and path.resolve().is_relative_to(evidence_dir.resolve()), label + " missing receipt")
        require(path.stat().st_size <= 4 * 1024 * 1024 and sha256(path) == ref["sha256"], label + " receipt digest mismatch")
        require(str(relative) not in seen, label + " receipt reused")
        seen.add(str(relative))
        receipt = load(path)
        require(receipt.get("schema") == "reefer-live-observation-v1" and receipt.get("scope") == "official-public-testnet" and receipt.get("status") == "PASS", label + " invalid observation scope")
        require(receipt.get("criterion") == label and receipt.get("binding") == binding, label + " observation binding mismatch")
        require(isinstance(receipt.get("observation"), dict) and bool(receipt["observation"]), label + " observation missing")
        require(isinstance(receipt.get("observedAt"), str) and bool(receipt["observedAt"]), label + " observation time missing")

def validate(manifest, manifest_digest, evidence, repository_sha, evidence_dir, retained=False):
    require(hex_digest(repository_sha, 40) and hex_digest(manifest_digest), "exact repository SHA and manifest digest required")
    require(manifest.get("network", {}).get("environment") == "testnet", "official testnet manifest required")
    chain = str(manifest["network"].get("chainId", ""))
    require(chain.isdigit() and int(chain) > 0, "official chain ID required")
    approval = manifest.get("reeferReviewQualification", {})
    require(approval.get("repositorySha") == repository_sha and hex_digest(approval.get("configurationSha256")), "official release/configuration binding required")
    expected_status = "PASS" if retained else "DRAFT_REQUIRES_REAL_TESTNET_EVIDENCE"
    expected_schema = "reefer-audit-7-live-testnet-evidence-v2" if retained else "reefer-audit-7-live-evidence-draft-v2"
    require(evidence.get("schema") == expected_schema and evidence.get("phase") == "REEFER-AUDIT-7" and evidence.get("status") == expected_status, "invalid live evidence phase/schema/status")
    binding = {"repositorySha": repository_sha, "manifestSha256": manifest_digest, "configurationSha256": approval["configurationSha256"], "chainId": chain}
    require(evidence.get("repositorySha") == repository_sha and evidence.get("binding") == binding, "release binding mismatch")
    require(evidence.get("scope") == "official-public-testnet", "local or unspecified evidence scope")
    require(evidence.get("review", {}).get("status") == "REVIEWED" and isinstance(evidence["review"].get("reviewer"), str) and bool(evidence["review"]["reviewer"].strip()), "operator review required")
    rr = evidence.get("reeferReview", {})
    approved_rr = approval.get("reeferReview", {})
    for key in ("serviceUrl", "readyUrl", "deploymentId"):
        require(isinstance(rr.get(key), str) and rr[key] and rr[key] == approved_rr.get(key), "ReeferReview deployment mismatch")
    clean_https(rr["serviceUrl"])
    clean_https(rr["readyUrl"])
    deps = indexed(evidence.get("dependencies"), "name", DEPENDENCIES)
    approved_deps = indexed(approval.get("dependencies"), "name", DEPENDENCIES)
    seen = set()
    for name, row in deps.items():
        approved = approved_deps[name]
        require(row.get("serviceId") == DEPENDENCIES[name] == approved.get("serviceId"), name + " identity mismatch")
        for key in ("endpoint", "healthUrl", "version", "deploymentId"):
            require(isinstance(row.get(key), str) and row[key] and row[key] == approved.get(key), name + " deployment/version mismatch")
        clean_https(row["endpoint"])
        clean_https(row["healthUrl"])
        verify_receipt(row, name, binding, evidence_dir, seen)
    journeys = indexed(evidence.get("journeys"), "name", REQUIRED_JOURNEYS)
    for name, row in journeys.items():
        verify_receipt(row, name, binding, evidence_dir, seen)
    for key in BLOCKS:
        verify_receipt(evidence.get(key, {}), key, binding, evidence_dir, seen)
    if retained:
        require(evidence.get("authoritative") is False and evidence.get("launchAuthority") is False, "invalid authority claim")
    return binding

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--manifest", required=True)
    ap.add_argument("--evidenceDraft", required=True)
    ap.add_argument("--repositorySha", required=True)
    ap.add_argument("--output", required=True)
    # Accepted for CLI compatibility; this validator verifies retained observations,
    # not network probes or active transactions.
    ap.add_argument("--timeoutSeconds", type=int, default=15)
    args = ap.parse_args()
    try:
        manifest_path = pathlib.Path(args.manifest).resolve()
        require(manifest_path == OFFICIAL.resolve() and OFFICIAL.is_file(), "official manifest absent or not selected")
        draft = pathlib.Path(args.evidenceDraft).resolve()
        evidence = load(draft)
        validate(load(manifest_path), sha256(manifest_path), evidence, args.repositorySha, draft.parent)
        out = dict(evidence, schema="reefer-audit-7-live-testnet-evidence-v2", status="PASS", authoritative=False, launchAuthority=False)
        output = pathlib.Path(args.output)
        require(not output.exists(), "refusing to overwrite evidence")
        output.parent.mkdir(parents=True, exist_ok=True)
        # Copy only explicitly validated receipt files into the portable package.
        rows = list(evidence["dependencies"]) + list(evidence["journeys"]) + [evidence[k] for k in BLOCKS]
        for row in rows:
            for ref in row["evidence"]:
                relative = pathlib.PurePosixPath(ref["path"])
                target = output.parent.joinpath(*relative.parts)
                source = draft.parent.joinpath(*relative.parts)
                if target.resolve() != source.resolve():
                    require(not target.exists(), "refusing to overwrite retained receipt")
                    target.parent.mkdir(parents=True, exist_ok=True)
                    shutil.copyfile(source, target)
                    require(sha256(target) == ref["sha256"], "copied receipt digest mismatch")
        output.write_text(json.dumps(out, indent=2, sort_keys=True) + "\n")
    except (ValueError, TypeError, KeyError, OSError) as exc:
        raise SystemExit("ERROR: " + str(exc))
    print("REEFER_AUDIT_7_LIVE_QUALIFICATION=PASS")
    print("Reviewed observation package validated; not independent live execution or launch approval.")

if __name__ == "__main__":
    main()
