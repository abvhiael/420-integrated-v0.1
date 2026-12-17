"""Isolated Messenger TLS process and canonical 420ID Wallet associations.

The EVM remains disposable and runs in the parent. Only read-only EVM RPC
is exposed to the Messenger child; the child uses the real Chain directory,
request verifier, SQLite journal and TLS listener.
"""
import contextlib
import json
import os
import socket
import ssl
import subprocess
import sys
import threading
import time
from pathlib import Path
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.request import build_opener, HTTPSHandler
from urllib.error import HTTPError
from uuid import uuid4
import psycopg

def provision_directory(chain_id, accounts):
    assert os.environ["R15_DISPOSABLE_DATABASE"]=="yes"
    dsn=os.environ["R15_TEST_DIRECTORY_DSN"]
    os.environ["BNB_IDENTITY_READONLY_DSN"]=dsn
    root=Path(__file__).resolve().parents[2]/"420id/migrations"
    subjects={}
    with psycopg.connect(dsn,autocommit=True) as db:
        for migration in sorted(root.glob("00[2-6]_*.sql")):
            db.execute(migration.read_text())
        for role in ("guest","host","other"):
            account,subject,mail=map(str,(uuid4(),uuid4(),uuid4()))
            subjects[role]=subject
            db.execute("INSERT INTO account420.accounts(id) VALUES(%s)",(account,))
            for app,who in (("420bnb",subject),("420mail",mail)):
                db.execute("INSERT INTO account420.app_subjects(account_id,app_id,subject_id) VALUES(%s,%s,%s)",(account,app,who))
            db.execute("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES(%s,%s,%s,%s,'contract')",(str(uuid4()),account,chain_id,accounts["delegate" if role=="other" else role]))
            for channel,dest in (("420Mail",mail),("420Notifications","push-"+subject)):
                db.execute("""INSERT INTO bnb_directory.subscription VALUES(%s,%s,1,%s,true,
                    now()-interval '1 minute',now()+interval '1 hour',NULL)""",(subject,channel,dest))
    return subjects

@contextlib.contextmanager
def assert_directory_revocation(subject):
    with psycopg.connect(os.environ["R15_TEST_DIRECTORY_DSN"],autocommit=True) as db:
        changed=db.execute("""UPDATE account420.accounts SET status='suspended'
            WHERE id=(SELECT account_id FROM account420.app_subjects WHERE app_id='420bnb' AND subject_id=%s)""",(subject,))
        assert changed.rowcount==1
        try:
            yield
        finally:
            db.execute("""UPDATE account420.accounts SET status='active'
                WHERE id=(SELECT account_id FROM account420.app_subjects WHERE app_id='420bnb' AND subject_id=%s)""",(subject,))

