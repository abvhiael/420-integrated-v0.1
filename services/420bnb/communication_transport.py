"""Signed canonical communication gateway client. No BnB-local message authority.

The gateway must enforce canonical Wallet capability, Messenger endpoint revision,
conversation consent, blocking, commitment and receipt state. No unsigned outcome
is accepted. This client never sends a BnB session credential upstream.
"""
import base64
import hashlib
import json
import re
import secrets
import time
from urllib.request import Request,build_opener,HTTPRedirectHandler,ProxyHandler
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from fastapi import HTTPException
from communication_binding import binding,unique

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        return None

def encode(value):
    return json.dumps(value,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()

def need(ok):
    if not ok:raise ValueError("COMMUNICATION_RESPONSE_INVALID")

def binary(value,minimum,maximum):
    need(isinstance(value,str) and len(value)<=maximum*2)
    raw=base64.b64decode(value,validate=True)
    need(minimum<=len(raw)<=maximum)
    return raw

def token(value):
    return isinstance(value,str) and bool(re.fullmatch(r"[A-Za-z0-9_.:-]{8,256}",value))

def validate(operation,payload):
    need(type(payload) is dict)
    if operation=="send":
        need(set(payload)=={"device","recipient_device","message_id","ciphertext","iv","sender_revision","recipient_revision"})
        need(all(token(payload[k]) for k in ("device","recipient_device","message_id")))
        need(all(type(payload[k]) is int and 0<payload[k]<2**53 for k in ("sender_revision","recipient_revision")))
        binary(payload["ciphertext"],17,36864);binary(payload["iv"],12,12)
    elif operation in ("register","rotate"):
        need(set(payload)=={"device","public_key","revision"} and token(payload["device"]))
        raw=binary(payload["public_key"],65,65)
        from cryptography.hazmat.primitives.asymmetric import ec
        ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256R1(),raw)
        need(type(payload["revision"]) is int and 0<payload["revision"]<2**53)
    elif operation in ("inbox","history"):
        need(set(payload) in ({"device"},{"device","before"}) and token(payload["device"]))
        if "before" in payload:
            need(type(payload["before"]) is int and 0<payload["before"]<2**53)
    elif operation in ("revoke","keys","request","accept","close","devices"):
        need(set(payload)=={"device"} and token(payload["device"]))
    elif operation=="preferences":
        need(set(payload)=={"device","notifications","mail"} and token(payload["device"]))
        need(type(payload["notifications"]) is bool and type(payload["mail"]) is bool)
    elif operation=="ack":
        need(set(payload)=={"device","message_id","read"} and token(payload["device"]) and token(payload["message_id"]) and type(payload["read"]) is bool)
    elif operation=="block":
        need(set(payload)=={"device","blocked"} and token(payload["device"]) and type(payload["blocked"]) is bool)
    elif operation=="report":
        need(set(payload)=={"device","message_id","reason"} and token(payload["device"]) and token(payload["message_id"]) and payload["reason"] in ("harassment","fraud","spam","other"))
    elif operation=="delete":
        need(set(payload)=={"device","message_id"} and token(payload["device"]) and token(payload["message_id"]))
    else:raise ValueError("COMMUNICATION_OPERATION_INVALID")

def exchange(service,operation,scope,payload,proof,*,opener=None):
    """Verify exact request/response binding and service signature; fail closed."""
    try:
        config=binding(service)
        need(isinstance(proof,str) and 32<=len(proof)<=8192 and "\r" not in proof and "\n" not in proof)
        nonce=secrets.token_hex(32)
        request=encode({"schema":"bnb-communication-request/v1","operation":operation,
            "scope":scope,"payload":payload,"nonce":nonce,"manifest_sha256":config["manifest_sha256"]})
        need(len(request)<=65536)
        req=Request(config["origin"]+"/v1/bnb/communication",data=request,method="POST",
            headers={"Content-Type":"application/json","Authorization":"Bearer "+proof})
        if service=="messenger" and opener is None:
            import hmac
            from pathlib import Path
            key=Path("/run/secrets/bnb-messenger-ingress").read_bytes()
            need(len(key)==32)
            req.add_header("X-Bnb-Ingress",hmac.digest(key,request+proof.encode(),"sha256").hex())
        with (opener or build_opener(ProxyHandler({}),NoRedirect())).open(req,timeout=20 if service=="messenger" else 5) as response:
            raw=response.read(262145)
        need(len(raw)<=262144)
        envelope=json.loads(raw,object_pairs_hook=unique)
        need(set(envelope)=={"claims","signature"})
        claims=envelope["claims"]
        Ed25519PublicKey.from_public_bytes(binary(config["receipt_key"],32,32)).verify(binary(envelope["signature"],64,64),encode(claims))
        need(set(claims)=={"schema","service","key_id","request_sha256","nonce","issued_at","expires_at","result"})
        need(claims["schema"]=="bnb-communication-receipt/v1" and claims["service"]==config["service"] and claims["key_id"]==config["key_id"])
        need(claims["nonce"]==nonce and claims["request_sha256"]==hashlib.sha256(request).hexdigest())
        now=int(time.time())
        need(type(claims["issued_at"]) is int and type(claims["expires_at"]) is int and claims["issued_at"]<=now<claims["expires_at"]<=claims["issued_at"]+60)
        result=claims["result"]
        need(type(result) is dict)
        return result
    except Exception:
        raise HTTPException(503,"CANONICAL_COMMUNICATION_UNAVAILABLE") from None

def messenger(operation,scope,payload,proof):
    try:validate(operation,payload)
    except Exception:raise HTTPException(422,"INVALID_ENCRYPTED_OPERATION") from None
    return exchange("messenger",operation,scope,payload,proof)

def notify(service,scope,event_id,kind,proof):
    # Recipient ownership, consent and template selection remain service-owned.
    if service not in ("notifications","mail") or not token(event_id) or kind not in ("message_available","booking_updated","recovery_updated"):
        raise HTTPException(422,"INVALID_PRIVATE_NOTICE")
    return exchange(service,"notify",scope,{"event_id":event_id,"kind":kind},proof)
