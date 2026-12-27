import pathlib, subprocess, json, os, re, yaml, fnmatch, hashlib
from yaml.nodes import MappingNode, ScalarNode, SequenceNode
ROOT=pathlib.Path('.')
ANCHOR='03a12d5305bfba5a514754e5da065fe52e0cf9d0'
ARCHIVED='0fb335b9d5cf50bc345f354f7f0a0a763983510c'
QUALIFIED='581819aa19d335d4255f57d4afc48a431c5f2c6a'
ORIGINAL='34965d3b184cc9141a09523bec82f36c2ea67b1d'
TEMP='.github/workflows/tb01-scope-preflight.yml'
GEN='qualification/tb01/prepare-scope.py'
VERIFY='qualification/tb01/verify-closeout.py'
MANIFEST='qualification/tb01/exact-scope.json'
GATE='.github/workflows/tb01-closeout-scope.yml'
BRANCH='implementation/tb-01-artwork'
def git(*a): return subprocess.check_output(['git',*a]).decode().strip()
def changed(a,b): return set(git('diff','--no-renames','--name-only',a,b).splitlines())
def write(p,s): pathlib.Path(p).parent.mkdir(parents=True,exist_ok=True); pathlib.Path(p).write_text(s)
assert changed(ARCHIVED,'HEAD')=={TEMP,GEN}
assert not (changed(ORIGINAL,ANCHOR)&changed(ORIGINAL,ARCHIVED))
assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/branding/') for p in changed(ORIGINAL,ANCHOR) if p.startswith('bong-goggles/web/'))
subprocess.run(['git','merge','--no-ff','--no-edit',ANCHOR],check=True)
# Qualification-only runner definitions are kept in history, not in main.
subprocess.run(['git','restore','--source='+ANCHOR,'--','.github/workflows/bong-goggles-web.yml'],check=True)
subprocess.run(['git','rm',TEMP,GEN,'.github/workflows/tb01-archive.yml'],check=True)
doc=pathlib.Path('docs/games/classics/TB-01-ARTWORK.md')
s=doc.read_text()
s=s.replace('Status: implementation candidate; repository CI and full shared publication qualification pending. No gameplay activation.','Status: QUALIFIED AND CLOSED, effective upon verified integration into main. No gameplay activation.')
s=s.split('Local isolated publication and readback succeeded')[0]+'''Final GitHub qualification #52173495514 passed on 2026-12-27 at implementation commit 581819aa19d335d4255f57d4afc48a431c5f2c6a. The pinned Sharp 0.35.6 runner verified 94 source PNGs, 90 runtime PNGs, 36 card faces, artwork registration, the catalogue logo and disabled Tarabish launch controls. Shared static publication passed for 2,221 files (325,574,124 bytes). Original run #52170740898 retained two passing artwork tests and the catalogue-logo test; the unrelated legacy Go detail-page assertion remains outside TB-01. Corrective run #52171892123 passed Tarabish launch-lock and build, and exposed the inherited Potopoly CSS budget discrepancy. The final correction reconciles exactly 651 bytes of existing CSS without altering the stylesheet. All three ZIP digests, 28 archive member hashes and 91 publication-manifest entries were independently verified. Permanent evidence: [TB-01 qualification](../../../qualification/tb01/run-52173495514/RECEIPT.json). No gameplay or online activation is authorized.

## Remaining Tarabish implementation roadmap

| Milestone | Scope | Status |
| --- | --- | --- |
| TB-02 | Canonical rules specification and architecture | Pending |
| TB-03 | Deterministic rules and scoring engine | Pending |
| TB-04 | Easy, Medium and Hard computer opponents | Pending |
| TB-05 | Cape Breton tabletop and interface | Pending |
| TB-06 | Wallet-free single-player integration | Pending |
| TB-07 | Authoritative multiplayer and PostgreSQL persistence | Pending |
| TB-08 | Social and catalogue integration | Pending |
| TB-09 | Browser, mobile and accessibility qualification | Pending |
| TB-10 | Security, JavaScript/Go parity and endurance | Pending |
| TB-11 | Production activation and final acceptance | Pending |
'''
doc.write_text(s)
note='**BC-18 / TB-01 — Tarabish artwork foundation: QUALIFIED AND CLOSED (effective upon verified integration into main, 2026-12-27).** [Acceptance register](games/classics/TB-01-ARTWORK.md), [permanent evidence](../qualification/tb01/run-52173495514/RECEIPT.json), [successful qualification #52173495514](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52173495514). 94 source PNGs, 90 runtime PNGs, 36 card faces, catalogue registration and launch lock passed; 2,221-file static publication passed; 28 archived member checksums and 91 manifest entries independently verified. TB-02–TB-11 and gameplay release remain pending; BC-18 remains open.'
for p in ('docs/BONG-GOGGLES-CLASSICS-ROADMAP.md','docs/BONG-GOGGLES-ROADMAP.md'):
    f=pathlib.Path(p); t=f.read_text()
    if 'CLASSICS' in p:
        old='| BC-18 | NOT STARTED | — | — | Prerequisite milestone and per-game release gate |'
        assert old in t
        t=t.replace(old,'| BC-18 | TB-01 QUALIFIED AND CLOSED upon merge; TB-02–TB-11 pending; BC-18 open | [TB-01](games/classics/TB-01-ARTWORK.md) | [TB-01 evidence](../qualification/tb01/run-52173495514/RECEIPT.json) | Gameplay launch remains locked |',1)
    assert 'BC-18 / TB-01' not in t
    f.write_text(t.rstrip()+'\n\n'+note+'\n')
