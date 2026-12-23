"""Actual signature, canonical wire and PostgreSQL transaction qualification.

Synthetic independently signed fixture evidence only; no actual commercial order.
"""
import base64
import hashlib
import json
import os
import tempfile
import time
import unittest
from datetime import datetime,timezone,timedelta
from pathlib import Path
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from psycopg import errors
from doobr.auth import Denied
from doobr.compliance_policy import ComplianceTrust,ComplianceGate,bind_connector,ZERO
from doobr.signed_authority import canonical
from doobr.admission import admit_prepaid_order
from doobr.retailer import RetailerClaim,PrepaidProof
from doobr.dispatch import match_couriers,release_assignment
from doobr.tracking import permission_change,record_location
from doobr.returns import transition_return
from doobr.navigation import navigate
from doobr.storage.crypto import encrypt_field
from doobr.rm11_privacy import KMS
from doobr.storage.persistence import connect_checked
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests.financial_fixture import Fixture as FinancialFixture

def enc(b):return base64.urlsafe_b64encode(b).rstrip(b"=").decode()
def rawpub(k):return k.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
def now():return datetime.now(timezone.utc)
def uid():return rm05.uid()

class Keys:
    def __init__(self,public=None,stamp=None):
        self.tmp=tempfile.TemporaryDirectory()
        self.path=Path(self.tmp.name)
        self.root=Ed25519PrivateKey.generate()
        self.signer=Ed25519PrivateKey.generate()
        self.pub=public or rawpub(self.signer)
        self.stamp=stamp or int(time.time())
        root=rawpub(self.root);(self.path/"root").write_bytes(root)
        self.trust=ComplianceTrust(envelope=self.path/"keys",pin=self.path/"pin",
            root_public=self.path/"root",root_sha256=hashlib.sha256(root).hexdigest())
        self.write()
    def write(self,revoked=False,revision=1,pin=True):
        n=self.stamp
        m={"schema":"doobr-compliance-keyset/v1","revision":revision,"issued_at":n-60,"expires_at":n+3600,
           "keys":[{"issuer":"420Compliance","key_id":"receipt-key","public_key":enc(self.pub),
                    "not_before":n-120,"not_after":n+7200,"revoked":revoked}]}
        raw=canonical(m)
        (self.path/"keys").write_bytes(canonical({"manifest":m,"signature":enc(self.root.sign(raw))}))
        if pin:(self.path/"pin").write_bytes(canonical({"revision":revision,"sha256":hashlib.sha256(raw).hexdigest()}))
    def close(self):self.tmp.cleanup()

class Remote:
    def __init__(self,keys):
        self.keys=keys;self.mode="ok";self.requests=[];self.seq=7;self.epoch=3
        self.policy="a"*64;self.dependency="b"*64;self.last=None
    def request(self,r):
        self.requests.append(dict(r))
        if self.mode=="outage":raise TimeoutError("synthetic outage")
        if self.mode=="replay" and self.last:return self.last
        n=int(time.time())
        p={"schema":"420compliance-doobr-decision/v1","issuer":"420Compliance","key_id":"receipt-key",
           "audience":"doobr","environment":"test","domain":"delivery","jurisdiction":"BC",
           "publication_scope":"test-bc","request":dict(r),"outcome":"ALLOW","policy_digest":self.policy,
           "review_digest":"c"*64,"dependency_digest":self.dependency,"facts_digest":"d"*64,"request_digest":"e"*64,
           "sequence":self.seq,"revocation_epoch":self.epoch,"issued_at":n,"expires_at":n+12,
           "sale_halted":r["stage"]=="RECOVERY"}
        if self.mode=="denied":p["outcome"]="DENY"
        if self.mode=="expired":p["issued_at"],p["expires_at"]=n-20,n-5
        if self.mode=="future":p["issued_at"],p["expires_at"]=n+10,n+20
        if self.mode=="scope":p["request"]["actor_id"]=uid()
        if self.mode=="mid-change" and len(self.requests)%2==0:p["policy_digest"]="f"*64
        if self.mode=="wrong-audience":p["audience"]="420Travel"
        if self.mode=="unsigned":return {"outcome":"ALLOW"}
        raw=canonical(p)
        sig=(Ed25519PrivateKey.generate() if self.mode=="forged" else self.keys.signer).sign(raw)
        result={"payload":enc(raw),"signature":enc(sig)}
        self.last=result
        return result

