"""Private deployable HTTP control plane behind the qualified DoobTube Go edge.

The edge owns public TLS, origin/session checks and browser authentication.
This process never listens on a public interface or accepts browser actor
headers. One process owns the existing SQLite database until DT-R06.
"""
from __future__ import annotations
import argparse
import base64
import contextlib
from dataclasses import dataclass
import hashlib
import hmac
import ipaddress
import json
import os
from pathlib import Path
import re
import select
import signal
import socket
import threading
import time
from http.server import ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit

from doobtube.api import Backend, Request, RuntimeConfig
from doobtube.api.persistence import SCHEMA_VERSION, Store
from doobtube.api.types import AuthContext
from doobtube.integrations.budget import Budget, current, checkpoint, remaining, RequestCancelled
from doobtube.integrations.discovery import Discovery
from doobtube.integrations.native import NativeRuntime
from doobtube.integrations.transport import NativeError, strict_json, MAX_REQUEST
from doobtube.ops.config import NonProductionConfig
from doobtube.ops.server import Handler as DevelopmentHandler, runtime_config
from doobtube.security.edge import EdgeAuthority
from doobtube.ops.telemetry import Operations, Suspension, request_class

ORIGIN="https://doobtube.420integrated.org"
ROUTES={"/v1/health":{"GET"},"/v1/readiness":{"GET"},"/v1/feed":{"GET"},
        "/v1/preferences":{"GET","PUT"},"/v1/metrics":{"GET"},"/v1/control/rebuild":{"POST"}}
OPERATIONS={"/v1/metrics":"doobtube.operator.metrics","/v1/control/rebuild":"doobtube.operator.rebuild"}
STATIC_TYPES={".html":"text/html; charset=utf-8",".mjs":"text/javascript; charset=utf-8",
              ".js":"text/javascript; charset=utf-8",".css":"text/css; charset=utf-8",
              ".webp":"image/webp",".png":"image/png",".svg":"image/svg+xml"}
def exact(value,keys):
    return isinstance(value,dict) and set(value)==set(keys)

@dataclass(frozen=True)
class ServiceConfig:
    host:str
    port:int
    chain_id:int
    network:str
    database_path:str
    web_root:str
    discovery:dict
    operator_ref:str
    connections:int=24
    request_seconds:int=12
    drain_seconds:int=15
    database_mode:str='isolated_sqlite'
    suspension_file:str|None=None

    @classmethod
    def load(cls,path):
        raw=Path(path).read_bytes()
        if len(raw)>65536: raise ValueError("configuration too large")
        d=strict_json(raw)
        if not exact(d,("schema","bind","runtime","nativeDiscovery","operatorRef","limits")) or d["schema"]!="doobtube-service-v1":
            raise ValueError("service configuration schema")
        b,rt,limits=d["bind"],d["runtime"],d["limits"]
        if not exact(b,("host","port")) or not exact(rt,("chainId","network","databasePath","webRoot","databaseMode")) or not isinstance(limits,dict) or set(limits) not in ({"connections","requestSeconds","drainSeconds"},{"connections","requestSeconds","drainSeconds","suspensionFile"}):
            raise ValueError("service configuration fields")
        c=cls(b["host"],b["port"],rt["chainId"],rt["network"],rt["databasePath"],rt["webRoot"],d["nativeDiscovery"],d["operatorRef"],limits["connections"],limits["requestSeconds"],limits["drainSeconds"],rt["databaseMode"],limits.get("suspensionFile"))
        c.validate()
        return c

    def validate(self):
        if self.host!="127.0.0.1" or type(self.port) is not int or not 1<=self.port<=65535:
            raise ValueError("private literal loopback listener required")
        if type(self.chain_id) is not int or not 1<=self.chain_id<=9007199254740991 or not isinstance(self.network,str) or not re.fullmatch(r"[a-zA-Z0-9_-]{1,32}",self.network):
            raise ValueError("exact chain and network required")
        if any(not isinstance(p,str) or not Path(p).is_absolute() for p in (self.database_path,self.web_root)):
            raise ValueError("absolute data and web paths required")
        if not isinstance(self.operator_ref,str) or not re.fullmatch(r"operator:[a-zA-Z0-9_-]{1,64}",self.operator_ref):
            raise ValueError("separate operator principal required")
        if any(type(v) is not int for v in (self.connections,self.request_seconds,self.drain_seconds)) or not 2<=self.connections<=64 or not 2<=self.request_seconds<=12 or not self.request_seconds<=self.drain_seconds<=30:
            raise ValueError("bounded connection and shutdown budgets required")
        if self.database_mode not in ("isolated_sqlite","postgresql"):
            raise ValueError("explicit isolated_sqlite or postgresql persistence required")
        if self.suspension_file is not None and (not isinstance(self.suspension_file,str) or not Path(self.suspension_file).is_absolute()):
            raise ValueError("absolute suspension file required")
        d=self.discovery
        if not isinstance(d,dict) or not {"manifest","publicKey","publicKeySha256","pins","revisionFloors"}==set(d) or not isinstance(d["pins"],dict) or "420Media" not in d["pins"] or not isinstance(d["revisionFloors"],dict):
            raise ValueError("signed discovery and pinned Media required")
        if any(not isinstance(d[k],str) or not Path(d[k]).is_absolute() for k in ("manifest","publicKey")):
            raise ValueError("absolute discovery paths required")
        # Constructor validates exact origins, literal public IPs and revision floors.
        Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],self.chain_id,self.network,d["pins"],revisions=d["revisionFloors"])

