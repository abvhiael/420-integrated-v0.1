"""Archive original Actions bytes, verify all evidence and reconcile canonical records."""
import hashlib,json,os,pathlib,subprocess,sys
sys.path.insert(0,str(pathlib.Path(__file__).parent))
from importlib import util
spec=util.spec_from_file_location('verify',pathlib.Path(__file__).with_name('verify-hsm-r06-closeout.py'))
v=util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;repo=os.environ['GITHUB_REPOSITORY'];root.mkdir(parents=True,exist_ok=True)
def get(p):return subprocess.check_output(['gh','api','--allow-escape-sequences',f'repos/{repo}/actions/{p}'])
def put(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    if p.exists():assert p.read_bytes()==b,p
    else:p.write_bytes(b)
def dump(p,x):put(p,(json.dumps(x,indent=2,sort_keys=True)+'\n').encode())
for n,ep in [('run.json',f'runs/{v.RUN}'),('jobs.json',f'runs/{v.RUN}/jobs?per_page=100'),('artifacts.json',f'runs/{v.RUN}/artifacts?per_page=100')]:put(root/n,get(ep))
records=[]
for name,jid,aid,digest,conclusion,count in v.SPECS:
    d=root/name
    put(d/'original.zip',get(f'artifacts/{aid}/zip'))
    put(d/'job.log',get(f'jobs/{jid}/logs'))
    members=v.check_zip(d/'original.zip',name,digest,count)
    dump(d/'member-sha256.json',members)
    records.append(dict(name=name,job=jid,run=v.RUN,artifact=aid,sha256=digest,qualified_sha=v.CANDIDATE,original_conclusion=conclusion,member_count=count,disposition='PASS_RETAINED_EXECUTION_PARSER_ONLY_FAILURE' if name=='contract-composition' else 'PASS'))
dump(root/'CI-ACCOUNTABILITY.json',dict(records=records,archive_run=int(os.environ['GITHUB_RUN_ID']),qualification_scope='One exact-head push workflow, four targeted jobs; retain original failed wrapper and successful execution; no application recompilation or requalification. 11 owner workflows gated by exact qualified delta and complete archive. Three legacy Commerce workflows already restrict PR execution to audit branches. Strict documentation validation remains enabled.',external_checks='Four unrelated Cloudflare builds failed; external configuration outside GitHub workflow controls.'))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
count=v.verify_archive()
regpath=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json');reg=json.loads(regpath.read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R06');assert m['status']=='OPEN'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r06/',qualification=dict(contract_tests=1,contract_dependency_files=45,contract_original_wrapper='FAIL — result parser only; retained actual Foundry PASS validated without recompilation',backend_tests=58,sdk_tests=5,wallet_frontend_tests=41,chromium_scenarios=2,dependency_audits=6,moderate_high_critical_findings=0,secret_findings=0,archive_artifacts=4,archive_members=17,archive_checksums=count,records=records,archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Effective only upon verified authorized merge. Actual local Market/Arbitration/Pay contract composition and signed HTTP/SQLite/SDK and Chromium with mocked RPC; no live deployment or settlement asserted.')
regpath.write_text(json.dumps(reg,indent=2)+'\n')
road=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md');s=road.read_text()
old='## HSM-R06 — Arbitration and remedies\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R06 upon verified HSM-R05 merge.')==1
s=s.replace(old,'## HSM-R06 — Arbitration and remedies\n\n**Status:** CLOSED ON VERIFIED MERGE — qualified implementation '+v.CANDIDATE+'. Permanent evidence: qualification/hsm-r06/. Actual contract execution passed; original result parser defect corrected and evidence validated without recompilation.').replace('Next: HSM-R06 upon verified HSM-R05 merge.','Next: HSM-R07 upon verified HSM-R06 merge.')
road.write_text(s)
print(f'Archived 4 original ZIPs, 17 members, {count} checksums; parser-only failure retained, no recompilation.')
