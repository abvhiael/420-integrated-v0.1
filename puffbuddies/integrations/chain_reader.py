"""Read-only canonical chain bindings. Use a dedicated private operator RPC origin.

No profile identifiers, eligibility material, transaction signing or dating records
are sent to chain. Private account/payment references must be supplied by an already
authorized application scope; this module is not an HTTP API.
"""
from __future__ import annotations

from dataclasses import dataclass
from hashlib import sha256
from types import MappingProxyType
from typing import Mapping
import re
import time

from .native_transport import (NativeTransport, ProviderUnavailable, hex_value,
                               integer, object_value)
from .ecosystem import (SERVICE_IDS, RegistryServiceSnapshot,
                        admit_versioned_registry_snapshot)
from puffbuddies.domain.messenger_integration import (
    MessengerConversationSnapshot, MessengerConversationState)
from puffbuddies.domain.premium_entitlements import PaymentSettlementSnapshot, PayStatus

# Keccak-256 of the canonical ServiceIds420.sol preimages, not SHA3-256.
SERVICE_KEYS = MappingProxyType({
    "420Wallet": "2a018c7d44d4feee60ef33e9ba98d01546cf82b2e26ca996785d16612cae42f8",
    "420Identity": "d7eef8ac3acb1e2441621b252cd3c2f9b0126544c62f616d15ef5e35c91c306d",
    "420Names": "77aa86b4b5effb6ca86a7064ae6a4ac05a092200b903eb74099bc9c424fb3d97",
    "420Messenger": "393e53be6a08b539bec80ccf09d0592625e4341b031c6d14daa845bfbe01d7d9",
    "420Notifications": "d007d2e537386b70c9e1e2ed1ab14e90a7e8fb3612337a6158ca6bb23df3973f",
    "420Pay": "8022a5ff6f504ce53f03289567dc832e338cbb1860789511320c33ede2265ecf",
    "420Registry": "d8c1d5c8180635b7a34b548933a4c07b9db9d0cf39d4e3369f010450bcd7ae73",
    "420AppStore": "96e84ca683666d187aecbfaf212205eeb044003547aad46367f5d3d645cf2398",
    "420Analytics": "aee9ad4572025bba3a92d0e05a62b5787fd63b54363e57339a99000486e2ea1b",
    "420Explorer": "8ae5fa1b98d427bbdfa29703f43cce1f0007d4b19109b85ce3c361861e241fd8",
    "420Search": "3578be284ef6ce213f91a612abba3d4bc1b6d0760b29840ce5c82b49f20f30e1",
    "420Verify": "542cb7b8666d448fb16c7361937f802b983139ec2ac8aaf8ade04fce7ec0ddcc",
})
PAYMENT_COMPONENT = "981d7a5a1f7e2ff23e51aacb28e2009060c7aa65481c3b20be2398ec6577c4e4"


@dataclass(frozen=True)
class ContractPin:
    address: str
    runtime_sha256: str
    code_hash: str

    def __post_init__(self):
        hex_value(self.address, 20, nonzero=True)
        hex_value(self.code_hash, 32, nonzero=True)
        if not re.fullmatch(r"[0-9a-f]{64}", self.runtime_sha256):
            raise ValueError("independently approved runtime digest required")


@dataclass(frozen=True)
class ServicePin:
    revision: int
    contract: ContractPin

    def __post_init__(self):
        if not integer(self.revision, bits=32):
            raise ValueError("approved Registry revision required")


@dataclass(frozen=True)
class ChainConfiguration:
    chain_id: int
    genesis_hash: str
    registry: ContractPin
    services: Mapping[str, ServicePin]
    components: Mapping[str, ContractPin]

    def __post_init__(self):
        if not integer(self.chain_id, bits=64):
            raise ValueError("configured chain ID required")
        hex_value(self.genesis_hash, 32, nonzero=True)
        if set(self.services) - set(SERVICE_KEYS):
            raise ValueError("unknown service pin")
        if set(self.components) - {"payment", "messenger_endpoints",
                                  "messenger_blocks", "messenger_conversations"}:
            raise ValueError("unknown component pin")
        object.__setattr__(self, "services", MappingProxyType(dict(self.services)))
        object.__setattr__(self, "components", MappingProxyType(dict(self.components)))


