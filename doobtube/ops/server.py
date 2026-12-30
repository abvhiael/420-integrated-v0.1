"""Loopback-only DoobTube non-production launcher.

This is deliberately not a production ingress. It exposes public DoobTube
read endpoints and the built static client. Authority-bearing writes require a
real deployment authentication/session gateway and are therefore rejected.
"""
from __future__ import annotations

import argparse
from functools import partial
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import base64
import os
import re
import threading
import time
from pathlib import Path
from urllib.parse import parse_qs, urlparse

from doobtube.api import Backend, Request, RuntimeConfig
from doobtube.ops.config import NonProductionConfig
from doobtube.integrations.discovery import Discovery
from doobtube.integrations.native import NativeRuntime
from doobtube.api.owner_feed import public
from doobtube.api.errors import APIError
from doobtube.integrations.transport import NativeError, strict_json
from doobtube.security.edge import EdgeAuthority

def runtime_config(cfg: NonProductionConfig, native=None, auth_edge=False) -> dict:
    origin="https://doobtube.420integrated.org" if auth_edge else f"http://{cfg.host}:{cfg.port}"
    # Browser receives only the same-origin public relay, never native endpoints or secrets.
    status=native.status() if native else None
    media_url=origin+"/native/media" if status and status["public_ready"] else None
    return {
        "schema":"doobtube-web-runtime-v1",
        "site":{"name":"DoobTube","productionOrigin":None},
        "network":{"chainId":cfg.chain_id,"network":cfg.network},
        "services":{
            "doobtube":{"baseUrl":origin},
            "media":{"serviceId":"420/service/media/v1","baseUrl":media_url},
            "search":{"serviceId":"420/service/search/v1","baseUrl":None},
            "notifications":{"serviceId":"420/service/notifications/v1","baseUrl":None},
        },
        "features":{
            "feed":True,"search":bool(status and status["workflows"].get("ecosystem_search",False) and media_url),"playback":bool(media_url),"library":bool(auth_edge and media_url and status.get("media_features",{}).get("media.owner_library_v1") is True),
            "upload":bool(auth_edge and status and status["workflows"]["upload"]),"livestreaming":bool(auth_edge and status and status["workflows"]["livestream"]),"live_viewing":bool(media_url and status and status.get("media_features",{}).get("media.browser_broadcast_v1") is True),"subscriptions":bool(auth_edge and status and status["workflows"].get("subscriptions",False)),
            "moderation":bool(auth_edge and status and status["workflows"].get("moderation",False)),"preferences":bool(auth_edge),"delete":False,"export":False,
        },
        "execution":{
            "status":"NONPRODUCTION_NATIVE_PUBLIC_READS" if media_url else "NONPRODUCTION_LOOPBACK_DEPENDENCIES_UNRESOLVED",
            "accountGateway":bool(auth_edge),
            "requireWalletChainMatch":True,
            "requireHTTPS":False,
        },
    }

