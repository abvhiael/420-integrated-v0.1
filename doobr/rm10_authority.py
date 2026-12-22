"""RM10 independently signed private case authority. No external effect execution."""
import hashlib
import re
import secrets
from datetime import datetime,timezone
from pathlib import Path
from .auth import Denied
from .private_authority import DurableCaseAuthority
from .signed_authority import KeyInventory,SignedClaims,SignedStatus,canonical,parse,load_small,require,uid
from .canonical_identity_clients import HTTPSJSON,RPC

KINDS={"case-safety-review","case-compliance-review","case-execution","arbitration-binding","private-ingress"}
def now():return datetime.now(timezone.utc)
def digest(value):return hashlib.sha256(canonical(value)).hexdigest()
def valid_hex(v,n):
    require(isinstance(v,str) and re.fullmatch(r"0x[0-9a-f]{"+str(n*2)+"}",v) is not None and int(v,16)>0)
    return v

class Evidence:
    def __init__(self,claims,status,transport):
        self.claims,self.status,self.transport=claims,status,transport
    def get(self,kind,binding):
        require(kind in KINDS)
        request={"kind":kind,"binding":binding,"challenge":secrets.token_hex(32)}
        try:
            reply=self.transport.request(request)
            require(set(reply)=={"signed_evidence"})
            token=reply["signed_evidence"]
            at=now()
            proof=self.claims.verify(token,kind,at)
            require(set(proof)=={"iss","aud","sub","jti","purpose","iat","nbf","exp","request","active","revoked","result"}
                and proof["request"]==request and proof["active"] is True and proof["revoked"] is False
                and proof["exp"]-proof["iat"]<=60 and at.timestamp()-proof["iat"]<=30)
            require(self.status.current(issuer=proof["iss"],kind=kind,reference=proof["jti"],at=now()) is True)
            require(proof["exp"]>now().timestamp())
            return proof["result"],(proof["iss"],proof["jti"],hashlib.sha256(token.encode("ascii")).hexdigest())
        except Denied:raise
        except Exception as exc:raise Denied("independent case evidence unavailable") from exc

class SignedIngress:
    def __init__(self,tenant,evidence,origin):
        self.tenant,self.evidence,self.origin=uid(tenant),evidence,origin
        require(re.fullmatch(r"https://[A-Za-z0-9.-]+(?::[0-9]+)?",origin) is not None)
    def authenticate(self,environ):
        token=environ.get("HTTP_AUTHORIZATION","")
        csrf=environ.get("HTTP_X_CSRF_TOKEN","")
        require(token.startswith("Bearer ") and 1<=len(token[7:])<=4096 and
                environ.get("HTTP_ORIGIN")==self.origin and isinstance(csrf,str) and 16<=len(csrf)<=4096)
        binding={"tenant_id":self.tenant,"method":environ["REQUEST_METHOD"],"path":environ["PATH_INFO"],
                 "origin":self.origin,"csrf_digest":hashlib.sha256(csrf.encode()).hexdigest(),
                 "token_digest":hashlib.sha256(token[7:].encode()).hexdigest(),
                 "body_digest":environ.get("doobr.private_body_digest",digest(None))}
        result,_=self.evidence.get("private-ingress",binding)
        require(result=={"origin_ok":True,"csrf_ok":True,"mfa_ok":True}
                and all(v is True for v in result.values()))
        return dict(tenant_id=self.tenant,bearer_token=token[7:],**result)

