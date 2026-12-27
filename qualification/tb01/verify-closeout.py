"""TB-01 one-off exact qualified-source and retained evidence gate; no runtime test suppression outside the verified closeout."""
import os, pathlib, json, subprocess, hashlib, zipfile, io
Q='581819aa19d335d4255f57d4afc48a431c5f2c6a'
ORIGINAL='34965d3b184cc9141a09523bec82f36c2ea67b1d'
ARCHIVED='0fb335b9d5cf50bc345f354f7f0a0a763983510c'
ANCHOR='03a12d5305bfba5a514754e5da065fe52e0cf9d0'
ROOT='qualification/tb01/'
MERGE_BASE='1929a7b4e8f2cd72e05a521a7122f46fb129f708'
PASSED='92bd64a8e7637943345482e20c508b56dde29266'
RECONCILED=set([".github/workflows/bg-backgammon-qualification.yml",".github/workflows/hz-r02-resource-scope.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml"])
def git(*args): return subprocess.check_output(['git',*args])
def read(ref,path): return git('show',ref+':'+path)
def changes(a,b): return {os.fsdecode(x) for x in git('diff','--no-renames','--name-only','-z',a,b).split(b'\0') if x}
def sha(b): return hashlib.sha256(b).hexdigest()
def blob(ref,p): return git('rev-parse',ref+':'+p).decode().strip()
def check_archive(ref,run,source,digest,count):
    folder=ROOT+'run-'+str(run)+'/'
    raw=read(ref,folder+'original.zip')
    assert sha(raw)==digest,(run,'ZIP digest')
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        sums=z.read('SHA256SUMS')
        assert sums==read(ref,folder+'SHA256SUMS')
        assert z.read('SOURCE')==read(ref,folder+'SOURCE')
        assert z.read('SOURCE').decode().strip()==source
        paths=set()
        for line in sums.decode().splitlines():
            h,n=line.split(maxsplit=1); n=n.removeprefix('./')
            assert n not in paths and sha(z.read(n))==h,(run,n)
            paths.add(n)
        assert len(paths)==count
        assert paths=={n for n in z.namelist() if not n.endswith('/')}-{'SHA256SUMS'}
        return {n:z.read(n) for n in paths}
