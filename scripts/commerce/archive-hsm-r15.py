#!/usr/bin/env python3
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r15-archive.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
records=[]
for r in v.SPECS:
    d=root/r['name'];rid=r['run'];jid=r['job'];aid=r['artifact']
    for n,ep in [('run.json',f'runs/{rid}'),('jobs.json',f'runs/{rid}/jobs?per_page=100'),('artifacts.json',f'runs/{rid}/artifacts?per_page=100')]:put(d/n,get(ep))
    put(d/'job.log',get(f'jobs/{jid}/logs'))
    if aid is not None:put(d/'original.zip',get(f'artifacts/{aid}/zip'))
    members=v.verify_record(r);dump(d/'member-sha256.json',members);records.append(dict(r,member_count=len(members)))
q,h=v.qualify();dump(root/'FINAL-RECONCILIATION.json',q);dump(root/'HSM-AUD-015.json',h)
receipt=dict(qualified_sha=v.CANDIDATE,records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='Local exact-source qualification; failed job results preserved; only successful steps accepted; no live provider or chain activation.')
dump(root/'CI-ACCOUNTABILITY.json',receipt)
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','docs/commerce/HSM-R15-QUALIFICATION.md','scripts/commerce/hsm-r15-scope-owners.json','scripts/commerce/verify-hsm-r15-closeout.py','.github/workflows/hsm-r15-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r15-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
reg=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');a=json.loads(reg.read_text());m=next(m for m in a['milestones'] if m['id']=='HSM-R15');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r15/',qualification=dict(receipt,archive_artifacts=sum(r['artifact'] is not None for r in records),archive_members=sum(r['member_count'] for r in records),archive_checksums=count,results=q),closeout='Effective on verified authorized merge. Local qualification only; operational testnet and external review remain gated.')
f=next(x for x in a['findings'] if x['id']=='HSM-AUD-015');f.update(status='CLOSED_ON_VERIFIED_MERGE',evidence='qualification/hsm-r15/HSM-AUD-015.json',resolution='48/48 assertions mapped to independently verified retained or replacement evidence; 30 retained, 18 replaced. Original expired COM-7 artifacts remain historical-only.')
reg.write_text(json.dumps(a,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text();old='## HSM-R15 — Unified pre-testnet qualification\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R15 upon verified HSM-R14 merge.')==1
road.write_text(s.replace(old,'## HSM-R15 — Unified pre-testnet qualification\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r15/. HSM-AUD-015: 30 retained and 18 verified replacement assertions. Local qualification only; R16 freeze remains open.').replace('Next: HSM-R15 upon verified HSM-R14 merge.','Next: HSM-R16 upon verified HSM-R15 merge.'))
doc=pathlib.Path('docs/commerce/HSM-R15-QUALIFICATION.md');s=doc.read_text().replace('Status: execution pending; no PASS asserted before results are reconciled.','Status: qualification reconciled; effective closure on verified authorized merge.')
doc.write_text(s+'\n## Final reconciliation\n\nExact candidate '+v.CANDIDATE+'. 62 targeted Foundry tests plus one compiled ABI test, 224 Node tests, 29 browser scenarios, 77 post-remediation Indexer tests; zero remaining dependency or secret findings. All 48 historical assertions verified (30 retained, 18 replaced). Original failed workflow conclusions are preserved. See qualification/hsm-r15/FINAL-RECONCILIATION.json and HSM-AUD-015.json. No live-chain, deployment or external-review claim.\n')
v.verify_register();print(f'Archived {len(records)} runs, {sum(r["artifact"] is not None for r in records)} ZIPs, {sum(r["member_count"] for r in records)} members, {count} verified checksums')
