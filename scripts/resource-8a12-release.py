#!/usr/bin/env python3
"""Generate exact-source pre-testnet release artifacts without changing the historical package."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile

ROOT=Path(__file__).resolve().parents[1]
def module(path):
    spec=importlib.util.spec_from_file_location("compiler",ROOT/path)
    m=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m
compiler=module("scripts/resource-a11-1-compiler.py")
h=compiler.historical
def sha(path): return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
    p=argparse.ArgumentParser()
    p.add_argument("--out",type=Path,required=True)
    p.add_argument("--revision",required=True)
    a=p.parse_args()
    assert h.run(["git","rev-parse","HEAD"]).strip()==a.revision
    out=a.out.resolve()
    out.mkdir(parents=True,exist_ok=False)
    legacy=ROOT/"contracts/config/resource/resource-audit-8-deployment-package.json"
    package=json.loads(legacy.read_text())
    historic=compiler.archive_manifest()
    # Preserve existing compatibility policy; no rewriting frozen baselines.
    subprocess.run(["python3",str(ROOT/"scripts/resource-8a3-artifacts.py"),"--out",str(out/"compatibility")],check=True)
    paths={x["contract"]:Path(x["source"]).relative_to("contracts") for x in package["deployment_order"] if "constructor" in x}
    paths.update({n:Path("src")/folder/(n+".sol") for n,folder in compiler.EXTRAS.items()})
    for source in sorted((ROOT/"contracts/src/resource").glob("*.sol")):
        # Concrete contracts and libraries with matching filename; exclude interfaces.
        if __import__("re").search(r"\bcontract\s+"+source.stem+r"\b",source.read_text()) and not __import__("re").search(r"\babstract\s+contract\s+"+source.stem+r"\b",source.read_text()):
            paths[source.stem]=source.relative_to(ROOT/"contracts")
    with tempfile.TemporaryDirectory() as temp:
        records=compiler.compile_at(ROOT,Path(temp)/"stage",paths,out/"compiler")
    for name,record in records.items():
        assert record["creationBytecode"]["bytes"]>0 and record["runtimeBytecodeTemplate"]["bytes"]>0,name
        assert record["creationBytecode"]["bytes"]<=49152,name
        assert record["runtimeBytecodeTemplate"]["bytes"]<=24576,name
        assert record["normalizedStorageLayout"]==h.normalized_layout(record["storageLayout"]),name
    for entry in package["deployment_order"]:
        if "constructor" in entry:
            assert [x["type"] for x in records[entry["contract"]]["constructor"]["inputs"]]==["address"]*len(entry["constructor"]),entry["contract"]
    payment=records["ResourcePaymentSettlement420"]
    assert [x["type"] for x in payment["constructor"]["inputs"]]==["address","address","uint64"]
    adapter=records["StoragePrivateWitnessVerifier420"]
    assert [x["type"] for x in adapter["constructor"]["inputs"]]==["address"]+["bytes32"]*4
    package.update(schema="420-resource-pretestnet-release-candidate-v1",step="RESOURCE-AUDIT-8A.12",status="CANDIDATE_PENDING_INTEGRATED_QUALIFICATION",repository_ready=False,live_qualified=False,source_revision=a.revision)
    package["historical_package"]={"path":str(legacy.relative_to(ROOT)),"sha256":sha(legacy)}
    package["additional_deployment_requirements"]=[
        {"contract":"ResourcePaymentSettlement420","constructor":["ResourceSessionRegistry420","verified native session escrow Vault","approved dispute delay"],"before":"admission"},
        {"contract":"StoragePrivateWitnessVerifier420","constructor":["retained-key Groth16 core","core runtime hash","relation digest","verifying key digest","bundle digest"],"before":"separate verifier approval","production_activation":False},
        {"action":"bindReceiptRegistry","authority":"canonical governance","requirement":"verify reciprocal receipt/session/offer/node bindings and pinned runtime identity"},
        {"action":"bindChallengeScheduler","requirement":"verify canonical randomness identity and scheduler code hash before paid proof eligibility"}
    ]
    package["artifact_identity"]["compiler_records"]={n:{"path":"compiler/"+n+".json","sha256":sha(out/"compiler"/(n+".json")),"creation":r["creationBytecode"],"runtime_template":r["runtimeBytecodeTemplate"]} for n,r in sorted(records.items())}
    package["toolchain_lock_sha256"]=sha(ROOT/"contracts/config/resource/resource-8a12-toolchain.json")
    package["deferred_live_requirements"]=["verified chain ID/genesis and finalized anchor","actual deployment transactions and resolved immutable runtime hashes","verified canonical registry publication and governance grants","approved collateral and escrow policies","production verifier approval and challenge scheduler wiring","live wallet/indexer/explorer/status and payment/refund smoke tests","operator monitoring and rollback rehearsal"]
    h.write(out/"deployment-package.json",package)
    assert historic==compiler.archive_manifest()
    manifest={x.relative_to(out).as_posix():sha(x) for x in sorted(out.rglob("*")) if x.is_file()}
    h.write(out/"sha256.json",manifest)
    assert all(sha(out/path)==digest for path,digest in manifest.items())
    h.write(out/"compiler-qualification.json",{"revision":a.revision,"contracts":len(records),"selectors_verified":True,"storage_layouts_retained":True,"compatibility_gate_passed":True,"bytecode_size_gates_passed":True,"historical_archive_unchanged":True,"live_qualified":False})
    # Include the qualification report itself in the final integrity inventory.
    manifest["compiler-qualification.json"]=sha(out/"compiler-qualification.json")
    h.write(out/"sha256.json",manifest)
    print(f"Generated {len(records)} exact-head compiler records and {len(manifest)} integrity commitments")
if __name__=="__main__": main()
