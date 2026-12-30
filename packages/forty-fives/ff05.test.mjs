import assert from 'node:assert/strict';
import {test} from 'node:test';
import {readFileSync} from 'node:fs';
import * as E from './engine.mjs';
import * as A from './bot-observation.mjs';
import * as B from './bot-policy.mjs';
import * as T from './trick-bot-tools.mjs';
import {playBotTurn} from './bot.mjs';
function qualify(E,A,B,T,playBotTurn){
  const ok=(x,m)=>{if(!x)throw Error(m);},eq=(a,b,m)=>ok(JSON.stringify(a)===JSON.stringify(b),m),reject=(fn,m)=>{let bad=false;try{fn()}catch{bad=true}ok(bad,m);};
  const q={games:0,turns:0,robs:0,exchanges:0,refusals:0,reneges:0,partnerPreservations:0,bonusEvents:0,differentTurns:0,isolationChecks:0,inferenceChecks:0,exactGames:0,immediateGames:0,mixedGames:0,byDifficulty:{easy:0,standard:0,expert:0},mixedWins:{easy:0,standard:0,expert:0},outcomes:[]};
  function isolation(s,o,seed){
    const seat=s.active,hands=new Proxy(Array.from({length:s.config.seats},(_,i)=>i===seat?[...s.hands[i]]:null),{get(t,k){if(k===String(seat))return t[seat];throw Error("other hand read");}});
    const history=s.history.map(a=>new Proxy({...a},{get(t,k){if(k==="card"&&t.type==="rob"&&t.seat!==seat)throw Error("concealed discard read");return t[k];}}));
    const fields=["active","phase","hands","config","tricks","current","history","revision","teams","scores","trump","turned","dealer","handNo"];
    const guarded=new Proxy({...s,hands,history,config:new Proxy({seats:s.config.seats,options:s.config.options},{get(t,k){if(!["seats","options"].includes(k))throw Error("private config");return t[k];}})},{get(t,k){if(!fields.includes(k))throw Error("private state");return t[k];}});
    eq(A.observeForBot(guarded,seat),o,"guarded projection");
    const alt={...s,hands:s.hands.map(h=>[...h]),stock:[...s.stock],dead:[...s.dead],rng:(s.rng+1)>>>0,config:{...s.config,seed:(s.config.seed+1)>>>0}};
    const zones=[...alt.hands.filter((_,i)=>i!==seat),alt.stock,alt.dead],positions=zones.flatMap(h=>h.map((c,i)=>({h,i,c})).filter(x=>x.c!==s.turned));
    if(positions.length>1){const cards=positions.map(x=>x.c);positions.forEach((x,i)=>x.h[x.i]=cards[(i+1)%cards.length]);}
    alt.history=s.history.map(a=>a.type==="rob"&&a.seat!==seat?{...a,card:a.card==="AC"?"2C":"AC"}:a);
    const other=A.observeForBot(alt,seat);eq(other,o,"hidden-state permutation");
    for(const d of B.difficulties)eq(B.chooseBotAction(other,d,seed),B.chooseBotAction(o,d,seed),"hidden decision invariance");
    eq(Object.keys(o),["version","seat","seats","revision","phase","hand","teams","scores","options","trump","turned","dealer","handNo","tricks","current","remaining","exchange","legal"],"allowlist");
    ok(Object.isFrozen(o)&&Object.isFrozen(o.hand)&&Object.isFrozen(o.tricks),"immutable view");
    if(o.exchange&&o.exchange.seat!==seat)ok(!Object.hasOwn(o.exchange,"ownDiscard"),"discard concealed");
    q.isolationChecks++;
  }
  function game(config,levels,seed,mixed=false){
    let s=E.createGame(config),steps=0;const levelAt=i=>levels[i%levels.length];
    while(s.phase!=="complete"&&steps<6000){
      const actions=E.legalActions(s);
      if(["rob","trick"].includes(s.phase)){
        const o=A.observeForBot(s,s.active),level=levelAt(s.active);
        eq(o.remaining,s.hands.map(h=>h.length),"public counts");
        if(q.turns%7===0||s.phase==="rob")isolation(s,o,seed);
        const info=B.inferPublic(o);
        for(let i=0;i<s.hands.length;i++)if(i!==s.active)for(const c of s.hands[i]){
          ok(!info.excluded[i].has(c),"false public exclusion");const p=info.probability(c,[i]);ok(p>0&&p<=1&&Number.isFinite(p),"possible ownership");q.inferenceChecks++;
        }
        if(info.fixed)ok(s.hands[info.fixed.seat].includes(info.fixed.card),"known reveal");
        const decisions=B.difficulties.map(d=>B.chooseBotAction(o,d,seed));
        for(const d of decisions)ok(actions.some(a=>JSON.stringify(a)===JSON.stringify(d)),"illegal bot action");
        if(new Set(decisions.map(x=>x.type+":"+(x.card??""))).size>1)q.differentTurns++;
        const chosen=decisions[B.difficulties.indexOf(level)];eq(chosen,B.chooseBotAction(o,level,seed),"determinism");
        if(s.phase==="rob"){q.robs++;if(chosen.type==="rob")q.exchanges++;else q.refusals++;}
        else if(o.current.length){
          const lead=o.current[0].card,old=o.current[E.trickWinner(o.current.map(p=>p.card),o.trump,o.options.aceHigh)],cards=[...o.current.map(p=>p.card),chosen.card];
          if(E.effectiveSuit(lead,o.trump)===o.trump&&E.effectiveSuit(chosen.card,o.trump)!==o.trump&&o.hand.some(c=>E.effectiveSuit(c,o.trump)===o.trump))q.reneges++;
          if(level!=="easy"&&o.teams[old.seat]===o.teams[o.seat]&&E.trickWinner(cards,o.trump,o.options.aceHigh)===o.current.indexOf(old)&&o.legal.some(c=>E.trickWinner([...o.current.map(p=>p.card),c],o.trump,o.options.aceHigh)===o.current.length))q.partnerPreservations++;
        }
        const old=s;s=playBotTurn(s,level,seed);eq(s.history.at(-1),chosen,"authority adapter");ok(s!==old&&Object.isFrozen(old),"immutable state");q.turns++;q.byDifficulty[level]++;
      }else s=E.dispatch(s,actions[0]);
      if(s.events.some(e=>e.type==="highest-trump"))q.bonusEvents++;
      ok(E.assertState(s),"state invariant");steps++;
    }
    ok(s.phase==="complete","match did not finish");eq(E.replay(E.exportReplay(s)),s,"replay");
    q.games++;if(config.options?.finish==="exact")q.exactGames++;if(config.options?.finish==="immediate")q.immediateGames++;
    if(mixed){q.mixedGames++;for(const w of s.winners)q.mixedWins[levelAt(s.teams.indexOf(w))]++;}
    q.outcomes.push({config,levels,seed,steps,scores:s.scores,winners:s.winners});
  }
  for(const d of B.difficulties)for(const seats of [2,3,4,5,6,8,10])for(let i=0;i<4;i++){
    const options=i===0?{}:i===1?{scoring:"tricks",finish:"immediate"}:i===2?{scoring:"trick-bonus",finish:"exact",aceHigh:true}:{scoring:"tricks",robbing:false,renege:false,voluntaryTrump:false,dealPackets:[2,3],doubleSweep:true};
    game({seed:20000+seats*100+i,seats,options},[d],i);
  }
  for(const seats of [2,4,6])for(let i=0;i<4;i++)game({seed:31000+seats*100+i,seats,options:{scoring:i<2?"majority":"difference"}},i%2?["expert","standard"]:["standard","expert"],i,true);
  const o={version:1,seat:2,seats:4,revision:9,phase:"trick",hand:["5S","2D"],teams:[0,1,0,1],scores:[10,10],options:{...E.optionsFor(4)},trump:"S",turned:"9S",dealer:3,handNo:1,tricks:[],current:[{seat:0,card:"JS"},{seat:1,card:"7S"}],remaining:[4,4,2,5],exchange:null,legal:["5S","2D"]};
  eq(E.legalCards(o.hand,"JS","S",o.options),o.legal,"renege permitted");
  for(const d of ["standard","expert"])eq(B.chooseBotAction(o,d,0).card,"2D","preserve partner/protected trump");
  for(const d of B.difficulties)eq(B.chooseBotAction({...o,hand:["AH","2D"],legal:["AH"]},d,0).card,"AH","forced trump");
  const refuse={...o,seat:0,phase:"rob",hand:["5S","JS","AH","AS","KS"],turned:"10S",current:[],legal:[null,"5S","JS","AH","AS","KS"]};
  for(const d of B.difficulties)eq(B.chooseBotAction(refuse,d,0).type,"decline","inferior reveal refused");
  const exchange={...refuse,hand:["2D","JS","AH","AS","KS"],turned:"5S",legal:[null,"2D","JS","AH","AS","KS"]};
  for(const d of B.difficulties)eq(B.chooseBotAction(exchange,d,0).card,"2D","beneficial exchange");
  reject(()=>B.chooseBotAction(o,"invalid"),"bad difficulty");reject(()=>B.chooseBotAction(o,"expert",-1),"bad seed");reject(()=>A.observeForBot(E.createGame({seed:1}),0),"inactive view");
  eq(T.seatsAfter(3,4,1),[0,1],"generic seat order");eq(T.marginalOwnership("X",[1],[0,2,2],2,[new Set(),new Set(),new Set()],null,["X"]),1/3,"marginal");eq(T.probabilityAny([.5,.5]),.75,"risk");
  ok(q.games===96&&q.differentTurns>0&&q.isolationChecks>0&&q.inferenceChecks>0&&q.exchanges>0,"simulation coverage "+JSON.stringify({...q,outcomes:q.outcomes.length}));
  return q;
}
test('FF-05 complete bot matches, strategy and concealed information isolation',()=>{const expected=JSON.parse(readFileSync(new URL('./ff05-fixtures.json',import.meta.url),'utf8'));const actual=qualify(E,A,B,T,playBotTurn);assert.deepEqual(actual,expected.results);console.log(JSON.stringify({...actual,outcomes:actual.outcomes.length}));});
