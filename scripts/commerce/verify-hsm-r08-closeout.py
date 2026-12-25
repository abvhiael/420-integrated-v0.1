#!/usr/bin/env python3
"""HSM-R08 exact qualified source and immutable evidence reuse; no application tests."""
import hashlib,json,os,pathlib,re,subprocess,zipfile,sys
BASELINE='cb40d5a4487d0427ea33ef48aae75aac794ec49b'
CANDIDATE='6632e82bd7467e6d825078dd0b63a19fd3af0e0d'
RUN=51816987570
SPECS=[["abi","customer-abi",160194875911,17860912394,"978fc93d8c7270dc6a9c139475c0dd178fdeee038673809144d2f614d8cdbe76",2],["service","customer-service-sdk",160194875540,17860513987,"8f097c3cd6e1f9787904b2a30db0cb48bbbdb3224600ad2bad54d862f7b03f31",3],["browser","customer-browser",160194875737,17860559124,"47f8fd4c5aa5791981bb4aca7ba1638a0d7179cc5ab8a0fd62144843806dad63",3],["security","changed-source-security",160194875982,17860626648,"81421d11887379240695eaae9eea326bff3784eae6007363c2323ed67dbbf8bc",3]]
ROOT=pathlib.Path('qualification/hsm-r08')
OWNERS_PATH=pathlib.Path('scripts/commerce/hsm-r08-scope-owners.json')
GATE="""  hsm-r08-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r08-customer-lifecycle') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R08:'))
    permissions:
      contents: read
    uses: ./.github/workflows/hsm-r08-closeout-scope.yml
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r08-scope'])+']',1)
        else:b='    needs: [hsm-r08-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r08-scope.result == 'skipped' || (needs.hsm-r08-scope.result == 'success' && needs.hsm-r08-scope.outputs.isolated != 'true')) && ("+old+")"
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
            assert 'HSM-R08 cancel and complete ABI exactly match canonical compiled OrderRegistry' in log('qualification.log')
        elif key=='service':
            passed('backend.log',60);passed('sdk.log',6)
            for n in ['HSM-R08 customer cart replay','HSM-R08 buyer cancellation','HSM-R08 signed cart and history endpoints','HSM-R08 public ordering']:
                assert n in log('backend.log'),n
        elif key=='browser':
            passed('unit.log',23)
            assert 'HSM-R08 Chromium customer lifecycle: 4 PASS, 0 failed, 0 skipped' in log('browser.log')
            assert re.search(r'^HSM-R06 Chromium.*: PASS',log('browser.log'),re.M)
        else:
            assert json.loads(log('secrets.json'))==[]
            assert json.loads(log('retained-r07.json'))['archive_run']==51814661206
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
    protected=['commerce','packages/420-sdk','scripts/commerce','docs/commerce','contracts/src/market','contracts/src/pay','contracts/src/interfaces','contracts/src/system','contracts/src/libraries','contracts/foundry.toml']
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    owners=set(json.loads(OWNERS_PATH.read_text())['owners'])
    assert all(re.fullmatch(r'[\w-]+',n) for n in owners)
    owner_paths={'.github/workflows/'+n+'.yml' for n in owners}
    admin={'scripts/commerce/archive-hsm-r08.py','scripts/commerce/verify-hsm-r08-closeout.py','scripts/commerce/hsm-r08-scope-owners.json','commerce/qualification/hsm-r08-ci-impact.py','.github/workflows/hsm-r08-closeout-scope.yml','.github/workflows/hsm-r08-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    assert original<=changed and all(p in original|admin|owner_paths or p.startswith('qualification/hsm-r08/') for p in changed)
    for p in original:
        if p=='commerce/test/hsm-r08-abi.test.mjs':
            before=subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)
            expected=before.replace("process.env.HSM_R08_ORDER_ABI,'utf8'","(process.env.HSM_R08_ORDER_ABI??(process.env.COMMERCE_ARTIFACT_DIR+'/OrderRegistry420.sol/OrderRegistry420.json')),'utf8'")
            assert pathlib.Path(p).read_text()==expected
        else:git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    n=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R08')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r08/'
    assert 'Next: HSM-R09 upon verified HSM-R08 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R08 exact source, {len(owners)} scope owners and {n} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':
    if '--archive-only' in sys.argv:print('HSM-R08 independently verified archive checksums:',verify_archive())
    else:verify_scope()
