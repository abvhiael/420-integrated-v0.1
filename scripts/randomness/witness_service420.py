"""mTLS witness service: only epoch/digest markers, never share plaintext."""
import argparse
import hashlib
import json
import ssl
from pathlib import Path
from http.server import BaseHTTPRequestHandler
from durable_witness420 import DurableWitness
from network420 import tls_context
from service_http420 import PrivateTLSServer, disk_ready

def marker(v):
    if v is None:
        return None
    if not isinstance(v,list) or len(v)!=2 or type(v[0]) is not int:
        raise ValueError("marker")
    return v[0], bytes.fromhex(v[1])

def wire(v):
    return None if v is None else [v[0],v[1].hex()]

def dispatch(path, data, namespaces, witness):
    namespace=bytes.fromhex(data["namespace"])
    if len(namespace)!=32 or namespace.hex() not in namespaces:
        raise ValueError("namespace")
    if path=="/read" and set(data)=={"namespace"}:
        return wire(witness.read(namespace))
    if path=="/cas" and set(data)=={"namespace","old","new"}:
        return witness.compare_and_swap(namespace,marker(data["old"]),marker(data["new"]))
    raise ValueError("operation")

def handler(path, allowed, monitor=None):
    class Handler(BaseHTTPRequestHandler):
        def log_message(self,*args):
            pass
        def do_GET(self):
            if (self.path != "/v1/ready" or not monitor
                    or not isinstance(self.connection, ssl.SSLSocket)):
                self.send_error(404)
                return
            peer = hashlib.sha256(self.connection.getpeercert(binary_form=True)).hexdigest()
            if peer != monitor:
                self.send_error(404)
                return
            try:
                witness = DurableWitness(path)
                try:
                    # Force a database read without disclosing any marker.
                    witness.db.execute("SELECT count(*) FROM markers").fetchone()
                finally:
                    witness.close()
                ready = disk_ready(Path(path).parent)
            except (OSError, ValueError):
                ready = False
            body = json.dumps({"ready": ready}).encode()
            self.send_response(200 if ready else 503)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        def do_POST(self):
            try:
                self.connection.settimeout(5)
                if not isinstance(self.connection,ssl.SSLSocket):
                    raise ValueError("TLS")
                peer=hashlib.sha256(self.connection.getpeercert(binary_form=True)).hexdigest()
                if self.connection.context.verify_mode!=ssl.CERT_REQUIRED or peer not in allowed:
                    raise ValueError("peer")
                if self.headers.get("Transfer-Encoding") or len(self.headers.get_all("Content-Length",[]))!=1:
                    raise ValueError("framing")
                n=int(self.headers["Content-Length"])
                if not 0<n<=4096:
                    raise ValueError("length")
                raw=self.rfile.read(n)
                if len(raw)!=n:
                    raise ValueError("truncated")
                w=DurableWitness(path)
                try:
                    result=dispatch(self.path,json.loads(raw),allowed[peer],w)
                finally:
                    w.close()
                body=json.dumps({"result":result},separators=(",",":")).encode()
                self.send_response(200)
                self.send_header("Content-Length",str(len(body)))
                self.end_headers()
                self.wfile.write(body)
            except Exception:
                self.send_error(400,"witness rejected")
    return Handler

def load_acl(path):
    with open(path) as source:
        acl = json.load(source)
    if not isinstance(acl, dict) or not acl:
        raise ValueError("empty or invalid ACL")
    namespaces = set()
    for fingerprint, allowed in acl.items():
        if (len(bytes.fromhex(fingerprint)) != 32 or len(fingerprint) != 64
                or fingerprint != fingerprint.lower()
                or not isinstance(allowed, list) or not allowed):
            raise ValueError("invalid ACL entry")
        for namespace in allowed:
            if (not isinstance(namespace, str) or len(namespace) != 64
                    or len(bytes.fromhex(namespace)) != 32 or namespace != namespace.lower()
                    or namespace in namespaces):
                raise ValueError("invalid or duplicate namespace ownership")
            namespaces.add(namespace)
    return acl


def serve(db, ca, cert, key, acl, port, password=None, monitor=None):
    allowed = load_acl(acl)
    if monitor in allowed:
        raise ValueError("witness monitor cannot also write custody markers")
    tls = tls_context(ca, cert, key, server=True, password=password)
    # Detect database/mount failures before reporting TCP readiness.
    witness = DurableWitness(db)
    witness.close()
    with PrivateTLSServer(("0.0.0.0", port), handler(db, allowed, monitor), tls) as server:
        server.serve_forever()


def main():
    p = argparse.ArgumentParser()
    for k in ("db", "ca", "cert", "key", "acl"):
        p.add_argument("--" + k, required=True)
    p.add_argument("--port", type=int, default=8443)
    a = p.parse_args()
    serve(a.db, a.ca, a.cert, a.key, a.acl, a.port)


if __name__ == "__main__":
    main()
