"""Shared signed JWT decoding and strict NumericDate validation (BNB-R5)."""
import math
import time
from datetime import datetime, timezone
import jwt
from fastapi import HTTPException

CLOCK_SKEW = 5
# Bound NumericDates before arithmetic and datetime conversion. Python's UTC
# datetime and downstream PostgreSQL adapters must represent the same instant.
MIN_TIMESTAMP = 0
MAX_TIMESTAMP = 253402300799

def decode_signed(token, key, *, issuer, audience, required, error):
    # Only timestamp checks are delegated to validate_timestamps. Signature,
    # algorithm, issuer, audience and required claim checks remain mandatory.
    # PyJWT's int conversion can throw TypeError/OverflowError for malformed
    # NumericDates, or truncate fractions. Never run that conversion.
    try:
        return jwt.decode(token, key, algorithms=["RS256"], issuer=issuer,
            audience=audience, options={"require": required, "verify_exp": False,
            "verify_iat": False, "verify_nbf": False})
    except (jwt.PyJWTError, ValueError, TypeError, OverflowError, RecursionError):
        raise HTTPException(401, error) from None

def validate_timestamps(claims, *, max_lifetime, invalid, ordering, expired, now=None):
    values = tuple(claims.get(k) for k in ("iat", "nbf", "exp"))
    # Check range before isfinite: huge Python integers can overflow float
    # conversion. Exact type checks also exclude booleans and numeric strings.
    if any(type(v) not in (int, float) or not MIN_TIMESTAMP <= v <= MAX_TIMESTAMP
           or not math.isfinite(v) for v in values):
        raise HTTPException(401, invalid)
    iat, nbf, exp = values
    # Preserve the public expired/not-yet-valid error before lifetime checks,
    # as in the prior PyJWT validation path. All checks remain mandatory.
    now = time.time() if now is None else now
    if iat > now+CLOCK_SKEW or nbf > now+CLOCK_SKEW or exp <= now-CLOCK_SKEW:
        raise HTTPException(401, expired)
    if exp <= iat or nbf < iat-CLOCK_SKEW or nbf >= exp or exp-iat > max_lifetime:
        raise HTTPException(401, ordering)
    # Confirm representability, including on platforms with restricted time_t.
    try:
        return datetime.fromtimestamp(exp, tz=timezone.utc)
    except (ValueError, OverflowError, OSError):
        raise HTTPException(401, invalid) from None
