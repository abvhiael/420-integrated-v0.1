"""RM08: signed, strictly coarse informational presence, not legal authority.

The independently approved regional-policy service signs the exact private
tenant/region and public Location mapping. Only the regional enum leaves DOOBr.
A separate DOOBr publisher key signs the public projection, not policy approval.
"""
import base64
import hashlib
import json
import re
import secrets
from datetime import datetime,timezone
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
from .auth import Denied
from .signed_authority import canonical,load_small,parse,require,uid,opaque,b64
from .compliance_policy import ComplianceTrust,scope
from .compliance_transport import ComplianceHTTP,ScopedCredentialFile

REGION="ca-bc-vancouver"
HANDOFF="https://doobr.420integrated.org/coverage"
SCHEMA="doobr-public-presence/v2"
MIN_COHORT=5
TTL=30
def now():return datetime.now(timezone.utc)
def enc(x):return base64.urlsafe_b64encode(x).rstrip(b"=").decode("ascii")
def ident(x):return isinstance(x,str) and re.fullmatch(r"[a-zA-Z0-9_-]{1,128}",x) is not None
def digest(x):return isinstance(x,str) and re.fullmatch(r"[0-9a-f]{64}",x) is not None

REGIONAL_REQUEST_FIELDS=("tenant_id","private_region_id","region_id","location_place_id","operation","challenge")
REGIONAL_FIELDS={"schema","issuer","key_id","audience","environment","domain","jurisdiction","publication_scope","sequence",
                 "revocation_epoch","dependency_digest","review_digest","facts_digest","request_digest","request","outcome",
                 "revoked","public_discovery","location_precision","policy_digest","anonymity_floor","issued_at","expires_at"}

def request_digest(request):
    require(set(request)==set(REGIONAL_REQUEST_FIELDS) and all(isinstance(request[k],str) and request[k].isascii() for k in REGIONAL_REQUEST_FIELDS))
    # Go's regional request struct order is the wire digest contract.
    raw=json.dumps({k:request[k] for k in REGIONAL_REQUEST_FIELDS},separators=(",",":"),ensure_ascii=True).encode("ascii")
    return hashlib.sha256(raw).hexdigest()

class RegionalApproval:
    def __init__(self,trust,transport,issuer,*,environment,domain,jurisdiction,publication_scope,minimum_sequence,minimum_epoch,clock=now):
        require(all(scope(x) for x in (issuer,environment,domain,jurisdiction,publication_scope)) and
                type(minimum_sequence) is int and 0<minimum_sequence<=2**63-1 and
                type(minimum_epoch) is int and 0<minimum_epoch<=2**63-1)
        self.trust,self.transport,self.issuer,self.clock=trust,transport,issuer,clock
        self.environment,self.domain,self.jurisdiction,self.publication_scope=environment,domain,jurisdiction,publication_scope
        self.minimum_sequence,self.minimum_epoch=minimum_sequence,minimum_epoch
    def current(self,*,tenant,region,place,at):
        request={"tenant_id":tenant,"private_region_id":region,"region_id":REGION,
                 "location_place_id":place,"operation":"public-regional-presence-v2","challenge":secrets.token_hex(32)}
        return self.verify(self.transport.request(request),request,at)
    def verify(self,response,request,at):
        require(set(response)=={"payload","signature"})
        raw=b64(response["payload"]);sig=b64(response["signature"])
        require(len(raw)<=4096 and len(sig)==64)
        p=parse(raw);end=self.clock()
        require(isinstance(p,dict) and set(p)==REGIONAL_FIELDS and
                p["schema"]=="420compliance-doobr-regional-approval/v2" and p["issuer"]==self.issuer and ident(p["key_id"]) and
                p["audience"]=="doobr-regional" and p["environment"]==self.environment and p["domain"]==self.domain and
                p["jurisdiction"]==self.jurisdiction and p["publication_scope"]==self.publication_scope and
                type(p["sequence"]) is int and self.minimum_sequence<=p["sequence"]<=2**63-1 and
                type(p["revocation_epoch"]) is int and self.minimum_epoch<=p["revocation_epoch"]<=2**63-1 and
                all(digest(p[k]) for k in ("dependency_digest","review_digest","facts_digest","request_digest","policy_digest")) and
                canonical(p["request"])==canonical(request) and p["request_digest"]==request_digest(request) and
                p["outcome"]=="ALLOW" and p["revoked"] is False and p["public_discovery"] is True and
                p["location_precision"]=="APPROXIMATE_AREA" and
                type(p["anonymity_floor"]) is int and MIN_COHORT<=p["anonymity_floor"]<=1000 and
                type(p["issued_at"]) is int and type(p["expires_at"]) is int and
                p["issued_at"]<=end.timestamp()<p["expires_at"] and 0<p["expires_at"]-p["issued_at"]<=15 and
                end>=at and end.timestamp()-at.timestamp()<=5)
        key,retire=self.trust.key(p["issuer"],p["key_id"],end)
        require(p["expires_at"]<=retire)
        key.verify(sig,raw)
        require(self.clock().timestamp()<p["expires_at"])
        return p

