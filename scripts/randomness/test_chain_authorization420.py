"""Exercise operational authorization and settlement against the actual contracts."""
import hashlib
import os
from pathlib import Path
import tempfile
import time
import unittest

from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, utils, x25519
from eth_abi import encode
from eth_hash.auto import keccak

from chain_authorization420 import ChainAuthorization
from custody420 import ShareIdentity
from dual_approval420 import ORDER, evidence_digest, evm_digest
from durable_witness420 import DurableWitness
from native420 import NativeBackend
from operational_authorization420 import AuthorizedCustody, TrustedRoute
from operational_custody420 import OperationalCustody, ProofRequest, ThresholdVerifier
from provider420 import entropy, reconstruct
from recoverable_envelope420 import RecoverableEnvelopeStore
from test_native_evm420 import LocalEVM
from transport420 import canonical, context, transcript


def _data(signature, types, args):
    return "0x" + (keccak(signature.encode())[:4] + encode(types, args)).hex()


def _call(evm, target, signature, types=(), args=()):
    output = evm.rpc("eth_call", {"to": target, "data": _data(signature, types, args)}, "latest")
    return bytes.fromhex(output[2:])


def _send(evm, target, signature, types=(), args=()):
    tx = evm.rpc("eth_sendTransaction", {
        "from": evm.sender, "to": target, "data": _data(signature, types, args), "gas": hex(8_000_000),
    })
    for _ in range(100):
        receipt = evm.rpc("eth_getTransactionReceipt", tx)
        if receipt:
            if receipt["status"] != "0x1":
                raise AssertionError(f"fixture transaction reverted: {signature}")
            return receipt
        time.sleep(0.05)
    raise RuntimeError(f"fixture transaction not mined: {signature}")


def _codehash(evm, address):
    return keccak(bytes.fromhex(evm.rpc("eth_getCode", address, "latest")[2:]))


def _sign(evm, key, digest, address):
    r, s = utils.decode_dss_signature(key.sign(digest, ec.ECDSA(utils.Prehashed(hashes.SHA256()))))
    s = min(s, ORDER - s)
    for v in (27, 28):
        payload = encode(["bytes32", "uint256", "uint256", "uint256"], [digest, v, r, s])
        recovered = evm.rpc("eth_call", {"to": "0x" + "00" * 19 + "01", "data": "0x" + payload.hex()}, "latest")
        if recovered[-40:].lower() == address[2:]:
            return utils.encode_dss_signature(r, s), (v, r.to_bytes(32, "big"), s.to_bytes(32, "big"))
    raise AssertionError("fixture EVM signature did not recover")