def quantity(value):
    if not isinstance(value, str) or not re.fullmatch(r"0x(?:0|[1-9a-fA-F][0-9a-fA-F]{0,63})", value):
        raise ProviderUnavailable("invalid RPC quantity")
    return int(value, 16)


def words(value, count):
    if not isinstance(value, str) or not re.fullmatch(r"0x[0-9a-fA-F]{%d}" % (count*64), value):
        raise ProviderUnavailable("unexpected contract response")
    return tuple(value[i:i+64].lower() for i in range(2, len(value), 64))


def address(word):
    if len(word) != 64 or word[:24] != "0"*24:
        raise ProviderUnavailable("invalid address word")
    return hex_value("0x"+word[24:], 20)


def boolean(word):
    if int(word, 16) not in (0, 1):
        raise ProviderUnavailable("invalid ABI boolean")
    return bool(int(word, 16))


def address_arg(value):
    return "0"*24 + hex_value(value, 20, nonzero=True)[2:]


class ChainReader:
    def __init__(self, config: ChainConfiguration, transport: NativeTransport, *, clock=time.time):
        self.config, self.transport, self.clock = config, transport, clock

    def _rpc(self, method, params):
        result = self.transport.request("POST", "/", {
            "jsonrpc": "2.0", "id": 1, "method": method, "params": params})
        if (result.get("jsonrpc") != "2.0" or type(result.get("id")) is not int
                or result["id"] != 1 or "error" in result or "result" not in result):
            raise ProviderUnavailable("canonical RPC response unavailable")
        return result["result"]

    def finalized(self):
        if quantity(self._rpc("eth_chainId", [])) != self.config.chain_id:
            raise ProviderUnavailable("wrong RPC network")
        genesis = object_value(self._rpc("eth_getBlockByNumber", ["0x0", False]))
        if hex_value(genesis.get("hash"), 32) != self.config.genesis_hash.lower():
            raise ProviderUnavailable("wrong RPC genesis")
        row = object_value(self._rpc("eth_getBlockByNumber", ["finalized", False]))
        stamp = quantity(row.get("timestamp"))
        now = int(self.clock())
        if not 0 <= now-stamp <= 300:
            raise ProviderUnavailable("stale finalized RPC state")
        block = {"blockHash": hex_value(row.get("hash"), 32, nonzero=True),
                 "requireCanonical": True}
        self._check_code(self.config.registry, block)
        return block, stamp

    def _check_code(self, pin, block):
        raw = self._rpc("eth_getCode", [pin.address.lower(), block])
        if (not isinstance(raw, str) or not re.fullmatch(r"0x(?:[0-9a-fA-F]{2})+", raw)
                or sha256(bytes.fromhex(raw[2:])).hexdigest() != pin.runtime_sha256):
            raise ProviderUnavailable("unapproved contract runtime")
        # Independently configured canonical keccak hash is checked against Registry
        # publication/component records, not inferred from an untrusted response.

    def _view(self, target, selector, args, count, block):
        return words(self._rpc("eth_call", [
            {"to": target.lower(), "data": "0x"+selector+args}, block]), count)

    def _service(self, name, block, stamp):
        if name not in self.config.services:
            raise ProviderUnavailable("service release not configured")
        pin = self.config.services[name]
        row = self._view(self.config.registry.address, "da47d856", SERVICE_KEYS[name], 6, block)
        impl, code_hash, _, revision, activated_at, active = row
        if (address(impl) != pin.contract.address.lower()
                or "0x"+code_hash != pin.contract.code_hash.lower()
                or int(activated_at, 16) > stamp or not boolean(active)):
            raise ProviderUnavailable("Registry release does not match approved binding")
        snap = RegistryServiceSnapshot(name, SERVICE_IDS[name], int(revision, 16),
            True, False, self.config.chain_id, stamp, address(impl))
        admit_versioned_registry_snapshot(snap, expected_chain_id=self.config.chain_id,
            approved_revision=pin.revision, now_epoch=int(self.clock()))
        self._check_code(pin.contract, block)
        return snap

    def service(self, name):
        block, stamp = self.finalized()
        return self._service(name, block, stamp)

    def _component(self, key, resolved, block):
        pin = self.config.components.get(key)
        if pin is None or pin.address.lower() != resolved:
            raise ProviderUnavailable("unapproved Registry component binding")
        self._check_code(pin, block)
        return pin.address.lower()

    def name_resolution(self, label_hash):
        # Explicit user-selected public name only, never a reverse member lookup.
        key = hex_value(label_hash, 32, nonzero=True)
        block, stamp = self.finalized()
        snap = self._service("420Names", block, stamp)
        row = self._view(snap.implementation_ref, "5c23bdf5", key[2:], 7, block)
        expiry = integer(int(row[5], 16), bits=64)
        if expiry <= int(self.clock()) or address(row[0]) == "0x"+"0"*40:
            raise ProviderUnavailable("name expired or unregistered")
        # No profile or wallet identifiers are returned.
        return {"label_hash": key, "expires_at_epoch": expiry,
                "resolved": address(row[2]) != "0x"+"0"*40,
                "source_version": str(snap.version)}

    def payment(self, payment_ref):
        ref = hex_value(payment_ref, 32, nonzero=True)
        block, stamp = self.finalized()
        snap = self._service("420Pay", block, stamp)
        registry = self.config.registry.address
        resolved = address(self._view(registry, "5c23bdf5", PAYMENT_COMPONENT, 1, block)[0])
        target = self._component("payment", resolved, block)
        canonical_hash = "0x"+self._view(registry, "965f13ab", PAYMENT_COMPONENT, 1, block)[0]
        if canonical_hash != self.config.components["payment"].code_hash.lower():
            raise ProviderUnavailable("Pay component runtime identity mismatch")
        row = self._view(target, "e66eefc8", ref[2:], 13, block)
        status = PayStatus.from_contract_status(int(row[12], 16))
        if status is PayStatus.NONE:
            return None
        return PaymentSettlementSnapshot(ref, "0x"+row[0], address(row[1]),
            address(row[2]), address(row[5]), int(row[6],16), int(row[11],16),
            status, str(snap.version), stamp, tip_amount=int(row[10],16))

    def _messenger(self, component, selector, args, count):
        block, stamp = self.finalized()
        snap = self._service("420Messenger", block, stamp)
        getter = {"messenger_endpoints": "3e94325d", "messenger_blocks": "967ff23e",
                  "messenger_conversations": "2e1c341c"}[component]
        resolved = address(self._view(snap.implementation_ref, getter, "", 1, block)[0])
        target = self._component(component, resolved, block)
        return self._view(target, selector, args, count, block)

    def endpoint_active(self, account_ref):
        return boolean(self._messenger("messenger_endpoints", "9f8a13d7",
                                      address_arg(account_ref), 1)[0])

    def blocked(self, account_ref, peer_account_ref):
        return boolean(self._messenger("messenger_blocks", "1d67ef25",
                                      address_arg(account_ref)+address_arg(peer_account_ref), 1)[0])

    def conversation(self, conversation_ref):
        ref = hex_value(conversation_ref, 32, nonzero=True)
        row = self._messenger("messenger_conversations", "8fb97598", ref[2:], 6)
        state = int(row[4], 16)
        if not boolean(row[5]) or state not in (1,2,3):
            raise ProviderUnavailable("invalid conversation record")
        return MessengerConversationSnapshot(ref, address(row[0]), address(row[1]),
            address(row[2]), (MessengerConversationState.REQUESTED,
                MessengerConversationState.ACTIVE, MessengerConversationState.CLOSED)[state-1])
