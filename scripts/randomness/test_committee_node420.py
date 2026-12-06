"""Three-process TLS qualification of the committee driver with fixture custody."""

import itertools
import json
import multiprocessing
import os
import secrets
import ssl
import tempfile
import unittest
from threading import Thread
from contextlib import nullcontext
from datetime import datetime, timedelta, timezone
from pathlib import Path

from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, x25519
from cryptography.x509.oid import ExtendedKeyUsageOID, NameOID

from committee_node420 import CommitteeNode
from network420 import handler, tls_context
from native420 import NativeBackend
from operational_custody420 import OperationalCustody, ProofRequest, ThresholdVerifier
from provider420 import dealer, digest, entropy, finalize, reconstruct
from recoverable_envelope420 import RecoverableEnvelopeStore
from remote_witness420 import RemoteWitness
from service_http420 import PrivateTLSServer
from test_native_evm420 import LocalEVM
from transport420 import canonical, certify, hash_bytes, open_share, raw, seal
from witness_service420 import handler as witness_handler


class FixtureCustody:
    """Non-operational curve arithmetic for a transport-only fixture."""

    def __init__(self, roster, member, signer, exchange):
        self.roster, self.member = roster, member
        self.signer, self.exchange = signer, exchange
        self.calls = 0

    def dealer(self, context):
        self.calls += 1
        commitments, shares = dealer(len(self.roster), 2)
        commitments = [list(point) for point in commitments]
        return commitments, {
            member: canonical([item.hex() for item in seal(
                context, self.member, member, commitments, shares[member],
                self.signer, self.exchange, self.roster,
            )])
            for member in self.roster
        }

    def validate_contributions(self, context, commitments, envelopes):
        shares = {
            i: open_share(
                context, i, self.member, commitments[i],
                tuple(bytes.fromhex(item) for item in json.loads(envelope)),
                self.exchange, self.roster,
            )
            for i, envelope in enumerate(envelopes, 1)
        }
        return finalize(len(self.roster), 2, self.member, commitments, shares)[1]

    def import_encrypted_contributions(self, identity, envelopes, certificate):
        value = json.loads(certificate)
        commitments = {int(i): row for i, row in value["commitments"].items()}
        signatures = {int(i): bytes.fromhex(sig) for i, sig in value["signatures"].items()}
        if certify(identity.context, commitments, self.roster, signatures) != identity.transcript:
            raise ValueError("certificate")
        self.validate_contributions(identity.context, commitments, envelopes)
        return b"test-only-handle"


def write_certificates(root):
    now = datetime.now(timezone.utc)
    ca_key = ed25519.Ed25519PrivateKey.generate()
    issuer = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "Fixture CA")])

    def build(subject, public_key):
        return (x509.CertificateBuilder().subject_name(subject).issuer_name(issuer)
                .public_key(public_key).serial_number(x509.random_serial_number())
                .not_valid_before(now - timedelta(minutes=5))
                .not_valid_after(now + timedelta(hours=1)))

    ca = (
        build(issuer, ca_key.public_key())
        .add_extension(x509.BasicConstraints(ca=True, path_length=0), critical=True)
        .add_extension(x509.SubjectKeyIdentifier.from_public_key(ca_key.public_key()), critical=False)
        .add_extension(x509.KeyUsage(
            digital_signature=False, content_commitment=False, key_encipherment=False,
            data_encipherment=False, key_agreement=False, key_cert_sign=True,
            crl_sign=True, encipher_only=False, decipher_only=False,
        ), critical=True)
        .sign(ca_key, algorithm=None)
    )
    (root / "ca.pem").write_bytes(ca.public_bytes(serialization.Encoding.PEM))
    fingerprints = {}
    for member in (1, 2, 3, 4, 5):
        key = ed25519.Ed25519PrivateKey.generate()
        name = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, f"Fixture {member}")])
        certificate = (
            build(name, key.public_key())
            .add_extension(x509.BasicConstraints(ca=False, path_length=None), critical=True)
            .add_extension(x509.AuthorityKeyIdentifier.from_issuer_public_key(ca_key.public_key()), critical=False)
            .add_extension(x509.SubjectKeyIdentifier.from_public_key(key.public_key()), critical=False)
            .add_extension(x509.SubjectAlternativeName([x509.DNSName("localhost")]), critical=False)
            .add_extension(x509.ExtendedKeyUsage([
                ExtendedKeyUsageOID.CLIENT_AUTH, ExtendedKeyUsageOID.SERVER_AUTH,
            ]), critical=False)
            .sign(ca_key, algorithm=None)
        )
        (root / f"{member}.pem").write_bytes(certificate.public_bytes(serialization.Encoding.PEM))
        (root / f"{member}.key").write_bytes(key.private_bytes(
            serialization.Encoding.PEM, serialization.PrivateFormat.PKCS8,
            serialization.NoEncryption(),
        ))
        fingerprints[member] = certificate.fingerprint(hashes.SHA256())
    return fingerprints


