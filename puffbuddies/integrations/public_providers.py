"""Native public service clients: only public protocol/deployment information."""
from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from types import MappingProxyType
from urllib.parse import urlencode
import re
import time

from .native_transport import (
    NativeTransport, ProviderUnavailable, decimal, integer, hex_value,
    object_value, require_bool,
)
from .chain_reader import SERVICE_KEYS
from .ecosystem import (
    SERVICE_IDS, AppStoreProjection, DerivedProjection, AnalyticsAggregate,
    admit_analytics_aggregate, admit_derived_projection, validate_appstore_projection,
)

PUBLIC_SERVICES = frozenset({"420Indexer", "420Explorer", "420Search", "420Verify",
                             "420AppStore", "420Analytics"})


def epoch(value):
    if not isinstance(value, str) or len(value) > 48:
        raise ProviderUnavailable("provider timestamp required")
    try:
        stamp = datetime.fromisoformat(value.replace("Z", "+00:00"))
        if stamp.tzinfo is None:
            raise ValueError()
        return int(stamp.timestamp())
    except (ValueError, OverflowError, OSError):
        raise ProviderUnavailable("invalid provider timestamp") from None


def fresh(stamp, now, age=120):
    if not 0 <= now-stamp <= age:
        raise ProviderUnavailable("stale provider projection")
    return stamp


@dataclass(frozen=True)
class VerificationEvidence:
    chain_id: int
    address: str
    runtime_code_hash: str
    classification: str
    record_hash: str


