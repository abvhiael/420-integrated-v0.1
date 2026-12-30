"""Actual prior-revision rollback against a disposable compatible database."""
import json
import os
from pathlib import Path
import subprocess
import sys
from dataclasses import replace
from doobtube.tests.test_doobtube_service import ServiceTests

class RollbackTests(ServiceTests):
    def test_previous_revision_compatible_rollback_and_forward(self):
        baseline=Path(os.environ["DT18_ROLLBACK_ROOT"]).resolve()
        self.assertTrue((baseline/"doobtube/ops/service.py").is_file())
        path="/v1/preferences";body=b'{"autoplay":true}'
        code,initial=self.req("PUT",path,body,self.auth("PUT",path,body,"rollback-first"))
        self.assertEqual(code,200)
        # Current and previous revision share schema v5. Stop the current
        # replica before transferring the same isolated DB to the old source.
        db=self.cfg.database_path
        self.stop()
        script=r"""
import sys
from dataclasses import replace
from doobtube.tests.test_doobtube_service import ServiceTests
case=ServiceTests()
ServiceTests.setUpClass()
try:
    case.setUp()
    try:
        case.stop()
        case.cfg=replace(case.cfg,database_path=sys.argv[1])
        case.start()
        path="/v1/preferences"
        assert case.req("GET","/v1/readiness")[0]==200
        assert case.req("GET",path,headers=case.auth("GET",path))[1]["data"]["preferences"]=={"autoplay":True}
        body=b'{"autoplay":false}'
        assert case.req("PUT",path,body,case.auth("PUT",path,body,"rollback-second"))[0]==200
        print("Previous exact source read and updated the same compatible database",flush=True)
    finally:
        case.tearDown()
finally:
    ServiceTests.tearDownClass()
"""
        env={**os.environ,"PYTHONPATH":str(baseline)}
        result=subprocess.run([sys.executable,"-c",script,db],cwd=baseline,env=env,capture_output=True,text=True,timeout=45)
        self.assertEqual(result.returncode,0,result.stderr[-2000:])
        self.assertIn("Previous exact source",result.stdout)
        # Return to the current service with admissions suspended. Existing
        # preferences and replay receipts must survive both transitions.
        control=self.root/"suspension.json"
        control.write_text(json.dumps({"schema":"doobtube-suspension-v1","suspended":["upload","broadcast","rebuild"]}))
        self.cfg=replace(self.cfg,suspension_file=str(control));self.start()
        self.assertEqual(self.req("GET",path,headers=self.auth("GET",path))[1]["data"]["preferences"],{"autoplay":False})
        self.assertEqual(self.req("PUT",path,body,self.auth("PUT",path,body,"rollback-first")),(200,initial))
        self.assertEqual(self.req("GET",path,headers=self.auth("GET",path))[1]["data"]["preferences"],{"autoplay":False})
        self.assertEqual(self.req("POST","/v1/control/rebuild",b"{}",self.operator("rollback-freeze"))[0],503)
        self.assertEqual(self.req("GET","/v1/readiness")[1]["data"]["suspended_features"],["broadcast","rebuild","upload"])
        print("DT18_ROLLBACK previous source and forward transition verified; same schema and idempotency preserved; current admission suspension verified",flush=True)
