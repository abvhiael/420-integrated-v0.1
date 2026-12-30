import concurrent.futures, json, os, pathlib, sqlite3, subprocess, sys, tempfile, time, unittest
from datetime import datetime, timezone, timedelta
from doobtube.api import Backend, RuntimeConfig, AuthContext, Request
from doobtube.api.database import Database
from doobtube.api.persistence import Store,PersistenceError
from doobtube.api.schema import SCHEMA_VERSION, TABLES, statements
from doobtube.api.jobs import Worker, ExternalHandler
from doobtube.api.backup import export_snapshot,restore_snapshot
from doobtube.api.types import rfc3339
from doobtube.security import SharedAbuseGuard, AbusePolicy

def now():return datetime.now(timezone.utc)
def enqueue(s,name,attempts=3):
    stamp=rfc3339(now()-timedelta(seconds=1))
    s.enqueue_job({"job_id":name,"kind":"test","payload":{"value":name},"state":"PENDING","attempts":0,"max_attempts":attempts,"next_attempt_at":stamp,"last_error":"","created_at":stamp,"updated_at":stamp})
def row(s,name):
    return dict(s.db.execute("SELECT * FROM jobs WHERE job_id=?",(name,)).fetchone())
def reset(s):
    with s.tx():
        for t in reversed(TABLES[1:]):s.db.execute("DELETE FROM "+t)