class Publisher:
    def __init__(self,*,connect,tenant,private_region,place,approval,signer,clock=now):
        self.connect,self.tenant,self.region,self.place=connect,uid(tenant),uid(private_region),place
        require(ident(place) and type(approval) is RegionalApproval and isinstance(signer,Ed25519PrivateKey))
        self.approval,self.signer,self.clock=approval,signer,clock
        raw=signer.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        self.key_id=hashlib.sha256(raw).hexdigest()
    def read(self,region):
        try:
            require(region==REGION,"unapproved public region")
            at=self.clock()
            approval=self.approval.current(tenant=self.tenant,region=self.region,place=self.place,at=at)
            with self.connect() as db,db.transaction(),db.cursor() as c:
                c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.tenant,))
                c.execute("""SELECT r.country_code,r.province_code,r.municipality_ref,l.suspended,l.compliance_mode
                     FROM doobr_private.service_regions r JOIN doobr_private.lifecycle_control l USING(tenant_id)
                     WHERE r.tenant_id=%s AND r.region_id=%s""",(self.tenant,self.region))
                row=c.fetchone()
                require(row==("CA","BC","Vancouver",False,"VERIFIED"),"unapproved or suspended region")
                # No identity, address, geometry, exact location, order or
                # capacity value leaves the query. Only positive eligible
                # supply contributes; below the floor we publish UNKNOWN.
                c.execute("""SELECT count(*),min(least(p.expires_at,p.updated_at+interval '90 seconds',
                                      p.eligibility_verified_at+interval '90 seconds'))
                     FROM doobr_private.courier_region_presence p JOIN doobr_private.actors a ON a.tenant_id=p.tenant_id AND a.actor_id=p.courier_id
                     WHERE p.tenant_id=%s AND p.region_id=%s AND a.kind='COURIER' AND a.state='ACTIVE'
                     AND p.capacity>0 AND p.expires_at>%s AND p.updated_at<=%s AND p.eligibility_verified_at<=%s
                     AND p.updated_at>%s-interval '90 seconds' AND p.eligibility_verified_at>%s-interval '90 seconds'""",
                     (self.tenant,self.region,at,at,at,at,at))
                count,expiry=c.fetchone()
            # A second independent challenge after the database read prevents
            # stale or changed publication authority from reaching public output.
            second=self.approval.current(tenant=self.tenant,region=self.region,place=self.place,at=self.clock())
            comparable=REGIONAL_FIELDS-{"request","request_digest","facts_digest","issued_at","expires_at"}
            require(all(approval[k]==second[k] for k in comparable),"regional publication changed during projection")
            end=self.clock();issued=int(end.timestamp())
            require(end>=at and end.timestamp()<min(approval["expires_at"],second["expires_at"]) and end.timestamp()-at.timestamp()<=5)
            approval=dict(approval,expires_at=min(approval["expires_at"],second["expires_at"]))
            # Round down to a common 30-second expiry boundary. Never extend
            # beyond any contributing eligibility or signed approval expiry.
            expires=min(approval["expires_at"],(issued//TTL+1)*TTL)
            state="UNKNOWN"
            if count>=approval["anonymity_floor"] and expiry and expiry>end:
                expires=min(expires,int(expiry.timestamp()))
                if expires>issued:state="AVAILABLE"
            require(expires>issued,"projection expired")
            body=dict(schema=SCHEMA,region_id=REGION,location_place_id=self.place,
                      state=state,issued_at=issued,expires_at=expires,key_id=self.key_id,
                      policy_digest=approval["policy_digest"],handoff_url=HANDOFF,
                      legal_eligibility="UNVERIFIED",checkout_enabled=False,booking_enabled=False)
            raw=canonical(body)
            return {"payload":enc(raw),"signature":enc(self.signer.sign(raw))}
        except Denied:raise
        except Exception as exc:raise Denied("current regional projection unavailable") from exc

def configured_publisher(path,connect,tenant):
    cfg=parse(load_small(path,65536))
    require(set(cfg)=={"schema","tenant_id","private_region_id","location_place_id","issuer","keys","policy_endpoint","approved_origin","credential_file","publisher_seed_file","environment","domain","jurisdiction","publication_scope","minimum_sequence","minimum_epoch"}
            and cfg["schema"]=="doobr-public-discovery-configuration/v3" and cfg["tenant_id"]==tenant)
    credentials=ScopedCredentialFile(cfg["credential_file"],cfg["approved_origin"],"doobr-regional")
    keys=ComplianceTrust(**cfg["keys"])
    approval=RegionalApproval(keys,
        ComplianceHTTP(cfg["policy_endpoint"],approved_origin=cfg["approved_origin"],audience="doobr-regional",credentials=credentials),
        cfg["issuer"],**{k:cfg[k] for k in ("environment","domain","jurisdiction","publication_scope","minimum_sequence","minimum_epoch")})
    path=Path(cfg["publisher_seed_file"])
    require(path.is_file() and path.stat().st_mode&0o077==0,"publisher seed must be private")
    seed=load_small(path,32);require(len(seed)==32)
    return Publisher(connect=connect,tenant=tenant,private_region=cfg["private_region_id"],
        place=cfg["location_place_id"],approval=approval,signer=Ed25519PrivateKey.from_private_bytes(seed))
