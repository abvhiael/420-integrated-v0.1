#!/usr/bin/env python3
"""Build the exact production refund ABI closure; reuse independently passing Solidity tests."""
import os,pathlib,re,shutil,subprocess,tempfile
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
names={'pay':['RefundManager420','PaymentRegistry420','InvoiceRegistry420'],
       'market':['OrderRegistry420','MarketPaySettlementAdapter420']}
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
with tempfile.TemporaryDirectory(prefix='hsm-r05-abi-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for source in sorted(files):
        dest=target/source.relative_to(contracts)
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,dest)
    print(f'HSM-R05 ABI-only compile: {len(files)} Solidity dependency files',flush=True)
    subprocess.run(['forge','build'],cwd=target,check=True)
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    subprocess.run(['node','--test','qualification/hsm-r05-abi.mjs'],cwd=root/'commerce',env=env,check=True)
