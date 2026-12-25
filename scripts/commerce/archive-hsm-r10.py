#!/usr/bin/env python3
"""Archive original and corrective runs without running tests."""
import json,os,pathlib,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r10-closeout.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True);repo=os.environ['GITHUB_REPOSITORY']
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for label,(rid,head,result) in v.RUNS.items():
    for n,ep in [('run.json',f'runs/{rid}'),('jobs.json',f'runs/{rid}/jobs?per_page=100'),('artifacts.json',f'runs/{rid}/artifacts?per_page=100')]:put(root/label/n,get(ep))
    run,jobs,arts=v.metadata(label);assert run['head_sha']==head and run['status']=='completed' and run['conclusion']==result
records=[]
for entry in v.specs():
    key,job,jid,aid,digest,count,label,conclusion=entry
    d=root/key;put(d/'original.zip',get(f'artifacts/{aid}/zip'));put(d/'job.log',get(f'jobs/{jid}/logs'))
    dump(d/'member-sha256.json',v.verify_zip(d/'original.zip',entry))
    records.append(dict(name=key,job=jid,run=v.RUNS[label][0],artifact=aid,sha256=digest,qualified_sha=v.RUNS[label][1],original_conclusion=conclusion,member_count=count,disposition='PASS' if conclusion=='success' else 'FAILED_RETAINED_SUPERSEDED_BY_CORRECTIVE'))
dump(root/'CI-ACCOUNTABILITY.json',dict(records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),scope='Original 109 passing tests, no findings, failed browser evidence retained; corrective Chromium only. No repeat ABI compilation or backend test execution. Browser fixture and workflow changes only; exact application source unchanged. Evidence-only archival.'))
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','scripts/commerce/hsm-r10-scope-owners.json','.github/workflows/hsm-r10-closeout-scope.yml',str(root/'ci-impact.json'),str(root/'SHA256SUMS')]+[str(p) for p in root.rglob('*') if p.is_file()]
put(root/'ci-impact.json',subprocess.check_output(['python3','commerce/qualification/hsm-r10-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R10');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r10/',qualification=dict(original_sha=v.ORIGINAL,backend_tests=102,sdk_tests=6,compiled_abi_checks=1,compiler_input_files=4,chromium_projection_scenarios=3,merchant_regression_scenarios=3,secret_findings=0,archive_artifacts=len(records),archive_members=sum(r['member_count'] for r in records),archive_checksums=count,records=records,archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Effective only on verified authorized merge. Canonical Indexer envelopes, replay/reorg/rebuild, signed paging and notification ingestion, asset-separated tip/refund accounting and unknown delivery, optional external public hints and degraded local fallback. Actual HTTP/SQLite/SDK; mocked Wallet/RPC and external DTO responses; no live external service or settlement claim.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R10 — Indexer, search and analytics\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R10 upon verified HSM-R09 merge.')==1
s=s.replace(old,'## HSM-R10 — Indexer, search and analytics\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r10/. Original 109 automated tests and security scan passed; corrective Chromium scenarios and R09 regression passed. No live external service or settlement claim.').replace('Next: HSM-R10 upon verified HSM-R09 merge.','Next: HSM-R11 upon verified HSM-R10 merge.')
road.write_text(s)
print(f'Archived {len(records)} original/corrective ZIPs, {sum(r["member_count"] for r in records)} members, {count} checksums; reconciled acceptance and static trigger inventory.')
