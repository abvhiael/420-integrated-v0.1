import hashlib,json,sys,zipfile
from pathlib import Path
p=Path('qualification/sp2')
m=json.loads((p/'BROWSER-PROVENANCE.json').read_text())
z=p/m['originalZip']['name']
assert z.stat().st_size==m['originalZip']['bytes']
assert hashlib.sha256(z.read_bytes()).hexdigest()==m['originalZip']['sha256']
with zipfile.ZipFile(z) as archive:
    assert archive.testzip() is None
    assert len(archive.namelist())==len(m['members'])
    assert set(archive.namelist())==set(m['members'])
    for name,digest in m['members'].items():
        data=archive.read(name)
        assert hashlib.sha256(data).hexdigest()==digest,name
        target=p/name
        if len(sys.argv)>1 and sys.argv[1]=='extract':
            if target.exists(): assert target.read_bytes()==data,name
            else: target.write_bytes(data)
        assert target.read_bytes()==data,name
    report=json.loads(archive.read('report.json'))
    assert report['commit']==m['browserCommit']
    assert len(report['results'])==8 and all(r['status']=='PASS' for r in report['results'])
    assert {(r['width'],r['height']) for r in report['results'] if 'width' in r}=={(1920,1080),(1440,900),(1280,720),(1024,768),(768,1024),(390,844),(320,640)}
    assert [r['adapter'] for r in report['results'] if 'adapter' in r]==['bid/play/chat/invite/rematch']
print('SP-2 verified original ZIP, 11 members, 9 qualification checksums, seven viewports and command adapter')
