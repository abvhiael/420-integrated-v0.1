"""RM04: actual RSA/Ed25519 proofs, canonical wire/ABI fixtures and restricted PG.

All data, identities, signer keys and authority responses in this suite are
synthetic. No canonical credential is issued and no regulated action executes.
"""
import base64
import hashlib
import io
import json
import os
import tempfile
import time
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timezone,timedelta
from pathlib import Path
from uuid import uuid4
import psycopg
from psycopg.conninfo import make_conninfo
from cryptography.hazmat.primitives import hashes,serialization
from cryptography.hazmat.primitives.asymmetric import ed25519,padding,rsa
from doobr.auth import Denied,Permission,authorize
from doobr.signed_authority import KeyInventory,SignedClaims,SignedStatus,CanonicalIdentity,CanonicalWallet,canonical
from doobr.canonical_identity_clients import (Account420Client,ChainCredentials,VerifyCodeEvidence,
    CanonicalCredentialVerifier,RPC,abi,hashcode,hexdata)
from doobr.session_lifecycle import BoundSessionStore,SessionLifecycle,MobileIdentity,WalletNonceLedger
from doobr.storage.persistence import connect_checked,provision,migrate,migration_plan,runtime_connector,verify_ledger,validate_catalog
from doobr.wallet_consent import authorize_wallet_action
from doobr.runtime import Config,Dependencies,make_app
from doobr.mobile_replay_api import ReplayRequest,handle_replay
from doobr.mobile_replay_storage import PostgresReplayLedger

def now():return datetime.now(timezone.utc)
def enc(b):return base64.urlsafe_b64encode(b).rstrip(b"=").decode()
def newid():return str(uuid4())
TENANT,OTHER,ACTOR,OTHER_ACTOR,RETAILER,REGION,ORDER,OTHER_ORDER=[newid() for _ in range(8)]
ISSUER="https://approved-identity.example/"
WALLET="https://approved-wallet.example/"
CRED="https://approved-credential.example/"
ISSUERS={"identity":ISSUER,"status:identity":ISSUER,
         "wallet-consent":WALLET,"status:wallet-consent":WALLET,
         "credential":CRED,"status:credential":CRED}
RESOURCE="order:"+ORDER
SUBJECT="subject-synthetic"
HASH="ab"*32

