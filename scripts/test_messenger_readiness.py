import json
import unittest
from pathlib import Path

from messenger_readiness import readiness_status


class MessengerReadinessTests(unittest.TestCase):
    def setUp(self):
        path = Path(__file__).resolve().parents[1] / "testnet/public-services/messenger/readiness.json"
        self.record = json.loads(path.read_text())
        self.manifest = {
            "network": {"environment": "testnet", "chainId": "420"},
            "rpc": {"http": ["https://rpc.test.invalid"]},
        }

    def test_network_absent(self):
        self.assertEqual(readiness_status(self.record), "PENDING_PUBLIC_TESTNET")

    def test_published_network_awaiting_qualification(self):
        self.assertEqual(readiness_status(self.record, self.manifest), "PENDING_MESSENGER_QUALIFICATION")

    def test_unsupported_live_claims_fail_with_or_without_manifest(self):
        for field, value in (
            ("liveTestnetEvidence", True), ("genesisCloseout", True),
            ("productionReady", True), ("deployment_status", "PASS"),
        ):
            for manifest in (None, self.manifest):
                with self.subTest(field=field, manifest=bool(manifest)):
                    with self.assertRaisesRegex(ValueError, "unsupported"):
                        readiness_status(dict(self.record, **{field: value}), manifest)
        with self.assertRaisesRegex(ValueError, "unsupported"):
            readiness_status(self.record, self.manifest, live_evidence_present=True)

    def test_placeholder_rpc_fails(self):
        self.manifest["rpc"]["http"] = ["https://replace-with-rpc.test.invalid"]
        with self.assertRaisesRegex(ValueError, "invalid official Messenger testnet RPC"):
            readiness_status(self.record, self.manifest)

    def test_stale_roadmap_fails(self):
        self.record["current_audit"]["next_step"] = "MESSENGER-AUDIT-1"
        with self.assertRaisesRegex(ValueError, "roadmap disagree"):
            readiness_status(self.record)
