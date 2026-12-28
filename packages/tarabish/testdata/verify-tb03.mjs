// Qualification driver: expected primitive values come from TB-02, not a second simulator.
// Produce full-transition canonical digests for the independent Go engine to replay.
import * as E from "../engine.mjs";
import {readFileSync,writeFileSync} from "node:fs";
import {createHash} from "node:crypto";
const v=JSON.parse(readFileSync(new URL("tb02-vectors.json",import.meta.url),"utf8"));
const extra=JSON.parse(readFileSync(new URL("tb03-vectors.json",import.meta.url),"utf8"));
function canonical(x){if(Array.isArray(x))return x.map(canonical);if(x!==null&&typeof x==="object")return Object.fromEntries(Object.keys(x).sort().map(k=>[k,canonical(x[k])]));return x;}
function qualify(E,v,extra,digest){
 const c=x=>JSON.stringify(canonical(x));
 let assertions=0,accepted=0,rejected=0,hands=0,matches=0,projections=0,primitive=[],scenarios=[];
 const eq=(a,b,label)=>{assertions++;if(c(a)!==c(b))throw Error(label+": expected "+c(b)+" got "+c(a));};
 const ok=(a,l)=>eq(!!a,true,l);
 const all=E.DECK;
 function expect(op,args,actual,expected,label=op){eq(actual,expected,label);primitive.push({op,args,expected});}
 function err(fn){try{fn();return null}catch(e){return e.message}}
 const sorted=xs=>xs.slice().sort((a,b)=>all.indexOf(a)-all.indexOf(b));
 const defaultP=v.profile;
 expect("deck",{},all,v.deck);
 for(let dealer=0;dealer<4;dealer++){let expected=Array.from({length:4},(_,seat)=>({seat,visible:[],kitty:[]}));for(let i=0;i<12;i++){const a=(dealer+1+i%4)%4;expected[a][i<8?"visible":"kitty"].push(...v.deck.slice(i*3,i*3+3));}expect("deal",{deck:v.deck,dealer},E.deal(v.deck,dealer),expected);}
 for(const t of v.suits){let sum=0;for(const a of all){const tr=a[0]===t,r=a.slice(1),arr=tr?v.ranking.trump:v.ranking.plain,vals=tr?v.ranking.trumpPoints:v.ranking.plainPoints;expect("rank",{card:a,trump:t},E.rank(a,t),arr.indexOf(r));expect("points",{card:a,trump:t},E.points(a,t),vals[arr.indexOf(r)]);sum+=E.points(a,t);for(const b of all){if(a===b)continue;let expected;if(a[0]===b[0])expected=arr.indexOf(a.slice(1))<arr.indexOf(b.slice(1))?0:1;else expected=b[0]===t?1:0;expect("winner",{cards:[a,b],trump:t},E.winnerOffset([a,b],t),expected);}}eq(sum+10,162,"point conservation");}
 for(const x of v.winners){expect("winner",{cards:x.cards,trump:x.trump},E.winnerOffset(x.cards,x.trump),x.winnerOffset);eq(x.cards.reduce((a,b)=>a+E.points(b,x.trump),0),x.points,"trick points");}
 // All 24 suit permutations of each canonical legal move case.
 function perms(a){return a.length===0?[[]]:a.flatMap((x,i)=>perms(a.filter((_,j)=>j!==i)).map(p=>[x,...p]));}
 for(const p of perms(v.suits)){const ren=x=>p[v.suits.indexOf(x[0])]+x.slice(1);for(const x of v.legal){const hand=x.hand.map(ren),trick=x.trick.map(ren),trump=ren(x.trump);expect("legal",{hand,trick,trump},E.legalCards(hand,trick,trump),sorted(x.expected.map(ren)),x.id);}}
 for(const x of v.segments)expect("runs",{cards:x.cards,trump:x.trump},E.runs(x.cards,x.trump),x.expected,x.id);
 for(const x of v.contests)expect("contest",{keys:x.keys,totals:x.totals},E.contest(x.keys,x.totals),{winner:x.winner,award:x.award},x.id);
 for(const x of v.bidding){const profile={...defaultP,...x.flags};expect("passAllowed",{profile,scores:x.scores,dealer:x.dealer,passes:x.passes},E.passAllowed(profile,x.scores,x.dealer,x.passes),x.passAllowed);}
 for(const x of v.bella){const args={original:x.original,played:x.played,card:x.card,claimedRuns:x.run?[x.run]:[],claim:x.claim,allowFirstBella:!!x.allowFirstBella,priorAward:!!x.priorAward,trump:"H"};let actual;try{actual={award:E.bellaCheck(args).award,error:null};}catch(e){actual={award:0,error:e.message};}expect("bella",args,actual,{award:x.award??0,error:x.error??null},x.id);}
 for(const x of [...v.settlements,...extra.settlements])expect("settle",{raw:x.raw,caller:x.callerTeam},E.settle(x.raw,x.callerTeam),{award:x.award,outcome:x.outcome},x.id);
 for(let total=162;total<=282;total++)for(const caller of [0,1])for(const diff of [-1,0,1]){const n=Math.floor(total/2)+diff,raw=caller===0?[n,total-n]:[total-n,n];let outcome=n>total-n?"made":n===total-n?"half-bate":"bate";let award=outcome==="made"?raw:caller===0?[0,outcome==="bate"?total:raw[1]]:[outcome==="bate"?total:raw[0],0];expect("settle",{raw,caller},E.settle(raw,caller),{award,outcome});}
 for(const x of v.matches){const scores=x.scores.map((n,i)=>n+x.award[i]);eq(scores,x.expected,"score accumulation");expect("matchWinner",{scores},E.matchWinner(scores),x.winner);}
 for(const seed of extra.seeds){const d=E.shuffle(E.seededWord(seed));eq(d,E.shuffle(E.seededWord(seed)),"seed reproducibility");eq(sorted(d),all,"seeded conservation");primitive.push({op:"shuffle",args:{seed},expected:d});}
 // The rejection sampler must discard the incomplete residue interval.
 let words=[0xffffffff,0xfffffffe,7],calls=0;const u=E.uniform(10,()=>{calls++;return words.shift();});expect("uniform",{n:10,words:[0xffffffff,0xfffffffe,7]}, {value:u,calls},{value:7,calls:3});
 for(const p of [{forcedDealer:null},{forcedDealer:1},{unknown:true},{target:499},null])expect("invalidProfile",{profile:p},err(()=>E.profile(p)),"INVALID_COMMAND");
 for(const d of [all.slice(0,35),[...all.slice(0,35),all[0]],["X6",...all.slice(1)]])expect("invalidDeck",{deck:d,dealer:0},err(()=>E.newMatch(defaultP,0,d)),"INVALID_COMMAND");
 expect("invalidDeck",{deck:all,dealer:4},err(()=>E.newMatch(defaultP,4,all)),"INVALID_COMMAND");
 function checkState(s){
   const original=s.packets.flatMap(x=>x.visible.concat(x.kitty));
   eq(sorted(original),all,"packet conservation");
   const played=s.completedTricks.flatMap(x=>x.plays.map(y=>y.card));
   const pending=s.currentTrick.length===4?[]:s.currentTrick.map(x=>x.card);
   const unplayed=s.hands.flat();
   const kitty=s.trump===null?s.packets.flatMap(x=>x.kitty):[];
   eq(sorted([...played,...pending,...unplayed,...kitty]),all,"live card conservation");
   eq(sorted(s.captured.flat()),sorted(played),"captured ownership");
   const points=[0,0];for(const t of s.completedTricks){eq(t.plays.length,4,"four cards");points[t.winner%2]+=t.points;eq(t.points,t.plays.reduce((sum,p)=>sum+E.points(p.card,s.trump),0)+(t.number===9?10:0),"trick arithmetic");}
   eq(s.trickPoints,points,"captured points");
   if(s.lastBonus)eq(s.completedTricks.length,9,"last bonus once");
   const show=s.phase==="hand_complete"||s.phase==="match_complete";
   let views=[];
   for(const a of [-1,0,1,2,3]){const w=E.project(s,a);views.push(w);projections++;
     eq(w.ownCards,a<0?[]:s.hands[a],"private hand");eq(w.ownKitty,a<0||s.trump===null?[]:s.packets[a].kitty,"private kitty");
     ok(!("hands" in w)&&!("packets" in w)&&!("claims" in w)&&!("history" in w)&&!("captured" in w),"no authority snapshot leakage");
     eq(w.completedDeal!==null,a>=0&&show,"complete deal visibility");
     eq(w.winningRuns,s.runWinner===null?[]:s.claims[s.runWinner],"sealed claims");
     if(a!==s.activeSeat)ok(!w.legal.pass&&!w.legal.call.length&&!w.legal.cards.length&&!w.legal.runClaims.length&&!w.legal.bellaCards.length&&!w.legal.bellaRunClaims.length,"inactive legal actions");
   }
   return views;
 }
 function start(id,profile,dealer,deck,scores){
   let state=E.newMatch(profile,dealer,deck,id);if(scores)state.scores=scores.slice(); // trusted synthetic checkpoint only
   const scenario={id,profile,dealer,deck,scores:scores??null,initialDigest:digest(c({state,views:checkState(state)})),steps:[]};scenarios.push(scenario);
   function action(type,payload,actor,error=null,overrides={}){
     const command={rulesVersion:v.rulesVersion,matchId:id,commandId:"c"+scenario.steps.length,expectedVersion:state.version,type,payload,...overrides};
     const before=c(state),r=E.apply(state,command,actor);
     eq(c(state),before,"input mutation");
     eq(r.error,error,id+" "+type+" "+scenario.steps.length);eq(r.accepted,error===null,"accepted flag");eq(r.version,state.version+(error===null?1:0),"version increment");
     if(error!==null){eq(c(r.state),before,"atomic rejection");eq(r.events,[],"rejected events");eq(r.eventIds,[],"rejected event IDs");rejected++;}
     else {accepted++;eq(r.eventIds,r.events.map((_,i)=>r.version+":"+i),"event ids");if(r.events.includes("hand_settled"))hands++;if(r.events.includes("match_complete"))matches++;}
     state=r.state;const views=checkState(state);eq(r.view,E.project(state,actor),"response projection");
     scenario.steps.push({actor,command,error,digest:digest(c({result:r,views}))});return state;
   }
   return {action,get state(){return state;}};
 }
 function fixture(h,id=h.id,scores=null){const r=start(id,defaultP,h.dealer,v.deck,scores);r.action("call",{suit:h.trump},h.callerSeat);for(const t of h.tricks){for(const p of t.plays){const {seat,...payload}=p;r.action("play",payload,seat);}const s=r.state;eq(s.completedTricks.at(-1),{number:t.number,lead:t.lead,plays:t.plays.map(p=>({seat:p.seat,card:p.card})),winner:t.winner,points:t.points},"exact trick");r.action("advance_trick",{},-1);}const s=r.state;eq(s.trickPoints,h.expected.trickPoints,"fixture trick score");eq(s.runAward,h.expected.runs,"fixture runs");eq(s.bellaAward,h.expected.bella,"fixture Bella");eq(s.lastHandResult.raw,h.expected.raw,"fixture raw");eq(s.lastHandResult.award,h.expected.award,"fixture award");eq(s.lastHandResult.outcome,h.expected.outcome,"fixture outcome");return r;}
 for(const h of v.fullHands){const r=fixture(h);r.action("advance_trick",{},-1,"WRONG_PHASE");r.action("advance_hand",{deck:v.deck},-1);eq(r.state.dealer,h.expected.nextDealer,"rotate dealer");}
 const tie=fixture(v.fullHands[0],"terminal-tie-checkpoint",[424,438]);eq(tie.state.scores,[512,512],"exact tie");eq(tie.state.phase,"hand_complete","continue tied match");tie.action("advance_hand",{deck:v.deck},-1);
 // A second actual hand from the tied state must settle before winner evaluation.
 function playHand(r,callSuit,declare,skip=0){
   for(let i=0;i<skip;i++){let a=r.state.activeSeat;if(!E.legalActions(r.state,a).pass)break;r.action("pass",{},a);}
   r.action("call",{suit:callSuit},r.state.activeSeat);
   while(r.state.phase==="playing"||r.state.phase==="trick_complete"){
     const s=r.state;if(s.phase==="trick_complete"){r.action("advance_trick",{},-1);continue;}
     const a=s.activeSeat,legal=E.legalActions(s,a),payload={card:legal.cards[0]};
     if(declare&&legal.announceRun)payload.announceRun=true;
     if(declare&&legal.runClaims.length)payload.runs=legal.runClaims.map(x=>x.cards);
     if(declare&&(legal.bellaCards.includes(payload.card)||legal.bellaRunClaims.length))payload.bella=true;
     r.action("play",payload,a);
   }
 }
 playHand(tie,"H",false);ok(tie.state.phase==="match_complete"||tie.state.scores[0]===tie.state.scores[1],"tied match continuation");
 for(const x of extra.handSeeds){const r=start("contract-"+x.outcome,defaultP,3,E.shuffle(E.seededWord(x.seed)));playHand(r,"H",false);eq(r.state.lastHandResult.raw,x.raw,"real contract raw");eq(r.state.lastHandResult.award,x.award,"real contract award");eq(r.state.lastHandResult.outcome,x.outcome,"real contract outcome");}
 // Exact score example, maximum physically realizable 282-point hand.
 const maxHands=extra.maxHands;let maxDeck=[];for(let k=0;k<3;k++)for(let a=0;a<4;a++)maxDeck.push(...maxHands[a].slice(k*3,k*3+3));
 eq(sorted(maxDeck),all,"maximum deck");const max=start("maximum-282",defaultP,3,maxDeck);
 max.action("call",{suit:"H"},0);
 while(max.state.phase==="playing"||max.state.phase==="trick_complete"){
   const s=max.state;if(s.phase==="trick_complete"){max.action("advance_trick",{},-1);continue;}
   const a=s.activeSeat,legal=E.legalActions(s,a),payload={card:legal.cards[0]};
   // All trumps and clubs belong to NS. N must announce two fifties;
   // lead HJ first and use the second-turn reveal to show Bella.
   if(a===0&&s.trickNumber===1){payload.card="HJ";payload.announceRun=true;}
   if(a===0&&s.trickNumber===2){payload.runs=legal.runClaims.map(x=>x.cards);payload.bella=true;}
   max.action("play",payload,a);
 }
 eq(max.state.lastHandResult.raw,[282,0],"maximum real hand");eq(max.state.runAward,[100,0],"two fifties");eq(max.state.bellaAward,[20,0],"maximum Bella");
 // Real transitions and rejection cases, including invalid move, forged and duplicate declarations.
 const bad=start("atomic-rejections",defaultP,3,v.deck);
 bad.action("play",{card:"C6"},0,"WRONG_PHASE");
 bad.action("call",{suit:"H"},1,"WRONG_TURN");
 bad.action("call",{suit:"X"},0,"INVALID_COMMAND");
 bad.action("call",{suit:"H",actor:0},0,"INVALID_COMMAND");
 bad.action("call",{suit:"H"},-1,"UNAUTHORIZED");
 bad.action("call",{suit:"H"},0,"STALE_VERSION",{expectedVersion:1});
 for(let i=0;i<3;i++)bad.action("pass",{},i);
 bad.action("pass",{},3,"FORCED_CALL");bad.action("call",{suit:"H"},3);
 bad.action("play",{card:"C5"},0,"INVALID_CARD");bad.action("play",{card:"C9"},0,"INVALID_CARD");
 bad.action("play",{card:"C6",runs:[["C6","C7","C8"]]},0,"INVALID_DECLARATION");
 bad.action("play",{card:"C6",bella:true},0,"INVALID_DECLARATION");
 bad.action("play",{card:"C6",announceRun:null},0,"INVALID_DECLARATION");
 bad.action("play",{card:"C6",announceRun:true},0);
 bad.action("play",{card:"D6"},1,"INVALID_CARD");
 bad.action("play",{card:"DQ"},1,"ILLEGAL_MOVE");
 bad.action("play",{card:"C9"},1);bad.action("play",{card:"CQ"},2);bad.action("play",{card:"H9"},3);
 bad.action("advance_trick",{},0,"UNAUTHORIZED");bad.action("advance_trick",{},-1);
 bad.action("play",{card:"D6",runs:[["D6","D7","D8"]]},3,"INVALID_DECLARATION");
 bad.action("play",{card:"D6"},3);
 bad.action("play",{card:"D9",announceRun:true},0,"INVALID_DECLARATION");
 bad.action("play",{card:"D9",runs:[["C6","C7","C8"],["C6","C7","C8"]]},0,"INVALID_DECLARATION");
 bad.action("play",{card:"D9",runs:[["C6","C7","D8"]]},0,"INVALID_DECLARATION");
 bad.action("play",{card:"D9",runs:[["C6","C7","C8"]]},0);
 bad.action("play",{card:"DQ"},1);bad.action("play",{card:"H6"},2);bad.action("advance_trick",{},-1);
 bad.action("abandon",{reason:"test"},-1);bad.action("play",{card:"CK"},2,"TERMINAL");
 const lapse=start("missed-reveal",{...defaultP},3,v.deck);lapse.action("call",{suit:"H"},0);lapse.action("play",{card:"C6",announceRun:true},0);lapse.action("play",{card:"C9"},1);lapse.action("play",{card:"CQ"},2);lapse.action("play",{card:"H9"},3);lapse.action("advance_trick",{},-1);lapse.action("play",{card:"D6"},3);lapse.action("play",{card:"D9",runs:[]},0);lapse.action("play",{card:"DQ"},1);lapse.action("play",{card:"H6"},2);eq(lapse.state.runAward,[0,0],"missed reveal no award");
 const redeal=start("all-pass",{...defaultP,forcedDealer:false},3,v.deck);for(let a=0;a<4;a++)redeal.action("pass",{},a);eq(redeal.state.phase,"redeal_pending","redeal phase");eq(redeal.state.scores,[0,0],"redeal zero");redeal.action("advance_hand",{deck:v.deck.slice(0,35)},-1,"INVALID_COMMAND");redeal.action("advance_hand",{deck:v.deck},-1);eq(redeal.state.dealer,0,"redeal rotation");
 for(const x of v.bidding.filter(x=>x.flags.forceAbove400)){let p={...defaultP,...x.flags},r=start("forced-"+scenarios.length,p,x.dealer,v.deck,x.scores);for(let k=0;k<x.passes;k++)r.action("pass",{},r.state.activeSeat);let a=r.state.activeSeat;eq(E.legalActions(r.state,a).pass,x.passAllowed,"forced profile");r.action("pass",{},a,x.passAllowed?null:"FORCED_CALL");}
 for(const seed of extra.matchSeeds){const r=start("seed-"+seed,defaultP,seed%4,E.shuffle(E.seededWord(seed)));let h=0;while(r.state.phase!=="match_complete"){if(++h>40)throw Error("match did not terminate");if(r.state.phase==="hand_complete")r.action("advance_hand",{deck:E.shuffle(E.seededWord((seed*65537+h)>>>0))},-1);playHand(r,v.suits[(seed+h)%4],h%2===0,(seed+h)%4);}ok(r.state.winnerTeam!==null,"match winner");eq(r.state.history.length,h,"history");r.action("advance_hand",{deck:v.deck},-1,"TERMINAL");}
 // Defensively returned state and views must be independently mutable.
 let s=E.newMatch(defaultP,3,v.deck);let a=E.project(s,0);a.ownCards.pop();eq(s.hands[0].length,6,"projection copy");
 const receipt={assertions,primitives:primitive.length,scenarios:scenarios.length,accepted,rejected,hands,matches,projections};
 return {primitive,scenarios,receipt};
}
const secure=E.secureDeal();
if(!Number.isInteger(secure.dealer)||secure.dealer<0||secure.dealer>3||secure.deck.length!==36||new Set(secure.deck).size!==36||!secure.deck.every(c=>E.DECK.includes(c)))throw Error("secure deal integrity");
const result=qualify(E,v,extra,s=>createHash("sha256").update(s).digest("hex"));
writeFileSync(process.argv[2],JSON.stringify(result));
console.log(JSON.stringify(result.receipt,null,2));
