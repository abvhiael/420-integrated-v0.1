"""RUM-07 exact-source scope: all evidence and integration paths must match."""
import hashlib,json,os,subprocess
ROOT='qualification/rum07/'
ANCHOR='58d48c17b028b4a3d138ac76e0dbd8ecab3532b2'
QUALIFIED='c6a3cfde847a673af12ddb956b4a0ef5f90c0518'
def git(*a):return subprocess.check_output(['git',*a])
def read(ref,p):return git('show',ref+':'+p)
def blob(ref,p):return git('rev-parse',ref+':'+p).decode().strip()
def changes(a,b):return {os.fsdecode(x) for x in git('diff','--no-renames','--name-only','-z',a,b).split(b'\0') if x}
def sha(b):return hashlib.sha256(b).hexdigest()
def sums(head,folder):
 manifest=read(head,folder+'SHA256SUMS')
 for line in manifest.decode().splitlines():
  digest,name=line.split(maxsplit=1);name=name.removeprefix('./')
  assert '/' not in name and sha(read(head,folder+name))==digest,name
 return sha(manifest)
def verify(base,head,event):
 assert event in ('pull_request','push')
 assert git('rev-parse','HEAD').decode().strip()==head
 actual=git('merge-base',base,head).decode().strip() if event=='pull_request' else base
 m=json.loads(read(head,ROOT+'FINAL.json'))
 assert m['anchor']==ANCHOR and m['qualifiedSource']==QUALIFIED
 q=QUALIFIED
 git('merge-base','--is-ancestor',q,head)
 expected=set(m['paths'])
 assert expected==changes(actual,head),(sorted(changes(actual,head)^expected),'integration paths')
 assert set(m['blobs'])==expected-{ROOT+'FINAL.json'}
 assert all(blob(head,p)==v for p,v in m['blobs'].items())
 compat='e737e6756d587fb235e92bff660c59809fef0c21'
 compatbase='e9611ef8b35fbed6b2ede3740805096dd387ac6d'
 assert m['compatibilitySource']==compat and m['compatibilityBase']==compatbase
 git('merge-base','--is-ancestor',compatbase,base)
 drift=changes(compatbase,base)
 assert not drift.intersection(expected),'overlapping main drift'
 # Independently qualified dependencies are pinned at their actual Go package
 # directories, not unrelated applications elsewhere in the same top-level tree.
 prefix='github.com/420integrated/420-integrated/'
 def deps(folder):
  return {line.split()[0].removeprefix(prefix) for line in read(head,folder+'GO-DEPENDENCIES').decode().splitlines() if line.startswith(prefix) and not line.split()[0].endswith('.test')}
 original=deps(ROOT+'receipts/')
 compatible=deps(ROOT+'compatibility/')
 assert original==compatible,('Go dependency graph changed',sorted(original^compatible))
 for p in sorted(compatible|{'cmd/bong-goggles-social','docs/games/classics/rummy/v1','go.mod','go.sum','deployments/bong-goggles-rummy'}):
  assert blob(compat,p)==blob(head,p),('qualified integration dependency changed',p)
  if p!='deployments/bong-goggles-rummy':assert blob(compatbase,p)==blob(base,p),('base dependency changed',p)
 for p in ('packages/rummy','services/bong-goggles-account-social','cmd/bong-goggles-social','deployments/bong-goggles-rummy','docs/games/classics/rummy/v1','go.mod','go.sum'):
  assert blob(q,p)==blob(compat,p)==blob(head,p),('qualified Rummy authority changed',p)
 for p in drift:
  assert not p.startswith('.github/workflows/'),('scheduler drift requires preflight',p)
 folder=ROOT+'compatibility/'
 sums(head,folder)
 assert blob(head,folder+'SHA256SUMS')==m['compatibilityManifest']
 assert read(head,folder+'SOURCE').decode().strip()==compat
 assert b'RUM07 AUTHENTICATED TRANSACTIONS AND SETTLEMENT PASS' in read(head,folder+'postgres.log')
 assert b'RUM07 COLD SERVICE PROCESS PASS' in read(head,folder+'postgres.log')
 rec=json.loads(read(head,ROOT+'compatibility-run.json'))
 assert rec['id']==52639484794 and rec['head_sha']==compat and rec['conclusion']=='success'
 for p in ('packages/rummy','services/bong-goggles-account-social','cmd/bong-goggles-social','deployments/bong-goggles-rummy','docs/games/classics/rummy/v1','go.mod','go.sum'):
  assert blob('01d20de15b91f0c64713254c261104fea7068c41',p)==blob(q,p)
 for folder in ('original-52632214113/','corrected-52633461681/','receipts/'):
  sums(head,ROOT+folder)
  assert blob(head,ROOT+folder+'SHA256SUMS')==m['archiveManifests'][folder]
 folder=ROOT+'receipts/'
 assert read(head,folder+'SOURCE').decode().strip()==q
 assert b'PARITY: 33 shared scenarios, 3790 commands, all state/projection/receipt digests matched' in read(head,folder+'go.log')
 assert b'# fail 0' in read(head,folder+'javascript.tap')
 for marker in (b'RUM07 AUTHENTICATED TRANSACTIONS AND SETTLEMENT PASS',b'RUM07 COLD SERVICE PROCESS PASS',b'RUM07 RESTRICTED GRANTS PASS'):
  assert marker in read(head,folder+'postgres.log'),marker
 for marker in (b'PASS: TestBC05RoomSeatLimitsAndTeams',b'PASS: TestRUM07BotProjection'):
  assert marker in read(head,folder+'registration.log')
 assert b'PASS: TestRUM07Activation' in read(head,folder+'activation.log')
 run=json.loads(read(head,ROOT+'run.json'));job=json.loads(read(head,ROOT+'job.json'));artifact=json.loads(read(head,ROOT+'artifact.json'))
 assert run['head_sha']==q and run['id']==52636162505 and run['conclusion']=='success'
 assert job['id']==162886321008 and job['conclusion']=='success'
 assert artifact['id']==18193532672 and artifact['digest']=='sha256:f98614d60a16c501a7bd3881eb957a50a9a185e137c1d2f3e189d79d4790e703'
 print('RUM-07 exact qualified source, immutable receipt hashes and integration scope PASS')
if __name__=='__main__':
 verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])
 if os.environ.get('GITHUB_OUTPUT'):
  with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
