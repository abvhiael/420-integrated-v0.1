"""Render entrypoint for the controlled-testnet member and witness services."""

import base64
import ctypes
import hashlib
import json
import logging
import os
import resource
import sys
import threading
import time
from contextlib import contextmanager
from pathlib import Path

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from cryptography.hazmat.primitives.asymmetric.x25519 import X25519PublicKey

from network420 import handler as journal_handler, tls_context
from service_http420 import PrivateTLSServer, disk_ready
from service_identity420 import ServiceIdentity, derive_key
from transport420 import canonical, raw
from witness_service420 import serve as serve_witness

LOG = logging.getLogger("random420")
PORT = 10000
STATE = Path("/var/lib/random420")
SECRETS = Path("/etc/secrets")
LOCAL_CHAIN_ID = 31337


def digest(value):
    result = bytes.fromhex(value)
    if len(value) != 64 or len(result) != 32 or not any(result):
        raise ValueError("invalid configuration digest")
    return result


def load_json(path):
    with path.open("rb") as source:
        return json.load(source)


def fingerprint(handler):
    peer = handler.connection.getpeercert(binary_form=True)
    return hashlib.sha256(peer).digest() if peer else None


def response(handler, status, payload):
    body = canonical(payload)
    handler.send_response(status)
    handler.send_header("Content-Type", "application/json")
    handler.send_header("Content-Length", str(len(body)))
    handler.end_headers()
    handler.wfile.write(body)


def proof_request(handler):
    if handler.headers.get("Transfer-Encoding") or len(handler.headers.get_all("Content-Length", [])) != 1:
        raise ValueError("request framing")
    length = int(handler.headers["Content-Length"])
    if not 0 < length <= 1024:
        raise ValueError("request length")
    body = handler.rfile.read(length)
    if len(body) != length:
        raise ValueError("truncated request")
    request = json.loads(body)
    if set(request) != {"requestId", "domain", "purpose"}:
        raise ValueError("invalid proof request")
    from operational_custody420 import ProofRequest
    return ProofRequest(*(digest(request[key]) for key in ("requestId", "domain", "purpose")))


def provider_handler(node, peer_pins, operator_pins, monitor, state, state_dir, authorize, approval_expiry):
    class ProviderHandler(journal_handler(node.open_journal, peer_fingerprints=peer_pins)):
        def do_GET(self):
            if self.path != "/v1/ready" or fingerprint(self) not in operator_pins | peer_pins | {monitor}:
                self.send_error(404)
                return
            current = state.get("ready")
            if not disk_ready(state_dir):
                response(self, 503, {"ready": False, "storageReady": False})
                return
            if current is None:
                response(self, 503, {"ready": False, "storageReady": True})
                return
            identity, _, public = current
            response(self, 200, {"ready": True, "member": identity.member, "epoch": identity.epoch,
                                 "transcript": identity.transcript.hex(), "publicKeys": public,
                                 "authorizationConfigured": authorize is not None and time.time() < approval_expiry})

        def do_POST(self):
            if self.path != "/v1/proof":
                super().do_POST()
                return
            if fingerprint(self) not in operator_pins:
                LOG.warning("random420_alarm unauthorized_proof_client")
                self.send_error(403, "operator denied")
                return
            current = state.get("ready")
            if current is None or authorize is None:
                self.send_error(503, "proof service unavailable")
                return
            try:
                identity, handle, _ = current
                try:
                    request = proof_request(self)
                except (ValueError, TypeError, KeyError):
                    LOG.warning("random420_alarm malformed_proof_request")
                    self.send_error(400, "invalid proof request")
                    return
                proof = authorize(identity, handle, request)
            except (ValueError, PermissionError, InvalidSignature):
                LOG.warning("random420_alarm proof_authorization_rejected")
                self.send_error(403, "proof request rejected")
                return
            except Exception:
                LOG.warning("proof execution failed; inspect provider and witness readiness")
                self.send_error(503, "proof service unavailable")
                return
            response(self, 200, {"proof": proof.hex()})

    return ProviderHandler


