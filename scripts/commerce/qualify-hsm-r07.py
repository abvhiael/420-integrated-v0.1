#!/usr/bin/env python3
"""Compile only the merchant authority and direct Pay/Market consumer closure."""
import pathlib,re,shutil,subprocess,tempfile
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
names=['PayMerchantBusiness420','PayMerchantInvoiceBuilder420','PayNativeInvoiceCheckout420','PayFocusedHardening420','MarketPaySettlementAdapter420','PayAudit6DeploymentPackage420']
files={}
def include(src,rel):
    src=src.resolve()
    if rel in files:return
    files[rel]=src
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',src.read_text()):
        dest=((contracts/rel).parent/imported).resolve()
        include(dest,dest.relative_to(contracts))
for name in names:
    p=pathlib.Path('test')/(name+'.t.sol')
    include(contracts/p,p)
for name in ['HSMR06MarketRemedy','HSMR05RefundRecovery']:
    p=pathlib.Path('test')/(name+'.t.sol')
    source=root/'commerce'/'qualification'/p.name
    if not source.exists():source=contracts/p
    include(source,p)
with tempfile.TemporaryDirectory(prefix='hsm-r07-merchant-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for rel,src in files.items():
        dest=target/rel
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(src,dest)
    print(f'HSM-R07: {len(files)} isolated Solidity dependency files',flush=True)
    match='^('+ '|'.join(name+'Test' for name in names+['HSMR06MarketRemedy','HSMR05RefundRecovery'])+')$'
    result=subprocess.run(['forge','test','-vv','--match-contract',match],cwd=target,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    print(result.stdout,flush=True)
    assert result.returncode==0,'Foundry qualification failed'
    clean=re.sub(r'\x1b\[[0-9;]*m','',result.stdout)
    for test in ['testControllerTransferRequiresAcceptanceAndInvalidatesRolesAcrossReturn','testPendingTransferCancelledOnDeactivationAndPayoutVersionPinned']:
        assert len(re.findall(r'^\[PASS\] '+test+r'\(',clean,re.M))==1,'missing required merchant test '+test
    assert not re.search(r'^\[(?:FAIL|SKIP)[^\]]*\]',clean,re.M),'failed or skipped contract test'
