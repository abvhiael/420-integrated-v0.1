"""Immutable release assembly and independent approval verification.

Assembly is intentionally unsigned. Only an externally provisioned Ed25519
approval root may approve the assembled bytes. No secret is created, printed,
or copied by this tool. Local rehearsals use distinct fixture credentials.
"""
import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path
from urllib.parse import urlsplit

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from production import PREFIXES, IMAGE, SHA, https_origin
from protocol_binding import unique
from migrate import migration_inventory

ROOT = Path(__file__).resolve().parent
SCHEMA = "420.bnb.testnet-deployment-release.v1"
HEX = re.compile(r"[0-9a-f]{64}")
ARTIFACTS = ("compose.production.yml", "Caddyfile.production", "database-roles.sql",
             "Dockerfile", "Dockerfile.web", "production.py", "migrate.py")
PUBLIC_BINDINGS = ("protocol-release.json", "protocol-release.sig", "protocol-release.pub",
                   "issuer-keyset.json", "issuer-keyset.pub", "issuer-keyset-current.json")


def demand(ok, code):
    if not ok:
        raise ValueError(code)


def sha256(raw):
    return hashlib.sha256(raw).hexdigest()


def canonical(document):
    return (json.dumps(document, sort_keys=True, separators=(",", ":"),
                       ensure_ascii=True, allow_nan=False) + "\n").encode("ascii")


def read_json(path):
    return json.loads(path.read_bytes(), object_pairs_hook=unique)


def build(contract, bindings, *, source=ROOT):
    """Return release manifest from already supplied real configuration."""
    demand(contract.get("schema") == "420.bnb.production.v1", "CONTRACT_SCHEMA_INVALID")
    release = contract.get("release_sha")
    demand(isinstance(release, str) and SHA.fullmatch(release), "RELEASE_SHA_INVALID")
    images = contract.get("images")
    demand(isinstance(images, dict) and set(images) == {"api", "web", "ingress"}
           and all(isinstance(v, str) and IMAGE.fullmatch(v) for v in images.values()),
           "IMAGE_DIGEST_REQUIRED")
    demand(contract.get("booking_enabled") is False and contract.get("financial_execution") is False
           and contract.get("travel") == {"bnb_booking": False}
           and contract.get("activation") is None, "ACTIVATION_FORBIDDEN")
    demand(contract.get("environment_contract") == {"schema": "420.bnb.environment.v1",
           "services": {"runtime": "bnb-api", "migration": "bnb-migrator", "worker": "bnb-worker"},
           "secret_root": "/run/secrets"}, "ENVIRONMENT_CONTRACT_INVALID")
    origins = contract.get("origins")
    demand(isinstance(origins, dict) and set(origins) == {"api", "web", "travel"},
           "ORIGINS_REQUIRED")
    for value in origins.values():
        https_origin(value)
    demand(urlsplit(origins["api"]).hostname != urlsplit(origins["web"]).hostname,
           "ORIGINS_NOT_DISTINCT")
    issuers = contract.get("issuers")
    demand(isinstance(issuers, dict) and set(issuers) == set(PREFIXES), "ISSUER_INVENTORY_INVALID")
    fingerprints = {}
    for prefix, item in issuers.items():
        https_origin(item["issuer"])
        demand(isinstance(item["audience"], str) and 0 < len(item["audience"]) <= 256
               and not any(c.isspace() for c in item["audience"])
               and "REPLACE_WITH" not in item["audience"], "AUDIENCE_INVALID")
        demand(isinstance(item["approval_reference"], str)
               and 0 < len(item["approval_reference"]) <= 512
               and "REPLACE_WITH" not in item["approval_reference"], "APPROVAL_REFERENCE_REQUIRED")
        keypath = Path(item["public_key_file"])
        demand(keypath.parent == Path("/run/secrets"), "PUBLIC_KEY_PATH_INVALID")
        raw = (bindings / keypath.name).read_bytes()
        demand(sha256(raw) == item["public_key_sha256"], "PUBLIC_KEY_DIGEST_MISMATCH")
        from cryptography.hazmat.primitives import serialization
        from cryptography.hazmat.primitives.asymmetric import rsa
        key = serialization.load_pem_public_key(raw)
        demand(isinstance(key, rsa.RSAPublicKey) and key.key_size >= 2048, "RSA_KEY_REQUIRED")
        fingerprints[prefix] = item["public_key_sha256"]
    demand(contract.get("protocol_release") == {"schema": "420.bnb.protocol-release.v1"},
           "PROTOCOL_RELEASE_REQUIRED")
    from protocol_binding import load_release
    from issuer_keyset import load_keyset
    protocol = load_release(contract, bindings)
    load_keyset(contract, bindings)
    return {"schema": SCHEMA, "release_sha": release, "network": protocol["network"],
            "checkpoint": protocol["checkpoint"], "images": images,
            "origins": origins, "deployment_sha256": sha256(canonical(contract)),
            "issuer_fingerprints": fingerprints,
            "public_bindings": {n: sha256((bindings / n).read_bytes()) for n in PUBLIC_BINDINGS},
            "source_files": {n: sha256((source / n).read_bytes()) for n in ARTIFACTS},
            "migrations": [{"version": i, "filename": n, "sha256": h}
                           for i, n, h in migration_inventory(source / "migrations")],
            "activation": {"booking_enabled": False, "travel_bnb_booking": False,
                           "financial_execution": False}}


