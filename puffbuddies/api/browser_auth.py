"""PB-R06 same-origin browser authentication boundary.

Wallet proof and age decisions remain independently owned. The browser gets
only an HttpOnly app session, never owner credentials or a bearer in JSON.
"""
import json
import re
import time
from puffbuddies.integrations.native_transport import NativeTransport,ProviderOrigin,strict_object

BASE="/api/puffbuddies/v1"
SESSION="__Host-pb-session"
CHALLENGE="__Host-pb-challenge"
TOKEN=re.compile(r"^[0-9a-f]{64}$")
ADDRESS=re.compile(r"^0x[0-9a-f]{40}$")
SIGNATURE=re.compile(r"^0x(?:[0-9a-fA-F]{2}){1,2048}$")
CLIENT="web-v1"

class Denied(ValueError):pass

def exact(value,keys):
    if not isinstance(value,dict) or set(value)!=set(keys):raise Denied("request schema")
    return value

def token(value):
    if not isinstance(value,str) or not TOKEN.fullmatch(value):raise Denied("opaque reference")
    return value

def cookie(name,value,age):
    return f"{name}={value}; Path=/; Max-Age={age}; Secure; HttpOnly; SameSite=Strict"

def read_cookies(raw):
    if not isinstance(raw,str) or len(raw)>8192:raise Denied("cookie size")
    out={}
    for piece in raw.split(";"):
        if not piece.strip():continue
        key,sep,value=piece.strip().partition("=")
        if key not in (SESSION,CHALLENGE):continue
        if not sep or key in out:raise Denied("ambiguous session")
        out[key]=token(value)
    return out

class WalletControl:
    def __init__(self,providers,origin,credential,clock=time.time):
        self.providers=providers
        self.chain=providers.chain.config.chain_id
        self.clock=clock
        self.routes={}
        for name in ("begin","complete","revoke","revoke-all"):
            path="/control/420Wallet/"+name
            self.routes[name]=NativeTransport(ProviderOrigin(origin),timeout=4,max_bytes=16384,
                                             private_path=path,service_credential=credential)
    def call(self,name,body):
        self.providers.chain.service("420Wallet")
        return self.routes[name].request("POST","/control/420Wallet/"+name,body)
    def begin(self,address,kind,chain):
        if type(chain)is not int or chain!=self.chain or not isinstance(address,str) or not ADDRESS.fullmatch(address) or address=="0x"+"0"*40 or kind not in ("eoa","contract"):
            raise Denied("wallet binding")
        out=exact(self.call("begin",{"address":address,"kind":kind}),("challenge_id","message","expires_at_epoch"))
        cid=token(out["challenge_id"])
        expires=out["expires_at_epoch"]
        now=int(self.clock())
        if type(expires)is not int or not now<expires<=now+120:raise Denied("challenge expiry")
        expected=(f"420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\n"
                  f"Application: puffbuddies\nChain ID: {chain}\nWallet: {address}\nWallet Kind: {kind}\n"
                  f"Nonce: {cid}\nExpires (Unix): {expires}\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority.")
        if out["message"]!=expected:raise Denied("untrusted challenge")
        return cid,expected,expires
    def complete(self,cid,signature):
        if not isinstance(signature,str) or not SIGNATURE.fullmatch(signature):raise Denied("invalid proof")
        out=exact(self.call("complete",{"challenge_id":token(cid),"signature":signature}),("token",))
        issued=token(out["token"])
        session=self.providers.authenticate(issued,now_epoch=int(self.clock()))
        if session is None or session.revoked or not 0<session.expires_at_epoch-int(self.clock())<=900:
            raise Denied("invalid owner session")
        return issued,session
    def revoke(self,issued,all_clients=False):
        out=exact(self.call("revoke-all" if all_clients else "revoke",{"token":token(issued)}),("accepted",))
        if out["accepted"] is not True:raise Denied("revocation not confirmed")

