// BAC-03: dependency-free deterministic Punto Banco engine. Only authority supplies dealt cards.
function createBaccaratEngine(){
 const VERSION="baccarat-punto-banco-v1";
 const SUITS=Object.freeze(["C","D","H","S"]);
 const RANKS=Object.freeze(["A","2","3","4","5","6","7","8","9","10","J","Q","K"]);
 const POINTS=Object.freeze(Object.fromEntries(RANKS.map((r,i)=>[r,i<9?i+1:0])));
 const MATRIX=Object.freeze(["1111111111","1111111111","1111111111","1111111101","0011111100","0000111100","0000001100","0000000000"]);
 const PHASES=Object.freeze(["OPEN","LOCKED","INITIAL_DEAL","NATURAL_CHECK","PLAYER_DRAW_OR_STAND","BANKER_DRAW_OR_STAND","RESOLVED","SETTLED","COMPLETE","VOID"]);
 const fail=(code)=>{const e=new Error(code);e.code=code;throw e;};
 const check=(v,code)=>{if(!v)fail(code);};
 const plain=x=>x!==null&&typeof x==="object"&&!Array.isArray(x)&&(Object.getPrototypeOf(x)===Object.prototype||Object.getPrototypeOf(x)===null);
 const keys=(x,allowed)=>plain(x)&&Object.keys(x).length===allowed.length&&allowed.every(k=>Object.hasOwn(x,k));
 const token=x=>typeof x==="string"&&/^[A-Za-z0-9][A-Za-z0-9_.:-]{0,95}$/.test(x);
 const copy=x=>JSON.parse(JSON.stringify(x));
 const freeze=x=>{if(x&&typeof x==="object"){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;};
 const canonical=x=>Array.isArray(x)?"["+x.map(canonical).join(",")+"]":plain(x)?"{"+Object.keys(x).sort().map(k=>JSON.stringify(k)+":"+canonical(x[k])).join(",")+"}":JSON.stringify(x);
 function cardValue(rank){check(typeof rank==="string"&&Object.hasOwn(POINTS,rank),"INVALID_RANK");return POINTS[rank];}
 function card(shoeId,copyIndex,suit,rank){
   check(token(shoeId),"INVALID_SHOE");check(Number.isInteger(copyIndex)&&copyIndex>=0&&copyIndex<8,"INVALID_COPY");
   check(SUITS.includes(suit),"INVALID_SUIT");cardValue(rank);
   return freeze({shoeId,copy:copyIndex,suit,rank});
 }
 function validateCard(c){check(keys(c,["shoeId","copy","suit","rank"]),"INVALID_CARD");return card(c.shoeId,c.copy,c.suit,c.rank);}
 function cardId(c){const x=validateCard(c);return JSON.stringify([x.shoeId,x.copy,x.suit,x.rank]);}
 function handTotal(hand){check(Array.isArray(hand)&&hand.length<=3,"INVALID_HAND");return hand.reduce((a,c)=>a+cardValue(validateCard(c).rank),0)%10;}
 const totalValid=n=>Number.isInteger(n)&&n>=0&&n<=9;
 function isNatural(p,b){check(totalValid(p)&&totalValid(b),"INVALID_TOTAL");return p>=8||b>=8;}
 function playerDraws(p,b){check(totalValid(p)&&totalValid(b),"INVALID_TOTAL");return !isNatural(p,b)&&p<=5;}
 function bankerDraws(b,playerThird){check(totalValid(b),"INVALID_TOTAL");check(playerThird===null||totalValid(playerThird),"INVALID_THIRD");if(b>=8)return false;return playerThird===null?b<=5:MATRIX[b][playerThird]==="1";}
 function outcome(p,b){check(totalValid(p)&&totalValid(b),"INVALID_TOTAL");return p>b?"PLAYER":p<b?"BANKER":"TIE";}
 function newRound(roundId,shoeId){
   check(token(roundId),"INVALID_ROUND");check(token(shoeId),"INVALID_SHOE");
   return freeze({version:VERSION,roundId,shoeId,revision:0,phase:"OPEN",player:[],banker:[],initialTotals:null,natural:null,playerDecision:null,bankerDecision:null,result:null,voidReason:null,events:[]});
 }
 function command(state,type,id,payload={}){
   check(plain(payload),"INVALID_PAYLOAD");
   return {type,id,roundId:state.roundId,expectedRevision:state.revision,...payload};
 }
 function step(s,a){
   check(plain(a),"INVALID_COMMAND");
   const common=["type","id","roundId","expectedRevision"];
   const extra={LOCK:[],INITIAL_DEAL:["cards"],CHECK_NATURAL:[],PLAYER_STEP:["card"],BANKER_STEP:["card"],RESOLVE:[],SETTLEMENT_CONFIRMED:[],COMPLETE:[],VOID:["reason"]};
   check(typeof a.type==="string"&&Object.hasOwn(extra,a.type)&&keys(a,[...common,...extra[a.type]]),"INVALID_COMMAND");
   check(token(a.id)&&a.roundId===s.roundId&&Number.isSafeInteger(a.expectedRevision)&&a.expectedRevision===s.revision,"INVALID_COMMAND_CONTEXT");
   check(!s.events.some(e=>e.id===a.id),"DUPLICATE_COMMAND");
   const n=copy(s);
   const phase=p=>check(s.phase===p,"INVALID_PHASE");
   const deal=(c,h)=>{
     const v=validateCard(c);check(v.shoeId===s.shoeId,"WRONG_SHOE");
     check(![...n.player,...n.banker].some(x=>cardId(x)===cardId(v)),"DUPLICATE_CARD");
     n[h].push(v);
   };
   const result=()=>{const p=handTotal(n.player),b=handTotal(n.banker);n.result={playerTotal:p,bankerTotal:b,outcome:outcome(p,b),natural:n.natural,cardsDealt:n.player.length+n.banker.length};n.phase="RESOLVED";};
   switch(a.type){
     case "LOCK":phase("OPEN");n.phase="LOCKED";break;
     case "INITIAL_DEAL":
       phase("LOCKED");check(Array.isArray(a.cards)&&a.cards.length===4,"INVALID_INITIAL_DEAL");
       a.cards.forEach((c,i)=>deal(c,i%2===0?"player":"banker"));n.phase="INITIAL_DEAL";break;
     case "CHECK_NATURAL":
       phase("INITIAL_DEAL");n.initialTotals={player:handTotal(n.player),banker:handTotal(n.banker)};
       n.natural=isNatural(n.initialTotals.player,n.initialTotals.banker);n.phase="NATURAL_CHECK";break;
     case "PLAYER_STEP":{
       phase("NATURAL_CHECK");check(!n.natural,"NATURAL_STANDS");
       const draw=playerDraws(n.initialTotals.player,n.initialTotals.banker);
       check(draw?a.card!==null:a.card===null,"DRAW_DECISION_MISMATCH");
       if(draw)deal(a.card,"player");n.playerDecision=draw?"DRAW":"STAND";n.phase="PLAYER_DRAW_OR_STAND";break;}
     case "BANKER_STEP":{
       phase("PLAYER_DRAW_OR_STAND");const third=n.player.length===3?cardValue(n.player[2].rank):null;
       const draw=bankerDraws(n.initialTotals.banker,third);
       check(draw?a.card!==null:a.card===null,"DRAW_DECISION_MISMATCH");
       if(draw)deal(a.card,"banker");n.bankerDecision=draw?"DRAW":"STAND";n.phase="BANKER_DRAW_OR_STAND";break;}
     case "RESOLVE":
       check((s.phase==="NATURAL_CHECK"&&s.natural===true)||s.phase==="BANKER_DRAW_OR_STAND","INVALID_PHASE");
       if(s.natural){n.playerDecision="NATURAL_STAND";n.bankerDecision="NATURAL_STAND";}result();break;
     case "SETTLEMENT_CONFIRMED":phase("RESOLVED");n.phase="SETTLED";break; // external accounting owns settlement; no balance mutation
     case "COMPLETE":phase("SETTLED");n.phase="COMPLETE";break;
     case "VOID":
       check(!["SETTLED","COMPLETE","VOID"].includes(s.phase),"INVALID_PHASE");
       check(typeof a.reason==="string"&&a.reason.trim().length>0&&a.reason.length<=256,"INVALID_VOID_REASON");
       n.phase="VOID";n.voidReason=a.reason;n.result=null;break;
   }
   n.events.push(copy(a));n.revision++;return freeze(n);
 }
 function replayRound(roundId,shoeId,events){
   check(Array.isArray(events)&&events.length<=9,"INVALID_EVENT_LOG");
   let s=newRound(roundId,shoeId);for(const e of events)s=step(s,e);return s;
 }
 function validateRound(s){
   check(plain(s)&&s.version===VERSION&&Array.isArray(s.events),"INVALID_STATE");
   const restored=replayRound(s.roundId,s.shoeId,s.events);
   check(canonical(s)===canonical(restored),"INVALID_STATE");return restored;
 }
 function applyRound(s,a){return step(validateRound(s),a);}
 function projectRound(s){
   const n=validateRound(s);const {events,...visible}=n;return freeze(copy(visible));
 }
 // Resolve a deterministic round from an injected ordered list; consume only cards
 // required by the rules. The external shoe owns its cursor and remainder.
 function dealRound(roundId,shoeId,cards){
   check(Array.isArray(cards)&&cards.length>=4&&cards.length<=6,"INVALID_DEAL_INPUT");
   let s=newRound(roundId,shoeId),cursor=0;const next=()=>{check(cursor<cards.length,"INSUFFICIENT_CARDS");return cards[cursor++];};
   const act=(t,p={})=>{s=step(s,command(s,t,"step-"+s.revision,p));};
   act("LOCK");act("INITIAL_DEAL",{cards:[next(),next(),next(),next()]});act("CHECK_NATURAL");
   if(!s.natural){act("PLAYER_STEP",{card:playerDraws(s.initialTotals.player,s.initialTotals.banker)?next():null});
     act("BANKER_STEP",{card:bankerDraws(s.initialTotals.banker,s.player.length===3?cardValue(s.player[2].rank):null)?next():null});}
   act("RESOLVE");return freeze({state:s,consumed:cursor});
 }
 return freeze({VERSION,SUITS,RANKS,POINTS,MATRIX,PHASES,card,cardId,cardValue,handTotal,isNatural,playerDraws,bankerDraws,outcome,newRound,command,applyRound,replayRound,validateRound,projectRound,dealRound,canonical});
}
export const {VERSION,SUITS,RANKS,POINTS,MATRIX,PHASES,card,cardId,cardValue,handTotal,isNatural,playerDraws,bankerDraws,outcome,newRound,command,applyRound,replayRound,validateRound,projectRound,dealRound,canonical}=createBaccaratEngine();
