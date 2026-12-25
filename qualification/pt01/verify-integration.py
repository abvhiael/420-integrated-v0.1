#!/usr/bin/env python3
"""PT-01 one-time evidence reuse gate: verify exact base, delta and archived bytes."""
import hashlib,json,subprocess,sys
from pathlib import Path
def git(*args):
    return subprocess.check_output(['git',*args])
def tree(ref):
    result={}
    for raw in git('ls-tree','-r','-z',ref).split(b'\0'):
        if raw:
            meta,path=raw.split(b'\t',1)
            mode,typ,sha=meta.decode().split()
            result[path.decode()]=[mode,sha]
    return result
def main():
    if len(sys.argv)!=3: raise SystemExit('usage: verify-integration.py BASE HEAD')
    base,head=(git('rev-parse',x).decode().strip() for x in sys.argv[1:])
    receipt_path='qualification/pt01/INTEGRATION.json'
    data=json.loads(git('show',head+':'+receipt_path))
    assert base==data['base']
    old,new=tree(base),tree(head)
    delta={k for k in old.keys()|new.keys() if old.get(k)!=new.get(k)}
    expected={x['path']:x for x in data['changes']}
    assert delta==set(expected)|{receipt_path},(delta-set(expected),set(expected)-delta)
    for k,x in expected.items():
        assert old.get(k)==x['before'] and new.get(k)==x['after'],k
    qualified=tree(data['qualifiedSource'])
    for k in new:
        if k.startswith('bong-goggles/web/assets/games/potopoly/') or k in data['retainedImplementationPaths']:
            assert new[k]==qualified[k],k
    for run in data['archives']:
        prefix='qualification/pt01/run-'+str(run['id'])+'/'
        checks=git('show',head+':'+prefix+'SHA256SUMS').decode().splitlines()
        assert len(checks)==run['members']
        paths=set()
        for line in checks:
            digest,name=line.split('  ',1); name=name.removeprefix('./')
            assert name not in paths and '..' not in Path(name).parts
            paths.add(name)
            assert hashlib.sha256(git('show',head+':'+prefix+name)).hexdigest()==digest,name
        assert {k[len(prefix):] for k in new if k.startswith(prefix)}==paths|{'SHA256SUMS'}
    print('PASS exact PT-01 integration delta and both archived evidence sets; no implementation requalification')
if __name__=='__main__': main()
