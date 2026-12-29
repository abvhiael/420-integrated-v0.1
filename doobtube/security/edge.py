"""Authenticate exact loopback edge requests, never trust browser actor headers."""
from __future__ import annotations
import base64
import hashlib
import hmac
import re
import threading
import time
from doobtube.integrations.transport import NativeError, strict_json
from doobtube.api.types import AuthContext

DOMAIN=b"420/DOOBTUBE/EDGE/V1\0"
WALLET=re.compile(r"0x[0-9a-f]{40}\Z")
SUBJECT=re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\Z")
TOKEN=re.compile(r"[A-Za-z0-9_-]{43}\Z")

class EdgeAuthority:
    def __init__(self,key,chain,network,clock=time.time,nonce_store=None):
        if not isinstance(key,bytes) or len(key)!=32: raise ValueError("32-byte independent edge secret required")
        self.key,self.chain,self.network,self.clock=key,chain,network,clock
        self.nonce_store=nonce_store
        self.used={}
        self.lock=threading.Lock()
    def verify(self,header,method,target,body,key):
        if not isinstance(header,str) or len(header)>4096: raise NativeError("AUTH_REQUIRED",401)
        try:
            encoded,signature=header.split(".")
            if not re.fullmatch(r"[A-Za-z0-9_-]+",encoded) or not re.fullmatch(r"[0-9a-f]{64}",signature): raise ValueError()
            raw=base64.b64decode(encoded+"="*(-len(encoded)%4),altchars=b"-_",validate=True)
            if not hmac.compare_digest(hmac.new(self.key,DOMAIN+raw,hashlib.sha256).hexdigest(),signature): raise ValueError()
            a=strict_json(raw)
            if set(a)!={"method","target","body_hash","key","subject","wallet","token","chain","network","expires","nonce"}: raise ValueError()
            now=int(self.clock())
            if (a["method"]!=method or a["target"]!=target or a["body_hash"]!=hashlib.sha256(body).hexdigest() or a["key"]!=key
                or type(a["chain"]) is not int or a["chain"]!=self.chain or a["network"]!=self.network
                or type(a["expires"]) is not int or not now<a["expires"]<=now+10 or not TOKEN.fullmatch(a["nonce"])
                or (a["subject"] and not SUBJECT.fullmatch(a["subject"])) or (a["wallet"] and (not WALLET.fullmatch(a["wallet"]) or a["wallet"]=="0x"+"0"*40))
                or not (a["wallet"] or a["subject"]) or (a["token"] and (not a["wallet"] or not TOKEN.fullmatch(a["token"])))): raise ValueError()
        except (ValueError,TypeError,KeyError,AttributeError,NativeError):
            raise NativeError("AUTH_INVALID",401) from None
        if self.nonce_store is not None:
            try:status=self.nonce_store.consume_nonce(hashlib.sha256(a["nonce"].encode()).hexdigest(),a["expires"],now)
            except Exception:raise NativeError("AUTH_STORE_UNAVAILABLE",503) from None
            if status=="REPLAY":raise NativeError("AUTH_REPLAY",401)
            if status=="EXPIRED":raise NativeError("AUTH_INVALID",401)
            if status!="OK":raise NativeError("AUTH_CAPACITY",503)
            return a
        with self.lock:
            self.used={k:v for k,v in self.used.items() if v>now}
            if a["nonce"] in self.used: raise NativeError("AUTH_REPLAY",401)
            if len(self.used)>=8192: raise NativeError("AUTH_CAPACITY",503)
            self.used[a["nonce"]]=a["expires"]
        return a
    def context(self,a):
        return AuthContext(a["wallet"] or None,self.chain,self.network,frozenset({"doobtube.preferences"}),a["subject"] or None)
