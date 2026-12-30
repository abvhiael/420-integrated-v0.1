import * as E from './engine.mjs';
import {seatsAfter,marginalOwnership,probabilityAny} from './trick-bot-tools.mjs';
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
      return marginalOwnership(card,seats,slots,outside,excluded,fixed,unknown);
    }
    return {unknown,fixed,excluded,probability};
  }
  function currentWinner(plays,o){return plays[E.trickWinner(plays.map(p=>p.card),o.trump,o.options.aceHigh)];}
  function futureSeats(o){return seatsAfter(o.seat,o.seats,o.current.length);}
  function threatRisk(candidate,lead,opponents,o,info){
    if(!opponents.length)return 0;
    const threats=[...info.unknown,...(info.fixed?[info.fixed.card]:[])].filter(c=>{
      // A higher led-suit card or trump can defeat the provisional winner.
      return E.trickWinner([lead,candidate,c].filter((x,i,a)=>a.indexOf(x)===i),o.trump,o.options.aceHigh)=== (lead===candidate?1:2);
    });
    return probabilityAny(threats.map(c=>info.probability(c,opponents)));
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
    if(o.options.finish==="exact"&&o.options.scoring==="tricks"&&!o.options.doubleSweep&&ours+5*wins>=45)weight=-.35;
    if(o.options.finish==="immediate"&&ours>=40)weight+=1.5;
    if(wins===0&&remaining===1)weight+=.15;
    return weight;
  }
  // Compare terminal hand awards under public score/trick counts. For earlier
  // tricks, enumerate possible allocations of remaining tricks and use a
  // neutral distribution; the policy does not peek at the actual deal.
  function endgameValue(o,winningSide,bonusSide){
    const own=side(o.seat,o),n=o.scores.length,mode=o.options.scoring,finish=o.options.finish;
    const counts=Array(n).fill(0);for(const t of o.tricks)counts[side(t.winner,o)]++;
    const left=4-o.tricks.length;
    const utility=(scores,winners)=>{
      if(winners.length)return winners.includes(own)?(winners.length===1?24:12):-24;
      const theirs=Math.max(...scores.filter((_,i)=>i!==own));
      return (scores[own]-theirs)*.13;
    };
    if(finish==="immediate"){
      const award=Array(n).fill(0);award[winningSide]=5;
      const x=E.settleScores(finish,o.scores,award);
      return utility(x.scores,x.winners);
    }
    counts[winningSide]++;
    let total=0,weight=0;
    function walk(k,p){
      if(!k){
        // In bonus mode, an observed provisional best trump can be superseded.
        // For future tricks consider both retained and potential other awards.
        const candidates=mode==="trick-bonus"?(left?[-1,...counts.flatMap((v,i)=>v?[i]:[])]:[bonusSide]):[-1];
        for(const b of candidates){
          if(b>=0&&!counts[b])continue;
          const a=E.handAwards(mode,counts,b<0?null:b,o.options.doubleSweep),x=E.settleScores(finish,o.scores,a);
          const w=p*((b===bonusSide&&left)?2:1);total+=w*utility(x.scores,x.winners);weight+=w;
        }return;
      }
      for(let i=0;i<n;i++){counts[i]++;walk(k-1,p/n);counts[i]--;}
    }
    walk(left,1);
    return weight?total/weight:0;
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
    if(level==="expert"&&(o.tricks.length>=3||Math.max(...o.scores)>=35)){
      const completed=[...o.tricks,{winner:win.seat,plays}];
      const provisional=E.highestTrump(completed,o.trump,o.teams);
      const winningSide=side(win.seat,o);
      let expected=endgameValue(o,winningSide,provisional?.side??-1);
      if(ourWin&&risk&&opponents.length){
        const opposingSides=[...new Set(opponents.map(s=>side(s,o)))];
        const loss=opposingSides.reduce((sum,s)=>sum+endgameValue(o,s,provisional?.side??-1),0)/opposingSides.length;
        expected=expected*(1-risk)+loss*risk;
      }
      score+=expected*.65;
    }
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
