"""Authenticated testnet committee monitor for Render's scheduled job."""

import hashlib
import hmac
import http.client
import json
import logging
import os
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from network420 import tls_context
from operations_monitor420 import watch

PORT = 10000
SECRETS = Path("/etc/secrets")
MEMBERS = ("MEMBER_1", "MEMBER_2", "MEMBER_3")
LOG = logging.getLogger("random420-monitor")


def health(host, pin, context):
    connection = http.client.HTTPSConnection(host, PORT, context=context, timeout=5)
    try:
        connection.connect()
        certificate = connection.sock.getpeercert(binary_form=True)
        if not hmac.compare_digest(hashlib.sha256(certificate).hexdigest(), pin):
            return None
        connection.request("GET", "/v1/ready")
        response = connection.getresponse()
        body = response.read(8193)
        if len(body) > 8192:
            return None
        return json.loads(body)
    except Exception:
        return None
    finally:
        connection.close()


def assess(status, signing_required):
    errors = []
    witness = status["WITNESS"]
    if not witness or witness.get("ready") is not True:
        errors.append("monotonic witness unavailable or storage unhealthy")
    transcripts = set()
    for index, role in enumerate(MEMBERS, 1):
        result = status[role]
        if not result or result.get("storageReady") is False:
            errors.append(f"provider {index} unavailable or storage unhealthy")
            continue
        if result.get("ready") is not True or result.get("member") != index:
            errors.append(f"provider {index} custody or recovery unhealthy")
            continue
        if signing_required and result.get("authorizationConfigured") is not True:
            errors.append(f"provider {index} signing configuration unavailable")
        transcripts.add(json.dumps([result.get("epoch"), result.get("transcript"), result.get("publicKeys")]))
    if len(transcripts) > 1:
        errors.append("providers disagree on epoch, transcript or public keys")
    return errors


def main():
    logging.basicConfig(level=logging.INFO, format="%(message)s")
    config = json.loads((SECRETS / "random420-committee.json").read_text())
    context = tls_context(SECRETS / "random420-ca.pem", SECRETS / "random420-monitor-cert.pem",
                          SECRETS / "random420-monitor-key.pem")
    signing_required = os.environ.get("RANDOM420_MONITOR_REQUIRE_SIGNING") == "true"
    roles = (*MEMBERS, "WITNESS")
    pins = [config["members"][str(index)]["tlsSha256"] for index in range(1, 4)]
    pins.append(config["witnessTlsSha256"])
    with ThreadPoolExecutor(max_workers=4) as executor:
        checks = {role: executor.submit(health, os.environ[f"RANDOM420_{role}_HOST"], pin, context)
                  for role, pin in zip(roles, pins, strict=True)}
        errors = assess({role: result.result() for role, result in checks.items()}, signing_required)
    monitoring = SECRETS / "random420-operations-monitor.json"
    if signing_required or monitoring.exists():
        try:
            counts, signals = watch(json.loads(monitoring.read_text()), SECRETS, int(time.time()))
            LOG.info("random420_operations %s", json.dumps(counts, sort_keys=True))
            errors.extend(signals)
        except Exception:
            errors.append("canonical_request_monitor_unavailable")
    for error in errors:
        LOG.error(error)
    if errors:
        raise SystemExit(1)
    LOG.info("private committee and witness health checks passed")


if __name__ == "__main__":
    try:
        main()
    except Exception:
        LOG.error("private committee monitoring configuration unavailable")
        raise SystemExit(1)
