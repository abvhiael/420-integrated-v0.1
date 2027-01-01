"""Executable PB-R04 service composition and strict operator configuration."""
from dataclasses import dataclass, field
import ipaddress
import hmac
from socketserver import ThreadingMixIn
from puffbuddies.integrations.messenger_bridge import MessengerBridge,SOURCE
from puffbuddies.domain.notice_delivery import NotificationOwner,flush
import json
import os
from pathlib import Path
import re
import signal
import ssl
import threading
import time
from wsgiref.simple_server import WSGIRequestHandler, WSGIServer, make_server
from puffbuddies.api.hardening import ApiTransport
from puffbuddies.api.wsgi import create_wsgi_app
from puffbuddies.api.gateway import DomainGateway, HandoffPorts
from puffbuddies.domain.age_verification import AgeVerificationRequest, consume_verification_response
from puffbuddies.domain.types import ProfileId
from puffbuddies.integrations.configuration import load_configuration
from puffbuddies.integrations.native_transport import strict_object
from puffbuddies.storage.runtime import RuntimeStore

SERVICES=("420Wallet","420Identity","420Notifications")
ENV={"420Wallet":"WALLET","420Identity":"IDENTITY","420Notifications":"NOTIFICATIONS"}
REF=re.compile(r"^[A-Za-z0-9._:-]{1,96}$")
HOST=re.compile(r"^[a-z0-9][a-z0-9.-]{0,252}(?::[0-9]{1,5})?$")

