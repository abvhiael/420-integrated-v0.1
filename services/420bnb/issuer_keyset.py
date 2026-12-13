"""BNB-R3: per-request independently approved issuer key inventory.

A single signed envelope is atomically replaced on a shared read-only mount.
The independently provisioned root and revision pin are not issuer controlled.
No production fallback to a legacy issuer key is permitted.
"""
import hashlib
import json
import os
import re
import time
from pathlib import Path
import jwt
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa, ed25519
from fastapi import HTTPException
from protocol_binding import digest, unique, load_release

FILES = ("issuer-keyset.json", "issuer-keyset.pub", "issuer-keyset-current.json")
KID = re.compile(r"[A-Za-z0-9_.-]{1,96}")
MAX_OVERLAP = 86400
MAX_VALIDITY = 86400

def check(condition):
    if not condition:
        raise ValueError("ISSUER_KEYSET_INVALID")

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True, allow_nan=False).encode("ascii")

def load_keyset(contract, root, *, now=None):
    from production import read_mount, PREFIXES
    now = time.time() if now is None else now
    envelope, public, pin = [read_mount(str(root / n), root) for n in FILES]
    config = contract["issuer_keyset"]
    check(set(config) == {"schema", "trust_sha256"} and config["schema"] == "420.bnb.issuer-keyset.v1")
    check(hashlib.sha256(public).hexdigest() == config["trust_sha256"])
    doc = json.loads(envelope, object_pairs_hook=unique)
    check(set(doc) == {"manifest", "signature"})
    m = doc["manifest"]
    ed25519.Ed25519PublicKey.from_public_bytes(public).verify(bytes.fromhex(doc["signature"]), canonical(m))
    current = json.loads(pin, object_pairs_hook=unique)
    check(set(current) == {"revision","digest"} and type(current["revision"]) is int
          and current["revision"] == m["revision"] and current["digest"] == digest(m))
    check(set(m) == {"schema","revision","release_sha","protocol_release_hash","network","issued_at","expires_at","issuers"})
    check(m["schema"] == config["schema"] and type(m["revision"]) is int and m["revision"] > 0)
    check(m["release_sha"] == contract["release_sha"])
    protocol = load_release(contract, root)
    check(m["protocol_release_hash"] == digest(protocol) and canonical(m["network"]) == canonical(protocol["network"]))
    start, end = m["issued_at"], m["expires_at"]
    check(type(start) is int and type(end) is int and start <= now < end and 0 < end-start <= MAX_VALIDITY)
    check(set(m["issuers"]) == set(PREFIXES))
    keys = {}
    for prefix, entry in m["issuers"].items():
        check(set(entry) == {"issuer","audience","keys"})
        check(all(entry[k] == contract["issuers"][prefix][k] for k in ("issuer","audience")))
        inventory = entry["keys"]
        check(isinstance(inventory, list) and 1 <= len(inventory) <= 8)
        seen = set()
        for record in inventory:
            check(set(record) == {"kid","pem","not_before","sign_until","retire_at","revoked","purposes"})
            kid = record["kid"]
            check(isinstance(kid,str) and KID.fullmatch(kid) and kid not in seen)
            seen.add(kid)
            key = serialization.load_pem_public_key(record["pem"].encode("ascii"))
            check(isinstance(key,rsa.RSAPublicKey) and key.key_size >= 2048)
            n,s,r = (record[k] for k in ("not_before","sign_until","retire_at"))
            check(all(type(v) is int for v in (n,s,r)) and n < s <= r and r-s <= 3600)
            check(type(record["revoked"]) is bool)
            purposes = record["purposes"]
            check(isinstance(purposes,list) and 1 <= len(purposes) <= 64 and
                  all(isinstance(p,str) and KID.fullmatch(p) for p in purposes) and len(set(purposes)) == len(purposes))
            keys[prefix,kid] = (record,key)
        active = [x for x in inventory if not x["revoked"] and x["not_before"] <= now < x["sign_until"]]
        check(len(active) <= 2)
        if len(active) == 2:
            check(min(x["sign_until"] for x in active)-max(x["not_before"] for x in active) <= MAX_OVERLAP)
    return m, keys

def resolve(token, prefix, purpose, legacy):
    if os.getenv("BNB_ENV") != "production":
        return legacy, None
    try:
        from production import read_mount
        root = Path("/run/secrets")
        contract = json.loads(read_mount(os.getenv("BNB_DEPLOYMENT_FILE",""),root), object_pairs_hook=unique)
        check(contract["release_sha"] == os.getenv("BNB_BUILD_SHA"))
        m, keys = load_keyset(contract,root)
        header = jwt.get_unverified_header(token)
        check(header.get("alg") == "RS256" and not any(k in header for k in ("jku","jwk","x5u","x5c","crit")))
        kid = header.get("kid")
        check(isinstance(kid,str) and KID.fullmatch(kid))
        record,key = keys[prefix,kid]
        check(not record["revoked"] and record["not_before"] <= time.time() < record["retire_at"])
        check(purpose in record["purposes"])
        return key, (record,m["network"],m["protocol_release_hash"])
    except Exception:
        raise HTTPException(401,"ISSUER_KEY_REJECTED") from None

def verify_window(claims, selection):
    if selection is None:
        return
    record, network, release = selection
    try:
        iat, exp = claims["iat"], claims["exp"]
        check(type(iat) in (int,float) and type(exp) in (int,float))
        check(record["not_before"] <= iat < record["sign_until"] and exp <= record["retire_at"])
        # Preserve BNB-R2 rejection semantics: deployment fields are checked by
        # protocol_binding.verify_claim on both entry points immediately after this.
        # The key inventory itself is already bound to that approved release.
    except Exception:
        raise HTTPException(401,"ISSUER_KEY_REJECTED") from None
