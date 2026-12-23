"""R06 directly affected credential and cross-language regional receipt boundary."""
import hashlib
import http.server
import json
import os
import ssl
import tempfile
import threading
import time
import unittest
from datetime import datetime,timezone,timedelta
from pathlib import Path
from cryptography import x509
from cryptography.hazmat.primitives import hashes,serialization
from cryptography.hazmat.primitives.asymmetric import rsa,ed25519
from cryptography.x509.oid import NameOID
from doobr.auth import Denied
from doobr.compliance_transport import ComplianceHTTP,ScopedCredentialFile
from doobr.compliance_policy import ComplianceTrust
from doobr.public_discovery import RegionalApproval,enc,request_digest
from doobr.signed_authority import canonical,b64

class Transport(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.root=Path(self.tmp.name)
        self.secret=self.root/"token";self.secret.write_text("first-scoped-credential");self.secret.chmod(0o600)
        key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        name=x509.Name([x509.NameAttribute(NameOID.COMMON_NAME,"localhost")]);now=datetime.now(timezone.utc)
        cert=(x509.CertificateBuilder().subject_name(name).issuer_name(name).public_key(key.public_key())
            .serial_number(x509.random_serial_number()).not_valid_before(now-timedelta(minutes=1)).not_valid_after(now+timedelta(hours=1))
            .add_extension(x509.SubjectAlternativeName([x509.DNSName("localhost")]),critical=False)
            .add_extension(x509.BasicConstraints(ca=True,path_length=None),critical=True).sign(key,hashes.SHA256()))
        crt=self.root/"cert.pem";crt.write_bytes(cert.public_bytes(serialization.Encoding.PEM))
        pk=self.root/"key.pem";pk.write_bytes(key.private_bytes(serialization.Encoding.PEM,serialization.PrivateFormat.PKCS8,serialization.NoEncryption()))
        self.mode="ok";self.headers=[];self.paths=[]
        fixture=self
        class Handler(http.server.BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def do_POST(self):
                fixture.headers.append(self.headers.get("Authorization"));fixture.paths.append(self.path)
                self.rfile.read(int(self.headers.get("Content-Length","0")))
                if fixture.mode=="redirect":
                    self.send_response(307);self.send_header("Location",fixture.origin+"/stolen");self.end_headers();return
                if fixture.mode=="delay":time.sleep(0.3)
                raw=b'{"payload":"a","signature":"b"}'
                if fixture.mode=="duplicate":raw=b'{"payload":"a","payload":"c","signature":"b"}'
                if fixture.mode=="trailing":raw+=b'{}'
                if fixture.mode=="oversize":raw+=b" "*32768
                try:
                    self.send_response(200);self.send_header("Content-Type","text/html" if fixture.mode=="type" else "application/json")
                    self.send_header("Content-Length",str(len(raw)));self.end_headers();self.wfile.write(raw)
                except (BrokenPipeError,ssl.SSLError,ConnectionResetError):pass
        self.server=http.server.ThreadingHTTPServer(("127.0.0.1",0),Handler);self.server.daemon_threads=True
        tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);tls.load_cert_chain(crt,pk);self.server.socket=tls.wrap_socket(self.server.socket,server_side=True)
        self.origin="https://localhost:"+str(self.server.server_port)
        thread=threading.Thread(target=self.server.serve_forever,daemon=True);thread.start()
        self.addCleanup(self.server.server_close);self.addCleanup(self.server.shutdown)
        self.context=ssl.create_default_context(cafile=str(crt))
        self.credentials=ScopedCredentialFile(self.secret,self.origin,"doobr")
        self.client=ComplianceHTTP(self.origin+"/api/v1/doobr/decision",approved_origin=self.origin,audience="doobr",credentials=self.credentials,context=self.context,timeout=0.2)
    def test_rotation_and_tls_boundary(self):
        self.assertEqual(self.client.request({"tenant_id":"tenant"}),{"payload":"a","signature":"b"})
        self.secret.write_text("second-scoped-credential");self.secret.chmod(0o600)
        self.client.request({"tenant_id":"tenant"})
        self.assertEqual(self.headers,["Bearer first-scoped-credential","Bearer second-scoped-credential"])
        self.secret.chmod(0o644)
        with self.assertRaises(Denied):self.client.request({"tenant_id":"tenant"})
        with self.assertRaises(Denied):ComplianceHTTP(self.origin+"/api/v1/doobr/decision",approved_origin="https://unapproved.example",audience="doobr",credentials=self.credentials,context=self.context)
    def test_redirect_response_limits_and_timeout(self):
        for mode in ("redirect","duplicate","trailing","oversize","type","delay"):
            self.mode=mode
            with self.subTest(mode=mode),self.assertRaises(Denied):self.client.request({"tenant_id":"tenant"})
        self.assertNotIn("/stolen",self.paths)
    def test_regional_credential_scope(self):
        with self.assertRaises(Denied):self.credentials.credential(self.origin,"doobr-regional",{"tenant_id":"tenant"})

class RegionalVector(unittest.TestCase):
    def test_actual_go_regional_receipt_and_challenge(self):
        vector=json.loads(Path(os.environ["RM08_GO_VECTOR"]).read_text())
        at=datetime.fromtimestamp(vector["issued_at"],timezone.utc);n=int(at.timestamp())
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);key=ed25519.Ed25519PrivateKey.generate()
            public=key.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
            (root/"root").write_bytes(public)
            m=dict(schema="doobr-compliance-keyset/v1",revision=1,issued_at=n-60,expires_at=n+3600,
                keys=[dict(issuer="420Compliance",key_id="regional-key",public_key=vector["public_key"],not_before=n-120,not_after=n+3600,revoked=False)])
            raw=canonical(m);(root/"keys").write_bytes(canonical(dict(manifest=m,signature=enc(key.sign(raw)))))
            (root/"pin").write_bytes(canonical(dict(revision=1,sha256=hashlib.sha256(raw).hexdigest())))
            trust=ComplianceTrust(envelope=root/"keys",pin=root/"pin",root_public=root/"root",root_sha256=hashlib.sha256(public).hexdigest())
            approval=RegionalApproval(trust,None,"420Compliance",environment="test",domain="delivery",jurisdiction="BC",publication_scope="test-bc",minimum_sequence=7,minimum_epoch=3,clock=lambda:at)
            p=approval.verify(vector["envelope"],vector["request"],at)
            self.assertEqual(p["request_digest"],request_digest(vector["request"]))
            self.assertEqual(p["audience"],"doobr-regional")
            with self.assertRaises(Denied):approval.verify(vector["envelope"],dict(vector["request"],challenge="f"*64),at)
            wrong=RegionalApproval(trust,None,"420Compliance",environment="production",domain="delivery",jurisdiction="BC",publication_scope="test-bc",minimum_sequence=7,minimum_epoch=3,clock=lambda:at)
            with self.assertRaises(Denied):wrong.verify(vector["envelope"],vector["request"],at)
            stale=RegionalApproval(trust,None,"420Compliance",environment="test",domain="delivery",jurisdiction="BC",publication_scope="test-bc",minimum_sequence=8,minimum_epoch=3,clock=lambda:at)
            with self.assertRaises(Denied):stale.verify(vector["envelope"],vector["request"],at)