@dataclass(frozen=True)
class RuntimeConfig:
    bind: str
    port: int
    hosts: frozenset[str]
    directory: str
    tls_cert: str
    tls_key: str
    provider_path: str
    private_bindings: dict
    private_credentials: dict=field(repr=False)
    eligibility_policy: str
    premium_policy: str
    area_cells: tuple[str,...]
    worker_interval: int=60
    database_url: str | None=field(default=None,repr=False)
    database_fence_dir: str | None=None
    local_postgres_qualification: bool=False
    local_sqlite_qualification: bool=False
    wallet_control_key: str | None=field(default=None,repr=False)
    area_links: tuple=()
    messenger_config: dict | None=field(default=None,repr=False)
    messenger_ingress: str | None=field(default=None,repr=False)
    messenger_source_key: str | None=field(default=None,repr=False)
    messenger_context_key: str | None=field(default=None,repr=False)
    notification_event_key: str | None=field(default=None,repr=False)
    notification_event_origin: str | None=None
    subscription_billing: dict | None=field(default=None,repr=False)
    subscription_invoice_key: str | None=field(default=None,repr=False)
    subscription_merchant_key: str | None=field(default=None,repr=False)

    def __post_init__(self):
        ip=ipaddress.ip_address(self.bind)
        if not (ip.is_loopback or ip.is_private) or ip.is_unspecified or ip.is_multicast:
            raise ValueError("private literal service bind required")
        if type(self.port)is not int or not 1<=self.port<=65535:
            raise ValueError("valid service port required")
        if not self.hosts or len(self.hosts)>8 or any(not HOST.fullmatch(x) for x in self.hosts):
            raise ValueError("explicit API host allowlist required")
        for p in (self.directory,self.tls_cert,self.tls_key,self.provider_path):
            if not isinstance(p,str) or not Path(p).is_absolute():
                raise ValueError("absolute operator path required")
        if not REF.fullmatch(self.eligibility_policy) or not REF.fullmatch(self.premium_policy):
            raise ValueError("approved policy version required")
        if set(self.private_bindings)!=set(SERVICES) or set(self.private_credentials)!=set(SERVICES):
            raise ValueError("all three confidential owner bindings required")
        creds=list(self.private_credentials.values())
        if len(set(creds))!=3 or any(not isinstance(x,str) or not re.fullmatch(r"[!-~]{32,4096}",x) for x in creds):
            raise ValueError("independent private service credentials required")
        for name,v in self.private_bindings.items():
            if not isinstance(v,dict) or set(v)!={"origin","path"} or v["path"]!="/private/"+name:
                raise ValueError("approved owner route required")
        if type(self.worker_interval)is not int or not 10<=self.worker_interval<=300:
            raise ValueError("bounded worker interval required")
        from puffbuddies.domain.discovery_paging import AreaPolicy
        AreaPolicy(self.area_cells,self.area_links)
        if len(set(self.area_cells))!=len(self.area_cells):
            raise ValueError("duplicate area cell")
        if self.local_postgres_qualification or self.local_sqlite_qualification:
            if not ip.is_loopback:raise ValueError("local qualification bind required")
        if self.local_sqlite_qualification:
            if self.database_url is not None or self.local_postgres_qualification:
                raise ValueError("conflicting database modes")
        elif not self.database_url or not self.database_fence_dir or not Path(self.database_fence_dir).is_absolute():
            raise ValueError("PostgreSQL and independent recovery fence required")
        if self.wallet_control_key is not None:
            if not re.fullmatch(r"[!-~]{32,4096}",self.wallet_control_key) or self.wallet_control_key in creds:
                raise ValueError("independent Wallet login control credential required")
        elif not (self.local_sqlite_qualification or self.local_postgres_qualification):
            raise ValueError("Wallet login control credential required")
        if self.notification_event_key is not None:
            if not re.fullmatch(r"[!-~]{32,4096}",self.notification_event_key) or self.notification_event_key in creds+[self.wallet_control_key,self.messenger_source_key,self.messenger_ingress,self.messenger_context_key]:raise ValueError("independent Notifications event credential required")
        elif self.notification_event_origin is not None:raise ValueError("Notifications event credential required")
        if self.subscription_billing is not None:
            if not isinstance(self.subscription_billing,dict) or set(self.subscription_billing)!={"merchant_id","merchant","payout","pay_origin","pins","execution_origin","execution_path","refund_seconds"}:
                raise ValueError("explicit subscription merchant configuration required")
            if not isinstance(self.subscription_invoice_key,str) or not re.fullmatch(r"[0-9a-f]{64}",self.subscription_invoice_key) or int(self.subscription_invoice_key,16)==0 or self.subscription_invoice_key in creds+[self.wallet_control_key,self.messenger_source_key,self.messenger_ingress,self.messenger_context_key,self.notification_event_key]:
                raise ValueError("independent stable subscription invoice key required")
            if (not isinstance(self.subscription_merchant_key,str) or not re.fullmatch(r"[!-~]{32,4096}",self.subscription_merchant_key)
                    or self.subscription_merchant_key in creds+[self.wallet_control_key,self.messenger_source_key,self.messenger_ingress,self.messenger_context_key,self.notification_event_key,self.subscription_invoice_key]):
                raise ValueError("independent merchant execution credential required")
        elif self.subscription_invoice_key is not None or self.subscription_merchant_key is not None:
            raise ValueError("subscription credentials require explicit merchant configuration")
        if self.database_fence_dir and Path(self.database_fence_dir).resolve()==Path(self.directory).resolve():
            raise ValueError("independent recovery fence directory required")

    @classmethod
    def from_env(cls,env):
        def need(k):
            v=env.get("PB_"+k)
            if not isinstance(v,str) or not v.strip():raise ValueError("missing PB_"+k)
            return v
        config_file=need("RUNTIME_CONFIG")
        if not Path(config_file).is_absolute():raise ValueError("absolute runtime config required")
        with open(config_file,"rb") as f:raw=f.read(65537)
        if len(raw)>65536:raise ValueError("runtime config too large")
        cfg=strict_object(raw)
        if set(cfg)-{"area_links","messenger","subscription_billing"}!={"schema","bind","port","allowed_hosts","state_directory","tls_certificate","tls_key",
                       "provider_config","private_bindings","eligibility_policy","premium_policy","area_cells","worker_interval"} or cfg["schema"]!="puffbuddies-runtime-v1":
            raise ValueError("invalid runtime configuration")
        if not isinstance(cfg["allowed_hosts"],list) or not all(isinstance(x,str) for x in cfg["allowed_hosts"]) or len(set(cfg["allowed_hosts"]))!=len(cfg["allowed_hosts"]):
            raise ValueError("invalid host list")
        if not isinstance(cfg["area_cells"],list) or not all(isinstance(x,str) for x in cfg["area_cells"]):
            raise ValueError("invalid area catalogue")
        if not isinstance(cfg["private_bindings"],dict):raise ValueError("owner bindings required")
        return cls(cfg["bind"],cfg["port"],frozenset(cfg["allowed_hosts"]),cfg["state_directory"],
                   cfg["tls_certificate"],cfg["tls_key"],cfg["provider_config"],cfg["private_bindings"],
                   {n:need(ENV[n]+"_READ_KEY") for n in SERVICES},cfg["eligibility_policy"],
                   cfg["premium_policy"],tuple(cfg["area_cells"]),cfg["worker_interval"],
                   env.get("PB_DATABASE_URL"),env.get("PB_DATABASE_FENCE_DIR"),
                   env.get("PB_LOCAL_POSTGRES_QUALIFICATION")=="1",
                   env.get("PB_LOCAL_SQLITE_QUALIFICATION")=="1",env.get("PB_WALLET_CONTROL_KEY"),cfg.get("area_links",()),cfg.get("messenger"),env.get("PB_MESSENGER_INGRESS"),env.get("PB_MESSENGER_SOURCE_KEY"),env.get("PB_MESSENGER_CONTEXT_KEY"),env.get("PB_NOTIFICATION_EVENT_KEY"),env.get("PB_NOTIFICATION_EVENT_ORIGIN"),cfg.get("subscription_billing"),env.get("PB_SUBSCRIPTION_INVOICE_KEY"),env.get("PB_SUBSCRIPTION_MERCHANT_KEY"))

    def providers(self,*,clock=time.time):
        c=load_configuration(self.provider_path,private_bindings=self.private_bindings,
            private_credentials=self.private_credentials,verifier_version="420identity-pb-v1",
            proof_scheme="ed25519-minimum-disclosure-v1",clock=clock)
        if any(c.configuration_status()[n]!="configured_not_qualified" for n in SERVICES):
            raise ValueError("required provider configuration missing")
        return c