class Fixture:
    def __init__(self):
        self.tmp=tempfile.TemporaryDirectory()
        self.root=Path(self.tmp.name)
        self.signers={s:rsa.generate_private_key(public_exponent=65537,key_size=2048)
                      for s in set(ISSUERS.values())}
        self.old=self.signers[ISSUER]
        self.rootkey=ed25519.Ed25519PrivateKey.generate()
        raw=self.rootkey.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        (self.root/"root").write_bytes(raw)
        self.revoked=set();self.status_mode="ok";self.last_proof=None
        self.entries=[]
        n=int(time.time())
        for purpose,issuer in ISSUERS.items():
            self.entries.append(self.entry(purpose,"key-1",self.signers[issuer],n-3600,n+3600,n+7200))
        self.write()
        self.keys=KeyInventory(envelope=self.root/"manifest",pin=self.root/"pin",root_public=self.root/"root",
                     root_sha256=hashlib.sha256(raw).hexdigest(),issuers=ISSUERS)
        self.claims=SignedClaims(self.keys)
        self.status=SignedStatus(self.claims,self.reply)
        self.identity=CanonicalIdentity(self.claims,self.status,TENANT)
        self.wallet=CanonicalWallet(self.claims,self.status)
    def entry(self,purpose,kid,key,start,until,retire,revoked=False):
        return dict(kid=kid,issuer=ISSUERS[purpose],purpose=purpose,
                    pem=key.public_key().public_bytes(serialization.Encoding.PEM,
                        serialization.PublicFormat.SubjectPublicKeyInfo).decode(),
                    not_before=start,sign_until=until,retire_at=retire,revoked=revoked)
    def write(self,revision=1,*,pin=True):
        n=int(time.time())
        manifest=dict(schema="doobr-authority-keyset/v1",revision=revision,
                    issued_at=n-10,expires_at=n+7200,keys=self.entries)
        raw=canonical(manifest)
        (self.root/"manifest").write_bytes(canonical({"manifest":manifest,"signature":enc(self.rootkey.sign(raw))}))
        if pin:(self.root/"pin").write_bytes(canonical({"revision":revision,"sha256":hashlib.sha256(raw).hexdigest()}))
    def sign(self,purpose,changes=None,*,kid="key-1",key=None,header=None):
        n=int(time.time())-2
        c=dict(iss=ISSUERS[purpose],aud="doobr-api",sub=SUBJECT,jti=newid(),purpose=purpose,
               iat=n,nbf=n,exp=n+600)
        c.update(changes or {})
        h={"alg":"RS256","typ":"JWT","kid":kid}
        h.update(header or {})
        payload=enc(canonical(h))+"."+enc(canonical(c))
        private=key or self.signers[ISSUERS[purpose]]
        return payload+"."+enc(private.sign(payload.encode(),padding.PKCS1v15(),hashes.SHA256()))
    def token(self,*,device=None,changes=None):
        n=int(time.time())
        c=dict(tenant_id=TENANT,actor_id=ACTOR,device_id=device or newid(),
               device_attested=True,device_key_sha256=HASH,device_expires_at=n+86400,
               scope="doobr:mobile:replay")
        c.update(changes or {})
        return self.sign("identity",c)
    def consent(self,token,*,changes=None):
        c=self.claims.verify(token,"identity",now())
        data=dict(tenant_id=TENANT,actor_id=ACTOR,session_token_id=c["jti"],action="CANCEL_OWN_ORDER",
                  resource=RESOURCE,nonce=newid(),revoked=False,exp=int(time.time())+120)
        data.update(changes or {})
        return self.sign("wallet-consent",data)
    def reply(self,request):
        if self.status_mode=="outage":raise ConnectionError("synthetic authority offline")
        if self.status_mode=="unknown":return {"active":True}
        if self.status_mode=="replay" and self.last_proof:return self.last_proof
        n=int(time.time())-2
        c=dict(request,active=True,revoked=(request["kind"],request["reference"]) in self.revoked,
               iat=n,nbf=n,exp=n+30)
        if self.status_mode=="wrong-challenge":c["challenge"]="wrong"
        proof={"signed_status":self.sign("status:"+request["kind"],c)}
        self.last_proof=proof
        return proof
    def close(self):self.tmp.cleanup()

