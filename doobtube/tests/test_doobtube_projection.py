import concurrent.futures,tempfile,threading,unittest,subprocess,sys,os
from datetime import datetime,timezone
from dataclasses import replace
from pathlib import Path
from doobtube.api import Backend,RuntimeConfig,Request,AuthContext,ProjectionEvent
from doobtube.api.persistence import Store
from doobtube.api.projection import Projection,Block
from doobtube.api.synchronizer import Synchronizer
from doobtube.api.owner_feed import OwnerFeed
from doobtube.api.errors import APIError
from doobtube.api.schema import SCHEMA_VERSION

STAMP=datetime(2026,1,1,tzinfo=timezone.utc)
def h(n):return "0x"+format(n,"064x")
def block(n,ident,parent,events=(),final=0):
    return Block(n,h(ident),h(parent) if n else "",min(n,final),tuple(ProjectionEvent(asset,n,h(ident),h(parent) if n else "",min(n,final),state,"PUBLIC",rights,title,"creator",STAMP,h(1000+idx),idx) for idx,asset,state,rights,title in events),STAMP.isoformat())
def up(idx,asset,title="title"):return (idx,asset,"READY",True,title)
def revoke(idx,asset):return (idx,asset,"READY",False,"private historical metadata")
def ids(p):return {x["media_asset_id"]:x["title"] for x in p.local_page("",100)["items"]}
class Source:
    def __init__(self,blocks,final=0):self.history=list(blocks);self.final=final
    def checkpoint(self):
        return {"height":len(self.history)-1,"hash":self.history[-1].block_hash,"finalized_height":self.final,"finalized_hash":self.history[self.final].block_hash}
    def blocks(self,cp,start,limit=32):
        if self.history[cp["height"]].block_hash!=cp["hash"]:raise RuntimeError("changed snapshot")
        return [replace(x,finalized_height=min(x.height,cp["finalized_height"])) for x in self.history[start:min(start+limit,cp["height"]+1)]]
def chain():
    return [block(0,1,0),block(1,2,1,[up(1,"a","old"),up(2,"b")]),block(2,3,2,[up(1,"a","new"),revoke(2,"b")])]
