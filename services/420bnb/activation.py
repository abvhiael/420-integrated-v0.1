"""BNB-R1 signed, time-bounded testnet capability authorization.

Trust is provisioned independently of the deployment manifest. This module
does not authorize custody, issue invoices, or assert payment finality.
"""
import json
import re
import time
from dataclasses import dataclass
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.exceptions import InvalidSignature

CAPABILITIES = ("discovery", "reservation_requests", "booking_confirmation", "test_asset_payments")
HEX64 = re.compile(r"[0-9a-f]{64}")
HEX40 = re.compile(r"[0-9a-f]{40}")

class ActivationError(ValueError):
    pass

def require(condition, reason):
    if not condition:
        raise ActivationError(reason)

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True, allow_nan=False).encode("ascii")

@dataclass(frozen=True)
class Activation:
    grants: frozenset = frozenset()
    expires_at: int = 0
    authorization_id: str = ""
    chain_id: int = 0
    genesis_hash: str = ""
    test_assets: tuple = ()

    def permits(self, capability, now=None):
        return capability in self.grants and (time.time() if now is None else now) < self.expires_at

    def status(self):
        return {name: self.permits(name) for name in CAPABILITIES}

def verify(manifest, signature, trusted_key, *, release_sha, images, network, revoked_ids, now=None):
    """Verify signed authorization against independently supplied trust context."""
    now = time.time() if now is None else now
    require(isinstance(manifest, dict) and set(manifest) == {
        "schema", "release_sha", "images", "network", "capabilities",
        "authorization_id", "approval_reference", "issued_at", "expires_at",
        "test_assets"
    }, "ACTIVATION_SCHEMA_INVALID")
    require(manifest["schema"] == "420.bnb.activation.v1", "ACTIVATION_SCHEMA_INVALID")
    try:
        Ed25519PublicKey.from_public_bytes(trusted_key).verify(signature, canonical(manifest))
    except (ValueError, TypeError, InvalidSignature):
        raise ActivationError("ACTIVATION_SIGNATURE_INVALID") from None
    require(isinstance(release_sha, str) and HEX40.fullmatch(release_sha) and manifest["release_sha"] == release_sha
            and manifest["images"] == images, "ACTIVATION_RELEASE_MISMATCH")
    require(isinstance(network, dict) and set(network) == {"kind", "chain_id", "genesis_hash"}
            and network["kind"] == "testnet" and type(network["chain_id"]) is int and network["chain_id"] > 0
            and isinstance(network["genesis_hash"], str) and HEX64.fullmatch(network["genesis_hash"])
            and canonical(manifest["network"]) == canonical(network), "ACTIVATION_NETWORK_MISMATCH")
    ident = manifest["authorization_id"]
    reference = manifest["approval_reference"]
    require(isinstance(ident, str) and 8 <= len(ident) <= 128 and isinstance(reference, str)
            and 1 <= len(reference) <= 512, "ACTIVATION_APPROVAL_INVALID")
    require(ident not in revoked_ids, "ACTIVATION_REVOKED")
    issued, expiry = manifest["issued_at"], manifest["expires_at"]
    require(type(issued) is int and type(expiry) is int and issued <= now < expiry
            and 0 < expiry-issued <= 86400, "ACTIVATION_TIME_INVALID")
    caps = manifest["capabilities"]
    require(isinstance(caps, dict) and set(caps) == set(CAPABILITIES)
            and all(type(v) is bool for v in caps.values()), "ACTIVATION_CAPABILITIES_INVALID")
    require(not caps["reservation_requests"] or caps["discovery"], "ACTIVATION_DEPENDENCY_INVALID")
    require(not caps["booking_confirmation"] or caps["reservation_requests"], "ACTIVATION_DEPENDENCY_INVALID")
    require(not caps["test_asset_payments"] or caps["booking_confirmation"], "ACTIVATION_DEPENDENCY_INVALID")
    assets = manifest["test_assets"]
    require(isinstance(assets, list) and len(assets) <= 32
            and all(isinstance(a, str) and 1 <= len(a) <= 128 for a in assets)
            and len(set(assets)) == len(assets)
            and bool(assets) == caps["test_asset_payments"], "ACTIVATION_ASSETS_INVALID")
    return Activation(frozenset(k for k,v in caps.items() if v), expiry, ident,
                      network["chain_id"], network["genesis_hash"], tuple(assets))
