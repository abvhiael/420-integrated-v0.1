#!/usr/bin/env python3
"""Copy only exact canonical source/import closure and selected test sources."""
import json, pathlib, re, subprocess, sys, hashlib, shutil
repo = pathlib.Path(__file__).resolve().parents[2]
dest = pathlib.Path(sys.argv[1]).resolve()
roots = ['contracts/test/PayMerchantInvoiceBuilder420.t.sol','contracts/test/PayNativeInvoiceCheckout420.t.sol','contracts/test/RefundManager420Funded.t.sol','contracts/test/TreasuryNativeVaultIntegration420.t.sol','contracts/test/DevelopmentCompensationVault420.t.sol']
pins = {}
seen = {}
def copy(path):
    path = path.resolve()
    rel = path.relative_to(repo).as_posix()
    if rel in seen: return
    if not rel.startswith('contracts/') or path.suffix != '.sol': raise RuntimeError('unexpected import '+rel)
    data = path.read_bytes()
    blob = subprocess.check_output(['git','hash-object',str(path)],cwd=repo,text=True).strip()
    if rel in pins and pins[rel] != blob: raise RuntimeError('owner baseline changed: '+rel)
    seen[rel] = {'gitBlob':blob,'sha256':hashlib.sha256(data).hexdigest()}
    output=dest / rel
    output.parent.mkdir(parents=True,exist_ok=True)
    output.write_bytes(data)
    # All selected owners use relative imports. Reject non-relative/external imports.
    text=data.decode('utf-8')
    text=re.sub(r'/\*.*?\*/|//[^\n]*','',text,flags=re.S)
    for match in re.finditer(r'\bimport\b[^;]*?["\']([^"\']+)["\']\s*;',text,re.S):
        target=match.group(1)
        if not target.startswith('.'): raise RuntimeError('external import '+target+' in '+rel)
        copy(path.parent/target)
for p in roots: copy(repo/p)
shutil.copyfile(repo/'contracts/foundry.toml',dest/'contracts/foundry.toml')
pathlib.Path(sys.argv[2]).write_text(json.dumps({'scope':'exact transitive Solidity source closure','files':seen},indent=2)+'\n')
print('Scoped Solidity input files:',len(seen))
