"""Bounded, origin-pinned service transport. No implicit credentials or redirects."""
from __future__ import annotations

from dataclasses import dataclass
import http.client
import ipaddress
import json
import re
import socket
import ssl
import threading
import time
from urllib.parse import urlsplit
from .budget import current, remaining as request_remaining, RequestCancelled

MAX_BODY = 2 << 20
MAX_REQUEST = 128 << 10

class NativeError(RuntimeError):
    def __init__(self, code, status=503):
        super().__init__(code)
        self.code, self.status = code, status

def strict_json(raw):
    def pairs(items):
        result = {}
        for k,v in items:
            if k in result:
                raise ValueError("duplicate JSON key")
            result[k] = v
        return result
    try:
        return json.loads(raw, object_pairs_hook=pairs,
            parse_constant=lambda _: (_ for _ in ()).throw(ValueError("nonfinite JSON")))
    except (ValueError, UnicodeError, RecursionError):
        raise NativeError("INVALID_UPSTREAM_JSON", 502) from None

@dataclass(frozen=True)
class Endpoint:
    origin: str
    address: str
    allow_loopback: bool = False

    def __post_init__(self):
        try:
            u = urlsplit(self.origin)
            ip = ipaddress.ip_address(self.address)
            if (u.scheme not in ("https","http") or not u.hostname or
                u.username is not None or u.password is not None or
                u.path not in ("","/") or u.query or u.fragment or
                not re.fullmatch(r"[a-zA-Z0-9.:\-\[\]]+",u.netloc) or
                not 1 <= (u.port or (443 if u.scheme=="https" else 80)) <= 65535):
                raise ValueError()
            if ip.is_loopback:
                if not self.allow_loopback or u.hostname not in ("localhost","127.0.0.1","::1"):
                    raise ValueError()
            elif not ip.is_global or ip.is_multicast or ip.is_reserved:
                raise ValueError()
            if u.scheme=="http" and not (self.allow_loopback and ip.is_loopback):
                raise ValueError()
        except (ValueError, TypeError, AttributeError):
            raise NativeError("UNTRUSTED_ENDPOINT") from None

