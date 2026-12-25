#!/usr/bin/env python3
"""HSM-R07: compile only directly consumed ABI import closure, then failed ABI checks.

No repository Foundry tests or full inventory. Contract compile artifacts are
retained during this invocation for the interface compatibility tests.
"""
import os, pathlib, re, shutil, subprocess, tempfile
root = pathlib.Path(__file__).resolve().parents[2]
contracts = root / 'contracts'
names = {'market': ['ListingRegistry420', 'InventoryReservation420', 'MarketPolicyRegistry420', 'OrderRegistry420', 'MarketPaySettlementAdapter420'], 'pay': ['MerchantRegistry420', 'PaymentRegistry420', 'InvoiceRegistry420']}
files = set()
def include(path):
    path = path.resolve()
    path.relative_to(contracts)
    if path in files: return
    files.add(path)
    for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;', path.read_text()):
        include(path.parent / imported)
for folder, units in names.items():
    for name in units: include(contracts / 'src' / folder / (name + '.sol'))
def run(command, cwd, env=None):
    subprocess.run(command, cwd=cwd, env=env, check=True)
with tempfile.TemporaryDirectory(prefix='commerce-service-abi-') as tmp:
    target = pathlib.Path(tmp)
    shutil.copy2(contracts / 'foundry.toml', target / 'foundry.toml')
    for source in sorted(files):
        dest = target / source.relative_to(contracts)
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, dest)
    print(f'HSM-R07 directly consumed ABI compile: 8 contracts / {len(files)}-file import closure; no full inventory', flush=True)
    run(['forge', 'build', '--sizes'], target)
    env = dict(os.environ, COMMERCE_ARTIFACT_DIR=str(target / 'out'))
    run(['node','--test','--test-name-pattern','all service function bindings|SDK static merchant/listing encoder','test/authority.test.mjs'],root/'commerce',env)
