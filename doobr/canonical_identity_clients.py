"""Read-only adapters to the current 420ID, Identity420, ProtocolRegistry and Verify APIs.

420ID opaque sign-in is account-only. 420Verify FULL_MATCH is code evidence,
never an Identity credential, Registry authority, Wallet approval or licence.
"""
import base64
import json
import re
import ssl
from datetime import datetime, timezone
from urllib.parse import urlsplit
from urllib.request import Request, HTTPSHandler, HTTPRedirectHandler, build_opener
from Crypto.Hash import keccak
from .auth import Denied
from .signed_authority import require, parse, opaque, uid, b64

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        raise Denied("authority redirects refused")

def approved_url(url):
    p=urlsplit(url)
    require(p.scheme=="https" and p.hostname and not p.username and not p.password
            and not p.query and not p.fragment and not p.path.startswith("//"))
    return url

class HTTPSJSON:
    def __init__(self, endpoint, *, authorization=None, timeout=5, limit=2097152):
        self.endpoint=approved_url(endpoint)
        self.authorization=authorization
        require(type(timeout) in (int,float) and 0<timeout<=10 and 1024<=limit<=8388608)
        self.timeout,self.limit=timeout,limit
        self.opener=build_opener(HTTPSHandler(context=ssl.create_default_context()),NoRedirect())
    def request(self, body=None, *, suffix=""):
        try:
            require(not suffix or (suffix.startswith("/") and not suffix.startswith("//")
                    and not any(c in suffix for c in ("?","#","\\",".."))))
            url=self.endpoint.rstrip("/")+suffix if suffix else self.endpoint
            headers={"Accept":"application/json","Cache-Control":"no-store"}
            data=None
            if body is not None:
                headers["Content-Type"]="application/json"
                data=json.dumps(body,separators=(",",":"),allow_nan=False).encode()
            if self.authorization:
                headers["Authorization"]=self.authorization
            with self.opener.open(Request(url,data=data,headers=headers),timeout=self.timeout) as r:
                require(r.status==200 and r.headers.get_content_type()=="application/json")
                raw=r.read(self.limit+1)
            require(len(raw)<=self.limit)
            value=parse(raw)
            require(isinstance(value,dict))
            return value
        except Denied:raise
        except Exception as exc:raise Denied("canonical HTTPS service unavailable") from exc

def date(value):
    require(isinstance(value,str))
    d=datetime.fromisoformat(value.replace("Z","+00:00"))
    require(d.tzinfo is not None)
    return d

class Account420Client:
    """Actual confidential 420ID SSO introspection. No roles created from account."""
    def __init__(self, secret, *, transport=None):
        require(len(b64(secret))==32)
        basic=base64.b64encode(("doobr:"+secret).encode()).decode()
        self.transport=transport if transport is not None else HTTPSJSON(
            "https://auth.420integrated.org/v1/sso/introspect",authorization="Basic "+basic)
    def introspect(self, token, at):
        require(len(b64(token))==32)
        r=self.transport.request({"token":token})
        require(r.get("active") is True and r.get("method")=="sso")
        s=r.get("subject")
        require(isinstance(s,dict) and set(s)=={"app","sub"} and s["app"]=="doobr")
        subject=uid(s["sub"])
        expires=min(date(r["expiresAt"]),date(r["idleUntil"]))
        require(at.tzinfo is not None and expires>at)
        return {"account_subject":subject,"expires_at":expires,"role_authority":False,
                "wallet_authority":False,"credential_authority":False}

def hashcode(raw):
    k=keccak.new(digest_bits=256);k.update(raw)
    return "0x"+k.hexdigest()

def hexdata(v,size=None):
    require(isinstance(v,str) and re.fullmatch(r"0x(?:[0-9a-fA-F]{2})*",v) is not None)
    b=bytes.fromhex(v[2:])
    require(size is None or len(b)==size)
    return b

def word_int(v):
    return int.from_bytes(v,"big")

def selector(signature):
    return hexdata(hashcode(signature.encode()))[:4]

def abi(signature,*words):
    return "0x"+(selector(signature)+b"".join(words)).hex()

def words(value,count):
    raw=hexdata(value,count*32)
    return [raw[i:i+32] for i in range(0,len(raw),32)]

class RPC:
    def __init__(self, transport):
        self.transport=transport
    def call(self,method,params):
        require(method in {"eth_chainId","eth_getBlockByNumber","eth_getCode","eth_call"})
        r=self.transport.request({"jsonrpc":"2.0","id":1,"method":method,"params":params})
        require(r.get("jsonrpc")=="2.0" and type(r.get("id")) is int and r["id"]==1
                and "result" in r and "error" not in r)
        return r["result"]

class VerifyCodeEvidence:
    def __init__(self, transport):
        self.transport=transport
    def verify(self,chain,address,code_hash,record_hash):
        hexdata(address,20);hexdata(code_hash,32)
        require(re.fullmatch(r"sha256:[0-9a-f]{64}",record_hash) is not None)
        r=self.transport.request(suffix=f"/v1/verify/{chain}/{address}/{code_hash}")
        v=r.get("integration",{}); rec=r.get("record",{});dep=rec.get("deployment",{})
        key=f"{chain}:{address.lower()}:{code_hash.lower()}"
        require(v.get("canonical") is False and v.get("registryAuthority") is False
                and v.get("walletAuthority") is False and v.get("verificationClass")=="FULL_MATCH"
                and v.get("bindingKey")==key and rec.get("bindingKey")==key
                and v.get("recordHash")==record_hash and rec.get("recordHash")==record_hash
                and type(dep.get("chainId")) is int and dep["chainId"]==chain
                and dep.get("address","").lower()==address.lower()
                and dep.get("runtimeCodeHash","").lower()==code_hash.lower()
                and hashcode(hexdata(dep["runtimeBytecode"]))==code_hash.lower()
                and rec.get("classification",{}).get("class")=="FULL_MATCH")
        return True

