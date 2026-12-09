"""Collect authorized public shares for a pinned threshold verifier."""

from dataclasses import dataclass
from http.client import HTTPException, HTTPSConnection
from itertools import combinations
import json
import logging
import ssl

from eth_abi import encode
from eth_hash.auto import keccak

from chain_authorization420 import FulfillmentRejection
from provider420 import entropy, reconstruct
from transport420 import canonical, hash_bytes

LOG = logging.getLogger("random420-collector")


@dataclass(frozen=True)
class ProviderEndpoint:
    host: str
    port: int
    certificate_hash: bytes


def fetch_share(endpoint, tls, member, request):
    """Validate the server before disclosing the request to it."""
    if (tls.minimum_version < ssl.TLSVersion.TLSv1_3 or not tls.check_hostname
            or tls.verify_mode != ssl.CERT_REQUIRED or len(endpoint.certificate_hash) != 32):
        raise ValueError("collector TLS policy")
    payload = canonical({
        "requestId": request.request_id.hex(), "domain": request.domain.hex(), "purpose": request.purpose.hex(),
    })
    connection = HTTPSConnection(endpoint.host, endpoint.port, context=tls, timeout=5)
    try:
        connection.connect()
        if hash_bytes(connection.sock.getpeercert(binary_form=True)) != endpoint.certificate_hash:
            raise ssl.SSLCertVerificationError("provider identity mismatch")
        connection.request("POST", "/v1/proof", payload, {"Content-Type": "application/json"})
        response = connection.getresponse()
        if response.status != 200:
            raise OSError(f"provider returned HTTP {response.status}")
        body = response.read(1025)
        if len(body) > 1024:
            raise ValueError("provider response exceeds limit")
        message = json.loads(body)
        if not isinstance(message, dict) or set(message) != {"proof"}:
            raise ValueError("provider response format")
        proof = bytes.fromhex(message["proof"])
        if len(proof) != 160 or int.from_bytes(proof[:32], "big") != member:
            raise ValueError("invalid provider proof identity")
        return proof
    finally:
        connection.close()


def collect(request, chain_id, verifier, providers, threshold, tls, rpc, verifier_code_hash):
    """Return one EVM-verified output/proof pair without signing a transaction."""
    count = len(providers)
    if (count, threshold) != (3, 2) or set(providers) != {1, 2, 3}:
        raise ValueError("collector roster")
    if len(set(providers.values())) != count or len({v.certificate_hash for v in providers.values()}) != count:
        raise ValueError("duplicate provider endpoint or certificate")
    if int(rpc("eth_chainId", []), 16) != chain_id:
        raise PermissionError("collector chain mismatch")
    block = rpc("eth_getBlockByNumber", ["latest", False])
    snapshot = {"blockHash": block["hash"], "requireCanonical": True}
    code = rpc("eth_getCode", [verifier, snapshot])
    if not isinstance(code, str) or not code.startswith("0x") or keccak(bytes.fromhex(code[2:])) != verifier_code_hash:
        raise PermissionError("collector verifier identity mismatch")

    proofs = []
    for member, endpoint in sorted(providers.items()):
        try:
            proofs.append(fetch_share(endpoint, tls, member, request))
        except ssl.SSLError:
            LOG.warning("random420_alarm provider_tls_rejected member=%d", member)
            continue
        except (TypeError, ValueError):
            LOG.warning("random420_alarm invalid_proof_encoding member=%d", member)
            continue
        except (OSError, HTTPException):
            LOG.warning("random420_alarm provider_unavailable member=%d", member)
            continue
        if len(proofs) < threshold:
            continue
        # Every new candidate includes the latest share. An invalid or unavailable
        # member does not obstruct another valid threshold subset.
        for earlier in combinations(proofs[:-1], threshold - 1):
            subset = [*earlier, proofs[-1]]
            try:
                gamma = reconstruct(subset, count, threshold)
                output = entropy(chain_id, verifier, request.request_id, request.domain, request.purpose, gamma)
            except ValueError:
                LOG.warning("random420_alarm invalid_proof_point")
                continue
            proof = b"".join(subset)
            selector = keccak(b"verifyRandomness(bytes32,bytes32,bytes32,bytes32,bytes)")[:4]
            arguments = encode(["bytes32"] * 4 + ["bytes"], [
                request.request_id, request.domain, request.purpose, output, proof,
            ])
            result = rpc("eth_call", [{"to": verifier, "data": "0x" + (selector + arguments).hex()}, snapshot])
            if result == "0x" + "00" * 31 + "01":
                return output, proof
            LOG.warning("random420_alarm proof_verification_rejected")
    raise PermissionError("no verified threshold subset available")



def prepare_fulfillment(request, output, proof, router, operator, rpc):
    """Simulate the exact operator call at a canonical block before signing."""
    selector = keccak(b"fulfillRandomness(bytes32,bytes32,bytes)")[:4]
    arguments = encode(["bytes32", "bytes32", "bytes"], [request.request_id, output, proof])
    transaction = {"from": operator, "to": router, "data": "0x" + (selector + arguments).hex()}
    head = rpc("eth_getBlockByNumber", ["latest", False])
    snapshot = {"blockHash": head["hash"], "requireCanonical": True}
    try:
        if rpc("eth_call", [transaction, snapshot]) != "0x":
            raise RuntimeError("unexpected fulfillment simulation reply")
    except FulfillmentRejection as rejection:
        LOG.warning("random420_alarm %s", rejection)
        raise
    except RuntimeError:
        LOG.warning("random420_alarm fulfillment_simulation_failed")
        raise
    return transaction
