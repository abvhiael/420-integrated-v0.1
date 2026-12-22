"""RM10: actual signed authority over TLS, restricted durable PostgreSQL, canonical ABI wire.
The RPC and independent authority services are controlled fixtures, not live deployments.
"""
import hashlib
import io
import json
import os
import ssl
import time
import unittest
from pathlib import Path
from threading import Thread
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from unittest.mock import patch
from datetime import timedelta
from psycopg.conninfo import make_conninfo
from psycopg.errors import InsufficientPrivilege
from cryptography.hazmat.primitives.asymmetric import rsa
from doobr.auth import Denied
from doobr.canonical_identity_clients import abi,hashcode,hexdata
from doobr.rm10_authority import KINDS,configured,digest,now
from doobr.runtime import Config,Dependencies,make_app
from doobr.session_lifecycle import BoundSessionStore,SessionLifecycle
from doobr.storage.persistence import connect_checked,runtime_connector,validate_catalog,verify_ledger,migration_plan
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests import test_rm04_authority as rm04

ORIGIN="https://private-doobr.example"
CASE="0x"+"12"*32
DOMAIN="0x"+"34"*32
COMPONENT="0x"+"56"*32
CASE_REG="0x"+"11"*20
RULE_REG="0x"+"22"*20
CLAIMANT="0x"+"33"*20
RESPONDENT="0x"+"44"*20
RESOLVER="0x"+"55"*20
APPEAL="0x"+"66"*20
CASE_CODE="0x60016000"
RULE_CODE="0x60026000"

def word(v):
    if isinstance(v,str):return hexdata(v).rjust(32,b"\0")
    return v.to_bytes(32,"big")

class Wire:
    def __init__(self,f,owner):
        self.f,self.owner=f,owner
        self.mode="ok";self.last=None;self.block=100;self.state=1;self.round=0
        self.origin=None;self.calls=[]
    def evidence(self,q):
        self.calls.append(q)
        if self.mode=="outage":raise RuntimeError("fixture unavailable")
        if self.mode=="replay" and self.last:return self.last
        kind=q["kind"];b=q["binding"]
        if kind=="private-ingress":
            result=dict(origin_ok=True,csrf_ok=True,mfa_ok=self.mode!="no-mfa")
        elif kind=="arbitration-binding":
            result=dict(claimant_id=b["consumer_id"],respondent_id=b["retailer_id"],
                registry_verified=True,identity_binding_verified=self.mode!="wrong-party",canonical_checkpoint_verified=True)
            if self.mode=="wrong-party":result["claimant_id"]=rm05.uid()
        elif kind=="case-execution":
            result=dict(decision="COMPLETED",requester_current=True,reviewer_current=self.mode!="withdrawn",financial_authority=False)
        else:result=dict(decision="APPROVED",requester_current=True,reviewer_current=True)
        request=dict(q)
        if self.mode=="scope":request["challenge"]="wrong"
        changes=dict(request=request,result=result,active=True,revoked=self.mode=="revoked",exp=int(time.time())+25)
        if self.mode=="expired":changes.update(iat=int(time.time())-50,nbf=int(time.time())-50,exp=int(time.time())-1)
        if self.mode=="forged":
            token=self.f.sign(kind,changes,key=rsa.generate_private_key(public_exponent=65537,key_size=2048))
        else:token=self.f.sign(kind,changes)
        self.last={"signed_evidence":token}
        return self.last
    def rpc(self,q):
        method=q["method"];p=q["params"];t=int(time.time())-2
        bh="0x"+self.block.to_bytes(32,"big").hex()
        tag={"blockHash":bh,"requireCanonical":True}
        if method=="eth_chainId":v="0x1a4"
        elif method=="eth_getBlockByNumber":
            assert p==["finalized",False]
            v=dict(hash=bh,number=hex(self.block),timestamp=hex(t if self.mode!="stale-block" else t-1000))
        elif method=="eth_getCode":
            assert p[1]==tag
            v=CASE_CODE if p[0]==CASE_REG else RULE_CODE
            if self.mode=="wrong-code":v="0x6003"
        elif method=="eth_call":
            assert p[1]==tag
            to,data=p[0]["to"],p[0]["data"]
            if to==CASE_REG and data==abi("rulingRegistry()"):values=[RULE_REG]
            elif to==RULE_REG and data==abi("cases()"):values=[CASE_REG]
            elif to==CASE_REG and data==abi("getCase(bytes32)",hexdata(CASE,32)):
                values=[CLAIMANT,RESPONDENT,DOMAIN,COMPONENT,self.origin,"0x"+"aa"*32,"0x"+"bb"*32,
                        RESOLVER,APPEAL,60,60,t-300,t-240,t-30,2,self.round,self.state,1]
            elif to==RULE_REG and data==abi("getRuling(bytes32,uint8)",hexdata(CASE,32),word(self.round)):
                values=[1,"0x"+"cc"*32,"0x"+"dd"*32,"0x"+"ee"*32,RESOLVER if self.round==0 else APPEAL,t-100,1]
            else:raise ValueError("wrong canonical ABI")
            v="0x"+b"".join(map(word,values)).hex()
        else:raise ValueError("non-read RPC")
        return {"jsonrpc":"2.0","id":1,"result":v}

