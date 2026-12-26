#!/usr/bin/env python3
"""R16 evidence-only source freeze; no builds, test execution or activation."""
import pathlib,json,hashlib,subprocess,importlib.util,collections
ROOT=pathlib.Path('qualification/hsm-r16')
BASE='0a014b26e2bb0ac691cdf5e464faa041828e1901'
R15_MERGE='6a0027c34202d5c40d9e1caeb6984effdbd8d00a'
CANDIDATE='51c2b6a69523179495f4d602facc576b04caf59b'
REG=pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json')
ROAD=pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md')
TESTNET=pathlib.Path('docs/commerce/HIGH-STREET-TESTNET-ROADMAP.md')
def git(*args):return subprocess.check_output(['git',*args])
def sha(b):return hashlib.sha256(b).hexdigest()
def load(p):return json.loads(p.read_text())
def dump(p,x):p.write_text(json.dumps(x,indent=2,sort_keys=True)+'\n')
def module(name,file):
    spec=importlib.util.spec_from_file_location(name,pathlib.Path(__file__).with_name(file))
    m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
def tree(ref):
    return {p.decode():meta.decode().split()[2] for entry in git('ls-tree','-r','-z',ref).split(b'\0') if entry for meta,p in [entry.split(b'\t',1)]}
def diff(a,b,*paths):return set(git('diff','--name-only',a,b,'--',*paths).decode().splitlines())
def verify_r01(a):
    i=load(pathlib.Path('docs/commerce/HSM-R01-INVENTORY.json'))
    assert i['baseline_sha']==a['baseline_sha'] and i['historical_sha']==a['historical_sha']
    for ref,t in [(i['baseline_sha'],i['baseline_tree']),(i['historical_sha'],i['historical_tree'])]:
        assert git('rev-parse',ref+'^{tree}').decode().strip()==t
    current,old=tree(i['baseline_sha']),tree(i['historical_sha'])
    assert len(i['entries'])==123 and not i['removed'] and len({r['path'] for r in i['entries']})==123
    for r in i['entries']:
        assert current[r['path']]==r['blob'],r['path']
        assert old.get(r['path'])==r['historical_blob'],r['path']
    counts=collections.Counter(r['disposition'] for r in i['entries'])
    assert sorted(counts.values())==[11,28,84],counts
    for r in i['dependency_tree_drift']:
        assert git('rev-parse',i['baseline_sha']+':'+r['path']).decode().strip()==r['current']
        assert git('rev-parse',i['historical_sha']+':'+r['path']).decode().strip()==r['historical']
    h=a['history']
    assert git('rev-parse','HEAD:'+h['record']).decode().strip()==h['record_blob']
    assert len(h['artifacts'])==10 and len(h['run_metadata'])==34
    assert all(r['verification']=='UNAVAILABLE_HISTORICAL_METADATA_ONLY' for r in h['artifacts'])
    assert not h['disposition']['original_bytes_recovered'] and not h['disposition']['independent_original_artifact_verification']
    assert a['pr594']['merged'];git('cat-file','-e',a['pr594']['merge_sha']+'^{commit}')
    return dict(baseline_sha=i['baseline_sha'],baseline_tree=i['baseline_tree'],historical_sha=i['historical_sha'],historical_tree=i['historical_tree'],inventory_entries=123,inventory_dispositions=dict(counts),historical_record_blob=h['record_blob'],historical_artifact_count=10,historical_workflow_records=34,historical_bytes_verified=False,disposition='Historical metadata and source inventory verified; no release credit from unavailable original bytes.')
def deferrals(a):
    assert [x['id'] for x in a['testnet']]==[f'HSM-T{i:02d}' for i in range(1,16)]
    assert all(x['status']=='TESTNET_GATED' for x in a['testnet'])
    assert 'TESTNET-GATED / OPEN' in TESTNET.read_text() and 'COM-9 remains independent external review' in TESTNET.read_text()
    return dict(operational_tasks=a['testnet'],limits=[
        dict(id='HSM-AUD-005',status='DISABLED_UNTIL_APPROVED',owner='HSM-T12',restriction='Native payment baseline only; no Swap without approved live authority.'),
        dict(id='HSM-AUD-006',status='ACCEPTED_TOPOLOGY_LIMIT',owner='HSM-T03/HSM-T13/HSM-T14',restriction='One process per persistent SQLite database; no distributed writers or exactly-once external delivery claim.'),
        dict(id='HSM-AUD-007',status='CONDITIONAL_EXTERNAL_BINDINGS',owner='HSM-T11',restriction='External Notifications, Search, Analytics and conditional Identity, Names, Arbitration bindings require actual approved authority and operational verification.'),
        dict(id='HSM-AUD-013',status='REGULATED_MERCHANDISE_NOT_AUTHORIZED',owner='HSM-T06/HSM-T15',restriction='Synthetic nonregulated merchandise only; regulated commerce requires separate compliance approval and qualification.'),
        dict(id='HSM-AUD-014',status='OPERATIONAL_UNVERIFIED',owner='HSM-T01–HSM-T04/HSM-T14',restriction='Actual chain, finalized Registry/code identities, provider deployment, persistent disk, DNS/TLS, backup, monitoring and alert delivery unverified.'),
        dict(id='PACKAGE-STAGING',status='SOURCE_FREEZE_ONLY',owner='HSM-T03/HSM-T04',restriction='R14 reproducible package hashes refer to R14 source; R15 changed manifest validator and Indexer lockfile. Generate and verify fresh exact-candidate packages at operational staging; never reuse R14 binary hashes as R15 release package hashes.'),
        dict(id='COM-9',status='EXTERNAL_REVIEW_AND_PRODUCTION_ACCEPTANCE_GATED',owner='COM-9',restriction='No production authorization, live settlement, external penetration-test signoff or operator go/no-go granted.')
    ],live_deployment_authorized=False,genesis_release_enabled=False,production_authorized=False)
