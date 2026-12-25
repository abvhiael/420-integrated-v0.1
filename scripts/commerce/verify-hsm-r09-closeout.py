#!/usr/bin/env python3
"""HSM-R09 exact qualified source and immutable evidence reuse; no application tests."""
import hashlib,json,os,pathlib,re,subprocess,zipfile,sys
BASELINE='ae784f98d569055bf80e190e2bebf551188b2509'
CANDIDATE='b37feb0993ba65520370c40841ee1dc8619c2a1e'
RUN=51820107462
SPECS=[["abi","merchant-abi",160204835904,17861493539,"2474f6cfe05405ff3d1b97f373514d28ada943dc26e9aa68c7b002755a289d43",2],["service","merchant-service-sdk",160204835420,17862431228,"27d1ccb7849be71a36ee51f76984fd6ae2e0f3d1052351daefe612fbb711e2cb",3],["browser","merchant-chromium",160204835774,17862620829,"90071dafd6f4dd13d108b560c73c38761d686b4e171e894684ac792597ffbbc8",3],["security","changed-source-security",160204835883,17861788488,"fe616629d84b78715b44f87578aa537d92f6f8327bbd70c5b25bbc47c3bc5014",3]]
ROOT=pathlib.Path('qualification/hsm-r09')
OWNERS_PATH=pathlib.Path('scripts/commerce/hsm-r09-scope-owners.json')
GATE="""  hsm-r09-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:'))
    permissions:
      contents: read
    uses: ./.github/workflows/hsm-r09-closeout-scope.yml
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r09-scope'])+']',1)
        else:b='    needs: [hsm-r09-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new


def verify_zip(path,entry):
    key,job,jid,aid,digest,count=entry
    assert sha(path.read_bytes())==digest,key
    with zipfile.ZipFile(path) as z:
        assert z.testzip() is None
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        assert len(names)==len(set(names))==count
        assert all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in names)
        assert z.read('qualified-candidate.txt').decode().strip()==CANDIDATE
        def log(n):return z.read(n).decode()
        def passed(n,c):
            for label,num in [('pass',c),('fail',0),('skipped',0)]:
                assert re.search(r'(?:ℹ|#) '+label+' '+str(num)+r'\b',log(n)),(key,n,label)
        if key=='abi':
            passed('qualification.log',1)
            assert 'HSM-R09 canonical merchant invoice and fulfilment ABIs' in log('qualification.log')
        elif key=='service':
            passed('backend.log',62);passed('sdk.log',6)
            for n in ['HSM-R09 seller invoice intent','HSM-R09 merchant cancellation','HSM-R09 signed merchant paging']:
                assert n in log('backend.log'),n
        elif key=='browser':
            passed('unit.log',14)
            assert 'HSM-R09 Chromium merchant/customer lifecycle: 3 PASS, 0 failed, 0 skipped' in log('browser.log')
            assert re.search(r'^HSM-R05 Chromium.*: PASS',log('browser.log'),re.M)
        else:
            assert json.loads(log('secrets.json'))==[]
            assert json.loads(log('retained-r08.json'))['archive_run']==51818034470
        return {n:sha(z.read(n)) for n in names}
def verify_archive():
    manifest={n:h for h,n in (line.split('  ',1) for line in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    run=json.loads((ROOT/'run.json').read_text())
    assert run['id']==RUN and run['head_sha']==CANDIDATE and run['status']=='completed' and run['conclusion']=='success'
    jobs=json.loads((ROOT/'jobs.json').read_text())['jobs'];arts=json.loads((ROOT/'artifacts.json').read_text())['artifacts']
    records=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text())['records']
    assert len(records)==len(SPECS)
    for entry in SPECS:
        key,job,jid,aid,digest,count=entry
        j=next(j for j in jobs if j['id']==jid)
        assert j['name']==job and j['status']=='completed' and j['conclusion']=='success'
        a=next(a for a in arts if a['id']==aid)
        assert a['digest']=='sha256:'+digest and a['workflow_run']['head_sha']==CANDIDATE
        d=ROOT/key
        assert verify_zip(d/'original.zip',entry)==json.loads((d/'member-sha256.json').read_text())
        r=next(r for r in records if r['name']==key)
        assert r['job']==jid and r['artifact']==aid and r['sha256']==digest and r['member_count']==count and r['qualified_sha']==CANDIDATE
    return len(manifest)
def verify_scope():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert git('rev-parse','HEAD')==head
    git('merge-base','--is-ancestor',CANDIDATE,head)
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    protected=['scripts/qualification-policy','commerce','packages/420-sdk','scripts/commerce','docs/commerce','contracts/src/market','contracts/src/pay','contracts/src/interfaces','contracts/src/system','contracts/src/libraries','contracts/foundry.toml']
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    owners=set(json.loads(OWNERS_PATH.read_text())['owners'])
    assert all(re.fullmatch(r'[\w-]+',n) for n in owners)
    owner_paths={'.github/workflows/'+n+'.yml' for n in owners}
    admin={'scripts/commerce/archive-hsm-r09.py','scripts/commerce/verify-hsm-r09-closeout.py','scripts/commerce/hsm-r09-scope-owners.json','commerce/qualification/hsm-r09-ci-impact.py','.github/workflows/hsm-r09-closeout-scope.yml','.github/workflows/hsm-r09-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    policy_pins={"scripts/qualification-policy/verify-trigger-isolation.py":"ed05f49cd6f88b162c604fd4f0785da6b32b4e4d","scripts/qualification-policy/test_trigger_isolation.py":"7b2a7fff36c95d19037ecc3f3bb1cc0411410f5a"}
    admin.update(policy_pins)
    for path,blob in policy_pins.items():assert git('rev-parse',head+':'+path)==blob,path
    assert original<=changed and all(p in original|admin|owner_paths or p.startswith('qualification/hsm-r09/') for p in changed)
    for p in original:git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    n=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R09')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r09/'
    assert 'Next: HSM-R10 upon verified HSM-R09 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R09 exact source, {len(owners)} scope owners and {n} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':
    if '--archive-only' in sys.argv:print('HSM-R09 independently verified archive checksums:',verify_archive())
    else:verify_scope()