class CryptoAuthority(unittest.TestCase):
    def setUp(self):
        self.f=Fixture()
        self.addCleanup(self.f.close)
    def test_signed_token_strict_binding_and_forgery(self):
        f=self.f;t=f.token();p=f.identity.verify(t,now())
        self.assertEqual((p.tenant_id,p.actor_id,p.audience),(TENANT,ACTOR,"doobr-api"))
        self.assertTrue(f.keys.ready(now()))
        for changes in ({"aud":"other"},{"iss":"rogue"},{"tenant_id":OTHER},{"actor_id":"bad"},
                        {"exp":int(time.time())-1},{"iat":True},{"nbf":int(time.time())+100},
                        {"device_attested":False},{"device_key_sha256":"zz"},{"device_expires_at":int(time.time())-1}):
            with self.subTest(changes=changes),self.assertRaises(Denied):f.identity.verify(f.token(changes=changes),now())
        for bad in (f.sign("identity",header={"alg":"none"}),f.sign("identity",header={"jku":"https://evil.example"}),
                    f.sign("identity",kid="unknown"),f.sign("identity",key=f.signers[WALLET]),
                    f.sign("wallet-consent"),t[:-1]+("A" if t[-1]!="A" else "B")):
            with self.assertRaises(Denied):f.identity.verify(bad,now())
    def test_key_rotation_retirement_revocation_and_manifest_pin(self):
        f=self.f;n=int(time.time());t=f.token()
        new=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        old=next(k for k in f.entries if k["purpose"]=="identity")
        old["sign_until"]=n+30;old["retire_at"]=n+1200
        f.entries.append(f.entry("identity","key-2",new,n-60,n+3600,n+7200))
        f.write(2)
        self.assertEqual(f.identity.verify(t,now()).subject,SUBJECT)
        newer=f.sign("identity",kid="key-2",key=new)
        self.assertEqual(f.claims.verify(newer,"identity",now())["sub"],SUBJECT)
        old["revoked"]=True;f.write(3)
        with self.assertRaises(Denied):f.identity.verify(t,now())
        self.assertEqual(f.claims.verify(newer,"identity",now())["sub"],SUBJECT)
        f.write(4,pin=False)
        self.assertFalse(f.keys.ready(now()))
        with self.assertRaises(Denied):f.claims.verify(newer,"identity",now())
    def test_independent_signed_status_no_positive_cache(self):
        f=self.f;p=f.identity.verify(f.token(),now())
        self.assertIs(f.identity.is_revoked(p.issuer,p.token_id),False)
        for mode in ("replay","unknown","wrong-challenge","outage"):
            f.status_mode=mode
            with self.assertRaises((Denied,ConnectionError)):f.identity.is_revoked(p.issuer,p.token_id)
        f.status_mode="ok";f.revoked.add(("identity",p.token_id))
        with self.assertRaises(Denied):f.identity.is_revoked(p.issuer,p.token_id)
    def test_420id_opaque_account_contract_no_role_or_wallet_authority(self):
        class Transport:
            def request(self,body):
                self.body=body
                return dict(active=True,method="sso",subject={"app":self.app,"sub":ACTOR},
                            expiresAt=(now()+timedelta(minutes=20)).isoformat(),
                            idleUntil=(now()+timedelta(minutes=10)).isoformat())
            app="doobr"
        t=Transport();c=Account420Client(enc(bytes(range(32))),transport=t)
        token=enc(bytes(reversed(range(32))))
        r=c.introspect(token,now())
        self.assertEqual(t.body,{"token":token})
        self.assertEqual(r["account_subject"],ACTOR)
        self.assertFalse(r["role_authority"]);self.assertFalse(r["wallet_authority"])
        t.app="420pay"
        with self.assertRaises(Denied):c.introspect(token,now())

def word(n):return n.to_bytes(32,"big")
def encoded(*v):return "0x"+b"".join(v).hex()
REG="0x"+"01"*20;ID="0x"+"02"*20
REGCODE=b"fixture registry code";IDCODE=b"fixture identity code"
REGHASH=hashcode(REGCODE);IDHASH=hashcode(IDCODE)
COMP="0x"+"03"*32;CID="0x"+"04"*32;PROFILE="0x"+"05"*32
ISSUERID="0x"+"06"*32;CTYPE="0x"+"07"*32;CLAIM="0x"+"08"*32
BLOCK="0x"+"09"*32;RECORD="sha256:"+"1"*64

class RPCFixture:
    def __init__(self):
        self.mode="ok";self.calls=[];self.stamp=int(time.time())
    def request(self,body):
        method,params=body["method"],body["params"];self.calls.append((method,params))
        if method=="eth_chainId":v="0x421" if self.mode=="wrong-chain" else "0x420"
        elif method=="eth_getBlockByNumber":
            v={"hash":BLOCK,"timestamp":hex(self.stamp-(600 if self.mode=="stale" else 0))}
        elif method=="eth_getCode":
            assert params[1]=={"blockHash":BLOCK,"requireCanonical":True}
            raw=REGCODE if params[0]==REG else IDCODE
            if self.mode=="wrong-code":raw=b"wrong"
            v="0x"+raw.hex()
        elif method=="eth_call":
            req,tag=params
            assert tag=={"blockHash":BLOCK,"requireCanonical":True}
            if req["data"]==abi("component(bytes32)",hexdata(COMP)):
                assert req["to"]==REG
                v=encoded(hexdata(COMP),b"\0"*12+hexdata(ID),hexdata(IDHASH),word(1),word(0),word(0),word(3 if self.mode=="inactive" else 2))
            elif req["data"]==abi("credentialValid(bytes32)",hexdata(CID)):
                assert req["to"]==ID
                v=encoded(word(0 if self.mode=="revoked" else 1))
            elif req["data"]==abi("credentials(bytes32)",hexdata(CID)):
                assert req["to"]==ID
                v=encoded(hexdata(ISSUERID),hexdata(PROFILE),hexdata(CTYPE),hexdata(CLAIM),word(self.stamp-100),
                          word(self.stamp-1 if self.mode=="expired" else self.stamp+600),word(0),word(0))
            else:raise AssertionError("unexpected ABI selector")
        else:raise AssertionError("unexpected RPC method")
        return {"jsonrpc":"2.0","id":1,"result":v}
