#!/usr/bin/env python3
"""Reproducible, independent backend build-context and static preview packages."""
import argparse, gzip, hashlib, io, json, pathlib, re, subprocess, tarfile
def git(*args):
    return subprocess.check_output(['git',*args])
def sha(b):
    return hashlib.sha256(b).hexdigest()
def package(commit, out):
    assert re.fullmatch('[0-9a-f]{40}',commit)
    assert git('rev-parse',commit+'^{commit}').decode().strip()==commit
    paths=git('ls-tree','-r','--name-only','-z',commit,'rideshare','wallet/web/core/keccak.js','wallet/web/package.json').decode().split('\0')
    web=[p for p in paths if re.fullmatch(r'rideshare/web/(?:[a-z0-9-]+\.mjs|index\.html|styles\.css|assets/[a-z0-9-]+\.(?:png|ico))',p)]
    backend=[p for p in paths if p.startswith(('rideshare/src/','rideshare/migrations/')) or p in {
        'rideshare/Dockerfile.r14','rideshare/Dockerfile.r14.dockerignore','rideshare/package.json','rideshare/package-lock.json',
        'rideshare/scripts/r14-entrypoint.mjs','rideshare/scripts/r14-provision.mjs','rideshare/scripts/probe-admitted-runtime.mjs',
        'wallet/web/core/keccak.js','wallet/web/package.json'}]
    assert {'rideshare/web/index.html','rideshare/web/app.mjs','rideshare/web/assets/liftd-official-logo.png'}<=set(web)
    assert {'rideshare/Dockerfile.r14','rideshare/scripts/r14-entrypoint.mjs','rideshare/migrations/022_mobile_signin.sql'}<=set(backend)
    out.mkdir(parents=True,exist_ok=True)
    manifests={}
    for name,selected,prefix in [('backend',backend,''),('web',web,'rideshare/web/')]:
        entries={}
        for path in sorted(selected):
            entries[path.removeprefix(prefix)]=git('show',commit+':'+path)
        if name=='web':
            # Preview-only SPA routing; no backend proxy or secret configuration.
            entries['_redirects']=b'/rider /index.html 200\n/drive /index.html 200\n/driver /index.html 200\n/operator /index.html 200\n'
            entries['_headers']=b'/*\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: no-referrer\n  X-Frame-Options: DENY\n  Cache-Control: no-store\n'
        archive=out/(name+'.tar.gz')
        with archive.open('wb') as raw,gzip.GzipFile(filename='',fileobj=raw,mode='wb',mtime=0) as zipped,tarfile.open(fileobj=zipped,mode='w',format=tarfile.USTAR_FORMAT) as tar:
            for path,data in sorted(entries.items()):
                info=tarfile.TarInfo(path);info.size=len(data);info.mtime=0;info.mode=0o644
                tar.addfile(info,io.BytesIO(data))
        manifests[name]={'archive':archive.name,'sha256':sha(archive.read_bytes()),'files':{p:sha(b) for p,b in sorted(entries.items())}}
    mobile=git('rev-parse',commit+':rideshare/mobile').decode().strip()
    result={'version':1,'releaseSha':commit,'environment':'testnet','commercialOperation':False,'mobile':{'sourceTree':mobile,'distributed':False,'separateR13Qualification':True},'packages':manifests}
    (out/'release.json').write_text(json.dumps(result,sort_keys=True,indent=2)+'\n')
def verify(out):
    manifest=json.loads((out/'release.json').read_text())
    for name,item in manifest['packages'].items():
        path=out/item['archive'];assert sha(path.read_bytes())==item['sha256']
        with tarfile.open(path,'r:gz') as tar:
            members=tar.getmembers()
            assert all(m.isfile() and not pathlib.PurePosixPath(m.name).is_absolute() and '..' not in pathlib.PurePosixPath(m.name).parts for m in members)
            assert len(members)==len(item['files']) and set(m.name for m in members)==set(item['files'])
            for member in members: assert sha(tar.extractfile(member).read())==item['files'][member.name]
    assert manifest['commercialOperation'] is False and manifest['mobile']['distributed'] is False
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('mode',choices=['package','verify']);p.add_argument('commit');p.add_argument('out',type=pathlib.Path);a=p.parse_args()
    if a.mode=='package':package(a.commit,a.out)
    verify(a.out)
    assert json.loads((a.out/'release.json').read_text())['releaseSha']==a.commit
    print('R14_RELEASE_PACKAGES_VERIFIED')
