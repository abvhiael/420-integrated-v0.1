import test from 'node:test';
import {readFileSync} from 'node:fs';
import * as E from './engine.mjs';
const read=p=>JSON.parse(readFileSync(new URL(p,import.meta.url),'utf8'));
function qualify(E,profile,fixtures,vectors){
 let assertions=0;const eq=(a,b,label="")=>{if(E.canonical(a)!==E.canonical(b))throw Error("FAIL "+label+" "+JSON.stringify({actual:a,expected:b}));assertions++;};
 const throws=(f,code)=>{let error;try{f()}catch(e){error=e;}eq(error?.code,code,"rejection");};
 const ranks=["K","A","2","3","4","5","6","7","8","9"];
 const cards=rs=>rs.map((r,i)=>E.card("shoe-1",i,"S",r));
 const oracle=(p,b,t)=>b<3||b===3&&t!==8||b===4&&t>=2&&t<=7||b===5&&t>=4&&t<=7||b===6&&(t===6||t===7);
 const reference=rs=>{let vals=rs.map(r=>profile.deck.points[r]),p=[vals[0],vals[2]],b=[vals[1],vals[3]],i=4;const total=h=>h.reduce((a,v)=>a+v,0)%10;let pt=total(p),bt=total(b),natural=pt>=8||bt>=8;if(!natural){if(pt<=5){p.push(vals[i++]);if(oracle(pt,bt,p[2]))b.push(vals[i++]);}else if(bt<=5)b.push(vals[i++]);}let a=total(p),z=total(b);return{player:p,banker:b,result:{playerTotal:a,bankerTotal:z,outcome:a>z?"PLAYER":a<z?"BANKER":"TIE",natural,cardsDealt:i},consumed:i};};
 eq(E.VERSION,profile.id);eq(E.SUITS,profile.deck.suits);eq(E.RANKS,profile.deck.ranks);eq(E.POINTS,profile.deck.points);eq(E.MATRIX,profile.rules.bankerDrawByPlayerThird);
 for(const r of E.RANKS)eq(E.cardValue(r),profile.deck.points[r],r);
 const ids=new Set();for(let copy=0;copy<8;copy++)for(const suit of E.SUITS)for(const r of E.RANKS)ids.add(E.cardId(E.card("shoe-1",copy,suit,r)));eq(ids.size,416);
 for(let a=0;a<10;a++)for(let b=0;b<10;b++){eq(E.handTotal(cards([ranks[a],ranks[b]])),(a+b)%10);eq(E.isNatural(a,b),a>=8||b>=8);eq(E.playerDraws(a,b),a<=5&&b<8);eq(E.outcome(a,b),a>b?"PLAYER":a<b?"BANKER":"TIE");}
 for(const v of fixtures.bankerMatrix)eq(E.bankerDraws(v.banker,v.playerThird),v.draw);
 for(let b=0;b<10;b++)eq(E.bankerDraws(b,null),b<=5);
 for(let a=0;a<10;a++)for(let b=0;b<10;b++)for(let c=0;c<10;c++)eq(E.handTotal(cards([ranks[a],ranks[b],ranks[c]])),(a+b+c)%10);
 let rounds=0,counts={PLAYER:0,BANKER:0,TIE:0,natural:0,four:0,five:0,six:0};
 for(let p=0;p<10;p++)for(let b=0;b<10;b++)for(let t=0;t<10;t++)for(let u=0;u<10;u++){
   const rs=[ranks[p],ranks[b],"K","K",ranks[t],ranks[u]],v=reference(rs);const {state:s,consumed}=E.dealRound("r","shoe-1",cards(rs));
   eq(s.result,v.result);eq(s.player.map(c=>E.cardValue(c.rank)),v.player);eq(s.banker.map(c=>E.cardValue(c.rank)),v.banker);eq(consumed,v.consumed);
   eq(s.phase,"RESOLVED");eq(s.events.map(e=>e.type),v.result.natural?["LOCK","INITIAL_DEAL","CHECK_NATURAL","RESOLVE"]:["LOCK","INITIAL_DEAL","CHECK_NATURAL","PLAYER_STEP","BANKER_STEP","RESOLVE"]);
   rounds++;counts[s.result.outcome]++;if(s.natural)counts.natural++;counts[["four","five","six"][consumed-4]]++;
 }
 for(const v of fixtures.rounds){const {state:s,consumed}=E.dealRound("r","shoe-1",cards(v.shoe));eq(s.player.map(c=>E.cardValue(c.rank)),v.player);eq(s.banker.map(c=>E.cardValue(c.rank)),v.banker);eq(s.result.outcome,v.outcome);eq(s.natural,v.natural);eq(consumed,v.shoe.length);eq(E.replayRound(s.roundId,s.shoeId,s.events),s);}
 for(const v of vectors.cases){const {state:s,consumed}=E.dealRound(v.roundId,v.shoeId,v.cards);eq(s.result,v.expected.result);eq(s.player,v.expected.player);eq(s.banker,v.expected.banker);eq(consumed,v.expected.consumed);eq(s.events,v.events);eq(E.replayRound(s.roundId,s.shoeId,JSON.parse(JSON.stringify(v.events))),s);eq(E.validateRound(JSON.parse(JSON.stringify(s))),s);eq(Object.hasOwn(E.projectRound(s),"events"),false);}
 const s=E.newRound("r","shoe-1"),cmd=(s,t,p={},id="c"+s.revision)=>E.command(s,t,id,p);
 throws(()=>E.card("shoe-1",8,"S","A"),"INVALID_COPY");throws(()=>E.card("shoe-1",0,"X","A"),"INVALID_SUIT");throws(()=>E.cardValue("joker"),"INVALID_RANK");throws(()=>E.cardValue("toString"),"INVALID_RANK");throws(()=>E.handTotal([{},{}]),"INVALID_CARD");throws(()=>E.handTotal(cards(["A","A","A","A"])),"INVALID_HAND");
 throws(()=>E.applyRound(s,cmd(s,"RESOLVE")),"INVALID_PHASE");throws(()=>E.applyRound(s,{...cmd(s,"LOCK"),outcome:"BANKER"}),"INVALID_COMMAND");throws(()=>E.applyRound(s,{...cmd(s,"LOCK"),expectedRevision:1}),"INVALID_COMMAND_CONTEXT");throws(()=>E.applyRound(s,{...cmd(s,"LOCK"),roundId:"other"}),"INVALID_COMMAND_CONTEXT");
 const locked=E.applyRound(s,cmd(s,"LOCK"));eq(s.phase,"OPEN");eq(locked.phase,"LOCKED");throws(()=>E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:cards(["A","2","3"])})),"INVALID_INITIAL_DEAL");
 const dup=cards(["A","2","3","4"]);dup[3]=dup[0];throws(()=>E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:dup})),"DUPLICATE_CARD");
 const mixed=cards(["A","2","3","4"]);mixed[0]=E.card("shoe-2",0,"S","A");throws(()=>E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:mixed})),"WRONG_SHOE");throws(()=>E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:cards(["A","2","3","4"])},"c0")),"DUPLICATE_COMMAND");
 const initial=E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:cards(["7","K","2","7"])}));const nat=E.applyRound(initial,cmd(initial,"CHECK_NATURAL"));throws(()=>E.applyRound(nat,cmd(nat,"PLAYER_STEP",{card:null})),"NATURAL_STANDS");const resolved=E.applyRound(nat,cmd(nat,"RESOLVE"));const settled=E.applyRound(resolved,cmd(resolved,"SETTLEMENT_CONFIRMED"));const complete=E.applyRound(settled,cmd(settled,"COMPLETE"));eq(complete.phase,"COMPLETE");eq(E.replayRound("r","shoe-1",complete.events),complete);throws(()=>E.applyRound(complete,cmd(complete,"VOID",{reason:"x"})),"INVALID_PHASE");throws(()=>E.applyRound(settled,cmd(settled,"SETTLEMENT_CONFIRMED")),"INVALID_PHASE");
 const voided=E.applyRound(resolved,cmd(resolved,"VOID",{reason:"interrupted"}));eq(voided.phase,"VOID");eq(voided.result,null);throws(()=>E.applyRound(voided,cmd(voided,"COMPLETE")),"INVALID_PHASE");throws(()=>E.applyRound(s,cmd(s,"VOID",{reason:" "} )),"INVALID_VOID_REASON");
 const s2=E.applyRound(locked,cmd(locked,"INITIAL_DEAL",{cards:cards(["2","2","3","2"])}));const n2=E.applyRound(s2,cmd(s2,"CHECK_NATURAL"));throws(()=>E.applyRound(n2,cmd(n2,"PLAYER_STEP",{card:null})),"DRAW_DECISION_MISMATCH");throws(()=>E.dealRound("r","shoe-1",cards(["2","2","3","2"])),"INSUFFICIENT_CARDS");
 const drawn=E.applyRound(n2,cmd(n2,"PLAYER_STEP",{card:E.card("shoe-1",4,"S","6")}));throws(()=>E.applyRound(drawn,cmd(drawn,"BANKER_STEP",{card:null})),"DRAW_DECISION_MISMATCH");throws(()=>E.applyRound(drawn,cmd(drawn,"BANKER_STEP",{card:drawn.player[0]})),"DUPLICATE_CARD");throws(()=>E.validateRound({...resolved,result:{...resolved.result,outcome:"BANKER"}}),"INVALID_STATE");throws(()=>E.validateRound({...resolved,phase:"COMPLETE"}),"INVALID_STATE");
 eq(Object.isFrozen(resolved)&&Object.isFrozen(resolved.player)&&Object.isFrozen(resolved.events[0]),true);
 return {assertions,rounds,initialTotalPairs:100,bankerMatrixCases:fixtures.bankerMatrix.length,originalRoundFixtures:fixtures.rounds.length,parityCases:vectors.cases.length,outcomes:counts};
}
test('BAC-03 canonical rules, exhaustive outcomes, phase validation and replay',()=>{const report=qualify(E,read('../../docs/games/classics/baccarat/v1/profile.json'),read('../../docs/games/classics/baccarat/v1/fixtures.json'),read('./testdata/round-vectors.json'));console.log(JSON.stringify(report));});
