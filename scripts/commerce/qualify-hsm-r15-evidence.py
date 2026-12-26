#!/usr/bin/env python3
"""Exact candidate evidence reuse; generate only necessary replacement work.

A checksum or a historical PASS is not proof of applicability. Each reused
assertion must come from an accepted successful archived ZIP, have an actual
positive execution line, and retain its complete selected source closure.
"""
import hashlib,json,pathlib,re,subprocess,sys,zipfile,functools,os,shutil,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[2]
os.chdir(ROOT)
BASE='0b3803a73eb67e8cc1eadffe29426e7c311f2585'
OUT=pathlib.Path('artifacts/hsm-r15')
OUT.mkdir(parents=True,exist_ok=True)
def git(*args):return subprocess.check_output(['git',*args],text=True).strip()
HEAD=git('rev-parse','HEAD')
def sha(b):return hashlib.sha256(b).hexdigest()
def write(name,obj):(OUT/name).write_text(json.dumps(obj,indent=2,sort_keys=True)+'\n')
def manifest(p):
    records={}
    for line in p.read_text().splitlines():
        if not line.strip():continue
        h,n=line.split('  ',1);q=(p.parent/n).resolve()
        assert q.is_relative_to(p.parent.resolve()) and q.is_file() and re.fullmatch(r'[0-9a-f]{64}',h),(str(p),n)
        assert sha(q.read_bytes())==h,str(q)
        records[str(q.relative_to(ROOT))]=h
    assert records,str(p)
    return records
def clean(s):return re.sub(r'\x1b\[[0-9;]*m','',s)
def log_lines(z):
    for n in z.namelist():
        if n.endswith(('.log','.txt')):
            for line in clean(z.read(n).decode('utf-8','replace')).splitlines():
                yield n,line
def read_checked(p,checks):
    assert checks.get(str(p))==sha(p.read_bytes()),str(p)
    return json.loads(p.read_text())
def normalize_meta(d,checks):
    runs={};jobs={};artifacts={}
    def add(index,obj):
        if not isinstance(obj,dict) or 'id' not in obj:return
        key=obj['id']
        if key in index:
            for field in ('head_sha','conclusion','digest','run_id'):
                if field in obj and field in index[key]:assert obj[field]==index[key][field],(key,field)
        index[key]=obj
    for path in sorted(d.rglob('*.json')):
        if str(path) not in checks:continue
        n=path.name
        if n not in ('run.json','job.json','jobs.json','artifact.json','artifacts.json'):continue
        obj=read_checked(path,checks)
        if n=='run.json':add(runs,obj)
        elif n=='job.json':add(jobs,obj)
        elif n=='artifact.json':add(artifacts,obj)
        elif n=='jobs.json':
            for x in obj if isinstance(obj,list) else obj['jobs']:add(jobs,x)
        else:
            for x in obj if isinstance(obj,list) else obj['artifacts']:add(artifacts,x)
    return runs,jobs,artifacts
def zip_members(p,checks):
    with zipfile.ZipFile(p) as z:
        names=[n for n in z.namelist() if not n.endswith('/')]
        assert len(names)==len(set(names)) and z.testzip() is None,str(p)
        assert all(not pathlib.PurePosixPath(n).is_absolute() and '..' not in pathlib.PurePosixPath(n).parts for n in names),str(p)
        actual={n:sha(z.read(n)) for n in names}
        expected_path=p.parent/'member-sha256.json'
        receipt=p.parent/'archive-verification.json'
        expected=None
        if str(expected_path) in checks:expected=read_checked(expected_path,checks)
        elif str(receipt) in checks:expected=read_checked(receipt,checks).get('member_sha256')
        if expected is not None:
            assert isinstance(expected,dict),str(p)
            # Some legacy exports include an enclosing directory. Match uniquely
            # by recorded path and digest, never by a guessed candidate filename.
            matched=set()
            for n,h in expected.items():
                matches=[m for m,v in actual.items() if (m==n or m.endswith('/'+n)) and v==h]
                assert len(matches)==1,(str(p),n)
                matched.add(matches[0])
            assert matched==set(actual),(str(p),'member inventory mismatch')
        return actual
