// SP-3.7 — atomic settlement + public completed-hand review. Trusted controller only.
import {RULESET,REVISION,validateDeal,seededFixtureDeck,dealFromFixtureDeck} from './spades-deck.js';
import {newBidding,confirmBid} from './spades-bidding.js';
import {legalCards,trickWinner,newTrickPlay,legalPlays,playCard} from './spades-trick.js';
import {newScoreLedger,settleHand,scorePartnership} from './spades-score.js';
const freeze=x=>{if(x&&typeof x==='object'){Object.values(x).forEach(freeze);Object.freeze(x);}return x;};
const seatOK=x=>Number.isInteger(x)&&x>=0&&x<4;
const ints=(x,n,min,max)=>Array.isArray(x)&&x.length===n&&Array.from(x).every(v=>Number.isSafeInteger(v)&&v>=min&&v<=max);
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
// No review is returned unless canonical settlement succeeds. No separate client reveal command.
export function completeHand(ledger,handNumber,hand){
 const next=settleHand(ledger,handNumber,hand),e=next.entries.at(-1);
 const review={ruleset:RULESET,revision:REVISION,handNumber:e.handNumber,dealer:e.dealer,bids:[...e.bids],taken:[...e.taken],previousScores:[...ledger.scores],scores:[...e.scores],bags:[...e.bags],breakdown:e.breakdown.map(b=>({...b,nilOutcomes:b.nilOutcomes.map(n=>({...n}))})),originalHands:hand.bidding.deal.hands.map(h=>[...h]),tricks:hand.tricks.map(t=>({leader:t.leader,plays:t.plays.map(p=>({seat:p.seat,card:p.card})),winner:t.winner}))};
 return freeze({ledger:next,review});
}
// Validate the public representation for rendering, not as a source of online authority.
// Verify the complete deck, chronological legal play, winners and canonical scoring.
export function validateHandReview(r){
 if(!r||r.ruleset!==RULESET||r.revision!==REVISION||!Number.isSafeInteger(r.handNumber)||r.handNumber<1||!seatOK(r.dealer)||!ints(r.bids,4,0,13)||!ints(r.taken,4,0,13)||!ints(r.previousScores,2,-Number.MAX_SAFE_INTEGER,Number.MAX_SAFE_INTEGER)||!ints(r.scores,2,-Number.MAX_SAFE_INTEGER,Number.MAX_SAFE_INTEGER)||!ints(r.bags,2,0,9)||!Array.isArray(r.breakdown)||r.breakdown.length!==2||!Array.isArray(r.tricks)||r.tricks.length!==13)throw Error('Invalid settled review');
 validateDeal({ruleset:RULESET,revision:REVISION,dealer:r.dealer,firstSeat:(r.dealer+1)%4,hands:r.originalHands});
 const remaining=r.originalHands.map(h=>[...h]),taken=[0,0,0,0];let leader=(r.dealer+1)%4,broken=false;
 for(const t of r.tricks){
  if(!t||t.leader!==leader||!Array.isArray(t.plays)||t.plays.length!==4)throw Error('Invalid review trick');
  let led=null;
  for(let j=0;j<4;j++){const p=t.plays[j],s=(leader+j)%4;if(!p||p.seat!==s||!legalCards(remaining[s],led,broken).includes(p.card))throw Error('Invalid review play');remaining[s].splice(remaining[s].indexOf(p.card),1);const suit=p.card.split('-')[0];if(j===0)led=suit;if(suit==='spades')broken=true;}
  const winner=t.plays[trickWinner(t.plays.map(p=>p.card))].seat;if(t.winner!==winner)throw Error('Invalid review winner');taken[winner]++;leader=winner;
 }
 if(!same(taken,r.taken)||remaining.some(h=>h.length))throw Error('Invalid review counts');
 for(let team=0;team<2;team++){const b=r.breakdown[team];if(!b)throw Error('Missing breakdown');const expected=scorePartnership([r.bids[team],r.bids[team+2]],[taken[team],taken[team+2]],b.priorBags);if(Object.keys(expected).some(k=>k==='nilOutcomes'?(!Array.isArray(b[k])||b[k].length!==expected[k].length||expected[k].some((o,i)=>!b[k][i]||Object.keys(o).some(p=>b[k][i][p]!==o[p]))):b[k]!==expected[k])||r.bags[team]!==b.newBags||r.scores[team]!==r.previousScores[team]+b.delta)throw Error('Inconsistent review settlement');}
 return true;
}
// Produce a completed tabletop projection with no remaining cards or legal play/bid commands.
// Names/avatars/status come from the already public tabletop metadata, not private game state.
export function settledTabletopView(v,review){
 validateHandReview(review);
 if(!v||!seatOK(v.localSeat))throw Error('Invalid tabletop seat');
 return {...v,phase:'hand-complete',handNumber:review.handNumber,dealer:review.dealer,turn:null,hand:[],trick:[],winner:null,trumpBroken:true,event:'settle',legalCards:[],legalBids:[],hint:null,history:review.tricks.map((tr,i)=>({text:'Trick '+(i+1)+': '+(v.players?.find(p=>p.seat===tr.winner)?.name??('Seat '+(tr.winner+1)))+' won.'})),review,teams:review.scores.map((score,i)=>({score,bags:review.bags[i]})),players:[0,1,2,3].map(i=>{const p=Array.isArray(v.players)?v.players.find(x=>x.seat===i):null;return {seat:i,name:p?.name,avatar:p?.avatar,status:p?.status,bid:review.bids[i],tricks:review.taken[i],count:0};})};
}
export function completeSpadesTabletopHand(v,ledger,handNumber,hand){
 const {ledger:next,review}=completeHand(ledger,handNumber,hand);
 return {ledger:next,view:settledTabletopView(v,review)};
}
// Explicit deterministic preview only; play two real legal hands through the canonical engine.
let demo=null;
export function settlementPreview(v){
 if(!demo){let ledger=newScoreLedger();for(let i=0;i<2;i++){let b=newBidding(dealFromFixtureDeck(seededFixtureDeck(42+i),i));while(b.phase==='bidding')b=confirmBid(b,b.turn,[1,1,1,1][b.turn]);let h=newTrickPlay(b);while(h.phase==='playing'){const s=h.turn;h=playCard(h,s,legalPlays(h,s)[0]);}const done=completeHand(ledger,i+1,h);ledger=done.ledger;demo=done.review;}}
 return settledTabletopView(v,demo);
}
