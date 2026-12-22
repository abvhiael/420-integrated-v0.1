"""RM13 native transport: independently authenticated private ingress plus
P-256 proof bound to the canonical Identity device key. No local issuance.
"""
import base64
import hashlib
import re
import secrets
from datetime import datetime,timezone
from pathlib import Path
from uuid import UUID
from cryptography.hazmat.primitives import hashes,serialization
from cryptography.hazmat.primitives.asymmetric import ec,ed25519
from .auth import Denied,authenticate_session
from .signed_authority import require,canonical,parse,load_small,b64,uid
from .canonical_identity_clients import HTTPSJSON
from .mobile_replay_api import ReplayRequest,handle_replay
from .mobile_offline import MAX_ITEMS

PATH="/private/v1/mobile/native"
def sha(value):return hashlib.sha256(value).hexdigest()
def header(env,name,limit):
    v=env.get(name)
    require(isinstance(v,str) and 1<=len(v)<=limit and re.fullmatch(r"[!-~]+",v) is not None)
    return v
def message(token,csrf,digest,stamp,nonce):
    return ("doobr-native/v1\nPOST\n"+PATH+"\n"+sha(token.encode("ascii"))+"\n"+
            sha(csrf.encode("ascii"))+"\n"+digest+"\n"+stamp+"\n"+nonce).encode("ascii")

def proof(*,env,token,tenant,device,issuer,store,at):
    """Canonical Identity checks signature/expiry/revocation and persisted binding.
    Native proof additionally demonstrates possession of the exact enrolled SPKI.
    The ingress independently checks origin/CSRF/device, including freshness.
    """
    try:
        stamp=header(env,"HTTP_X_DOOBR_TIME",16)
        nonce=header(env,"HTTP_X_DOOBR_NONCE",36)
        require(str(UUID(nonce))==nonce and UUID(nonce).version==4)
        require(re.fullmatch(r"[0-9]{1,12}",stamp) is not None and abs(at.timestamp()-int(stamp))<=30)
        csrf=header(env,"HTTP_X_CSRF_TOKEN",4096);require(len(csrf)>=16)
        spki=base64.b64decode(header(env,"HTTP_X_DOOBR_KEY",256),validate=True)
        sig=base64.b64decode(header(env,"HTTP_X_DOOBR_SIGNATURE",256),validate=True)
        key=serialization.load_der_public_key(spki)
        require(isinstance(key,ec.EllipticCurvePublicKey) and isinstance(key.curve,ec.SECP256R1))
        require(key.public_bytes(serialization.Encoding.DER,serialization.PublicFormat.SubjectPublicKeyInfo)==spki)
        principal=issuer.verify(token,at)
        require(principal.tenant_id==tenant and principal.device_id==device and principal.device_key_digest==hashlib.sha256(spki).digest())
        session,expiry=authenticate_session(issuer=issuer,store=store,signed_token=token,tenant_id=tenant,now=at)
        key.verify(sig,message(token,csrf,env["doobr.raw_body_digest"],stamp,nonce),ec.ECDSA(hashes.SHA256()))
        return session,expiry,nonce
    except Denied:raise
    except Exception:raise Denied("native device proof denied") from None

class MobileNotifications:
    """Independent 420Notifications registration adapter.
    Provider owns device attestation, consent, idempotent device registration
    and revocation. Only signed, current, request-bound acknowledgements count.
    """
    def __init__(self,*,transport,key_file,key_sha256):
        self.transport,self.key_file,self.key_sha256=transport,key_file,key_sha256
        self.key()
    def key(self):
        data=load_small(self.key_file,32)
        require(len(data)==32 and sha(data)==self.key_sha256)
        return ed25519.Ed25519PublicKey.from_public_bytes(data)
    def change(self,*,tenant,device,actor,operation,platform,provider_token,session_digest,request_id,at):
        binding=dict(schema="doobr-native-notification/v1",tenant_id=tenant,device_id=device,actor_id=actor,
                     operation=operation,platform=platform,provider_token=provider_token,
                     session_digest=session_digest,request_id=request_id)
        nonce=secrets.token_hex(32)
        reply=self.transport.request({"binding":binding,"challenge":nonce})
        require(set(reply)=={"payload","signature"})
        raw,sig=b64(reply["payload"]),b64(reply["signature"])
        self.key().verify(sig,raw)
        p=parse(raw)
        require(set(p)=={"schema","challenge","binding_digest","status","attestation_current","consent_current","issued_at","expires_at"})
        current=datetime.now(timezone.utc).timestamp()
        require(p["schema"]=="doobr-native-notification-receipt/v1" and p["challenge"]==nonce and
                p["binding_digest"]==sha(canonical(binding)) and p["attestation_current"] is True and
                type(p["issued_at"]) is int and type(p["expires_at"]) is int and p["issued_at"]<=current<p["expires_at"]<=p["issued_at"]+60)
        expected="REGISTERED" if operation=="REGISTER_NOTIFICATION" else "UNREGISTERED"
        require(p["status"]==expected and (operation!="REGISTER_NOTIFICATION" or p["consent_current"] is True))
        return expected