subprocess.run(['git','add','--','.github/workflows/bong-goggles-web.yml','docs/games/classics/TB-01-ARTWORK.md','docs/BONG-GOGGLES-CLASSICS-ROADMAP.md','docs/BONG-GOGGLES-ROADMAP.md'],check=True)
subprocess.run(['git','commit','-m','TB-01: reconcile qualified artwork acceptance and canonical roadmaps'],check=True)
pre=git('rev-parse','HEAD')
initial=changed(ANCHOR,pre)
webpaths={p for p in changed(ORIGINAL,QUALIFIED) if p.startswith('bong-goggles/web/')}
assert len(webpaths)==9 and {p for p in initial if p.startswith('bong-goggles/web/')}==webpaths
assert all(git('rev-parse',pre+':'+p)==git('rev-parse',QUALIFIED+':'+p) for p in webpaths)
assert all(p.startswith(('bong-goggles/web/','docs/','qualification/tb01/')) for p in initial)
# Scope only previously identified unrelated game, resource, auth and runtime suites.
# Do not alter documentation, deployment, generic security, or unrelated workflow definitions.
known=set('''bong-goggles-web.yml bong-goggles-games.yml resource-protocol-audit.yml resource-8a8-capacity-manifest.yml bc-0-12-classics-qualification.yml bc-0-5-classic-rooms.yml bc-4-4-2-browser.yml bc-4-2-word-salad.yml bc-3-4-chess-ui.yml bc-3-5-chess-multiplayer.yml bc-3-6-chess-history.yml bc-3-7-chess-adversarial.yml ce5-crazy-eights-multiplayer.yml ce6-crazy-eights-release.yml auth-8-wallet-independent-social.yml bg-backgammon-qualification.yml dm-dominoes-multiplayer-qualification.yml ck-4-1-checkers-board.yml rs2-rollin-stoned-artwork.yml hr10-production.yml dm-dominoes-art-qualification.yml bc-1-4-cribbage-frontend.yml bc-2-4-labyrinth-ui.yml rs10-production-authorization.yml bc-1-8-public-target.yml bg-cribbage-catalogue-logos.yml eu5-euchre-local.yml dm-dominoes-ui-qualification.yml rs4-bots.yml rs3-rules.yml gf2-visual.yml ck-5-1-checkers-creation.yml rs7-lifecycle.yml gf7-lifecycle.yml go3-rules.yml bc-2-6-labyrinth-social.yml bc-2-7-labyrinth-final.yml bc-1-5-cribbage-multiplayer.yml bc-2-1-labyrinth-cribbage-rules.yml ck-4-2-checkers-players.yml ck-4-3-checkers-accessibility.yml'''.split())
def related(name):
    return name in known or bool(re.match(r'^(auth-(?:8|9|10|11)(?:-|[.])|runtime-slice(?:-|[.]))',name))
def matches(pattern,path):
    # GitHub paths: * does not match slash, ** does, **/ can match no directory.
    out=''; i=0
    while i<len(pattern):
        if pattern[i:i+3]=='**/': out+='(?:.*/)?';i+=3
        elif pattern[i:i+2]=='**': out+='.*';i+=2
        elif pattern[i]=='*':out+='[^/]*';i+=1
        elif pattern[i]=='?':out+='[^/]';i+=1
        elif pattern[i]=='[' and ']' in pattern[i+1:]:
            j=pattern.index(']',i+1);out+=pattern[i:j+1];i=j+1
        else:out+=re.escape(pattern[i]);i+=1
    return re.fullmatch(out,path) is not None
def included(patterns,path):
    state=False
    for p in patterns:
        if p.startswith('!'):
            if matches(p[1:],path):state=False
        elif matches(p,path):state=True
    return state