def tls(root, member, server=False):
    context = tls_context(root / "ca.pem", root / f"{member}.pem", root / f"{member}.key", server)
    context.verify_flags |= ssl.VERIFY_X509_STRICT
    return context


def namespaces(member):
    custody = hash_bytes(b"420-test-provider" + bytes([member]))
    return custody, hash_bytes(b"420-committee-checkpoint-v1" + custody)


def serve_witness(root, acl, control):
    with PrivateTLSServer(
        ("127.0.0.1", 0), witness_handler(root / "witness.db", acl), tls(root, 5, True),
    ) as server:
        control.send(server.server_address[1])
        server.serve_forever()


def serve(member, identity, public_keys, allowed, root, control, native):
    signer = ed25519.Ed25519PrivateKey.from_private_bytes(identity[0])
    exchange = x25519.X25519PrivateKey.from_private_bytes(identity[1])
    roster = {
        i: (ed25519.Ed25519PublicKey.from_public_bytes(a),
            x25519.X25519PublicKey.from_public_bytes(b))
        for i, (a, b) in public_keys.items()
    }
    checkpoint = {}
    if native is None:
        custody = FixtureCustody(roster, member, signer, exchange)
    else:
        library, witness_port, witness_pin, sealing_key, handle_key = native
        custody_namespace, checkpoint_namespace = namespaces(member)
        witness = RemoteWitness("localhost", witness_port, tls(root, member), witness_pin)
        store = RecoverableEnvelopeStore(root / f"custody-{member}.db", sealing_key,
                                         witness, custody_namespace)
        custody = OperationalCustody(store, NativeBackend(library), roster, member, 2,
                                     signer, exchange, handle_key, None)
        checkpoint = {"checkpoint_witness": witness, "checkpoint_namespace": checkpoint_namespace}

    node = CommitteeNode(root / f"{member}.db", b"n" * 32, 1, roster, member, 2,
                         signer, custody, **checkpoint)
    context = tls(root, member, server=True)
    with PrivateTLSServer(("127.0.0.1", 0), handler(node.open_journal, allowed), context) as server:
        serving = Thread(target=server.serve_forever, daemon=True)
        serving.start()
        control.send(server.server_address[1])
        ready = None
        while True:
            try:
                command, arguments = control.recv()
            except EOFError:
                return
            try:
                if command == "advance":
                    commissioned = node.advance()
                    if commissioned is not None:
                        ready = commissioned
                    result = None if ready is None else ready[0]
                elif command == "dealer":
                    journal = node.open_journal()
                    try:
                        result = [(kind, hash_bytes(body)) for sender, kind, body, _ in journal.export()
                                  if sender == member and kind in ("commitment", "contributions")]
                    finally:
                        journal.close()
                elif command == "public":
                    result = custody.public_parameters(ready[0])
                elif command == "prove":
                    custody.verifier, request = arguments
                    result = node.perform_active(lambda: custody.prove(*ready, request))
                else:
                    port, client_member, pin, attempts = arguments
                    if attempts is None:
                        result = node.synchronize("localhost", port, tls(root, client_member), pin)
                    else:
                        from network420 import synchronize as sync
                        journal = node.open_journal()
                        try:
                            result = sync(journal, "localhost", port, tls(root, client_member),
                                          attempts=attempts, peer_fingerprint=pin)
                        finally:
                            journal.close()
                control.send((None, result))
            except Exception as error:
                control.send((type(error).__name__, str(error)))


