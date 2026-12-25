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
import re
import posixpath
import functools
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

# Exact HSM-R04 qualified source candidate, not a mutable branch or live release approval.
APPROVED_SOURCE_REVISION = "c632e6600926064561e7894909ed6806c52c5e15"
# R07 changes the merchant registry only. Keep the original approved closure for
# every other source, including all historical V3 and unsigned V4 authority inputs.
MERCHANT_SOURCE_REVISION = "28d4b00f8fb3a825e118c0857dae358332fbed96"
MERCHANT_SOURCE_PATH = "contracts/src/pay/MerchantRegistry420.sol"


@functools.lru_cache(maxsize=None)
def git_source(revision, path):
    return subprocess.check_output(["git","show",revision + ":" + path],cwd=ROOT)

def dependency_closure(entry, reader):
    """Resolve all Solidity import forms, rejecting unresolved or external inputs."""
    pending = [entry]
    result = {}
    pattern = re.compile(r'\bimport\s+(?:[^;]*?\bfrom\s+)?["\']([^"\']+)["\'][^;]*;')
    while pending:
        path = pending.pop()
        if path in result:
            continue
        data = reader(path)
        result[path] = hashlib.sha256(data).hexdigest()
        text = re.sub(r'/\*.*?\*/|//[^\n]*', '', data.decode(), flags=re.S)
        imports = pattern.findall(text)
        require(len(imports) == len(re.findall(r'\bimport\s+',text)), path + ": unresolved Solidity import")
        for dep in imports:
            resolved = posixpath.normpath(posixpath.join(posixpath.dirname(path),dep))
            require(dep.startswith(".") and resolved.startswith("contracts/src/"), path + ": unsupported import " + dep)
            pending.append(resolved)
    return dict(sorted(result.items()))

def runtime_parts(code):
    data = bytes.fromhex(code.removeprefix("0x"))
    require(len(data) >= 2, "runtime too short")
    size = int.from_bytes(data[-2:],"big")
    require(0 < size < len(data)-2, "invalid Solidity metadata length")
    metadata = data[-2-size:-2]
    # Solidity 0.8.24 emits a CBOR map with a solc version and IPFS or Swarm hash.
    require(0xa0 <= metadata[0] <= 0xbf and b"solc" in metadata, "unrecognized Solidity metadata")
    return data[:-2-size], data[-2-size:]

