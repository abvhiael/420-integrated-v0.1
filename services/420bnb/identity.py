"""BNB-2.1 external signed identity token verifier.

420Identity remains issuer authority. This adapter never creates identity or Verify
attestations and cannot turn an asserted role into a verified host credential.
"""
import os
from token_timestamps import decode_signed, validate_timestamps
from fastapi import HTTPException

def verify_external_token(token: str) -> dict:
    issuer=os.environ.get("BNB_IDENTITY_ISSUER")
    audience=os.environ.get("BNB_IDENTITY_AUDIENCE")
    public_key=os.environ.get("BNB_IDENTITY_PUBLIC_KEY_PEM")
    if not all((issuer,audience,public_key)):
        raise HTTPException(503,"IDENTITY_PROVIDER_UNAVAILABLE")
    from issuer_keyset import resolve, verify_window
    public_key, selection = resolve(token, "BNB_IDENTITY", "identity", public_key)
    claims=decode_signed(token,public_key,issuer=issuer,audience=audience,
        required=["sub","iss","aud","exp","nbf","iat","jti"],error="INVALID_IDENTITY_PROOF")
    expires_at=validate_timestamps(claims,max_lifetime=3600,
        invalid="INVALID_IDENTITY_PROOF",ordering="INVALID_IDENTITY_PROOF",expired="INVALID_IDENTITY_PROOF")
    if not isinstance(claims.get("sub"),str) or not claims["sub"] or len(claims["sub"])>256:
        raise HTTPException(401,"INVALID_IDENTITY_PROOF")
    if (not isinstance(claims.get("jti"),str)
        or not (1 <= len(claims["jti"]) <= 256)
        or any(ord(c)<33 or ord(c)>126 for c in claims["jti"])):
        raise HTTPException(401,"INVALID_IDENTITY_PROOF")
    verify_window(claims, selection)
    from protocol_binding import verify_claim
    verify_claim(claims, "BNB_IDENTITY")
    # Caller-controlled 'host', 'verified', or 'admin' claims are NOT authoritative.
    return {"subject":claims["sub"],"issuer":issuer,"issuer_session_id":claims["jti"],"expires_at":expires_at}
