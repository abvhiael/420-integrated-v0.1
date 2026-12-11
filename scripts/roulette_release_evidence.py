"""Verify signed Roulette release evidence at a pinned finalized checkpoint."""
import hashlib
import json
import re
import subprocess
import tempfile
from functools import lru_cache
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener

EXTRA = ("games", "modules", "operators", "profiles", "riskManager", "economics",
         "canonicalRandomnessRegistry", "canonicalRandomnessRouter")
PROFILES = ("randomnessProfileId", "riskProfileId", "settlementProfileId", "accessPolicyId")
ZERO = "0x" + "00" * 20


def check(condition, message):
    if not condition:
        raise ValueError(message)


def pairs(items):
    obj = {}
    for key, value in items:
        check(key not in obj, f"duplicate JSON key: {key}")
        obj[key] = value
    return obj


def parse(raw):
    return json.loads(raw, object_pairs_hook=pairs)


def hex_field(value, size):
    check(isinstance(value, str) and re.fullmatch(r"0x[0-9a-fA-F]{%d}" % (size * 2), value),
          f"invalid {size}-byte field")
    return value.lower()


def hash_field(value):
    value = hex_field(value, 32)
    check(int(value, 16) != 0, "zero identity")
    return value


def quantity(value):
    check(isinstance(value, str) and re.fullmatch(r"0x(?:0|[1-9a-fA-F][0-9a-fA-F]*)", value),
          "invalid RPC quantity")
    return int(value, 16)


@lru_cache(maxsize=128)
def keccak(value):
    return hash_field(subprocess.check_output(["cast", "keccak", value], text=True, timeout=10).strip())


def verify_signature(raw, proof, key):
    with tempfile.TemporaryDirectory() as directory:
        payload = Path(directory) / "manifest.json"
        payload.write_bytes(raw)
        result = subprocess.run(
            ["openssl", "pkeyutl", "-verify", "-pubin", "-inkey", str(key),
             "-rawin", "-in", str(payload), "-sigfile", str(proof)],
            capture_output=True, timeout=10)
        check(result.returncode == 0, "release signature rejected")


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Rpc:
    def __init__(self, url):
        parts = urlsplit(url)
        check(parts.hostname and not parts.username and not parts.password
              and (parts.scheme == "https"
                   or (parts.scheme == "http" and parts.hostname in ("localhost", "127.0.0.1", "::1"))),
              "designated RPC must use HTTPS or loopback HTTP")
        self.url = url
        self.opener = build_opener(NoRedirect())

    def __call__(self, method, *params):
        body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).encode()
        request = Request(self.url, data=body, headers={"Content-Type": "application/json"})
        with self.opener.open(request, timeout=15) as response:
            check(response.geturl() == self.url, "designated RPC redirected")
            raw = response.read(4 * 1024 * 1024 + 1)
        check(len(raw) <= 4 * 1024 * 1024, "RPC response too large")
        value = parse(raw)
        check(value.get("jsonrpc") == "2.0" and value.get("id") == 1
              and "error" not in value and value.get("result") is not None, f"{method} failed")
        return value["result"]


RED = frozenset((1,3,5,7,9,12,14,16,18,19,21,23,25,27,30,32,34,36))


def odds(kind, selection, pocket):
    check(type(kind) is int and type(selection) is int and type(pocket) is int
          and 0 <= pocket <= 36 and 1 <= kind <= 9, "invalid roulette terms")
    check((kind == 1 and 0 <= selection <= 36) or
          (kind in (8,9) and 1 <= selection <= 3) or
          (2 <= kind <= 7 and selection == 0), "invalid roulette selection")
    if kind == 1:
        return 36, pocket == selection
    wins = (pocket in RED, pocket not in RED, pocket % 2 == 0, pocket % 2 == 1,
            pocket <= 18, pocket >= 19, (pocket-1)//12+1 == selection,
            (pocket-1)%3+1 == selection)
    return (3 if kind >= 8 else 2), pocket != 0 and wins[kind-2]


def abi_word(n):
    return f"{n:064x}"