def reconcile_closure(name, source_path, old_manifest, previous_code, current_code):
    historical_revision = old_manifest["retained_rehearsal"]["head"]
    historical = dependency_closure(source_path, lambda path: git_source(historical_revision,path))
    current = dependency_closure(source_path, lambda path: (ROOT/path).read_bytes())
    approved = dependency_closure(source_path, lambda path: git_source(MERCHANT_SOURCE_REVISION if path == MERCHANT_SOURCE_PATH else APPROVED_SOURCE_REVISION,path))
    require(current == approved, name + ": source closure differs from pinned qualified revision")
    for path, digest in historical.items():
        retained_digest = old_manifest["pay_swap_source_sha256"].get(path)
        if retained_digest is not None:
            require(retained_digest == digest, name + ": historical dependency digest mismatch " + path)
    changes = {path: {"historical_sha256": historical.get(path),"current_sha256":current.get(path)}
               for path in sorted(set(historical)|set(current)) if historical.get(path)!=current.get(path)}
    old_executable, old_metadata = runtime_parts(previous_code)
    new_executable, new_metadata = runtime_parts(current_code)
    executable_equal = old_executable == new_executable
    metadata_equal = old_metadata == new_metadata
    require(changes or executable_equal, name + ": unexplained historical executable drift with unchanged dependency closure")
    classification = ("IDENTICAL" if executable_equal and metadata_equal else
                      "METADATA_ONLY" if executable_equal else "REVISED_QUALIFIED_SOURCE_CLOSURE")
    return {"historical_revision":historical_revision,"approved_current_revision":APPROVED_SOURCE_REVISION,"approved_source_overrides":{MERCHANT_SOURCE_PATH:MERCHANT_SOURCE_REVISION} if MERCHANT_SOURCE_PATH in current else {},
            "historical_dependency_sha256":historical,"current_dependency_sha256":current,
            "dependency_changes":changes,"classification":classification,
            "historical_executable_sha256":hashlib.sha256(old_executable).hexdigest(),
            "current_v3_executable_sha256":hashlib.sha256(new_executable).hexdigest(),
            "historical_metadata_sha256":hashlib.sha256(old_metadata).hexdigest(),
            "current_v3_metadata_sha256":hashlib.sha256(new_metadata).hexdigest(),
            "executable_equal":executable_equal,"metadata_equal":metadata_equal}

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
    baseline = None
    payloads, receipts = {}, {}
    provenance = {}
    try:
        baseline = r.Node(anvil, output / "current-v3-anvil.log")
        node.ready()
        baseline.ready()
        sender = node.rpc("eth_accounts", [])[0]
        require(sender == baseline.rpc("eth_accounts", [])[0], "local constructor sender mismatch")
        old_args = [gov, registry, bytes.fromhex(old_hash[2:])]
        args = [gov, registry, bytes.fromhex(cfg[2:])]
        def forge_artifact(name):
            return read(ROOT / "contracts/out" / (name + ".sol") / (name + ".json"))
        def bridge_artifact(name):
            artifact = read(package / "artifacts" / (name + ".json"))
            record, = (row for row in bridge_manifest["contracts"] if row["name"] == name)
            require(p.sha(p.dump(artifact).encode()) == record["artifact_sha256"], "bridge artifact mismatch: " + name)
            return artifact
        def deploy(artifact, types, values, chain=node):
            data = artifact.get("evm", artifact)["bytecode"]["object"]
            receipt = chain.transact(sender, "0x" + data.removeprefix("0x") + encode(types, values).hex())
            addr = receipt["contractAddress"]
            return receipt, addr, chain.rpc("eth_getCode", [addr, "latest"])
        _, reg, code = deploy(bridge_artifact("ProtocolRegistry"), ["address"], [gov])
        node.rpc("anvil_setCode", [registry, code])
        _, old_reg, old_registry_code = deploy(bridge_artifact("ProtocolRegistry"), ["address"], [gov], baseline)
        require(reg == old_reg and code == old_registry_code, "local Registry baseline drift")
        baseline.rpc("anvil_setCode", [registry, old_registry_code])
        require(decode(["address"], node.call(registry, "governanceTimelock()"))[0] == gov, "Registry governance drift")
        executor_raw = forge_artifact("CanonicalSwapExecutor420")
        _, executor, executor_code = deploy(executor_raw, ["address","address","bytes32"], args)
        require(node.call(executor, "genesisConfigHash()") == args[2], "executor V4 mismatch")
        old_executor_receipt, old_executor, old_executor_code = deploy(executor_raw, ["address","address","bytes32"], old_args, baseline)
        require(executor == old_executor and baseline.call(old_executor,"genesisConfigHash()") == old_args[2], "executor V3 baseline mismatch")
        compare_runtime("CanonicalSwapExecutor420", executor_raw, old_executor_code, executor_code, old_hash, cfg)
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
            baseline_values = list(values)
            baseline_values[2] = old_args[2]
            old_receipt, old_addr, current_v3_code = deploy(raw, types, baseline_values, baseline)
            require(old_addr == addr, name + ": local CREATE address drift")
            immutables = compare_runtime(name, raw, current_v3_code, code, old_hash, cfg)
            source_path = old_manifest["constructor_inventory"][name]["source"]
            source_bytes = (ROOT / source_path).read_bytes()
            historical_source = old_manifest["constructor_inventory"][name]["source_sha256"]
            current_source = hashlib.sha256(source_bytes).hexdigest()
            historical_revision = old_manifest["retained_rehearsal"]["head"]
            historical_bytes = subprocess.check_output(["git","show",historical_revision + ":" + source_path], cwd=ROOT)
            require(hashlib.sha256(historical_bytes).hexdigest() == historical_source, name + ": historical source provenance mismatch")
            current_blob = subprocess.check_output(["git","hash-object",source_path],cwd=ROOT,text=True).strip()
            approved_changes = {
                "MerchantRegistry420":"2df858b842b2d4f14cad11d413ccfd36c19e1edb",
                "InvoiceRegistry420":"4447b850a8d5cd4b3cce387bc488d562f48b8acc",
                "PaymentRegistry420":"a01957a802f4ef3e1588042c6a1bf01d3e84b378",
                "PaymentRouter420":"4cc4841a9fe792bf64440e92d294ef7700e1f71f",
                "RefundManager420":"c511d1bf7ee3a647a81181268799cb0ecedb59fc",
            }
            if historical_source != current_source:
                require(approved_changes.get(name) == current_blob, name + ": unreviewed resident source revision")
            closure_record = reconcile_closure(name, source_path, old_manifest, previous["runtime_bytecode"], current_v3_code)
            provenance[name] = {"historical_source_sha256":historical_source,"current_source_sha256":current_source,
                "current_source_blob":current_blob,"source_changed":historical_source != current_source,
                "historical_runtime_hash":hashcode(previous["runtime_bytecode"]),
                "historical_runtime_bytes":(len(previous["runtime_bytecode"])-2)//2,
                "current_v3_runtime_hash":hashcode(current_v3_code),"current_v3_runtime_bytes":(len(current_v3_code)-2)//2,
                "current_v4_runtime_hash":hashcode(code),"current_v4_runtime_bytes":(len(code)-2)//2,
                "immutable_only_transition":True,"dependency_reconciliation":closure_record}
            p.write(output/"historical-reconciliation.json",provenance)
            require(baseline.call(old_addr,"genesisConfigHash()") == old_args[2], name + ": V3 baseline getter mismatch")
            for signature, expected in (("registry()",registry),("governanceTimelock()",gov)):
                require(decode(["address"],baseline.call(old_addr,signature))[0] == expected, name + ": V3 baseline " + signature)
            for candidate, expected in ((old_args[2],1),(args[2],0),(bytes(32),0)):
                require(int.from_bytes(baseline.call(old_addr,"assertGenesisConfiguration(bytes32)",["bytes32"],[candidate]),"big") == expected, name + ": V3 baseline configuration assertion")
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
                require(int(baseline.rpc("eth_getStorageAt",[old_addr,hex(slot),"latest"]),16) == value, name + ": V3/V4 constructor storage drift")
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
            payloads[name]["current_v3_runtime_bytecode"] = current_v3_code
            payloads[name]["historical_reconciliation"] = provenance[name]
            receipts[name] = {"current_v3":old_receipt,"current_v4":receipt}
        inventory = retained.constructor_inventory(p.namespace(),payloads)
        p.write(output/"historical-reconciliation.json",provenance)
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
        try:
            node.close()
        finally:
            if baseline is not None:
                baseline.close()

if __name__ == "__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bridge-package",type=Path,required=True)
    parser.add_argument("--output",type=Path,required=True)
    parser.add_argument("--anvil",required=True)
    a=parser.parse_args()
    run(a.bridge_package,a.output,a.anvil)
