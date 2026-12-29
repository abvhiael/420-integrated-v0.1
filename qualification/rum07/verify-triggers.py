"""Check actual prospective PR/main-push trigger inventory before opening PR."""
import json,re,subprocess,yaml
import runpy
globals().update({k:v for k,v in runpy.run_path('qualification/rum07/verify-closeout.py').items() if not k.startswith('__')})
def match(p,v):
 p=re.escape(p.lstrip('!')).replace(r'\*\*/','(?:.*/)?').replace(r'\*\*','.*').replace(r'\*','[^/]*').replace(r'\?','[^/]')
 return re.fullmatch(p,v) is not None
def selected(patterns,v):
 state=False
 for p in patterns:
  if match(p,v):state=not p.startswith('!')
 return state
def active(c,event,paths):
 c=c or {}
 if not isinstance(c,dict):return True
 if 'types' in c and event.startswith('pull_request') and not {'opened','synchronize','reopened'}.intersection(c['types']):return False
 if 'branches' in c and not selected(c['branches'],'main'):return False
 if 'branches-ignore' in c and selected(c['branches-ignore'],'main'):return False
 if event=='push' and 'tags' in c and 'branches' not in c:return False
 if 'paths' in c and not any(selected(c['paths'],p) for p in paths):return False
 if 'paths-ignore' in c and all(selected(c['paths-ignore'],p) for p in paths):return False
 return True
head=os.environ['HEAD'];base=os.environ['BASE']
paths=changes(git('merge-base',base,head).decode().strip(),head)
report=[];unexpected=[]
for p in git('ls-tree','-r','--name-only',head,'.github/workflows').decode().splitlines():
 if not p.endswith(('.yml','.yaml')):continue
 d=yaml.load(read(head,p),Loader=yaml.BaseLoader)
 if not isinstance(d,dict):continue
 events=d.get('on',{})
 if isinstance(events,str):events={events:{}}
 if isinstance(events,list):events={x:{} for x in events}
 if not isinstance(events,dict):continue
 fired=[e for e in ('pull_request','pull_request_target','push') if e in events and active(events[e],e,paths)]
 if not fired:continue
 if p in ('.github/workflows/docs-qualify.yml','.github/workflows/docs-pages.yml'):
  report.append([p,fired,'documentation']);continue
 jobs=d.get('jobs',{})
 gate=jobs.get('rum07-scope',{})
 predicate="((github.event_name == 'pull_request' && github.head_ref == 'implementation/rum-07-backend') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'RUM-07: merge qualified backend')))"
 if gate.get('uses')!='./.github/workflows/rum07-closeout-scope.yml' or gate.get('if')!='${{ '+predicate+' }}' or any(not j.get('if','').startswith('${{ !'+predicate) for k,j in jobs.items() if k!='rum07-scope'):
  unexpected.append(p)
 else:
  old=yaml.load(read(ANCHOR,p),Loader=yaml.BaseLoader)
  assert set(jobs)-{'rum07-scope'}==set(old['jobs']),p
  for k,j in jobs.items():
   if k=='rum07-scope':continue
   original=old['jobs'][k]
   prior=original.get('if')
   if prior is not None:
    prior=prior.strip()
    if prior.startswith('${{') and prior.endswith('}}'):prior=prior[3:-2].strip()
    expected='${{ !'+predicate+' && ('+prior+') }}'
   else:expected='${{ !'+predicate+' }}'
   assert j['if']==expected,(p,k,'condition changed outside RUM-07')
   assert {x:y for x,y in j.items() if x!='if'}=={x:y for x,y in original.items() if x!='if'},(p,k)
  report.append([p,fired,'exact RUM-07 receipt gate'])
print(json.dumps(report,indent=2))
assert not unexpected,('unexpected trigger families',unexpected)
