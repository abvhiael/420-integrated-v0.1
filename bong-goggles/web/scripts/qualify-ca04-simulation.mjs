import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {createWriteStream} from 'node:fs';
import {writeFile} from 'node:fs/promises';
import {createGzip} from 'node:zlib';
import {pipeline} from 'node:stream/promises';
import {once} from 'node:events';
import {resolve} from 'node:path';
import {canastaDeck} from '../core/canasta-rules.js';
import {newCanasta,applyCanasta,validateCanasta,canonicalCanasta} from '../core/canasta-engine.js';
import {chooseCanastaAI,aiActingSeat} from '../core/canasta-ai-authority.js';
import {rankedCanastaActions,AI_BUDGETS,DIFFICULTIES} from '../core/canasta-ai.js';
const players=Number(process.argv[2]),shard=Number(process.argv[3]),count=Number(process.argv[4]??100),only=process.argv[5]===undefined?null:Number(process.argv[5]);assert.ok([2,3,4].includes(players)&&Number.isInteger(shard)&&shard>=0&&shard<10&&(only===null?count===100:count===1&&Number.isInteger(only)&&only>=shard*100&&only<(shard+1)*100));
const dest=process.env.CA04_EVIDENCE??'.',deck=canastaDeck().map(c=>c.id);
const gz=createGzip({level:6}),stream=createWriteStream(resolve(dest,'matches.jsonl.gz')),done=pipeline(gz,stream);
function rng(seed){let x=seed>>>0||1;return ()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0}}
function uniform(random,n){const max=4294967296-4294967296%n;let x;do{x=random()}while(x>=max);return x%n}
function shuffle(random){const a=[...deck];for(let i=a.length-1;i>0;i--){const j=uniform(random,i+1);[a[i],a[j]]=[a[j],a[i]]}return a}
const stats={players,shard,requested:count,completed:0,commands:0,hands:0,illegalActions:0,privateViolations:0,deadlocks:0,failures:0,fallbacks:0,rejectedProposals:0,maxEvaluated:0,maxDecisionMs:0,maxCommands:0,levels:Object.fromEntries(DIFFICULTIES.map(l=>[l,{decisions:0,winners:0,seats:0,scoreTotal:0,actions:{}}])),mixedMatches:0};
const keys=['seat','players','version','hand','turn','phase','solo','scores','handCards','handCounts','stockCount','discardTop','discardCount','frozen','melds','reds','permission','actions','witnesses','discardHistory'].sort().join(',');
function guard(p,state,seat,level){if(Object.keys(p).sort().join(',')!==keys||p.seat!==seat||p.handCards.length!==state.hands[seat].length||p.handCards.some((id,i)=>id!==state.hands[seat][i])||p.stockCount!==state.stock.length||p.witnesses.some(c=>c.seat!==seat||c.version!==state.version||[...(c.melds??[]).flatMap(m=>m.cards),...(c.card?[c.card]:[]),...(c.discard?[c.discard]:[])].some(id=>!p.handCards.includes(id)))){stats.privateViolations++;throw Error('privacy')};return rankedCanastaActions(p,level)}
async function emit(x){if(!gz.write(JSON.stringify(x)+'\n'))await once(gz,'drain')}
try{
for(let k=0;k<count;k++){const index=only??shard*100+k,seed=(0xca040000+players*10000+index)>>>0,random=rng(seed),levels=Array.from({length:players},(_,i)=>DIFFICULTIES[index%4===3?(Math.floor(index/4)+i)%3:index%4]);if(new Set(levels).size>1)stats.mixedMatches++;for(const l of levels)stats.levels[l].seats++;
const dealer=uniform(random,players),initialDeck=shuffle(random);let state=newCanasta(players,{dealer,deck:initialDeck}),observed=[],observedTop='',journal=[],maxDecision=0,error='';const hands=[initialDeck];state.events=[];
try{while(state.phase!=='match'){
 if(journal.length>=12000||state.hand>200)throw Error('bounded-match-command-limit');const seat=aiActingSeat(state),level=levels[seat],start=performance.now();let violation=false;const d=chooseCanastaAI(state,level,{observed,decider:(p,l)=>{try{return guard(p,state,seat,l)}catch(e){violation=true;throw e}}});if(violation)throw Error('private-information violation');const ms=performance.now()-start;maxDecision=Math.max(maxDecision,ms);stats.maxDecisionMs=Math.max(stats.maxDecisionMs,ms);if(!d){stats.deadlocks++;throw Error('no legal AI command at version '+state.version)}assert.ok(d.evaluated<=AI_BUDGETS[level]);stats.maxEvaluated=Math.max(stats.maxEvaluated,d.evaluated);stats.fallbacks+=Number(d.fallback);stats.rejectedProposals+=d.rejected;const c=d.command;
 let nextDeck;if(c.type==='next'){nextDeck=shuffle(random);hands.push(nextDeck)}const r=applyCanasta(state,c,{nextDeck});if(!r.ok){stats.illegalActions++;throw Error('illegal committed command '+r.error)}journal.push(c);stats.commands++;stats.levels[level].decisions++;stats.levels[level].actions[c.type]=(stats.levels[level].actions[c.type]??0)+1;
 if(c.type==='next'){observed=[];observedTop=''}else if(c.type==='discard'||c.type==='out'&&c.discard){observedTop=c.card??c.discard;observed.push({kind:'discard',seat,card:observedTop})}else if(c.type==='capture'){observed.push({kind:'capture',seat,card:observedTop});observedTop=''}observed=observed.slice(-108);state=r.state;state.events=[];
 }
 validateCanasta(state);assert.equal(state.winners.length>0,true);stats.completed++;stats.hands+=state.hand;for(let i=0;i<players;i++){stats.levels[levels[i]].scoreTotal+=state.scores[i];if(state.winners.includes(i))stats.levels[levels[i]].winners++}
 }catch(e){error=e.message;stats.failures++;if(!/private-information|illegal committed|no legal AI/.test(error))stats.deadlocks++;console.error('seed',seed,'version',state.version,error)}
 stats.maxCommands=Math.max(stats.maxCommands,journal.length);const result={seed,index,players,levels,dealer,decks:hands,commands:journal,terminal:{phase:state.phase,scores:state.scores,winners:state.winners,hand:state.hand,version:state.version,hash:createHash('sha256').update(canonicalCanasta(state)).digest('hex')},error,maxDecisionMs:Math.round(maxDecision*100)/100};await emit(result);
 if((k+1)%10===0)console.log(JSON.stringify({players,shard,processed:k+1,completed:stats.completed,commands:stats.commands,failures:stats.failures}));
}
}finally{gz.end();await done;await writeFile(resolve(dest,'SUMMARY.json'),JSON.stringify(stats,null,2)+'\n')}
console.log(JSON.stringify(stats));assert.equal(stats.completed,count);assert.equal(stats.illegalActions,0);assert.equal(stats.privateViolations,0);assert.equal(stats.deadlocks,0);assert.equal(stats.failures,0);
