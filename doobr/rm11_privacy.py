"""RM11 authenticated private-data lifecycle. No public plaintext or financial action.

All key requests and retention decisions use server-owned TLS transports. No
key, plaintext, token, private evidence reference or raw provider error is logged.
"""
import base64
import hashlib
import re
import secrets
from datetime import datetime,timezone
from pathlib import Path
from uuid import UUID
from .auth import Denied,Permission,authorize
from .signed_authority import SignedClaims,SignedStatus,KeyInventory,require,parse,load_small,canonical
from .canonical_identity_clients import HTTPSJSON
from .storage.crypto import encrypt_record,decrypt_record,scope,key_version

def now():return datetime.now(timezone.utc)
def uid(v):
    require(isinstance(v,str) and str(UUID(v))==v)
    return v
def private_file(path,limit):
    p=Path(path)
    require(p.is_file() and not p.is_symlink() and p.stat().st_mode&0o077==0)
    return load_small(p,limit)
def transport(settings):
    require(set(settings)=={"endpoint","credential_file"})
    secret=private_file(settings["credential_file"],4096).decode("ascii").strip()
    require(re.fullmatch(r"[!-~]{32,4096}",secret) is not None)
    return HTTPSJSON(settings["endpoint"],authorization="Bearer "+secret,limit=32768)

class KMS:
    """Independently approved key service: exact scope and current version, no fallback."""
    def __init__(self,transport):self.transport=transport
    def key(self,binding,version=None):
        try:
            if version is not None:key_version(version)
            request=dict(schema="doobr-kms-key/v1",scope=binding,version=version,challenge=secrets.token_hex(32))
            result=self.transport.request(request)
            require(set(result)=={"request","version","key","active","revoked"}
                    and result["request"]==request and result["active"] is True and result["revoked"] is False)
            v=key_version(result["version"])
            require(version is None or v==version)
            key=base64.b64decode(result["key"],validate=True)
            require(len(key)==32 and any(key))
            return key,v
        except Denied:raise
        except Exception as exc:raise Denied("private key unavailable") from None
    def encrypt(self,*,tenant_id,order_id,purpose,record_ref,plaintext):
        binding=scope(tenant_id,order_id,purpose,record_ref)
        key,v=self.key(binding)
        return encrypt_record(key=key,version=v,**binding,plaintext=plaintext),v
    def decrypt(self,*,tenant_id,order_id,purpose,record_ref,payload,version):
        binding=scope(tenant_id,order_id,purpose,record_ref)
        key,v=self.key(binding,version)
        return decrypt_record(key=key,version=v,**binding,payload=bytes(payload))
    def custody(self,*,tenant_id,order_id,action,proof_ref,evidence_id):
        return self.encrypt(tenant_id=tenant_id,order_id=order_id,purpose="custody",record_ref=evidence_id,plaintext=proof_ref.encode("utf-8"))
    def location(self,*,tenant_id,order_id,sequence,latitude,longitude):
        return self.encrypt(tenant_id=tenant_id,order_id=order_id,purpose="location",record_ref=str(sequence),
                            plaintext=canonical({"latitude":latitude,"longitude":longitude}))
    def returned(self,*,tenant_id,order_id,action,reason,proof_ref,event_id):
        return self.encrypt(tenant_id=tenant_id,order_id=order_id,purpose="return",record_ref=event_id,
                            plaintext=canonical({"reason":reason,"proof_ref":proof_ref}))

class PrivacyAuthority:
    def __init__(self,claims,status,transport):
        self.claims,self.status,self.transport=claims,status,transport
    def approve(self,binding):
        try:
            request={"kind":"privacy-decision","binding":binding,"challenge":secrets.token_hex(32)}
            reply=self.transport.request(request)
            require(set(reply)=={"signed_evidence"})
            token=reply["signed_evidence"]
            at=now()
            p=self.claims.verify(token,"privacy-decision",at)
            require(set(p)=={"iss","aud","sub","jti","purpose","iat","nbf","exp","request","active","revoked","result"}
                and p["request"]==request and p["active"] is True and p["revoked"] is False
                and p["exp"]-p["iat"]<=60 and at.timestamp()-p["iat"]<=30)
            result=p["result"]
            require(set(result)=={"decision","legal_hold","retention_verified"} and result["decision"]=="ALLOW"
                and type(result["legal_hold"]) is bool and result["retention_verified"] is True)
            if binding["action"]=="ERASE":
                require(result["legal_hold"] is False)
            require(self.status.current(issuer=p["iss"],kind="privacy-decision",reference=p["jti"],at=now()) is True
                    and now().timestamp()<p["exp"])
            return p["iss"],p["jti"],hashlib.sha256(token.encode("ascii")).hexdigest()
        except Denied:raise
        except Exception:raise Denied("independent privacy authority unavailable") from None

