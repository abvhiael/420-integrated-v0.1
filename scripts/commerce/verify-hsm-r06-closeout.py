"""HSM-R06 artifact validation and exact-source closeout. No application test dispatch."""
import hashlib,importlib.util,json,os,pathlib,re,subprocess,zipfile
BASELINE='9e4861cb198e20afaf87992fe4edd79921dce123'
CANDIDATE='38c746ac5ff393df03b4be52eb980157dbb335be'
RUN=51730900850
SPECS=[["contract-composition",159919454562,17826804231,"277a0683779e4343417ef4aa896371db5fd6630233415c7bf9e29737a4f970f8","failure",2],["backend-sdk",159919454765,17826618110,"3fe814d1bfd1912225d5bae429536be18b39f0cea7686b288e88f23e9e655828","success",5],["wallet-chromium",159919454780,17826889605,"2499638d0b353b7e8c988bc325fa6b83a02d618bb537df73c18cfac11d222833","success",2],["scoped-security",159919454497,17826738393,"798ddfe910e1328295761ce81b4ccaf36eaad30d4166b8f8039df84569972b0d","success",8]]
OWNERS={"420arbitration-consumers":["commerce","launchpad"],"420arbitration-pre10-whole-stack":["full-browser-local-evm","indexer-api-reorg","consumer-remedy-accounting","wallet-session-privacy"],"bnb-r16-authority-focused":["authority"],"commerce-security-readiness":["scope","repository-readiness"],"compute-developer":["classify"],"developer-hub":["qualify"],"pay-ecosystem":["ecosystem"],"registry-reg-audit-6":["qualify"],"resource-8a8-capacity-manifest":["dependency-scope"],"resource-protocol-audit":["dependency-scope"],"stake-audit-6":["level-1"]}
GATE="  hsm-r06-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r06-arbitration') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R06:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r06-closeout-scope.yml\n"
ROOT=pathlib.Path('qualification/hsm-r06')
PARSER='scripts/commerce/qualify-hsm-r06.py'
def git(*a):return subprocess.check_output(['git',*a],text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
def transform(s,jobs):
    assert s.count('\njobs:\n')==1
    s=s.replace('\njobs:\n','\njobs:\n'+GATE,1)
    for j in jobs:
        m=re.search(r'(\n  '+re.escape(j)+r':\n)([\s\S]*?)(?=\n  [A-Za-z0-9_-]+:\n|$)',s)
        assert m,j
        b=m[2]
        cond=re.search(r'^    if: (.+)$',b,re.M)
        needs=re.search(r'^    needs: (.+)$',b,re.M)
        if needs:
            v=needs[1]
            n=v[1:-1]+', hsm-r06-scope' if v.startswith('[') else v+', hsm-r06-scope'
            b=b.replace(needs[0],'    needs: ['+n+']',1)
        else:b='    needs: [hsm-r06-scope]\n'+b
        expr="always() && !failure() && !cancelled() && needs.hsm-r06-scope.outputs.isolated != 'true'"+(' && ('+cond[1]+')' if cond else '')
        if cond:b=b.replace(cond[0],'    if: '+expr,1)
        else:b='    if: '+expr+'\n'+b
        s=s[:m.start()]+m[1]+b+s[m.end():]
    return s
def check_zip(path,name,digest,count):
    assert sha(path.read_bytes())==digest,name
    with zipfile.ZipFile(path) as z:
        assert z.testzip() is None
        entries=[i.filename for i in z.infolist() if not i.is_dir()]
        assert len(entries)==len(set(entries))==count
        assert all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in entries)
        assert z.read('qualified-candidate.txt').decode().strip()==CANDIDATE
        if name=='contract-composition':
            spec=importlib.util.spec_from_file_location('r06parser',PARSER);module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
            log=z.read('qualification.log').decode()
            assert module.verify_retained(log)
            for bad in (log.replace('[PASS]','[FAIL]'),log.replace('1 tests passed, 0 failed','1 tests passed, 1 failed'),log.replace('0 skipped (1 total tests)','1 skipped (2 total tests)')):
                try:module.verify_retained(bad)
                except AssertionError:pass
                else:raise AssertionError('parser accepted negative fixture')
        elif name=='backend-sdk':
            for log,n in [('qualification.log',58),('sdk.log',5)]:
                s=z.read(log).decode()
                assert re.search(r'(?:ℹ|#) pass '+str(n)+r'\b',s) and re.search(r'(?:ℹ|#) fail 0\b',s) and re.search(r'(?:ℹ|#) skipped 0\b',s)
            ci=json.loads(z.read('ci-impact.json'))
            assert ci['base']==BASELINE and set(ci['changed'])==set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
            assert not any(x['workflow_run'] for x in ci['matching'])
        elif name=='wallet-chromium':
            s=z.read('qualification.log').decode()
            assert re.search(r'(?:ℹ|#) pass 41\b',s) and re.search(r'(?:ℹ|#) fail 0\b',s) and re.search(r'(?:ℹ|#) skipped 0\b',s)
            assert re.search(r'^HSM-R06 Chromium.*: PASS',s,re.M) and re.search(r'^HSM-R05 Chromium.*: PASS',s,re.M)
        else:
            reports=[n for n in entries if n.endswith('-full.json') or n.endswith('-runtime.json')]
            assert len(reports)==6
            for n in reports:
                v=json.loads(z.read(n))['metadata']['vulnerabilities']
                assert all(v[k]==0 for k in ('moderate','high','critical'))
            assert json.loads(z.read('secrets.json'))==[]
        return {n:sha(z.read(n)) for n in entries}
