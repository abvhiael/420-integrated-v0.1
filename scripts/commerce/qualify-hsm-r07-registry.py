#!/usr/bin/env python3
"""Only the Registry invariant directly exercising MerchantRegistry authority."""
import pathlib,re,shutil,subprocess,tempfile
root=pathlib.Path(__file__).resolve().parents[2];contracts=root/'contracts';files=set()
def include(path):
    path=path.resolve();path.relative_to(contracts)
    if path in files:return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):include(path.parent/imported)
include(contracts/'test/RegistryInvariantCoverage420.t.sol')
with tempfile.TemporaryDirectory(prefix='hsm-r07-registry-') as tmp:
    target=pathlib.Path(tmp);shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for p in files:
        dest=target/p.relative_to(contracts);dest.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(p,dest)
    subprocess.run(['forge','test','--match-contract','RegistryInvariantCoverage420Test','--match-test','^test_REG_INV_009_registry_publication_grants_no_real_resident_authority$','-vv'],cwd=target,check=True)