class Transport:
    def __init__(self, endpoint, *, deadline=4.0, attempts=2, connections=4,
                 failure_threshold=3, cooldown=15, tls=None):
        if not isinstance(endpoint, Endpoint):
            raise ValueError("pinned endpoint required")
        if not 0.2<=deadline<=15 or not 1<=attempts<=3 or not 1<=connections<=16 or not 1<=failure_threshold<=10 or not 1<=cooldown<=120:
            raise ValueError("transport bounds")
        self.endpoint=endpoint
        self.deadline,self.attempts=deadline,attempts
        self.slots=threading.BoundedSemaphore(connections)
        self.threshold,self.cooldown=failure_threshold,cooldown
        self.lock=threading.Lock()
        self.failures,self.open_until,self.half_open=0,0.0,False
        self.tls=tls or ssl.create_default_context()
        if not self.tls.check_hostname or self.tls.verify_mode!=ssl.CERT_REQUIRED:
            raise ValueError("verified TLS required")

    def _admit(self):
        with self.lock:
            if self.open_until:
                if time.monotonic()<self.open_until or self.half_open:
                    raise NativeError("CIRCUIT_OPEN")
                self.half_open=True

    def _record(self, failed):
        with self.lock:
            if failed:
                self.failures+=1
                if self.failures>=self.threshold or self.half_open:
                    self.open_until=time.monotonic()+self.cooldown
            else:
                self.failures,self.open_until=0,0.0
            self.half_open=False

    def request(self, method, path, *, payload=None, token=None, key=None):
        if method not in ("GET","POST","DELETE") or not isinstance(path,str) or not path.startswith("/v1/") or len(path)>8192 or any(c in path for c in "\r\n\\#") or "//" in path:
            raise NativeError("INVALID_NATIVE_REQUEST",400)
        if token is not None and (not isinstance(token,str) or not re.fullmatch(r"[!-~]{1,8192}",token)):
            raise NativeError("INVALID_SESSION",401)
        headers={"Accept":"application/json","Connection":"close"}
        if token is not None: headers["Authorization"]="Bearer "+token
        body=None
        if payload is not None:
            try: body=json.dumps(payload,allow_nan=False,separators=(",",":")).encode()
            except (TypeError,ValueError): raise NativeError("INVALID_NATIVE_REQUEST",400) from None
            if len(body)>MAX_REQUEST: raise NativeError("REQUEST_TOO_LARGE",413)
            headers["Content-Type"]="application/json"
        if key is not None:
            if not isinstance(key,str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,128}",key):
                raise NativeError("INVALID_IDEMPOTENCY_KEY",400)
            headers["Idempotency-Key"]=key
        try:
            end=time.monotonic()+request_remaining(self.deadline)
            while not self.slots.acquire(timeout=min(.1,max(0,end-time.monotonic()))):
                request_remaining(self.deadline)
                if time.monotonic()>=end: raise NativeError("CONNECTION_LIMIT")
        except RequestCancelled:
            raise NativeError("REQUEST_CANCELLED",504) from None
        try:
            self._admit()
            for attempt in range(self.attempts if method=="GET" else 1):
                try:
                    request_remaining(self.deadline)
                    value=self._once(method,path,headers,body,end)
                    self._record(False)
                    return value
                except RequestCancelled:
                    self._record(False)
                    raise NativeError("REQUEST_CANCELLED",504) from None
                except NativeError as exc:
                    if exc.code=="REQUEST_CANCELLED":
                        self._record(False)
                        raise
                    transient=exc.code in ("UPSTREAM_TIMEOUT","UPSTREAM_UNAVAILABLE")
                    if not transient:
                        self._record(exc.status>=500)
                        raise
                    if method!="GET" or attempt+1==self.attempts or end-time.monotonic()<0.15:
                        self._record(True)
                        raise
                    time.sleep(min(0.05*(2**attempt),max(0,end-time.monotonic())))
        finally:
            self.slots.release()

    def playback(self, method, path, *, token=None, byte_range=None):
        if method not in ("GET","HEAD") or not (re.fullmatch(r"/v1/playback/dt-[0-9a-f]{64}/[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43}",path) or re.fullmatch(r"/v1/broadcast-viewers/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/[1-9][0-9]{0,2}",path) and token is None):
            raise NativeError("INVALID_PLAYBACK",400)
        headers={"Accept":"video/mp4, video/webm","Accept-Encoding":"identity","Connection":"close"}
        if token is not None:
            if not isinstance(token,str) or not re.fullmatch(r"[!-~]{1,8192}",token):raise NativeError("INVALID_SESSION",401)
            headers["Authorization"]="Bearer "+token
        if byte_range is not None:
            match=re.fullmatch(r"bytes=([0-9]{0,9})-([0-9]{0,9})",byte_range)
            if not match or not any(match.groups()):raise NativeError("INVALID_RANGE",416)
            headers["Range"]=byte_range
        end=time.monotonic()+request_remaining(self.deadline)
        if not self.slots.acquire(timeout=min(.1,max(0,end-time.monotonic()))):raise NativeError("CONNECTION_LIMIT")
        try:
            self._admit()
            try:
                value=self._once(method,path,headers,None,end,media=True)
                self._record(False)
                return value
            except NativeError as exc:
                self._record(exc.status>=500)
                raise
        finally:self.slots.release()

    def _once(self,method,path,headers,body,end,*,media=False):
        u=urlsplit(self.endpoint.origin)
        port=u.port or (443 if u.scheme=="https" else 80)
        remaining=end-time.monotonic()
        if remaining<=0: raise NativeError("UPSTREAM_TIMEOUT")
        conn=(http.client.HTTPSConnection(u.hostname,port,timeout=remaining,context=self.tls)
              if u.scheme=="https" else http.client.HTTPConnection(u.hostname,port,timeout=remaining))
        # Bypass DNS and environment proxies: the operator pins the connection IP.
        # HTTPSConnection still verifies the original hostname and SNI.
        def connect(_address,timeout,source_address=None):
            sock=socket.create_connection((self.endpoint.address,port),min(timeout,max(.001,end-time.monotonic())),source_address)
            remaining=end-time.monotonic()
            if remaining<=0:
                sock.close()
                raise TimeoutError()
            # TLS handshake shares the original attempt deadline.
            sock.settimeout(remaining)
            return sock
        conn._create_connection=connect
        timer=None
        monitor=None
        done=threading.Event()
        budget=current.get()
        try:
            conn.connect()
            sock=conn.sock
            remaining=end-time.monotonic()
            if remaining<=0: raise NativeError("UPSTREAM_TIMEOUT")
            sock.settimeout(remaining)
            def abort():
                try: sock.shutdown(socket.SHUT_RDWR)
                except OSError: pass
            timer=threading.Timer(remaining,abort)
            timer.daemon=True
            timer.start()
            if budget:
                def watch():
                    while not done.wait(.05):
                        try: budget.remaining()
                        except RequestCancelled:
                            abort()
                            return
                monitor=threading.Thread(target=watch,daemon=True)
                monitor.start()
            conn.request(method,path,body,headers)
            response=conn.getresponse()
            if 300<=response.status<400:
                raise NativeError("UPSTREAM_REDIRECT_DENIED",502)
            if response.status in (502,503,504):
                raise NativeError("UPSTREAM_UNAVAILABLE")
            if not 200<=response.status<300:
                raise NativeError("UPSTREAM_REJECTED",response.status if 400<=response.status<500 else 502)
            if media:
                # Only media selected by the canonical owner is relayed.
                # Validate all framing before returning any bytes.
                if response.status not in (200,206): raise NativeError("MEDIA_RESPONSE_STATUS",502)
                mime=response.getheader("Content-Type","")
                lengths=response.headers.get_all("Content-Length",[])
                if mime not in ("video/mp4","video/webm") or len(lengths)!=1 or not re.fullmatch(r"[0-9]{1,9}",lengths[0]):
                    raise NativeError("MEDIA_RESPONSE_SCHEMA",502)
                length=int(lengths[0])
                limit=256<<10 if path.startswith("/v1/broadcast-viewers/") else 16<<20
                if not 0<length<=limit or path.startswith("/v1/broadcast-viewers/") and mime!="video/mp4" or response.getheader("Content-Encoding") or response.getheader("Transfer-Encoding"):
                    raise NativeError("MEDIA_RESPONSE_LIMIT",502)
                content_range=response.getheader("Content-Range","")
                if response.status==206:
                    match=re.fullmatch(r"bytes ([0-9]{1,9})-([0-9]{1,9})/([0-9]{1,9})",content_range)
                    if not match:raise NativeError("MEDIA_RANGE_SCHEMA",502)
                    start,last,total=map(int,match.groups())
                    if not 0<=start<=last<total<=limit or last-start+1!=length:
                        raise NativeError("MEDIA_RANGE_SCHEMA",502)
                    requested=headers.get("Range","")
                    spec=re.fullmatch(r"bytes=([0-9]{0,9})-([0-9]{0,9})",requested)
                    if not spec:raise NativeError("MEDIA_RANGE_SCHEMA",502)
                    a,b=spec.groups()
                    expected_start=int(a) if a else max(0,total-int(b))
                    expected_last=min(total-1,int(b)) if a and b else total-1
                    if start!=expected_start or last!=expected_last:raise NativeError("MEDIA_RANGE_MISMATCH",502)
                elif content_range or headers.get("Range"):raise NativeError("MEDIA_RANGE_MISMATCH",502)
                raw=response.read(length+1) if method!="HEAD" else b""
                if method!="HEAD" and len(raw)!=length:raise NativeError("MEDIA_RESPONSE_INCOMPLETE",502)
                request_remaining(self.deadline)
                if time.monotonic()>=end:raise NativeError("UPSTREAM_TIMEOUT")
                return response.status,{"Content-Type":mime,"Content-Length":str(length),"Accept-Ranges":"bytes",**({"Content-Range":content_range} if content_range else {})},raw
            if response.status==204:
                return None
            if response.getheader("Content-Type","").split(";")[0].strip().lower()!="application/json":
                raise NativeError("UPSTREAM_CONTENT_TYPE",502)
            raw=response.read(MAX_BODY+1)
            if len(raw)>MAX_BODY: raise NativeError("UPSTREAM_BODY_LIMIT",502)
            request_remaining(self.deadline)
            if time.monotonic()>=end: raise NativeError("UPSTREAM_TIMEOUT")
            return strict_json(raw)
        except RequestCancelled:
            raise NativeError("REQUEST_CANCELLED",504) from None
        except (TimeoutError,socket.timeout):
            raise NativeError("UPSTREAM_TIMEOUT") from None
        except (OSError,http.client.HTTPException):
            if budget:
                try: budget.remaining()
                except RequestCancelled: raise NativeError("REQUEST_CANCELLED",504) from None
            raise NativeError("UPSTREAM_TIMEOUT" if time.monotonic()>=end else "UPSTREAM_UNAVAILABLE") from None
        finally:
            done.set()
            if timer: timer.cancel()
            conn.close()
            if monitor: monitor.join(.1)