def drive(node, peers, tls_client, custody, state):
    attempts = 0
    while True:
        try:
            node.advance()
            for hostname, pin in peers:
                try:
                    node.synchronize(hostname, PORT, tls_client, pin)
                except (OSError, ValueError, InvalidSignature):
                    # A failure to reach one member must not suppress the other peers.
                    continue
            certified = node.advance()
            if certified is not None:
                identity, handle = certified
                public = custody.public_parameters(identity)
                if state.get("ready") is None:
                    LOG.info("committee transcript certified and custody verified")
                state["ready"] = identity, handle, public
            attempts = 0
        except Exception:
            state.pop("ready", None)
            if attempts == 0:
                LOG.warning("committee or custody unavailable; proof requests disabled")
            attempts += 1
        time.sleep(min(2 ** min(attempts, 5), 30) if attempts else 3)


def native_artifacts(library, config):
    library_digest = hashlib.sha256(library.read_bytes()).digest()
    dependency_digest = hashlib.sha256(library.with_name("libconstantine.so").read_bytes()).digest()
    if (library_digest != digest(config["nativeSha256"])
            or dependency_digest != digest(config["constantineSha256"])):
        raise ValueError("native artifact identity differs from committee configuration")
    return hashlib.sha256(b"420-native-backend-v1\0" + library_digest + dependency_digest).digest()


def source_identity(expected):
    source = os.environ.get("RENDER_GIT_COMMIT")
    if not source or expected != source or len(source) != 40 or len(bytes.fromhex(source)) != 20:
        raise ValueError("reviewed source differs from deployed source")


def chain_genesis(verifier_chain_id, chain_identity):
    if verifier_chain_id != LOCAL_CHAIN_ID or verifier_chain_id != chain_identity["chainId"]:
        raise ValueError("chain is outside the controlled-testnet allowlist")
    return digest(chain_identity["genesisHash"])


def authorization(path, backend_digest, provider_identity_digest, chain_identity):
    from operational_custody420 import ThresholdVerifier
    from chain_authorization420 import AuthenticatedRPC, ChainAuthorization
    from dual_approval420 import verify_dual
    from operational_authorization420 import TrustedRoute

    approval = load_json(path)
    expected = approval["expected"]
    if expected["backendDigest"] != backend_digest.hex():
        raise ValueError("reviewed native backend differs from deployed artifact")
    if expected["providerIdentityDigest"] != provider_identity_digest.hex():
        raise ValueError("reviewed provider roster differs from deployed roster")
    source_identity(expected["sourceCommit"])
    route = TrustedRoute(
        approval["registry"], approval["approvalEpoch"], digest(approval["binding"]), expected,
        {name: (digest(keys["ed25519"]), bytes.fromhex(keys["secp256k1"]))
         for name, keys in approval["reviewers"].items()},
    )
    verifier = ThresholdVerifier(expected["chainId"], approval["verifier"], digest(approval["configuration"]))
    genesis = chain_genesis(verifier.chain_id, chain_identity)
    configured_rpc = AuthenticatedRPC(approval["rpcUrl"], (SECRETS / "random420-rpc-token").read_text().strip())

    def rpc(method, params):
        # Check chain and genesis immediately before each authorization snapshot.
        if method == "eth_chainId":
            block = configured_rpc("eth_getBlockByNumber", ["0x0", False])
            if block.get("hash") != "0x" + genesis.hex():
                raise PermissionError("unexpected controller genesis")
        return configured_rpc(method, params)
    chain = ChainAuthorization(
        rpc, approval["router"], digest(approval["routeId"]), approval["revision"],
        approval["operator"], verifier,
        digest(approval["routerCodeHash"]), digest(approval["registryCodeHash"]),
    )
    signatures = [
        approval["statement"],
        {name: bytes.fromhex(value) for name, value in approval["ed25519Signatures"].items()},
        {name: bytes.fromhex(value) for name, value in approval["evmSignatures"].items()},
    ]
    verify_dual(*signatures, route.reviewers, int(time.time()), route.expected,
                route.registry, route.epoch, route.binding)
    return verifier, route, chain, signatures


