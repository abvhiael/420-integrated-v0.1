#!/usr/bin/env python3
"""HSM-R11 immutable evidence reuse; original failure retained, no test execution."""
import hashlib,json,os,pathlib,re,subprocess,zipfile,sys
BASELINE='a159c20c8ccd1c09f89af2fab1fb98a393525064'
ORIGINAL='c2c68e19226b6051c5d66b1dee152e76c6c9f983'
CANDIDATE='d472bd2dff2845e207ee65886c4656b01847941d'
RUNS={'original':(51852303255,ORIGINAL,'failure'),'supplemental':(51852622339,'581ceedf49ba89dfcb6ebb54e72a7dfde54374cb','success'),'corrective':(51852724388,CANDIDATE,'success')}
SPECS=[["abi-original","identity-abi",160307770354,17874881211,"227918fca7b6914987b0418145b2a40a6e7c9177ce44c645e5f77c59116d5538",2,"original","failure"],["service","commerce-shared-services",160307770083,17873847931,"2eda673a9f1f4e1c2dab7e66b5f10e884ebd5e73701cf8206d19bf3bf406f0ac",3,"original","success"],["native","notifications-native-boundary",160307770393,17874860248,"666d67faf06de377e2a12326d1c30147a8892a9a3d12c9a347beb0547ceda93c",3,"original","success"],["browser","commerce-chromium",160307770431,17874571753,"5ada112ddb58a7b7c8dbbdef239a00406429a7cd26a85b1ec3584c8716d84e2b",3,"original","success"],["security","changed-source-security",160307770347,17873344245,"bbb01117478f838c0b40624d37ae88cdbdfad39529a7ce300e6a9cf9a1fc9280",3,"original","success"],["admission","direct-admission",160308782748,17874274445,"838297bc824d7a87496c85b452c1845c7785294d9d4674731717e9f4cae6e2c3",2,"supplemental","success"],["abi-corrective","identity-abi",160309113776,17873854735,"2cfa32af3f4501c0c90e698f1a2e2cbb4ea0e90565cdfa2d9fb05049fabc1408",2,"corrective","success"]]
ROOT=pathlib.Path('qualification/hsm-r11')
OWNERS_PATH=pathlib.Path('scripts/commerce/hsm-r11-scope-owners.json')
GATE="""  hsm-r11-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r11-shared-services') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R11:'))
    permissions:
      contents: read
    uses: ./.github/workflows/hsm-r11-closeout-scope.yml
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r11-scope'])+']',1)
        else:b='    needs: [hsm-r11-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new




def metadata(label):
    d=ROOT/label
    return tuple(json.loads((d/n).read_text()) for n in ['run.json','jobs.json','artifacts.json'])
def specs():return SPECS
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
        if key=='abi-original':
            assert 'pure' in log('qualification.log') and 'view' in log('qualification.log')
            assert re.search(r'(?:ℹ|#) fail 1\b',log('qualification.log'))
        elif key=='abi-corrective':
            passed('qualification.log',1)
            assert 'canonical Identity/Names ABI selectors and output tuple compatibility' in log('qualification.log')
        elif key=='service':
            passed('backend.log',79);passed('sdk.log',6)
        elif key=='native':
            assert len(re.findall(r'^--- PASS:',log('native.log'),re.M))==10
            assert re.search(r'^PASS$',log('native.log'),re.M)
            assert re.search(r'\b[0-9a-f]{64}\b',log('build.sha256'))
        elif key=='browser':
            assert 'HSM-R11 Chromium: 3 PASS' in log('browser.log')
            assert len(re.findall(r'^PASS HSM-R11',log('browser.log'),re.M))==3
        elif key=='admission':
            passed('gates.log',2)
            assert 'real v9 consent migration' in log('gates.log')
        else:
            assert json.loads(log('secrets.json'))==[]
            assert json.loads(log('retained-r10.json'))['archive_run']==51848012368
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
    protected=['scripts/qualification-policy','commerce','packages/420-sdk','420-indexer','scripts/commerce','docs/commerce','contracts/src/market','contracts/src/pay','contracts/src/interfaces','contracts/src/system','contracts/src/libraries','contracts/foundry.toml','notifications','go.mod','go.sum','verify','services/complianceauth']
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    # Original passing suites and corrected browser candidate share exact application source.
    git('diff','--exit-code',ORIGINAL,CANDIDATE,'--','commerce/src','commerce/sql','packages/420-sdk','contracts','420-indexer','commerce/web','notifications','go.mod','go.sum')
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    owners=set(json.loads(OWNERS_PATH.read_text())['owners'])
    assert all(re.fullmatch(r'[\w-]+',n) for n in owners)
    owner_paths={'.github/workflows/'+n+'.yml' for n in owners}
    admin={'scripts/commerce/archive-hsm-r11.py','scripts/commerce/verify-hsm-r11-closeout.py','scripts/commerce/hsm-r11-scope-owners.json','commerce/qualification/hsm-r11-ci-impact.py','.github/workflows/hsm-r11-closeout-scope.yml','.github/workflows/hsm-r11-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    policy_pins={}
    admin.update(policy_pins)
    for path,blob in policy_pins.items():assert git('rev-parse',head+':'+path)==blob,path
    assert original<=changed and all(p in original|admin|owner_paths or p.startswith('qualification/hsm-r11/') for p in changed)
    for p in original:git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    n=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R11')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r11/'
    assert 'Next: HSM-R12 upon verified HSM-R11 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R11 exact source, {len(owners)} scope owners and {n} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':
    if '--archive-only' in sys.argv:print('HSM-R11 independently verified archive checksums:',verify_archive())
    else:verify_scope()
,log('native.log'),re.M)
            assert re.search(r'\b[0-9a-f]{64}\b',log('build.sha256'))
        elif key=='browser':
            assert len(re.findall(r'^PASS\b',log('browser.log'),re.M))>=3
        elif key=='admission':
            passed('gates.log',2)
            assert 'real v9 consent migration' in log('gates.log')
        else:
            assert json.loads(log('secrets.json'))==[]
            assert json.loads(log('retained-r10.json'))['archive_run']==51848012368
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
    admin={'scripts/commerce/archive-hsm-r11.py','scripts/commerce/verify-hsm-r11-closeout.py','scripts/commerce/hsm-r11-scope-owners.json','commerce/qualification/hsm-r11-ci-impact.py','.github/workflows/hsm-r11-closeout-scope.yml','.github/workflows/hsm-r11-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    policy_pins={"scripts/qualification-policy/verify-trigger-isolation.py":"2560c0726d2485fdec850aac34c839a8b0b5d74c","scripts/qualification-policy/test_trigger_isolation.py":"c4cc7cfc39198963af9e2ac3d39cb0e9ce6c0a75"}
    admin.update(policy_pins)
    for path,blob in policy_pins.items():assert git('rev-parse',head+':'+path)==blob,path
    assert original<=changed and all(p in original|admin|owner_paths or p.startswith('qualification/hsm-r11/') for p in changed)
    for p in original:git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    n=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R11')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r11/'
    assert 'Next: HSM-R11 upon verified HSM-R11 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R11 exact source, {len(owners)} scope owners and {n} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':
    if '--archive-only' in sys.argv:print('HSM-R11 independently verified archive checksums:',verify_archive())
    else:verify_scope()
