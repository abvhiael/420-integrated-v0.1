"""Typed routing references: canonical random UUID references, not free text."""
from uuid import UUID
from .auth import Denied
def opaque_reference(value):
    try:
        parsed=UUID(value)
        if str(parsed)!=value or parsed.version!=4 or parsed.int==0:
            raise ValueError("noncanonical opaque reference")
        return value
    except (ValueError,TypeError,AttributeError):
        raise Denied("invalid opaque reference") from None
