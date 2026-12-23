// SP-3.4 — legal selection and trick resolution. Trusted state; never accept client snapshots.
import {RULESET,REVISION,SUITS,RANKS,isCardId} from './spades-deck.js';
import {validateBidding} from './spades-bidding.js';
const seatOK=s=>Number.isInteger(s)&&s>=0&&s<4;
const suit=c=>c.split('-')[0],rank=c=>RANKS.indexOf(c.split('-')[1]);
function cardsOK(cards,max){return Array.isArray(cards)&&cards.length<=max&&Array.from(cards).every(isCardId)&&new Set(cards).size===cards.length;}
export function legalCards(hand,ledSuit,broken){
 if(!cardsOK(hand,13)||(ledSuit!==null&&!SUITS.includes(ledSuit))||typeof broken!=='boolean')throw Error('Invalid legal-card inputs');
 if(ledSuit!==null){const following=hand.filter(c=>suit(c)===ledSuit);return following.length?following:[...hand];}
 const other=hand.filter(c=>suit(c)!=='spades');return !broken&&other.length?other:[...hand];
}
export function trickWinner(cards){
 if(!cardsOK(cards,4)||cards.length!==4)throw Error('Exactly four distinct cards required');
 const target=cards.some(c=>suit(c)==='spades')?'spades':suit(cards[0]);
 let best=-1;for(let i=0;i<4;i++)if(suit(cards[i])===target&&(best<0||rank(cards[i])>rank(cards[best])))best=i;
 return best;
}
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const copyBid=b=>({ruleset:b.ruleset,revision:b.revision,deal:{ruleset:b.deal.ruleset,revision:b.deal.revision,dealer:b.deal.dealer,firstSeat:b.deal.firstSeat,hands:b.deal.hands.map(h=>[...h])},bids:[...b.bids],phase:b.phase,turn:b.turn,bidCount:b.bidCount,contracts:[...b.contracts],nilSeats:[...b.nilSeats]});
function derive(bidding,plays){
 validateBidding(bidding);
 if(bidding.phase!=='playing'||bidding.bidCount!==4||!Array.isArray(plays)||plays.length>52)throw Error('Invalid hand history or incomplete bidding');
 const hands=bidding.deal.hands.map(h=>[...h]),tricks=[],taken=[0,0,0,0];
 let leader=bidding.deal.firstSeat,turn=leader,broken=false,current=[];
 const log=[];
 for(const p of plays){
  if(!p||!seatOK(p.seat)||p.seat!==turn||!isCardId(p.card)||!legalCards(hands[turn],current.length?suit(current[0].card):null,broken).includes(p.card))throw Error('Illegal card history');
  hands[turn].splice(hands[turn].indexOf(p.card),1);
  const entry={seat:p.seat,card:p.card};log.push(entry);current.push({...entry});
  if(suit(p.card)==='spades')broken=true;
  if(current.length===4){const winner=current[trickWinner(current.map(x=>x.card))].seat;taken[winner]++;tricks.push({leader,plays:current,winner});leader=winner;turn=winner;current=[];}
  else turn=(turn+1)%4;
 }
 const complete=log.length===52;
 return {ruleset:RULESET,revision:REVISION,bidding:copyBid(bidding),plays:log,hands,phase:complete?'hand-complete':'playing',turn:complete?null:turn,leader,broken,current,tricks,taken};
}
function freeze(x){if(x&&typeof x==='object'){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;}
export function newTrickPlay(bidding){return freeze(derive(bidding,[]));}
export function validateTrickPlay(s){
 if(!s||s.ruleset!==RULESET||s.revision!==REVISION)throw Error('Invalid trick metadata');
 const d=derive(s.bidding,s.plays);
 for(const k of ['hands','phase','turn','leader','broken','current','tricks','taken'])if(!same(s[k],d[k]))throw Error('Inconsistent trick state: '+k);
 return true;
}
export function legalPlays(s,seat){
 validateTrickPlay(s);if(!seatOK(seat))throw Error('Invalid seat');
 return s.phase==='playing'&&s.turn===seat?legalCards(s.hands[seat],s.current.length?suit(s.current[0].card):null,s.broken):[];
}
export function playCard(s,seat,card){
 if(!isCardId(card)||!legalPlays(s,seat).includes(card))throw Error('Illegal card command');
 return freeze(derive(s.bidding,[...s.plays,{seat,card}]));
}
export function trickView(s,seat){
 const legal=legalPlays(s,seat);
 return {ruleset:s.ruleset,revision:s.revision,dealer:s.bidding.deal.dealer,firstSeat:s.bidding.deal.firstSeat,phase:s.phase,turn:s.turn,leader:s.leader,broken:s.broken,bids:[...s.bidding.bids],contracts:[...s.bidding.contracts],nilSeats:[...s.bidding.nilSeats],hand:[...s.hands[seat]],handCounts:s.hands.map(h=>h.length),current:s.current.map(p=>({...p})),tricks:s.tricks.map(t=>({leader:t.leader,plays:t.plays.map(p=>({...p})),winner:t.winner})),taken:[...s.taken],legalPlays:legal};
}