class CommitteeNodeTests(unittest.TestCase):
    def test_process_restart_tls_pins_and_transcript_agreement(self):
        self.exercise_network(None)

    @unittest.skipUnless(os.getenv("RANDOM420_NATIVE_LIBRARY"), "requires compiled native backend")
    def test_process_native_custody_and_threshold_verification(self):
        self.exercise_network(os.environ["RANDOM420_NATIVE_LIBRARY"])

    def exercise_network(self, library):
        process_context = multiprocessing.get_context("spawn")
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pins = write_certificates(root)
            identities = {i: (ed25519.Ed25519PrivateKey.generate(), x25519.X25519PrivateKey.generate())
                          for i in (1, 2, 3)}
            public_keys = {i: (raw(a.public_key()), raw(b.public_key()))
                           for i, (a, b) in identities.items()}
            processes, ports, controls = {}, {}, {}
            native = {}
            if library is not None:
                receiver, sender = process_context.Pipe(duplex=False)
                acl = {pins[i].hex(): [namespace.hex() for namespace in namespaces(i)]
                       for i in identities}
                witness = process_context.Process(target=serve_witness, args=(root, acl, sender))
                witness.start()
                self.addCleanup(self.stop_process, witness)
                sender.close()
                try:
                    self.assertTrue(receiver.poll(5), "witness startup timed out")
                    witness_port = receiver.recv()
                finally:
                    receiver.close()
                native = {i: (library, witness_port, pins[5], secrets.token_bytes(32),
                              secrets.token_bytes(32)) for i in identities}

            def start(member):
                receiver, sender = process_context.Pipe()
                allowed = frozenset(pins[i] for i in identities if i != member)
                own_identity = tuple(key.private_bytes_raw() for key in identities[member])
                process = process_context.Process(target=serve, args=(
                    member, own_identity, public_keys, allowed, root, sender, native.get(member),
                ))
                process.start()
                processes[member], controls[member] = process, receiver
                sender.close()
                self.assertTrue(receiver.poll(5), "committee server failed to start")
                ports[member] = receiver.recv()

            def call(member, command, *args, expected_error=None):
                channel = controls[member]
                channel.send((command, args))
                self.assertTrue(channel.poll(30), f"committee operation timed out: {command}")
                error, result = channel.recv()
                self.assertEqual(error, expected_error, result)
                return result

            def synchronize(source, target, client=None, pin=None, attempts=None, error=None):
                return call(source, "sync", ports[target], client or source, pin or pins[target],
                            attempts, expected_error=error)

            def stop(member):
                self.stop_process(processes.pop(member))
                controls.pop(member).close()

            try:
                for member in identities:
                    start(member)
                    self.assertIsNone(call(member, "advance"))
                synchronize(1, 2, pin=pins[3], error="SSLCertVerificationError")
                self.assertEqual(synchronize(1, 2, client=4, error="ValueError"), "peer rejected sync")
                synchronize(1, 2)
                dealer_before_restart = call(2, "dealer")
                stop(2)
                synchronize(1, 2, attempts=1, error="ConnectionRefusedError")
                start(2)
                self.assertIsNone(call(2, "advance"))
                self.assertEqual(call(2, "dealer"), dealer_before_restart)
                synchronize(1, 3)
                synchronize(1, 2)
                for member in identities:
                    self.assertIsNone(call(member, "advance"))
                synchronize(1, 2)
                synchronize(1, 3)
                synchronize(1, 2)
                results = [call(member, "advance") for member in identities]
                self.assertEqual(len({identity.transcript for identity in results}), 1)
                self.assertEqual([identity.member for identity in results], [1, 2, 3])
                self.assertEqual([call(member, "advance") for member in identities], results)
                if library is not None:
                    self.check_native_proofs(call, stop, start)
            finally:
                for member in list(processes):
                    stop(member)

    @staticmethod
    def stop_process(process):
        process.terminate()
        process.join(5)
        if process.is_alive():
            process.kill()
            process.join()

    def check_native_proofs(self, call, stop, start):
        public = call(1, "public")
        self.assertEqual(call(2, "public"), public)
        self.assertEqual(call(3, "public"), public)
        config = digest(["uint256", "(uint256,uint256)[]"], [3, public])
        request = ProofRequest(b"r" * 32, b"d" * 32, b"p" * 32)
        evm_context = LocalEVM() if os.getenv("RA53_EVM_ARTIFACTS") else nullcontext()
        with evm_context as evm:
            address = "0x" + "e0" * 20
            if evm is not None:
                address = evm.deploy("Bn254Threshold420", ["uint256", "(uint256,uint256)[]"], [3, public])
            verifier = ThresholdVerifier(evm.chain if evm is not None else 1, address, config)
            proofs = {i: call(i, "prove", verifier, request) for i in (1, 2, 3)}
            stop(3)
            outputs = set()
            for subset in itertools.combinations(proofs, 2):
                selected = [proofs[i] for i in subset]
                output = entropy(verifier.chain_id, address, request.request_id, request.domain,
                                 request.purpose, reconstruct(selected, 3, 2))
                outputs.add(output)
                if evm is not None:
                    self.assertTrue(evm.verify(address, request.request_id, request.domain,
                                               request.purpose, output, b"".join(selected)))
            self.assertEqual(len(outputs), 1)
            self.assertEqual(call(1, "prove", verifier, request), proofs[1])
            self.assertEqual(call(2, "prove", verifier, request), proofs[2])
            start(3)
            self.assertIsNotNone(call(3, "advance"))
            self.assertEqual(call(3, "prove", verifier, request), proofs[3])
