"""RM12 loopback-only test harness for actual private runtime and browser.
All actors, keys, grants and authority decisions are isolated synthetic fixtures.
Never deploy this harness or expose its control endpoint/fixture file.
"""
import hashlib
import json
import os
import secrets
import ssl
import time
from pathlib import Path
from wsgiref.simple_server import make_server
from doobr.runtime import Config,make_app,QuietHandler,BoundedServer
from doobr.session_lifecycle import SessionLifecycle
from doobr.storage.persistence import connect_checked
from doobr.storage.tests import test_rm10_authority as rm10
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests import test_rm04_authority as rm04

ORIGIN="https://localhost:8769"
CSRF=secrets.token_hex(32)

def grant(f,actor,role,resource):
    with connect_checked(f.dsn,f.name) as db,db.cursor() as c:
        c.execute("""INSERT INTO doobr_private.role_grants(tenant_id,actor_id,grant_id,role,resource_ref,granted_by,expires_at)
            VALUES(%s,%s,%s,%s,%s,'rm12-fixture',now()+interval '1 hour')""",(f.t,actor,rm05.uid(),role,resource))

def add_identity(f,role,actor):
    subject="rm12-"+role
    with connect_checked(f.dsn,f.name) as db,db.cursor() as c:
        c.execute("UPDATE doobr_private.actors SET identity_ref=%s WHERE tenant_id=%s AND actor_id=%s",
                  (rm04.ISSUER+":"+subject,f.t,actor))
    token=f.identity.token(changes={"tenant_id":f.t,"actor_id":actor,"sub":subject})
    SessionLifecycle(connect=f.write,identity=f.identity.identity).enroll(token)
    return token

def setup(f):
    # Actual repository lifecycle writers create an offer and assignment.
    assigned=f.order("RETAILER_READY");offered=f.order("RETAILER_READY")
    offer_a=f.make_offer(assigned);f.make_offer(offered);f.accept(assigned,offer_a)
    own=f.order();ungranted=f.order()
    cancelled=f.order();f.command(cancelled,"CANCEL","CONSUMER",1)
    # Synthetic foreign owner in the same tenant plus a separate tenant.
    foreign=rm05.uid();foreign_actor=rm05.uid();foreign_tenant=rm05.uid()
    with connect_checked(f.dsn,f.name) as db,db.cursor() as c:
        c.execute("INSERT INTO doobr_private.actors(tenant_id,actor_id,identity_ref,kind,state) VALUES(%s,%s,'foreign-consumer','CONSUMER','ACTIVE')",(f.t,foreign_actor))
        c.execute("INSERT INTO doobr_private.delivery_orders(tenant_id,order_id,consumer_id,retailer_id,region_id) VALUES(%s,%s,%s,%s,%s)",(f.t,foreign,foreign_actor,f.actors["RETAILER"],f.r))
        c.execute("INSERT INTO doobr_private.tenants(tenant_id,label) VALUES(%s,'foreign-tenant')",(foreign_tenant,))
    tokens=dict(f.tokens)
    for role in ("CONSUMER","COURIER","RETAILER","OTHER_COURIER"):
        tokens[role]=add_identity(f,role,f.actors[role])
    for order in (assigned,offered,own,cancelled,foreign):
        grant(f,f.actors["CONSUMER"],"CONSUMER","order:"+order)
    for order in (assigned,offered,cancelled):
        grant(f,f.actors["RETAILER"],"RETAILER","order:"+order)
    for order in (assigned,offered):
        grant(f,f.actors["COURIER"],"COURIER","order:"+order)
        grant(f,f.actors["OTHER_COURIER"],"COURIER","order:"+order)
    grant(f,f.actors["COURIER"],"COURIER","courier:"+f.actors["COURIER"])
    grant(f,f.private_actors["OPERATOR"],"OPERATOR","operations:"+f.t)
    # An operator can have a separate reviewer grant but must never approve own proposal.
    grant(f,f.private_actors["OPERATOR"],"SAFETY","incident:"+f.case)
    compliance=rm05.uid()
    for role in ("OPERATOR","COMPLIANCE"):
        grant(f,f.private_actors[role],role,"incident:"+compliance)
    result=f.call("/private/v1/cases/propose","OPERATOR",dict(case_id=compliance,event_id=rm05.uid(),purpose="COMPLIANCE_REVIEW",proposal_ref=rm05.uid(),evidence_ref=rm05.uid()))
    if result!=(200,{"status":"PENDING"}):raise AssertionError("fixture compliance proposal failed")
    return tokens,dict(assigned=assigned,offered=offered,own=own,ungranted=ungranted,cancelled=cancelled,foreign=foreign,foreign_tenant=foreign_tenant,case=f.case,compliance=compliance,canonical_order=f.order_id)

