import test from 'node:test';
import assert from 'node:assert/strict';
import {performance} from 'node:perf_hooks';
import {createMatch,applyAction,assertInvariant,legalRequests} from '../core/go-fish-engine.js';
import {observe,publicRequest,remember,planBot,MAX_EVENTS} from '../core/go-fish-bot.js';
function simulate(levels,seed,dealer=0){
 let s=createMatch({players:levels.length,seed,dealer}),history=[],turns=0;
 while(s.phase==='active'&&turns<20000){
  const seat=s.turn,o=observe(s,seat),a=planBot(o,levels[seat],history,(Math.imul(seed+1,2654435761)+Math.imul(turns+1,2246822519))>>>0);
  assert.ok(legalRequests(s,seat).some(x=>x.target===a.target&&x.rank===a.rank));
  const n=applyAction(s,seat,a);history=remember(history,publicRequest(s,n,seat,a));s=n;turns++;
 }
 assert.equal(s.phase,'complete');assertInvariant(s);assert.equal(s.books.flat().length,13);
 return {scores:s.books.map(b=>b.length),turns};
}
test('observation isolates hidden hand contents and Pond order',()=>{
 const s=createMatch({players:4,seed:33}),seat=s.turn,o=observe(s,seat);
 const t=structuredClone(s),other=t.hands.map((_,i)=>i).filter(i=>i!==seat);
 [t.hands[other[0]][0],t.hands[other[1]][0]]=[t.hands[other[1]][0],t.hands[other[0]][0]];t.pond.reverse();
 assert.deepEqual(observe(t,seat),o);
 for(const d of ['easy','medium','hard'])assert.deepEqual(planBot(o,d,[],19),planBot(observe(t,seat),d,[],19));
 assert.throws(()=>planBot({...o,pond:s.pond},'hard'));assert.throws(()=>planBot(s,'hard'));
 assert.throws(()=>observe(s,(seat+1)%s.players));
 assert.ok(Object.isFrozen(o.hand));assert.throws(()=>planBot(o,'unknown'));
});
test('bounded history, event redaction and policy legality',()=>{
 const s=createMatch({players:3,seed:13}),a=planBot(observe(s,s.turn),'hard',[],0),n=applyAction(s,s.turn,a),e=publicRequest(s,n,s.turn,a);
 assert.deepEqual(Object.keys(e).sort(),['actor','books','count','game','matchedDraw','rank','revision','sizes','target']);
 assert.ok(!Object.hasOwn(e,'drawCard'));assert.ok(!Object.hasOwn(e,'hands'));
 let h=[];for(let i=1;i<=MAX_EVENTS+20;i++)h=remember(h,{...e,revision:i});
 assert.equal(h.length,MAX_EVENTS);assert.throws(()=>remember(h,h.at(-1)));
 assert.throws(()=>planBot(observe(s,s.turn),'hard',Array(MAX_EVENTS+1).fill(e)));
});
test('paired-seed superiority with seat reversal and independent pair statistic',()=>{
 const start=performance.now(),mem=process.memoryUsage().rss,report=[];
 for(const [strong,weak] of [['medium','easy'],['hard','medium']]){
  const differences=[];let wins=0,losses=0,turns=0;
  for(let seed=0;seed<400;seed++){
   const a=simulate([strong,weak],seed),b=simulate([weak,strong],seed);
   const d=(a.scores[0]-a.scores[1]+b.scores[1]-b.scores[0])/2;differences.push(d);
   wins+=Number(d>0);losses+=Number(d<0);turns+=a.turns+b.turns;
  }
  const mean=differences.reduce((a,b)=>a+b,0)/differences.length;
  const sd=Math.sqrt(differences.reduce((a,b)=>a+(b-mean)**2,0)/(differences.length-1));
  const lower=mean-2.576*sd/Math.sqrt(differences.length);
  report.push({strong,weak,pairs:differences.length,wins,losses,mean,lower99:lower,turns});
 }
 console.log(JSON.stringify({report,elapsedMs:performance.now()-start,rssBytes:process.memoryUsage().rss,rssGrowth:process.memoryUsage().rss-mem}));
 for(const r of report){assert.ok(r.mean>0&&r.lower99>0,JSON.stringify(r))}
 assert.ok(performance.now()-start<180000,'CPU budget');assert.ok(process.memoryUsage().rss<512*1024*1024,'RSS budget');
});
test('mixed multiplayer difficulties and rotated seats',()=>{
 for(const levels of [['easy','medium','hard'],['easy','medium','hard','hard']])for(let seed=0;seed<40;seed++){
  const rotated=levels.map((_,i)=>levels[(i+seed)%levels.length]);const result=simulate(rotated,seed,seed%levels.length);
  assert.equal(result.scores.reduce((a,b)=>a+b,0),13);
 }
});
