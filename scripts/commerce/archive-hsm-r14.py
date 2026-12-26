#!/usr/bin/env python3
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r14-archive.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
records=[]
for spec in v.SPECS:
    label,rid,jid,aid,digest,head,tests=spec;d=root/label
    for n,ep in [('run.json',f'runs/{rid}'),('jobs.json',f'runs/{rid}/jobs?per_page=100'),('artifacts.json',f'runs/{rid}/artifacts?per_page=100')]:put(d/n,get(ep))
    label,rid,jid,aid,digest,head,tests=v.resolve(spec)
    put(d/'original.zip',get(f'artifacts/{aid}/zip'));put(d/'job.log',get(f'jobs/{jid}/logs'))
    members,packages=v.verify_zip(spec);dump(d/'member-sha256.json',members)
    records.append(dict(name=label,run=rid,job=jid,artifact=aid,sha256=digest,qualified_sha=head,tests=tests,member_count=len(members),package_sha256=packages))
receipt=dict(qualified_sha=v.CANDIDATE,records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='Exact Node24 reproducible local deployment packages; original and final affected qualification retained; no live provider activation, external alert delivery or deployment claim.')
dump(root/'CI-ACCOUNTABILITY.json',receipt)
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r14-scope-owners.json','scripts/commerce/verify-hsm-r14-closeout.py','.github/workflows/hsm-r14-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r14-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
reg=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');data=json.loads(reg.read_text());m=next(m for m in data['milestones'] if m['id']=='HSM-R14');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r14/',qualification=dict(receipt,archive_artifacts=len(records),archive_members=sum(r['member_count'] for r in records),archive_checksums=count,final_operational_tests=records[-1]['tests']),closeout='Effective only on verified authorized merge. Local package reproducibility, process/proxy, configuration, restart, recovery and monitoring qualified; Render/Cloudflare provisioning, real manifest authority and live monitoring activation are not claimed.')
reg.write_text(json.dumps(data,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text();old='## HSM-R14 — Deployment packaging\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R14 upon verified HSM-R13 merge.')==1
road.write_text(s.replace(old,'## HSM-R14 — Deployment packaging\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r14/. Final deterministic backend and Pages packages, five local operational tests and four lockfile checks passed. Original qualification retained. Live provider activation is not claimed.').replace('Next: HSM-R14 upon verified HSM-R13 merge.','Next: HSM-R15 upon verified HSM-R14 merge.'))
v.verify_register()
print(f'Archived {len(records)} ZIPs, {sum(r["member_count"] for r in records)} members, {count} verified checksums')
