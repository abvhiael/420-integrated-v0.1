"""Run the Go service readers against disposable TLS 420ID views."""
import os
import subprocess
from pathlib import Path
from uuid import uuid4

import psycopg

root=Path(__file__).resolve().parents[3]


def identity_recovery(dsn):
    """Exercise the real 420ID executable, not a replacement HTTP handler.
    Seed only disposable email/session records; verify persisted renewal and
    revocation through the actual service API across independent processes.
    """
    import base64
    import hashlib
    import http.client
    import json
    import secrets
    import socket
    import tempfile
    import time

    from urllib.parse import urlsplit, urlunsplit

    parsed = urlsplit(dsn)
    isolated = urlunsplit(parsed._replace(path="/account420_test"))
    with psycopg.connect(dsn, autocommit=True) as admin:
        admin.execute("CREATE DATABASE account420_test")
    with tempfile.TemporaryDirectory() as directory:
        binary = str(Path(directory) / "420id")
        subprocess.run(["go", "build", "-o", binary, "./cmd/420id"],
                       cwd=root, check=True, timeout=180)
        env = dict(os.environ, AUTH420_MIGRATION_DATABASE_URL=isolated,
                   AUTH420_DATABASE_URL=isolated,
                   AUTH420_MODE="session-acceptance",
                   AUTH420_ORIGIN="https://auth.example.org",
                   AUTH420_RP_ID="auth.example.org",
                   AUTH420_TLS_TERMINATION="trusted-proxy",
                   AUTH420_MAIL_TRANSPORT="resend-https",
                   AUTH420_RESEND_API_KEY="re_disposable_no_external_delivery",
                   AUTH420_MAIL_FROM="accounts@example.org",
                   AUTH420_ACCEPTANCE_EMAILS="r15@example.org",
                   AUTH420_RATE_KEY=secrets.token_urlsafe(32))
        subprocess.run([binary, "migrate"], env=env, check=True, timeout=60)
        account, subject, session = map(str, (uuid4(), uuid4(), uuid4()))
        token = secrets.token_urlsafe(32)
        digest = hashlib.sha256(base64.urlsafe_b64decode(token + "=")).digest()
        with psycopg.connect(isolated, autocommit=True) as db:
            db.execute("INSERT INTO account420.accounts(id) VALUES(%s)", (account,))
            db.execute("INSERT INTO account420.app_subjects(account_id,app_id,subject_id) VALUES(%s,'bong-goggles',%s)", (account,subject))
            db.execute("INSERT INTO account420.email_identities(email,account_id,user_handle) VALUES('r15@example.org',%s,%s)", (account,secrets.token_bytes(32)))
            db.execute("""INSERT INTO account420.sessions(id,account_id,app_id,account_revision,rp_id,token_digest,method,issued_at,idle_until,expires_at)
                VALUES(%s,%s,'bong-goggles',1,'auth.example.org',%s,'email',now(),now()+interval '1 hour',now()+interval '1 day')""", (session,account,digest))
        with socket.socket() as listener:
            listener.bind(("127.0.0.1",0))
            port=listener.getsockname()[1]
        env["PORT"]=str(port)
        def request(path, bearer=None, flow=None):
            conn=http.client.HTTPConnection("127.0.0.1",port,timeout=2)
            headers={"Host":"auth.example.org","X-Forwarded-Proto":"https","Origin":"https://auth.example.org"}
            if bearer is not None:
                headers["Cookie"]="__Host-420id-session="+bearer+"; "+flow
            try:
                conn.request("GET" if bearer is None else "POST",path,
                             None if bearer is None else "{}",dict(headers, **{"Content-Type":"application/json"}))
                response=conn.getresponse()
                return response.status,response.getheaders(),response.read()
            finally:
                conn.close()
        def start():
            child=subprocess.Popen([binary],env=env)
            try:
                deadline=time.monotonic()+20
                while time.monotonic()<deadline:
                    if child.poll() is not None:
                        raise RuntimeError("Identity executable exited")
                    try:
                        if request("/healthz")[0]==200:
                            print("R15.6 Identity process ready",child.pid,flush=True)
                            return child
                    except OSError:
                        pass
                    time.sleep(.1)
                raise RuntimeError("Identity readiness timeout")
            except BaseException:
                stop(child)
                raise
        def stop(child):
            child.terminate()
            try:
                child.wait(timeout=12)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait(timeout=5)
            try:
                request("/healthz")
            except OSError:
                print("R15.6 Identity process stopped",child.pid,flush=True)
            else:
                raise AssertionError("Identity still reachable")
        def cookie(headers,name):
            return next(v.split(";",1)[0] for k,v in headers if k.lower()=="set-cookie" and v.startswith(name+"="))
        def status(bearer,flow,expected):
            code,_,body=request("/v1/session/status",bearer,flow)
            assert code==200,code
            data=json.loads(body)
            assert data["authenticated"] is expected
            if expected:
                assert data["session"]["id"]==session
        child=start()
        try:
            code,headers,_=request("/")
            assert code==200
            flow=cookie(headers,"__Host-420id-acceptance")
            status(token,flow,True)
        finally:
            stop(child)
        child=start()
        try:
            status(token,flow,True)
            code,headers,_=request("/v1/session/renew",token,flow)
            assert code==200,code
            renewed=cookie(headers,"__Host-420id-session").split("=",1)[1]
            assert renewed!=token
            status(token,flow,False)
            status(renewed,flow,True)
            assert request("/v1/session/logout",renewed,flow)[0]==200
        finally:
            stop(child)
        child=start()
        try:
            status(renewed,flow,False)
        finally:
            stop(child)
        print("R15.6 PASS: actual Identity executable restart, persisted session, rotation, durable revocation",flush=True)


