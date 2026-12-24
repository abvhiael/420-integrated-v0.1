// Seeded full-match round robin. Only canonical projections are fed to the strategy.
import assert from 'node:assert/strict';
import {writeFileSync} from 'node:fs';
import {newFixtureMatch} from '../core/spades-match.js';
import {decideSpadesAI,spadesAIInput,SPADES_DIFFICULTIES,SPADES_AI_LIMITS} from '../core/spades-ai.js';
const records=[],aggregate=Object.fromEntries(SPADES_DIFFICULTIES.map(l=>[l,{matches:0,wins:0,bids:0,nilBids:0,cardPlays:0,worlds:0,rolloutPlays:0,maxDecisionMs:0,maxRolloutPlays:0,madeContracts:0,setContracts:0,contractBids:0,positiveTricks:0}]));
const pairs=[['easy','medium'],['medium','hard'],['hard','easy']];
for(const [i,pair] of pairs.entries())for(const reverse of [false,true]){
 const levels=reverse?[...pair].reverse():pair,seed=7123+i*491+(reverse?1:0),id='tournament-'+i+'-'+Number(reverse),m=newFixtureMatch(id,seed),start=performance.now();let plays=0,bids=0,advances=0;
 while(true){
  const v=m.project(0);
  if(v.phase==='match-complete'){assert.ok(v.winnerTeam===0||v.winnerTeam===1);assert.ok(Math.max(...v.scores)>=500);assert.notEqual(...v.scores);assert.equal(plays,52*v.completedHands);assert.equal(bids,4*v.completedHands);assert.equal(advances,v.completedHands-1);
   for(const l of levels)aggregate[l].matches++;aggregate[levels[v.winnerTeam]].wins++;
   const row={seed,levels,hands:v.completedHands,scores:v.scores,bags:v.bags,winnerTeam:v.winnerTeam,winnerLevel:levels[v.winnerTeam],plays,bids,advances,elapsedMs:Math.round(performance.now()-start)};records.push(row);console.log('SP-5 tournament',JSON.stringify(row));break;}
  assert.ok(v.handNumber<=100,'seeded match exceeded qualification bound');
  if(v.canAdvance){m.advance(id,v.version);advances++;continue;}
  const s=v.active.turn,level=levels[s%2],x=spadesAIInput(m.project(s),s),t=performance.now(),r=decideSpadesAI(x,level),ms=performance.now()-t,c=r.command,stats=aggregate[level];
  assert.equal(c.seat,s);assert.ok(x.legal.includes(c.type==='bid'?c.bid:c.card));assert.ok(r.diagnostics.rolloutPlays<=SPADES_AI_LIMITS.maxRolloutPlays);assert.ok(r.diagnostics.worlds<=SPADES_AI_LIMITS.worlds);if(level==='hard')assert.ok(r.diagnostics.worlds>0);
  stats.worlds+=r.diagnostics.worlds;stats.rolloutPlays+=r.diagnostics.rolloutPlays;stats.maxRolloutPlays=Math.max(stats.maxRolloutPlays,r.diagnostics.rolloutPlays);stats.maxDecisionMs=Math.max(stats.maxDecisionMs,ms);
  if(c.type==='bid'){m.bid(id,v.version,s,c.bid);bids++;stats.bids++;if(c.bid===0)stats.nilBids++;}else{m.play(id,v.version,s,c.card);plays++;stats.cardPlays++;}
  const after=m.project(0);if(after.phase==='hand-complete'||after.phase==='match-complete'){const review=after.lastReview;for(let t=0;t<2;t++){const z=aggregate[levels[t]],bid=review.bids[t]+review.bids[t+2],positive=[t,t+2].reduce((n,i)=>n+(review.bids[i]>0?review.taken[i]:0),0);z.contractBids+=bid;z.positiveTricks+=positive;z[positive>=bid?'madeContracts':'setContracts']++;}}
 }
}
assert.equal(records.length,6);const hardVsOthers=records.filter(r=>r.levels.includes('hard'));assert.ok(hardVsOthers.filter(r=>r.winnerLevel==='hard').length>=3,'Hard should win most of the fixed corrective matches');const mediumVsEasy=records.filter(r=>r.levels.includes('medium')&&r.levels.includes('easy'));assert.ok(mediumVsEasy.some(r=>r.winnerLevel==='medium'),'Medium must improve over original 0/2 against Easy');for(const l of SPADES_DIFFICULTIES){assert.equal(aggregate[l].matches,4);assert.ok(aggregate[l].cardPlays>0);}
assert.equal(aggregate.easy.rolloutPlays,0);assert.equal(aggregate.medium.rolloutPlays,0);assert.ok(aggregate.hard.rolloutPlays>0);
writeFileSync(process.argv[2],JSON.stringify({status:'PASS',records,aggregate,limits:SPADES_AI_LIMITS},null,2)+'\n');