class Checks:
    def test_multilog_duplicate_and_reorg_reconstruction(self):
        p=Projection(self.s);b=chain()
        for x in b:p.apply(x)
        self.assertEqual(ids(p),{"a":"new"})
        generation=p.generation();p.apply(b[2]);self.assertEqual(p.generation(),generation)
        with self.assertRaises(APIError):p.apply(replace(b[2],events=b[2].events[:1]))
        self.assertNotIn("private historical metadata",self.s.db.execute("SELECT payload_json FROM projection_events WHERE height=2 AND log_index=2").fetchone()["payload_json"])
        p.apply(block(2,4,2,[up(3,"c")]))
        self.assertEqual(ids(p),{"a":"old","b":"title","c":"title"})
        with self.assertRaises(APIError):p.apply(block(0,9,0))
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM projection_events").fetchone()["n"],3)
    def test_rebuild_failure_atomic_and_cursor_conflict(self):
        p=Projection(self.s);p.rebuild(chain())
        p.apply(block(3,4,3,[up(1,"c")]))
        page=p.local_page("",1);self.assertTrue(page["next_cursor"])
        before=ids(p);generation=p.generation()
        bad=chain()+[block(3,5,999,[up(1,"wrong")])]
        with self.assertRaises(APIError):p.rebuild(bad)
        self.assertEqual(ids(p),before);self.assertEqual(p.generation(),generation)
        p.apply(block(3,6,3,[up(1,"d")]))
        with self.assertRaises(APIError):p.local_page(page["next_cursor"],1)
        with self.assertRaises(APIError):p.rebuild([block(0,999,0)])
    def test_sync_finality_and_durable_rebuild(self):
        backend=Backend(RuntimeConfig(420,"testnet","unused"),store=self.s)
        src=Source(chain());sync=Synchronizer(backend,src)
        self.assertEqual(sync.sync(2),2);self.assertEqual(sync.sync(),1)
        self.assertEqual(ids(backend.projection),{"a":"new"})
        src.history[-1]=block(2,4,2,[up(1,"c")]);src.final=1
        sync.sync();self.assertEqual(ids(backend.projection),{"a":"old","b":"title","c":"title"})
        auth=AuthContext(None,420,"testnet",frozenset({"doobtube.operator.rebuild"}),operator_ref="operator:ci")
        q=backend.handle(Request("POST","/v1/control/rebuild",{},{"Idempotency-Key":"r"},{},auth));self.assertEqual(q.status,202)
        self.assertEqual(sync.run_rebuild_jobs("worker"),1)
        self.assertEqual(self.other.db.execute("SELECT state FROM jobs").fetchone()["state"],"DONE")
        self.assertEqual(ids(Projection(self.other)),ids(backend.projection))
        src.history[1]=block(1,8,1,[up(1,"bad")],final=1)
        with self.assertRaises(APIError):sync.sync()
    def test_concurrent_ingestion_and_restart(self):
        a=Backend(RuntimeConfig(420,"testnet","unused"),store=self.s);b=Backend(RuntimeConfig(420,"testnet","unused"),store=self.other)
        source=Source(chain());barrier=threading.Barrier(2)
        def run(backend):
            barrier.wait()
            try:return Synchronizer(backend,source).sync()
            except APIError:return -1
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:out=list(pool.map(run,[a,b]))
        self.assertIn(3,out);self.assertEqual(ids(Projection(self.other)),{"a":"new"})
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM projection_events").fetchone()["n"],4)
        restarted=Store(self.path,dsn=self.dsn)
        try:self.assertEqual(ids(Projection(restarted)),{"a":"new"})
        finally:restarted.close()
        script='from doobtube.api.persistence import Store;from doobtube.api.projection import Projection;import os;s=Store(os.environ["PROJECTION_PATH"],dsn=os.environ.get("PROJECTION_DSN"));assert Projection(s).local_page("",10)["items"][0]["title"]=="new";s.close()'
        env={**os.environ,"PROJECTION_PATH":self.path};env.pop("PROJECTION_DSN",None)
        if self.dsn:env["PROJECTION_DSN"]=self.dsn
        subprocess.run([sys.executable,"-c",script],env=env,check=True,timeout=10)
    def test_owner_snapshot_visibility_expiry_and_consistency(self):
        class Owner:
            def __init__(self):self.rows={k:{"id":k,"status":"READY","visibility":"PUBLIC"} for k in ("a","b","c")}
            def media(self):return self
            def assets(self,cursor,limit):return {"items":list(self.rows.values()),"next_cursor":""}
            def asset(self,k):return self.rows[k]
        owner=Owner();clock=[100];feed=OwnerFeed(self.s,owner,420,"testnet",now=lambda:clock[0])
        page=feed.page("",1);self.assertEqual(page["items"][0]["media_asset_id"],"a")
        cursor=page["next_cursor"];owner.rows["aa"]={"id":"aa","status":"READY","visibility":"PUBLIC"}
        second=OwnerFeed(self.other,owner,420,"testnet",now=lambda:clock[0]).page(cursor,1)
        self.assertEqual(second["items"][0]["media_asset_id"],"b")
        owner.rows["a"]["visibility"]="PRIVATE"
        with self.assertRaises(APIError):feed.page(cursor,1)
        owner.rows["a"]["visibility"]="PUBLIC";clock[0]+=121
        with self.assertRaises(APIError):feed.page(cursor,1)
        page=feed.page("",1)
        with self.assertRaises(APIError):feed.page(page["next_cursor"],1,raw=True)
        with self.assertRaises(APIError):feed.page(page["next_cursor"],2)
        owner.rows["a"]["rights_authorized"]=False
        self.assertNotEqual(feed.page("",1)["items"][0]["media_asset_id"],"a")

class SQLiteProjectionTests(Checks,unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.path=str(Path(self.tmp.name)/"state.db");self.dsn=None
        self.s=Store(self.path);self.other=Store(self.path)
    def tearDown(self):self.other.close();self.s.close();self.tmp.cleanup()
    def test_v3_migration_withdraws_unprovable_rows(self):
        path=str(Path(self.tmp.name)/"legacy.db")
        legacy=Store(path);legacy.db.execute("INSERT INTO projection_blocks VALUES(0,'h0','',1,'now')")
        legacy.db.execute("INSERT INTO feed_items VALUES('old',0,'h0','old','creator','now')")
        # Reconstruct the v3 schema: remove every table introduced by v4/v5.
        for t in ("projection_events","projection_state","feed_snapshots","relay_abuse_windows"):legacy.db.execute("DROP TABLE "+t)
        legacy.db.execute("UPDATE meta SET v='3' WHERE k='schema_version'");legacy.close()
        s=Store(path)
        try:
            self.assertEqual(s.require_schema(),SCHEMA_VERSION)
            self.assertEqual(s.db.execute("SELECT count(*) AS n FROM relay_abuse_windows").fetchone()["n"],0)
            self.assertEqual(s.finalized_height(),0)
            self.assertEqual(s.db.execute("SELECT count(*) AS n FROM feed_items").fetchone()["n"],0)
            self.assertEqual(Projection(s).state()["needs_rebuild"],1)
            with self.assertRaises(APIError):Projection(s).local_page("",10)
        finally:s.close()