def configured_mobile_notifications(path,tenant):
    p=Path(path);require(p.is_file() and not p.is_symlink() and p.stat().st_mode&0o077==0)
    c=parse(load_small(p,16384))
    require(set(c)=={"schema","tenant_id","endpoint","credential_file","key_file","key_sha256"} and
            c["schema"]=="doobr-native-notification-configuration/v1" and c["tenant_id"]==tenant)
    secret=Path(c["credential_file"]);require(secret.is_file() and not secret.is_symlink() and secret.stat().st_mode&0o077==0)
    token=load_small(secret,4096).decode("ascii").strip()
    require(re.fullmatch(r"[!-~]{32,4096}",token) is not None)
    return MobileNotifications(transport=HTTPSJSON(c["endpoint"],authorization="Bearer "+token,limit=16384),
                               key_file=c["key_file"],key_sha256=c["key_sha256"])

def handle_native(*,data,env,token,tenant,claims,issuer,store,identity,ledger,notifications,at,nonce_ledger):
    device=uid(claims["device_id"])
    session,expiry,nonce=proof(env=env,token=token,tenant=tenant,device=device,issuer=issuer,store=store,at=at)
    require(identity.verify_replay(token=token,tenant_id=tenant,device_id=device,at=at) is True)
    nonce_ledger.consume(tenant=tenant,device=device,nonce=nonce,stamp=int(env["HTTP_X_DOOBR_TIME"]))
    op=data.get("operation")
    if op=="REPLAY":
        require(set(data)=={"operation","commands"} and isinstance(data["commands"],list) and len(data["commands"])<=MAX_ITEMS)
        commands=[]
        for item in data["commands"]:
            require(isinstance(item,dict) and set(item)=={"command_id","kind","opaque_ref","created_at"})
            require(isinstance(item["created_at"],str))
            try:stamp=datetime.fromisoformat(item["created_at"])
            except (TypeError,ValueError):raise Denied("invalid command time") from None
            commands.append(dict(item,created_at=stamp))
        result=handle_replay(request=ReplayRequest("POST","/private/v1/mobile/replay",token,tenant,device,commands,True,True,True),
                             identity=identity,ledger=ledger,at=at)
        return dict(result,expires_at=expiry.isoformat(),regulated_operations_enabled=False)
    require(op in {"REGISTER_NOTIFICATION","UNREGISTER_NOTIFICATION"} and set(data)=={"operation","platform","provider_token","request_id"})
    platform=data["platform"];require(platform in {"android","ios"})
    pt=data["provider_token"];require(isinstance(pt,str) and (re.fullmatch(r"[0-9a-f]{64,512}",pt) is not None if platform=="ios" else re.fullmatch(r"[A-Za-z0-9_:\\-]{16,4096}",pt) is not None))
    request_id=uid(data["request_id"]);require(type(notifications) is MobileNotifications,"notification authority unavailable")
    status=notifications.change(tenant=tenant,device=device,actor=session.actor_id,operation=op,platform=platform,
          provider_token=pt,session_digest=sha(token.encode("ascii")),request_id=request_id,at=at)
    require(identity.verify_replay(token=token,tenant_id=tenant,device_id=device,at=datetime.now(timezone.utc)) is True)
    return {"status":status,"regulated_operations_enabled":False}
