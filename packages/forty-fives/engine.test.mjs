import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import * as E from './engine.mjs';
import { profile as P } from './profile.mjs';
const read=p=>JSON.parse(readFileSync(new URL(p,import.meta.url),'utf8'));
const F=read('../../docs/games/classics/45s/v1/fixtures.json');
function qualify(E,P,F){
  let checks=0;
  const eq=(a,b,msg)=>{if(JSON.stringify(a)!==JSON.stringify(b))throw new Error(msg+": "+JSON.stringify(a)+" != "+JSON.stringify(b));checks++;};
  const ok=(b,msg)=>{if(!b)throw Error(msg);checks++;};
  const rejects=(fn,msg)=>{let thrown=false;try{fn()}catch{thrown=true}ok(thrown,msg);};
  eq(E.deck,P.deck,"deck");
  for(const f of F.rankPartitions){eq(E.rankOrder(f.trump,f.trump),f.ordered,"trump rank");for(const [s,r] of Object.entries(f.plain))eq(E.rankOrder(s,f.trump),r,"plain rank");eq(new Set([f.ordered,...Object.values(f.plain)].flat()).size,52,"partition");}
  for(const f of F.seating){eq(E.seating(f.seats),f.teams,"teams");for(const packets of [[3,2],[2,3]]){const d=E.dealOrdered(P.deck,f.seats,0,packets);eq(d.stock.length-1,f.stockAfterReveal,"stock");ok(d.hands.every(h=>h.length===5),"hand size");eq(d.turned,P.deck[f.seats*5],"turned");}}
  for(const f of F.legal)eq(E.legalCards(f.hand,f.lead,f.trump,f.options),f.expected,f.id);
  for(const f of F.tricks)eq(E.trickWinner(f.plays,f.trump),f.expected,f.id);
  for(const f of F.robbing)eq(E.robber(f.hands,f.turned,f.dealer,f.enabled??true),f.expectedSeat,"robber");
  for(const f of F.scoring)eq(E.handAwards(f.mode,f.counts,f.bonusSide,f.doubleSweep??false),f.expected,"score fixture");
  for(const f of F.endings)eq(E.settleScores(f.finish,f.before,f.award),{scores:f.expectedScores,winners:f.winners},"ending");
  eq(E.rankOrder("D","S",true)[0],"AD","ace high");eq(E.rankOrder("D","D",true),P.trumpOrder.D,"trump unaffected");
  rejects(()=>E.createGame({seed:1,seats:3,preset:"historic-majority"}),"majority invalid");
  rejects(()=>E.createGame({seed:1,options:{finish:"immediate"}}),"immediate invalid");
  rejects(()=>E.createGame({seed:1,options:{invalid:true}}),"unknown option");
  rejects(()=>E.createGame({seed:-1}),"invalid seed");
  rejects(()=>E.dealOrdered([...P.deck.slice(1),P.deck[1]],4,0),"duplicate deck");
  let games=0,actions=0,tricks=0,robs=0,declines=0,early=0,rotations=0,bonus=0,noBonus=0;
  const variants=[{}, {scoring:"tricks",finish:"immediate"}, {scoring:"trick-bonus",finish:"exact",aceHigh:true}, {scoring:"tricks",doubleSweep:true,dealPackets:[2,3],robbing:false,renege:false,voluntaryTrump:false}, {scoring:"majority"}, {scoring:"difference"}];
  const vectors=[];
  for(const {seats} of P.configurations)for(let v=0;v<variants.length;v++){
    if(v>=4&&new Set(E.seating(seats)).size!==2)continue;
    for(let seed=0;seed<12;seed++){
      let s=E.createGame({seed:seed+100*v+1000*seats,seats,options:variants[v]});
      const initial=s, before=JSON.stringify(s), action=E.legalActions(s)[0];
      rejects(()=>E.dispatch(s,{...action,revision:1}),"stale");rejects(()=>E.dispatch(s,{...action,seat:(s.active+1)%seats}),"out of turn");
      rejects(()=>E.dispatch(JSON.parse(before),action),"forged state");eq(JSON.stringify(s),before,"atomic rejection");
      let steps=0,rng=(seed+1)>>>0;
      while(s.phase!=="complete"&&steps<10000){
        const choices=E.legalActions(s);ok(choices.length>0,"available commands");
        const r=E.randomBelow(rng,choices.length);rng=r.state;
        const chosen=choices[r.value],old=s,oldJSON=JSON.stringify(s);
        if(s.phase==="trick"){
          rejects(()=>E.dispatch(s,{...chosen,card:s.stock[0]??"invalid"}),"unowned card");
          const illegal=s.hands[s.active].find(c=>!choices.some(x=>x.card===c));if(illegal)rejects(()=>E.dispatch(s,{...chosen,card:illegal}),"illegal follow");
        }
        s=E.dispatch(s,chosen);actions++;steps++;
        eq(JSON.stringify(old),oldJSON,"immutable state");ok(E.assertState(s),"invariants");
        rejects(()=>E.dispatch(s,chosen),"duplicate command");
        if(chosen.type==="rob"){robs++;eq(s.hands[chosen.seat].length,5,"rob size");eq(s.dead[0],chosen.card,"discard");ok(!s.stock.includes(s.turned),"reveal removed");}
        if(chosen.type==="decline")declines++;
        if(chosen.type==="next-hand"){rotations++;eq(s.dealer,(old.dealer+1)%seats,"dealer rotation");}
        for(const e of s.events){if(e.type==="trick")tricks++;if(e.type==="highest-trump")bonus++;if(e.type==="score"&&oMode(s)==="trick-bonus"&&!s.events.some(x=>x.type==="highest-trump"))noBonus++;}
      }
      ok(s.phase==="complete","bounded game completion");games++;
      if(s.tricks.length<5)early++;
      eq(E.replay(E.exportReplay(s)),s,"full deterministic replay");
      rejects(()=>E.dispatch(s,{type:"deal",seat:0,revision:s.revision}),"terminal immutable");
      const next=E.dispatch(s,{type:"rematch",seat:0,revision:s.revision,seed:(initial.config.seed+1)>>>0});
      eq(next.phase,"setup","rematch phase");ok(next.scores.every(x=>x===0)&&next.history.length===0,"rematch reset");
      if(seed===0)vectors.push({config:initial.config,firstDealer:initial.dealer,firstShuffle:E.shuffle(initial.rng).cards,actionCount:s.revision,finalScores:s.scores,winners:s.winners,finalDealer:s.dealer,handCount:s.handNo});
    }
  }
  function oMode(s){return s.config.options.scoring;}
  ok(robs>0&&declines>0&&early>0&&rotations>0&&bonus>0,"scenario coverage");
  return {checks,games,actions,tricks,robs,declines,early,rotations,bonus,noBonus,vectors};
}
test('canonical profile and full deterministic qualification',()=>{assert.deepEqual(P,read('../../docs/games/classics/45s/v1/profile.json'));const q=qualify(E,P,F);assert.deepEqual(q.vectors,read('./replay-vectors.json').vectors);console.log(JSON.stringify({...q,vectors:q.vectors.length}));});

