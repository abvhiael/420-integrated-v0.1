"""RM06 signed policy decisions. No policy signing or local ALLOW in DOOBr.

The independent 420Compliance endpoint evaluates current reviewed policy and
evidence. Each transaction obtains two fresh challenge-bound signed decisions.
Existing licensing, custody, geofence, identity, Wallet and payment checks
remain independent; a Compliance receipt never replaces them.
"""
import hashlib
import base64
import re
import secrets
from datetime import datetime,timezone
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from .auth import Denied
from .signed_authority import require,parse,canonical,b64,load_small
from .compliance_transport import ComplianceHTTP,ScopedCredentialFile

ACTIONS={"ADMIT":"PRE_ACCEPT","APPROVE_ELIGIBILITY":"ACCEPT","READY_PICKUP":"PRE_PICKUP",
    "OFFER":"PRE_PICKUP","ASSIGN":"PRE_PICKUP","DECLINE":"PRE_PICKUP","RELEASE":"PRE_PICKUP",
    "MATCH":"PRE_PICKUP","PICKUP":"PICKUP","START_TRANSIT":"DISPATCH","START_HANDOFF":"IN_TRANSIT",
    "DELIVER":"HANDOVER","FAIL_DELIVERY":"RECOVERY","REQUIRE_RETURN":"RECOVERY","RETURN":"RECOVERY",
    "RECONCILE":"RECOVERY","CANCEL":"ADMIN","EXPIRE":"ADMIN","CLOSE":"ADMIN","DISPUTE":"ADMIN",
    "GRANT_LOCATION":"TRACKING","REVOKE_LOCATION":"TRACKING","WRITE_LOCATION":"TRACKING","NAVIGATE":"TRACKING"}
MILESTONES={"APPROVE_ELIGIBILITY":"ACCEPT","PICKUP":"PICKUP","START_TRANSIT":"DISPATCH","DELIVER":"HANDOVER"}
PRIOR={"ACCEPT":None,"PICKUP":"ACCEPT","DISPATCH":"PICKUP","HANDOVER":"DISPATCH"}
FIELDS={"schema","issuer","key_id","audience","environment","domain","jurisdiction","request","outcome",
        "policy_digest","review_digest","publication_scope","sequence","revocation_epoch","dependency_digest",
        "facts_digest","request_digest","issued_at","expires_at","sale_halted"}
ZERO="0"*64
REQUEST_FIELDS={"tenant_id","order_id","actor_id","municipality","region_id","stage","action","entry","state","expected_revision","idempotency_key","context_digest","prior_receipt_digest","challenge"}
def digest(value):return hashlib.sha256(canonical(value)).hexdigest()
def hex64(value):return isinstance(value,str) and re.fullmatch("[0-9a-f]{64}",value) is not None
def scope(value):return isinstance(value,str) and re.fullmatch("[A-Za-z0-9_./-]{1,128}",value) is not None
def now():return datetime.now(timezone.utc)

