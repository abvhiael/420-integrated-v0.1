"""DOOBr RM02: explicit non-operational API/private/worker composition.

The process operator supplies canonical verifier/transport implementations, never
request JSON or proxy trust flags. No regulated transaction route is enabled.
"""
from dataclasses import asdict, dataclass
from datetime import datetime, timezone, timedelta
from http import HTTPStatus
from importlib import import_module
import json
import hashlib
import os
import re
import signal
from pathlib import Path
from threading import Event
from uuid import UUID, uuid4
from wsgiref.simple_server import WSGIServer, WSGIRequestHandler, make_server

from .auth import Denied, Permission, authorize
from .consumer_view import read_own_order
from .retailer_queue import read_retailer_order
from .operations import heartbeat, snapshot
from .private_api import PrivateRequest, handle_private_request
from .private_authority import UnconnectedCaseAuthority, DurableCaseAuthority
from .mobile_replay_api import ReplayRequest, handle_replay
from .mobile_replay_storage import PostgresReplayLedger
from .session_store import PostgresSessionStore
from .mobile_offline import MAX_ITEMS
from .runtime_contract import ORDER_STATES, CASE_FIELDS

MAX_BODY = 8192
UUID_PATTERN = r"[0-9a-fA-F-]{36}"
REGION_PATTERN = r"[a-z0-9-]{2,64}"
FACTORY_PATTERN = r"[A-Za-z_][A-Za-z0-9_.]*:[A-Za-z_][A-Za-z0-9_]*"

class RequestError(Exception):
    def __init__(self, status, code):
        self.status, self.code = status, code

def uid(value):
    try:
        return str(UUID(value))
    except (ValueError, TypeError, AttributeError) as exc:
        raise RequestError(400, "INVALID_REQUEST") from exc

def now():
    return datetime.now(timezone.utc)