class AuthEdge:
    def __init__(self,api,store,providers,hosts,wallet,clock=time.time):
        self.api,self.store,self.providers,self.hosts,self.wallet,self.clock=api,store,providers,hosts,wallet,clock
    def _reply(self,start,status,data,changes=()):
        body=json.dumps(data,separators=(",",":"),allow_nan=False).encode()
        headers=[("Content-Type","application/json"),("Cache-Control","no-store, max-age=0"),
                 ("X-Content-Type-Options","nosniff"),("Referrer-Policy","no-referrer"),
                 ("Content-Length",str(len(body)))]
        headers.extend(("Set-Cookie",x) for x in changes)
        start(f"{status} "+{200:"OK",400:"Bad Request",401:"Unauthorized",403:"Forbidden",404:"Not Found",429:"Too Many Requests",503:"Service Unavailable"}[status],headers)
        return [body]
    def _browser(self,e,*,mutation):
        host=e.get("HTTP_HOST")
        if host not in self.hosts or e.get("wsgi.url_scheme")!="https" or e.get("HTTP_X_PUFFBUDDIES_CLIENT")!=CLIENT:
            raise Denied("browser origin")
        if e.get("HTTP_SEC_FETCH_SITE","same-origin")!="same-origin":raise Denied("cross-site")
        origin=e.get("HTTP_ORIGIN")
        if (mutation or origin) and origin!="https://"+host:raise Denied("origin mismatch")
        if e.get("HTTP_AUTHORIZATION"):raise Denied("ambiguous authentication")
    def _body(self,e):
        if e.get("CONTENT_TYPE")!="application/json" or e.get("HTTP_TRANSFER_ENCODING"):raise Denied("invalid content type")
        try:n=int(e.get("CONTENT_LENGTH","0"))
        except ValueError:raise Denied("invalid length") from None
        if not 1<=n<=8192:raise Denied("invalid length")
        raw=e["wsgi.input"].read(n)
        if len(raw)!=n:raise Denied("truncated body")
        return strict_object(raw)
    def _native(self,e,start):
        # Native clients receive a short-lived owner grant only after the same
        # canonical Wallet proof. Browser cookie/Origin requests cannot enter
        # this transport. No CORS response or alternate identity authority.
        try:
            host=e.get("HTTP_HOST")
            if (host not in self.hosts or e.get("wsgi.url_scheme")!="https"
                or e.get("HTTP_X_PUFFBUDDIES_CLIENT") not in ("android-v1","ios-v1")
                or e.get("HTTP_COOKIE") or e.get("HTTP_ORIGIN")
                or e.get("HTTP_SEC_FETCH_SITE") or e.get("QUERY_STRING")):
                raise Denied("native transport")
            if self.wallet is None:return self._reply(start,503,{"error":"authentication_unavailable"})
            name=e["PATH_INFO"].removeprefix(BASE+"/native-auth/")
            method=e.get("REQUEST_METHOD")
            auth=e.get("HTTP_AUTHORIZATION","")
            now=int(self.clock())
            if name=="config" and method=="GET":
                if auth or e.get("CONTENT_LENGTH","") not in ("","0"):raise Denied("unexpected native authority")
                return self._reply(start,200,{"chainId":self.wallet.chain,"adultFloor":18,"walletProofRequired":True})
            if name not in ("challenge","complete","sign-out","sign-out-all") or method!="POST":
                return self._reply(start,404,{"error":"request_denied"})
            if not self.store.allow(session_ref="auth:source:"+e.get("REMOTE_ADDR","unknown"),route_id="auth:"+name,now_epoch=now):
                return self._reply(start,429,{"error":"request_denied"})
            data=self._body(e)
            if name=="challenge":
                if auth:raise Denied("unexpected native authority")
                data=exact(data,("address","kind","chainId"))
                if not self.store.allow(session_ref="auth:global",route_id="challenge",now_epoch=now):
                    return self._reply(start,429,{"error":"request_denied"})
                cid,message,expires=self.wallet.begin(data["address"],data["kind"],data["chainId"])
                return self._reply(start,200,{"challengeId":cid,"message":message,"expiresAt":expires})
            if name=="complete":
                if auth:raise Denied("unexpected native authority")
                data=exact(data,("challengeId","signature"))
                issued,session=self.wallet.complete(token(data["challengeId"]),data["signature"])
                try:
                    result=self.store_session(session)
                    if session.expires_at_epoch<=int(self.clock()):raise Denied("expired grant")
                except Exception:
                    try:self.wallet.revoke(issued)
                    except Exception:pass
                    raise
                return self._reply(start,200,result|{"token":issued})
            exact(data,())
            if not auth.startswith("Bearer "):return self._reply(start,401,{"error":"request_denied"})
            issued=token(auth[7:])
            current=self.providers.authenticate(issued,now_epoch=now)
            if current is None or current.revoked or current.expires_at_epoch<=now:
                return self._reply(start,401,{"error":"request_denied"})
            self.wallet.revoke(issued,all_clients=name=="sign-out-all")
            with self.store.transaction():
                profile=self.store.subject(current,allow_deleted=True)
                if not self.store.marker(profile).deletion_complete:
                    from puffbuddies.api.reviews import wallet_proof
                    wallet_proof(self.store,profile,now)
            return self._reply(start,200,{"signedOut":True})
        except (Denied,ValueError,TypeError,KeyError):
            return self._reply(start,403,{"error":"request_denied"})
        except Exception:
            return self._reply(start,503,{"error":"authentication_unavailable"})
    def __call__(self,e,start):
        path=e.get("PATH_INFO","")
        method=e.get("REQUEST_METHOD","")
        if path.startswith(BASE+"/native-auth/"):return self._native(e,start)
        auth_route=path.startswith(BASE+"/auth/")
        raw=e.get("HTTP_COOKIE","")
        if not auth_route and SESSION not in raw and CHALLENGE not in raw:
            return self.api(e,start)
        try:
            cookies=read_cookies(raw)
            if not auth_route:
                if SESSION not in cookies:
                    return self.api(e,start)
                self._browser(e,mutation=method!="GET")
                e=dict(e)
                e["HTTP_AUTHORIZATION"]="Bearer "+cookies[SESSION]
                return self.api(e,start)
            self._browser(e,mutation=method!="GET")
            if e.get("QUERY_STRING"):raise Denied("canonical path")
            if self.wallet is None:return self._reply(start,503,{"error":"authentication_unavailable"})
            now=int(self.clock())
            name=path.removeprefix(BASE+"/auth/")
            if name=="config" and method=="GET":
                if e.get("CONTENT_LENGTH","") not in ("","0"):raise Denied("body")
                return self._reply(start,200,{"chainId":self.wallet.chain,"adultFloor":18,"walletProofRequired":True})
            if name not in ("challenge","complete","sign-out","sign-out-all") or method!="POST":
                return self._reply(start,404,{"error":"request_denied"})
            # Anonymous entry is bounded by observed connection address and a
            # global application bucket; never trust X-Forwarded-For.
            ip=e.get("REMOTE_ADDR","unknown")
            if not self.store.allow(session_ref="auth:source:"+ip,route_id="auth:"+name,now_epoch=now):
                return self._reply(start,429,{"error":"request_denied"})
            data=self._body(e)
            if name=="challenge":
                data=exact(data,("address","kind","chainId"))
                if not self.store.allow(session_ref="auth:global",route_id="challenge",now_epoch=now):
                    return self._reply(start,429,{"error":"request_denied"})
                cid,message,expires=self.wallet.begin(data["address"],data["kind"],data["chainId"])
                return self._reply(start,200,{"message":message,"expiresAt":expires},
                                   (cookie(CHALLENGE,cid,expires-now),))
            if name=="complete":
                data=exact(data,("signature",))
                if CHALLENGE not in cookies:raise Denied("challenge required")
                issued,session=self.wallet.complete(cookies[CHALLENGE],data["signature"])
                try:
                    # Establish durable account binding through the canonical
                    # gateway before issuing a browser session. Refresh also
                    # revokes the previous browser grant; no token is returned.
                    result=self.store_session(session)
                    if SESSION in cookies and cookies[SESSION]!=issued:self.wallet.revoke(cookies[SESSION])
                except Exception:
                    try:self.wallet.revoke(issued)
                    except Exception:pass
                    raise
                age=session.expires_at_epoch-int(self.clock())
                if age<=0:raise Denied("expired grant")
                return self._reply(start,200,result,(cookie(CHALLENGE,"",0),cookie(SESSION,issued,age)))
            exact(data,())
            issued=cookies.get(SESSION)
            if issued:
                current=self.providers.authenticate(issued,now_epoch=now)
                if current is not None:
                    from puffbuddies.api.reviews import wallet_proof
                    self.wallet.revoke(issued,all_clients=name=="sign-out-all")
                    with self.store.transaction():
                        profile=self.store.subject(current,allow_deleted=True)
                        if not self.store.marker(profile).deletion_complete:
                            wallet_proof(self.store,profile,now)
            return self._reply(start,200,{"signedOut":True},(cookie(SESSION,"",0),cookie(CHALLENGE,"",0)))
        except (Denied,ValueError,TypeError,KeyError):
            return self._reply(start,403,{"error":"request_denied"})
        except Exception:
            return self._reply(start,503,{"error":"authentication_unavailable"})
    def store_session(self,session):
        with self.store.transaction():
            p=self.store.subject(session,allow_deleted=True)
            m=self.store.marker(p)
            state=self.store.get("lifecycle",p)
            if not m.deletion_complete and (not state or state.values["state"] not in ("DELETE_REQUESTED","DELETION_IN_PROGRESS")):
                from puffbuddies.api.reviews import wallet_proof
                wallet_proof(self.store,p,int(self.clock()),session.expires_at_epoch)
                m=self.store.marker(p)
            return {"profileId":p,"expiresAt":session.expires_at_epoch,"authorityGeneration":m.generation,
                    "state":"DELETION_COMPLETE" if m.deletion_complete else state.values["state"] if state else "UNREGISTERED"}
