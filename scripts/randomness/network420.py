"""Bounded mutual-TLS committee journal synchronization (qualification candidate).
Application signatures remain mandatory; TLS does not replace roster verification.
No secret scalar or decrypted share is transmitted by this module.
"""
import http.client
import json
import ssl
import time
from http.server import BaseHTTPRequestHandler
from transport420 import canonical, hash_bytes

MAX_BODY = 2 * 1024 * 1024
MAX_MESSAGES = 48

def tls_context(ca, cert, key, server=False, password=None):
    ctx = ssl.create_default_context(
        ssl.Purpose.CLIENT_AUTH if server else ssl.Purpose.SERVER_AUTH,
        cafile=ca)
    ctx.minimum_version = ssl.TLSVersion.TLSv1_3
    ctx.verify_mode = ssl.CERT_REQUIRED
    ctx.load_cert_chain(cert, key, password=password)
    return ctx

def encode(journal):
    return canonical({"context": journal.ctx.hex(), "messages": [
        [sender, kind, body.hex(), sig.hex()]
        for sender, kind, body, sig in journal.export()]})

def ingest(journal, payload):
    if len(payload) > MAX_BODY:
        raise ValueError("body limit")
    data = json.loads(payload)
    if set(data) != {"context", "messages"} or data["context"] != journal.ctx.hex():
        raise ValueError("context")
    rows = data["messages"]
    if not isinstance(rows, list) or len(rows) > MAX_MESSAGES:
        raise ValueError("message limit")
    for sender, kind, body, signature in rows:
        if type(sender) is not int or not isinstance(body, str) or not isinstance(signature, str):
            raise ValueError("message encoding")
        if len(body) > 32768 or len(signature) != 128:
            raise ValueError("message size")
        journal.ingest(sender, kind, bytes.fromhex(body), bytes.fromhex(signature))

def handler(open_journal, peer_fingerprints=None):
    class SyncHandler(BaseHTTPRequestHandler):
        def do_POST(self):
            if self.path != "/v1/committee/sync":
                self.send_error(404)
                return
            journal = None
            try:
                if (not isinstance(self.connection, ssl.SSLSocket)
                        or not self.connection.getpeercert()
                        or self.connection.context.verify_mode != ssl.CERT_REQUIRED):
                    raise ValueError("client authentication")
                if (peer_fingerprints is not None
                        and hash_bytes(self.connection.getpeercert(binary_form=True))
                        not in peer_fingerprints):
                    raise ValueError("client identity")
                self.connection.settimeout(10)
                if self.headers.get("Transfer-Encoding") or len(self.headers.get_all("Content-Length", [])) != 1:
                    raise ValueError("framing")
                n = int(self.headers["Content-Length"])
                if not 0 < n <= MAX_BODY:
                    raise ValueError("body limit")
                body = self.rfile.read(n)
                if len(body) != n:
                    raise ValueError("truncated")
                journal = open_journal()
                ingest(journal, body)
                response = encode(journal)
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(response)))
                self.end_headers()
                self.wfile.write(response)
            except Exception:
                self.send_error(400, "committee sync rejected")
            finally:
                if journal is not None:
                    journal.close()
        def log_message(self, *args):
            pass
    return SyncHandler

def synchronize(journal, host, port, context, attempts=3, sleep=time.sleep,
                peer_fingerprint=None):
    if (not 1 <= attempts <= 5 or context.verify_mode != ssl.CERT_REQUIRED
            or not context.check_hostname or context.minimum_version < ssl.TLSVersion.TLSv1_3):
        raise ValueError("client policy")
    for attempt in range(attempts):
        conn = http.client.HTTPSConnection(host, port, context=context, timeout=10)
        try:
            if peer_fingerprint is not None:
                conn.connect()
                if hash_bytes(conn.sock.getpeercert(binary_form=True)) != peer_fingerprint:
                    raise ssl.SSLCertVerificationError("peer fingerprint mismatch")
            conn.request("POST", "/v1/committee/sync", encode(journal),
                         {"Content-Type": "application/json"})
            response = conn.getresponse()
            if response.status != 200:
                if response.status < 500:
                    raise ValueError("peer rejected sync")
                raise OSError("peer unavailable")
            payload = response.read(MAX_BODY + 1)
            ingest(journal, payload)
            return
        except ssl.SSLError:
            raise
        except (OSError, http.client.HTTPException):
            if attempt + 1 == attempts:
                raise
            sleep(min(2 ** attempt, 8))
        finally:
            conn.close()
