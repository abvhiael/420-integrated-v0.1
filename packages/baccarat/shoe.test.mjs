import test from 'node:test';
import {readFileSync} from 'node:fs';
import * as E from './engine.mjs';
import * as S from './shoe.mjs';
function qualify(S,E,profile){
 let assertions=0,rounds=0,restores=0,shoes=0,voids=0;const eq=(a,b,label="")=>{if(E.canonical(a)!==E.canonical(b))throw Error("FAIL "+label+" "+JSON.stringify({a,b}).slice(0,500));assertions++;};const yes=(a,label)=>eq(Boolean(a),true,label);const reject=(f,code)=>{let e;try{f()}catch(x){e=x;}eq(e?.code,code,"reject");};
 const checkInventory=s=>{const v=S.inventory(s),all=[...v.burned,...v.discarded,...v.current,...v.stock];eq(all.length,416);eq(new Set(all.map(E.cardId)).size,416);eq(all.map(E.cardId),s.order.map(E.cardId));eq(S.publicShoe(s).remaining,v.stock.length);};
 const recover=s=>{const t=S.restoreShoe(S.serializeShoe(s));eq(t,s);restores++;return t;};
 const advance=s=>S.advanceRound(s,s.active.roundId,s.active.revision);
 const resolve=(s,restore=false)=>{while(s.active.phase!=="RESOLVED"){s=advance(s);if(restore)s=recover(s);checkInventory(s);}return s;};
 const finish=s=>{let a=s.active;s=S.confirmSettlement(s,a.roundId,a.revision);a=s.active;s=S.completeRound(s,a.roundId,a.revision);rounds++;return s;};
 eq(S.SIZE,profile.deck.count);eq(S.CUT,profile.deck.cutRemaining);eq(S.standardDeck("test").length,52);eq(S.eightDeck("test").length,416);eq(new Set(S.eightDeck("test").map(E.cardId)).size,416);
 for(const r of E.RANKS){eq(S.burnAdditional(r),profile.deck.burn.additionalCountByRank[r]);const deck=[...S.eightDeck("burn:shoe:1")],i=deck.findIndex(c=>c.rank===r);[deck[0],deck[i]]=[deck[i],deck[0]];const s=S.createOrderedFixture("burn",deck);eq(s.burnCount,1+profile.deck.burn.additionalCountByRank[r]);eq(s.cursor,s.burnCount);eq(S.publicShoe(s).burnCard.rank,r);checkInventory(s);}
 let samples=[4294967295,4294967294,5],draws=0;eq(S.uniformIndex(3,()=>samples[draws++]),2);eq(draws,2);reject(()=>S.uniformIndex(0,()=>1),"INVALID_ENTROPY");reject(()=>S.uniformIndex(3,()=>-1),"INVALID_ENTROPY");reject(()=>S.uniformIndex(3,()=>4294967295),"ENTROPY_REJECTION_LIMIT");
 // Check both valid index boundaries for every Fisher-Yates draw size.
 let pairCount=0;for(let n=2;n<=416;n++){eq(S.uniformIndex(n,()=>0),0);eq(S.uniformIndex(n,()=>n-1),n-1);pairCount+=2;}
 const a=S.createSeededFixture("replay",123),b=S.createSeededFixture("replay",123),c=S.createSeededFixture("replay",124);eq(a,b);yes(E.canonical(a.order)!==E.canonical(c.order),"seed variation");checkInventory(a);recover(a);reject(()=>S.createSeededFixture("replay",-1),"INVALID_FIXTURE_SEED");reject(()=>S.restoreShoe("{"),"INVALID_SHOE_SNAPSHOT");
 const actual=typeof globalThis.crypto?.getRandomValues==="function";if(actual){const r=S.createShoe("secure");checkInventory(r);yes(E.canonical(r.order)!==E.canonical(S.eightDeck("secure:shoe:1")),"secure permutation");}
 // Crafted initial values at the exact head following burn; source cards remain unique.
 const fixture=(name,ranks)=>{const deck=[...S.eightDeck(name+":shoe:1")];const take=rank=>deck.splice(deck.findIndex(c=>c.rank===rank),1)[0];const prefix=[take("A"),take("K"),...ranks.map(take)];return S.createOrderedFixture(name,[...prefix,...deck]);};
 for(const [i,rs] of [["7","K","2","7"],["4","3","2","2","9"],["2","2","3","2","6","4"]].entries()){
   let s=fixture("order"+i,rs);const expected=E.dealRound("order"+i+":round:1",s.shoeId,s.order.slice(s.cursor,s.cursor+6));
   s=S.beginFixtureRound(s,0);s=resolve(s,true);eq(s.active.result,expected.state.result);eq(s.active.player,expected.state.player);eq(s.active.banker,expected.state.banker);eq(s.cursor,s.burnCount+expected.consumed);s=finish(s);checkInventory(s);recover(s);
 }
 // Exercise complete shoes, including cut crossing and one final round.
 let cutCrossings=0,finalRounds=0,autoReplacements=0;
 for(let seed=0;seed<12;seed++){
   let s=S.createSeededFixture("table"+seed,seed);shoes++;
   for(let generation=1;generation<=2;generation++){
     let count=0;while(s.cut!=="REPLACE"){
       const prior=s.cut,start=s.cursor,oldId=s.shoeId;
       s=S.beginFixtureRound(s,seed+100);eq(s.shoeId,oldId);yes(416-start>=6,"minimum stock");
       const expected=E.dealRound(s.active.roundId,s.shoeId,s.order.slice(start,start+6));
       s=resolve(s);eq(s.active.result,expected.state.result);eq(s.cursor-start,expected.consumed);
       s=finish(s);checkInventory(s);if(count%19===0)s=recover(s);
       if(prior==="BEFORE"&&416-s.cursor<=14){cutCrossings++;eq(s.cut,416-s.cursor<6?"REPLACE":"FINAL_PENDING");}
       if(prior==="FINAL_PENDING"){finalRounds++;eq(s.cut,"REPLACE");}count++;yes(count<=104,"finite shoe");
     }
     if(generation===1){const old=s,seq=s.firstRound+s.completed.length;s=S.beginFixtureRound(s,seed+500);autoReplacements++;shoes++;eq(s.generation,old.generation+1);eq(s.firstRound,seq);eq(s.completed.length,0);eq(s.active.roundId,"table"+seed+":round:"+seq);yes(s.shoeId!==old.shoeId);checkInventory(s);s=finish(resolve(s));}
   }
   if(seed===0&&actual){const old=s;const replacement=S.beginRound(s);eq(replacement.generation,old.generation+1);eq(replacement.firstRound,old.firstRound+old.completed.length);checkInventory(replacement);recover(replacement);}
 }
 // Recovery and confidentiality at every phase, including void with consumed cards.
 let s=fixture("private",["2","2","3","2","6","4"]);s=S.beginFixtureRound(s,7);
 reject(()=>S.beginRound(s),"ROUND_IN_PROGRESS");reject(()=>S.advanceRound(s,s.active.roundId,1),"STALE_ROUND");reject(()=>S.confirmSettlement(s,s.active.roundId,0),"INVALID_SETTLEMENT_PHASE");
 for(let i=0;i<3;i++)s=advance(s);s=recover(s);const pub=S.publicShoe(s);
 eq(Object.keys(pub).sort(),["version","generation","remaining","burnCount","burnCard","cutReached","finalRound","replacementPending","completedRounds","round"].sort());
 eq(Object.keys(pub.round).sort(),["roundId","phase","revision","player","banker","result"].sort());for(const c of [...pub.round.player,...pub.round.banker,pub.burnCard])eq(Object.keys(c).sort(),["rank","suit"]);
 const serial=JSON.stringify(pub);for(const key of ["order","stock","discarded","events","copy","shoeId","seed","cursor"])yes(!serial.includes('"'+key+'"'),"public field "+key);
 const tamper=()=>JSON.parse(S.serializeShoe(s));let t=tamper();t.cursor++;reject(()=>S.validateShoe(t),"INVALID_SHOE_CURSOR");t=tamper();t.order[415]=t.order[414];reject(()=>S.validateShoe(t),"INVALID_SHOE_ORDER");t=tamper();[t.order[t.burnCount],t.order[t.burnCount+1]]=[t.order[t.burnCount+1],t.order[t.burnCount]];reject(()=>S.validateShoe(t),"INVALID_SHOE_DEAL");t=tamper();t.cut="REPLACE";reject(()=>S.validateShoe(t),"INVALID_SHOE_CURSOR");t=tamper();t.unexpected=true;reject(()=>S.validateShoe(t),"INVALID_SHOE_STATE");t=tamper();t.active.player[0].rank="9";reject(()=>S.validateShoe(t),"INVALID_STATE");
 const hidden=tamper();[hidden.order[414],hidden.order[415]]=[hidden.order[415],hidden.order[414]];eq(S.publicShoe(S.validateShoe(hidden)),pub,"future permutation invisible");
 const before=s.cursor;s=S.voidRound(s,s.active.roundId,s.active.revision,"interrupted");voids++;eq(s.active,null);eq(s.cursor,before);eq(s.completed.at(-1).phase,"VOID");checkInventory(s);recover(s);
 s=S.beginFixtureRound(s,2);s=resolve(s);s=S.confirmSettlement(s,s.active.roundId,s.active.revision);reject(()=>S.voidRound(s,s.active.roundId,s.active.revision,"late"),"INVALID_PHASE");s=recover(s);s=S.completeRound(s,s.active.roundId,s.active.revision);checkInventory(s);
 // Repeated pre-deal voids consume no cards and remain recoverable.
 let empty=S.createSeededFixture("void-history",3);const emptyCursor=empty.cursor;for(let i=0;i<417;i++){empty=S.beginFixtureRound(empty,3);empty=S.voidRound(empty,empty.active.roundId,empty.active.revision,"cancelled before deal");}eq(empty.cursor,emptyCursor);eq(empty.completed.length,417);recover(empty);checkInventory(empty);
 return {assertions,rounds,restores,shoes,cutCrossings,finalRounds,autoReplacements,voids,uniformIndexBoundaryChecks:pairCount,secureEntropyTested:actual};
}
test('BAC-04 complete shoe lifecycle, conservation, cut, recovery and confidentiality',()=>{const p=JSON.parse(readFileSync(new URL('../../docs/games/classics/baccarat/v1/profile.json',import.meta.url),'utf8'));const result=qualify(S,E,p);if(!result.secureEntropyTested)throw Error('secure entropy not qualified');console.log(JSON.stringify(result));});
