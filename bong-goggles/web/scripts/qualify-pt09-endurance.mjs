import assert from 'node:assert/strict';
import {writeFileSync} from 'node:fs';
import {restoreGame,validateLedger,validateCardState} from '../core/potopoly-engine.js';
import {createLocalComputerMatch} from '../core/potopoly-computer.js';
const rng=seed=>()=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return seed>>>0;};
const die=next=>{let x;do{x=next();}while(x>=4294967292);return 1+x%6;};
const levels=['Easy','Medium','Hard'],outcomes=[],counts={},byLevel={Easy:{wins:0,commands:0},Medium:{wins:0,commands:0},Hard:{wins:0,commands:0}};let maxAuction=0,maxRound=0,total=0;
const cases=[];for(let n=2;n<=6;n++)for(let variant=0;variant<3;variant++)cases.push({n,seed:17+n*131+variant*997,levels:Array.from({length:n},(_,i)=>levels[(i+variant)%3])});
for(let i=0;i<3;i++)cases.push({n:4,seed:8131+i*997,levels:Array(4).fill(levels[i])});
for(const [id,c] of cases.entries()){
 const next=rng(c.seed^0x9e3779b9),match=createLocalComputerMatch(c.levels,{seed:c.seed,matchId:'pt09-'+id,rollDice:()=>[die(next),die(next)]});
 let s=match.snapshot,steps=0,auction=0,roundSteps=0,round=s.round,trade=0;
 while(s.phase!=='complete'&&steps<18000){
  const prior=s,x=match.step();assert.equal(x.status,'committed');s=x.state;steps++;total++;assert.equal(s.seq,prior.seq+1);
  const k=x.command.kind;counts[k]=(counts[k]||0)+1;byLevel[c.levels[x.command.actor]].commands++;
  assert.ok(s.players.every(p=>Number.isSafeInteger(p.cash)&&p.cash>=0));
  if(prior.phase==='auction'){auction++;maxAuction=Math.max(maxAuction,auction);assert.ok(auction<=240,'auction stalled');}else auction=0;
  if(s.trade.from>=0){trade++;assert.ok(trade===1,'negotiation stalled');}else trade=0;
  if(s.round!==round){round=s.round;roundSteps=0;}else roundSteps++;maxRound=Math.max(maxRound,roundSteps);assert.ok(roundSteps<=500,'turn stalled');
  if(steps%100===0){restoreGame(s);validateLedger(s);validateCardState(s);}
 }
 const result={id,seats:c.n,seed:c.seed,levels:c.levels,commands:steps,phase:s.phase,winner:s.winner,round:s.round,jackpot:s.pot};outcomes.push(result);console.log(JSON.stringify(result));
 assert.equal(s.phase,'complete','match exceeded bound '+JSON.stringify(result));assert.equal(s.players.filter(p=>!p.bankrupt).length,1);assert.equal(s.players[s.winner].bankrupt,false);assert.equal(match.step().status,'complete');byLevel[c.levels[s.winner]].wins++;
 restoreGame(s);validateLedger(s);validateCardState(s);
}
for(const k of ['buy','auction','bid','pass','offer-trade','accept-trade','cancel-trade','develop','mortgage','unmortgage','sell-development','settle','bankrupt','draw-card','roll','end'])assert.ok(counts[k]>0,'uncovered '+k);
const result={status:'PASS',matches:outcomes.length,commands:total,maxAuction,maxRound,counts,byLevel,outcomes};console.log(JSON.stringify(result));if(process.env.PT09_EVIDENCE)writeFileSync(process.env.PT09_EVIDENCE+'/ENDURANCE.json',JSON.stringify(result,null,2)+'\n');
