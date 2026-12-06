import json
import unittest
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, utils
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.exceptions import InvalidSignature
from dual_approval420 import verify_dual, evidence_digest, evm_digest, ORDER

class DualApprovalTests(unittest.TestCase):
    def setUp(self):
        self.ed = {i: ed25519.Ed25519PrivateKey.generate() for i in ("a", "b")}
        self.evm = {i: ec.generate_private_key(ec.SECP256K1()) for i in self.ed}
        self.trust = {i: (
            self.ed[i].public_key().public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw),
            self.evm[i].public_key().public_bytes(serialization.Encoding.X962, serialization.PublicFormat.UncompressedPoint))
            for i in self.ed}
        self.expected = dict(sourceCommit="1"*40, backendDigest="2"*64,
                             providerIdentityDigest="3"*64, verifierRuntimeHash="4"*64, chainId=420)
        self.statement = dict(self.expected, schema="420-independent-review-v1",
                              reviewDigest="5"*64, validFrom=10, validUntil=20, decision="APPROVED")
        self.registry = "0x" + "ab"*20
        self.binding = bytes.fromhex("cd"*32)
        payload = b"420-independent-review-v1\x00" + json.dumps(
            self.statement, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()
        self.ed_sigs = {i: k.sign(payload) for i, k in self.ed.items()}
        self.evidence = evidence_digest(self.statement, self.ed_sigs)
        self.digest = evm_digest(420, self.registry, 1, self.binding, self.evidence, 20)
        self.evm_sigs = {}
        for i, k in self.evm.items():
            r, s = utils.decode_dss_signature(k.sign(self.digest, ec.ECDSA(utils.Prehashed(hashes.SHA256()))))
            self.evm_sigs[i] = utils.encode_dss_signature(r, min(s, ORDER-s))

    def check(self, **changes):
        args = dict(statement=self.statement, ed_signatures=self.ed_sigs, evm_signatures=self.evm_sigs,
                    trust=self.trust, now=15, expected=self.expected, registry=self.registry,
                    epoch=1, binding=self.binding)
        return verify_dual(**dict(args, **changes))

    def test_valid(self):
        self.assertEqual(self.check(), (self.evidence, self.digest))

    def test_substitution(self):
        for changes in (
            dict(epoch=2), dict(registry="0x"+"ef"*20), dict(binding=b"a"*32), dict(now=20),
            dict(ed_signatures={"a": self.ed_sigs["a"]}),
            dict(evm_signatures={"a": self.evm_sigs["a"], "b": self.evm_sigs["a"]}),
            dict(trust={"a": self.trust["a"], "b": (self.trust["b"][0], self.trust["a"][1])}),
        ):
            with self.assertRaises((ValueError, InvalidSignature)):
                self.check(**changes)

    def test_malleability(self):
        r, s = utils.decode_dss_signature(self.evm_sigs["a"])
        with self.assertRaises(ValueError):
            self.check(evm_signatures=dict(self.evm_sigs, a=utils.encode_dss_signature(r, ORDER-s)))