def secret(name):
    value=os.environ.get(name,"")
    if not re.fullmatch(r"[A-Za-z0-9_-]{43}",value): raise ValueError("missing or malformed service secret")
    raw=base64.urlsafe_b64decode(value+"=")
    if len(raw)!=32 or base64.urlsafe_b64encode(raw).decode().rstrip("=")!=value: raise ValueError("noncanonical service secret")
    return raw

class ServiceHandler(DevelopmentHandler):
    server_version="DoobTubeService/1"
    protocol_version="HTTP/1.1"
    def version_string(self): return self.server_version
    def log_message(self,*args): pass # No URLs, query strings, headers or payloads in access logs.
    def setup(self):
        self.request.settimeout(min(4,self.server.config.request_seconds))
        super().setup()
    def send_response(self,code,message=None):
        self.response_status=code
        super().send_response(code,message)
    def handle(self):
        begin=time.monotonic();self.response_status=0;self.operation='invalid';self.playback_slot=False
        def disconnected():
            try:
                if not select.select([self.connection],[],[],0)[0]: return False
                return self.connection.recv(1,socket.MSG_PEEK|socket.MSG_DONTWAIT)==b""
            except BlockingIOError: return False
            except OSError: return True
        self.budget=Budget(self.server.config.request_seconds,disconnected)
        def abort():
            self.budget.cancelled.set()
            try:self.connection.shutdown(socket.SHUT_RDWR)
            except OSError:pass
        timer=threading.Timer(self.server.config.request_seconds+0.25,abort);timer.daemon=True;timer.start()
        token=current.set(self.budget)
        try:
            self.handle_one_request()
        except (OSError,RequestCancelled): self.response_status=0
        finally:
            if self.playback_slot:self.server.playback_slots.release()
            timer.cancel();current.reset(token);self.close_connection=True
            cancelled=self.budget.cancelled.is_set()
            self.server.operations.observe(self.operation,0 if cancelled else self.response_status,time.monotonic()-begin,cancelled)
    def end_headers(self):
        self.send_header("Connection","close")
        self.send_header("X-DoobTube-API-Version","v1")
        self.send_header("Referrer-Policy","no-referrer")
        self.send_header("X-Frame-Options","DENY")
        self.send_header("Permissions-Policy","camera=(self), microphone=(self), geolocation=()")
        self.send_header("Content-Security-Policy","default-src 'self'; connect-src 'self'; media-src 'self' blob:; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'self'")
        super().end_headers()
    def _json(self,status,body):
        data=json.dumps(body,separators=(",",":"),allow_nan=False).encode()
        self.send_response(status);self.send_header("Content-Type","application/json")
        self.send_header("Cache-Control","no-store");self.send_header("X-Content-Type-Options","nosniff")
        self.send_header("Content-Length",str(len(data)));self.end_headers()
        if self.command!="HEAD":self.wfile.write(data)
    def error(self,status,code):
        self._json(status,{"version":"v1","error":{"code":code,"message":"request rejected" if status<500 else "service unavailable"}})
    def send_error(self,code,message=None,explain=None):
        self.error(code,"INVALID_HTTP_REQUEST" if code!=501 else "METHOD_NOT_SUPPORTED")
    def handle_expect_100(self):
        self.error(417,"EXPECTATION_UNSUPPORTED")
        return False
    def _validate(self):
        raw_target=self.requestline.split()[1] if len(self.requestline.split())>=2 else ''
        if raw_target!=self.path or len(self.path)>8192 or not self.path.startswith("/") or self.path.startswith("//") or re.search(r"[\x00-\x20\\#]",self.path):
            raise NativeError("INVALID_TARGET",400)
        if sum(len(k)+len(v)+4 for k,v in self.headers.items())>16384: raise NativeError("HEADER_LIMIT",431)
        for key in ("Host","Content-Length","Content-Type","Content-Encoding","Authorization","X-DoobTube-Assertion","Idempotency-Key"):
            if len(self.headers.get_all(key,[]))>1:raise NativeError("DUPLICATE_HEADER",400)
        if self.headers.get("Host")!=f"127.0.0.1:{self.server.server_port}":
            raise NativeError("INVALID_HOST",400)
        if self.headers.get("Transfer-Encoding") or self.headers.get("Content-Encoding") or self.headers.get("Expect"):
            raise NativeError("UNSUPPORTED_FRAMING",400)
        raw=self.headers.get("Content-Length","0")
        if not re.fullmatch(r"[0-9]{1,9}",raw):raise NativeError("INVALID_LENGTH",400)
        n=int(raw)
        if n>MAX_REQUEST:raise NativeError("BODY_LIMIT",413)
        if self.command in ("GET","HEAD","DELETE") and n:raise NativeError("UNEXPECTED_BODY",400)
        if self.command in ("POST","PUT") and (self.headers.get("Content-Type")!="application/json" or not n):raise NativeError("JSON_REQUIRED",415)
        parsed=urlsplit(self.path)
        if parsed.scheme or parsed.netloc or "%" in parsed.path or any(p in (".","..") for p in parsed.path.split("/")):raise NativeError("INVALID_TARGET",400)
        q=parse_qs(parsed.query,keep_blank_values=True,max_num_fields=8,encoding="utf-8",errors="strict")
        if any(len(v)!=1 for v in q.values()):raise NativeError("DUPLICATE_QUERY",400)
        checkpoint()
        return parsed,{k:v[0] for k,v in q.items()},n
    def _operator(self,path):
        # The Go edge strips Authorization. These endpoints are for the
        # colocated operator only, with a separate non-Wallet service principal.
        supplied=self.headers.get("Authorization","")
        if self.headers.get("Origin") or self.headers.get("Cookie") or self.headers.get("X-DoobTube-Assertion") or not hmac.compare_digest(hashlib.sha256(supplied.encode()).digest(),self.server.operator_digest):
            raise NativeError("OPERATOR_AUTH_REQUIRED",401)
        return AuthContext(None,self.server.config.chain_id,self.server.config.network,
                           frozenset({OPERATIONS[path]}),operator_ref=self.server.config.operator_ref)
    def _dispatch(self):
        try:
            parsed,q,n=self._validate();p=parsed.path
            self.operation=request_class(self.command,p)
            if self.command in ('GET','HEAD') and self.operation in ('playback','live_view'):
                self.playback_slot=self.server.playback_slots.acquire(blocking=False)
                if not self.playback_slot:
                    self.server.backend.metrics.inc('playback_admission_rejected_total')
                    return self.error(503,'PLAYBACK_CAPACITY')
            suspended=self.server.suspension.state()
            if p=="/runtime-config.json" and self.command=="GET" and not q:
                cfg=runtime_config(self.server.cfg,self.server.backend.native_runtime,True)
                cfg["execution"]["status"]="SERVICE_CONFIGURED_LIVE_ACCEPTANCE_PENDING"
                cfg["execution"]["requireHTTPS"]=True
                cfg["features"]["feed"]=cfg["services"]["media"]["baseUrl"] is not None
                if "upload" in suspended:cfg["features"]["upload"]=False
                if "broadcast" in suspended:cfg["features"]["livestreaming"]=False
                return self._json(200,cfg)
            if p in ROUTES:
                if self.command not in ROUTES[p]:return self.error(405,"METHOD_NOT_ALLOWED")
                if p!="/v1/feed" and q or p=="/v1/feed" and set(q)-{"limit","cursor"}:return self.error(400,"INVALID_QUERY")
                if p=="/v1/preferences":
                    return self._protected()
                auth=self._operator(p) if p in OPERATIONS else None
                if self.server.suspension.blocks(self.command,p,suspended):return self.error(503,'FEATURE_SUSPENDED')
                data={}
                if n:
                    raw=self.rfile.read(n)
                    if len(raw)!=n:raise NativeError("INCOMPLETE_BODY",400)
                    try:data=strict_json(raw)
                    except NativeError:raise NativeError("INVALID_JSON",400) from None
                    if not isinstance(data,dict):raise NativeError("INVALID_JSON",400)
                req=Request(self.command,p,q,{"Idempotency-Key":self.headers.get("Idempotency-Key","")},data,auth)
                if p=="/v1/readiness":
                    with self.server.serial():
                        schema=self.server.schema()
                    out=self.server.backend.handle(req)
                    body=dict(out.body);info=dict(body["data"])
                    info.update({"persistence_mode":self.server.config.database_mode,"schema_version":1,"database_schema_version":schema,"required_database_schema_version":SCHEMA_VERSION,"database_ready":schema==SCHEMA_VERSION,"service_mode":"private_edge_backend","live_qualified":False})
                    ready=out.status==200 and schema==SCHEMA_VERSION and not self.server.draining.is_set()
                    info["status"]="ready" if ready else "not_ready"
                    info["suspended_features"]=sorted(suspended)
                    return self._json(200 if ready else 503,{"version":"v1","data":info})
                if p in OPERATIONS:
                    with self.server.serial():out=self.server.backend.handle(req)
                else:out=self.server.backend.handle(req)
                if p=="/v1/metrics" and out.status==200:
                    body=dict(out.body);body["data"]={**body["data"],"operations":self.server.operations.snapshot(),"capacity":self.server.capacity(),"suspended_features":sorted(suspended)}
                    return self._json(200,body)
                return self._json(out.status,dict(out.body))
            if p.startswith("/native/media/"):
                if self._protected():return
                if self.command!="GET" and not (self.command=="HEAD" and p.startswith(("/native/media/v1/playback/","/native/media/v1/broadcast-viewers/"))):return self.error(405,"METHOD_NOT_ALLOWED")
                return self._native(parsed)
            if p.startswith(("/v1/","/native/","/doobtube-auth/","/420id-api/")):return self.error(404,"NOT_FOUND")
            if self.command not in ("GET","HEAD") or q:return self.error(404,"NOT_FOUND")
            rel=p.lstrip("/") or "index.html"
            target=(self.server.web_root/rel).resolve()
            content_type=STATIC_TYPES.get(target.suffix)\n            if rel in ("build-meta.json","asset-manifest.json") and target==self.server.web_root/rel:content_type="application/json"\n            if self.server.web_root not in target.parents or not content_type or not target.is_file():return self.error(404,"NOT_FOUND")
            if target.stat().st_size>8<<20:return self.error(503,"STATIC_FILE_LIMIT")
            payload=target.read_bytes()
            self.send_response(200);self.send_header("Content-Type",content_type)
            self.send_header("Cache-Control","no-store");self.send_header("X-Content-Type-Options","nosniff")
            self.send_header("Content-Length",str(len(payload)));self.end_headers()
            if self.command!="HEAD":self.wfile.write(payload)
        except NativeError as exc:self.error(exc.status,exc.code)
        except RequestCancelled:self.error(504,"REQUEST_CANCELLED")
        except (ValueError,TypeError,UnicodeError):self.error(400,"INVALID_REQUEST")
        except OSError:raise
        except Exception:
            self.server.backend.metrics.inc("http_internal_errors_total")
            self.error(503,"INTERNAL_UNAVAILABLE")
    do_GET=do_POST=do_PUT=do_DELETE=do_HEAD=_dispatch
    do_OPTIONS=do_PATCH=do_TRACE=do_CONNECT=_dispatch

