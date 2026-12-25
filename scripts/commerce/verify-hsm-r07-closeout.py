#!/usr/bin/env python3
"""Exact source and evidence reuse only; no broader branch-based bypass."""
import hashlib,json,os,pathlib,re,subprocess,zipfile
BASELINE='35546ae15f0b1c68a5d4320835c9bc9c1e7bd6f0'
CANDIDATE='38bfac30e53707ee34808cd80fae1c2d27ee99f7'
ORIGINAL='28d4b00f8fb3a825e118c0857dae358332fbed96'
CORRECTIVE='f61b770b7727df0edd52ae1ceb5e348f465fbe3e'
SPECS=[["contract","merchant-contracts",51754438935,159994645536,17836820224,"6a340582cb09007b2fb45688abb178dfc06fc2502fd4c1049313c19472ce0a3e","28d4b00f8fb3a825e118c0857dae358332fbed96","success"],["original-storefront","storefront",51754438935,159994645886,17836253468,"779db8f62c355d9ef74f2e21c5deab9210deae8158a98d6717ec59f6d1fa7e84","28d4b00f8fb3a825e118c0857dae358332fbed96","failure"],["security","changed-source-security",51754438935,159994645813,17836790840,"493b2b669788f62809c18f6325ac34cd5395744c6980faadec6f85fccbcfc4fa","28d4b00f8fb3a825e118c0857dae358332fbed96","success"],["corrective","storefront-corrective",51755130212,159996959687,17836329313,"3504fb8d9a8b47bc1aa1377232f5b7d807b49db5f1874a88ff5acc22b9e81e81","f61b770b7727df0edd52ae1ceb5e348f465fbe3e","success"],["v4","merchant-resident",51755320597,159997608862,17835928715,"7289f7ab6a9617355a44d3c3ecf52b75b390582f1a6f08cb50a45be85819845f","38bfac30e53707ee34808cd80fae1c2d27ee99f7","success"]]
OWNERS=["420arbitration-consumers","420arbitration-pre10-whole-stack","420bet-dice-client","420bet-dice-level1","420bet-poker-ws7-consolidated-adversarial","420token-deployment","commerce-security-readiness","compute-developer","contracts-hardening","developer-hub","docs-qualify","pay-ecosystem","pay-invoice-builder","pay-merchant-business","pay-native-checkout","registry-reg-audit-3","registry-reg-audit-6","resource-8a2-artifact-reconciliation","resource-8a8-capacity-manifest","resource-protocol-audit","stake-audit-6"]
ROOT=pathlib.Path('qualification/hsm-r07')
GATE="""  hsm-r07-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r07-merchant-storefront') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R07:'))
    permissions:
      contents: read
    uses: ./.github/workflows/hsm-r07-closeout-scope.yml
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
            b=b.replace(needs[0],'    needs: ['+', '.join(oldneeds+['hsm-r07-scope'])+']',1)
        else:b='    needs: [hsm-r07-scope]\n'+b
        cond=re.search(r'^    if: (.+)$',b,re.M)
        old=cond[1] if cond else 'true'
        if old.startswith('${{') and old.endswith('}}'):old=old[3:-2].strip()
        # The extra skipped gate must not change ordinary success/skip semantics.
        if not re.search(r'\b(always|failure|cancelled|success)\s*\(',old):
            old=' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds]+['('+old+')'])
        else:
            old=old.replace('success()', '('+' && '.join([f"needs.{n}.result == 'success'" for n in oldneeds] or ['true'])+')')
        expr="always() && !cancelled() && (needs.hsm-r07-scope.result == 'skipped' || (needs.hsm-r07-scope.result == 'success' && needs.hsm-r07-scope.outputs.isolated != 'true')) && ("+old+")"
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        return '  '+name+':\n'+b
    new,n=re.subn(r'^  ([\w-]+):\n([\s\S]*?)(?=^  [\w-]+:\n|\Z)',gate,body,flags=re.M)
    assert n>0
    return prefix+'\njobs:\n'+GATE+new
def verify_zip(path,entry):
    key,job,run,jid,aid,digest,head,status=entry
    assert sha(path.read_bytes())==digest,key
    with zipfile.ZipFile(path) as z:
        assert z.testzip() is None,key
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        assert len(names)==len(set(names)) and all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in names)
        assert z.read('qualified-candidate.txt').decode().strip()==head
        def log(n):return z.read(n).decode()
        def count(n,c):
            s=log(n)
            assert re.search(r'(?:ℹ|#) pass '+str(c)+r'\b',s),n
            assert re.search(r'(?:ℹ|#) fail 0\b',s),n
            assert re.search(r'(?:ℹ|#) skipped 0\b',s),n
        if key=='contract':
            s=log('qualification.log')
            assert '142 tests passed, 0 failed, 0 skipped' in s
            for n in ['testControllerTransferRequiresAcceptanceAndInvalidatesRolesAcrossReturn','testPendingTransferCancelledOnDeactivationAndPayoutVersionPinned']:assert '[PASS] '+n+'(' in s
        elif key=='original-storefront':
            s=log('backend.log')
            assert 'COMMERCE_ARTIFACT_DIR required' in s and re.search(r'(?:ℹ|#) pass 85\b',s) and re.search(r'(?:ℹ|#) fail 2\b',s)
            ci=json.loads(log('ci-impact.json'))
            assert ci['base']==BASELINE and set(ci['changed'])==set(git('diff','--name-only',BASELINE,ORIGINAL).splitlines())
        elif key=='security':
            assert json.loads(log('secrets.json'))==[]
        elif key=='corrective':
            count('abi.log',2);count('backend.log',61);count('sdk.log',6);count('browser.log',28)
            assert 'COM-4 browser integration: 22 PASS, 0 failed, 0 skipped' in log('browser.log')
            assert 'PASS HSM-R07 finalized merchant control' in log('browser.log')
            assert json.loads(log('secrets.json'))==[]
        else:
            r=json.loads(log('residents/historical-reconciliation.json'))['MerchantRegistry420']
            assert r['current_source_blob']=='2df858b842b2d4f14cad11d413ccfd36c19e1edb' and r['immutable_only_transition'] is True
            assert r['dependency_reconciliation']['approved_source_overrides']['contracts/src/pay/MerchantRegistry420.sol']==ORIGINAL
        return {n:sha(z.read(n)) for n in names}
def verify_archive():
    manifest={n:h for h,n in (line.split('  ',1) for line in (ROOT/'SHA256SUMS').read_text().splitlines())}
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    for entry in SPECS:
        key,job,run,jid,aid,digest,head,status=entry
        d=ROOT/key
        run_meta=json.loads((ROOT/str(run)/'run.json').read_text())
        assert run_meta['id']==run and run_meta['head_sha']==head and run_meta['status']=='completed' and run_meta['conclusion']==('failure' if run==51754438935 else 'success')
        j=next(j for j in json.loads((ROOT/str(run)/'jobs.json').read_text())['jobs'] if j['id']==jid)
        assert j['name']==job and j['status']=='completed' and j['conclusion']==status
        a=next(a for a in json.loads((ROOT/str(run)/'artifacts.json').read_text())['artifacts'] if a['id']==aid)
        assert a['digest']=='sha256:'+digest and a['workflow_run']['head_sha']==head
        assert verify_zip(d/'original.zip',entry)==json.loads((d/'members.json').read_text())
    attempt=(ROOT/'archive-attempt-51756234881.log').read_text()
    assert 'no tests match the provided pattern' in attempt and 'AssertionError' in attempt
    registry=(ROOT/'registry-authority.log').read_text()
    assert '[PASS] test_REG_INV_009_registry_publication_grants_no_real_resident_authority(' in registry and '1 tests passed, 0 failed, 0 skipped (1 total tests)' in registry
    rr=json.loads((ROOT/'51756490015/run.json').read_text())
    assert rr['head_sha']=='bc5f404bc134ca54a49bde0150be7d86cacfafef' and rr['conclusion']=='failure'
    rj=next(j for j in json.loads((ROOT/'51756490015/jobs.json').read_text())['jobs'] if j['id']==160001359501)
    assert any(s['name']=='Direct merchant Registry authority regression' and s['conclusion']=='success' for s in rj['steps'])
    assert 'without `workflows` permission' in registry
    assert git('diff','--name-only',CANDIDATE,rr['head_sha'],'--','contracts')==''
    assert git('diff','--name-only',ORIGINAL,CORRECTIVE,'--','contracts')==''
    assert git('diff','--name-only',CORRECTIVE,CANDIDATE,'--','commerce','contracts','packages/420-sdk')==''
    return len(manifest)
def verify_scope():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert git('rev-parse','HEAD')==head
    git('merge-base','--is-ancestor',CANDIDATE,head)
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    protected=['commerce','contracts','packages/420-sdk','scripts/commerce','scripts/bridge-audit-12','docs/commerce']
    git('diff','--exit-code',BASELINE,base,'--',*protected)
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    admin={'scripts/commerce/archive-hsm-r07.py','scripts/commerce/verify-hsm-r07-closeout.py','scripts/commerce/qualify-hsm-r07-registry.py','.github/workflows/hsm-r07-closeout-scope.yml','.github/workflows/hsm-r07-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    owners={'.github/workflows/'+n+'.yml' for n in OWNERS}
    allowed=original|admin|owners
    assert original<=changed and all(p in allowed or p.startswith('qualification/hsm-r07/') for p in changed),sorted(changed-allowed)
    for p in original-owners:
        git('diff','--exit-code',CANDIDATE,head,'--',p)
    for p in owners:
        assert pathlib.Path(p).read_text()==transform(subprocess.check_output(['git','show',CANDIDATE+':'+p],text=True)),p
    count=verify_archive()
    m=next(m for m in json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())['milestones'] if m['id']=='HSM-R07')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r07/'
    assert 'Next: HSM-R08 upon verified HSM-R07 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R07 exact source, {len(OWNERS)} owner scopes and {count} archived checksums verified')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':verify_scope()
