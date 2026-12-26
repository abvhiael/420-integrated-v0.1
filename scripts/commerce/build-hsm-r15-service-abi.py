#!/usr/bin/env python3
"""Compile only the canonical eight-contract service ABI closure for authority.test.mjs."""
import pathlib,re,shutil,subprocess,tempfile,os
ROOT=pathlib.Path(__file__).resolve().parents[2]
CONTRACTS=ROOT/'contracts'
OUT=ROOT/'artifacts/hsm-r15/service-abi-out'
NAMES=[
 ('src/market/ListingRegistry420.sol','ListingRegistry420'),
 ('src/market/InventoryReservation420.sol','InventoryReservation420'),
 ('src/market/MarketPolicyRegistry420.sol','MarketPolicyRegistry420'),
 ('src/market/OrderRegistry420.sol','OrderRegistry420'),
 ('src/market/MarketPaySettlementAdapter420.sol','MarketPaySettlementAdapter420'),
 ('src/pay/MerchantRegistry420.sol','MerchantRegistry420'),
 ('src/pay/PaymentRegistry420.sol','PaymentRegistry420'),
 ('src/pay/InvoiceRegistry420.sol','InvoiceRegistry420'),
]
seen={}
def include(rel):
 p=(CONTRACTS/rel).resolve();p.relative_to(CONTRACTS)
 if p in seen:return
 seen[p]=rel
 for imported in re.findall(r"""import\\s+(?:[^;]*?from\\s+)?[\"']([^\"']+)[\"']\\s*;""",p.read_text()):
  include(pathlib.Path(rel).parent/imported)
for rel,_ in NAMES:include(pathlib.Path(rel))
with tempfile.TemporaryDirectory(prefix='hsm-r15-service-abi-') as tmp:
 d=pathlib.Path(tmp);shutil.copy2(CONTRACTS/'foundry.toml',d/'foundry.toml')
 for source,rel in seen.items():
  target=d/rel;target.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(source,target)
 env=dict(os.environ,FOUNDRY_PROFILE='ci')
 subprocess.run(['forge','build','--sizes'],cwd=d,env=env,check=True)
 built=d/'out'
 assert built.is_dir()
 if OUT.exists():shutil.rmtree(OUT)
 shutil.copytree(built,OUT)
 for _,name in NAMES:
  artifact=OUT/(name+'.sol')/(name+'.json')
  assert artifact.is_file(),str(artifact)
print('HSM-R15 service ABI closure: 8 canonical contracts; compiled artifacts available for authority tests',flush=True)
