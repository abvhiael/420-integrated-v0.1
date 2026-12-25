#!/usr/bin/env python3
"""HSM-R10 immutable evidence reuse; original failure retained, no test execution."""
import hashlib,json,os,pathlib,re,subprocess,zipfile,sys
BASELINE='ab130183c25fba9aa6921e44d7b0a6ecea743a4f'
ORIGINAL='259f00364cb2b29c4bb94ff1a0c0a2d2900bc5d7'
CANDIDATE='302a18713da7c94042a7382e28e45055e9bfb46e'
RUNS={'original':(51830359558,ORIGINAL,'failure'),'corrective':(51847528627,CANDIDATE,'success')}
SPECS=[["abi","market-event-abi",160237512920,17866500251,"04312903b40f62cb40d572bede27fd8820c11e1cd4a02689e93a87727b3b4f36",2,"original","success"],["service","projection-service-sdk",160237513246,17865339251,"cb2295fb8218630eb2fbec52fd232ca7848e9ac5003ab4d4e9253cc279df80fe",3,"original","success"],["browser-original","projection-chromium",160237513475,17866131395,"4587603ad3f4a79fd6d762b5ec2f89965be3e5ec496db88ddba9fe48cce89dcd",3,"original","failure"],["security","changed-source-security",160237513331,17865014976,"dfbf7801e66c8dff1c17c18a7217309a84bcd83b4f51b3cb6de3c69a7a75ffef",3,"original","success"]]
ROOT=pathlib.Path('qualification/hsm-r10')
OWNERS_PATH=pathlib.Path('scripts/commerce/hsm-r10-scope-owners.json')
GATE="""  hsm-r10-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:'))
    permissions:
      contents: read
    uses: ./.github/workflows/hsm-r10-closeout-scope.yml
"""
def git(*args):return subprocess.check_output(['git',*args],text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
def transform(s):
    assert s.count('\njobs:\n')==1
    prefix,body=s.split('\njobs:\n')
    def gate(m):
        name,b=m[1],m[2]
        needs=re.search(r'^    needs: (.+)$',b,re.M)
        oldneeds=[]
        if needs:
            val=needs[1].strip()
            oldneeds=[x.strip() for x in (val[1:-1].split(',') if val.startswith('[') and val.endswith(']') else [val])]
            assert all(re.fullmatch(r'[\w-]+',x) for x in oldneeds),(name,val)
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r10-scope'])+']',1)
        else:b='    needs: [hsm-r10-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new




def metadata(label):
    d=ROOT/label
    return tuple(json.loads((d/n).read_text()) for n in ['run.json','jobs.json','artifacts.json'])
def specs():
    # Corrective artifact metadata must identify the exact completed job and
    # candidate, not any later run or arbitrary successful archive.
    run,jobs,arts=metadata('corrective')
    a=[a for a in arts['artifacts'] if a['name']=='hsm-r10-browser-corrective-'+CANDIDATE]
    assert len(a)==1 and re.fullmatch(r'sha256:[0-9a-f]{64}',a[0]['digest'])
    return SPECS+[['browser-corrective','projection-chromium',160292443374,a[0]['id'],a[0]['digest'][7:],3,'corrective','success']]
def verify_zip(path,entry):
    key,job,jid,aid,digest,count,label,conclusion=entry
    assert sha(path.read_bytes())==digest,key
    with zipfile.ZipFile(path) as z:
        assert z.testzip() is None,key
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        assert len(names)==len(set(names))==count
        assert all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in names)
        assert z.read('qualified-candidate.txt').decode().strip()==RUNS[label][1]
        def log(n):return z.read(n).decode()
        def passed(n,c):
            for label,num in [('pass',c),('fail',0),('skipped',0)]:assert re.search(r'(?:ℹ|#) '+label+' '+str(num)+r'\b',log(n)),(key,n,label)
        if key=='abi':
            passed('qualification.log',1)
            assert 'HSM-R10 compiled Market ABI -> real Indexer decoder/envelope -> finalized Commerce projection and rebuild' in log('qualification.log')
        elif key=='service':
            passed('backend.log',102);passed('sdk.log',6)
            for n in ['HSM-R10 replay ignores mutable lifecycle labels','HSM-R10 page cursor cannot skip','HSM-R10 notification ingestion','HSM-R10 asset-separated ledgers','HSM-R10 approved external readers']:
                assert n in log('backend.log'),n
        elif key=='browser-original':
            assert 'PASS HSM-R09 actual buyer checkout' in log('browser.log') and 'Timeout 30000ms exceeded' in log('browser.log')
        elif key=='browser-corrective':
            assert 'HSM-R10 Chromium: 3 PASS' in log('browser.log')
            assert 'HSM-R09 Chromium merchant/customer lifecycle: 3 PASS, 0 failed, 0 skipped' in log('browser.log')
        else:
            assert json.loads(log('secrets.json'))==[]
            assert json.loads(log('retained-r09.json'))['archive_run']==51824959650
        return {n:sha(z.read(n)) for n in names}
