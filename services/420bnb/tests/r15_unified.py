"""Disposable R15.6 process supervisor. No service tokens in evidence."""
import atexit
import base64
import hashlib
import http.client
import json
import os
import secrets
import select
import signal
import socket
import subprocess
import time
from pathlib import Path
from urllib.parse import parse_qs, urlsplit
from urllib.request import Request, urlopen

import jwt
import psycopg
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from eth_account import Account
from eth_account.messages import encode_defunct, defunct_hash_message

ORIGIN = "https://auth.example.org"
CALLBACK = "https://bnb.420integrated.org/account/callback"
ROLES = ("guest", "host", "other")


def wait_ready(child, ready):
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline and child.poll() is None:
        try:
            if ready():
                return
        except OSError:
            pass
        time.sleep(.1)
    raise RuntimeError("service failed readiness")


def terminate(child):
    if child and child.poll() is None:
        child.terminate()
        try:
            child.wait(timeout=12)
        except subprocess.TimeoutExpired:
            child.kill()
            child.wait(timeout=5)


class Integrated:
    def __init__(self, process, accounts, keys):
        assert os.environ["R15_DISPOSABLE_DATABASE"] == "yes" and os.getenv("BNB_ENV") == "test"
        self.identity = self.delivery = None
        self.process = process
        atexit.register(self.close)
        def interrupted(*_):
            raise SystemExit(143)
        signal.signal(signal.SIGTERM, interrupted)
        self.dsn = os.environ["R15_TEST_DIRECTORY_DSN"]
        assert urlsplit(self.dsn).path == "/account420_test"
        os.environ["BNB_IDENTITY_READONLY_DSN"] = self.dsn
        os.environ["BNB_NOTICE_READONLY_DSN"] = os.environ["BNB_DATABASE_URL"]
        self.secret = secrets.token_urlsafe(32)
        self.binary = os.environ["R15_ID_BIN"]
        self.mail = os.environ["R15_MAIL_BIN"]
        self.env = dict(os.environ, AUTH420_DATABASE_URL=self.dsn,
            AUTH420_MODE="sso-acceptance", AUTH420_ORIGIN=ORIGIN, AUTH420_RP_ID="auth.example.org",
            AUTH420_TLS_TERMINATION="trusted-proxy", AUTH420_MAIL_TRANSPORT="resend-https",
            AUTH420_RESEND_API_KEY="re_disposable_no_external_delivery",
            AUTH420_MAIL_FROM="accounts@example.org", AUTH420_RATE_KEY=secrets.token_urlsafe(32),
            AUTH420_ACCEPTANCE_EMAILS=",".join(r+"@example.org" for r in ROLES),
            AUTH420_SSO_CLIENTS=json.dumps([dict(app="420bnb", name="420BnB",
                redirectUri=CALLBACK, secret=self.secret)]))
        subprocess.run([self.binary, "migrate"], check=True, timeout=60,
                       env=dict(self.env, AUTH420_MIGRATION_DATABASE_URL=self.dsn))
        with psycopg.connect(self.dsn, autocommit=True) as db:
            db.execute((Path(__file__).parents[1]/"identity_directory.sql").read_text())
        self.start()
        self.users = {}
        self.subjects = {}
        self.tokens = {}
        for role in ROLES:
            name = "delegate" if role == "other" else role
            user = self.enroll(role, accounts[name], keys[name])
            self.users[role] = user
            _, headers = self.request("/")
            user["flow"] = self.cookie(headers, "__Host-420id-acceptance")
            self.status(role)
        self.halt()
        self.start()
        for role in ROLES:
            self.status(role)
            user = self.users[role]
            old = user["source"]
            _, headers = self.request("/v1/session/renew", user)
            user["source"] = self.cookie(headers, "__Host-420id-session").split("=",1)[1]
            assert old != user["source"]
            self.status(role, old)
            self.status(role)
            self.authorize(role)
        assert len(set(self.subjects.values())) == 3
        print("R15.6 Identity persistence, renewal, superseded cookie rejection, SSO and ERC-1271 links passed")
        self.gateways()

    def enroll(self, role, address, key):
        read, write = os.pipe()
        with os.fdopen(read, "rb", buffering=0) as stream:
            try:
                child = subprocess.Popen([self.mail, "-test.run=^TestR15IdentityOperator$"],
                    stdin=subprocess.PIPE, pass_fds=(write,), env=dict(os.environ,
                    R15_OPERATOR=role, R15_PIPE=str(write), R15_ADDRESS=address,
                    R15_CHAIN=str(self.process.config["chain_id"]), R15_RPC=self.process.config["rpc"]))
            finally:
                os.close(write)
            try:
                assert select.select([stream], [], [], 30)[0]
                challenge = json.loads(stream.readline())
                assert challenge["address"] == address and challenge["chainId"] == self.process.config["chain_id"]
                # WalletLink hashes the typed text. SmartAccount420 applies its
                # ECDSA owner prefix to that bytes32 in isValidSignature.
                digest = defunct_hash_message(text=challenge["message"])
                sig = Account.sign_message(encode_defunct(primitive=digest), key).signature
                child.communicate(json.dumps("0x"+sig.hex()).encode(), timeout=30)
                assert child.returncode == 0
                return json.loads(stream.readline())
            finally:
                terminate(child)

    def request(self, path, user=None, body=None, backend=False):
        headers = {"Host":"auth.example.org", "X-Forwarded-Proto":"https", "Content-Type":"application/json"}
        if backend:
            headers["Authorization"] = "Basic "+base64.b64encode(("420bnb:"+self.secret).encode()).decode()
        elif user:
            headers.update(Origin=ORIGIN, Cookie=user["flow"]+"; __Host-420id-session="+user["source"])
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            post = user is not None or backend
            conn.request("POST" if post else "GET", path, json.dumps(body or {}) if post else None, headers)
            response = conn.getresponse()
            raw = response.read()
            assert response.status == 200, (path, response.status)
            return (json.loads(raw) if post else True), response.getheaders()
        finally:
            conn.close()

    @staticmethod
    def cookie(headers, name):
        return next(v.split(";",1)[0] for k,v in headers if k.lower()=="set-cookie" and v.startswith(name+"="))

    def start(self):
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            self.port = sock.getsockname()[1]
        self.identity = subprocess.Popen([self.binary], env=dict(self.env, PORT=str(self.port)))
        wait_ready(self.identity, lambda: self.request("/healthz")[0])
        print("420ID ready", self.identity.pid)

    def halt(self):
        terminate(self.identity)
        try:
            self.request("/healthz")
        except OSError:
            print("420ID stopped", self.identity.pid)
            return
        raise AssertionError("Identity still listening")

    def status(self, role, old=None):
        user = self.users[role]
        result,_ = self.request("/v1/session/status", dict(user, source=old or user["source"]))
        assert result["authenticated"] is (old is None)
        if old is None:
            assert result["session"]["id"] == user["session"]

    def active(self, role):
        data,_ = self.request("/v1/sso/introspect", body={"token":self.users[role]["access"]}, backend=True)
        return data["active"] and data["subject"] == {"app":"420bnb", "sub":self.subjects[role]}

    def authorize(self, role):
        user = self.users[role]
        state, verifier = secrets.token_urlsafe(32), secrets.token_urlsafe(32)
        challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip("=")
        redirect,_ = self.request("/v1/sso/authorize", user, dict(app="420bnb", redirectUri=CALLBACK,
            state=state, codeChallenge=challenge, consentAccepted=True))
        uri = redirect["redirectUri"]
        assert uri.split("?")[0] == CALLBACK
        query = parse_qs(urlsplit(uri).query)
        assert query["state"] == [state]
        grant,_ = self.request("/v1/sso/token", body=dict(code=query["code"][0],
            codeVerifier=verifier, redirectURI=CALLBACK), backend=True)
        user.update(access=grant["accessToken"], jti=grant["session"]["id"])
        self.subjects[role] = grant["session"]["subject"]["sub"]
        assert self.active(role)

    def exchange(self, client, patch):
        # Local issuer adapter between opaque 420ID SSO and BnB's signed
        # assertion contract. Only an introspected grant supplies sub and jti.
        key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        patch.setenv("BNB_IDENTITY_ISSUER", ORIGIN)
        patch.setenv("BNB_IDENTITY_AUDIENCE", "420bnb")
        patch.setenv("BNB_IDENTITY_PUBLIC_KEY_PEM", key.public_key().public_bytes(
            Encoding.PEM, PublicFormat.SubjectPublicKeyInfo).decode())
        for role, user in self.users.items():
            assert self.active(role)
            now = int(time.time())
            token = jwt.encode(dict(iss=ORIGIN, aud="420bnb", sub=self.subjects[role],
                jti=user["jti"], iat=now, nbf=now, exp=now+900), key, algorithm="RS256")
            response = client.post("/v1/bnb/account/session", headers={"authorization":"Bearer "+token})
            assert response.status_code == 201 and response.json()["subject"] == self.subjects[role]
            self.tokens[role] = token
            user["local"] = response.json()["session_id"]
        return self.tokens

    def gateways(self):
        config, trusted = self.process.config, self.process.trusted
        pins = dict(chain=config["chain_id"], genesis=config["genesis_hash"], checkpoint=trusted["checkpoint"],
            messenger=dict(identity="420Messenger", origin="https://messenger.invalid", api_version=1,
                revoked=False, **{k:trusted[k] for k in ("key_id","factory","device_proof_key","receipt_key")}))
        bridge = self.process.directory/"services.json"
        env = dict(os.environ, R15_BRIDGE=str(bridge), R15_PINS=json.dumps(pins))
        with psycopg.connect(self.dsn) as db:
            for role, subject in self.subjects.items():
                assert self.active(role)
                prefix = "R15_"+role.upper()
                env[prefix] = subject
                for service, destination in (("420Mail", self.users[role]["mail"]),
                                             ("420Notifications", "push-"+secrets.token_hex(16))):
                    # Register disposable destinations against the live account
                    # revision. Both consumer views independently filter consent.
                    result = db.execute("""INSERT INTO bnb_directory.subscription
                        SELECT p.subject_id::text,%s,a.revision,%s,true,now(),now()+interval '1 hour',NULL
                        FROM account420.accounts a JOIN account420.app_subjects p ON p.account_id=a.id
                        WHERE p.app_id='420bnb' AND p.subject_id=%s AND a.status='active'""",
                        (service, destination, subject))
                    assert result.rowcount == 1
                    env[prefix+"_"+service] = destination
        self.delivery = subprocess.Popen([self.mail, "-test.v", "-test.run=^TestR15CanonicalJournalDelivery$",
            "-test.timeout=12m"], env=env, stdin=subprocess.PIPE, start_new_session=True)
        wait_ready(self.delivery, bridge.exists)
        os.environ.update(json.loads(bridge.read_text()))
        from communication_binding import binding
        for name in ("mail","notifications","messenger"):
            assert binding(name)["chain_id"] == config["chain_id"]
        config["manifest_sha256"] = binding("messenger")["manifest_sha256"]

    def control(self, path):
        req = Request(os.environ["R15_RESTORE_CONTROL"]+path, method="POST",
                      headers={"Authorization":"Bearer "+os.environ["R15_RESTORE_TOKEN"]})
        with urlopen(req, timeout=35) as response:
            assert response.status == 204

    def verify(self):
        self.delivery.communicate(b"verify\n", timeout=20)
        assert self.delivery.returncode == 0

    def close(self):
        try:
            if self.delivery and self.delivery.poll() is None:
                try:
                    self.delivery.communicate(b"abort\n", timeout=8)
                except (subprocess.TimeoutExpired, ValueError):
                    try:
                        os.killpg(self.delivery.pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                    self.delivery.wait(timeout=5)
        finally:
            terminate(self.identity)


def restore_databases():
    """Quiesced PostgreSQL copies, restored under the original TLS DSNs."""
    from psycopg import sql
    admin = os.environ["R15_ADMIN_DSN"]
    assert urlsplit(admin).hostname == "127.0.0.1" and urlsplit(admin).path == "/postgres"
    with psycopg.connect(admin, autocommit=True) as db:
        db.execute("SET statement_timeout='45s'")
        for live, backup in (("bnb","bnb_backup"), ("account420_test","identity_backup")):
            source, copy = sql.Identifier(live), sql.Identifier(backup)
            db.execute(sql.SQL("CREATE DATABASE {} TEMPLATE {}").format(copy,source))
            # Keep the original offline for comparison. Never DROP a source.
            db.execute(sql.SQL("ALTER DATABASE {} RENAME TO {}").format(source,sql.Identifier(live+"_offline")))
            db.execute(sql.SQL("CREATE DATABASE {} TEMPLATE {}").format(source,copy))
    print("R15.6 restored PostgreSQL booking and Identity databases from quiesced copies")


def exercise(guest, host, conversation, click, path, origin, rid, tokens, stop, process, subjects, suite):
    from collections import Counter
    from fastapi import HTTPException
    from communication_transport import exchange, encode
    from messenger_journal import Journal
    from messenger_backup import snapshot
    from messenger_delivery_worker import deliver_one, guarded_dispatch, current_pair, canonical_unblocked
    from messenger_directory import participants
    from r15_delivery_canonical import LocalTLS

    g,h = subjects["guest"], subjects["host"]
    def authority():
        assert current_pair(rid,g,h,ordered=True) and not current_pair(rid,g,subjects["other"])
        assert canonical_unblocked(g,h)
        assert all(suite.active(role) for role in ROLES)
        return participants(subjects.values(),process.config["chain_id"])

    links = authority()
    def message(sender, receiver):
        value = secrets.token_hex(16)
        conversation(sender).get_by_label("Encrypted message",exact=True).fill(value)
        click(sender,"Send encrypted message / retry")
        click(receiver,"Refresh encrypted inbox")
        assert value in conversation(receiver).inner_text()
        return value

    def consent(enabled, page=guest):
        for label in ("Enable private notifications","Enable private mail notices"):
            conversation(page).get_by_label(label).set_checked(enabled)
        click(page,"Save notification preferences")

    first = message(guest,host)
    second = message(host,guest)
    journal = Journal(path)
    tls = LocalTLS()
    receipts, calls = {}, Counter()
    def dispatch(channel, operation, scope, payload, proof):
        assert operation == "notify" and set(scope)=={"recipient"} and scope["recipient"] in (g,h)
        assert set(payload)=={"event_id","kind"}
        wire = encode([scope,payload])
        assert all(secret.encode() not in wire for secret in (first,second,rid))
        result = exchange(channel,operation,scope,payload,proof,opener=tls)
        assert result["status"]=="delivered" and result["recipient"]==scope["recipient"]
        assert result["event_id"]==payload["event_id"]
        key = (payload["event_id"],channel)
        calls[key] += 1
        if key in receipts:
            assert receipts[key] == result
        else:
            receipts[key] = result
        if interrupt:
            raise HTTPException(503,"acknowledgment interrupted after signed acceptance")
        return result

    def drain(offset, expected):
        now = int(time.time()) + offset
        for count in range(20):
            if not deliver_one(journal, lambda _: "c"*32, now=now, send=guarded_dispatch(journal,dispatch)):
                assert count == expected, (count,expected)
                return
        raise AssertionError("delivery did not quiesce")

    def check(delivered,pending):
        with journal.tx() as db:
            rows = db.execute("SELECT * FROM notice").fetchall()
            assert Counter(r["state"] for r in rows)==Counter(delivered=delivered,pending=pending)
            for row in rows:
                key = (row["event_id"],row["channel"])
                if row["state"] == "delivered":
                    assert row["receipt"] == hashlib.sha256(encode(receipts[key])).hexdigest()
                else:
                    assert row["receipt"] is None
            assert all(row["recipient"] in (g,h) for row in rows)

    with journal.tx() as db:
        assert Counter((row[0],row[1]) for row in db.execute("""SELECT coalesce(k.kind,'message_available'),n.recipient
            FROM notice n LEFT JOIN notice_kind k USING(event_id)""")) == Counter({
            ("conversation_requested",h):2, ("conversation_accepted",g):2,
            ("message_available",h):2, ("message_available",g):2})
        assert db.execute("SELECT count(*) FROM envelope WHERE context=? AND canonical_id IS NOT NULL",(rid,)).fetchone()[0]==2
        assert db.execute("SELECT count(*) FROM notice_scope WHERE context=?",(rid,)).fetchone()[0]==2
    interrupt = True
    drain(1,8)
    assert len(receipts)==8
    check(0,8)
    print("R15.6 request, acceptance and two encrypted messages accepted on both channels, eight acknowledgments interrupted")
    consent(False)
    listener = stop.listener
    listener.halt()
    process.halt()
    suite.halt()
    try:
        urlopen(origin+"/", timeout=2)
    except OSError:
        pass
    else:
        raise AssertionError("BnB still reachable")
    restored = Path(path).with_name("recovered.sqlite")
    digest = snapshot(path,restored)
    assert hashlib.sha256(restored.read_bytes()).hexdigest()==digest
    suite.control("/quiesce")
    restore_databases()
    suite.control("/resume")
    suite.start()
    for role in ROLES:
        suite.status(role)
    assert authority()==links
    process.start(restored)
    listener.start()
    journal = Journal(restored)
    check(0,8)
    interrupt = False
    drain(10,8)
    check(4,4)
    assert sum(calls.values())==12
    with journal.tx() as db:
        assert {r[0] for r in db.execute("SELECT recipient FROM notice WHERE state='pending'")}=={g}
    click(host,"Refresh encrypted inbox")
    assert first in conversation(host).inner_text()
    click(guest,"Refresh encrypted inbox")
    assert second in conversation(guest).inner_text()
    consent(True)
    drain(30,4)
    check(8,0)
    assert set(calls.values())=={2}
    suite.control("/restart")
    message(guest,host)
    drain(40,2)
    check(10,0)
    assert len(receipts)==10 and sum(calls.values())==18
    print("R15.6 consent blocked four retries, eight receipts reconciled, two fresh deliveries after restart")

    # A new pending event has never reached either receiver. Revoke the
    # app session first, then suspend its owner through the Identity store.
    consent(False,host)
    message(guest,host)
    click(host,"Close conversation")
    drain(50,4)
    check(12,2)
    with journal.tx() as db:
        assert db.execute("""SELECT count(*) FROM notice JOIN notice_kind USING(event_id)
            WHERE kind='conversation_closed' AND recipient=? AND state='delivered'""",(g,)).fetchone()[0]==2
    suite.control("/review")
    consent(True,host)
    print("R15.6 conversation closure accepted on both channels")
    check(12,2)
    before = calls.copy()
    suite.request("/v1/sso/revoke",body={"token":suite.users["host"]["access"]},backend=True)
    assert not suite.active("host")
    suite.status("host")
    assert participants([h],process.config["chain_id"])[h]==links[h]
    url = origin+"/v1/bnb/booking-requests/"+rid+"/messenger/authorization"
    assert host.request.get(url,headers={"authorization":"Bearer "+tokens["host"]}).status==401
    process.halt()
    suite.halt()
    revoked = Path(path).with_name("revocation.sqlite")
    snapshot(restored,revoked)
    subprocess.run([suite.mail,"-test.run=^TestR15IdentityOperator$"],timeout=30,check=True,
                   env=dict(os.environ,R15_OPERATOR="suspend",R15_TARGET=h))
    suite.start()
    suite.status("host",suite.users["host"]["source"])
    assert not suite.active("host") and suite.active("guest")
    with psycopg.connect(suite.dsn) as db:
        for view in ("mail","push"):
            assert not db.execute("SELECT 1 FROM bnb_directory."+view+" WHERE subject_id=%s",(h,)).fetchone()
    process.start(revoked)
    journal = Journal(revoked)
    suite.control("/restart")
    click(guest,"List registered devices",success=False)
    drain(60,2)
    check(12,2)
    assert calls==before
    with journal.tx() as db:
        assert tuple(db.execute("SELECT notifications,mail FROM preference WHERE subject=?",(h,)).fetchone())==(1,1)
        assert db.execute("SELECT count(*) FROM notice WHERE state='pending' AND recipient=? AND attempts=2",(h,)).fetchone()[0]==2
    suite.verify()
    print("R15.6 PASS: revoked app session, separate account suspension, two unauthorized pending deliveries blocked")
