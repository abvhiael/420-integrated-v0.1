"""Read-only authorization against the configured canonical randomness router."""
import json
import time
from urllib.parse import urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener

from eth_abi import decode, encode
from eth_hash.auto import keccak

from operational_custody420 import ProofRequest

_METHOD = keccak(b"420.RANDOM.METHOD.NATIVE_THRESHOLD_VRF.V1")
_REQUEST_TYPES = (
    "address", "bytes32", "uint32", "bytes32", "bytes32", "bytes32", "bytes32",
    "uint32", "uint32", "address", "address", "address", "address", "bytes32",
    "bytes32", "uint64", "uint64", "uint64", "uint8", "uint8", "uint8",
)


def _hex(value):
    return "0x" + value.hex()


def _bytes(value, length=None):
    if not isinstance(value, str) or not value.startswith("0x"):
        raise ValueError("invalid RPC hex value")
    data = bytes.fromhex(value[2:])
    if _hex(data) != value.lower() or (length is not None and len(data) != length):
        raise ValueError("noncanonical RPC hex value")
    return data


class _NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class FulfillmentRejection(RuntimeError):
    """Allowlisted EVM rejection from fulfillment simulation."""


class AuthenticatedRPC:
    def __init__(self, url, token):
        parsed = urlsplit(url)
        if parsed.scheme != "https" or not parsed.hostname or parsed.username or parsed.password or parsed.fragment:
            raise ValueError("authenticated RPC requires a configured HTTPS endpoint")
        if not token or any(not 33 <= ord(char) <= 126 for char in token):
            raise ValueError("invalid RPC credential")
        self._url, self._token = url, token
        self._opener = build_opener(_NoRedirect())

    def __call__(self, method, params):
        body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).encode()
        request = Request(self._url, body, {"Content-Type": "application/json",
                                          "Authorization": "Bearer " + self._token})
        try:
            with self._opener.open(request, timeout=5) as response:
                payload = response.read(2 * 1024 * 1024 + 1)
            if len(payload) > 2 * 1024 * 1024:
                raise ValueError("RPC body limit")
            result = json.loads(payload)
            if result.get("jsonrpc") != "2.0" or result.get("id") != 1:
                raise ValueError("invalid RPC reply")
            if "error" in result:
                error = result["error"]
                if (method == "eth_call" and params[0].get("data", "").startswith("0x60fe2236")
                        and isinstance(error, dict)):
                    for selector, signal in (("0x09bde339", "invalid_fulfillment_proof"),
                                             ("0x4d739bfe", "unauthorized_fulfillment")):
                        if error.get("data") == selector:
                            raise FulfillmentRejection(signal)
                raise ValueError("invalid RPC reply")
            return result["result"]
        except FulfillmentRejection:
            raise
        except Exception:
            # Exceptions from urllib can contain endpoint URLs.
            raise RuntimeError("authenticated chain RPC failed") from None


class ChainAuthorization:
    def __init__(self, rpc, router, route_id, revision, operator, verifier, router_code_hash,
                 registry_code_hash, *, clock=time.time, max_block_age=120):
        self._rpc = rpc
        self._router, self._operator = router.lower(), operator.lower()
        _bytes(self._router, 20)
        _bytes(self._operator, 20)
        self._route_id, self._revision, self._verifier = route_id, revision, verifier
        self._router_code_hash, self._registry_code_hash = router_code_hash, registry_code_hash
        self._clock, self._max_block_age = clock, max_block_age

    def __call__(self, route, evidence, identity, request):
        if not isinstance(request, ProofRequest):
            return False
        verifier = self._verifier.address.lower()
        if route.expected["chainId"] != self._verifier.chain_id:
            return False
        if int(self._rpc("eth_chainId", []), 16) != self._verifier.chain_id:
            return False
        head = self._rpc("eth_getBlockByNumber", ["latest", False])
        timestamp = int(head["timestamp"], 16)
        if not -15 <= self._clock() - timestamp <= self._max_block_age:
            return False
        block = {"blockHash": _hex(_bytes(head["hash"], 32)), "requireCanonical": True}

        def code_hash(address):
            code = _bytes(self._rpc("eth_getCode", [address, block]))
            return keccak(code) if code else None

        def call(address, signature, outputs, inputs=(), args=()):
            data = keccak(signature.encode())[:4] + encode(inputs, args)
            value = self._rpc("eth_call", [{"to": address, "data": _hex(data)}, block])
            return decode(outputs, _bytes(value, 32 * len(outputs)))

        def get(address, signature, output, inputs=(), args=()):
            return call(address, signature, [output], inputs, args)[0]

        registry = route.registry.lower()
        verifier_hash = bytes.fromhex(route.expected["verifierRuntimeHash"])
        if (code_hash(self._router), code_hash(registry), code_hash(verifier)) != (
            self._router_code_hash, self._registry_code_hash, verifier_hash
        ):
            return False
        if get(self._router, "routeRegistry()", "address") != registry:
            return False
        if get(verifier, "configurationHash()", "bytes32") != self._verifier.configuration:
            return False
        if get(registry, "reviewerEpoch()", "uint256") != route.epoch:
            return False

        reviewers = {keccak(pair[1][1:])[-20:] for pair in route.reviewers.values()}
        if reviewers != {_bytes(get(registry, fn, "address"), 20) for fn in ("reviewerA()", "reviewerB()")}:
            return False

        arguments = (["bytes32"], [route.binding])
        if get(registry, "approvalEvidence(bytes32)", "bytes32", *arguments) != evidence:
            return False
        if get(registry, "revokedApproval(bytes32)", "bool", *arguments):
            return False
        if get(registry, "approvalEpoch(bytes32)", "uint256", *arguments) != route.epoch:
            return False
        if get(registry, "independentExpiry(bytes32)", "uint64", *arguments) <= max(timestamp, self._clock()):
            return False

        route_args = (["bytes32", "uint32"], [self._route_id, self._revision])
        if get(registry, "revisionBinding(bytes32,uint32)", "bytes32", *route_args) != route.binding:
            return False
        if get(registry, "verifierCodeHash(bytes32,uint32)", "bytes32", *route_args) != verifier_hash:
            return False
        if not get(registry, "isRevisionApproved(bytes32,uint32)", "bool", *route_args):
            return False

        # The router settles against the still-approved captured revision.
        # Reading the current route here would strand persistent requests.
        request_args = (["bytes32"], [request.request_id])
        record = call(self._router, "request(bytes32)", _REQUEST_TYPES, *request_args)
        status = record[20]
        if status not in (1, 2) or record[3:5] != (request.domain, request.purpose):
            return False
        selected = status - 1
        if tuple(record[i + selected] for i in (5, 7, 9, 11, 13)) != (
            self._route_id, self._revision, self._operator, verifier, _METHOD
        ):
            return False
        if get(self._router, "persistentRequest(bytes32)", "bool", *request_args):
            return True
        return max(timestamp, self._clock()) <= record[16 if status == 1 else 17]
