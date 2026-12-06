"""Detached independent review signature verification.

Trust roots must be provisioned out of band by release governance, never
read from the untrusted approval bundle. This is a qualification component,
not a populated production trust store.
"""
import json
import re
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature

FIELDS = {"schema", "sourceCommit", "backendDigest", "reviewDigest",
          "providerIdentityDigest", "verifierRuntimeHash", "chainId",
          "validFrom", "validUntil", "decision"}

def verify_approval(statement, signatures, trusted_keys, now, expected):
    if set(statement) != FIELDS or statement["schema"] != "420-independent-review-v1":
        raise ValueError("approval schema")
    if statement["decision"] != "APPROVED":
        raise ValueError("approval decision")
    for key in ("backendDigest", "reviewDigest", "providerIdentityDigest", "verifierRuntimeHash"):
        if not isinstance(statement[key], str) or not re.fullmatch("[0-9a-f]{64}", statement[key]) or int(statement[key], 16) == 0:
            raise ValueError("digest")
    if not isinstance(statement["sourceCommit"], str) or not re.fullmatch("[0-9a-f]{40}", statement["sourceCommit"]):
        raise ValueError("source commit")
    for key in ("chainId", "validFrom", "validUntil"):
        if type(statement[key]) is not int:
            raise ValueError("integer")
    if statement["chainId"] <= 0 or not statement["validFrom"] <= now < statement["validUntil"]:
        raise ValueError("approval scope")
    bindings = {"sourceCommit", "backendDigest", "providerIdentityDigest", "verifierRuntimeHash", "chainId"}
    if set(expected) != bindings or any(statement[k] != expected[k] for k in bindings):
        raise ValueError("approval binding")
    if len(trusted_keys) < 2 or len(set(trusted_keys.values())) != len(trusted_keys):
        raise ValueError("independent trust roots required")
    payload = b"420-independent-review-v1\x00" + json.dumps(statement, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()
    valid = set()
    for reviewer, signature in signatures.items():
        if reviewer not in trusted_keys:
            raise ValueError("unknown reviewer")
        try:
            Ed25519PublicKey.from_public_bytes(trusted_keys[reviewer]).verify(signature, payload)
        except InvalidSignature as exc:
            raise ValueError("invalid approval signature") from exc
        valid.add(reviewer)
    if len(valid) < 2:
        raise ValueError("insufficient independent approvals")
    return True
