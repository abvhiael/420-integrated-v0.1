"""RM15: one actual Compliance/Notifications HTTP composition, real PostgreSQL.

Controlled legal facts, Pay/credential/identity/route and upstream notification
provider inputs remain fixtures, not operational authority.
"""
import hashlib
import json
import os
from pathlib import Path
from datetime import timedelta
from unittest.mock import patch
from doobr.auth import Denied
from doobr.canonical_identity_clients import HTTPSJSON
from doobr.compliance_policy import bind_connector
from doobr.notifications_adapter import NotificationAdapter
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests import test_rm06_compliance as rm06
from doobr.storage.tests import test_rm09_notifications as rm09
from doobr.storage.tests.financial_fixture import Fixture
from doobr.returns import transition_return
from doobr.rm11_privacy import KMS
from doobr.storage.tests.test_rm11_privacy import Wire as KMSWire
from doobr.audit_verify import verify_chain
from doobr.storage.persistence import connect_checked

class Unified(rm06.RM06,rm09.Database):
    def setUp(self):
        original=rm05.uid
        first=[os.environ["RM09_TENANT"]]
        with patch.object(rm05,"uid",side_effect=lambda:first.pop() if first else original()):
            super().setUp()
    def verified(self,entry="API"):
        self.keys=rm06.Keys(public=Path(os.environ["RM15_COMPLIANCE_KEY"]).read_bytes())
        self.addCleanup(self.keys.close)
        self.remote=HTTPSJSON(os.environ["RM15_COMPLIANCE_URL"],
                              authorization="Bearer "+os.environ["RM15_COMPLIANCE_TOKEN"],timeout=10,limit=32768)
        self.gate=rm06.gate(self.keys,self.remote,entry)
        self.raw_connect=self.connect
        self.connect=bind_connector(self.connect,self.gate)
        self.finance=Fixture();self.addCleanup(self.finance.close)
        self.connect.financial_authority=self.finance.authority
        self.kms_fixture=KMSWire(None)
        class KeyTransport:
            def request(inner,request):return self.kms_fixture.kms(request)
        self.connect.privacy_keys=KMS(KeyTransport())
        self.mode("VERIFIED")
    def actual_notifications(self):
        key=Path(os.environ["RM09_RECEIPT_KEY"])
        return NotificationAdapter(tenant=self.t,transport=HTTPSJSON(os.environ["RM09_ENDPOINT"],
            authorization="Bearer "+os.environ["RM09_TOKEN"],timeout=10,limit=16384),
            key_file=key,key_sha256=hashlib.sha256(key.read_bytes()).hexdigest())
    def test_same_tenant_lifecycle_and_recovery(self):
        self.verified()
        control=Path(os.environ["RM15_CONTROL"])
        o=self.order();cmd=rm05.uid()
        control.write_text("outage")
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1,cmd)
        self.assertEqual(self.state(o),("DRAFT",1))
        for table in ("compliance_receipts","order_commands","event_outbox"):
            self.assertEqual(self.count(table,o),0)
        control.write_text("allow")
        self.remote.authorization="Bearer invalid"
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1,cmd)
        self.assertEqual(self.state(o),("DRAFT",1))
        self.remote.authorization="Bearer "+os.environ["RM15_COMPLIANCE_TOKEN"]
        self.assertFalse(self.command(o,"CANCEL","CONSUMER",1,cmd).replay)
        self.assertTrue(self.command(o,"CANCEL","CONSUMER",1,cmd).replay)
        self.assertEqual(self.count("compliance_receipts",o),1)
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT event_id FROM doobr_private.event_outbox WHERE order_id=%s",(o,))
            e=str(c.fetchone()[0])
        self.adapter=self.actual_notifications()
        self.at=rm05.now()+timedelta(seconds=1)
        self.assertEqual(self.dispatch(),"PENDING")
        self.assertEqual(self.state_event(e)[1],[])
        self.advance()
        self.adapter=self.actual_notifications()
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertEqual(self.state_event(e)[0],("DELIVERED",2,None))
        self.assertEqual(len(self.state_event(e)[1]),1)
        self.assertIsNone(self.dispatch())
        # Commercial synthetic positive journey using real signed Compliance,
        # independent signed Pay/chain fixtures and actual PostgreSQL lifecycle.
        delivered=self.verified_assigned()
        self.kms_fixture.mode="outage"
        with self.assertRaises(Denied):self.pickup(delivered,rev=6)
        self.assertEqual(self.state(delivered),("ASSIGNED",6))
        self.assertEqual(self.count("custody_evidence",delivered),0)
        self.kms_fixture.mode="ok"
        self.pickup(delivered,rev=6)
        self.command(delivered,"START_TRANSIT","COURIER",7)
        self.command(delivered,"START_HANDOFF","COURIER",8)
        self.pickup(delivered,rev=9,action="DELIVER")
        self.command(delivered,"CLOSE","OPERATOR",10)
        self.assertEqual(self.state(delivered),("CLOSED",11))
        # Distinct failed handoff and safety recovery path. No resumed sale.
        returned=self.transit()
        deadline=rm05.now()+timedelta(hours=1)
        def ret(action,role,rev):
            return transition_return(**self.common(returned,role),command_id=rm05.uid(),event_id=rm05.uid(),
                action=action,expected_revision=rev,reason="NO_SHOW",policy_ref="synthetic",
                deadline_at=deadline,proof_ref="synthetic",authority=self.good,encrypt=rm05.encrypt)
        control.write_text("outage")
        with self.assertRaises(Denied):ret("FAIL_DELIVERY","COURIER",9)
        self.assertEqual(self.state(returned),("HANDOFF_PENDING",9))
        control.write_text("allow")
        for action,role,rev in (("FAIL_DELIVERY","COURIER",9),("REQUIRE_RETURN","OPERATOR",10),("RETURN","COURIER",11),("RECONCILE","OPERATOR",12)):
            ret(action,role,rev)
        self.assertEqual(self.state(returned),("RECONCILED",13))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT stage FROM doobr_private.compliance_receipts WHERE order_id=%s AND action IN ('APPROVE_ELIGIBILITY','PICKUP','START_TRANSIT','DELIVER') ORDER BY expected_revision",(delivered,))
            self.assertEqual([x[0] for x in c.fetchall()],["ACCEPT","PICKUP","DISPATCH","HANDOVER"])
            c.execute("SELECT count(*) FROM doobr_private.compliance_receipts WHERE order_id=%s AND stage='RECOVERY' AND sale_halted",(returned,))
            self.assertEqual(c.fetchone(),(4,))
        self.issuer.revoked=True
        with self.assertRaises(Denied):self.command(o,"CANCEL","CONSUMER",1,cmd)
        self.assertGreater(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],10)
        print("RM15_UNIFIED_JOURNEYS_PASS: cancellation, provider response loss/reconciliation, delivery, refusal/return, outage rollback and revoked identity fixture denial")