def verify(manifest, required_contracts, trust, rpc):
    evidence, chain, ids = (manifest[k] for k in ("verification", "chain", "ids"))
    contracts = manifest["contracts"]
    check(type(trust["chainId"]) is int and chain["id"] == trust["chainId"] == quantity(rpc("eth_chainId")),
          "chain ID mismatch")
    check(chain["rpcUrl"] == trust["rpcUrl"], "RPC differs from designated endpoint")
    check(manifest["promotion"]["sourceCommit"] == trust["sourceCommit"], "source commit mismatch")
    genesis = hash_field(trust["genesisHash"])
    check(genesis == hash_field(evidence["genesisHash"])
          == hash_field(rpc("eth_getBlockByNumber", "0x0", False)["hash"]), "genesis mismatch")
    checkpoint = evidence["checkpoint"]
    number, block_hash = checkpoint["number"], hash_field(checkpoint["hash"])
    check(type(number) is int and number > 0, "invalid checkpoint height")
    pinned = {"blockHash": block_hash, "requireCanonical": True}

    def canonical(height, expected):
        block = rpc("eth_getBlockByNumber", hex(height), False)
        check(quantity(block["number"]) == height and hash_field(block["hash"]) == expected,
              "canonical block mismatch")

    def finalized():
        tip = rpc("eth_getBlockByNumber", "finalized", False)
        height = quantity(tip["number"])
        check(height >= number, "checkpoint is not finalized")
        canonical(height, hash_field(tip["hash"]))
        canonical(number, block_hash)

    def receipt(tx, minimum=0):
        tx = hash_field(tx)
        result = rpc("eth_getTransactionReceipt", tx)
        height = quantity(result["blockNumber"])
        check(result["status"] == "0x1" and hash_field(result["transactionHash"]) == tx
              and minimum <= height <= number, "receipt failed or lies outside checkpoint")
        canonical(height, hash_field(result["blockHash"]))
        return height, result

    finalized()
    names = (*required_contracts, *EXTRA)
    if hex_field(contracts["asset"], 20) != ZERO:
        names += ("asset",)
    addresses = {key: hex_field(contracts[key], 20) for key in names}
    check(ZERO not in addresses.values() and len(set(addresses.values())) == len(names),
          "duplicate or zero runtime address")
    runtime, deploy = evidence["runtimeHashes"], evidence["deploymentReceipts"]
    predeploys = trust.get("genesisPredeploys", {})
    check(set(predeploys) <= set(names) - {"roulette", "rouletteView"}, "unexpected genesis predeploy")
    check(set(runtime) == set(names) and set(deploy) == set(names) - set(predeploys),
          "runtime or deployment inventory differs")
    deployment_height = 0
    for name, address in addresses.items():
        code = rpc("eth_getCode", address, pinned)
        check(isinstance(code, str) and re.fullmatch(r"0x(?:[0-9a-fA-F]{2})+", code)
              and keccak(code.lower()) == hash_field(runtime[name]), f"{name}: runtime hash mismatch")
        if name in predeploys:
            expected = predeploys[name]
            genesis_code = rpc("eth_getCode", address, {"blockHash": genesis, "requireCanonical": True})
            check(hex_field(expected["address"], 20) == address and genesis_code == code
                  and hash_field(expected["runtimeHash"]) == hash_field(runtime[name]),
                  f"{name}: genesis predeploy mismatch")
            continue
        height, result = receipt(deploy[name])
        check(result["to"] is None and hex_field(result["contractAddress"], 20) == address,
              f"{name}: wrong deployment receipt")
        if name in ("roulette", "rouletteView"):
            check(hex_field(result["from"], 20) == hex_field(manifest["promotion"]["deployer"], 20),
                  f"{name}: wrong deployer")
        deployment_height = max(deployment_height, height)

    def word(key):
        return hex_field(contracts[key], 20)[2:].rjust(64, "0")

    def read(name, method, arg="", width=1):
        data = keccak(method)[:10] + arg.removeprefix("0x")
        raw = hex_field(rpc("eth_call", {"to": addresses[name], "data": data}, pinned), width * 32)[2:]
        return [raw[i:i + 64] for i in range(0, len(raw), 64)]

    graph = {
        "roulette": {"wagerRegistry": "betRegistry", "randomnessRouter": "randomnessRouter"},
        "rouletteView": {"roulette": "roulette", "wagerRegistry": "betRegistry", "randomnessRouter": "randomnessRouter"},
        "wagerRouter": {"betRegistry": "betRegistry", "authorization": "betAuthorization", "vault": "vault",
                        "accessPolicy": "accessPolicy", "games": "games", "modules": "modules", "operators": "operators",
                        "profiles": "profiles", "riskManager": "riskManager", "economics": "economics", "asset": "asset"},
        "settlementEngine": {"registry": "betRegistry", "authorization": "betAuthorization", "vault": "vault",
                             "riskManager": "riskManager", "economics": "economics", "asset": "asset"},
        "randomnessRouter": {"wagerRegistry": "betRegistry", "authorization": "betAuthorization",
                             "profileRegistry": "profiles", "canonicalRouter": "canonicalRandomnessRouter",
                             "canonicalRegistry": "canonicalRandomnessRegistry"},
        "canonicalRandomnessRegistry": {"randomnessRouter": "canonicalRandomnessRouter"},
        "canonicalRandomnessRouter": {"randomnessRegistry": "canonicalRandomnessRegistry"},
        "games": {"modules": "modules", "profiles": "profiles", "authorization": "betAuthorization"},
        "vault": {"asset": "asset", "authorization": "betAuthorization"},
        "economics": {"asset": "asset", "operators": "operators", "authorization": "betAuthorization"},
        "riskManager": {"profileRegistry": "profiles", "authorization": "betAuthorization"},
        "betRegistry": {"authorization": "betAuthorization"},
        "accessPolicy": {"profileRegistry": "profiles", "authorization": "betAuthorization"},
    }
    for name, bindings in graph.items():
        for getter, target in bindings.items():
            check(read(name, getter + "()")[0] == word(target), f"{name}.{getter}: binding mismatch")

    version = hash_field(ids["gameVersionId"])
    for name in ("wagerRouter", "settlementEngine"):
        check(read(name, "rouletteResolver(bytes32)", version)[0] == word("roulette"),
              f"{name}: resolver mismatch")
    for name, identity in (("roulette", "RouletteV1420"), ("rouletteView", "RouletteV1View420")):
        label = identity.encode()
        encoded = read(name, "systemName()", width=3)
        check(encoded == [f"{32:064x}", f"{len(label):064x}", label.hex().ljust(64, "0")]
              and int(read(name, "protocolVersion()")[0], 16) == 1, f"{name}: runtime identity mismatch")
    for key in ("gameId", "gameVersionId", "rulesetId"):
        check(read("roulette", key + "()")[0] == hash_field(ids[key])[2:], f"Roulette {key} mismatch")
    for name in ("vault", "wagerRouter", "settlementEngine"):
        check(read(name, "vaultId()")[0] == hash_field(ids["vaultId"])[2:], f"{name}: vault ID mismatch")

    game = read("games", "getGame(bytes32)", version, 14)
    game_keys = ("gameId", "gameVersionId", "moduleVersionId", "rulesetId", *PROFILES)
    check(game[:8] == [hash_field(ids[key])[2:] for key in game_keys]
          and [int(game[i], 16) for i in (12, 13)] == [2, 1], "active game mismatch")
    module = read("modules", "getModule(bytes32)", hash_field(ids["moduleVersionId"]), 8)
    check(module[1:3] == [game[2], word("roulette")] and module[4] == hash_field(runtime["roulette"])[2:]
          and [int(module[i], 16) for i in (6, 7)] == [2, 1], "approved module mismatch")
    for key in PROFILES:
        check(int(read("profiles", "isActive(bytes32)", hash_field(ids[key]))[0], 16) == 1,
              f"inactive {key}")
    check(int(read("operators", "isActive(bytes32)", hash_field(ids["operatorId"]))[0], 16) == 1,
          "inactive operator")
    check(read("randomnessRouter", "canonicalProfile(bytes32)", hash_field(ids["randomnessProfileId"]))[0]
          == hash_field(ids["canonicalRandomnessProfileId"])[2:], "canonical randomness profile mismatch")

    smokes = evidence["wagerReceipts"]
    check(isinstance(smokes, list) and len(smokes) == 3, "exactly three wager receipt pairs required")
    wagers, transactions = set(), set()
    for smoke in smokes:
        wager = hash_field(smoke["wagerId"])
        place, settle = (hash_field(smoke[key]) for key in ("placeTx", "settleTx"))
        check(wager not in wagers and place != settle and not transactions.intersection({place, settle}),
              "duplicate smoke wager or transaction")
        wagers.add(wager)
        transactions.update((place, settle))
        bn, accepted = receipt(place, deployment_height)
        sn, settled = receipt(settle, bn)
        check(sn > bn or quantity(settled["transactionIndex"]) > quantity(accepted["transactionIndex"]),
              "settlement precedes placement")
        event_data = {}
        for result, name, event in (
            (accepted, "wagerRouter", "WagerAcceptanceCompleted(bytes32,address,bytes32,bytes32,uint256,uint256,uint256,uint256)"),
            (settled, "settlementEngine", "SettlementCompleted(bytes32,uint8,uint256,uint256)"),
        ):
            topic = keccak(event)
            matches = [log for log in result["logs"]
                       if log["address"].lower() == addresses[name] and log["topics"][:2] == [topic, wager]
                       and log["blockHash"].lower() == result["blockHash"].lower()
                       and log["transactionHash"].lower() == result["transactionHash"].lower()
                       and log.get("removed") is False]
            check(len(matches) == 1, f"{name}: smoke event missing or duplicated")
            event_data[name] = matches[0]
            if name == "wagerRouter":
                check(len(matches[0]["topics"]) == 4 and matches[0]["topics"][3] == version,
                      "smoke game version mismatch")
            else:
                data = hex_field(matches[0]["data"], 96)
                check(int(data[2:66], 16) in (1, 3), "smoke settlement must be WIN or LOSS")
        record = read("betRegistry", "getWager(bytes32)", wager, 18)
        check(record[0] == wager[2:] and record[2:6] ==
              [hash_field(ids["operatorId"])[2:], game[0], game[1], word("asset")],
              "smoke wager registry identity mismatch")
        kind, selection = smoke["kind"], smoke["selection"]
        multiplier, _ = odds(kind, selection, 0)
        stake, cap = int(record[6],16), int(record[7],16)
        check(stake > 0 and cap == stake * multiplier, "canonical gross cap mismatch")
        check(record[9:15] == [hash_field(ids["vaultId"])[2:],
              *[hash_field(ids[k])[2:] for k in PROFILES], game[3]]
              and int(record[17],16) == 3, "terminal wager bindings mismatch")
        terms = abi_word(kind) + abi_word(selection)
        expected_hash = keccak("0x" + keccak("420.BET.ROULETTE.V1.PARAMS")[2:] +
                               game[1] + game[3] + terms)
        check(record[8] == expected_hash[2:], "wager terms hash mismatch")
        root = hash_field("0x" + read("randomnessRouter", "rootOf(bytes32)", wager)[0])
        pocket = int(keccak("0x" + keccak("420.BET.ROULETTE.V1.SPIN")[2:] +
                            wager[2:] + game[1] + game[3] + root[2:]),16) % 37
        _, won = odds(kind, selection, pocket)
        outcome, gross = (3, cap) if won else (1, 0)
        resolved = read("roulette", "resolve(bytes32,(uint8,uint8))", wager+terms, 8)
        check(resolved == [wager[2:], abi_word(pocket), abi_word(kind), abi_word(selection),
                           abi_word(outcome), abi_word(gross), expected_hash[2:], root[2:]],
              "resolver pocket or payout replay mismatch")
        terminal = read("betRegistry", "getSettlement(bytes32)", wager, 4)
        check(terminal[:3] == [wager[2:], abi_word(outcome), abi_word(gross)],
              "registry terminal payout mismatch")
        accepted_log = event_data["wagerRouter"]
        acceptance = hex_field(accepted_log["data"], 160)[2:]
        check(accepted_log["topics"][2][2:].lower() == record[1]
              and acceptance[:256] == record[9]+record[6]+record[7]+abi_word(cap-stake),
              "acceptance stake or reserve mismatch")
        settlement = hex_field(event_data["settlementEngine"]["data"],96)[2:]
        check(settlement[:128] == abi_word(outcome)+abi_word(gross),
              "settlement event payout mismatch")
    finalized()
    return {"chainId": chain["id"], "genesisHash": genesis,
            "checkpoint": {"number": number, "hash": block_hash}, "verifiedWagers": len(wagers)}


def promote(path, signature, key, trust_path, validate, required_contracts):
    raw = path.read_bytes()
    trust = parse(trust_path.read_bytes())
    verify_signature(raw, signature, key)
    manifest = parse(raw)
    validate(manifest)
    verified = verify(manifest, required_contracts, trust, Rpc(trust["rpcUrl"]))
    return {"status": "VERIFIED", "sourceCommit": manifest["promotion"]["sourceCommit"],
            "manifestSHA256": hashlib.sha256(raw).hexdigest(), **verified}
