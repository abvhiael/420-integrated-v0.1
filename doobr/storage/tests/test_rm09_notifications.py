"""RM09 restricted PostgreSQL and cryptographically verified receipt qualification."""
import hashlib
import os
import tempfile
import unittest
from datetime import datetime,timezone,timedelta
from pathlib import Path
from unittest.mock import patch
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from doobr.auth import Denied
from doobr.notifications_adapter import NotificationAdapter,dispatch_canonical_once
from doobr.outbox import claim,settle,recover_dead_letter
from doobr.signed_authority import canonical
from doobr.public_discovery import enc
from doobr.canonical_identity_clients import HTTPSJSON
from doobr.storage.persistence import connect_checked
from doobr.storage.tests import test_rm05_lifecycle as rm05

class SignedFixture:
    def __init__(self):
        self.key=Ed25519PrivateKey.generate();self.mode="DELIVERED";self.calls=[];self.last=None
    def request(self,r):
        self.calls.append(r)
        if self.mode=="outage":raise TimeoutError()
        if self.mode=="replay":return self.last
        n=int(datetime.now(timezone.utc).timestamp())
        p=dict(schema="doobr-notifications-receipt/v1",nonce=r["nonce"],event_digest=hashlib.sha256(canonical(r["event"])).hexdigest(),
               reconcile_only=r["reconcile_only"],status=self.mode,receipt_ref="provider-reference",issued_at=n,expires_at=n+30)
        if self.mode=="forged":p["status"]="DELIVERED"
        if self.mode=="wrong":p["status"]="DELIVERED";p["event_digest"]="0"*64
        if self.mode=="expired":p["status"]="DELIVERED";p["issued_at"]=n-60;p["expires_at"]=n
        raw=canonical(p)
        k=Ed25519PrivateKey.generate() if self.mode=="forged" else self.key
        self.last=dict(payload=enc(raw),signature=enc(k.sign(raw)))
        return self.last

