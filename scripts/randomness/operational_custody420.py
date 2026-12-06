"""Provider-local custody for encrypted, certified DKG contributions."""
import hashlib
import hmac
import json
from dataclasses import dataclass

from eth_abi import encode
from eth_hash.auto import keccak

from custody420 import ShareIdentity, validate_handle
from transport420 import canonical, certify, open_contribution, raw, seal_contribution


@dataclass(frozen=True)
class ThresholdVerifier:
    chain_id: int
    address: str
    configuration: bytes


def _word(value):
    return isinstance(value, bytes) and len(value) == 32 and value != bytes(32)


@dataclass(frozen=True)
class ProofRequest:
    request_id: bytes
    domain: bytes
    purpose: bytes

    def __post_init__(self):
        if not all(map(_word, (self.request_id, self.domain, self.purpose))):
            raise ValueError("invalid proof request")


def _wipe(buffer):
    buffer[:] = bytes(len(buffer))


def _canonical_json(encoded):
    decoded = json.loads(encoded)
    if canonical(decoded) != encoded:
        raise ValueError("noncanonical custody encoding")
    return decoded


class OperationalCustody:
    def __init__(self, store, native, roster, member, threshold, signer, exchange,
                 handle_key, verifier):
        n = len(roster)
        if not 2 <= threshold <= n <= 16 or set(roster) != set(range(1, n+1)) or member not in roster:
            raise ValueError("custody roster")
        if raw(signer.public_key()) != raw(roster[member][0]) or raw(exchange.public_key()) != raw(roster[member][1]):
            raise ValueError("custody identity")
        if not _word(handle_key) or (verifier is not None and not isinstance(verifier, ThresholdVerifier)):
            raise ValueError("custody configuration")
        self.store, self._native, self._roster = store, native, dict(roster)
        self._member, self._threshold = member, threshold
        self._signer, self._exchange = signer, exchange
        self._handle_key, self.verifier = handle_key, verifier
        self._exchange_keys = sorted(raw(member_keys[1]).hex() for member_keys in self._roster.values())

    def _marker(self, identity):
        if not isinstance(identity, ShareIdentity) or identity.member != self._member or identity.epoch >= 2**62:
            raise ValueError("custody share identity")
        return 2 * identity.epoch

    def _handle(self, identity):
        message = canonical(["420-custody-handle-v1", self.store.namespace.hex(),
                             identity.context.hex(), identity.transcript.hex(),
                             identity.member, identity.epoch])
        return hmac.digest(self._handle_key, message, hashlib.sha256)

    def dealer(self, context):
        if not _word(context):
            raise ValueError("DKG context")
        commitments, shares = self._native.dealer(len(self._roster), self._threshold)
        try:
            envelopes = {}
            for recipient, share in shares.items():
                envelope = seal_contribution(context, self._member, recipient, commitments,
                                             share, self._signer, self._exchange, self._roster)
                envelopes[recipient] = canonical([value.hex() for value in envelope])
            return commitments, envelopes
        finally:
            for share in shares.values():
                _wipe(share)

    def _finalize(self, context, commitments, envelopes):
        if set(commitments) != set(self._roster) or len(envelopes) != len(self._roster):
            raise ValueError("incomplete DKG transcript")
        buffers, received = [], {}
        try:
            for sender, encoded in zip(sorted(self._roster), envelopes, strict=True):
                if len(encoded) != 258:
                    raise ValueError("contribution size")
                body = _canonical_json(encoded)
                if not isinstance(body, list) or len(body) != 3:
                    raise ValueError("contribution encoding")
                envelope = tuple(bytes.fromhex(value) for value in body)
                buffer = open_contribution(context, sender, self._member, commitments[sender],
                                           envelope, self._exchange, self._roster)
                buffers.append(buffer)
                received[sender] = memoryview(buffer)[:32]
            return self._native.finalize(len(self._roster), self._threshold, self._member,
                                         commitments, received)
        finally:
            for buffer in buffers:
                _wipe(buffer)

    def validate_contributions(self, context, commitments, envelopes):
        share, public = self._finalize(context, commitments, envelopes)
        try:
            return public
        finally:
            _wipe(share)

    def _certificate(self, identity, certificate):
        if len(certificate) > 96 * 1024:
            raise ValueError("certificate size")
        body = _canonical_json(certificate)
        if not isinstance(body, dict) or set(body) != {"commitments", "signatures"}:
            raise ValueError("certificate encoding")
        members = {str(i) for i in self._roster}
        if set(body["commitments"]) != members or set(body["signatures"]) != members:
            raise ValueError("certificate roster")
        commitments = {int(i): points for i, points in body["commitments"].items()}
        signatures = {int(i): bytes.fromhex(sig) for i, sig in body["signatures"].items()}
        if certify(identity.context, commitments, self._roster, signatures) != identity.transcript:
            raise ValueError("certificate transcript")
        return commitments

    def import_encrypted_contributions(self, identity, envelopes, certificate):
        epoch = self._marker(identity)
        commitments = self._certificate(identity, certificate)
        public = self.validate_contributions(identity.context, commitments, envelopes)
        current = self.store.recover()
        previous = _canonical_json(current[1]) if current is not None else {}
        used = set(previous.get("usedExchangeKeys", ()))
        if current is None or epoch > current[0]:
            if used.intersection(self._exchange_keys):
                raise PermissionError("DKG exchange keys must rotate between epochs")
            used.update(self._exchange_keys)
        record = canonical({"context": identity.context.hex(), "transcript": identity.transcript.hex(),
                            "member": self._member, "certificate": certificate.hex(),
                            "envelopes": [item.hex() for item in envelopes], "public": public,
                            "usedExchangeKeys": sorted(used)})
        if current != (epoch, record):
            if current is not None and epoch <= current[0]:
                raise PermissionError("custody epoch already retired or superseded")
            self.store.persist(epoch, record, expected=current)
        return self._handle(identity)

    def _recover(self, identity):
        marker = self._marker(identity)
        current = self.store.recover()
        if current is None or current[0] != marker:
            raise PermissionError("custody epoch unavailable")
        body = _canonical_json(current[1])
        if (body["context"], body["transcript"], body["member"]) != (
            identity.context.hex(), identity.transcript.hex(), self._member
        ):
            raise PermissionError("custody identity mismatch")
        return body

    def recover(self, identity):
        self._recover(identity)
        return self._handle(identity)

    def public_parameters(self, identity):
        return self._recover(identity)["public"]

    def prove(self, identity, handle, request):
        if not hmac.compare_digest(validate_handle(handle), self._handle(identity)):
            raise PermissionError("custody handle denied")
        if not isinstance(request, ProofRequest):
            raise ValueError("custody proof request")
        if self.verifier is None:
            raise PermissionError("custody verifier unavailable")
        body = self._recover(identity)
        configuration = keccak(encode(["uint256", "(uint256,uint256)[]"],
                                      [len(self._roster), body["public"]]))
        if configuration != self.verifier.configuration:
            raise PermissionError("custody committee does not match approved verifier")
        scope = keccak(encode(
            ["uint256", "address", "bytes32", "bytes32", "bytes32", "bytes32"],
            [self.verifier.chain_id, self.verifier.address, configuration, identity.transcript,
             request.domain, request.purpose],
        ))

        def produce():
            commitments = self._certificate(identity, bytes.fromhex(body["certificate"]))
            envelopes = tuple(bytes.fromhex(item) for item in body["envelopes"])
            share, public = self._finalize(identity.context, commitments, envelopes)
            try:
                return self._native.prove(self.verifier.chain_id, self.verifier.address, public[0],
                                          request.request_id, request.domain, request.purpose,
                                          share, self._member, configuration)
            finally:
                _wipe(share)

        proof = self.store.get_or_seal_proof(self._marker(identity), request.request_id, scope, produce)
        # Reject a result if another process retired or superseded the epoch.
        self._recover(identity)
        return proof

    def retire(self, identity):
        marker = self._marker(identity)
        current = self.store.recover()
        if current and current[0] == marker + 1:
            if _canonical_json(current[1])["retired"] != identity.transcript.hex():
                raise PermissionError("custody identity mismatch")
            return
        body = self._recover(identity)
        tombstone = canonical({"retired": identity.transcript.hex(),
                               "usedExchangeKeys": body["usedExchangeKeys"]})
        self.store.persist(marker + 1, tombstone, expected=current)
