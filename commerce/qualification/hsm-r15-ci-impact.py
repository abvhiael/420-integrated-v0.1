#!/usr/bin/env python3
"""Conservative push/PR/main and downstream inventory; no test dispatch."""
import json,pathlib,re,subprocess,yaml,sys
base='0b3803a73eb67e8cc1eadffe29426e7c311f2585'
changed=set(subprocess.check_output(['git','diff','--name-only',base,'HEAD'],text=True).splitlines())|set(sys.argv[1:])
def match(pattern,value):
    return re.fullmatch(re.escape(pattern.lstrip('!')).replace(r'\*\*/','(?:.*/)?').replace(r'\*\*','.*').replace(r'\*','[^/]*').replace(r'\?','[^/]'),value) is not None
def select(patterns,value):
    result=False
    for pattern in patterns:
        if match(pattern,value):result=not pattern.startswith('!')
    return result
def active(config,event,branch):
    config=config or {}
    if not isinstance(config,dict):return True
    if event.startswith('pull_request') and 'types' in config and not {'opened','synchronize','reopened'}.intersection(config['types']):return False
    if 'branches' in config and not select(config['branches'],branch):return False
    if 'branches-ignore' in config and select(config['branches-ignore'],branch):return False
    if event=='push' and 'tags' in config and 'branches' not in config:return False
    if 'paths' in config and not any(select(config['paths'],p) for p in changed):return False
    if 'paths-ignore' in config and all(select(config['paths-ignore'],p) for p in changed):return False
    return True
records=[]
for path in sorted(pathlib.Path('.github/workflows').glob('*.y*ml')):
    doc=yaml.safe_load(path.read_text())
    if not isinstance(doc,dict):continue
    events=doc.get('on',doc.get(True,{}))
    if isinstance(events,str):events={events:{}}
    if isinstance(events,list):events={e:{} for e in events}
    if not isinstance(events,dict):continue
    enabled=[label for label,event,branch in [('implementation-push','push','implementation/hsm-r15-unified-qualification'),('pr','pull_request','main'),('pr-target','pull_request_target','main'),('main-push','push','main')] if event in events and active(events[event],event,branch)]
    if enabled or 'workflow_run' in events:
        records.append({'path':str(path),'name':doc.get('name',path.name),'events':enabled,'workflow_run':events.get('workflow_run'),'jobs':list(doc.get('jobs',{}))})
print(json.dumps({'base':base,'changed':sorted(changed),'matching':records,'limitations':'Conservative static matching; job conditions, reusable jobs, external checks and branch protection assessed before PR creation.'},indent=2))
