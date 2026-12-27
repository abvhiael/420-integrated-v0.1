import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {createWriteStream} from 'node:fs';
import {writeFile} from 'node:fs/promises';
import {createGzip} from 'node:zlib';
import {pipeline} from 'node:stream/promises';
import {once} from 'node:events';
import {resolve} from 'node:path';
import {canastaDeck,canastaOpeningMinimum,CANASTA_RULES} from '../core/canasta-rules.js';
import {newCanasta,applyCanasta,validateCanasta,canonicalCanasta} from '../core/canasta-engine.js';
import {chooseCanastaAI,aiActingSeat} from '../core/canasta-ai-authority.js';
import {rankedCanastaActions,AI_BUDGETS,DIFFICULTIES} from '../core/canasta-ai.js';
// Extend the original deterministic seed space; never repeat CA-04 indices 0–999.
const players=Number(process.argv[2]),shard=Number(process.argv[3]),count=500;assert.ok([2,3,4].includes(players)&&Number.isInteger(shard)&&shard>=0&&shard<(players===4?6:4));
const dest=process.env.CA08_EVIDENCE??'.',deck=canastaDeck().map(c=>c.id);
const gz=createGzip({level:6}),stream=createWriteStream(resolve(dest,'matches.jsonl.gz')),done=pipeline(gz,stream);
function rng(seed){let x=seed>>>0||1;return ()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0}}
function uniform(random,n){const max=4294967296-4294967296%n;let x;do{x=random()}while(x>=max);return x%n}
function shuffle(random){const a=[...deck];for(let i=a.length-1;i>0;i--){const j=uniform(random,i+1);[a[i],a[j]]=[a[j],a[i]]}return a}
const stats={players,shard,requested:count,completed:0,commands:0,hands:0,illegalActions:0,privateViolations:0,deadlocks:0,failures:0,fallbacks:0,rejectedProposals:0,maxEvaluated:0,maxDecisionMs:0,maxCommands:0,levels:Object.fromEntries(DIFFICULTIES.map(l=>[l,{decisions:0,winners:0,seats:0,scoreTotal:0,actions:{}}])),mixedMatches:0};
const cards=new Map(canastaDeck().map(c=>[c.id,c]));
const rank=id=>cards.get(id)?.rank,wild=id=>['2','joker'].includes(rank(id)),red=id=>rank(id)==='3'&&['diamonds','hearts'].includes(cards.get(id)?.suit),black=id=>rank(id)==='3'&&!red(id);
const owner=(s,i)=>s.players===4?i%2:s.players===3&&s.solo>=0&&i!==s.solo?Array.from({length:3},(_,j)=>j).find(j=>j!==s.solo):i;
const groups=(s,i)=>s.melds[owner(s,i)],opened=(s,i)=>groups(s,i).some(m=>m.rank!=='3');
const names=['opening15','opening50','opening90','opening120','concealedOpeningWaiver','naturalCanasta','mixedCanasta','redBonus','redPenalty','allRedBonus','allRedPenalty','ordinaryOut','concealedOut','stockExhaustion','stockEmptyCapture','stockLastCardDraw','stockRedOnlyExhaustion','threePlayerCapturePartnership','threePlayerOutPartnership','threePlayerUnformedStock','terminalScoring','pileUnopened','pileFrozenWild','pileFrozenRed','pileBlockedBlack','pileBlockedWild','pileUnfrozen','pileSingleCardRestriction','captureFrozenPair','captureUnfrozenPair','captureNaturalWild','captureExisting','captureRedThree','captureWildPile'];
stats.coverage=Object.fromEntries(names.map(n=>[n,0]));
function observe(s,c,n){const i=c.seat,top=s.discard.at(-1),r=rank(top),isOpen=opened(s,i),hasWild=s.discard.some(wild),hasRed=s.discard.some(red),frozen=!isOpen||hasWild||hasRed;
 const add=(k,num=1)=>{assert.ok(Object.hasOwn(stats.coverage,k),k);stats.coverage[k]+=num};
 if(s.phase==='draw'){
  if(!isOpen)add('pileUnopened');if(hasWild)add('pileFrozenWild');if(hasRed)add('pileFrozenRed');if(black(top))add('pileBlockedBlack');if(wild(top))add('pileBlockedWild');if(!frozen&&top&&!black(top))add('pileUnfrozen');if(s.hands[i].length===1&&s.discard.length===1)add('pileSingleCardRestriction');
 }
 if(!isOpen&&['meld','capture','out'].includes(c.type)&&opened(n,i)){
  if(c.type==='out'&&c.concealed&&s.drawn==='stock')add('concealedOpeningWaiver');else add('opening'+canastaOpeningMinimum(s.scores[i]));
 }
 if(c.type==='capture'){
  const ids=(c.melds??[]).find(m=>m.rank===r)?.cards??[],natural=ids.filter(x=>rank(x)===r).length;
  if(frozen){assert.ok(natural>=2,'frozen capture');add('captureFrozenPair')}else if(natural>=2)add('captureUnfrozenPair');else if(natural>=1&&ids.some(wild))add('captureNaturalWild');else{assert.ok(groups(s,i).some(m=>m.rank===r),'existing capture');add('captureExisting')}
  if(hasRed)add('captureRedThree');if(hasWild)add('captureWildPile');if(!s.stock.length)add('stockEmptyCapture');
 }
 if(c.type==='draw'&&s.stock.length===1&&CANASTA_RULES.profiles[s.players].draw===2&&!red(s.stock[0]))add('stockLastCardDraw');
 if(c.type==='draw'&&s.stock.length&&s.stock.every(red)&&n.history.length>s.history.length)add('stockRedOnlyExhaustion');
 if(s.players===3&&s.solo===-1&&n.solo>=0)add(c.type==='capture'?'threePlayerCapturePartnership':'threePlayerOutPartnership');
 if(n.history.length>s.history.length){assert.equal(n.history.length,s.history.length+1);const h=n.history.at(-1);
  if(h.reason==='stock'){add('stockExhaustion');if(n.players===3&&h.solo===-1)add('threePlayerUnformedStock')}
  if(h.out>=0)add(n.concealed?'concealedOut':'ordinaryOut');
  for(const e of h.entries){assert.equal(e.delta,e.meld+e.clean+e.mixed+e.out+e.concealed+e.red+e.hand);assert.equal(e.total,s.scores[e.seat]+e.delta);assert.equal(n.scores[e.seat],e.total);assert.equal(e.clean%500,0);assert.equal(e.mixed%300,0);if(e.clean)add('naturalCanasta',e.clean/500);if(e.mixed)add('mixedCanasta',e.mixed/300);if(e.red>0)add('redBonus');if(e.red<0)add('redPenalty');if(e.red===800)add('allRedBonus');if(e.red===-800)add('allRedPenalty')}
 }
 if(n.phase==='match'){const high=Math.max(...n.scores);assert.ok(high>=CANASTA_RULES.profiles[n.players].target);assert.deepEqual(n.winners,n.scores.flatMap((x,j)=>x===high?[j]:[]));add('terminalScoring')}
}
const keys=['seat','players','version','hand','turn','phase','solo','scores','handCards','handCounts','stockCount','discardTop','discardCount','frozen','melds','reds','permission','actions','witnesses','discardHistory'].sort().join(',');
function guard(p,state,seat,level){if(Object.keys(p).sort().join(',')!==keys||p.seat!==seat||p.handCards.length!==state.hands[seat].length||p.handCards.some((id,i)=>id!==state.hands[seat][i])||p.stockCount!==state.stock.length||p.witnesses.some(c=>c.seat!==seat||c.version!==state.version||[...(c.melds??[]).flatMap(m=>m.cards),...(c.card?[c.card]:[]),...(c.discard?[c.discard]:[])].some(id=>!p.handCards.includes(id)))){stats.privateViolations++;throw Error('privacy')};return rankedCanastaActions(p,level)}
async function emit(x){if(!gz.write(JSON.stringify(x)+'\n'))await once(gz,'drain')}
try{
for(let k=0;k<count;k++){const index=1000+shard*count+k,seed=(0xca040000+players*10000+index)>>>0,random=rng(seed),levels=Array.from({length:players},(_,i)=>DIFFICULTIES[index%4===3?(Math.floor(index/4)+i)%3:index%4]);if(new Set(levels).size>1)stats.mixedMatches++;for(const l of levels)stats.levels[l].seats++;
const dealer=uniform(random,players),initialDeck=shuffle(random);let state=newCanasta(players,{dealer,deck:initialDeck}),observed=[],observedTop='',journal=[],maxDecision=0,error='';const hands=[initialDeck],coverageStart={...stats.coverage};state.events=[];
try{while(state.phase!=='match'){
 if(journal.length>=12000||state.hand>200)throw Error('bounded-match-command-limit');const seat=aiActingSeat(state),level=levels[seat],start=performance.now();let violation=false;const d=chooseCanastaAI(state,level,{observed,decider:(p,l)=>{try{return guard(p,state,seat,l)}catch(e){violation=true;throw e}}});if(violation)throw Error('private-information violation');const ms=performance.now()-start;maxDecision=Math.max(maxDecision,ms);stats.maxDecisionMs=Math.max(stats.maxDecisionMs,ms);if(!d){stats.deadlocks++;throw Error('no legal AI command at version '+state.version)}assert.ok(d.evaluated<=AI_BUDGETS[level]);stats.maxEvaluated=Math.max(stats.maxEvaluated,d.evaluated);stats.fallbacks+=Number(d.fallback);stats.rejectedProposals+=d.rejected;const c=d.command;
 let nextDeck;if(c.type==='next'){nextDeck=shuffle(random);hands.push(nextDeck)}const r=applyCanasta(state,c,{nextDeck});if(!r.ok){stats.illegalActions++;throw Error('illegal committed command '+r.error)}observe(state,c,r.state);journal.push(c);stats.commands++;stats.levels[level].decisions++;stats.levels[level].actions[c.type]=(stats.levels[level].actions[c.type]??0)+1;
 if(c.type==='next'){observed=[];observedTop=''}else if(c.type==='discard'||c.type==='out'&&c.discard){observedTop=c.card??c.discard;observed.push({kind:'discard',seat,card:observedTop})}else if(c.type==='capture'){observed.push({kind:'capture',seat,card:observedTop});observedTop=''}observed=observed.slice(-108);state=r.state;state.events=[];
 }
 validateCanasta(state);assert.equal(state.winners.length>0,true);stats.completed++;stats.hands+=state.hand;for(let i=0;i<players;i++){stats.levels[levels[i]].scoreTotal+=state.scores[i];if(state.winners.includes(i))stats.levels[levels[i]].winners++}
 }catch(e){error=e.message;stats.failures++;if(!/private-information|illegal committed|no legal AI/.test(error))stats.deadlocks++;console.error('seed',seed,'version',state.version,error)}
 stats.maxCommands=Math.max(stats.maxCommands,journal.length);const result={seed,index,players,levels,dealer,decks:hands,commands:journal,terminal:{phase:state.phase,scores:state.scores,winners:state.winners,hand:state.hand,version:state.version,hash:createHash('sha256').update(canonicalCanasta(state)).digest('hex')},error,maxDecisionMs:Math.round(maxDecision*100)/100,coverage:Object.fromEntries(names.map(k=>[k,stats.coverage[k]-coverageStart[k]]))};await emit(result);
 if((k+1)%10===0)console.log(JSON.stringify({players,shard,processed:k+1,completed:stats.completed,commands:stats.commands,failures:stats.failures}));
}
}finally{gz.end();await done;await writeFile(resolve(dest,'SUMMARY.json'),JSON.stringify(stats,null,2)+'\n')}
console.log(JSON.stringify(stats));assert.equal(stats.completed,count);assert.equal(stats.coverage.terminalScoring,count);assert.equal(stats.illegalActions,0);assert.equal(stats.privateViolations,0);assert.equal(stats.deadlocks,0);assert.equal(stats.failures,0);
