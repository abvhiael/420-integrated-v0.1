"""Focused four-principal HTTPS case lifecycle, using isolated owner fixtures."""
import json
import os
from puffbuddies.tests import test_pb_r04_runtime as fixture
if os.getenv("PB_R05_TEST_DSN"):
    from puffbuddies.tests import test_pb_r05_postgres as pg
    Base = pg.PostgreSQLBackendTests
else:
    Base = fixture.BackendTests


class Reviews(Base):
    def test_workflow(self):
        a,b,m,r = ("alice-token","bob-token","charlie-token","appeal-token")
        self.fixture.extra_tokens=(r,)
        self.start_process()
        p,q,staff,other=[self.onboard(token,name)[0] for token,name in
                         zip((a,b,m,r),("Alice","Bob","Chris","Dana"))]
        self.stop_process()
        self.env["PB_REVIEW_ROLES"]=json.dumps({staff:"SENIOR_MODERATOR",other:"APPEALS"})
        self.start_process()
        route="/safety/reviews"
        def call(token,op,**kw):
            return self.ok(route,token,"POST",dict(operation=op,**kw))
        def denied(token,op,**kw):
            self.assertIn(self.request(route,token,"POST",dict(operation=op,**kw))[0],(400,403,409))
        denied(a,"QUEUE")
        denied(a,"QUEUE",role="SENIOR_MODERATOR")
        for token,target in ((a,q),(b,p)):
            self.ok("/relationships/action",token,"POST",dict(profileId=target,action="LIKE"))
        match=self.ok("/matches",a)["items"][0]
        report=self.ok("/safety/action",a,"POST",dict(profileId=q,action="REPORT",
            details=dict(category="HARASSMENT_THREATS",note="Repeated threats",consentEpoch=match["consentEpoch"],
                         messageId="11111111-1111-4111-8111-111111111111")))
        cid=report["caseId"]
        self.assertEqual(call(r,"QUEUE")["items"],[])
        def args(version):
            return dict(caseId=cid,version=version,reason="Reviewed by assigned staff")
        queue=call(m,"QUEUE")
        self.assertEqual(queue["items"][0]["caseId"],cid)
        self.assertNotIn("Repeated threats",str(queue))
        self.assertEqual(call(m,"OPEN",**args(1))["statement"],"Repeated threats")
        call(m,"TRIAGE",**args(1))
        denied(m,"REVIEW",**args(1))
        call(m,"REVIEW",**args(2))
        call(m,"SUSPENSION",**args(3))
        self.assertEqual(self.ok("/session",b)["state"],"SUSPENDED")
        self.assertNotEqual(self.request("/discovery",b)[0],200)
        self.assertEqual(call(b,"MINE")["items"][0]["action"],"SUSPENSION")
        denied(a,"APPEAL",**args(4))
        call(b,"APPEAL",**args(4))
        denied(m,"REVERSE",**args(5))
        self.assertEqual(call(r,"QUEUE")["items"][0]["state"],"APPEALED")
        denied(r,"REVERSE",**args(5))
        call(r,"OPEN",**args(5))
        call(r,"REVERSE",**args(5))
        self.assertEqual(self.ok("/session",b)["state"],"DEACTIVATED")
        for action in ("REACTIVATE","DEACTIVATE","REACTIVATE","DELETE_REQUEST"):
            self.ok("/lifecycle",b,"POST",dict(action=action))
        self.assertNotEqual(self.request("/discovery",b)[0],200)
        if hasattr(self,"database"):
            from contextlib import closing
            import time
            self.stop_process()
            with closing(self.database.store()) as store:
                store.process_deletions()
                store.process_deletions()
                with store.transaction():
                    self.assertTrue(store.marker(q).deletion_complete)
                    self.assertIsNone(store.get("profile",q))
                    self.assertIsNotNone(store.get("safety",cid))
                    self.assertGreater(store.db.execute("SELECT count(*) FROM pb_reviews WHERE case_id=?",(cid,)).fetchone()[0],6)
                store.cleanup(int(time.time())+91*86400)
                with store.transaction():
                    self.assertIsNone(store.get("safety",cid))
                    self.assertIsNone(store.db.execute("SELECT 1 FROM pb_reviews WHERE case_id=?",(cid,)).fetchone())
                    self.assertIsNone(store.db.execute("SELECT 1 FROM private_evidence WHERE profile=?",(p,)).fetchone())
