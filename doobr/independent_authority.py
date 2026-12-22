"""Server-side consumers of independent, signed and revocation-checked approvals.

These adapters never issue authority, turn Verify into a licence, or enable
public regulated operations. Deployments must independently provision each
owner's endpoint, key inventory, status authority and credentials.
"""
from dataclasses import asdict
from datetime import datetime, timezone
from pathlib import Path
import re
import secrets
from .auth import Denied
from .canonical_identity_clients import HTTPSJSON, date
from .retailer import RetailerClaim, PrepaidProof
from .signed_authority import KeyInventory,SignedClaims,SignedStatus,canonical,load_small,parse,require,uid,opaque

KINDS=frozenset(("retailer-licensing","retailer-prepaid","order-transition","courier-eligibility","custody-evidence","return-approval"))
APPROVE_FIELDS={
    "order-transition": ({"tenant_id","order_id","actor_id","action","state","evidence_ref"},),
    "courier-eligibility": ({"tenant_id","order_id","courier_id","actor_id","region_id"},
                           {"tenant_id","order_id","courier_id","region_id"},
                           {"tenant_id","order_id","courier_id","actor_id","reason"}),
    "custody-evidence": ({"tenant_id","order_id","courier_id","action","package_seal_ref","issuer_evidence_ref","recipient_id_ref","recipient_name_ref","signature_ref"},),
    "return-approval": ({"tenant_id","order_id","actor_id","action","reason","policy_ref","deadline_at","proof_ref"},),
}
def now():return datetime.now(timezone.utc)
def scalar(x):
    if isinstance(x,datetime):
        require(x.tzinfo is not None);return x.astimezone(timezone.utc).isoformat()
    if x is None or type(x) is bool:return x
    require(isinstance(x,str) and 1<=len(x)<=1024 and all(ord(c)>=32 for c in x))
    return x
class IndependentDecision:
    def __init__(self,kind,claims,status,transport):
        require(kind in KINDS)
        self.kind,self.claims,self.status,self.transport=kind,claims,status,transport
    def decide(self,binding,at):
        try:
            instant=now()
            require(isinstance(at,datetime) and at.tzinfo is not None and 0<=(instant-at).total_seconds()<=30)
            require(isinstance(binding,dict) and len(binding)<=20)
            normalized={k:scalar(v) for k,v in binding.items()}
            require(len(canonical(normalized))<=16384)
            for field in ("tenant_id","order_id","retailer_id","actor_id","courier_id","region_id"):
                if field in normalized:uid(normalized[field])
            request=dict(schema="doobr-independent-approval/v1",kind=self.kind,binding=normalized,
                         observed_at=scalar(at),challenge=secrets.token_hex(32))
            reply=self.transport.request(request)
            require(set(reply)=={"signed_evidence"})
            n=now();proof=self.claims.verify(reply["signed_evidence"],self.kind,n)
            require(set(proof)=={"iss","aud","sub","jti","purpose","iat","nbf","exp","request","active","revoked","result"}
                    and proof["request"]==request and proof["active"] is True and proof["revoked"] is False
                    and proof["exp"]-proof["iat"]<=60 and 0<=n.timestamp()-proof["iat"]<=30)
            require(self.status.current(issuer=proof["iss"],kind=self.kind,reference=proof["jti"],at=now()) is True)
            require(now().timestamp()<proof["exp"])
            require(isinstance(proof["result"],dict))
            return proof["result"]
        except Denied:raise
        except Exception as exc:raise Denied("independent authority unavailable") from exc
    def approve(self,*,at,**binding):
        require(self.kind in APPROVE_FIELDS and any(set(binding)==fields for fields in APPROVE_FIELDS[self.kind]))
        result=self.decide(binding,at)
        require(result=={"approved":True} and result["approved"] is True)
        return True
    def verify_current(self,claim,at):
        require(self.kind=="retailer-licensing" and type(claim) is RetailerClaim and claim.revoked is False)
        result=self.decide(asdict(claim),at)
        require(result=={"approved":True} and result["approved"] is True)
        return True
    def verify_prepaid(self,*,seller_ref,order_ref,at):
        require(self.kind=="retailer-prepaid")
        result=self.decide(dict(seller_ref=seller_ref,order_ref=order_ref),at)
        require(set(result)=={"seller_ref","retailer_order_ref","payment_ref","amount_minor","currency","settled","reversed","verified_at"}
                and result["seller_ref"]==seller_ref and result["retailer_order_ref"]==order_ref
                and result["settled"] is True and result["reversed"] is False
                and type(result["amount_minor"]) is int and 0<result["amount_minor"]<=2**63-1
                and result["currency"] in ("CAD","USD","420"))
        require(re.fullmatch(r"0x[0-9a-f]{64}",result["payment_ref"]) is not None and int(result["payment_ref"],16)>0)
        observed=date(result["verified_at"]);require(0<=(at-observed).total_seconds()<=30)
        return PrepaidProof(seller_ref,order_ref,result["payment_ref"],result["amount_minor"],result["currency"],True,False,observed)

def configured_independent_authorities(path):
    """Read an owner-approved separate manifest; no implicit/default providers."""
    p=Path(path);require(p.is_file() and not p.is_symlink() and p.stat().st_mode&0o077==0)
    cfg=parse(load_small(p,65536))
    require(set(cfg)=={"schema","issuers","keys","status","endpoints"} and cfg["schema"]=="doobr-independent-authorities/v1")
    issuers=cfg["issuers"]
    require(set(issuers)==KINDS|{"status:"+k for k in KINDS}
            and len({issuers[k] for k in KINDS})==len(KINDS)
            and all(issuers["status:"+k]==issuers[k] for k in KINDS)
            and set(cfg["endpoints"])==KINDS)
    def transport(v):
        require(set(v)=={"endpoint","credential_file"})
        f=Path(v["credential_file"]);require(f.is_file() and not f.is_symlink() and f.stat().st_mode&0o077==0)
        secret=load_small(f,4096).decode("ascii").strip()
        require(re.fullmatch(r"[!-~]{32,4096}",secret) is not None)
        return HTTPSJSON(v["endpoint"],authorization="Bearer "+secret,limit=32768)
    require(set(cfg["keys"])=={"envelope","pin","root_public","root_sha256"})
    claims=SignedClaims(KeyInventory(**cfg["keys"],issuers=issuers),max_lifetime=60)
    status=SignedStatus(claims,transport(cfg["status"]).request)
    return {k:IndependentDecision(k,claims,status,transport(cfg["endpoints"][k])) for k in KINDS}
