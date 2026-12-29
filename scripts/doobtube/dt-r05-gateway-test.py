"""Run the previously qualified DT-R04 actual Go/Python/Media test against DT-R05.

Modify only the Python process entrypoint in a temporary checkout's test
source. No production code, test expectation, owner handler or fixture
authority is replaced. Restore the original test file even on failure.
"""
from pathlib import Path
import subprocess

path=Path("doobtube/authgateway/gateway_test.go")
original=path.read_text()
old='exec.Command("python3","-m","doobtube.ops.server","--config",config)'
new='exec.Command("python3","-m","scripts.doobtube.dt_r05_service_fixture","--config",config)'
if original.count(old)!=1:raise RuntimeError("qualified fixture launch site drifted")
path.write_text(original.replace(old,new))
try:
    print("Existing actual Go edge and Media handler: replace ONLY Python launcher with DT-R05 service",flush=True)
    subprocess.run(["go","test","-race","-count=1","-v","./doobtube/authgateway","-run","^TestDoobTubeActualPythonAndMedia$"],check=True)
finally:
    path.write_text(original)
