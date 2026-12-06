"""mTLS witness service: only epoch/digest markers, never share plaintext."""
import argparse
import hashlib
import json
import ssl
from http.server import HTTPServer, BaseHTTPRequestHandler
from durable_witness420 import DurableWitness
from network420 import tls_context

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

def handler(path, allowed):
    class Handler(BaseHTTPRequestHandler):
        def log_message(self,*args):
            pass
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

def main():
    p=argparse.ArgumentParser()
    for k in ("db","ca","cert","key","acl"):
        p.add_argument("--"+k,required=True)
    p.add_argument("--port",type=int,default=8443)
    a=p.parse_args()
    with open(a.acl) as f:
        allowed=json.load(f)
    if not allowed:
        raise ValueError("empty ACL")
    server=HTTPServer(("0.0.0.0",a.port),handler(a.db,allowed))
    server.socket=tls_context(a.ca,a.cert,a.key,server=True).wrap_socket(server.socket,server_side=True)
    server.serve_forever()

if __name__=="__main__":
    main()
