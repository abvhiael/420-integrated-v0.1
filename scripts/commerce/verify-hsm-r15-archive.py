#!/usr/bin/env python3
"""Independent exact-source verification; never installs dependencies or runs tests."""
import hashlib,json,pathlib,re,subprocess,zipfile,collections
ROOT=pathlib.Path('qualification/hsm-r15')
BASELINE='0b3803a73eb67e8cc1eadffe29426e7c311f2585'
CANDIDATE='51c2b6a69523179495f4d602facc576b04caf59b'
FOUNDRY='503d2156640ea90e105f97185c99a891fd527e58'
NODE='31e0cde0d28ab086ab4b3df9dc0f27964b734cdf'
SPECS=json.loads(pathlib.Path('scripts/commerce/hsm-r15-archive-spec.json').read_text())['records']
def sha(b):return hashlib.sha256(b).hexdigest()
def git(*args):return subprocess.check_output(['git',*args])
def load(p):return json.loads(p.read_text())
def verify_record(r):
    d=ROOT/r['name'];run=load(d/'run.json');jobs=load(d/'jobs.json')['jobs'];arts=load(d/'artifacts.json')['artifacts']
    assert (run['id'],run['head_sha'],run['status'],run['conclusion'])==(r['run'],r['workflow_head'],'completed',r['conclusion'])
    j=next(x for x in jobs if x['id']==r['job']);assert j['conclusion']==r['conclusion'] and j['status']=='completed'
    assert (d/'job.log').stat().st_size>0
    if r['artifact'] is None:
        assert not arts and not (d/'original.zip').exists()
        return {}
    a=next(x for x in arts if x['id']==r['artifact'])
    assert a['digest']=='sha256:'+r['sha256'] and a['workflow_run']['head_sha']==r['workflow_head']
    p=d/'original.zip';assert sha(p.read_bytes())==r['sha256']
    with zipfile.ZipFile(p) as z:
        assert z.testzip() is None and len(z.namelist())==len(set(z.namelist()))
        assert all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in z.namelist())
        return {n:sha(z.read(n)) for n in z.namelist() if not n.endswith('/')}
def diff(a,b,*paths):return set(git('diff','--name-only',a,b,'--',*paths).decode().splitlines())
def line_for(z,member,title,kind):
    lines=z.read(member).decode().splitlines()
    if kind=='solidity':pattern=r'^\[PASS\]\s+'+re.escape(title)+r'\('
    else:pattern=r'^(?:✔|✓|ok\s+\d+\s+-)\s*'+re.escape(title.rstrip('*'))+(r'' if title.endswith('*') else r'(?:\s+\(|$)')
    return next(l for l in lines if re.search(pattern,l))
