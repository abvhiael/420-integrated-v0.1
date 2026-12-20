import hashlib,json,subprocess,zipfile,pathlib,os,re
root=pathlib.Path('docs/rideshare/qualification/r03')
m=json.loads((root/'MANIFEST.json').read_text())
assert m['qualifiedSha']=='aabda81d433e9f8ab94a5a528e353a3bd9f502f2'
assert m['workflowRun']==50678986505
for a in m['archives']:
    target=root/a['file']
    with target.open('wb') as stream:
        subprocess.run(['gh','api',f"/repos/{os.environ['GITHUB_REPOSITORY']}/actions/artifacts/{a['artifactId']}/zip"],stdout=stream,check=True)
    raw=target.read_bytes()
    assert len(raw)==a['bytes'] and hashlib.sha256(raw).hexdigest()==a['sha256'], 'archive digest'
    assert hashlib.sha1(b'blob '+str(len(raw)).encode()+b'\0'+raw).hexdigest()==a['gitBlob'], 'git blob'
    with zipfile.ZipFile(target) as z:
        assert len(z.namelist())==len(set(z.namelist()))
        assert set(z.namelist())==set(a['checksums'])|{'SHA256SUMS'}
        listed={}
        for line in z.read('SHA256SUMS').decode().splitlines():
            digest,name=line.split(maxsplit=1)
            listed[name]=digest
        assert listed==a['checksums']
        for name,digest in listed.items():
            data=z.read(name)
            assert hashlib.sha256(data).hexdigest()==digest
        assert z.read('commit.txt').decode().strip()==m['qualifiedSha']
        if 'ABI-INVENTORY.json' in listed:
            inv=json.loads(z.read('ABI-INVENTORY.json'))
            closure=json.loads(z.read('source-closure.json'))
            assert len(inv['owners'])==30 and sum(len(o['abi']) for o in inv['owners'])==649
            assert sum(len(x['constants']) for x in inv['identifierLibraries'])==57
            assert len(closure['files'])==91
            # Readable copies of the exact qualified inventories, with independent digest pins in the manifest.
            for name in ['ABI-INVENTORY.json','source-closure.json']:
                (root/name).write_bytes(z.read(name))
    print('VERIFIED',a['file'],a['sha256'])
