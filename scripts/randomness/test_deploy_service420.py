"""Testnet service bootstrap, native identity, and witness TLS checks."""

import hashlib
import json
import socket
import ssl
import tempfile
import unittest
from pathlib import Path
from threading import Thread
from unittest.mock import patch

from deploy_service420 import chain_genesis, native_artifacts, source_identity
from healthcheck420 import assess
from remote_witness420 import RemoteWitness
from service_http420 import PrivateTLSServer
from service_identity420 import ServiceIdentity
from test_committee_node420 import tls, write_certificates
from witness_service420 import handler, load_acl


class DeployServiceTests(unittest.TestCase):
    def test_persistent_encrypted_identities_and_epoch_exchange_rotation(self):
        with tempfile.TemporaryDirectory() as directory:
            state = Path(directory) / "identity"
            first = ServiceIdentity(state, "provider", bytes(range(32)), True)
            restarted = ServiceIdentity(state, "provider", bytes(range(32)), True)
            rotated = ServiceIdentity(state, "provider", bytes(range(32)), True, epoch=2)
            for field in ("signing", "exchange"):
                self.assertEqual(first.public()[field], restarted.public()[field])
            self.assertEqual(first.public()["signing"], rotated.public()["signing"])
            self.assertNotEqual(first.public()["exchange"], rotated.public()["exchange"])
            for key in state.iterdir():
                self.assertTrue(key.read_bytes().startswith(b"-----BEGIN ENCRYPTED PRIVATE KEY-----"))
                self.assertEqual(key.stat().st_mode & 0o777, 0o600)

    def test_native_dependency_and_wrapper_identities(self):
        with tempfile.TemporaryDirectory() as directory:
            library = Path(directory) / "librandom420.so"
            dependency = library.with_name("libconstantine.so")
            library.write_bytes(b"wrapper")
            dependency.write_bytes(b"implementation")
            config = {"nativeSha256": hashlib.sha256(b"wrapper").hexdigest(),
                      "constantineSha256": hashlib.sha256(b"implementation").hexdigest()}
            self.assertEqual(
                native_artifacts(library, config),
                hashlib.sha256(b"420-native-backend-v1\0" + bytes.fromhex(
                    config["nativeSha256"] + config["constantineSha256"],
                )).digest(),
            )
            for path in (library, dependency):
                original = path.read_bytes()
                path.write_bytes(b"different identity")
                with self.assertRaises(ValueError):
                    native_artifacts(library, config)
                path.write_bytes(original)

    def test_source_and_chain_identity_fail_closed(self):
        with patch.dict("os.environ", {}, clear=True):
            with self.assertRaises(ValueError):
                source_identity("ab" * 20)
        with patch.dict("os.environ", {"RENDER_GIT_COMMIT": "ab" * 20}, clear=True):
            source_identity("ab" * 20)
            with self.assertRaises(ValueError):
                source_identity("cd" * 20)
        self.assertEqual(chain_genesis(31337, {"chainId": 31337, "genesisHash": "ab" * 32}), b"\xab" * 32)
        with self.assertRaises(ValueError):
            chain_genesis(1, {"chainId": 1, "genesisHash": "ab" * 32})

    def test_monitor_distinguishes_cluster_and_signing_health(self):
        status = {"WITNESS": {"ready": True}}
        for member in range(1, 4):
            status[f"MEMBER_{member}"] = {"ready": True, "member": member,
                                          "authorizationConfigured": False, "transcript": "certified"}
        self.assertEqual(assess(status, False), [])
        self.assertEqual(len(assess(status, True)), 3)
        status["MEMBER_1"]["transcript"] = "disagreement"
        status["MEMBER_3"] = {"ready": False, "storageReady": False}
        self.assertEqual(assess(status, False), [
            "provider 3 unavailable or storage unhealthy",
            "providers disagree on epoch, transcript or public keys",
        ])

    def test_private_tcp_probe_and_authenticated_witness_acl(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pins = write_certificates(root)
            namespace = b"\xaa" * 32
            acl = root / "acl.json"
            acl.write_text(json.dumps({pins[1].hex(): [namespace.hex()]}))
            with PrivateTLSServer(("127.0.0.1", 0), handler(root / "witness.db", load_acl(acl)),
                                  tls(root, 4, server=True)) as server:
                thread = Thread(target=server.serve_forever, daemon=True)
                thread.start()
                try:
                    port = server.server_address[1]
                    # This is the behavior of Render's private TCP readiness probe.
                    with socket.create_connection(("localhost", port), timeout=2):
                        pass
                    witness = RemoteWitness("localhost", port, tls(root, 1), pins[4])
                    self.assertTrue(witness.compare_and_swap(namespace, None, (1, b"\xbb" * 32)))
                    self.assertEqual(witness.read(namespace), (1, b"\xbb" * 32))
                    with self.assertRaises(ssl.SSLError):
                        RemoteWitness("localhost", port, tls(root, 1), pins[3]).read(namespace)
                    with self.assertRaises(RuntimeError):
                        RemoteWitness("localhost", port, tls(root, 2), pins[4]).read(namespace)
                    with self.assertRaises(RuntimeError):
                        witness.read(b"\xcc" * 32)
                finally:
                    server.shutdown()
                    thread.join()
            acl.write_text(json.dumps({pins[1].hex(): [namespace.hex()], pins[2].hex(): [namespace.hex()]}))
            with self.assertRaises(ValueError):
                load_acl(acl)


if __name__ == "__main__":
    unittest.main()