class Handler(BaseHTTPRequestHandler):
    server_version="DoobTubeNonProduction/1"

    def _json(self,status:int,body:dict) -> None:
        data=json.dumps(body,separators=(",",":")).encode()
        self.send_response(status)
        self.send_header("Content-Type","application/json")
        self.send_header("Cache-Control","no-store")
        self.send_header("X-Content-Type-Options","nosniff")
        self.send_header("Content-Length",str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _backend(self) -> bool:
        parsed=urlparse(self.path)
        if parsed.path not in {"/v1/health","/v1/readiness","/v1/feed"}:
            return False
        query={k:v[-1] for k,v in parse_qs(parsed.query,keep_blank_values=True).items()}
        response=self.server.backend.handle(Request("GET",parsed.path,query,{},{}))
        self._json(response.status,dict(response.body))
        return True

    def _playback(self,client,path,token=None):
        if self.command not in ("GET","HEAD"):raise NativeError("INVALID_PLAYBACK",405)
        ranges=self.headers.get_all("Range",[])
        if len(ranges)>1:raise NativeError("INVALID_RANGE",416)
        status,headers,data=client.playback(self.command,path,token,ranges[0] if ranges else None)
        self.send_response(status)
        self.send_header("Cache-Control","private, no-store, max-age=0")
        self.send_header("Referrer-Policy","no-referrer")
        self.send_header("X-Content-Type-Options","nosniff")
        for k,v in headers.items():self.send_header(k,v)
        self.end_headers()
        if self.command!="HEAD":self.wfile.write(data)

    def _native(self,parsed):
        native=self.server.backend.native_runtime
        if not native: return self._json(503,{"version":"v1","error":{"code":"DEPENDENCY_UNRESOLVED","message":"native service unavailable"}})
        path=parsed.path.removeprefix("/native/media")
        try:
            query=parse_qs(parsed.query,keep_blank_values=True)
            if any(len(v)!=1 for v in query.values()): raise NativeError("INVALID_QUERY",400)
            q={k:v[0] for k,v in query.items()}
            if path in ("/v1/compatibility","/v1/capabilities") and not q:
                client=native.media()
                data=client.compatibility() if path.endswith("compatibility") else client.capabilities()
            elif re.fullmatch(r"/v1/publications/dt-[0-9a-f]{64}(?:/locator)?",path) and not q and self.command=="GET":
                data=native.media().publication("GET",path.removeprefix("/v1/"))
            elif re.fullmatch(r"/v1/playback/dt-[0-9a-f]{64}/[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43}",path) and not q:
                return self._playback(native.media(),path.removeprefix("/v1/"))
            elif path=="/v1/broadcast-viewers" and not q and self.command=="GET":
                data=native.media().broadcast("GET","broadcast-viewers")
            elif re.fullmatch(r"/v1/broadcast-viewers/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/[1-9][0-9]{0,2}",path) and not q:
                return self._playback(native.media(),path.removeprefix("/v1/"))
            elif re.fullmatch(r"/v1/creators/[A-Za-z0-9._:-]{1,160}",path) and set(q)<= {"cursor","limit"}:
                creator=path.removeprefix("/v1/creators/")
                data=self.server.backend.owner_feed.page(q.get("cursor",""),int(q.get("limit","24")),raw=True,creator=creator)
                data["creator_ref"]=creator
            elif path=="/v1/assets" and set(q)<= {"cursor","limit"}:
                data=self.server.backend.owner_feed.page(q.get("cursor",""),int(q.get("limit","24")),raw=True)
            elif path.startswith("/v1/assets/") and not q:
                from urllib.parse import unquote
                data=native.media().asset(unquote(path.removeprefix("/v1/assets/")))
                if not public(data): raise NativeError("NOT_FOUND",404)
            elif path=="/v1/search" and set(q)<= {"q","cursor","limit"}:
                limit=int(q.get("limit","24"))
                if not 1<=limit<=24:raise NativeError("INVALID_PAGE",400)
                data=native.search().search(q.get("q",""),q.get("cursor",""),limit)
                client=native.media()
                items=[];seen=set()
                for item in data["results"]:
                    if not isinstance(item,dict):raise NativeError("SEARCH_SCHEMA",502)
                    presentation=item.get("presentation",{});provenance=item.get("provenance",{})
                    if not isinstance(presentation,dict) or not isinstance(provenance,dict):raise NativeError("SEARCH_SCHEMA",502)
                    if item.get("domain")!="asset" or presentation.get("category")!="media_asset" or provenance.get("source")!="420Indexer" or provenance.get("chainId")!=client.chain_id:continue
                    canonical=presentation.get("canonicalUrl","")
                    if not isinstance(canonical,str) or not re.fullmatch(r"/media/[A-Za-z0-9._:-]{1,160}",canonical):continue
                    asset_id=canonical.removeprefix("/media/")
                    import hashlib
                    source="media:"+asset_id.lower()
                    stable="srch_"+hashlib.sha256(("420-search-result-v1|asset|420Indexer|"+source).encode()).hexdigest()
                    if item.get("schema")!="420-search-result-v1" or item.get("sourceKey")!=source or item.get("id")!=stable:continue
                    if asset_id in seen:continue
                    try:asset=client.asset(asset_id)
                    except NativeError as exc:
                        if exc.status in (400,403,404,410):continue
                        raise
                    if public(asset):
                        seen.add(asset_id);items.append({"id":asset_id,"owner_ref":asset.get("owner_ref",""),"title":presentation.get("title") or asset_id,"status":asset.get("status")})
                data={"items":items,"next_cursor":data.get("nextCursor") or ""}
            else: raise NativeError("NOT_FOUND",404)
            return self._json(200,{"version":"v1","data":data})
        except APIError as exc: return self._json(exc.status,{"version":"v1","error":{"code":exc.code,"message":exc.message}})
        except (ValueError,TypeError): return self._json(400,{"version":"v1","error":{"code":"INVALID_QUERY","message":"invalid request"}})
        except NativeError as exc: return self._json(exc.status,{"version":"v1","error":{"code":exc.code,"message":"native service request unavailable"}})

    def _protected(self):
        parsed=urlparse(self.path)
        path=parsed.path
        if self.command in ("GET","HEAD") and re.fullmatch(r"/native/media/v1/broadcast-viewers/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/[1-9][0-9]{0,2}",path):return False
        prefs=path=="/v1/preferences" and self.command in ("GET","PUT")
        optional=self.command in ("GET","HEAD") and re.fullmatch(r"/native/media/v1/(?:publications/dt-[0-9a-f]{64}(?:/locator)?|playback/dt-[0-9a-f]{64}/[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43})",path)
        if optional and not self.headers.get("X-DoobTube-Assertion"):return False
        media=path.startswith("/native/media/v1/") and (optional or self.command!="GET" or re.fullmatch(r"/native/media/v1/(?:livestreams/[A-Za-z0-9._:-]{1,160}|uploads/[0-9a-f]{64})",path))
        if self.command=="GET" and re.fullmatch(r"/native/media/v1/broadcasts(?:/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})?",path):media=True
        if self.command=="GET" and (path=="/native/media/v1/library" or re.fullmatch(r"/native/media/v1/publications/dt-[0-9a-f]{64}/(?:deletion|export|hold)",path)):media=True
        if self.command=="GET" and (path=="/native/media/v1/moderation/queue" or re.fullmatch(r"/native/media/v1/moderation/cases/dt-[0-9a-f]{64}(?:/review)?",path)):media=True
        if self.command=="GET" and re.fullmatch(r"/native/media/v1/creator-subscriptions(?:/dt-sub-[0-9a-f]{64}/notices)?",path):media=True
        if not prefs and not media:return False
        if not self.server.edge:
            if self.command=="GET":
                self._json(401,{"version":"v1","error":{"code":"AUTH_REQUIRED","message":"authenticated gateway unavailable"}});return True
            return False
        try:
            lengths=self.headers.get_all("Content-Length",[])
            if self.headers.get("Transfer-Encoding") or len(lengths)>1:raise NativeError("INVALID_BODY",400)
            length=int(lengths[0]) if lengths else 0
            if not 0<=length<=128<<10:raise NativeError("INVALID_BODY",400)
            body=self.rfile.read(length) if length else b""
            if len(body)!=length:raise NativeError("INCOMPLETE_BODY",400)
            headers=self.headers.get_all("X-DoobTube-Assertion",[])
            keys=self.headers.get_all("Idempotency-Key",[])
            if len(headers)!=1 or len(keys)>1:raise NativeError("AUTH_REQUIRED",401)
            key=keys[0] if keys else ""
            a=self.server.edge.verify(headers[0],self.command,self.path,body,key)
            try:payload=strict_json(body) if body else {}
            except NativeError:raise NativeError("INVALID_JSON",400) from None
            if not isinstance(payload,dict):raise NativeError("INVALID_BODY",400)
            if prefs:
                if parsed.query:raise NativeError("INVALID_QUERY",400)
                with (self.server.serial() if hasattr(self.server,"serial") else self.server.preference_lock):
                    res=self.server.backend.handle(Request(self.command,path,{},{"Idempotency-Key":key},payload,self.server.edge.context(a)))
                self._json(res.status,dict(res.body));return True
            if not a["wallet"] or not a["token"]:raise NativeError("WALLET_AUTH_REQUIRED",401)
            suspension=getattr(self.server,"suspension",None)
            if suspension and suspension.blocks(self.command,path,suspension.state()):raise NativeError("FEATURE_SUSPENDED",503)
            native=self.server.backend.native_runtime
            if not native:raise NativeError("DEPENDENCY_UNRESOLVED")
            token=a["token"];wallet=a["wallet"]
            p=path.removeprefix("/native/media/v1/")
            from doobtube.security.relay import admit_relay
            from doobtube.security.policy import SecurityDenied
            try:admit_relay(self.server.backend.store,wallet,self.command,p)
            except SecurityDenied:raise NativeError("RATE_LIMITED",429) from None
            except Exception:raise NativeError("ABUSE_STORE_UNAVAILABLE",503) from None
            query=parse_qs(parsed.query,keep_blank_values=True)
            if any(len(v)!=1 for v in query.values()):raise NativeError("INVALID_QUERY",400)
            q={k:v[0] for k,v in query.items()}
            if re.fullmatch(r"creator-subscriptions(?:/dt-sub-[0-9a-f]{64}(?:/notices)?)?",p):
                if self.command in ("GET","POST") and q or self.command=="DELETE" and set(q)!={"revision"}:raise NativeError("INVALID_QUERY",400)
                data=native.notifications().subscriptions(self.command,p,wallet=wallet,session=token,key=key,payload=payload,revision=q.get("revision"))
                self._json(200,{"version":"v1","data":data});return True
            client=native.media()
            if re.fullmatch(r"publications/dt-[0-9a-f]{64}/(?:deletion|export|hold)",p):
                if q:raise NativeError("INVALID_QUERY",400)
                data=client.deletion(self.command,p,payload=payload if self.command=="POST" else None,session=token,key=key if self.command=="POST" else None,wallet=wallet)
                self._json(200,{"version":"v1","data":data});return True
            if self.command=="GET" and p=="moderation/queue" and set(q)<= {"cursor","limit"}:
                data=client.moderation_queue(q.get("cursor",""),int(q.get("limit","24")),token)
                self._json(200,{"version":"v1","data":data});return True
            if re.fullmatch(r"moderation/cases/dt-[0-9a-f]{64}(?:/review)?",p):
                if q or self.command not in ("GET","POST"):raise NativeError("INVALID_CASE_REQUEST",400)
                data=client.publication_cases(self.command,p.split("/")[2],token,key if self.command=="POST" else None,payload if self.command=="POST" else None,review=p.endswith("/review"))
                self._json(200,{"version":"v1","data":data});return True
            def bind(field):
                if not isinstance(payload.get(field),str) or payload[field].lower()!=wallet:raise NativeError("ACTOR_SUBSTITUTION",403)
                payload[field]=wallet
            if self.command=="POST" and not q:
                if p=="uploads/prepare":raise NativeError("LEGACY_UPLOAD_DISABLED",404)
                elif p=="uploads/admit" or re.fullmatch(r"uploads/[0-9a-f]{64}/(chunk|finish|abandon)",p):data=client.scoped_upload("POST",p,payload,token,key)
                elif re.fullmatch(r"publications/dt-[0-9a-f]{64}",p):data=client.publication("POST",p,payload=payload,session=token,key=key)
                elif p=="broadcasts" or re.fullmatch(r"broadcasts/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/(?:grant|clip|stop)",p):
                    data=client.broadcast("POST",p,payload=payload,session=token,key=key,wallet=wallet)
                elif p=="livestreams":bind("controller");data=client.livestream_create(payload,token,key)
                elif p=="notifications/subscriptions":bind("user_ref");data=client.subscribe(payload,token,key)
                elif p=="signing/intents":bind("wallet");data=client.signing_intent(payload,token,key)
                elif p=="moderation/reports":bind("reporter_ref");data=client.report(payload,token,key)
                elif re.fullmatch(r"livestreams/[A-Za-z0-9._:-]{1,160}/(start|stop)",p):
                    bind("controller");_,sid,action=p.split("/");data=client.livestream_action(sid,action,payload,token,key)
                elif re.fullmatch(r"moderation/decisions/[A-Za-z0-9._:-]{1,160}/appeals",p):
                    bind("appellant_ref");data=client.appeal(p.split("/")[2],payload,token,key)
                else:raise NativeError("NOT_FOUND",404)
            elif self.command=="DELETE" and re.fullmatch(r"notifications/subscriptions/[A-Za-z0-9._:-]{1,160}",p) and q=={"user_ref":wallet}:
                data=client.unsubscribe(p.split("/")[2],wallet,token,key)
            elif self.command in ("GET","HEAD") and not q and re.fullmatch(r"playback/dt-[0-9a-f]{64}/[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43}",p):
                self._playback(client,p,token);return True
            elif self.command=="GET" and not q and re.fullmatch(r"publications/dt-[0-9a-f]{64}(?:/locator)?",p):data=client.publication("GET",p,session=token)
            elif self.command=="GET" and p=="library" and set(q)<= {"cursor","limit"}:
                data=client.library(q.get("cursor",""),int(q.get("limit","24")),token,wallet)
            elif self.command=="GET" and not q and re.fullmatch(r"uploads/[0-9a-f]{64}",p):data=client.scoped_upload("GET",p,None,token,None)
            elif self.command=="GET" and not q and re.fullmatch(r"broadcasts(?:/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})?",p):
                data=client.broadcast("GET",p,session=token,wallet=wallet)
            elif self.command=="GET" and re.fullmatch(r"livestreams/[A-Za-z0-9._:-]{1,160}",p) and q=={"controller":wallet}:
                data=client.livestream(p.split("/")[1],wallet,token)
            else:raise NativeError("NOT_FOUND",404)
            self._json(200,{"version":"v1","data":data})
        except (ValueError,TypeError):self._json(400,{"version":"v1","error":{"code":"INVALID_REQUEST","message":"invalid authenticated request"}})
        except NativeError as exc:self._json(exc.status,{"version":"v1","error":{"code":exc.code,"message":"authenticated request denied"}})
        return True

    def _file(self,path: Path,content_type: str) -> None:
        if not path.exists() or not path.is_file():
            self.send_error(404)
            return
        data=path.read_bytes()
        self.send_response(200)
        self.send_header("Content-Type",content_type)
        self.send_header("Cache-Control","no-store")
        self.send_header("X-Content-Type-Options","nosniff")
        self.send_header("Content-Length",str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self._protected():return
        parsed=urlparse(self.path)
        if parsed.path=="/runtime-config.json":
            return self._json(200,runtime_config(self.server.cfg,self.server.backend.native_runtime,self.server.edge is not None))
        if parsed.path.startswith("/native/media/"):
            return self._native(parsed)
        if self._backend():
            return
        rel=parsed.path.lstrip("/") or "index.html"
        if ".." in Path(rel).parts:
            self.send_error(400);return
        target=(self.server.web_root/rel).resolve()
        if self.server.web_root not in target.parents and target!=self.server.web_root:
            self.send_error(403);return
        if target.is_dir():
            target=target/"index.html"
        if not target.exists() and "." not in Path(rel).name:
            target=self.server.web_root/"index.html"
        suffix=target.suffix.lower()
        ctype={".html":"text/html; charset=utf-8",".js":"text/javascript; charset=utf-8",".css":"text/css; charset=utf-8",".svg":"image/svg+xml",".json":"application/json"}.get(suffix,"application/octet-stream")
        self._file(target,ctype)

    def do_HEAD(self):
        if self._protected():return
        parsed=urlparse(self.path)
        if parsed.path.startswith("/native/media/v1/broadcast-viewers/"):return self._native(parsed)
        self.send_error(405)

    def do_POST(self):
        if self._protected():return
        self._json(501,{"version":"v1","error":{"code":"NONPRODUCTION_AUTH_NOT_CONFIGURED","message":"authority-bearing writes require a qualified deployment authentication gateway"}})

    do_PUT=do_POST
    do_DELETE=do_POST

    def log_message(self,format,*args):
        # Never echo headers/body/auth material.
        pass # Playback locators and private identifiers never enter access logs.

class Server(ThreadingHTTPServer):
    def __init__(self,cfg:NonProductionConfig,backend:Backend,edge=None):
        self.edge=edge
        self.preference_lock=threading.Lock()
        self.cfg=cfg
        self.backend=backend
        self.web_root=Path(cfg.web_root).resolve()
        super().__init__((cfg.host,cfg.port),Handler)

def create_server(cfg:NonProductionConfig) -> Server:
    cfg.validate()
    root=Path(cfg.web_root)
    if not root.exists() or not (root/"index.html").exists():
        raise FileNotFoundError("web build missing; run npm --prefix doobtube/web run build")
    db=Path(cfg.database_path)
    db.parent.mkdir(parents=True,exist_ok=True)
    native=None
    if cfg.native_discovery:
        d=cfg.native_discovery
        if set(d)-{"manifest","publicKey","publicKeySha256","pins","revisionFloors","allowLoopback"}:
            raise ValueError("unknown native discovery config field")
        native=NativeRuntime(Discovery(d["manifest"],d["publicKey"],d["publicKeySha256"],
            cfg.chain_id,cfg.network,d["pins"],revisions=d.get("revisionFloors"),
            allow_loopback=d.get("allowLoopback") is True))
    backend=Backend(
        RuntimeConfig(cfg.chain_id,cfg.network,str(db),secret_provider_ref="nonproduction://none"),
        native_runtime=native,
    )
    edge=None
    if cfg.auth_edge:
        raw=os.environ.get("DOOBTUBE_EDGE_KEY","")
        if not re.fullmatch(r"[A-Za-z0-9_-]{43}",raw):backend.close();raise ValueError("edge key required")
        edge=EdgeAuthority(base64.urlsafe_b64decode(raw+"="),cfg.chain_id,cfg.network)
    return Server(cfg,backend,edge)

def main(argv=None) -> int:
    parser=argparse.ArgumentParser(description="Run loopback-only DoobTube non-production deployment")
    parser.add_argument("--config",default="doobtube/deploy/nonproduction.example.json")
    args=parser.parse_args(argv)
    cfg=NonProductionConfig.load(args.config)
    server=create_server(cfg)
    print(f"DoobTube non-production deployment: http://{cfg.host}:{cfg.port}")
    print("Protected requests require the opt-in verified DoobTube edge; direct browser writes denied.")
    try:
        server.serve_forever()
    finally:
        server.backend.close()
        server.server_close()
    return 0

if __name__=="__main__":
    raise SystemExit(main())