@unittest.skipUnless(os.getenv("RA53_EVM_ARTIFACTS"), "requires compiled Solidity artifacts")
class ChainAuthorizationTests(unittest.TestCase):
    def test_dual_approval_proofs_and_exact_router_lifecycle(self):
        with LocalEVM() as evm, tempfile.TemporaryDirectory() as tmp:
            native_path = Path(os.environ["RANDOM420_NATIVE_LIBRARY"])
            native = NativeBackend(native_path)
            root = Path(tmp)
            witness = DurableWitness(root / "witness.sqlite")
            self.addCleanup(witness.close)
            n, threshold = 3, 2
            signers = {i: ed25519.Ed25519PrivateKey.generate() for i in range(1, n + 1)}
            exchanges = {i: x25519.X25519PrivateKey.generate() for i in signers}
            roster = {i: (signers[i].public_key(), exchanges[i].public_key()) for i in signers}
            ctx = context(os.urandom(32), roster, threshold)
            vaults = {}
            for i in roster:
                store = RecoverableEnvelopeStore(root / f"custody-{i}.sqlite", os.urandom(32), witness, os.urandom(32))
                self.addCleanup(store.close)
                vaults[i] = OperationalCustody(store, native, roster, i, threshold, signers[i],
                                               exchanges[i], os.urandom(32), None)
            dealers = {i: vault.dealer(ctx) for i, vault in vaults.items()}
            commitments = {i: item[0] for i, item in dealers.items()}
            digest = transcript(ctx, commitments, roster)
            certificate = canonical({
                "commitments": {str(i): item for i, item in commitments.items()},
                "signatures": {str(i): signer.sign(b"420-transcript-v1" + digest).hex()
                               for i, signer in signers.items()},
            })
            identities = {i: ShareIdentity(ctx, digest, i, 1) for i in roster}
            handles = {i: vault.import_encrypted_contributions(
                identities[i], tuple(item[1][i] for item in dealers.values()), certificate,
            ) for i, vault in vaults.items()}
            public = vaults[1].public_parameters(identities[1])
            verifier = evm.deploy("Bn254Threshold420", ["uint256", "(uint256,uint256)[]"], [n, public])
            configuration = keccak(encode(["uint256", "(uint256,uint256)[]"], [n, public]))
            governance = (["address"], [evm.sender])
            registry = evm.deploy("RandomnessRouteRegistry420", *governance)
            profiles = evm.deploy("RandomnessProfileRegistry420", *governance)
            records = evm.deploy("RandomnessRegistry", *governance)
            router = evm.deploy("RandomnessRouter420", ["address"] * 3, [profiles, registry, records])
            _send(evm, records, "bindRouter(address)", ["address"], [router])
            _send(evm, registry, "enforceProduction()")

            reviewers = ("fixture-a", "fixture-b")
            ed = {i: ed25519.Ed25519PrivateKey.generate() for i in reviewers}
            secp = {i: ec.generate_private_key(ec.SECP256K1()) for i in reviewers}
            trust = {
                i: (ed[i].public_key().public_bytes_raw(),
                    secp[i].public_key().public_bytes(serialization.Encoding.X962,
                                                       serialization.PublicFormat.UncompressedPoint))
                for i in reviewers
            }
            addresses = {i: "0x" + keccak(trust[i][1][1:])[-20:].hex() for i in reviewers}
            _send(evm, registry, "setIndependentReviewers(address,address)", ["address"] * 2,
                  [addresses[i] for i in reviewers])
            before = int(evm.rpc("eth_getBlockByNumber", "latest", False)["timestamp"], 16)
            expected = dict(sourceCommit="1" * 40, backendDigest=hashlib.sha256(native_path.read_bytes()).hexdigest(),
                            providerIdentityDigest="3" * 64, verifierRuntimeHash=_codehash(evm, verifier).hex(),
                            chainId=evm.chain)
            expiry = before + 250
            statement = dict(expected, schema="420-independent-review-v1", reviewDigest="5" * 64,
                             validFrom=before - 1, validUntil=expiry, decision="APPROVED")
            payload = b"420-independent-review-v1\x00" + canonical(statement)
            ed_signatures = {i: ed[i].sign(payload) for i in reviewers}
            evidence = evidence_digest(statement, ed_signatures)

            route_id, stake, metadata, profile, domain, purpose = (keccak(value) for value in
                (b"test route", b"test stake", b"test metadata", b"test profile", b"test domain", b"test purpose"))
            method = keccak(b"420.RANDOM.METHOD.NATIVE_THRESHOLD_VRF.V1")
            route_types = ["address"] * 2 + ["bytes32"] * 3
            route_values = [evm.sender, verifier, method, stake, metadata]
            _send(evm, registry, "approveProvider(address,address,bytes32,bytes32,bytes32,bytes32)",
                  route_types + ["bytes32"], route_values + [evidence])
            binding = _call(evm, registry, "providerBinding(address,address,bytes32,bytes32,bytes32)",
                            route_types, route_values)
            approval_hash = evm_digest(evm.chain, registry, 1, binding, evidence, expiry)
            signatures = {i: _sign(evm, secp[i], approval_hash, addresses[i]) for i in reviewers}
            evm_signatures = {i: signatures[i][0] for i in reviewers}
            vs, rs, ss = zip(*(signatures[i][1] for i in reviewers))
            _send(evm, registry, "submitIndependentApproval(bytes32,bytes32,uint64,uint8[2],bytes32[2],bytes32[2])",
                  ["bytes32", "bytes32", "uint64", "uint8[2]", "bytes32[2]", "bytes32[2]"],
                  [binding, evidence, expiry, vs, rs, ss])
            _send(evm, registry, "setRoute(bytes32,address,address,bytes32,bytes32,bytes32,bool)",
                  ["bytes32"] + route_types + ["bool"], [route_id] + route_values + [True])
            _send(evm, profiles, "setProfile(bytes32,bytes32,bytes32,uint32,uint32,uint8,uint8,bytes32,bool)",
                  ["bytes32"] * 3 + ["uint32"] * 2 + ["uint8"] * 2 + ["bytes32", "bool"],
                  [profile, route_id, bytes(32), 100, 200, 2, 0, metadata, True])

            def request(persistent=False):
                method = "requestPersistentRandomness" if persistent else "requestRandomness"
                receipt = _send(evm, router, method + "(bytes32,bytes32,bytes32,uint64)",
                                ["bytes32"] * 3 + ["uint64"], [profile, domain, purpose, before + 140])
                return ProofRequest(bytes.fromhex(receipt["logs"][-1]["topics"][1][2:]), domain, purpose)

            verifier_config = ThresholdVerifier(evm.chain, verifier, configuration)
            auth = ChainAuthorization(lambda method, params: evm.rpc(method, *params), router,
                                      route_id, 1, evm.sender, verifier_config, _codehash(evm, router),
                                      _codehash(evm, registry), clock=lambda: before + 10)
            route = TrustedRoute(registry, 1, binding, expected, trust)
            authorized = {}
            for i, vault in vaults.items():
                vault.verifier = verifier_config
                authorized[i] = AuthorizedCustody(vault, route, auth, lambda: before + 10)

            def prove(i, requested):
                return authorized[i].prove(identities[i], handles[i], requested,
                                           statement, ed_signatures, evm_signatures)

            pending = request()
            with self.assertRaises(PermissionError):
                prove(1, ProofRequest(pending.request_id, b"x" * 32, purpose))

            proof1, proof2 = prove(1, pending), prove(2, pending)
            self.assertEqual(prove(1, pending), proof1)
            gamma = reconstruct([proof1, proof2], n, threshold)
            output = entropy(evm.chain, verifier, pending.request_id, domain, purpose, gamma)
            _send(evm, router, "fulfillRandomness(bytes32,bytes32,bytes)",
                  ["bytes32", "bytes32", "bytes"], [pending.request_id, output, proof1 + proof2])
            with self.assertRaises(PermissionError):
                prove(1, pending)
            still_pending = request(persistent=True)
            _send(evm, registry, "setRoute(bytes32,address,address,bytes32,bytes32,bytes32,bool)",
                  ["bytes32"] + route_types + ["bool"], [route_id] + route_values + [True])
            self.assertEqual(len(prove(3, still_pending)), 160)
            _send(evm, registry, "revokeIndependentApproval(bytes32)", ["bytes32"], [binding])
            with self.assertRaises(PermissionError):
                prove(3, still_pending)
