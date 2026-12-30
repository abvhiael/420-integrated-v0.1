import unittest
from doobtube.api.owner_feed import OwnerFeed
from doobtube.api.persistence import Store
from doobtube.api.errors import APIError

class CreatorPagination(unittest.TestCase):
    def test_scoped_snapshot_and_revocation(self):
        a="0x"+"a"*40;b="0x"+"b"*40
        ids=["dt-"+x*64 for x in "abc"]
        class Owner:
            def __init__(self):
                self.rows={k:{"id":k,"status":"PUBLISHED","visibility":"PUBLIC","owner_ref":a if i<2 else b,"version":1} for i,k in enumerate(ids)}
                self.channels=[]
            def media(self):return self
            def capabilities(self):return {"features":{"media.video_publication_v1":True,"media.channel_publications_v1":True}}
            def assets(self,cursor,limit):return {"items":[],"next_cursor":""}
            def published(self,cursor,limit):raise AssertionError('global publication query used for canonical creator')
            def channel(self,creator,cursor,limit):
                self.channels.append(creator)
                return {"items":[v for v in self.rows.values() if v["owner_ref"]==creator],"next_cursor":""}
            def asset(self,k):return self.rows[k]
        store=Store(":memory:")
        try:
            owner=Owner();feed=OwnerFeed(store,owner,420,"testnet")
            p=feed.page("",1,raw=True,creator=a);self.assertEqual(p["items"][0]["id"],ids[0]);self.assertTrue(p["next_cursor"]);self.assertEqual(owner.channels,[a,a])
            self.assertEqual(feed.page(p["next_cursor"],1,raw=True,creator=a)["items"][0]["id"],ids[1])
            with self.assertRaises(APIError):feed.page(p["next_cursor"],1,raw=True,creator=b)
            owner.rows[ids[0]]["visibility"]="PRIVATE"
            with self.assertRaises(APIError):feed.page(p["next_cursor"],1,raw=True,creator=a)
            self.assertEqual(feed.page("",24,raw=True,creator=a)["items"][0]["id"],ids[1])
            self.assertEqual(feed.page("",24,raw=True,creator="0x"+"c"*40)["items"],[])
        finally:store.close()

class NotificationRelay(unittest.TestCase):
    def test_canonical_identifier_and_session_scope(self):
        from doobtube.integrations.native import NotificationsClient,json_bytes
        from doobtube.integrations.transport import NativeError
        import hashlib
        a="0x"+"a"*40;b="0x"+"b"*40
        sid="dt-sub-"+hashlib.sha256(json_bytes(["420/NOTIFICATIONS/DOOBTUBE/SUBSCRIPTION/V1",420,"testnet",a,b,"in_app"])).hexdigest()
        row={"id":sid,"user_ref":a,"creator_ref":b,"revision":1,"active":True,"consent_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","channel":"in_app","promotional_consent":False,"delivery_status":"not_checked"}
        class Transport:
            def __init__(self):self.calls=[]
            def request(self,method,path,**kw):
                self.calls.append((method,path,kw))
                if path.endswith("/capabilities"):return {"version":"v1","data":{"service_id":"420/service/notifications/v1","api_version":"v1","chain_id":420,"network":"testnet","creator_subscriptions":True,"in_app_pull":True,"external_delivery":False}}
                if method=="GET":return {"version":"v1","data":{"items":[row],"next_cursor":""}}
                return {"version":"v1","data":row}
        t=Transport();c=NotificationsClient(t,420,"testnet")
        self.assertTrue(c.capabilities()["creator_subscriptions"])
        with self.assertRaises(NativeError):c.subscriptions("GET","creator-subscriptions",wallet=a,session=None)
        self.assertEqual(c.subscriptions("GET","creator-subscriptions",wallet=a,session="scoped")["items"][0]["id"],sid)
        self.assertEqual(t.calls[-1][2]["token"],"scoped")
        with self.assertRaises(NativeError):c.subscriptions("GET","creator-subscriptions",wallet=b,session="scoped")
        self.assertEqual(c.subscriptions("POST","creator-subscriptions",wallet=a,session="scoped",key="k",payload={"creator_ref":b,"consent":True,"expected_revision":0})["id"],sid)
        row["id"]="dt-sub-"+"0"*64
        with self.assertRaises(NativeError):c.subscriptions("GET","creator-subscriptions",wallet=a,session="scoped")