class ComplianceTrust:
    """Reload a separately root-signed key inventory and current digest pin.
    Neither signing keys nor the approval root are generated in DOOBr.
    """
    def __init__(self,*,envelope,pin,root_public,root_sha256):
        self.envelope,self.pin,self.root_public,self.root_sha256=envelope,pin,root_public,root_sha256
        require(hex64(root_sha256))
    def key(self,issuer,kid,at):
        root=load_small(self.root_public,32)
        require(len(root)==32 and hashlib.sha256(root).hexdigest()==self.root_sha256)
        envelope=parse(load_small(self.envelope,65536))
        require(set(envelope)=={"manifest","signature"})
        m=envelope["manifest"]
        raw=canonical(m)
        Ed25519PublicKey.from_public_bytes(root).verify(b64(envelope["signature"]),raw)
        pin=parse(load_small(self.pin,2048))
        require(set(m)=={"schema","revision","issued_at","expires_at","keys"} and
                m["schema"]=="doobr-compliance-keyset/v1" and type(m["revision"]) is int and m["revision"]>0 and
                set(pin)=={"revision","sha256"} and pin["revision"]==m["revision"] and
                pin["sha256"]==hashlib.sha256(raw).hexdigest())
        n=at.timestamp()
        require(type(m["issued_at"]) is int and type(m["expires_at"]) is int and
                m["issued_at"]<=n<m["expires_at"] and 0<m["expires_at"]-m["issued_at"]<=86400)
        require(isinstance(m["keys"],list) and 1<=len(m["keys"])<=16)
        keys={}
        for k in m["keys"]:
            require(set(k)=={"issuer","key_id","public_key","not_before","not_after","revoked"} and
                    scope(k["issuer"]) and scope(k["key_id"]) and type(k["not_before"]) is int and
                    type(k["not_after"]) is int and k["not_before"]<k["not_after"] and type(k["revoked"]) is bool)
            ident=k["issuer"],k["key_id"]
            require(ident not in keys)
            keys[ident]=k
        k=keys.get((issuer,kid))
        require(k and k["revoked"] is False and k["not_before"]<=n<k["not_after"])
        return Ed25519PublicKey.from_public_bytes(b64(k["public_key"])),k["not_after"]

class ComplianceGate:
    def __init__(self,*,trust,transport,issuer,environment,domain,jurisdiction,publication_scope,entry,
                 minimum_sequence,minimum_epoch,clock=now):
        require(all(scope(v) for v in (issuer,environment,domain,jurisdiction,publication_scope)) and
                entry in ("API","ALTERNATE_ENDPOINT","OPERATOR") and type(minimum_sequence) is int and
                type(minimum_epoch) is int and 0<minimum_sequence<=2**63-1 and 0<minimum_epoch<=2**63-1)
        self.trust,self.transport,self.issuer,self.environment=trust,transport,issuer,environment
        self.domain,self.jurisdiction,self.publication_scope=domain,jurisdiction,publication_scope
        self.entry,self.minimum_sequence,self.minimum_epoch,self.clock=entry,minimum_sequence,minimum_epoch,clock
    def verify(self,envelope,request,at):
        try:
            require(isinstance(request,dict) and set(request)==REQUEST_FIELDS and
                    type(request["expected_revision"]) is int and 0<request["expected_revision"]<=2**63-1 and
                    all(scope(request[k]) for k in REQUEST_FIELDS-{"expected_revision","context_digest","prior_receipt_digest","challenge"}) and
                    all(hex64(request[k]) for k in ("context_digest","prior_receipt_digest","challenge")) and request["challenge"]!=ZERO and
                    ACTIONS.get(request["action"])==request["stage"] and request["entry"]==self.entry)
            require(isinstance(envelope,dict) and set(envelope)=={"payload","signature"})
            raw=b64(envelope["payload"]);signature=b64(envelope["signature"])
            require(len(raw)<=16384 and len(signature)==64)
            p=parse(raw)
            require(isinstance(p,dict) and set(p)==FIELDS and p["schema"]=="420compliance-doobr-decision/v1" and
                    p["issuer"]==self.issuer and scope(p["key_id"]) and p["audience"]=="doobr" and
                    p["environment"]==self.environment and p["domain"]==self.domain and
                    p["jurisdiction"]==self.jurisdiction and p["publication_scope"]==self.publication_scope and
                    canonical(p["request"])==canonical(request) and p["outcome"]=="ALLOW" and
                    p["sale_halted"] is (request["stage"]=="RECOVERY"))
            for field in ("policy_digest","review_digest","dependency_digest","facts_digest","request_digest"):
                require(hex64(p[field]))
            for field,minimum in (("sequence",self.minimum_sequence),("revocation_epoch",self.minimum_epoch)):
                require(type(p[field]) is int and minimum<=p[field]<=2**63-1)
            i,e=p["issued_at"],p["expires_at"]
            require(type(i) is int and type(e) is int and i<=at.timestamp()<e and 0<e-i<=15)
            key,retire=self.trust.key(p["issuer"],p["key_id"],at)
            require(e<=retire)
            key.verify(signature,raw)
            return p,raw,signature
        except Denied:raise
        except Exception as exc:raise Denied("invalid signed Compliance decision") from exc
    def decide(self,request):
        try:
            first=dict(request,challenge=secrets.token_hex(32))
            x=self.verify(self.transport.request(first),first,self.clock())
            second=dict(request,challenge=secrets.token_hex(32))
            y=self.verify(self.transport.request(second),second,self.clock())
            # No cached ALLOW; any policy, evidence, key, scope or epoch change
            # between independent evaluations denies the operation.
            compare=FIELDS-{"request","issued_at","expires_at"}
            require(all(x[0][k]==y[0][k] for k in compare) and self.clock().timestamp()<min(x[0]["expires_at"],y[0]["expires_at"]),
                    "Compliance decision changed during execution")
            # Reload both current key inventories after both independent evaluations.
            self.verify({"payload":base64.urlsafe_b64encode(y[1]).rstrip(b"=").decode(),"signature":base64.urlsafe_b64encode(y[2]).rstrip(b"=").decode()},second,self.clock())
            return y
        except Denied:raise
        except Exception as exc:raise Denied("current Compliance unavailable") from exc

