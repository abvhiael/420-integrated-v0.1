// BAC-04: authority-owned shoe lifecycle. Seeded and ordered inputs are fixture-only.
import * as E from './engine.mjs';
function makeShoe(E){
 const VERSION="baccarat-shoe-v1",SIZE=416,CUT=14,MIN=6,UINT=4294967296;
 const fail=code=>{const e=new Error(code);e.code=code;throw e;},check=(v,c)=>{if(!v)fail(c);};
 const plain=x=>x!==null&&typeof x==="object"&&!Array.isArray(x)&&(Object.getPrototypeOf(x)===Object.prototype||Object.getPrototypeOf(x)===null);
 const keys=(x,a)=>plain(x)&&Object.keys(x).length===a.length&&a.every(k=>Object.hasOwn(x,k));
 const dense=a=>Array.isArray(a)&&Object.keys(a).length===a.length&&Array.from({length:a.length},(_,i)=>Object.hasOwn(a,i)).every(Boolean);
 const integer=(n,min,max=Number.MAX_SAFE_INTEGER)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
 const tableOK=x=>typeof x==="string"&&/^[A-Za-z0-9][A-Za-z0-9_.:-]{0,59}$/.test(x);
 const clone=x=>JSON.parse(JSON.stringify(x));
 const freeze=x=>{if(x&&typeof x==="object"&&!Object.isFrozen(x)){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;};
 const trusted=new WeakSet();
 const seal=s=>{freeze(s);trusted.add(s);return s;};
 const shoeId=(table,g)=>`${table}:shoe:${g}`,roundId=(table,n)=>`${table}:round:${n}`;
 function standardDeck(id,copy=0){return freeze(E.SUITS.flatMap(s=>E.RANKS.map(r=>E.card(id,copy,s,r))));}
 function eightDeck(id){return freeze(Array.from({length:8},(_,i)=>standardDeck(id,i)).flat());}
 function burnAdditional(rank){E.cardValue(rank);return ["10","J","Q","K"].includes(rank)?10:E.cardValue(rank);}
 // Rejection sampling maps a uniform unsigned 32-bit draw to a uniform index.
 function uniformIndex(n,nextUint32){check(integer(n,1,UINT)&&typeof nextUint32==="function","INVALID_ENTROPY");const limit=UINT-UINT%n;for(let i=0;i<1024;i++){const x=nextUint32();check(integer(x,0,UINT-1),"INVALID_ENTROPY");if(x<limit)return x%n;}fail("ENTROPY_REJECTION_LIMIT");}
 function secureUint32(){const a=new Uint32Array(1);check(typeof globalThis.crypto?.getRandomValues==="function","SECURE_ENTROPY_UNAVAILABLE");globalThis.crypto.getRandomValues(a);return a[0];}
 function fixtureUint32(seed){check(integer(seed,0,UINT-1),"INVALID_FIXTURE_SEED");let x=seed>>>0;return ()=>{x=(x+0x9e3779b9)>>>0;let z=x;z=Math.imul(z^(z>>>16),0x21f0aaad);z=Math.imul(z^(z>>>15),0x735a2d97);return(z^(z>>>15))>>>0;};}
 function shuffle(deck,next){check(dense(deck),"INVALID_DECK");const a=[...deck];for(let i=a.length-1;i>0;i--){const j=uniformIndex(i+1,next);[a[i],a[j]]=[a[j],a[i]];}return freeze(a);}
 function validateOrder(order,id){check(dense(order)&&order.length===SIZE,"INVALID_SHOE_ORDER");const expected=new Set(eightDeck(id).map(E.cardId));for(const c of order){check(expected.delete(E.cardId(c)),"INVALID_SHOE_ORDER");}check(expected.size===0,"INVALID_SHOE_ORDER");}
 function fresh(table,g,start,order){check(tableOK(table)&&integer(g,1)&&integer(start,1),"INVALID_SHOE_CONTEXT");const id=shoeId(table,g);validateOrder(order,id);const owned=clone(order),burnCount=1+burnAdditional(owned[0].rank);return seal({version:VERSION,tableId:table,generation:g,shoeId:id,firstRound:start,order:owned,burnCount,cursor:burnCount,completed:[],active:null,cut:"BEFORE"});}
 function createShoe(table){check(tableOK(table),"INVALID_TABLE");return fresh(table,1,1,shuffle(eightDeck(shoeId(table,1)),secureUint32));}
 function createSeededFixture(table,seed){check(tableOK(table),"INVALID_TABLE");return fresh(table,1,1,shuffle(eightDeck(shoeId(table,1)),fixtureUint32(seed)));}
 function createOrderedFixture(table,order){return fresh(table,1,1,order);}
 const terminal=r=>r.phase==="COMPLETE"||r.phase==="VOID";
 function drawnInOrder(r){const a=[];for(const e of r.events){if(e.type==="INITIAL_DEAL")a.push(...e.cards);else if((e.type==="PLAYER_STEP"||e.type==="BANKER_STEP")&&e.card!==null)a.push(e.card);}return a;}
 function nextCut(cut,remaining){if(cut==="FINAL_PENDING"||remaining<MIN)return "REPLACE";return remaining<=CUT?"FINAL_PENDING":"BEFORE";}
 function validateShoe(s){
   if(plain(s)&&trusted.has(s))return s;
   check(keys(s,["version","tableId","generation","shoeId","firstRound","order","burnCount","cursor","completed","active","cut"])&&s.version===VERSION,"INVALID_SHOE_STATE");
   check(tableOK(s.tableId)&&integer(s.generation,1)&&integer(s.firstRound,1)&&s.shoeId===shoeId(s.tableId,s.generation),"INVALID_SHOE_CONTEXT");
   validateOrder(s.order,s.shoeId);const burnCount=1+burnAdditional(s.order[0].rank);
   check(s.burnCount===burnCount&&integer(s.cursor,burnCount,SIZE)&&dense(s.completed)&&s.completed.length<=SIZE,"INVALID_SHOE_STATE");
   let cursor=burnCount,cut="BEFORE",seq=s.firstRound;
   const verify=(r,done)=>{
     check(integer(seq,1)&&cut!=="REPLACE"&&SIZE-cursor>=MIN,"ROUND_AFTER_CUT");
     const v=E.validateRound(r);check(v.roundId===roundId(s.tableId,seq)&&v.shoeId===s.shoeId&&terminal(v)===done,"INVALID_SHOE_ROUND");
     const draws=drawnInOrder(v);check(draws.length===v.player.length+v.banker.length,"INVALID_SHOE_DEAL");
     for(const c of draws){check(cursor<SIZE&&E.cardId(c)===E.cardId(s.order[cursor]),"INVALID_SHOE_DEAL");cursor++;}
     if(done){cut=nextCut(cut,SIZE-cursor);seq++;}
   };
   for(const r of s.completed)verify(r,true);
   if(s.active!==null)verify(s.active,false);
   check(s.cursor===cursor&&s.cut===cut,"INVALID_SHOE_CURSOR");
   return seal(clone(s));
 }
 function remaining(s){return SIZE-s.cursor;}
 function mustReplace(s){return s.cut==="REPLACE"||remaining(s)<MIN;}
 function begin(s,next){
   s=validateShoe(s);check(s.active===null,"ROUND_IN_PROGRESS");
   const seq=s.firstRound+s.completed.length;check(integer(seq,1),"ROUND_SEQUENCE_EXHAUSTED");
   if(mustReplace(s)){check(integer(s.generation+1,1),"SHOE_SEQUENCE_EXHAUSTED");const g=s.generation+1;s=fresh(s.tableId,g,seq,shuffle(eightDeck(shoeId(s.tableId,g)),next));}
   return seal({...s,active:E.newRound(roundId(s.tableId,seq),s.shoeId)});
 }
 function beginRound(s){return begin(s,secureUint32);}
 function beginFixtureRound(s,seed){return begin(s,fixtureUint32(seed));}
 // The authority supplies only round identity and revision, never a card or outcome.
 function context(s,id,rev){s=validateShoe(s);check(s.active!==null&&s.active.roundId===id&&s.active.revision===rev,"STALE_ROUND");return s;}
 function transition(s,type,payload,cursor=s.cursor){
   const a=s.active,n=E.applyRound(a,E.command(a,type,`shoe-step-${a.revision}`,payload));
   if(terminal(n)){return seal({...s,cursor,active:null,completed:freeze([...s.completed,n]),cut:nextCut(s.cut,SIZE-cursor)});}
   return seal({...s,cursor,active:n});
 }
 function advanceRound(s,id,rev){
   s=context(s,id,rev);const a=s.active;let cursor=s.cursor;
   const draw=()=>{check(cursor<SIZE,"SHOE_EXHAUSTED");return s.order[cursor++];};
   switch(a.phase){
    case "OPEN":return transition(s,"LOCK",{});
    case "LOCKED":{const cards=[draw(),draw(),draw(),draw()];return transition(s,"INITIAL_DEAL",{cards},cursor);}
    case "INITIAL_DEAL":return transition(s,"CHECK_NATURAL",{});
    case "NATURAL_CHECK":if(a.natural)return transition(s,"RESOLVE",{});else{const card=E.playerDraws(a.initialTotals.player,a.initialTotals.banker)?draw():null;return transition(s,"PLAYER_STEP",{card},cursor);}
    case "PLAYER_DRAW_OR_STAND":{const third=a.player.length===3?E.cardValue(a.player[2].rank):null;const card=E.bankerDraws(a.initialTotals.banker,third)?draw():null;return transition(s,"BANKER_STEP",{card},cursor);}
    case "BANKER_DRAW_OR_STAND":return transition(s,"RESOLVE",{});
    default:fail("INVALID_DEAL_PHASE");
   }
 }
 function confirmSettlement(s,id,rev){s=context(s,id,rev);check(s.active.phase==="RESOLVED","INVALID_SETTLEMENT_PHASE");return transition(s,"SETTLEMENT_CONFIRMED",{});}
 function completeRound(s,id,rev){s=context(s,id,rev);check(s.active.phase==="SETTLED","INVALID_COMPLETE_PHASE");return transition(s,"COMPLETE",{});}
 function voidRound(s,id,rev,reason){s=context(s,id,rev);return transition(s,"VOID",{reason});}
 function serializeShoe(s){return JSON.stringify(validateShoe(s));}
 function restoreShoe(json){check(typeof json==="string"&&json.length<=4_000_000,"INVALID_SHOE_SNAPSHOT");let s;try{s=JSON.parse(json);}catch{fail("INVALID_SHOE_SNAPSHOT");}return validateShoe(s);}
 // Private authority inventory; never use this for a public transport response.
 function inventory(s){s=validateShoe(s);const count=s.active?drawnInOrder(s.active).length:0;return freeze({burned:s.order.slice(0,s.burnCount),discarded:s.order.slice(s.burnCount,s.cursor-count),current:s.order.slice(s.cursor-count,s.cursor),stock:s.order.slice(s.cursor)});}
 // Explicit allowlist: no order, hidden burns, private copy/shoe identities,
 // event log, seed, or authority snapshot. Only already dealt rank/suit.
 function publicShoe(s){s=validateShoe(s);const visible=c=>({rank:c.rank,suit:c.suit});const a=s.active;return freeze({version:VERSION,generation:s.generation,remaining:remaining(s),burnCount:s.burnCount,burnCard:visible(s.order[0]),cutReached:remaining(s)<=CUT,finalRound:s.cut==="FINAL_PENDING",replacementPending:a===null&&mustReplace(s),completedRounds:s.completed.length,round:a?{roundId:a.roundId,phase:a.phase,revision:a.revision,player:a.player.map(visible),banker:a.banker.map(visible),result:a.result?clone(a.result):null}:null});}
 return {VERSION,SIZE,CUT,MIN,standardDeck,eightDeck,burnAdditional,uniformIndex,createShoe,createSeededFixture,createOrderedFixture,beginRound,beginFixtureRound,advanceRound,confirmSettlement,completeRound,voidRound,validateShoe,serializeShoe,restoreShoe,inventory,publicShoe};
}
export const {VERSION,SIZE,CUT,MIN,standardDeck,eightDeck,burnAdditional,uniformIndex,createShoe,createSeededFixture,createOrderedFixture,beginRound,beginFixtureRound,advanceRound,confirmSettlement,completeRound,voidRound,validateShoe,serializeShoe,restoreShoe,inventory,publicShoe}=makeShoe(E);