def r02_records(m,d,checks,runs,jobs,arts):
    out=[]
    expected={'original','corrective','shared-consumer/focused','shared-consumer/bnb','shared-consumer/security','shared-consumer/commerce'}
    observed={str(p.parent.relative_to(d)) for p in d.rglob('run.json')}
    assert observed==expected,observed
    shared=read_checked(d/'shared-consumer/CI-ACCOUNTABILITY.json',checks)
    supporting=m['shared_consumer_correction']['supporting_runs']
    assert shared['supporting_runs']==supporting
    for label in sorted(expected):
        folder=d/label
        run=read_checked(folder/'run.json',checks)
        receipt=read_checked(folder/'archive-verification.json',checks)
        if label.startswith('shared-consumer/'):
            rec=next(x for x in supporting if x['run']==run['id'])
            assert receipt==rec,(label,'supporting receipt')
            j=jobs[rec['job']]
            assert run['head_sha']==rec['head_sha'] and j['conclusion']==rec['conclusion']=='success'
            if 'artifact' not in rec:
                assert label=='shared-consumer/commerce' and not (folder/'original.zip').exists()
                assert str(folder/'job.log') in checks
                out.append(dict(rec,layout=label,log_only=True))
                continue
            rec=dict(rec)
            # BnB is not Commerce. Its checkout differs from the workflow head;
            # verify both identities as metadata, never reuse its assertions.
            rec['qualified_sha']=rec.get('tested_checkout',rec['head_sha'])
            rec['reuse_excluded']=label!='shared-consumer/focused'
        else:
            a=read_checked(folder/'artifact.json',checks)
            j=read_checked(folder/'job.json',checks)
            candidate=(folder/'qualified-candidate.txt').read_text().strip()
            assert str(folder/'qualified-candidate.txt') in checks
            assert receipt['artifact_id']==a['id'] and receipt['qualified_sha']==candidate
            assert receipt['sha256']==a['digest'].removeprefix('sha256:')
            assert candidate==run['head_sha'] and j['conclusion']==('success' if label=='corrective' else 'failure')
            if label=='corrective':assert candidate==m['qualified_sha'] and run['id']==m['qualification']['run'] and j['id']==m['qualification']['job']
            else:assert run['id']==m['qualification']['original_run']
            rec=dict(run=run['id'],job=j['id'],head_sha=candidate,qualified_sha=candidate,artifact=a['id'],sha256=receipt['sha256'],conclusion=j['conclusion'])
        rec['layout']=label
        assert sha((folder/'original.zip').read_bytes())==rec['sha256'],label
        if (folder/'qualified-candidate.txt').exists():
            assert str(folder/'qualified-candidate.txt') in checks
            assert (folder/'qualified-candidate.txt').read_text().strip()==rec['head_sha']
        out.append(rec)
    assert len(out)==6
    return out
