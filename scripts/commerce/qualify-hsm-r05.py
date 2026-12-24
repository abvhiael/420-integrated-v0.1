#!/usr/bin/env python3
"""Exact local EVM contract dependency closure; no repository-wide build."""
import pathlib,re,shutil,subprocess,tempfile,os
root=pathlib.Path(__file__).resolve().parents[2]
contracts=root/'contracts'
tests=['HSMR05RefundRecovery.t.sol','RefundManager420Fuzz.t.sol']
files=set()
def include(path):
    path=path.resolve()
    path.relative_to(contracts)
    if path in files:return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):
        include(path.parent/imported)
for test in tests:include(contracts/'test'/test)
with tempfile.TemporaryDirectory(prefix='hsm-r05-pay-') as tmp:
    target=pathlib.Path(tmp)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for source in sorted(files):
        dest=target/source.relative_to(contracts)
        dest.parent.mkdir(parents=True,exist_ok=True)
        shutil.copy2(source,dest)
    print(f'HSM-R05: {len(tests)} selected test units; {len(files)} Solidity dependency files',flush=True)
    result=subprocess.run(['forge','test','-vv','--match-contract','^(HSMR05RefundRecoveryTest|RefundManager420FundedTest|RefundManager420NativeFundedTest|RefundManager420RealRegistryIntegrationTest|RefundManager420FuzzTest)
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    subprocess.run(['node','--test','qualification/hsm-r05-abi.mjs'],cwd=root/'commerce',env=env,check=True)
,'--match-test','^(testHSMR05|testFuzzHSMR05|testFundedRefund|testCannotPay|testTransferFailure|testWrongRecipient|testGovernanceUnwinds|testNonGovernance|testNativeGovernance|testGovernedRegistry|testFuzz_Refund|testRefundCannot|testRefundAllowed)'],cwd=target,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    print(result.stdout,flush=True)
    assert result.returncode==0 and '18 tests passed, 0 failed, 0 skipped' in result.stdout,'incomplete refund qualification'
    assert result.stdout.count('runs: 100000,')==2,'incomplete hardening campaigns'
    env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(target/'out'))
    subprocess.run(['node','--test','qualification/hsm-r05-abi.mjs'],cwd=root/'commerce',env=env,check=True)
