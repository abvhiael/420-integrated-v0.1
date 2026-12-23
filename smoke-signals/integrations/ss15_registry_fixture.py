#!/usr/bin/env python3
"""Deploy only the actual Registry and immutable app descriptor to disposable Anvil."""
import hashlib, json, os, pathlib, re, shutil, subprocess
src = pathlib.Path.cwd()
root = pathlib.Path(os.environ["SS15_REGISTRY_ROOT"])
rpc = os.environ["SS15_ANVIL_RPC"]
assert rpc == "http://127.0.0.1:8545", "disposable loopback only"
def cmd(*args):
    return subprocess.check_output(args, text=True).strip()
def cast(*args):
    return cmd("cast", *args, "--rpc-url", rpc)
def keccak(value):
    return cmd("cast", "keccak", value).lower()
assert cast("chain-id") == "31337"
operator = json.loads(cast("rpc", "eth_accounts"))[0]
paths = ["contracts/src/apps/ProtocolRegistry.sol","contracts/src/smoke-signals/SmokeSignalsApplication420.sol"]
queue = [src/p for p in paths]
seen = set()
while queue:
    p = queue.pop().resolve()
    if p in seen:
        continue
    seen.add(p)
    dst = root/p.relative_to(src)
    dst.parent.mkdir(parents=True,exist_ok=True)
    shutil.copyfile(p,dst)
    for imp in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',p.read_text()):
        queue.append(p.parent/imp)
(root/"foundry.toml").write_text('[profile.default]\nsrc="contracts/src"\ntest="empty-test"\nsolc_version="0.8.24"\nevm_version="cancun"\noptimizer=true\noptimizer_runs=200\nvia_ir=true\n')
def deploy(name,*args):
    data=json.loads(cmd("forge","create","--root",str(root),"--rpc-url",rpc,"--unlocked","--from",operator,"--broadcast","--json",name,"--constructor-args",*args))
    return data["deployedTo"].lower()
def send(addr,sig,*args):
    receipt=json.loads(cast("send","--unlocked","--from",operator,"--json",addr,sig,*args))
    assert receipt["status"] in ("0x1",1), receipt
    return receipt
def code(addr):
    return cast("code",addr).lower()
def sha(raw):
    return hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest()
sid=keccak("420/service/smoke-signals/v1")
manifest=keccak("SS15 disposable qualified release manifest")
metadata=keccak("SS15 disposable public curation")
dependency=keccak("SS15 disposable approved dependency inventory")
interface=keccak("SS15 immutable release descriptor interface")
registry=deploy(paths[0]+":ProtocolRegistry",operator)
application=deploy(paths[1]+":SmokeSignalsApplication420",manifest)
send(registry,"approveServiceId(bytes32,bytes32)",sid,manifest)
receipt=send(registry,"publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",sid,application,metadata,"1","true","2",manifest,dependency,interface)
cast("rpc","anvil_mine","0x45","0x0")
genesis=json.loads(cast("rpc","eth_getBlockByNumber","0x0","false"))["hash"].lower()
pin=dict(ServiceID=sid,Implementation=application,CodeHash=keccak(code(application)),CodeSHA256=sha(code(application)),MetadataHash=metadata,ManifestHash=manifest,DependencyRoot=dependency,InterfaceHash=interface,Version=1,ComponentType=2)
print(json.dumps(dict(Registry=registry,RegistryCodeSHA256=sha(code(registry)),GenesisHash=genesis,ChainID="0x7a69",Application=pin,Operator=operator,RegistryRuntimeHash=keccak(code(registry)),RegistrationTx=receipt["transactionHash"],Topics=[keccak("ServiceVersionPublished(bytes32,uint32,address,bytes32,bytes32,bool)"),keccak("ServiceRegistrationProfilePublished(bytes32,uint32,uint8,bytes32,bytes32,bytes32)"),keccak("ServiceDeprecated(bytes32,uint32)")]),indent=2))
