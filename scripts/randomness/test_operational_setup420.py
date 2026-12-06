import json
import unittest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from approval420 import verify_approval
from custody420 import ShareIdentity, validate_handle

class OperationalSetupTests(unittest.TestCase):
    def test_review_scope_and_signatures(self):
        keys = {i: Ed25519PrivateKey.generate() for i in ("a", "b")}
        roots = {i: k.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
                 for i, k in keys.items()}
        expected = dict(sourceCommit="1"*40, backendDigest="2"*64,
                        providerIdentityDigest="3"*64, verifierRuntimeHash="4"*64,
                        chainId=420)
        statement = dict(expected, schema="420-independent-review-v1",
                         reviewDigest="5"*64, validFrom=10, validUntil=20,
                         decision="APPROVED")
        payload = b"420-independent-review-v1\x00" + json.dumps(
            statement, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()
        signatures = {i: k.sign(payload) for i, k in keys.items()}
        self.assertTrue(verify_approval(statement, signatures, roots, 15, expected))
        for bad, sigs, trust, now, scope in (
            (statement, signatures, roots, 20, expected),
            (statement, {"a": signatures["a"]}, roots, 15, expected),
            (statement, signatures, {"a": roots["a"], "b": roots["a"]}, 15, expected),
            (dict(statement, reviewDigest="6"*64), signatures, roots, 15, expected),
            (statement, signatures, roots, 15, dict(expected, chainId=421)),
        ):
            with self.assertRaises(ValueError):
                verify_approval(bad, sigs, trust, now, scope)

    def test_custody_identity(self):
        ShareIdentity(b"a"*32, b"b"*32, 1, 1)
        for epoch in (0, -1, 2**64):
            with self.assertRaises(ValueError):
                ShareIdentity(b"a"*32, b"b"*32, 1, epoch)
        with self.assertRaises(ValueError):
            validate_handle(b"short")
        self.assertEqual(validate_handle(b"h"*32), b"h"*32)