def serve_member(state_dir, identity, ca, cert, master, member, retire=False):
    from committee_node420 import CommitteeNode
    from native420 import NativeBackend
    from operational_authorization420 import AuthorizedCustody
    from operational_custody420 import OperationalCustody
    from recoverable_envelope420 import RecoverableEnvelopeStore
    from remote_witness420 import RemoteWitness

    config = load_json(SECRETS / "random420-committee.json")
    if config["epoch"] != identity.epoch:
        LOG.info("public commissioning identity %s", canonical(identity.public()).decode())
        raise ValueError("configured DKG epoch differs from local exchange identity epoch")
    members = config["members"]
    if set(members) != {"1", "2", "3"} or config["threshold"] != 2 or member not in (1, 2, 3):
        raise ValueError("invalid controlled-testnet roster")
    roster = {
        int(index): (Ed25519PublicKey.from_public_bytes(digest(keys["signing"])),
                     X25519PublicKey.from_public_bytes(digest(keys["exchange"])))
        for index, keys in members.items()
    }
    if raw(identity.signer.public_key()) != raw(roster[member][0]):
        raise ValueError("local member differs from approved roster")

    tls_client = tls_context(ca, cert, identity.tls_path, password=identity.tls_password)
    tls_server = tls_context(ca, cert, identity.tls_path, server=True, password=identity.tls_password)
    pins = {int(index): digest(keys["tlsSha256"]) for index, keys in members.items()}
    from cryptography import x509
    from cryptography.hazmat.primitives import hashes
    if (len(set(pins.values())) != 3 or
            x509.load_pem_x509_certificate(cert.read_bytes()).fingerprint(hashes.SHA256()) != pins[member]):
        raise ValueError("invalid committee certificate identity")
    peers = [(os.environ[f"RANDOM420_MEMBER_{index}_HOST"], pins[index])
             for index in sorted(pins) if index != member]
    operators = frozenset(digest(pin) for pin in config["operatorTlsSha256"])
    witness_pin = digest(config["witnessTlsSha256"])
    monitor = digest(config["monitorTlsSha256"])
    if (operators & set(pins.values()) or witness_pin in operators | set(pins.values())
            or monitor in operators | set(pins.values()) | {witness_pin}):
        raise ValueError("certificate role overlap")
    witness = RemoteWitness(os.environ["RANDOM420_WITNESS_HOST"], PORT, tls_client, witness_pin)
    namespace = digest(members[str(member)]["namespace"])

    library = Path("/opt/random420/lib/librandom420.so")
    backend_digest = native_artifacts(library, config)
    identity_digest = hashlib.sha256(b"420-render-committee-v1\0" + canonical(config)).digest()
    native = NativeBackend(str(library))
    approval_file = SECRETS / "random420-authorization.json"
    approvals = (authorization(approval_file, backend_digest, identity_digest, config["chain"])
                 if approval_file.exists() else None)
    verifier = approvals[0] if approvals else None

    def open_custody():
        store = RecoverableEnvelopeStore(
            state_dir / "custody.sqlite3", derive_key(master, b"envelopes"), witness, namespace,
        )
        try:
            return OperationalCustody(
                store, native, roster, member, 2, identity.signer, identity.exchange,
                derive_key(master, b"handles"), verifier,
            )
        except BaseException:
            store.close()
            raise

    def prove(share_identity, handle, request):
        _, route, chain, signatures = approvals
        custody = open_custody()
        try:
            return AuthorizedCustody(custody, route, chain, lambda: int(time.time())).prove(
                share_identity, handle, request, *signatures,
            )
        finally:
            custody.store.close()

    state = {}
    with open_custody_for_driver(open_custody) as custody:
        node = CommitteeNode(state_dir / "committee.sqlite3", digest(config["session"]), config["epoch"],
                             roster, member, 2, identity.signer, custody,
                             checkpoint_witness=witness, checkpoint_namespace=hashlib.sha256(
                                 b"420-committee-checkpoint-v1" + namespace).digest())
        if retire:
            certified = node.advance(install=False)
            if certified is None:
                raise ValueError("cannot retire an uncertified epoch")
            custody.retire(certified[0])
            LOG.info("certified custody epoch retired")
            return
        handler = provider_handler(node, frozenset(pin for _, pin in peers), operators, monitor,
                                   state, state_dir, (lambda *args: node.perform_active(lambda: prove(*args)))
                                   if approvals else None,
                                   approvals[3][0]["validUntil"] if approvals else 0)
        with PrivateTLSServer(("0.0.0.0", PORT), handler, tls_server) as server:
            threading.Thread(target=server.serve_forever, daemon=True).start()
            try:
                drive(node, peers, tls_client, custody, state)
            finally:
                server.shutdown()