def records():
    acceptance=json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())
    completed=acceptance['milestones'][:14]
    assert [m['id'] for m in completed]==[f'HSM-R{i:02d}' for i in range(1,15)]
    assert all(m['status']=='CLOSED_ON_VERIFIED_MERGE' for m in completed)
    summaries=[];passing=[];errors=[]
    for m in completed[1:]:
        mid=m['id'];d=pathlib.Path('qualification')/mid.lower()
        try:
            checks={}
            for p in sorted(d.rglob('SHA256SUMS')):checks.update(manifest(p))
            assert checks,mid
            zips={};zip_inventory=[]
            runs,jobs,arts=normalize_meta(d,checks)
            for p in sorted(d.rglob('*.zip')):
                h=sha(p.read_bytes());assert checks.get(str(p))==h,(mid,p)
                members=zip_members(p,checks)
                matches=[a for a in arts.values() if a.get('digest')=='sha256:'+h]
                assert len(matches)==1,(str(p),'artifact metadata digest match',len(matches))
                a=matches[0];wf=a['workflow_run'];run=runs[wf['id']]
                assert wf['head_sha']==run['head_sha'],(str(p),'workflow identity')
                zips.setdefault(h,[]).append(p)
                zip_inventory.append(dict(path=str(p),sha256=h,artifact=a['id'],run=run['id'],head_sha=run['head_sha'],members=len(members)))
            assert zips,mid
            q=m.get('qualification',{})
            rs=list(q.get('records',[]))+list(q.get('supplemental',{}).get('records',[]))
            if mid=='HSM-R12':rs=[dict(q,conclusion='success')]
            if mid=='HSM-R02':rs=r02_records(m,d,checks,runs,jobs,arts)
            accounted=set()
            for rec in rs:
                digest=rec.get('sha256','').removeprefix('sha256:')
                if not digest:
                    # Explicitly retained log-only records are never promoted to
                    # ZIP-backed evidence. Still validate the actual run/job pair.
                    if rec.get('run') in runs and rec.get('job') in jobs:
                        assert jobs[rec['job']]['conclusion']==rec.get('conclusion')
                    continue
                assert digest in zips,(mid,rec.get('artifact'),digest)
                accounted.add(digest)
                a=arts[rec['artifact']];run=runs[rec['run']];job=jobs[rec['job']]
                assert a['digest']=='sha256:'+digest and a['workflow_run']['id']==run['id']
                assert job.get('run_id',run['id'])==run['id']
                if 'head_sha' in job:assert job['head_sha']==run['head_sha']
                if 'head_sha' in rec:assert rec['head_sha']==run['head_sha']
                status=rec.get('original_conclusion') or rec.get('job_conclusion') or rec.get('conclusion') or ('success' if mid=='HSM-R14' else None)
                assert status==job['conclusion'],(mid,rec['job'],status,job['conclusion'])
                candidate=rec.get('qualified_sha') or rec.get('qualified_implementation') or rec.get('head_sha')
                assert isinstance(candidate,str) and re.fullmatch(r'[0-9a-f]{40}',candidate),(mid,rec)
                p=zips[digest][0]
                if rec.get('git_blob'):assert git('rev-parse',HEAD+':'+str(p))==rec['git_blob']
                if rec.get('reuse_excluded'):continue
                partial=mid=='HSM-R13' and rec.get('name')=='supply-second-corrective'
                parser_only=mid=='HSM-R06' and rec.get('disposition')=='PASS_RETAINED_EXECUTION_PARSER_ONLY_FAILURE'
                if status!='success' and not partial and not parser_only:continue
                # Compare against the actual checkout, not just its implementation
                # label; preserve both identities and never claim a failed job passed.
                actual=rec.get('tested_checkout') or run['head_sha']
                git('cat-file','-e',actual+'^{commit}')
                with zipfile.ZipFile(p) as z:
                    for n in z.namelist():
                        if n.rsplit('/',1)[-1] in ('qualified-candidate.txt','qualified-implementation.txt','checkout.txt'):
                            value=z.read(n).decode().strip()
                            assert value in (candidate,actual,run['head_sha']),(mid,n,value)
                    lines=[]
                    for n,line in log_lines(z):
                        if partial and not n.endswith('wallet-security.log'):continue
                        if re.match(r'^\s*(?:✔|✓|\[PASS\]|PASS\s|ok\s+\d+\s+-)',line):lines.append([n,line.strip()])
                    passing.append(dict(milestone=mid,artifact=rec['artifact'],job=rec['job'],candidate=actual,qualified_implementation=candidate,zip=str(p),sha256=digest,lines=lines,scope='verified passing Wallet substep only' if partial else 'accepted parser-only failure; positive execution lines only' if parser_only else 'successful archived job'))
            assert accounted==set(zips),(mid,'unreconciled ZIP digest',sorted(set(zips)-accounted))
            summaries.append(dict(milestone=mid,manifest_count=len(list(d.rglob('SHA256SUMS'))),verified_checksums=len(checks),zip_files=sum(map(len,zips.values())),zip_digests=sorted(zips),zip_inventory=zip_inventory,accepted_passing_records=sum(x['milestone']==mid for x in passing),layouts=[x.get('layout') for x in rs] if mid=='HSM-R02' else []))
            print(mid+' archive inventory verified: '+str(len(zip_inventory))+' ZIPs, '+str(len(checks))+' checksums',flush=True)
        except Exception as exc:
            errors.append(dict(milestone=mid,error=repr(exc)))
            print(mid+' verification failed: '+repr(exc),flush=True)
    write('archives.json',summaries)
    write('archive-validation-errors.json',errors)
    assert not errors,'archive metadata verification failed; see complete errors report'
    return summaries,passing
