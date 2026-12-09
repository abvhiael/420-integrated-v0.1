"""Verify committed Oracle evidence against the approved release and finalized RPC state."""
import json
import re
import subprocess
from urllib.parse import urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener

COMPONENTS = (
    "governance_timelock", "protocol_registry", "provider_registry",
    "feed_registry", "risk_policy", "oracle_router",
)
PUBLICATION = "ServiceVersionPublished(bytes32,uint32,address,bytes32,bytes32,bool)"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def hex_value(value, length, name):
    require(isinstance(value, str) and re.fullmatch(rf"0x[\da-fA-F]{{{2 * length}}}", value),
            f"invalid {name}")
    require(int(value, 16) != 0, f"zero {name}")
    return value.lower()


def quantity(value):
    require(isinstance(value, str) and re.fullmatch(r"0x(?:0|[1-9a-fA-F][0-9a-fA-F]*)", value),
            "invalid RPC quantity")
    return int(value, 16)


def check_records(records, expected):
    require(isinstance(records, list) and all(isinstance(r, dict) for r in records),
            "invalid check records")
    ids = [r.get("id") for r in records]
    require(all(isinstance(i, str) for i in ids) and len(ids) == len(set(ids)) and set(ids) == expected,
            "missing, unexpected, or duplicate Oracle check IDs")
    return records


def manifest_endpoint(manifest):
    network = manifest.get("network", {})
    require(network.get("environment") == "testnet", "official manifest is not testnet")
    chain = network.get("chainId")
    require(isinstance(chain, str) and re.fullmatch(r"[1-9][0-9]*", chain), "invalid manifest chain ID")
    urls = manifest.get("rpc", {}).get("http")
    require(isinstance(urls, list) and urls, "missing official RPC endpoint")
    for url in urls:
        require(isinstance(url, str) and not any(c.isspace() for c in url), "invalid official RPC URL")
        parsed = urlsplit(url)
        require(parsed.scheme == "https" and parsed.hostname and not parsed.username
                and not parsed.password and not parsed.query and not parsed.fragment
                and "placeholder" not in url.lower() and "replace" not in url.lower(),
                "invalid official RPC URL")
    return int(chain), urls[0]


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def rpc_client(url):
    opener = build_opener(NoRedirect())

    def call(method, args):
        request = Request(url, data=json.dumps({
            "jsonrpc": "2.0", "id": 1, "method": method, "params": args,
        }).encode(), headers={"Content-Type": "application/json"})
        try:
            with opener.open(request, timeout=10) as response:
                raw = response.read(4 * 1024 * 1024 + 1)
            require(len(raw) <= 4 * 1024 * 1024, "RPC response too large")
            reply = json.loads(raw)
            require(reply.get("jsonrpc") == "2.0" and reply.get("id") == 1
                    and "error" not in reply and reply.get("result") is not None, "invalid RPC response")
            return reply["result"]
        except (OSError, ValueError, AttributeError, TypeError):
            raise ValueError(f"official RPC could not verify {method}") from None

    return call


def keccak(value):
    return subprocess.run(["cast", "keccak", value], check=True, capture_output=True,
                          text=True, timeout=10).stdout.strip().lower()