def private_body_digest(data):
    return hashlib.sha256(json.dumps(data,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode("ascii")).hexdigest()

@dataclass(frozen=True)
class Config:
    tenant_id: str
    component: str
    bind: str = "127.0.0.1"
    port: int = 8769
    poll_seconds: int = 10
    factory: str = ""

    @classmethod
    def from_env(cls, env):
        if env.get("DOOBR_REGULATED_OPERATIONS", "false") != "false":
            raise ValueError("regulated operations must remain disabled")
        c = cls(uid(env.get("DOOBR_TENANT_ID")), env.get("DOOBR_COMPONENT", "api"),
                env.get("DOOBR_BIND", "127.0.0.1"), int(env.get("DOOBR_PORT", "8769")),
                int(env.get("DOOBR_POLL_SECONDS", "10")), env.get("DOOBR_FACTORY", ""))
        c.validate()
        return c

    def validate(self):
        if uid(self.tenant_id) != self.tenant_id or self.component not in {"api", "private", "worker"}:
            raise ValueError("invalid runtime configuration")
        if self.bind not in {"127.0.0.1", "0.0.0.0"} or type(self.port) is not int or not 1 <= self.port <= 65535:
            raise ValueError("invalid listener")
        if self.component == "private" and self.bind != "127.0.0.1":
            raise ValueError("private listener must be loopback")
        if type(self.poll_seconds) is not int or not 1 <= self.poll_seconds <= 60:
            raise ValueError("invalid worker poll interval")
        if self.factory and not re.fullmatch(FACTORY_PATTERN, self.factory):
            raise ValueError("invalid operator factory")

@dataclass
class Dependencies:
    connect: object
    issuer: object
    readiness: object
    private_transport: object = None
    replay_transport: object = None
    replay_identity: object = None
    session_store: object = None
    discovery_publisher: object = None
    notifications: object = None
    case_authority: object = None
    arbitration_evidence: object = None
    arbitration_chain: object = None
    mobile_notifications: object = None

    def validate(self, component):
        if not callable(self.connect) or not callable(self.readiness):
            raise ValueError("missing database or readiness provider")
        if component != "worker" and not all(callable(getattr(self.issuer, n, None))
                                             for n in ("verify", "is_revoked")):
            raise ValueError("missing canonical identity verifier")
        if component == "private" and not (
            callable(getattr(self.private_transport, "authenticate", None))
            and callable(getattr(self.replay_transport, "authenticate", None))
            and callable(getattr(self.replay_identity, "verify_replay", None))):
            raise ValueError("missing private trust providers")

def load_dependencies(config):
    if not config.factory:
        raise ValueError("DOOBR_FACTORY required; no default trust provider")
    module, attr = config.factory.split(":")
    deps = getattr(import_module(module), attr)(config)
    if not isinstance(deps, Dependencies):
        raise ValueError("invalid runtime dependency factory")
    deps.validate(config.component)
    return deps

def ready(config, deps):
    try:
        with deps.connect() as db:
            with db.transaction():
                with db.cursor() as c:
                    c.execute("SELECT 1")
                    if c.fetchone() != (1,):
                        return False
        return deps.readiness(component=config.component, tenant_id=config.tenant_id) is True
    except Exception:
        return False

def response(start, status, data):
    body = json.dumps(data, ensure_ascii=True, allow_nan=False,
                      separators=(",", ":")).encode("utf-8")
    start(f"{status} {HTTPStatus(status).phrase}", [
        ("Content-Type", "application/json"), ("Content-Length", str(len(body))),
        ("Cache-Control", "no-store"), ("X-Content-Type-Options", "nosniff"),
        ("Referrer-Policy", "no-referrer")])
    return [body]

def client_asset(start,path):
    # Only these exact source-controlled assets on the loopback private listener.
    name,mime={"/private/":("index.html","text/html; charset=utf-8"),"/private/client.mjs":("client.mjs","text/javascript; charset=utf-8"),"/private/styles.css":("styles.css","text/css; charset=utf-8")}[path]
    root=Path(__file__).resolve().parent.parent/"web"/"doobr-private"
    data=(root/name).read_bytes()
    start("200 OK",[("Content-Type",mime),("Content-Length",str(len(data))),("Cache-Control","no-store"),
       ("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"),
       ("X-Content-Type-Options","nosniff"),("Referrer-Policy","no-referrer"),("X-Robots-Tag","noindex, nofollow"),
       ("Permissions-Policy","geolocation=(), camera=(), microphone=()")])
    return [data]

def bearer(env):
    header = env.get("HTTP_AUTHORIZATION", "")
    if not isinstance(header, str) or not re.fullmatch(r"Bearer [!-~]{1,4096}", header):
        raise RequestError(401, "AUTHENTICATION_REQUIRED")
    return header[7:]

def unique_pairs(items):
    result = {}
    for key, value in items:
        if key in result:
            raise ValueError("duplicate JSON member")
        result[key] = value
    return result

def invalid_constant(value):
    raise ValueError("nonfinite JSON number")

def read_json(env):
    if env.get("CONTENT_TYPE", "").split(";")[0].strip().lower() != "application/json":
        raise RequestError(415, "UNSUPPORTED_MEDIA_TYPE")
    length = env.get("CONTENT_LENGTH", "")
    if not isinstance(length, str) or not re.fullmatch(r"[0-9]{1,5}", length):
        raise RequestError(400, "INVALID_REQUEST")
    size = int(length)
    if size > MAX_BODY:
        raise RequestError(413, "REQUEST_TOO_LARGE")
    if not size or env.get("HTTP_TRANSFER_ENCODING"):
        raise RequestError(400, "INVALID_REQUEST")
    try:
        raw = env["wsgi.input"].read(size)
        if len(raw) != size:
            raise ValueError("truncated JSON")
        env["doobr.raw_body_digest"]=hashlib.sha256(raw).hexdigest()
        data = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_pairs,
                          parse_constant=invalid_constant)
    except (ValueError, TypeError, KeyError, RecursionError) as exc:
        raise RequestError(400, "INVALID_REQUEST") from exc
    if not isinstance(data, dict):
        raise RequestError(400, "INVALID_REQUEST")
    # Bounded JSON complexity independent of Python recursion limits.
    stack=[(data,0)];nodes=0
    while stack:
        value,depth=stack.pop();nodes+=1
        if depth>12 or nodes>1024:raise RequestError(400,"INVALID_REQUEST")
        if isinstance(value,dict):stack.extend((v,depth+1) for v in value.values())
        elif isinstance(value,list):stack.extend((v,depth+1) for v in value)
    return data

