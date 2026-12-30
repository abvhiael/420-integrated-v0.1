"""DT-R18 bounded private-service operational qualification."""
import concurrent.futures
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
