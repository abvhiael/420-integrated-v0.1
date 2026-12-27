// Aggregate exact retained CA-04 and outstanding CA-08 corpora without rerunning AI decisions.
import assert from 'node:assert/strict';
import {createReadStream} from 'node:fs';
import {readFile,readdir,writeFile} from 'node:fs/promises';
import {createGunzip} from 'node:zlib';
import {createInterface} from 'node:readline';
import {join,resolve} from 'node:path';
const archive=resolve(process.argv[2]),out=resolve(process.argv[3]),retainedRoot=resolve(process.argv[4]??'qualification/ca04');
const original=join(retainedRoot,'run-51986655289'),corrective=join(retainedRoot,'corrective-51988135566','ca04-corrective-recovery');
const seeds=new Set(),retained={2:0,3:0,4:0},added={2:0,3:0,4:0},coverage={},byProfile={2:{},3:{},4:{}},commands={retained:0,added:0};
const replay=JSON.parse(await readFile(join(corrective,'REPLAY.json'),'utf8'));
assert.equal(replay.unchangedTerminalHashes,2999);assert.equal(replay.uniqueSeeds,3000);
const prior=JSON.parse(await readFile(join(retainedRoot,'INTEGRATION.json'),'utf8'));
assert.deepEqual(prior.qualification.completed,{'2':1000,'3':1000,'4':1000});assert.equal(prior.qualification.illegalActions,0);assert.equal(prior.qualification.privateViolations,0);assert.equal(prior.qualification.deadlocks,0);
let skipped=0;
async function consume(file,kind,players,start,end,summary=null){
 let n=0,localCommands=0,localCoverage={};const lines=createInterface({input:createReadStream(file).pipe(createGunzip()),crlfDelay:Infinity});
 for await(const line of lines){
  const row=JSON.parse(line);assert.equal(row.players,players);assert.ok(row.index>=start&&row.index<end);assert.equal(row.seed,(0xca040000+players*10000+row.index)>>>0);
  if(row.error){assert.equal(kind,'retained');assert.equal(row.seed,3389300608);skipped++;continue}
  assert.equal(row.terminal.phase,'match');assert.ok(row.terminal.winners.length>0);assert.ok(/^[a-f0-9]{64}$/.test(row.terminal.hash));assert.equal(row.terminal.version,row.commands.length);assert.ok(!seeds.has(row.seed),'duplicate seed');seeds.add(row.seed);
  n++;localCommands+=row.commands.length;(kind==='retained'?retained:added)[players]++;
  if(kind==='added'){assert.ok(row.coverage);for(const [k,v] of Object.entries(row.coverage)){assert.ok(Number.isSafeInteger(v)&&v>=0,k);coverage[k]=(coverage[k]??0)+v;byProfile[players][k]=(byProfile[players][k]??0)+v;localCoverage[k]=(localCoverage[k]??0)+v}}
 }
 commands[kind]+=localCommands;
 if(summary){assert.equal(n,summary.completed);assert.equal(localCommands,summary.commands);assert.deepEqual(localCoverage,summary.coverage);for(const key of ['illegalActions','privateViolations','deadlocks','failures'])assert.equal(summary[key],0);assert.equal(summary.completed,500);}
}
for(const p of [2,3,4])for(let sh=0;sh<10;sh++)await consume(join(original,'ca04-sim-'+p+'-'+sh,'matches.jsonl.gz'),'retained',p,sh*100,(sh+1)*100);
assert.equal(skipped,1);await consume(join(corrective,'matches.jsonl.gz'),'retained',4,832,833);assert.deepEqual(retained,{2:1000,3:1000,4:1000});
for(const p of [2,3,4])for(let sh=0;sh<(p===4?6:4);sh++){
 const dir=join(archive,'endurance-'+p+'-'+sh),s=JSON.parse(await readFile(join(dir,'SUMMARY.json'),'utf8'));
 assert.equal(s.players,p);assert.equal(s.shard,sh);await consume(join(dir,'matches.jsonl.gz'),'added',p,1000+sh*500,1500+sh*500,s);
}
assert.deepEqual(added,{2:2000,3:2000,4:3000});assert.equal(seeds.size,10000);assert.equal(coverage.terminalScoring,7000);
const required=['opening15','opening50','opening90','opening120','naturalCanasta','mixedCanasta','redBonus','redPenalty','ordinaryOut','concealedOut','stockExhaustion','threePlayerCapturePartnership','terminalScoring','pileUnopened','pileFrozenWild','pileBlockedBlack','pileUnfrozen','captureFrozenPair','captureUnfrozenPair','captureNaturalWild','captureExisting'];
const unobserved=required.filter(k=>!coverage[k]);
// The original CA-04 replay and parity results remain evidence for rare conditions
// in canonical fixtures. Never treat a zero simulation counter as observed.
const vectorDir=resolve('packages/canasta/testdata'),vectors={};
for(const file of (await readdir(vectorDir)).filter(x=>x.endsWith('-vectors.json')).sort()){
 const rows=JSON.parse(await readFile(join(vectorDir,file),'utf8'));vectors[file]=rows.map(x=>({name:x.name,expect:x.steps?.map(s=>s.expect)??[]}));
}
const report={retained,added,total:{2:3000,3:3000,4:4000},uniqueSeeds:seeds.size,commands,coverage,byProfile,requiredUnobserved:unobserved,retainedParity:prior.qualification.parity,retainedReplay:replay,canonicalVectorCoverage:vectors,interpretation:'Counters describe only new actual transitions and observed pile conditions. Rare/rejection conditions are separately evidenced by unchanged CA-04 canonical vectors and parity; no retained AI decisions rerun.'};
await writeFile(out,JSON.stringify(report,null,2)+'\n');console.log('CA08 ENDURANCE COMPLETE',JSON.stringify({retained,added,uniqueSeeds:seeds.size,commands,coverage,requiredUnobserved:unobserved}));