def run():
    if os.environ.get("R15_DISPOSABLE_DATABASE")!="yes":
        raise RuntimeError("requires an isolated empty Identity database")
    dsn=os.environ["R15_TEST_DIRECTORY_DSN"]
    if os.environ.get("R15_IDENTITY_RECOVERY") == "yes":
        identity_recovery(dsn)
    env=dict(os.environ)
    with psycopg.connect(dsn,autocommit=True) as db:
        if db.execute("SELECT to_regnamespace('account420')").fetchone()[0] is not None:
            raise RuntimeError("Identity schema already exists")
        db.execute((root/"services/420id/migrations/001_accounts.sql").read_text())
        db.execute((root/"services/420bnb/identity_directory.sql").read_text())
        for role in ("GUEST","HOST","REVOKED"):
            account,subject,mail=map(str,(uuid4(),uuid4(),uuid4()))
            env["R15_"+role]=subject
            db.execute("INSERT INTO account420.accounts(id) VALUES(%s)",(account,))
            for app,who in (("420bnb",subject),("420mail",mail)):
                db.execute("INSERT INTO account420.app_subjects(account_id,app_id,subject_id) VALUES(%s,%s,%s)",(account,app,who))
            for channel,dest in (("420Mail",mail),("420Notifications","push-"+subject)):
                env["R15_"+role+"_"+channel]=dest
                db.execute("""INSERT INTO bnb_directory.subscription VALUES(%s,%s,1,%s,true,
                   now()-interval '1 minute',now()+interval '1 hour',NULL)""",(subject,channel,dest))
            if role=="REVOKED":
                db.execute("UPDATE account420.accounts SET status='closed' WHERE id=%s",(account,))
    subprocess.run(["go","test","-count=1","-v","./internal/bnbnotice","-run","TestVerifiedRecipientViews"],
                   env=env,cwd=root,check=True)
    if os.environ.get("R15_CANONICAL_DELIVERY") == "yes":
        subprocess.run(["go","test","-count=1","-v","./mail","-run","^TestR15CanonicalJournalDelivery$"],
                       env=env,cwd=root,check=True)



if __name__=="__main__":
    run()