def verify(expected, manifest_bytes, signature, public_key, trust_sha256):
    demand(isinstance(trust_sha256, str) and HEX.fullmatch(trust_sha256)
           and sha256(public_key) == trust_sha256, "APPROVAL_ROOT_MISMATCH")
    Ed25519PublicKey.from_public_bytes(public_key).verify(signature, manifest_bytes)
    demand(manifest_bytes == canonical(expected), "RELEASE_MANIFEST_MISMATCH")
    return expected


def verify_images(manifest):
    """Verify registry-resolved immutable references; never substitute a local tag."""
    for name, reference in manifest["images"].items():
        subprocess.run(["docker", "pull", reference], check=True, stdout=subprocess.DEVNULL)
        image = json.loads(subprocess.check_output(["docker", "image", "inspect", reference]))[0]
        demand(reference in image.get("RepoDigests", []), "REGISTRY_DIGEST_MISMATCH")
        if name in ("api", "web"):
            demand(image.get("Config", {}).get("Labels", {}).get("org.opencontainers.image.revision")
                   == manifest["release_sha"], "IMAGE_RELEASE_MISMATCH")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=("assemble", "verify"))
    parser.add_argument("--bindings", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--signature", type=Path)
    parser.add_argument("--approval-public-key", type=Path)
    parser.add_argument("--approval-root-sha256")
    args = parser.parse_args()
    contract = read_json(args.bindings / "deployment.json")
    release = build(contract, args.bindings)
    head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    demand(head == release["release_sha"], "SOURCE_RELEASE_MISMATCH")
    demand(not subprocess.check_output(["git", "status", "--porcelain", "--untracked-files=no"],
                                      cwd=ROOT, text=True).strip(), "SOURCE_WORKTREE_DIRTY")
    if args.mode == "assemble":
        with args.manifest.open("xb") as output:
            output.write(canonical(release))
        print("UNSIGNED_RELEASE_ASSEMBLED; no approval or live acceptance")
    else:
        demand(args.signature and args.approval_public_key and args.approval_root_sha256,
               "INDEPENDENT_APPROVAL_REQUIRED")
        verify(release, args.manifest.read_bytes(), args.signature.read_bytes(),
               args.approval_public_key.read_bytes(), args.approval_root_sha256)
        verify_images(release)
        print("RELEASE_PROVENANCE_VERIFIED; deployment and live acceptance not established")


if __name__ == "__main__":
    try:
        main()
    except Exception:
        # Do not emit configuration values, credentials or untrusted paths.
        raise SystemExit("R17_RELEASE_VERIFICATION_FAILED") from None