def verify_archive():
    manifest={n:h for h,n in (line.split('  ',1) for line in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    records=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text())['records']
    allspec=specs();assert len(records)==len(allspec)
    for label,(rid,head,result) in RUNS.items():
        run,jobs,arts=metadata(label)
        assert run['id']==rid and run['head_sha']==head and run['status']=='completed' and run['conclusion']==result
    for entry in allspec:
        key,job,jid,aid,digest,count,label,conclusion=entry
        run,jobs,arts=metadata(label)
        j=next(j for j in jobs['jobs'] if j['id']==jid)
        assert j['name']==job and j['status']=='completed' and j['conclusion']==conclusion
        a=next(a for a in arts['artifacts'] if a['id']==aid)
        assert a['digest']=='sha256:'+digest and a['workflow_run']['head_sha']==RUNS[label][1]
        d=ROOT/key
        assert verify_zip(d/'original.zip',entry)==json.loads((d/'member-sha256.json').read_text())
        r=next(r for r in records if r['name']==key)
        assert r['job']==jid and r['artifact']==aid and r['sha256']==digest and r['member_count']==count and r['qualified_sha']==RUNS[label][1] and r['original_conclusion']==conclusion
    return len(manifest)
def verify_scope():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert git('rev-parse','HEAD')==head
    git('merge-base','--is-ancestor',CANDIDATE,head)
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    protected=['scripts/qualification-policy','commerce','packages/420-sdk','420-indexer','scripts/commerce','docs/commerce','contracts/src/market','contracts/src/pay','contracts/src/interfaces','contracts/src/system','contracts/src/libraries','contracts/foundry.toml']
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    # Original passing suites and corrected browser candidate share exact application source.
    git('diff','--exit-code',ORIGINAL,CANDIDATE,'--','commerce/src','commerce/sql','packages/420-sdk','contracts','420-indexer')
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    owners=set(json.loads(OWNERS_PATH.read_text())['owners'])
    assert all(re.fullmatch(r'[\w-]+',n) for n in owners)
    owner_paths={'.github/workflows/'+n+'.yml' for n in owners}
    admin={'scripts/commerce/archive-hsm-r10.py','scripts/commerce/verify-hsm-r10-closeout.py','scripts/commerce/hsm-r10-scope-owners.json','commerce/qualification/hsm-r10-ci-impact.py','.github/workflows/hsm-r10-closeout-scope.yml','.github/workflows/hsm-r10-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    policy_pins={"scripts/qualification-policy/verify-trigger-isolation.py":"2560c0726d2485fdec850aac34c839a8b0b5d74c","scripts/qualification-policy/test_trigger_isolation.py":"c4cc7cfc39198963af9e2ac3d39cb0e9ce6c0a75"}
    admin.update(policy_pins)
    for path,blob in policy_pins.items():assert git('rev-parse',head+':'+path)==blob,path
    assert original<=changed and all(p in original|admin|owner_paths or p.startswith('qualification/hsm-r10/') for p in changed)
    for p in original:git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    n=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R10')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r10/'
    assert 'Next: HSM-R11 upon verified HSM-R10 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R10 exact source, {len(owners)} scope owners and {n} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':
    if '--archive-only' in sys.argv:print('HSM-R10 independently verified archive checksums:',verify_archive())
    else:verify_scope()
