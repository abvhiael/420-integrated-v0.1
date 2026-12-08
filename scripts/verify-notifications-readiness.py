#!/usr/bin/env python3
"""Verify Notifications publication state and signed live release evidence."""
import argparse
from pathlib import Path
from subprocess import SubprocessError
from zipfile import BadZipFile

from appstore_readiness import (ABSENT, LIVE, PENDING, https_url, json_document, matches,
                                require, sha256, verified_archive, verify_report, verify_signature)

REGISTRY = "0x0000000000000000000000000000000000000434"
CHECKS = {"indexer", "owner-isolation", "in-app", "wallet", "restart-reorg",
          "provider-policy", "outage-recovery"}
ENDPOINTS = {"backend", "frontend", "rpc", "indexer", "wallet"}


def verify(root, evidence_dir=None):
    base = root / "testnet/public-services/notifications"
    settings = json_document((base / "readiness.json").read_bytes())
    require(settings.get("schema") == "420-testnet-notifications-readiness-v1", "unexpected readiness schema")
    deployment = base / "deployment.json"
    evidence = evidence_dir / "live-qualification.zip" if evidence_dir else None
    signature = evidence_dir / "live-qualification.sig" if evidence_dir else None
    has_evidence = bool(evidence and evidence.is_file())
    has_signature = bool(signature and signature.is_file())
    require(has_evidence == has_signature, "live evidence or signature is missing")
    state = ABSENT
    if not deployment.is_file():
        require(not has_evidence, "live evidence requires a published Notifications deployment")
        require(all(settings[name]["url"] == "REPLACE" and settings[name]["status"] == "PENDING"
                    for name in ("backend", "frontend")), "unpublished endpoints must remain pending")
    else:
        release = json_document(deployment.read_bytes())
        network_raw = (root / "developer-hub/manifests/testnet.json").read_bytes()
        network = json_document(network_raw)
        public = json_document((root / "testnet/public/state.json").read_bytes())
        require(public.get("public_launch_authorized") is True and public.get("public_launch_record")
                and public.get("phase") in {"S5-PUBLIC_LIVE", "S5-PUBLIC_DEGRADED", "S5-PUBLIC_MAINTENANCE"},
                "public testnet is not authorized")
        require(release.get("schema") == "420-notifications-testnet-deployment-v1"
                and release.get("network_manifest_sha256") == sha256(network_raw)
                and network.get("network", {}).get("environment") == "testnet"
                and network["network"].get("chainId") == "420", "official testnet identity mismatch")
        pin = release.get("registry_checkpoint", {})
        require(matches(r"[0-9a-f]{40}", release.get("candidate_sha"))
                and pin.get("chainId") == 420 and pin.get("registryAddress") == REGISTRY
                and pin.get("finalityMode") == "rpc-finalized"
                and type(pin.get("finalizedBlock")) is int and pin["finalizedBlock"] > 0
                and all(matches(r"0x[0-9a-f]{64}", pin.get(n)) and pin[n] != "0x" + "0" * 64
                        for n in ("genesisHash", "registryRuntimeHash", "finalizedHash")),
                "invalid candidate or Registry checkpoint")
        channels = release.get("channels")
        require(channels in (["in_app"], ["in_app", "private_420bet"]), "unsupported Notifications launch channels")
        endpoints = release.get("endpoints")
        require(isinstance(endpoints, dict) and set(endpoints) == ENDPOINTS
                and all(https_url(url) for url in endpoints.values()), "invalid Notifications endpoints")
        require(endpoints["rpc"] in network.get("rpc", {}).get("http", [])
                and network.get("services", {}).get("indexer") == endpoints["indexer"],
                "Indexer or RPC does not match the official manifest")
        require(all(settings[name]["url"] == endpoints[name] for name in ("backend", "frontend")),
                "readiness and release endpoints differ")
        state = PENDING
        if has_evidence:
            key = (base / "qualification-signer.pem").read_bytes()
            require(sha256(key) == release.get("qualification_signer_sha256"), "signer pin mismatch")
            archive = evidence.read_bytes()
            verify_signature(key, archive, signature.read_bytes())
            require(sha256(archive) == settings.get("live_evidence_sha256"), "live archive digest pin mismatch")
            verify_report(verified_archive(archive), "420-notifications-live-qualification-v1", release, CHECKS)
            state = LIVE
        expected_status = "QUALIFIED" if state == LIVE else "PUBLISHED"
        require(all(settings[name]["status"] == expected_status for name in ("backend", "frontend")),
                "endpoint status differs from verified state")
    require(state == LIVE or "live_evidence_sha256" not in settings, "premature live archive claim")
    require(settings.get("deployment_status") == state and settings.get("live_qualified") is (state == LIVE),
            f"unsupported readiness claim; verified state is {state}")
    return state


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    parser.add_argument("--live-evidence-dir", type=Path)
    args = parser.parse_args()
    try:
        print(verify(args.root, args.live_evidence_dir))
    except (ValueError, OSError, TypeError, KeyError, AttributeError, SubprocessError, BadZipFile) as exc:
        parser.exit(1, f"Notifications readiness rejected: {exc}\n")
