"""Verify an externally issued, pinned-key signed Registry release observation.

This consumer descriptor is not a Registry publication transaction and does not
make the signer a Wallet, Rights, Media or economic authority. No signing key
is accepted by the app. All endpoints are independently operator-pinned.
"""
from __future__ import annotations
import base64
import hashlib
from pathlib import Path
import re
import subprocess
import tempfile
import threading
import time
from dataclasses import dataclass
from .ecosystem import SERVICE_IDS, BINDINGS, DependencyMode
from .transport import NativeError, Endpoint, strict_json
from .budget import remaining, RequestCancelled

DOMAIN=b"420/DOOBTUBE/REGISTRY-DISCOVERY/V1\0"
MAX_MANIFEST=256<<10
SCHEMA="doobtube-registry-discovery-v1"

def bounded_file(path, maximum):
    with Path(path).open("rb") as handle:
        raw=handle.read(maximum+1)
    if len(raw)>maximum: raise NativeError("DISCOVERY_FILE_LIMIT")
    return raw

@dataclass(frozen=True)
class Service:
    name: str
    service_id: str
    revision: int
    api_version: str
    endpoint: Endpoint | None
    observed_at: int
    expires_at: int

class Discovery:
    def __init__(self, manifest, public_key, key_sha256, chain_id, network, pins,
                 *, revisions=None, max_age=300, clock=time.time, allow_loopback=False):
        if type(chain_id) is not int or chain_id<=0 or not isinstance(network,str) or not network.strip():
            raise ValueError("network required")
        if not re.fullmatch(r"[0-9a-f]{64}",key_sha256) or not 1<=max_age<=300:
            raise ValueError("trust pin and freshness required")
        self.manifest,self.public_key,self.key_sha256=manifest,public_key,key_sha256
        self.chain_id,self.network,self.clock,self.max_age=chain_id,network,clock,max_age
        self.pins={name:Endpoint(v["origin"],v["address"],allow_loopback) for name,v in pins.items()}
        if set(self.pins)-set(SERVICE_IDS): raise ValueError("unknown service pin")
        self.revisions=dict(revisions or {})
        if any(n not in SERVICE_IDS or type(v) is not int or not 1<=v<=0xffffffff for n,v in self.revisions.items()):
            raise ValueError("invalid revision floor")
        self.lock=threading.Lock()
        self.highwater={}
        self.last_issued=0
        self.last_digest=None

    def load(self):
        try:
            timeout=remaining(3)
        except RequestCancelled:
            raise NativeError("REQUEST_CANCELLED",504) from None
        if not self.lock.acquire(timeout=timeout):
            raise NativeError("DISCOVERY_BUSY")
        try:
            try:
                wrapper=strict_json(bounded_file(self.manifest,MAX_MANIFEST))
                if set(wrapper)!={"payload","signature"}: raise ValueError()
                payload=base64.b64decode(wrapper["payload"],validate=True)
                signature=base64.b64decode(wrapper["signature"],validate=True)
                key=bounded_file(self.public_key,16384)
                if hashlib.sha256(key).hexdigest()!=self.key_sha256 or b"PRIVATE KEY" in key:
                    raise NativeError("DISCOVERY_KEY_MISMATCH")
                if not 128<=len(signature)<=1024: raise ValueError()
                # Verify exact signed bytes using OpenSSL; never invoke a shell.
                with tempfile.TemporaryDirectory() as td:
                    paths=[Path(td)/n for n in ("public.pem","signature","message")]
                    for p,b in zip(paths,(key,signature,DOMAIN+payload)): p.write_bytes(b)
                    verified=subprocess.run(["/usr/bin/openssl","dgst","-sha256","-verify",str(paths[0]),"-signature",str(paths[1]),str(paths[2])],capture_output=True,timeout=remaining(3),check=False)
                    if verified.returncode: raise NativeError("DISCOVERY_SIGNATURE_INVALID")
                remaining(3)
                value=strict_json(payload)
                return self._admit(value,hashlib.sha256(payload).hexdigest())
            except RequestCancelled: raise NativeError("REQUEST_CANCELLED",504) from None
            except NativeError: raise
            except (OSError,ValueError,TypeError,KeyError,AttributeError,subprocess.TimeoutExpired):
                raise NativeError("DISCOVERY_UNAVAILABLE") from None
        finally:
            self.lock.release()

    def _admit(self, v, digest):
        if not isinstance(v,dict) or set(v)!={"schema","chain_id","network","issued_at","expires_at","services"} or v["schema"]!=SCHEMA:
            raise NativeError("DISCOVERY_SCHEMA")
        if type(v["chain_id"]) is not int or v["chain_id"]!=self.chain_id or v["network"]!=self.network:
            raise NativeError("DISCOVERY_NETWORK_MISMATCH")
        now=int(self.clock()); issued,expires=v["issued_at"],v["expires_at"]
        if type(issued) is not int or type(expires) is not int or not issued<=now<expires or now-issued>self.max_age or expires-issued>self.max_age:
            raise NativeError("DISCOVERY_STALE")
        if issued<self.last_issued or (issued==self.last_issued and self.last_digest not in (None,digest)):
            raise NativeError("DISCOVERY_ROLLBACK")
        if not isinstance(v["services"],list) or len(v["services"])>len(SERVICE_IDS):
            raise NativeError("DISCOVERY_SCHEMA")
        seen=set(); active={}; revisions={}
        for row in v["services"]:
            if not isinstance(row,dict) or set(row)!={"name","service_id","revision","active","deprecated","api_version","endpoint"}:
                raise NativeError("DISCOVERY_SCHEMA")
            name=row["name"]; rev=row["revision"]
            if not isinstance(name,str) or name not in SERVICE_IDS or name in seen or row["service_id"]!=SERVICE_IDS[name]:
                raise NativeError("DISCOVERY_SERVICE_SUBSTITUTION")
            seen.add(name)
            if type(rev) is not int or not 1<=rev<=0xffffffff or type(row["active"]) is not bool or type(row["deprecated"]) is not bool:
                raise NativeError("DISCOVERY_SCHEMA")
            if rev<max(self.revisions.get(name,1),self.highwater.get(name,1)):
                raise NativeError("DISCOVERY_REVISION_ROLLBACK")
            revisions[name]=rev
            if not row["active"] or row["deprecated"]: continue
            api=row["api_version"]
            expected="420-search-http-v1" if name=="420Search" else "v1"
            if api!=expected: continue
            pin=self.pins.get(name)
            endpoint=pin if pin and row["endpoint"]==pin.origin else None
            # A substituted endpoint cannot be used, even when the signature is valid.
            if row["endpoint"] is not None and pin and endpoint is None:
                raise NativeError("DISCOVERY_ENDPOINT_SUBSTITUTION")
            active[name]=Service(name,row["service_id"],rev,api,endpoint,issued,expires)
        if "420Registry" not in active: raise NativeError("DISCOVERY_REGISTRY_INACTIVE")
        self.last_issued,self.last_digest=issued,digest
        self.highwater.update(revisions)
        return active
