#!/usr/bin/env python3
"""Stage only Registry, Capability, EntryPoint and Wallet factory import closure."""
import pathlib,re,sys,shutil
repo=pathlib.Path(__file__).resolve().parents[2]
dest=pathlib.Path(sys.argv[1]).resolve()
seen=set()
def copy(p):
    p=p.resolve()
    rel=p.relative_to(repo).as_posix()
    if rel in seen:return
    if not rel.startswith('contracts/src/') or p.suffix!='.sol':raise RuntimeError(rel)
    seen.add(rel)
    out=dest/rel
    out.parent.mkdir(parents=True,exist_ok=True)
    shutil.copyfile(p,out)
    source=re.sub(r'/\*.*?\*/|//[^\n]*','',p.read_text(),flags=re.S)
    for match in re.finditer(r'\bimport\b[^;]*?["\']([^"\']+)["\']\s*;',source,re.S):
        if not match[1].startswith('.'):raise RuntimeError(match[1])
        copy(p.parent/match[1])
for p in ['apps/ProtocolRegistry.sol','system/CapabilityRegistry420.sol','accounts/EntryPoint420.sol','accounts/SmartAccountFactory420.sol']:
    copy(repo/'contracts/src'/p)
shutil.copyfile(repo/'contracts/foundry.toml',dest/'contracts/foundry.toml')
print('Canonical Solidity closure:',len(seen))