class Database(rm05.RM05):
    @classmethod
    def setUpClass(cls):
        super().setUpClass()
        with connect_checked(cls.dsn,cls.name) as db,db.cursor() as c:
            c.execute("CREATE ROLE doobr_ci_rm10_writer LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
            c.execute("GRANT doobr_identity_writer TO doobr_ci_rm10_writer")
        cls.write=staticmethod(runtime_connector(make_conninfo(cls.dsn,user="doobr_ci_rm10_writer"),cls.name,identity_writer=True))
    def setUp(self):
        super().setUp()
        self.identity=rm04.Fixture();self.addCleanup(self.identity.close)
        issuers=dict(rm04.ISSUERS)
        owners={k:"https://"+k+".authority.example/" for k in KINDS}
        owners.update({"status:"+k:v for k,v in list(owners.items())})
        issuers.update(owners)
        patcher=patch.object(rm04,"ISSUERS",issuers);patcher.start();self.addCleanup(patcher.stop)
        self.f=rm04.Fixture();self.addCleanup(self.f.close)
        self.f.entries=[e for e in self.f.entries if e["purpose"] in owners];self.f.write(2)
        self.wire=Wire(self.f,self)
        wire=self.wire
        class Handler(BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def do_POST(self):
                try:
                    q=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                    if self.path=="/evidence" and self.headers.get("Authorization")=="Bearer "+"e"*32:
                        out=wire.evidence(q)
                    elif self.path=="/status" and self.headers.get("Authorization")=="Bearer "+"s"*32:
                        out=wire.f.reply(q)
                    elif self.path=="/rpc":out=wire.rpc(q)
                    else:raise ValueError("unexpected credential")
                    data=json.dumps(out).encode()
                    self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(data)));self.end_headers();self.wfile.write(data)
                except Exception:self.send_error(503)
        server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        cert=os.environ["RM10_TEST_CERT"];key=os.environ["RM10_TEST_KEY"]
        ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);ctx.load_cert_chain(cert,key);server.socket=ctx.wrap_socket(server.socket,server_side=True)
        thread=Thread(target=server.serve_forever,daemon=True);thread.start()
        self.addCleanup(server.server_close);self.addCleanup(server.shutdown)
        env=patch.dict(os.environ,{"SSL_CERT_FILE":cert});env.start();self.addCleanup(env.stop)
        self.case=rm05.uid();self.order_id=self.order("DRAFT")
        self.wire.origin="0x"+hashlib.sha256(("doobr.dispute.v1:"+self.t+":"+self.order_id).encode()).hexdigest()
        root=self.f.root
        def secret(name,value):
            p=root/name;p.write_text(value);p.chmod(0o600);return str(p)
        base="https://localhost:"+str(server.server_port)
        cfg=dict(schema="doobr-rm10-configuration/v1",tenant_id=self.t,issuers=owners,
                 keys=dict(envelope=str(root/"manifest"),pin=str(root/"pin"),root_public=str(root/"root"),root_sha256=hashlib.sha256((root/"root").read_bytes()).hexdigest()),
                 evidence=dict(endpoint=base+"/evidence",credential_file=secret("ec","e"*32)),
                 status=dict(endpoint=base+"/status",credential_file=secret("sc","s"*32)),
                 chain=dict(rpc_endpoint=base+"/rpc",chain_id=420,case_registry=CASE_REG,case_code_hash=hashcode(hexdata(CASE_CODE)),
                            ruling_registry=RULE_REG,ruling_code_hash=hashcode(hexdata(RULE_CODE)),domain_id=DOMAIN,origin_component_id=COMPONENT),
                 origin=ORIGIN)
        self.config_path=root/"config";self.config_path.write_text(json.dumps(cfg));self.config_path.chmod(0o600)
        self.tokens={};self.private_actors={}
        lifecycle=SessionLifecycle(connect=self.write,identity=self.identity.identity)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            for role in ("OPERATOR","SAFETY","COMPLIANCE","OTHER"):
                actor=rm05.uid();self.private_actors[role]=actor;subject="private-"+role
                c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,%s,'OPERATOR','ACTIVE')",(self.t,actor,rm04.ISSUER+":"+subject))
                c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
                         VALUES(%s,%s,%s,%s,%s,'fixture',now()+interval '1 hour')""",(self.t,actor,rm05.uid(),"OPERATOR" if role=="OTHER" else role,"incident:"+self.case))
                self.tokens[role]=self.identity.token(changes=dict(tenant_id=self.t,actor_id=actor,sub=subject))
        # Rebind the qualified Identity verifier to this isolated tenant.
        from doobr.signed_authority import CanonicalIdentity
        self.identity.identity=CanonicalIdentity(self.identity.claims,self.identity.status,self.t)
        lifecycle=SessionLifecycle(connect=self.write,identity=self.identity.identity)
        for token in self.tokens.values():lifecycle.enroll(token)
        self.restart()
    def restart(self):
        authority,evidence,chain,ingress=configured(self.config_path,self.t)
        from unittest.mock import Mock
        self.deps=Dependencies(connect=self.connect,issuer=self.identity.identity,readiness=lambda **_:True,
            private_transport=ingress,replay_transport=Mock(),replay_identity=Mock(),
            session_store=BoundSessionStore(self.connect,self.identity.wallet),case_authority=authority,
            arbitration_evidence=evidence,arbitration_chain=chain)
        self.app=make_app(Config(self.t,"private"),self.deps)
    def call(self,path,role,data,**kw):
        raw=json.dumps(data).encode();env=dict(PATH_INFO=path,REQUEST_METHOD="POST",QUERY_STRING="",
            CONTENT_TYPE="application/json",CONTENT_LENGTH=str(len(raw)),HTTP_AUTHORIZATION="Bearer "+self.tokens[role],
            HTTP_ORIGIN=ORIGIN,HTTP_X_CSRF_TOKEN="x"*32,**{"wsgi.input":io.BytesIO(raw)})
        env.update(kw);result=[]
        body=b"".join(self.app(env,lambda s,h:result.append((s,h))))
        self.assertEqual(dict(result[0][1])["Cache-Control"],"no-store")
        return int(result[0][0].split()[0]),json.loads(body)
    def casecall(self,action,role,**data):
        return self.call("/private/v1/cases/"+action,role,dict(case_id=self.case,event_id=rm05.uid(),**data))
    def propose(self,purpose="SAFETY_HOLD"):
        self.assertEqual(self.casecall("propose","OPERATOR",purpose=purpose,proposal_ref="opaque-proposal",evidence_ref="opaque-evidence"),(200,{"status":"PENDING"}))
    def row(self):
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT state,revision FROM doobr_private.console_cases WHERE tenant_id=%s AND case_id=%s",(self.t,self.case))
            state=c.fetchone()
            c.execute("SELECT count(*) FROM doobr_private.case_authority_receipts WHERE tenant_id=%s AND case_id=%s",(self.t,self.case))
            return state,c.fetchone()[0]
    def test_rm10_dual_control_and_restart(self):
        self.propose()
        for role in ("OPERATOR","COMPLIANCE","OTHER"):
            self.assertEqual(self.casecall("approve",role,expected_revision=1)[0],403)
        for mode in ("forged","scope","expired","revoked","outage","no-mfa"):
            self.wire.mode=mode
            self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],403)
            self.assertEqual(self.row(),(("PENDING",1),0))
        self.wire.mode="ok"
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1),(200,{"status":"APPROVED"}))
        self.assertEqual(self.row(),(("APPROVED",2),1))
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],403)
        self.assertEqual(self.casecall("execute","OTHER")[0],403)
        self.assertEqual(self.casecall("execute","SAFETY")[0],403)
        self.wire.mode="withdrawn"
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        self.wire.mode="outage"
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        self.assertEqual(self.row(),(("APPROVED",2),1))
        self.wire.mode="ok";self.restart()
        self.assertEqual(self.casecall("execute","OPERATOR"),(200,{"status":"EXECUTED"}))
        self.assertEqual(self.row(),(("EXECUTED",3),2))
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        self.assertEqual(self.state(self.order_id),("DRAFT",1))
    def test_rm10_compliance_expiry_and_revocation(self):
        self.propose("COMPLIANCE_REVIEW")
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],403)
        self.assertEqual(self.casecall("approve","COMPLIANCE",expected_revision=1)[0],200)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.role_grants SET revoked_at=now() WHERE tenant_id=%s AND actor_id=%s",(self.t,self.private_actors["COMPLIANCE"]))
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.console_cases SET created_at=now()-interval '2 hours',expires_at=now()-interval '1 hour' WHERE tenant_id=%s AND case_id=%s",(self.t,self.case))
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        self.assertEqual(self.casecall("expire","OPERATOR",expected_revision=2),(200,{"status":"EXPIRED"}))
        self.assertEqual(self.row(),(("EXPIRED",3),1))
    def test_rm10_chain_binding_finality_and_recovery(self):
        self.propose("INCIDENT_ESCALATION")
        data=dict(case_id=self.case,order_id=self.order_id,arbitration_case_id=CASE)
        def observe(role="OPERATOR",**extra):
            return self.call("/private/v1/arbitration/observe",role,dict(data,**extra))
        self.assertEqual(observe("SAFETY")[0],403)
        for mode in ("wrong-party","wrong-code","stale-block","outage"):
            self.wire.mode=mode;self.assertEqual(observe()[0],403)
        self.wire.mode="ok"
        status,p=observe();self.assertEqual(status,200);self.assertEqual(p["state"],"OPEN");self.assertFalse(p["financial_authority"])
        self.assertTrue(observe()[1]["replayed"])
        self.assertEqual(observe(order_id=self.order("DRAFT"))[0],403)
        self.wire.block+=1;self.wire.state=2
        self.assertEqual(observe()[1]["state"],"RULED")
        self.wire.block+=1;self.wire.state=1
        self.assertEqual(observe()[0],403)
        self.wire.round=1
        self.assertEqual(observe()[1]["state"],"OPEN")
        self.wire.block+=1;self.wire.state=3
        self.restart()
        status,p=observe();self.assertEqual(status,200);self.assertEqual(p["state"],"FINALIZED");self.assertEqual(p["outcome_code"],1);self.assertFalse(p["financial_authority"])
        self.wire.block-=1;self.assertEqual(observe()[0],403)
        self.wire.block+=2;self.wire.state=2;self.assertEqual(observe()[0],403)
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT count(*) FROM doobr_private.arbitration_observations WHERE tenant_id=%s AND local_case_id=%s",(self.t,self.case))
            self.assertEqual(c.fetchone(),(4,))
            for sql in ("UPDATE doobr_private.arbitration_links SET case_ref=case_ref","DELETE FROM doobr_private.arbitration_observations","UPDATE doobr_private.case_authority_receipts SET proof_digest=proof_digest"):
                with self.assertRaises(InsufficientPrivilege):
                    with db.transaction():c.execute(sql)
        self.assertEqual(self.state(self.order_id),("DRAFT",1))
    def test_rm10_ingress_replay_and_public_denial(self):
        self.wire.mode="ok"
        self.propose()
        self.wire.mode="replay"
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],403)
        self.wire.mode="ok"
        self.assertEqual(self.call("/private/v1/cases/approve","SAFETY",dict(case_id=self.case,event_id=rm05.uid(),expected_revision=1),HTTP_ORIGIN="https://wrong.example")[0],403)
        self.assertEqual(self.call("/private/v1/cases/approve","SAFETY",dict(case_id=self.case,event_id=rm05.uid(),expected_revision=1),HTTP_X_CSRF_TOKEN="")[0],403)
        self.assertEqual(self.row(),(("PENDING",1),0))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            validate_catalog(c);verify_ledger(c,migration_plan());self.assertEqual(len(migration_plan()),20)

    def test_rm10_recover_committed_decision_and_requester_revocation(self):
        self.propose("SAFETY_HOLD")
        def status(role):
            return self.call("/private/v1/cases/status",role,dict(case_id=self.case))
        self.assertEqual(status("OPERATOR"),(200,{"status":"PENDING","revision":1,"expired":False,"financial_authority":False}))
        self.assertEqual(status("SAFETY")[0],200)
        self.assertEqual(status("COMPLIANCE")[0],403)
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.role_grants SET revoked_at=now() WHERE tenant_id=%s AND actor_id=%s",(self.t,self.private_actors["OPERATOR"]))
        self.assertEqual(status("OPERATOR")[0],403)
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],403)
        self.assertEqual(self.row(),(("PENDING",1),0))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.role_grants SET revoked_at=NULL WHERE tenant_id=%s AND actor_id=%s",(self.t,self.private_actors["OPERATOR"]))
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],200)
        self.restart()
        self.assertEqual(status("SAFETY")[1]["status"],"APPROVED")
        self.assertEqual(self.casecall("execute","OPERATOR")[0],200)
        self.restart()
        self.assertEqual(status("OPERATOR"),(200,{"status":"EXECUTED","revision":3,"expired":False,"financial_authority":False}))
        self.assertEqual(self.casecall("execute","OPERATOR")[0],403)
        self.assertEqual(self.row(),(("EXECUTED",3),2))
        self.assertEqual(self.state(self.order_id),("DRAFT",1))
        self.assertEqual(self.call("/private/v1/cases/status","OPERATOR",dict(case_id=rm05.uid()))[0],403)

    def test_rm10_event_receipt_scope_and_upgrade_catalog(self):
        from psycopg.errors import ForeignKeyViolation
        self.propose()
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT event_id,actor_id FROM doobr_private.console_case_events WHERE tenant_id=%s AND case_id=%s",(self.t,self.case))
            event,actor=c.fetchone()
            with self.assertRaises(ForeignKeyViolation):
                with db.transaction():
                    c.execute("""INSERT INTO doobr_private.case_authority_receipts
                        (tenant_id,case_id,event_id,operation,issuer,proof_id,proof_digest,actor_id,binding_digest,recorded_at)
                        VALUES(%s,%s,%s,'REVIEW','fixture',%s,%s,%s,%s,now())""",
                        (self.t,self.case,event,rm05.uid(),"a"*64,self.private_actors["SAFETY"],"b"*64))
                    c.execute("SET CONSTRAINTS ALL IMMEDIATE")
        self.assertEqual(self.row(),(("PENDING",1),0))
        self.assertEqual(self.casecall("approve","SAFETY",expected_revision=1)[0],200)
        self.assertEqual(self.row(),(("APPROVED",2),1))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            validate_catalog(c);verify_ledger(c,migration_plan());self.assertEqual(len(migration_plan()),20)
