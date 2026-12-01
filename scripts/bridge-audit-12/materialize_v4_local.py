#!/usr/bin/env python3
"""Materialize the 14 retained Genesis residents on owned, disposable V4 EVMs.

Historical V3 is never modified. The unsigned source candidate cannot authorize
a network release. All runtime/storage values come from real constructors.
"""
import argparse
import gzip
import hashlib
import json
import subprocess
from pathlib import Path

from eth_abi import encode, decode
from eth_hash.auto import keccak
import qualify_v2 as legacy
import materialize_residents as retained

p = legacy.p
r = legacy.r
v = legacy.v
ROOT = p.ROOT
V3_DIR = ROOT / "contracts/artifacts/genesis-residents/v3"
V4_FILE = ROOT / "contracts/config/candidates/genesis-config-commitment-v4-unsigned.json"
ZERO = "0x" + "00" * 20

def require(ok, msg):
    if not ok:
        raise ValueError(msg)

def read(path):
    return json.loads(path.read_bytes())

def hashcode(code):
    return "0x" + keccak(bytes.fromhex(code.removeprefix("0x"))).hex()

def load_authority():
    subprocess.run(["python3", str(ROOT / "scripts/verify-genesis-v4-authority-history.py")], check=True)
    authority = read(V4_FILE)
    require(authority["status"] == "UNAPPROVED_NOT_FOR_GENESIS_EXECUTION", "V4 not an unsigned local candidate")
    require(authority["commitmentPayload"]["domain"] == "420/GENESIS/CONFIG/V4", "V4 domain mismatch")
    return authority

def compare_runtime(name, artifact, prior, observed, old_hash, new_hash):
    deployed = artifact.get("evm", artifact)["deployedBytecode"]
    template = bytearray.fromhex(deployed["object"].removeprefix("0x"))
    actual = bytearray.fromhex(observed[2:])
    previous = bytearray.fromhex(prior[2:])
    require(len(template) == len(actual) == len(previous), name + ": runtime length drift")
    expected = bytearray(previous)
    refs = deployed["immutableReferences"]
    old_word, new_word = bytes.fromhex(old_hash[2:]), bytes.fromhex(new_hash[2:])
    changed = 0
    occupied = set()
    values = {}
    for identifier, locations in refs.items():
        words = []
        for loc in locations:
            start, size = loc["start"], loc["length"]
            require(size == 32 and 0 <= start <= len(actual)-size and not occupied.intersection(range(start,start+size)), name + ": invalid immutable reference")
            occupied.update(range(start,start+size))
            words.append(bytes(actual[start:start+size]).hex())
            if previous[start:start+size] == old_word:
                expected[start:start+size] = new_word
                changed += 1
            template[start:start+size] = bytes(size)
        require(len(set(words)) == 1, name + ": immutable occurrences disagree")
        values[identifier] = "0x" + words[0]
    normalized = bytearray(actual)
    for pos in occupied:
        normalized[pos] = 0
    require(changed > 0, name + ": V3 authority word not found")
    require(normalized == template, name + ": fresh executable template mismatch")
    require(actual == expected, name + ": V4 changed bytes outside declared Genesis immutables")
    return values

