"""Synthetic, actual Go HTTP signer + actual DOOBr PostgreSQL execution.
No regulated goods, real credentials, legal decisions or financial execution.
"""
import os
import json
import subprocess
import sys
import ssl
import secrets
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timedelta
from types import SimpleNamespace
from psycopg.conninfo import make_conninfo
from pathlib import Path

from doobr.auth import Denied
from doobr.compliance_policy import bind_connector, ComplianceTrust
from doobr.compliance_transport import ComplianceHTTP, ScopedCredentialFile
from doobr.storage.persistence import connect_checked, runtime_connector
from doobr.storage.tests.test_rm06_compliance import RM06, Keys, gate, uid, now, FixtureKMSWire
from doobr.rm11_privacy import KMS
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.returns import transition_return

CONTROL=Path(os.environ["R09_CONTROL"])
def mode(value):
    # Replace, never expose a partial control value to the synthetic issuer.
    tmp=CONTROL.with_suffix(".tmp");tmp.write_text(value);tmp.replace(CONTROL)

class RecordedTransport:
    def __init__(self):
        origin=os.environ["R09_ORIGIN"]
        self.http=ComplianceHTTP(origin+"/api/v1/doobr/decision",approved_origin=origin,audience="doobr",
            credentials=ScopedCredentialFile(os.environ["R09_TOKEN"],origin,"doobr"),
            context=ssl.create_default_context(cafile=os.environ["R09_CERT"]))
        self.lock=threading.Lock();self.records=[]
    def request(self,r):
        response=self.http.request(r)
        with self.lock:self.records.append((dict(r),response))
        return response