def verify_live(manifest, approved, evidence, required_ids, rpc, hash_value=keccak):
    chain_id, _ = manifest_endpoint(manifest)
    require(evidence.get("phase") == "ORACLE-AUDIT-7" and evidence.get("status") == "PASS",
            "retained Oracle evidence is not PASS")
    release = evidence["exact_release_candidate"]
    pinned = approved["exact_release_candidate"]
    sha = release["implementation_sha"]
    require(isinstance(sha, str) and re.fullmatch(r"[0-9a-f]{40}", sha) and int(sha, 16)
            and sha == pinned.get("implementation_sha"), "unapproved Oracle release SHA")
    require(type(release["chain_id"]) is int and release["chain_id"] == chain_id == pinned.get("chain_id")
            and quantity(rpc("eth_chainId", [])) == chain_id, "chain ID mismatch")
    genesis = hex_value(release["genesis_hash"], 32, "genesis hash")
    require(genesis == hex_value(pinned.get("genesis_hash"), 32, "approved genesis hash")
            == rpc("eth_getBlockByNumber", ["0x0", False])["hash"].lower(), "genesis hash mismatch")
    height = release["evidence_block"]
    require(type(height) is int and height > 0, "invalid evidence block height")
    block_hash = hex_value(release["evidence_block_hash"], 32, "evidence block hash")
    block = rpc("eth_getBlockByNumber", [hex(height), False])
    finalized = rpc("eth_getBlockByNumber", ["finalized", False])
    finalized_height = quantity(finalized["number"])
    require(quantity(block["number"]) == height and block["hash"].lower() == block_hash
            and finalized_height >= height
            and (finalized_height != height or finalized["hash"].lower() == block_hash),
            "evidence block is not canonical and finalized")
    at_block = {"blockHash": block_hash, "requireCanonical": True}

    dep = evidence["deployment_evidence"]
    allowed = approved["deployment_evidence"]
    addresses = {}
    code_hashes = {}
    for name in COMPONENTS:
        key = f"{name}_address"
        addresses[name] = hex_value(dep.get(key), 20, key)
        require(addresses[name] == hex_value(allowed.get(key), 20, key), f"unapproved {key}")
        code = rpc("eth_getCode", [addresses[name], at_block])
        require(isinstance(code, str) and re.fullmatch(r"0x(?:[\da-fA-F]{2})+", code)
                and len(code) <= 2 + 2 * 24576, f"missing or invalid {name} runtime")
        key = f"{name}_code_hash"
        code_hashes[name] = hex_value(dep.get(key), 32, key)
        require(code_hashes[name] == hex_value(allowed.get(key), 32, key) == hash_value(code),
                f"{name} runtime hash mismatch")
    require(len(set(addresses.values())) == len(COMPONENTS), "duplicate Oracle deployment addresses")
    for contract, component in (("ProtocolRegistry", "protocol_registry"), ("GovernanceTimelock", "governance_timelock")):
        address = manifest.get("contracts", {}).get(contract, {}).get("address")
        require(hex_value(address, 20, contract) == addresses[component], f"manifest {contract} mismatch")

    def read(contract, signature, arguments=""):
        return rpc("eth_call", [{"to": addresses[contract], "data": hash_value(signature)[:10] + arguments}, at_block])

    def word(address):
        return address[2:].rjust(64, "0")

    for name in COMPONENTS[1:]:
        require(read(name, "governanceTimelock()") == "0x" + word(addresses["governance_timelock"]),
                f"{name} governance binding mismatch")
    for contract, getter, target in (
        ("feed_registry", "providerRegistry()", "provider_registry"),
        ("oracle_router", "providerRegistry()", "provider_registry"),
        ("oracle_router", "feedRegistry()", "feed_registry"),
        ("oracle_router", "riskPolicy()", "risk_policy"),
    ):
        require(read(contract, getter) == "0x" + word(addresses[target]), f"{contract} {getter} mismatch")
    version = dep["protocol_registry_service_version"]
    protocol = dep["oracle_router_protocol_version"]
    require(all(type(v) is int and 0 < v < 2**32 for v in (version, protocol))
            and version == allowed.get("protocol_registry_service_version")
            and protocol == allowed.get("oracle_router_protocol_version"), "unapproved Oracle versions")
    service = hash_value("420/service/oracle/v1")
    require(read("oracle_router", "protocolVersion()") == f"0x{protocol:064x}", "router protocol version mismatch")
    require(read("protocol_registry", "resolveActive(bytes32)", service[2:])
            == f"0x{word(addresses['oracle_router'])}{version:064x}", "active Oracle registry binding mismatch")

    receipts = {}
    canonical = {}
    for record in check_records(evidence.get("live_checks"), required_ids):
        require(record.get("status") == "PASS", f"{record['id']} has no PASS result")
        refs = record.get("receipts")
        require(isinstance(refs, list) and refs, f"{record['id']} has no receipt references")
        seen = set()
        for ref in refs:
            tx = hex_value(ref["transaction_hash"], 32, "transaction hash")
            status = ref["status"]
            require(tx not in seen and type(status) is int and status in (0, 1), "duplicate or invalid receipt reference")
            seen.add(tx)
            if tx not in receipts:
                receipts[tx] = rpc("eth_getTransactionReceipt", [tx])
            receipt = receipts[tx]
            number = quantity(receipt["blockNumber"])
            require(0 < number <= height and receipt["transactionHash"].lower() == tx
                    and quantity(receipt["status"]) == status, "receipt identity or status mismatch")
            if number not in canonical:
                canonical[number] = rpc("eth_getBlockByNumber", [hex(number), False])["hash"].lower()
            require(receipt["blockHash"].lower() == canonical[number], "noncanonical receipt block")
    publication_tx = hex_value(dep["publication_transaction"], 32, "publication transaction")
    publication = next(r for r in evidence["live_checks"] if r["id"] == "REGISTRY_DISCOVERY")
    require(any(hex_value(ref["transaction_hash"], 32, "publication reference") == publication_tx
                and ref["status"] == 1 for ref in publication["receipts"]), "publication receipt missing from discovery")
    topics = [hash_value(PUBLICATION), service, f"0x{version:064x}", "0x" + word(addresses["oracle_router"])]
    require(any(log["address"].lower() == addresses["protocol_registry"] and log["topics"] == topics
                and re.fullmatch(r"0x[\da-f]{192}", log["data"])
                and log["data"][:66] == code_hashes["oracle_router"] and int(log["data"][-64:], 16) == 1
                for log in receipts[publication_tx]["logs"]), "canonical Oracle publication event missing")
