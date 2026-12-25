#!/usr/bin/env python3
"""Archive the exact completed original run without rebuilding or running tests."""
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r08-closeout.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for n,ep in [('run.json',f'runs/{v.RUN}'),('jobs.json',f'runs/{v.RUN}/jobs?per_page=100'),('artifacts.json',f'runs/{v.RUN}/artifacts?per_page=100')]:put(root/n,get(ep))
records=[]
for entry in v.SPECS:
    key,job,jid,aid,digest,count=entry
    d=root/key;put(d/'original.zip',get(f'artifacts/{aid}/zip'));put(d/'job.log',get(f'jobs/{jid}/logs'))
    dump(d/'member-sha256.json',v.verify_zip(d/'original.zip',entry))
    records.append(dict(name=key,job=jid,run=v.RUN,artifact=aid,sha256=digest,qualified_sha=v.CANDIDATE,original_conclusion='success',member_count=count,disposition='PASS'))
dump(root/'CI-ACCOUNTABILITY.json',dict(records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='One original scoped run: new order action ABI only, affected customer service and signed SDK, Chromium customer and existing dispute interaction, changed-source secrets. No Solidity tests or unrelated ResourceProtocol, game, authentication, or infrastructure qualification. Unchanged contracts and lockfiles retain R07 evidence. No compiler or application tests in archival. Exact candidate plus ABI test path compatibility fallback only.'))
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r08-scope-owners.json','.github/workflows/hsm-r08-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r08-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R08');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r08/',qualification=dict(backend_tests=60,sdk_tests=6,compiled_abi_checks=1,compiler_input_files=2,customer_wallet_tests=23,chromium_customer_scenarios=4,retained_buyer_dispute_browser='PASS',secret_findings=0,archive_artifacts=4,archive_members=11,archive_checksums=count,records=records,archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Effective only on verified authorized merge. Anonymous public browsing, persistent browser and signed saved-cart recovery, exact same-cart order identity, buyer-scoped history, guarded invoice and native payment, pending Wallet transaction recovery, canonical receipt, protected delivery, buyer cancel/complete, dispute continuity and account isolation. Actual local HTTP/SQLite/SDK; Chromium mocked Wallet/RPC; no live-chain deployment, settlement or external delivery claim.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R08 — Customer lifecycle\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R08 upon verified HSM-R07 merge.')==1
s=s.replace(old,'## HSM-R08 — Customer lifecycle\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r08/. 60 backend, 6 SDK, 1 compiled ABI, 23 frontend and 4 new Chromium scenarios passed; retained buyer dispute Chromium regression passed. No live-chain settlement claimed.').replace('Next: HSM-R08 upon verified HSM-R07 merge.','Next: HSM-R09 upon verified HSM-R08 merge.')
road.write_text(s)
print(f'Archived 4 original ZIPs, 11 members, {count} checksums; reconciled acceptance and static trigger inventory.')
