"""Verify retained 420Search release evidence against the published testnet."""
import hashlib
import json
import re
from datetime import datetime
from urllib.parse import urlsplit

OFFICIAL = "developer-hub/manifests/testnet.json"
EVIDENCE = "testnet/public-services/search/evidence"
SEEDS = "search/deploy/testnet-validation-manifest.example.json"
PARTS = {"deployment.json", "search-live-report.json", "search-smoke.json", "operations.json"}
DRILLS = {"wrong_chain", "stale", "unavailable", "invalid_provenance", "restart", "rebuild", "bounded_reorg", "recovery"}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def load(path):
    def unique(pairs):
        obj = {}
        for key, value in pairs:
            require(key not in obj, f"duplicate JSON key {key} in {path.name}")
            obj[key] = value
        return obj

    return json.loads(path.read_bytes(), object_pairs_hook=unique)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def hex_value(value, digits, prefix=""):
    return isinstance(value, str) and re.fullmatch(prefix + f"[0-9a-f]{{{digits}}}", value) and value != prefix + "0" * digits


def public_endpoint(value):
    if not isinstance(value, str) or value.strip() != value or any(c.isspace() for c in value):
        return False
    try:
        url = urlsplit(value)
        host = url.hostname or ""
        return (url.scheme == "https" and "." in host and url.username is None
                and not url.query and not url.fragment and "?" not in value and "#" not in value
                and not host.endswith((".example", ".invalid", ".localhost", ".local", ".test"))
                and not value.endswith("/"))
    except ValueError:
        return False


def positive(value):
    return type(value) is int and 0 < value <= 2**64 - 1


def checkpoint_valid(checkpoint, chain_id):
    if checkpoint.get("chainId") != chain_id or not positive(chain_id):
        return False
    indexed = checkpoint.get("indexedHeight")
    safe = checkpoint.get("safeHeight", 0)
    finalized = checkpoint.get("finalizedHeight", 0)
    depth = checkpoint.get("confirmations", 0)
    if (not positive(indexed) or not hex_value(checkpoint.get("indexedBlockHash"), 64, "0x")
            or any(type(value) is not int for value in (safe, finalized, depth))
            or not 0 <= finalized <= safe <= indexed):
        return False
    return {
        "head": safe == finalized == depth == 0,
        "confirmations": safe > 0 and finalized == 0 and positive(depth),
        "finalized": finalized > 0 and depth == 0,
    }.get(checkpoint.get("finalityMode"), False)


def unique_records(rows, key):
    require(isinstance(rows, list), f"{key} records required")
    records = {}
    for row in rows:
        name = row[key]
        require(isinstance(name, str) and bool(name) and name not in records, f"duplicate or empty {key}")
        records[name] = row
    return records


