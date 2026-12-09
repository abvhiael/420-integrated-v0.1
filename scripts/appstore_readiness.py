"""Validate AppStore deployment state against trusted release inputs and retained evidence."""
import hashlib
import io
import json
import re
import subprocess
import tempfile
import zipfile
from pathlib import Path
from urllib.parse import urlsplit

ABSENT = "DEPLOYMENT_ABSENT"
PENDING = "DEPLOYMENT_PUBLISHED_QUALIFICATION_PENDING"
LIVE = "LIVE_QUALIFIED"
LOCAL_CHECKS = {"contract", "consumers", "browser", "recovery", "readiness"}
LIVE_CHECKS = {"registry", "indexer", "wallet", "verify", "browser", "recovery"}
ENDPOINTS = {"appstore_backend", "appstore_frontend", "rpc", "indexer", "wallet", "verify"}


def require(test, message):
    if not test:
        raise ValueError(message)


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def json_document(raw):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, f"duplicate JSON key: {key}")
            result[key] = value
        return result

    value = json.loads(raw, object_pairs_hook=unique)
    require(isinstance(value, dict), "expected JSON object")
    return value


def matches(pattern, value):
    return isinstance(value, str) and re.fullmatch(pattern, value) is not None


def https_url(value):
    if not isinstance(value, str) or not value or any(c.isspace() for c in value) or "\\" in value:
        return False
    url = urlsplit(value)
    host = url.hostname or ""
    return (url.scheme == "https" and "." in host and not host.endswith((".invalid", ".local", ".localhost"))
            and not url.username and not url.password and not url.fragment and not url.query)


def verified_archive(raw):
    """Return the exact digest-verified files, with no archive extraction."""
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        names = archive.namelist()
        require(len(names) == len(set(names)) and len(names) <= 64, "invalid archive member set")
        require(all(matches(r"[A-Za-z0-9][A-Za-z0-9_.-]*", name) for name in names), "unsafe archive path")
        require(sum(item.file_size for item in archive.infolist()) <= 32 * 1024 * 1024,
                "qualification archive exceeds size limit")
        require("SHA256SUMS" in names, "missing SHA-256 manifest")
        sums = {}
        for line in archive.read("SHA256SUMS").decode("ascii").splitlines():
            match = re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9][A-Za-z0-9_.-]*)", line)
            require(match is not None, "bad SHA-256 manifest line")
            digest, name = match.groups()
            require(name not in sums, "duplicate SHA-256 entry")
            sums[name] = digest
        require(set(sums) == set(names) - {"SHA256SUMS"}, "SHA-256 manifest does not cover archive")
        files = {name: archive.read(name) for name in sums}
        for name, data in files.items():
            require(sha256(data) == sums[name], f"SHA-256 mismatch: {name}")
        return files


def verify_report(files, schema, identity, expected_checks):
    require("manifest.json" in files, "archive report missing")
    report = json_document(files["manifest.json"])
    require(report.get("schema") == schema and report.get("identity") == identity,
            "archive qualification identity mismatch")
    checks = report.get("checks")
    require(isinstance(checks, list), "qualification checks missing")
    seen = set()
    for check in checks:
        require(isinstance(check, dict) and set(check) == {"id", "status", "receipt"}, "invalid check record")
        name = check["id"]
        require(isinstance(name, str) and name in expected_checks and name not in seen, "duplicate or unknown check")
        require(check["status"] == "PASS" and check["receipt"] == f"{name}.log" and files.get(check["receipt"]),
                f"missing successful receipt: {name}")
        seen.add(name)
    require(seen == expected_checks, "qualification checks are incomplete")
    require(set(files) == {"manifest.json"} | {f"{name}.log" for name in seen}, "unexpected report files")


def verify_signature(key, archive, signature):
    # The release-authorized Ed25519 public key is a reviewed repository input,
    # never a key carried inside the submitted evidence.
    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory)
        (path / "key.pem").write_bytes(key)
        parsed_key = subprocess.run(
            ["openssl", "pkey", "-pubin", "-in", str(path / "key.pem"), "-outform", "DER"],
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, check=False, timeout=10)
        require(parsed_key.returncode == 0 and len(parsed_key.stdout) == 44
                and parsed_key.stdout.startswith(bytes.fromhex("302a300506032b6570032100")),
                "qualification signer is not Ed25519")
        (path / "archive.zip").write_bytes(archive)
        (path / "signature").write_bytes(signature)
        require(len(signature) == 64, "invalid Ed25519 qualification signature")
        result = subprocess.run(
            ["openssl", "pkeyutl", "-verify", "-pubin", "-inkey", str(path / "key.pem"),
             "-rawin", "-in", str(path / "archive.zip"), "-sigfile", str(path / "signature")],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False, timeout=10)
        require(result.returncode == 0, "live evidence signature verification failed")


