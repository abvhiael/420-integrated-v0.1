"""R14 signed live discovery; no booking or on-chain authority is granted."""
import base64
import hashlib
import json
import os
import re
import time
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey
from fastapi import HTTPException, Response

def require(ok):
    if not ok:
        raise ValueError("DISCOVERY_PROVENANCE_INVALID")

def manifest(prefix="BNB_DISCOVERY"):
    try:
        raw=base64.b64decode(os.environ[prefix+"_MANIFEST"],validate=True)
        Ed25519PublicKey.from_public_bytes(base64.b64decode(os.environ[prefix+"_APPROVAL_KEY"],validate=True)).verify(
            base64.b64decode(os.environ[prefix+"_MANIFEST_SIGNATURE"],validate=True),raw)
        m=json.loads(raw)
        now=int(time.time())
        require(m["schema"]=="bnb-discovery-manifest/v1" and m["service"]=="420BnB")
        require(m["environment"]==os.environ[prefix+"_ENVIRONMENT"])
        require(m["revoked"] is False and type(m["registry_revision"]) is int and m["registry_revision"]>0)
        require(type(m["expires_at"]) is int and now<m["expires_at"])
        require(type(m["chain_id"]) is int and m["chain_id"]>0)
        require(re.fullmatch("[0-9a-f]{64}",m["genesis_hash"]))
        require(m["checkpoint"]["finality"]=="finalized" and type(m["checkpoint"]["height"]) is int and m["checkpoint"]["height"]>0)
        require(re.fullmatch("[0-9a-f]{64}",m["checkpoint"]["hash"]))
        require(type(m["checkpoint"]["expires_at"]) is int and now<m["checkpoint"]["expires_at"])
        require(m["origin"].startswith("https://") and m["web_origin"].startswith("https://"))
        require(re.fullmatch("[A-Za-z0-9_-]{1,128}",m["key_id"]))
        require(m["registry_revision"]==int(os.environ[prefix+"_REGISTRY_REVISION"]))
        require(m["chain_id"]==int(os.environ[prefix+"_CHAIN_ID"]))
        require(m["genesis_hash"]==os.environ[prefix+"_GENESIS_HASH"])
        require(m["checkpoint"]["hash"]==os.environ[prefix+"_CHECKPOINT_HASH"])
        require(m["checkpoint"]["height"]==int(os.environ[prefix+"_CHECKPOINT_HEIGHT"]))
        require(m["key_id"] not in os.getenv(prefix+"_REVOKED_KEYS","").split(","))
        from urllib.parse import urlsplit
        for origin in (m["origin"],m["web_origin"]):
            u=urlsplit(origin)
            require(u.scheme=="https" and bool(u.hostname) and not u.username and not u.password and not u.query and not u.fragment and u.path in ("","/"))
        if prefix=="BNB_DISCOVERY" and os.getenv("BNB_ENV")=="production":
            from pathlib import Path
            from production import read_mount
            from protocol_binding import load_release
            root=Path("/run/secrets")
            contract=json.loads(read_mount(os.environ["BNB_DEPLOYMENT_FILE"],root))
            release=load_release(contract,root)
            require(m["chain_id"]==release["network"]["chain_id"] and m["genesis_hash"]==release["network"]["genesis_hash"])
            require(all(m["checkpoint"][k]==release["checkpoint"][k] for k in ("height","hash","finality")))
        return m,hashlib.sha256(raw).hexdigest()
    except Exception:
        raise HTTPException(503,"DISCOVERY_MANIFEST_UNAVAILABLE") from None

def signed_response(payload,nonce,query):
    if not isinstance(nonce,str) or not re.fullmatch("[0-9a-f]{64}",nonce):
        raise HTTPException(422,"DISCOVERY_NONCE_INVALID")
    m,manifest_hash=manifest()
    try:
        key=Ed25519PrivateKey.from_private_bytes(base64.b64decode(os.environ["BNB_DISCOVERY_SIGNING_KEY"],validate=True))
        from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
        require(key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==base64.b64decode(m["public_key"],validate=True))
        now=int(time.time())
        body=json.dumps(payload,ensure_ascii=True,separators=(",",":"),allow_nan=False).encode()
        claims={"schema":"bnb-discovery-response/v1","manifest_sha256":manifest_hash,
                "key_id":m["key_id"],"nonce":nonce,"query":query,
                "issued_at":now,"expires_at":min(now+30,m["expires_at"],m["checkpoint"]["expires_at"]),
                "payload_sha256":hashlib.sha256(body).hexdigest()}
        raw=json.dumps(claims,separators=(",",":"),ensure_ascii=True).encode()
        return Response(body,media_type="application/json",headers={
            "Cache-Control":"no-store, private","X-Content-Type-Options":"nosniff",
            "X-Discovery-Claims":base64.b64encode(raw).decode(),
            "X-Discovery-Signature":base64.b64encode(key.sign(raw)).decode()})
    except Exception:
        raise HTTPException(503,"DISCOVERY_SIGNING_UNAVAILABLE") from None

def verify_response(body,headers,nonce,query,*,prefix):
    """Authenticate exact bytes using only the consumer's independently pinned manifest."""
    m,mhash=manifest(prefix)
    try:
        require(isinstance(body,bytes) and len(body)<=262144)
        raw=base64.b64decode(headers["X-Discovery-Claims"],validate=True)
        require(len(raw)<=4096)
        sig=base64.b64decode(headers["X-Discovery-Signature"],validate=True)
        key=Ed25519PublicKey.from_public_bytes(base64.b64decode(m["public_key"],validate=True))
        key.verify(sig,raw)
        c=json.loads(raw)
        now=int(time.time())
        require(c["schema"]=="bnb-discovery-response/v1" and c["manifest_sha256"]==mhash)
        require(c["key_id"]==m["key_id"] and c["nonce"]==nonce and c["query"]==query)
        require(c["payload_sha256"]==hashlib.sha256(body).hexdigest())
        require(type(c["issued_at"]) is int and type(c["expires_at"]) is int)
        require(c["issued_at"]<=now<c["expires_at"]<=min(m["expires_at"],m["checkpoint"]["expires_at"]))
        require(0<c["expires_at"]-c["issued_at"]<=30)
        return json.loads(body)
    except Exception:
        raise HTTPException(502,"DISCOVERY_RESPONSE_UNVERIFIED") from None
