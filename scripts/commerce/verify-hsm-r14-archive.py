#!/usr/bin/env python3
"""Verify exact deployment qualification evidence without rebuilding packages."""
import hashlib,json,pathlib,re,zipfile
ROOT=pathlib.Path('qualification/hsm-r14')
BASELINE='2df510d3360c40b215d38c413d0b9ed83a148cd2'
ORIGINAL='02db79b2dfb05beb4afdd35d46e417598146e123'
CANDIDATE='1df55604fff130827d075d9ab3cce3d5caebd026'
# Exact original and final source commits; original result is retained.
SPECS=[
 ('original',51875652965,160382862894,17882879287,'9cde2f397831549bc01b42c227c92a9c534b6421139033ba16a5a6f106e3ecc4',ORIGINAL,3),
 ('corrective',51875965440,160383863470,17884145780,'c939337cfdf0323fd249691f568aa5117c32ccf6ffd008d25a8153e4f5078462',CANDIDATE,5),
]
LOCKS={'commerce/package-lock.json','commerce/web/package-lock.json','packages/420-sdk/package-lock.json','420-indexer/package-lock.json'}
MEMBERS={'qualified-candidate.txt','lockfiles.sha256','build.log','reproducible.sha256','backend-files.txt','pages-files.txt','operational.log'}
def sha(b):return hashlib.sha256(b).hexdigest()
def resolve(spec):
    label,rid,jid,aid,digest,head,tests=spec
    d=ROOT/label
    run,jobs,artifacts=(json.loads((d/n).read_text()) for n in ('run.json','jobs.json','artifacts.json'))
    assert run['id']==rid and run['head_sha']==head and run['status']=='completed' and run['conclusion']=='success'
    job=next(j for j in jobs['jobs'] if j['id']==jid)
    assert job['name']=='deployment-package' and job['status']=='completed' and job['conclusion']=='success'
    assert all(s['conclusion']=='success' for s in job['steps'])
    a=next(a for a in artifacts['artifacts'] if a['name']==f'hsm-r14-deployment-{head}')
    assert a['workflow_run']['head_sha']==head and re.fullmatch(r'sha256:[0-9a-f]{64}',a['digest'])
    if aid is not None:assert a['id']==aid and a['digest']=='sha256:'+digest
    return label,rid,jid,a['id'],a['digest'].split(':')[1],head,tests
def verify_zip(spec):
    label,rid,jid,aid,digest,head,tests=resolve(spec)
    d=ROOT/label;p=d/'original.zip'
    assert sha(p.read_bytes())==digest,label
    with zipfile.ZipFile(p) as z:
        assert z.testzip() is None
        names=z.namelist()
        assert len(names)==len(set(names)) and set(names)==MEMBERS,names
        read=lambda name:z.read(name).decode()
        assert read('qualified-candidate.txt').strip()==head
        locks=dict((path,h) for h,path in (l.split('  ',1) for l in read('lockfiles.sha256').splitlines()))
        assert set(locks)==LOCKS
        for path,h in locks.items():assert sha(pathlib.Path(path).read_bytes())==h,path
        packages=dict((p,h) for h,p in (l.split('  ',1) for l in read('reproducible.sha256').splitlines()))
        assert set(packages)=={'backend.tar.gz','pages.tar.gz'} and all(re.fullmatch(r'[0-9a-f]{64}',h) for h in packages.values())
        build=read('build.log')
        for p in packages:assert p+': OK' in build,p
        backend=set(read('backend-files.txt').splitlines())
        assert {'./commerce/src/server.mjs','./commerce/src/deployment.mjs','./commerce/src/recovery-cli.mjs','./420-indexer/dist/src/event-stream.js','./420-indexer/dist/src/query-layer.js'}<=backend
        assert any(n.startswith('./commerce/node_modules/') for n in backend)
        assert any(n.startswith('./420-indexer/node_modules/') for n in backend)
        pages=set(read('pages-files.txt').splitlines())
        if label=='corrective':
            assert {'./dist/index.html','./dist/_routes.json','./dist/_headers','./functions/v1/[[path]].js','./wrangler.toml','./.node-version'}<=pages
        else:assert {'./index.html','./_routes.json','./_headers'}<=pages
        op=read('operational.log')
        for name,count in [('tests',tests),('pass',tests),('fail',0),('cancelled',0),('skipped',0)]:
            assert re.search(r'(?:ℹ|#) '+name+' '+str(count)+r'\b',op),(label,name)
        for name in ['packaged backend real process','startup rejects wrong digest','manifest pair and public build validation']:
            assert name in op
        if label=='corrective':
            assert 'monitor refuses stale' in op and 'packaged Pages routing' in op
        job=(d/'job.log').read_text()
        assert all(path+': OK' in job for path in LOCKS)
        return {n:sha(z.read(n)) for n in names},packages
def verify_archive():
    manifest={n:h for h,n in (l.split('  ',1) for l in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    receipt=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text())
    assert receipt['qualified_sha']==CANDIDATE and len(receipt['records'])==len(SPECS)
    for spec,record in zip(SPECS,receipt['records']):
        label,rid,jid,aid,digest,head,tests=resolve(spec)
        members,packages=verify_zip(spec)
        assert record==dict(name=label,run=rid,job=jid,artifact=aid,sha256=digest,qualified_sha=head,tests=tests,member_count=len(members),package_sha256=packages)
        assert members==json.loads((ROOT/label/'member-sha256.json').read_text())
    return len(manifest)
def verify_register():
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R14')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r14/'
    assert 'Next: HSM-R15 upon verified HSM-R14 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
if __name__=='__main__':
    print('HSM-R14 independently verified archive checksums:',verify_archive());verify_register()