def route(method, path, component):
    if path in {"/health/live", "/health/ready"}:
        return ("live" if path.endswith("live") else "ready", {}, "GET")
    if component == "api":
        if path == "/v1/orders":
            return ("disabled", {}, "POST")
        for pattern, name in [
            (rf"/v2/public/regions/({REGION_PATTERN})/presence", "signed_presence"),
            (rf"/v1/public/regions/({REGION_PATTERN})/presence", "presence"),
            (rf"/v1/orders/({UUID_PATTERN})", "consumer"),
            (rf"/v1/orders/({UUID_PATTERN})/view", "consumer_view"),
            (rf"/v1/retailers/({UUID_PATTERN})/orders/({UUID_PATTERN})", "retailer"),
        ]:
            match = re.fullmatch(pattern, path)
            if match:
                return (name, {"ids": match.groups()}, "GET")
    if component == "private":
        if path in {"/private/","/private/client.mjs","/private/styles.css"}:
            return ("client_asset", {"path":path}, "GET")
        if path == "/private/v1/client":
            return ("client_dashboard", {}, "POST")
        if path == "/private/v1/operations":
            return ("operations", {}, "GET")
        if path == "/private/v1/mobile/native":
            return ("native_mobile", {}, "POST")
        if path == "/private/v1/mobile/replay":
            return ("replay", {}, "POST")
        if path == "/private/v1/cases/status":
            return ("case_status", {}, "POST")
        if path == "/private/v1/arbitration/observe":
            return ("arbitration", {}, "POST")
        match = re.fullmatch(r"/private/v1/cases/(propose|approve|execute|reject|expire)", path)
        if match:
            return ("case", {"action": match[1]}, "POST")
    raise RequestError(404, "NOT_FOUND")

def trusted_claims(transport, env, token, tenant, *, replay=False):
    claims = transport.authenticate(environ=env)
    flags = ("origin_ok", "csrf_ok", "device_ok" if replay else "mfa_ok")
    fields = {"tenant_id", "bearer_token", *flags}
    if replay:
        fields.add("device_id")
    if (not isinstance(claims, dict) or set(claims) != fields
        or claims["tenant_id"] != tenant or claims["bearer_token"] != token
        or not all(claims[k] is True for k in flags)):
        raise Denied("untrusted transport")
    return claims

