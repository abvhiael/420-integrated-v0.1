"""Operator-configured native provider transport; never accepts browser URLs or redirects."""
from __future__ import annotations

from dataclasses import dataclass
from http.client import HTTPConnection, HTTPSConnection
from ipaddress import ip_address
import json
import re
import ssl
import time
from urllib.parse import urlsplit


class ProviderUnavailable(RuntimeError):
    """A dependency cannot be safely admitted; callers must fail closed."""


@dataclass(frozen=True)
class ProviderOrigin:
    url: str
    allow_test_loopback: bool = False

    def __post_init__(self):
        u = urlsplit(self.url)
        if (not u.hostname or u.username is not None or u.password is not None
                or u.path not in ("", "/") or u.query or u.fragment
                or any(ch.isspace() for ch in self.url)):
            raise ValueError("operator-configured provider root origin required")
        if u.scheme != "https":
            if not self.allow_test_loopback or u.scheme != "http":
                raise ValueError("HTTPS provider required")
            try:
                if not ip_address(u.hostname).is_loopback:
                    raise ValueError("test provider must be literal loopback")
            except ValueError:
                raise ValueError("test provider must be literal loopback") from None
        if u.port is not None and not 1 <= u.port <= 65535:
            raise ValueError("invalid provider port")


def strict_object(raw: bytes) -> dict:
    def pairs(items):
        result = {}
        for key, value in items:
            if key in result:
                raise ValueError("duplicate JSON key")
            result[key] = value
        return result

    def reject_constant(_):
        raise ValueError("nonfinite JSON")
    result = json.loads(raw.decode("utf-8"), object_pairs_hook=pairs,
                        parse_constant=reject_constant)
    if not isinstance(result, dict):
        raise ValueError("object required")
    return result


class NativeTransport:
    def __init__(self, origin: ProviderOrigin, *, timeout=4, max_bytes=1 << 20,
                 private_path=None, service_credential=None):
        if not 0 < timeout <= 10 or not 1 <= max_bytes <= 2 << 20:
            raise ValueError("bounded transport policy required")
        self.origin, self.timeout, self.max_bytes = origin, timeout, max_bytes
        if (private_path is None) != (service_credential is None):
            raise ValueError("private provider path and credential required together")
        if private_path is not None and (not isinstance(private_path, str)
                or not re.fullmatch(r"/[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*", private_path)
                or not isinstance(service_credential, str)
                or not re.fullmatch(r"[!-~]{32,4096}", service_credential)):
            raise ValueError("invalid private provider binding")
        self._private_path, self._service_credential = private_path, service_credential

    def request(self, method: str, path: str, payload: dict | None = None) -> dict:
        # Only adapter-generated relative paths are accepted. No redirect or environment proxy.
        if (method not in ("GET", "POST") or not path.startswith("/")
                or path.startswith("//") or "\\" in path or "#" in path
                or any(ord(c) < 33 or ord(c) > 126 for c in path)
                or (method == "GET" and payload is not None)):
            raise ProviderUnavailable("invalid provider operation")
        if self._private_path is not None and (method != "POST" or path != self._private_path):
            raise ProviderUnavailable("credential bound to private provider operation")
        u = urlsplit(self.origin.url)
        conn = (HTTPSConnection(u.hostname, u.port or 443, timeout=self.timeout,
                                context=ssl.create_default_context())
                if u.scheme == "https"
                else HTTPConnection(u.hostname, u.port or 80, timeout=self.timeout))
        deadline = time.monotonic() + self.timeout
        try:
            body = None if payload is None else json.dumps(payload, allow_nan=False,
                                                            separators=(",", ":")).encode()
            if body is not None and len(body) > 65536:
                raise ProviderUnavailable("request size exceeded")
            headers = {"Accept": "application/json", "Accept-Encoding": "identity",
                       "Cache-Control": "no-store", "Connection": "close"}
            if self._service_credential is not None:
                headers["Authorization"] = "Bearer " + self._service_credential
            if body is not None:
                headers["Content-Type"] = "application/json"
            conn.request(method, path, body=body, headers=headers)
            response = conn.getresponse()
            if response.status != 200:
                raise ProviderUnavailable("provider rejected request")
            if (response.getheader("Content-Type", "").split(";")[0].strip().lower()
                    != "application/json" or response.getheader("Content-Encoding") not in (None, "identity")):
                raise ProviderUnavailable("provider content type rejected")
            raw = bytearray()
            while True:
                if time.monotonic() >= deadline:
                    raise ProviderUnavailable("provider deadline exceeded")
                chunk = response.read1(min(65536, self.max_bytes + 1 - len(raw)))
                if not chunk:
                    break
                raw.extend(chunk)
                if len(raw) > self.max_bytes:
                    raise ProviderUnavailable("provider response too large")
            return strict_object(bytes(raw))
        except ProviderUnavailable:
            raise
        except (OSError, ValueError, TypeError, OverflowError, RecursionError) as exc:
            raise ProviderUnavailable("provider transport or schema unavailable") from None
        except Exception:
            raise ProviderUnavailable("provider unavailable") from None
        finally:
            conn.close()


def integer(value, *, bits=256):
    if type(value) is not int or not 0 <= value < 2 ** bits:
        raise ProviderUnavailable("invalid bounded provider integer")
    return value


def decimal(value, *, bits=256):
    if not isinstance(value, str) or not re.fullmatch(r"[0-9]{1,78}", value):
        raise ProviderUnavailable("invalid provider decimal")
    return integer(int(value), bits=bits)


def hex_value(value, size, *, nonzero=False):
    if (not isinstance(value, str) or not re.fullmatch(r"0x[0-9a-fA-F]{%d}" % (size*2), value)
            or (nonzero and int(value, 16) == 0)):
        raise ProviderUnavailable("invalid provider hex value")
    return value.lower()


def require_bool(value):
    if type(value) is not bool:
        raise ProviderUnavailable("invalid provider boolean")
    return value


def object_value(value):
    if not isinstance(value, dict):
        raise ProviderUnavailable("invalid provider object")
    return value
