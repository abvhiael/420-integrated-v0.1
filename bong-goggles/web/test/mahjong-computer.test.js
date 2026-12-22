import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
import {performance} from 'node:perf_hooks';
import {RULESET_BLOB,seededWall,tile,FACES} from '../core/mahjong-wall.js';
import {matchFromFixtureWalls} from '../core/mahjong-match.js';
import {validateHandState} from '../core/mahjong-hand.js';
import {legalMatchActions,canonicalEngineJSON} from '../core/mahjong-parity.js';
import {computerObservation} from '../core/mahjong-computer-view.js';
import {chooseComputerAction,fallbackAction,handDistance,remainingFaces,winningDraws,DIFFICULTIES} from '../core/mahjong-computer.js';
import {createComputerMahjong,computerSaveKey} from '../core/mahjong-computer-session.js';
import {createComputerWorker} from '../core/mahjong-computer-runtime.js';
const read=n=>JSON.parse(gunzipSync(readFileSync(new URL('../../../qualification/'+n,import.meta.url))));
const report={status:'PASS',simulations:[],wins:{traditional:0,greenGoddess:0},privacy:0,workerRecovery:0};
const same=(a,b)=>canonicalEngineJSON(a)===canonicalEngineJSON(b);
const active=s=>{const h=s.hand;if(!h.window)return h.turn;for(let k=1;k<4;k++){const i=(h.window.from+k)%4;if(h.window.responses[i]===null)return i;}throw Error('no claimant');};
const initial=(seed,dealer=0)=>matchFromFixtureWalls([seededWall(seed)],dealer);
const take=(m,seat,d,seed)=>{const s=m.snapshot(),o=computerObservation(s,seat),c=chooseComputerAction(o,d,seed);assert.ok(o.actions.some(a=>same(a.command,c)));const n=m.apply(s.handNumber,c);assert.ok(validateHandState(n.hand));assert.equal(n.points.reduce((a,b)=>a+b,0),100000);return n;};
test('seat projection excludes concealed rival identities and wall order, including indistinguishable hidden permutations',()=>{
 for(let i=1;i<=12;i++){const s=initial(i).snapshot();if(s.phase!=='playing')continue;const seat=active(s),o=computerObservation(s,seat),h=s.hand;assert.deepEqual(o.hand,h.players[seat].hand);
  const other=(seat+1)%4,a=h.players[other].hand[0],b=h.wall[h.head];if(!a||!b||tile(b).bonus)continue;
  const next=structuredClone(s),x=next.hand;[x.wall[x.wall.indexOf(a)],x.wall[x.head]]=[b,a];x.players[other].hand[0]=b;assert.ok(validateHandState(x));
  assert.deepEqual(computerObservation(next,seat),o);for(const p of o.players){assert.ok(!Object.hasOwn(p,'hand'));assert.ok(!Object.hasOwn(p,'pending'));}assert.ok(!Object.hasOwn(o,'wall'));assert.ok(!Object.hasOwn(o,'lastDraw'));
  for(const d of DIFFICULTIES)assert.deepEqual(chooseComputerAction(o,d,81),chooseComputerAction(computerObservation(next,seat),d,81));report.privacy++;
 }assert.ok(report.privacy>=5);
});
test('standard, seven-pairs and thirteen-orphans distances, visible availability, minimum-faan scoring waits',()=>{
 const c=fs=>FACES.slice(0,34).map(f=>fs.filter(x=>x===f).length);
 assert.equal(handDistance(c(['wan-1','wan-2','wan-3','wan-4','wan-5','wan-6','bamboo-1','bamboo-2','bamboo-3','dragon-red','dragon-red','dragon-red','wind-east','wind-east'])),-1);
 assert.equal(handDistance(c(['wan-1','wan-4','bamboo-2','bamboo-5','circle-3','circle-6','wind-east'].flatMap(f=>[f,f]))),-1);
 assert.equal(handDistance(c(['wan-1','wan-9','bamboo-1','bamboo-9','circle-1','circle-9','wind-east','wind-south','wind-west','wind-north','dragon-red','dragon-green','dragon-white'])),0);
 const fs=['wan-1','wan-2','wan-3','bamboo-1','bamboo-2','bamboo-3','circle-1','circle-2','circle-3','circle-4','circle-5','circle-6','wind-east'];
 const hand=fs.map(f=>f+'#1'),o={seat:0,seatWind:'east',roundWind:'east',hand,melds:[],bonuses:[],players:[],discards:[{face:'wind-east',claimed:false,seat:1}],claim:null};
 assert.equal(remainingFaces(o)[27],2);assert.ok(winningDraws(o).some(x=>x.face==='wind-east'&&x.faan>=3));const open={...o,hand:hand.slice(3),melds:[{kind:'chow',ids:hand.slice(0,3)}],bonuses:['flower-orchid#1']};assert.deepEqual(winningDraws(open),[],'sub-minimum shape cannot be a scoring draw');
});
test('all three difficulties select actual legal conventional, special and Green Goddess wins',()=>{
 for(const [file,group] of [['mj3-7/special-hand-traces.json.gz','traditional'],['mj3-7/goddess-hand-traces.json.gz','greenGoddess'],['mj3-8/match-traces.json.gz','traditional']])for(const tr of read(file)){
  let before=tr.initial;
  for(const st of tr.steps){const c=st.cmd??st.command;if(c&&!st.reject&&Number.isInteger(c.seat)){const h=before?.hand??before;if(h&&h.phase!=='terminal'){const s={phase:'playing',hand:h},o=computerObservation(s,c.seat),win=o.actions.find(a=>a.kind==='mahjong');if(win){for(const d of DIFFICULTIES)assert.deepEqual(chooseComputerAction(o,d,6),win.command);report.wins[group]++;}}}before=st.state??st.snapshot??before;}
 }assert.ok(report.wins.traditional>0);assert.ok(report.wins.greenGoddess>=4);
});
test('seeded decisions are legal, repeatable and distinct by difficulty',()=>{
 let different=0;for(let seed=100;seed<124;seed++){const s=initial(seed).snapshot();if(s.phase!=='playing')continue;const o=computerObservation(s,active(s));const choices=DIFFICULTIES.map(d=>{const c=chooseComputerAction(o,d,seed);assert.deepEqual(c,chooseComputerAction(o,d,seed));assert.ok(o.actions.some(a=>same(a.command,c)));return canonicalEngineJSON(c);});if(new Set(choices).size>1)different++;}assert.ok(different>0);
});
test('one human seat, computer command validation, stale response rejection and mode-specific recovery',()=>{
 const data=new Map(),storage={getItem:k=>data.get(k)??null,setItem:(k,v)=>data.set(k,v)};
 const initialJournal={schema:1,ruleset:RULESET_BLOB,dealer:1,walls:[seededWall(819)],ops:[]};
 const s=createComputerMahjong('hard',{storage,initialJournal});assert.ok(s.request());assert.equal(s.view().computerTurn,true);assert.deepEqual(s.view().legalActions,[]);assert.deepEqual(s.view().hand.map(t=>t.id),s.snapshot().hand.players[0].hand);
 const req=s.request();assert.throws(()=>s.apply({}));assert.ok(s.applyComputer(req,{type:'discard',seat:0,id:'forged'}));assert.equal(s.applyComputer(req,fallbackAction(req.observation)),false);
 const restored=createComputerMahjong('hard',{storage});assert.deepEqual(restored.snapshot(),s.snapshot());assert.equal(data.has(computerSaveKey('hard')),true);assert.equal(data.has(computerSaveKey('easy')),false);
});
test('worker success, crash, malformed reply, timeout, constructor failure and cancellation',async()=>{
 const o=computerObservation(initial(33).snapshot(),0),command=fallbackAction(o);
 for(const mode of ['success','error','invalid','timeout','constructor','cancel']){
  let stopped=0;const runtime=createComputerWorker({timeout:15,makeWorker:()=>{if(mode==='constructor')throw Error('unavailable');return {terminate(){stopped++;},postMessage(msg){if(mode==='success')queueMicrotask(()=>this.onmessage({data:{id:msg.id,command}}));if(mode==='error')queueMicrotask(()=>this.onerror({preventDefault(){}}));if(mode==='invalid')queueMicrotask(()=>this.onmessage({data:{id:msg.id,command:{type:'forged'}}}));}};}});
  const p=runtime.decide(o,'hard',123);if(mode==='cancel')runtime.cancel();assert.deepEqual(await p,mode==='cancel'?null:command);runtime.cancel();if(mode!=='constructor')assert.ok(stopped>0);report.workerRecovery++;
 }
});
for(const [di,difficulty] of DIFFICULTIES.entries())test('complete seeded one-scripted-human versus three '+difficulty+' computer match',{timeout:420000},()=>{
 const base=91827+di*100000,walls=Array.from({length:192},(_,i)=>seededWall((base+i*7919)>>>0)),m=matchFromFixtureWalls(walls,0);
 let decisions=0,computerDecisions=0,claims=0,discards=0,refusals=0,wins=0,draws=0,maxMs=0;const started=performance.now(),initialHeap=process.memoryUsage().heapUsed;
 while(m.snapshot().phase!=='complete'){
  const s=m.snapshot();if(s.phase==='between-hands'){assert.ok(s.handNumber<192,'bounded fixture walls exhausted');const r=s.history.at(-1).result;if(r.mode==='draw')draws++;else {wins++;assert.ok(r.score.faan>=3);}m.next(s.handNumber);continue;}
  assert.ok(++decisions<80000,'command budget');const seat=active(s),o=computerObservation(s,seat),t=performance.now(),cmd=chooseComputerAction(o,seat===0?'medium':difficulty,(base+decisions)>>>0);maxMs=Math.max(maxMs,performance.now()-t);assert.ok(o.actions.some(a=>same(a.command,cmd)));
  if(seat!==0){computerDecisions++;const a=o.actions.find(a=>same(a.command,cmd));if(a.kind==='discard')discards++;if(cmd.type==='claim'&&a.kind!=='pass')claims++;if(a.kind==='pass'&&o.actions.length>1)refusals++;}
  const n=m.apply(s.handNumber,cmd);assert.equal(n.points.reduce((a,b)=>a+b,0),100000);assert.ok(validateHandState(n.hand));
 }
 const end=m.snapshot();assert.equal(end.rotations,16);assert.equal(end.placements.length,4);assert.ok(computerDecisions&&discards&&claims);assert.ok(maxMs<1500,'single decision deadline');const elapsedMs=Math.round(performance.now()-started);assert.ok(elapsedMs<420000);const heapGrowth=Math.max(0,process.memoryUsage().heapUsed-initialHeap);assert.ok(heapGrowth<128*1024*1024);
 report.simulations.push({difficulty,hands:end.history.length,rotations:end.rotations,decisions,computerDecisions,claims,discards,refusals,wins: end.history.filter(x=>x.result.mode!=='draw').length,draws:end.history.filter(x=>x.result.mode==='draw').length,elapsedMs,maxDecisionMs:Math.round(maxMs),heapGrowth,points:end.points});
});
test('seeded exhaustion: legal fallback commands preserve all tiles and draw settlement',()=>{
 const m=initial(991);let n=0;while(m.snapshot().phase==='playing'){const s=m.snapshot(),o=computerObservation(s,active(s));const a=o.actions.find(x=>x.kind==='pass')??o.actions.find(x=>x.kind==='draw')??o.actions.find(x=>x.kind==='discard');assert.ok(a);const next=m.apply(s.handNumber,a.command);assert.ok(validateHandState(next.hand));assert.ok(++n<500);}
 const s=m.snapshot();assert.equal(s.hand.head,s.hand.tail);assert.equal(s.history[0].result.mode,'draw');assert.deepEqual(s.points,[25000,25000,25000,25000]);assert.equal(s.rotations,0);
});
test.after(()=>{if(process.env.MJ5_REPORT)writeFileSync(process.env.MJ5_REPORT,JSON.stringify(report,null,2)+'\n');});
