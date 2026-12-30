function oracle(){
  const suits=["C","D","H","S"], ranks="A 2 3 4 5 6 7 8 9 10 J Q K".split(" ");
  const deck=suits.flatMap(s=>ranks.map(r=>r+s));
  const suit=c=>c.at(-1), effective=(c,t)=>c==="AH"?t:suit(c);
  function order(s,t,aceHigh=false){
    let r;
    if(s===t){
      const tail=s==="C"||s==="S"?"2 3 4 6 7 8 9 10":"10 9 8 7 6 4 3 2";
      return ["5"+s,"J"+s,"AH",...(s==="H"?[]:["A"+s]),"K"+s,"Q"+s,...tail.split(" ").map(x=>x+s)];
    }
    r=s==="C"||s==="S"?"K Q J A 2 3 4 5 6 7 8 9 10":s==="D"?"K Q J 10 9 8 7 6 5 4 3 2 A":"K Q J 10 9 8 7 6 5 4 3 2";
    const cards=r.split(" ").map(x=>x+s);
    return aceHigh&&s!=="H"?["A"+s,...cards.filter(c=>c!=="A"+s)]:cards;
  }
  const strength=(c,t,aceHigh=false)=>order(effective(c,t),t,aceHigh).indexOf(c);
  function legal(hand,lead,t,renege=true,voluntaryTrump=true){
    if(lead===null)return [...hand];
    const ls=effective(lead,t), matching=hand.filter(c=>effective(c,t)===ls);
    if(!matching.length)return [...hand];
    if(ls!==t)return hand.filter(c=>effective(c,t)===ls||(voluntaryTrump&&effective(c,t)===t));
    const protectedCards=["5"+t,"J"+t,"AH"];
    const canDiscard=renege&&matching.every(c=>protectedCards.includes(c)&&strength(c,t)<strength(lead,t));
    return canDiscard?[...hand]:matching;
  }
  function winner(plays,t,aceHigh=false){
    const lead=effective(plays[0],t), eligible=plays.map((c,i)=>({c,i,s:effective(c,t)})).filter(x=>x.s===t||x.s===lead);
    return eligible.sort((a,b)=>(b.s===t)-(a.s===t)||strength(a.c,t,aceHigh)-strength(b.c,t,aceHigh))[0].i;
  }
  function robber(hands,turned,dealer,enabled){
    if(!enabled)return null;
    const natural="A"+suit(turned);
    if(turned===natural)return dealer;
    for(let i=0;i<hands.length;i++)if(hands[i].includes(natural))return i;
    return null;
  }
  function award(mode,counts,bonus,double){
    return counts.map((n,i)=>{
      let points=0;
      switch(mode){
      case "trick-bonus":points=n*5+(bonus===i?5:0);break;
      case "tricks":points=n*5;break;
      case "majority":points=n===5?10:n>=3?5:0;break;
      case "difference":points=Math.max(0,n-(5-n))*5;break;
      }
      return double&&n===5?points*2:points;
    });
  }
  function finish(mode,before,points){
    const scores=before.map((s,i)=>mode==="exact"&&s+points[i]>45?s:s+points[i]),max=Math.max(...scores);
    return {scores,winners:scores.flatMap((s,i)=>s===max&&max>=45?[i]:[])};
  }
  function highest(tricks,t,teams){
    const all=tricks.flatMap(tr=>tr.plays.filter(p=>effective(p.card,t)===t).map(p=>({card:p.card,side:teams[tr.winner]})));
    return all.sort((a,b)=>strength(a.card,t)-strength(b.card,t))[0]??null;
  }
  function buckets(lead,t){
    const ls=effective(lead,t), b=[[],[],[],[]];
    for(const c of deck){if(c===lead)continue;const s=effective(c,t);
      const i=s===t?(ls===t&&["5"+t,"J"+t,"AH"].includes(c)&&strength(c,t)<strength(lead,t)?0:1):s===ls?2:3;
      b[i].push(c);
    }return b;
  }
  return {suits,deck,effective,order,strength,legal,winner,robber,award,finish,highest,buckets};
}
export const O=oracle();