def compute():
    a=load(REG);assert a['schema']=='420.high-street.acceptance.v1'
    ms=a['milestones'];assert [x['id'] for x in ms]==[f'HSM-R{i:02d}' for i in range(1,17)]
    assert all(x['status']=='CLOSED_ON_VERIFIED_MERGE' for x in ms[:15]) and ms[14]['qualified_sha']==CANDIDATE
    for x,y in [(CANDIDATE,R15_MERGE),(R15_MERGE,BASE),(BASE,'HEAD')]:git('merge-base','--is-ancestor',x,y)
    paths=['contracts','commerce','packages/420-sdk','420-indexer','wallet','config','deployments','notifications','verify','services/complianceauth','go.mod','go.sum']
    source_trees={p:git('rev-parse',CANDIDATE+':'+p).decode().strip() for p in paths}
    assert diff(CANDIDATE,R15_MERGE,*paths)=={'commerce/qualification/hsm-r15-ci-impact.py'},'unexpected R15 integration drift'
    assert not diff(R15_MERGE,'HEAD',*paths),'post-qualification source/dependency drift'
    assert not diff(R15_MERGE,'HEAD',*[f'qualification/hsm-r{i:02d}' for i in range(2,16)])
    r01=verify_r01(a)
    prior=module('prior','qualify-hsm-r15-evidence.py');summaries,_=prior.records()
    assert len(summaries)==13 and sum(x['verified_checksums'] for x in summaries)==434 and sum(x['zip_files'] for x in summaries)==65
    v=module('r15','verify-hsm-r15-archive.py');n=v.verify_archive();assert n==75
    results,history=v.qualify()
    assert results==ms[14]['qualification']['results'] and history==load(pathlib.Path('qualification/hsm-r15/HSM-AUD-015.json'))
    chain=[dict(id='HSM-R01',status=ms[0]['status'],evidence=r01)]
    for m,s in zip(ms[1:14],summaries):
        assert m['id']==s['milestone'];git('cat-file','-e',m['qualified_sha']+'^{commit}')
        git('merge-base','--is-ancestor',m['qualified_sha'],CANDIDATE)
        chain.append(dict(id=m['id'],status=m['status'],qualified_sha=m['qualified_sha'],archive=s))
    chain.append(dict(id='HSM-R15',status=ms[14]['status'],qualified_sha=CANDIDATE,archive=dict(verified_checksums=n,zip_files=11,records=12,members=391),results=results))
    manifests={str(p):sha(p.read_bytes()) for num in range(2,16) for p in sorted(pathlib.Path(f'qualification/hsm-r{num:02d}').rglob('SHA256SUMS'))}
    assert len(manifests)==23
    frozen=dict(schema='420.high-street.pre-testnet-freeze.v1',status='FROZEN_SOURCE_PRE_TESTNET_ONLY_ON_VERIFIED_MERGE',qualified_release_candidate=CANDIDATE,qualified_tree=git('rev-parse',CANDIDATE+'^{tree}').decode().strip(),r15_integration_merge=R15_MERGE,r16_integration_baseline=BASE,source_tree_ids=source_trees,allowed_integration_evidence_tool='commerce/qualification/hsm-r15-ci-impact.py',lockfile_sha256=results['lockfile_sha256'],prior_checksum_manifests=manifests,verified_milestones=15,verified_archive_milestones=14,verified_zip_archives=76,verified_archive_checksums=509,verified_historical_assertions=48,qualified_executions=393,release_gate='DISABLED_PENDING_OPERATIONAL_TESTNET_AND_COM9_ACCEPTANCE',deferrals_file='qualification/hsm-r16/OPERATIONAL-DEFERRALS.json',evidence_chain_file='qualification/hsm-r16/EVIDENCE-CHAIN.json',no_application_reexecution=True)
    return frozen,chain,deferrals(a)
def verify():
    checks={n:h for h,n in (l.split('  ',1) for l in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(checks)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for p,h in checks.items():assert sha((ROOT/p).read_bytes())==h,p
    f,c,d=compute()
    assert f==load(ROOT/'FREEZE-MANIFEST.json') and c==load(ROOT/'EVIDENCE-CHAIN.json') and d==load(ROOT/'OPERATIONAL-DEFERRALS.json')
    a=load(REG);m=a['milestones'][-1]
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and a['status']=='PRE_TESTNET_CLOSED_ON_VERIFIED_MERGE'
    assert m['archive']=='qualification/hsm-r16/' and m['qualification']['archive_checksums']==len(checks)
    assert 'PRE-TESTNET REMEDIATION CLOSED ON VERIFIED MERGE' in ROAD.read_text()
    print(f'HSM-R16: 15 milestones, 76 ZIP archives, 509 prior checksums, {len(checks)} freeze checksums independently verified; release remains gated')
if __name__=='__main__':verify()
