"""PuffBuddies consumer of the signed, independently approved Messenger owner.

No private message storage or wallet signing authority lives in PuffBuddies.
"""
import base64
import hashlib
import hmac
import json
import re
import secrets
import ssl
import time
from http.client import HTTPSConnection
from urllib.parse import urlsplit
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from puffbuddies.integrations.native_transport import strict_object,ProviderOrigin
from puffbuddies.api.hardening import DependencyUnavailable

DEVICE=frozenset(("register","rotate","revoke","devices"))
PAIR=frozenset(("request","accept","close","keys","send","inbox","history","ack"))
PROFILE=re.compile(r"pb-[0-9a-f]{48}")
CONTEXT=re.compile(r"[0-9a-f]{64}")
PATH="/v1/puffbuddies/communication"
SOURCE="/private/puffbuddies/messenger-source"

def encode(v):
    return json.dumps(v,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()

def require(ok):
    if not ok:raise ValueError("invalid Messenger binding")

def binary(v,n):
    require(isinstance(v,str) and len(v)<=n*2)
    b=base64.b64decode(v,validate=True);require(len(b)==n)
    return b

class MessengerBridge:
    def __init__(self,config,ingress,source_key,context_key,chain_id,clock=time.time):
        require(isinstance(config,dict) and set(config)=={"origin","manifest_sha256","key_id","receipt_key","device_proof_key","targets"})
        ProviderOrigin(config["origin"])
        require(re.fullmatch(r"[0-9a-f]{64}",config["manifest_sha256"]) and re.fullmatch(r"[A-Za-z0-9_-]{1,128}",config["key_id"]))
        self.config=config;self.chain_id=chain_id;self.clock=clock
        self.ingress=binary(ingress,32);self.context_key=binary(context_key,32)
        require(self.ingress!=self.context_key and isinstance(source_key,str) and re.fullmatch(r"[!-~]{32,256}",source_key))
        self.source_key=source_key
        self.receipt=Ed25519PublicKey.from_public_bytes(binary(config["receipt_key"],32))
        from cryptography.hazmat.primitives.asymmetric import ec
        ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256R1(),binary(config["device_proof_key"],65))
        require(isinstance(config["targets"],dict) and set(config["targets"])=={"endpoints","conversations","envelopes","receipts"})
        require(len(set(config["targets"].values()))==4 and all(re.fullmatch(r"0x[0-9a-f]{40}",x) and int(x,16) for x in config["targets"].values()))

    def scope(self,a,b,epoch):
        require(PROFILE.fullmatch(a) and PROFILE.fullmatch(b))
        require(type(epoch) is int and epoch>=1)
        context=hmac.digest(self.context_key,encode(["420Messenger/PuffBuddies/v1",sorted((a,b)),epoch]),"sha256").hex()
        return {"actor":a,"peer":b,"context_id":context}

    def public_context(self,scope,epoch):
        return {"scope":scope,"consentEpoch":epoch,"chain_id":self.chain_id,
                "manifest_sha256":self.config["manifest_sha256"],"device_proof_key":self.config["device_proof_key"],"targets":self.config["targets"]}

    def exchange(self,scope,operation,payload,proof):
        try:
            require(operation in DEVICE|PAIR and isinstance(payload,dict) and isinstance(proof,str) and re.fullmatch(r"[A-Za-z0-9+/=]{32,8192}",proof))
            nonce=secrets.token_hex(32)
            req={"schema":"puffbuddies-messenger-request/v1","operation":operation,"scope":scope,"payload":payload,"nonce":nonce,"manifest_sha256":self.config["manifest_sha256"]}
            raw=encode(req);require(len(raw)<=65536)
            response=self._call(raw,proof)
            require(set(response)=={"claims","signature"})
            claims=base64.b64decode(response["claims"],validate=True)
            self.receipt.verify(binary(response["signature"],64),claims)
            c=strict_object(claims);now=int(self.clock())
            require(set(c)=={"schema","service","key_id","request_sha256","nonce","issued_at","expires_at","result"})
            require(c["schema"]=="puffbuddies-messenger-receipt/v1" and c["service"]=="420Messenger" and c["key_id"]==self.config["key_id"] and c["nonce"]==nonce and c["request_sha256"]==hashlib.sha256(raw).hexdigest())
            require(type(c["issued_at"]) is int and type(c["expires_at"]) is int and c["issued_at"]<=now<c["expires_at"]<=c["issued_at"]+30)
            result=c["result"];require(isinstance(result,dict) and result.get("status") in ("accepted","wallet_transaction"))
            if result["status"]=="wallet_transaction":
                require(set(result)=={"status","transaction","executor"})
                tx=result["transaction"]
                allowed={"register":"endpoints","rotate":"endpoints","revoke":"endpoints","request":"conversations","accept":"conversations","close":"conversations","send":"envelopes","ack":"receipts"}
                require(operation in allowed and isinstance(tx,dict) and set(tx)=={"to","data"} and tx["to"]==self.config["targets"][allowed[operation]] and re.fullmatch(r"0x[0-9a-f]{40}",result["executor"]))
            return result
        except Exception:
            raise DependencyUnavailable("canonical Messenger operation unavailable") from None

    def _call(self,raw,proof):
        u=urlsplit(self.config["origin"])
        conn=HTTPSConnection(u.hostname,u.port or 443,timeout=25,context=ssl.create_default_context())
        try:
            conn.request("POST",PATH,body=raw,headers={"Content-Type":"application/json","Authorization":"Bearer "+proof,"X-PuffBuddies-Ingress":hmac.digest(self.ingress,raw+proof.encode(),"sha256").hex(),"Cache-Control":"no-store"})
            r=conn.getresponse()
            require(r.status==200 and r.getheader("Content-Type","").split(";")[0]=="application/json" and r.getheader("Content-Encoding") in (None,"identity"))
            data=r.read(524289);require(len(data)<=524288)
            return strict_object(data)
        finally:conn.close()
