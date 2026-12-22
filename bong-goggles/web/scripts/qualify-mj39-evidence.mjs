// Verify retained, independently qualified evidence without restarting old suites.
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';
import assert from 'node:assert/strict';
const m=JSON.parse(readFileSync('qualification/mj3-9/FIXTURE-MANIFEST.json'));
const hash=(algorithm,b)=>createHash(algorithm).update(b).digest('hex');
for(const group of ['dependencies','archives','fixtures','reports'])for(const [p,sha] of Object.entries(m[group])){
 const b=readFileSync(p);assert.equal(hash('sha1',Buffer.concat([Buffer.from('blob '+b.length+'\0'),b])),sha,p);
}
let checked=0;const retained=[];
for(const n of [2,7,8]){
 const dir='qualification/mj3-'+n,rec=JSON.parse(readFileSync(dir+'/FINAL-ACCEPTANCE.json'));assert.equal(rec.status,'CLOSED');
 const sums=readFileSync(dir+'/SHA256SUMS','utf8').trim().split('\n');
 for(const line of sums){const a=/^([0-9a-f]{64})  \.\/([A-Za-z0-9._-]+)$/.exec(line);assert.ok(a,line);assert.equal(hash('sha256',readFileSync(resolve(dir,a[2]))),a[1],dir+'/'+a[2]);checked++;}
 retained.push({milestone:'MJ-3.'+n,candidate:rec.candidate,archive:rec.archive,checksums:sums.length,status:rec.status});
}
const read=p=>JSON.parse(readFileSync('qualification/'+p));
const w=read('mj3-2/PARITY.json'),c=read('mj3-7/CONVENTIONAL-PARITY.json'),s=read('mj3-7/SPECIAL-PARITY.json'),g=read('mj3-7/PARITY.json'),p=read('mj3-8/PAYMENT-PARITY.json');
for(const r of [w,c,s,g,p])assert.equal(r.status,'PASS');
assert.equal(w.identicalStates,1260);assert.equal(c.identicalScoringCases,304);assert.equal(c.oracleComparedCases,294);assert.equal(s.identicalRecognitionCases,101);assert.equal(s.catalogue,18);assert.equal(g.identicalScores,309);assert.equal(p.identicalPayments,176);
const out={status:'PASS',retained,verifiedChecksums:checked,sourcePins:Object.keys(m.dependencies).length,fixturePins:Object.keys(m.fixtures).length,conventional:c,special:s,greenGoddess:g,payment:p,wall:w};
writeFileSync(process.env.MJ39_RETAINED_REPORT||'qualification/mj3-9/RETAINED-PARITY.json',JSON.stringify(out,null,2)+'\n');