# Only static SQL identifiers from this inventory are used.
KINDS={
 "DELIVERY":("private_delivery_data","order_id",(("address_ciphertext","address_key_version","address"),
       ("recipient_ciphertext","recipient_key_version","recipient"),("location_ciphertext","location_key_version","location"))),
 "CUSTODY":("custody_evidence","evidence_id",(("evidence_ciphertext","key_version","custody"),)),
 "LOCATION":("location_samples","sequence",(("ciphertext","key_version","location"),)),
 "RETURN":("return_events","event_id",(("proof_ciphertext","key_version","return"),))}
TERMINAL={"CLOSED","CANCELLED","EXPIRED","RECONCILED"}

class PrivacyService:
    def __init__(self,*,connect,issuer,store,kms,authority,tenant):
        self.connect,self.issuer,self.store,self.kms,self.authority,self.tenant=connect,issuer,store,kms,authority,uid(tenant)
    def apply(self,*,token,order_id,kind,record_ref,operation_id,action):
        try:
            order,op=uid(order_id),uid(operation_id)
            require(kind in KINDS and action in {"READ","ROTATE","ERASE"})
            if kind=="LOCATION":
                require(isinstance(record_ref,str) and re.fullmatch(r"[1-9][0-9]{0,18}",record_ref) and int(record_ref)<2**63)
                pk=int(record_ref)
            else:pk=uid(record_ref)
            if kind=="DELIVERY":require(record_ref==order)
            table,idcol,fields=KINDS[kind]
            def authorized():
                # Canonical Identity and BoundSessionStore check device binding,
                # token/device revocation and exact order-scoped operator grant.
                return authorize(issuer=self.issuer,store=self.store,signed_token=token,tenant_id=self.tenant,
                    permission=Permission("OPERATOR","MANAGE_PRIVATE_DATA","order:"+order),now=now())
            actor=authorized().actor_id
            with self.connect() as db,db.transaction(),db.cursor() as c:
                c.execute("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
                c.execute("SELECT current_user")
                require(c.fetchone()==("doobr_privacy_writer",),"dedicated privacy role required")
                c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.tenant,))
                c.execute("SET LOCAL bytea_output='hex'")
                c.execute("SELECT state FROM doobr_private.delivery_orders WHERE tenant_id=%s AND order_id=%s",(self.tenant,order))
                order_state=c.fetchone();require(order_state is not None)
                cols=",".join("d."+n for field in fields for n in field[:2])
                where="tenant_id=%s AND order_id=%s AND "+idcol+"=%s"
                args=(self.tenant,order,pk)
                c.execute("SELECT "+cols+",d.retention_until,d.legal_hold,d.erased_at,doobr_private.rm11_payload_digest(to_jsonb(d),%s) FROM doobr_private."+table+" d WHERE "+where+" FOR UPDATE",(kind,*args))
                row=c.fetchone()
                require(row is not None and row[-2] is None,"private record absent or erased")
                expiry,hold,_,before=row[-4:]
                c.execute("SELECT legal_hold FROM doobr_private.private_delivery_data WHERE tenant_id=%s AND order_id=%s",(self.tenant,order))
                whole=c.fetchone();held=hold or bool(whole and whole[0])
                at=now()
                if action=="ERASE":
                    require(not held and expiry<=at and (kind=="LOCATION" or order_state[0] in TERMINAL),"retention, legal hold or active order blocks erasure")
                if action=="READ":require(at<expiry,"private retention window expired")
                binding=dict(tenant_id=self.tenant,order_id=order,kind=kind,record_ref=record_ref,
                    operation_id=op,action=action,actor_id=actor,payload_digest=before,
                    retention_until=expiry.isoformat(),legal_hold=held,order_state=order_state[0])
                receipt=self.authority.approve(binding)
                output={}
                if action=="ERASE":
                    updates=[None]*(len(fields)*2)
                else:
                    updates=[]
                    for i,(cipher,ver,purpose) in enumerate(fields):
                        payload,version=row[i*2:i*2+2]
                        if payload is None:
                            updates.extend([None,None]);continue
                        b=dict(tenant_id=self.tenant,order_id=order,purpose=purpose,record_ref=record_ref)
                        plain=self.kms.decrypt(**b,payload=payload,version=version)
                        if action=="READ":output[purpose]=plain
                        else:updates.extend(self.kms.encrypt(**b,plaintext=plain))
                require(authorized().actor_id==actor,"privacy authority changed")
                if action!="READ":
                    assignments=",".join(n+"=%s" for f in fields for n in f[:2])
                    c.execute("UPDATE doobr_private."+table+" SET "+assignments+",erased_at=%s WHERE "+where,
                              (*updates,now() if action=="ERASE" else None,*args))
                    require(c.rowcount==1)
                c.execute("SELECT doobr_private.rm11_payload_digest(to_jsonb(d),%s) FROM doobr_private."+table+" d WHERE "+where,(kind,*args))
                after=c.fetchone()[0]
                c.execute("""INSERT INTO doobr_private.privacy_actions(tenant_id,operation_id,order_id,object_kind,object_ref,action,
                  actor_id,issuer,proof_id,proof_digest,before_digest,after_digest,recorded_at)
                  VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
                  (self.tenant,op,order,kind,record_ref,action,actor,*receipt,before,after,now()))
            return output if action=="READ" else {"status":"ERASED" if action=="ERASE" else "ROTATED"}
        except Denied:raise
        except Exception:raise Denied("private data operation unavailable") from None

def configured_kms(path):
    cfg=parse(private_file(path,65536))
    require(set(cfg)=={"schema","kms"} and cfg["schema"]=="doobr-kms/v1")
    return KMS(transport(cfg["kms"]))

def configured_service(config):
    import os
    from .canonical_composition import load_composition
    from .session_lifecycle import BoundSessionStore
    from .storage.persistence import runtime_connector
    cfg=parse(private_file(os.environ["DOOBR_PRIVACY_CONFIGURATION"],65536))
    require(set(cfg)=={"schema","tenant_id","issuers","keys","evidence","status"} and cfg["schema"]=="doobr-privacy/v1"
            and cfg["tenant_id"]==config.tenant_id)
    issuers=cfg["issuers"];require(set(issuers)=={"privacy-decision","status:privacy-decision"} and
            issuers["privacy-decision"]==issuers["status:privacy-decision"])
    keys=KeyInventory(**cfg["keys"],issuers=issuers)
    claims=SignedClaims(keys,max_lifetime=60)
    authority=PrivacyAuthority(claims,SignedStatus(claims,transport(cfg["status"]).request),transport(cfg["evidence"]))
    comp=load_composition(config)
    db=os.environ["DOOBR_DATABASE_NAME"]
    store=BoundSessionStore(runtime_connector(os.environ["DOOBR_DATABASE_URL"],db),comp.wallet)
    return PrivacyService(connect=runtime_connector(os.environ["DOOBR_PRIVACY_WRITER_DATABASE_URL"],db,privacy_writer=True),
        issuer=comp.identity,store=store,kms=configured_kms(os.environ["DOOBR_KMS_CONFIGURATION"]),authority=authority,tenant=config.tenant_id)

def main():
    import sys
    from .runtime import Config
    try:
        body=parse(sys.stdin.buffer.read(32769))
        require(set(body)=={"token","order_id","kind","record_ref","operation_id","action"} and body["action"] in {"ROTATE","ERASE"})
        configured_service(Config.from_env(__import__("os").environ)).apply(**body)
        print("DOOBr privacy operation completed")
    except Exception:raise SystemExit("DOOBr privacy operation denied") from None
if __name__=="__main__":main()

def verify_privacy_receipts(*,connect,tenant,expected_head=None):
    """Verify per-record ciphertext continuity and current payload against append-only receipts."""
    try:
        with connect() as db,db.transaction(),db.cursor() as c:
            c.execute("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY")
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(uid(tenant),))
            c.execute("SET LOCAL bytea_output='hex'")
            c.execute("""SELECT order_id,object_kind,object_ref,action,before_digest,after_digest,
                     operation_id,actor_id,issuer,proof_id,proof_digest,recorded_at
              FROM doobr_private.privacy_actions WHERE tenant_id=%s ORDER BY recorded_at,operation_id""",(tenant,))
            rows=c.fetchall();heads={};erased=set();chain=bytes(32)
            for order,kind,ref,action,before,after,op,actor,issuer,proof_id,proof_digest,recorded in rows:
                chain=hashlib.sha256(chain+canonical([tenant,str(order),kind,ref,action,before,after,
                    str(op),str(actor),issuer,proof_id,proof_digest,recorded.astimezone(timezone.utc).isoformat()])).digest()
                k=(str(order),kind,ref)
                require(k not in erased and (k not in heads or heads[k]==before))
                require((before==after)==(action=="READ"))
                heads[k]=after
                if action=="ERASE":erased.add(k)
            for (order,kind,ref),digest in heads.items():
                table,col,_=KINDS[kind]
                c.execute("SELECT doobr_private.rm11_payload_digest(to_jsonb(d),%s),d.erased_at FROM doobr_private."+table+
                          " d WHERE tenant_id=%s AND order_id=%s AND "+col+"=%s",(kind,tenant,order,int(ref) if kind=="LOCATION" else ref))
                actual=c.fetchone()
                require(actual and actual[0]==digest and (actual[1] is not None)==((order,kind,ref) in erased))
            if expected_head is not None:
                require(chain.hex()==expected_head,"independently pinned privacy checkpoint mismatch")
            return {"entries":len(rows),"records":len(heads),"erased":len(erased),"head_digest":chain.hex()}
    except Denied:raise
    except Exception:raise Denied("private receipt integrity unavailable") from None
