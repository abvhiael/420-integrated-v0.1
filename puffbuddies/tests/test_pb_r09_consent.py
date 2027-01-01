"""PB-R09 real two-account HTTPS/PostgreSQL relationship lifecycle and concurrency."""
import copy
import json
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from contextlib import closing
from puffbuddies.tests.test_pb_r05_postgres import PostgreSQLBackendTests
from puffbuddies.tests.test_pb_r04_runtime import free_port
from puffbuddies.domain.matching import canonical_pair,require_consent_epoch,MatchingDenied,load_pair,load_intent
from puffbuddies.domain.types import ProfileId,RelationshipState

class ConsentEpochTests(unittest.TestCase):
    def test_epoch_rejects_stale_or_malformed_actions(self):
        p,q=ProfileId("a"),ProfileId("b")
        initial=canonical_pair(p,q)
        require_consent_epoch(initial,None)
        require_consent_epoch(initial,1)
        current=canonical_pair(p,q,state=RelationshipState.UNMATCHED,consent_epoch=2)
        require_consent_epoch(current,2)
        for epoch in (None,1,True,2.0,"2",3,-1):
            with self.assertRaises(MatchingDenied):require_consent_epoch(current,epoch)

class RelationshipJourney(PostgreSQLBackendTests):
    def test_two_users_and_concurrent_consent(self):
        self.start_process()
        a,b,c="alice-token","bob-token","charlie-token"
        p,_=self.onboard(a,"Alice");q,_=self.onboard(b,"Bob");r,_=self.onboard(c,"Charlie")
        # A second actual service process shares the same database and recovery fence.
        other=copy.copy(self)
        other.process=None
        other.port=free_port()
        other.host="127.0.0.1:"+str(other.port)
        other.config_data=dict(self.config_data,port=other.port,allowed_hosts=[other.host])
        other.config_path=self.directory/"runtime-peer.json"
        other.config_path.write_text(json.dumps(other.config_data))
        other.env=dict(self.env,PB_RUNTIME_CONFIG=str(other.config_path))
        other.start_process()
        self.addCleanup(other.stop_process)
        def act(client,token,target,action,epoch=1,key=None):
            return client.request("/relationships/action",token,"POST",{"profileId":target,"action":action,"consentEpoch":epoch},key=key)
        def safety(client,token,target,action,epoch=None):
            data={"profileId":target,"action":action}
            if epoch is not None:data["consentEpoch"]=epoch
            return client.request("/safety/action",token,"POST",data)
        def pairrace(f,g):
            barrier=threading.Barrier(2)
            def invoke(fn):
                barrier.wait(timeout=10)
                return fn()
            with ThreadPoolExecutor(max_workers=2) as pool:
                one=pool.submit(invoke,f);two=pool.submit(invoke,g)
                return one.result(timeout=30),two.result(timeout=30)
        def matches(client,token):
            return client.ok("/matches",token)["items"]
        def messaging(client,token,target,epoch):
            return client.request("/messenger/entry",token,"POST",{"profileId":target,"consentEpoch":epoch})[0]
        card=next(x for x in self.ok("/discovery/page",a,"POST",{})["items"] if x["profileId"]==q)
        self.assertEqual(card["consentEpoch"],1)
        self.assertEqual(messaging(self,a,q,1),403)
        self.assertEqual(act(self,a,r,"PASS")[0],200)
        self.assertFalse(act(other,c,p,"LIKE")[1]["matched"])
        self.assertEqual(matches(self,a),[])
        self.assertEqual(act(self,a,r,"LIKE")[0],403)
        self.assertEqual(act(self,a,r,"PASS")[1]["duplicate"],True)
        # Independent concurrent repeats reconcile to precisely one initial intent.
        first,second=pairrace(lambda:act(self,a,q,"LIKE"),lambda:act(other,a,q,"LIKE"))
        self.assertEqual([first[0],second[0]],[200,200])
        self.assertEqual(sorted([first[1]["duplicate"],second[1]["duplicate"]]),[False,True])
        self.assertFalse(first[1]["matched"]);self.assertFalse(second[1]["matched"])
        self.assertEqual(matches(other,b),[])
        self.assertEqual(messaging(other,b,p,1),403)
        self.assertEqual(act(self,a,q,"PASS")[0],403)
        self.assertTrue(act(other,b,p,"LIKE")[1]["matched"])
        self.assertTrue(act(self,a,q,"LIKE")[1]["duplicate"])
        self.assertEqual([x["profileId"] for x in matches(self,a)],[q])
        self.assertEqual([x["profileId"] for x in matches(other,b)],[p])
        # The actual PB-side gate allows the matched pair as far as the unbound
        # Messenger owner port. No transport success is fabricated.
        self.assertEqual(messaging(self,a,q,1),503)
        self.assertEqual(safety(other,b,p,"UNMATCH",1)[0],200)
        self.assertEqual(safety(self,b,p,"UNMATCH",1)[0],200)
        self.assertEqual(matches(self,a),[]);self.assertEqual(matches(other,b),[])
        self.assertEqual(messaging(self,a,q,1),403)
        self.assertEqual(act(self,a,q,"LIKE",1)[0],403)
        self.assertEqual(self.request("/relationships/action",a,"POST",{"profileId":q,"action":"LIKE"})[0],403)
        card=next(x for x in self.ok("/discovery/page",a,"POST",{})["items"] if x["profileId"]==q)
        self.assertEqual(card["consentEpoch"],2)
        # Two independently issued, concurrent current likes produce one match.
        first,second=pairrace(lambda:act(self,a,q,"LIKE",2),lambda:act(other,b,p,"LIKE",2))
        self.assertEqual([first[0],second[0]],[200,200])
        self.assertEqual(sorted([first[1]["matched"],second[1]["matched"]]),[False,True])
        self.assertEqual(matches(self,a)[0]["consentEpoch"],2)
        self.assertEqual(safety(self,b,p,"UNMATCH",1)[0],403)
        self.assertEqual(messaging(other,b,p,1),403)
        self.assertEqual(messaging(other,b,p,2),503)
        # Current eligibility loss denies even a still-persisted match.
        self.fixture.decisions[q]="INELIGIBLE"
        self.assertEqual(matches(self,a),[])
        self.assertEqual(messaging(self,a,q,2),403)
        self.fixture.decisions[q]="ELIGIBLE"
        self.assertEqual(safety(self,a,q,"UNMATCH",2)[0],200)
        first,second=pairrace(lambda:act(self,a,q,"LIKE",3),lambda:safety(other,b,p,"BLOCK"))
        self.assertIn(first[0],(200,403));self.assertEqual(second[0],200)
        self.assertEqual(act(self,a,q,"LIKE",3)[0],403)
        self.assertEqual(safety(self,a,q,"BLOCK")[0],200)
        self.assertEqual(matches(self,a),[]);self.assertEqual(matches(other,b),[])
        self.assertEqual(messaging(self,a,q,4),403)
        self.assertNotIn(q,[x["profileId"] for x in self.ok("/discovery/page",a,"POST",{})["items"]])
        other.stop_process();self.stop_process()
        with closing(self.database.store()) as store:
            with store.transaction():
                pair,version=load_pair(store,p,q)
                self.assertEqual(pair.state,RelationshipState.BLOCKED)
                self.assertEqual(pair.consent_epoch,4)
                self.assertEqual(version,5)
                intent,_=load_intent(store,p,r)
                self.assertEqual(intent.state,RelationshipState.PASSED)
                self.assertEqual(store.participant_pairs(p),())
        self.start_process()
        self.assertEqual(matches(self,a),[])
        self.assertEqual(messaging(self,a,q,4),403)
        print("PB-R09 actual two-process HTTPS/PostgreSQL consent, duplicate/concurrent actions, rematch and block qualification PASS")
