"""Native/reference differential checks use generated qualification scalars only."""

import os
import random
import unittest

from py_ecc.bn128 import G1, add, multiply, neg

from native420 import NativeBackend
from provider420 import P, Q, SUITE, digest, hash_point, point, reconstruct, wire
from eth_hash.auto import keccak


def scalar(value):
    return bytearray(value.to_bytes(32, "big"))


@unittest.skipUnless(os.environ.get("RANDOM420_NATIVE_LIBRARY"), "compiled backend required")
class NativeBackendTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.native = NativeBackend(os.environ["RANDOM420_NATIVE_LIBRARY"])
        cls.chain = 420
        cls.verifier = "0x" + "11" * 20
        cls.request, cls.domain, cls.purpose = [keccak(x) for x in (b"r", b"d", b"u")]

    def check_proof(self, proof, key, public, index=None, configuration=None):
        width = 128 if index is None else 160
        self.assertEqual(len(proof), width)
        words = [int.from_bytes(proof[i:i + 32], "big") for i in range(0, width, 32)]
        if index is not None:
            self.assertEqual(words.pop(0), index)
        x, y, c, s = words
        self.assertTrue(0 < c < Q and 0 <= s < Q)
        h = hash_point(self.chain, self.verifier, key, self.request, self.domain, self.purpose)
        gamma = point((x, y))
        u = wire(add(multiply(G1, s), neg(multiply(point(public), c))))
        v = wire(add(multiply(h, s), neg(multiply(gamma, c))))
        if index is None:
            types = ["bytes32", "uint256", "address", "uint256", "uint256",
                     "bytes32", "bytes32", "bytes32"] + ["(uint256,uint256)"] * 4
            values = [SUITE, self.chain, self.verifier, *key, self.request, self.domain,
                      self.purpose, wire(h), (x, y), u, v]
        else:
            types = ["bytes32", "uint256", "address", "bytes32", "bytes32", "bytes32",
                     "uint256"] + ["(uint256,uint256)"] * 3
            values = [configuration, self.chain, self.verifier, self.request, self.domain,
                      self.purpose, index, (x, y), u, v]
        self.assertEqual(int.from_bytes(digest(types, values), "big") % Q, c)
        return u

    def test_known_answers_and_differential_multiplication(self):
        self.assertEqual(self.native.public_key(scalar(1)), (1, 2))
        self.assertEqual(self.native.public_key(scalar(Q - 1)), (1, P - 2))
        generator = random.Random(420)
        for i in [2, 17, 2**128, *[generator.randrange(1, Q) for _ in range(32)]]:
            self.assertEqual(self.native.public_key(scalar(i)), wire(multiply(G1, i)))
        for i in (0, Q, Q + 1, 2**256 - 1):
            with self.assertRaises(ValueError):
                self.native.public_key(scalar(i))
        with self.assertRaises(ValueError):
            self.native.public_key(bytes(scalar(1)))

    def test_single_provider_dleq_with_fresh_nonces(self):
        secret = scalar(17)
        key = self.native.public_key(secret)
        args = (self.chain, self.verifier, key, self.request, self.domain, self.purpose)
        nonces = {self.check_proof(self.native.prove(*args, secret), key, key)
                  for _ in range(8)}
        self.assertEqual(len(nonces), 8)
        with self.assertRaises(ValueError):
            self.native.prove(*args, scalar(19))

    def test_native_aggregation_with_canonical_zero_contribution(self):
        coefficients = ((1, Q - 1), (3, 4))
        commitments = {
            i: tuple(self.native.public_key(scalar(value)) for value in dealer)
            for i, dealer in enumerate(coefficients, 1)
        }
        secret, aggregate = self.native.finalize(2, 2, 1, commitments, {1: scalar(0), 2: scalar(7)})
        self.assertEqual(secret, scalar(7))
        self.assertEqual(aggregate, (self.native.public_key(scalar(4)),
                                     self.native.public_key(scalar(3))))

    def test_native_dkg_and_every_subset(self):
        dealers = {i: self.native.dealer(3, 2) for i in (1, 2, 3)}
        commitments = {i: value[0] for i, value in dealers.items()}
        candidates = []
        for i in (1, 2, 3):
            received = {j: value[1][i] for j, value in dealers.items()}
            share, aggregate = self.native.finalize(3, 2, i, commitments, received)
            self.assertEqual(int.from_bytes(share, "big"),
                             sum(int.from_bytes(s, "big") for s in received.values()) % Q)
            candidates.append((share, aggregate))
        self.assertTrue(all(candidate[1] == candidates[0][1] for candidate in candidates))
        configuration = digest(["uint256", "(uint256,uint256)[]"], [3, candidates[0][1]])
        key = candidates[0][1][0]
        proofs = []
        for i, (share, _) in enumerate(candidates, 1):
            proof = self.native.prove(self.chain, self.verifier, key, self.request, self.domain,
                                      self.purpose, share, i, configuration)
            self.check_proof(proof, key, self.native.public_key(share), i, configuration)
            proofs.append(proof)
        first = reconstruct(proofs[:2], 3, 2)
        self.assertEqual(first, reconstruct(proofs[1:], 3, 2))
        self.assertEqual(first, reconstruct([proofs[0], proofs[2]], 3, 2))
        received = {j: value[1][1] for j, value in dealers.items()}
        for invalid in (Q, (int.from_bytes(received[1], "big") + 1) % Q):
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                self.native.finalize(3, 2, 1, commitments, received | {1: scalar(invalid)})
        corrupt = commitments | {1: ((P + 1, 2), commitments[1][1])}
        with self.assertRaises(ValueError):
            self.native.finalize(3, 2, 1, corrupt, received)


if __name__ == "__main__":
    unittest.main()