class ChainCredentials:
    """Explicit release pins; exact credential ID validity, no inferred namespace.

    All contract reads at one recent finalized block, with EIP-1898 canonical hash.
    The operator must independently approve the chain, addresses, code and
    component ID; source verification is additional evidence only.
    """
    def __init__(self,*,rpc,verify,chain_id,registry_address,registry_hash,
                 component_id,identity_address,identity_hash,verify_record_hash,max_age=120):
        require(type(chain_id) is int and chain_id>0 and type(max_age) is int and 1<=max_age<=300)
        for value,size in ((registry_address,20),(identity_address,20),(registry_hash,32),
                           (identity_hash,32),(component_id,32)):
            require(any(hexdata(value,size)))
        self.rpc,self.verify,self.chain,self.max_age=rpc,verify,chain_id,max_age
        self.registry,self.registry_hash=registry_address.lower(),registry_hash.lower()
        self.identity,self.identity_hash=identity_address.lower(),identity_hash.lower()
        self.component=hexdata(component_id,32)
        self.record_hash=verify_record_hash
    def _read(self,address,signature,params,block,count):
        return words(self.rpc.call("eth_call",[{"to":address,"data":abi(signature,*params)},block]),count)
    def verify_credential(self,*,credential_id,subject_profile,issuer_id,credential_type,claim_hash,at):
        try:
            require(int(self.rpc.call("eth_chainId",[]),16)==self.chain)
            block=self.rpc.call("eth_getBlockByNumber",["finalized",False])
            require(isinstance(block,dict) and at.tzinfo is not None)
            hexdata(block["hash"],32)
            stamp=int(block["timestamp"],16)
            require(0<=at.timestamp()-stamp<=self.max_age,"finalized block stale")
            tag={"blockHash":block["hash"],"requireCanonical":True}
            for address,digest in ((self.registry,self.registry_hash),(self.identity,self.identity_hash)):
                require(hashcode(hexdata(self.rpc.call("eth_getCode",[address,tag])))==digest)
            comp=self._read(self.registry,"component(bytes32)",[self.component],tag,7)
            require(comp[0]==self.component and comp[1]==b"\0"*12+hexdata(self.identity,20)
                    and comp[2]==hexdata(self.identity_hash,32)
                    and word_int(comp[3])==1 and all(word_int(x)<=65535 for x in comp[3:6])
                    and word_int(comp[6])==2,"inactive or mismatched canonical component")
            cid=hexdata(credential_id,32)
            require(any(cid))
            v=self._read(self.identity,"credentialValid(bytes32)",[cid],tag,1)
            require(word_int(v[0])==1,"credential not currently valid")
            # Exact canonical immutable credential record, not any subject/type match.
            r=self._read(self.identity,"credentials(bytes32)",[cid],tag,8)
            require(r[:4]==[hexdata(issuer_id,32),hexdata(subject_profile,32),
                            hexdata(credential_type,32),hexdata(claim_hash,32)]
                    and all(any(x) for x in r[:4]) and word_int(r[6])==0 and word_int(r[7])==0)
            issued,expires=word_int(r[4]),word_int(r[5])
            require(0<issued<=stamp and 0<expires<=2**64-1 and at.timestamp()<expires)
            require(self.verify.verify(self.chain,self.identity,self.identity_hash,self.record_hash) is True)
            return {"credential_id":credential_id,"subject_profile":subject_profile,
                    "issuer_id":issuer_id,"credential_type":credential_type,
                    "finalized_block":block["hash"],"code_evidence_only":True,
                    "policy_authorized":False}
        except Denied:raise
        except Exception as exc:raise Denied("canonical credential state unavailable") from exc


class CanonicalCredentialVerifier:
    """Bind an independently signed credential assertion to exact approved
    tenant/actor/profile/type/issuer/claim identifiers, current chain state,
    and separately verified deployment code. This returns evidence only."""
    def __init__(self,claims,status,chain):
        self.claims,self.status,self.chain=claims,status,chain
    def verify(self,token,*,tenant_id,actor_id,subject_ref,subject_profile,
               credential_id,issuer_id,credential_type,claim_hash,at):
        c=self.claims.verify(token,"credential",at)
        expected={"tenant_id":uid(tenant_id),"actor_id":uid(actor_id),"sub":opaque(subject_ref),
                  "subject_profile":subject_profile,"credential_id":credential_id,
                  "issuer_id":issuer_id,"credential_type":credential_type,"claim_hash":claim_hash}
        require(all(c.get(k)==v for k,v in expected.items()) and c.get("revoked") is False)
        require(self.status.current(issuer=c["iss"],kind="credential",reference=c["jti"],at=at) is True)
        return self.chain.verify_credential(credential_id=credential_id,subject_profile=subject_profile,
                      issuer_id=issuer_id,credential_type=credential_type,claim_hash=claim_hash,at=at)
