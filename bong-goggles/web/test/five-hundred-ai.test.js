import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {newFixtureMatch,fixtureDeck,newMatchFromDeck,canonicalDeck,contractPoints,legalCards} from '../core/five-hundred-engine.js';
import {chooseComputerCommand,DIFFICULTIES} from '../core/five-hundred-ai.js';
const cases=JSON.parse(readFileSync(new URL('../../../packages/fivehundred/testdata/fh02-vectors.json',import.meta.url))).cases;
const rngFrom=seed=>{let x=seed||1;return()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)/4294967296;};};
const metrics={matches:0,commands:0,hands:0,redeals:0,forcedContracts:0,phases:{},nominations:0,policyDifferences:{easyMedium:0,mediumHard:0},levels:{}};
function validate(m,s,c){
 assert.equal(c.version,s.version);assert.equal(c.seat,s.turn);
 const v=m.project(s.turn);assert.ok(!('hands' in v)&&!('kitty' in v)&&!('discards' in v));
 if(s.phase==='bidding'){assert.equal(c.kind,'bid');assert.ok(v.legalBids.includes(c.contract));}
 else if(s.phase==='playing'){assert.equal(c.kind,'play');assert.ok(v.legalCards.some(x=>x.card===c.card&&x.nominate===c.nominate));}
 else if(s.phase==='nullo-exchange'){assert.equal(c.kind,'exchange');assert.ok(v.hand.includes(c.card));}
 else if(s.phase==='kitty-discard'||s.phase==='nullo-discard'){assert.equal(c.kind,'discard');assert.equal(c.cards.length,s.phase==='kitty-discard'?6:1);assert.equal(new Set(c.cards).size,c.cards.length);assert.ok(c.cards.every(x=>v.hand.includes(x)));}
 else {assert.equal(s.phase,'hand-complete');assert.equal(c.kind,'advance');}
}
function step(m,s,c){validate(m,s,c);metrics.commands++;metrics.phases[s.phase]=(metrics.phases[s.phase]||0)+1;if(c.nominate)metrics.nominations++;const next=m.apply(c);assert.equal(next.version,s.version+1);if(next.completedHands>s.completedHands){metrics.hands++;assert.ok(next.lastSettlement.points===contractPoints(next.lastSettlement.contract));}if(next.dealNumber>s.dealNumber&&s.phase==='bidding')metrics.redeals++;return next;}
test('FH-04 AI information boundary and deterministic noninterference',()=>{
 const d=fixtureDeck(42),dealer=0,m=newMatchFromDeck(dealer,d,()=>d),s=m.snapshot(),seat=s.turn;
 // Keep the acting seat's packet positions fixed; reverse every other hidden card.
 const keep=new Set([0,1,2,15,16,17,18,31,32,33]);const hidden=d.filter((_,i)=>!keep.has(i)).reverse();
 const alt=d.map((c,i)=>keep.has(i)?c:hidden.shift());
 const n=newMatchFromDeck(dealer,alt,()=>alt);
 assert.notDeepEqual(m.snapshot().hands,n.snapshot().hands);assert.deepEqual(m.project(seat),n.project(seat));
 for(const level of DIFFICULTIES){const view=m.project(seat);const original=structuredClone(view);assert.deepEqual(chooseComputerCommand(view,level,rngFrom(7)),chooseComputerCommand(n.project(seat),level,rngFrom(7)));assert.deepEqual(view,original);assert.throws(()=>chooseComputerCommand(s,level),/private table/);for(const key of ['hands','kitty','discards']){const trap={...view};Object.defineProperty(trap,key,{get(){throw Error('private read');}});assert.throws(()=>chooseComputerCommand(trap,level),/private table supplied/);}}
 assert.throws(()=>chooseComputerCommand(m.project(seat),'impossible'));
});
test('FH-04 all canonical contracts and Nullo exchange using all difficulty levels',()=>{
 for(const level of DIFFICULTIES)for(const v of cases.filter(x=>x.id.startsWith('contract-')||x.id==='nullo-success'||x.id==='nullo-failure')){
  const m=newFixtureMatch(v.seed,v.dealer,v.deck??fixtureDeck(v.seed)),rng=rngFrom(v.seed*9);let s=m.snapshot();
  for(let i=0;i<4;i++)s=step(m,s,{kind:'bid',version:s.version,seat:s.turn,contract:i===0?v.contract:'pass'});
  for(let i=0;i<50&&s.phase!=='hand-complete'&&s.phase!=='match-complete';i++)s=step(m,s,chooseComputerCommand(m.project(s.turn),level,rng));
  assert.equal(s.completedHands,1,level+' '+v.id);metrics.forcedContracts++;
 }
 assert.equal(metrics.forcedContracts,84);
});
test('FH-04 bounded automated matches and genuine difficulty differentiation',()=>{
 for(const level of DIFFICULTIES){const before=metrics.commands,priorHands=metrics.hands,priorRedeals=metrics.redeals;let won=0,loss=0,contractBids=0,passes=0;
  for(let seed=1;seed<=40;seed++){
   const m=newFixtureMatch(seed,seed%4),rng=rngFrom(seed*101);let s=m.snapshot();
   for(let i=0;i<3000&&s.phase!=='match-complete';i++){
    const v=m.project(s.turn);const commands=DIFFICULTIES.map(d=>chooseComputerCommand(v,d,rngFrom(seed*17+s.version+1)));
    if(JSON.stringify(commands[0])!==JSON.stringify(commands[1]))metrics.policyDifferences.easyMedium++;
    if(JSON.stringify(commands[1])!==JSON.stringify(commands[2]))metrics.policyDifferences.mediumHard++;
    const c=chooseComputerCommand(v,s.turn===0?'hard':level,s.turn===0?()=>.5:rng);
    if(c.kind==='bid'){if(c.contract==='pass')passes++;else contractBids++;}
    s=step(m,s,c);
   }
   assert.equal(s.phase,'match-complete',level+' seed '+seed);assert.ok(s.scores[s.winner]>=1000);assert.ok(s.scores[1-s.winner]<1000);if(s.winner===0)won++;else loss++;metrics.matches++;
  }
  assert.ok(contractBids>40&&passes>0);metrics.levels[level]={matches:40,commands:metrics.commands-before,hands:metrics.hands-priorHands,redeals:metrics.redeals-priorRedeals,contractBids,passes,humanTeamWins:won,opponentTeamWins:loss};
 }
 assert.equal(metrics.matches,120);assert.ok(metrics.policyDifferences.easyMedium>100);assert.ok(metrics.policyDifferences.mediumHard>100);for(const phase of ['bidding','playing','kitty-discard','nullo-exchange','nullo-discard','hand-complete'])assert.ok(metrics.phases[phase]>0,phase);assert.ok(metrics.nominations>0);
 if(process.env.FH04_METRICS)writeFileSync(process.env.FH04_METRICS,JSON.stringify(metrics,null,2)+'\n');
 console.log(JSON.stringify(metrics));
});
