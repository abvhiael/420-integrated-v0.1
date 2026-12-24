#!/usr/bin/env python3
"""Compile only the canonical Commerce ABI closure, without executing contract tests."""
import os,pathlib,re,shutil,subprocess,tempfile,sys
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
names={'market':['ListingRegistry420','InventoryReservation420','MarketPolicyRegistry420','OrderRegistry420','MarketPaySettlementAdapter420'],'pay':['MerchantRegistry420','PaymentRegistry420','InvoiceRegistry420']}
files=set()
def include(path):
    path=path.resolve()
    path.relative_to(contracts)
    if path in files:return
    files.add(path)
    for imp in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):
        include(path.parent/imp)
for folder,units in names.items():
    for name in units:include(contracts/'src'/folder/(name+'.sol'))
with tempfile.TemporaryDirectory(prefix='hsm-r04-commerce-abi-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for source in sorted(files):
        dest=target/source.relative_to(contracts)
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,dest)
    print(f'Commerce ABI-only compile: {len(files)} dependency files',flush=True)
    subprocess.run(['forge','build','--sizes'],cwd=target,check=True)
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    args=['node','--test']
    if '--corrective' in sys.argv:args+=['--test-name-pattern','all service function bindings exactly match|SDK static merchant/listing encoder exactly matches']
    args+=['test/authority.test.mjs']
    if '--corrective' not in sys.argv:args+=['test/service.test.mjs','test/com6b-dispute.test.mjs']
    subprocess.run(args,cwd=root/'commerce',env=env,check=True)
