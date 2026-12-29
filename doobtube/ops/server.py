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
import time
from pathlib import Path
from urllib.parse import parse_qs, urlparse

from doobtube.api import Backend, Request, RuntimeConfig
from doobtube.ops.config import NonProductionConfig
from doobtube.integrations.discovery import Discovery
from doobtube.integrations.native import NativeRuntime
from doobtube.integrations.transport import NativeError

def runtime_config(cfg: NonProductionConfig, native=None) -> dict:
    origin=f"http://{cfg.host}:{cfg.port}"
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
            "feed":True,"search":bool(status and status["workflows"]["media_search"]),"playback":bool(media_url),"library":False,
            "upload":False,"livestreaming":False,"subscriptions":False,
            "moderation":False,"preferences":False,"delete":False,"export":False,
        },
        "execution":{
            "status":"NONPRODUCTION_NATIVE_PUBLIC_READS" if media_url else "NONPRODUCTION_LOOPBACK_DEPENDENCIES_UNRESOLVED",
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
            elif path=="/v1/assets" and set(q)<= {"cursor","limit"}:
                data=native.media().assets(q.get("cursor",""),int(q.get("limit","24")))
                data={"items":[x for x in data["items"] if x.get("status")=="READY" and x.get("visibility")=="PUBLIC"],"next_cursor":data.get("next_cursor","")}
            elif path.startswith("/v1/assets/") and not q:
                from urllib.parse import unquote
                data=native.media().asset(unquote(path.removeprefix("/v1/assets/")))
                if data.get("status")!="READY" or data.get("visibility")!="PUBLIC": raise NativeError("NOT_FOUND",404)
            elif path=="/v1/search" and set(q)<= {"q","cursor","limit"}:
                client=native.media()
                data=client.search(q.get("q",""),q.get("cursor",""),int(q.get("limit","24")))
                # Search is a projection; verify each result's current public Media state.
                items=[]
                deadline=time.monotonic()+8
                for item in data["items"][:24]:
                    if time.monotonic()>=deadline: raise NativeError("SEARCH_VERIFICATION_DEADLINE")
                    try:
                        from urllib.parse import urlsplit, unquote
                        canonical=urlsplit(item.get("canonical_url",""))
                        asset_id=unquote(canonical.path.removeprefix("/media/")) if not canonical.netloc and not canonical.scheme and canonical.path.startswith("/media/") and not canonical.query and not canonical.fragment else item.get("id","")
                        asset=client.asset(asset_id)
                        if asset.get("status")=="READY" and asset.get("visibility")=="PUBLIC": items.append({**item,"id":asset_id})
                    except NativeError as exc:
                        if exc.status not in (400,404): raise
                data={"items":items,"next_cursor":data.get("next_cursor","")}
            else: raise NativeError("NOT_FOUND",404)
            return self._json(200,{"version":"v1","data":data})
        except (ValueError,TypeError): return self._json(400,{"version":"v1","error":{"code":"INVALID_QUERY","message":"invalid request"}})
        except NativeError as exc: return self._json(exc.status,{"version":"v1","error":{"code":exc.code,"message":"native service request unavailable"}})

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
        parsed=urlparse(self.path)
        if parsed.path=="/runtime-config.json":
            return self._json(200,runtime_config(self.server.cfg,self.server.backend.native_runtime))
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

    def do_POST(self):
        self._json(501,{"version":"v1","error":{"code":"NONPRODUCTION_AUTH_NOT_CONFIGURED","message":"authority-bearing writes require a qualified deployment authentication gateway"}})

    do_PUT=do_POST
    do_DELETE=do_POST

    def log_message(self,format,*args):
        # Never echo headers/body/auth material.
        super().log_message(format,*args)

class Server(ThreadingHTTPServer):
    def __init__(self,cfg:NonProductionConfig,backend:Backend):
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
    return Server(cfg,backend)

def main(argv=None) -> int:
    parser=argparse.ArgumentParser(description="Run loopback-only DoobTube non-production deployment")
    parser.add_argument("--config",default="doobtube/deploy/nonproduction.example.json")
    args=parser.parse_args(argv)
    cfg=NonProductionConfig.load(args.config)
    server=create_server(cfg)
    print(f"DoobTube non-production deployment: http://{cfg.host}:{cfg.port}")
    print("Authority-bearing writes are disabled until a qualified auth/session gateway is integrated.")
    try:
        server.serve_forever()
    finally:
        server.backend.close()
        server.server_close()
    return 0

if __name__=="__main__":
    raise SystemExit(main())
