"""Read-only canonical source/ABI/manifest inventory for COMP-R08.

This is intentionally not a blockchain simulator: Compliance C05.11 does not
execute chain calls. Source and artifact identity are recorded, not deployed
bytecode acceptance. All import closures remain the original source files.
"""
import hashlib
import json
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
def read(path):
    return (ROOT / path).read_text()
def load(path):
    return json.loads(read(path))
def sha(path):
    return hashlib.sha256((ROOT / path).read_bytes()).hexdigest()
def git_blob(path):
    return subprocess.check_output(["git", "hash-object", path], cwd=ROOT, text=True).strip()

sources = [
    "contracts/src/apps/ProtocolRegistry.sol",
    "contracts/src/apps/Identity420.sol",
    "contracts/src/governance/Governance420.sol",
    "contracts/src/governance/GovernanceTimelock.sol",
    "contracts/src/accounts/SmartAccount420.sol",
    "contracts/src/accounts/SmartAccountFactory420.sol",
    "contracts/src/system/CapabilityRegistry420.sol",
    "contracts/src/pay/PaymentRouter420.sol",
    "contracts/src/pay/PaymentRegistry420.sol",
    "contracts/src/pay/CanonicalPayQuote420.sol",
    "contracts/src/interfaces/genesis/IProtocolRegistry420.sol",
    "contracts/src/interfaces/genesis/IIdentityCredential420.sol",
    "contracts/src/interfaces/genesis/IGovernanceAuthority420.sol",
    "contracts/src/libraries/ServiceIds420.sol",
]
manifest = load("contracts/config/deployment-manifest.json")
pay = load("contracts/config/pay/pay-audit-6-deployment-package.json")
sources.extend(r["source"] for r in pay["residents"])
seen = set()
def closure(path):
    path = pathlib.Path(path)
    if path.as_posix() in seen:
        return
    assert (ROOT / path).is_file(), str(path)
    seen.add(path.as_posix())
    for name in re.findall(r'(?m)^\s*import\b[^;]*?["\']([^"\']+)["\']\s*;', read(path)):
        resolved = (ROOT / path.parent / name).resolve() if name.startswith(".") else (ROOT / "contracts" / name).resolve()
        assert resolved.is_relative_to(ROOT) and resolved.is_file(), (str(path), name)
        closure(resolved.relative_to(ROOT))
for path in sources:
    closure(path)

addresses = {r["name"]: r["address"] for r in load("contracts/config/system-addresses.json")["assignments"]}
deploy = {r["name"]: r for r in manifest["contracts"]}
anchors = {"ProtocolRegistry":"0x0000000000000000000000000000000000000434",
           "Identity420":"0x0000000000000000000000000000000000000436",
           "Governance420":"0x0000000000000000000000000000000000000437",
           "GovernanceTimelock":"0x0000000000000000000000000000000000000429"}
requirements = {
    "ProtocolRegistry": {"function":{"resolveActive","getService","getRegistrationProfile","currentVersion","isServiceActive"}, "event":{"ServiceVersionPublished","ServiceRegistrationProfilePublished","ServiceDeprecated"}},
    "Identity420": {"function":{"credential","credentialValid","credentialMeetsTrust","hasValidCredential"}, "event":{"CredentialIssued","CredentialRevoked","CredentialRejected"}},
    "Governance420": {"function":{"scheduleCanonicalCivicBootstrap"}, "event":{"CivicBootstrapPlanScheduled"}},
    "GovernanceTimelock": {"function":{"schedule","execute"}, "event":{"Scheduled","Executed"}},
}
artifacts={}
for name, address in anchors.items():
    assert addresses[name]==address==deploy[name]["address"], name
    path=deploy[name]["runtime_artifact"]; a=load(path)
    assert a["contractName"]==name
    for kind, names in requirements[name].items():
        assert names <= {v.get("name") for v in a["abi"] if v["type"]==kind}, (name, kind)
    artifacts[name]={"address":address,"artifact":path,"artifact_sha256":sha(path),"manifest_runtime_hash":deploy[name].get("runtime_code_hash"),"recorded_source_blob":a.get("sourceBlobSha1"),"current_source_blob":git_blob(a["source"])}
    if name in ("ProtocolRegistry","Identity420"):
        for entry in a["abi"]:
            if entry.get("name") in requirements[name]["function"]:
                assert entry["stateMutability"]=="view", entry