def verify(base,head,event):
    assert git('rev-parse','HEAD').decode().strip()==head
    assert event in ('pull_request','push')
    actual_base=git('merge-base',base,head).decode().strip() if event=='pull_request' else base
    assert actual_base==MERGE_BASE,('integration base changed',actual_base)
    git('merge-base','--is-ancestor',ANCHOR,actual_base)
    m=json.loads(read(head,ROOT+'exact-scope.json'))
    assert m['qualifiedSource']==Q and m['archiveCommit']==ARCHIVED and m['integrationBase']==ANCHOR
    pre=m['preScopeCommit']
    git('merge-base','--is-ancestor',pre,head)
    sourcepaths=changes(ORIGINAL,Q)
    webpaths={p for p in sourcepaths if p.startswith('bong-goggles/web/')}
    assert len(webpaths)==9
    assert all(read(head,p)==read(Q,p) for p in webpaths),'qualified implementation changed'
    concurrent=changes(Q,head)
    assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/branding/') for p in concurrent if p.startswith('bong-goggles/web/')),'unexpected web change since qualification'
    actual=changes(actual_base,head)
    expected=set(m['paths'])
    assert actual==expected,('scope delta',sorted(actual^expected))
    assert m['mainReconciliation']=={'base':MERGE_BASE,'passedHead':PASSED,'schedulerPaths':sorted(RECONCILED)}
    git('merge-base','--is-ancestor',PASSED,head)
    advanced=changes(ANCHOR,MERGE_BASE)
    assert advanced & expected == RECONCILED,'unexpected concurrent overlap'
    assert changes(PASSED,head)==advanced|{ROOT+'exact-scope.json',ROOT+'verify-closeout.py'},'unexpected merge reconciliation changes'
    assert all(read(head,p)==read(MERGE_BASE,p) for p in advanced-RECONCILED),'concurrent main work changed'
    passed=json.loads(read(PASSED,ROOT+'exact-scope.json'))
    assert expected==set(passed['paths'])|RECONCILED
    assert all(read(head,p)==read(PASSED,p) for p in set(passed['paths'])-RECONCILED-{ROOT+'exact-scope.json',ROOT+'verify-closeout.py'}),'previously qualified PR content changed'
    assert all(m['schedulerBlobs'][p]==h for p,h in passed['schedulerBlobs'].items() if p not in RECONCILED|{ROOT+'verify-closeout.py'}),'unrelated scheduler changed'
    assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/branding/') for p in changes(ANCHOR,actual_base) if p.startswith('bong-goggles/web/')),'new concurrent web code'
    prescope=changes(ANCHOR,pre)
    pins=m['schedulerBlobs']
    # The only post-qualified document changes are exact repository-link repairs.
    # Preserve the previous successfully scoped candidate and all substantive text.
    import posixpath
    repair_base='5727f7b6a44e61b3af3d7ae07b2dc84b47cb36f6'
    corrections=m['documentationLinkCorrections']
    assert corrections['base']==repair_base
    git('merge-base','--is-ancestor',repair_base,head)
    repairs=corrections['documents']
    assert len(repairs)==25
    assert changes(repair_base,PASSED)==set(repairs)|{ROOT+'verify-closeout.py',ROOT+'exact-scope.json'}
    prior=json.loads(read(repair_base,ROOT+'exact-scope.json'))
    assert set(prior['paths'])==prescope|set(passed['schedulerBlobs'])|{ROOT+'exact-scope.json'}
    assert expected==prescope|set(pins)|{ROOT+'exact-scope.json'}|set(repairs)
    assert all(read(head,p)==read(pre,p) for p in prescope-set(pins)-set(repairs)),'closeout or evidence changed'
    assert all(read(repair_base,p)==read(pre,p) for p in prescope-set(pins)),'prior acceptance changed'
    prefix='https://github.com/abvhiael/420-integrated-v0.1/blob/'+repair_base+'/'
    count=0
    for p,links in repairs.items():
        assert p.startswith('docs/') and p.endswith('.md')
        raw=read(repair_base,p).decode()
        for link in links:
            target=posixpath.normpath(posixpath.join(posixpath.dirname(p),link))
            assert not target.startswith(('docs/','../','/')) and link.startswith('../')
            git('cat-file','-e',repair_base+':'+target)
            anchor=']('+link+')'
            n=raw.count(anchor)
            assert n>0,(p,link)
            count+=n
            raw=raw.replace(anchor,']('+prefix+target+')')
        assert raw.encode()==read(head,p),('non-link documentation modification',p)
    assert count==49
    print('TB-01: 49 exact documentation link corrections; all original targets verified')
    print('TB-01: concurrent main changes preserved; three scheduler conflicts and existing dispatcher reconciled')
    assert all(blob(head,p)==h for p,h in pins.items()),'scheduler source changed'
    assert all(p.startswith('.github/workflows/') or p==ROOT+'verify-closeout.py' for p in pins)
    assert m['qualifiedSourcePaths']==sorted(webpaths)
    for p in expected:
        assert p.startswith(('bong-goggles/web/','docs/','qualification/tb01/','.github/workflows/')),p
    archived_paths={p for p in changes(ORIGINAL,ARCHIVED) if p.startswith(ROOT)}
    assert all(read(head,p)==read(ARCHIVED,p) for p in archived_paths),'archive changed'
    a=check_archive(head,52170740898,'fa4912e7c832a613e5a53f84f67985af7c66dfcf','ceec98d2b8bbadba9f3b9293a1961c355cf34baf96c50eca1ba0e804a35fca21',3)
    b=check_archive(head,52171892123,'4b846d1f7bc2b0cb5ac90aa4fcb8d8a8d6c25df3','2fbf661d7a377eda4c184ec27e6ae460fa354bb4067c0639234520d837da2f2f',9)
    c=check_archive(head,52173495514,Q,'e05f6d5d34561020643c55dd0550a4ccfac25c761df2c7daf02ba244002cac1d',16)
    assert b'# pass 2' in a['artwork-tests.log'] and b'# fail 0' in a['artwork-tests.log']
    assert b'Catalogue games use their own approved catalogue artwork' in a['catalogue-regression.log']
    assert b'# pass 1' in b['tarabish-launch.log'] and b'# fail 0' in b['tarabish-launch.log']
    assert b'BG-19.13 static build gates passed: 2221 files' in c['publication.log']
    r=json.loads(c['runtime-asset-manifest.json'])
    h={n.removeprefix('./'):v for v,n in (l.split(maxsplit=1) for l in c['ARTWORK-SHA256SUMS'].decode().splitlines())}
    assert len(r['sourceAssets'])==94 and len(r['publishedAssets'])==90 and len(h)==91
    assert all(h[x['path']]==x['sha256'] for x in r['publishedAssets'])
    assert h['asset-manifest.json']==sha(c['runtime-asset-manifest.json'])
    print('TB-01 exact source, 28 archive member hashes, 91 manifest entries, canonical roadmap and '+str(len(pins))+' scheduler pins PASS')
if __name__=='__main__':
    verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])
    with open(os.environ['GITHUB_OUTPUT'],'a') as f: f.write('isolated=true\n')
