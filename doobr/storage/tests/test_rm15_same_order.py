"""One real order across actual local contract state, Verify, signed HTTP,
Compliance, durable identity, Notifications and private Arbitration HTTP.
Externally governed legal facts and signer/provider credentials are synthetic.
"""
import hashlib,io,json,os,ssl,time
from pathlib import Path
from datetime import timedelta,datetime,timezone
from dataclasses import asdict
from threading import Thread
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from urllib.request import Request,urlopen
from urllib.error import HTTPError
from wsgiref.simple_server import make_server,WSGIRequestHandler
from unittest.mock import patch
from psycopg.conninfo import make_conninfo
from doobr.auth import Denied,Permission,authorize
from doobr.admission import admit_prepaid_order
from doobr.canonical_identity_clients import HTTPSJSON,RPC,VerifyCodeEvidence,ChainCredentials,CanonicalCredentialVerifier
from doobr.financial_authority import PayRPC
from doobr.signed_authority import SignedStatus,CanonicalIdentity,CanonicalWallet
from doobr.session_lifecycle import SessionLifecycle,BoundSessionStore,MobileIdentity
from doobr.rm10_authority import Evidence,SignedIngress,CaseAuthority,KINDS
from doobr.rm11_privacy import KMS
from doobr.independent_authority import configured_independent_authorities,KINDS as APPROVAL_KINDS
from doobr.runtime import Config,Dependencies,make_app
from doobr.storage.persistence import connect_checked,runtime_connector
from doobr.storage.tests.test_rm15_unified import Unified
from doobr.storage.tests import test_rm04_authority as rm04,test_rm05_lifecycle as rm05,test_rm06_compliance as rm06,test_rm10_authority as rm10
from doobr.storage.tests.rm15_same_order_chain import TimedLocal,owners,pay_order,BoundPay,arbitration,h,w
from doobr.order_commands import run_command
from doobr.retailer import RetailerClaim
from doobr.audit_verify import verify_chain

ORIGIN="https://private-doobr.example"
def now():return datetime.now(timezone.utc)
def uid():return rm05.uid()