test('explicit cross-runtime replay records and checkpoints',()=>{
  const {traces}=read('./replay-traces.json');
  assert.equal(traces.length,7);
  for(const trace of traces){
    let s=E.createGame(trace.record.config),index=0;
    assert.equal(s.dealer,trace.firstDealer);
    assert.deepEqual(E.shuffle(s.rng).cards,trace.firstShuffle);
    for(const action of trace.record.actions){
      s=E.dispatch(s,action);
      if(s.events.some(x=>x.type==='dealt'||x.type==='score'||x.type==='complete')){
        const {revision,phase,handNo,dealer,active,trump,turned,scores,events}=s;
        assert.deepEqual({revision,phase,handNo,dealer,active,trump,turned,scores,events},trace.checkpoints[index++]);
      }
    }
    assert.equal(index,trace.checkpoints.length);
    const {history,config,...actual}=s;
    assert.deepEqual(actual,trace.expected);
    assert.deepEqual(E.replay(trace.record),s);
  }
});
test('authoritative boundary, immutable profile, and scoring invariants',()=>{
  const s=E.createGame({seed:123,seats:4});
  const action=E.legalActions(s)[0];
  assert.ok(Object.isFrozen(P)&&Object.isFrozen(P.defaults)&&Object.isFrozen(P.trumpOrder.D));
  assert.throws(()=>{P.defaults.robbing=false;},TypeError);
  assert.throws(()=>E.dispatch(s,Object.create(action)));
  assert.throws(()=>E.dispatch(s,{...action,type:['deal']}));
  assert.throws(()=>E.createGame({seed:123,preset:['atlantic']}));
  assert.throws(()=>E.replay(Object.create(E.exportReplay(s))));
  assert.throws(()=>E.replay({...E.exportReplay(s),get actions(){return [];}}));
  assert.throws(()=>E.dispatch(s,{...action,card:'AC'}));
  assert.throws(()=>E.dispatch(s,{type:'deal',seat:action.seat}));
  assert.throws(()=>E.dispatch(s,{...action,get revision(){return s.revision;}}));
  assert.throws(()=>E.dispatch(s,{...action,type:'next-hand'}));
  const dealt=E.dispatch(s,action);
  assert.throws(()=>E.dispatch(dealt,{...action,revision:dealt.revision,seat:dealt.active}));
  const duplicate=JSON.parse(JSON.stringify(dealt));
  duplicate.stock[0]=duplicate.hands[0][0];
  assert.throws(()=>E.assertState(duplicate));
  assert.throws(()=>E.dispatch(duplicate,E.legalActions(dealt)[0]));
  const tr=read('./replay-traces.json').traces[0];
  const complete=E.replay(tr.record);
  const repeated=JSON.parse(JSON.stringify(complete));repeated.ledger.push(repeated.ledger[0]);
  assert.throws(()=>E.assertState(repeated));
  const wrong=JSON.parse(JSON.stringify(complete));wrong.ledger.at(-1).key+=':again';
  assert.throws(()=>E.assertState(wrong));
  const tampered=JSON.parse(JSON.stringify(tr.record));tampered.actions[1].revision=0;
  assert.throws(()=>E.replay(tampered));
  const old=JSON.stringify(complete);
  const next=E.dispatch(complete,{type:'rematch',seat:0,revision:complete.revision,seed:tr.record.config.seed+1});
  assert.equal(next.phase,'setup');assert.equal(JSON.stringify(complete),old);
});
