"""Authenticated encrypted DKG envelopes and unanimous transcript certificates.
Reference protocol: abort on equivocation, missing messages or invalid signatures.
Never use qualification keys for operational custody.
"""
import json
import os
from cryptography.hazmat.primitives.asymmetric import ed25519, x25519
from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from cryptography.hazmat.primitives.kdf.hkdf import HKDF
from cryptography.hazmat.primitives import hashes, serialization

# The order is only used by the reference integer adapters below.
Q = 21888242871839275222246405745257275088548364400416034343698204186575808495617

def canonical(v):
    return json.dumps(v, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()

def raw(key):
    return key.public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw)

def hash_bytes(v):
    h = hashes.Hash(hashes.SHA256())
    h.update(v)
    return h.finalize()

def context(session, roster, threshold):
    if not isinstance(session, bytes) or len(session) != 32:
        raise ValueError("session")
    n = len(roster)
    if not 2 <= threshold <= n <= 16 or set(roster) != set(range(1,n+1)):
        raise ValueError("roster")
    for k in (0,1):
        if len({raw(v[k]) for v in roster.values()}) != n:
            raise ValueError("duplicate identity")
    return hash_bytes(canonical(["420-dkg-v1",session.hex(),threshold,
        [[i,raw(roster[i][0]).hex(),raw(roster[i][1]).hex()] for i in sorted(roster)]]))

def header(ctx, sender, recipient, commitments):
    return canonical(["420-share-v1",ctx.hex(),sender,recipient,commitments])

def key_for(private, peer, ctx, aad):
    return HKDF(algorithm=hashes.SHA256(),length=32,salt=ctx,
                info=b"420-share-v1"+hash_bytes(aad)).derive(private.exchange(peer))

def seal(ctx, sender, recipient, commitments, share, signer, exchange, roster):
    if not 0 <= share < Q:
        raise ValueError("envelope")
    return seal_contribution(ctx, sender, recipient, commitments,
                             share.to_bytes(32, "big"), signer, exchange, roster)

def seal_contribution(ctx, sender, recipient, commitments, share, signer, exchange, roster):
    if sender not in roster or recipient not in roster or len(share) != 32:
        raise ValueError("envelope")
    if raw(signer.public_key()) != raw(roster[sender][0]) or raw(exchange.public_key()) != raw(roster[sender][1]):
        raise ValueError("sender identity")
    aad=header(ctx,sender,recipient,commitments)
    nonce=os.urandom(12)
    ciphertext=AESGCM(key_for(exchange,roster[recipient][1],ctx,aad)).encrypt(nonce,share,aad)
    return nonce,ciphertext,signer.sign(aad+nonce+ciphertext)

def open_share(ctx,sender,recipient,commitments,envelope,exchange,roster):
    buffer = open_contribution(ctx, sender, recipient, commitments, envelope, exchange, roster)
    try:
        s = int.from_bytes(memoryview(buffer)[:32], "big")
    finally:
        buffer[:] = bytes(len(buffer))
    if s>=Q:
        raise ValueError("share range")
    return s

def open_contribution(ctx, sender, recipient, commitments, envelope, exchange, roster):
    if raw(exchange.public_key()) != raw(roster[recipient][1]):
        raise ValueError("recipient identity")
    nonce,ciphertext,signature=envelope
    if len(nonce)!=12 or len(ciphertext)!=48 or len(signature)!=64:
        raise ValueError("envelope size")
    aad=header(ctx,sender,recipient,commitments)
    roster[sender][0].verify(signature,aad+nonce+ciphertext)
    key = key_for(exchange, roster[sender][1], ctx, aad)
    decryptor = Cipher(algorithms.AES(key), modes.GCM(nonce, ciphertext[32:])).decryptor()
    decryptor.authenticate_additional_data(aad)
    # OpenSSL's update_into requires space for one partial cipher block.
    buffer = bytearray(47)
    try:
        if decryptor.update_into(ciphertext[:32], buffer) != 32 or decryptor.finalize():
            raise ValueError("unexpected contribution length")
        return buffer
    except BaseException:
        buffer[:] = bytes(len(buffer))
        raise

def transcript(ctx,commitments,roster):
    if set(commitments)!=set(roster):
        raise ValueError("missing dealer")
    return hash_bytes(canonical(["420-transcript-v1",ctx.hex(),[[i,commitments[i]] for i in sorted(roster)]]))

def certify(ctx,commitments,roster,signatures):
    if set(signatures)!=set(roster):
        raise ValueError("missing signature")
    t=transcript(ctx,commitments,roster)
    for i in sorted(roster):
        roster[i][0].verify(signatures[i],b"420-transcript-v1"+t)
    return t