@functools.lru_cache(None)
def changed(candidate):
    return set(subprocess.check_output(['git','diff','--name-only','-z',candidate,HEAD],text=True).split('\0'))-set([''])
def same(candidate,paths):
    return not any(q==p or q.startswith(p+'/') for q in changed(candidate) for p in paths)
def relative(p):return str(p.resolve().relative_to(ROOT))
def js_closure(p,seen=None):
    if seen is None:seen=set()
    p=p.resolve()
    if p in seen:return seen
    assert p.is_file(),p
    seen.add(p)
    data=p.read_text()
    # Resolve static imports and explicit dynamic relative imports. Built SDK and
    # Indexer imports map back to their actual checked-in source and build inputs.
    for name in re.findall(r"""(?:from\s*|import\s*\(\s*|import\s*)['"]([^'"]+)['"]""",data):
        if not name.startswith('.'):continue
        q=(p.parent/name).resolve()
        if '/dist/' in str(q):
            q=pathlib.Path(str(q).replace('/dist/','/src/' if '/packages/420-sdk/' in str(q) else '/')).with_suffix('.ts')
        if not q.exists() and q.suffix=='.js':
            if q.name in ('bridge-runtime.js','treasury-runtime.js') and 'packages/420-sdk/src/' in str(q):
                declaration=q.with_suffix('.d.ts');assert declaration.is_file();js_closure(declaration,seen)
                q=ROOT/'wallet/web/core'/({'bridge-runtime.js':'bridge-client.js','treasury-runtime.js':'treasury-client.js'}[q.name])
            else:q=q.with_suffix('.ts')
        if q.is_file() and q.suffix in ('.js','.mjs','.ts'):js_closure(q,seen)
        elif not q.exists():raise AssertionError(f'unresolved source import {p}: {name}')
    return seen
def node_dependencies(p):
    seen={relative(x) for x in js_closure(p)}
    path=str(p)
    if path.startswith('commerce/'):
        seen.update(['commerce/sql','commerce/package.json','commerce/package-lock.json'])
    if path.startswith('commerce/web/') or any(x.startswith('commerce/web/') for x in seen):
        seen.update(['commerce/web/package.json','commerce/web/package-lock.json'])
    if path.startswith('packages/420-sdk/') or any(x.startswith('packages/420-sdk/') for x in seen):
        seen.update(['packages/420-sdk/src','packages/420-sdk/scripts','packages/420-sdk/package.json','packages/420-sdk/package-lock.json','packages/420-sdk/tsconfig.json','wallet/web/core/bridge-client.js','wallet/web/core/treasury-client.js','wallet/web/core/keccak.js'])
    if path.startswith('420-indexer/') or any(x.startswith('420-indexer/') for x in seen):
        seen.update(['420-indexer/src','420-indexer/sql','420-indexer/descriptors','420-indexer/package.json','420-indexer/package-lock.json','420-indexer/tsconfig.json'])
    if p.name=='hsm-r15-manifest.test.mjs':seen.update(['commerce/deploy/validate-web-manifest.mjs','commerce/deploy/verify-manifest-pair.mjs'])
    return sorted(seen)
def sol_closure(source,rel,files=None):
    if files is None:files={}
    if rel in files:return files
    files[rel]=source
    for name in re.findall(r"""import\s+(?:[^;]*?from\s+)?['"]([^'"]+)['"]\s*;""",source.read_text()):
        q=(ROOT/'contracts'/rel).parent/name;q=q.resolve();r=q.relative_to(ROOT/'contracts')
        sol_closure(q,r,files)
    return files
