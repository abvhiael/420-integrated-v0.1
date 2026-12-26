#!/usr/bin/env python3
"""Verify immutable HSM-R12 archive and scope, without application execution."""
import hashlib,json,os,pathlib,re,subprocess,zipfile,sys
ROOT=pathlib.Path('qualification/hsm-r12')
BASELINE='0bc1245e397834fb4e9032cb707b0fc1eb8319bf'
CANDIDATE='1a83e3f5bac5f327f82d17c692d787bc5b5b445c'
RUN=51857734177
JOB=160325274998
ARTIFACT=17875819654
DIGEST='51c1458c9819f9d0f7c842c74e60e4bd516a8bf61bbb843ebb002bc83c14c0eb'
def sha(b):return hashlib.sha256(b).hexdigest()
def git(*args):return subprocess.check_output(['git',*args],text=True).strip()
def load(n):return json.loads((ROOT/n).read_text())
def members():
    p=ROOT/'original.zip'
    assert sha(p.read_bytes())==DIGEST
    with zipfile.ZipFile(p) as z:
        assert z.testzip() is None
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        assert sorted(names)==['qualified-candidate.txt','recovery.log'],names
        assert z.read('qualified-candidate.txt').decode().strip()==CANDIDATE
        log=z.read('recovery.log').decode()
        for label,num in [('tests',6),('pass',6),('fail',0),('cancelled',0),('skipped',0)]:
            assert re.search(r'(?:ℹ|#) '+label+' '+str(num)+r'\b',log),label
        for title in ['upgrades each historical schema','unknown or gapped migration history','same database aliases','backup and new-file restore','delivery key rotation','outbox replay after reopening']:
            assert re.search(r'(?:✔|ok \d+ -) R12 '+title,log),title
        return {n:sha(z.read(n)) for n in names}
def verify_archive():
    manifest={n:h for h,n in (l.split('  ',1) for l in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    run=load('run.json');assert run['id']==RUN and run['head_sha']==CANDIDATE and run['status']=='completed' and run['conclusion']=='success'
    jobs=load('jobs.json')['jobs'];assert len(jobs)==1
    j=jobs[0];assert j['id']==JOB and j['name']=='persistence-recovery' and j['conclusion']=='success'
    arts=load('artifacts.json')['artifacts'];assert len(arts)==1
    a=arts[0];assert a['id']==ARTIFACT and a['digest']=='sha256:'+DIGEST and a['workflow_run']['head_sha']==CANDIDATE
    assert members()==load('member-sha256.json')
    receipt=load('CI-ACCOUNTABILITY.json')
    assert receipt['qualified_sha']==CANDIDATE and receipt['run']==RUN and receipt['job']==JOB and receipt['artifact']==ARTIFACT and receipt['sha256']==DIGEST
    return len(manifest)
def verify_register():
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R12')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r12/'
    assert 'Next: HSM-R13 upon verified HSM-R12 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
if __name__=='__main__':
    print('HSM-R12 independently verified archive checksums:',verify_archive())
    verify_register()