def make_app(config, deps, *, clock=now, draining=None):
    config.validate()
    if config.component == "worker":
        raise ValueError("worker is not an HTTP application")
    deps.validate(config.component)
    store = deps.session_store if deps.session_store is not None else PostgresSessionStore(deps.connect)
    ledger = PostgresReplayLedger(deps.connect)
    draining = draining if draining is not None else Event()
    from .resilience import NativeNonceLedger
    nonces = NativeNonceLedger(deps.connect)

    def app(env, start):
        try:
            path = env.get("PATH_INFO", "")
            if not isinstance(path, str) or len(path) > 256 or env.get("QUERY_STRING"):
                raise RequestError(400, "INVALID_REQUEST")
            method = env.get("REQUEST_METHOD", "")
            name, args, allowed = route(method, path, config.component)
            if method != allowed:
                raise RequestError(405, "METHOD_NOT_ALLOWED")
            if name == "live":
                return response(start, 200, {"status": "LIVE"})
            if name == "ready":
                ok = not draining.is_set() and ready(config, deps)
                return response(start, 200 if ok else 503, {"status": "READY" if ok else "NOT_READY"})
            if draining.is_set():
                raise RequestError(503, "UNAVAILABLE")
            if name == "client_asset":
                return client_asset(start,args["path"])
            if name == "disabled" or name == "case" and args["action"] in {"approve", "execute"} and not isinstance(deps.case_authority,DurableCaseAuthority):
                bearer(env)
                raise RequestError(403, "OPERATION_DISABLED")
            if name == "signed_presence":
                from .public_discovery import Publisher
                if type(deps.discovery_publisher) is not Publisher:
                    raise RequestError(503, "UNAVAILABLE")
                try:
                    return response(start, 200, deps.discovery_publisher.read(args["ids"][0]))
                except Denied:
                    raise RequestError(503, "UNAVAILABLE")
            if name == "presence":
                if args["ids"][0] not in {"vancouver","ca-bc-vancouver"}:
                    raise RequestError(404,"NOT_FOUND")
                # No commercial availability claim before separately approved projection wiring.
                observed = clock()
                return response(start, 200, {"schema_version": "doobr-presence/v1",
                    "region_id": args["ids"][0], "status": "UNKNOWN",
                    "observed_at": observed.isoformat(),
                    "expires_at": (observed + timedelta(seconds=30)).isoformat(),
                    "jurisdiction_policy_ref": "UNVERIFIED",
                    "handoff_url": "https://doobr.420integrated.org/coverage"})
            token = bearer(env)
            at = clock()
            tenant = config.tenant_id  # server-owned; never trust tenant headers or JSON
            if name in {"consumer", "consumer_view"}:
                result = asdict(read_own_order(connect=deps.connect, identity_issuer=deps.issuer,
                    session_store=store, signed_token=token, tenant_id=tenant,
                    order_id=uid(args["ids"][0]), at=at))
                if result["state"] not in ORDER_STATES or type(result["revision"]) is not int or result["revision"] < 0:
                    raise Denied("invalid projection")
                if name == "consumer":
                    result = {"order_id": result["order_id"], "state": result["state"],
                              "version": result["revision"]}
            elif name == "retailer":
                result = asdict(read_retailer_order(connect=deps.connect, issuer=deps.issuer,
                    store=store, token=token, tenant_id=tenant, retailer_id=uid(args["ids"][0]),
                    order_id=uid(args["ids"][1]), at=at))
            elif name == "client_dashboard":
                from .client_dashboard import dashboard,InvalidSession,ROLES
                data=read_json(env)
                if set(data)!={"role","order_id"} or data["role"] is not None and data["role"] not in ROLES:
                    raise RequestError(400,"INVALID_REQUEST")
                if data["order_id"] is not None and uid(data["order_id"])!=data["order_id"]:
                    raise RequestError(400,"INVALID_REQUEST")
                if not ready(config,deps):raise RequestError(503,"UNAVAILABLE")
                env["doobr.private_body_digest"]=private_body_digest(data)
                trusted_claims(deps.private_transport,env,token,tenant)
                try:
                    result=dashboard(connect=deps.connect,issuer=deps.issuer,store=store,token=token,tenant=tenant,at=at,
                                     role=data["role"],order_id=data["order_id"],case_authority=deps.case_authority,
                                     arbitration_available=deps.arbitration_evidence is not None and deps.arbitration_chain is not None,clock=clock)
                except InvalidSession:raise RequestError(401,"AUTHENTICATION_REQUIRED")
            elif name == "operations":
                trusted_claims(deps.private_transport, env, token, tenant)
                authorize(issuer=deps.issuer, store=store, signed_token=token, tenant_id=tenant,
                          permission=Permission("OPERATOR", "READ_OPERATIONS", "operations:" + tenant), now=at)
                # Only bounded aggregate readiness, no queue/tenant details on HTTP.
                result = {"ready": snapshot(connect=deps.connect, tenant_id=tenant, at=at)["ready"] is True}
            elif name == "case":
                data = read_json(env)
                env["doobr.private_body_digest"] = private_body_digest(data)
                claims = trusted_claims(deps.private_transport, env, token, tenant)
                if set(data) != CASE_FIELDS[args["action"]]:
                    raise RequestError(400, "INVALID_REQUEST")
                result = handle_private_request(request=PrivateRequest("POST", path, token, tenant, data,
                    claims["origin_ok"], claims["csrf_ok"], claims["mfa_ok"]),
                    connect=deps.connect, issuer=deps.issuer, store=store, authority=deps.case_authority if isinstance(deps.case_authority,DurableCaseAuthority) else UnconnectedCaseAuthority())
            elif name == "case_status":
                from .console_cases import case_status
                data=read_json(env)
                env["doobr.private_body_digest"]=private_body_digest(data)
                trusted_claims(deps.private_transport,env,token,tenant)
                if set(data)!={"case_id"}:raise RequestError(400,"INVALID_REQUEST")
                result=case_status(connect=deps.connect,issuer=deps.issuer,store=store,token=token,tenant_id=tenant,case_id=data["case_id"],at=at)
            elif name == "arbitration":
                from .rm10_authority import Evidence
                from .rm10_arbitration import ArbitrationChain,observe
                if type(deps.arbitration_evidence) is not Evidence or type(deps.arbitration_chain) is not ArbitrationChain:
                    raise Denied("canonical Arbitration not configured")
                data=read_json(env)
                env["doobr.private_body_digest"]=private_body_digest(data)
                trusted_claims(deps.private_transport,env,token,tenant)
                if set(data)!={"case_id","order_id","arbitration_case_id"}:
                    raise RequestError(400,"INVALID_REQUEST")
                result=observe(connect=deps.connect,tenant=tenant,case=data["case_id"],order=data["order_id"],case_ref=data["arbitration_case_id"],token=token,issuer=deps.issuer,store=store,evidence=deps.arbitration_evidence,chain=deps.arbitration_chain)
            elif name == "native_mobile":
                from .mobile_native import handle_native
                data=read_json(env)
                env["doobr.private_body_digest"]=private_body_digest(data)
                claims=trusted_claims(deps.replay_transport,env,token,tenant,replay=True)
                result=handle_native(data=data,env=env,token=token,tenant=tenant,claims=claims,issuer=deps.issuer,store=store,
                    identity=deps.replay_identity,ledger=ledger,notifications=deps.mobile_notifications,at=at,nonce_ledger=nonces)
            elif name == "replay":
                data = read_json(env)
                env["doobr.private_body_digest"] = private_body_digest(data)
                claims = trusted_claims(deps.replay_transport, env, token, tenant, replay=True)
                if set(data) != {"commands"} or not isinstance(data["commands"], list) or len(data["commands"]) > MAX_ITEMS:
                    raise RequestError(400, "INVALID_REQUEST")
                commands = []
                for item in data["commands"]:
                    if not isinstance(item, dict) or set(item) != {"command_id", "kind", "opaque_ref", "created_at"}:
                        raise RequestError(400, "INVALID_REQUEST")
                    if not isinstance(item["created_at"], str):
                        raise RequestError(400, "INVALID_REQUEST")
                    try:
                        created = datetime.fromisoformat(item["created_at"])
                    except ValueError as exc:
                        raise RequestError(400, "INVALID_REQUEST") from exc
                    commands.append(dict(item, created_at=created))
                result = handle_replay(request=ReplayRequest("POST", path, token, tenant,
                    claims["device_id"], commands, True, True, True),
                    identity=deps.replay_identity, ledger=ledger, at=at)
            else:
                raise RequestError(404, "NOT_FOUND")
            return response(start, 200, result)
        except RequestError as exc:
            return response(start, exc.status, {"schema_version": "doobr-error/v1", "error": exc.code})
        except Denied:
            return response(start, 403, {"schema_version": "doobr-error/v1", "error": "DENIED"})
        except Exception:
            return response(start, 503, {"schema_version": "doobr-error/v1", "error": "UNAVAILABLE"})
    return app

