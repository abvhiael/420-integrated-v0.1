// TB-04: seat-projection-only computer opponents. No authority-state input.
// Host obtains project(state, seat), retains one memory per seat, and applies the
// returned command through the normal rules engine. Sampling uses independent RNG.
import {DECK,SUITS,rank,points,runs,legalCards,winnerOffset,seededWord,uniform,settle} from "./engine.mjs";
export const DIFFICULTIES=Object.freeze(["easy","medium","hard"]);
const copy=x=>JSON.parse(JSON.stringify(x));
const team=a=>a%2;
const partner=a=>(a+2)%4;
const strength=(c,t)=>8-rank(c,t);
const suit=c=>c[0];
const pts=(cs,t)=>cs.reduce((a,c)=>a+points(c,t),0);
const winner=(ps,t)=>ps[winnerOffset(ps.map(p=>p.card),t)].seat;
const remove=(a,c)=>a.filter(x=>x!==c);
const order=(a,b)=>DECK.indexOf(a)-DECK.indexOf(b);
const check=(x,msg)=>{if(!x)throw Error(msg);};
export function newMemory(){return {handNumber:null,matchId:null,seat:null,tricks:[]};}
function checkView(v,a){
 check(v&&typeof v==="object"&&Number.isInteger(a)&&a>=0&&a<4&&v.activeSeat===a,"BOT_WRONG_TURN");
 for(const k of ["hands","packets","claims","history","captured","completedTricks","deck","deckOrder","futureDeck"])check(!Object.hasOwn(v,k),"BOT_PRIVATE_INPUT");
 check(v.completedDeal===null&&(v.phase==="bidding"||v.phase==="playing"),"BOT_WRONG_PHASE");
 check(Array.isArray(v.ownCards)&&new Set(v.ownCards).size===v.ownCards.length&&v.ownCards.every(c=>DECK.includes(c)),"BOT_BAD_HAND");
 check(v.phase!=="bidding"||(v.ownCards.length===6&&v.ownKitty.length===0),"BOT_HIDDEN_KITTY");
 check(v.legal&&Array.isArray(v.legal.cards)&&v.legal.cards.every(c=>v.ownCards.includes(c)),"BOT_BAD_LEGAL");
}
export function observe(v,a,m=newMemory()){
 checkView(v,a);
 let out=m.matchId===v.matchId&&m.handNumber===v.handNumber&&m.seat===a?copy(m):{matchId:v.matchId,handNumber:v.handNumber,seat:a,tricks:[]};
 if(v.lastTrick){const t=v.lastTrick,prior=out.tricks.find(x=>x.number===t.number);
   if(!prior)out.tricks.push({number:t.number,plays:copy(t.plays)});
   else check(JSON.stringify(prior.plays)===JSON.stringify(t.plays),"BOT_HISTORY_CONFLICT");
 }
 out.tricks.sort((a,b)=>a.number-b.number);
 return out;
}
export function trumpEvaluation(cards,t,level){
 const tr=cards.filter(c=>suit(c)===t),n=tr.length;
 let value=0;for(const c of tr){const r=c.slice(1);value+=r==="J"?23:r==="9"?16:r==="A"?10:r==="10"?7:r==="K"?5:r==="Q"?4:2;}
 value+=Math.max(0,n-1)*5;
 for(const s of SUITS.filter(s=>s!==t)){const cs=cards.filter(c=>suit(c)===s);
   if(cs.includes(s+"A"))value+=8;if(cs.includes(s+"A")&&cs.includes(s+"10"))value+=5;
   if(level!=="easy"&&n>=2&&cs.length===0)value+=4;
 }
 if(tr.includes(t+"K")&&tr.includes(t+"Q"))value+=12;
 else if(level!=="easy"&&(tr.includes(t+"K")||tr.includes(t+"Q")))value+=2;
 for(const r of runs(cards,t))value+=r.points===50?18:8;
 if(level!=="easy"){for(const s of SUITS){const rs=cards.filter(c=>suit(c)===s).map(c=>DECK.indexOf(c)%9);for(let i=0;i<7;i++){let k=[i,i+1,i+2].filter(x=>rs.includes(x)).length;if(k===2)value+=s===t?1.2:.6;}}}
 return value;
}
function bid(v,a,level){
 const own=team(a),opp=1-own,sc=v.scores,delta=sc[own]-sc[opp];
 const values=v.legal.call.map(t=>({t,n:trumpEvaluation(v.ownCards,t,level)})).sort((a,b)=>b.n-a.n||SUITS.indexOf(a.t)-SUITS.indexOf(b.t));
 let threshold=level==="easy"?46:level==="medium"?48:49;
 // Easy uses only a coarse score adjustment; stronger tiers evaluate more context.
 if(level==="easy"){if(sc[own]>=400&&delta>0)threshold+=3;else if(sc[opp]>=400&&delta<0)threshold-=3;}
 if(level!=="easy"){if(sc[opp]>=400)threshold+=4;if(sc[own]>=400&&delta>0)threshold+=5;if(delta<-120)threshold-=5;if(v.bids.length===2)threshold-=2;}
 if(level==="hard"&&sc[opp]>=450&&sc[own]<400)threshold-=4;
 check(values.length,"BOT_NO_CALL");
 return v.legal.pass&&values[0].n<threshold?{type:"pass",payload:{}}:{type:"call",payload:{suit:values[0].t}};
}
// Derive only deductions compelled by the legal-play rules. Public declarations
// constrain specific remaining cards; no access to concealed original packets.
export function infer(v,a,m){
 const t=v.trump,seen=new Set(),forbidden=Array.from({length:4},()=>new Set()),known=new Map();
 const trickList=m.tricks.map(x=>x.plays).concat(v.currentTrick.length?[v.currentTrick]:[]);
 for(const ps of trickList){let prefix=[];for(const p of ps){
   if(seen.has(p.card))continue;
   if(prefix.length){const lead=suit(prefix[0]),c=p.card;
     if(suit(c)!==lead)for(const x of DECK)if(suit(x)===lead)forbidden[p.seat].add(x);
     if(suit(c)!==lead&&suit(c)!==t)for(const x of DECK)if(suit(x)===t)forbidden[p.seat].add(x);
     if(suit(c)===t){const best=Math.min(99,...prefix.filter(x=>suit(x)===t).map(x=>rank(x,t)));
       if(rank(c,t)>best)for(const x of DECK)if(suit(x)===t&&rank(x,t)<best)forbidden[p.seat].add(x);
     }
   }
   seen.add(p.card);prefix.push(p.card);
 }}
 for(const r of v.winningRuns??[])for(const c of r.cards)if(!seen.has(c))known.set(c,v.runWinner);
 for(const r of v.bellaExposed??[])for(const c of r.cards)if(!seen.has(c))known.set(c,r.seat);
 const unknown=DECK.filter(c=>!seen.has(c)&&!v.ownCards.includes(c));
 return {seen,forbidden,known,unknown,complete:unknown.length===v.handCounts.reduce((n,x,i)=>n+(i===a?0:x),0)};
}
// Generate a consistent hypothetical remaining deal using randomized bounded
// backtracking. Failure returns null; never relax a proved exclusion.
export function sampleHolding(v,a,info,word){
 if(!info.complete)return null;
 const hands=Array.from({length:4},(_,i)=>i===a?v.ownCards.slice():[]),remaining=v.handCounts.slice();remaining[a]=0;
 const allowed=c=>[0,1,2,3].filter(i=>i!==a&&remaining[i]>0&&!info.forbidden[i].has(c)&&(!info.known.has(c)||info.known.get(c)===i));
 let pool=info.unknown.slice();for(let i=pool.length-1;i>0;i--){let j=uniform(i+1,word);[pool[i],pool[j]]=[pool[j],pool[i]];}
 // Static minimum-domain ordering, with dynamic capacity checks.
 pool.sort((x,y)=>allowed(x).length-allowed(y).length);
 let nodes=0;
 function assign(k){
   if(k===pool.length)return remaining.every(x=>x===0);
   if(++nodes>320)return false;
   const c=pool[k],options=allowed(c);
   for(let i=options.length-1;i>0;i--){let j=uniform(i+1,word);[options[i],options[j]]=[options[j],options[i]];}
   for(const i of options){remaining[i]--;hands[i].push(c);if(assign(k+1))return true;hands[i].pop();remaining[i]++;}
   return false;
 }
 return assign(0)?hands:null;
}
function easyCard(v,a){
 const legal=v.legal.cards,t=v.trump,ps=v.currentTrick;
 if(!ps.length)return legal.slice().sort((x,y)=>(points(y,t)+strength(y,t))-(points(x,t)+strength(x,t))||order(x,y))[0];
 const w=winner(ps,t),winning=legal.filter(c=>winner(ps.concat({seat:a,card:c}),t)===a);
 if(team(w)===team(a))return legal.slice().sort((x,y)=>points(y,t)-points(x,t)||order(x,y))[0];
 if(winning.length)return winning.slice().sort((x,y)=>strength(x,t)-strength(y,t)||order(x,y))[0];
 return legal.slice().sort((x,y)=>points(x,t)-points(y,t)||strength(x,t)-strength(y,t)||order(x,y))[0];
}
// Estimate whether a current winning card can be beaten by any as-yet
// unobserved card held by an opposing seat still to act.
function danger(c,holder,ps,t,info,own,a){
 const remaining=Array.from({length:4-ps.length},(_,i)=>(ps[0].seat+ps.length+i)%4).filter(i=>team(i)!==team(a));
 let risk=0;
 for(const o of remaining){let threats=0;for(const x of info.unknown){
   if(info.forbidden[o].has(x)||info.known.has(x)&&info.known.get(x)!==o)continue;
   if(suit(x)===suit(c)&&rank(x,t)<rank(c,t))threats+=1;
   else if(suit(c)!==t&&suit(x)===t){const led=suit(ps[0].card);const canFollow=info.unknown.some(y=>suit(y)===led&&!info.forbidden[o].has(y)&&(!info.known.has(y)||info.known.get(y)===o));threats+=canFollow?.10:.85;}
 }risk+=Math.min(1,threats*.28);}
 return Math.min(1,risk);
}
function mediumScores(v,a,info){
 const t=v.trump,ps=v.currentTrick,legal=v.legal.cards,h=v.ownCards,own=team(a),last=ps.length===3;
 const raw=v.trickPoints.map((x,i)=>x+v.runAward[i]+v.bellaAward[i]);
 const need=v.callerTeam===own?1:0,close=v.scores[1-own]>=400||v.scores[own]>=400;
 const urgency=need&&raw[own]<raw[1-own]?1.18:close?1.12:1;
 return legal.map(c=>{
   const p=points(c,t),str=strength(c,t),tr=suit(c)===t;
   let score=0;
   if(!ps.length){
     const top=!info.unknown.some(x=>suit(x)===suit(c)&&rank(x,t)<rank(c,t));
     const remainingTrump=info.unknown.filter(x=>suit(x)===t).length;
     const myTrump=h.filter(x=>suit(x)===t).length;
     const sameSuit=h.filter(x=>suit(x)===suit(c)).length;
     score=top?18+p*.42: -p*.55+str*.8;
     if(tr){score+=top&&remainingTrump>0?13+myTrump*1.6:myTrump>=3?2:-9;if(!remainingTrump)score-=8;}
     else {if(sameSuit===1&&myTrump>0&&!top)score+=7; if(top&&remainingTrump===0)score+=5;}
     if(v.trickNumber===9)score+=top?12:0;
   }else{
     const current=winner(ps,t),next=ps.concat({seat:a,card:c}),w=winner(next,t);
     const oldFriend=team(current)===own,friend=team(w)===own,ourWin=w===a,pot=pts(next.map(x=>x.card),t);
     const wc=next.find(x=>x.seat===w).card,risk=last?0:danger(wc,w,next,t,info,h,a);
     if(friend){score=(1-risk)*(12+pot*urgency)+(oldFriend&&!ourWin?9:0);if(ourWin)score-=str*.85+(tr?4:0);else score+=p*(1-risk)*.9; if(oldFriend&&ourWin)score-=6;}
     else {score=-p*(1.2+urgency*.35)-str*.4-(tr?6:0);if(!oldFriend)score-=pot*.25;}
   }
   // Keep a guaranteed ace and powerful trump if a cheaper equal play exists.
   if(!tr&&c.slice(1)==="A"&&ps.length&&winner(ps.concat({seat:a,card:c}),t)!==a&&team(winner(ps,t))!==own)score-=8;
   if(v.legal.bellaCards.includes(c))score+=3;
   return {card:c,score};
 }).sort((x,y)=>y.score-x.score||order(x.card,y.card));
}
// Lightweight rollout over a hypothetical deal, using only legal moves on each
// hypothetical hand. It does not consult authority state or the real deck.
function rolloutCard(hand,legal,ps,t,a,remaining){
 if(legal.length===1)return legal[0];
 const p=partner(a);
 if(!ps.length){
   let best=-Infinity,choice=legal[0];
   for(const c of legal){const top=!remaining.some(x=>suit(x)===suit(c)&&rank(x,t)<rank(c,t)&&!hand.includes(x));const tr=suit(c)===t;
     const score=(top?24:0)+strength(c,t)*1.2+(top?points(c,t)*.4:-points(c,t)*.65)+(tr?(top?6:-4):0);
     if(score>best){best=score;choice=c;}}
   return choice;
 }
 const w=winner(ps,t),friend=team(w)===team(a),last=ps.length===3;
 let best=-Infinity,choice=legal[0];
 for(const c of legal){const next=ps.concat({seat:a,card:c}),nw=winner(next,t),own=team(nw)===team(a),pot=pts(next.map(p=>p.card),t),tr=suit(c)===t;
   const val=own?(last?pot*2:pot+11)+(nw===p?9:0)-(nw===a?strength(c,t)*.7+(tr?3:0):0): -points(c,t)*2-strength(c,t)*.4-(tr?4:0);
   if(val>best){best=val;choice=c;}
 }return choice;
}
function simulate(v,a,holding,first){
 const t=v.trump,own=team(a),hands=holding.map(x=>x.slice());let ps=v.currentTrick.map(x=>({...x})),actor=a,trick=v.trickNumber;
 const totals=v.trickPoints.map((x,i)=>x+v.runAward[i]+v.bellaAward[i]);
 if(v.legal.bellaCards.includes(first)||v.legal.bellaRunClaims.length)totals[own]+=20;
 let card=first;
 for(;;){
   hands[actor]=remove(hands[actor],card);ps.push({seat:actor,card});
   if(ps.length===4){const w=winner(ps,t);totals[team(w)]+=pts(ps.map(x=>x.card),t)+(trick===9?10:0);if(trick===9)break;trick++;ps=[];actor=w;}
   else actor=(actor+1)%4;
   const legal=legalCards(hands[actor],ps.map(p=>p.card),t);
   card=rolloutCard(hands[actor],legal,ps,t,actor,hands.flat());
 }
 // Unknown future melds are omitted from the rollout; only public awards enter
 // the expected contract score. The base 162 remains conserved.
 const award=settle(totals,v.callerTeam).award,sc=v.scores.map((x,i)=>x+award[i]);
 let val=award[own]-award[1-own];
 if(Math.max(...sc)>=500&&sc[own]!==sc[1-own])val+=sc[own]>sc[1-own]?180:-180;
 return val;
}
function hardCard(v,a,info,word,budget){
 const ranked=mediumScores(v,a,info);if(ranked.length<2||!info.complete)return ranked[0].card;
 const candidates=ranked.slice(0,v.trickNumber>=6?ranked.length:Math.min(4,ranked.length));
 let count=0;const sums=candidates.map(()=>0);
 for(let i=0;i<budget;i++){const h=sampleHolding(v,a,info,word);if(!h)continue;count++;for(let j=0;j<candidates.length;j++)sums[j]+=simulate(v,a,h,candidates[j].card);}
 if(!count)return ranked[0].card;
 let best=-Infinity,result=ranked[0].card;
 for(let i=0;i<candidates.length;i++){const score=sums[i]/count+candidates[i].score*.32;if(score>best){best=score;result=candidates[i].card;}}
 return result;
}
export function chooseAction(v,a,level,m=newMemory(),options={}){
 check(DIFFICULTIES.includes(level),"BOT_BAD_LEVEL");const memory=observe(v,a,m);
 if(v.phase==="bidding")return {action:bid(v,a,level),memory};
 check(v.legal.cards.length,"BOT_NO_PLAY");
 let card;
 if(level==="easy")card=easyCard(v,a);
 else{const info=infer(v,a,memory);
   if(level==="medium")card=mediumScores(v,a,info)[0].card;
   else {const budget=options.samples??8;check(Number.isInteger(budget)&&budget>=1&&budget<=32,"BOT_BAD_BUDGET");
     // Public version and match identifier plus a bot-local seed, never shuffle seed.
     let seed=(options.seed??0x8d12eabc)>>>0;for(const c of v.matchId)seed=Math.imul(seed^c.charCodeAt(0),16777619)>>>0;
     seed=(seed^Math.imul(v.version+1,2654435761)^Math.imul(a+1,2246822519))>>>0;
     card=hardCard(v,a,info,seededWord(seed),budget);}
 }
 const payload={card};if(v.legal.announceRun)payload.announceRun=true;
 if(v.legal.runClaims.length)payload.runs=v.legal.runClaims.map(r=>r.cards.slice());
 if(v.legal.bellaCards.includes(card)||v.legal.bellaRunClaims.length)payload.bella=true;
 check(v.legal.cards.includes(card),"BOT_ILLEGAL_SELECTION");
 return {action:{type:"play",payload},memory};
}
