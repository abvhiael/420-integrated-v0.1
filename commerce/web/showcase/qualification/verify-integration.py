import hashlib,json,os,pathlib,re,subprocess,zipfile
GATE="  hsm-ux01-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-ux01-showcase') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-UX01:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-ux01-closeout-scope.yml\n"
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-ux01-scope'])+']',1)
        else:b='    needs: [hsm-ux01-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-ux01-scope.result == 'skipped' || (needs.hsm-ux01-scope.result == 'success' && needs.hsm-ux01-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new






ROOT=pathlib.Path('commerce/web/showcase/qualification/final')
QUALIFIED='f09f301a6be5cea5534c3ff735cec2bfbc8b419b'
START='ac15c0730705bf29886ca763a9ed3f061246e080'
DIGEST='90f7c477a19a60a73d33577944cdb8206342e661237c7cd86e43e27cbfa10c50'
OWNERS={'resource-protocol-audit','resource-8a8-capacity-manifest','commerce-security-readiness'}
def git(*args):return subprocess.check_output(['git',*args],text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
def verify():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert git('rev-parse','HEAD')==head
    git('merge-base','--is-ancestor',QUALIFIED,head)
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    git('diff','--exit-code',START,base,'--','commerce','packages/420-sdk')
    original=set(git('diff','--name-only',START,QUALIFIED).splitlines())
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    owner_paths={'.github/workflows/'+n+'.yml' for n in OWNERS}
    extra={'.github/workflows/hsm-ux01-closeout-scope.yml','.github/workflows/hsm-ux01-archive.yml','commerce/web/showcase/qualification/verify-integration.py'}
    archive_paths={str(p) for p in ROOT.rglob('*') if p.is_file()}
    expected=original|owner_paths|extra|archive_paths
    assert changed==expected,(sorted(changed-expected),sorted(expected-changed))
    for p in original:git('diff','--exit-code',QUALIFIED,head,'--',p)
    for p in owner_paths:
        old=subprocess.check_output(['git','show',base+':'+p],text=True)
        assert pathlib.Path(p).read_text()==transform(old),p
    assert sha((ROOT/'run-51981557765.zip').read_bytes())==DIGEST
    with zipfile.ZipFile(ROOT/'run-51981557765.zip') as z:
        assert z.testzip() is None
        paths=set(z.namelist())
        assert len(paths)==23
        assert z.read('SOURCE-SHA').decode().strip()==QUALIFIED
        rows=z.read('SHA256SUMS').decode().splitlines()
        assert len(rows)==22
        for row in rows:
            digest,p=row.split(maxsplit=1);p=p.removeprefix('./')
            assert sha(z.read(p))==digest,p
        for p in paths:assert z.read(p)==(ROOT/'members'/p).read_bytes(),p
        assert {str(p.relative_to(ROOT/'members')) for p in (ROOT/'members').rglob('*') if p.is_file()}==paths
    q=json.loads((ROOT/'QUALIFICATION.json').read_text())
    assert q['qualifiedSource']==QUALIFIED and q['memberChecksums']==22 and q['viewportScenarios']==30
    print(json.dumps({'status':'PASS','qualifiedSource':QUALIFIED,'archiveChecksums':22,'scopeOwners':len(OWNERS),'applicationTestsReexecuted':False,'changedPaths':len(changed)},indent=2))
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':verify()
