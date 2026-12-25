import hashlib,json,sys
from pathlib import Path
from collections import Counter
a,b,out=map(Path,sys.argv[1:4])
counts=Counter(); accepted=rejected=matches=hands=0
digest=hashlib.sha256()
with a.open() as js,b.open() as go:
    from itertools import zip_longest
    for i,(x,y) in enumerate(zip_longest(js,go),1):
        if x is None or y is None: raise SystemExit(f'trace length differs at record {i}')
        u,v=json.loads(x),json.loads(y)
        if u!=v:
            keys=[k for k in set(u)|set(v) if u.get(k)!=v.get(k)]
            raise SystemExit(f'actual JS/Go parity mismatch at record {i}, case {u.get("case")}, keys {keys}')
        digest.update((json.dumps(u,sort_keys=True,separators=(',',':'))+'\n').encode())
        if 'state' in u:
            counts['states']+=1
            counts[u['state']['phase']]+=1
        else:
            counts['cases']+=1;accepted+=u['accepted'];rejected+=u['rejected']
if counts['cases']!=30 or counts['states']!=accepted+counts['cases'] or counts['match-complete']<2 or rejected<=accepted:
    raise SystemExit(f'inadequate parity coverage: {counts}')
result={'schema':'fh02-parity-v1','cases':counts['cases'],'states':counts['states'],'accepted':accepted,'rejected':rejected,'projections':counts['states']*4,'phases':dict(counts),'canonicalTraceSHA256':digest.hexdigest()}
out.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result,indent=2))
