"""R15 canonical client handoff, independently approved; no private content or credentials exported."""
import base64
import hashlib
import json
import os
import re
import time
from urllib.parse import urlsplit
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from fastapi import HTTPException

SERVICES={"messenger":"420Messenger","notifications":"420Notifications","mail":"420Mail"}
def require(ok):
    if not ok:
        raise ValueError("COMMUNICATION_BINDING_INVALID")

def unique(pairs):
    out={}
    for key,value in pairs:
        require(key not in out)
        out[key]=value
    return out

def binding(service):
    try:
        require(service in SERVICES)
        prefix="BNB_COMMUNICATION"
        # Production approvals are mounted, never taken from a browser or request.
        if os.getenv("BNB_ENV")=="production":
            from pathlib import Path
            from production import read_mount
            from protocol_binding import load_release
            root=Path("/run/secrets")
            raw=read_mount(str(root/"communication-manifest.json"),root)
            sig=read_mount(str(root/"communication-manifest.sig"),root)
            key=read_mount(str(root/"communication-approval.pub"),root)
            contract=json.loads(read_mount(os.environ["BNB_DEPLOYMENT_FILE"],root))
            release=load_release(contract,root)
            chain=release["network"]["chain_id"]
            genesis=release["network"]["genesis_hash"]
            checkpoint=release["checkpoint"]
        else:
            raw=base64.b64decode(os.environ[prefix+"_MANIFEST"],validate=True)
            sig=base64.b64decode(os.environ[prefix+"_SIGNATURE"],validate=True)
            key=base64.b64decode(os.environ[prefix+"_APPROVAL_KEY"],validate=True)
            chain=int(os.environ[prefix+"_CHAIN_ID"])
            genesis=os.environ[prefix+"_GENESIS_HASH"]
            checkpoint=json.loads(os.environ[prefix+"_CHECKPOINT"])
        require(len(raw)<=65536)
        Ed25519PublicKey.from_public_bytes(key).verify(sig,raw)
        manifest=json.loads(raw,object_pairs_hook=unique)
        require(set(manifest)=={"schema","environment","chain_id","genesis_hash","checkpoint","expires_at","registry_revision","services"})
        require(manifest["schema"]=="bnb-communication/v1")
        require(manifest["environment"]==os.getenv("BNB_ENV","test"))
        require(type(manifest["chain_id"]) is int and manifest["chain_id"]==chain and chain>0)
        require(manifest["genesis_hash"]==genesis and re.fullmatch("[0-9a-f]{64}",genesis))
        require(manifest["checkpoint"]==checkpoint and checkpoint["finality"]=="finalized")
        require(type(checkpoint["height"]) is int and checkpoint["height"]>0 and re.fullmatch("[0-9a-f]{64}",checkpoint["hash"]))
        require(type(manifest["expires_at"]) is int and int(time.time())<manifest["expires_at"])
        require(type(manifest["registry_revision"]) is int and manifest["registry_revision"]>0)
        require(set(manifest["services"])==set(SERVICES))
        entry=manifest["services"][service]
        require(set(entry)-({"device_proof_key","factory"} if service=="messenger" else set()) in ({"identity","origin","api_version","key_id","revoked"},{"identity","origin","api_version","key_id","revoked","receipt_key"}))
        require(entry["identity"]==SERVICES[service] and entry["api_version"]==1 and entry["revoked"] is False)
        require(re.fullmatch("[A-Za-z0-9_-]{1,128}",entry["key_id"]))
        require(entry["key_id"] not in os.getenv(prefix+"_REVOKED_KEYS","").split(","))
        u=urlsplit(entry["origin"])
        require(u.scheme=="https" and u.hostname and not u.username and not u.password and not u.query and not u.fragment and u.path in ("","/") and u.port in (None,443))
        return {"factory":entry.get("factory"),"device_proof_key":entry.get("device_proof_key"),"chain_id":chain,"genesis_hash":genesis,"checkpoint":checkpoint,"service":SERVICES[service],"origin":entry["origin"].rstrip("/"),"api_version":1,
                "manifest_sha256":hashlib.sha256(raw).hexdigest(),"receipt_key":entry.get("receipt_key"),"key_id":entry["key_id"]}
    except Exception:
        raise HTTPException(503,"COMMUNICATION_BINDING_UNAVAILABLE") from None
