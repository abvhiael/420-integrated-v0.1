"""Bridge detached Ed25519 approval records to the EVM reviewer digest.

The same two trusted identities must sign both representations. The EVM
signature attests to the hash of the exact Ed25519 statement and signatures.
No signer keys are generated or accepted from the untrusted bundle.
"""
import hashlib
import json
from eth_abi import encode
from eth_hash.auto import keccak
from cryptography.hazmat.primitives.asymmetric import ec, utils
from cryptography.hazmat.primitives import hashes
from approval420 import verify_approval

ORDER = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141

def evidence_digest(statement, signatures):
    payload = {"statement": statement,
               "signatures": {k: v.hex() for k, v in signatures.items()}}
    return hashlib.sha256(b"420-dual-review-v1\x00" + json.dumps(
        payload, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()).digest()

def evm_digest(chain, registry, epoch, binding, evidence, expiry):
    return keccak(encode(
        ["bytes32", "uint256", "address", "uint256", "bytes32", "bytes32", "uint64"],
        [keccak(b"420.INDEPENDENT.REVIEW.V1"), chain, registry, epoch, binding, evidence, expiry]))

def verify_dual(statement, ed_signatures, evm_signatures, trust, now, expected,
                registry, epoch, binding):
    if len(trust) != 2 or set(ed_signatures) != set(trust) or set(evm_signatures) != set(trust):
        raise ValueError("exact reviewer roster")
    if len(binding) != 32 or binding == bytes(32) or type(epoch) is not int or epoch <= 0:
        raise ValueError("route binding")
    ed_keys = {name: pair[0] for name, pair in trust.items()}
    verify_approval(statement, ed_signatures, ed_keys, now, expected)
    evidence = evidence_digest(statement, ed_signatures)
    digest = evm_digest(statement["chainId"], registry, epoch, binding, evidence,
                        statement["validUntil"])
    addresses = set()
    for name, (_, pub) in trust.items():
        if not isinstance(pub, bytes) or len(pub) != 65 or pub[0] != 4:
            raise ValueError("canonical EVM public key")
        key = ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256K1(), pub)
        address = keccak(pub[1:])[-20:]
        if address in addresses:
            raise ValueError("duplicate EVM signer")
        addresses.add(address)
        signature = evm_signatures[name]
        r, s = utils.decode_dss_signature(signature)
        if not 0 < r < ORDER or not 0 < s <= ORDER // 2:
            raise ValueError("noncanonical EVM signature")
        key.verify(signature, digest, ec.ECDSA(utils.Prehashed(hashes.SHA256())))
    return evidence, digest