def run(package, output, anvil):
    authority = load_authority()
    cfg = authority["genesisConfigHash"]
    gov = authority["commitmentPayload"]["governanceTimelock"]
    registry = authority["commitmentPayload"]["protocolRegistry"]
    old_manifest = read(V3_DIR / "manifest.json")
    old_hash = old_manifest["genesis_config_hash"]
    old_bytes = gzip.decompress((V3_DIR / "contracts.json.gz").read_bytes())
    require(hashlib.sha256(old_bytes).hexdigest() == old_manifest["bundle_content_sha256"], "V3 resident evidence corruption")
    prior = json.loads(old_bytes)
    names = list(v.s.FROZEN) + list(v.pay.RESIDENTS) + ["VerifiedGateway420"]
    require(len(names) == 14 and set(names) == set(prior) == set(old_manifest["residents"]), "resident inventory drift")
    compiler = v.pay.compiler_record()
    bridge_manifest = read(package / "manifest.json")
    bridge_inputs = read(package / "compiler-input.json")
    require("0.8.24+commit.e11b9ed9" in bridge_manifest["compiler"], "bridge compiler mismatch")
    require(bridge_inputs["settings"] == bridge_manifest["settings"], "bridge settings drift")
    for path, source in bridge_inputs["sources"].items():
        require(source["content"] == (ROOT / path).read_text(), "bridge source drift: " + path)
    output.mkdir(parents=True, exist_ok=False)
    node = r.Node(anvil, output / "anvil.log")
    payloads, receipts = {}, {}
    try:
        node.ready()
        sender = node.rpc("eth_accounts", [])[0]
        args = [gov, registry, bytes.fromhex(cfg[2:])]
        def forge_artifact(name):
            return read(ROOT / "contracts/out" / (name + ".sol") / (name + ".json"))
        def bridge_artifact(name):
            artifact = read(package / "artifacts" / (name + ".json"))
            record, = (row for row in bridge_manifest["contracts"] if row["name"] == name)
            require(p.sha(p.dump(artifact).encode()) == record["artifact_sha256"], "bridge artifact mismatch: " + name)
            return artifact
        def deploy(artifact, types, values):
            data = artifact.get("evm", artifact)["bytecode"]["object"]
            receipt = node.transact(sender, "0x" + data.removeprefix("0x") + encode(types, values).hex())
            addr = receipt["contractAddress"]
            return receipt, addr, node.rpc("eth_getCode", [addr, "latest"])
        _, reg, code = deploy(bridge_artifact("ProtocolRegistry"), ["address"], [gov])
        node.rpc("anvil_setCode", [registry, code])
        require(decode(["address"], node.call(registry, "governanceTimelock()"))[0] == gov, "Registry governance drift")
        executor_raw = forge_artifact("CanonicalSwapExecutor420")
        _, executor, executor_code = deploy(executor_raw, ["address","address","bytes32"], args)
        require(node.call(executor, "genesisConfigHash()") == args[2], "executor V4 mismatch")
        pay = {x["contract"]:x for x in read(v.pay.PACKAGE)["residents"]}
        for name in names:
            types, values = ["address","address","bytes32"], list(args)
            raw = bridge_artifact(name) if name == "VerifiedGateway420" else forge_artifact(name)
            if name in ("CanonicalSettlementAdapter420", "VerifiedGateway420"):
                types.append("address")
                values.append(executor if name == "CanonicalSettlementAdapter420" else ZERO)
            receipt, addr, code = deploy(raw, types, values)
            previous = prior[name]
            require(hashcode(previous["runtime_bytecode"]) == old_manifest["residents"][name]["runtime_code_hash"], name + ": V3 runtime evidence mismatch")
            immutables = compare_runtime(name, raw, previous["runtime_bytecode"], code, old_hash, cfg)
            for signature, expected in (("registry()",registry),("governanceTimelock()",gov)):
                require(decode(["address"],node.call(addr,signature))[0] == expected, name + ": " + signature)
            require(node.call(addr,"genesisConfigHash()") == args[2], name + ": V4 getter mismatch")
            for candidate, expected in ((args[2],1),(bytes.fromhex(old_hash[2:]),0),(bytes(32),0)):
                require(int.from_bytes(node.call(addr,"assertGenesisConfiguration(bytes32)",["bytes32"],[candidate]),"big") == expected, name + ": stale configuration accepted")
            slots, checked = {}, {}
            for item in raw["storageLayout"]["storage"]:
                slot = int(item["slot"])
                value = int(node.rpc("eth_getStorageAt",[addr,hex(slot),"latest"]),16)
                expected = int(executor,16) if name == "CanonicalSettlementAdapter420" and item["label"] == "swapExecutor" else 0
                require(value == expected, name + ": constructor storage mismatch " + item["label"])
                checked[hex(slot)] = "0x" + value.to_bytes(32,"big").hex()
                if value:
                    slots[hex(slot)] = checked[hex(slot)]
            fixed = old_manifest["residents"][name]["address"]
            if name in v.s.FROZEN:
                state = v.s.build_state(name, read(v.s.ARTIFACT_DIR / (name+".json")), fixed, cfg)
                require(code == state["runtimeBytecode"] and not slots, name + ": Swap state mismatch")
            elif name != "VerifiedGateway420":
                require(code == v.pay.materialize(name,raw,cfg)[0], name + ": Pay materialization mismatch")
                require(node.call(addr,"componentId()") == keccak(pay[name]["component_id_preimage"].encode()), name + ": Pay component drift")
            if name == "CanonicalSettlementAdapter420":
                require(decode(["address"],node.call(addr,"swapExecutor()"))[0] == executor, "adapter executor mismatch")
            target = fixed or addr
            if fixed:
                node.rpc("anvil_setCode",[fixed,code])
                for slot,value in slots.items():
                    node.rpc("anvil_setStorageAt",[fixed,slot,value])
                require(node.rpc("eth_getCode",[fixed,"latest"]) == code and node.call(fixed,"genesisConfigHash()") == args[2], name + ": local fixed materialization mismatch")
                for slot,value in checked.items():
                    require(node.rpc("eth_getStorageAt",[fixed,slot,"latest"]) == value, name + ": fixed storage mismatch")
            if name == "VerifiedGateway420":
                require(decode(["address"],node.call(target,"verifier()"))[0] == ZERO and node.call(target,"qualificationId()") == bytes(32), "gateway unexpectedly active")
            component = node.call(target,"componentId()")
            require(node.call(registry,"component(bytes32)",["bytes32"],[component])[:32] == bytes(32), name + ": unexpected Registry registration")
            action = {"GenesisDEXFactory":"setPoolImplementation(address)","CanonicalSettlementAdapter420":"setSwapExecutor(address)"}.get(name)
            if action:
                for caller,error in ((sender,"Unauthorized()"),(gov,"InactiveComponent(bytes32)")):
                    try:
                        node.call(target,action,["address"],[executor],sender=caller)
                    except ValueError as exc:
                        require(keccak(error.encode())[:4].hex() in str(exc), name + ": wrong governance denial")
                    else:
                        raise ValueError(name + ": unauthorized governance action")
            constructor = [gov,registry,cfg]
            if name == "CanonicalSettlementAdapter420":
                constructor.append({"registry_component":"CanonicalSwapExecutor420","local_address":executor,"local_runtime_hash":hashcode(executor_code)})
            elif name == "VerifiedGateway420":
                constructor.append(ZERO)
            evm = raw.get("evm",raw)
            payloads[name] = {"address":fixed,"constructor_arguments":constructor,"immutable_values":immutables,
                "runtime_bytecode":code,"runtime_code_hash":hashcode(code),"constructor_storage":slots,
                "checked_storage":checked,"compiler_artifact":{"abi":raw["abi"],"bytecode":evm["bytecode"],
                "deployedBytecode":evm["deployedBytecode"],"storageLayout":raw["storageLayout"]}}
            receipts[name] = receipt
        inventory = retained.constructor_inventory(p.namespace(),payloads)
        manifest = {"schema":"420-genesis-resident-v4-local-v1","configuration_version":"v4-unsigned-local",
            "genesis_config_hash":cfg,"authority_inputs":authority["commitmentPayload"]["authorityInputs"],
            "compiler":compiler,"constructor_inventory":inventory,
            "residents":{n:{"address":row["address"],"runtime_code_hash":row["runtime_code_hash"],
                "constructor_arguments":row["constructor_arguments"]} for n,row in sorted(payloads.items())},
            "bundle_content_sha256":hashlib.sha256((json.dumps(payloads,sort_keys=True,separators=(",",":"))+"\n").encode()).hexdigest(),
            "local_chain_id":31337,"live_deployment_allowed":False,"production_approvals":[]}
        p.write(output/"manifest.json",manifest)
        (output/"contracts.json").write_text(json.dumps(payloads,sort_keys=True,separators=(",",":"))+"\n")
        p.write(output/"constructor-receipts.json",receipts)
        print(json.dumps({"local_only":True,"count":len(payloads),"genesis_config_hash":cfg}))
    finally:
        node.close()

if __name__ == "__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bridge-package",type=Path,required=True)
    parser.add_argument("--output",type=Path,required=True)
    parser.add_argument("--anvil",required=True)
    a=parser.parse_args()
    run(a.bridge_package,a.output,a.anvil)
