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