class Shared:
    def test_parallel_claims_and_fenced_recovery(self):
        for i in range(8):enqueue(self.s,str(i))
        def take(i):return (self.s if i%2 else self.other).claim_job("worker-"+str(i),now(),1)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:claims=list(pool.map(take,range(8)))
        self.assertEqual(len({x["job_id"] for x in claims}),8)
        self.assertEqual(self.s.claim_job("idle",now()),None)
        old=claims[0];time.sleep(1.1)
        fresh=self.other.claim_job("recovery",now(),3)
        stale=next(x for x in claims if x["job_id"]==fresh["job_id"])
        self.assertNotEqual(fresh["lease_token"],stale["lease_token"])
        self.assertEqual(fresh["attempts"],2)
        with self.assertRaises(PersistenceError):self.s.finish_job(stale,now(),success=True)
        with self.assertRaises(PersistenceError):self.s.renew(stale,now())
        self.other.finish_job(fresh,now(),success=True)
        self.assertEqual(row(self.s,fresh["job_id"])["state"],"DONE")
    def test_database_atomic_idempotency_concurrency(self):
        a=Backend(RuntimeConfig(420,"testnet","unused"),store=self.s)
        b=Backend(RuntimeConfig(420,"testnet","unused"),store=self.other)
        auth=AuthContext("0xabc",420,"testnet",frozenset({"doobtube.preferences","doobtube.operator.rebuild"}))
        req=Request("PUT","/v1/preferences",{},{"Idempotency-Key":"once"},{"autoplay":True},auth)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            results=list(pool.map(lambda i:(a if i%2 else b).handle(req),range(16)))
        self.assertTrue(all(x.status==200 and x.body==results[0].body for x in results))
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM idempotency").fetchone()["n"],1)
        bad=b.handle(Request("PUT","/v1/preferences",{},{"Idempotency-Key":"once"},{"autoplay":False},auth))
        self.assertEqual(bad.status,409)
        r=Request("POST","/v1/control/rebuild",{},{"Idempotency-Key":"rebuild"},{},auth)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            results=list(pool.map(lambda i:(a if i%2 else b).handle(r),range(16)))
        self.assertTrue(all(x.status==202 and x.body==results[0].body for x in results))
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM jobs").fetchone()["n"],1)
    def test_shared_application_abuse_and_idempotency(self):
        policies={"preferences.write":AbusePolicy(2,3600)}
        a=Backend(RuntimeConfig(420,"testnet","unused"),store=self.s,abuse_guard=SharedAbuseGuard(self.s,policies,now=now))
        b=Backend(RuntimeConfig(420,"testnet","unused"),store=self.other,abuse_guard=SharedAbuseGuard(self.other,policies,now=now))
        auth=AuthContext("0xabc",420,"testnet",frozenset({"doobtube.preferences"}))
        def req(key):return Request("PUT","/v1/preferences",{},{"Idempotency-Key":key},{"autoplay":True},auth)
        self.assertEqual(a.handle(req("one")).status,200)
        self.assertEqual(b.handle(req("one")).status,200)
        self.assertEqual(b.handle(req("two")).status,200)
        self.assertEqual(a.handle(req("three")).status,429)
        self.assertEqual(b.handle(req("one")).status,200)
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM idempotency").fetchone()["n"],2)
    def test_local_handler_rollback_and_dead_letter(self):
        enqueue(self.s,"local",1)
        def fail(payload):
            self.s.put_preferences("actor",payload,rfc3339(now()))
            raise RuntimeError("private credential should never be logged")
        self.assertEqual(Worker(self.s,{"test":fail},worker_id="a").run(),1)
        self.assertIsNone(self.other.get_preferences("actor"))
        self.assertEqual(row(self.s,"local")["state"],"FAILED")
        d=self.s.db.execute("SELECT * FROM dead_letters WHERE job_id='local'").fetchone()
        self.assertEqual(d["reason"],"HANDLER_FAILED")
        enqueue(self.s,"ok",1)
        def success(payload):self.other.put_preferences("actor",payload,rfc3339(now()))
        self.assertEqual(Worker(self.other,{"test":success},worker_id="b").run(),1)
        self.assertEqual(self.s.get_preferences("actor"),{"value":"ok"})
        self.assertEqual(row(self.s,"ok")["state"],"DONE")
    def test_external_duplicate_delivery_and_terminal_reconciliation(self):
        # Independent durable owner fixture. Its unique key represents the
        # required owner contract, not a claim that live Media supports it.
        owner=sqlite3.connect(str(self.root/"owner.db"))
        owner.execute("CREATE TABLE effects(k TEXT PRIMARY KEY, receipt TEXT)")
        owner.commit()
        enqueue(self.s,"external",3)
        sends=[]
        def lookup(k,p):
            value=owner.execute("SELECT receipt FROM effects WHERE k=?",(k,)).fetchone()
            return ("CONFIRMED",json.loads(value[0])) if value else ("ABSENT",None)
        def send(k,p):
            sends.append(k)
            owner.execute("INSERT INTO effects VALUES(?,?)",(k,json.dumps({"effect_key":k,"confirmed":True})))
            owner.commit()
            raise TimeoutError("response lost after owner commit")
        try:
            Worker(self.s,{"test":ExternalHandler(lookup,send)},worker_id="a",retry_base=1).run()
            self.assertEqual(row(self.s,"external")["state"],"RETRY")
            self.assertEqual(self.s.db.execute("SELECT state FROM job_effects WHERE job_id='external'").fetchone()["state"],"PREPARED")
            time.sleep(1.1)
            Worker(self.other,{"test":ExternalHandler(lookup,send)},worker_id="b",retry_base=1).run()
            self.assertEqual(row(self.s,"external")["state"],"DONE")
            self.assertEqual(len(sends),1)
            enqueue(self.s,"uncertain",1)
            def forbidden(*args):self.fail("dispatch must not run on unknown outcome")
            Worker(self.s,{"test":ExternalHandler(lambda k,p:("UNKNOWN",None),forbidden)},worker_id="a").run()
            self.assertEqual(row(self.s,"uncertain")["state"],"RECONCILE")
            key="doobtube-job:uncertain"
            with self.assertRaises(PersistenceError):self.s.reconcile_terminal("uncertain",key,{"confirmed":True,"effect_key":"wrong"},now())
            self.s.reconcile_terminal("uncertain",key,{"confirmed":True,"effect_key":key},now())
            self.assertEqual(row(self.s,"uncertain")["state"],"DONE")
            self.assertIsNotNone(self.s.db.execute("SELECT * FROM dead_letters WHERE job_id='uncertain'").fetchone())
        finally:owner.close()
    def test_process_exit_and_abandoned_final_attempt(self):
        enqueue(self.s,"abandoned",1)
        code="from doobtube.api.persistence import Store; from doobtube.api.types import utc_now; import os; s=Store(os.environ['TEST_JOB_PATH'],dsn=os.environ.get('TEST_JOB_DSN')); j=s.claim_job('crashed',utc_now(),1); assert j and j['job_id']=='abandoned'; os._exit(23)"
        env={**os.environ,"TEST_JOB_PATH":self.path}
        env.pop("TEST_JOB_DSN",None)
        if self.dsn:env["TEST_JOB_DSN"]=self.dsn
        result=subprocess.run([sys.executable,"-c",code],env=env,timeout=10)
        self.assertEqual(result.returncode,23)
        self.assertEqual(row(self.s,"abandoned")["state"],"RUNNING")
        time.sleep(1.1)
        self.assertIsNone(self.other.claim_job("new",now()))
        self.assertEqual(row(self.s,"abandoned")["state"],"FAILED")
        self.assertEqual(self.s.db.execute("SELECT reason FROM dead_letters WHERE job_id='abandoned'").fetchone()["reason"],"LEASE_EXHAUSTED")
    def test_backup_restore_and_checksum(self):
        enqueue(self.s,"snapshot")
        self.s.put_preferences("actor",{"autoplay":True},rfc3339(now()))
        f=self.root/"backup.json"
        sha=export_snapshot(self.backup_store,f)
        self.assertEqual(f.stat().st_mode&0o777,0o600)
        with self.assertRaises(FileExistsError):export_snapshot(self.backup_store,f)
        target=Store(str(self.root/"restored.db"))
        try:
            self.assertEqual(restore_snapshot(target,f),sha)
            self.assertEqual(target.get_preferences("actor"),{"autoplay":True})
            self.assertEqual(row(target,"snapshot")["state"],"PENDING")
            with self.assertRaises(PersistenceError):restore_snapshot(target,f)
        finally:target.close()
        tampered=self.root/"tampered.json"
        d=json.loads(f.read_bytes());d["payload"]["tables"]["preferences"][0]["actor"]="other"
        tampered.write_text(json.dumps(d))
        with self.assertRaises(PersistenceError):restore_snapshot(self.owner,tampered)
    def test_registered_kind_and_external_completion_fence(self):
        enqueue(self.s,"one",3)
        self.s.db.execute("UPDATE jobs SET kind='other' WHERE job_id='one'")
        self.assertEqual(Worker(self.s,{"test":lambda p:None},worker_id="a").run(),0)
        self.assertEqual(row(self.s,"one")["attempts"],0)
        j=self.s.claim_job("b",now(),kinds=["other"])
        with self.assertRaises(PersistenceError):self.s.prepare_effect(j,now(),{"value":"different"})
        self.s.prepare_effect(j,now(),{"value":"one"})
        with self.assertRaises(PersistenceError):self.other.finish_job(j,now(),success=True)
        self.assertEqual(row(self.s,"one")["state"],"RUNNING")
        key="doobtube-job:one"
        self.s.confirm_effect(j,now(),{"effect_key":key,"confirmed":True})
        self.assertEqual(row(self.s,"one")["state"],"DONE")
    def test_shared_relay_abuse_ledger(self):
        stamp=now()
        def attempt(i):
            return (self.s if i%2==0 else self.other).consume_relay_budget("wallet-a","test.owner",stamp,4,8,3600)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            self.assertEqual(sum(pool.map(attempt,range(24))),4)
        self.assertFalse(self.other.consume_relay_budget("wallet-a","test.owner",stamp,4,8,3600))
        for _ in range(4):self.assertTrue(self.other.consume_relay_budget("wallet-b","test.owner",stamp,4,8,3600))
        self.assertFalse(self.s.consume_relay_budget("wallet-c","test.owner",stamp,4,8,3600))
        self.assertTrue(self.s.consume_relay_budget("wallet-a","test.other",stamp,4,8,3600))
        rows=self.other.db.execute("SELECT bucket,used FROM relay_abuse_windows WHERE scope=?",("test.owner",)).fetchall()
        self.assertEqual(sorted(row["used"] for row in rows),[4,4,8])
        self.assertTrue(all(row["bucket"]=="global" or len(row["bucket"])==64 for row in rows))

    def test_shared_edge_nonce_ledger(self):
        import hashlib
        from doobtube.security.edge import EdgeAuthority
        from doobtube.tests.test_doobtube_service import assertion,EDGE
        path="/v1/preferences";body=b'{"autoplay":true}'
        raw=assertion("PUT",path,body,"same")
        a=EdgeAuthority(EDGE,420,"testnet",nonce_store=self.s)
        b=EdgeAuthority(EDGE,420,"testnet",nonce_store=self.other)
        a.verify(raw,"PUT",path,body,"same")
        with self.assertRaisesRegex(Exception,"AUTH_REPLAY"):b.verify(raw,"PUT",path,body,"same")
        self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM edge_nonces").fetchone()["n"],1)
        self.assertEqual(self.other.consume_nonce("other-hash",int(time.time())+5,int(time.time())),"OK")
    def test_schema_constraints(self):
        enqueue(self.s,"constraint")
        with self.assertRaises(Exception):self.s.db.execute("UPDATE jobs SET state='RUNNING' WHERE job_id='constraint'")
        with self.assertRaises(Exception):self.s.db.execute("UPDATE jobs SET attempts=999 WHERE job_id='constraint'")
        with self.assertRaises(Exception):self.s.db.execute("INSERT INTO dead_letters VALUES('missing','error','now')")
        self.assertEqual(row(self.s,"constraint")["state"],"PENDING")
        self.assertEqual(self.s.require_schema(),SCHEMA_VERSION)

