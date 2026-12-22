import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
import {createHash} from 'node:crypto';
import {newSeededFixture,discard,resolveUnclaimed,drawLive} from '../core/mahjong-wall.js';
import {handFromFixtureWall,applyHandCommand,expireClaimWindow} from '../core/mahjong-hand.js';
import {matchFromFixtureWalls} from '../core/mahjong-match.js';
import {canonicalEngineJSON,legalHandActions,legalMatchActions} from '../core/mahjong-parity.js';
const root=new URL('../../../qualification/',import.meta.url);
const read=p=>JSON.parse(gunzipSync(readFileSync(new URL(p,root))));
const digest=x=>createHash('sha256').update(canonicalEngineJSON(x)).digest('hex');
const report={wall:[],hand:[],match:[]};
const kinds=new Set(),phases=new Set();
let commands=0,rejections=0;
function record(s,match=false){
 const h=match?s.hand:s,choices=[];
 phases.add(h.phase);
 for(let seat=0;seat<4;seat++){
  const list=match?legalMatchActions(s,seat):legalHandActions(h,seat);
  assert.equal(new Set(list.map(canonicalEngineJSON)).size,list.length);
  for(const c of list){
   kinds.add(c.type);commands++;
   // Every advertised command is executable against the actual reducer.
   assert.doesNotThrow(()=>applyHandCommand(h,c));
  }
  choices.push(list);
 }
 return {state:digest(s),actions:digest(choices),count:choices.reduce((n,a)=>n+a.length,0)};
}
function checkCommand(s,c,match=false){
 const a=match?legalMatchActions(s,c.seat):legalHandActions(s,c.seat);
 const normalize=c=>{const n={...c};if(n.type==='claim')delete n.rev;if(n.ids)n.ids=n.ids.slice().sort();return canonicalEngineJSON(n);};
 return a.some(x=>normalize(x)===normalize(c));
}
test('canonical JSON is ordered and rejects noncanonical scalar values',()=>{
 assert.equal(canonicalEngineJSON({z:[null,true,-3,0],a:'x <&>'}),'{"a":"x <&>","z":[null,true,-3,0]}');
 for(const x of [NaN,Infinity,1.5,2**53,'é',undefined,{x:undefined},[,,]])assert.throws(()=>canonicalEngineJSON(x));
});
test('canonical wall states: five full retained deterministic traversals',()=>{
 const traces=read('mj3-2/go-traces.json.gz');
 assert.equal(traces.length,5);
 for(const [i,seed] of [0,1,2,42,4294967295].entries()){
  let s=newSeededFixture(seed);const out=[];
  for(let j=0;j<traces[i].length;j++){
   assert.equal(canonicalEngineJSON(s),canonicalEngineJSON(traces[i][j]));out.push(digest(s));
   if(j+1<traces[i].length)s=s.phase==='discard'?discard(s,s.turn,s.players[s.turn].hand[0]):s.phase==='claims'?resolveUnclaimed(s):drawLive(s,s.turn);
  }
  assert.equal(s.phase,'terminal');report.wall.push({seed,states:out});
 }
 assert.equal(report.wall.reduce((n,x)=>n+x.states.length,0),1260);
});
for(const [name,file,count] of [['hand','hand-traces.json.gz',16],['special','special-hand-traces.json.gz',4],['cannabis','cannabis-traces.json.gz',6],['goddess','goddess-hand-traces.json.gz',4]])test('legal actions and canonical replay: '+name,()=>{
 const traces=read('mj3-7/'+file);assert.equal(traces.length,count);
 for(const tr of traces){
  let s=handFromFixtureWall(tr.wall,tr.dealer,tr.round,tr.points);
  assert.equal(canonicalEngineJSON(s),canonicalEngineJSON(tr.initial));const out=[record(s)];
  for(const step of tr.steps){
   const f=()=>step.cmd?applyHandCommand(s,step.cmd):expireClaimWindow(s,step.expire);
   if(step.reject){assert.throws(f);rejections++;continue;}
   if(step.cmd)assert.ok(checkCommand(s,step.cmd),tr.name+' missing legal command');
   s=f();assert.equal(canonicalEngineJSON(s),canonicalEngineJSON(step.state));out.push(record(s));
  }
  report.hand.push({name:name+'/'+tr.name,states:out});
 }
});
test('canonical match replay and legal commands through complete match',()=>{
 const traces=read('mj3-8/match-traces.json.gz');assert.equal(traces.length,4);
 for(const tr of traces){
  const m=matchFromFixtureWalls(tr.walls,tr.dealer);let s=m.snapshot();assert.equal(canonicalEngineJSON(s),canonicalEngineJSON(tr.initial));const out=[record(s,true)];
  for(const step of tr.steps){
   const f=()=>step.kind==='apply'?m.apply(step.number,step.command):step.kind==='expire'?m.expire(step.number,step.token):m.next(step.number);
   if(step.reject){assert.throws(f);rejections++;continue;}
   if(step.kind==='apply')assert.ok(checkCommand(s,step.command,true),tr.name+' missing legal command');
   s=f();assert.equal(canonicalEngineJSON(s),canonicalEngineJSON(step.snapshot));out.push(record(s,true));
  }
  report.match.push({name:tr.name,states:out});
 }
});
test('replay inventory and all action kinds',()=>{
 assert.equal(report.hand.length,30);assert.equal(report.hand.reduce((n,x)=>n+x.states.length,0),1148);
 assert.equal(report.match.reduce((n,x)=>n+x.states.length,0),310);
 assert.deepEqual([...kinds].sort(),['added-kong','claim','concealed-kong','discard','draw','mahjong']);
 assert.deepEqual([...phases].sort(),['called-discard','claims','discard','draw','rob-claims','terminal']);
 assert.equal(rejections,48);assert.ok(commands>1000);
});
test.after(()=>{if(process.env.MJ39_JS_TRACE)writeFileSync(process.env.MJ39_JS_TRACE,JSON.stringify(report));});
