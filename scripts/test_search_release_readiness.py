import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from search_release_readiness import DRILLS, EVIDENCE, OFFICIAL, PARTS, SEEDS, digest, load, verify_readiness


class ReleaseReadinessTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.state("MANIFEST_ABSENT")

    def write(self, name, body):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(body), encoding="utf-8")
        return path

    def state(self, state):
        self.readiness = {"backend": {"url": "https://search.testnet.420integrated.org"},
                          "live_testnet": {"state": state, "qualified": state == "LIVE_QUALIFIED"}}

    def publish(self):
        self.write(OFFICIAL, {"schemaVersion": "1.0.0",
                              "network": {"name": "Testnet", "environment": "testnet", "chainId": "420"},
                              "rpc": {"http": ["https://rpc.testnet.420integrated.org"]},
                              "nativeCurrency": {"symbol": "420", "name": "420", "decimals": 18},
                              "contracts": {}, "services": {"indexer": "https://indexer.testnet.420integrated.org"}})
        self.state("NETWORK_PUBLISHED_SEARCH_PENDING")

    def qualify(self):
        self.publish()
        self.state("LIVE_QUALIFIED")
        example = load(Path(__file__).resolve().parents[1] / SEEDS)
        self.write(SEEDS, example)
        deployment = dict(example, searchUrl=self.readiness["backend"]["url"],
                          indexerUrl="https://indexer.testnet.420integrated.org")
        self.write(EVIDENCE + "/deployment.json", deployment)

        checks = [{"name": name, "passed": True} for name in (
            "search.health", "search.readiness", "search.status", "search.capabilities", "search.public-query",
            "indexer.before-seeds", "indexer.after-seeds", "search.after-seeds", "privacy.messenger",
            "privacy.private_identity", "privacy.raw_attention_telemetry",
        )]
        for surface in ("search", "suggest", "resolve"):
            for shape in ("filter", "object"):
                checks.append({"name": f"scope.town.{surface}.{shape}", "passed": True})
        for seed in deployment["seeds"]:
            domain, source, key = (seed[field] for field in ("domain", "source", "sourceKey"))
            stable = hashlib.sha256(f"420-search-result-v1|{domain}|{source}|{key.lower()}".encode()).hexdigest()
            evidence = {"domain": domain, "sourceKey": key, "resultId": "srch_" + stable, "checkpoint": deployment["checkpoint"],
                        "provenance": {"source": source, "authority": seed["authority"], "chainId": 420, "indexedHeight": 100}}
            checks.append({"name": "seed." + domain, "passed": True, "seed": evidence})
        self.write(EVIDENCE + "/search-live-report.json", {"phase": "SEARCH-9", "mode": "release",
                   "qualified": True, "passed": True, "deployment": deployment, "searchUrl": deployment["searchUrl"],
                   "startedAt": "2026-12-07T12:00:00Z", "completedAt": "2026-12-07T12:01:00Z", "checks": checks})
        self.write(EVIDENCE + "/search-smoke.json", {"service": "420Search", "phase": "SEARCH-9", "status": "QUALIFIED",
                   "baseUrl": deployment["searchUrl"], "canonicalAuthority": False, "directRpc": False, "dataSource": "420Indexer"})
        binding = {key: deployment[key] for key in ("releaseSha", "searchUrl", "indexerUrl", "chainId", "genesisHash", "checkpoint")}
        drills = []
        for name in sorted(DRILLS):
            receipt = self.write(EVIDENCE + f"/receipts/{name}.json",
                                 {"name": name, "deployment": binding, "passed": True, "observations": ["fixture"]})
            drills.append({"name": name, "passed": True, "sha256": digest(receipt)})
        self.write(EVIDENCE + "/operations.json", {"schema": "420-search-live-operations-v1", "deployment": binding, "checks": drills})
        self.seal()

    def seal(self):
        self.write(EVIDENCE + "/index.json", {"schema": "420-search-live-evidence-v1",
                   "networkManifestSha256": digest(self.root / OFFICIAL),
                   "sha256": {name: digest(self.root / EVIDENCE / name) for name in PARTS}})

    def test_absent_and_published_pending(self):
        self.assertEqual(verify_readiness(self.root, self.readiness), "MANIFEST_ABSENT")
        self.publish()
        self.assertEqual(verify_readiness(self.root, self.readiness), "NETWORK_PUBLISHED_SEARCH_PENDING")
        self.state("LIVE_QUALIFIED")
        with self.assertRaisesRegex(ValueError, "NETWORK_PUBLISHED_SEARCH_PENDING"):
            verify_readiness(self.root, self.readiness)

    def test_complete_deployment_evidence(self):
        self.qualify()
        self.assertEqual(verify_readiness(self.root, self.readiness), "LIVE_QUALIFIED")

    def test_orphan_evidence(self):
        self.write(EVIDENCE + "/index.json", {})
        with self.assertRaisesRegex(ValueError, "without a published testnet"):
            verify_readiness(self.root, self.readiness)

    def test_wrong_chain_and_fixture_manifest_are_rejected(self):
        self.qualify()
        path = self.root / OFFICIAL
        manifest = load(path)
        manifest["network"]["chainId"] = "421"
        self.write(OFFICIAL, manifest)
        self.seal()
        with self.assertRaisesRegex(ValueError, "wrong deployment chain"):
            verify_readiness(self.root, self.readiness)
        manifest["network"]["environment"] = "local"
        self.write(OFFICIAL, manifest)
        with self.assertRaisesRegex(ValueError, "invalid official"):
            verify_readiness(self.root, self.readiness)

    def test_valid_checksum_does_not_accept_empty_duplicate_or_mismatched_evidence(self):
        self.qualify()
        name = EVIDENCE + "/search-live-report.json"
        good = load(self.root / name)
        for case in ("empty", "duplicate", "wrong seed", "wrong release", "wrong genesis"):
            with self.subTest(case=case):
                report = json.loads(json.dumps(good))
                if case == "empty":
                    report["checks"] = []
                elif case == "duplicate":
                    report["checks"].append(report["checks"][0])
                elif case == "wrong seed":
                    report["checks"][-1]["seed"]["sourceKey"] = "wrong"
                else:
                    key = "releaseSha" if case == "wrong release" else "genesisHash"
                    report["deployment"][key] = "wrong"
                self.write(name, report)
                self.seal()
                with self.assertRaises(ValueError):
                    verify_readiness(self.root, self.readiness)

    def test_tampered_operational_receipt_and_manifest(self):
        self.qualify()
        path = self.root / EVIDENCE / "receipts/restart.json"
        path.write_text("{}")
        with self.assertRaisesRegex(ValueError, "receipt integrity"):
            verify_readiness(self.root, self.readiness)
        official = self.root / OFFICIAL
        official.write_text(official.read_text() + "\n")
        with self.assertRaisesRegex(ValueError, "manifest digest"):
            verify_readiness(self.root, self.readiness)
