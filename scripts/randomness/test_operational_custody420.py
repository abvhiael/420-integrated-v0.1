import os
from pathlib import Path
import sqlite3
import tempfile
import unittest

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives.asymmetric import ed25519, x25519
from eth_abi import encode
from eth_hash.auto import keccak

from custody420 import ShareIdentity
from durable_witness420 import DurableWitness
from native420 import NativeBackend
from operational_custody420 import OperationalCustody, ProofRequest, ThresholdVerifier
from recoverable_envelope420 import RecoverableEnvelopeStore
from test_recoverable_envelope420 import InterruptedWitness
from transport420 import canonical, context, transcript


@unittest.skipUnless(os.environ.get("RANDOM420_NATIVE_LIBRARY"), "native fixture path unset")
class OperationalCustodyTests(unittest.TestCase):
    def test_native_custody_restart_rolls_forward_but_not_back(self):
        native = NativeBackend(os.environ["RANDOM420_NATIVE_LIBRARY"])
        signers = {member: ed25519.Ed25519PrivateKey.generate() for member in range(1, 4)}
        exchanges = {member: x25519.X25519PrivateKey.generate() for member in signers}
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            local = root / "custody.sqlite"
            snapshot = root / "backup.sqlite"
            witness = DurableWitness(root / "witness.sqlite")
            self.addCleanup(witness.close)
            key, namespace, handle_key = (os.urandom(32) for _ in range(3))
            store = RecoverableEnvelopeStore(local, key, witness, namespace)

            def generate_committee(epoch, exchange_keys, store):
                roster = {i: (signers[i].public_key(), exchange_keys[i].public_key()) for i in signers}
                ctx = context(epoch.to_bytes(32, "big"), roster, 2)

                def member(i, verifier=None):
                    return OperationalCustody(store, native, roster, i, 2, signers[i],
                                              exchange_keys[i], handle_key, verifier)

                dealers = {i: member(i).dealer(ctx) for i in roster}
                commitments = {i: item[0] for i, item in dealers.items()}
                digest = transcript(ctx, commitments, roster)
                certificate = canonical({
                    "commitments": {str(i): value for i, value in commitments.items()},
                    "signatures": {str(i): signers[i].sign(b"420-transcript-v1" + digest).hex() for i in roster},
                })
                return ShareIdentity(ctx, digest, 1, epoch), member, tuple(
                    item[1][1] for item in dealers.values()
                ), certificate

            try:
                identity, member, envelopes, certificate = generate_committee(1, exchanges, store)
                custody = member(1)
                with self.assertRaises(InvalidSignature):
                    custody.import_encrypted_contributions(identity, envelopes[::-1], certificate)
                store.witness = InterruptedWitness(witness, after=False)
                with self.assertRaises(OSError):
                    custody.import_encrypted_contributions(identity, envelopes, certificate)
                self.assertIsNone(witness.read(namespace))
                store.witness = witness
                handle = custody.import_encrypted_contributions(identity, envelopes, certificate)
                public = custody.public_parameters(identity)
                configuration = keccak(encode(["uint256", "(uint256,uint256)[]"], [3, public]))
                verifier = ThresholdVerifier(420, "0x" + "12" * 20, configuration)
                self.assertEqual(custody.recover(identity), handle)
                with sqlite3.connect(snapshot) as copy:
                    store.db.backup(copy)
            finally:
                store.close()

            store = RecoverableEnvelopeStore(local, key, witness, namespace)
            roster = {i: (signers[i].public_key(), exchanges[i].public_key()) for i in signers}
            custody = OperationalCustody(store, native, roster, 1, 2, signers[1], exchanges[1],
                                         handle_key, verifier)
            request = ProofRequest(b"r" * 32, b"d" * 32, b"p" * 32)
            try:
                proof = custody.prove(identity, handle, request)
                self.assertEqual(len(proof), 160)
                self.assertEqual(custody.prove(identity, handle, request), proof)
                self.assertNotIn(proof, b"".join(p.read_bytes() for p in root.glob("custody.sqlite*")))
                with self.assertRaises(PermissionError):
                    custody.prove(identity, os.urandom(32), request)
                with self.assertRaises(ValueError):
                    custody.recover(ShareIdentity(identity.context, identity.transcript, 2, 1))
                custody.retire(identity)
                custody.retire(identity)
                with self.assertRaises(PermissionError):
                    custody.prove(identity, handle, request)
                with self.assertRaises(PermissionError):
                    custody.import_encrypted_contributions(identity, envelopes, certificate)

                second, member, envelopes, certificate = generate_committee(2, exchanges, store)
                with self.assertRaisesRegex(PermissionError, "rotate"):
                    member(1).import_encrypted_contributions(second, envelopes, certificate)
                fresh = {member: x25519.X25519PrivateKey.generate() for member in exchanges}
                second, member, envelopes, certificate = generate_committee(2, fresh, store)
                second_custody = member(1)
                second_handle = second_custody.import_encrypted_contributions(second, envelopes, certificate)
                self.assertEqual(second_custody.recover(second), second_handle)
                self.assertNotEqual(handle, second_handle)
            finally:
                store.close()

            rollback = RecoverableEnvelopeStore(snapshot, key, witness, namespace)
            try:
                with self.assertRaisesRegex(RuntimeError, "ciphertext unavailable"):
                    rollback.recover()
            finally:
                rollback.close()
