#!/usr/bin/env python3
"""Sample process-tree RSS; Linux /proc, no third-party package.
RSS is a conservative sum (shared mappings may be counted more than once).
Reports the command's exit code and peak observed tree/Chromium RSS.
"""
import json, os, subprocess, sys, time
from pathlib import Path
def snapshot():
    out = {}
    for p in Path('/proc').iterdir():
        if not p.name.isdecimal(): continue
        try:
            fields = dict(line.split(':', 1) for line in (p/'status').read_text().splitlines() if ':' in line)
            command = (p/'cmdline').read_bytes().replace(b'\x00', b' ').decode(errors='replace')
            out[int(p.name)] = (int(fields['PPid']), int(fields.get('VmRSS','0 kB').split()[0]), command)
        except (OSError, KeyError, ValueError, IndexError): pass
    return out
def sample(root):
    data = snapshot()
    tree = {root}
    while True:
        more = {pid for pid, (parent, _, _) in data.items() if parent in tree}
        if more <= tree: break
        tree |= more
    rows = [data[p] for p in tree if p in data]
    chromium = [r for r in rows if any(x in r[2].split(' ')[0].lower() for x in ('chrome','chromium','headless_shell'))]
    return sum(r[1] for r in rows), sum(r[1] for r in chromium), len(chromium)
if len(sys.argv)<4 or sys.argv[2]!='--': raise SystemExit('usage: measure.py output.json -- command ...')
dest = Path(sys.argv[1]); start=time.monotonic(); p=subprocess.Popen(sys.argv[3:])
peak=peak_chrome=max_chrome=samples=0
while True:
    total, chrome, count = sample(p.pid)
    peak=max(peak,total); peak_chrome=max(peak_chrome,chrome); max_chrome=max(max_chrome,count); samples+=1
    code=p.poll()
    if code is not None: break
    time.sleep(.025)
dest.parent.mkdir(parents=True,exist_ok=True)
result={'peak_tree_rss_kib':peak,'peak_chromium_rss_kib':peak_chrome,'max_chromium_processes':max_chrome,'samples':samples,'sampling_interval_ms':25,'elapsed_seconds':round(time.monotonic()-start,3),'exit_code':code,'measurement':'sum of sampled process RSS; shared mappings can be counted more than once'}
dest.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
raise SystemExit(code if code>=0 else 128-code)