def configured_gate(path,entry):
    settings=parse(load_small(path,65536))
    require(set(settings)=={"schema","endpoint","approved_origin","credential_file","trust","issuer","environment",
            "domain","jurisdiction","publication_scope","minimum_sequence","minimum_epoch"} and
            settings["schema"]=="doobr-compliance-configuration/v2")
    credentials=ScopedCredentialFile(settings["credential_file"],settings["approved_origin"],"doobr")
    transport=ComplianceHTTP(settings["endpoint"],approved_origin=settings["approved_origin"],audience="doobr",credentials=credentials)
    trust=ComplianceTrust(**settings["trust"])
    return ComplianceGate(trust=trust,transport=transport,entry=entry,
        **{k:settings[k] for k in ("issuer","environment","domain","jurisdiction","publication_scope","minimum_sequence","minimum_epoch")})

def bind_connector(connect,gate):
    # The factory owns this binding; request handlers never accept a gate or
    # entry label from client JSON. A missing configured gate remains denial.
    def bound():return connect()
    bound.compliance_gate=gate
    bound.operational_connector=True
    return bound

def require_policy(c,connect,tenant,order,actor,action,operation_id,context,*,mutates_order=True):
    """Call inside the same locked transaction, after other independent checks."""
    try:
        c.execute("""SELECT o.state,o.revision,o.region_id,r.municipality_ref,
                      l.suspended,l.compliance_mode,current_database(),session_user
            FROM doobr_private.delivery_orders o JOIN doobr_private.service_regions r USING(tenant_id,region_id)
            JOIN doobr_private.lifecycle_control l USING(tenant_id)
            WHERE o.tenant_id=%s AND o.order_id=%s""",(tenant,order))
        row=c.fetchone()
        require(row and row[4] is False,"local emergency suspension or unprovisioned policy")
        state,revision,region,municipality,_,mode,dbname,login=row
        if mode=="SYNTHETIC":
            require(not getattr(connect,"operational_connector",False) and
                    re.fullmatch(r"doobr_(?:rm[0-9]+|r02_[0-9]+)",dbname) is not None and
                    re.fullmatch(r"doobr_(?:ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)",login) is not None,
                    "synthetic-only tenant cannot authorize operational use")
            return None
        require(mode=="VERIFIED","Compliance execution not independently enabled")
        gate=getattr(connect,"compliance_gate",None)
        require(type(gate) is ComplianceGate and action in ACTIONS)
        require(all(scope(x) for x in (tenant,order,actor,municipality,str(region),state,operation_id)))
        c.execute("""SELECT receipt_digest,sequence,revocation_epoch,sale_halted FROM doobr_private.compliance_receipts
            WHERE tenant_id=%s AND order_id=%s AND mutates_order ORDER BY expected_revision DESC LIMIT 1""",(tenant,order))
        last=c.fetchone()
        c.execute("""SELECT stage FROM doobr_private.compliance_receipts WHERE tenant_id=%s AND order_id=%s
             AND mutates_order AND action IN ('APPROVE_ELIGIBILITY','PICKUP','START_TRANSIT','DELIVER')
             ORDER BY expected_revision DESC LIMIT 1""",(tenant,order))
        milestone=c.fetchone()
        previous=milestone[0] if milestone else None
        stage=ACTIONS[action]
        if action in MILESTONES:
            require(previous==PRIOR[stage],"canonical stage cannot be skipped")
        if stage=="PRE_PICKUP":require(previous=="ACCEPT")
        if stage=="IN_TRANSIT":require(previous=="DISPATCH")
        if stage=="RECOVERY":require(last and previous=="DISPATCH","recovery requires prior custody/dispatch")
        if last and last[3]:
            require(stage=="RECOVERY","halted sale cannot resume")
        request=dict(tenant_id=tenant,order_id=order,actor_id=actor,municipality=municipality,
                     region_id=str(region),stage=stage,action=action,entry=gate.entry,state=state,
                     expected_revision=revision,idempotency_key=operation_id,context_digest=digest(context),
                     prior_receipt_digest=last[0] if last else ZERO)
        proof,raw,sig=gate.decide(request)
        if last:
            require(proof["sequence"]>=last[1] and proof["revocation_epoch"]>=last[2],"policy rollback")
        # Same sequence must never describe conflicting policy or dependencies,
        # including across unrelated orders of the same tenant.
        c.execute("""SELECT policy_digest,dependency_digest,revocation_epoch FROM doobr_private.compliance_receipts
             WHERE tenant_id=%s AND publication_scope=%s AND sequence=%s LIMIT 1""",
             (tenant,gate.publication_scope,proof["sequence"]))
        previous_policy=c.fetchone()
        if previous_policy:
            require(previous_policy==(proof["policy_digest"],proof["dependency_digest"],proof["revocation_epoch"]),
                    "conflicting current publication")
        # Pay remains independently authoritative. A stale/refunded payment
        # vetoes commercial progression; recovery and cancellation remain separate.
        if action in {"APPROVE_ELIGIBILITY","READY_PICKUP","OFFER","ASSIGN","MATCH","PICKUP","START_TRANSIT","START_HANDOFF","DELIVER"}:
            from .financial_authority import require_current_settlement
            require_current_settlement(c,connect,tenant,order)
        # Pay and transaction-local checks may consume the receipt lifetime.
        current_key,retire=gate.trust.key(proof["issuer"],proof["key_id"],gate.clock())
        require(gate.clock().timestamp()<proof["expires_at"]<=retire,"Compliance receipt expired before persistence")
        current_key.verify(sig,raw)
        receipt=hashlib.sha256(raw+sig).hexdigest()
        c.execute("""INSERT INTO doobr_private.compliance_receipts
             (tenant_id,order_id,actor_id,receipt_digest,operation_id,expected_revision,prior_state,stage,action,entry,
              context_digest,prior_receipt_digest,policy_digest,review_digest,publication_scope,sequence,revocation_epoch,
              dependency_digest,facts_digest,request_digest,issued_at,expires_at,sale_halted,mutates_order,payload,signature)
             VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,to_timestamp(%s),to_timestamp(%s),%s,%s,%s,%s)""",
             (tenant,order,actor,receipt,operation_id,revision,state,stage,action,gate.entry,
              request["context_digest"],request["prior_receipt_digest"],proof["policy_digest"],proof["review_digest"],
              gate.publication_scope,proof["sequence"],proof["revocation_epoch"],proof["dependency_digest"],
              proof["facts_digest"],proof["request_digest"],proof["issued_at"],proof["expires_at"],
              proof["sale_halted"],mutates_order,raw,sig))
        c.execute("SELECT set_config('doobr.rm06_receipt',%s,true)",(receipt,))
        return receipt
    except Denied:raise
    except Exception as exc:raise Denied("Compliance execution denied") from exc