class _DiscardErrors:
    def write(self, data):
        return len(data)
    def flush(self):
        pass

class QuietHandler(WSGIRequestHandler):
    def log_message(self, *args):
        pass  # no private URL, identifier or header in access logs
    def parse_request(self):
        if not super().parse_request():return False
        if sum(len(k)+len(v) for k,v in self.headers.items())>16384 or len(self.headers.get_all("Content-Length",[]))>1 or self.headers.get("Transfer-Encoding"):
            self.send_error(400,"Invalid request");return False
        return True
    def get_stderr(self):
        return _DiscardErrors()  # WSGI tracebacks can contain request/provider values

class BoundedServer(WSGIServer):
    def handle_error(self, request, client_address):
        pass  # never emit client address or exception traceback
    def get_request(self):
        sock, address = super().get_request()
        sock.settimeout(5)
        return sock, address

def worker_once(config, deps, instance_id, started_at):
    if config.component != "worker":
        raise ValueError("not a worker configuration")
    heartbeat(connect=deps.connect, tenant_id=config.tenant_id, instance_id=instance_id,
              role="OUTBOX" if deps.notifications is not None else "MAINTENANCE", started_at=started_at)
    if deps.notifications is not None:
        from .notifications_adapter import dispatch_canonical_once
        try:
            return dispatch_canonical_once(connect=deps.connect,tenant=config.tenant_id,adapter=deps.notifications)
        except Denied:
            # Report a failed cycle; the durable lease remains the recovery fence.
            raise

def run(config, deps, stop=None):
    config.validate()
    deps.validate(config.component)
    stop = stop if stop is not None else Event()
    from .resilience import Guard, ConcurrentServer, report_cycle
    guard=Guard(config.component)
    instance,started=str(uuid4()),now()
    if config.component == "worker":
        while not stop.is_set():
            try:
                worker_once(config,deps,instance,started)
                report_cycle(guard,ready(config,deps))
            except Exception:
                report_cycle(guard,False)
            stop.wait(config.poll_seconds)
        return
    app=guard.wrap(make_app(config,deps,draining=stop))
    next_heartbeat=started
    with make_server(config.bind,config.port,app,server_class=ConcurrentServer,handler_class=QuietHandler) as server:
        server.timeout=0.5
        server.guard=guard
        while not stop.is_set():
            at=now()
            if at>=next_heartbeat:
                try:
                    heartbeat(connect=deps.connect,tenant_id=config.tenant_id,instance_id=instance,
                              role="API",started_at=started,at=at)
                    report_cycle(guard,ready(config,deps))
                except Exception:
                    report_cycle(guard,False)
                next_heartbeat=now()+timedelta(seconds=config.poll_seconds)
            server.handle_request()

def main():
    try:
        config = Config.from_env(os.environ)
        deps = load_dependencies(config)
    except Exception:
        raise SystemExit("DOOBr configuration unavailable") from None
    stop = Event()
    for sig in (signal.SIGINT, signal.SIGTERM):
        signal.signal(sig, lambda *_: stop.set())
    run(config, deps, stop)

if __name__ == "__main__":
    # Factories import doobr.runtime.Dependencies. Run the canonical module
    # entry point so -m never compares a __main__ duplicate class identity.
    from doobr.runtime import main as canonical_main
    canonical_main()
