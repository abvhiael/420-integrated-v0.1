import json
import pathlib
import re
import unittest

from puffbuddies.domain.protocol_compatibility import PAYMENT_STATUS_NAMES
from puffbuddies.integrations.ecosystem import SERVICE_IDS, CONTRACTS
from puffbuddies.domain.eligibility_proofs import FORBIDDEN_PROOF_FIELDS, VerifiedEligibilityProof

ROOT = pathlib.Path(__file__).resolve().parents[2]


def read(path):
    return (ROOT / path).read_text()


def load(path):
    return json.loads(read(path))


class CanonicalSourceTests(unittest.TestCase):
    def test_service_identity_and_contract_map(self):
        source = read("contracts/src/libraries/ServiceIds420.sol")
        values = set(re.findall(r'keccak256\("(420/service/[^"]+)"\)', source))
        self.assertEqual(len(SERVICE_IDS), 12)
        self.assertTrue(set(SERVICE_IDS.values()) <= values)
        self.assertIsNone(CONTRACTS["420Indexer"].service_id)
        self.assertFalse(any("puffbuddies" in value.lower() for value in values))
        apps = load("contracts/config/genesis-dapp-contract-map.json")["apps"]
        by_name = {item["dapp"]: item["contracts"] for item in apps}
        self.assertIn("ProtocolRegistry.sol", by_name["420 Registry"])
        self.assertIn("Identity420.sol", by_name["420 Identity"])
        self.assertIn("Names420.sol", by_name["420 Names"])
        self.assertIn("PaymentRegistry420.sol", by_name["420 Pay"])
        self.assertIn("MessengerRouter420.sol", by_name["420 Messenger"])
        self.assertEqual(by_name["420 Wallet"], [])
        self.assertFalse(any("puffbuddies" in name.lower() for name in by_name))

    def test_genesis_authority_and_network(self):
        canonical = load("contracts/config/genesis-canonical-addresses.json")
        system = load(canonical["authoritative_predeploy_map"])
        assignments = {row["name"]: row["address"] for row in system["assignments"]}
        anchors = {row["contract"]: row["address"] for row in canonical["anchors"]}
        for name in ("ProtocolRegistry", "Identity420", "Names420"):
            self.assertEqual(anchors[name + ".sol"].lower(), assignments[name].lower())
        self.assertTrue(canonical["policy"]["registryResolvedComponentsHaveNoFrozenAddress"])
        network = load("config/protocol.json")["network"]["chain_id"]
        self.assertTrue(network is None or (type(network) is int and network > 0))

    def test_current_read_interface_and_pay_status(self):
        registry = read("contracts/src/apps/ProtocolRegistry.sol")
        identity = read("contracts/src/interfaces/genesis/IIdentityCredential420.sol")
        pay = read("contracts/src/pay/PaymentRegistry420.sol")
        self.assertRegex(registry, r"function getService\(bytes32 serviceId\) external view returns \(Service memory\)")
        self.assertRegex(registry, r"function currentVersion\(bytes32 serviceId\) external view returns \(uint32\)")
        self.assertIn("Service IDs and Genesis component IDs are intentionally independent namespaces.", registry)
        self.assertRegex(identity, r"function credential\(bytes32 credentialId\) external view returns \(CredentialView memory\)")
        self.assertNotIn("adult", identity.lower())
        statuses = re.search(r"enum Status\s*\{([^}]+)\}", pay).group(1)
        self.assertEqual(tuple(part.strip() for part in statuses.split(",")), PAYMENT_STATUS_NAMES)
        self.assertRegex(pay, r"function getPayment\(bytes32 paymentId\) external view returns \(Payment memory\)")
        self.assertIn("uint256 tipAmount;", pay)
        self.assertIn("uint256 refundedAmount;", pay)
        self.assertIn("p.settlementAmount + p.tipAmount", pay)
        self.assertTrue(FORBIDDEN_PROOF_FIELDS.isdisjoint(VerifiedEligibilityProof.__dataclass_fields__))


if __name__ == "__main__":
    unittest.main()