class VerifyFixture:
    mode="FULL_MATCH"
    def request(self,*,suffix):
        assert suffix==f"/v1/verify/1056/{ID}/{IDHASH}"
        binding=f"1056:{ID}:{IDHASH}"
        return {"record":{"recordHash":RECORD,"bindingKey":binding,
                 "deployment":{"chainId":1056,"address":ID,"runtimeCodeHash":IDHASH,"runtimeBytecode":"0x"+IDCODE.hex()},
                 "classification":{"class":self.mode}},
                "integration":{"canonical":False,"registryAuthority":False,"walletAuthority":False,
                 "verificationClass":self.mode,"bindingKey":binding,"recordHash":RECORD}}

class ChainAuthority(unittest.TestCase):
    def setUp(self):
        self.f=Fixture();self.addCleanup(self.f.close)
        self.rpc=RPCFixture();self.verify=VerifyFixture()
        self.chain=ChainCredentials(rpc=RPC(self.rpc),verify=VerifyCodeEvidence(self.verify),
            chain_id=1056,registry_address=REG,registry_hash=REGHASH,component_id=COMP,
            identity_address=ID,identity_hash=IDHASH,verify_record_hash=RECORD)
        self.params=dict(credential_id=CID,subject_profile=PROFILE,issuer_id=ISSUERID,
                         credential_type=CTYPE,claim_hash=CLAIM)
    def test_exact_finalized_credential_registry_and_verify_binding(self):
        result=self.chain.verify_credential(**self.params,at=now())
        self.assertFalse(result["policy_authorized"])
        self.assertEqual(result["credential_id"],CID)
        for mode in ("wrong-chain","stale","wrong-code","inactive","revoked","expired"):
            self.rpc.mode=mode
            with self.subTest(mode=mode),self.assertRaises(Denied):
                self.chain.verify_credential(**self.params,at=now())
        self.rpc.mode="ok"
        with self.assertRaises(Denied):
            self.chain.verify_credential(**(self.params|{"subject_profile":COMP}),at=now())
        self.verify.mode="PARTIAL_MATCH"
        with self.assertRaises(Denied):self.chain.verify_credential(**self.params,at=now())
    def test_signed_credential_provenance_scope_and_revocation(self):
        f=self.f
        cv=CanonicalCredentialVerifier(f.claims,f.status,self.chain)
        fields=self.params|dict(tenant_id=TENANT,actor_id=ACTOR,subject_ref=SUBJECT)
        token=f.sign("credential",self.params|dict(tenant_id=TENANT,actor_id=ACTOR,revoked=False))
        self.assertFalse(cv.verify(token,**fields,at=now())["policy_authorized"])
        with self.assertRaises(Denied):cv.verify(token,**(fields|{"tenant_id":OTHER}),at=now())
        c=f.claims.verify(token,"credential",now())
        f.revoked.add(("credential",c["jti"]))
        with self.assertRaises(Denied):cv.verify(token,**fields,at=now())

