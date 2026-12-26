#!/usr/bin/env python3
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r13-archive.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for label,(rid,head,status) in v.RUNS.items():
    for n,ep in [('run.json',f'runs/{rid}'),('jobs.json',f'runs/{rid}/jobs?per_page=100'),('artifacts.json',f'runs/{rid}/artifacts?per_page=100')]:put(root/label/n,get(ep))
    run,_,_=v.metadata(label);assert run['head_sha']==head and run['status']=='completed' and run['conclusion']==status
records=[]
for entry in v.SPECS:
    key,label,name,jid,aid,digest,status=v.resolve(entry)
    d=root/key;put(d/'original.zip',get(f'artifacts/{aid}/zip'));put(d/'job.log',get(f'jobs/{jid}/logs'))
    members=v.verify_zip(entry);dump(d/'member-sha256.json',members)
    records.append(dict(name=key,run=v.RUNS[label][0],job=jid,artifact=aid,sha256=digest,qualified_sha=v.RUNS[label][1],conclusion=status,member_count=len(members)))
with __import__('zipfile').ZipFile(root/'supply-corrective/original.zip') as z:
    secret=json.loads(z.read('secret-disposition.json'))
with __import__('zipfile').ZipFile(root/'supply-second-corrective/original.zip') as z:
    wallet_tests=v.passed(z.read('wallet-security.log').decode(),37)
receipt=dict(qualified_sha=v.ORIGINAL,supply_chain_sha=v.CANDIDATE,adversarial_tests=52,wallet_tests=wallet_tests,unresolved_secret_findings=secret['unresolved_findings'],reviewed_false_positives=len(secret['accepted_false_positives']),records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='Retained original adversarial result, retained all three failed supply attempts and corrective evidence; no application tests during archive.')
dump(root/'CI-ACCOUNTABILITY.json',receipt)
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r13-scope-owners.json','scripts/commerce/verify-hsm-r13-closeout.py','.github/workflows/hsm-r13-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r13-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
reg=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');data=json.loads(reg.read_text());m=next(m for m in data['milestones'] if m['id']=='HSM-R13');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.ORIGINAL,archive='qualification/hsm-r13/',qualification=dict(receipt,archive_artifacts=len(records),archive_members=sum(r['member_count'] for r in records),archive_checksums=count),closeout='Effective only on verified authorized merge. COM-T01–T16 current and retained local evidence; no unresolved moderate-or-higher dependency finding or secret finding. No independent external signoff, live-chain, or distributed capacity claim.')
reg.write_text(json.dumps(data,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text();old='## HSM-R13 — Security and supply chain\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R13 upon verified HSM-R12 merge.')==1
road.write_text(s.replace(old,'## HSM-R13 — Security and supply chain\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.ORIGINAL+'. Permanent evidence: qualification/hsm-r13/. 52 adversarial tests and '+str(wallet_tests)+' Wallet/security tests passed; secret false positive reviewed and moderate-or-higher dependency audit clear. Original failed attempts retained. No external security signoff claimed.').replace('Next: HSM-R13 upon verified HSM-R12 merge.','Next: HSM-R14 upon verified HSM-R13 merge.'))
v.verify_register()
print(f'Archived {len(records)} ZIPs, {sum(r["member_count"] for r in records)} members, {count} verified checksums')
