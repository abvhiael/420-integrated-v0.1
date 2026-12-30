"""Exact RUM-08 acceptance: pin the qualified application, evidence and merge paths."""
import hashlib,json,os,subprocess
ROOT='qualification/rum08/'
ANCHOR='7fff9fe2477ad1872af65cfc842b24e10069e35b'
QUALIFIED='a147eaa585be2fe4c925d778b367f6c20af3d6f3'
ARCHIVE='a3f37ff56d8230944b0857f28c83e40348981759'
def git(*a):return subprocess.check_output(['git',*a])
def read(ref,p):return git('show',ref+':'+p)
def blob(ref,p):return git('rev-parse',ref+':'+p).decode().strip()
def changes(a,b):return {os.fsdecode(x) for x in git('diff','--no-renames','--name-only','-z',a,b).split(b'\0') if x}
def sha(b):return hashlib.sha256(b).hexdigest()
def verify(base,head,event):
 assert event in ('pull_request','push')
 assert git('rev-parse','HEAD').decode().strip()==head
 actual=git('merge-base',base,head).decode().strip() if event=='pull_request' else base
 m=json.loads(read(head,ROOT+'FINAL.json'))
 assert m['anchor']==ANCHOR and m['qualifiedSource']==QUALIFIED and m['archive']==ARCHIVE
 git('merge-base','--is-ancestor',QUALIFIED,head)
 git('merge-base','--is-ancestor',ARCHIVE,head)
 git('merge-base','--is-ancestor',ANCHOR,base)
 expected=set(m['paths'])
 assert expected==changes(actual,head),(sorted(changes(actual,head)^expected),'integration paths')
 assert set(m['blobs'])==expected-{ROOT+'FINAL.json'}
 assert all(blob(head,p)==v for p,v in m['blobs'].items())
 drift=changes(ANCHOR,base)
 assert not drift.intersection(expected),'overlapping main drift'
 assert not any(p.startswith('.github/workflows/') for p in drift),'scheduler drift requires preflight'
 folder=ROOT+'receipts/'
 manifest=read(head,folder+'SHA256SUMS')
 assert blob(head,folder+'SHA256SUMS')==blob(ARCHIVE,folder+'SHA256SUMS')==m['receiptManifest']
 for line in manifest.decode().splitlines():
  digest,name=line.split(maxsplit=1);name=name.removeprefix('./')
  assert '/' not in name and sha(read(head,folder+name))==digest,name
  assert blob(head,folder+name)==blob(ARCHIVE,folder+name)
 assert read(head,folder+'SOURCE').decode().strip()==QUALIFIED
 prefix='github.com/420integrated/420-integrated/'
 deps={line.split()[0].removeprefix(prefix) for line in read(head,folder+'GO-DEPENDENCIES').decode().splitlines() if line.startswith(prefix) and not line.split()[0].endswith('.test')}
 paths=deps|{'packages/rummy','services/bong-goggles-account-social','cmd/bong-goggles-social','deployments/bong-goggles-rummy','docs/games/classics/rummy/v1','bong-goggles/web/assets/games/rummy','bong-goggles/web/core/rummy-art.js','bong-goggles/web/core/rummy-art.json','bong-goggles/web/scripts/rummy-art-publish.mjs','bong-goggles/web/package.json','bong-goggles/web/package-lock.json','go.mod','go.sum'}
 for p in sorted(paths):
  assert blob(QUALIFIED,p)==blob(head,p),('qualified dependency changed',p)
  assert blob(ANCHOR,p)==blob(base,p),('base dependency changed',p)
 assert b'# fail 0' in read(head,folder+'model.tap')
 assert b'RUM-06 actual browser local persistence qualification PASS' in read(head,folder+'local-browser.log')
 for marker in (b'RUM08 AUTHENTICATED BROWSER RESPONSIVE AND RECOVERY PASS',b'RUM08 REMATCH CONSENT AND IDEMPOTENCY PASS',b'RUM07 RESTRICTED GRANTS PASS'):
  assert marker in read(head,folder+'postgres.log'),marker
 browser=json.loads(read(head,folder+'online-browser.json'))
 assert all(browser[k] is True for k in ('privateIsolation','identicalRetry','deadlineContinuity','abandonment','chat'))
 assert browser['avatars']==25 and browser['backs']==6 and browser['felt']==4
 assert len(browser['receipts'])==3 and not any(r['overflow'] for r in browser['receipts'])
 run=json.loads(read(head,ROOT+'run.json'));job=json.loads(read(head,ROOT+'job.json'));artifact=json.loads(read(head,ROOT+'artifact.json'))
 assert run['head_sha']==QUALIFIED and run['id']==52645421168 and run['conclusion']=='success'
 assert job['id']==162917339283 and job['conclusion']=='success'
 assert artifact['id']==18197540826 and artifact['digest']=='sha256:c0c50862dc6be0cb2b8f2fdf8d4f8dceacaf5fa4334e196e45699f740cd550d8'
 print('RUM-08 exact qualified source, immutable receipt hashes and integration scope PASS')
if __name__=='__main__':
 verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])
 if os.environ.get('GITHUB_OUTPUT'):
  with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
