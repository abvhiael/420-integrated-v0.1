"""Signed synthetic 420Pay observations and exact canonical RPC wire fixtures."""
import base64
import hashlib
import tempfile
import time
from pathlib import Path
from datetime import datetime,timezone
from cryptography.hazmat.primitives import serialization,hashes
from cryptography.hazmat.primitives.asymmetric import ed25519,rsa,padding
from doobr.signed_authority import KeyInventory,SignedClaims,canonical
from doobr.financial_authority import ChainPay,PayRPC,FinancialAuthority,POLICY,ZERO,digest
from doobr.canonical_identity_clients import abi,hexdata,hashcode
from doobr.retailer import PrepaidProof
def enc(b):return base64.urlsafe_b64encode(b).rstrip(b"=").decode()
def h(s):return hashcode(s.encode())
def addr(n):return "0x"+format(n,"040x")
def w(x):
    if isinstance(x,int):return x.to_bytes(32,"big")
    if isinstance(x,bytes):return x
    raw=hexdata(x);return raw.rjust(32,b"\0")
def result(*x):return "0x"+b"".join(map(w,x)).hex()
def now():return datetime.now(timezone.utc)
class Fixture:
    issuer="https://approved-pay.example/"
    def __init__(self):
        self.tmp=tempfile.TemporaryDirectory();self.path=Path(self.tmp.name)
        self.key=rsa.generate_private_key(public_exponent=65537,key_size=2048)
        self.root=ed25519.Ed25519PrivateKey.generate()
        root=self.root.public_key().public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        (self.path/"root").write_bytes(root)
        self.keys=KeyInventory(envelope=self.path/"manifest",pin=self.path/"pin",root_public=self.path/"root",
            root_sha256=hashlib.sha256(root).hexdigest(),issuers={"pay-observation":self.issuer})
        self.write_keys()
        self.contracts={k:{"address":addr(n),"code_hash":hashcode(bytes([n]))} for k,n in (("payment",2),("invoice",3),("vault",4))}
        self.registry=addr(1);self.beneficiary=addr(5);self.source=addr(6);self.asset=addr(7);self.app=h("doobr-approved-source")
        self.chain=ChainPay(rpc=PayRPC(self),chain_id=420,registry=self.registry,registry_hash=hashcode(b"\1"),
            contracts=self.contracts,asset_units={self.asset:{"currency":"CAD","units_per_minor":1}},
            vault_beneficiary=self.beneficiary,vault_source=self.source,application_id=self.app)
        self.authority=FinancialAuthority(claims=SignedClaims(self.keys,max_lifetime=30),transport=self,chain=self.chain,issuer=self.issuer)
        self.snapshots={};self.mode="ok";self.last=None;self.calls=[];self.active=None
    def close(self):self.tmp.cleanup()
    def write_keys(self,revoked=False):
        n=int(time.time())
        m=dict(schema="doobr-authority-keyset/v1",revision=2 if revoked else 1,issued_at=n-60,expires_at=n+3600,
            keys=[dict(kid="pay-key",issuer=self.issuer,purpose="pay-observation",pem=self.key.public_key().public_bytes(
              serialization.Encoding.PEM,serialization.PublicFormat.SubjectPublicKeyInfo).decode(),not_before=n-120,sign_until=n+3600,retire_at=n+7200,revoked=revoked)])
        raw=canonical(m);(self.path/"manifest").write_bytes(canonical({"manifest":m,"signature":enc(self.root.sign(raw))}))
        (self.path/"pin").write_bytes(canonical({"revision":m["revision"],"sha256":hashlib.sha256(raw).hexdigest()}))
    def payment(self,o):return h("payment:"+o)
    def initial(self,ref,amount=100):
        return dict(revision=1,previous_digest=ZERO,status="SETTLED",correction_ref=None,invoice_id=h("invoice:"+ref),
          payment_ref=ref,receipt_hash=h("receipt:"+ref),payer=addr(8),merchant=addr(9),merchant_id=h("merchant"),
          metadata_hash=h("metadata:"+ref),asset=self.asset,units_per_minor=1,tip_units=0,
          gross_minor=amount,retailer_minor=amount-20,delivery_minor=10,protected_minor=0,cost_minor=0,
          platform_minor=10,dev_minor=0,refunded_minor=0,policy_id=POLICY,revenue_ref=None,contribution_id=None,
          vault_tx=None,source=None,application_id=None,bps=0,eligible_net_minor=10)
    def verify_prepaid(self,*,seller_ref,order_ref,at):
        order=order_ref.removeprefix("synthetic-")
        ref=self.payment(order);self.snapshots.setdefault(ref,self.initial(ref))
        return PrepaidProof(seller_ref,order_ref,ref,100,"CAD",True,False,at)
    def correction(self,ref,refund):
        old=self.snapshots[ref];s=dict(old,revision=old["revision"]+1,previous_digest=digest(old),correction_ref="correction-"+str(old["revision"]),
          status="REFUNDED" if refund==old["gross_minor"] else "PARTIALLY_REFUNDED",refunded_minor=refund,
          retailer_minor=old["gross_minor"]-refund,delivery_minor=0,platform_minor=0,eligible_net_minor=0,dev_minor=0,bps=0)
        self.snapshots[ref]=s;return s
    def with_vault(self,ref):
        s=self.snapshots[ref]
        s.update(platform_minor=9,dev_minor=1,bps=1000,revenue_ref=h("revenue:"+ref),contribution_id=h("contribution:"+ref),
          vault_tx=h("tx:"+ref),source=self.source,application_id=self.app)
        return s
    def request(self,body):
        if "jsonrpc" not in body:
            if self.mode=="outage":raise ConnectionError("synthetic unavailable")
            if self.mode=="replay" and self.last:return self.last
            self.active=self.snapshots[body["payment_ref"]]
            req=dict(body)
            if self.mode=="wrong-owner":req["consumer_id"]="00000000-0000-4000-8000-000000000000"
            n=int(time.time())-1
            p=dict(iss=self.issuer,aud="doobr-api",sub="approved-pay",jti=h(str(body)),purpose="pay-observation",iat=n,nbf=n,exp=n+25,
                revoked=False,request=req,snapshot=self.active)
            if self.mode=="expired":p.update(iat=n-50,nbf=n-50,exp=n-25)
            raw=enc(canonical({"alg":"RS256","typ":"JWT","kid":"pay-key"}))+"."+enc(canonical(p))
            key=rsa.generate_private_key(public_exponent=65537,key_size=2048) if self.mode=="forged" else self.key
            self.last={"signed_observation":raw+"."+enc(key.sign(raw.encode(),padding.PKCS1v15(),hashes.SHA256()))}
            return self.last
        method,params=body["method"],body["params"];self.calls.append(method)
        b=h("finalized")
        if method=="eth_chainId":v=hex(420)
        elif method=="eth_getBlockByNumber":
            v={"hash":b,"number":"0x10","timestamp":hex(int(time.time())-(500 if self.mode=="stale" else 2))}
        elif method=="eth_getCode":v="0x"+format(int(params[0],16),"02x")
        elif method=="eth_getTransactionReceipt":
            s=self.active;v={"transactionHash":s["vault_tx"],"status":"0x1","blockNumber":"0x10","blockHash":b,"logs":[
              {"address":self.contracts["vault"]["address"],"topics":[h("DevelopmentCompensationForwarded(bytes32,bytes32,bytes32,address,address,address,uint256,uint16,uint256,bytes32)"),s["contribution_id"],self.app,s["revenue_ref"]],
               "removed":False,"blockHash":b,"transactionHash":s["vault_tx"],"data":result(self.source,s["asset"],self.beneficiary,s["eligible_net_minor"],s["bps"],s["dev_minor"],POLICY)}]}
            if self.mode=="missing-vault":v["logs"]=[]
        elif method=="eth_call":
            assert params[1]=={"blockHash":b,"requireCanonical":True}
            call=params[0];s=self.active;data=call["data"];sel=data[:10]
            def is_(sig):return sel==abi(sig)[:10]
            if is_("component(bytes32)"):
                component="0x"+data[10:];name=next(k for k in ("payment","invoice") if h("420/APP/420PAY/"+k.upper()+"_REGISTRY")==component)
                c=self.contracts[name];v=result(component,c["address"],c["code_hash"],1,0,0,2)
            elif is_("getPayment(bytes32)"):
                assert data==abi("getPayment(bytes32)",hexdata(s["payment_ref"]))
                status={"SETTLED":5,"REFUNDED":6,"PARTIALLY_REFUNDED":7}[s["status"]]
                v=result(s["invoice_id"],s["payer"],addr(99) if self.mode=="wrong-merchant" else s["merchant"],s["asset"],s["gross_minor"],
                  s["asset"],s["gross_minor"]-s["tip_units"],h("quote"),1,s["receipt_hash"],s["tip_units"],s["refunded_minor"],4 if self.mode=="not-settled" else status)
            elif is_("getInvoice(bytes32)"):
                v=result(s["merchant_id"],s["merchant"],s["metadata_hash"],b"CAD"+b"\0"*29,s["gross_minor"]-s["tip_units"],1,2,0,1,0,42,h("assets"),h("plan"),h("tip"),1)
            elif is_("checkoutPaymentForInvoice(bytes32)"):v=result(s["payment_ref"])
            elif is_("paidAmount(bytes32)"):v=result(s["gross_minor"]-s["tip_units"])
            elif is_("isClosed(bytes32)"):v=result(1)
            elif is_("policyId()"):v=result(POLICY)
            elif is_("beneficiary()"):v=result(self.beneficiary)
            elif is_("MAX_COMPENSATION_BPS()"):v=result(1000)
            elif is_("contributionId(address,bytes32,bytes32)"):v=result(s["contribution_id"])
            elif is_("consumedRevenueContribution(bytes32)"):v=result(1)
            elif is_("expectedCompensation(uint256,uint16)"):v=result(s["dev_minor"])
            else:raise AssertionError(data)
        else:raise AssertionError(method)
        return {"jsonrpc":"2.0","id":1,"result":v}
