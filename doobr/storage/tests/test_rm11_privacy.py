"""RM11: synthetic private data, real TLS KMS/authority transport and restricted PostgreSQL.
No production keys, credentials, data or regulated operations.
"""
import base64
import hashlib
import io
import json
import os
import ssl
import subprocess
import tempfile
import time
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import timedelta
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
from threading import Thread
from unittest.mock import Mock,patch
from cryptography.exceptions import InvalidTag
from psycopg import errors
from psycopg.conninfo import make_conninfo
from doobr.auth import Denied
from doobr.audit_verify import verify_chain
from doobr.canonical_identity_clients import HTTPSJSON
from doobr.delivery_commitment import commit_encrypted_evidence,public_commitment
from doobr.rm11_privacy import PrivacyService,PrivacyAuthority,configured_kms,verify_privacy_receipts,now
from doobr.signed_authority import SignedStatus,CanonicalIdentity,canonical
from doobr.session_lifecycle import BoundSessionStore,SessionLifecycle
from doobr.storage.crypto import encrypt_field,encrypt_record,decrypt_record,scope
from doobr.storage.persistence import connect_checked,runtime_connector,provision,migration_plan,verify_ledger,validate_catalog,backup,restore
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests import test_rm04_authority as rm04
from doobr.tracking import permission_change,record_location
from doobr.returns import transition_return

SECRET=b"synthetic private address 135; person@example.invalid; GPS 49.123456,-123.654321"
PRIVACY_ISSUER="https://privacy-authority.example/"
RECOVERY="doobr_recovery_rm11"
def uid():return rm05.uid()
def key(binding,version):
    return hashlib.sha256(canonical([binding,version,"CI-ONLY"])).digest()