def verify_live(root, readiness, manifest, index):
    directory = root / EVIDENCE
    files = index["sha256"]
    require(set(files) == PARTS, "live evidence file inventory is incomplete")
    require(index["networkManifestSha256"] == digest(root / OFFICIAL), "published network manifest digest mismatch")
    for name, checksum in files.items():
        require(hex_value(checksum, 64) and checksum == digest(directory / name), f"evidence digest mismatch: {name}")

    deployment = load(directory / "deployment.json")
    chain_id = deployment["chainId"]
    checkpoint = deployment["checkpoint"]
    require(deployment["schema"] == "420-search-release-qualification-v1", "invalid Search deployment schema")
    require(hex_value(deployment["releaseSha"], 40) and hex_value(deployment["genesisHash"], 64, "0x"), "invalid release or genesis identity")
    require(checkpoint_valid(checkpoint, chain_id) and str(chain_id) == manifest["network"]["chainId"], "wrong deployment chain or checkpoint")
    require(public_endpoint(deployment["indexerUrl"]) and deployment["indexerUrl"] == manifest.get("services", {}).get("indexer"),
            "deployment Indexer differs from published manifest")
    require(public_endpoint(deployment["searchUrl"]) and deployment["searchUrl"] == readiness["backend"]["url"]
            and deployment["searchUrl"] != deployment["indexerUrl"], "deployment Search endpoint mismatch")

    reference = unique_records(load(root / SEEDS)["seeds"], "domain")
    seeds = unique_records(deployment["seeds"], "domain")
    require(set(seeds) == set(reference), "release seed inventory differs from launch scope")
    live = load(directory / "search-live-report.json")
    require(live.get("mode") == "release" and live.get("phase") == "SEARCH-9" and live.get("qualified") is True
            and live.get("passed") is True and live.get("deployment") == deployment
            and live.get("searchUrl") == deployment["searchUrl"], "live report is not bound to the approved deployment")
    started = datetime.fromisoformat(live["startedAt"])
    completed = datetime.fromisoformat(live["completedAt"])
    require(started.utcoffset() is not None and completed.utcoffset() is not None and started <= completed, "invalid live report timing")

    checks = unique_records(live["checks"], "name")
    expected = {"search.health", "search.readiness", "search.status", "search.capabilities", "search.public-query",
                "indexer.before-seeds", "indexer.after-seeds", "search.after-seeds"}
    expected |= {"privacy." + domain for domain in ("messenger", "private_identity", "raw_attention_telemetry")}
    expected |= {f"scope.town.{surface}.{kind}" for surface in ("search", "suggest", "resolve") for kind in ("filter", "object")}
    expected |= {"seed." + domain for domain in reference}
    require(set(checks) == expected and all(check["passed"] is True for check in checks.values()), "live check set is missing, unexpected or failed")
    for domain, seed in seeds.items():
        source, key, authority = seed["source"], seed["sourceKey"], seed["authority"]
        require(source == reference[domain]["source"] and authority == reference[domain]["authority"] and key.strip(),
                f"invalid canonical seed for {domain}")
        require(seed["query"].split(":", 1)[0].lower() == reference[domain]["query"].split(":", 1)[0] and seed["query"].partition(":")[2].strip(),
                f"invalid exact seed query for {domain}")
        observed = checks["seed." + domain]["seed"]
        provenance = observed["provenance"]
        material = f"420-search-result-v1|{domain}|{source}|{key.lower()}"
        result_id = "srch_" + hashlib.sha256(material.encode()).hexdigest()
        require(observed["checkpoint"] == checkpoint and observed["domain"] == domain and observed["sourceKey"] == key
                and observed["resultId"] == result_id and provenance["source"] == source and provenance["authority"] == authority
                and provenance["chainId"] == chain_id and provenance["indexedHeight"] == checkpoint["indexedHeight"],
                f"seed evidence does not bind the expected object and checkpoint for {domain}")
        if "blockNumber" in provenance:
            block = provenance["blockNumber"]
            require(type(block) is int and 0 <= block <= checkpoint["indexedHeight"], f"seed block outside checkpoint: {domain}")
            if block == checkpoint["indexedHeight"]:
                require(provenance["blockHash"].lower() == checkpoint["indexedBlockHash"], f"seed tip hash mismatch: {domain}")

    smoke = load(directory / "search-smoke.json")
    require(smoke == {"service": "420Search", "phase": "SEARCH-9", "baseUrl": deployment["searchUrl"], "status": "QUALIFIED",
                      "canonicalAuthority": False, "directRpc": False, "dataSource": "420Indexer"}, "wrong Search smoke evidence")
    operations = load(directory / "operations.json")
    binding = {key: deployment[key] for key in ("releaseSha", "searchUrl", "indexerUrl", "chainId", "genesisHash", "checkpoint")}
    require(operations["schema"] == "420-search-live-operations-v1" and operations["deployment"] == binding,
            "operational evidence does not bind the approved deployment")
    drills = unique_records(operations["checks"], "name")
    require(set(drills) == DRILLS, "operational evidence inventory is incomplete")
    for name, drill in drills.items():
        receipt = directory / "receipts" / f"{name}.json"
        require(drill["passed"] is True and drill["sha256"] == digest(receipt), f"operational receipt integrity failure: {name}")
        observed = load(receipt)
        require(observed["name"] == name and observed["deployment"] == binding and observed["passed"] is True
                and isinstance(observed["observations"], list) and observed["observations"]
                and all(isinstance(line, str) and line.strip() for line in observed["observations"]),
                f"operational receipt incomplete: {name}")


def verify_readiness(root, readiness):
    live = readiness["live_testnet"]
    index_file = root / EVIDENCE / "index.json"
    official = root / OFFICIAL
    if not official.exists():
        require(not index_file.exists(), "Search live evidence exists without a published testnet")
        state = "MANIFEST_ABSENT"
    else:
        manifest = load(official)
        require(manifest["schemaVersion"] == "1.0.0" and manifest["network"]["environment"] == "testnet"
                and isinstance(manifest["network"]["chainId"], str)
                and re.fullmatch(r"[1-9][0-9]*", manifest["network"]["chainId"])
                and manifest["nativeCurrency"]["symbol"] == "420"
                and isinstance(manifest["services"], dict) and isinstance(manifest["contracts"], dict)
                and isinstance(manifest["rpc"]["http"], list) and manifest["rpc"]["http"]
                and all(public_endpoint(url) for url in manifest["rpc"]["http"]), "invalid official testnet manifest")
        state = "NETWORK_PUBLISHED_SEARCH_PENDING"
        if index_file.exists():
            index = load(index_file)
            require(index["schema"] == "420-search-live-evidence-v1", "unknown live evidence schema")
            verify_live(root, readiness, manifest, index)
            state = "LIVE_QUALIFIED"

    require(live["state"] == state and live["qualified"] is (state == "LIVE_QUALIFIED"),
            f"Search readiness must reflect verified state {state}")
    return state