class SameOrder(Unified):
    def order(self,state="DRAFT"):
        o=uid()
        with connect_checked(self.dsn,self.name) as db,db.cursor() as q:
            q.execute("INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id,state) VALUES(%s,%s,%s,%s,%s,%s)",(self.t,o,self.actors["CONSUMER"],self.actors["RETAILER"],self.r,state))
            for role,actor in self.actors.items():
                q.execute("INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at) VALUES(%s,%s,%s,%s,%s,'fixture',now()+interval '1 hour')",(self.t,actor,uid(),"COURIER" if role=="OTHER_COURIER" else role,"order:"+o))
        return o
    def common(self,o,role):
        return dict(connect=self.connect,issuer=self.issuer,store=self.store,token=self.tokens[role],tenant_id=self.t,order_id=o)
    def command(self,o,action,role,rev,cmd=None,authority=None):
        return run_command(connect=self.connect,identity_issuer=self.issuer,session_store=self.store,signed_token=self.tokens[role],tenant_id=self.t,order_id=o,command_id=cmd or uid(),action=action,expected_revision=rev,evidence_ref="synthetic",evidence_authority=authority or self.good)
    def admit(self,o):
        t=now();actor=self.actors["RETAILER"]
        with connect_checked(self.dsn,self.name) as db,db.cursor() as q:
            q.execute("""INSERT INTO doobr_private.retailer_authorizations
                (tenant_id,authorization_id,retailer_id,legal_seller_ref,licence_ref,municipality_ref,retail_site_ref,issuer_ref,evidence_digest,valid_from,valid_until)
                VALUES(%s,%s,%s,'seller','licence','synthetic','shop','issuer',%s,now()-interval '1 day',now()+interval '1 day') ON CONFLICT DO NOTHING""",(self.t,uid(),actor,b"a"*32))
        claim=RetailerClaim(self.t,actor,"seller","licence","synthetic","shop","sha256:proof","issuer",t-timedelta(hours=1),t+timedelta(hours=1),False)
        s=authorize(issuer=self.issuer,store=self.store,signed_token=self.tokens["RETAILER"],tenant_id=self.t,permission=Permission("RETAILER","TRANSITION_ORDER","order:"+o),now=t)
        class Licence:
            def verify_current(inner,claim,at):
                # Controlled legal fact, independently signed credential checked
                # through actual Registry/Identity/Verify before admission.
                return self.approvals["retailer-licensing"].verify_current(claim,at) and self.credential_current()
        return admit_prepaid_order(connect=self.connect,session=s,tenant_id=self.t,order_id=o,retailer_id=actor,region_id=self.r,municipality_ref="synthetic",claim=claim,retailer_order_ref="synthetic-"+o,amount_minor=100,currency="420",proof_digest=b"p"*32,licence_digest=b"a"*32,licensing=Licence(),order_authority=self.approvals["retailer-prepaid"],now=t)
    def endpoint(self):
        owners_map={k:"https://"+k+".authority.example/" for k in KINDS|APPROVAL_KINDS}
        owners_map.update({"status:"+k:v for k,v in list(owners_map.items())})
        patcher=patch.object(rm04,"ISSUERS",dict(rm04.ISSUERS,**owners_map));patcher.start();self.addCleanup(patcher.stop)
        self.f=rm04.Fixture();self.addCleanup(self.f.close)
        self.approval_f=rm04.Fixture();self.addCleanup(self.approval_f.close)
        approval_issuers={k:v for k,v in owners_map.items() if k.removeprefix('status:') in APPROVAL_KINDS}
        self.approval_f.entries=[e for e in self.approval_f.entries if e['purpose'] in approval_issuers];self.approval_f.write(2)
        self.wire=rm10.Wire(self.f,self);self.calls=[];self.mode_authority="ok";self.mode_approval="ok"
        outer=self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def do_POST(self):
                try:
                    if self.headers.get("Authorization")!="Bearer "+"z"*32:raise Denied("credential")
                    q=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                    if outer.mode_authority=="outage":raise Denied("outage")
                    if self.path=="/rpc":
                        if q["method"] not in ("eth_chainId","eth_getBlockByNumber","eth_getCode","eth_call","eth_getTransactionReceipt"):raise Denied("read only")
                        out=outer.chain.request(q)
                    elif self.path=="/status":out=outer.f.reply(q)
                    elif self.path=="/approval-status":out=outer.approval_f.reply(q)
                    elif self.path=="/pay":out=outer.finance.request(q)
                    elif self.path=="/kms":out=outer.kms_fixture.kms(q)
                    elif self.path.startswith("/approval/"):
                        kind=self.path.removeprefix("/approval/")
                        if kind not in APPROVAL_KINDS or q["kind"]!=kind or q["schema"]!="doobr-independent-approval/v1":raise Denied("wrong independent owner")
                        b=q["binding"]
                        if kind=="retailer-prepaid":
                            proof=outer.finance.verify_prepaid(seller_ref=b["seller_ref"],order_ref=b["order_ref"],at=datetime.fromisoformat(q["observed_at"]))
                            result=asdict(proof);result["verified_at"]=proof.verified_at.isoformat()
                        else:
                            if b["tenant_id"]!=outer.t or (kind!="retailer-licensing" and b["order_id"]!=outer.order_id):raise Denied("scope")
                            if kind=="retailer-licensing" and b["retailer_id"]!=outer.actors["RETAILER"]:raise Denied("retailer")
                            result={"approved":outer.mode_approval!="deny"}
                        request=dict(q)
                        if outer.mode_approval=="substitution":request["challenge"]="invalid"
                        out={"signed_evidence":outer.approval_f.sign(kind,dict(request=request,active=True,revoked=False,result=result,exp=int(time.time())+25))}
                    elif self.path=="/case":
                        if q["kind"]=="arbitration-binding":
                            b=q["binding"];chain=b["chain_binding"]
                            if (b["tenant_id"],b["order_id"],b["consumer_id"],b["retailer_id"],chain["claimant_wallet"],chain["respondent_wallet"])!=(outer.t,outer.order_id,outer.actors["CONSUMER"],outer.actors["RETAILER"],outer.ctx["payer"],outer.ctx["merchant"]):raise Denied("party binding")
                        out=outer.wire.evidence(q)
                    else:raise Denied("endpoint")
                    outer.calls.append(self.path)
                    raw=json.dumps(out).encode()
                    self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(raw)));self.end_headers();self.wfile.write(raw)
                except Exception:self.send_error(503)
        self.server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        cert=Path(os.environ["RM15_AUTH_CERT"]);key=Path(os.environ["RM15_AUTH_KEY"])
        self.ctx_tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);self.ctx_tls.load_cert_chain(cert,key)
        self.server.socket=self.ctx_tls.wrap_socket(self.server.socket,server_side=True)
        Thread(target=self.server.serve_forever,daemon=True).start()
        self.addCleanup(self.server.server_close);self.addCleanup(self.server.shutdown)
        trust=Path(self.tmp.name)/"all-authority-ca.pem"
        trust.write_bytes(Path(os.environ["SSL_CERT_FILE"]).read_bytes()+cert.read_bytes())
        env=patch.dict(os.environ,{"SSL_CERT_FILE":str(trust)});env.start();self.addCleanup(env.stop)
        self.base="https://localhost:"+str(self.server.server_port)
        self.status=SignedStatus(self.f.claims,self.transport("/status").request)
        self.issuer=CanonicalIdentity(self.f.claims,self.status,self.t)
        self.store=BoundSessionStore(self.connect,CanonicalWallet(self.f.claims,self.status))
        self.evidence=Evidence(self.f.claims,self.status,self.transport("/case"))
        root=self.approval_f.root
        secret=root/"secret";secret.write_text("z"*32);secret.chmod(0o600)
        def target(path):return dict(endpoint=self.base+path,credential_file=str(secret))
        cfg=dict(schema="doobr-independent-authorities/v1",issuers=approval_issuers,
                 keys=dict(envelope=str(root/"manifest"),pin=str(root/"pin"),root_public=str(root/"root"),root_sha256=hashlib.sha256((root/"root").read_bytes()).hexdigest()),
                 status=target("/approval-status"),endpoints={k:target("/approval/"+k) for k in APPROVAL_KINDS})
        manifest=root/"configured.json";manifest.write_text(json.dumps(cfg));manifest.chmod(0o600)
        self.approvals=configured_independent_authorities(manifest)
        self.assertEqual(set(self.approvals),APPROVAL_KINDS)
        self.connect.privacy_keys=KMS(self.transport("/kms"))
        with connect_checked(self.dsn,self.name) as db,db.cursor() as q:
            q.execute("CREATE ROLE doobr_ci_rm15_identity LOGIN PASSWORD 'ci-only-password' NOINHERIT NOSUPERUSER NOBYPASSRLS")
            q.execute("GRANT doobr_identity_writer TO doobr_ci_rm15_identity")
            for role,actor in self.actors.items():
                q.execute("UPDATE doobr_private.actors SET identity_ref=%s WHERE tenant_id=%s AND actor_id=%s",(rm04.ISSUER+":rm15-"+role,self.t,actor))
        writer=runtime_connector(make_conninfo(self.dsn,user="doobr_ci_rm15_identity"),self.name,identity_writer=True)
        self.lifecycle=SessionLifecycle(connect=writer,identity=self.issuer)
        self.tokens={}
        for role,actor in self.actors.items():
            token=self.f.token(changes=dict(tenant_id=self.t,actor_id=actor,sub="rm15-"+role))
            self.lifecycle.enroll(token);self.tokens[role]=token
    def transport(self,path):
        return HTTPSJSON(self.base+path,authorization="Bearer "+"z"*32,timeout=10,limit=2097152)
    def credential(self):
        c=self.chain;v=self.ctx
        material=json.loads(Path(os.environ["RM15_IDENTITY_BUILD"]).read_text())
        # Independent pinned compiler produced creation bytecode, deployed by
        # the test driver. Verify independently recompiles the exact sources.
        identity=c.send(c.gov,None,material["creation"]+w(c.gov).hex())["contractAddress"]
        component=h("420/APP/IDENTITY_CREDENTIALS")
        v["register"](component,identity)
        p=dict(credential_id=h("rm15 credential:"+self.order_id),subject_profile=h("rm15 profile:"+self.actors["CONSUMER"]),issuer_id=h("rm15 issuer"),credential_type=h("rm15 proof type"),claim_hash=h("rm15 claim:"+self.order_id))
        c.invoke(v["payer"],identity,"createProfile(bytes32,bytes32)",p["subject_profile"],h("profile metadata"))
        c.invoke(c.gov,identity,"setIssuer(bytes32,address,bytes32,bool)",p["issuer_id"],c.accounts[8],h("issuer metadata"),1)
        c.invoke(c.accounts[8],identity,"issueCredential(bytes32,bytes32,bytes32,bytes32,bytes32,uint64)",p["credential_id"],p["issuer_id"],p["subject_profile"],p["credential_type"],p["claim_hash"],c.timestamp()+1800)
        c.finalize()
        url=os.environ["RM15_VERIFY_URL"];body=json.dumps(dict(chainId=420,address=identity,publishSource=True,submission=material["submission"])).encode()
        with urlopen(Request(url+"/v1/verify/submissions",data=body,headers={"Content-Type":"application/json"}),context=ssl.create_default_context(),timeout=30) as response:
            assert response.status==201
            record=json.load(response)
        assert record["integration"]["verificationClass"]=="FULL_MATCH",record["record"]["classification"]
        assert not record["integration"]["canonical"] and not record["integration"]["registryAuthority"] and not record["integration"]["walletAuthority"]
        self.credential_chain=ChainCredentials(rpc=RPC(self.transport("/rpc")),verify=VerifyCodeEvidence(HTTPSJSON(url)),chain_id=420,registry_address=v["registry"],registry_hash=c.codehash(v["registry"]),component_id=component,identity_address=identity,identity_hash=c.codehash(identity),verify_record_hash=record["record"]["recordHash"],max_age=300)
        self.credential_verifier=CanonicalCredentialVerifier(self.f.claims,self.status,self.credential_chain)
        self.credential_args=dict(tenant_id=self.t,actor_id=self.actors["CONSUMER"],subject_ref="rm15-CONSUMER",**p)
        self.credential_token=self.f.sign("credential",dict(self.credential_args,sub="rm15-CONSUMER",revoked=False))
        assert self.credential_current()
        with self.assertRaises(Denied):self.credential_verifier.verify(self.credential_token,at=now(),**dict(self.credential_args,claim_hash=h("wrong")))
        self.identity_contract=identity
        print("RM15_ACTUAL_IDENTITY_VERIFY_CREDENTIAL_PASS")
    def credential_current(self):
        result=self.credential_verifier.verify(self.credential_token,at=now(),**self.credential_args)
        return result["code_evidence_only"] is True and result["policy_authorized"] is False
    def http(self,path,data,role="OPERATOR",origin=ORIGIN):
        raw=json.dumps(data).encode()
        req=Request(self.private_url+path,data=raw,headers={"Content-Type":"application/json","Authorization":"Bearer "+self.tokens[role],"Origin":origin,"X-CSRF-Token":"x"*32})
        try:
            with urlopen(req,context=ssl.create_default_context(),timeout=10) as response:return response.status,json.load(response)
        except HTTPError as exc:return exc.code,json.load(exc)
    def private_app(self,chain):
        deps=Dependencies(connect=self.connect,issuer=self.issuer,readiness=lambda **_:True,session_store=self.store,
            private_transport=SignedIngress(self.t,self.evidence,ORIGIN),replay_transport=SignedIngress(self.t,self.evidence,ORIGIN),
            replay_identity=MobileIdentity(self.issuer,self.store),case_authority=CaseAuthority(self.evidence),arbitration_evidence=self.evidence,arbitration_chain=chain)
        class Quiet(WSGIRequestHandler):
            def log_message(self,*args):pass
        server=make_server("127.0.0.1",0,make_app(Config(self.t,"private"),deps),handler_class=Quiet)
        server.socket=self.ctx_tls.wrap_socket(server.socket,server_side=True)
        Thread(target=server.serve_forever,daemon=True).start()
        self.addCleanup(server.server_close);self.addCleanup(server.shutdown)
        self.private_url="https://localhost:"+str(server.server_port)
    def test_same_order_actual_contracts_and_http(self):
        super().verified()
        self.chain=TimedLocal();self.ctx=owners(self.chain)
        self.order_id=self.order()
        chain,snapshot=pay_order(self.chain,self.ctx,self.t,self.order_id)
        self.finance=BoundPay(chain,snapshot,self.t,self.order_id,self.actors["CONSUMER"],self.actors["RETAILER"])
        self.addCleanup(self.finance.close)
        self.endpoint()
        self.finance.chain.rpc=PayRPC(self.transport("/rpc"))
        self.finance.authority.transport=self.transport("/pay")
        self.connect.financial_authority=self.finance.authority
        self.credential()
        class Guard:
            def approve(inner,**kw):
                if (kw["tenant_id"],kw["order_id"])!=(self.t,self.order_id):raise Denied("same-order authority substitution")
                if "package_seal_ref" in kw:kind="custody-evidence"
                elif "policy_ref" in kw:kind="return-approval"
                elif "state" in kw:kind="order-transition"
                else:kind="courier-eligibility"
                return self.credential_current() and self.approvals[kind].approve(**kw)
        self.good=Guard()
        o=self.order_id
        self.mode_authority="outage"
        with self.assertRaises(Denied):self.admit(o)
        self.assertEqual(self.state(o),("DRAFT",1))
        self.mode_authority="ok"
        self.mode_approval="substitution"
        with self.assertRaises(Denied):self.admit(o)
        self.assertEqual(self.state(o),("DRAFT",1))
        self.mode_approval="ok"
        self.admit(o)
        self.assertEqual(self.state(o),("ELIGIBILITY_PENDING",2))
        self.assertEqual(self.count("financial_observations",o),1)
        self.mode_approval="deny"
        with self.assertRaises(Denied):self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2)
        self.assertEqual(self.state(o),("ELIGIBILITY_PENDING",2))
        self.mode_approval="ok"
        cmd=uid();self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2,cmd)
        self.assertTrue(self.command(o,"APPROVE_ELIGIBILITY","OPERATOR",2,cmd).replay)
        with self.connect() as db,db.cursor() as q:
            q.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            q.execute("SELECT event_id FROM doobr_private.event_outbox WHERE order_id=%s AND command_id=%s",(o,cmd))
            event=str(q.fetchone()[0])
        self.adapter=self.actual_notifications();self.at=now()+timedelta(seconds=1)
        self.assertEqual(self.dispatch(),"PENDING");self.advance()
        self.adapter=self.actual_notifications()
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertEqual(self.state_event(event)[0],("DELIVERED",2,None))
        self.assertEqual(len(self.state_event(event)[1]),1)
        self.command(o,"READY_PICKUP","RETAILER",3)
        offer=self.make_offer(o,rev=4);self.accept(o,offer)
        self.kms_fixture.mode="outage"
        with self.assertRaises(Denied):self.pickup(o,rev=6)
        self.assertEqual(self.state(o),("ASSIGNED",6))
        self.kms_fixture.mode="ok";self.pickup(o,rev=6)
        self.command(o,"START_TRANSIT","COURIER",7);self.command(o,"START_HANDOFF","COURIER",8)
        self.pickup(o,rev=9,action="DELIVER");self.assertEqual(self.state(o),("DELIVERED",10))
        # Dispute references the SAME delivered order; no financial effects
        # are delegated to DOOBr, even when the ruling is finalized.
        self.command(o,"DISPUTE","OPERATOR",10)
        self.assertEqual(self.state(o),("DISPUTED",11))
        chain,case,ruling,resolver=arbitration(self.chain,self.ctx,self.t,o)
        chain.rpc=RPC(self.transport("/rpc"))
        self.case=uid()
        with connect_checked(self.dsn,self.name) as db,db.cursor() as q:
            q.execute("INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at) VALUES(%s,%s,%s,'OPERATOR',%s,'fixture',now()+interval '1 hour')",(self.t,self.actors["OPERATOR"],uid(),"incident:"+self.case))
        self.private_app(chain)
        self.assertEqual(self.http("/private/v1/cases/propose",dict(case_id=self.case,event_id=uid(),purpose="INCIDENT_ESCALATION",proposal_ref=uid(),evidence_ref=uid())),(200,{"status":"PENDING"}))
        data=dict(case_id=self.case,order_id=o,arbitration_case_id=case)
        def observe(**changes):return self.http("/private/v1/arbitration/observe",dict(data,**changes))
        self.assertEqual(observe(order_id=self.order())[0],403)
        status,p=observe();self.assertEqual((status,p["state"],p["financial_authority"]),(200,"OPEN",False))
        self.assertTrue(observe()[1]["replayed"])
        sig="submitRuling(bytes32,uint32,bytes32,bytes32,bytes32)"
        self.chain.invoke(self.chain.accounts[9],ruling,sig,case,1,h("ruling"),h("remedy"),0,ok=False)
        self.chain.invoke(resolver,ruling,sig,case,1,h("ruling"),h("remedy"),0)
        self.chain.finalize()
        self.assertEqual(observe()[1]["state"],"RULED")
        # Mine past the actual appeal deadline, still within the historical
        # test clock; no time manipulation of DOOBr or signer clocks.
        self.chain.call("anvil_mine",["0xb","0x1"])
        self.chain.invoke(self.chain.gov,ruling,"finalizeRuling(bytes32)",case)
        self.chain.finalize()
        self.private_app(chain)
        status,p=observe();self.assertEqual((status,p["state"],p["financial_authority"]),(200,"FINALIZED",False))
        with self.connect() as db,db.cursor() as q:
            q.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            q.execute("""SELECT f.payment_ref,a.case_ref,f.snapshot->>'invoice_id',f.snapshot->>'contribution_id'
              FROM doobr_private.financial_observations f JOIN doobr_private.arbitration_links a USING(tenant_id,order_id)
              WHERE f.tenant_id=%s AND f.order_id=%s""",(self.t,o))
            self.assertEqual(q.fetchone(),(snapshot["payment_ref"],case,snapshot["invoice_id"],snapshot["contribution_id"]))
            q.execute("SELECT count(*) FROM doobr_private.arbitration_observations WHERE local_case_id=%s",(self.case,))
            self.assertEqual(q.fetchone(),(3,))
        self.assertEqual(self.state(o),("DISPUTED",11))
        self.assertEqual(self.count("financial_observations",o),1)
        self.chain.invoke(self.chain.accounts[8],self.identity_contract,"revokeCredential(bytes32)",self.credential_args["credential_id"])
        self.chain.finalize()
        with self.assertRaises(Denied):self.credential_current()
        claims=self.f.claims.verify(self.tokens["OPERATOR"],"identity",now())
        self.f.revoked.add(("identity",claims["jti"]))
        self.assertEqual(observe()[0],403)
        # Admission and dispatch have separate journals; the seven order commands
        # are the exact operation_audit chain population for this journey.
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],7)
        with self.connect() as db,db.cursor() as q:
            q.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            q.execute("SELECT action FROM doobr_private.order_commands WHERE tenant_id=%s AND order_id=%s ORDER BY applied_revision",(self.t,o))
            self.assertEqual([x[0] for x in q.fetchall()],["APPROVE_ELIGIBILITY","READY_PICKUP","PICKUP","START_TRANSIT","START_HANDOFF","DELIVER","DISPUTE"])
        for path in ("/rpc","/pay","/status","/case","/kms","/approval/retailer-licensing","/approval/retailer-prepaid","/approval/order-transition","/approval/courier-eligibility","/approval/custody-evidence"):self.assertIn(path,self.calls)
        print("RM15_UNIFIED_JOURNEYS_PASS: SAME_ORDER actual financial allocation and Vault receipt, Verify and credential issue/revocation, durable sessions, Compliance, Notifications, authenticated Arbitration finality and cross-order rejection")
