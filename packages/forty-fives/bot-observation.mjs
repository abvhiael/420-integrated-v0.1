import * as E from './engine.mjs';
function observationModule(E){
  const freeze=x=>{if(x&&typeof x==="object"){Object.values(x).forEach(freeze);Object.freeze(x);}return x;};
  const copyPlays=plays=>plays.map(({seat,card})=>({seat,card}));
  function observeForBot(state,seat){
    if(!Number.isInteger(seat)||seat!==state.active||!["rob","trick"].includes(state.phase))throw Error("bot requires active rob/play seat");
    const n=state.config.seats,hand=[...state.hands[seat]],options={...state.config.options,dealPackets:[...state.config.options.dealPackets]};
    const tricks=state.tricks.map(tr=>({winner:tr.winner,plays:copyPlays(tr.plays)})),current=copyPlays(state.current);
    // Only the public fact of exchange/refusal, and the observer's own discarded card, are exposed.
    let exchange=null;
    for(let i=state.history.length-1;i>=0;i--){
      const action=state.history[i],type=action.type;
      if(type==="deal")break;
      if(type==="rob"||type==="decline"){
        exchange={seat:action.seat,type};
        if(type==="rob"&&action.seat===seat)exchange.ownDiscard=action.card;
        break;
      }
    }
    const legal=state.phase==="rob"?[null,...hand]:E.legalCards(hand,current[0]?.card??null,state.trump,options);
    const remaining=Array.from({length:n},(_,i)=>5-tricks.length-(current.some(p=>p.seat===i)?1:0));
    return freeze({version:1,seat,seats:n,revision:state.revision,phase:state.phase,hand,teams:[...state.teams],scores:[...state.scores],options,trump:state.trump,turned:state.turned,dealer:state.dealer,handNo:state.handNo,tricks,current,remaining,exchange,legal});
  }
  return {observeForBot};
}
export const {observeForBot}=observationModule(E);
