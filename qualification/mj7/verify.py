import hashlib,json,pathlib,subprocess
root=pathlib.Path('qualification/mj7')
m=json.loads((root/'FINAL-ACCEPTANCE.json').read_text())
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
count=0
for a in m['original_archives']:
    d=root/a['label']
    assert sha(d/'SHA256SUMS')==a['manifest_sha256']
    assert (d/'head.txt').read_text().strip()==a['head']
    names=set()
    for line in (d/'SHA256SUMS').read_text().splitlines():
        h,n=line.split(maxsplit=1);n=n.removeprefix('./')
        assert n not in names and sha(d/n)==h
        names.add(n);count+=1
    assert names=={p.name for p in d.iterdir()}-{'SHA256SUMS'}
assert count==m['internal_checksums']==19
assert '# pass 17' in (root/'frontend-retained/frontend.log').read_text()
assert 'MJ7 COMPILE PREFLIGHT PASS' in (root/'preflight/compile.log').read_text()
assert 'MJ7 COMPLETED HISTORY PASS hands=31' in (root/'postgres/results.log').read_text()
assert 'MJ6 BROWSER PASS scenarios=4' in (root/'mj6-browser-retained/browser.log').read_text()
j=json.loads((root/'mj7-browser/BROWSER.json').read_text())
assert j['status']=='PASS' and len(j['scenarios'])==5 and not j['errors'] and j['externalRequests']==0
print('MJ7 VERIFIED: five original artifact member sets, 19 internal SHA-256 checksums')
