"""Deploy only the real canonical 420Pay contracts on a disposable Anvil.
The existing Genesis mock environment supplies non-production infrastructure;
the registry, merchant, invoice, quote, payment, settlement and refund
contracts are the actual implementations, not simulated payment state.
"""
import hashlib,json,os,pathlib,re,shutil,subprocess,sys
ROOT=pathlib.Path(".").resolve()
TARGET=pathlib.Path(os.environ["SS12_ROOT"])
RPC=os.environ["SS12_ANVIL_RPC"]
assert RPC=="http://127.0.0.1:8545"
TARGET.mkdir(parents=True,exist_ok=True)
specs={
    "Registry":"contracts/src/apps/ProtocolRegistry.sol:ProtocolRegistry",
    "Merchant":"contracts/src/pay/MerchantRegistry420.sol:MerchantRegistry420",
    "Invoice":"contracts/src/pay/InvoiceRegistry420.sol:InvoiceRegistry420",
    "Quote":"contracts/src/pay/CanonicalPayQuote420.sol:CanonicalPayQuote420",
    "Router":"contracts/src/pay/PaymentRouter420.sol:PaymentRouter420",
    "Payment":"contracts/src/pay/PaymentRegistry420.sol:PaymentRegistry420",
    "Settlement":"contracts/src/pay/SettlementRouter420.sol:SettlementRouter420",
    "Refund":"contracts/src/pay/RefundManager420.sol:RefundManager420",
    "Environment":"contracts/test/helpers/GenesisMocks420.sol:GenesisMockEnvironment420",
}
queue=[ROOT/s.split(":")[0] for s in specs.values()]
seen=set()
while queue:
    p=queue.pop().resolve()
    if p in seen: continue
    seen.add(p)
    out=TARGET/p.relative_to(ROOT)
    out.parent.mkdir(parents=True,exist_ok=True)
    shutil.copyfile(p,out)
    for imp in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',p.read_text()):
        queue.append(p.parent/imp)
(TARGET/"foundry.toml").write_text('[profile.default]\nsrc="contracts/src"\ntest="empty-test"\nsolc_version="0.8.24"\nevm_version="cancun"\noptimizer=true\noptimizer_runs=200\nvia_ir=true\n')
def run(*args):
    p=subprocess.run(args,capture_output=True,text=True)
    if p.returncode:raise RuntimeError("disposable deployment command failed: "+str(args)+"\n"+p.stdout+"\n"+p.stderr)
    return p.stdout.strip()
def rpc(*args): return json.loads(run("cast","rpc","--rpc-url",RPC,*args))
accounts=rpc("eth_accounts")
assert len(accounts)>=4 and run("cast","chain-id","--rpc-url",RPC)=="31337"
gov=accounts[0]
def send(to,sig,*args):
    run("cast","send","--rpc-url",RPC,"--unlocked","--from",gov,to,sig,*args)
def deploy(key,*args):
    cmd=["forge","create","--root",str(TARGET),"--rpc-url",RPC,"--unlocked","--from",gov,"--broadcast","--json",specs[key]]
    if args:cmd+=["--constructor-args",*args]
    data=json.loads(run(*cmd))
    return data["deployedTo"].lower()
def keccak(value):return run("cast","keccak",value)
def call(to,sig,*args):return run("cast","call","--rpc-url",RPC,to,sig,*args).split()[0].lower()
env=deploy("Environment")
registry=deploy("Registry",gov)
cfg=keccak("SS12 disposable canonical 420Pay configuration")
asset=keccak("SS12 native asset policy")
for dep,getter in [
    ("GOVERNANCE_AUTHORITY","governance"),("PAUSE_REGISTRY","pause"),("CANONICAL_ASSET_REGISTRY","assets"),
    ("SYSTEM_SAFETY","safety"),("CHAIN_CONTEXT","chain"),("ASSET_CAPABILITIES","capabilities"),
    ("SETTLEMENT_HEALTH","health"),("REPLAY_PROTECTION","replay")]:
    # Read the exact constant preimages from existing source rather than
    # inventing protocol identifiers.
    defs=(ROOT/"contracts/src/libraries/GenesisInterfaceIds420.sol").read_text()+"\n"+(ROOT/"contracts/src/libraries/AppDependencyIds420.sol").read_text()
    pattern=r"\b"+dep+r'\s*=\s*keccak256\(\s*"([^"]+)"\s*\)'
    match=re.search(pattern,defs)
    if not match:raise RuntimeError("dependency constant missing "+dep)
    send(registry,"registerComponent(bytes32,address,(uint16,uint16,uint16),uint8)",keccak(match.group(1)),call(env,getter+"()(address)"),"(1,0,0)","2")
addresses={"Registry":registry}
for key in ["Merchant","Invoice","Quote","Router","Payment","Settlement","Refund"]:
    addresses[key]=deploy(key,gov,registry,cfg,*([asset] if key=="Quote" else []))
    send(registry,"registerComponent(bytes32,address,(uint16,uint16,uint16),uint8)",call(addresses[key],"componentId()(bytes32)"),addresses[key],"(1,0,0)","2")
send(env,"setSettlementAsset(address,bytes32,bool)","0x"+"0"*40,keccak("SS12 canonical native asset"),"true")
send(addresses["Router"],"setSettlementRouter(address)",addresses["Settlement"])
send(addresses["Settlement"],"setPaymentRouter(address)",addresses["Router"])
send(addresses["Refund"],"setPaymentRegistry(address)",addresses["Payment"])
rpc("anvil_mine","0x45","0x0")
code={}
for address in addresses.values():
    raw=rpc("eth_getCode",address,"latest")
    assert raw!="0x"
    code[address]=hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest()
genesis=rpc("eth_getBlockByNumber","0x0","false")["hash"]
print(json.dumps({**addresses,"GenesisHash":genesis,"GenesisConfigHash":cfg,"ChainID":"0x7a69","DeploymentBlock":"0x0","ApprovalManifest":keccak("SS12 local fixture only"),"CodeSHA256":code,"MaxPriceKief":"420000000000000000000"},sort_keys=True))