def verify_archive():
    manifest=dict((n,h) for h,n in (line.split('  ',1) for line in (ROOT/'SHA256SUMS').read_text().splitlines()))
    assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
    for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
    run=json.loads((ROOT/'run.json').read_text());jobs=json.loads((ROOT/'jobs.json').read_text())['jobs'];arts=json.loads((ROOT/'artifacts.json').read_text())['artifacts']
    assert run['id']==RUN and run['head_sha']==CANDIDATE and run['status']=='completed' and run['conclusion']=='failure'
    records=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text())['records']
    assert len(records)==4
    for name,jid,aid,digest,conclusion,count in SPECS:
        job=next(j for j in jobs if j['id']==jid)
        assert job['name']==name and job['status']=='completed' and job['conclusion']==conclusion
        art=next(a for a in arts if a['id']==aid)
        assert art['digest']=='sha256:'+digest and art['workflow_run']['head_sha']==CANDIDATE
        d=ROOT/name
        assert check_zip(d/'original.zip',name,digest,count)==json.loads((d/'member-sha256.json').read_text())
        record=next(r for r in records if r['name']==name)
        assert record['job']==jid and record['artifact']==aid and record['sha256']==digest and record['original_conclusion']==conclusion and record['qualified_sha']==CANDIDATE and record['member_count']==count
        if name=='contract-composition':
            assert record['disposition']=='PASS_RETAINED_EXECUTION_PARSER_ONLY_FAILURE'
            log=(d/'job.log').read_text()
            assert '1 tests passed, 0 failed, 0 skipped (1 total tests)' in log and 'AssertionError: incomplete Market/Arbitration/Pay contract qualification' in log
    return len(manifest)
def verify_scope():
    head,base,event=os.environ['HEAD'],os.environ['BASE'],os.environ['EVENT']
    assert all(re.fullmatch('[0-9a-f]{40}',x) for x in (head,base))
    assert git('rev-parse','HEAD')==head
    anchor=git('merge-base',base,head) if event=='pull_request' else base
    git('merge-base','--is-ancestor',CANDIDATE,head)
    # Check no concurrent changes to qualified dependencies on the target base.
    protected=['commerce','contracts','packages/420-sdk','scripts/commerce','docs/commerce']
    unrelated_tests=['contracts/test/ShutterBudAttention420.t.sol','contracts/test/ShutterBudCreatorRewards420.t.sol']
    # Establish the precise isolated compiler input closure from the immutable candidate.
    import posixpath
    closure=set()
    def include(source,logical):
        if logical in closure:return
        closure.add(logical)
        content=subprocess.check_output(['git','show',CANDIDATE+':'+source],text=True)
        for imported in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',content):
            target=posixpath.normpath(posixpath.join(posixpath.dirname(logical),imported))
            assert target.startswith('contracts/'),target
            include(target,target)
    include('commerce/qualification/HSMR06MarketRemedy.t.sol','contracts/test/HSMR06MarketRemedy.t.sol')
    assert len(closure)==45 and not closure.intersection(unrelated_tests)
    excludes=[':(exclude)'+p for p in unrelated_tests]
    git('diff','--exit-code',BASELINE,base,'--',*protected,*excludes)
    changed=set(git('diff','--name-only',anchor,head).splitlines())
    original=set(git('diff','--name-only',BASELINE,CANDIDATE).splitlines())
    administrative={PARSER,'scripts/commerce/verify-hsm-r06-closeout.py','scripts/commerce/archive-hsm-r06.py','.github/workflows/hsm-r06-closeout-scope.yml','.github/workflows/hsm-r06-archive.yml','docs/commerce/HSM-ACCEPTANCE.json','docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md'}
    allowed=original|administrative|{'.github/workflows/'+n+'.yml' for n in OWNERS}
    assert original<=changed and all(p in allowed or p.startswith('qualification/hsm-r06/') for p in changed),sorted(changed-allowed)
    git('diff','--exit-code',CANDIDATE,head,'--','commerce','contracts','packages/420-sdk','scripts/commerce',':(exclude)'+PARSER,':(exclude)scripts/commerce/archive-hsm-r06.py',':(exclude)scripts/commerce/verify-hsm-r06-closeout.py','.github/workflows/hsm-r06-qualification.yml',*excludes)
    for name,jobs in OWNERS.items():
        p='.github/workflows/'+name+'.yml'
        source=subprocess.check_output(['git','show',base+':'+p],text=True)
        assert pathlib.Path(p).read_text()==transform(source,jobs),p
    count=verify_archive()
    reg=json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())
    m=next(m for m in reg['milestones'] if m['id']=='HSM-R06')
    assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE and m['archive']=='qualification/hsm-r06/'
    assert 'Next: HSM-R07 upon verified HSM-R06 merge.' in pathlib.Path('docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md').read_text()
    print(f'HSM-R06 exact source, 11 scoped workflow owners, four original ZIPs, 17 members and {count} archived checksums verified.')
    with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
if __name__=='__main__':verify_scope()
