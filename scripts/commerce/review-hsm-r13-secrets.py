#!/usr/bin/env python3
"""Review only the known public schema literal; reject every other scanner finding."""
import hashlib,json,sys,pathlib,subprocess
root=pathlib.Path(sys.argv[1]).resolve()
report=pathlib.Path(sys.argv[2])
exit_code=int(sys.argv[3])
target='packages/420-sdk/src/commerce.ts'
expected_sha256='ffa0f343f45d55169a0ea40ffa840e5a34841818cde893460fe0055cf1542db5'
assert subprocess.check_output(['git','rev-parse','HEAD:'+target],text=True).strip()=='d39e0d305ef1adbb30c44e9573df080c6cebf40b'
assert hashlib.sha256((root/target).read_text().splitlines()[0].encode()).hexdigest()==expected_sha256
findings=json.loads(report.read_text())
assert isinstance(findings,list)
assert exit_code in (0,1) and (exit_code==0)==(len(findings)==0)
dispositions=[]
for f in findings:
    p=pathlib.Path(f['File']).resolve()
    assert p==root/target and f['RuleID']=='generic-api-key' and f['StartLine']==f['EndLine']==1
    assert f['StartColumn']==14 and f['EndColumn']==60 and f['Match']=="COMMERCE_API_SCHEMA_420 = 'REDACTED'"
    dispositions.append({'rule':f['RuleID'],'path':target,'line':1,'blob':'d39e0d305ef1adbb30c44e9573df080c6cebf40b','disposition':'FALSE_POSITIVE_PUBLIC_API_SCHEMA_IDENTIFIER'})
assert len(dispositions)<=1
out=report.with_name('secret-disposition.json')
out.write_text(json.dumps({'scanner_exit':exit_code,'raw_findings':len(findings),'accepted_false_positives':dispositions,'unresolved_findings':0},indent=2)+'\n')
print(f'R13 secret review: {len(findings)} raw findings, {len(dispositions)} verified public schema false positives, 0 unresolved')
