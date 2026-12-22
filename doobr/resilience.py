"""RM14 bounded service admission, redacted telemetry and durable proof fencing."""
import json
import os
import socketserver
import time
from collections import deque
from pathlib import Path
from threading import Lock,BoundedSemaphore
from wsgiref.simple_server import WSGIServer
from .auth import Denied

class NativeNonceLedger:
    def __init__(self,connect):self.connect=connect
    def consume(self,*,tenant,device,nonce,stamp):
        try:
            with self.connect() as db,db.transaction(),db.cursor() as c:
                c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(tenant,))
                # Database clock, advisory lock per tenant/device, bounded live proofs.
                c.execute("SELECT pg_advisory_xact_lock(hashtextextended(%s,42014))",(tenant+":"+device,))
                c.execute("SELECT abs(extract(epoch FROM clock_timestamp())-%s)<=30",(stamp,))
                if c.fetchone()!=(True,):raise Denied("stale native proof")
                c.execute("SELECT doobr_private.rm14_prune_native_nonces(%s)",(device,))
                c.execute("SELECT count(*) FROM doobr_private.native_request_nonces WHERE tenant_id=%s AND device_id=%s",(tenant,device))
                if c.fetchone()[0]>=128:raise Denied("native proof capacity")
                c.execute("""INSERT INTO doobr_private.native_request_nonces(tenant_id,device_id,nonce,expires_at)
                    VALUES(%s,%s,%s,to_timestamp(%s)+interval '31 seconds')
                    ON CONFLICT DO NOTHING RETURNING nonce""",(tenant,device,nonce,stamp))
                if c.fetchone() is None:raise Denied("native proof already consumed")
        except Denied:raise
        except Exception:raise Denied("native proof journal unavailable") from None

class Guard:
    """Per-process global admission. No request/IP/token labels, no attacker-sized map."""
    def __init__(self,component,*,limit=240,window=60,clock=time.monotonic):
        if component not in {"api","private","worker"}:raise ValueError("invalid component")
        self.component,self.limit,self.window,self.clock=component,limit,window,clock
        self.lock=Lock();self.events=deque();self.counts={k:0 for k in ("2xx","4xx","5xx","limited","cycles_failed")}
        self.last_ready=None
    def admit(self):
        with self.lock:
            now=self.clock()
            while self.events and now-self.events[0]>=self.window:self.events.popleft()
            if len(self.events)>=self.limit:self.counts["limited"]+=1;return False
            self.events.append(now);return True
    def count(self,status):
        with self.lock:
            category=status[0]+"xx"
            if category in self.counts:self.counts[category]+=1
    def wrap(self,app):
        from .runtime import response
        def call(env,start):
            def tracked(status,headers,exc_info=None):
                self.count(status)
                if exc_info is None:return start(status,headers)
                return start(status,headers,exc_info)
            if not self.admit():
                return response(tracked,429,{"schema_version":"doobr-error/v1","error":"RATE_LIMITED"})
            return app(env,tracked)
        return call
    def state(self,ready):
        with self.lock:
            if not ready:self.counts["cycles_failed"]+=1
            changed=self.last_ready is not ready;self.last_ready=ready
            return changed,dict(component=self.component,ready=ready,updated_at=int(time.time()),counters=dict(self.counts))

def report_cycle(guard,ready):
    changed,data=guard.state(ready is True)
    if changed:
        print(json.dumps({"event":"runtime_readiness","component":guard.component,"ready":ready is True},separators=(",",":")),flush=True)
    path=os.environ.get("DOOBR_HEALTH_FILE")
    if path:
        try:
            p=Path(path)
            if not p.is_absolute() or p.is_symlink():raise ValueError("invalid health file")
            tmp=p.with_suffix(".tmp")
            fd=os.open(tmp,os.O_WRONLY|os.O_CREAT|os.O_TRUNC|os.O_NOFOLLOW,0o600)
            with os.fdopen(fd,"w") as f:json.dump(data,f,separators=(",",":"))
            os.replace(tmp,p)
        except Exception:
            print('{"event":"health_state_write_failed"}',flush=True)

class ConcurrentServer(socketserver.ThreadingMixIn,WSGIServer):
    daemon_threads=True
    block_on_close=False
    request_queue_size=16
    def __init__(self,*a,**kw):
        self.slots=BoundedSemaphore(8)
        super().__init__(*a,**kw)
    def get_request(self):
        sock,addr=super().get_request();sock.settimeout(5);return sock,addr
    def handle_error(self,*_):pass
    def process_request(self,request,client_address):
        if not self.slots.acquire(blocking=False):
            try:request.sendall(b"HTTP/1.1 503 Service Unavailable\r\nConnection: close\r\nCache-Control: no-store\r\nContent-Length: 0\r\n\r\n")
            except OSError:pass
            self.shutdown_request(request);return
        try:super().process_request(request,client_address)
        except BaseException:self.slots.release();raise
    def process_request_thread(self,request,client_address):
        try:super().process_request_thread(request,client_address)
        finally:self.slots.release()
