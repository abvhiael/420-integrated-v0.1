"""RM04 independent signed authority envelopes. No signer/private key in DOOBr.

An operator-pinned, signed public-key inventory is reloaded for every decision.
The external status contract is an explicit integration dependency, not a claim
that 420ID's existing opaque SSO introspection accepts JWTs.
"""
import base64
import hashlib
import json
import re
import secrets
from datetime import datetime, timezone
from pathlib import Path
from uuid import UUID
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, padding, rsa
from .auth import Denied, VerifiedPrincipal
from .wallet_consent import WalletConsent

def require(ok, message="invalid canonical authority evidence"):
    if not ok:
        raise Denied(message)

def pairs(items):
    out={}
    for k,v in items:
        require(k not in out,"duplicate JSON field")
        out[k]=v
    return out

def bad_constant(value):
    raise Denied("nonfinite JSON value")

def parse(raw):
    return json.loads(raw,object_pairs_hook=pairs,parse_constant=bad_constant)

def canonical(value):
    return json.dumps(value,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode("ascii")

def b64(value):
    require(isinstance(value,str) and re.fullmatch(r"[A-Za-z0-9_-]+",value) is not None)
    data=base64.b64decode(value+"="*((-len(value))%4),altchars=b"-_",validate=True)
    require(base64.urlsafe_b64encode(data).rstrip(b"=").decode()==value)
    return data

def opaque(value,limit=256):
    require(isinstance(value,str) and 1<=len(value)<=limit and all(33<=ord(c)<=126 for c in value))
    return value

def uid(value):
    require(isinstance(value,str) and str(UUID(value))==value)
    return value

def utc(value):
    require(type(value) is int and 0<=value<=253402300799)
    return datetime.fromtimestamp(value,timezone.utc)

def instant(at):
    require(isinstance(at,datetime) and at.tzinfo is not None)
    return at.timestamp()

def load_small(path,limit):
    with Path(path).open("rb") as f:
        data=f.read(limit+1)
    require(0<len(data)<=limit)
    return data

class KeyInventory:
    """An independently approved Ed25519 root and current manifest digest pin.

    Files are operator-provisioned read-only mounts, not URL/JWT supplied keys.
    A revoked/retired key or a stale, replayed, unknown inventory fails closed.
    """
    def __init__(self, *, envelope, pin, root_public, root_sha256, issuers):
        self.envelope,self.pin,self.root_public=envelope,pin,root_public
        self.root_sha256=root_sha256
        self.issuers=dict(issuers)
        require(self.issuers and all(opaque(k) and opaque(v) for k,v in self.issuers.items()))
        if "identity" in self.issuers and "wallet-consent" in self.issuers:
            require(self.issuers["identity"]!=self.issuers["wallet-consent"],
                    "identity and wallet authority must remain separate")
        require(re.fullmatch(r"[0-9a-f]{64}",root_sha256) is not None)

    def _inventory(self,at):
        try:
            n=instant(at)
            raw=load_small(self.root_public,32)
            require(len(raw)==32 and hashlib.sha256(raw).hexdigest()==self.root_sha256)
            envelope=parse(load_small(self.envelope,131072))
            require(set(envelope)=={"manifest","signature"})
            m=envelope["manifest"]
            require(set(m)=={"schema","revision","issued_at","expires_at","keys"})
            encoded=canonical(m)
            ed25519.Ed25519PublicKey.from_public_bytes(raw).verify(b64(envelope["signature"]),encoded)
            pin=parse(load_small(self.pin,2048))
            require(set(pin)=={"revision","sha256"} and type(pin["revision"]) is int
                    and pin["revision"]==m["revision"] and pin["sha256"]==hashlib.sha256(encoded).hexdigest())
            require(m["schema"]=="doobr-authority-keyset/v1" and type(m["revision"]) is int and m["revision"]>0)
            start,end=m["issued_at"],m["expires_at"]
            utc(start);utc(end)
            require(start<=n<end and end-start<=86400)
            keys=m["keys"]
            require(isinstance(keys,list) and 1<=len(keys)<=32)
            seen=set()
            key_owners={}
            inventory={}
            for k in keys:
                require(isinstance(k,dict) and set(k)=={"kid","issuer","purpose","pem","not_before","sign_until","retire_at","revoked"})
                opaque(k["kid"],96);opaque(k["issuer"]);opaque(k["purpose"])
                ident=(k["issuer"],k["purpose"],k["kid"])
                require(ident not in seen and self.issuers.get(k["purpose"])==k["issuer"])
                seen.add(ident)
                a,b,c=(k[x] for x in ("not_before","sign_until","retire_at"))
                for v in (a,b,c):utc(v)
                require(a<b<=c and c-b<=3600 and type(k["revoked"]) is bool)
                key=serialization.load_pem_public_key(k["pem"].encode("ascii"))
                require(isinstance(key,rsa.RSAPublicKey) and 2048<=key.key_size<=4096)
                numbers=key.public_numbers()
                fingerprint=(numbers.n,numbers.e)
                require(key_owners.setdefault(fingerprint,k["issuer"])==k["issuer"],"key reused by distinct authorities")
                inventory[ident]=(k,key)
            for purpose,issuer in self.issuers.items():
                active=[v[0] for ident,v in inventory.items() if ident[:2]==(issuer,purpose)
                        and v[0]["revoked"] is False and v[0]["not_before"]<=n<v[0]["sign_until"]]
                require(len(active)<=2,"too many concurrent signing keys")
            return inventory
        except Denied:raise
        except Exception as exc:raise Denied("authority key inventory unavailable") from exc

    def select(self,*,kid,purpose,issuer,at,issued_at,expires_at):
        require(issuer==self.issuers.get(purpose))
        record=self._inventory(at).get((issuer,purpose,kid))
        require(record is not None,"issuer key unavailable")
        k,key=record
        require(k["revoked"] is False and k["not_before"]<=issued_at<k["sign_until"]
                and k["not_before"]<=instant(at)<k["retire_at"] and expires_at<=k["retire_at"])
        return key
    def ready(self,at):
        try:
            inventory=self._inventory(at)
            n=instant(at)
            return all(any(i[:2]==(issuer,purpose) and k["revoked"] is False
                            and k["not_before"]<=n<k["sign_until"] for i,(k,_) in inventory.items())
                       for purpose,issuer in self.issuers.items())
        except Exception:return False

class SignedClaims:
    def __init__(self, keys, *, audience="doobr-api", max_lifetime=3600):
        require(audience=="doobr-api" and type(max_lifetime) is int and 1<=max_lifetime<=3600)
        self.keys,self.audience,self.max_lifetime=keys,audience,max_lifetime
    def verify(self, token, purpose, at):
        try:
            require(isinstance(token,str) and 1<=len(token)<=16384)
            h,p,s=token.split(".")
            header=parse(b64(h)); claims=parse(b64(p))
            require(isinstance(header,dict) and set(header)=={"alg","typ","kid"}
                    and header["alg"]=="RS256" and header["typ"]=="JWT")
            kid=opaque(header["kid"],96)
            require(isinstance(claims,dict) and claims.get("aud")==self.audience
                    and claims.get("purpose")==purpose)
            issuer=opaque(claims.get("iss"));opaque(claims.get("sub"));opaque(claims.get("jti"))
            iat,nbf,exp=(claims[k] for k in ("iat","nbf","exp"))
            for v in (iat,nbf,exp):utc(v)
            n=instant(at)
            require(iat<=nbf<=n<exp and 0<exp-iat<=self.max_lifetime)
            key=self.keys.select(kid=kid,purpose=purpose,issuer=issuer,at=at,issued_at=iat,expires_at=exp)
            key.verify(b64(s),(h+"."+p).encode("ascii"),padding.PKCS1v15(),hashes.SHA256())
            return claims
        except Denied:raise
        except Exception as exc:raise Denied("signature or token invalid") from exc

class SignedStatus:
    """Consume independently signed, request-bound current status evidence.

    The remote endpoint/credential and status signing key must be approved by
    the authority. This does not manufacture a canonical deployed status API.
    """
    def __init__(self, claims, transport):
        self.claims,self.transport=claims,transport
    def current(self, *, issuer, kind, reference, at):
        challenge=secrets.token_urlsafe(32)
        request={"issuer":opaque(issuer),"kind":opaque(kind),"reference":opaque(reference),
                 "challenge":challenge,"audience":"doobr-api"}
        response=self.transport(request)
        require(isinstance(response,dict) and set(response)=={"signed_status"})
        proof=self.claims.verify(response["signed_status"],"status:"+kind,at)
        require(all(proof.get(k)==v for k,v in request.items()) and proof.get("active") is True
                and proof.get("revoked") is False and instant(at)-proof["iat"]<=30
                and proof["exp"]-proof["iat"]<=60,"authority status unavailable or withdrawn")
        return True

class CanonicalIdentity:
    def __init__(self, claims, status, tenant_id):
        self.claims,self.status,self.tenant_id=claims,status,uid(tenant_id)
    def verified_claims(self, token, at):
        c=self.claims.verify(token,"identity",at)
        require(c.get("tenant_id")==self.tenant_id,"cross-tenant identity")
        uid(c.get("actor_id"))
        return c
    def verify(self, signed_token, now):
        try:
            c=self.verified_claims(signed_token,now)
            from .session_lifecycle import device_claims
            device,key,_=device_claims(c)
            return VerifiedPrincipal(c["iss"],c["sub"],"doobr-api",c["jti"],utc(c["exp"]),
                                     self.tenant_id,c["actor_id"],device,key)
        except Denied:raise
        except Exception as exc:raise Denied("identity binding invalid") from exc
    def is_revoked(self, issuer, token_id):
        # Unknown or unavailable status raises Denied; authorize never falls back.
        require(issuer==self.claims.keys.issuers.get("identity"))
        self.status.current(issuer=issuer,kind="identity",reference=token_id,at=datetime.now(timezone.utc))
        return False

class CanonicalWallet:
    def __init__(self, claims, status):
        self.claims,self.status=claims,status
    def verify_consent(self, *, signed_consent, at):
        c=self.claims.verify(signed_consent,"wallet-consent",at)
        require(c.get("revoked") is False)
        return WalletConsent(c["iss"],uid(c["tenant_id"]),uid(c["actor_id"]),
            opaque(c["session_token_id"]),opaque(c["jti"]),"doobr-api",
            opaque(c["action"]),opaque(c["resource"]),opaque(c["nonce"]),
            utc(c["iat"]),utc(c["exp"]),False)
    def is_revoked(self, *, issuer, consent_id, at):
        require(issuer==self.claims.keys.issuers.get("wallet-consent"))
        self.status.current(issuer=issuer,kind="wallet-consent",reference=consent_id,at=at)
        return False