def verify_readiness(root, readiness, evidence_dir=None):
    base = root / "testnet/public-services/appstore"
    deployment = base / "deployment.json"
    evidence = evidence_dir / "live-qualification.zip" if evidence_dir else None
    signature = evidence_dir / "live-qualification.sig" if evidence_dir else None
    has_evidence = bool(evidence and evidence.is_file())
    has_signature = bool(signature and signature.is_file())
    signer = base / "qualification-signer.pem"
    require(readiness.get("schema") == "420-testnet-appstore-readiness-v1", "readiness schema drift")
    if not deployment.is_file():
        require(not has_evidence and not has_signature, "live evidence exists without a published deployment")
        require(all(readiness.get(name, {}).get("url") == "REPLACE_AT_PUBLIC_TESTNET_DEPLOYMENT"
                    for name in ("backend", "frontend")), "deployment endpoints claimed without publication")
        state = ABSENT
    else:
        release = json_document(deployment.read_bytes())
        network_path = root / "developer-hub/manifests/testnet.json"
        require(network_path.is_file(), "AppStore deployment requires the official public testnet manifest")
        network_raw = network_path.read_bytes()
        manifest = json_document(network_raw)
        public = json_document((root / "testnet/public/state.json").read_bytes())
        require(public.get("public_launch_authorized") is True and public.get("public_launch_record")
                and public.get("phase") in {"S5-PUBLIC_LIVE", "S5-PUBLIC_DEGRADED", "S5-PUBLIC_MAINTENANCE"},
                "official public testnet launch is not authorized")
        require(release.get("schema") == "420-appstore-testnet-deployment-v1"
                and release.get("network_manifest_sha256") == sha256(network_raw)
                and manifest.get("network", {}).get("environment") == "testnet"
                and manifest["network"].get("chainId") == "420", "official testnet identity mismatch")
        require(matches(r"[0-9a-f]{40}", release.get("candidate_sha"))
                and matches(r"0x[0-9a-f]{64}", release.get("genesis_hash"))
                and matches(r"0x[0-9a-f]{64}", release.get("registry_runtime_hash"))
                and release.get("registry_address") == "0x0000000000000000000000000000000000000434",
                "invalid AppStore deployment identity")
        endpoints = release.get("endpoints")
        require(isinstance(endpoints, dict) and set(endpoints) == ENDPOINTS
                and all(https_url(url) for url in endpoints.values()), "invalid release endpoints")
        require(endpoints["rpc"] in manifest.get("rpc", {}).get("http", [])
                and all(endpoints[name] == manifest.get("services", {}).get(name) for name in ("indexer", "verify")),
                "release RPC or dependency URLs differ from the official manifest")
        require(all(readiness.get(name, {}).get("url") == endpoints[f"appstore_{name}"]
                    for name in ("backend", "frontend")), "readiness and deployment endpoints differ")
        require(has_evidence == has_signature, "live evidence or detached signature is missing")
        state = PENDING
        if has_evidence:
            require(signer.is_file(), "release qualification signer is not configured")
            key = signer.read_bytes()
            require(sha256(key) == release.get("qualification_signer_sha256"),
                    "release qualification signer pin mismatch")
            archive = evidence.read_bytes()
            verify_signature(key, archive, signature.read_bytes())
            require(readiness.get("live_evidence_sha256") == sha256(archive), "live evidence digest pin mismatch")
            verify_report(verified_archive(archive), "420-appstore-live-qualification-v1", release, LIVE_CHECKS)
            state = LIVE
    require(state == LIVE or "live_evidence_sha256" not in readiness, "live evidence digest claimed before qualification")
    require(readiness.get("deployment_status") == state and readiness.get("live_qualified") is (state == LIVE),
            f"unsupported readiness claim; verified state is {state}")
    return state
