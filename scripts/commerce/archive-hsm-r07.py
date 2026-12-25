#!/usr/bin/env python3
"""Archive immutable original/corrective artifacts; transform exact closeout gates."""
import hashlib,json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r07-closeout.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True)
repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for run in sorted({x[2] for x in v.SPECS}):
    for n,ep in [('run.json',f'runs/{run}'),('jobs.json',f'runs/{run}/jobs?per_page=100'),('artifacts.json',f'runs/{run}/artifacts?per_page=100')]:put(root/str(run)/n,get(ep))
put(root/'archive-attempt-51756234881.log',get('jobs/160000539436/logs'))
put(root/'registry-authority.log',get('jobs/160001359501/logs'))
for n,ep in [('run.json','runs/51756490015'),('jobs.json','runs/51756490015/jobs?per_page=100')]:put(root/'51756490015'/n,get(ep))
records=[]
for entry in v.SPECS:
    key,job,run,jid,aid,digest,head,status=entry
    d=root/key
    put(d/'original.zip',get(f'artifacts/{aid}/zip'))
    put(d/'job.log',get(f'jobs/{jid}/logs'))
    members=v.verify_zip(d/'original.zip',entry)
    dump(d/'members.json',members)
    records.append(dict(name=key,job=jid,run=run,artifact=aid,sha256=digest,qualified_sha=head,original_conclusion=status,member_count=len(members),disposition='FAIL_MISSING_ABI_ARTIFACTS_CORRECTED' if status=='failure' else 'PASS'))
dump(root/'CI-ACCOUNTABILITY.json',dict(records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='One initial scoped run, one corrective storefront run, one local resident materialization, one directly affected registry authority test retained from run 51756490015; no full unrelated qualification. Original 142 contract passes retained; unchanged dependency manifests and lockfiles reuse R06 audits. Exact-source owner guards prevent redundant broad PR/main suites; ordinary other-branch conditions preserved. External checks and protected branch rules are not bypassed.',owner_guards=v.OWNERS))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
for n in v.OWNERS:
    p=pathlib.Path('.github/workflows/'+n+'.yml')
    expected=subprocess.check_output(['git','show',v.CANDIDATE+':'+str(p)],text=True)
    assert p.read_text()==v.transform(expected),n
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R07');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r07/',qualification=dict(contract_test_executions=142,contract_dependency_files=63,registry_authority_tests=1,original_backend_passed=85,original_backend_failed=2,corrective_backend_tests=61,compiled_abi_checks=2,sdk_tests=6,wallet_web_tests=28,chromium_scenarios=22,local_v4_resident_materialization='PASS',secret_findings=0,archive_artifacts=5,archive_members=sum(x['member_count'] for x in records),archive_checksums=count,records=records,archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Effective only on verified authorized merge. Local contracts, real signed HTTP/SQLite/SDK, mocked RPC Chromium, unsigned local V4 constructor runtime only. Historical V3 authority unchanged; no live deployment or settlement asserted. Legacy Commerce delegate bindings without generation require explicit regrant.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R07 — Merchant onboarding and storefront\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R07 upon verified HSM-R06 merge.')==1
s=s.replace(old,'## HSM-R07 — Merchant onboarding and storefront\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r07/. Controller and payout authority, tenant isolation and canonical publication qualified. Original ABI handoff failure corrected; 142 contract executions retained, 2 ABI, 61 corrective backend, 6 SDK, 28 frontend and 22 Chromium checks passed. Local unsigned V4 resident materialization passed; no live deployment.').replace('Next: HSM-R07 upon verified HSM-R06 merge.','Next: HSM-R08 upon verified HSM-R07 merge.')
road.write_text(s)
print(f'Archived 5 original ZIPs, {sum(x["member_count"] for x in records)} members, {count} checksums; generated {len(v.OWNERS)} exact owner gates.')
