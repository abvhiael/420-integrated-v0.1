// SP-3.8 trusted in-memory match controller. Never bind untrusted callers to seat or lifecycle authority.
import {RULESET,REVISION,newSecureDeal,nextSecureDeal,newSeededFixture,nextSeededFixture} from './spades-deck.js';
import {newBidding,confirmBid,biddingView} from './spades-bidding.js';
import {newTrickPlay,playCard,trickView} from './spades-trick.js';
import {newScoreLedger} from './spades-score.js';
import {completeHand} from './spades-settlement.js';
export const MATCH_TARGET=500;
const validID=id=>typeof id==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(id);
const terminal=phase=>phase==='match-complete'||phase==='abandoned';
export function matchWinner(scores){
 if(!Array.isArray(scores)||scores.length!==2||!Number.isSafeInteger(scores[0])||!Number.isSafeInteger(scores[1]))throw Error('Invalid match scores');
 return scores[0]===scores[1]||Math.max(...scores)<MATCH_TARGET?null:(scores[0]>scores[1]?0:1);
}
function controller(id,parent,ancestors,initial,nextDeal){
 if(!validID(id)||ancestors.has(id))throw Error('Invalid or reused match ID');
 const lineage=new Set([...ancestors,id]);let bidding=newBidding(initial),hand=null,ledger=newScoreLedger(),phase='bidding',version=0,ordinal=1,lastReview=null,winner=null,successor=null;
 const guard=(matchID,expected,allowed)=>{
  if(matchID!==id||!Number.isSafeInteger(expected)||expected!==version||version===Number.MAX_SAFE_INTEGER||!allowed.includes(phase))throw Error('Invalid, stale or terminal match command');
 };
 const dealer=()=>bidding.deal.dealer;
 const summary=()=>terminal(phase)?{matchId:id,rematchOf:parent,status:phase,winnerTeam:winner,completedHands:ledger.entries.length,scores:[...ledger.scores],bags:[...ledger.bags],entries:structuredClone(ledger.entries)}:null;
 function project(seat){
  if(!Number.isInteger(seat)||seat<0||seat>3)throw Error('Invalid seat');
  const active=phase==='bidding'?biddingView(bidding,seat):phase==='playing'?trickView(hand,seat):null;
  return {ruleset:RULESET,revision:REVISION,matchId:id,rematchOf:parent,version,phase,target:MATCH_TARGET,handNumber:ordinal,dealer:dealer(),scores:[...ledger.scores],bags:[...ledger.bags],completedHands:ledger.entries.length,winnerTeam:winner,tiedAtTarget:phase==='hand-complete'&&ledger.scores[0]===ledger.scores[1]&&ledger.scores[0]>=MATCH_TARGET,active,lastReview:lastReview?structuredClone(lastReview):null,summary:summary(),canAdvance:phase==='hand-complete',canRematch:terminal(phase)&&successor===null,rematchId:successor};
 }
 // All changes are committed only after the canonical engine operation succeeds.
 function bid(matchID,expected,seat,value){
  guard(matchID,expected,['bidding']);const b=confirmBid(bidding,seat,value),h=b.phase==='playing'?newTrickPlay(b):null;
  bidding=b;hand=h;phase=b.phase;version++;
 }
 function play(matchID,expected,seat,card){
  guard(matchID,expected,['playing']);const h=playCard(hand,seat,card);
  if(h.phase==='hand-complete'){const done=completeHand(ledger,ledger.nextHand,h);const w=matchWinner(done.ledger.scores);ledger=done.ledger;lastReview=done.review;winner=w;phase=w===null?'hand-complete':'match-complete';hand=null;}
  else hand=h;
  version++;
 }
 function advance(matchID,expected){
  guard(matchID,expected,['hand-complete']);const b=newBidding(nextDeal(dealer(),ledger.nextHand));bidding=b;hand=null;ordinal=ledger.nextHand;phase='bidding';version++;
 }
 function abandon(matchID,expected){
  guard(matchID,expected,['bidding','playing','hand-complete']);hand=null;phase='abandoned';winner=null;version++;
 }
 function rematch(matchID,expected,newID){
  guard(matchID,expected,['match-complete','abandoned']);if(successor!==null||!validID(newID)||lineage.has(newID))throw Error('Invalid or duplicate rematch');
  const result=controller(newID,id,lineage,newSecureDeal(),nextSecureDeal);successor=newID;version++;return result;
 }
 return Object.freeze({project,bid,play,advance,abandon,rematch});
}
export function newMatch(id){if(!validID(id))throw Error('Invalid match ID');return controller(id,null,new Set(),newSecureDeal(),nextSecureDeal);}
// Deterministic qualification only: never use this entry point for online commands.
export function newFixtureMatch(id,seed){return controller(id,null,new Set(),newSeededFixture(seed),(dealer,ordinal)=>nextSeededFixture((seed+ordinal-1)>>>0,dealer));}

// Browser-local journal restoration only. The caller supplies validated deal records;
// this never accepts an externally supplied score, winner, or derived state.
export function newLocalReplayMatch(id,initial,nextDeal){
 if(typeof nextDeal!=='function')throw Error('Local deal provider required');
 return controller(id,null,new Set(),structuredClone(initial),(dealer,ordinal)=>{
  const d=nextDeal(dealer,ordinal);if(d?.dealer!==(dealer+1)%4)throw Error('Local dealer rotation mismatch');return structuredClone(d);
 });
}
