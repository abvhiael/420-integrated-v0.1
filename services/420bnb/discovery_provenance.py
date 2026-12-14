"""R14 signed live discovery; no booking or on-chain authority is granted."""
import base64
import hashlib
import json
import os
import re
import time
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey
from fastapi import HTTPException, Response

def manifest():
    try:
        raw=base64.b64decode(os.environ["BNB_DISCOVERY_MANIFEST"],validate=True)
        Ed25519PublicKey.from_public_bytes(base64.b64decode(os.environ["BNB_DISCOVERY_APPROVAL_KEY"],validate=True)).verify(
            base64.b64decode(os.environ["BNB_DISCOVERY_MANIFEST_SIGNATURE"],validate=True),raw)
        m=json.loads(raw)
        now=int(time.time())
        assert m["schema"]=="bnb-discovery-manifest/v1" and m["service"]=="420BnB"
        assert m["environment"]==os.environ["BNB_DISCOVERY_ENVIRONMENT"]
        assert m["revoked"] is False and type(m["registry_revision"]) is int and m["registry_revision"]>0
        assert type(m["expires_at"]) is int and now<m["expires_at"]
        assert type(m["chain_id"]) is int and m["chain_id"]>0
        assert re.fullmatch("[0-9a-f]{64}",m["genesis_hash"])
        assert m["checkpoint"]["finality"]=="finalized" and type(m["checkpoint"]["height"]) is int and m["checkpoint"]["height"]>0
        assert re.fullmatch("[0-9a-f]{64}",m["checkpoint"]["hash"])
        assert type(m["checkpoint"]["expires_at"]) is int and now<m["checkpoint"]["expires_at"]
        assert m["origin"].startswith("https://") and m["web_origin"].startswith("https://")
        assert re.fullmatch("[A-Za-z0-9_-]{1,128}",m["key_id"])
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
        assert key.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)==base64.b64decode(m["public_key"],validate=True)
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
