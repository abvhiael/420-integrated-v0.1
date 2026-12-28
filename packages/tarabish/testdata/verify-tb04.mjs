// TB-04 focused qualification. The authoritative state is held by the test host;
// bot APIs receive only project(state, seat) plus their own observation memory.
import assert from "node:assert/strict";
import {performance} from "node:perf_hooks";
import {createHash} from "node:crypto";
import {readFileSync,writeFileSync} from "node:fs";
import * as E from "../engine.mjs";
import * as A from "../ai.mjs";
const spec=JSON.parse(readFileSync(new URL("tb02-vectors.json",import.meta.url),"utf8"));
const options={samples:8,seed:0xa713c02d};
const copy=x=>JSON.parse(JSON.stringify(x));
const levels=A.DIFFICULTIES;
const digest=x=>createHash("sha256").update(JSON.stringify(x)).digest("hex");
const counts=()=>({hands:0,matches:0,commands:0,plays:0,calls:0,passes:0,forcedCalls:0,announcements:0,reveals:0,bella:0,rejections:0,decisions:Object.fromEntries(levels.map(x=>[x,0])),timing:Object.fromEntries(levels.map(x=>[x,{sum:0,max:0,hist:Array(9).fill(0)}]))});
const cutoffs=[.1,.25,.5,1,2,5,10,25,100];
function host(id,deck,dealer,config,stats,profile=E.DEFAULT_PROFILE){
 let s=E.newMatch(profile,dealer,deck,id),mem=Array.from({length:4},A.newMemory),serial=0;
 const trace=[];
 function step(type,payload,a){
  const r=E.apply(s,{rulesVersion:E.RULES_VERSION,matchId:id,commandId:"c"+serial++,expectedVersion:s.version,type,payload},a);
  stats.commands++;if(!r.accepted){stats.rejections++;throw Error(JSON.stringify({id,a,type,payload,error:r.error}));}
  s=r.state;trace.push([a,type,payload]);
 }
 function bot(){
  const a=s.activeSeat,level=config[a],v=E.project(s,a),before=performance.now(),d=A.chooseAction(v,a,level,mem[a],options),ms=performance.now()-before;
  stats.decisions[level]++;const time=stats.timing[level];time.sum+=ms;time.max=Math.max(ms,time.max);time.hist[cutoffs.findIndex(x=>ms<=x)<0?8:cutoffs.findIndex(x=>ms<=x)]++;
  const {type,payload}=d.action;
  if(s.phase==="bidding"){if(type==="call"){stats.calls++;if(!v.legal.pass)stats.forcedCalls++;assert(v.legal.call.includes(payload.suit));}else{assert.equal(type,"pass");assert(v.legal.pass);stats.passes++;}}
  else{assert.equal(type,"play");assert(v.legal.cards.includes(payload.card));stats.plays++;
   assert.equal(payload.announceRun===true,v.legal.announceRun,"mandatory bot run opportunity");
   if(v.legal.runClaims.length){assert.deepEqual(payload.runs,v.legal.runClaims.map(x=>x.cards));stats.reveals++;}
   else assert.equal(payload.runs,undefined);
   if(payload.announceRun)stats.announcements++;
   const eligible=v.legal.bellaCards.includes(payload.card)||v.legal.bellaRunClaims.length>0;
   assert.equal(payload.bella===true,eligible,"mandatory bot Bella opportunity");if(payload.bella)stats.bella++;
  }
  mem[a]=d.memory;step(type,payload,a);
 }
 function hand(){
   while(s.phase==="bidding"||s.phase==="playing"||s.phase==="trick_complete"){
     if(s.phase==="trick_complete")step("advance_trick",{},-1);else bot();
   }
   assert(s.phase==="hand_complete"||s.phase==="match_complete","default forced call prevents redeal");
   assert.equal(s.completedTricks.length,9);assert.equal(s.trickPoints[0]+s.trickPoints[1],162);
   assert.equal(new Set(s.completedTricks.flatMap(t=>t.plays.map(p=>p.card))).size,36);
   assert(s.hands.every(x=>x.length===0));assert(s.runResolved);assert(s.lastBonus);
   assert.deepEqual(E.settle(s.lastHandResult.raw,s.callerTeam).award,s.lastHandResult.award);
   stats.hands++;if(s.phase==="match_complete")stats.matches++;
   return s.lastHandResult.award;
 }
 return {get state(){return s;},get memory(){return mem;},step,bot,hand,trace,advance(d){step("advance_hand",{deck:d},-1);}};
}
function fixedChecks(){
 let checks=0;
 const eq=(a,b)=>{assert.deepEqual(a,b);checks++};
 const ok=x=>{assert(x);checks++};
 // Same visible six cards, distinct concealed kitty and other hands.
 for(const level of levels){
   const deck=spec.deck.slice(),alt=deck.slice();
   [alt[24],alt[27]]=[alt[27],alt[24]];[alt[3],alt[6]]=[alt[6],alt[3]];
   const s=E.newMatch(E.DEFAULT_PROFILE,3,deck,"hidden"),other=E.newMatch(E.DEFAULT_PROFILE,3,alt,"hidden");
   const v=E.project(s,0),w=E.project(other,0);
   eq(v,w);eq(A.chooseAction(v,0,level,A.newMemory(),options),A.chooseAction(w,0,level,A.newMemory(),options));
   assert.throws(()=>A.chooseAction(s,0,level),/BOT_PRIVATE_INPUT/);checks++;
   assert.throws(()=>A.chooseAction(v,1,level),/BOT_WRONG_TURN/);checks++;
   // Forced dealer after three passes, all three select a legal call.
   const h=host("forced-"+level,deck,3,[level,level,level,level],counts());
   for(let a=0;a<3;a++)h.step("pass",{},a);
   const d=A.chooseAction(E.project(h.state,3),3,level,A.newMemory(),options);
   eq(d.action.type,"call");ok(E.SUITS.includes(d.action.payload.suit));
   // Same known nine cards, different hidden allocation after the call.
   [alt[24],alt[27]]=[alt[27],alt[24]];
   const x=host("hidden-play",deck,3,[level,level,level,level],counts());
   const y=host("hidden-play",alt,3,[level,level,level,level],counts());
   x.step("call",{suit:"H"},0);y.step("call",{suit:"H"},0);
   eq(E.project(x.state,0),E.project(y.state,0));
   eq(A.chooseAction(E.project(x.state,0),0,level,A.newMemory(),options),A.chooseAction(E.project(y.state,0),0,level,A.newMemory(),options));
   const before=copy(E.project(x.state,0)),memory=A.newMemory(),orig=copy(memory);
   A.chooseAction(before,0,level,memory,options);eq(memory,orig);eq(before,E.project(x.state,0));
   // Scoring features: HJ/H9, a trump pair and three-card run increase valuation.
   ok(A.trumpEvaluation(["HJ","H9","HA","C6","D6","S6"],"H",level)>A.trumpEvaluation(["H6","H7","H8","C6","D6","S6"],"H",level));
   // Full actual matches, deterministic under identical independent bot seeds.
   const playMatch=seed=>{let stat=counts(),z=host("match-"+level+seed,E.shuffle(E.seededWord(seed)),seed%4,Array(4).fill(level),stat);let h=0;while(z.state.phase!=="match_complete"){if(h)z.advance(E.shuffle(E.seededWord(seed*1000+h)));z.hand();h++;assert(h<40);}return {trace:digest(z.trace),scores:z.state.scores,hands:h,stat};};
   let p=playMatch(101),q=playMatch(101);eq(p.trace,q.trace);eq(p.scores,q.scores);eq(p.hands,q.hands);ok(p.stat.rejections===0&&p.stat.matches===1);
 }
 // Deduction and sampling on actual play. Confirm every deduction against actual
 // hidden hands only in the verifier; the sampler itself never receives them.
 let checkedSamples=0,observationChecks=0,hardDifferences=0;
 for(let seed=1;seed<=24;seed++){
   const h=host("infer-"+seed,E.shuffle(E.seededWord(seed)),seed%4,Array(4).fill("medium"),counts());
   h.bot();let m=Array.from({length:4},A.newMemory);
   while(["bidding","playing","trick_complete"].includes(h.state.phase)){
     const s=h.state;if(s.phase==="trick_complete"){h.step("advance_trick",{},-1);continue;}
     const a=s.activeSeat,v=E.project(s,a);if(s.phase==="playing"){
       m[a]=A.observe(v,a,m[a]);let info=A.infer(v,a,m[a]);ok(info.complete);observationChecks++;
       for(let i=0;i<4;i++)for(const c of s.hands[i])ok(!info.forbidden[i].has(c));
       for(const [c,i] of info.known)ok(s.hands[i].includes(c));
       let sample=A.sampleHolding(v,a,info,E.seededWord(seed*1000+s.version));
       if(sample){checkedSamples++;eq(sample[a],v.ownCards);eq(sample.map(x=>x.length),v.handCounts);ok(new Set(sample.flat()).size===sample.flat().length);
         for(let i=0;i<4;i++)for(const c of sample[i]){ok(!info.seen.has(c)&&!info.forbidden[i].has(c));if(info.known.has(c))eq(info.known.get(c),i);}
       }
       const med=A.chooseAction(v,a,"medium",m[a],options),hard=A.chooseAction(v,a,"hard",m[a],options);if(med.action.payload.card!==hard.action.payload.card)hardDifferences++;
     }
     h.bot();
   }
 }
 ok(checkedSamples>500);ok(hardDifferences>20);
 return {checks,checkedSamples,observationChecks,hardDifferences};
}
function cohort(index,shard=0,shards=1){
 const pairs=[["easy","medium",1667],["medium","hard",1667],["easy","hard",1666]];
 const [low,high,n]=pairs[index],stats=counts(),rows=[];
 for(let i=shard;i<n;i+=shards){
   const seed=100000+index*10000+i,deck=E.shuffle(E.seededWord(seed)),delta=[];
   for(let side=0;side<2;side++){
     const h=host("pair-"+index+"-"+seed,deck,seed%4,Array.from({length:4},(_,a)=>a%2===side?high:low),stats);
     const result=h.hand();delta.push(result[side]-result[1-side]);
   }rows.push({seed,delta});
 }
 return {index,low,high,shard,shards,stats,rows};
}
function completeMatches(){
 const stats=counts(),results=[];
 for(let n=0;n<36;n++){
   const config=Array.from({length:4},(_,a)=>levels[(n+a)%3]),seed=70000+n,h=host("complete-"+n,E.shuffle(E.seededWord(seed)),n%4,config,stats);
   let k=0;while(h.state.phase!=="match_complete"){if(k)h.advance(E.shuffle(E.seededWord(seed*100+k)));h.hand();k++;assert(k<40);}
   results.push({config,hands:k,scores:h.state.scores,winner:h.state.winnerTeam});
 }
 return {stats,results};
}
const [mode,path,index,shard,shards]=process.argv.slice(2);
const start=performance.now();