class Service(ThreadingHTTPServer):
    daemon_threads=False
    block_on_close=True
    request_queue_size=64
    def __init__(self,config,backend,edge,operator_key):
        if len(operator_key)!=32 or hmac.compare_digest(operator_key,edge.key):raise ValueError("independent operator secret required")
        self.config=config;self.backend=backend;self.edge=edge
        self.edge.nonce_store=backend.store
        self.cfg=NonProductionConfig(config.host,config.port,config.chain_id,config.network,config.database_path,config.web_root,auth_edge=True)
        self.web_root=Path(config.web_root).resolve()
        self.operator_digest=hashlib.sha256(b"Bearer "+base64.urlsafe_b64encode(operator_key).rstrip(b"=")).digest()
        self.slots=threading.BoundedSemaphore(config.connections)
        # Whole-object relay buffers are bounded separately from control traffic.
        self.playback_limit=min(4,max(1,config.connections//2))
        self.playback_slots=threading.BoundedSemaphore(self.playback_limit)
        self.preference_lock=threading.RLock()
        self.active=set();self.lock=threading.Lock();self.draining=threading.Event()
        self.operations=Operations();self.suspension=Suspension(config.suspension_file)
        super().__init__((config.host,config.port),ServiceHandler)
    @contextlib.contextmanager
    def serial(self):
        if self.backend.store.db.postgres:
            # Transaction and key locks are enforced by the database, not this process.
            checkpoint()
            yield
            return
        if not self.preference_lock.acquire(timeout=remaining(5)):raise NativeError("DATABASE_BUSY")
        try:
            checkpoint()
            yield
        finally:self.preference_lock.release()
    def schema(self):
        row=self.backend.store.db.execute("SELECT v FROM meta WHERE k='schema_version'").fetchone()
        return int(row["v"]) if row else None
    def capacity(self):
        with self.lock:return {"active_connections":len(self.active),"connection_limit":self.config.connections,"playback_limit":self.playback_limit,"request_seconds":self.config.request_seconds,"draining":self.draining.is_set()}
    def process_request(self,request,client_address):
        if self.draining.is_set() or not self.slots.acquire(blocking=False):
            self.operations.observe('admission',503,0,False)
            try:
                request.settimeout(.1)
                body=b'{"version":"v1","error":{"code":"CONNECTION_LIMIT","message":"service unavailable"}}'
                request.sendall(b"HTTP/1.1 503 Service Unavailable\r\nContent-Type: application/json\r\nConnection: close\r\nContent-Length: "+str(len(body)).encode()+b"\r\n\r\n"+body)
            except OSError:pass
            self.shutdown_request(request);return
        with self.lock:self.active.add(request)
        try:super().process_request(request,client_address)
        except BaseException:
            with self.lock:self.active.discard(request)
            self.slots.release();self.shutdown_request(request);raise
    def process_request_thread(self,request,client_address):
        try:super().process_request_thread(request,client_address)
        finally:
            with self.lock:self.active.discard(request)
            self.slots.release()
    def handle_error(self,request,client_address):
        self.backend.metrics.inc("http_connection_errors_total")
    def drain(self):
        self.draining.set()
        self.shutdown()
        end=time.monotonic()+self.config.drain_seconds
        while time.monotonic()<end:
            with self.lock:
                if not self.active:break
            time.sleep(.025)
        with self.lock:
            for conn in self.active:
                try:conn.shutdown(socket.SHUT_RDWR)
                except OSError:pass
        self.server_close()
        self.backend.close()

def create_service(cfg):
    cfg.validate()
    root=Path(cfg.web_root)
    if not (root/"index.html").is_file():raise ValueError("built static client required")
    d=cfg.discovery
    discovery=Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],cfg.chain_id,cfg.network,d["pins"],revisions=d["revisionFloors"])
    edge_key=secret("DOOBTUBE_EDGE_KEY");operator_key=secret("DOOBTUBE_OPERATOR_KEY")
    if hmac.compare_digest(edge_key,operator_key):raise ValueError("independent secrets required")
    if cfg.database_mode=="postgresql":
        dsn=os.environ.get("DOOBTUBE_DATABASE_DSN")
        if not dsn:raise ValueError("runtime PostgreSQL credential required")
        store=Store(cfg.database_path,dsn=dsn,pool_size=min(cfg.connections,16))
        try:store.verify_runtime_role()
        except BaseException:store.close();raise
    else:
        if os.environ.get("DOOBTUBE_DATABASE_DSN"):raise ValueError("SQLite isolation must be explicit")
        Path(cfg.database_path).parent.mkdir(parents=True,exist_ok=True)
        store=Store(cfg.database_path)
    backend=Backend(RuntimeConfig(cfg.chain_id,cfg.network,cfg.database_path,secret_provider_ref="env://doobtube"),store=store,native_runtime=NativeRuntime(discovery,gateway_configured=True))
    try:return Service(cfg,backend,EdgeAuthority(edge_key,cfg.chain_id,cfg.network),operator_key)
    except BaseException:backend.close();raise

def main(argv=None):
    import logging
    logging.basicConfig(level=logging.INFO,format='%(message)s')
    p=argparse.ArgumentParser(description="Private DoobTube HTTP control plane")
    p.add_argument("--config",required=True);args=p.parse_args(argv)
    server=create_service(ServiceConfig.load(args.config))
    stop=threading.Event()
    for sig in (signal.SIGTERM,signal.SIGINT):signal.signal(sig,lambda *_:stop.set())
    thread=threading.Thread(target=server.serve_forever,kwargs={"poll_interval":.1});thread.start()
    try:
        while thread.is_alive() and not stop.wait(.2):pass
    finally:
        server.drain();thread.join()
    return 0

if __name__=="__main__":raise SystemExit(main())
