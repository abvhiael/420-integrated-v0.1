"""Actual PostgreSQL/HTTPS discovery and bounded recommendation lifecycle."""
from contextlib import closing
import json
import time
import unittest
from puffbuddies.tests.test_pb_r05_postgres import PostgreSQLBackendTests
from puffbuddies.api.hardening import SessionContext
from puffbuddies.domain.types import ProfileId,IntentMode,LifecycleState,VisibilityAudience
from puffbuddies.domain.profiles import ProfileRecord,ProfileVisibility,persist_profile,persist_visibility
from puffbuddies.domain.discovery import DiscoveryPreferencesRecord,CoarseDistanceBand,persist_discovery_preferences
from puffbuddies.domain.discovery_paging import AreaPolicy,Continuations,Position

class PagingPolicyTests(unittest.TestCase):
    def test_approved_coarse_graph_and_opaque_cursor_lifecycle(self):
        a=AreaPolicy(("a","b","c"),[["a","b","REGIONAL"]])
        self.assertEqual(a.distance("b","a"),CoarseDistanceBand.REGIONAL)
        self.assertEqual(a.distance("a","a"),CoarseDistanceBand.SAME_AREA)
        self.assertIsNone(a.distance("a","c"))
        with self.assertRaises(ValueError):AreaPolicy(("a","b"),[["a","b","REGIONAL"],["b","a","NEARBY"]])
        now=[100];c=Continuations(lambda:now[0],capacity=2,ttl=3)
        token=c.issue("owner",(1,),Position(2,"private"))
        self.assertIsNone(c.take("other",token,(1,)))
        self.assertEqual(c.take("owner",token,(1,)),Position(2,"private"))
        self.assertIsNone(c.take("owner",token,(1,)))
        token=c.issue("owner",(1,),Position())
        now[0]=104
        self.assertIsNone(c.take("owner",token,(1,)))
        token=c.issue("owner",(1,),Position())
        self.assertIsNone(c.take("owner",token,(2,)))

class DiscoveryJourney(PostgreSQLBackendTests):
    def test_recommendation_journey(self):
        self.config_data["area_links"]=[["area-a","area-b","REGIONAL"]]
        self.config_path.write_text(json.dumps(self.config_data))
        self.start_process()
        a,b,c="alice-token","bob-token","charlie-token"
        p,_=self.onboard(a,"Alice")
        q,_=self.onboard(b,"Bob",cell="area-b")
        r,_=self.onboard(c,"Charlie")
        initial=self.ok("/discovery/preferences",a)
        self.assertEqual(initial["preferences"]["coarseArea"],"area-a")
        self.assertEqual(initial["availableAreas"],["area-a","area-b"])
        self.assertEqual(self.request("/discovery/preferences",a,"PUT",{"coarseArea":"unknown"})[0],403)
        for token in (a,b):
            self.ok("/discovery/preferences",token,"PUT",{"distanceBand":"REGIONAL","discoveryModes":["BOTH"]})
        self.assertEqual(self.ok("/discovery/preferences",a)["preferences"]["distanceBand"],"REGIONAL")
        self.assertEqual(self.ok("/discovery/page",a,"POST",{})["items"][0]["profileId"],r)
        self.ok("/discovery/preferences",b,"PUT",{"distanceBand":"LOCAL"})
        self.assertNotIn(q,[x["profileId"] for x in self.ok("/discovery/page",a,"POST",{})["items"]])
        self.ok("/discovery/preferences",b,"PUT",{"distanceBand":"REGIONAL"})
        self.ok("/discovery/preferences",a,"PUT",{"partnerCompatibility":["PREFER_NO_USE"]})
        self.assertEqual(self.ok("/discovery/page",a,"POST",{})["items"],[])
        self.ok("/discovery/preferences",a,"PUT",{"partnerCompatibility":["NO_PREFERENCE"]})
        self.ok("/safety/action",a,"POST",{"profileId":r,"action":"BLOCK"})
        self.assertEqual(self.ok("/discovery/page",a,"POST",{})["items"][0]["profileId"],q)
        self.stop_process()
        seeded=[]
        with closing(self.database.store()) as s:
            with s.transaction():
                for i in range(13):
                    subject=ProfileId(s.subject(SessionContext("fixture-session-"+str(i),"fixture-subject-"+str(i),int(time.time())+600,1)))
                    seeded.append(subject)
                    self.fixture.decisions[subject]="ELIGIBLE"
                    state=LifecycleState.SUSPENDED if i==12 else LifecycleState.ACTIVE
                    mode=IntentMode.BUDDY if i==11 else IntentMode.BOTH
                    profile=ProfileRecord(subject,mode,state,(("bio","Fixture"),("display_name","Fixture "+str(i))),("media:fixture",),1)
                    persist_profile(s,profile,expected_version=None)
                    s.put_current("lifecycle",subject,{"profile_id":subject,"state":state.value,"version":1})
                    s.put_current("location",subject,{"profile_id":subject,"encrypted_location_ref":None,"coarse_discovery_cell":"area-a","version":1})
                    persist_discovery_preferences(s,DiscoveryPreferencesRecord(subject,frozenset({mode}),CoarseDistanceBand.REGIONAL,None,1),expected_version=None)
                    persist_visibility(s,ProfileVisibility(subject,"display_name",VisibilityAudience.DISCOVERABLE,1),expected_version=None)
        self.start_process()
        self.ok("/discovery/preferences",a,"PUT",{"discoveryModes":["DATING"]})
        seen=[]
        first=self.ok("/discovery/page",a,"POST",{})
        self.assertEqual(len(first["items"]),8)
        cursor=first["nextCursor"]
        self.assertTrue(cursor)
        self.assertEqual(self.ok("/discovery/page",b,"POST",{"cursor":cursor})["status"],"REFRESH_REQUIRED")
        page=first
        for _ in range(20):
            self.assertLessEqual(len(page["items"]),8)
            for card in page["items"]:
                self.assertEqual(set(card),{"profileId","displayName","summary","presentation","consentEpoch"})
                for forbidden in ("coarseArea","cannabis","distance"):self.assertNotIn(forbidden,card["presentation"])
                seen.append(card["profileId"])
            if not page["nextCursor"]:break
            page=self.ok("/discovery/page",a,"POST",{"cursor":page["nextCursor"]})
        self.assertEqual(page["status"],"EXHAUSTED")
        self.assertEqual(len(seen),len(set(seen)))
        self.assertEqual(seen,sorted(seeded[:11])+[q])
        self.assertEqual(self.ok("/discovery/page",a,"POST",{"cursor":cursor})["status"],"REFRESH_REQUIRED")
        fresh=self.ok("/discovery/page",a,"POST",{})
        self.ok("/discovery/preferences",a,"PUT",{"coarseArea":""})
        self.assertEqual(self.ok("/discovery/page",a,"POST",{"cursor":fresh["nextCursor"]})["status"],"REFRESH_REQUIRED")
        empty=self.ok("/discovery/page",a,"POST",{})
        self.assertEqual((empty["items"],empty["status"]),([],"EXHAUSTED"))
        print("PB-R08 actual HTTPS/PostgreSQL preference, reciprocal proximity, pagination, privacy and lifecycle qualification PASS")
