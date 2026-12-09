"""Exercise native proof outputs against deployed Solidity verifier bytecode."""
import itertools
import json
import os
from pathlib import Path
import socket
import subprocess
import time
import unittest
from unittest.mock import patch
from urllib.request import Request, urlopen

from eth_abi import encode
from eth_hash.auto import keccak

from operational_custody420 import ProofRequest
from provider420 import digest, entropy, point, reconstruct
from threshold_collector420 import ProviderEndpoint, collect


class LocalEVM:
    def __enter__(self):
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            port = listener.getsockname()[1]
        self.url = f"http://127.0.0.1:{port}"
        self.process = subprocess.Popen(
            ["anvil", "--silent", "--host", "127.0.0.1", "--port", str(port)],
            stdout=subprocess.DEVNULL,
        )
        try:
            for _ in range(100):
                try:
                    self.chain = int(self.rpc("eth_chainId"), 16)
                    self.sender = self.rpc("eth_accounts")[0]
                    return self
                except OSError:
                    if self.process.poll() is not None:
                        break
                    time.sleep(0.05)
            raise RuntimeError("Anvil did not start")
        except BaseException:
            self.__exit__()
            raise

    def __exit__(self, *_):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()

    def rpc(self, method, *params):
        data = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).encode()
        with urlopen(Request(self.url, data=data, headers={"Content-Type": "application/json"}), timeout=5) as response:
            result = json.load(response)
        if "error" in result:
            raise RuntimeError(result["error"])
        return result["result"]

    def deploy(self, name, types, arguments):
        artifact = Path(os.environ["RA53_EVM_ARTIFACTS"]) / f"{name}.sol" / f"{name}.json"
        bytecode = json.loads(artifact.read_text())["bytecode"]["object"]
        tx = self.rpc("eth_sendTransaction", {
            "from": self.sender, "data": bytecode + encode(types, arguments).hex(), "gas": hex(8_000_000),
        })
        for _ in range(100):
            receipt = self.rpc("eth_getTransactionReceipt", tx)
            if receipt is not None:
                if receipt["status"] != "0x1":
                    raise RuntimeError(f"{name} deployment reverted")
                return receipt["contractAddress"]
            time.sleep(0.05)
        raise RuntimeError(f"{name} deployment was not mined")

    def verify(self, verifier, request, domain, purpose, output, proof):
        selector = keccak(b"verifyRandomness(bytes32,bytes32,bytes32,bytes32,bytes)")[:4]
        arguments = encode(["bytes32"] * 4 + ["bytes"], [request, domain, purpose, output, proof])
        result = self.rpc("eth_call", {"to": verifier, "data": "0x" + (selector + arguments).hex()}, "latest")
        if result not in ("0x" + "00" * 32, "0x" + "00" * 31 + "01"):
            raise RuntimeError("verifier returned a noncanonical boolean")
        return bool(int(result, 16))


def proof_gamma(proof, offset=0):
    return point(tuple(int.from_bytes(proof[i:i + 32], "big") for i in (offset, offset + 32)))


@unittest.skipUnless(os.getenv("RA53_EVM_ARTIFACTS"), "requires locally compiled verifier artifacts")
class NativeEVMTest(unittest.TestCase):
    def test_native_proofs(self):
        from native420 import NativeBackend

        backend = NativeBackend(os.environ["RANDOM420_NATIVE_LIBRARY"])
        request, domain, purpose = (keccak(label) for label in (b"request", b"domain", b"purpose"))
        with LocalEVM() as evm:
            self.check_single(backend, evm, request, domain, purpose)
            self.check_threshold(backend, evm, request, domain, purpose)

    def check_single(self, backend, evm, request, domain, purpose):
        # An independent dealer contribution is a native-generated secret scalar.
        _, contributions = backend.dealer(2, 2)
        secret = contributions[1]
        key = backend.public_key(secret)
        try:
            verifier = evm.deploy("Bn254RandomnessVerifier420", ["uint256", "uint256"], key)
            proof = backend.prove(evm.chain, verifier, key, request, domain, purpose, secret)
            output = entropy(evm.chain, verifier, request, domain, purpose, proof_gamma(proof))
            self.assertTrue(evm.verify(verifier, request, domain, purpose, output, proof))
            self.assertFalse(evm.verify(verifier, keccak(request), domain, purpose, output, proof))
            self.assertFalse(evm.verify(verifier, request, domain, purpose, output, proof[:-1]))
        finally:
            for contribution in contributions.values():
                contribution[:] = bytes(len(contribution))

    def check_threshold(self, backend, evm, request, domain, purpose):
        dealers = [backend.dealer(3, 2) for _ in range(3)]
        commitments = {index: dealer[0] for index, dealer in enumerate(dealers, 1)}
        shares = {}
        try:
            aggregate = None
            for member in range(1, 4):
                received = {index: dealer[1][member] for index, dealer in enumerate(dealers, 1)}
                shares[member], public = backend.finalize(3, 2, member, commitments, received)
                if aggregate is None:
                    aggregate = public
                self.assertEqual(public, aggregate)
            verifier = evm.deploy("Bn254Threshold420", ["uint256", "(uint256,uint256)[]"], [3, aggregate])
            config = digest(["uint256", "(uint256,uint256)[]"], [3, aggregate])
            proofs = {
                member: backend.prove(evm.chain, verifier, aggregate[0], request, domain, purpose,
                                      secret, member, config)
                for member, secret in shares.items()
            }
            outputs = set()
            for subset in itertools.combinations(proofs, 2):
                selected = [proofs[index] for index in subset]
                output = entropy(evm.chain, verifier, request, domain, purpose, reconstruct(selected, 3, 2))
                outputs.add(output)
                self.assertTrue(evm.verify(verifier, request, domain, purpose, output, b"".join(selected)))
            self.assertEqual(len(outputs), 1)
            provider_endpoints = {member: ProviderEndpoint(
                f"provider-{member}", 10000, keccak(bytes([member]))
            ) for member in proofs}
            verifier_code = evm.rpc("eth_getCode", verifier, "latest")
            verifier_code_hash = keccak(bytes.fromhex(verifier_code[2:]))
            request_context = ProofRequest(request, domain, purpose)

            def rpc(method, arguments):
                return evm.rpc(method, *arguments)

            def offline_first(endpoint, tls, member, context):
                if member == 1:
                    raise OSError("fixture member offline")
                return proofs[member]

            with patch("threshold_collector420.fetch_share", side_effect=offline_first):
                collected_output, collected_proof = collect(
                    request_context, evm.chain, verifier, provider_endpoints, 2, None, rpc, verifier_code_hash,
                )
            self.assertEqual(collected_output, output)
            self.assertEqual(collected_proof, proofs[2] + proofs[3])
            self.assertFalse(evm.verify(verifier, request, domain, purpose, output, proofs[1] * 2))
            self.assertFalse(evm.verify(verifier, request, domain, purpose, output, proofs[1]))
            self.assertFalse(evm.verify(verifier, request, domain, purpose, output, proofs[2] + proofs[1]))
        finally:
            for share in shares.values():
                share[:] = bytes(len(share))
            for _, contributions in dealers:
                for contribution in contributions.values():
                    contribution[:] = bytes(len(contribution))