def qualify():
    assert not diff(CANDIDATE,'HEAD','contracts','commerce/src','commerce/sql','commerce/test','commerce/web','commerce/deploy','420-indexer','packages/420-sdk')
    assert not diff(FOUNDRY,CANDIDATE,'contracts')
    assert diff(NODE,CANDIDATE,'contracts','commerce','420-indexer','packages/420-sdk')=={'420-indexer/package-lock.json'}
    assert not diff(FOUNDRY,NODE,'commerce/src','commerce/sql','commerce/web','commerce/deploy','420-indexer','packages/420-sdk')
    with zipfile.ZipFile(ROOT/'05-foundry/original.zip') as f,zipfile.ZipFile(ROOT/'11-node-browser/original.zip') as n,zipfile.ZipFile(ROOT/'12-indexer-remediation/original.zip') as i:
        assert f.read('qualified-candidate.txt').decode().strip()==FOUNDRY
        assert n.read('qualified-candidate.txt').decode().strip()==NODE
        assert n.read('foundry-qualified-candidate.txt').decode().strip()==FOUNDRY
        sol=[x for x in f.namelist() if x.startswith('sol-') and x.endswith('.log')]
        for x in sol+['abi-replacement.log']:assert f.read(x)==n.read(x),x
        p=json.loads(n.read('qualification-plan.json'));assert p['candidate']==NODE
        oldlocks=dict((path,h) for h,path in (l.split('  ',1) for l in n.read('lockfiles.sha256').decode().splitlines()))
        assert set(oldlocks)=={'commerce/package-lock.json','commerce/web/package-lock.json','packages/420-sdk/package-lock.json','420-indexer/package-lock.json'}
        for path,h in oldlocks.items():assert sha(git('show',NODE+':'+path))==h
        newlocks=dict(oldlocks);newhash,path=i.read('indexer-lockfile.sha256').decode().strip().split('  ',1)
        assert path=='420-indexer/package-lock.json' and newhash!=oldlocks[path]
        assert sha(i.read('indexer-package-lock.readback.json'))==newhash
        assert i.read('indexer-package-lock.readback.json')==git('show',CANDIDATE+':'+path)
        newlocks[path]=newhash
        for path,h in newlocks.items():assert sha(pathlib.Path(path).read_bytes())==h
        lock=json.loads(i.read('indexer-package-lock.readback.json'));assert lock['packages']['node_modules/ethers']['version']=='6.18.0' and lock['packages']['node_modules/ws']['version']=='8.23.1'
        for z,member in [(n,'dependencies-commerce.json'),(n,'dependencies-commerce-web.json'),(n,'dependencies-sdk.json'),(i,'dependencies-indexer.json')]:
            assert json.loads(z.read(member))['metadata']['vulnerabilities']['total']==0,member
        assert json.loads(n.read('secrets.json'))==[]
        assert json.loads(n.read('archive-validation-errors.json'))==[]
        archives=json.loads(n.read('archives.json'))
        assert len(archives)==13 and sum(x['zip_files'] for x in archives)==65 and sum(x['verified_checksums'] for x in archives)==434
        for group in p['contracts']:
            member='sol-'+pathlib.Path(group['file']).stem+'.log'
            for title in group['tests']:line_for(f,member,title,'solidity')
        solidity=sum(len(re.findall(r'^\[PASS\]',f.read(m).decode(),re.M)) for m in sol)
        assert solidity==62
        assert re.search(r'(?m)^ℹ pass 1$',f.read('abi-replacement.log').decode())
        node_count=0
        for group in p['node']:
            member='node-'+group['file'].replace('/','_')+'.log'
            log=n.read(member).decode()
            assert re.search(r'(?m)^ℹ fail 0$',log),member
            node_count+=sum(map(int,re.findall(r'(?m)^ℹ pass (\d+)$',log)))
            for title in group['tests']:line_for(n,member,title,'node')
            for prefix in group['dynamic']:line_for(n,member,prefix+'*','node')
        assert node_count==224
        browsers={'browser.log':22,'browser-r08.log':4,'browser-r09.log':3}
        for m,count in browsers.items():
            l=n.read(m).decode();assert f'{count} PASS, 0 failed, 0 skipped' in l and 'real authenticated Pages proxy hop' in l
            for width in ('1280x900','768x1024','320x740'):assert width in l
        ilog=i.read('indexer-tests.log').decode()
        assert sum(map(int,re.findall(r'(?m)^ℹ pass (\d+)$',ilog)))==77 and not any(int(x) for x in re.findall(r'(?m)^ℹ fail (\d+)$',ilog))
        # Revalidate the source closures and actual retained log lines. None rely
        # on the changed Indexer lockfile; directly consumed Indexer tests reran.
        for r in p['retained']:
            e=r['evidence'];assert not diff(NODE,CANDIDATE,*r['dependencies'])
            q=pathlib.Path(e['zip']);assert sha(q.read_bytes())==e['sha256']
            with zipfile.ZipFile(q) as z:assert e['line'] in z.read(e['member']).decode('utf-8','replace'),r['assertion']
        history=json.loads(n.read('historical-assertions.json'));assert history['historical_only'] and len(history['assertions'])==48
        for r in history['assertions']:
            if r['disposition']=='RETAINED_SOURCE_MATCH':
                assert r['retained'];r['final_disposition']='VERIFIED_RETAINED'
                for e in r['retained']:
                    assert any(x['assertion']==e['assertion'] and x['file']==e['file'] and x['evidence']==e['evidence'] for x in p['retained'])
                continue
            assert r['disposition']=='REPLACEMENT_SCHEDULED' and r['replacement'];proof=[]
            for x in r['replacement']:
                kind=x['kind'];title=x['assertion']
                if kind=='solidity':m='sol-'+pathlib.Path(x['file']).stem+'.log';proof.append(dict(run=51885028674,member=m,line=line_for(f,m,title,kind)))
                elif kind=='node':m='node-'+x['file'].replace('/','_')+'.log';proof.append(dict(run=51886613365,member=m,line=line_for(n,m,title,kind)))
                elif kind=='browser':proof.extend(dict(run=51886613365,member=m,assertions=count) for m,count in browsers.items())
                elif kind=='security':proof.append(dict(run=51886613365,member='secrets.json',findings=0))
                else:raise AssertionError(kind)
            r['final_disposition']='VERIFIED_REPLACEMENT';r['execution_evidence']=proof
        counts=collections.Counter(r['final_disposition'] for r in history['assertions']);assert counts=={'VERIFIED_RETAINED':30,'VERIFIED_REPLACEMENT':18}
        return dict(candidate=CANDIDATE,foundry_candidate=FOUNDRY,node_browser_candidate=NODE,solidity=solidity,compiled_abi=1,node=node_count,browser=sum(browsers.values()),indexer_requalification=77,retained_historical=30,replaced_historical=18,unresolved_historical=0,secret_findings=0,dependency_findings=0,lockfile_sha256=newlocks,prior_milestones=13,prior_zip_count=65,prior_checksums=434),history
def verify_archive():
    records=load(ROOT/'CI-ACCOUNTABILITY.json');assert records['qualified_sha']==CANDIDATE
    checks={n:h for h,n in (l.split('  ',1) for l in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(checks)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in checks.items():assert sha((ROOT/n).read_bytes())==h,n
    for r in SPECS:assert verify_record(r)==load(ROOT/r['name']/'member-sha256.json')
    q,h=qualify();assert q==load(ROOT/'FINAL-RECONCILIATION.json') and h==load(ROOT/'HSM-AUD-015.json')
    return len(checks)
def verify_register():
    a=load(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json'))
    m=next(x for x in a['milestones'] if x['id']=='HSM-R15')
    f=next(x for x in a['findings'] if x['id']=='HSM-AUD-015')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r15/'
    assert f['status']=='CLOSED_ON_VERIFIED_MERGE' and f['evidence']=='qualification/hsm-r15/HSM-AUD-015.json'
    assert 'Next: HSM-R16 upon verified HSM-R15 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
if __name__=='__main__':
    print('HSM-R15 independently verified archive checksums:',verify_archive());verify_register()
