#!/usr/bin/env python3
import io
import json
import subprocess
import tempfile
import unittest
import zipfile
from pathlib import Path

from appstore_readiness import ABSENT, ENDPOINTS, LIVE, LIVE_CHECKS, PENDING, sha256, verify_readiness


class ReadinessTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        self.base = self.root / "testnet/public-services/appstore"
        self.base.mkdir(parents=True)
        self.evidence_dir = self.root / "downloaded-evidence"
        self.evidence_dir.mkdir()
        self.readiness = {name: {"url": "REPLACE_AT_PUBLIC_TESTNET_DEPLOYMENT"}
                          for name in ("backend", "frontend")}
        self.readiness.update(schema="420-testnet-appstore-readiness-v1", deployment_status=ABSENT,
                              live_qualified=False)

    def write_json(self, path, payload):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(payload), encoding="utf-8")
        return path.read_bytes()

    def verify(self):
        return verify_readiness(self.root, self.readiness, self.evidence_dir)

    def publish(self):
        endpoints = {key: f"https://{key.replace('_', '-')}.example.org/" for key in ENDPOINTS}
        manifest = self.write_json(self.root / "developer-hub/manifests/testnet.json", {
            "network": {"environment": "testnet", "chainId": "420"},
            "rpc": {"http": [endpoints["rpc"]]}, "services": endpoints,
        })
        self.write_json(self.root / "testnet/public/state.json", {
            "phase": "S5-PUBLIC_LIVE", "public_launch_authorized": True, "public_launch_record": "release-fixture",
        })
        self.key = self.root / "private.pem"
        signer = self.base / "qualification-signer.pem"
        subprocess.run(["openssl", "genpkey", "-algorithm", "Ed25519", "-out", self.key], check=True)
        subprocess.run(["openssl", "pkey", "-in", self.key, "-pubout", "-out", signer], check=True)
        self.release = {
            "schema": "420-appstore-testnet-deployment-v1", "candidate_sha": "a" * 40,
            "genesis_hash": "0x" + "b" * 64, "registry_runtime_hash": "0x" + "c" * 64,
            "registry_address": "0x0000000000000000000000000000000000000434",
            "network_manifest_sha256": sha256(manifest), "qualification_signer_sha256": sha256(signer.read_bytes()),
            "endpoints": endpoints,
        }
        self.write_json(self.base / "deployment.json", self.release)
        self.readiness["deployment_status"] = PENDING
        for name in ("backend", "frontend"):
            self.readiness[name]["url"] = endpoints[f"appstore_{name}"]

    def evidence(self, checks=None, identity=None, corrupt=False):
        checks = checks if checks is not None else sorted(LIVE_CHECKS)
        report = {"schema": "420-appstore-live-qualification-v1", "identity": identity or self.release,
                  "checks": [{"id": name, "status": "PASS", "receipt": f"{name}.log"} for name in checks]}
        files = {f"{name}.log": b"synthetic test fixture" for name in checks}
        files["manifest.json"] = json.dumps(report).encode()
        sums = "".join(f"{sha256(data)}  {name}\n" for name, data in files.items())
        output = io.BytesIO()
        with zipfile.ZipFile(output, "w") as archive:
            for name, data in files.items():
                archive.writestr(name, b"damaged" if corrupt and name == "wallet.log" else data)
            archive.writestr("SHA256SUMS", sums)
        path = self.evidence_dir / "live-qualification.zip"
        path.write_bytes(output.getvalue())
        subprocess.run(["openssl", "pkeyutl", "-sign", "-inkey", self.key, "-rawin", "-in", path,
                        "-out", self.evidence_dir / "live-qualification.sig"], check=True)
        self.readiness.update(deployment_status=LIVE, live_qualified=True, live_evidence_sha256=sha256(path.read_bytes()))

    def test_absent_and_unsupported_claim(self):
        self.assertEqual(self.verify(), ABSENT)
        self.readiness.update(deployment_status=LIVE, live_qualified=True)
        with self.assertRaisesRegex(ValueError, "unsupported readiness claim"):
            self.verify()

    def test_pending_and_signed_live_evidence(self):
        self.publish()
        self.assertEqual(self.verify(), PENDING)
        self.readiness.update(deployment_status=LIVE, live_qualified=True)
        with self.assertRaisesRegex(ValueError, "unsupported readiness claim"):
            self.verify()
        self.evidence()
        self.assertEqual(self.verify(), LIVE)

    def test_rejects_signature_tampering(self):
        self.publish()
        self.evidence()
        (self.evidence_dir / "live-qualification.sig").write_bytes(b"x" * 64)
        with self.assertRaisesRegex(ValueError, "signature verification failed"):
            self.verify()

    def test_rejects_signed_bad_hash_duplicates_missing_checks_and_replay(self):
        self.publish()
        for case, params, error in [
            ("digest", {"corrupt": True}, "SHA-256 mismatch"),
            ("duplicate", {"checks": sorted(LIVE_CHECKS) + ["wallet"]}, "duplicate or unknown"),
            ("missing", {"checks": ["wallet"]}, "checks are incomplete"),
            ("other SHA", {"identity": {**self.release, "candidate_sha": "e" * 40}}, "identity mismatch"),
        ]:
            with self.subTest(case=case):
                self.evidence(**params)
                with self.assertRaisesRegex(ValueError, error):
                    self.verify()

    def test_published_deployment_must_bind_official_manifest(self):
        self.publish()
        path = self.root / "developer-hub/manifests/testnet.json"
        path.write_bytes(path.read_bytes() + b"\n")
        with self.assertRaisesRegex(ValueError, "official testnet identity mismatch"):
            self.verify()


if __name__ == "__main__":
    unittest.main()
