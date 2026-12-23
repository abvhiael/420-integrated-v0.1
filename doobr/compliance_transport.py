"""Scoped Compliance-only HTTPS transport. No proxy, redirects, or token cache."""
import http.client
import json
import os
import re
import ssl
import stat
import time
from urllib.parse import urlsplit
from .signed_authority import require,parse
from .auth import Denied

ROUTES={"doobr":"/api/v1/doobr/decision","doobr-regional":"/api/v1/doobr/regional-approval"}
def scope(value):return isinstance(value,str) and re.fullmatch(r"[A-Za-z0-9_./-]{1,128}",value) is not None

class ScopedCredentialFile:
    """Operator-provisioned, independently scoped credential; reread on every call.
    File contents are opaque, not a local authorization. Compliance introspects
    the actual tenant, route, audience and request binding on every decision.
    """
    def __init__(self,path,origin,audience):
        require(os.path.isabs(os.fspath(path)) and audience in ROUTES)
        self.path,self.origin,self.audience=path,origin,audience
    def credential(self,origin,audience,request):
        require(origin==self.origin and audience==self.audience and scope(request.get("tenant_id")))
        fd=os.open(self.path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
        with os.fdopen(fd,"rb") as f:
            st=os.fstat(f.fileno())
            require(stat.S_ISREG(st.st_mode) and st.st_mode&0o077==0 and st.st_uid in (0,os.geteuid()))
            token=f.read(4097).decode("ascii")
        # Permit precisely one ordinary terminating newline, not hidden whitespace.
        token=token.removesuffix("\n")
        require(re.fullmatch(r"[!-~]{16,4096}",token) is not None)
        return token

class ComplianceHTTP:
    def __init__(self,endpoint,*,approved_origin,audience,credentials,timeout=5,context=None):
        u=urlsplit(approved_origin);p=urlsplit(endpoint)
        require(u.scheme=="https" and u.hostname and not u.username and not u.password and
                not u.path and not u.query and not u.fragment and
                approved_origin=="https://"+u.netloc and not any(c in approved_origin for c in ("\\"," ","\r","\n","?","#")) and
                audience in ROUTES and endpoint==approved_origin+ROUTES[audience] and p.netloc==u.netloc and
                0<timeout<=5)
        self.origin,self.audience,self.credentials,self.timeout=approved_origin,audience,credentials,timeout
        self.host,self.port,self.path=u.hostname,u.port or 443,p.path
        self.context=context if context is not None else ssl.create_default_context()
        require(self.context.check_hostname and self.context.verify_mode==ssl.CERT_REQUIRED)
        self.context.minimum_version=ssl.TLSVersion.TLSv1_2
    def request(self,body):
        conn=None
        try:
            start=time.monotonic();deadline=start+self.timeout
            require(isinstance(body,dict) and scope(body.get("tenant_id")))
            data=json.dumps(body,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode("ascii")
            require(0<len(data)<=16384)
            token=self.credentials.credential(self.origin,self.audience,body)
            require(re.fullmatch(r"[!-~]{16,4096}",token) is not None and time.monotonic()<deadline)
            conn=http.client.HTTPSConnection(self.host,self.port,timeout=deadline-time.monotonic(),context=self.context)
            conn.request("POST",self.path,body=data,headers={"Accept":"application/json","Content-Type":"application/json",
                "Authorization":"Bearer "+token,"Accept-Encoding":"identity","Cache-Control":"no-store","Connection":"close"})
            with conn.getresponse() as response:
                require(response.status==200 and response.headers.get_all("Content-Type")==["application/json"] and
                        response.headers.get("Content-Encoding") is None)
                raw=bytearray()
                while True:
                    left=deadline-time.monotonic();require(left>0 and len(raw)<=32768)
                    if conn.sock is not None:conn.sock.settimeout(left)
                    block=response.read1(min(4096,32769-len(raw)))
                    if not block:break
                    raw.extend(block)
                require(0<len(raw)<=32768 and time.monotonic()<deadline)
            value=parse(bytes(raw));require(isinstance(value,dict) and set(value)=={"payload","signature"})
            return value
        except Denied:raise
        except Exception as exc:raise Denied("current Compliance service unavailable") from exc
        finally:
            if conn is not None:conn.close()
