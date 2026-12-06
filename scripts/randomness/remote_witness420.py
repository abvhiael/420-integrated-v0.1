"""Authenticated remote witness client; never retry ambiguous CAS automatically."""
import hashlib
import hmac
import http.client
import json
import ssl
from witness_service420 import wire, marker

class RemoteWitness:
    def __init__(self,host,port,context,certificate_sha256):
        if (context.verify_mode!=ssl.CERT_REQUIRED or not context.check_hostname
                or context.minimum_version<ssl.TLSVersion.TLSv1_3
                or not isinstance(certificate_sha256, bytes)
                or len(certificate_sha256) != 32):
            raise ValueError("TLS policy")
        self.host,self.port,self.context=host,port,context
        self.certificate_sha256 = certificate_sha256

    def _call(self,op,data):
        c=http.client.HTTPSConnection(self.host,self.port,context=self.context,timeout=5)
        try:
            c.connect()
            fingerprint = hashlib.sha256(c.sock.getpeercert(binary_form=True)).digest()
            if not hmac.compare_digest(fingerprint, self.certificate_sha256):
                raise ssl.SSLError("witness identity rejected")
            c.request("POST",op,json.dumps(data).encode(),{"Content-Type":"application/json"})
            r=c.getresponse()
            b=r.read(4097)
            if r.status!=200 or len(b)>4096:
                raise RuntimeError("witness unavailable or denied")
            result=json.loads(b)
            if set(result)!={"result"}:
                raise ValueError("response")
            return result["result"]
        finally:
            c.close()

    def read(self,namespace):
        return marker(self._call("/read",{"namespace":namespace.hex()}))

    def compare_and_swap(self,namespace,old,new):
        r=self._call("/cas",{"namespace":namespace.hex(),"old":wire(old),"new":wire(new)})
        if type(r) is not bool:
            raise ValueError("CAS response")
        return r
