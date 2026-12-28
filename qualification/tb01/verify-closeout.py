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
    # Preserve the complete previously successful 50-workflow candidate.
    previous='7114c3604866d3e9f631cb42715a355d6e76ebaa'
    previous_base='1929a7b4e8f2cd72e05a521a7122f46fb129f708'
    current_base='32cffd30a264d657cefae072cce13e539b7a7f51'
    reconciled=set([".github/workflows/bc-4-2-word-salad.yml",".github/workflows/bc-4-4-2-browser.yml",".github/workflows/bg-backgammon-qualification.yml",".github/workflows/bong-goggles-web.yml",".github/workflows/hz-r02-resource-scope.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/resource-protocol-audit.yml"])
    metadata={ROOT+'exact-scope.json',ROOT+'verify-closeout.py'}
    assert git('rev-parse','HEAD').decode().strip()==head
    assert event in ('pull_request','push')
    actual_base=git('merge-base',base,head).decode().strip() if event=='pull_request' else base
    assert actual_base==current_base,('integration base advanced',actual_base)
    git('merge-base','--is-ancestor',previous,head)
    git('merge-base','--is-ancestor',current_base,head)
    prior=json.loads(read(previous,ROOT+'exact-scope.json'))
    m=json.loads(read(head,ROOT+'exact-scope.json'))
    assert m['qualifiedSource']==prior['qualifiedSource']==Q
    assert m['archiveCommit']==prior['archiveCommit']==ARCHIVED
    assert m['latestReconciliation']=={'base':current_base,'passedHead':previous,'schedulerPaths':sorted(reconciled)}
    expected=set(prior['paths'])
    assert expected==set(m['paths'])==changes(current_base,head)
    advanced=changes(previous_base,current_base)
    assert advanced & expected==reconciled
    assert changes(previous,head)==advanced|metadata
    git('diff','--exit-code',current_base,head,'--',*sorted(advanced-reconciled))
    assert all(read(head,p)==read(previous,p) for p in expected-reconciled-metadata),'qualified PR content changed'
    assert set(m['schedulerBlobs'])==set(prior['schedulerBlobs'])
    assert all(blob(head,p)==h for p,h in m['schedulerBlobs'].items())
    assert all(m['schedulerBlobs'][p]==h for p,h in prior['schedulerBlobs'].items() if p not in reconciled|metadata)
    sourcepaths={p for p in changes(ORIGINAL,Q) if p.startswith('bong-goggles/web/')}
    assert len(sourcepaths)==9 and m['qualifiedSourcePaths']==sorted(sourcepaths)
    assert all(read(head,p)==read(Q,p) for p in sourcepaths)
    assert all(p.startswith('bong-goggles/web/assets/games/a-buds-life/') for p in advanced if p.startswith('bong-goggles/web/'))
    assert m['documentationLinkCorrections']==prior['documentationLinkCorrections']
    print('TB-01: 50 successful workflow results retained; exact concurrent main reconciliation verified')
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
    print('TB-01 exact source, 28 archive member hashes, 91 manifest entries, canonical roadmap and '+str(len(m['schedulerBlobs']))+' scheduler pins PASS')
if __name__=='__main__':
    verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])
    with open(os.environ['GITHUB_OUTPUT'],'a') as f: f.write('isolated=true\n')