SOL_NAMES=['Market420','MarketHSMR03','MarketPaySettlementAdapter420','PayNativeInvoiceCheckout420','PayMerchantInvoiceBuilder420','InvoiceRegistry420Fuzz','PaymentRouter420','PaymentRouter420Limits','PayAudit3Lifecycle420','PayAudit4SettlementAndAccounting420','PaymentAtomicSettlement420','PayMerchantBusiness420','PayFocusedHardening420','RefundManager420Fuzz','HSMR05RefundRecovery','HSMR06MarketRemedy','ArbitrationProtocolQualification420','RefundManager420Funded','ArbitrationGenesis420']
def solidity_source(name):
    p=pathlib.Path('contracts/test')/(name+'.t.sol')
    if not p.exists():p=pathlib.Path('commerce/qualification')/(name+'.t.sol')
    assert p.exists(),p
    return p,pathlib.Path('test')/p.name
def proof(title,deps,passing,kind='node'):
    for rec in reversed(passing):
        for member,line in rec['lines']:
            if kind=='sol':
                match=re.match(r'^\[PASS\]\s+'+re.escape(title)+r'\(',line)
            else:
                match=re.match(r'^(?:✔|✓|ok\s+\d+\s+-)\s*'+re.escape(title)+r'(?:\s+\(|$)',line)
            if match and same(rec['candidate'],deps):
                return {k:rec[k] for k in ('milestone','artifact','job','candidate','zip','sha256','scope')}|dict(member=member,line=line)
    return None
