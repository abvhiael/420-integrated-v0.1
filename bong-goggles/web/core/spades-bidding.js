// SP-3.3 — bidding state machine over the validated SP-3.2 deal.
import {RULESET,REVISION,validateDeal} from './spades-deck.js';
const validBid=b=>Number.isInteger(b)&&b>=0&&b<=13;
const bidSeat=s=>Number.isInteger(s)&&s>=0&&s<4;
const choices=Object.freeze(Array.from({length:14},(_,i)=>i));
function derive(deal,bids){
 validateDeal(deal);
 if(!Array.isArray(bids)||bids.length!==4)throw Error('Invalid bid inventory');
 let count=0,missing=false;const contracts=[0,0],nilSeats=[];
 for(let i=0;i<4;i++){
  const s=(deal.firstSeat+i)%4,b=bids[s];
  if(b===null){missing=true;continue;}
  if(missing||!validBid(b))throw Error('Invalid or noncontiguous confirmed bids');
  count++;contracts[s%2]+=b;
 }
 for(let s=0;s<4;s++)if(bids[s]===0)nilSeats.push(s);
 return {phase:count===4?'playing':'bidding',turn:(deal.firstSeat+count)%4,bidCount:count,contracts,nilSeats};
}
const exactArray=(a,b)=>Array.isArray(a)&&a.length===b.length&&b.every((v,i)=>a[i]===v);
function stateFrom(deal,bids){
 const result=derive(deal,bids);
 const cloned=Object.freeze({ruleset:deal.ruleset,revision:deal.revision,dealer:deal.dealer,firstSeat:deal.firstSeat,hands:Object.freeze(deal.hands.map(h=>Object.freeze([...h])))});
 return Object.freeze({ruleset:RULESET,revision:REVISION,deal:cloned,bids:Object.freeze([...bids]),...result,contracts:Object.freeze(result.contracts),nilSeats:Object.freeze(result.nilSeats)});
}
export function newBidding(deal){return stateFrom(deal,[null,null,null,null]);}
// Trusted restore only; client commands never supply state.
export function validateBidding(state){
 if(!state||state.ruleset!==RULESET||state.revision!==REVISION)throw Error('Invalid bidding metadata');
 const d=derive(state.deal,state.bids);
 if(state.phase!==d.phase||state.turn!==d.turn||state.bidCount!==d.bidCount||!exactArray(state.contracts,d.contracts)||!exactArray(state.nilSeats,d.nilSeats))throw Error('Inconsistent bidding state');
 return true;
}
export function legalBids(state,seat){
 validateBidding(state);if(!bidSeat(seat))throw Error('Invalid seat');
 return state.phase==='bidding'&&state.turn===seat&&state.bids[seat]===null?[...choices]:[];
}
export function confirmBid(state,seat,bid){
 validateBidding(state);
 if(!bidSeat(seat)||!validBid(bid)||state.phase!=='bidding'||state.turn!==seat||state.bids[seat]!==null)throw Error('Invalid bid command');
 const bids=[...state.bids];bids[seat]=bid;return stateFrom(state.deal,bids);
}
// Projection contains no opponent card identities.
export function biddingView(state,seat){
 const legal=legalBids(state,seat);
 return {ruleset:state.ruleset,revision:state.revision,dealer:state.deal.dealer,firstSeat:state.deal.firstSeat,phase:state.phase,turn:state.turn,bidCount:state.bidCount,bids:[...state.bids],contracts:[...state.contracts],nilSeats:[...state.nilSeats],hand:[...state.deal.hands[seat]],handCounts:state.deal.hands.map(h=>h.length),legalBids:legal};
}
