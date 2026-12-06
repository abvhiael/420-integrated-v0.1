"""Explicit request boundary for a separately installed custody backend.

The trusted configuration must be provisioned outside request input.
No reference provider fallback or automatic release authorization.
"""
from dataclasses import dataclass
from dual_approval420 import verify_dual
from custody420 import validate_handle

@dataclass(frozen=True)
class TrustedRoute:
    registry: str
    epoch: int
    binding: bytes
    expected: dict
    reviewers: dict

class AuthorizedCustody:
    def __init__(self, backend, route, chain_state, clock):
        self.backend, self.route = backend, route
        self.chain_state, self.clock = chain_state, clock

    def prove(self, identity, handle, request, statement, ed_signatures, evm_signatures):
        route = self.route
        evidence, _ = verify_dual(statement, ed_signatures, evm_signatures,
                                  route.reviewers, self.clock(), route.expected,
                                  route.registry, route.epoch, route.binding)
        # The authenticated chain adapter must verify the exact active binding,
        # reviewer epoch, evidence and request authorization. Missing state denies.
        if self.chain_state(route, evidence, identity, request) is not True:
            raise PermissionError("route or request not authorized")
        proof = self.backend.prove(identity, validate_handle(handle), request)
        if self.clock() >= statement["validUntil"] or self.chain_state(route, evidence, identity, request) is not True:
            raise PermissionError("route or request no longer authorized")
        return proof