class Runtime:
    def __init__(self,config,*,providers=None,store=None,ports=None,clock=time.time,require_https=True):
        self.config,self.clock=config,clock
        self.providers=providers if providers is not None else config.providers(clock=clock)
        if store is not None:
            self.store=store
        elif config.local_sqlite_qualification:
            self.store=RuntimeStore(config.directory)
        else:
            from puffbuddies.storage.postgres import PostgresStore
            self.store=PostgresStore(config.database_url,config.database_fence_dir,
                                      allow_local=config.local_postgres_qualification)
        messenger=None
        if config.messenger_config is not None:
            messenger=MessengerBridge(config.messenger_config,config.messenger_ingress,config.messenger_source_key,config.messenger_context_key,self.providers.chain.config.chain_id,clock)
        notice_owner=NotificationOwner(config.notification_event_origin or config.private_bindings["420Notifications"]["origin"],config.notification_event_key,self.providers) if config.notification_event_key else None
        billing=None
        if config.subscription_billing is not None:
            from puffbuddies.domain.subscription_billing import SubscriptionBilling
            from puffbuddies.integrations.subscription_pay import CanonicalSubscriptionPay
            from puffbuddies.integrations.chain_reader import ContractPin
            from puffbuddies.integrations.native_transport import NativeTransport,ProviderOrigin
            c=config.subscription_billing
            if not isinstance(c["pins"],dict):
                raise ValueError("subscription Pay pins required")
            transport=NativeTransport(ProviderOrigin(c["execution_origin"]),timeout=4,max_bytes=16384,
                 private_path=c["execution_path"],service_credential=config.subscription_merchant_key)
            authority=CanonicalSubscriptionPay(self.providers,c["merchant_id"],c["merchant"],c["payout"],
                c["pay_origin"],{k:ContractPin(**v) for k,v in c["pins"].items()},transport,c["execution_path"],c["refund_seconds"])
            billing=SubscriptionBilling(self.store,authority,self.providers.subscription_price,
                bytes.fromhex(config.subscription_invoice_key),config.premium_policy,clock)
        self.gateway=DomainGateway(self.store,self.providers,eligibility_policy=config.eligibility_policy,
            premium_policy=config.premium_policy,area_cells=config.area_cells,ports=ports,clock=clock,area_links=config.area_links,messenger=messenger,notice_owner=notice_owner,billing=billing)
        self.transport=ApiTransport(authenticator=self.providers,gateway=self.gateway,
            rate_limiter=self.store,replay_guard=self.store,audit_sink=self.store,allowed_hosts=config.hosts,
            require_https=require_https)
        from puffbuddies.api.browser_auth import AuthEdge,WalletControl
        wallet=WalletControl(self.providers,config.private_bindings["420Wallet"]["origin"],config.wallet_control_key,clock) if config.wallet_control_key else None
        self.api=AuthEdge(create_wsgi_app(self.transport,clock=clock),self.store,self.providers,config.hosts,wallet,clock)
        self.require_https=require_https
        self.stop=threading.Event()
        self.worker=None
        self.status_lock=threading.Lock()
        self.last_probe=None
        self.ready=False

    def tick(self):
        # Fail closed if any required authority is unavailable. Negative probes
        # are synthetic nonmember references; no production user data is used.
        ok=False
        try:
            now=int(self.clock())
            self.store.cleanup(now)
            if self.providers.authenticate("0"*64,now_epoch=now) is not None:
                raise RuntimeError("unexpected positive readiness probe")
            p=ProfileId("pb-readiness-nonmember")
            req=AgeVerificationRequest(p,self.config.eligibility_policy,"pb-readiness-"+os.urandom(12).hex(),int(self.clock()))
            response=self.providers.verify_adult_eligibility(req)
            if consume_verification_response(req,response,now_epoch=int(self.clock())).state.value!="UNKNOWN":
                raise RuntimeError("unexpected positive eligibility probe")
            if self.providers.notifications_for(p).selected_subscription("pb-readiness-nonmember") is not None:
                raise RuntimeError("unexpected positive notification probe")
            ok=self.store.healthy()
            if self.gateway.notice_owner is not None:
                with self.store.transaction():flush(self.gateway)
        except Exception:
            ok=False
        with self.status_lock:
            self.ready=ok
            self.last_probe=int(self.clock())
        return ok

    def _loop(self):
        while not self.stop.is_set():
            self.tick()
            self.stop.wait(self.config.worker_interval)

    def start_worker(self):
        if self.worker is not None:raise RuntimeError("worker already started")
        self.worker=threading.Thread(target=self._loop,name="pb-maintenance",daemon=True)
        self.worker.start()

    def close(self):
        self.stop.set()
        if self.worker is not None:
            self.worker.join(timeout=60)
            if self.worker.is_alive():
                raise RuntimeError("worker did not stop")
        self.store.close()

    def __call__(self,environ,start_response):
        path=environ.get("PATH_INFO","")
        if path==SOURCE:
            approved=False;status=403
            bridge=self.gateway.messenger
            try:
                if bridge is None or environ.get("HTTP_HOST") not in self.config.hosts or environ.get("wsgi.url_scheme")!="https" or environ.get("REQUEST_METHOD")!="POST" or environ.get("QUERY_STRING") or environ.get("HTTP_ORIGIN") or environ.get("HTTP_COOKIE") or not hmac.compare_digest(environ.get("HTTP_AUTHORIZATION",""),"Bearer "+bridge.source_key):
                    raise ValueError("private owner only")
                size=int(environ.get("CONTENT_LENGTH","0"))
                if not 1<=size<=4096 or environ.get("CONTENT_TYPE")!="application/json":raise ValueError("invalid request")
                approved=self.gateway.messenger_source(strict_object(environ["wsgi.input"].read(size)));status=200
            except Exception:pass
            body=b'{"approved":true}' if approved else b'{"approved":false}'
            start_response("200 OK" if status==200 else "403 Forbidden",[("Content-Type","application/json"),("Cache-Control","no-store"),("Content-Length",str(len(body)))])
            return [body]
        if path in ("/healthz","/readyz"):
            allowed=(environ.get("HTTP_HOST") in self.config.hosts and
                     (not self.require_https or environ.get("wsgi.url_scheme")=="https") and
                     environ.get("REQUEST_METHOD")=="GET" and not environ.get("QUERY_STRING")
                     and environ.get("CONTENT_LENGTH","") in ("","0"))
            ready=False
            if allowed and path=="/readyz":
                with self.status_lock:
                    now=int(self.clock())
                    ready=self.ready and self.last_probe is not None and 0<=now-self.last_probe<=self.config.worker_interval*2
                try:ready=ready and self.store.healthy()
                except Exception:ready=False
            good=allowed and (path=="/healthz" or ready)
            status=200 if good else 503 if allowed else 403
            body=b'{"status":"ok"}' if good else b'{"status":"unavailable"}'
            start_response({200:"200 OK",403:"403 Forbidden",503:"503 Service Unavailable"}[status],
                [("Content-Type","application/json"),("Cache-Control","no-store"),
                 ("X-Content-Type-Options","nosniff"),("Content-Length",str(len(body)))])
            return [body]
        return self.api(environ,start_response)