class Contract(unittest.TestCase):
    def test_record_key_version_and_binding(self):
        t,o,record=uid(),uid(),uid()
        binding=dict(tenant_id=t,order_id=o,purpose="custody",record_ref=record)
        raw=encrypt_record(key=b"a"*32,version="v2",**binding,plaintext=SECRET)
        self.assertEqual(raw[:4],b"DBR2");self.assertNotIn(SECRET,raw)
        self.assertNotEqual(raw,encrypt_record(key=b"a"*32,version="v2",**binding,plaintext=SECRET))
        self.assertEqual(decrypt_record(key=b"a"*32,version="v2",**binding,payload=raw),SECRET)
        for change in ({"tenant_id":uid()},{"order_id":uid()},{"record_ref":uid()},{"purpose":"return"}):
            with self.assertRaises(InvalidTag):
                decrypt_record(key=b"a"*32,version="v2",**dict(binding,**change),payload=raw)
        with self.assertRaises(InvalidTag):decrypt_record(key=b"a"*32,version="v3",**binding,payload=raw)
        with self.assertRaises(InvalidTag):decrypt_record(key=b"b"*32,version="v2",**binding,payload=raw)
        corrupt=raw[:-1]+bytes([raw[-1]^1])
        with self.assertRaises(InvalidTag):decrypt_record(key=b"a"*32,version="v2",**binding,payload=corrupt)
        one=public_commitment(commit_encrypted_evidence(event_kind="HANDOFF",ciphertext=raw,tenant_ref=t,order_ref=o,evidence_ref=record,occurred_at=now()))
        two=public_commitment(commit_encrypted_evidence(event_kind="HANDOFF",ciphertext=raw,tenant_ref=t,order_ref=o,evidence_ref=record,occurred_at=now()))
        self.assertEqual(set(one),{"version","commitment"});self.assertNotEqual(one,two)
        for v in (t,o,record,hashlib.sha256(raw).hexdigest(),SECRET.decode()):
            self.assertNotIn(v,json.dumps(one))
        with self.assertRaises(Denied):commit_encrypted_evidence(event_kind="HANDOFF",ciphertext=SECRET,tenant_ref=t,order_ref=o,evidence_ref=record,occurred_at=now())
    def test_value_level_leakage_and_sanitized_errors(self):
        from doobr.runtime import Config,Dependencies,make_app,QuietHandler,BoundedServer
        from doobr.mobile_security import validate_push_payload
        from doobr.mobile_offline import OfflineQueue
        from doobr.privacy_retention import enforce_public_projection
        from doobr.runtime_contract import validate_event
        from doobr.opaque_reference import opaque_reference
        from doobr.region_presence import project_region
        from doobr.travel_card import presence_card
        from doobr.storage.tests.test_r05_2_privacy_retention import PROJECTION
        for bad in ("person@example.invalid","135MainStreet","49123456-123654321","5551234567"):
            with self.assertRaises(Denied):validate_push_payload({"event":"SESSION_REVOKED","opaque_ref":bad})
            with self.assertRaises(Denied):opaque_reference(bad)
            with self.assertRaises(Denied):OfflineQueue(tenant_id=uid(),device_id=uid()).enqueue(command_id=uid(),kind="REFRESH_STATUS",opaque_ref=bad)
            for field in ("region_id","label","disclaimer","state","handoff_type"):
                with self.assertRaises(Denied):enforce_public_projection(projection=dict(PROJECTION,**{field:bad}))
        for change in ({"address":SECRET.decode()},{"state":"person@example.invalid"},{"order_id":"135MainStreet"}):
            with self.assertRaises(Denied):validate_event("ORDER_CANCEL",dict(order_id=uid(),command_id=uid(),revision=1,state="CANCELLED",**{} )|change)
        deps=Dependencies(Mock(),Mock(),Mock(return_value=True),Mock(),Mock(),Mock())
        app=make_app(Config(uid(),"api"),deps)
        response=[]
        body=b"".join(app({"PATH_INFO":"/v1/public/regions/135mainstreet/presence","REQUEST_METHOD":"GET","QUERY_STRING":""},lambda s,h:response.append((s,h))))
        self.assertTrue(response[0][0].startswith("404"));self.assertNotIn(b"135mainstreet",body)
        self.assertEqual(dict(response[0][1])["Cache-Control"],"no-store")
        # WSGI/server stderr and handler diagnostics must never include request data.
        handler=object.__new__(QuietHandler)
        with patch("sys.stderr",new_callable=io.StringIO) as stderr:
            handler.log_message("%s",SECRET.decode());handler.get_stderr().write(SECRET.decode())
            BoundedServer.handle_error(None,None,("private-ip",123))
            self.assertEqual(stderr.getvalue(),"")

class Wire:
    def __init__(self,fixture):
        self.f=fixture;self.version="v1";self.revoked=set();self.mode="ok";self.calls=[]
    def kms(self,request):
        self.calls.append(request)
        if self.mode=="outage":raise RuntimeError("fixture unavailable")
        v=request["version"] or self.version
        q=dict(request)
        if self.mode=="scope":q["challenge"]="wrong"
        return dict(request=q,version=v,key=base64.b64encode(key(request["scope"],v)).decode(),
                    active=True,revoked=v in self.revoked)
    def approve(self,request):
        self.calls.append(request)
        if self.mode=="outage":raise RuntimeError("fixture unavailable")
        q=dict(request)
        if self.mode=="scope":q["challenge"]="wrong"
        fields=dict(request=q,active=True,revoked=self.mode=="revoked",exp=int(time.time())+25,
            result=dict(decision="DENY" if self.mode=="deny" else "ALLOW",legal_hold=self.mode=="hold",retention_verified=True))
        return {"signed_evidence":self.f.sign("privacy-decision",fields)}

