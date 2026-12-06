"""Operational custody boundary; no Python secret arithmetic or software fallback.

A separately reviewed custody service must implement atomic durable state,
monotonic rollback protection and proof generation internally. This adapter
does not implement those guarantees and cannot authorize production by itself.
"""
from typing import Protocol
from dataclasses import dataclass

@dataclass(frozen=True)
class ShareIdentity:
    context: bytes
    transcript: bytes
    member: int
    epoch: int

    def __post_init__(self):
        if (len(self.context) != 32 or len(self.transcript) != 32
                or not 1 <= self.member <= 16 or not 0 < self.epoch < 2**64):
            raise ValueError("invalid share identity")

class CustodyBackend(Protocol):
    def import_encrypted_contributions(self, identity: ShareIdentity,
                                       envelopes: tuple[bytes, ...],
                                       certificate: bytes) -> bytes:
        """Verify transcript and contributions internally; return opaque handle."""
        ...
    def recover(self, identity: ShareIdentity) -> bytes:
        """Recover only exact current epoch; reject rollback and missing state."""
        ...
    def prove(self, identity: ShareIdentity, handle: bytes,
              request: bytes) -> bytes:
        """Authorize request and prove inside custody boundary."""
        ...
    def retire(self, identity: ShareIdentity) -> None:
        """Irreversibly retire the epoch and its handles."""
        ...

def validate_handle(handle):
    if not isinstance(handle, bytes) or not 16 <= len(handle) <= 256:
        raise ValueError("invalid opaque custody handle")
    return handle
