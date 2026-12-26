#!/usr/bin/env python3
"""GROW-R02: fail-closed authority inventory and actual production import graph."""
import hashlib
import json
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[2]
MODULE = "github.com/420integrated/420-integrated/"
CANONICAL = (
    "config/genesis-applications.json",
    "config/genesis-consumer-services.json",
    "contracts/config/genesis-dapp-contract-map.json",
    "contracts/config/genesis-address-namespace.json",
    "contracts/config/genesis-canonical-addresses.json",
    "contracts/config/system-addresses.json",
    "config/system-addresses.json",
    "config/extended-system-addresses.json",
    "contracts/config/deployment-manifest.json",
    "contracts/config/predeploy/predeploy-plan.json",
    "contracts/config/predeploy/ProtocolRegistry-predeploy-state.json",
    "contracts/config/420registry-genesis.json",
)
REGISTRY = "0x0000000000000000000000000000000000000434"
SHARED = {
    MODULE + p for p in (
        "genesis/svc2/sdk", "events/uikit", "events/discovery", "events/model",
        "events/recurrence", "location/model", "location/uikit"
    )
}

def require(condition, message):
    if not condition:
        raise ValueError(message)

def read(path):
    return (ROOT / path).read_text(encoding="utf-8")

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()

def records():
    data = {p: json.loads(read(p)) for p in CANONICAL}
    for path, value in data.items():
        require(not re.search(r"(?i)420[\s_/-]*grow|(?:^|[\s/_-])grow(?:[\s/_-]|$)", json.dumps(value)), "Grow namespace admission: " + path)
    apps = data[CANONICAL[0]]
    require(apps["status"] == "FROZEN", "Genesis app catalogue not frozen")
    require(all("grow" not in str(x.get("id","")).lower() for x in data[CANONICAL[1]]["services"]), "Grow service ID")
    namespace = data["contracts/config/genesis-address-namespace.json"]
    require(namespace["status"] == "FROZEN_FOR_GENESIS_ADDRESS_AUTHORITY", "namespace not frozen")
    require(namespace["canonicalRegistry"]["address"] == REGISTRY, "canonical Registry address drift")
    fixed = {x["name"]: x["address"] for x in namespace["fixedAssignments"]}
    require(fixed["ProtocolRegistry"] == REGISTRY, "Registry fixed assignment drift")
    for path in ("contracts/config/system-addresses.json", "config/system-addresses.json"):
        require({x["name"]: x["address"] for x in data[path]["assignments"]} == fixed, "fixed namespace mismatch: " + path)
    for path, key in (("contracts/config/deployment-manifest.json","contracts"),("contracts/config/predeploy/predeploy-plan.json","predeploys")):
        require({x["name"]:x["address"] for x in data[path][key]} == fixed, "deployment namespace mismatch: " + path)
    anchor = data["contracts/config/genesis-canonical-addresses.json"]
    require(anchor["policy"]["frontendsReceiveNoCanonicalContractAddress"] is True, "frontend authority drift")
    require([x["address"] for x in anchor["anchors"] if x["id"]=="protocol-registry"] == [REGISTRY], "canonical Registry anchor drift")
    require(data["contracts/config/predeploy/ProtocolRegistry-predeploy-state.json"]["address"] == REGISTRY, "Registry state address drift")
    registry = data["contracts/config/420registry-genesis.json"]
    require(registry["authority"]["defaultDeny"] is True and registry["authority"]["registeredServicesGainAuthority"] is False and registry["registration"]["extensionIdsRequireApproval"] is True, "Registry authority drift")
    ids = read("contracts/src/libraries/ServiceIds420.sol")
    service_ids = re.findall(r'keccak256\("(420/service/[^"]+)"\)', ids)
    require(len(service_ids)==len(set(service_ids)) and not re.search(r"(?i)grow",ids), "service ID drift")
    wallet = read("wallet/web/core/genesis-app-catalog.js")
    canonical = wallet.split("export const GENESIS_APP_SERVICES",1)[1].split("export const GENESIS_APP_CATEGORIES",1)[0]
    require(not re.search(r"(?i)grow", canonical), "Grow Wallet launch alias")
    require(wallet.count("{ name: '420 Grow', status: 'NO_CANONICAL_SERVICE_ID' }")==1, "unresolved Grow catalogue marker changed")
    require(set(re.findall(r"serviceId: '(420/service/[^']+)'", canonical))<=set(service_ids), "Wallet service ID outside canonical library")
    loc = json.loads(read("config/420location-events-genesis.json"))
    require(loc["integrations"]["420Grow"]==["business/farm places"], "Grow public consumer scope changed")
    abi = json.loads(read("contracts/artifacts/ProtocolRegistry.json"))
    require(abi["predeployAddress"]==REGISTRY, "Registry ABI artifact address drift")
    require(abi["sourceBlobSha1"]==git("rev-parse","HEAD:contracts/src/apps/ProtocolRegistry.sol"), "Registry ABI artifact source mismatch")
    methods = {a["name"]:a["stateMutability"] for a in abi["abi"] if a["type"]=="function"}
    iface = read("contracts/src/interfaces/genesis/IProtocolRegistry420.sol")
    read_methods = re.findall(r"function\s+(\w+)\s*\([^;]*?\)\s+external\s+view\b", iface)
    require(set(read_methods)=={"component","isActive","resolve","runtimeCodeHash","supportsVersion"}, "read interface drift")
    require(all(methods.get(m)=="view" for m in read_methods), "Registry ABI view interface mismatch")
    writes = sorted(k for k,v in methods.items() if v not in ("view","pure"))
    require(writes and all(m in writes for m in ("approveServiceId","publishService","registerComponent","setService")), "Registry authority ABI unexpectedly changed")
    tracked = git("ls-files","-z").split("\0")
    owned = [p for p in tracked if re.search(r"(?i)(?:^|[/_-])(?:420)?grow(?:[/_.-]|$)",p) and (p.startswith(("contracts/","deployments/","testnet/genesis/")) or p.startswith("grow/") and (p.endswith(".sol") or re.search(r"(?i)(?:^|/)(abi|contracts?|wallet|chain)(?:/|\.)",p)))]
    require(not owned, "Grow chain artifacts: "+str(owned))
    pins = list(CANONICAL)+["contracts/src/libraries/ServiceIds420.sol","wallet/web/core/genesis-app-catalog.js","config/420location-events-genesis.json","contracts/artifacts/ProtocolRegistry.json","contracts/src/interfaces/genesis/IProtocolRegistry420.sol","contracts/src/apps/ProtocolRegistry.sol"]
    return {"canonical_artifact_blobs":{p:git("rev-parse","HEAD:"+p) for p in pins},"genesis_app_count":len(apps["apps"]),"consumer_service_count":len(data[CANONICAL[1]]["services"]),"fixed_assignments":len(fixed),"canonical_service_ids":len(service_ids),"registry_read_abi":sorted(read_methods),"registry_mutation_methods_not_available_to_grow":writes,"wallet_grow_status":"NO_CANONICAL_SERVICE_ID","grow_contract_artifacts":owned}

