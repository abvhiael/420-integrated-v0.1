"""RM08: real restricted PostgreSQL, signature validation and public HTTP boundary."""
import hashlib
import io
import json
import os
import tempfile
import time
import unittest
from datetime import datetime,timezone,timedelta
from pathlib import Path
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from doobr.auth import Denied
from doobr.compliance_policy import ComplianceTrust
from doobr.public_discovery import Publisher,RegionalApproval,REGION,HANDOFF,enc,request_digest
from doobr.runtime import Config,Dependencies,make_app
from doobr.signed_authority import canonical,b64
from doobr.storage.persistence import connect_checked,provision,migrate,runtime_connector
from psycopg.conninfo import make_conninfo
from doobr.storage.tests import test_rm05_lifecycle as rm05

def rawpub(k):return k.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
class Authority:
    def __init__(self,at):
        self.at=at;self.mode="ok";self.last=None;self.calls=0
        self.tmp=tempfile.TemporaryDirectory();self.path=Path(self.tmp.name)
        self.root=Ed25519PrivateKey.generate();self.key=Ed25519PrivateKey.generate()
        root=rawpub(self.root);(self.path/"root").write_bytes(root)
        self.trust=ComplianceTrust(envelope=self.path/"keys",pin=self.path/"pin",
            root_public=self.path/"root",root_sha256=hashlib.sha256(root).hexdigest())
        self.write()
    def write(self,revoked=False):
        n=int(self.at.timestamp())
        m=dict(schema="doobr-compliance-keyset/v1",revision=2 if revoked else 1,issued_at=n-60,expires_at=n+3600,
            keys=[dict(issuer="420Compliance",key_id="regional-key",public_key=enc(rawpub(self.key)),
                       not_before=n-120,not_after=n+7200,revoked=revoked)])
        raw=canonical(m)
        (self.path/"keys").write_bytes(canonical(dict(manifest=m,signature=enc(self.root.sign(raw)))))
        (self.path/"pin").write_bytes(canonical(dict(revision=m["revision"],sha256=hashlib.sha256(raw).hexdigest())))
    def request(self,r):
        self.calls+=1
        if self.mode=="outage":raise TimeoutError("fixture outage")
        if self.mode=="replay" and self.last:return self.last
        n=int(self.at.timestamp())
        p=dict(schema="420compliance-doobr-regional-approval/v2",issuer="420Compliance",key_id="regional-key",
            audience="doobr-regional",environment="test",domain="delivery",jurisdiction="BC",publication_scope="test-bc",sequence=7,revocation_epoch=3,
            dependency_digest="b"*64,review_digest="c"*64,facts_digest="d"*64,request_digest=request_digest(r),
            request=dict(r),outcome="ALLOW",revoked=False,public_discovery=True,location_precision="APPROXIMATE_AREA",
            policy_digest="a"*64,anonymity_floor=5,issued_at=n,expires_at=n+15)
        if self.mode=="scope":p["request"]["location_place_id"]="wrong"
        if self.mode=="tenant":p["request"]["tenant_id"]=rm05.uid()
        if self.mode=="expired":p["issued_at"],p["expires_at"]=n-30,n
        if self.mode=="future":p["issued_at"],p["expires_at"]=n+1,n+15
        if self.mode=="threshold":p["anonymity_floor"]=4
        if self.mode=="exact":p["location_precision"]="EXACT_PUBLIC_PLACE"
        if self.mode=="denied":p["outcome"]="DENY"
        if self.mode=="revoked":p["revoked"]=True
        if self.mode=="old-schema":p["schema"]="420compliance-doobr-regional-approval/v1"
        if self.mode=="wrong-audience":p["audience"]="doobr"
        if self.mode=="wrong-environment":p["environment"]="production"
        if self.mode=="wrong-scope":p["publication_scope"]="other"
        if self.mode=="rollback":p["sequence"]=6
        if self.mode=="epoch":p["revocation_epoch"]=2
        if self.mode=="wrong-binding":p["request_digest"]="f"*64
        if self.mode=="changed" and self.calls%2==0:p["dependency_digest"]="f"*64
        if self.mode=="private":p["address"]="private address"
        if self.mode=="unsigned":return {"outcome":"ALLOW"}
        raw=canonical(p);k=Ed25519PrivateKey.generate() if self.mode=="forged" else self.key
        self.last=dict(payload=enc(raw),signature=enc(k.sign(raw)))
        return self.last