def gate(keys,remote,entry="API",clock=now):
    return ComplianceGate(trust=keys.trust,transport=remote,issuer="420Compliance",environment="test",
        domain="delivery",jurisdiction="BC",publication_scope="test-bc",entry=entry,
        minimum_sequence=7,minimum_epoch=3,clock=clock)

class Crypto(unittest.TestCase):
    def setUp(self):
        self.keys=Keys();self.addCleanup(self.keys.close);self.remote=Remote(self.keys);self.gate=gate(self.keys,self.remote)
        self.r=dict(tenant_id=uid(),order_id=uid(),actor_id=uid(),municipality="Vancouver",region_id=uid(),
             stage="ACCEPT",action="APPROVE_ELIGIBILITY",entry="API",state="ELIGIBILITY_PENDING",
             expected_revision=2,idempotency_key=uid(),context_digest="a"*64,prior_receipt_digest=ZERO)
    def test_fresh_signed_decision_and_challenge(self):
        self.assertEqual(self.gate.decide(self.r)[0]["sequence"],7)
        self.assertEqual(len(self.remote.requests),2)
        self.assertNotEqual(self.remote.requests[0]["challenge"],self.remote.requests[1]["challenge"])
    def test_denial_matrix(self):
        for mode in ("outage","denied","expired","future","scope","mid-change","wrong-audience","unsigned","forged","replay"):
            self.remote.mode=mode;self.remote.last=None;self.remote.requests=[]
            with self.subTest(mode=mode),self.assertRaises(Denied):self.gate.decide(self.r)
    def test_current_key_revocation_and_manifest_pin(self):
        self.keys.write(revoked=True,revision=2)
        with self.assertRaises(Denied):self.gate.decide(self.r)
        self.keys.write(revoked=False,revision=3,pin=False)
        with self.assertRaises(Denied):self.gate.decide(self.r)
        self.keys.write(revoked=False,revision=3)
        self.assertEqual(self.gate.decide(self.r)[0]["outcome"],"ALLOW")
    def test_go_signed_wire_vector(self):
        vector=json.loads(Path(os.environ["RM06_GO_VECTOR"]).read_text())
        pub=base64.urlsafe_b64decode(vector["public_key"]+"="*((-len(vector["public_key"]))%4))
        keys=Keys(pub,vector["issued_at"]);self.addCleanup(keys.close)
        at=datetime.fromtimestamp(vector["issued_at"],timezone.utc)
        verifier=gate(keys,None,clock=lambda:at)
        p,_,_=verifier.verify(vector["envelope"],vector["request"],at)
        self.assertEqual(p["request"],vector["request"])
        bad=dict(vector["request"],action="PICKUP")
        with self.assertRaises(Denied):verifier.verify(vector["envelope"],bad,at)

class Licence:
    def verify_current(self,claim,at):return True
class Paid:
    def verify_prepaid(self,*,seller_ref,order_ref,at):
        return PrepaidProof(seller_ref,order_ref,"synthetic-"+order_ref,100,"CAD",True,False,at)

class FixtureKMSWire:
    """Synthetic scoped key authority; the real KMS validates bindings and encrypts."""
    def request(self,request):
        assert set(request)=={"schema","scope","version","challenge"}
        assert request["schema"]=="doobr-kms-key/v1" and len(request["challenge"])==64
        version=request["version"] or "r06-fixture-v1"
        key=hashlib.sha256(canonical([request["scope"],version,"CI-ONLY"])).digest()
        return dict(request=dict(request),version=version,key=base64.b64encode(key).decode(),active=True,revoked=False)