class R09(RM06):
    def verified(self,entry="API"):
        mode("allow")
        super().verified(entry)
        self.realkeys=Keys(Path(os.environ["R09_RECEIPT_KEY"]).read_bytes());self.addCleanup(self.realkeys.close)
        self.remote=RecordedTransport()
        self.gate.trust=self.realkeys.trust;self.gate.transport=self.remote
    def reconnect(self):
        privacy=self.connect.privacy_keys
        self.remote=RecordedTransport();self.gate=gate(self.realkeys,self.remote,self.gate.entry)
        self.connect=bind_connector(self.raw_connect,self.gate)
        self.connect.financial_authority=self.finance.authority;self.connect.privacy_keys=privacy
    def receipts(self,o):
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("""SELECT receipt_digest,prior_receipt_digest,sequence,revocation_epoch,action,sale_halted
                FROM doobr_private.compliance_receipts WHERE order_id=%s AND mutates_order
                ORDER BY expected_revision""",(o,))
            rows=c.fetchall()
        prev="0"*64
        for row in rows:self.assertEqual(row[1],prev);prev=row[0]
        self.assertEqual(len({r[0] for r in rows}),len(rows))
        return rows
    def test_forward_amendment_concurrency_restart(self):
        self.verified()
        o=self.verified_assigned();self.pickup(o,rev=6)
        self.assertEqual(self.state(o),("PICKED_UP",7))
        request,response=self.remote.records[-1]
        # Existing receipts expire and exact challenge replay never reissues.
        with self.assertRaises(Denied):self.gate.verify(response,request,now()+timedelta(seconds=30))
        with self.assertRaises(Denied):self.remote.http.request(request)
        forged=dict(request,action="START_TRANSIT",stage="DISPATCH",state="PICKED_UP",expected_revision=7,
            actor_id=self.actors["OTHER_COURIER"],prior_receipt_digest=self.receipts(o)[-1][0],
            idempotency_key=uid(),challenge=secrets.token_hex(32))
        with self.assertRaises(Denied):self.remote.http.request(forged)
        for setting in ("carrier-revoked","retailer-revoked","outage"):
            mode(setting)
            with self.subTest(setting=setting),self.assertRaises(Denied):self.command(o,"START_TRANSIT","COURIER",7)
            self.assertEqual(self.state(o),("PICKED_UP",7));self.assertEqual(len(self.receipts(o)),6)
        mode("amended")
        self.command(o,"START_TRANSIT","COURIER",7)
        self.assertEqual(self.receipts(o)[-1][2:4],(8,4))
        # A previously valid policy cannot roll the order/publication back.
        mode("allow")
        with self.assertRaises(Denied):self.command(o,"START_HANDOFF","COURIER",8)
        self.assertEqual(self.state(o),("IN_TRANSIT",8))
        mode("amended");cmd=uid()
        def attempt(_):
            try:return self.command(o,"START_HANDOFF","COURIER",8,cmd)
            except Denied:return None
        with ThreadPoolExecutor(max_workers=3) as pool:results=list(pool.map(attempt,range(3)))
        self.assertEqual(sum(v is not None and not v.replay for v in results),1)
        self.assertEqual(self.state(o),("HANDOFF_PENDING",9))
        self.reconnect()
        self.assertTrue(self.command(o,"START_HANDOFF","COURIER",8,cmd).replay)
        self.assertEqual(len(self.remote.records),0)
        self.pickup(o,rev=9,action="DELIVER")
        self.command(o,"CLOSE","OPERATOR",10)
        self.assertEqual(self.state(o),("CLOSED",11))
        rows=self.receipts(o);self.assertEqual(len(rows),10)
        self.assertEqual([r[2] for r in rows],[7]*6+[8]*4)
        self.assertFalse(any(r[5] for r in rows))
        self.assertEqual(self.count("custody_evidence",o),2)
    def test_refused_secure_return_independent_safety(self):
        self.verified()
        o=self.transit();self.assertEqual(self.state(o),("HANDOFF_PENDING",9))
        mode("amended-carrier-revoked")
        with self.assertRaises(Denied):self.pickup(o,rev=9,action="DELIVER")
        deadline=now()+timedelta(hours=1)
        def ret(action,role,rev,cmd=None,event=None):
            return transition_return(**self.common(o,role),command_id=cmd or uid(),event_id=event or uid(),
                action=action,expected_revision=rev,reason="NO_SHOW",policy_ref="synthetic",
                deadline_at=deadline,proof_ref="synthetic",authority=self.good,encrypt=rm05.encrypt)
        mode("amended-safety-denied")
        with self.assertRaises(Denied):ret("FAIL_DELIVERY","COURIER",9)
        self.assertEqual(self.state(o),("HANDOFF_PENDING",9))
        mode("amended-carrier-revoked")
        ret("FAIL_DELIVERY","COURIER",9)
        self.assertEqual(self.state(o),("DELIVERY_FAILED",10))
        with self.assertRaises(Denied):self.pickup(o,rev=10,action="DELIVER")
        ret("REQUIRE_RETURN","OPERATOR",10)
        self.assertEqual(self.state(o),("RETURN_REQUIRED",11))
        mode("outage")
        with self.assertRaises(Denied):ret("RETURN","COURIER",11)
        self.assertEqual(self.state(o),("RETURN_REQUIRED",11))
        self.reconnect();mode("amended-carrier-revoked")
        with self.assertRaises(Denied):ret("RETURN","OTHER_COURIER",11)
        ret("RETURN","COURIER",11)
        cmd,event=uid(),uid()
        ret("RECONCILE","OPERATOR",12,cmd,event)
        self.reconnect()
        self.assertTrue(ret("RECONCILE","OPERATOR",12,cmd,event)["replay"])
        self.assertEqual(self.state(o),("RECONCILED",13))
        rows=self.receipts(o);self.assertEqual(len(rows),12)
        self.assertEqual([r[4] for r in rows[-4:]],["FAIL_DELIVERY","REQUIRE_RETURN","RETURN","RECONCILE"])
        self.assertTrue(all(r[5] and r[2:4]==(8,4) for r in rows[-4:]))
        self.assertEqual(self.count("return_events",o),4)

    def test_cold_process_return_recovery(self):
        self.verified()
        o=self.transit()
        mode("amended-carrier-revoked")
        deadline=now()+timedelta(hours=1)
        def ret(action,role,rev):
            return transition_return(**self.common(o,role),command_id=uid(),event_id=uid(),
                action=action,expected_revision=rev,reason="NO_SHOW",policy_ref="synthetic",
                deadline_at=deadline,proof_ref="synthetic",authority=self.good,encrypt=rm05.encrypt)
        ret("FAIL_DELIVERY","COURIER",9);ret("REQUIRE_RETURN","OPERATOR",10)
        self.assertEqual(self.state(o),("RETURN_REQUIRED",11))
        self.assertTrue(self.receipts(o)[-1][5])
        trust=self.realkeys.trust
        def fresh_process(action,role,revision,command,event):
            payload=dict(tenant=self.t,order=o,role=role,actor=self.actors[role],action=action,
                revision=revision,command=command,event=event,deadline=deadline.isoformat(),
                trust={k:str(getattr(trust,k)) for k in ("envelope","pin","root_public","root_sha256")})
            child=subprocess.run([sys.executable,__file__,"--recovery-child"],input=json.dumps(payload),
                text=True,capture_output=True,timeout=30)
            self.assertEqual(child.returncode,0,child.stderr+child.stdout)
            return json.loads(child.stdout)
        # Each process starts without the parent's gate, connector, session,
        # KMS object, Python command objects or in-memory receipt cache.
        first=fresh_process("RETURN","COURIER",11,uid(),uid())
        self.assertEqual(first,{"state":"RETURNED","revision":12,"replay":False,"requests":2})
        self.assertEqual(self.state(o),("RETURNED",12))
        command,event=uid(),uid()
        second=fresh_process("RECONCILE","OPERATOR",12,command,event)
        self.assertEqual(second,{"state":"RECONCILED","revision":13,"replay":False,"requests":2})
        mode("outage")
        replay=fresh_process("RECONCILE","OPERATOR",12,command,event)
        self.assertEqual(replay,{"state":"RECONCILED","revision":13,"replay":True,"requests":0})
        rows=self.receipts(o);self.assertEqual(len(rows),12)
        self.assertTrue(all(r[5] for r in rows[-4:]))
        self.assertEqual(self.count("return_events",o),4)
        print("COMP_R09_COLD_PROCESS_RECOVERY_PASS")