class DatabaseAuthority(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.admin_dsn=os.environ["RM04_ADMIN_DSN"]
        cls.name="doobr_rm04"
        with connect_checked(cls.admin_dsn,cls.name) as db:
            provision(db)
            with db.cursor() as c:
                for name,group in (("doobr_ci_rm04_runtime","doobr_runtime"),("doobr_ci_rm04_writer","doobr_identity_writer"),
                                   ("doobr_ci_rm04_reader","doobr_readonly"),("doobr_ci_rm04_migrator","doobr_migrator")):
                    # Fixed fixture names, not request-controlled SQL.
                    from psycopg import sql
                    c.execute(sql.SQL("CREATE ROLE {} LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS").format(sql.Identifier(name)))
                    c.execute(sql.SQL("GRANT {} TO {}").format(sql.Identifier(group),sql.Identifier(name)))
        cls.runtime_dsn=make_conninfo(cls.admin_dsn,user="doobr_ci_rm04_runtime")
        cls.writer_dsn=make_conninfo(cls.admin_dsn,user="doobr_ci_rm04_writer")
        cls.reader_dsn=make_conninfo(cls.admin_dsn,user="doobr_ci_rm04_reader")
        # Exercise upgrade from exact fourteen-migration RM03 prefix, not
        # simply recreate the new schema and call it an upgrade.
        migrator=make_conninfo(cls.admin_dsn,user="doobr_ci_rm04_migrator")
        plan=migration_plan()
        with connect_checked(migrator,cls.name) as db,db.transaction(),db.cursor() as c:
            c.execute("SET LOCAL ROLE doobr_owner")
            c.execute("CREATE SCHEMA doobr_private AUTHORIZATION doobr_owner")
            for name,digest,body in plan[:14]:
                c.execute(body,prepare=False)
                c.execute("INSERT INTO doobr_private.schema_migrations(version,checksum) VALUES(%s,%s)",(name,digest))
        with connect_checked(cls.admin_dsn,cls.name) as db,db.cursor() as c:
            c.execute("INSERT INTO doobr_private.tenants(tenant_id,label) VALUES(%s,'synthetic'),(%s,'foreign')",(TENANT,OTHER))
            for tenant,actor,identity,kind in ((TENANT,ACTOR,ISSUER+":"+SUBJECT,"CONSUMER"),
                (TENANT,OTHER_ACTOR,ISSUER+":different","CONSUMER"),(TENANT,RETAILER,"fixture:retailer","RETAILER")):
                c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,%s,'ACTIVE')",
                          (tenant,actor,identity,kind))
            c.execute("""INSERT INTO doobr_private.service_regions(tenant_id,region_id,region_code,country_code,province_code,municipality_ref,boundary,policy_ref)
                VALUES(%s,%s,'test','CA','BC','fixture',ST_Multi(ST_GeomFromText('POLYGON((0 0,2 0,2 2,0 2,0 0))',4326)),'fixture')""",(TENANT,REGION))
            for oid,actor in ((ORDER,ACTOR),(OTHER_ORDER,OTHER_ACTOR)):
                c.execute("""INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id)
                    VALUES(%s,%s,%s,%s,%s)""",(TENANT,oid,actor,RETAILER,REGION))
                c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
                    VALUES(%s,%s,%s,'CONSUMER',%s,'fixture',now()+interval '1 hour')""",
                    (TENANT,ACTOR,newid(),"order:"+oid))
            # Explicitly seeded mismatched role demonstrates role segregation.
            c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
                VALUES(%s,%s,%s,'OPERATOR',%s,'fixture',now()+interval '1 hour')""",(TENANT,ACTOR,newid(),"operations:"+TENANT))
            c.execute("""INSERT INTO doobr_private.identity_sessions(tenant_id,session_id,actor_id,issuer_ref,token_jti_digest,audience,expires_at)
                VALUES(%s,%s,%s,%s,%s,'doobr-api',now()+interval '1 hour')""",
                (TENANT,newid(),ACTOR,ISSUER,hashlib.sha256(b"legacy-jti").digest()))
        with connect_checked(migrator,cls.name) as db:
            migrate(db);migrate(db)
        cls.connect=staticmethod(runtime_connector(cls.runtime_dsn,cls.name))
        cls.write=staticmethod(runtime_connector(cls.writer_dsn,cls.name,identity_writer=True))
        cls.read=staticmethod(runtime_connector(cls.reader_dsn,cls.name,readonly=True))
    def setUp(self):
        self.f=Fixture();self.addCleanup(self.f.close)
        self.store=BoundSessionStore(self.connect,self.f.wallet)
        self.lifecycle=SessionLifecycle(connect=self.write,identity=self.f.identity)
    def authorize(self,token,permission=None,tenant=TENANT):
        return authorize(issuer=self.f.identity,store=self.store,signed_token=token,tenant_id=tenant,
                    permission=permission or Permission("CONSUMER","READ_OWN_ORDER",RESOURCE),now=now())
    def test_01_full_upgrade_catalogue_and_role_boundaries(self):
        with connect_checked(self.admin_dsn,self.name) as db,db.cursor() as c:
            verify_ledger(c,migration_plan());validate_catalog(c)
            c.execute("SELECT count(*) FROM doobr_private.schema_migrations")
            self.assertEqual(c.fetchone(),(len(migration_plan()),))
        self.assertIsNone(self.store.resolve(SUBJECT,"legacy-jti",TENANT))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(TENANT,))
            for statement in ("UPDATE doobr_private.identity_sessions SET revoked_at=now()",
                              "UPDATE doobr_private.identity_devices SET revoked_at=now()",
                              "UPDATE doobr_private.role_grants SET role='OPERATOR'",
                              "DELETE FROM doobr_private.wallet_consent_nonces"):
                with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                    with db.transaction():c.execute(statement)
        with self.write() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(TENANT,))
            with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                with db.transaction():c.execute("UPDATE doobr_private.role_grants SET role='OPERATOR'")
        with self.read() as db,db.cursor() as c:
            with self.assertRaises(psycopg.errors.InsufficientPrivilege):
                with db.transaction():c.execute("SELECT * FROM doobr_private.identity_sessions")
        with self.assertRaises(ValueError):runtime_connector(self.writer_dsn,self.name)()
        with self.assertRaises(ValueError):runtime_connector(self.runtime_dsn,self.name,identity_writer=True)()
    def test_02_authenticated_runtime_exact_owner_and_tenant(self):
        f=self.f;t=f.token()
        with self.assertRaises(Denied):self.authorize(t)
        self.lifecycle.enroll(t)
        self.assertEqual(self.authorize(t).actor_id,ACTOR)
        with self.assertRaises(Denied):self.authorize(t,tenant=OTHER)
        with self.assertRaises(Denied):self.authorize(t,Permission("OPERATOR","READ_OPERATIONS","operations:"+TENANT))
        with self.assertRaises(Denied):self.authorize(t,Permission("CONSUMER","READ_OWN_ORDER","order:"+newid()))
        deps=Dependencies(self.connect,f.identity,lambda **_:f.keys.ready(now()),session_store=self.store)
        app=make_app(Config(TENANT,"api"),deps)
        def get(oid):
            status=[]
            env={"PATH_INFO":"/v1/orders/"+oid,"REQUEST_METHOD":"GET","QUERY_STRING":"",
                 "HTTP_AUTHORIZATION":"Bearer "+t,"wsgi.input":io.BytesIO()}
            data=b"".join(app(env,lambda s,h:status.append(s)))
            return int(status[0].split()[0]),json.loads(data)
        self.assertEqual(get(ORDER),(200,{"order_id":ORDER,"state":"DRAFT","version":1}))
        self.assertEqual(get(OTHER_ORDER)[0],403) # even seeded wrong resource grant cannot override actual ownership
        claims=f.claims.verify(t,"identity",now())
        swapped=f.token(changes={"jti":claims["jti"],"device_id":newid()})
        with self.assertRaises(Denied):self.authorize(swapped)
        f.revoked.add(("identity",claims["jti"]))
        self.assertEqual(get(ORDER)[0],403)
    def test_03_concurrent_enrollment_rotation_and_monotonic_revocation(self):
        f=self.f;device=newid();t=f.token(device=device)
        def attempt(_):
            try:return self.lifecycle.enroll(t)
            except Denied:return None
        with ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(attempt,range(4)))
        self.assertEqual(sum(x is not None for x in results),1)
        self.assertEqual(self.authorize(t).actor_id,ACTOR)
        with self.assertRaises(Denied):self.lifecycle.enroll(f.token(device=device,changes={"device_key_sha256":"bc"*32}))
        new=f.token();self.lifecycle.enroll(new,replace_device=device)
        with self.assertRaises(Denied):self.authorize(t)
        self.assertEqual(self.authorize(new).actor_id,ACTOR)
        self.assertTrue(self.lifecycle.revoke(new,device=True))
        with self.assertRaises(Denied):self.authorize(new)
        old=f.claims.verify(new,"identity",now())["device_id"]
        with self.assertRaises(Denied):self.lifecycle.enroll(f.token(device=old))
        with self.write() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(TENANT,))
            with self.assertRaises(psycopg.errors.RaiseException):
                with db.transaction():c.execute("UPDATE doobr_private.identity_devices SET revoked_at=NULL WHERE device_id=%s",(old,))
    def test_04_mobile_device_and_durable_replay(self):
        f=self.f;device=newid();token=f.token(device=device);self.lifecycle.enroll(token)
        mobile=MobileIdentity(f.identity,self.store)
        self.assertTrue(mobile.verify_replay(token=token,tenant_id=TENANT,device_id=device,at=now()))
        self.assertFalse(mobile.verify_replay(token=token,tenant_id=OTHER,device_id=device,at=now()))
        self.assertFalse(mobile.verify_replay(token=token,tenant_id=TENANT,device_id=newid(),at=now()))
        request=ReplayRequest("POST","/private/v1/mobile/replay",token,TENANT,device,
                [{"command_id":newid(),"kind":"REFRESH_STATUS","opaque_ref":"opaque-test","created_at":now()}],True,True,True)
        self.assertEqual(handle_replay(request=request,identity=mobile,ledger=PostgresReplayLedger(self.connect),at=now())["processed"][0]["status"],"ACCEPTED")
        self.assertEqual(handle_replay(request=request,identity=mobile,ledger=PostgresReplayLedger(self.connect),at=now())["processed"][0]["status"],"DUPLICATE")
        self.lifecycle.revoke(token,device=True)
        self.assertFalse(mobile.verify_replay(token=token,tenant_id=TENANT,device_id=device,at=now()))
    def test_05_wallet_signature_exact_binding_and_atomic_nonce(self):
        f=self.f;token=f.token();self.lifecycle.enroll(token)
        proof=f.consent(token)
        self.lifecycle.record_consent(token,proof,f.wallet)
        def use(p):
            return authorize_wallet_action(identity=f.identity,session_store=self.store,signed_token=token,tenant_id=TENANT,
                action="CANCEL_OWN_ORDER",resource=RESOURCE,signed_consent=p,wallet=f.wallet,nonces=WalletNonceLedger(self.connect),now=now())
        for changes in ({"tenant_id":OTHER},{"actor_id":OTHER_ACTOR},{"resource":"order:"+OTHER_ORDER},
                        {"session_token_id":"wrong"},{"nonce":"changed"}):
            with self.assertRaises(Denied):use(f.consent(token,changes=changes))
        def attempt(_):
            try:return use(proof)
            except Denied:return None
        with ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(attempt,range(4)))
        self.assertEqual(sum(x is not None for x in results),1)
        c=f.claims.verify(proof,"wallet-consent",now())
        nextproof=f.consent(token,changes={"nonce":c["nonce"]})
        self.lifecycle.record_consent(token,nextproof,f.wallet)
        with self.assertRaises(Denied):use(nextproof)
        new=f.consent(token);self.lifecycle.record_consent(token,new,f.wallet)
        w=f.claims.verify(new,"wallet-consent",now())
        f.revoked.add(("wallet-consent",w["jti"]))
        with self.assertRaises(Denied):use(new)
        self.assertIsNone(self.authorize(token).wallet_consent_until)
        self.assertEqual(self.authorize(token).actor_id,ACTOR)

if __name__=="__main__":
    unittest.main()
