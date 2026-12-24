#!/usr/bin/env python3
"""HSM-R02: compile only consumed canonical contract import closure, qualify authority and SDK ABI."""
import os, pathlib, re, shutil, subprocess, tempfile
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
units={
 'market':['MarketPolicyRegistry420','ListingRegistry420','InventoryReservation420','OrderRegistry420','MarketPaySettlementAdapter420'],
 'pay':['MerchantRegistry420','InvoiceRegistry420','PaymentRegistry420','PaymentRouter420','RefundManager420'],
 'arbitration':['ArbitrationRouter420','ArbitrationPolicyRegistry420','ArbitrationCaseRegistry420','ArbitrationRulingRegistry420'],
 'apps':['ProtocolRegistry','Identity420','Names420'],
}
files=set()
def include(path):
    path=path.resolve()
    path.relative_to(contracts)
    if path in files: return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):
        include(path.parent/imported)
for folder,names in units.items():
    for name in names: include(contracts/'src'/folder/(name+'.sol'))
def run(args,cwd,env=None):
    subprocess.run(args,cwd=cwd,env=env,check=True)
with tempfile.TemporaryDirectory(prefix='hsm-r02-abi-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for source in sorted(files):
        dest=target/source.relative_to(contracts)
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,dest)
    print(f'HSM-R02: {sum(map(len,units.values()))} direct contracts; {len(files)} Solidity import-closure files',flush=True)
    run(['forge','build','--skip','test','--skip','script'],target)
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    run(['node','--test','test/authority.test.mjs','test/arbitration-adapter.test.mjs','test/com6d-identity-names.test.mjs','qualification/hsm-r02-abi.mjs'],root/'commerce',env)
    run(['node','--test','test/wallet.test.mjs','test/arbitration.test.mjs','test/native-pay.test.mjs','test/buyer-order.test.mjs'],root/'commerce/web',env)
    run(['node','--test','test/commerce-sdk.test.mjs'],root/'packages/420-sdk',env)
