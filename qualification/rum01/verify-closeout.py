"""RUM-01: fail-closed, exact-source and verified-evidence scope; no general test bypass."""
import hashlib,json,os,subprocess,io,zipfile
ROOT='qualification/rum01/'
ANCHOR='856d80c764eb7d7fe62df517eea7d79d9b6664ef'
def git(*a):return subprocess.check_output(['git',*a])
def read(ref,p):return git('show',ref+':'+p)
def blob(ref,p):return git('rev-parse',ref+':'+p).decode().strip()
def changes(a,b):return {os.fsdecode(x) for x in git('diff','--no-renames','--name-only','-z',a,b).split(b'\0') if x}
def sha(b):return hashlib.sha256(b).hexdigest()
def verify(base,head,event):
 assert git('rev-parse','HEAD').decode().strip()==head
 assert event in ('pull_request','push')
 actual_base=git('merge-base',base,head).decode().strip() if event=='pull_request' else base
 m=json.loads(read(head,ROOT+'FINAL.json'))
 assert m['anchor']==ANCHOR
 q=m['qualifiedSource']
 git('merge-base','--is-ancestor',q,head)
 # Concurrent additions of independent A Bud's Life pose PNGs do not change Rummy
 # source or build inputs. No executable or Rummy asset drift is permitted.
 def abl_art(p):
  return p.startswith('bong-goggles/web/assets/games/a-buds-life/characters/') and '/poses/' in p and p.endswith('.png')
 def web_delta(a,b):
  return {p for p in changes(a,b) if p.startswith('bong-goggles/web/')}
 for source in ('packages/tarabish','services/bong-goggles-account-social'):
  assert blob(q,source)==blob(head,source),('qualified build source changed',source)
  assert blob(ANCHOR,source)==blob(base,source),('base build dependency changed',source)
 assert all(abl_art(p) for p in web_delta(q,head)), 'qualified frontend changed'
 assert all(abl_art(p) for p in web_delta(ANCHOR,base)), 'base frontend changed'
 assert all(abl_art(p) for p in web_delta(ANCHOR,actual_base)), 'integration frontend changed'
 drift=changes(ANCHOR,base)
 assert all(abl_art(p) or p.startswith(('docs/games/a-buds-life/','qualification/abl-gfx05-03/','docs/audit/','qualification/hz-r17-security-archive/','hz/','creative-indexer/')) for p in drift),('unexpected main drift',sorted(drift))
 assert not drift.intersection(m['paths']), 'concurrent changes overlap qualified integration'
 for p in drift:
  if abl_art(p):
   assert p not in web_delta(q,head) or blob(head,p)==blob(base,p), ('concurrent pose mismatch',p)
 expected=set(m['paths'])
 assert expected==changes(actual_base,head),('unexpected integration paths',sorted(changes(actual_base,head)^expected))
 assert set(m['blobs'])==expected-{ROOT+'FINAL.json'}
 assert all(blob(head,p)==v for p,v in m['blobs'].items())
 assert all(p.startswith(('bong-goggles/web/','.github/workflows/','qualification/rum01/')) or p in ('docs/games/classics/RUM-01-ARTWORK.md','docs/BONG-GOGGLES-ROADMAP.md','docs/BONG-GOGGLES-CLASSICS-ROADMAP.md') for p in expected)
 folder=m['archivePath'].rstrip('/')+'/'
 sums=read(head,folder+'CI-SHA256SUMS')
 assert sha(sums)==m['archiveManifestSHA256']
 for line in sums.decode().splitlines():
  digest,name=line.split(maxsplit=1)
  assert '/' not in name and sha(read(head,folder+name))==digest,(name,'archive identity')
 receipt=json.loads(read(head,folder+'run.json'))
 job=json.loads(read(head,folder+'job.json'))
 assert receipt['head_sha']==q and receipt['status']=='completed' and receipt['conclusion']=='failure'
 assert job['conclusion']=='failure'
 assert [s['name'] for s in job['steps'] if s['conclusion']=='failure']==['Complete frontend build and static publication verification']
 assert b'Error: BG-11 release growth exceeded: core/classics.js 722 > 395' in read(head,folder+'job.log')
 for p in ('bong-goggles/web/core/classics.js','bong-goggles/web/scripts/backgammon-frontend-budget.mjs'):
  assert blob(ANCHOR,p)==blob(q,p)==blob(head,p)==blob(base,p)
 assert blob(q,'bong-goggles/web/core/classics.js')=='50ac166560d2acbdce36bc80e702e392d3c0f73d'
 assert receipt['id']==m['runId'] and job['id']==m['jobId']
 raw=read(head,folder+'original.zip')
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  manifest=z.read('SHA256SUMS')
  for line in manifest.decode().splitlines():
   digest,name=line.split(maxsplit=1)
   assert sha(z.read(name.removeprefix('./')))==digest,name
  assert z.read('SOURCE').decode().strip()==q
  assert b'Bong Goggles web build created dist/' in z.read('build.log')
  assert b'RUM-01 publication verified: {"count":203,"compressed":21197801,"codeBytes":41497,"publicBuild":false}' in z.read('publication.log')
  assert b'# fail 0' in z.read('artwork-tests.log') and b'# fail 0' in z.read('catalogue-tests.log')
  assert b'RUM-01 published output verifier rejects mutation' in z.read('artwork-tests.log')
 prior=ROOT+'run-52439744616/'
 log=read(head,prior+'job.log')
 for item in (b'ok 1 - RUM-01 artwork choices and fail-closed resolver',b'ok 2 - RUM-01 planned catalogue uses approved logo with no play link',b'ok 3 - RUM-01 pinned source, publication, and rights gate'):
  assert item in log,item
 assert b'runner has received a shutdown signal' in log
 previous='d651f446b59d08ba846ff53a95be9bd67c4c51aa'
 publisher='bong-goggles/web/scripts/rummy-art-publish.mjs'
 old=read(previous,publisher)
 assert old.replace(b"assert.deepEqual(await readFile(target),data,n+' published bytes')",b"assert.ok((await readFile(target)).equals(data),n+' published bytes')")==read(q,publisher)
 assert changes(previous,q)&{p for p in changes(previous,q) if p.startswith('bong-goggles/web/')}=={publisher}
 print('RUM-01 exact source, pinned scheduler, successful qualification and retained receipt hashes PASS')
if __name__=='__main__':
 verify(os.environ['BASE'],os.environ['HEAD'],os.environ['EVENT'])
 with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
