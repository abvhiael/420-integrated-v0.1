"""Independent trust-boundary adapters for BnB.

No keys are minted in this service. External trusted gateways supply signed
JWTs only after a separately approved issuer/claim/recovery process.
"""
import os
from token_timestamps import decode_signed, validate_timestamps
from fastapi import HTTPException

def verify_authority(token, prefix, purpose, subject=None):
    issuer=os.getenv(prefix+"_ISSUER")
    audience=os.getenv(prefix+"_AUDIENCE")
    key=os.getenv(prefix+"_PUBLIC_KEY_PEM")
    if not issuer or not audience or not key:
        raise HTTPException(503,"AUTHORITY_UNAVAILABLE")
    from issuer_keyset import resolve, verify_window
    key, selection = resolve(token, prefix, purpose, key)
    claims=decode_signed(token,key,issuer=issuer,audience=audience,
        required=["iss","aud","sub","iat","nbf","exp","jti","purpose"],error="INVALID_AUTHORITY_PROOF")
    validate_timestamps(claims,max_lifetime=300,invalid="INVALID_AUTHORITY_TIME",
        ordering="AUTHORITY_PROOF_TOO_OLD",expired="INVALID_AUTHORITY_PROOF")
    if claims.get("purpose") != purpose or not isinstance(claims.get("jti"),str):
        raise HTTPException(401,"INVALID_AUTHORITY_PURPOSE")
    if subject is not None and claims.get("sub")!=subject:
        raise HTTPException(403,"SUBJECT_MISMATCH")
    if (not isinstance(claims.get("sub"),str) or not 1<=len(claims["sub"])<=256
        or not 8<=len(claims["jti"])<=256
        or any(ord(c)<33 or ord(c)>126 for c in claims["jti"])):
        raise HTTPException(401,"INVALID_AUTHORITY_SUBJECT")
    verify_window(claims, selection)
    from protocol_binding import verify_claim
    verify_claim(claims, prefix)
    return claims
