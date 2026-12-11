#!/usr/bin/env python3
"""Local qualification of the signed-checkpoint release gate."""
import copy
import hashlib
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from roulette_release_evidence import EXTRA, PROFILES, ZERO, odds, abi_word, parse, verify, verify_signature

BASE = ("roulette", "rouletteView", "wagerRouter", "randomnessRouter", "settlementEngine",
        "betRegistry", "accessPolicy", "vault", "betAuthorization")
NAMES = BASE + EXTRA


def h(number, size=32):
    return "0x" + number.to_bytes(size, "big").hex()


def fake_keccak(value):
    # A deterministic stand-in for routing mocked selectors only.
    return "0x" + hashlib.sha256(value.encode()).hexdigest()


class CheckpointTest(unittest.TestCase):
    def setUp(self):
        self.checkpoint = h(200)
        self.genesis = h(201)
        self.code = "0x6000"
        self.contracts = {key: h(i, 20) for i, key in enumerate(NAMES, 1)}
        self.contracts["asset"] = ZERO
        self.ids = {key: h(i) for i, key in enumerate(
            ("gameId", "gameVersionId", "rulesetId", "operatorId", "moduleVersionId",
             *PROFILES, "canonicalRandomnessProfileId", "vaultId"), 100)}
        self.trust = {"chainId": 42001, "rpcUrl": "http://127.0.0.1:8545",
                      "sourceCommit": "1" * 40, "genesisHash": self.genesis}
        self.receipts = {}
        self.address = h(255, 20)
        deploys = {}
        for i, name in enumerate(NAMES, 300):
            deploys[name] = h(i)
            self.receipts[h(i)] = self.make_receipt(h(i), 1, None, self.contracts[name])
        smokes = []
        for i in range(400, 406, 2):
            wager = h(i+10)
            smokes.append({"wagerId": wager, "placeTx": h(i), "settleTx": h(i+1), "kind": 1, "selection": 0})
            pocket, outcome, gross, _ = self.replay(wager)
            self.receipts[h(i)] = self.make_receipt(h(i), 2, None, None)
            self.receipts[h(i+1)] = self.make_receipt(h(i+1), 3, None, None)
            for tx, emitter, event, tail, data in (
                (h(i), "wagerRouter",
                 "WagerAcceptanceCompleted(bytes32,address,bytes32,bytes32,uint256,uint256,uint256,uint256)",
                 [h(255), self.ids["gameVersionId"]], self.ids["vaultId"] + h(1)[2:] + h(36)[2:] + h(35)[2:] + h(i)[2:]),
                (h(i+1), "settlementEngine", "SettlementCompleted(bytes32,uint8,uint256,uint256)",
                 [], h(outcome) + h(gross)[2:] + h(35)[2:]),
            ):
                r = self.receipts[tx]
                r["logs"] = [{"address": self.contracts[emitter], "topics": [fake_keccak(event), wager, *tail],
                              "transactionHash": tx, "blockHash": r["blockHash"], "removed": False, "data": data}]
        self.manifest = {"chain": {"id": 42001, "rpcUrl": self.trust["rpcUrl"]}, "ids": self.ids,
                         "contracts": self.contracts, "promotion": {"sourceCommit": "1"*40, "deployer": self.address},
                         "verification": {"genesisHash": self.genesis,
                                          "checkpoint": {"number": 4, "hash": self.checkpoint},
                                          "runtimeHashes": dict.fromkeys(NAMES, fake_keccak(self.code)),
                                          "deploymentReceipts": deploys, "wagerReceipts": smokes}}
        self.height = 4
        self.broken_binding = False
        self.selectors = {}
        for getter in ("authorization", "asset", "vault", "wagerRegistry", "betRegistry", "registry",
                       "randomnessRouter", "roulette", "accessPolicy", "games", "modules", "operators",
                       "profiles", "riskManager", "economics", "profileRegistry", "canonicalRouter",
                       "canonicalRegistry", "randomnessRegistry", "protocolVersion", "systemName", "gameId",
                       "gameVersionId", "rulesetId", "vaultId"):
            self.selectors[fake_keccak(getter+"()")[:10]] = getter
        for getter in ("rouletteResolver", "getGame", "getModule", "getWager", "isActive", "canonicalProfile", "rootOf", "getSettlement"):
            self.selectors[fake_keccak(getter+"(bytes32)")[:10]] = getter

        self.selectors[fake_keccak("resolve(bytes32,(uint8,uint8))")[:10]] = "resolve"

    def replay(self, wager):
        ids=self.ids
        root=h(9999)
        terms=abi_word(1)+abi_word(0)
        commitment=fake_keccak("0x"+fake_keccak("420.BET.ROULETTE.V1.PARAMS")[2:]+ids["gameVersionId"][2:]+ids["rulesetId"][2:]+terms)
        pocket=int(fake_keccak("0x"+fake_keccak("420.BET.ROULETTE.V1.SPIN")[2:]+wager[2:]+ids["gameVersionId"][2:]+ids["rulesetId"][2:]+root[2:]),16)%37
        return pocket, 3 if pocket==0 else 1, 36 if pocket==0 else 0, commitment

    def block_hash(self, number):
        return {0: self.genesis, 4: self.checkpoint}.get(number, h(500+number))

    def make_receipt(self, tx, height, to, address):
        return {"status":"0x1", "transactionHash":tx, "blockNumber":hex(height),
                "blockHash":self.block_hash(height), "to":to, "contractAddress":address,
                "from":self.address, "logs":[]}

    def rpc(self, method, *args):
        if method == "eth_chainId":
            return hex(self.trust["chainId"])
        if method == "eth_getBlockByNumber":
            n = self.height if args[0] == "finalized" else int(args[0], 16)
            return {"number":hex(n), "hash":self.block_hash(n)}
        if method == "eth_getTransactionReceipt":
            return self.receipts[args[0]]
        if method == "eth_getCode":
            self.assertIn(args[-1], ({"blockHash": self.checkpoint, "requireCanonical": True},
                                    {"blockHash": self.genesis, "requireCanonical": True}))
            return self.code
        self.assertEqual(args[-1], {"blockHash": self.checkpoint, "requireCanonical": True})
        self.assertEqual(method, "eth_call")
        req = args[0]
        getter = self.selectors[req["data"][:10]]
        key = next(k for k, v in self.contracts.items() if v == req["to"])
        addr = lambda name: h(int(self.contracts[name],16))
        if getter in self.ids:
            return self.ids[getter]
        if getter in ("protocolVersion", "isActive"):
            return h(1)
        if getter == "systemName":
            label = {"roulette": "RouletteV1420", "rouletteView": "RouletteV1View420"}[key].encode()
            return h(32) + h(len(label))[2:] + label.hex().ljust(64, "0")
        if getter == "canonicalProfile":
            return self.ids["canonicalRandomnessProfileId"]
        if getter == "getGame":
            fields = [self.ids[n] for n in ("gameId","gameVersionId","moduleVersionId","rulesetId",*PROFILES)]
            fields += [h(0)] * 4 + [h(2), h(1)]
        elif getter == "getModule":
            fields = [h(0), self.ids["moduleVersionId"], addr("roulette"), h(0),
                      fake_keccak(self.code), h(0), h(2), h(1)]
        elif getter in ("getWager","getSettlement","resolve","rootOf"):
            wager="0x"+req["data"][10:74]
            pocket,outcome,gross,commitment=self.replay(wager)
            if getter=="rootOf": return h(9999)
            if getter=="getSettlement": fields=[wager,h(outcome),h(gross),h(3)]
            elif getter=="resolve": fields=[wager,h(pocket),h(1),h(0),h(outcome),h(gross),commitment,h(9999)]
            else:
                fields=[wager,h(255),self.ids["operatorId"],self.ids["gameId"],self.ids["gameVersionId"],h(0),
                        h(1),h(36),commitment,self.ids["vaultId"],*[self.ids[k] for k in PROFILES],
                        self.ids["rulesetId"],h(1),h(99),h(3)]
        else:
            names = {"authorization":"betAuthorization","wagerRegistry":"betRegistry","registry":"betRegistry",
                     "profileRegistry":"profiles","rouletteResolver":"roulette","canonicalRouter":"canonicalRandomnessRouter",
                     "canonicalRegistry":"canonicalRandomnessRegistry","randomnessRegistry":"canonicalRandomnessRegistry"}
            target = names.get(getter,getter)
            if key == "canonicalRandomnessRegistry" and getter == "randomnessRouter":
                target = "canonicalRandomnessRouter"
            if self.broken_binding and key == "rouletteView" and getter == "roulette":
                target = "vault"
            return addr(target)
        return "0x" + "".join(x[2:] for x in fields)

    def verify(self):
        with patch("roulette_release_evidence.keccak", fake_keccak):
            return verify(self.manifest, BASE, self.trust, self.rpc)

    def test_valid_finalized_evidence(self):
        self.assertEqual(self.verify()["verifiedWagers"], 3)

    def test_trusted_genesis_predeploy(self):
        name = "canonicalRandomnessRegistry"
        del self.manifest["verification"]["deploymentReceipts"][name]
        self.trust["genesisPredeploys"] = {name: {"address": self.contracts[name],
                                                  "runtimeHash": fake_keccak(self.code)}}
        self.assertEqual(self.verify()["verifiedWagers"], 3)
        self.trust["genesisPredeploys"][name]["runtimeHash"] = h(999)
        with self.assertRaisesRegex(ValueError, "genesis predeploy mismatch"):
            self.verify()

    def test_replaced_checkpoint(self):
        self.manifest["verification"]["checkpoint"]["hash"] = h(999)
        with self.assertRaisesRegex(ValueError, "canonical block mismatch"):
            self.verify()

    def test_nonfinal_checkpoint(self):
        self.height = 3
        with self.assertRaisesRegex(ValueError, "not finalized"):
            self.verify()

    def test_wrong_genesis(self):
        self.genesis = h(999)
        with self.assertRaisesRegex(ValueError, "genesis mismatch"):
            self.verify()

    def test_runtime_mismatch(self):
        self.manifest["verification"]["runtimeHashes"]["roulette"] = h(999)
        with self.assertRaisesRegex(ValueError, "runtime hash mismatch"):
            self.verify()

    def test_deployment_receipt_mismatch(self):
        self.receipts[h(300)]["contractAddress"] = self.contracts["vault"]
        with self.assertRaisesRegex(ValueError, "wrong deployment receipt"):
            self.verify()

    def test_replaced_block_or_failed_receipt(self):
        self.receipts[h(400)]["blockHash"] = h(999)
        with self.assertRaisesRegex(ValueError, "canonical block mismatch"):
            self.verify()
        self.receipts[h(400)]["status"] = "0x0"
        with self.assertRaisesRegex(ValueError, "receipt failed"):
            self.verify()

    def test_immutable_binding_mismatch(self):
        self.broken_binding = True
        with self.assertRaisesRegex(ValueError, "binding mismatch"):
            self.verify()

    def test_reused_smoke(self):
        smokes = self.manifest["verification"]["wagerReceipts"]
        smokes[1] = copy.deepcopy(smokes[0])
        with self.assertRaisesRegex(ValueError, "duplicate smoke"):
            self.verify()

    def test_every_european_selection(self):
        for kind in range(1,10):
            selections=range(37) if kind==1 else range(1,4) if kind>=8 else (0,)
            for selection in selections:
                outcomes=[odds(kind,selection,p) for p in range(37)]
                self.assertEqual(sum(m for m,win in outcomes if win),36)
                self.assertEqual(sum(win for _,win in outcomes),1 if kind==1 else 12 if kind>=8 else 18)
                self.assertEqual(outcomes[0][1],kind==1 and selection==0)

    def test_replay_rejects_wrong_terms(self):
        self.manifest["verification"]["wagerReceipts"][0]["selection"]=1
        with self.assertRaisesRegex(ValueError,"terms hash mismatch"):
            self.verify()

    def test_replay_rejects_wrong_event_payout(self):
        event=self.receipts[h(401)]["logs"][0]
        event["data"]=h(3)+h(999)[2:]+h(35)[2:]
        with self.assertRaisesRegex(ValueError,"settlement event payout mismatch"):
            self.verify()

    def test_exact_bytes_and_pinned_signer(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            key, pub, proof, raw = [root / name for name in ("priv.pem", "pub.pem", "sig", "manifest")]
            raw.write_bytes(b'{"release":true}')
            subprocess.run(["openssl","genpkey","-algorithm","ED25519","-out",key],check=True)
            subprocess.run(["openssl","pkey","-in",key,"-pubout","-out",pub],check=True)
            subprocess.run(["openssl","pkeyutl","-sign","-rawin","-inkey",key,"-in",raw,"-out",proof],check=True)
            verify_signature(raw.read_bytes(), proof, pub)
            with self.assertRaisesRegex(ValueError, "signature rejected"):
                verify_signature(raw.read_bytes()+b"\n", proof, pub)
            with self.assertRaisesRegex(ValueError, "duplicate JSON key"):
                parse(b'{"release":true,"release":false}')


if __name__ == "__main__":
    unittest.main()