apps=load("contracts/config/genesis-dapp-contract-map.json")["apps"]
byname={a["dapp"]:a for a in apps}
assert all(not a["contracts"] for a in apps if a["dapp"] in ("420 Wallet","420 Verify","420 Notifications"))
assert all(n in byname for n in ("420 Wallet","420 Verify","420 Notifications","420 Identity","420 Registry","420 Pay","420 Smart Accounts"))
assert not any("compliance" in a["dapp"].lower() for a in apps)
assert not any("compliance" in n.lower() for n in addresses)
assert all(r["deployment_address"] is None for r in pay["residents"])
assert pay["address_policy"]=="REGISTRY_RESOLVED_NO_FIXED_PAY_ADDRESSES"
assert pay["protocol_registry"]==anchors["ProtocolRegistry"]
wallet=load("wallet/deployment-inventory.json")
for name in ("smartAccountFactory420","capabilityRegistry420"):
    assert wallet["walletAuthority"][name]["address"] is None
    assert not wallet["walletAuthority"][name]["deploymentVerified"]
ids=read("contracts/src/libraries/ServiceIds420.sol")
for name in ("identity","verify","protocol-registry","wallet","pay","notifications","governance"):
    assert f'420/service/{name}/v1' in ids
assert 'ServiceID  = "420/service/location/v1"' in read("location/model/model.go")
assert 'NO NEW ON-CHAIN ADAPTER OR CONTRACT JUSTIFIED' in read("docs/compliance/C05.11-ONCHAIN-ATTESTATION-SUITABILITY.md")
service_files=sorted((ROOT/"services/complianceauth").glob("*.go"))
direct_rpc=[]
for f in service_files:
    if f.name.endswith("_test.go"):
        continue
    if re.search(r'eth_(?:call|getCode|getProof|sendTransaction|sendRawTransaction)|ethclient\.', f.read_text()):
        direct_rpc.append(f.name)
assert not direct_rpc, direct_rpc
paths=["contracts/config/system-addresses.json","contracts/config/genesis-canonical-addresses.json","contracts/config/deployment-manifest.json","contracts/config/genesis-dapp-contract-map.json","contracts/config/420wallet-genesis.json","contracts/config/420verify-genesis.json","contracts/config/420notifications-genesis.json","contracts/config/420registry-genesis.json","contracts/config/420pay-genesis-wiring.json","contracts/config/pay/pay-audit-6-deployment-package.json","wallet/deployment-inventory.json","location/model/model.go","location/service/service.go","verify/evidence/rpc.go","verify/store/store.go","notifications/runtime/doobr.go","notifications/runtime/DELIVERY-API.md","doobr/provenance_adapter.py","docs/compliance/C05.11-ONCHAIN-ATTESTATION-SUITABILITY.md"]
out={"schema":"420compliance-r08-architecture-inventory/v1","commit":subprocess.check_output(["git","rev-parse","HEAD"],cwd=ROOT,text=True).strip(),"direct_compliance_chain_interaction":False,"local_chain_test":"NOT_APPLICABLE_NO_COMPLIANCE_CHAIN_CALL","source_closure":{p:{"sha256":sha(p),"blob":git_blob(p)} for p in sorted(seen)},"artifacts":artifacts,"pay_registry_resolved":[{"contract":r["contract"],"source":r["source"],"abi_sha256":r["abi_sha256"],"recorded_source_blob":r["source_blob_sha1"],"current_source_blob":git_blob(r["source"]),"runtime_code_hash":r["runtime_code_hash"],"deployment_address":None} for r in pay["residents"]],"authority_inputs":{p:sha(p) for p in paths},"live_chain_verified":False,"release_permission":False}
pathlib.Path(sys.argv[1]).write_text(json.dumps(out,sort_keys=True,indent=2)+"\n")
print("PASS: canonical source closures, anchor/manifest/ABI/event inventory; no direct Compliance chain call",len(seen))
