// Tarabish CB v1. Pure deterministic engine; authority belongs to trusted callers.
export const RULES_VERSION="tarabish-cb-v1";
export const SUITS=Object.freeze(["C","D","H","S"]);
export const RANKS=Object.freeze(["6","7","8","9","10","J","Q","K","A"]);
export const DECK=Object.freeze(SUITS.flatMap(s=>RANKS.map(r=>s+r)));
export const DEFAULT_PROFILE=Object.freeze({id:RULES_VERSION,forcedDealer:true,forceAbove400:false,allowFirstBella:false,target:500});
const T=["J","9","A","10","K","Q","8","7","6"], P=["A","10","K","Q","J","9","8","7","6"];
const PV={A:11,"10":10,K:4,Q:3,J:2,"9":0,"8":0,"7":0,"6":0};
const cp=x=>JSON.parse(JSON.stringify(x)), own=(x,k)=>Object.hasOwn(x,k);
const object=x=>x!==null&&typeof x==="object"&&!Array.isArray(x);
const seat=x=>Number.isInteger(x)&&x>=0&&x<4, team=s=>s%2;
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const sorted=cards=>cards.slice().sort((a,b)=>DECK.indexOf(a)-DECK.indexOf(b));
const fail=code=>{throw new Error(code);};
const terminal=s=>s.phase==="match_complete"||s.phase==="abandoned";
const validDeck=d=>Array.isArray(d)&&d.length===36&&new Set(d).size===36&&d.every(c=>DECK.includes(c));
export function profile(input={}){
  if(!object(input)||Object.keys(input).some(k=>!own(DEFAULT_PROFILE,k)))fail("INVALID_COMMAND");
  const p={...DEFAULT_PROFILE,...input};
  if(p.id!==RULES_VERSION||p.target!==500||["forcedDealer","forceAbove400","allowFirstBella"].some(k=>typeof p[k]!=="boolean"))fail("INVALID_COMMAND");
  return p;
}
// Uniform integer by rejection; only a trusted entropy source may be used.
export function uniform(n,word){if(!Number.isInteger(n)||n<1||n>0x100000000)fail("INVALID_COMMAND");const lim=Math.floor(0x100000000/n)*n;for(;;){const x=word();if(!Number.isInteger(x)||x<0||x>0xffffffff)fail("INVALID_COMMAND");if(x<lim)return x%n;}}
export function shuffle(word=()=>globalThis.crypto.getRandomValues(new Uint32Array(1))[0]){
  const d=DECK.slice();for(let i=d.length-1;i>0;i--){const j=uniform(i+1,word);[d[i],d[j]]=[d[j],d[i]];}return d;
}
// Test-only portable xorshift32 stream; never use for an actual match.
export function seededWord(seed){if(!Number.isInteger(seed)||seed<0||seed>0xffffffff)fail("INVALID_COMMAND");let x=seed>>>0;if(x===0)x=0x6d2b79f5;return ()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0;};}
export function secureDeal(){const word=()=>globalThis.crypto.getRandomValues(new Uint32Array(1))[0];return {dealer:uniform(4,word),deck:shuffle(word)};}
export function rank(card,trump){return (card[0]===trump?T:P).indexOf(card.slice(1));}
export function points(card,trump){return card[0]===trump&&card.slice(1)==="J"?20:card[0]===trump&&card.slice(1)==="9"?14:PV[card.slice(1)];}
export function deal(deck,dealer){if(!validDeck(deck)||!seat(dealer))fail("INVALID_COMMAND");const out=Array.from({length:4},(_,seat)=>({seat,visible:[],kitty:[]}));let i=0;for(let r=0;r<3;r++)for(let j=1;j<=4;j++){out[(dealer+j)%4][r===2?"kitty":"visible"].push(...deck.slice(i,i+3));i+=3;}return out;}
export function legalCards(hand,trick,trump){
  if(!trick.length)return sorted(hand);
  const lead=trick[0][0],follow=hand.filter(c=>c[0]===lead),ts=hand.filter(c=>c[0]===trump);
  let choices=follow.length?follow:ts.length?ts:hand;
  if(choices.length&&choices.every(c=>c[0]===trump)){
    const best=Math.min(99,...trick.filter(c=>c[0]===trump).map(c=>rank(c,trump)));
    const higher=choices.filter(c=>rank(c,trump)<best);if(higher.length)choices=higher;
  }
  return sorted(choices);
}
export function winnerOffset(cards,trump){const suit=cards.some(c=>c[0]===trump)?trump:cards[0][0];let w=-1;for(let i=0;i<cards.length;i++)if(cards[i][0]===suit&&(w<0||rank(cards[i],trump)<rank(cards[w],trump)))w=i;return w;}
export function runs(cards,trump){const out=[];for(const s of SUITS){let seq=[];const flush=()=>{if(seq.length>=3){const n=seq.length===3?20:50;out.push({cards:seq,points:n,key:[n,RANKS.indexOf(seq.at(-1).slice(1)),s===trump?1:0]});}seq=[];};for(const r of RANKS){if(cards.includes(s+r))seq.push(s+r);else flush();}flush();}return out;}
export function compareKey(a,b){for(let i=0;i<3;i++)if(a[i]!==b[i])return Math.sign(a[i]-b[i]);return 0;}
export function contest(keys,totals){let best=null,ws=[];keys.forEach((k,i)=>{if(k===null)return;const c=best===null?1:compareKey(k,best);if(c>0){best=k;ws=[i];}else if(c===0)ws.push(i);});const winner=ws.length===1?ws[0]:null,award=[0,0];if(winner!==null)award[team(winner)]=totals[winner];return{winner,award};}
export function settle(raw,callerTeam){if(!Array.isArray(raw)||raw.length!==2||raw.some(n=>!Number.isInteger(n)||n<0)||raw[0]+raw[1]<162||raw[0]+raw[1]>282||![0,1].includes(callerTeam))fail("INVALID_COMMAND");const o=1-callerTeam,award=[0,0];if(raw[callerTeam]>raw[o])return {award:raw.slice(),outcome:"made"};if(raw[callerTeam]===raw[o]){award[o]=raw[o];return{award,outcome:"half-bate"};}award[o]=raw[0]+raw[1];return{award,outcome:"bate"};}
export function matchWinner(scores){return Math.max(...scores)>=500&&scores[0]!==scores[1]?(scores[0]>scores[1]?0:1):null;}
export function passAllowed(p,scores,dealer,passes){const a=(dealer+1+passes)%4;if(p.forcedDealer&&passes===3)return false;if(p.forceAbove400){const [x,y]=scores;const f=x>400&&x>y?0:y>400&&y>x?1:null;if(f!==null&&team(a)===f){let later=false;for(let i=passes+1;i<4;i++)if(team((dealer+1+i)%4)===f)later=true;if(!later)return false;}}return true;}
export function bellaCheck({original,played,card,claimedRuns=[],claim,allowFirstBella=false,priorAward=false,trump}){
 if(!claim)return {award:0,exposed:[]};
 const k=trump+"K",q=trump+"Q",held=original.includes(k)&&original.includes(q),bell=card===k||card===q;
 const second=bell&&played.includes(card===k?q:k),both=played.includes(k)&&played.includes(q);
 const run=claimedRuns.find(r=>r.includes(k)&&r.includes(q));
 if(!held||priorAward||!(second||(run&&!both)||(allowFirstBella&&bell)))fail("INVALID_DECLARATION");
 return {award:20,exposed:run&&!both?run.slice():[]};
}
function newHand(p,dealer,deck,matchId,scores,handNumber,version,history,lastHandResult){
 const packets=deal(deck,dealer);
 return {profile:cp(p),matchId,version,handNumber,phase:"bidding",dealer,activeSeat:(dealer+1)%4,scores:scores.slice(),callerSeat:null,callerTeam:null,trump:null,packets,hands:packets.map(x=>x.visible.slice()),bids:[],leadSeat:(dealer+1)%4,trickNumber:1,currentTrick:[],completedTricks:[],captured:[[],[]],trickPoints:[0,0],announced:[false,false,false,false],revealed:[false,false,false,false],claims:[[],[],[],[]],runResolved:false,runWinner:null,runAward:[0,0],bellaAward:[0,0],bellaDeclared:[false,false,false,false],bellaExposed:[],lastBonus:false,lastHandResult:cp(lastHandResult),winnerTeam:null,history:cp(history),abandonReason:null};
}
export function newMatch(p,dealer,orderedDeck,matchId="local"){if(typeof matchId!=="string"||!matchId.length||matchId.length>128)fail("INVALID_COMMAND");return newHand(profile(p),dealer,orderedDeck,matchId,[0,0],1,0,[],null);}
const original=(s,a)=>s.packets[a].visible.concat(s.packets[a].kitty);
const played=(s,a)=>s.completedTricks.flatMap(t=>t.plays.filter(p=>p.seat===a).map(p=>p.card)).concat(s.currentTrick.length===4?[]:s.currentTrick.filter(p=>p.seat===a).map(p=>p.card));
export function legalActions(s,a){const out={pass:false,call:[],cards:[],announceRun:false,runClaims:[],bellaCards:[],bellaRunClaims:[]};if(!seat(a)||s.activeSeat!==a)return out;
 if(s.phase==="bidding"){out.pass=passAllowed(s.profile,s.scores,s.dealer,s.bids.length);out.call=SUITS.slice();}
 if(s.phase==="playing"){out.cards=legalCards(s.hands[a],s.currentTrick.map(p=>p.card),s.trump);const orig=original(s,a),pl=played(s,a),found=runs(orig,s.trump);out.announceRun=s.trickNumber===1&&found.length>0;if(s.trickNumber===2&&s.announced[a])out.runClaims=found;
  if(!s.bellaDeclared[a]){for(const card of out.cards){try{if(bellaCheck({original:orig,played:pl,card,claim:true,allowFirstBella:s.profile.allowFirstBella,trump:s.trump}).award)out.bellaCards.push(card);}catch{}}
   if(out.runClaims.length&&!(pl.includes(s.trump+"K")&&pl.includes(s.trump+"Q")))out.bellaRunClaims=out.runClaims.filter(r=>r.cards.includes(s.trump+"K")&&r.cards.includes(s.trump+"Q"));
  }
 }
 return out;
}
export function project(s,a){const participant=seat(a),show=s.phase==="hand_complete"||s.phase==="match_complete";return cp({profile:s.profile,matchId:s.matchId,version:s.version,handNumber:s.handNumber,phase:s.phase,dealer:s.dealer,activeSeat:s.activeSeat,scores:s.scores,callerSeat:s.callerSeat,callerTeam:s.callerTeam,trump:s.trump,bids:s.bids,leadSeat:s.leadSeat,trickNumber:s.trickNumber,currentTrick:s.currentTrick,lastTrick:s.completedTricks.at(-1)??null,handCounts:s.hands.map(h=>h.length),ownCards:participant?s.hands[a]:[],ownKitty:participant&&s.trump!==null?s.packets[a].kitty:[],announced:s.announced,runResolved:s.runResolved,runWinner:s.runWinner,runAward:s.runAward,winningRuns:s.runWinner===null?[]:s.claims[s.runWinner],bellaAward:s.bellaAward,bellaExposed:s.bellaExposed,trickPoints:s.trickPoints,lastHandResult:s.lastHandResult,winnerTeam:s.winnerTeam,legal:legalActions(s,a),completedDeal:participant&&show?{packets:s.packets,tricks:s.completedTricks,claims:s.claims}:null});}
const required={pass:[],call:["suit"],play:["card"],advance_trick:[],advance_hand:["deck"],abandon:["reason"]};
const optional={play:["announceRun","runs","bella"]};
const host=new Set(["advance_trick","advance_hand","abandon"]);
const envelope=["rulesVersion","matchId","commandId","expectedVersion","type","payload"];
function verifyEnvelope(s,c){if(!object(c)||Object.keys(c).length!==envelope.length||envelope.some(k=>!own(c,k))||c.rulesVersion!==RULES_VERSION||c.matchId!==s.matchId||typeof c.commandId!=="string"||c.commandId.length<1||c.commandId.length>128||!Number.isSafeInteger(c.expectedVersion)||c.expectedVersion<0||typeof c.type!=="string"||!own(required,c.type)||!object(c.payload))fail("INVALID_COMMAND");}
function verifyPayload(type,p){const req=required[type],allowed=req.concat(optional[type]??[]);if(req.some(k=>!own(p,k))||Object.keys(p).some(k=>!allowed.includes(k)))fail("INVALID_COMMAND");}
function resolveRuns(s){const keys=s.claims.map(rs=>rs.length?rs.map(r=>r.key).reduce((a,b)=>compareKey(a,b)>0?a:b):null),totals=s.claims.map(rs=>rs.reduce((n,r)=>n+r.points,0));const c=contest(keys,totals);s.runWinner=c.winner;s.runAward=c.award;s.runResolved=true;}
function archiveHand(s,outcome){s.history.push(cp({handNumber:s.handNumber,dealer:s.dealer,packets:s.packets,bids:s.bids,trump:s.trump,callerSeat:s.callerSeat,tricks:s.completedTricks,claims:s.claims,runWinner:s.runWinner,runAward:s.runAward,bellaAward:s.bellaAward,bellaExposed:s.bellaExposed,outcome,scores:s.scores}));}
function step(s,c,a,emit){
 const p=c.payload,t=c.type;
 if(t==="pass"||t==="call"){
   if(s.phase!=="bidding")fail("WRONG_PHASE");if(s.activeSeat!==a)fail("WRONG_TURN");verifyPayload(t,p);
   if(t==="pass"){if(!passAllowed(s.profile,s.scores,s.dealer,s.bids.length))fail("FORCED_CALL");s.bids.push({seat:a,type:t,suit:null});emit("pass");if(s.bids.length===4){s.phase="redeal_pending";s.activeSeat=null;archiveHand(s,"redeal");}else s.activeSeat=(a+1)%4;return s;}
   if(!SUITS.includes(p.suit))fail("INVALID_COMMAND");s.bids.push({seat:a,type:t,suit:p.suit});s.callerSeat=a;s.callerTeam=team(a);s.trump=p.suit;s.hands=s.packets.map(x=>x.visible.concat(x.kitty));s.phase="playing";s.activeSeat=s.leadSeat;emit("call");return s;
 }
 if(t==="play"){
   if(s.phase!=="playing")fail("WRONG_PHASE");if(s.activeSeat!==a)fail("WRONG_TURN");verifyPayload(t,p);
   if(!DECK.includes(p.card)||!s.hands[a].includes(p.card))fail("INVALID_CARD");
   if(!legalCards(s.hands[a],s.currentTrick.map(x=>x.card),s.trump).includes(p.card))fail("ILLEGAL_MOVE");
   const orig=original(s,a),pl=played(s,a);let announced=false,claims=[];
   if(own(p,"announceRun")){if(s.trickNumber!==1||typeof p.announceRun!=="boolean")fail("INVALID_DECLARATION");announced=p.announceRun;if(announced&&!runs(orig,s.trump).length)fail("INVALID_DECLARATION");}
   if(own(p,"runs")){if(s.trickNumber!==2||!s.announced[a]||!Array.isArray(p.runs))fail("INVALID_DECLARATION");const available=runs(orig,s.trump),selected=new Set();for(const r of p.runs){const i=available.findIndex(x=>same(x.cards,r));if(i<0||selected.has(i))fail("INVALID_DECLARATION");selected.add(i);}claims=available.filter((_,i)=>selected.has(i));}
   if(own(p,"bella")&&typeof p.bella!=="boolean")fail("INVALID_DECLARATION");
   const bella=bellaCheck({original:orig,played:pl,card:p.card,claimedRuns:claims.map(x=>x.cards),claim:p.bella===true,allowFirstBella:s.profile.allowFirstBella,priorAward:s.bellaDeclared[a],trump:s.trump});
   s.hands[a]=s.hands[a].filter(x=>x!==p.card);s.currentTrick.push({seat:a,card:p.card});emit("card_played");
   if(s.trickNumber===1){s.announced[a]=announced;if(announced)emit("run_announced");}
   if(s.trickNumber===2){s.revealed[a]=true;s.claims[a]=claims;if(claims.length)emit("run_sealed");}
   if(bella.award){s.bellaDeclared[a]=true;s.bellaAward[team(a)]+=20;if(bella.exposed.length)s.bellaExposed.push({seat:a,cards:bella.exposed});emit("bella");}
   if(s.currentTrick.length===4){
     const cards=s.currentTrick.map(x=>x.card),w=s.currentTrick[winnerOffset(cards,s.trump)].seat;
     let n=cards.reduce((sum,c)=>sum+points(c,s.trump),0);if(s.trickNumber===9){if(s.lastBonus)fail("INVALID_COMMAND");s.lastBonus=true;n+=10;}
     s.trickPoints[team(w)]+=n;s.captured[team(w)].push(...cards);
     s.completedTricks.push({number:s.trickNumber,lead:s.leadSeat,plays:cp(s.currentTrick),winner:w,points:n});
     if(s.trickNumber===2){resolveRuns(s);emit("run_resolved");}
     s.phase="trick_complete";s.activeSeat=null;emit("trick_complete");
   }else s.activeSeat=(a+1)%4;
   return s;
 }
 if(t==="advance_trick"){
   if(s.phase!=="trick_complete")fail("WRONG_PHASE");verifyPayload(t,p);
   if(s.trickNumber<9){s.leadSeat=s.completedTricks.at(-1).winner;s.trickNumber++;s.currentTrick=[];s.phase="playing";s.activeSeat=s.leadSeat;emit("advance_trick");}
   else{if(!s.lastBonus||s.trickPoints[0]+s.trickPoints[1]!==162||!s.runResolved)fail("INVALID_COMMAND");const raw=s.trickPoints.map((n,i)=>n+s.runAward[i]+s.bellaAward[i]),r=settle(raw,s.callerTeam);s.scores=s.scores.map((n,i)=>n+r.award[i]);s.lastHandResult={handNumber:s.handNumber,raw,award:r.award,outcome:r.outcome,callerTeam:s.callerTeam};s.winnerTeam=matchWinner(s.scores);s.phase=s.winnerTeam===null?"hand_complete":"match_complete";archiveHand(s,r.outcome);emit("hand_settled");if(s.winnerTeam!==null)emit("match_complete");}return s;
 }
 if(t==="advance_hand"){
   if(s.phase!=="hand_complete"&&s.phase!=="redeal_pending")fail("WRONG_PHASE");verifyPayload(t,p);const next=newHand(s.profile,(s.dealer+1)%4,p.deck,s.matchId,s.scores,s.handNumber+1,s.version,s.history,s.lastHandResult);emit("new_hand");return next;
 }
 if(t==="abandon"){verifyPayload(t,p);if(typeof p.reason!=="string"||!p.reason.trim()||p.reason.length>128)fail("INVALID_COMMAND");s.phase="abandoned";s.activeSeat=null;s.abandonReason=p.reason;emit("abandoned");return s;}
 fail("INVALID_COMMAND");
}
// The caller supplies authenticated actor separately. -1 is reserved for trusted host;
// transport command-id replay and persistence belong to TB-07.
export function apply(state,command,actor){
 let events=[];
 try{
   verifyEnvelope(state,command);if(host.has(command.type)?actor!==-1:!seat(actor))fail("UNAUTHORIZED");
   if(command.expectedVersion!==state.version)fail("STALE_VERSION");if(terminal(state))fail("TERMINAL");
   let next=step(cp(state),command,actor,type=>events.push(type));next.version=state.version+1;
   return{state:next,accepted:true,version:next.version,eventIds:events.map((_,i)=>next.version+":"+i),events,view:project(next,actor),error:null};
 }catch(e){const allowed=["INVALID_COMMAND","WRONG_PHASE","WRONG_TURN","INVALID_CARD","ILLEGAL_MOVE","FORCED_CALL","INVALID_DECLARATION","STALE_VERSION","UNAUTHORIZED","TERMINAL"];if(!allowed.includes(e.message))throw e;return{state:cp(state),accepted:false,version:state.version,eventIds:[],events:[],view:project(state,actor),error:e.message};}
}