class MessengerProcess:
    def __init__(self,config,trusted,path,rpc):
        self.directory=Path(path).parent
        self.path=path
        self.config=config
        self.trusted=trusted
        self.rpc=rpc
        self.process=None
        self.cert=self.directory/"local.crt"
        self.key=self.directory/"local.key"
        subprocess.run(["openssl","req","-new","-x509","-nodes","-days","1","-newkey","rsa:2048","-keyout",str(self.key),"-out",str(self.cert),"-subj","/CN=localhost","-addext","subjectAltName=IP:127.0.0.1"],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        context.load_cert_chain(self.cert,self.key)
        outer=self
        class RPC(BaseHTTPRequestHandler):
            def log_message(self,*args): pass
            def do_POST(self):
                try:
                    request=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                    assert request["method"] in ("eth_getLogs","eth_chainId","web3_sha3","eth_getBlockByNumber","eth_getCode","eth_call")
                    result=outer.rpc(type("RPCConfig",(),{"config":outer.config})(),request["method"],*request["params"])
                    body=dict(jsonrpc="2.0",id=request["id"],result=result)
                except Exception:
                    body=dict(jsonrpc="2.0",id=request.get("id",1),error={"code":-32000,"message":"RPC rejected"})
                raw=json.dumps(body).encode()
                self.send_response(200)
                self.send_header("Content-Type","application/json")
                self.send_header("Content-Length",str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
        self.rpc_server=HTTPServer(("127.0.0.1",0),RPC)
        self.rpc_server.socket=context.wrap_socket(self.rpc_server.socket,server_side=True)
        self.thread=threading.Thread(target=self.rpc_server.serve_forever,daemon=True)
        self.thread.start()
        self.config["rpc"]="https://127.0.0.1:"+str(self.rpc_server.server_port)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            self.port=sock.getsockname()[1]
        self.origin="https://127.0.0.1:"+str(self.port)
    def opener(self,*handlers):
        from urllib.request import BaseHandler
        origin = self.origin
        class Route(BaseHandler):
            handler_order = 100
            def https_request(self, req):
                if req.full_url == "https://messenger.invalid/v1/bnb/communication":
                    req.full_url = origin + "/v1/bnb/communication"
                return req
        return build_opener(*handlers,Route(),HTTPSHandler(context=ssl.create_default_context(cafile=str(self.cert))))
    def start(self,path=None):
        assert self.process is None
        if path is not None: self.path=path
        env=dict(os.environ,MESSENGER_DB=str(self.path),SSL_CERT_FILE=str(self.cert))
        self.process=subprocess.Popen([sys.executable,__file__,"serve",str(self.port),str(self.cert),str(self.key)],env=env,stdin=subprocess.PIPE, start_new_session=True)
        self.process.stdin.write(json.dumps([self.config,self.trusted]).encode())
        self.process.stdin.close()
        try:
            deadline=time.monotonic()+20
            while time.monotonic()<deadline:
                if self.process.poll() is not None:
                    raise AssertionError(f"Messenger exited during startup: {self.process.returncode}")
                try:
                    with self.opener().open(self.origin+"/openapi.json",timeout=1):
                        raise AssertionError("Messenger unexpectedly exposes OpenAPI")
                except HTTPError as exc:
                    if exc.code==404:
                        exc.close()
                        print("Messenger TLS listener ready",self.process.pid,flush=True)
                        return
                    raise
                except OSError:
                    time.sleep(.05)
            raise AssertionError("Messenger TLS listener failed to start")
        except BaseException:
            self.close()
            raise
    def halt(self):
        assert self.process is not None
        child=self.process
        pid=child.pid
        if child.poll() is None:
            child.terminate()
            try:
                child.wait(timeout=5)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait(timeout=5)
        self.process=None
        try:
            self.opener().open(self.origin+"/openapi.json",timeout=2)
        except HTTPError as exc:
            exc.close()
            raise AssertionError("Messenger still reachable") from exc
        except OSError:
            print("Messenger process stopped",pid,flush=True)
        else:
            raise AssertionError("Messenger still reachable")
    def close(self):
        try:
            if self.process is not None: self.halt()
        finally:
            self.rpc_server.shutdown()
            self.rpc_server.server_close()
            self.thread.join(5)

def serve():
    import uvicorn
    import messenger_service as service
    from messenger_chain import Chain
    from urllib.request import ProxyHandler
    from communication_transport import NoRedirect
    config,trusted=json.load(sys.stdin)
    read=Path.read_bytes
    def mounted(path):
        if str(path)=="/run/secrets/messenger.json": return json.dumps(config).encode()
        return read(path)
    Path.read_bytes=mounted
    if not os.getenv("BNB_COMMUNICATION_MANIFEST"):
        service.binding=lambda _:trusted
    # Use the production Chain, including its authoritative PostgreSQL directory.
    # Trust only the ephemeral local TLS CA for the disposable EVM.
    uvicorn.run(service.app,host="127.0.0.1",port=int(sys.argv[2]),ssl_certfile=sys.argv[3],ssl_keyfile=sys.argv[4],access_log=False,log_level="warning")

if __name__=="__main__":
    assert os.environ["R15_DISPOSABLE_DATABASE"]=="yes"
    assert sys.argv[1]=="serve"
    serve()
