#!/usr/bin/env python3
"""Generate independent A11.1 compiler evidence, preserving the frozen 8A2 archive."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
def load(name, path):
    spec = importlib.util.spec_from_file_location(name, ROOT / path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

previous = load("resource8a3", "scripts/resource-8a3-artifacts.py")
historical = previous.historical
stager = load("stager", "scripts/qualify-resource-solidity.py")
ARCHIVE = ROOT / "docs/audit/420RESOURCE-8A2-artifacts"
EXTRAS = {
    "AssetVault420": "vault", "VaultRegistry420": "vault",
    "VaultAccounting420": "vault", "VaultAuthorization420": "vault",
    "VaultPolicyRegistry420": "vault", "CapabilityRegistry420": "system",
    "SmartAccount420": "accounts", "SmartAccountFactory420": "accounts",
    "EntryPoint420": "accounts", "GovernanceTimelock": "governance",
    "ProtocolRegistry": "apps",
}

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def archive_manifest():
    manifest = json.loads((ARCHIVE / "sha256.json").read_text())
    assert set(manifest) == {p.relative_to(ARCHIVE).as_posix() for p in ARCHIVE.rglob("*.json")} - {"sha256.json"}
    for rel, expected in manifest.items():
        assert digest(ARCHIVE / rel) == expected, rel
    return {**manifest, "sha256.json": digest(ARCHIVE / "sha256.json")}

def canonical_type(p):
    if p["type"].startswith("tuple"):
        return "(" + ",".join(canonical_type(c) for c in p["components"]) + ")" + p["type"][5:]
    return p["type"]

def signatures(abi, kind):
    result = {}
    for item in abi:
        if item["type"] != kind:
            continue
        sig = item["name"] + "(" + ",".join(canonical_type(p) for p in item["inputs"]) + ")"
        hashed = subprocess.check_output(["cast", "keccak", sig], text=True).strip()
        assert len(hashed) == 66 and hashed.startswith("0x"), hashed
        result[sig] = hashed if kind == "event" else hashed[:10]
    return result

def compile_at(work, stage, paths, out):
    closure = stager.stage(work / "contracts", stage, [], list(paths.values()))
    env = dict(os.environ, FOUNDRY_PROFILE="ci", FOUNDRY_TEST="test/__empty__")
    cfg = json.loads(historical.run(["forge","config","--json"], stage, env))
    assert cfg["solc"] == "0.8.24" and cfg["evm_version"] == "cancun"
    assert cfg["optimizer"] and cfg["optimizer_runs"] == 200 and cfg["via_ir"]
    version = historical.run(["forge","--version"], stage, env)
    assert "1.9.0" in version.splitlines()[0]
    historical.run(["forge","build","--extra-output","storageLayout"], stage, env)
    result = {}
    for name, path in sorted(paths.items()):
        raw = json.loads((stage/"out"/path.name/(name+".json")).read_text())
        abi = sorted(raw["abi"], key=historical.canonical)
        methods = signatures(abi,"function")
        compiler_methods = {k:"0x"+v.removeprefix("0x") for k,v in raw["methodIdentifiers"].items()}
        assert methods == compiler_methods, (name,"selector mismatch")
        creation = raw["bytecode"]
        runtime = raw["deployedBytecode"]
        record = {
            "source": "contracts/"+path.as_posix(),
            "sourceBlob": historical.run(["git","rev-parse","HEAD:contracts/"+path.as_posix()],work).strip(),
            "abi": abi, "functionSelectors": methods,
            "eventSignatures": signatures(abi,"event"), "customErrors": signatures(abi,"error"),
            "constructor": next((a for a in abi if a["type"]=="constructor"), {"inputs":[]}),
            "storageLayout": raw["storageLayout"],
            "normalizedStorageLayout": historical.normalized_layout(raw["storageLayout"]),
            "creationBytecode": historical.bytecode_commitment(creation),
            "runtimeBytecodeTemplate": historical.bytecode_commitment(runtime),
            "creationObject": creation["object"], "runtimeObject": runtime["object"],
        }
        for key, obj in (("creationBytecode",creation),("runtimeBytecodeTemplate",runtime)):
            record[key]["keccak256"] = subprocess.check_output(["cast","keccak","0x"+obj["object"].removeprefix("0x")],text=True).strip()
        historical.write(out/(name+".json"),record)
        result[name] = record
    historical.write(out/"build.json", {
        "revision": historical.run(["git","rev-parse","HEAD"],work).strip(),
        "foundry":version, "settings":{k:cfg[k] for k in ("solc","evm_version","optimizer","optimizer_runs","via_ir")},
        "sourceClosure": {p.as_posix():digest(stage/p) for p in sorted(closure)},
        "foundryConfigSHA256":digest(stage/"foundry.toml"),
    })
    return result

def delta(old,new):
    return {"removed": {k:old[k] for k in sorted(old.keys()-new.keys())},
            "added": {k:new[k] for k in sorted(new.keys()-old.keys())},
            "changed": {k:{"before":old[k],"after":new[k]} for k in sorted(old.keys()&new.keys()) if old[k]!=new[k]}}

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--out",required=True,type=Path)
    args=p.parse_args()
    out=args.out.resolve()
    assert not out.is_relative_to(ARCHIVE), "historical archive is read-only"
    out.mkdir(parents=True,exist_ok=False)
    archive_before=archive_manifest()
    head=historical.run(["git","rev-parse","HEAD"]).strip()
    # Reuse the existing strict, reviewed Resource interface and layout gate.
    subprocess.run(["python3",str(ROOT/"scripts/resource-8a3-artifacts.py"),"--out",str(out/"resource-compatibility")],check=True)
    package=json.loads((ROOT/"contracts/config/resource/resource-audit-8-deployment-package.json").read_text())
    deps={x["contract"]:x["constructor"] for x in package["deployment_order"] if "constructor" in x}
    paths={n:historical.source(n) for n in deps}
    paths.update({n:Path("src")/folder/(n+".sol") for n,folder in EXTRAS.items()})
    with tempfile.TemporaryDirectory() as temp:
        temp=Path(temp)
        work=temp/"baseline"
        historical.run(["git","worktree","add","--detach",str(work),previous.BASE])
        try:
            before=compile_at(work,temp/"before-stage",paths,out/"before")
            after=compile_at(ROOT,temp/"after-stage",{**paths, "ResourcePaymentSettlement420":Path("src/resource/ResourcePaymentSettlement420.sol"), "StorageFullCiphertextVerifier420":Path("src/resource/StorageFullCiphertextVerifier420.sol")},out/"after")
        finally:
            historical.run(["git","worktree","remove","--force",str(work)])
    rows=[]
    for name in sorted(paths):
        old,new=before[name],after[name]
        a={historical.canonical(x):x for x in old["abi"]}
        b={historical.canonical(x):x for x in new["abi"]}
        oldlayout,newlayout=old["normalizedStorageLayout"],new["normalizedStorageLayout"]
        assert newlayout[:len(oldlayout)]==oldlayout,(name,"existing storage layout changed")
        assert old["constructor"]==new["constructor"],(name,"constructor changed")
        if name in deps:
            assert [x["type"] for x in new["constructor"]["inputs"]]==["address"]*len(deps[name]),name
        if name not in deps:
            removed=set(a)-set(b)
            added=[b[k] for k in sorted(set(b)-set(a))]
            assert not removed,(name,"external dependency ABI removal")
            if name=="SmartAccount420":
                assert added==[previous.abi_function("activeSessionSigner","view",[],[("signer","address")])],(name,added)
            elif name=="AssetVault420":
                assert sorted(map(historical.canonical,added))==sorted(map(historical.canonical,[previous.abi_function(n,"view",[],[("","bytes32")]) for n in ("RESOURCE_SESSION_PAYMENT_TYPE","STORAGE_PAYMENT_TYPE")])),(name,added)
            else:
                assert not added,(name,"external dependency ABI addition",added)
            assert oldlayout==newlayout,(name,"external dependency storage change")
        rows.append({
            "contract":name,"abi":delta(a,b),
            "functionSelectors":delta(old["functionSelectors"],new["functionSelectors"]),
            "eventSignatures":delta(old["eventSignatures"],new["eventSignatures"]),
            "customErrors":delta(old["customErrors"],new["customErrors"]),
            "constructorBefore":old["constructor"],"constructorAfter":new["constructor"],
            "deploymentDependencies":deps.get(name),
            "storagePreserved":True,"appendedStorage":newlayout[len(oldlayout):],
            "creationBefore":old["creationBytecode"],"creationAfter":new["creationBytecode"],
            "runtimeBefore":old["runtimeBytecodeTemplate"],"runtimeAfter":new["runtimeBytecodeTemplate"],
        })
    payment=after["ResourcePaymentSettlement420"]
    assert [p["type"] for p in payment["constructor"]["inputs"]]==["address","address","uint64"]
    assert {"reserve(bytes32)","reserveFor(bytes32,address)","discharge(bytes32)","releaseCollateral(bytes32)","dischargeEvidence(bytes32)","isFunded(bytes32)"}.issubset(payment["functionSelectors"])
    rows.append({"contract":"ResourcePaymentSettlement420","newContract":True,"constructorAfter":payment["constructor"],"functionSelectors":payment["functionSelectors"],"storageLayout":payment["normalizedStorageLayout"],"creationAfter":payment["creationBytecode"],"runtimeAfter":payment["runtimeBytecodeTemplate"]})
    verifier=after["StorageFullCiphertextVerifier420"]
    assert not verifier["constructor"]["inputs"] and not verifier["normalizedStorageLayout"]
    assert {"SPEC()","MAX_BYTES()","verify(bytes32,uint128,bytes)","verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes)"}.issubset(verifier["functionSelectors"])
    rows.append({"contract":"StorageFullCiphertextVerifier420","newContract":True,"functionSelectors":verifier["functionSelectors"],"runtimeAfter":verifier["runtimeBytecodeTemplate"],"creationAfter":verifier["creationBytecode"]})
    # Compare the retained historical after-artifacts with the successor baseline
    # semantically, not by compiler AST IDs or compilation-unit metadata.
    history=[]
    for path in sorted((ARCHIVE/"after").glob("*.json")):
        name=path.stem
        frozen=json.loads(path.read_text())
        baseline=before[name]
        assert frozen["abi"]==baseline["abi"],(name,"historical ABI drift")
        assert historical.normalized_layout(frozen["storageLayout"])==baseline["normalizedStorageLayout"],(name,"historical storage drift")
        history.append({"contract":name,"historicalSourceBlob":frozen["sourceBlob"],"baselineSourceBlob":baseline["sourceBlob"],
                        "historicalCreation":frozen["creationBytecode"],"baselineCreation":baseline["creationBytecode"],
                        "historicalRuntime":frozen["runtimeBytecodeTemplate"],"baselineRuntime":baseline["runtimeBytecodeTemplate"]})
    assert archive_before==archive_manifest(),"historical archive changed"
    historical.write(out/"comparison.json",{
        "baseline":previous.BASE,"qualified":head,"historicalArchive":archive_before,
        "historicalBridge":history,"contracts":rows,
        "runtimeCommitmentKind":"compiler template; immutable references must be resolved for deployed runtime",
        "intentionalChanges":{
            "session":"openSession retains selector but always rejects; openCanonicalSession derives consumer/offer/nonce/chain/registry identity",
            "capability":"SmartAccount exposes transient activeSessionSigner; Resource authorization enforces owner or exact delegated scope. Registry consume remains authority-bound; Resource settlement rejects period-metered grants rather than claiming consumption.",
            "storage":"reviewed append-only registration consent and storage dependency bindings; no persistent SmartAccount session-context slot",
        },
    })
    files=sorted(out.rglob("*.json"))
    historical.write(out/"sha256.json",{f.relative_to(out).as_posix():digest(f) for f in files})
    for rel,expected in json.loads((out/"sha256.json").read_text()).items():
        assert digest(out/rel)==expected,rel
    print(f"Verified A11.1 compiler comparison for {len(rows)} contracts; {len(history)} historical baseline links; archive unchanged; candidate {head}")

if __name__=="__main__":
    main()
