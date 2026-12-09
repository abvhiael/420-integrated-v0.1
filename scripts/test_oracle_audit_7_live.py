"""Regression coverage for the Oracle live evidence trust boundary."""
import copy
import hashlib
import unittest

from oracle_audit_7_live import COMPONENTS, PUBLICATION, check_records, manifest_endpoint, verify_live


def digest(value):
    # Deterministic stand-in for the pinned cast executable in this RPC fixture.
    return "0x" + hashlib.sha256(value.encode()).hexdigest()


def word(value):
    return value[2:].rjust(64, "0")


class OracleLiveEvidenceTests(unittest.TestCase):
    def setUp(self):
        self.addresses = {name: f"0x{i:040x}" for i, name in enumerate(COMPONENTS, 1)}
        self.manifest = {
            "network": {"environment": "testnet", "chainId": "420"},
            "rpc": {"http": ["https://rpc.example.test"]},
            "contracts": {name: {"address": self.addresses[key]} for name, key in (
                ("ProtocolRegistry", "protocol_registry"), ("GovernanceTimelock", "governance_timelock"))},
        }
        self.release = {
            "implementation_sha": "1" * 40, "chain_id": 420, "genesis_hash": digest("genesis"),
            "evidence_block": 9, "evidence_block_hash": digest("block"),
        }
        deployment = {f"{name}_address": address for name, address in self.addresses.items()}
        deployment.update({f"{name}_code_hash": digest("0x6000") for name in COMPONENTS})
        deployment.update(protocol_registry_service_version=3, oracle_router_protocol_version=2)
        tx = digest("publication")
        self.approved = {"exact_release_candidate": self.release, "deployment_evidence": deployment}
        self.evidence = {
            "phase": "ORACLE-AUDIT-7", "status": "PASS",
            "exact_release_candidate": copy.deepcopy(self.release),
            "deployment_evidence": dict(deployment, publication_transaction=tx),
            "live_checks": [{"id": "REGISTRY_DISCOVERY", "status": "PASS",
                             "receipts": [{"transaction_hash": tx, "status": 1}]}],
        }
        self.receipt = {
            "transactionHash": tx, "blockNumber": "0x9", "status": "0x1",
            "blockHash": self.release["evidence_block_hash"],
            "logs": [{
                "address": self.addresses["protocol_registry"],
                "topics": [digest(PUBLICATION), digest("420/service/oracle/v1"), f"0x{3:064x}",
                           "0x" + word(self.addresses["oracle_router"])],
                "data": deployment["oracle_router_code_hash"] + "00" * 32 + f"{1:064x}",
            }],
        }
        self.finalized = "0x9"
        self.runtime = "0x6000"
        self.registry_result = f"0x{word(self.addresses['oracle_router'])}{3:064x}"

    def rpc(self, method, args):
        if method == "eth_chainId":
            return "0x1a4"
        if method == "eth_getBlockByNumber":
            if args[0] == "0x0":
                return {"hash": self.release["genesis_hash"], "number": "0x0"}
            if args[0] == "finalized":
                return {"number": self.finalized, "hash": self.release["evidence_block_hash"]}
            self.assertEqual(args[0], "0x9")
            return {"hash": self.release["evidence_block_hash"], "number": "0x9"}
        if method == "eth_getTransactionReceipt":
            return self.receipt
        self.assertEqual(args[1], {"blockHash": self.release["evidence_block_hash"], "requireCanonical": True})
        if method == "eth_getCode":
            return self.runtime
        self.assertEqual(method, "eth_call")
        signature = args[0]["data"][:10]
        if signature == digest("resolveActive(bytes32)")[:10]:
            return self.registry_result
        if signature == digest("protocolVersion()")[:10]:
            return f"0x{2:064x}"
        for getter, component in (("governanceTimelock", "governance_timelock"),
                                  ("providerRegistry", "provider_registry"), ("feedRegistry", "feed_registry"),
                                  ("riskPolicy", "risk_policy")):
            if signature == digest(getter + "()")[:10]:
                return "0x" + word(self.addresses[component])
        self.fail("unexpected contract getter")

    def verify(self):
        verify_live(self.manifest, self.approved, self.evidence, {"REGISTRY_DISCOVERY"}, self.rpc, digest)

    def test_published_manifest_without_evidence_can_be_validated(self):
        self.assertEqual(manifest_endpoint(self.manifest), (420, "https://rpc.example.test"))

    def test_unique_records(self):
        with self.assertRaisesRegex(ValueError, "duplicate"):
            check_records([{"id": "A"}, {"id": "A"}], {"A"})

    def test_verified_live_pass(self):
        self.verify()

    def test_unapproved_release(self):
        self.evidence["exact_release_candidate"]["implementation_sha"] = "2" * 40
        with self.assertRaisesRegex(ValueError, "release SHA"):
            self.verify()

    def test_genesis_mismatch(self):
        self.evidence["exact_release_candidate"]["genesis_hash"] = digest("wrong genesis")
        with self.assertRaisesRegex(ValueError, "genesis hash mismatch"):
            self.verify()

    def test_unfinalized_evidence(self):
        self.finalized = "0x8"
        with self.assertRaisesRegex(ValueError, "finalized"):
            self.verify()

    def test_wrong_runtime_hash(self):
        self.runtime = "0x6001"
        with self.assertRaisesRegex(ValueError, "runtime hash mismatch"):
            self.verify()

    def test_wrong_registry_binding(self):
        self.registry_result = f"0x{word(self.addresses['feed_registry'])}{3:064x}"
        with self.assertRaisesRegex(ValueError, "active Oracle registry binding mismatch"):
            self.verify()

    def test_orphaned_receipt(self):
        self.receipt["blockHash"] = digest("orphan")
        with self.assertRaisesRegex(ValueError, "noncanonical receipt"):
            self.verify()

    def test_missing_publication_event(self):
        self.receipt["logs"] = []
        with self.assertRaisesRegex(ValueError, "publication event missing"):
            self.verify()

    def test_wrong_receipt_status(self):
        self.receipt["status"] = "0x0"
        with self.assertRaisesRegex(ValueError, "receipt identity or status mismatch"):
            self.verify()
