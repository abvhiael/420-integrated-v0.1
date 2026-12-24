#!/usr/bin/env python3
"""Exact local EVM contract dependency closure; no repository-wide build."""
import pathlib,re,shutil,subprocess,tempfile,os
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
tests=['Market420.t.sol','MarketHSMR03.t.sol','MarketPaySettlementAdapter420.t.sol',
       'PayNativeInvoiceCheckout420.t.sol','PayMerchantInvoiceBuilder420.t.sol',
       'InvoiceRegistry420Fuzz.t.sol','PaymentRouter420.t.sol','PaymentRouter420Limits.t.sol',
       'PayAudit3Lifecycle420.t.sol','PayAudit4SettlementAndAccounting420.t.sol',
       'PaymentAtomicSettlement420.t.sol','PayMerchantBusiness420.t.sol']
files=set()
def include(path):
    path=path.resolve()
    path.relative_to(contracts)
    if path in files:return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):
        include(path.parent/imported)
for test in tests:include(contracts/'test'/test)
with tempfile.TemporaryDirectory(prefix='hsm-r04-pay-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for source in sorted(files):
        dest=target/source.relative_to(contracts)
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,dest)
    print(f'HSM-R04: {len(tests)} selected test units; {len(files)} Solidity dependency files',flush=True)
    subprocess.run(['forge','test','-vv'],cwd=target,check=True)
    subprocess.run(['forge','build','--sizes','--skip','test','--skip','script'],cwd=target,check=True)
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    subprocess.run(['node','--test','qualification/hsm-r04-abi.mjs'],cwd=root/'commerce',env=env,check=True)
