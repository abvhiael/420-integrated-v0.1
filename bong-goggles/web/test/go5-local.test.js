import test from 'node:test';
import assert from 'node:assert/strict';
import {Worker} from 'node:worker_threads';
import {create,apply,canonical,replay} from '../core/go-engine.js';
import {chooseGoPhase} from '../core/go-bot.js';
import {GO_LOCAL_KEY,newGoSeries,recordGoView,nextGoRound,seriesScore,clockRemaining,readGoStore,saveGoStore,validateGoSetup} from '../core/go-session.js';
const setup={level:'easy',human:1,seed:321,handicap:0,clock:0,bestOf:1};
function harness(){
 const w=new Worker(new URL('./go5-worker-host.mjs',import.meta.url));let id=0;
 const ask=data=>new Promise((ok,bad)=>{const seq=++id;const err=e=>{w.off('message',receive);bad(e)};const receive=m=>{if(m.id!==seq)return;w.off('message',receive);w.off('error',err);if(m.error)bad(Error(m.error));else ok(m.view)};w.on('message',receive);w.once('error',err);w.postMessage({id:seq,...data})});
 return {ask,close:()=>w.terminate()};
}
test('GO5 all handicap setups and both human colours',async()=>{const w=harness();try{for(const handicap of [0,2,3,4,5,6,7,8,9])for(const human of [1,2]){const v=await w.ask({type:'start',...setup,handicap,human});assert.equal(v.stones.filter(c=>c==='Black').length,handicap);assert.equal(v.activeColor,handicap?2:1);assert.equal(v.komi,handicap?'0.5':'6.5');assert.equal(v.botDue,v.activeColor!==human)}}finally{await w.close()}});
test('GO5 real worker complete human-seat vs AI matches all difficulty levels', {timeout:240000},async()=>{
 const w=harness();try{for(const [level,human,handicap] of [['easy',1,0],['medium',2,2],['hard',1,0]]){const c={...setup,level,human,handicap};let v=await w.ask({type:'start',...c});let state=create({handicap}),n=0;while(v.phase!=='finished'&&n++<800){
  if(v.botDue)v=await w.ask({type:'computer'});
  else{const action=chooseGoPhase(state,human,'easy',321);assert.ok(action);v=await w.ask({type:'human',action})}
  for(const action of v.history.slice(state.history.length))state=apply(state,action);
  assert.equal(v.history.length,state.history.length);
 }
 assert.equal(v.phase,'finished');assert.equal(v.reason,'score');assert.equal(canonical(state),canonical(replay({handicap},v.history)));console.log(JSON.stringify({level,human,handicap,actions:v.history.length,reason:v.reason,winner:v.winner,scores:v.scores,captures:v.captures}));
 }}finally{await w.close()}
});
test('GO5 series completion, draw accounting and storage roundtrip',()=>{
 for(const bestOf of [1,3,5]){let s=newGoSeries({...setup,bestOf},'test');for(let i=0;i<Math.floor(bestOf/2)+1;i++){s=recordGoView(s,{phase:'finished',history:[{type:'resign',actor:2}],winner:1,reason:'resign',scores:[0,0],anchor:null});if(!seriesScore(s).over)s=nextGoRound(s)}assert.equal(seriesScore(s).winner,'You');assert.equal(s.results.length,Math.floor(bestOf/2)+1);assert.throws(()=>nextGoRound(s));const mem=new Map();const storage={getItem:k=>mem.get(k)??null,setItem:(k,v)=>mem.set(k,v)};saveGoStore(storage,{version:2,current:s,past:[]});assert.deepEqual(readGoStore(storage).current,s)}
 let s=newGoSeries({...setup,bestOf:3},'draw');for(let i=0;i<3;i++){s=recordGoView(s,{phase:'finished',history:[],winner:0,reason:'no-result',scores:[0,0],anchor:null});if(!seriesScore(s).over)s=nextGoRound(s)}assert.equal(seriesScore(s).winner,'Draw');assert.throws(()=>validateGoSetup({...setup,bestOf:2}));assert.throws(()=>readGoStore({getItem:()=>'{'}));
});
test('GO5 clock expiry across restart and suspension during scoring',async()=>{const w=harness();try{let v=await w.ask({type:'start',...setup,clock:60000});v=await w.ask({type:'human',action:{type:'place',actor:1,point:180}});const journal=v.history;v=await w.ask({type:'start',...setup,clock:60000,history:journal,anchor:Date.now()-61000});assert.equal(v.reason,'timeout');assert.equal(v.winner,1);assert.equal(v.remaining[1],0);assert.equal(v.history.length,2);
 const history=[{type:'pass',actor:1,elapsed:500},{type:'pass',actor:2,elapsed:700}];v=await w.ask({type:'start',...setup,clock:60000,history,anchor:Date.now()-120000});assert.equal(v.phase,'scoring');assert.equal(v.anchor,null);assert.deepEqual(v.remaining,[59500,59300]);v=await w.ask({type:'computer'});v=await w.ask({type:'human',action:{type:'accept',actor:1}});assert.equal(v.reason,'score');assert.deepEqual(v.remaining,[59500,59300]);assert.deepEqual(clockRemaining([1000,2000],1,'active',100,1100),[0,2000]);assert.deepEqual(clockRemaining([1000,2000],1,'scoring',100,1100),[1000,2000]);
 }finally{await w.close()}});
test('GO5 worker restart from confirmed journal and resignation',async()=>{let w=harness();let v;try{v=await w.ask({type:'start',...setup});v=await w.ask({type:'human',action:{type:'place',actor:1,point:180}});assert.equal(v.botDue,true)}finally{await w.close()}w=harness();try{v=await w.ask({type:'start',...setup,history:v.history});assert.equal(v.history.length,1);v=await w.ask({type:'computer'});assert.equal(v.history.length,2);await assert.rejects(w.ask({type:'human',action:{type:'place',actor:1,point:180}}));v=await w.ask({type:'human',action:{type:'resign',actor:1}});assert.equal(v.reason,'resign');assert.equal(v.winner,2)}finally{await w.close()}});
