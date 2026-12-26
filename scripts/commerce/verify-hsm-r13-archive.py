#!/usr/bin/env python3
"""Verify R13 immutable original and corrective evidence without running tests."""
import hashlib,json,pathlib,re,zipfile,subprocess
ROOT=pathlib.Path('qualification/hsm-r13')
ORIGINAL='c66ac46753fbd95a0624be79784f1d8f8b0f17e2'
BASELINE='cba541247c0e92a3b03626e7bfcb1e2c74679bd5'
FIRST='d220148b939eb0ccff98fae8a82d0a4c54544f6b'
SECOND='3b43dd37e44ec46584b485e9cbac7a20b1c88753'
CANDIDATE='d75fd52b50ad9adc54a923b9a6138d0332cfcbb8'
RUNS={'original':(51870630988,ORIGINAL,'failure'),'first-corrective':(51871995067,FIRST,'failure'),'second-corrective':(51872595635,SECOND,'failure'),'corrective':(51872937121,CANDIDATE,'success')}
# Last successful artifact ID/digest must be taken from the completed run, then
# pinned in the immutable repository receipt before verified acceptance.
SPECS=[('adversarial','original','adversarial',160366729106,17881712940,'40a13e8f8f334b159b1e6ed330282b114e291192ee29ab8ae659f2f1008b0fd2','success'),('supply-original','original','supply-chain',160366729391,17881618055,'3c16b8b69250c560657a74a7c5c4a182cecde787c5f01bd8822049d220b5fe5f','failure'),('supply-first-corrective','first-corrective','supply-chain',160371155791,17882166164,'13f27f2fb41f57dd7813743813565aa8d8f94515a94c739d0aa23907059413a9','failure'),('supply-second-corrective','second-corrective','supply-chain',160373093245,17882761246,'6fbb42845fc91489a7358f3415a7621129e52534fbaa300dc1615cfb4bbb47e0','failure'),('supply-corrective','corrective','final-supply',160374168271,17882945313,'7cecb9c5db76687c91f9ccc82917f42e1cb6a9ca5f7197dbb6e386a5697cda73','success')]
def sha(b):return hashlib.sha256(b).hexdigest()
def metadata(label):
    return tuple(json.loads((ROOT/label/n).read_text()) for n in ('run.json','jobs.json','artifacts.json'))
def resolve(entry):
    key,label,name,jid,aid,digest,status=entry
    run,jobs,arts=metadata(label)
    rid,head,conclusion=RUNS[label]
    assert run['id']==rid and run['head_sha']==head and run['status']=='completed' and run['conclusion']==conclusion
    j=next(j for j in jobs['jobs'] if j['id']==jid)
    assert j['name']==name and j['status']=='completed' and j['conclusion']==status
    a=next(a for a in arts['artifacts'] if a['name']==f'hsm-r13-{name}-{head}')
    assert a['workflow_run']['head_sha']==head and re.fullmatch(r'sha256:[0-9a-f]{64}',a['digest'])
    if aid is not None:assert a['id']==aid and a['digest']=='sha256:'+digest
    return key,label,name,jid,a['id'],a['digest'].split(':')[1],status
def passed(log,n=None):
    for label,num in [('fail',0),('cancelled',0),('skipped',0)]:assert re.search(r'(?:ℹ|#) '+label+' '+str(num)+r'\b',log),label
    m=re.search(r'(?:ℹ|#) pass (\d+)\b',log);assert m and int(m[1])>0
    if n is not None:assert int(m[1])==n
    return int(m[1])
def verify_zip(entry):
    key,label,name,jid,aid,digest,status=resolve(entry)
    p=ROOT/key/'original.zip';assert sha(p.read_bytes())==digest,key
    with zipfile.ZipFile(p) as z:
        assert z.testzip() is None
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        assert len(names)==len(set(names)) and all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in names)
        assert z.read('qualified-candidate.txt').decode().strip()==RUNS[label][1]
        read=lambda n:z.read(n).decode()
        if key=='adversarial':
            for file,n in [('http-security.log',31),('authority.log',7),('service-boundary.log',8),('financial-policy.log',5),('capacity.log',1)]:passed(read(file),n)
        elif key=='supply-original':
            f=json.loads(read('secrets.json'));assert len(f)==1 and f[0]['RuleID']=='generic-api-key' and f[0]['File'].endswith('/packages/420-sdk/src/commerce.ts') and f[0]['StartLine']==1 and f[0]['Secret']=='REDACTED'
        elif key=='supply-first-corrective':
            assert 'fatal: bad object '+ORIGINAL in (ROOT/key/'job.log').read_text()
        elif key=='supply-second-corrective':
            f=json.loads(read('secrets.json'));assert len(f)==2 and all(x['RuleID']=='generic-api-key' and x['Secret']=='REDACTED' for x in f)
            assert {x['File'].split('/hsm-r13-source/')[-1] for x in f}=={'packages/420-sdk/src/commerce.ts','scripts/commerce/review-hsm-r13-secrets.py'}
            for target in ('backend','web','sdk'):
                audit=json.loads(read('audit-'+target+'.json'));assert 'error' not in audit
                assert all(audit['metadata']['vulnerabilities'][severity]==0 for severity in ('info','low','moderate','high','critical','total'))
            passed(read('wallet-security.log'),37)
            assert 'Could not resolve' in read('build.log') or 'Could not resolve' in (ROOT/key/'job.log').read_text()
        elif key=='supply-corrective':
            disposition=json.loads(read('secret-disposition.json'));assert disposition['unresolved_findings']==0
            assert disposition['raw_findings']==len(disposition['accepted_false_positives']) and disposition['raw_findings']<=1
            for finding in disposition['accepted_false_positives']:
                assert finding=={'rule':'generic-api-key','path':'packages/420-sdk/src/commerce.ts','line':1,'blob':'d39e0d305ef1adbb30c44e9573df080c6cebf40b','disposition':'FALSE_POSITIVE_PUBLIC_API_SCHEMA_IDENTIFIER'}
            assert 'absent — signing disabled' in read('build.log')
            build=read('build.sha256').splitlines();assert len(build)>=8 and all(re.fullmatch(r'[0-9a-f]{64}  \./.+',line) for line in build)
            assert any(line.endswith('  ./_headers') for line in build)
            locks=read('lockfiles.sha256').splitlines();assert len(locks)==3
            for line in locks:
                digest,path=line.split('  ',1);assert path in ('commerce/package-lock.json','commerce/web/package-lock.json','packages/420-sdk/package-lock.json') and sha(pathlib.Path(path).read_bytes())==digest
        return {n:sha(z.read(n)) for n in names}
def verify_archive():
    manifest={n:h for h,n in (l.split('  ',1) for l in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    receipt=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text());assert receipt['qualified_sha']==ORIGINAL and receipt['supply_chain_sha']==CANDIDATE and len(receipt['records'])==len(SPECS)
    for entry,record in zip(SPECS,receipt['records']):
        key,label,name,jid,aid,digest,status=resolve(entry)
        assert record['artifact']==aid and record['sha256']==digest and record['job']==jid and record['run']==RUNS[label][0] and record['conclusion']==status
        assert verify_zip(entry)==json.loads((ROOT/key/'member-sha256.json').read_text())
    return len(manifest)
def verify_register():
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R13')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==ORIGINAL and m['archive']=='qualification/hsm-r13/' and m['qualification']['supply_chain_sha']==CANDIDATE
    assert 'Next: HSM-R14 upon verified HSM-R13 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
if __name__=='__main__':
    print('HSM-R13 independently verified archive checksums:',verify_archive());verify_register()
