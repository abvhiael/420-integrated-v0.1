"""RM14 scoped operational resilience: real TLS Postgres and bounded HTTP runtime."""
import contextlib
import io
import json
import os
import socket
import tempfile
import time
import unittest
from concurrent.futures import ThreadPoolExecutor
from datetime import timedelta
from pathlib import Path
from threading import Event,Thread
from unittest.mock import patch
from urllib.request import urlopen
from urllib.error import HTTPError
import subprocess
from psycopg import errors
from psycopg.conninfo import make_conninfo
from doobr.auth import Denied
from doobr.runtime import Config,Dependencies,make_app,run,read_json,RequestError,QuietHandler
from doobr.resilience import Guard,ConcurrentServer,NativeNonceLedger,report_cycle
from doobr.healthcheck import read_state,metrics
from doobr.mobile_staging_ingress import RateLimiter
from doobr.storage import persistence as pg
from doobr.storage.tests import test_rm05_lifecycle as rm05
from doobr.storage.tests import test_rm09_notifications as rm09
from doobr.outbox import claim,settle
from doobr.order_commands import run_command
from doobr.audit_verify import verify_chain
from wsgiref.simple_server import make_server

class Bounds(unittest.TestCase):
    def test_admission_capacity_and_redaction(self):
        clock=[0]
        g=Guard("api",limit=3,window=10,clock=lambda:clock[0])
        def app(env,start):
            start("200 OK",[("Content-Type","application/json")]);return [b"{}"]
        def request(_):
            status=[]
            b"".join(g.wrap(app)({"HTTP_AUTHORIZATION":"private-secret","PATH_INFO":"/private-secret"},lambda s,h:status.append(s)))
            return status[0]
        with ThreadPoolExecutor(max_workers=8) as pool:results=list(pool.map(request,range(20)))
        self.assertEqual(results.count("200 OK"),3)
        self.assertEqual(sum(x.startswith("429 ") for x in results),17)
        self.assertEqual(len(g.events),3)
        clock[0]=10;self.assertEqual(request(0),"200 OK")
        with tempfile.TemporaryDirectory() as d,patch.dict(os.environ,{"DOOBR_HEALTH_FILE":d+"/health.json"}):
            with contextlib.redirect_stdout(io.StringIO()) as output:
                report_cycle(g,False);report_cycle(g,True)
            state=read_state(d+"/health.json");self.assertTrue(state["ready"])
            self.assertIn("doobr_runtime_ready",metrics(state))
            self.assertNotIn("private-secret",metrics(state)+output.getvalue())
            with self.assertRaises(ValueError):read_state(d+"/health.json",at=state["updated_at"]+91)
            self.assertEqual(state["counters"]["limited"],17)
    def test_json_bounds_and_limiter_cardinality(self):
        def decode(raw,**extra):
            env={"CONTENT_TYPE":"application/json","CONTENT_LENGTH":str(len(raw)),"wsgi.input":io.BytesIO(raw)}
            env.update(extra);return read_json(env)
        for raw in (b'{"a":1,"a":2}',b'{"a":NaN}',b'{"a":'+b'['*20+b'0'+b']'*20+b'}',json.dumps({"a":[0]*1100}).encode()):
            with self.assertRaises(RequestError) as caught:decode(raw)
            self.assertEqual(caught.exception.status,400)
        with self.assertRaises(RequestError) as caught:decode(b' '*8193)
        self.assertEqual(caught.exception.status,413)
        with self.assertRaises(RequestError):decode(b'{}',HTTP_TRANSFER_ENCODING="chunked")
        clock=[0]
        limiter=RateLimiter(max_requests=2,window_seconds=10,max_keys=3,clock=lambda:clock[0])
        for key in ("a","b","c"):limiter.check(key)
        limiter.check("a")
        with self.assertRaises(Denied):limiter.check("a")
        with self.assertRaises(Denied):limiter.check("d")
        self.assertEqual(len(limiter.events),3)
        clock[0]=10;limiter.check("d");self.assertLessEqual(len(limiter.events),3)
    def test_socket_concurrency_and_header_bounds(self):
        release=Event();entered=Event();lock=__import__('threading').Lock();active=[0]
        def app(env,start):
            with lock:
                active[0]+=1
                if active[0]==8:entered.set()
            release.wait(4)
            start("200 OK",[("Content-Length","2")]);return [b"OK"]
        with make_server("127.0.0.1",0,app,server_class=ConcurrentServer,handler_class=QuietHandler) as server:
            thread=Thread(target=server.serve_forever,daemon=True);thread.start()
            url="http://127.0.0.1:"+str(server.server_port)
            try:
                with ThreadPoolExecutor(max_workers=8) as pool:
                    jobs=[pool.submit(lambda:urlopen(url,timeout=6).read()) for _ in range(8)]
                    self.assertTrue(entered.wait(3))
                    with self.assertRaises(HTTPError) as caught:urlopen(url,timeout=3)
                    self.assertEqual(caught.exception.code,503)
                    release.set()
                    self.assertEqual([f.result() for f in jobs],[b"OK"]*8)
                # Duplicate lengths and unsupported transfer coding rejected before WSGI.
                with socket.create_connection(("127.0.0.1",server.server_port),timeout=3) as s:
                    s.sendall(b"POST / HTTP/1.1\r\nHost: localhost\r\nContent-Length: 0\r\nContent-Length: 1\r\n\r\n")
                    self.assertIn(b" 400 ",s.recv(1024))
            finally:release.set();server.shutdown();thread.join(5)