class Database(rm05.RM05):
    @classmethod
    def setUpClass(cls):
        super().setUpClass()
        with connect_checked(cls.dsn,cls.name) as db,db.cursor() as c:
            for login,group in (("doobr_ci_rm11_privacy","doobr_privacy_writer"),("doobr_ci_rm11_identity","doobr_identity_writer")):
                c.execute("CREATE ROLE "+login+" LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
                c.execute("GRANT "+group+" TO "+login)
        cls.private=staticmethod(runtime_connector(make_conninfo(cls.dsn,user="doobr_ci_rm11_privacy"),cls.name,privacy_writer=True))
        cls.identity_write=staticmethod(runtime_connector(make_conninfo(cls.dsn,user="doobr_ci_rm11_identity"),cls.name,identity_writer=True))
    def setUp(self):
        super().setUp()
        self.identity=rm04.Fixture();self.addCleanup(self.identity.close)
        self.identity.identity=CanonicalIdentity(self.identity.claims,self.identity.status,self.t)
        patcher=patch.object(rm04,"ISSUERS",dict(rm04.ISSUERS,**{"privacy-decision":PRIVACY_ISSUER,"status:privacy-decision":PRIVACY_ISSUER}))
        patcher.start();self.addCleanup(patcher.stop)
        self.f=rm04.Fixture();self.addCleanup(self.f.close)
        self.wire=Wire(self.f);wire=self.wire
        class Handler(BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def do_POST(self):
                try:
                    q=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                    if self.headers.get("Authorization")!="Bearer "+"p"*32:raise ValueError("credential")
                    if self.path=="/kms":out=wire.kms(q)
                    elif self.path=="/evidence":out=wire.approve(q)
                    elif self.path=="/status":out=wire.f.reply(q)
                    else:raise ValueError("endpoint")
                    data=json.dumps(out).encode()
                    self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(data)));self.end_headers();self.wfile.write(data)
                except Exception:self.send_error(503)
        server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        cert=os.environ["RM11_TEST_CERT"];tlskey=os.environ["RM11_TEST_KEY"]
        ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);ctx.load_cert_chain(cert,tlskey);server.socket=ctx.wrap_socket(server.socket,server_side=True)
        Thread(target=server.serve_forever,daemon=True).start()
        self.addCleanup(server.server_close);self.addCleanup(server.shutdown)
        env=patch.dict(os.environ,{"SSL_CERT_FILE":cert});env.start();self.addCleanup(env.stop)
        root=self.f.root;cred=root/"credential";cred.write_text("p"*32);cred.chmod(0o600)
        endpoint="https://localhost:"+str(server.server_port)
        cfg=root/"kms-config";cfg.write_text(json.dumps(dict(schema="doobr-kms/v1",kms=dict(endpoint=endpoint+"/kms",credential_file=str(cred)))));cfg.chmod(0o600)
        self.kms=configured_kms(cfg)
        self.authority=PrivacyAuthority(self.f.claims,SignedStatus(self.f.claims,HTTPSJSON(endpoint+"/status",authorization="Bearer "+"p"*32).request),
                                        HTTPSJSON(endpoint+"/evidence",authorization="Bearer "+"p"*32))
        self.operator=uid();self.subject="privacy-operator"
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,'OPERATOR','ACTIVE')",
                (self.t,self.operator,rm04.ISSUER+":"+self.subject))
        self.lifecycle=SessionLifecycle(connect=self.identity_write,identity=self.identity.identity)
        self.token=self.enroll()
        self.service=PrivacyService(connect=self.private,issuer=self.identity.identity,store=BoundSessionStore(self.connect,self.identity.wallet),
                                    kms=self.kms,authority=self.authority,tenant=self.t)
    def enroll(self):
        token=self.identity.token(changes=dict(tenant_id=self.t,actor_id=self.operator,sub=self.subject))
        self.lifecycle.enroll(token)
        return token
    def grant(self,o):
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
                         VALUES(%s,%s,%s,'OPERATOR',%s,'fixture',now()+interval '1 hour')""",(self.t,self.operator,uid(),"order:"+o))
    def seed(self,*,held=False,expired=False,terminal=False,legacy=False):
        o=self.order()
        if terminal:self.command(o,"CANCEL","CONSUMER",1)
        self.grant(o);binding=scope(self.t,o,"address",o)
        if legacy:
            raw=encrypt_field(key=key(binding,"v1"),tenant_id=self.t,order_id=o,purpose="address",plaintext=SECRET);v="v1"
        else:raw,v=self.kms.encrypt(**binding,plaintext=SECRET)
        rec,rv=self.kms.encrypt(tenant_id=self.t,order_id=o,purpose="recipient",record_ref=o,plaintext=b"synthetic recipient")
        at=now()
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("""INSERT INTO doobr_private.private_delivery_data(tenant_id,order_id,address_ciphertext,address_key_version,
                recipient_ciphertext,recipient_key_version,created_at,retention_until,legal_hold)
                VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s)""",(self.t,o,raw,v,rec,rv,at-timedelta(days=2),
                at+timedelta(days=-1 if expired else 1),held))
        return o
    def apply(self,o,action,kind="DELIVERY",ref=None,op=None,token=None):
        return self.service.apply(token=token or self.token,order_id=o,kind=kind,record_ref=ref or o,operation_id=op or uid(),action=action)
    def payload(self,o):
        with self.private() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT address_ciphertext,address_key_version,recipient_ciphertext,recipient_key_version,erased_at,legal_hold FROM doobr_private.private_delivery_data WHERE order_id=%s",(o,))
            return c.fetchone()
    def test_rm11_rotation_access_and_legacy_recovery(self):
        o=self.seed(held=True,legacy=True)
        old=self.payload(o);self.assertEqual(bytes(old[0])[:4],b"DBR1")
        self.assertEqual(self.apply(o,"READ")["address"],SECRET)
        self.wire.version="v2"
        self.assertEqual(self.apply(o,"ROTATE"),{"status":"ROTATED"})
        new=self.payload(o);self.assertEqual(new[1],"v2");self.assertEqual(new[3],"v2");self.assertEqual(bytes(new[0])[:4],b"DBR2");self.assertTrue(new[5]);self.assertNotEqual(old[0],new[0])
        self.wire.revoked.add("v1")
        self.assertEqual(self.apply(o,"READ")["address"],SECRET)
        for mode in ("outage","scope","revoked","deny"):
            self.wire.mode=mode
            with self.assertRaises(Denied):self.apply(o,"ROTATE")
        self.wire.mode="ok"
        with self.assertRaises(Denied):self.apply(o,"ERASE")
        self.assertEqual(self.payload(o),new)
        with self.assertRaises(Denied):self.apply(self.order(),"READ")
        with self.assertRaises(Denied):self.apply(o,"READ",token="forged")
        self.lifecycle.revoke(self.token,device=True)
        with self.assertRaises(Denied):self.apply(o,"READ")
        self.token=self.enroll()
        self.assertEqual(self.apply(o,"READ")["recipient"],b"synthetic recipient")
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.role_grants SET revoked_at=now() WHERE actor_id=%s",(self.operator,))
        with self.assertRaises(Denied):self.apply(o,"READ")
        self.assertEqual(verify_privacy_receipts(connect=self.private,tenant=self.t)["entries"],4)
    def test_rm11_erasure_holds_and_atomic_receipt(self):
        held=self.seed(held=True,expired=True,terminal=True);active=self.seed(expired=True);o=self.seed(expired=True,terminal=True)
        for record in (held,active):
            with self.assertRaises(Denied):self.apply(record,"ERASE")
        with self.assertRaises(Denied):self.apply(o,"READ")
        self.wire.mode="hold"
        with self.assertRaises(Denied):self.apply(o,"ERASE")
        self.wire.mode="ok"
        with self.private() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            with self.assertRaises(errors.RaiseException):
                with db.transaction():
                    c.execute("""UPDATE doobr_private.private_delivery_data SET address_ciphertext=NULL,address_key_version=NULL,
                    recipient_ciphertext=NULL,recipient_key_version=NULL,erased_at=now() WHERE order_id=%s""",(held,))
            with self.assertRaises(errors.RaiseException):
                with db.transaction():
                    c.execute("""UPDATE doobr_private.private_delivery_data SET address_ciphertext=NULL,address_key_version=NULL,
                    recipient_ciphertext=NULL,recipient_key_version=NULL,erased_at=now() WHERE order_id=%s""",(o,))
                    c.execute("SET CONSTRAINTS ALL IMMEDIATE")
            with self.assertRaises(errors.InsufficientPrivilege):
                with db.transaction():c.execute("DELETE FROM doobr_private.private_delivery_data WHERE order_id=%s",(o,))
        def erase(_):
            try:return self.apply(o,"ERASE")["status"]
            except Denied:return "DENIED"
        with ThreadPoolExecutor(2) as pool:self.assertCountEqual(list(pool.map(erase,range(2))),["ERASED","DENIED"])
        self.assertEqual(self.payload(o)[:4],(None,None,None,None));self.assertIsNotNone(self.payload(o)[4])
        with self.assertRaises(Denied):self.apply(o,"ROTATE")
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            with self.assertRaises(errors.InsufficientPrivilege):
                with db.transaction():c.execute("UPDATE doobr_private.privacy_actions SET after_digest=repeat('a',64)")
        self.assertEqual(verify_privacy_receipts(connect=self.private,tenant=self.t)["erased"],1)
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],2)
    def test_rm11_actual_evidence_writers_and_events(self):
        self.connect.privacy_keys=self.kms
        self.addCleanup(delattr,self.connect,"privacy_keys")
        o=self.assigned();self.grant(o);p=uid();e=uid()
        permission_change(**self.common(o,"COURIER"),permission_id=p,grant=True,authority=self.good,expires_at=now()+timedelta(minutes=5))
        self.assertEqual(record_location(**self.common(o,"COURIER"),permission_id=p,sequence=1,observed_at=now(),
            latitude=1.123456,longitude=1.654321,encrypt=rm05.encrypt,geofence=self.good)["sequence"],1)
        self.pickup(o,evidence=e)
        self.command(o,"START_TRANSIT","COURIER",4);self.command(o,"START_HANDOFF","COURIER",5)
        deadline=now()+timedelta(hours=1);first=uid()
        for action,role,rev,ref in (("FAIL_DELIVERY","COURIER",6,first),("REQUIRE_RETURN","OPERATOR",7,uid()),
                                    ("RETURN","COURIER",8,uid()),("RECONCILE","OPERATOR",9,uid())):
            transition_return(**self.common(o,role),command_id=uid(),event_id=ref,action=action,expected_revision=rev,
                reason="NO_SHOW",policy_ref="synthetic",deadline_at=deadline,proof_ref=SECRET.decode(),authority=self.good,encrypt=rm05.encrypt)
        self.assertEqual(self.state(o),("RECONCILED",10))
        self.assertIn(b"1.123456",self.apply(o,"READ","LOCATION","1")["location"])
        self.assertIn(b"synthetic",self.apply(o,"READ","CUSTODY",e)["custody"])
        self.assertIn(SECRET,self.apply(o,"READ","RETURN",first)["return"])
        self.wire.version="v2"
        for kind,ref in (("LOCATION","1"),("CUSTODY",e),("RETURN",first)):
            self.assertEqual(self.apply(o,"ROTATE",kind,ref)["status"],"ROTATED")
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            for table,col in (("location_samples","ciphertext"),("custody_evidence","evidence_ciphertext"),("return_events","proof_ciphertext")):
                c.execute("SELECT "+col+" FROM doobr_private."+table+" WHERE order_id=%s",(o,))
                for (cipher,) in c.fetchall():
                    self.assertEqual(bytes(cipher)[:4],b"DBR2");self.assertNotIn(SECRET,bytes(cipher))
            c.execute("SELECT payload FROM doobr_private.event_outbox WHERE order_id=%s",(o,))
            payloads=c.fetchall();self.assertTrue(payloads)
            for (payload,) in payloads:self.assertEqual(set(payload),{"order_id","revision","state","command_id"});self.assertNotIn(SECRET.decode(),json.dumps(payload))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            for table,stamp in (("location_samples","observed_at"),("custody_evidence","recorded_at"),("return_events","recorded_at")):
                c.execute("UPDATE doobr_private."+table+" SET "+stamp+"=now()-interval '2 days',retention_until=now()-interval '1 day' WHERE tenant_id=%s AND order_id=%s",(self.t,o))
        for kind,ref in (("LOCATION","1"),("CUSTODY",e),("RETURN",first)):
            self.assertEqual(self.apply(o,"ERASE",kind,ref)["status"],"ERASED")
        self.assertEqual(verify_privacy_receipts(connect=self.private,tenant=self.t)["erased"],3)
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],7)
    def test_rm11_streamed_encrypted_restore_and_checkpoint(self):
        kept=self.seed(held=True,legacy=True);gone=self.seed(expired=True,terminal=True)
        self.wire.version="v2";self.apply(kept,"ROTATE");self.apply(gone,"ERASE")
        checkpoint=verify_privacy_receipts(connect=self.private,tenant=self.t)
        ordinary=verify_chain(connect=self.connect,tenant_id=self.t)
        recovery=make_conninfo(self.dsn,dbname=RECOVERY)
        with connect_checked(recovery,RECOVERY,recovery=True) as db:provision(db)
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);identity=root/"identity";recipient=root/"recipient"
            subprocess.run(["age-keygen","-o",str(identity)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            identity.chmod(0o600)
            with recipient.open("w") as f:subprocess.run(["age-keygen","-y",str(identity)],check=True,stdout=f,stderr=subprocess.DEVNULL)
            from doobr.storage import persistence
            with patch.object(persistence,"pipe_commands",wraps=persistence.pipe_commands) as pipe:
                name=backup(self.dsn,self.name,recipient,root)
                encrypted=root/(name+".age");checksum=root/(name+".sha256")
                self.assertTrue(encrypted.read_bytes().startswith(b"age-encryption.org/v1"))
                self.assertEqual(encrypted.stat().st_mode&0o777,0o600);self.assertNotIn(SECRET,encrypted.read_bytes())
                wrong=root/"wrong";wrong.write_text("0"*64)
                with self.assertRaises(ValueError):restore(recovery,RECOVERY,encrypted,identity,wrong)
                other=root/"other"
                subprocess.run(["age-keygen","-o",str(other)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);other.chmod(0o600)
                with self.assertRaises(subprocess.CalledProcessError):restore(recovery,RECOVERY,encrypted,other,checksum)
                restore(recovery,RECOVERY,encrypted,identity,checksum)
                for call in pipe.call_args_list:
                    self.assertFalse(any(".dump" in str(x) for cmd in call.args for x in cmd))
            self.assertFalse(any(x.suffix==".dump" for x in root.iterdir()))
        def restored(role,login):
            db=connect_checked(make_conninfo(recovery,user=login),RECOVERY,recovery=True)
            db.execute("SET ROLE "+role);db.commit();return db
        private=lambda:restored("doobr_privacy_writer","doobr_ci_rm11_privacy")
        runtime=lambda:restored("doobr_runtime","doobr_ci_rm05")
        self.assertEqual(verify_privacy_receipts(connect=private,tenant=self.t,expected_head=checkpoint["head_digest"]),checkpoint)
        with self.assertRaises(Denied):verify_privacy_receipts(connect=private,tenant=self.t,expected_head="0"*64)
        self.assertEqual(verify_chain(connect=runtime,tenant_id=self.t),ordinary)
        with private() as db,db.cursor() as c:
            c.execute("SELECT count(*) FROM doobr_private.private_delivery_data");self.assertEqual(c.fetchone(),(0,))
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT address_ciphertext,address_key_version,legal_hold FROM doobr_private.private_delivery_data WHERE order_id=%s",(kept,))
            raw,v,held=c.fetchone();self.assertTrue(held)
            self.assertEqual(self.kms.decrypt(tenant_id=self.t,order_id=kept,purpose="address",record_ref=kept,payload=raw,version=v),SECRET)
            c.execute("SELECT address_ciphertext,erased_at FROM doobr_private.private_delivery_data WHERE order_id=%s",(gone,))
            data,erased=c.fetchone();self.assertIsNone(data);self.assertIsNotNone(erased)
        with connect_checked(recovery,RECOVERY,recovery=True) as db,db.cursor() as c:
            validate_catalog(c);verify_ledger(c,migration_plan());self.assertEqual(len(migration_plan()),20)
