"""DOOBR R02.1 envelope encryption. Keys must come from an authorized external KMS."""
from __future__ import annotations
import os
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

VERSION = b"DBR1"
def encrypt_field(*, key: bytes, tenant_id: str, order_id: str, purpose: str, plaintext: bytes) -> bytes:
    """Persist VERSION | fresh 96-bit nonce | ciphertext + 128-bit GCM tag."""
    if not isinstance(key, bytes) or len(key) != 32:
        raise ValueError("requires externally provisioned 256-bit key")
    if not tenant_id or not order_id or purpose not in {"address", "recipient", "location", "custody"}:
        raise ValueError("invalid encryption scope")
    if not plaintext:
        raise ValueError("empty sensitive payload not supported")
    nonce = os.urandom(12)
    aad = (tenant_id + "\x00" + order_id + "\x00" + purpose).encode()
    return VERSION + nonce + AESGCM(key).encrypt(nonce, plaintext, aad)

def decrypt_field(*, key: bytes, tenant_id: str, order_id: str, purpose: str, payload: bytes) -> bytes:
    if not isinstance(key, bytes) or len(key) != 32:
        raise ValueError("requires externally provisioned 256-bit key")
    if not isinstance(payload, bytes) or len(payload) < 33 or payload[:4] != VERSION:
        raise ValueError("invalid ciphertext envelope")
    if not tenant_id or not order_id or purpose not in {"address", "recipient", "location", "custody"}:
        raise ValueError("invalid decryption scope")
    nonce = payload[4:16]
    aad = (tenant_id + "\x00" + order_id + "\x00" + purpose).encode()
    return AESGCM(key).decrypt(nonce, payload[16:], aad)

# DBR2 binds the exact logical record and the externally resolved key version.
# DBR1 is read-compatible only for migration; never silently retry the wrong AAD.
import json
import re
from uuid import UUID
VERSION2 = b"DBR2"
PURPOSES = frozenset({"address","recipient","location","custody","return"})
def scope(tenant_id,order_id,purpose,record_ref):
    if purpose not in PURPOSES:
        raise ValueError("invalid private purpose")
    if str(UUID(tenant_id))!=tenant_id or str(UUID(order_id))!=order_id:
        raise ValueError("canonical private resource required")
    if not isinstance(record_ref,str) or not re.fullmatch(r"(?:[0-9a-f-]{36}|[1-9][0-9]{0,18})",record_ref):
        raise ValueError("invalid private record")
    return {"tenant_id":tenant_id,"order_id":order_id,"purpose":purpose,"record_ref":record_ref}
def key_version(v):
    if not isinstance(v,str) or not re.fullmatch(r"[A-Za-z0-9_.-]{1,128}",v):
        raise ValueError("invalid key version")
    return v
def aad2(binding,version):
    return json.dumps({"schema":"doobr-private/v2","scope":binding,"key_version":key_version(version)},
                      sort_keys=True,separators=(",",":"),ensure_ascii=True).encode("ascii")
def encrypt_record(*,key,version,tenant_id,order_id,purpose,record_ref,plaintext):
    if not isinstance(key,bytes) or len(key)!=32 or not isinstance(plaintext,bytes) or not 1<=len(plaintext)<=1048576:
        raise ValueError("invalid private encryption input")
    nonce=os.urandom(12)
    return VERSION2+nonce+AESGCM(key).encrypt(nonce,plaintext,aad2(scope(tenant_id,order_id,purpose,record_ref),version))
def decrypt_record(*,key,version,tenant_id,order_id,purpose,record_ref,payload):
    if not isinstance(key,bytes) or len(key)!=32 or not isinstance(payload,bytes) or not 33<=len(payload)<=1048608:
        raise ValueError("invalid private envelope")
    binding=scope(tenant_id,order_id,purpose,record_ref)
    key_version(version)
    if payload[:4]==VERSION2:
        return AESGCM(key).decrypt(payload[4:16],payload[16:],aad2(binding,version))
    if payload[:4]==VERSION:
        return decrypt_field(key=key,tenant_id=tenant_id,order_id=order_id,
                             purpose="custody" if purpose=="return" else purpose,payload=payload)
    raise ValueError("unknown encryption envelope")