class Database(rm05.RM05):
    @classmethod
    def setUpClass(cls):
        # Separate least-privilege fixture login when RM06 and RM08 run together.
        cls.name="doobr_rm05";cls.dsn=os.environ["RM05_ADMIN_DSN"]
        with connect_checked(cls.dsn,cls.name) as db:
            provision(db)
            with db.cursor() as c:
                c.execute("CREATE ROLE doobr_ci_rm08 LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("GRANT doobr_runtime TO doobr_ci_rm08")
            migrate(db)
        cls.connect=staticmethod(runtime_connector(make_conninfo(cls.dsn,user="doobr_ci_rm08"),cls.name))
    def setUp(self):
        super().setUp()
        self.at=datetime.fromtimestamp((int(time.time())//30)*30+5,timezone.utc)
        self.authority=Authority(self.at);self.addCleanup(self.authority.tmp.cleanup)
        self.signer=Ed25519PrivateKey.generate()
        self.approval=RegionalApproval(self.authority.trust,self.authority,"420Compliance",environment="test",domain="delivery",jurisdiction="BC",publication_scope="test-bc",minimum_sequence=7,minimum_epoch=3,clock=lambda:self.at)
        self.publisher=Publisher(connect=self.connect,tenant=self.t,private_region=self.r,place="public-vancouver-area",
            approval=self.approval,signer=self.signer,clock=lambda:self.at)
        self.couriers=[rm05.uid() for _ in range(5)]
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.service_regions SET municipality_ref='Vancouver' WHERE tenant_id=%s AND region_id=%s",(self.t,self.r))
            c.execute("UPDATE doobr_private.lifecycle_control SET compliance_mode='VERIFIED' WHERE tenant_id=%s",(self.t,))
            c.execute("UPDATE doobr_private.courier_region_presence SET capacity=0 WHERE tenant_id=%s",(self.t,))
            for a in self.couriers:
                c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,'COURIER','ACTIVE')",(self.t,a,"private-"+a))
                c.execute("""INSERT INTO doobr_private.courier_region_presence
                    (tenant_id,courier_id,region_id,capacity,eligibility_verified_at,updated_at,expires_at)
                    VALUES(%s,%s,%s,1,%s,%s,%s)""",(self.t,a,self.r,self.at-timedelta(seconds=5),self.at-timedelta(seconds=5),self.at+timedelta(seconds=20)))
    def decode(self,e=None):
        if e is None:e=self.publisher.read(REGION)
        raw=b64(e["payload"])
        self.signer.public_key().verify(b64(e["signature"]),raw)
        return json.loads(raw)
    def test_12_signed_coarse_projection_and_real_expiry(self):
        p=self.decode()
        self.assertEqual(p["state"],"AVAILABLE")
        self.assertEqual(set(p),{"schema","region_id","location_place_id","state","issued_at","expires_at","key_id",
            "policy_digest","handoff_url","legal_eligibility","checkout_enabled","booking_enabled"})
        self.assertEqual(p["handoff_url"],HANDOFF)
        self.assertFalse(p["checkout_enabled"]);self.assertFalse(p["booking_enabled"])
        self.assertEqual(p["legal_eligibility"],"UNVERIFIED")
        self.assertLessEqual(p["expires_at"],int(self.at.timestamp())+15)
        for private in [self.t,self.r,*self.couriers,*self.actors.values()]:
            self.assertNotIn(private,json.dumps(p))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.courier_region_presence SET expires_at=%s WHERE tenant_id=%s AND courier_id=%s",(self.at+timedelta(seconds=2),self.t,self.couriers[0]))
        self.assertEqual(self.decode()["expires_at"],int(self.at.timestamp())+2)
        self.at+=timedelta(seconds=3);self.authority.at=self.at
        self.assertEqual(self.decode()["state"],"UNKNOWN")
    def test_13_small_cohort_revoked_actor_and_stale_eligibility(self):
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.actors SET state='REVOKED' WHERE tenant_id=%s AND actor_id=%s",(self.t,self.couriers[0]))
        self.assertEqual(self.decode()["state"],"UNKNOWN")
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.actors SET state='ACTIVE' WHERE tenant_id=%s AND actor_id=%s",(self.t,self.couriers[0]))
            c.execute("UPDATE doobr_private.courier_region_presence SET eligibility_verified_at=%s WHERE tenant_id=%s AND courier_id=%s",(self.at-timedelta(seconds=91),self.t,self.couriers[0]))
        self.assertEqual(self.decode()["state"],"UNKNOWN")
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.courier_region_presence SET eligibility_verified_at=%s WHERE tenant_id=%s AND courier_id=%s",(self.at,self.t,self.couriers[0]))
            c.execute("UPDATE doobr_private.lifecycle_control SET suspended=true WHERE tenant_id=%s",(self.t,))
        with self.assertRaises(Denied):self.publisher.read(REGION)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.lifecycle_control SET suspended=false,compliance_mode='SYNTHETIC' WHERE tenant_id=%s",(self.t,))
        with self.assertRaises(Denied):self.publisher.read(REGION)
    def test_14_independent_signed_policy_denials(self):
        for mode in ("outage","scope","tenant","expired","future","threshold","exact","denied","revoked","private","unsigned","forged","replay","old-schema","wrong-audience","wrong-environment","wrong-scope","rollback","epoch","wrong-binding","changed"):
            self.authority.mode="ok";self.publisher.read(REGION)
            self.authority.mode=mode
            with self.subTest(mode=mode),self.assertRaises(Denied):self.publisher.read(REGION)
        self.authority.mode="ok";self.authority.write(True)
        with self.assertRaises(Denied):self.publisher.read(REGION)
    def test_15_actual_wsgi_boundary_and_cross_language_vector(self):
        deps=Dependencies(self.connect,self.issuer,lambda **_:True,session_store=self.store,discovery_publisher=self.publisher)
        app=make_app(Config(self.t,"api"),deps,clock=lambda:self.at)
        path="/v2/public/regions/"+REGION+"/presence"
        def call(p=path,method="GET",query=""):
            hdr=[]
            body=b"".join(app({"PATH_INFO":p,"REQUEST_METHOD":method,"QUERY_STRING":query,
                "wsgi.input":io.BytesIO(b""),"HTTP_X_TENANT_ID":rm05.uid()},lambda s,h:hdr.append((s,h))))
            self.assertEqual(dict(hdr[0][1])["Cache-Control"],"no-store")
            return int(hdr[0][0].split()[0]),json.loads(body)
        code,env=call();self.assertEqual(code,200);p=self.decode(env);self.assertEqual(p["state"],"AVAILABLE")
        if os.environ.get("RM08_VECTOR"):
            Path(os.environ["RM08_VECTOR"]).write_text(json.dumps(dict(envelope=env,public_key=enc(rawpub(self.signer)),at=p["issued_at"],place=p["location_place_id"])))
        self.assertEqual(call(method="POST")[0],405)
        self.assertEqual(call(query="latitude=49")[0],400)
        self.assertEqual(call("/v2/public/regions/unknown/presence")[0],503)
        self.assertEqual(call("/v1/public/regions/vancouver/presence")[1]["status"],"UNKNOWN")
        self.authority.mode="outage";self.assertEqual(call()[0],503)
        deps.discovery_publisher=None;self.assertEqual(call()[0],503)