def packages():
    raw = subprocess.check_output(["go","list","-deps","-json","./grow/..."],cwd=ROOT,text=True)
    parser=json.JSONDecoder()
    pkgs={}
    while raw.strip():
        obj,end=parser.raw_decode(raw.lstrip())
        pkgs[obj["ImportPath"]]=obj
        raw=raw.lstrip()[end:]
    def permitted(p):
        return p.startswith(MODULE+"grow/") or p in SHARED or p=="github.com/lib/pq" or p.startswith("github.com/lib/pq/")
    external=sorted(p for p,v in pkgs.items() if not v.get("Standard") and not permitted(p))
    require(not external,"unauthorized dependency: "+str(external))
    def closure(root):
        seen=set()
        todo=[root]
        while todo:
            p=todo.pop()
            if p in seen:continue
            require(p in pkgs,"missing dependency "+p)
            seen.add(p)
            for dependency in pkgs[p].get("Imports",[]):
                if dependency == "C":
                    require(pkgs[p].get("Standard"), "non-stdlib cgo import outside authority boundary: "+p)
                    continue
                todo.append(dependency)
        return seen
    public=closure(MODULE+"grow/cmd/server")
    private=closure(MODULE+"grow/cmd/private-server")
    public_owned={MODULE+"grow/"+p for p in ("cmd/server","service","location")}
    require({p for p in public if p.startswith(MODULE+"grow/")}==public_owned and not any(p.startswith("github.com/lib/pq") for p in public),"public directory imports private code/store")
    require(not (private & (public_owned | SHARED)), "private workspace imports public publication/SDK")
    for p,v in pkgs.items():
        if p.startswith(MODULE+"grow/"):
            require(not set(v.get("Imports",[])) & {"os/exec","plugin","unsafe"},"unauthorized execution import: "+p)
    return {"grow_packages":sorted(p for p in pkgs if p.startswith(MODULE+"grow/")),"public_nonstdlib":sorted(p for p in public if not pkgs[p].get("Standard")),"private_nonstdlib":sorted(p for p in private if not pkgs[p].get("Standard")),"nonstdlib_production_imports":{p:sorted(x for x in v.get("Imports",[]) if x in pkgs and not pkgs[x].get("Standard")) for p,v in pkgs.items() if p.startswith(MODULE+"grow/")},"unauthorized_dependencies":external}

if __name__=="__main__":
    print(json.dumps({"source":git("rev-parse","HEAD"),"namespace":records(),"dependency_boundary":packages(),"status":"PASS"},indent=2,sort_keys=True))
