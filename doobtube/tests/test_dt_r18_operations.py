"""DT-R18 bounded private-service operational qualification."""
import concurrent.futures
import base64
import hashlib
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from doobtube.integrations.native import MediaClient
from doobtube.integrations.transport import Endpoint, Transport
from doobtube.tests.test_dt_r10_playback import ASSET, PATH
from doobtube.tests.test_dt_r11_broadcast import ID, view
import json
import logging
import time
from dataclasses import replace
from unittest import TestCase
from doobtube.ops.telemetry import Operations, Suspension, OPERATIONS
from doobtube.tests.test_doobtube_service import ServiceTests, WALLET

class TelemetryTests(TestCase):
    def test_fixed_cardinality_and_redaction(self):
        now=[10.]
        logger=logging.getLogger("doobtube.dt18.test")
        operations=Operations(logger,clock=lambda:now[0])
        with self.assertLogs(logger,level="INFO") as captured:
            for i in range(50):
                operations.observe("untrusted-value-"+str(i),503,.075,True)
            now[0]+=1
            operations.observe("playback",206,.2,False)
        snapshot=operations.snapshot()
        self.assertEqual(set(snapshot["routes"]),set(OPERATIONS))
        self.assertEqual(len(captured.records),11)
        self.assertEqual(snapshot["log_suppressed_total"],40)
        self.assertEqual(snapshot["routes"]["invalid"]["server_error"],50)
        self.assertEqual(snapshot["routes"]["invalid"]["cancelled"],50)
        self.assertEqual(snapshot["routes"]["invalid"]["latency_ms_le"]["50"],0)
        self.assertEqual(snapshot["routes"]["invalid"]["latency_ms_le"]["100"],50)
        for entry in captured.records:
            data=json.loads(entry.getMessage())
            self.assertEqual(set(data),{"event","operation","status","duration_ms","cancelled"})
            self.assertNotIn("untrusted-value",entry.getMessage())