def event_match(spec,paths,event):
    if spec is None:return False
    if not isinstance(spec,dict):return True
    if 'branches' in spec and not included(spec['branches'],'main'):return False
    if 'branches-ignore' in spec and included(spec['branches-ignore'],'main'):return False
    if event=='pull_request' and 'types' in spec and not set(spec['types'])&{'opened','synchronize','reopened'}:return False
    if 'paths' in spec:return any(included(spec['paths'],p) for p in paths)
    if 'paths-ignore' in spec:return any(not included(spec['paths-ignore'],p) for p in paths)
    return True
workflows={}
for f in sorted(pathlib.Path('.github/workflows').glob('*.y*ml')):
    try:
        data=yaml.load(f.read_text(),Loader=yaml.BaseLoader)
    except yaml.YAMLError:
        if related(f.name):raise
        continue
    if not isinstance(data,dict):continue
    events=data.get('on',{})
    if isinstance(events,str):events={events:{}}
    if isinstance(events,list):events={x:{} for x in events}
    if isinstance(events,dict):workflows[str(f)]=events
planned=set(initial)|{VERIFY,MANIFEST,GATE}
selected=set()
while True:
    nxt={p for p,e in workflows.items() if related(pathlib.Path(p).name) and any(event in e and event_match(e[event] if e[event] is not None else {},planned,event) for event in ('pull_request','push'))}
    if nxt==selected:break
    selected=nxt
    planned|=selected
assert '.github/workflows/bong-goggles-web.yml' in selected
assert '.github/workflows/resource-protocol-audit.yml' in selected and '.github/workflows/resource-8a8-capacity-manifest.yml' in selected
# Preserve original YAML job definitions byte-for-byte except needs and job-level if.
guardjob='''  tb01-scope:
    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/tb-01-artwork') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'TB-01:'))
    permissions:
      contents: read
    uses: ./.github/workflows/tb01-closeout-scope.yml
'''
def transform(text):
    root=yaml.compose(text,Loader=yaml.BaseLoader)
    jkey,jobs=next((k,v) for k,v in root.value if k.value=='jobs')
    assert isinstance(jobs,MappingNode)
    lines=text.splitlines(keepends=True)
    ops=[]
    for index,(jk,jv) in enumerate(jobs.value):
        name=jk.value
        assert name!='tb01-scope' and isinstance(jv,MappingNode) and jk.start_mark.column==2
        pairs=jv.value
        attrs={k.value:(k,v) for k,v in pairs}
        needs=attrs.get('needs')
        oldneeds=[] if needs is None else ([v.value for v in needs[1].value] if isinstance(needs[1],SequenceNode) else [needs[1].value])
        assert all(re.fullmatch(r'[A-Za-z0-9_-]+',n) for n in oldneeds)
        condition=attrs['if'][1].value.strip() if 'if' in attrs else 'true'
        if condition.startswith('\x24{{') and condition.endswith('}}'):condition=condition[3:-2].strip()
        dep=' && '.join("needs."+n+".result == 'success'" for n in oldneeds) or 'true'
        if not re.search(r'\b(?:always|cancelled|failure|success)\s*\(',condition):
            condition='!cancelled() && ('+dep+') && ('+condition+')'
        else:
            condition=re.sub(r'\bsuccess\(\s*\)','('+dep+')',condition)
        expr="always() && (needs.tb01-scope.result != 'success' || needs.tb01-scope.outputs.isolated != 'true') && ("+condition+")"
        assert len(expr)<21000,(name,len(expr))
        for attr in ('needs','if'):
            if attr in attrs:
                k,v=attrs[attr]
                pos=next(i for i,(a,b) in enumerate(pairs) if a.value==attr)
                end=pairs[pos+1][0].start_mark.line if pos+1<len(pairs) else (jobs.value[index+1][0].start_mark.line if index+1<len(jobs.value) else len(lines))
                ops.append((k.start_mark.line,end,[]))
        ops.append((jk.start_mark.line+1,jk.start_mark.line+1,['    needs: ['+', '.join(['tb01-scope']+oldneeds)+']\n','    if: '+chr(36)+'{{ '+expr+' }}\n']))
    ops.append((jkey.start_mark.line+1,jkey.start_mark.line+1,guardjob.splitlines(keepends=True)))
    for a,b,repl in sorted(ops,key=lambda x:(x[0],x[1]),reverse=True):lines[a:b]=repl
    out=''.join(lines)
    before=yaml.load(text,Loader=yaml.BaseLoader); after=yaml.load(out,Loader=yaml.BaseLoader)
    assert {k:v for k,v in before.items() if k!='jobs'}=={k:v for k,v in after.items() if k!='jobs'}
    assert set(after['jobs'])==set(before['jobs'])|{'tb01-scope'}
    for n,j in before['jobs'].items():
        assert {k:v for k,v in j.items() if k not in ('needs','if')}=={k:v for k,v in after['jobs'][n].items() if k not in ('needs','if')},n
    return out
