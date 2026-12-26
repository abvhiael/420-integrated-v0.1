#!/usr/bin/env python3
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r12-archive.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(n,b):
    p=root/n
    if p.exists():assert p.read_bytes()==b,n
    else:p.write_bytes(b)
def dump(n,x):put(n,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for n,ep in [('run.json',f'runs/{v.RUN}'),('jobs.json',f'runs/{v.RUN}/jobs?per_page=100'),('artifacts.json',f'runs/{v.RUN}/artifacts?per_page=100'),('original.zip',f'artifacts/{v.ARTIFACT}/zip'),('job.log',f'jobs/{v.JOB}/logs')]:put(n,get(ep))
dump('member-sha256.json',v.members())
record=dict(qualified_sha=v.CANDIDATE,run=v.RUN,job=v.JOB,artifact=v.ARTIFACT,sha256=v.DIGEST,archive_run=int(os.environ['GITHUB_RUN_ID']),tests=6,failed=0,skipped=0,scope='Local single-writer SQLite; no application reruns, contracts or browser execution.')
dump('CI-ACCOUNTABILITY.json',record)
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r12-scope-owners.json','scripts/commerce/verify-hsm-r12-closeout.py','.github/workflows/hsm-r12-closeout-scope.yml']+[str(p) for p in root.iterdir()]+[str(root/'ci-impact.json'),str(root/'SHA256SUMS')]
put('ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r12-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+p.name+'\n' for p in sorted(root.iterdir()) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R12');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r12/',qualification=dict(record,archive_artifacts=1,archive_members=2,archive_checksums=count),closeout='Effective on verified authorized merge. Local single-writer SQLite, new-file backup/restore, transaction and process interruption, key rotation, retention and at-least-once idempotent outbox. Multi-instance, live cloud backups, physical snapshot erasure and exactly-once remote delivery are not qualified.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R12 — Persistence, privacy and recovery\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R12 upon verified HSM-R11 merge.')==1
road.write_text(s.replace(old,'## HSM-R12 — Persistence, privacy and recovery\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r12/. Six targeted tests passed, including migration versions 0–10. Local single-writer SQLite only; no live cloud backup or exactly-once external delivery claim.').replace('Next: HSM-R12 upon verified HSM-R11 merge.','Next: HSM-R13 upon verified HSM-R12 merge.'))
v.verify_register()
print(f'Archived 1 original ZIP, 2 members, {count} checksums; reconciled acceptance.')