class RM06(rm05.RM05):
    """Inherit six affected RM05 tests; verified-mode cases below add real receipts."""
    def verified(self,entry="API"):
        self.keys=Keys();self.addCleanup(self.keys.close)
        self.remote=Remote(self.keys);self.gate=gate(self.keys,self.remote,entry)
        self.raw_connect=self.connect
        self.connect=bind_connector(self.connect,self.gate)
        self.finance=FinancialFixture();self.addCleanup(self.finance.close)
        self.connect.financial_authority=self.finance.authority
        self.connect.privacy_keys=KMS(FixtureKMSWire())
        self.mode("VERIFIED")
    def mode(self,value,suspended=False):
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.lifecycle_control SET compliance_mode=%s,suspended=%s WHERE tenant_id=%s",(value,suspended,self.t))
    def admit(self,o):
        t=now();actor=self.actors["RETAILER"]
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("""INSERT INTO doobr_private.retailer_authorizations
                (tenant_id,authorization_id,retailer_id,legal_seller_ref,licence_ref,municipality_ref,
                 retail_site_ref,issuer_ref,evidence_digest,valid_from,valid_until)
                VALUES(%s,%s,%s,'seller','licence','synthetic','shop','issuer',%s,now()-interval '1 day',now()+interval '1 day')
                ON CONFLICT DO NOTHING""",(self.t,uid(),actor,b"a"*32))
        claim=RetailerClaim(self.t,actor,"seller","licence","synthetic","shop","sha256:proof","issuer",
            t-timedelta(hours=1),t+timedelta(hours=1),False)
        s=self.store.resolve("subject","RETAILER",self.t)
        return admit_prepaid_order(connect=self.connect,session=s,tenant_id=self.t,order_id=o,
            retailer_id=actor,region_id=self.r,municipality_ref="synthetic",claim=claim,
            retailer_order_ref="synthetic-"+o,amount_minor=100,currency="CAD",proof_digest=b"p"*32,
            licence_digest=b"a"*32,licensing=Licence(),order_authority=self.finance)
    def ready(self):
        o=self.order()
        self.admit(o)
        self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2)
        self.command(o,"READY_PICKUP","RETAILER",3)
        return o
    def verified_assigned(self):
        o=self.ready();f=self.make_offer(o,rev=4);self.accept(o,f);return o
    def transit(self):
        o=self.verified_assigned();self.pickup(o,rev=6);self.command(o,"START_TRANSIT","COURIER",7)
        self.command(o,"START_HANDOFF","COURIER",8);return o
    def test_07_verified_full_lifecycle_and_exact_receipts(self):
        self.verified()
        o=self.ready()
        self.gate.entry="OPERATOR"
        self.assertEqual(match_couriers(**self.common(o,"OPERATOR"),eligibility=self.good),((self.actors["COURIER"],1),))
        f=self.make_offer(o,rev=4)
        self.gate.entry="ALTERNATE_ENDPOINT"
        self.accept(o,f)
        self.gate.entry="API"
        p=uid()
        permission_change(**self.common(o,"COURIER"),permission_id=p,grant=True,authority=self.good,expires_at=now()+timedelta(minutes=5))
        self.assertEqual(record_location(**self.common(o,"COURIER"),permission_id=p,sequence=1,observed_at=now(),
            latitude=1,longitude=1,encrypt=rm05.encrypt,geofence=self.good)["sequence"],1)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("""INSERT INTO doobr_private.private_delivery_data(tenant_id,order_id,address_ciphertext,address_key_version,retention_until)
              VALUES(%s,%s,%s,'test-key',now()+interval '1 hour')""",(self.t,o,encrypt_field(key=bytes(range(32)),
                  tenant_id=self.t,order_id=o,purpose="address",plaintext=b"synthetic address")))
        class Route:
            def plan(self,**kw):return {"authorized":True,"route_ref":"opaque-test","expires_at":now()+timedelta(minutes=1)}
        self.assertTrue(navigate(**self.common(o,"COURIER"),location_permission_id=p,route_authority=Route())["authorized"])
        self.pickup(o,rev=6);self.command(o,"START_TRANSIT","COURIER",7);self.command(o,"START_HANDOFF","COURIER",8)
        self.pickup(o,rev=9,action="DELIVER");self.command(o,"CLOSE","OPERATOR",10)
        self.assertEqual(self.state(o),("CLOSED",11))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("""SELECT stage,entry FROM doobr_private.compliance_receipts WHERE order_id=%s
              AND action IN ('APPROVE_ELIGIBILITY','PICKUP','START_TRANSIT','DELIVER') ORDER BY expected_revision""",(o,))
            self.assertEqual([r[0] for r in c.fetchall()],["ACCEPT","PICKUP","DISPATCH","HANDOVER"])
            c.execute("SELECT count(*),count(DISTINCT receipt_digest) FROM doobr_private.compliance_receipts WHERE order_id=%s",(o,))
            self.assertEqual(c.fetchone(),(14,14))
    def test_08_boolean_authority_cannot_bypass_and_suspension(self):
        o=self.order();self.mode("VERIFIED")
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
        self.verified()
        for mode in ("outage","denied","forged","scope","mid-change","expired"):
            self.remote.mode=mode;self.remote.requests=[]
            with self.subTest(mode=mode),self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
            self.assertEqual(self.count("compliance_receipts",o),0)
            self.assertEqual(self.state(o),("DRAFT",1))
        self.remote.mode="ok";self.mode("VERIFIED",True)
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
        self.mode("VERIFIED")
        with self.assertRaises(errors.RaiseException):
            with self.connect() as db,db.cursor() as c:
                c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
                c.execute("UPDATE doobr_private.delivery_orders SET state='CANCELLED',revision=2 WHERE order_id=%s",(o,))
        self.mode("SYNTHETIC")
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1)
        self.mode("VERIFIED")
        self.command(o,"CANCEL","CONSUMER",1)
        self.assertEqual(self.count("compliance_receipts",o),1)
    def test_09_publication_conflict_and_rollback_across_orders(self):
        self.verified()
        a,b,c=[self.order() for _ in range(3)]
        self.command(a,"CANCEL","CONSUMER",1)
        self.remote.policy="f"*64
        with self.assertRaises(Denied):self.command(b,"CANCEL","CONSUMER",1)
        self.remote.seq=8;self.remote.epoch=4
        self.command(b,"CANCEL","CONSUMER",1)
        self.remote.seq=7;self.remote.epoch=3;self.remote.policy="a"*64
        with self.assertRaises(Denied):self.command(c,"CANCEL","CONSUMER",1)
        self.assertEqual(self.state(c),("DRAFT",1))
    def test_10_recovery_separate_authority_never_resumes_sale(self):
        self.verified("OPERATOR")
        o=self.transit();deadline=now()+timedelta(hours=1)
        def ret(action,role,rev):
            return transition_return(**self.common(o,role),command_id=uid(),event_id=uid(),action=action,
                expected_revision=rev,reason="NO_SHOW",policy_ref="synthetic",deadline_at=deadline,proof_ref="synthetic",
                authority=self.good,encrypt=rm05.encrypt)
        self.remote.seq=8;self.remote.epoch=4;self.remote.policy="f"*64
        self.remote.mode="denied"
        with self.assertRaises(Denied):ret("FAIL_DELIVERY","COURIER",9)
        self.remote.mode="ok";ret("FAIL_DELIVERY","COURIER",9)
        ret("REQUIRE_RETURN","OPERATOR",10);ret("RETURN","COURIER",11);ret("RECONCILE","OPERATOR",12)
        self.assertEqual(self.state(o),("RECONCILED",13))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT count(*) FROM doobr_private.compliance_receipts WHERE order_id=%s AND stage='RECOVERY' AND sale_halted",(o,))
            self.assertEqual(c.fetchone(),(4,))
    def test_11_stage_skip_and_dispatch_denial(self):
        self.verified()
        o=self.order("RETAILER_READY")
        with self.assertRaises(Denied):self.make_offer(o)
        o=self.ready()
        f=self.make_offer(o,rev=4)
        self.remote.mode="outage"
        with self.assertRaises(Denied):self.accept(o,f)
        self.assertEqual(self.state(o),("OFFERED",5))
        self.assertEqual(self.count("dispatch_assignments",o),0)
        self.remote.mode="ok";self.accept(o,f)
        self.remote.mode="denied"
        with self.assertRaises(Denied):release_assignment(**self.common(o,"OPERATOR"),eligibility=self.good,reason="synthetic")
        self.assertEqual(self.state(o),("ASSIGNED",6))
        self.assertEqual(self.count("compliance_receipts",o),5)

if __name__=="__main__":unittest.main()
