import assert from 'node:assert/strict';
import {test} from 'node:test';
import {createTable,timing} from './controller.mjs';
import * as E from '../engine.mjs';
function clock(){
 let now=0,seq=0;const tasks=new Map();
 return {set(f,t){tasks.set(++seq,{f,at:now+t});return seq;},clear(id){tasks.delete(id);},run(ms){const end=now+ms;for(;;){const next=[...tasks].sort((a,b)=>a[1].at-b[1].at)[0];if(!next||next[1].at>end)break;tasks.delete(next[0]);now=next[1].at;next[1].f();}now=end;},pending:()=>tasks.size};
}
test('exact deal, bot, trick hold, summary and disposal boundaries for every table size',()=>{
 const results={games:0,humanActions:0,botActions:0,tricks:0,handSummaries:0,gameSummaries:0,robPrompts:0,pauses:0};
 for(const seats of [2,3,4,5,6,8,10]){
  let c=clock(),last,updates=0;
  const t=createTable({config:{seed:seats*122,seats},difficulty:'standard',clock:c,notify:v=>{last=v;updates++;}});
  t.start();assert.equal(last.stage,'dealing');assert.equal(last.own.length,5);assert.equal(last.counts.length,seats);
  c.run(timing.deal-1);assert.equal(last.stage,'dealing');c.run(1);
  for(let step=0;step<3000;step++){
   const v=t.view();assert.deepEqual(v,last);
   assert.equal(v.counts.length,seats);assert.ok(!Object.hasOwn(v,'hands')&&!Object.hasOwn(v,'stock')&&!Object.hasOwn(v,'rng'));
   if(v.stage==='human'){
    const old=updates;c.run(2500);assert.equal(updates,old);assert.equal(t.human('play','INVALID'),false);
    const a=v.legal[0];assert.ok(a);
    if(a.type==='decline'){results.robPrompts++;assert.equal(t.human('decline'),true);}else assert.equal(t.human(a.type,a.card),true);
    results.humanActions++;
   }else if(v.stage==='bot'){
    const old=updates;t.pause();c.run(2000);assert.equal(updates,old);t.resume();results.pauses++;
    c.run(499);assert.equal(updates,old);c.run(1);assert.ok(updates>old);results.botActions++;
   }else if(v.stage==='hold'){
    const old=updates;assert.equal(v.trick.length,seats);c.run(999);assert.equal(updates,old);assert.equal(t.human('play',v.own[0]),false);c.run(1);assert.ok(updates>old);results.tricks++;
   }else if(v.stage==='hand-summary'||v.stage==='game-summary'){
    const old=updates;c.run(5000);assert.equal(updates,old);assert.equal(v.summary.hand,v.handNo);assert.equal(v.history.at(-1).hand,v.handNo);assert.equal(v.summary.counts.reduce((a,b)=>a+b,0),v.tricks);
    assert.equal(t.acknowledge(),true);
    if(v.stage==='game-summary'){results.gameSummaries++;assert.equal(last.stage,'finished');break;}
    results.handSummaries++;assert.equal(last.stage,'dealing');
   }else if(v.stage==='dealing')c.run(timing.deal);
   else assert.fail('unexpected '+v.stage);
  }
  assert.equal(last.stage,'finished');assert.ok(last.winners.length);assert.equal(t.acknowledge(),false);results.games++;
  t.dispose();assert.equal(c.pending(),0);assert.equal(t.human('play','AC'),false);
 }
 assert.equal(results.games,7);assert.ok(results.tricks&&results.handSummaries&&results.robPrompts);
 console.log(JSON.stringify(results));
});