class OperationalTests(ServiceTests):
    # The inherited service fixtures provide actual HTTP, signed discovery and
    # owner transport. Only the explicitly selected DT-R18 methods run in CI.
    def test_operational_metrics_dependency_recovery_and_bounded_soak(self):
        self.assertEqual(self.req("GET","/v1/metrics")[0],401)
        self.assertEqual(self.req("GET","/v1/readiness")[0],200)
        start=time.monotonic()
        def roundtrip(i):
            return self.req("GET","/v1/health" if i%2 else "/v1/feed")
        with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(roundtrip,range(96)))
        elapsed=time.monotonic()-start
        self.assertTrue(all(status==200 for status,_ in results))
        self.assertLess(elapsed,45)
        self.native.media.chain=421
        self.assertEqual(self.req("GET","/v1/readiness")[0],503)
        self.assertEqual(self.req("GET","/v1/health")[0],200)
        self.native.media.chain=420
        self.assertEqual(self.req("GET","/v1/readiness")[0],200)
        status,result=self.req("GET","/v1/metrics",headers=self.operator())
        self.assertEqual(status,200)
        data=result["data"];routes=data["operations"]["routes"]
        self.assertGreaterEqual(routes["health"]["success"],49)
        self.assertGreaterEqual(routes["feed"]["success"],48)
        self.assertGreaterEqual(routes["readiness"]["server_error"],1)
        self.assertEqual(data["capacity"]["connection_limit"],self.cfg.connections)
        self.assertLessEqual(data["capacity"]["active_connections"],self.cfg.connections)
        print("DT18_SOAK",json.dumps({"requests":96,"concurrency":4,"elapsed_seconds":round(elapsed,3),"routes":{key:routes[key] for key in ("health","feed","readiness")}}),flush=True)
        self.stop();self.start()
        self.assertEqual(self.req("GET","/v1/health")[0],200)
        self.assertEqual(self.req("GET","/v1/readiness")[0],200)

    def test_suspension_recovery_and_cleanup(self):
        self.stop()
        path=self.root/"suspension.json"
        self.cfg=replace(self.cfg,suspension_file=str(path))
        def set_flags(flags):
            temp=path.with_suffix(".tmp")
            temp.write_text(json.dumps({"schema":"doobtube-suspension-v1","suspended":flags}))
            temp.replace(path)
        set_flags(["upload","broadcast","rebuild"]);self.start()
        for route in ("/native/media/v1/uploads/admit","/native/media/v1/broadcasts","/native/media/v1/livestreams"):
            calls=len(self.native.media.calls)
            self.assertEqual(self.req("POST",route,b"{}")[0],401)
            status,data=self.req("POST",route,b"{}",self.auth("POST",route,b"{}","suspend",wallet=WALLET,token="t"*43))
            self.assertEqual((status,data["error"]["code"]),(503,"FEATURE_SUSPENDED"))
            self.assertEqual(len(self.native.media.calls),calls)
        self.assertEqual(self.req("POST","/v1/control/rebuild",b"{}")[0],401)
        self.assertEqual(self.req("POST","/v1/control/rebuild",b"{}",self.operator("suspended"))[0],503)
        self.assertEqual(self.req("GET","/v1/feed")[0],200)
        self.assertEqual(self.req("GET","/v1/readiness")[1]["data"]["suspended_features"],["broadcast","rebuild","upload"])
        cfg=self.req("GET","/runtime-config.json")[1]
        self.assertFalse(cfg["features"]["upload"]);self.assertFalse(cfg["features"]["livestreaming"])
        self.assertFalse(Suspension.blocks("POST","/native/media/v1/uploads/"+"a"*64+"/abandon",Suspension(str(path)).state()))
        self.assertFalse(Suspension.blocks("POST","/native/media/v1/broadcasts/10000000-0000-4000-8000-000000000001/stop",Suspension(str(path)).state()))
        path.write_text("invalid")
        self.assertEqual(self.req("POST","/v1/control/rebuild",b"{}",self.operator("invalid"))[0],503)
        set_flags([])
        self.assertEqual(self.req("POST","/v1/control/rebuild",b"{}",self.operator("recovered"))[0],202)
        self.assertEqual(self.req("GET","/v1/readiness")[1]["data"]["suspended_features"],[])
        route="/native/media/v1/uploads/admit"
        self.assertEqual(self.req("POST",route,b"{}",self.auth("POST",route,b"{}","resumed",wallet=WALLET,token="t"*43))[0],401)

    def test_concurrent_upload_playback_live_and_reconnect(self):
        # Actual local HTTP relay and transport with a bounded controlled
        # owner fixture; prior canonical owner tests establish custody.
        media=(Path(__file__).resolve().parents[2]/"media/storage/testdata/dt-r08-sample.mp4").read_bytes()
        self.assertLessEqual(len(media),256<<10)
        chunk=b"fixture-transfer"*1024
        uploads={}; guard=threading.Lock(); live={"sequence":1,"outage":False}
        class Owner(BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def reply(self,status,body,ctype="application/json"):
                self.send_response(status);self.send_header("Content-Type",ctype)
                self.send_header("Content-Length",str(len(body)));self.end_headers()
                self.wfile.write(body)
            def envelope(self,body):self.reply(200,json.dumps({"version":"v1","data":body}).encode())
            def do_GET(self):
                if self.path==PATH:
                    self.reply(200,media,"video/mp4");return
                if self.path=="/v1/broadcast-viewers":
                    with guard:seq=live["sequence"]
                    v=view();v["sequence"]=seq
                    self.envelope({"items":[v],"next_cursor":""});return
                if self.path.startswith("/v1/broadcast-viewers/"+ID+"/"):
                    with guard:unavailable=live["outage"];seq=live["sequence"]
                    if unavailable:self.reply(503,b"{}");return
                    if self.path.split("/")[-1]!=str(seq):self.reply(404,b"{}");return
                    self.reply(200,media,"video/mp4");return
                self.reply(404,b"{}")
            def do_POST(self):
                data=json.loads(self.rfile.read(int(self.headers.get("Content-Length","0"))))
                if self.headers.get("Authorization")!="Bearer "+"t"*43:self.reply(401,b"{}");return
                with guard:
                    if self.path=="/v1/uploads/admit":
                        uid=data["upload_id"]
                        row=uploads.setdefault(uid,{"upload_id":uid,"asset_id":"dt-"+uid,"offset":0,"size_bytes":len(chunk),"chunk_bytes":48<<10,"state":"RECEIVING"})
                    else:
                        parts=self.path.split("/")
                        row=uploads[parts[3]]
                        if parts[-1]=="chunk":
                            raw=base64.b64decode(data["data"],validate=True)
                            if data["offset"]!=row["offset"] or hashlib.sha256(raw).hexdigest()!=data["sha256"]:self.reply(409,b"{}");return
                            row["offset"]+=len(raw)
                        elif parts[-1]=="finish":
                            if row["offset"]!=row["size_bytes"]:self.reply(409,b"{}");return
                            row["state"]="STORED"
                        else:self.reply(404,b"{}");return
                    value=dict(row)
                self.envelope(value)
        owner=ThreadingHTTPServer(("127.0.0.1",0),Owner)
        thread=threading.Thread(target=owner.serve_forever,daemon=True);thread.start()
        original=self.s.backend.native_runtime
        client=MediaClient(Transport(Endpoint("http://127.0.0.1:"+str(owner.server_port),"127.0.0.1",True),attempts=1,connections=4),420,"testnet")
        class Native:
            def media(self):return client
        self.s.backend.native_runtime=Native()
        def write(path,data,key):
            path="/native/media/v1/"+path;raw=json.dumps(data).encode()
            code,value=self.req("POST",path,raw,self.auth("POST",path,raw,key,wallet=WALLET,token="t"*43))
            self.assertEqual(code,200,value);return value["data"]
        def upload(i):
            uid=format(i+1,"064x")
            a=write("uploads/admit",{"upload_id":uid},"admit-"+uid);self.assertEqual(a["offset"],0)
            data={"offset":0,"data":base64.b64encode(chunk).decode(),"sha256":hashlib.sha256(chunk).hexdigest()}
            a=write("uploads/"+uid+"/chunk",data,"chunk-"+uid);self.assertEqual(a["offset"],len(chunk))
            a=write("uploads/"+uid+"/finish",{},"finish-"+uid);self.assertEqual(a["state"],"STORED")
        def playback(_):
            self.assertEqual(self.req("GET","/native/media"+PATH),(200,media))
        begin=time.monotonic()
        try:
            with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
                tasks=[pool.submit(upload,i) for i in range(2)]+[pool.submit(playback,i) for i in range(12)]
                for task in tasks:task.result(timeout=20)
            self.assertEqual(len(uploads),2)
            # Bounded sequence of independent clips, a controlled one-request
            # outage, and reconnection via the current owner discovery result.
            for seq in range(1,13):
                with guard:live["sequence"]=seq
                if seq==6:
                    with guard:live["outage"]=True
                    self.assertEqual(self.req("GET","/native/media/v1/broadcast-viewers/"+ID+"/"+str(seq))[0],503)
                    with guard:live["outage"]=False
                code,discovery=self.req("GET","/native/media/v1/broadcast-viewers")
                self.assertEqual(code,200);self.assertEqual(discovery["data"]["items"][0]["sequence"],seq)
                self.assertEqual(self.req("GET","/native/media/v1/broadcast-viewers/"+ID+"/"+str(seq)),(200,media))
            # Reserve existing local relay buffer slots without issuing excess
            # network traffic. A normal health request must still succeed.
            for _ in range(self.s.playback_limit):self.assertTrue(self.s.playback_slots.acquire(False))
            try:
                status,result=self.req("GET","/native/media"+PATH)
                self.assertEqual((status,result["error"]["code"]),(503,"PLAYBACK_CAPACITY"))
                self.assertEqual(self.req("GET","/v1/health")[0],200)
            finally:
                for _ in range(self.s.playback_limit):self.s.playback_slots.release()
            playback(0)
            status,result=self.req("GET","/v1/metrics",headers=self.operator())
            self.assertEqual(status,200)
            routes=result["data"]["operations"]["routes"]
            self.assertEqual(routes["upload"]["success"],6)
            self.assertEqual(routes["playback"]["success"],13)
            self.assertEqual(routes["live_view"]["success"],12)
            self.assertEqual(routes["live_view"]["server_error"],1)
            self.assertEqual(routes["playback"]["server_error"],1)
            print("DT18_MIXED",json.dumps({"upload_transactions":2,"playback_requests":13,"live_clips":12,"reconnects":1,"elapsed_seconds":round(time.monotonic()-begin,3)}),flush=True)
        finally:
            self.s.backend.native_runtime=original
            owner.shutdown();owner.server_close();thread.join(2)