def recovery_child():
    q=json.load(sys.stdin)
    trust=ComplianceTrust(**q["trust"])
    transport=RecordedTransport()
    bound=bind_connector(runtime_connector(make_conninfo(os.environ["RM05_ADMIN_DSN"],
        user="doobr_ci_rm05"),"doobr_rm05"),gate(SimpleNamespace(trust=trust),transport))
    bound.privacy_keys=KMS(FixtureKMSWire())
    issuer=rm05.Issuer();store=rm05.Store(q["tenant"],{q["role"]:q["actor"]});store.resources.append(q["order"])
    result=transition_return(connect=bound,issuer=issuer,store=store,token=q["role"],tenant_id=q["tenant"],
        order_id=q["order"],command_id=q["command"],event_id=q["event"],action=q["action"],
        expected_revision=q["revision"],reason="NO_SHOW",policy_ref="synthetic",
        deadline_at=datetime.fromisoformat(q["deadline"]),proof_ref="synthetic",
        authority=rm05.Authority(),encrypt=rm05.encrypt)
    result["requests"]=len(transport.records);print(json.dumps(result))

if __name__=="__main__":
    if sys.argv[1:]==["--recovery-child"]:
        recovery_child()
        raise SystemExit(0)
    names=("test_cold_process_return_recovery",) if sys.argv[1:]==["--cold-restart"] else (
        "test_forward_amendment_concurrency_restart","test_refused_secure_return_independent_safety")
    result=unittest.TextTestRunner(verbosity=2).run(unittest.TestSuite(R09(name) for name in names))
    if not result.wasSuccessful():raise SystemExit(1)
    print("COMP_R09_DOOBR_JOURNEYS_PASS")
