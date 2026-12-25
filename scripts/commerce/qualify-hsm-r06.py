#!/usr/bin/env python3
"""Compile only the Market/Pay/Arbitration dependency closure used by HSM-R06."""
import pathlib,re,shutil,subprocess,tempfile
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
    assert out.returncode==0 and '1 passed, 0 failed, 0 skipped' in out.stdout,'incomplete Market/Arbitration/Pay contract qualification'