function scoreAdjustmentChecks(){
 let conservative=null,urgent=null,checks=0;
 // Search deterministic legal six-card deals for both threshold boundaries,
 // then verify real bidding decisions from trusted public score checkpoints.
 for(let seed=1;seed<=2000&&(!conservative||!urgent);seed++){
   const s=E.newMatch(E.DEFAULT_PROFILE,3,E.shuffle(E.seededWord(seed)),"score-"+seed);
   const v=E.project(s,0),value=Math.max(...E.SUITS.map(t=>A.trumpEvaluation(v.ownCards,t,"easy")));
   if(!conservative&&value>=46&&value<49)conservative={s,value};
   if(!urgent&&value>=43&&value<46)urgent={s,value};
 }
 assert(conservative&&urgent,"score fixtures");
 for(const [fixture,score,zero,adjusted] of [[conservative,[430,200],"call","pass"],[urgent,[200,430],"pass","call"]]){
   const v=E.project(fixture.s,0);assert.equal(A.chooseAction(v,0,"easy",A.newMemory(),options).action.type,zero);
   const checkpoint=copy(fixture.s);checkpoint.scores=score;
   assert.equal(A.chooseAction(E.project(checkpoint,0),0,"easy",A.newMemory(),options).action.type,adjusted);
   checks+=2;
 }
 return {checks,thresholds:[conservative.value,urgent.value],matches:completeMatches()};
}

const data=mode==="score"?scoreAdjustmentChecks():mode==="fixed"?{...fixedChecks(),matches:completeMatches()}:cohort(Number(index),Number(shard),Number(shards));
data.elapsedSeconds=(performance.now()-start)/1000;
writeFileSync(path,JSON.stringify(data));
console.log(JSON.stringify(mode==="score"?{checks:data.checks,thresholds:data.thresholds,matches:data.matches.stats,elapsedSeconds:data.elapsedSeconds}:mode==="fixed"?{checks:data.checks,samples:data.checkedSamples,observations:data.observationChecks,hardDifferences:data.hardDifferences,matches:data.matches.stats.matches,elapsedSeconds:data.elapsedSeconds}:{index:data.index,shard:data.shard,stats:data.stats,elapsedSeconds:data.elapsedSeconds},null,2));