def plan(passing):
    retained=[];replacement=[];contract=[];nodes=[]
    for name in SOL_NAMES:
        p,rel=solidity_source(name);closure=sol_closure(p,rel)
        deps=sorted({str(x) if not x.is_absolute() else relative(x) for x in closure.values()}|{'contracts/foundry.toml'})
        titles=re.findall(r'\bfunction\s+(test\w+)\s*\(',p.read_text())
        assert titles,str(p)
        missing=[]
        for title in titles:
            result=proof(title,deps,passing,'sol')
            if result:retained.append(dict(kind='solidity',file=str(p),assertion=title,dependencies=deps,evidence=result))
            else:missing.append(title);replacement.append(dict(kind='solidity',file=str(p),assertion=title,reason='no source-identical verified passing line'))
        if missing:contract.append(dict(file=str(p),rel=str(rel),tests=missing))
    # Every directly consumed service, Commerce SDK and Indexer test unit;
    # explicitly omit unrelated SDK/Indexer families and packaged R14 suite.
    node_files=[p for p in sorted(pathlib.Path('commerce/test').glob('*.test.mjs')) if p.name not in ('hsm-r08-abi.test.mjs','hsm-r14-deployment.test.mjs')]
    node_files+=sorted(pathlib.Path('commerce/web/test').glob('*.test.mjs'))
    node_files+=[pathlib.Path('packages/420-sdk/test/commerce-sdk.test.mjs')]
    node_files += [pathlib.Path('420-indexer/test')/(x+'.test.ts') for x in ['abi-manifest','protocol-projections','protocol-dto','event-stream','event-canonicality','event-delivery','lifecycle-reducer','api-surface','http-transport','query-layer','protocol-object-service','commerce']]
    for p in node_files:
        assert p.exists(),p
        try:deps=node_dependencies(p)
        except (AssertionError,ValueError,OSError) as exc:
            nodes.append(dict(file=str(p),tests=[],dynamic=[],whole=True))
            replacement.append(dict(kind='node',file=str(p),assertion='complete scoped test file',reason='unresolved dependency closure: '+str(exc)))
            continue
        data=p.read_text()
        titles=list(dict.fromkeys(re.findall(r"""\btest\(\s*['"]([^'"\n]+)['"]\s*,""",data)))
        dynamic=list(dict.fromkeys(re.findall(r'\btest\(\s*`([^`$\n]+)\$\{',data)))
        if p.name=='service.test.mjs':
            dynamic=[x for x in dynamic if not x.startswith('checkout rejects canonical ')]
            dynamic.extend(['checkout rejects canonical revision mismatch before any payment or order claim','checkout rejects canonical stock mismatch before any payment or order claim'])
        if p.name=='authority.test.mjs':
            dynamic=[x for x in dynamic if not x.startswith('production authority fails closed on ')]
            dynamic.append('production authority fails closed on code and never falls back to latest')
        if p.name=='wallet.test.mjs':
            dynamic.append('Wallet blocks transaction on code')
        dynamic=list(dict.fromkeys(dynamic))
        missing=[]
        for title in titles:
            result=proof(title,deps,passing)
            if result:retained.append(dict(kind='node',file=str(p),assertion=title,dependencies=deps,evidence=result))
            else:missing.append(title);replacement.append(dict(kind='node',file=str(p),assertion=title,reason='no source-identical verified passing line'))
        if missing or dynamic or not titles:
            nodes.append(dict(file=str(p),tests=missing,dynamic=dynamic,whole=not titles and not dynamic))
            for prefix in dynamic:replacement.append(dict(kind='node',file=str(p),assertion=prefix+'*',reason='parameterized replacement coverage'))
            if not titles and not dynamic:replacement.append(dict(kind='node',file=str(p),assertion='complete scoped test file',reason='dynamic test registration'))
    # HSM-R08's ABI test needs compiled artifacts. Reuse only if the specific
    # consumed interface declaration and exact OrderRegistry import closure agree.
    p=pathlib.Path('contracts/src/market/OrderRegistry420.sol')
    deps=sorted({relative(x) if x.is_absolute() else str(x) for x in sol_closure(p,pathlib.Path('src/market/OrderRegistry420.sol')).values()}|{'contracts/foundry.toml','commerce/test/hsm-r08-abi.test.mjs'})
    abi=None
    def order_abi(text):
        m=re.search(r'^  OrderRegistry420: \[.*?\],$',text,re.M)
        return m.group(0) if m else None
    current=order_abi(pathlib.Path('commerce/src/authority.mjs').read_text())
    for rec in reversed(passing):
        if not same(rec['candidate'],deps):continue
        try:old=order_abi(git('show',rec['candidate']+':commerce/src/authority.mjs'))
        except subprocess.CalledProcessError:continue
        if not current or current!=old:continue
        for member,line in rec['lines']:
            if 'cancel and complete ABI exactly match canonical compiled OrderRegistry' in line:
                abi={k:rec[k] for k in ('milestone','artifact','job','candidate','zip','sha256')}|dict(member=member,line=line)
                break
        if abi:break
    if abi:retained.append(dict(kind='abi',file='commerce/test/hsm-r08-abi.test.mjs',assertion='compiled OrderRegistry cancel/complete ABI',dependencies=deps+['exact OrderRegistry420 ABIS declaration'],evidence=abi))
    else:replacement.append(dict(kind='abi',file='commerce/test/hsm-r08-abi.test.mjs',assertion='compiled OrderRegistry cancel/complete ABI',reason='no exact compatible compiled ABI evidence'))
    replacement.extend([
        dict(kind='browser',file='commerce/web/test/browser.mjs;commerce/web/test/browser-r08.mjs;commerce/web/test/browser-r09.mjs',assertion='COM-T13 authenticated Pages proxy browser integration and responsive accessibility',reason='historical 20-PASS browser output has no applicable retained artifact bytes'),
        dict(kind='security',file='commerce',assertion='COM-T16 pinned Gitleaks source scan: no leaks found',reason='historical secret-scan output has no applicable retained artifact bytes')
    ])
    return dict(candidate=HEAD,retained=retained,replacement=replacement,contracts=contract,node=nodes,abi_replacement=not abi)