class SQLiteTests(Shared,unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.root=pathlib.Path(self.temp.name);self.path=str(self.root/"state.db");self.dsn=None
        self.s=Store(self.path);self.other=Store(self.path);self.owner=self.s;self.backup_store=self.s
    def tearDown(self):self.other.close();self.s.close();self.temp.cleanup()
    def test_v2_migration_and_newer_schema_denial(self):
        path=str(self.root/"legacy.db");db=sqlite3.connect(path)
        db.execute("CREATE TABLE meta(k TEXT PRIMARY KEY,v TEXT NOT NULL)")
        for i in (1,2):
            for sql in statements(i,False):db.execute(sql)
        db.execute("INSERT INTO meta VALUES('schema_version','2')")
        db.execute("INSERT INTO preferences VALUES('a','{}','2026-01-01T00:00:00Z')")
        db.execute("INSERT INTO jobs VALUES('legacy','test','{}','FAILED',3,3,'2026-01-01T00:00:00Z','legacy','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')")
        db.commit();db.close()
        s=Store(path)
        self.assertEqual(s.get_preferences("a"),{})
        self.assertEqual(s.db.execute("SELECT reason FROM dead_letters").fetchone()["reason"],"legacy")
        s.db.execute("UPDATE meta SET v='99'");s.close()
        with self.assertRaises(PersistenceError):Store(path)

from doobtube.tests.test_doobtube_projection import Checks as ProjectionChecks
@unittest.skipUnless(os.environ.get("DT_R06_TEST_ADMIN_DSN"),"isolated PostgreSQL qualification only")
class PostgreSQLTests(Shared,ProjectionChecks,unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        import psycopg
        from psycopg.conninfo import make_conninfo
        admin=os.environ["DT_R06_TEST_ADMIN_DSN"]
        # Require the disposable CI database; never reset a real database.
        if psycopg.conninfo.conninfo_to_dict(admin).get("dbname")!="doobtube_test":raise RuntimeError("disposable database required")
        cls.owner_dsn=make_conninfo(admin,user="doobtube_owner",password="owner_ci_only")
        cls.runtime_dsn=make_conninfo(admin,user="doobtube_runtime",password="runtime_ci_only")
        cls.backup_dsn=make_conninfo(admin,user="doobtube_backup",password="backup_ci_only")
        with psycopg.connect(admin,autocommit=True) as c:
            for role,password in (("doobtube_owner","owner_ci_only"),("doobtube_runtime","runtime_ci_only"),("doobtube_backup","backup_ci_only")):
                c.execute("CREATE ROLE "+role+" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD '"+password+"'")
            c.execute("GRANT CREATE ON DATABASE doobtube_test TO doobtube_owner")
        # Start at genuine v2, then exercise the owner's migration.
        db=Database("",dsn=cls.owner_dsn)
        with db.tx():
            db.execute("CREATE SCHEMA doobtube")
            db.execute("CREATE TABLE meta(k TEXT PRIMARY KEY,v TEXT NOT NULL)")
            for i in (1,2):
                for sql in statements(i,True):db.execute(sql)
            db.execute("INSERT INTO meta VALUES('schema_version','2')")
            db.execute("INSERT INTO preferences VALUES('legacy','{}','2026-01-01T00:00:00Z')")
        db.close()
        owner=Store("",dsn=cls.owner_dsn,migrate=True)
        try:
            assert owner.get_preferences("legacy")=={}
            sql=pathlib.Path("doobtube/deploy/postgres-roles.sql").read_text()
            sql="\n".join(x for x in sql.splitlines() if not x.startswith("--"))
            with owner.tx():
                for statement in sql.split(";"):
                    if statement.strip():owner.db.execute(statement)
        finally:owner.close()
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.root=pathlib.Path(self.temp.name);self.path="";self.dsn=self.runtime_dsn
        self.owner=Store("",dsn=self.owner_dsn);reset(self.owner)
        self.s=Store("",dsn=self.runtime_dsn,pool_size=4);self.other=Store("",dsn=self.runtime_dsn,pool_size=4);self.backup_store=Store("",dsn=self.backup_dsn)
        self.s.verify_runtime_role()
    def tearDown(self):
        for s in (self.s,self.other,self.backup_store,self.owner):s.close()
        self.temp.cleanup()
    def test_actual_http_postgresql_runtime_and_cross_replica_replay(self):
        import http.client, socket, threading
        from unittest.mock import patch
        from doobtube.ops.service import ServiceConfig,create_service
        from doobtube.tests.test_doobtube_service import assertion,EDGE,OP,b64
        (self.root/"index.html").write_text("DoobTube")
        def port():
            with socket.socket() as sock:sock.bind(("127.0.0.1",0));return sock.getsockname()[1]
        d={"manifest":str(self.root/"registry.json"),"publicKey":str(self.root/"pub.pem"),"publicKeySha256":"a"*64,"pins":{"420Media":{"origin":"https://media.example","address":"8.8.8.8"}},"revisionFloors":{}}
        def cfg():return ServiceConfig("127.0.0.1",port(),420,"testnet",str(self.root/"unused"),str(self.root),d,"operator:ci",12,4,5,"postgresql")
        services=[]
        try:
            with patch.dict(os.environ,{"DOOBTUBE_EDGE_KEY":b64(EDGE),"DOOBTUBE_OPERATOR_KEY":b64(OP),"DOOBTUBE_DATABASE_DSN":self.dsn}):
                for _ in range(2):
                    service=create_service(cfg())
                    t=threading.Thread(target=service.serve_forever,kwargs={"poll_interval":.05});t.start();services.append((service,t))
            def req(i,method,path,body=None,headers=None):
                c=http.client.HTTPConnection("127.0.0.1",services[i][0].server_port,timeout=6)
                try:
                    c.request(method,path,body=body,headers=headers or {})
                    res=c.getresponse();return res.status,json.loads(res.read())
                finally:c.close()
            path="/v1/preferences";body=b'{"autoplay":true}'
            raw=assertion("PUT",path,body,"pg-http")
            headers={"Content-Type":"application/json","X-DoobTube-Assertion":raw,"Idempotency-Key":"pg-http"}
            self.assertEqual(req(0,"PUT",path,body,headers)[0],200)
            self.assertEqual(req(1,"PUT",path,body,headers)[0],401)
            headers["X-DoobTube-Assertion"]=assertion("PUT",path,body,"pg-http")
            self.assertEqual(req(1,"PUT",path,body,headers)[0],200)
            self.assertEqual(self.s.db.execute("SELECT count(*) AS n FROM idempotency").fetchone()["n"],1)
            self.assertEqual(req(1,"GET",path,headers={"X-DoobTube-Assertion":assertion("GET",path)})[1]["data"]["preferences"],{"autoplay":True})
            # No Registry fixture is provisioned here: readiness stays fail closed,
            # but actual PostgreSQL schema status is reported.
            code,data=req(1,"GET","/v1/readiness")
            self.assertEqual(code,503);self.assertTrue(data["data"]["database_ready"])
            self.assertEqual(data["data"]["persistence_mode"],"postgresql")
            self.assertFalse((self.root/"unused").exists())
        finally:
            for service,t in services:service.drain();t.join(3)
    def test_v3_projection_migration_preserves_finalized_anchor(self):
        self.owner.db.execute("INSERT INTO projection_blocks VALUES(0,'h0','',1,'now')")
        self.owner.db.execute("INSERT INTO feed_items VALUES('old',0,'h0','old','creator','now')")
        for t in ("projection_events","projection_state","feed_snapshots","relay_abuse_windows"):self.owner.db.execute("DROP TABLE "+t)
        self.owner.db.execute("UPDATE meta SET v='3'")
        try:
            with self.assertRaises(PersistenceError):Store("",dsn=self.runtime_dsn)
            self.owner.migrate()
            self.assertEqual(self.owner.finalized_height(),0)
            self.assertEqual(self.owner.db.execute("SELECT count(*) AS n FROM feed_items").fetchone()["n"],0)
            self.assertEqual(self.owner.db.execute("SELECT needs_rebuild FROM projection_state").fetchone()["needs_rebuild"],1)
        finally:
            # Restore owner grants for recreated schema tables; the next test resets them.
            sql=pathlib.Path("doobtube/deploy/postgres-roles.sql").read_text()
            sql="\n".join(x for x in sql.splitlines() if not x.startswith("--"))
            with self.owner.tx():
                for statement in sql.split(";"):
                    if statement.strip():self.owner.db.execute(statement)
    def test_role_separation_and_postgres_restore(self):
        with self.assertRaises(PersistenceError):self.owner.verify_runtime_role()
        for sql in ("CREATE TABLE forbidden(id int)","UPDATE meta SET v='99'","DELETE FROM idempotency","TRUNCATE jobs"):
            with self.assertRaises(Exception):self.s.db.execute(sql)
        with self.assertRaises(Exception):self.backup_store.db.execute("INSERT INTO preferences VALUES('bad','{}','now')")
        enqueue(self.s,"pg-backup")
        self.s.put_preferences("a",{"autoplay":False},rfc3339(now()))
        self.assertTrue(self.s.consume_relay_budget("wallet-a","test.backup",now(),2,4,3600))
        f=self.root/"pg.json";sha=export_snapshot(self.backup_store,f)
        reset(self.owner)
        self.assertEqual(restore_snapshot(self.owner,f),sha)
        self.assertEqual(self.other.get_preferences("a"),{"autoplay":False})
        self.assertEqual(row(self.other,"pg-backup")["state"],"PENDING")
        self.assertTrue(self.other.consume_relay_budget("wallet-a","test.backup",now(),2,4,3600))
        self.assertFalse(self.s.consume_relay_budget("wallet-a","test.backup",now(),2,4,3600))
        self.owner.db.execute("UPDATE meta SET v='99'")
        try:
            with self.assertRaises(PersistenceError):Store("",dsn=self.runtime_dsn)
        finally:self.owner.db.execute("UPDATE meta SET v=?",(str(SCHEMA_VERSION),))

if __name__=="__main__":unittest.main()