def main():
    rm10.Database.setUpClass()
    f=rm10.Database("test_rm10_dual_control_and_restart")
    f.setUp()
    try:
        tokens,ids=setup(f)
        # Generate a cryptographically authentic but already expired credential.
        n=int(time.time())
        tokens["EXPIRED"]=f.identity.token(changes={"tenant_id":f.t,"actor_id":f.actors["CONSUMER"],"sub":"rm12-CONSUMER","iat":n-90,"nbf":n-90,"exp":n-5})
        cfg=json.loads(f.config_path.read_text());cfg["origin"]=ORIGIN;f.config_path.write_text(json.dumps(cfg))
        f.restart()
        # The independent test ingress must validate the supplied CSRF context and
        # credential digest. It returns actual signed, challenge-bound evidence.
        allowed={hashlib.sha256(t.encode()).hexdigest() for t in tokens.values()}
        csrf_digest=hashlib.sha256(CSRF.encode()).hexdigest()
        original=f.wire.evidence
        def evidence(q):
            if q["kind"]=="private-ingress":
                b=q["binding"]
                if b["token_digest"] not in allowed or b["csrf_digest"]!=csrf_digest or b["origin"]!=ORIGIN:
                    raise ValueError("unapproved fixture context")
            return original(q)
        f.wire.evidence=evidence
        ready={"value":True};f.deps.readiness=lambda **_:ready["value"]
        private=make_app(Config(f.t,"private"),f.deps)
        public=make_app(Config(f.t,"api"),f.deps)
        control=secrets.token_hex(32)
        def app(env,start):
            path=env.get("PATH_INFO")
            if path=="/__rm12_control":
                if env.get("REQUEST_METHOD")!="POST" or env.get("HTTP_X_RM12_CONTROL")!=control:
                    start("403 Forbidden",[("Content-Length","0")]);return [b""]
                try:
                    body=json.loads(env["wsgi.input"].read(int(env["CONTENT_LENGTH"])))
                    action=body["action"]
                    if action=="outage":ready["value"]=False
                    elif action=="recover":ready["value"]=True
                    elif action=="revoke-consumer-grant":
                        with connect_checked(f.dsn,f.name) as db,db.cursor() as c:
                            c.execute("UPDATE doobr_private.role_grants SET revoked_at=now() WHERE tenant_id=%s AND actor_id=%s AND resource_ref=%s AND revoked_at IS NULL",(f.t,f.actors["CONSUMER"],"order:"+ids["own"]))
                    elif action=="revoke-courier-device":
                        SessionLifecycle(connect=f.write,identity=f.identity.identity).revoke(tokens["OTHER_COURIER"],device=True)
                    elif action=="wrong-mfa":f.wire.mode="no-mfa"
                    elif action=="restore-mfa":f.wire.mode="ok"
                    else:raise ValueError()
                except Exception:
                    start("400 Bad Request",[("Content-Length","0")]);return [b""]
                start("204 No Content",[("Cache-Control","no-store")]);return [b""]
            # Public listener cannot serve private HTML or dashboard data; use a
            # distinct test-only prefix to exercise the actual public route table.
            if path.startswith("/__rm12_public/"):
                env=dict(env,PATH_INFO=path[len("/__rm12_public"):]);return public(env,start)
            return private(env,start)
        context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        context.load_cert_chain(os.environ["RM10_TEST_CERT"],os.environ["RM10_TEST_KEY"])
        server=make_server("127.0.0.1",8769,app,server_class=BoundedServer,handler_class=QuietHandler)
        server.socket=context.wrap_socket(server.socket,server_side=True)
        path=Path(os.environ["RM12_FIXTURE"])
        with os.fdopen(os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),"w") as out:
            json.dump(dict(tokens=tokens,csrf=CSRF,ids=ids,control=control,proposal=rm05.uid(),evidence=rm05.uid(),case_ref=rm10.CASE),out)
        print("RM12 loopback HTTPS fixture ready; actual runtime and signed authority",flush=True)
        server.serve_forever()
    finally:f.doCleanups()

if __name__=="__main__":main()
