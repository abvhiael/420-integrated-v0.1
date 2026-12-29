"""Retain original RUM-01 CI receipts; independently verify before sealing scope."""
import hashlib,json,os,pathlib,subprocess,zipfile
root=pathlib.Path('qualification/rum01')
anchor='856d80c764eb7d7fe62df517eea7d79d9b6664ef'
repo=os.environ['GITHUB_REPOSITORY']
request=json.loads((root/'archive-request.json').read_text())
q=request['qualifiedSource']; runid=request['runId']; jobid=request['jobId']
def git(*a):return subprocess.check_output(['git',*a],text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
def get(endpoint):return subprocess.check_output(['gh','api','repos/'+repo+'/actions/'+endpoint])
def blob(ref,p):return git('rev-parse',ref+':'+p)
def changed(a,b):return set(git('diff','--no-renames','--name-only',a,b).splitlines())
assert git('rev-parse','HEAD')==os.environ['GITHUB_SHA']
assert git('rev-parse','HEAD^')==request['candidate']
assert changed('HEAD^','HEAD')=={'qualification/rum01/archive-request.json'}
for p in ('bong-goggles/web','packages/tarabish','services/bong-goggles-account-social'):
 assert blob(q,p)==blob('HEAD',p),(p,'qualified source drift')
folder=root/('run-'+str(runid)); folder.mkdir(exist_ok=False)
run=get('runs/'+str(runid)); job=get('jobs/'+str(jobid)); log=get('jobs/'+str(jobid)+'/logs')
receipt=json.loads(run); jr=json.loads(job)
assert receipt['head_sha']==q and receipt['status']=='completed' and receipt['conclusion']=='success'
assert jr['run_id']==runid and jr['conclusion']=='success'
art=json.loads(get('runs/'+str(runid)+'/artifacts'))
a=[x for x in art['artifacts'] if x['name']=='rum01-exact-source-qualification' and not x['expired']]
assert len(a)==1
raw=get('artifacts/'+str(a[0]['id'])+'/zip')
for n,b in {'run.json':run,'job.json':job,'job.log':log,'artifact.json':json.dumps(a[0],indent=2).encode()+b'\n','original.zip':raw}.items():(folder/n).write_bytes(b)
with zipfile.ZipFile(folder/'original.zip') as z:
 sums=z.read('SHA256SUMS')
 names=set()
 for line in sums.decode().splitlines():
  digest,name=line.split(maxsplit=1); name=name.removeprefix('./')
  assert '/' not in name and name not in names and sha(z.read(name))==digest,name
  names.add(name)
 assert names==set(z.namelist())-{'SHA256SUMS'}
 assert z.read('SOURCE').decode().strip()==q
 assert z.read('SHARP').decode().strip()=='0.35.6'
 assert b'# fail 0' in z.read('artwork-tests.log') and b'# fail 0' in z.read('catalogue-tests.log')
 assert b'RUM-01 published output verifier rejects mutation' in z.read('artwork-tests.log')
 assert b'BG-19.13 static build gates passed' in z.read('publication.log') and b'RUM-01 publication verified' in z.read('publication.log')
 inventory=json.loads(z.read('rummy-inventory.json'))
 assert len(inventory['source'])==230 and len(inventory['published'])==203
 assert sum(x['pips'] is not None for x in inventory['source'])==36
 assert inventory['publicBuild'] is False
 for n in ['SHA256SUMS','SOURCE','SHARP','NODE','artwork-tests.log','catalogue-tests.log','build.log','publication.log','PR-TRIGGER-INVENTORY.json','rummy-inventory.json']:(folder/n).write_bytes(z.read(n))
 manifest=''.join(sha(p.read_bytes())+'  '+p.name+'\n' for p in sorted(folder.iterdir()) if p.is_file())
 (folder/'CI-SHA256SUMS').write_text(manifest)
 print('Retained original artifact:',a[0]['id'],'ZIP SHA256:',sha(raw),'verified original members:',len(names))
# Validate the scheduler edit against each original job condition.
trigger=json.loads((root/'trigger-inventory.json').read_text())
for p in trigger['guards']+trigger['resourceGuards']:
 original=subprocess.check_output(['git','show',anchor+':'+p],text=True).splitlines()
 candidate=pathlib.Path(p).read_text().splitlines()
 diff=[(x,y) for x,y in zip(original,candidate) if x!=y]
 assert len(original)==len(candidate) and len(diff)==1,(p,'scheduler change not limited to one line')
 x,y=diff[0]
 assert x.lstrip().startswith('if:') and 'implementation/rum-01-artwork' in y,p
 assert x.split('if:',1)[1].strip().removeprefix('${{').removesuffix('}}').strip() in y,p
# Compare all actual prospective PR/main triggers to observed, scoped list.
import re,yaml
def match(p,v):
 p=re.escape(p.lstrip('!')).replace(r'\*\*/','(?:.*/)?').replace(r'\*\*','.*').replace(r'\*','[^/]*').replace(r'\?','[^/]')
 return re.fullmatch(p,v) is not None
def selected(p,v):
 state=False
 for f in p:
  if match(f,v):state=not f.startswith('!')
 return state
changed_paths=changed(anchor,'HEAD')
changed_paths.update(str(p) for p in folder.iterdir())
changed_paths.update(['qualification/rum01/FINAL.json','docs/BONG-GOGGLES-ROADMAP.md','docs/BONG-GOGGLES-CLASSICS-ROADMAP.md'])
def active(c,event):
 c=c or {}
 if not isinstance(c,dict):return True
 if 'types' in c and event.startswith('pull_request') and not {'opened','synchronize','reopened'}.intersection(c['types']):return False
 if 'branches' in c and not selected(c['branches'],'main'):return False
 if 'branches-ignore' in c and selected(c['branches-ignore'],'main'):return False
 if event=='push' and 'tags' in c and 'branches' not in c:return False
 if 'paths' in c and not any(selected(c['paths'],p) for p in changed_paths):return False
 if 'paths-ignore' in c and all(selected(c['paths-ignore'],p) for p in changed_paths):return False
 return True
allowed=set(trigger['guards']+trigger['resourceGuards']+trigger['retainedDocumentationChecks'])
actual=[]
for p in sorted(pathlib.Path('.github/workflows').glob('*.y*ml')):
 d=yaml.load(p.read_text(),Loader=yaml.BaseLoader)
 if not isinstance(d,dict):continue
 events=d.get('on',{})
 if isinstance(events,str):events={events:{}}
 elif isinstance(events,list):events={x:{} for x in events}
 if not isinstance(events,dict):continue
 ev=[e for e in ('pull_request','pull_request_target','push') if e in events and active(events[e],e)]
 if ev:actual.append({'path':str(p),'events':ev})
unknown={x['path'] for x in actual}-allowed
(root/'FINAL-TRIGGER-INVENTORY.json').write_text(json.dumps({'actual':actual,'unexpected':sorted(unknown)},indent=2)+'\n')
# Archive receipts even if a new unexpected trigger is found; do not authorize PR.
assert not unknown,('unexpected prospective CI triggers',sorted(unknown))
doc=pathlib.Path('docs/games/classics/RUM-01-ARTWORK.md')
text=doc.read_text().replace('# RUM-01 — Artwork inventory and publication (OPEN)','# RUM-01 — Artwork inventory and publication (QUALIFIED; closure effective on merge)')
text+='\n## Final repository qualification\n\nExact source '+q+' qualified using locked Sharp 0.35.6. [Successful qualification](https://github.com/'+repo+'/actions/runs/'+str(runid)+'). Retained earlier three passing artwork subtests, successful corrective mutation check and affected catalogue regression, full frontend build and static publication verification. All 230 source and 203 internal runtime assets reconciled; the rights restriction remains in force. Original CI receipts and independently checked checksums are archived in the RUM-01 qualification directory. RUM-02 may commence only after this integration merges.\n'
doc.write_text(text)
entry='\n\n**RUM-01 — artwork inventory and publication: QUALIFIED; closure effective on merge.** [Acceptance register](games/classics/RUM-01-ARTWORK.md); [successful qualification #'+str(runid)+'](https://github.com/'+repo+'/actions/runs/'+str(runid)+'). 230 source PNGs, 203 internal runtime assets, all 36 numerical pip counts, 25 avatars, six card backs and four felt designs reconciled. Locked toolchain, affected catalogue and complete static frontend publication passed. Public production remains planned and logo-only pending artwork rights disposition. Next: RUM-02 after merge.\n'
for p in ['docs/BONG-GOGGLES-ROADMAP.md','docs/BONG-GOGGLES-CLASSICS-ROADMAP.md']:
 f=pathlib.Path(p); f.write_text(f.read_text().rstrip()+entry)
subprocess.check_call(['git','add','-f','qualification/rum01'])
subprocess.check_call(['git','add',str(doc),'docs/BONG-GOGGLES-ROADMAP.md','docs/BONG-GOGGLES-CLASSICS-ROADMAP.md'])
tree=git('write-tree')
paths=changed(anchor,tree)|{'qualification/rum01/FINAL.json'}
final={'anchor':anchor,'qualifiedSource':q,'runId':runid,'jobId':jobid,'archivePath':str(folder),'archiveManifestSHA256':sha((folder/'CI-SHA256SUMS').read_bytes()),'paths':sorted(paths),'blobs':{p:blob(tree,p) for p in sorted(paths-{'qualification/rum01/FINAL.json'})}}
(root/'FINAL.json').write_text(json.dumps(final,indent=2)+'\n')
subprocess.check_call(['git','add','-f','qualification/rum01/FINAL.json'])
print('Final exact-source path count',len(paths))