class QuietHandler(WSGIRequestHandler):
    def log_message(self,*args):
        pass
    def get_environ(self):
        env=super().get_environ()
        # Effective scheme is determined by the actual TLS socket, never an
        # untrusted forwarded header. wsgiref derives https from HTTPS=on.
        if isinstance(self.connection,ssl.SSLSocket):
            env["HTTPS"]="on"
        return env

class PrivateServer(ThreadingMixIn,WSGIServer):
    daemon_threads=True
    slots=threading.BoundedSemaphore(24)
    def process_request(self,request,client_address):
        if not self.slots.acquire(blocking=False):
            self.shutdown_request(request);return
        try:super().process_request(request,client_address)
        except BaseException:self.slots.release();raise
    def process_request_thread(self,request,client_address):
        try:super().process_request_thread(request,client_address)
        finally:self.slots.release()
    tls_context=None
    def get_request(self):
        conn,addr=super().get_request()
        conn.settimeout(10)
        try:
            if self.tls_context is not None:
                conn=self.tls_context.wrap_socket(conn,server_side=True)
            return conn,addr
        except BaseException:
            conn.close()
            raise
    def handle_error(self,request,client_address):
        # No request paths, tokens, body or traceback in public logs.
        pass

def make_runtime_server(runtime,*,tls=True):
    config=runtime.config
    server=make_server(config.bind,config.port,runtime,server_class=PrivateServer,handler_class=QuietHandler)
    if tls:
        try:
            ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
            ctx.minimum_version=ssl.TLSVersion.TLSv1_2
            ctx.load_cert_chain(config.tls_cert,config.tls_key)
            server.tls_context=ctx
        except BaseException:
            server.server_close()
            raise
    return server

def main():
    import sys
    try:
        config=RuntimeConfig.from_env(os.environ)
        runtime=Runtime(config)
        try:
            server=make_runtime_server(runtime)
        except BaseException:
            runtime.close()
            raise
    except Exception:
        print("PuffBuddies runtime configuration/startup denied",file=sys.stderr)
        return 2
    def halt(*_):
        threading.Thread(target=server.shutdown,daemon=True).start()
    signal.signal(signal.SIGTERM,halt)
    signal.signal(signal.SIGINT,halt)
    runtime.start_worker()
    try:
        server.serve_forever(poll_interval=.2)
    finally:
        server.server_close()
        runtime.close()
    return 0
