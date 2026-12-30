import * as E from './engine.mjs';
function policyModule(E){
  const difficulties=Object.freeze(["easy","standard","expert"]);
  const clamp=(v,a,b)=>Math.max(a,Math.min(b,v));
  const strength=(c,o)=>E.rankOrder(E.effectiveSuit(c,o.trump),o.trump,o.options.aceHigh).indexOf(c);
  const isTrump=(c,o)=>E.effectiveSuit(c,o.trump)===o.trump;
  const side=(seat,o)=>o.teams[seat];
  const ally=(seat,o)=>side(seat,o)===side(o.seat,o);
  const playsOf=o=>[...o.tricks.flatMap(t=>t.plays),...o.current];
  // Reusable trick-taking helpers: independent marginal threat estimates and public void inference.
  function inferPublic(o){
    const played=playsOf(o),seen=new Set([...o.hand,...played.map(p=>p.card)]);
    const excluded=Array.from({length:o.seats},()=>new Set());
    const sequences=[...o.tricks.map(t=>t.plays),o.current];
    for(const plays of sequences){
      if(!plays.length)continue;
      const lead=plays[0].card,ls=E.effectiveSuit(lead,o.trump);
      for(const p of plays.slice(1)){
        const ps=E.effectiveSuit(p.card,o.trump);if(ps===ls)continue;
        if(ls===o.trump){
          for(const c of E.deck)if(isTrump(c,o)&&(!o.options.renege||strength(c,o)>=3||strength(c,o)>=strength(lead,o)))excluded[p.seat].add(c);
        }else if(ps!==o.trump||!o.options.voluntaryTrump){
          for(const c of E.deck)if(E.effectiveSuit(c,o.trump)===ls)excluded[p.seat].add(c);
        }
      }
    }
    let fixed=null;
    if(o.exchange?.type==="rob"){
      if(o.exchange.ownDiscard)seen.add(o.exchange.ownDiscard);
      if(!seen.has(o.turned))fixed={seat:o.exchange.seat,card:o.turned};
    }else if(o.phase==="trick"||o.phase==="rob")seen.add(o.turned);
    const unknown=E.deck.filter(c=>!seen.has(c)&&c!==fixed?.card);
    // Remaining hidden stock/discard slots are derived from the public deck cardinality.
    const slots=o.remaining.map((n,i)=>i===o.seat?0:Math.max(0,n-(fixed?.seat===i?1:0)));
    const outside=Math.max(0,unknown.length-slots.reduce((a,b)=>a+b,0));
    function probability(card,seats){
      if(fixed?.card===card)return seats.includes(fixed.seat)?1:0;
      if(!unknown.includes(card))return 0;
      let den=outside,num=0;
      for(let i=0;i<o.seats;i++)if(!excluded[i].has(card)){den+=slots[i];if(seats.includes(i))num+=slots[i];}
      return den?num/den:0;
    }
    return {unknown,fixed,excluded,probability};
  }
  function currentWinner(plays,o){return plays[E.trickWinner(plays.map(p=>p.card),o.trump,o.options.aceHigh)];}
  function futureSeats(o){const n=o.seats-o.current.length-1;return Array.from({length:n},(_,i)=>(o.seat+i+1)%o.seats);}
  function threatRisk(candidate,lead,opponents,o,info){
    if(!opponents.length)return 0;
    const threats=[...info.unknown,...(info.fixed?[info.fixed.card]:[])].filter(c=>{
      // A higher led-suit card or trump can defeat the provisional winner.
      return E.trickWinner([lead,candidate,c].filter((x,i,a)=>a.indexOf(x)===i),o.trump,o.options.aceHigh)=== (lead===candidate?1:2);
    });
    let safe=1;
    for(const c of threats)safe*=1-info.probability(c,opponents);
    return clamp(1-safe,0,1);
  }
  function cardValue(c,o){
    const s=strength(c,o),tr=isTrump(c,o);
    return tr?5.4+(13-s)*.56+(s<3?1.4:0):.3+(12-s)*.23;
  }
  function bonusValue(c,o){
    if(o.options.scoring!=="trick-bonus"||!isTrump(c,o))return 0;
    const previous=playsOf(o).map(p=>p.card).filter(x=>isTrump(x,o));
    return previous.every(x=>strength(c,o)<strength(x,o))?5:0;
  }
  function urgency(o){
    const own=side(o.seat,o),ours=o.scores[own],others=Math.max(...o.scores.filter((_,i)=>i!==own));
    const wins=o.tricks.filter(t=>side(t.winner,o)===own).length,remaining=5-o.tricks.length;
    let weight=1+clamp((others-ours)/45,-.3,.8);
    if(others>=35||ours>=35)weight+=.4;
    if(o.options.scoring==="majority"||o.options.scoring==="difference")weight+=.25;
    if(o.options.finish==="exact"&&o.options.scoring==="tricks"&&ours+5*wins>=45)weight=-.35;
    if(o.options.finish==="immediate"&&ours>=40)weight+=1.5;
    if(wins===0&&remaining===1)weight+=.15;
    return weight;
  }
  function chooseRob(o,level){
    const ranked=o.hand.map(c=>({c,v:cardValue(c,o)})).sort((a,b)=>a.v-b.v||E.deck.indexOf(a.c)-E.deck.indexOf(b.c));
    const worst=ranked[0],incoming=cardValue(o.turned,o),gain=incoming-worst.v;
    if(level==="easy")return gain>0?worst.c:null;
    const threshold=level==="expert"?.05:.15;
    return gain>threshold?worst.c:null;
  }
  function easyScore(c,o){
    const value=cardValue(c,o);
    if(!o.current.length)return value+(isTrump(c,o)?-2:0);
    const winner=currentWinner([...o.current,{seat:o.seat,card:c}],o);
    return (winner.seat===o.seat?20:0)-value;
  }
  function strategicScore(c,o,level,info){
    const previous=o.current.length?currentWinner(o.current,o):null;
    const plays=[...o.current,{seat:o.seat,card:c}],win=currentWinner(plays,o),lead=plays[0].card;
    const ourWin=ally(win.seat,o),partnerAlready=previous&&ally(previous.seat,o)&&previous.seat!==o.seat;
    const future=futureSeats(o),opponents=future.filter(s=>!ally(s,o));
    const value=cardValue(c,o),remaining=o.hand.length;
    let risk=0;
    if(ourWin&&opponents.length){
      if(level==="expert")risk=threatRisk(win.card,lead,opponents,o,info);
      else risk=clamp((strength(win.card,o)+1)/(isTrump(win.card,o)?14:13)*opponents.length*.32+(isTrump(win.card,o)?0:.22),0,.95);
    }
    const weight=urgency(o),cost=value*(remaining>1?(level==="expert"?.46:.53):.03);
    let score=(ourWin?1-risk:0)*9*weight-cost;
    if(partnerAlready&&win.seat===previous.seat)score+=1.25;
    if(partnerAlready&&win.seat===o.seat)score-=.8;
    if(ourWin&&win.seat===o.seat&&isTrump(c,o))score+=bonusValue(c,o)*(1-risk)*.45;
    if(!ourWin&&isTrump(c,o))score-=bonusValue(c,o)*.6;
    if(!o.current.length){
      if(!isTrump(c,o))score+=.6;
      if(level==="expert"&&isTrump(c,o)&&strength(c,o)===0&&opponents.length>0)score+=1.6;
      if(o.options.finish==="exact"&&weight<0)score-=ourWin?1:0;
    }
    // Preserve protected trump when a legal off-suit renege retains the same partnership outcome.
    if(!isTrump(c,o)&&o.current.length&&isTrump(lead,o)&&o.hand.some(x=>isTrump(x,o)))score+=.65;
    return score;
  }
  function chooseBotAction(o,difficulty="standard",seed=0){
    if(!difficulties.includes(difficulty)||!Number.isInteger(seed)||seed<0||seed>0xffffffff)throw Error("invalid bot difficulty or seed");
    if(!o||o.version!==1||!["rob","trick"].includes(o.phase)||!Array.isArray(o.hand)||!o.hand.length)throw Error("invalid bot observation");
    const a={seat:o.seat,revision:o.revision};
    if(o.phase==="rob"){const c=chooseRob(o,difficulty);return c===null?{type:"decline",...a}:{type:"rob",...a,card:c};}
    const legal=E.legalCards(o.hand,o.current[0]?.card??null,o.trump,o.options);
    if(!legal.length)throw Error("no legal bot action");
    const info=difficulty==="expert"?inferPublic(o):null;
    const ratings=legal.map(c=>({c,v:difficulty==="easy"?easyScore(c,o):strategicScore(c,o,difficulty,info)}));
    const best=Math.max(...ratings.map(x=>x.v)),ties=ratings.filter(x=>Math.abs(x.v-best)<1e-9);
    const index=E.randomBelow((seed^o.revision^Math.imul(o.seat+1,2654435761))>>>0,ties.length).value;
    return {type:"play",...a,card:ties[index].c};
  }
  return {difficulties,inferPublic,chooseBotAction};
}
export const {difficulties,inferPublic,chooseBotAction}=policyModule(E);
