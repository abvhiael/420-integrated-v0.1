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
def records():
    acceptance=json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())
    completed=acceptance['milestones'][:14]
    assert [m['id'] for m in completed]==[f'HSM-R{i:02d}' for i in range(1,15)]
    assert all(m['status']=='CLOSED_ON_VERIFIED_MERGE' for m in completed)
    summaries=[];passing=[]
    for m in completed[1:]:
        mid=m['id'];d=pathlib.Path('qualification')/mid.lower()
        checks={}
        for p in sorted(d.rglob('SHA256SUMS')):checks.update(manifest(p))
        assert checks,mid
        zips={}
        for p in sorted(d.rglob('*.zip')):
            h=sha(p.read_bytes());assert checks.get(str(p))==h,(mid,p)
            with zipfile.ZipFile(p) as z:
                assert z.testzip() is None and len(set(z.namelist()))==len(z.namelist())
            zips.setdefault(h,[]).append(p)
        assert zips,mid
        q=m.get('qualification',{})
        rs=q.get('records',[])
        if mid=='HSM-R12':rs=[dict(q,conclusion='success')]
        if mid=='HSM-R02':
            for p in sorted(d.rglob('original.zip')):
                with zipfile.ZipFile(p) as z:
                    h=sha(p.read_bytes())
                    candidate=(p.parent/'qualified-candidate.txt').read_text().strip()
                    assert checks[str(p.parent/'qualified-candidate.txt')]==sha((p.parent/'qualified-candidate.txt').read_bytes())
                    j=json.loads((p.parent/'job.json').read_text())
                    a=json.loads((p.parent/'artifact.json').read_text())
                    assert a['workflow_run']['head_sha']==candidate and a['digest']=='sha256:'+h
                    rs.append(dict(sha256=h,qualified_sha=candidate,artifact=a['id'],job=j['id'],conclusion=j['conclusion'],name=str(p.parent)))
        for rec in rs:
            digest=rec.get('sha256','').removeprefix('sha256:')
            if not digest:continue
            assert digest in zips,(mid,rec.get('artifact'),digest)
            candidate=rec.get('qualified_sha') or rec.get('qualified_implementation') or rec.get('head_sha')
            assert isinstance(candidate,str) and re.fullmatch(r'[0-9a-f]{40}',candidate),(mid,rec)
            git('cat-file','-e',candidate+'^{commit}')
            p=zips[digest][0]
            status=rec.get('original_conclusion') or rec.get('job_conclusion') or rec.get('conclusion')
            if mid=='HSM-R14':status='success'
            partial=mid=='HSM-R13' and rec.get('name')=='supply-second-corrective'
            if status!='success' and not partial:continue
            with zipfile.ZipFile(p) as z:
                candidate_files=[n for n in z.namelist() if n.endswith('qualified-candidate.txt')]
                if candidate_files:assert all(z.read(n).decode().strip()==candidate for n in candidate_files),(mid,p)
                lines=[]
                for n,line in log_lines(z):
                    if partial and not n.endswith('wallet-security.log'):continue
                    if re.match(r'^\s*(?:✔|✓|\[PASS\]|PASS\s|ok\s+\d+\s+-)',line):
                        lines.append([n,line.strip()])
                passing.append(dict(milestone=mid,artifact=rec.get('artifact'),job=rec.get('job'),candidate=candidate,zip=str(p),sha256=digest,lines=lines,scope='verified passing Wallet substep only' if partial else 'successful archived job'))
        summaries.append(dict(milestone=mid,manifest_count=len(list(d.rglob('SHA256SUMS'))),verified_checksums=len(checks),zip_files=sum(map(len,zips.values())),zip_digests=sorted(zips),accepted_passing_records=sum(x['milestone']==mid for x in passing)))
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
SOL_NAMES=['Market420','MarketHSMR03','MarketPaySettlementAdapter420','PayNativeInvoiceCheckout420','PayMerchantInvoiceBuilder420','InvoiceRegistry420Fuzz','PaymentRouter420','PaymentRouter420Limits','PayAudit3Lifecycle420','PayAudit4SettlementAndAccounting420','PaymentAtomicSettlement420','PayMerchantBusiness420','PayFocusedHardening420','RefundManager420Fuzz','HSMR05RefundRecovery','HSMR06MarketRemedy','ArbitrationProtocolQualification420']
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
        deps=node_dependencies(p)
        data=p.read_text()
        titles=list(dict.fromkeys(re.findall(r"""\btest\(\s*['"]([^'"\n]+)['"]\s*,""",data)))
        dynamic=list(dict.fromkeys(re.findall(r'\btest\(\s*`([^`$\n]+)\$\{',data)))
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
        old=order_abi(git('show',rec['candidate']+':commerce/src/authority.mjs'))
        if not current or current!=old:continue
        for member,line in rec['lines']:
            if 'cancel and complete ABI exactly match canonical compiled OrderRegistry' in line:
                abi={k:rec[k] for k in ('milestone','artifact','job','candidate','zip','sha256')}|dict(member=member,line=line)
                break
        if abi:break
    if abi:retained.append(dict(kind='abi',file='commerce/test/hsm-r08-abi.test.mjs',assertion='compiled OrderRegistry cancel/complete ABI',dependencies=deps+['exact OrderRegistry420 ABIS declaration'],evidence=abi))
    else:replacement.append(dict(kind='abi',file='commerce/test/hsm-r08-abi.test.mjs',assertion='compiled OrderRegistry cancel/complete ABI',reason='no exact compatible compiled ABI evidence'))
    return dict(candidate=HEAD,retained=retained,replacement=replacement,contracts=contract,node=nodes,abi_replacement=not abi)
def run_contracts(plan):
    for group in plan['contracts']:
        p=pathlib.Path(group['file']);rel=pathlib.Path(group['rel']);files=sol_closure(p,rel)
        with tempfile.TemporaryDirectory(prefix='hsm-r15-sol-') as tmp:
            d=pathlib.Path(tmp);shutil.copy2('contracts/foundry.toml',d/'foundry.toml')
            for r,src in files.items():
                target=d/r;target.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(src,target)
            pattern='^('+'|'.join(map(re.escape,group['tests']))+')$'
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
        mapping=[]
        for threat in historical['threats']:
            for observed in threat['observed']:
                needle=observed['needle']
                matches=[{k:r[k] for k in ('kind','file','assertion','evidence')} for r in p['retained'] if needle in r['assertion'] or needle in r['evidence']['line']]
                scheduled=[r for r in p['replacement'] if needle in r['assertion']]
                mapping.append(dict(threat=threat['id'],historical_assertion=needle,retained=matches,replacement=scheduled,disposition='RETAINED_SOURCE_MATCH' if matches else 'REPLACEMENT_SCHEDULED' if scheduled else 'REQUIRES_SEMANTIC_RECONCILIATION'))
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
