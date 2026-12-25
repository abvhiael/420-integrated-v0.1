#!/usr/bin/env python3
"""HSM-R11: verify consumed Identity and Names methods against canonical ABIs."""
import pathlib,re,shutil,subprocess,tempfile,os
root=pathlib.Path(__file__).resolve().parents[2];contracts=root/'contracts';files=set()
def include(path):
    path=path.resolve();path.relative_to(contracts)
    if path in files:return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',path.read_text()):include(path.parent/imported)
include(contracts/'src/apps/Identity420.sol')
include(contracts/'src/apps/Names420.sol')
with tempfile.TemporaryDirectory(prefix='hsm-r11-abi-') as tmp:
    target=pathlib.Path(tmp);shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for p in files:
        dest=target/p.relative_to(contracts);dest.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(p,dest)
    print(f'HSM-R11 Identity and Names ABI only: {len(files)} isolated compiler input files; no Solidity test execution',flush=True)
    subprocess.run(['forge','build'],cwd=target,check=True)
    subprocess.run(['node','--test','qualification/hsm-r11-abi.test.mjs'],cwd=root/'commerce',env=dict(os.environ,HSM_R11_ABI_DIR=str(target/'out')),check=True)
