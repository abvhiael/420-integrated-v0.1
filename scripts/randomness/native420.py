"""Native secret operations. Public point and ABI helpers share the verifier's format."""

import ctypes
from pathlib import Path

from eth_abi import encode
from py_ecc.bn128 import add

from provider420 import SUITE, hash_point, point, public_share, wire


def _secret_buffer(value):
    view = memoryview(value)
    if view.readonly or not view.c_contiguous or view.nbytes != 32:
        raise ValueError("expected a writable 32-byte secret buffer")
    return (ctypes.c_ubyte * 32).from_buffer(view)


def _point_bytes(value):
    return encode(["uint256", "uint256"], wire(point(value)))


def _point_tuple(data):
    return int.from_bytes(data[:32], "big"), int.from_bytes(data[32:], "big")


class NativeBackend:
    def __init__(self, library_path):
        self._lib = ctypes.CDLL(str(Path(library_path).resolve(strict=True)))
        pointer = ctypes.c_void_p
        signatures = {
            "random420_share_public": [pointer, pointer],
            "random420_deal": [ctypes.c_uint, ctypes.c_uint, pointer, pointer],
            "random420_finalize": [ctypes.c_uint, pointer, pointer, pointer],
            "random420_prove": [pointer, pointer, pointer, ctypes.c_size_t, pointer],
        }
        for name, arguments in signatures.items():
            function = getattr(self._lib, name)
            function.argtypes = arguments
            function.restype = ctypes.c_int

    def public_key(self, secret):
        result = ctypes.create_string_buffer(64)
        if not self._lib.random420_share_public(_secret_buffer(secret), result):
            raise ValueError("invalid secret scalar")
        return wire(point(_point_tuple(result.raw)))

    def dealer(self, n, t):
        if not 2 <= t <= n <= 16:
            raise ValueError("committee")
        commitments = ctypes.create_string_buffer(t * 64)
        packed = (ctypes.c_ubyte * (n * 32))()
        try:
            if not self._lib.random420_deal(n, t, commitments, packed):
                raise RuntimeError("native dealer generation failed")
            shares = {}
            for i in range(n):
                share = bytearray(32)
                ctypes.memmove(_secret_buffer(share), ctypes.byref(packed, i * 32), 32)
                shares[i + 1] = share
            return tuple(_point_tuple(commitments.raw[i * 64:(i + 1) * 64])
                         for i in range(t)), shares
        finally:
            ctypes.memset(packed, 0, ctypes.sizeof(packed))

    def finalize(self, n, t, index, commitments, received):
        if not 2 <= t <= n <= 16 or not 1 <= index <= n:
            raise ValueError("committee")
        if set(commitments) != set(range(1, n + 1)) or set(received) != set(commitments):
            raise ValueError("incomplete transcript")
        aggregate = [None] * t
        expected = bytearray()
        for dealer in range(1, n + 1):
            coefficients = commitments[dealer]
            if len(coefficients) != t:
                raise ValueError("invalid commitments")
            claimed = public_share(coefficients, index)
            expected.extend(bytes(64) if claimed is None else _point_bytes(wire(claimed)))
            for j, coefficient in enumerate(coefficients):
                aggregate[j] = add(aggregate[j], point(coefficient))
        public = tuple(wire(p) for p in aggregate)
        packed = (ctypes.c_ubyte * (n * 32))()
        share = bytearray(32)
        try:
            for i in range(n):
                ctypes.memmove(ctypes.byref(packed, i * 32), _secret_buffer(received[i + 1]), 32)
            if not self._lib.random420_finalize(n, packed, bytes(expected), _secret_buffer(share)):
                raise ValueError("invalid contribution or zero aggregate share")
            return share, public
        finally:
            ctypes.memset(packed, 0, ctypes.sizeof(packed))

    def prove(self, chain, verifier, key, request, domain, purpose, secret,
              index=None, configuration=None):
        h = wire(hash_point(chain, verifier, key, request, domain, purpose))
        if index is None:
            if self.public_key(secret) != tuple(key) or configuration is not None:
                raise ValueError("key mismatch")
            prefix = encode(
                ["bytes32", "uint256", "address", "uint256", "uint256",
                 "bytes32", "bytes32", "bytes32", "uint256", "uint256"],
                [SUITE, chain, verifier, *key, request, domain, purpose, *h],
            )
            header = b""
        else:
            if type(index) is not int or not 1 <= index <= 16:
                raise ValueError("member index")
            prefix = encode(
                ["bytes32", "uint256", "address", "bytes32", "bytes32", "bytes32", "uint256"],
                [configuration, chain, verifier, request, domain, purpose, index],
            )
            header = index.to_bytes(32, "big")
        result = ctypes.create_string_buffer(128)
        if not self._lib.random420_prove(_secret_buffer(secret), _point_bytes(h),
                                          prefix, len(prefix), result):
            raise ValueError("native proof generation failed")
        return header + result.raw
