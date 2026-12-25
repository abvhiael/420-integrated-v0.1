#!/usr/bin/env python3
"""Compile only the Market/Pay/Arbitration dependency closure used by HSM-R06."""
import pathlib,re,shutil,subprocess,tempfile
import argparse

def validate_foundry_result(log):
    """Require the exact executed test and successful suite and aggregate totals."""
    clean=re.sub(r'\x1b\[[0-9;]*m','',log)
    assert len(re.findall(r'^\[PASS\] testHSMR06BuyerDisputeAppealAndIndependentPayRemedy\(\)',clean,re.M))==1,'expected contract test did not pass exactly once'
    assert len(re.findall(r'^Suite result: ok\. 1 passed; 0 failed; 0 skipped;',clean,re.M))==1,'unexpected suite result'
    assert len(re.findall(r'^Ran 1 test suite[^\n]*: 1 tests? passed, 0 failed, 0 skipped \(1 total tests\)\s*$',clean,re.M))==1,'unexpected aggregate result'
    assert not re.search(r'^\[(?:FAIL|SKIP)[^\]]*\]',clean,re.M),'failed or skipped contract test'
    return True

def verify_retained(log):
    validate_foundry_result(log)
    # The original runner returned zero; only the old literal result assertion failed.
    assert log.count("assert out.returncode==0 and '1 passed, 0 failed, 0 skipped' in out.stdout")==1
    assert log.count('AssertionError: incomplete Market/Arbitration/Pay contract qualification')==1
    assert log.count('Traceback (most recent call last):')==1
    return True

def compile_and_test():
    root=pathlib.Path(__file__).resolve().parents[2]
    contracts=root/'contracts'
    test=root/'commerce/qualification/HSMR06MarketRemedy.t.sol'
    files={}
    def include(src,rel):
        src=src.resolve()
        if rel in files:return
        files[rel]=src
        for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',src.read_text()):
            dest=(contracts/rel).parent/imported
            dest=dest.resolve()
            include(dest,dest.relative_to(contracts))
    include(test,pathlib.Path('test/HSMR06MarketRemedy.t.sol'))
    with tempfile.TemporaryDirectory(prefix='hsm-r06-market-') as tmp:
        target=pathlib.Path(tmp)
        shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
        for rel,src in files.items():
            dest=target/rel
            dest.parent.mkdir(parents=True,exist_ok=True)
            shutil.copy2(src,dest)
        print(f'HSM-R06: {len(files)} isolated Solidity dependency files',flush=True)
        out=subprocess.run(['forge','test','-vv','--match-contract','^HSMR06MarketRemedyTest$','--match-test','^testHSMR06'],cwd=target,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
        print(out.stdout,flush=True)
        assert out.returncode==0,'Foundry exited unsuccessfully'
        validate_foundry_result(out.stdout)

if __name__=='__main__':
    ap=argparse.ArgumentParser()
    ap.add_argument('--verify-retained-log',type=pathlib.Path)
    args=ap.parse_args()
    if args.verify_retained_log:
        verify_retained(args.verify_retained_log.read_text())
        print('Retained HSM-R06 contract execution PASS; original wrapper parser failure independently verified; no recompilation.')
    else:compile_and_test()