@contextmanager
def open_custody_for_driver(factory):
    custody = factory()
    try:
        yield custody
    finally:
        custody.store.close()


def restrict_process():
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))
    if os.geteuid() == 0:
        os.chown(STATE, 10001, 10001)
        os.chmod(STATE, 0o700)
        os.setgroups([])
        os.setgid(10001)
        os.setuid(10001)
    # Linux prctl(PR_SET_DUMPABLE, 0) protects against same-user core dumps
    # and attachment to an ordinary process with the same service identity.
    if ctypes.CDLL(None, use_errno=True).prctl(4, 0, 0, 0, 0) != 0:
        raise RuntimeError("could not disable process dumps")


def main():
    os.umask(0o077)
    logging.basicConfig(level=logging.INFO, format="%(message)s")
    role = os.environ["RANDOM420_ROLE"]
    if role not in ("member", "witness") or not STATE.is_mount():
        raise ValueError("isolated persistent storage and a valid service role are required")
    if os.environ["RANDOM420_NETWORK"] != "controlled-testnet":
        raise ValueError("deployment restricted to controlled testnet")
    retire = sys.argv[1:] == ["retire"]
    if sys.argv[1:] and (not retire or role != "member"):
        raise ValueError("unknown service action")
    if any(os.environ.get(key) for key in ("LD_PRELOAD", "LD_LIBRARY_PATH", "LD_AUDIT")):
        raise ValueError("untrusted dynamic loader settings")
    restrict_process()
    master = base64.b64decode(os.environ.pop("RANDOM420_SEAL_KEY"), validate=True)
    if len(master) != 32:
        raise ValueError("invalid local sealing key")
    epoch = int(os.environ.get("RANDOM420_DKG_EPOCH", "1"))
    if not 0 < epoch < 2**62:
        raise ValueError("invalid identity epoch")
    identity = ServiceIdentity(STATE / "identity", os.environ["RANDOM420_SELF_HOST"],
                               master, role == "member", epoch)
    ca = SECRETS / "random420-ca.pem"
    cert = SECRETS / "random420-cert.pem"
    configuration = SECRETS / ("random420-committee.json" if role == "member" else "random420-witness-acl.json")
    if not all(path.is_file() for path in (ca, cert, configuration)):
        # This contains only the public CSR and, for members, the public roster keys.
        public = identity.public()
        if role == "member":
            for name, artifact in (("nativeSha256", "librandom420.so"),
                                   ("constantineSha256", "libconstantine.so")):
                public[name] = hashlib.sha256((Path("/opt/random420/lib") / artifact).read_bytes()).hexdigest()
        LOG.info("public commissioning identity %s", canonical(public).decode())
        raise ValueError("waiting for operator-supplied certificate and configuration")
    if role == "witness":
        monitor_fingerprint = digest((SECRETS / "random420-monitor-fingerprint").read_text().strip())
        serve_witness(STATE / "witness.sqlite3", ca, cert, identity.tls_path, configuration,
                      PORT, identity.tls_password, monitor_fingerprint.hex())
    else:
        serve_member(STATE, identity, ca, cert, master, int(os.environ["RANDOM420_MEMBER"]), retire)


if __name__ == "__main__":
    try:
        main()
    except Exception:
        LOG.error("private randomness service startup failed")
        sys.exit(1)