class PublicProviders:
    def __init__(self, chain, transports, *, approved_metrics=(), clock=time.time):
        if set(transports) - PUBLIC_SERVICES:
            raise ValueError("unknown public provider")
        self.chain = chain
        self.transports = MappingProxyType(dict(transports))
        self.metrics = frozenset(approved_metrics)
        if any(not isinstance(v, str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,96}", v)
               for v in self.metrics):
            raise ValueError("invalid approved aggregate metric")
        self.clock = clock

    def _get(self, name, path):
        if name not in self.transports:
            raise ProviderUnavailable("public provider not configured")
        if name != "420Indexer":
            self.chain.service(name)
        return self.transports[name].request("GET", path)

    def _projection(self, name, chain, indexed, finalized, stamp):
        return admit_derived_projection(DerivedProjection(name, chain, indexed, finalized,
            stamp, False), expected_chain_id=self.chain.config.chain_id,
            now_epoch=int(self.clock()))

    def indexer(self):
        # Indexer deliberately has no fabricated Registry service identity.
        data = self._get("420Indexer", "/v1/status?"+urlencode(
            {"chainId": self.chain.config.chain_id}))
        if data.get("apiVersion") != "v1":
            raise ProviderUnavailable("Indexer API mismatch")
        row = object_value(data.get("data"))
        if row.get("authoritative") is not False:
            raise ProviderUnavailable("Indexer authority mismatch")
        runtime = object_value(row.get("runtime"))
        if runtime.get("stale") is not False or runtime.get("readinessReason") is not None:
            raise ProviderUnavailable("Indexer unavailable")
        indexed = decimal(row.get("indexedHead"))
        stamp = decimal(row.get("indexedHeadTimestamp"), bits=64)
        finality = object_value(row.get("finality"))
        if finality.get("mode") not in ("head", "confirmations", "finalized"):
            raise ProviderUnavailable("Indexer finality mode mismatch")
        safe = decimal(finality.get("safeHead"))
        if safe > indexed:
            raise ProviderUnavailable("Indexer checkpoint inconsistent")
        self._checkpoint(indexed, row.get("indexedHeadHash"), stamp)
        return self._projection("420Indexer", decimal(row.get("chainId")),
                                indexed, safe if finality["mode"] == "finalized" else 0, stamp)

    def explorer(self):
        row = self._get("420Explorer", "/v1/status")
        if (row.get("ready") is not True or row.get("consistent") is not True
                or any(row.get(k) is not False for k in ("stale","wrongChain","degraded"))):
            raise ProviderUnavailable("Explorer not ready")
        indexed = integer(row.get("indexedHeight"))
        safe = integer(row.get("safeHeight"))
        final = integer(row.get("finalizedHeight"))
        if not final <= safe <= indexed:
            raise ProviderUnavailable("Explorer checkpoint inconsistent")
        return self._projection("420Explorer", integer(row.get("chainId")), indexed,
            final, epoch(row.get("lastIngestAt")))

    def _checkpoint(self, height, hash_value, claimed_stamp=None):
        # A status without a timestamp does not become fresh merely because we received it.
        self.chain.finalized()
        row = object_value(self.chain._rpc("eth_getBlockByNumber", [hex(height), False]))
        from .chain_reader import quantity
        stamp = quantity(row.get("timestamp"))
        if (quantity(row.get("number")) != height or
                hex_value(row.get("hash"),32,nonzero=True) != hex_value(hash_value,32,nonzero=True)
                or (claimed_stamp is not None and claimed_stamp != stamp)):
            raise ProviderUnavailable("projection checkpoint mismatch")
        return fresh(stamp, int(self.clock()))

    def search(self):
        caps = self._get("420Search", "/v1/capabilities")
        if caps.get("api") != "420-search-http-v1":
            raise ProviderUnavailable("Search API mismatch")
        row = self._get("420Search", "/v1/status")
        if row.get("ok") is not True:
            raise ProviderUnavailable("Search unavailable")
        indexed = integer(row.get("indexedHeight"))
        safe = integer(row.get("safeHeight",0))
        final = integer(row.get("finalizedHeight",0))
        if (not final <= safe <= indexed or
                row.get("finalityMode") not in ("head","confirmations","finalized")):
            raise ProviderUnavailable("Search checkpoint inconsistent")
        if row["finalityMode"] != "finalized" and final:
            raise ProviderUnavailable("Search finality mismatch")
        stamp = self._checkpoint(indexed, row.get("indexedBlockHash"))
        return self._projection("420Search", integer(row.get("chainId")), indexed, final, stamp)

    def appstore(self, dependency):
        if dependency not in SERVICE_IDS:
            raise ProviderUnavailable("unknown catalogue dependency")
        snap = self.chain.service(dependency)
        # Use the actual bounded browse API; query only the public service identifier.
        data = self._get("420AppStore", "/v1/apps?"+urlencode(
            {"q": SERVICE_IDS[dependency], "active": "true", "limit": 100}))
        rows = data.get("items")
        if not isinstance(rows, list) or len(rows) > 100:
            raise ProviderUnavailable("catalogue response invalid")
        candidates = [x for x in rows if isinstance(x,dict) and
                      x.get("serviceId") in (snap.service_id, "0x"+SERVICE_KEYS[dependency])]
        if len(candidates) != 1:
            raise ProviderUnavailable("catalogue service unavailable or ambiguous")
        row = candidates[0]
        if (hex_value(row.get("implementation"),20) != snap.implementation_ref
                or row.get("canonical") is not True):
            raise ProviderUnavailable("catalogue implementation mismatch")
        curation = object_value(row.get("curation"))
        if curation.get("serviceId") != row["serviceId"]:
            raise ProviderUnavailable("catalogue curation identity mismatch")
        description = curation.get("description","")
        if not isinstance(description,str):
            raise ProviderUnavailable("catalogue description invalid")
        value = AppStoreProjection(snap.service_id, integer(row.get("version"),bits=32),
            require_bool(row.get("active")), None, require_bool(curation.get("sponsored",False)),
            description)
        return validate_appstore_projection(snap, value)

    def verify(self, dependency):
        # Only independently pinned protocol deployments, never arbitrary member addresses.
        snap = self.chain.service(dependency)
        pin = self.chain.config.services[dependency].contract
        chain_id = self.chain.config.chain_id
        addr = snap.implementation_ref
        code = pin.code_hash.lower()
        row = self._get("420Verify", f"/v1/verify/{chain_id}/{addr}/{code}")
        record = object_value(row.get("record"))
        integration = object_value(row.get("integration"))
        dep = object_value(record.get("deployment"))
        cls = integration.get("verificationClass")
        digest = record.get("recordHash")
        if (integer(dep.get("chainId")) != chain_id or
                hex_value(dep.get("address"),20) != addr or
                hex_value(dep.get("runtimeCodeHash"),32) != code or
                cls not in ("FULL_MATCH","PARTIAL_MATCH","MISMATCH","UNVERIFIABLE")
                or not isinstance(digest,str) or not re.fullmatch(r"sha256:[0-9a-f]{64}",digest)
                or integration.get("recordHash") != digest
                or integration.get("bindingKey") != record.get("bindingKey")
                or object_value(record.get("classification")).get("class") != cls
                or any(integration.get(k) is not False for k in
                       ("canonical","registryAuthority","walletAuthority"))):
            raise ProviderUnavailable("verification evidence binding mismatch")
        return VerificationEvidence(chain_id, addr, code, cls, digest)

    def analytics(self, metric):
        if metric not in self.metrics:
            raise ProviderUnavailable("metric not approved for aggregate reads")
        status = self._get("420Analytics", "/v1/status")
        now = int(self.clock())
        chain_id = self.chain.config.chain_id
        if (status.get("canonical") is not False or status.get("stale") is not False
                or integer(status.get("chainId")) != chain_id
                or epoch(status.get("freshUntil")) <= now):
            raise ProviderUnavailable("Analytics projection unavailable")
        stamp = fresh(epoch(status.get("indexedAt")),now)
        data = self._get("420Analytics", "/v1/metrics?"+urlencode({"metricId":metric,"limit":1}))
        rows = data.get("items")
        if not isinstance(rows,list) or len(rows) != 1 or data.get("count") != 1:
            raise ProviderUnavailable("aggregate metric missing or ambiguous")
        row = object_value(rows[0])
        provenance = object_value(row.get("provenance"))
        if (row.get("id") != metric or row.get("canonical") is not False
                or row.get("schemaVersion") != "420-analytics-metric-v1"
                or row.get("privacyClass") != "public"
                or integer(provenance.get("chainId")) != chain_id
                or integer(provenance.get("indexedHeight")) != integer(status.get("indexedHeight"))
                or epoch(provenance.get("indexedAt")) != stamp):
            raise ProviderUnavailable("Analytics aggregate provenance mismatch")
        window = object_value(row.get("window"))
        if window.get("kind") != "time_range":
            raise ProviderUnavailable("time-window aggregate required")
        method = object_value(row.get("methodology")).get("version")
        if not isinstance(method,str):
            raise ProviderUnavailable("aggregate methodology required")
        start, end = epoch(window.get("startTime")), epoch(window.get("endTime"))
        if end > now:
            raise ProviderUnavailable("future aggregate window")
        # Never return provider labels, arbitrary records, user identifiers or private payloads.
        return admit_analytics_aggregate(AnalyticsAggregate(metric, decimal(row.get("value")),
            start, end, method))
