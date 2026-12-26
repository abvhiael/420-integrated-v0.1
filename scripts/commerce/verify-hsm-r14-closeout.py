#!/usr/bin/env python3
"""Exact R14 closeout: no application tests or build."""
import importlib.util,json,os,pathlib,re,subprocess
spec=importlib.util.spec_from_file_location('archive',pathlib.Path(__file__).with_name('verify-hsm-r14-archive.py'))
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
BASELINE='2df510d3360c40b215d38c413d0b9ed83a148cd2'
CANDIDATE='1df55604fff130827d075d9ab3cce3d5caebd026'
ARCHIVED='001fb71770f1746dd182d24c737f12e27f7b067e'
GATE="  hsm-r14-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r14-deployment-packaging') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R14:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r14-closeout-scope.yml\n"
def git(*args):return subprocess.check_output(['git',*args],text=True).strip()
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r14-scope'])+']',1)
        else:b='    needs: [hsm-r14-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new





def verify_scope():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert git('rev-parse','HEAD')==head
    git('merge-base','--is-ancestor',ARCHIVED,head)
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    owners=set(json.loads(pathlib.Path('scripts/commerce/hsm-r14-scope-owners.json').read_text())['owners'])
    assert owners==set(["commerce-security-readiness","docs-qualify","docs-pages","resource-8a8-capacity-manifest","resource-protocol-audit","420indexer","explorer-exp-1-9","explorer-exp-2-1","bg-backgammon-qualification"])
    owner_paths={'.github/workflows/'+n+'.yml' for n in owners}
    protected=['commerce','packages/420-sdk','420-indexer','scripts/commerce','docs/commerce','contracts','notifications','go.mod','go.sum','verify','services/complianceauth','scripts/qualification-policy',*sorted(owner_paths)]
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,ARCHIVED).splitlines())
    pins={"scripts/qualification-policy/verify-trigger-isolation.py":"fab498eda8082b81e7fb47d72dcf86d3123bd7ae","scripts/qualification-policy/test_trigger_isolation.py":"e70d2f30891ec837b14e0ba04ea6a7511d147da6"}
    admin={'scripts/commerce/hsm-r14-scope-owners.json','scripts/commerce/verify-hsm-r14-closeout.py','.github/workflows/hsm-r14-closeout-scope.yml',*pins}
    assert original<=changed and changed<=original|admin|owner_paths,(changed-original-admin-owner_paths)
    for p in original:git('diff','--exit-code',ARCHIVED,head,'--',p)
    for p,b in pins.items():assert git('rev-parse',head+':'+p)==b,p
    for p in owner_paths:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',ARCHIVED+':'+p],text=True)),p
    n=v.verify_archive();v.verify_register()
    print(f'HSM-R14 exact source, {len(owners)} scope owners, {n} archive checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':verify_scope()