class CaseAuthority(DurableCaseAuthority):
    def __init__(self,evidence):self.evidence=evidence
    def record(self,c,*,kind,operation,tenant,case,event,actor,binding):
        result,proof=self.evidence.get(kind,binding)
        expected={"decision":"APPROVED","requester_current":True,"reviewer_current":True} if operation=="REVIEW" else {
            "decision":"COMPLETED","requester_current":True,"reviewer_current":True,"financial_authority":False}
        require(result==expected and all(type(result[k]) is type(v) for k,v in expected.items()))
        c.execute("""INSERT INTO doobr_private.case_authority_receipts
            (tenant_id,case_id,event_id,operation,issuer,proof_id,proof_digest,actor_id,binding_digest,recorded_at)
            VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",(tenant,case,event,operation,*proof,actor,digest(binding),now()))
    def review(self,c,*,tenant,case,event,actor,purpose,requester,evidence,store):
        def current_requester():
            require(any(g.role=="OPERATOR" and g.resource=="incident:"+case and not g.revoked and g.expires_at>now()
                        for g in store.grants(tenant,requester)),"requester grant revoked")
        current_requester()
        c.execute("SELECT proposal_ref,expires_at FROM doobr_private.console_cases WHERE tenant_id=%s AND case_id=%s",(tenant,case))
        proposal,expiry=c.fetchone()
        binding=dict(tenant_id=tenant,case_id=case,event_id=event,purpose=purpose,requester_id=requester,reviewer_id=actor,
                     proposal_digest=digest(proposal),evidence_digest=digest(evidence),revision=1,expires_at=int(expiry.timestamp()))
        self.record(c,kind="case-compliance-review" if purpose=="COMPLIANCE_REVIEW" else "case-safety-review",
                    operation="REVIEW",tenant=tenant,case=case,event=event,actor=actor,binding=binding)
        current_requester()
        require(now()<expiry)
    def executed(self,c,*,tenant,case,event,actor,purpose,evidence,store):
        c.execute("""SELECT requester_id,approver_id,proposal_ref,expires_at FROM doobr_private.console_cases
                    WHERE tenant_id=%s AND case_id=%s""",(tenant,case))
        requester,reviewer,proposal,expiry=c.fetchone()
        require(str(requester)==actor and reviewer is not None and requester!=reviewer,"independent original requester required")
        role="COMPLIANCE" if purpose=="COMPLIANCE_REVIEW" else "SAFETY"
        def current_grants():
            require(any(g.role==role and g.resource=="incident:"+case and not g.revoked and g.expires_at>now()
                        for g in store.grants(tenant,str(reviewer))),"reviewer grant revoked")
        current_grants()
        c.execute("""SELECT proof_digest FROM doobr_private.case_authority_receipts WHERE tenant_id=%s AND case_id=%s
                   AND operation='REVIEW' AND actor_id=%s""",(tenant,case,str(reviewer)))
        review=c.fetchone()
        require(review is not None,"independent review proof missing")
        binding=dict(tenant_id=tenant,case_id=case,event_id=event,purpose=purpose,requester_id=actor,reviewer_id=str(reviewer),
                     proposal_digest=digest(proposal),evidence_digest=digest(evidence),revision=2,
                     expires_at=int(expiry.timestamp()),review_proof_digest=review[0])
        self.record(c,kind="case-execution",operation="EXECUTED",tenant=tenant,case=case,event=event,actor=actor,binding=binding)
        current_grants()
        require(now()<expiry)

def configured(path,tenant):
    from .rm10_arbitration import ArbitrationChain
    file=Path(path)
    require(file.is_file() and not file.is_symlink() and file.stat().st_mode&0o077==0)
    cfg=parse(load_small(file,65536))
    require(set(cfg)=={"schema","tenant_id","issuers","keys","evidence","status","chain","origin"} and
            cfg["schema"]=="doobr-rm10-configuration/v1" and cfg["tenant_id"]==tenant)
    issuers=cfg["issuers"];require(set(issuers)==KINDS|{"status:"+k for k in KINDS})
    require(len({issuers[k] for k in KINDS})==len(KINDS) and all(issuers["status:"+k]==issuers[k] for k in KINDS))
    def transport(v):
        require(set(v)=={"endpoint","credential_file"})
        f=Path(v["credential_file"]);require(f.is_file() and not f.is_symlink() and f.stat().st_mode&0o077==0)
        secret=load_small(f,4096).decode("ascii").strip();require(re.fullmatch(r"[!-~]{32,4096}",secret) is not None)
        return HTTPSJSON(v["endpoint"],authorization="Bearer "+secret,limit=32768)
    keys=KeyInventory(**cfg["keys"],issuers=issuers)
    claims=SignedClaims(keys,max_lifetime=60);evidence=Evidence(claims,SignedStatus(claims,transport(cfg["status"]).request),transport(cfg["evidence"]))
    chain=dict(cfg["chain"]);rpc=RPC(HTTPSJSON(chain.pop("rpc_endpoint")))
    return CaseAuthority(evidence),evidence,ArbitrationChain(rpc,**chain),SignedIngress(tenant,evidence,cfg["origin"])