class Database(rm09.Database):
    def test_rm14_interrupted_command_and_retry(self):
        order=self.order();cmd=rm05.uid();pids=[]
        def connector():
            db=self.connect();pids.append(db.info.backend_pid);return db
        def interrupt():
            with pg.connect_checked(self.dsn,self.name) as db:
                self.assertEqual(db.execute("SELECT pg_terminate_backend(%s)",(pids[-1],)).fetchone(),(True,))
        with self.assertRaises(Denied):
            run_command(connect=connector,identity_issuer=self.issuer,session_store=self.store,
                signed_token="CONSUMER",tenant_id=self.t,order_id=order,command_id=cmd,action="CANCEL",
                expected_revision=1,evidence_ref="synthetic",evidence_authority=rm05.Authority(callback=interrupt))
        self.assertEqual(self.state(order),("DRAFT",1))
        for table in ("order_commands","lifecycle_history","event_outbox","operation_audit"):self.assertEqual(self.count(table,order),0)
        self.assertFalse(self.command(order,"CANCEL","CONSUMER",1,cmd).replay)
        self.assertTrue(self.command(order,"CANCEL","CONSUMER",1,cmd).replay)
        self.assertEqual(self.state(order),("CANCELLED",2))
        self.assertEqual(verify_chain(connect=self.connect,tenant_id=self.t)["entries"],1)
    def test_rm14_parallel_worker_fencing_and_tenant_isolation(self):
        order,event=self.event()
        at=rm05.now()+timedelta(seconds=1)
        workers=[rm05.uid() for _ in range(8)]
        def attempt(w):return claim(connect=self.connect,tenant_id=self.t,worker_id=w,at=at,lease_seconds=5)
        with ThreadPoolExecutor(max_workers=8) as pool:results=list(pool.map(attempt,workers))
        claimed=[x for x in results if x is not None];self.assertEqual(len(claimed),1)
        first=claimed[0]
        self.assertIsNone(claim(connect=self.connect,tenant_id=rm05.uid(),worker_id=rm05.uid(),at=at))
        later=at+timedelta(seconds=6);replacement=rm05.uid()
        second=claim(connect=self.connect,tenant_id=self.t,worker_id=replacement,at=later)
        self.assertEqual(second["event_id"],event);self.assertEqual(second["attempt"],2)
        with self.assertRaises(Denied):settle(connect=self.connect,tenant_id=self.t,worker_id=first["worker_id"],event_id=event,attempt=1,receipt_ref="stale",at=later)
        # A restarted worker may reconcile only a verified independent receipt.
        self.fixture.mode="DELIVERED";self.at=later+timedelta(seconds=61)
        self.assertEqual(self.dispatch(),"DELIVERED")
        self.assertEqual(len(self.state_event(event)[1]),1)
        self.assertIsNone(self.dispatch())
    def test_rm14_worker_loop_recovers_terminated_connection(self):
        # Interrupt a genuine connection before the heartbeat. The same runtime
        # loop must survive and publish a fresh successful cycle.
        dead=self.connect()
        with pg.connect_checked(self.dsn,self.name) as admin:
            admin.execute("SELECT pg_terminate_backend(%s)",(dead.info.backend_pid,))
        attempts=[0]
        def connector():
            attempts[0]+=1
            return dead if attempts[0]==1 else self.connect()
        stop=Event();states=[]
        class Stop:
            def is_set(self):return stop.is_set()
            def wait(self,_):
                states.append(read_state(path)["ready"])
                if len(states)==2:stop.set()
        with tempfile.TemporaryDirectory() as d:
            path=d+"/health.json"
            with patch.dict(os.environ,{"DOOBR_HEALTH_FILE":path}),contextlib.redirect_stdout(io.StringIO()) as output:
                run(Config(self.t,"worker",poll_seconds=1),Dependencies(connector,None,lambda **_:True),Stop())
            self.assertEqual(states,[False,True])
            self.assertNotIn(self.t,output.getvalue())
            self.assertEqual(read_state(path)["counters"]["cycles_failed"],1)
        dead.close()
    def test_rm14_migration_abort_and_isolated_recovery(self):
        primary_order=self.order();cmd=rm05.uid()
        self.command(primary_order,"CANCEL","CONSUMER",1,cmd)
        checkpoint=verify_chain(connect=self.connect,tenant_id=self.t)
        nonce=rm05.uid();device=rm05.uid()
        NativeNonceLedger(self.connect).consume(tenant=self.t,device=device,nonce=nonce,stamp=int(time.time()))
        # Transactional migration failure on a disposable, separately named DB.
        failed="doobr_rm14_rollback";dsn=make_conninfo(self.dsn,dbname=failed)
        plan=pg.migration_plan()
        with pg.connect_checked(dsn,failed) as db:
            pg.provision(db)
            corrupt=plan[:-1]+[(plan[-1][0],plan[-1][1],plan[-1][2]+"\nSELECT 1/0;")]
            with patch.object(pg,"migration_plan",return_value=corrupt):
                with self.assertRaises(errors.DivisionByZero):pg.migrate(db)
            self.assertEqual(db.execute("SELECT to_regnamespace('doobr_private')").fetchone(),(None,))
            db.commit()
            pg.migrate(db);pg.migrate(db)
            with db.cursor() as c:pg.validate_catalog(c);pg.verify_ledger(c,plan)
        recovery="doobr_recovery_rm14";rd=make_conninfo(self.dsn,dbname=recovery)
        with pg.connect_checked(rd,recovery,recovery=True) as db:pg.provision(db)
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);key=root/"identity";recipient=root/"recipient"
            subprocess.run(["age-keygen","-o",str(key)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            key.chmod(0o600)
            with recipient.open("w") as f:subprocess.run(["age-keygen","-y",str(key)],check=True,stdout=f,stderr=subprocess.DEVNULL)
            name=pg.backup(self.dsn,self.name,recipient,root)
            encrypted=root/(name+".age");checksum=root/(name+".sha256")
            self.assertTrue(encrypted.read_bytes().startswith(b"age-encryption.org/v1"))
            self.assertEqual(pg.sha(encrypted),checksum.read_text().strip())
            pg.restore(rd,recovery,encrypted,key,checksum)
            with self.assertRaises(ValueError):pg.restore(rd,recovery,encrypted,key,checksum)
            with self.assertRaises(ValueError):pg.restore(self.dsn,self.name,encrypted,key,checksum)
        def restored():
            db=pg.connect_checked(make_conninfo(rd,user="doobr_ci_rm05"),recovery,recovery=True)
            db.execute("SET ROLE doobr_runtime");db.commit();return db
        self.assertEqual(verify_chain(connect=restored,tenant_id=self.t),checkpoint)
        with restored() as db,db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(self.t,))
            c.execute("SELECT state,revision FROM doobr_private.delivery_orders WHERE order_id=%s",(primary_order,))
            self.assertEqual(c.fetchone(),("CANCELLED",2))
            c.execute("SELECT count(*) FROM doobr_private.order_commands WHERE command_id=%s",(cmd,))
            self.assertEqual(c.fetchone(),(1,))
            c.execute("SELECT count(*) FROM doobr_private.native_request_nonces WHERE nonce=%s",(nonce,))
            self.assertEqual(c.fetchone(),(1,))
        with pg.connect_checked(rd,recovery,recovery=True) as db,db.cursor() as c:pg.validate_catalog(c);pg.verify_ledger(c,plan)
        self.assertEqual(self.state(primary_order),("CANCELLED",2))