def run_contracts(plan):
    for group in plan['contracts']:
        p=pathlib.Path(group['file']);rel=pathlib.Path(group['rel']);files=sol_closure(p,rel)
        with tempfile.TemporaryDirectory(prefix='hsm-r15-sol-') as tmp:
            d=pathlib.Path(tmp);shutil.copy2('contracts/foundry.toml',d/'foundry.toml')
            for r,src in files.items():
                target=d/r;target.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(src,target)
            # Foundry's test matcher sees parameterized fuzz signatures as well as the bare function name.
            pattern='('+'|'.join(map(re.escape,group['tests']))+')'
            profile='hardening' if any(x.startswith(('testFuzz','invariant')) for x in group['tests']) and p.stem.startswith(('HSMR05','MarketHSMR03','RefundManager420Fuzz')) else 'ci'
            cmd=['forge','test','-vv','--match-path',str(rel),'--match-test',pattern]
            result=subprocess.run(cmd,cwd=d,env=dict(os.environ,FOUNDRY_PROFILE=profile),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
            log=clean(result.stdout);(OUT/('sol-'+p.stem+'.log')).write_text(log);print(log,flush=True)
            assert result.returncode==0 and not re.search(r'^\[(?:FAIL|SKIP)[^\]]*\]',log,re.M),str(p)
            for title in group['tests']:assert re.search(r'^\[PASS\]\s+'+re.escape(title)+r'\(',log,re.M),(str(p),title)
    if plan['abi_replacement']:
        p=pathlib.Path('contracts/src/market/OrderRegistry420.sol');files=sol_closure(p,pathlib.Path('src/market/OrderRegistry420.sol'))
        with tempfile.TemporaryDirectory(prefix='hsm-r15-abi-') as tmp:
            d=pathlib.Path(tmp);shutil.copy2('contracts/foundry.toml',d/'foundry.toml')
            for r,src in files.items():
                q=d/r;q.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(src,q)
            subprocess.run(['forge','build'],cwd=d,check=True)
            result=subprocess.run(['node','--test','commerce/test/hsm-r08-abi.test.mjs'],env=dict(os.environ,COMMERCE_ARTIFACT_DIR=str(d/'out')),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
            (OUT/'abi-replacement.log').write_text(result.stdout);print(result.stdout,flush=True);assert result.returncode==0 and 'cancel and complete ABI exactly match' in result.stdout
def run_nodes(plan):
    for group in plan['node']:
        p=pathlib.Path(group['file'])
        actual=pathlib.Path(str(p).replace('420-indexer/test/','420-indexer/dist/test/')).with_suffix('.js') if str(p).startswith('420-indexer/test/') else p
        cmd=['node','--test']
        if not group['whole']:
            patterns=['^'+re.escape(n)+'$' for n in group['tests']]+['^'+re.escape(n) for n in group['dynamic']]
            assert patterns
            cmd+=['--test-name-pattern','(?:'+'|'.join(patterns)+')']
        cmd.append(str(actual))
        result=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        log=clean(result.stdout);(OUT/('node-'+str(p).replace('/','_')+'.log')).write_text(log);print(log,flush=True)
        assert result.returncode==0 and re.search(r'(?:ℹ|#) pass [1-9]\d*\b',log),(str(p),'no executed passing test')
        for title in group['tests']:assert re.search(r'^(?:✔|✓|ok\s+\d+\s+-)\s*'+re.escape(title)+r'(?:\s+\(|$)',log,re.M),(str(p),title)
        for prefix in group['dynamic']:assert re.search(r'^(?:✔|✓|ok\s+\d+\s+-)\s*'+re.escape(prefix),log,re.M),(str(p),prefix)
def main():
    mode=sys.argv[1]
    if mode=='plan':
        archives,passing=records()
        p=plan(passing)
        historical=json.loads(pathlib.Path('docs/commerce/COM-7-LEVEL3-QUALIFICATION-STATUS.json').read_text())
        assert len(historical['threats'])==16 and len(historical['artifacts'])==10
        semantic_targets={
          ('COM-T03','changed payout'):('retained','solidity','contracts/test/MarketPaySettlementAdapter420.t.sol','testPayoutChangesInvalidateQuoteAndNoFundsMove'),
          ('COM-T04','canonical revision mismatch'):('replacement','node','commerce/test/service.test.mjs','checkout rejects canonical revision mismatch before any payment or order claim'),
          ('COM-T04','canonical stock mismatch'):('replacement','node','commerce/test/service.test.mjs','checkout rejects canonical stock mismatch before any payment or order claim'),
          ('COM-T07','testFundedRefundPaysBuyerOnce'):('replacement','solidity','contracts/test/RefundManager420Funded.t.sol','testFundedRefundPaysBuyerOnceAndPreservesCanonicalTotals'),
          ('COM-T12','production authority fails closed on code'):('replacement','node','commerce/test/authority.test.mjs','production authority fails closed on code and never falls back to latest'),
          ('COM-T13','browser integration: 20 PASS'):('replacement','browser','commerce/web/test/browser.mjs;commerce/web/test/browser-r08.mjs;commerce/web/test/browser-r09.mjs','COM-T13 authenticated Pages proxy browser integration and responsive accessibility'),
          ('COM-T15','testWrongResolverFailsClosed'):('replacement','solidity','contracts/test/ArbitrationGenesis420.t.sol','testWrongResolverFailsClosed'),
          ('COM-T16','no leaks found'):('replacement','security','commerce','COM-T16 pinned Gitleaks source scan: no leaks found'),
          ('COM-T16','Wallet blocks transaction on code'):('replacement','node','commerce/web/test/wallet.test.mjs','Wallet blocks transaction on code')
        }
        mapping=[]
        for threat in historical['threats']:
            for observed in threat['observed']:
                needle=observed['needle'];key=(threat['id'],needle)
                if key in semantic_targets:
                    mode,kind,file,assertion=semantic_targets[key]
                    matches=[{k:r[k] for k in ('kind','file','assertion','evidence')} for r in p['retained'] if r['kind']==kind and r['file']==file and r['assertion']==assertion]
                    scheduled=[r for r in p['replacement'] if r['kind']==kind and r['file']==file and (r['assertion']==assertion or r['assertion'].startswith(assertion))]
                    disposition='RETAINED_SOURCE_MATCH' if mode=='retained' and matches else 'REPLACEMENT_SCHEDULED' if mode=='replacement' and scheduled else 'REQUIRES_SEMANTIC_RECONCILIATION'
                else:
                    matches=[{k:r[k] for k in ('kind','file','assertion','evidence')} for r in p['retained'] if needle in r['assertion'] or needle in r['evidence']['line']]
                    scheduled=[r for r in p['replacement'] if needle in r['assertion']]
                    disposition='RETAINED_SOURCE_MATCH' if matches else 'REPLACEMENT_SCHEDULED' if scheduled else 'REQUIRES_SEMANTIC_RECONCILIATION'
                mapping.append(dict(threat=threat['id'],historical_assertion=needle,retained=matches,replacement=scheduled,disposition=disposition))
        assert len(mapping)==48
        unresolved=[x for x in mapping if x['disposition']=='REQUIRES_SEMANTIC_RECONCILIATION']
        assert not unresolved,unresolved
        write('historical-assertions.json',dict(historical_candidate=historical['candidate_sha'],historical_artifact_ids=[x['id'] for x in historical['artifacts']],historical_only=True,assertions=mapping))
        write('archives.json',archives);write('qualification-plan.json',p)
        if 'GITHUB_OUTPUT' in os.environ:
            with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('foundry='+str(bool(p['contracts'] or p['abi_replacement'])).lower()+'\n')
        print(f'R15 verified {len(archives)} milestone archives; {len(p["retained"])} retained assertions, {len(p["replacement"])} replacement assertions/groups, {len(p["contracts"])} contract files selected, {len(p["node"])} Node files selected',flush=True)
    else:
        p=json.loads((OUT/'qualification-plan.json').read_text());assert p['candidate']==HEAD
        if mode=='contracts':run_contracts(p)
        elif mode=='nodes':run_nodes(p)
        else:raise AssertionError(mode)
if __name__=='__main__':main()
