"""Derive repository-side Messenger readiness from the official manifest."""
import re
from urllib.parse import urlsplit


def readiness_status(record, manifest=None, *, live_evidence_present=False):
    audit = record.get("current_audit", {})
    expected_phases = [f"MESSENGER-AUDIT-{phase}" for phase in range(1, 7)]
    if (record.get("implementation_status") != "REPOSITORY_QUALIFIED"
            or audit.get("status") != "REPOSITORY_QUALIFIED"
            or audit.get("completed") != expected_phases
            or audit.get("next_step") != "MESSENGER-AUDIT-7"):
        raise ValueError("Messenger repository readiness and roadmap disagree")

    if (record.get("deployment_status") != "PENDING_PUBLIC_TESTNET"
            or any(record.get(flag) is not False for flag in (
                "liveTestnetEvidence", "genesisCloseout", "productionReady"))
            or live_evidence_present):
        raise ValueError("unsupported Messenger live readiness claim")

    if manifest is None:
        return "PENDING_PUBLIC_TESTNET"
    network = manifest.get("network", {})
    chain_id = network.get("chainId")
    if network.get("environment") != "testnet" or not isinstance(chain_id, str) or not re.fullmatch(r"[1-9][0-9]*", chain_id):
        raise ValueError("invalid official Messenger testnet identity")
    endpoints = manifest.get("rpc", {}).get("http")
    if not isinstance(endpoints, list) or not endpoints:
        raise ValueError("missing official Messenger testnet RPC")
    for endpoint in endpoints:
        if not isinstance(endpoint, str) or any(char.isspace() for char in endpoint):
            raise ValueError("invalid official Messenger testnet RPC")
        url = urlsplit(endpoint)
        if (url.scheme != "https" or not url.hostname or url.username is not None
                or url.password is not None or url.query or url.fragment
                or "placeholder" in endpoint.lower() or "replace" in endpoint.lower()):
            raise ValueError("invalid official Messenger testnet RPC")
    return "PENDING_MESSENGER_QUALIFICATION"
