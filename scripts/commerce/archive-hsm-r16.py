#!/usr/bin/env python3
import pathlib,json,os,subprocess,importlib.util
spec=importlib.util.spec_from_file_location('freeze',pathlib.Path(__file__).with_name('verify-hsm-r16-freeze.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
root=v.ROOT;root.mkdir(parents=True,exist_ok=True)
f,c,d=v.compute()
for name,value in [('FREEZE-MANIFEST.json',f),('EVIDENCE-CHAIN.json',c),('OPERATIONAL-DEFERRALS.json',d)]:v.dump(root/name,value)
v.dump(root/'CI-ACCOUNTABILITY.json',dict(workflow_run=int(os.environ['GITHUB_RUN_ID']),workflow_head=os.environ['GITHUB_SHA'],application_tests=0,contract_compilations=0,browser_tests=0,scope='Evidence verification, source freeze and register reconciliation only.'))
planned=['docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md','docs/commerce/HSM-R16-FREEZE.md','scripts/commerce/hsm-r16-scope-owners.json','scripts/commerce/verify-hsm-r16-closeout.py','.github/workflows/hsm-r16-closeout-scope.yml',str(root/'SHA256SUMS'),str(root/'ci-impact.json')]+[str(p) for p in root.rglob('*') if p.is_file()]
(root/'ci-impact.json').write_bytes(subprocess.check_output(['python3','scripts/commerce/hsm-r16-ci-impact.py',*planned]))
(root/'SHA256SUMS').write_text(''.join(v.sha(p.read_bytes())+'  '+str(p.relative_to(root))+'\n' for p in sorted(root.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
a=v.load(v.REG);m=a['milestones'][-1];assert m['status']=='OPEN'
for x in a['findings']:
    evidence={
      'HSM-AUD-002':(['HSM-R02','HSM-R15'],'Local authority/ABI and scoped behavioral drift reconciliation verified; not a live authority claim.'),
      'HSM-AUD-009':(['HSM-R08','HSM-R09','HSM-R15'],'Local customer and merchant lifecycle paths qualified; live settlement remains gated.'),
      'HSM-AUD-010':(['HSM-R08','HSM-R12','HSM-R15'],'Signed durable checkout recovery, idempotency, restart and privacy qualified locally.'),
      'HSM-AUD-011':(['HSM-R05','HSM-R10','HSM-R15'],'Funded refund and asset-separated accounting, tip/refund and unknown delivery qualified locally.'),
      'HSM-AUD-012':(['HSM-R10','HSM-R15'],'Signed paging, bounded projection ingestion/rebuild and local capacity qualified; deployed capacity remains gated.')
    }
    if x['id'] in evidence:
        ids,resolution=evidence[x['id']];x['previous_status']=x['status'];x['status']='REMEDIATED_QUALIFIED_LOCAL';x['resolution']=resolution;x['evidence']=[f'qualification/{i.lower()}/' for i in ids]
        if 'remaining_scope' in x:x['previous_remaining_scope']=x.pop('remaining_scope')
    if x['id'] in ('HSM-AUD-005','HSM-AUD-006','HSM-AUD-007','HSM-AUD-013','HSM-AUD-014'):
        x['freeze_disposition']='ACCEPTED_LIMIT_OR_OPERATIONAL_DEFERRAL_NO_RELEASE_AUTHORIZATION';x['freeze_evidence']='qualification/hsm-r16/OPERATIONAL-DEFERRALS.json'
m.update(status='CLOSED_ON_VERIFIED_MERGE',qualified_sha=v.CANDIDATE,archive='qualification/hsm-r16/',qualification=dict(f,archive_checksums=len((root/'SHA256SUMS').read_text().splitlines()),archive_run=int(os.environ['GITHUB_RUN_ID'])),closeout='Pre-testnet source freeze only; effective on verified authorized merge. Operational HSM-T01–T15 and COM-9 remain gated.')
a['status']='PRE_TESTNET_CLOSED_ON_VERIFIED_MERGE';a['freeze_manifest']='qualification/hsm-r16/FREEZE-MANIFEST.json';a['operational_deferrals']='qualification/hsm-r16/OPERATIONAL-DEFERRALS.json'
a['ci']['final_freeze']='Evidence-only; no application reexecution; exact-source gates before PR and merge.'
v.REG.write_text(json.dumps(a,indent=2)+'\n')
s=v.ROAD.read_text();old='## HSM-R16 — Final evidence and freeze\n\n**Status:** OPEN.'
assert s.count(old)==1 and s.count('Next: HSM-R16 upon verified HSM-R15 merge.')==1
s=s.replace(old,'## HSM-R16 — Final evidence and freeze\n\n**Status:** PRE-TESTNET REMEDIATION CLOSED ON VERIFIED MERGE — frozen qualified source '+v.CANDIDATE+'. Permanent freeze evidence: qualification/hsm-r16/. All 15 preceding milestones verified; 76 ZIPs and 509 prior checksums independently checked. Operational HSM-T01–T15 and COM-9 remain gated.')
s=s.replace('Next: HSM-R16 upon verified HSM-R15 merge.','Next: operational HSM-T01 only after explicit operator authorization; COM-9 external acceptance remains separate.').replace('HSM-R10 analytics remains open.','HSM-R10 analytics subsequently qualified locally; see R10/R15.')
v.ROAD.write_text(s)
pathlib.Path('docs/commerce/HSM-R16-FREEZE.md').write_text('# HSM-R16 — Final pre-testnet source freeze\n\nEffective on verified authorized merge. Frozen exact qualified implementation: '+v.CANDIDATE+'. The R15 integration merge is '+v.R15_MERGE+'. The R16 integration baseline is '+v.BASE+'.\n\nAll 15 preceding milestones independently verified: R01 inventory (123 entries) and historical-only disposition; R02–R15 archive bytes, metadata, 76 ZIPs and 509 prior checksums; 48/48 historical assertions reconciled. R15 executed 393 passing qualifications; no new application tests or compilations in R16.\n\nFreeze manifest: [FREEZE-MANIFEST.json](../../qualification/hsm-r16/FREEZE-MANIFEST.json). Evidence chain: [EVIDENCE-CHAIN.json](../../qualification/hsm-r16/EVIDENCE-CHAIN.json). Operational deferrals: [OPERATIONAL-DEFERRALS.json](../../qualification/hsm-r16/OPERATIONAL-DEFERRALS.json).\n\nLocal source qualification only. Historical COM-7 artifacts remain unavailable; no original artifact verification claimed. R14 package hashes are historical to R14, not final deployment package hashes. Fresh candidate packaging and manifest approval required at operational staging. Genesis release, actual chain/provider deployment, regulated merchandise, live shared-service authority and COM-9 external acceptance remain gated. No authorization to deploy or activate is granted.\n')
v.verify()
