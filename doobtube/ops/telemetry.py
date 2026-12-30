"""Bounded operational telemetry; never record request-derived identifiers or text."""
import json
import logging
import threading
import time
import uuid
from pathlib import Path

OPERATIONS=("invalid","admission","health","readiness","metrics","static","feed","preferences","upload","playback","live_view","broadcast","owner","rebuild")
LIMITS=(50,100,250,500,1000,2000,5000,12000)
FEATURES=frozenset(("upload","broadcast","rebuild"))

def request_class(method,path):
    exact={"/v1/health":"health","/v1/readiness":"readiness","/v1/metrics":"metrics","/v1/feed":"feed","/v1/preferences":"preferences","/v1/control/rebuild":"rebuild"}
    if path in exact:return exact[path]
    if path.startswith("/native/media/v1/uploads/"):return "upload"
    if path.startswith("/native/media/v1/playback/"):return "playback"
    if path.startswith("/native/media/v1/broadcast-viewers/"):return "live_view"
    if path.startswith(("/native/media/v1/broadcast","/native/media/v1/livestream")):return "broadcast"
    if path.startswith("/native/media/"):return "owner"
    if path.startswith(("/v1/","/native/","/doobtube-auth/","/420id-api/")):return "invalid"
    return "static"

class Operations:
    """Fixed-cardinality counters and cumulative latency buckets per process."""
    def __init__(self,logger=None,clock=time.monotonic):
        self.lock=threading.Lock();self.clock=clock;self.instance_id=uuid.uuid4().hex
        self.logger=logger if logger is not None else logging.getLogger("doobtube.operations")
        self.rows={key:{"requests":0,"success":0,"client_error":0,"server_error":0,"incomplete":0,"cancelled":0,"latency_ms_le":{str(n):0 for n in LIMITS}} for key in OPERATIONS}
        self.window=int(clock());self.emitted=0;self.suppressed=0

    def observe(self,operation,status,seconds,cancelled):
        operation=operation if operation in OPERATIONS else "invalid"
        status=status if type(status) is int and 100<=status<=599 else 0
        millis=max(0,round(seconds*1000))
        category="incomplete" if not status else "success" if status<400 else "client_error" if status<500 else "server_error"
        with self.lock:
            row=self.rows[operation];row["requests"]+=1;row[category]+=1
            row["cancelled"]+=int(bool(cancelled))
            for n in LIMITS:
                if millis<=n:row["latency_ms_le"][str(n)]+=1
            epoch=int(self.clock())
            if epoch!=self.window:self.window=epoch;self.emitted=0
            emit=self.emitted<10
            if emit:self.emitted+=1
            else:self.suppressed+=1
        if emit:
            # Only constant labels and numerical fields; no path, actor, IP,
            # query, body, header, exception text, or locator is accepted.
            self.logger.info(json.dumps({"event":"http_complete","operation":operation,"status":status,"duration_ms":millis,"cancelled":bool(cancelled)},separators=(",",":")))

    def snapshot(self):
        with self.lock:return {"scope":"process_since_start","instance_id":self.instance_id,"log_suppressed_total":self.suppressed,"routes":json.loads(json.dumps(self.rows))}

class Suspension:
    """Operator-controlled atomic JSON file; absent config preserves legacy mode.
    A configured missing/invalid file suspends new admission, never cleanup.
    """
    def __init__(self,path=None):self.path=Path(path) if path else None
    def state(self):
        if self.path is None:return frozenset()
        try:
            with self.path.open("rb") as f:raw=f.read(1025)
            if len(raw)>1024:raise ValueError("oversized")
            value=json.loads(raw)
            if not isinstance(value,dict) or set(value)!={"schema","suspended"} or value["schema"]!="doobtube-suspension-v1":raise ValueError("schema")
            flags=value["suspended"]
            if not isinstance(flags,list) or len(flags)>len(FEATURES) or any(not isinstance(v,str) or v not in FEATURES for v in flags) or len(set(flags))!=len(flags):raise ValueError("flags")
            return frozenset(flags)
        except (OSError,ValueError,TypeError):return FEATURES
    @staticmethod
    def blocks(method,path,state):
        if method!="POST":return False
        return (("upload" in state and path=="/native/media/v1/uploads/admit") or
                ("broadcast" in state and path in ("/native/media/v1/broadcasts","/native/media/v1/livestreams")) or
                ("rebuild" in state and path=="/v1/control/rebuild"))
