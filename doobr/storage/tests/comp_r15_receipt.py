"""COMP-R15 fixture trust root; use the actual DOOBr receipt verifier."""
import base64, hashlib, json, pathlib, sys, tempfile, time
from datetime import datetime, timezone
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives import serialization
from doobr.compliance_policy import ComplianceGate, ComplianceTrust
from doobr.signed_authority import canonical
from doobr.auth import Denied

def enc(b): return base64.urlsafe_b64encode(b).rstrip(b"=").decode()
def main(path):
    v=json.loads(pathlib.Path(path).read_bytes())
    root=Ed25519PrivateKey.generate()
    pub=root.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
    now=int(time.time())
    manifest={"schema":"doobr-compliance-keyset/v1","revision":1,"issued_at":now-5,"expires_at":now+120,
              "keys":[{"issuer":"420Compliance","key_id":"receipt-1","public_key":v["PublicKey"],"not_before":now-5,"not_after":now+120,"revoked":False}]}
    with tempfile.TemporaryDirectory() as td:
        d=pathlib.Path(td)
        def write(name,b):
            p=d/name;p.write_bytes(b);p.chmod(0o600);return str(p)
        trust=ComplianceTrust(envelope=write("manifest",canonical({"manifest":manifest,"signature":enc(root.sign(canonical(manifest)))})),
            pin=write("pin",canonical({"revision":1,"sha256":hashlib.sha256(canonical(manifest)).hexdigest()})),
            root_public=write("root",pub),root_sha256=hashlib.sha256(pub).hexdigest())
        p=json.loads(base64.urlsafe_b64decode(v["Envelope"]["payload"]+"==="))
        gate=ComplianceGate(trust=trust,transport=None,issuer="420Compliance",environment="production",domain=p["domain"],jurisdiction=p["jurisdiction"],publication_scope=v["Scope"],entry=v["Request"]["entry"],minimum_sequence=v["Sequence"],minimum_epoch=v["Epoch"])
        try:
            result=gate.verify(v["Envelope"],v["Request"],datetime.now(timezone.utc))
        except Denied:
            if not v["Deny"]: raise
            print("COMP_R15_DOOBR_SUPERSEDED_DENIED")
        else:
            if v["Deny"]: raise AssertionError("superseded receipt accepted")
            assert result[0]["sequence"]==v["Sequence"] and result[0]["revocation_epoch"]==v["Epoch"]
            print("COMP_R15_DOOBR_SIGNED_RECEIPT_PASS")
if __name__=="__main__": main(sys.argv[1])