class Database(rm05.RM05):
    def setUp(self):
        if self._testMethodName=="test_rm09_real_go_wire":
            original=rm05.uid
            first=[os.environ["RM09_TENANT"]]
            with patch.object(rm05,"uid",side_effect=lambda:first.pop() if first else original()):
                super().setUp()
        else:super().setUp()
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.fixture=SignedFixture()
        self.path=Path(self.tmp.name)/"key"
        raw=self.fixture.key.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        self.path.write_bytes(raw)
        self.adapter=NotificationAdapter(tenant=self.t,transport=self.fixture,key_file=self.path,key_sha256=hashlib.sha256(raw).hexdigest())
        self.at=rm05.now()+timedelta(seconds=1)
    def event(self):
        o=self.order();self.command(o,"CANCEL","CONSUMER",1)
        self.at=max(self.at,rm05.now()+timedelta(seconds=1))
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT event_id FROM doobr_private.event_outbox WHERE tenant_id=%s AND order_id=%s",(self.t,o))
            return o,str(c.fetchone()[0])
    def dispatch(self):
        return dispatch_canonical_once(connect=self.connect,tenant=self.t,adapter=self.adapter,now=lambda:self.at)
    def advance(self,seconds=3601):
        self.at+=timedelta(seconds=seconds)
    def state_event(self,e):
        with self.connect() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT status,attempt_count,last_error_code FROM doobr_private.event_outbox WHERE tenant_id=%s AND event_id=%s",(self.t,e))
            row=c.fetchone()
            c.execute("SELECT receipt_ref FROM doobr_private.event_receipts WHERE tenant_id=%s AND event_id=%s",(self.t,e))
            return row,c.fetchall()
    def test_rm09_signed_ack_retry_and_restart(self):
        o,e=self.event()
        for mode in ("forged","wrong","expired","outage","PENDING"):
            self.fixture.mode=mode
            self.assertEqual(self.dispatch(),"PENDING")
            self.assertEqual(self.state_event(e)[1],[])
            self.advance()
        self.fixture.mode="DELIVERED"
        self.adapter=NotificationAdapter(tenant=self.t,transport=self.fixture,key_file=self.path,key_sha256=hashlib.sha256(self.path.read_bytes()).hexdigest())
        self.assertEqual(self.dispatch(),"DELIVERED")
        row,receipts=self.state_event(e)
        self.assertEqual(row,("DELIVERED",6,None))
        self.assertEqual(len(receipts),1)
        self.assertTrue(receipts[0][0].startswith("rm09:provider-reference:"))
        self.assertIsNone(self.dispatch())
        self.assertTrue(all(r["event"]["event_id"]==e for r in self.fixture.calls))
        self.assertEqual(set(self.fixture.calls[0]["event"]["payload"]),{"order_id","command_id","revision","state"})
    def test_rm09_lease_expiry_and_recovery(self):
        o,e=self.event()
        old=rm05.uid()
        item=claim(connect=self.connect,tenant_id=self.t,worker_id=old,at=self.at,lease_seconds=5)
        self.advance(5)
        with self.assertRaises(Denied):
            settle(connect=self.connect,tenant_id=self.t,worker_id=old,event_id=e,attempt=item["attempt"],receipt_ref="stale",at=self.at)
        self.fixture.mode="outage"
        for i in range(6):
            self.assertEqual(self.dispatch(),"PENDING");self.advance(2**(i+2)*10+1)
        self.assertEqual(self.dispatch(),"DEAD")
        self.assertEqual(self.state_event(e)[0][0:2],("DEAD",8))
        self.assertEqual(self.state_event(e)[1],[])
        self.issuer.revoked=True
        kw=dict(connect=self.connect,issuer=self.issuer,store=self.store,token="OPERATOR",tenant_id=self.t,order_id=o,event_id=e,recovery_authority=self.good,at=self.at)
        with self.assertRaises(Denied):recover_dead_letter(**kw)
        self.issuer.revoked=False
        self.assertEqual(recover_dead_letter(**kw),"PENDING")
        self.fixture.mode="DELIVERED"
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertEqual(self.state_event(e)[0][0:2],("DELIVERED",1))
    def test_rm09_revocation_and_replay(self):
        o,e=self.event()
        self.fixture.mode="PENDING";self.assertEqual(self.dispatch(),"PENDING");self.advance()
        self.fixture.mode="replay";self.assertEqual(self.dispatch(),"PENDING");self.advance()
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.actors SET state='REVOKED' WHERE tenant_id=%s AND actor_id=%s",(self.t,self.actors["CONSUMER"]))
        self.fixture.mode="SUPPRESSED"
        self.assertEqual(self.dispatch(),"DEAD")
        self.assertTrue(self.fixture.calls[-1]["reconcile_only"])
        self.assertEqual(self.state_event(e)[1],[])
    def test_rm09_real_go_wire(self):
        o,e=self.event()
        key=Path(os.environ["RM09_RECEIPT_KEY"])
        self.adapter=NotificationAdapter(tenant=self.t,transport=HTTPSJSON(os.environ["RM09_ENDPOINT"],authorization="Bearer "+os.environ["RM09_TOKEN"],timeout=10,limit=16384),
                                         key_file=key,key_sha256=hashlib.sha256(key.read_bytes()).hexdigest())
        # The actual Go owner delivers once, then the controlled provider drops
        # the first response. Reconcile over a fresh process adapter after revocation.
        self.assertEqual(self.dispatch(),"PENDING")
        self.assertEqual(self.state_event(e)[1],[])
        with connect_checked(self.dsn,self.name) as db,db.cursor() as c:
            c.execute("UPDATE doobr_private.actors SET state='REVOKED' WHERE tenant_id=%s AND actor_id=%s",(self.t,self.actors["CONSUMER"]))
        self.advance()
        self.adapter=NotificationAdapter(tenant=self.t,transport=HTTPSJSON(os.environ["RM09_ENDPOINT"],authorization="Bearer "+os.environ["RM09_TOKEN"],timeout=10,limit=16384),
                                         key_file=key,key_sha256=hashlib.sha256(key.read_bytes()).hexdigest())
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertEqual(self.state_event(e)[0],("DELIVERED",2,None))
        self.assertEqual(len(self.state_event(e)[1]),1)
        self.assertIsNone(self.dispatch())
