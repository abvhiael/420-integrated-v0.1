"""BNB-R2 independently approved, signed protocol release binding."""
import hashlib
import json
import os
import re
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from fastapi import HTTPException

FILES = ("protocol-release.json", "protocol-release.sig", "protocol-release.pub")
HEX = re.compile(r"[0-9a-f]{64}")
ADDRESS = re.compile(r"0x[0-9a-f]{40}")
VERSION = re.compile(r"[1-9][0-9]*\.[0-9]+\.[0-9]+")
def require(ok):
    if not ok:
        raise ValueError("PROTOCOL_BINDING_INVALID")

def unique(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result)
        result[key] = value
    return result

def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True, allow_nan=False).encode("ascii")).hexdigest()

def hash_ok(value):
    return isinstance(value, str) and HEX.fullmatch(value) and int(value, 16) != 0

def load_release(contract, root):
    from production import read_mount, PREFIXES
    raw, sig, key = [read_mount(str(root / name), root) for name in FILES]
    Ed25519PublicKey.from_public_bytes(key).verify(sig, raw)
    m = json.loads(raw, object_pairs_hook=unique)
    require(set(m) == {"schema","release_sha","network","checkpoint","contracts","authorities","assets"})
    require(m["schema"] == "420.bnb.protocol-release.v1" and m["release_sha"] == contract["release_sha"])
    network = m["network"]
    require(set(network) == {"kind","chain_id","genesis_hash"} and network["kind"] == "testnet"
            and type(network["chain_id"]) is int and network["chain_id"] > 0 and hash_ok(network["genesis_hash"]))
    checkpoint = m["checkpoint"]
    require(set(checkpoint) == {"height","hash","finality"} and type(checkpoint["height"]) is int
            and checkpoint["height"] > 0 and hash_ok(checkpoint["hash"]) and checkpoint["finality"] == "finalized")
    contracts = m["contracts"]
    require(isinstance(contracts, dict) and "ProtocolRegistry" in contracts and len(contracts) <= 128)
    for name, entry in contracts.items():
        require(isinstance(name, str) and 0 < len(name) <= 128 and set(entry) == {"address","runtime_hash","abi_version"}
                and isinstance(entry["address"], str) and ADDRESS.fullmatch(entry["address"]) and int(entry["address"],16) != 0
                and hash_ok(entry["runtime_hash"]) and isinstance(entry["abi_version"], str) and VERSION.fullmatch(entry["abi_version"]))
    require(len({v["address"] for v in contracts.values()}) == len(contracts))
    authorities = m["authorities"]
    require(set(authorities) == set(PREFIXES))
    for prefix, entry in authorities.items():
        configured = contract["issuers"][prefix]
        require(set(entry) == {"service_id","issuer","audience","public_key_sha256","contracts"}
                and isinstance(entry["service_id"], str) and 0 < len(entry["service_id"]) <= 128
                and all(entry[k] == configured[k] for k in ("issuer","audience","public_key_sha256"))
                and hash_ok(entry["public_key_sha256"])
                and isinstance(entry["contracts"], list) and len(entry["contracts"]) > 0
                and len(set(entry["contracts"])) == len(entry["contracts"])
                and all(c in contracts for c in entry["contracts"]))
    require(isinstance(m["assets"], list) and len(m["assets"]) <= 32
            and all(isinstance(a,str) and 0 < len(a) <= 120 for a in m["assets"])
            and len(set(m["assets"])) == len(m["assets"]))
    return m

def verify_claim(claims, prefix):
    if os.getenv("BNB_ENV") != "production":
        return
    from production import read_mount
    root = Path("/run/secrets")
    try:
        contract = json.loads(read_mount(os.getenv("BNB_DEPLOYMENT_FILE",""), root), object_pairs_hook=unique)
        require(contract["release_sha"] == os.getenv("BNB_BUILD_SHA"))
        m = load_release(contract, root)
        entry = m["authorities"][prefix]
        require(claims["protocol_release_hash"] == digest(m))
        require(type(claims["chain_id"]) is int and claims["chain_id"] == m["network"]["chain_id"])
        require(claims["genesis_hash"] == m["network"]["genesis_hash"])
        require(claims["protocol_checkpoint"] == m["checkpoint"])
        require(claims["service_id"] == entry["service_id"])
        require(claims["protocol_contracts"] == {k:m["contracts"][k] for k in entry["contracts"]})
        if "asset" in claims:
            require(claims["asset"] in m["assets"])
    except Exception:
        raise HTTPException(403, "PROTOCOL_BINDING_INVALID") from None