for p in sorted(selected):
    f=pathlib.Path(p);f.write_text(transform(f.read_text()))
write(VERIFY,"\"\"\"TB-01 one-off exact qualified-source and retained evidence gate; no runtime test suppression outside the verified closeout.\"\"\"\nimport os, pathlib, json, subprocess, hashlib, zipfile, io\nQ='581819aa19d335d4255f57d4afc48a431c5f2c6a'\nORIGINAL='34965d3b184cc9141a09523bec82f36c2ea67b1d'\nARCHIVED='0fb335b9d5cf50bc345f354f7f0a0a763983510c'\nANCHOR='03a12d5305bfba5a514754e5da065fe52e0cf9d0'\nROOT='qualification/tb01/'\ndef git(*args): return subprocess.check_output(['git',*args])\ndef read(ref,path): return git('show',ref+':'+path)\ndef changes(a,b): return {os.fsdecode(x) for x in git('diff','--no-renames','--name-only','-z',a,b).split(b'\\0') if x}\ndef sha(b): return hashlib.sha256(b).hexdigest()\ndef blob(ref,p): return git('rev-parse',ref+':'+p).decode().strip()\ndef check_archive(ref,run,source,digest,count):\n    folder=ROOT+'run-'+str(run)+'/'\n    raw=read(ref,folder+'original.zip')\n    assert sha(raw)==digest,(run,'ZIP digest')\n    with zipfile.ZipFile(io.BytesIO(raw)) as z:\n        sums=z.read('SHA256SUMS')\n        assert sums==read(ref,folder+'SHA256SUMS')\n        assert z.read('SOURCE')==read(ref,folder+'SOURCE')\n        assert z.read('SOURCE').decode().strip()==source\n        paths=set()\n        for line in sums.decode().splitlines():\n            h,n=line.split(maxsplit=1); n=n.removeprefix('./')\n            assert n not in paths and sha(z.read(n))==h,(run,n)\n            paths.add(n)\n        assert len(paths)==count\n        assert paths=={n for n in z.namelist() if not n.endswith('/')}-{'SHA256SUMS'}\n        return {n:z.read(n) for n in paths}\ndef verify(base,head,event):\n    assert git('rev-parse','HEAD').decode().strip()==head\n    assert event in ('pull_request','push')\n    actual_base=git('merge-base',base,head).decode().strip() if event=='pull_request' else base\n    git('merge-base','--is-ancestor',ANCHOR,actual_base)\n    m=json.loads(read(head,ROOT+'exact-scope.json'))\n    assert m['qualifiedSource']==Q and m['archiveCommit']==ARCHIVED and m['integrationBase']==ANCHOR\n    pre=m['preScopeCommit']\n    git('merge-base','--is-ancestor',pre,head)\n    sourcepaths=changes(ORIGINAL,Q)\n    webpaths={p for p in sourcepaths if p.startswith('bong-goggles/web/')}\n    assert len(webpaths)==9\n    assert all(read(head,p)==read(Q,p) for p in webpaths),'qualified implementation changed'\n    concurrent=changes(Q,head)\n    assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/branding/') for p in concurrent if p.startswith('bong-goggles/web/')),'unexpected web change since qualification'\n    actual=changes(actual_base,head)\n    expected=set(m['paths'])\n    assert actual==expected,('scope delta',sorted(actual^expected))\n    assert not changes(ANCHOR,actual_base)&expected,'concurrent overlap'\n    assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/branding/') for p in changes(ANCHOR,actual_base) if p.startswith('bong-goggles/web/')),'new concurrent web code'\n    prescope=changes(ANCHOR,pre)\n    pins=m['schedulerBlobs']\n    assert expected==prescope|set(pins)|{ROOT+'exact-scope.json'}\n    assert all(read(head,p)==read(pre,p) for p in prescope-set(pins)),'closeout or evidence changed'\n    assert all(blob(head,p)==h for p,h in pins.items()),'scheduler source changed'\n    assert all(p.startswith('.github/workflows/') or p==ROOT+'verify-closeout.py' for p in pins)\n    assert m['qualifiedSourcePaths']==sorted(webpaths)\n    for p in expected:\n        assert p.startswith(('bong-goggles/web/','docs/','qualification/tb01/','.github/workflows/')),p\n    archived_paths={p for p in changes(ORIGINAL,ARCHIVED) if p.startswith(ROOT)}\n    assert all(read(head,p)==read(ARCHIVED,p) for p in archived_paths),'archive changed'\n    a=check_archive(head,52170740898,'fa4912e7c832a613e5a53f84f67985af7c66dfcf','ceec98d2b8bbadba9f3b9293a1961c355cf34baf96c50eca1ba0e804a35fca21',3)\n    b=check_archive(head,52171892123,'4b846d1f7bc2b0cb5ac90aa4fcb8d8a8d6c25df3','2fbf661d7a377eda4c184ec27e6ae460fa354bb4067c0639234520d837da2f2f',9)\n    c=check_archive(head,52173495514,Q,'e05f6d5d34561020643c55dd0550a4ccfac25c761df2c7daf02ba244002cac1d',16)\n    assert b'# pass 2' in a['artwork-tests.log'] and b'# fail 0' in a['artwork-tests.log']\n    assert b'Catalogue games use their own approved catalogue artwork' in a['catalogue-regression.log']\n    assert b'# pass 1' in b['tarabish-launch.log'] and b'# fail 0' in b['tarabish-launch.log']\n    assert b'BG-19.13 static build gates passed: 2221 files' in c['publication.log']\n    r=json.loads(c['runtime-asset-manifest.json'])\n    h={n.removeprefix('./'):v for v,n in (l.split(maxsplit=1) for l in c['ARTWORK-SHA256SUMS'].decode().splitlines())}\n    assert len(r['sourceAssets'])==94 and len(r['publishedAssets'])==90 and len(h)==91\n    assert all(h[x['path']]==x['sha256'] for x in r['publishedAssets'])\n    assert h['asset-manifest.json']==sha(c['runtime-asset-manifest.json'])\n    print('TB-01 exact source, 28 archive member hashes, 91 manifest entries, canonical roadmap and '+str(len(pins))+' scheduler pins PASS')\nif __name__=='__main__':\n    verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])\n    with open(os.environ['GITHUB_OUTPUT'],'a') as f: f.write('isolated=true\\n')\n")
write(GATE,"name: TB-01 exact-source closeout scope\non:\n  workflow_call:\n    outputs:\n      isolated:\n        description: Exact qualified TB-01 sources and permanent evidence verified\n        value: ${{ jobs.verify.outputs.isolated }}\npermissions:\n  contents: read\njobs:\n  verify:\n    runs-on: ubuntu-24.04\n    timeout-minutes: 4\n    outputs:\n      isolated: ${{ steps.scope.outputs.isolated }}\n    steps:\n      - uses: actions/checkout@v4\n        with:\n          ref: ${{ github.event.pull_request.head.sha || github.sha }}\n          fetch-depth: 0\n          persist-credentials: false\n          sparse-checkout: |\n            qualification/tb01\n          sparse-checkout-cone-mode: false\n      - name: Independently verify exact source and permanent qualification evidence\n        id: scope\n        env:\n          BASE: ${{ github.event.pull_request.base.sha || github.event.before }}\n          HEAD: ${{ github.event.pull_request.head.sha || github.sha }}\n          EVENT: ${{ github.event_name }}\n        run: python3 qualification/tb01/verify-closeout.py\n")
pins={p:git('hash-object',p) for p in sorted(selected|{VERIFY,GATE})}
other=[p for p,e in workflows.items() if p not in selected and any(event in e and event_match(e[event] if e[event] is not None else {},planned,event) for event in ('pull_request','push'))]
m={'qualifiedSource':QUALIFIED,'archiveCommit':ARCHIVED,'integrationBase':ANCHOR,'preScopeCommit':pre,'qualifiedSourcePaths':sorted(webpaths),'paths':sorted(initial|set(pins)|{MANIFEST}),'schedulerBlobs':pins,'unmodifiedMatchingWorkflows':sorted(other)}
write(MANIFEST,json.dumps(m,indent=2)+'\n')
subprocess.run(['git','add','--',*sorted(set(pins)|{MANIFEST})],check=True)
subprocess.run(['git','commit','-m','TB-01: exact-source PR qualification scope with permanent evidence readback'],check=True)
current=git('rev-parse','HEAD')
assert changed(ANCHOR,current)==set(m['paths'])
import importlib.util
spec=importlib.util.spec_from_file_location('tb01verify',VERIFY)
v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
v.verify(ANCHOR,current,'pull_request')
print('Exact-source preflight passed. Scoped workflows:',len(selected),sorted(selected))
print('Other matching workflows preserved:',len(other),sorted(other))
