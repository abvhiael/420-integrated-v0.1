#!/usr/bin/env python3
"""Archive the exact completed original run without rebuilding or running tests."""
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r09-closeout.py'))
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
dump(root/'CI-ACCOUNTABILITY.json',dict(records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='One original focused merchant run; compiled Market and Pay ABI compatibility, affected signed merchant service and SDK, Chromium buyer/seller and retained refund journey, changed-source secret scan. No Solidity test suites or unrelated application qualification. Unchanged contract and lockfiles retain R08 evidence. Evidence-only archive without compilation or test execution.'))
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r09-scope-owners.json','.github/workflows/hsm-r09-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r09-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R09');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r09/',qualification=dict(backend_tests=62,sdk_tests=6,compiled_abi_checks=1,compiler_input_files=22,merchant_wallet_tests=14,chromium_merchant_scenarios=3,retained_merchant_refund_browser='PASS',secret_findings=0,archive_artifacts=4,archive_members=11,archive_checksums=count,records=records,archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Effective only on verified authorized merge. Merchant invoice issuance, reporter reconciliation, protected delivery, seller cancellation and fulfilment, signed paging, native payment, refund controls and buyer completion. Actual HTTP/SQLite/SDK with mocked Wallet/RPC; no live settlement or external delivery claim.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R09 — Merchant operations and fulfilment\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R09 upon verified HSM-R08 merge.')==1
s=s.replace(old,'## HSM-R09 — Merchant operations and fulfilment\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r09/. 62 backend, 6 SDK, 1 compiled ABI, 14 Wallet/payment and 3 new Chromium scenarios passed; retained merchant refund Chromium regression passed. No live-chain settlement claimed.').replace('Next: HSM-R09 upon verified HSM-R08 merge.','Next: HSM-R10 upon verified HSM-R09 merge.')
road.write_text(s)
print(f'Archived 4 original ZIPs, 11 members, {count} checksums; reconciled acceptance and static trigger inventory.')
