"""Production-shaped container entrypoint. Validate before starting a role."""
import argparse
import os
import sys
from pathlib import Path
from doobtube.ops.deployment import preflight

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--role",choices=("backend","projector"),required=True)
    p.add_argument("--config",required=True)
    a=p.parse_args()
    root=Path(__file__).resolve().parents[1]
    try:
        preflight(a.config,os.environ.get("DOOBTUBE_SOURCE_SHA",""),root,root/"backend-build.json")
        if a.role=="projector" and not os.environ.get("DOOBTUBE_MEDIA_HISTORY_TOKEN"):raise ValueError()
    except Exception:raise SystemExit("DoobTube container deployment preflight rejected") from None
    module="doobtube.ops.service" if a.role=="backend" else "doobtube.ops.projector"
    os.execv(sys.executable,[sys.executable,"-m",module,"--config",a.config])
if __name__=="__main__":main()
