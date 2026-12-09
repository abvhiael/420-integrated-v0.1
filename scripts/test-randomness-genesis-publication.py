#!/usr/bin/env python3
"""Qualify pinned deployment readback without reaching a live network."""
import importlib.util
import json
from pathlib import Path
import subprocess
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "contracts/config/randomness/random-audit-4-deployment-bundle.json"
SPEC = importlib.util.spec_from_file_location("randomness_testnet", ROOT / "scripts/qualify-randomness-testnet.py")
runner = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(runner)


def keccak(value):
    return subprocess.check_output(["cast", "keccak", "0x" + value.hex()], text=True).strip()


def word(value):
    return value.removeprefix("0x").zfill(64) if isinstance(value, str) else format(value, "064x")


class PublicationTest(unittest.TestCase):
    def setUp(self):
        self.bundle = json.loads(BUNDLE.read_text())
        deps = self.bundle["canonical_dependencies"]
        self.code = {
            entry["address"]: json.loads((ROOT / entry["artifact"]).read_text())["deployedBytecode"]
            for entry in deps.values()
        }
        names = ("RandomnessRouteRegistry420", "RandomnessProfileRegistry420", "RandomnessRegistry", "RandomnessRouter420")
        addresses = ["0x" + format(n, "040x") for n in (8192, 8193, 1064, 8194)]
        hashes = [keccak(bytes([n])) for n in range(4)]
        hashes[2] = deps["randomness_registry"]["runtime_code_hash"]
        self.deployments = {name: {"address": address, "observedRuntimeCodeHash": digest}
                            for name, address, digest in zip(names, addresses, hashes, strict=True)}
        identity = self.bundle["protocol_registry_identity"]
        component_id = keccak(identity["router_component_id_preimage"].encode())
        metadata = keccak(identity["metadata_hash_preimage"].encode())
        root = keccak(bytes.fromhex("".join(word(value) for value in [*addresses, *hashes])))
        self.responses = {
            "getService(bytes32)": [addresses[3], hashes[3], metadata, 1, 100, 1],
            "component(bytes32)": [component_id, addresses[3], hashes[3], 1, 0, 0, 2],
            "getRegistrationProfile(bytes32,uint32)": [3, keccak(BUNDLE.read_bytes()), root, identity["router_interface_abi_hash"]],
        }
        self.signatures = {keccak(key.encode())[:10]: key for key in self.responses}

    def readback(self, url, method, args):
        self.assertEqual(args[-1], "0x64")
        if method == "eth_getCode":
            return self.code[args[0]]
        self.assertEqual(method, "eth_call")
        self.assertEqual(args[0]["to"], self.bundle["canonical_dependencies"]["protocol_registry"]["address"])
        return "0x" + "".join(word(v) for v in self.responses[self.signatures[args[0]["data"][:10]]])

    def verify(self):
        def reject(message):
            raise ValueError(message)

        with patch.object(runner, "rpc", side_effect=self.readback), patch.object(runner, "fail", side_effect=reject):
            runner.verify_deployment_publication("offline", 100, self.deployments)

    def test_qualified_canonical_publication(self):
        self.verify()

    def test_rejects_wrong_abi_commitment(self):
        self.responses["getRegistrationProfile(bytes32,uint32)"][3] = 0
        with self.assertRaisesRegex(ValueError, "ABI commitment"):
            self.verify()

    def test_rejects_wrong_component_runtime(self):
        self.responses["component(bytes32)"][2] = 0
        with self.assertRaisesRegex(ValueError, "active component identity"):
            self.verify()


if __name__ == "__main__":
    unittest.main()
