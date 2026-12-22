"""Local process health probe and bounded metrics exporter; no public listener."""
import json
import os
import sys
import time
from pathlib import Path
COMPONENTS={"api","private","worker"}
COUNTERS={"2xx","4xx","5xx","limited","cycles_failed"}

def read_state(path,*,at=None,max_age=90):
    p=Path(path)
    if not p.is_absolute() or p.is_symlink() or not p.is_file() or p.stat().st_size>4096:
        raise ValueError("health state unavailable")
    raw=p.read_bytes()
    if len(raw)>4096:raise ValueError("health state too large")
    d=json.loads(raw)
    now=time.time() if at is None else at
    if (set(d)!={"component","ready","updated_at","counters"} or d["component"] not in COMPONENTS or
        type(d["ready"]) is not bool or type(d["updated_at"]) is not int or not 0<=now-d["updated_at"]<=max_age or
        set(d["counters"])!=COUNTERS or any(type(v) is not int or v<0 for v in d["counters"].values())):
        raise ValueError("invalid or stale health state")
    return d

def metrics(state):
    component=state["component"]
    lines=['doobr_runtime_ready{component="'+component+'"} '+str(int(state["ready"]))]
    for key,value in sorted(state["counters"].items()):
        lines.append('doobr_runtime_count{component="'+component+'",kind="'+key+'"} '+str(value))
    return "\n".join(lines)+"\n"

def main():
    try:
        d=read_state(os.environ["DOOBR_HEALTH_FILE"])
        if sys.argv[1:]==["metrics"]:print(metrics(d),end="");return
        if not d["ready"]:raise ValueError("not ready")
    except Exception:raise SystemExit("DOOBr health unavailable") from None

if __name__=="__main__":main()
