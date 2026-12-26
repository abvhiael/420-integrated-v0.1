import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
const [a,b,out]=process.argv.slice(2);
const js=JSON.parse(readFileSync(a,'utf8')),go=JSON.parse(readFileSync(b,'utf8'));
assert.equal(js.length,go.length,'vector count');
let transitions=0,accepted=0,rejected=0,projections=0,complete=0;
for(let i=0;i<js.length;i++){const x=js[i],y=go[i];assert.equal(x.name,y.name);assert.equal(x.file,y.file);assert.equal(x.steps.length,y.steps.length);for(let j=0;j<x.steps.length;j++){assert.deepEqual(x.steps[j],y.steps[j],x.name+' step '+j);const s=x.steps[j];projections+=s.projections.length;if(j){transitions++;if(s.ok)accepted++;else rejected++}}if(x.name.startsWith('complete-from-zero-')){assert.equal(x.steps.at(-1).projections[0].phase,'match');complete++}}
assert.equal(complete,3);assert.ok(rejected>=10);const summary={vectors:js.length,transitions,accepted,rejected,projections,completeMatches:complete,exact:true,jsSha256:createHash('sha256').update(readFileSync(a)).digest('hex'),goSha256:createHash('sha256').update(readFileSync(b)).digest('hex')};assert.equal(summary.jsSha256,summary.goSha256,'canonical byte parity');writeFileSync(out,JSON.stringify(summary,null,2)+'\n');console.log(JSON.stringify(summary,null,2));
