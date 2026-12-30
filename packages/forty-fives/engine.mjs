import { profile } from './profile.mjs';

function buildEngine(profile){
  const copy=x=>JSON.parse(JSON.stringify(x));
  const fail=(condition,message)=>{if(!condition)throw new Error(message);};
  const freeze=x=>{if(x&&typeof x==="object"&&!Object.isFrozen(x)){Object.values(x).forEach(freeze);Object.freeze(x);}return x;};
  const deck=freeze([...profile.deck]), suits=["C","D","H","S"], cardSet=new Set(deck), trusted=new WeakSet();
  const card=c=>fail(cardSet.has(c),"invalid card");
  const suit=c=>{card(c);return c.slice(-1);};
  const trumpOK=t=>fail(suits.includes(t),"invalid trump");
  const integer=(x,min,max)=>Number.isInteger(x)&&x>=min&&x<=max;
  const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
  // The public command/config boundary accepts plain JSON records, not inherited
  // or accessor-backed fields. Every mandatory field must be an own data property.
  function record(x,allowed,required=[]){
    fail(x&&typeof x==="object"&&(Object.getPrototypeOf(x)===Object.prototype||Object.getPrototypeOf(x)===null),"invalid record");
    const keys=Reflect.ownKeys(x);
    fail(keys.every(k=>{
      const d=Object.getOwnPropertyDescriptor(x,k);
      return typeof k==="string"&&allowed.includes(k)&&d.enumerable&&Object.hasOwn(d,"value");
    })&&required.every(k=>Object.hasOwn(x,k)),"invalid record fields");
  }
  const distinctCards=cards=>{fail(Array.isArray(cards)&&cards.every(c=>cardSet.has(c))&&new Set(cards).size===cards.length,"invalid or duplicate cards");};
  function seating(seats){
    const c=profile.configurations.find(c=>c.seats===seats);
    fail(c,"unsupported seats");return [...c.teams];
  }
  function optionsFor(seats,overrides={},preset="atlantic"){
    const teams=seating(seats), base=profile.presets[preset];
    fail(Object.hasOwn(profile.presets,preset)&&base,"invalid preset");
    record(overrides,Object.keys(profile.defaults));
    const o={...copy(base),...copy(overrides)};
    fail(profile.options.scoring.includes(o.scoring)&&profile.options.finish.includes(o.finish),"invalid scoring or finish");
    fail(profile.options.dealPackets.some(p=>same(p,o.dealPackets)),"invalid packet order");
    fail(profile.options.boolean.every(k=>typeof o[k]==="boolean"),"invalid boolean option");
    fail(!["majority","difference"].includes(o.scoring)||new Set(teams).size===2,"scoring requires two sides");
    fail(o.finish!=="immediate"||(o.scoring==="tricks"&&!o.doubleSweep),"invalid immediate options");
    return freeze(o);
  }
  function effectiveSuit(c,t){trumpOK(t);return c==="AH"?t:suit(c);}
  function rankOrder(s,t,aceHigh=false){
    trumpOK(t);trumpOK(s);const list=[...(s===t?profile.trumpOrder[s]:profile.plainOrder[s])];
    if(aceHigh&&s!==t&&s!=="H"){const a="A"+s;list.splice(list.indexOf(a),1);list.unshift(a);}
    return list;
  }
  function rank(c,t,aceHigh=false){return rankOrder(effectiveSuit(c,t),t,aceHigh).indexOf(c);}
  function legalCards(hand,lead,t,options={}){
    distinctCards(hand);trumpOK(t);if(lead===null)return [...hand];card(lead);
    const o={...profile.defaults,...options}, ls=effectiveSuit(lead,t);
    const follow=hand.filter(c=>effectiveSuit(c,t)===ls);
    if(!follow.length)return [...hand];
    if(ls!==t)return hand.filter(c=>effectiveSuit(c,t)===ls||(o.voluntaryTrump&&effectiveSuit(c,t)===t));
    if(o.renege&&follow.every(c=>rank(c,t)<3&&rank(c,t)<rank(lead,t)))return [...hand];
    return follow;
  }
  function trickWinner(plays,t,aceHigh=false){
    distinctCards(plays);trumpOK(t);fail(plays.length>0,"empty trick");
    const lead=effectiveSuit(plays[0],t);
    const category=c=>effectiveSuit(c,t)===t?2:effectiveSuit(c,t)===lead?1:0;
    let w=0;
    for(let i=1;i<plays.length;i++){
      const a=plays[i],b=plays[w];
      if(category(a)>category(b)||(category(a)===category(b)&&category(a)>0&&rank(a,t,aceHigh)<rank(b,t,aceHigh)))w=i;
    }
    return w;
  }
  function robber(hands,turned,dealer,enabled=true){
    const t=suit(turned),a="A"+t;
    if(!enabled)return null;if(turned===a)return dealer;
    const i=hands.findIndex(h=>h.includes(a));return i<0?null:i;
  }
  // uint32 LCG, full-period state; rejection sampling avoids modulo bias.
  function randomBelow(state,n){
    fail(integer(state,0,0xffffffff)&&integer(n,1,52),"invalid RNG input");
    const bound=Math.floor(0x100000000/n)*n;
    do{state=(Math.imul(state,1664525)+1013904223)>>>0;}while(state>=bound);
    return {state,value:state%n};
  }
  function shuffle(seed){
    fail(integer(seed,0,0xffffffff),"invalid seed");let state=seed;
    const cards=[...deck];for(let i=cards.length-1;i>0;i--){
      const r=randomBelow(state,i+1);state=r.state;[cards[i],cards[r.value]]=[cards[r.value],cards[i]];
    }return {cards,state};
  }
  function dealOrdered(cards,seats,dealer,packets=[3,2]){
    distinctCards(cards);fail(cards.length===52,"deck must contain 52 cards");
    seating(seats);fail(integer(dealer,0,seats-1),"invalid dealer");
    fail(profile.options.dealPackets.some(p=>same(p,packets)),"invalid packet order");
    let k=0;const hands=Array.from({length:seats},()=>[]);
    for(const count of packets)for(let offset=1;offset<=seats;offset++){
      const i=(dealer+offset)%seats;hands[i].push(...cards.slice(k,k+count));k+=count;
    }
    return {hands,turned:cards[k],stock:cards.slice(k),trump:suit(cards[k])};
  }
  function highestTrump(tricks,t,teams){
    let best=null;
    for(const tr of tricks)for(const p of tr.plays)if(effectiveSuit(p.card,t)===t&&(!best||rank(p.card,t)<rank(best.card,t)))best={card:p.card,side:teams[tr.winner]};
    return best;
  }
  function handAwards(mode,counts,bonusSide=null,doubleSweep=false){
    fail(Array.isArray(counts)&&counts.length>=2&&counts.every(n=>integer(n,0,5))&&counts.reduce((a,b)=>a+b,0)===5,"invalid hand counts");
    fail(profile.options.scoring.includes(mode),"invalid scoring mode");
    fail(!["majority","difference"].includes(mode)||counts.length===2,"scoring requires two sides");
    fail(bonusSide===null||integer(bonusSide,0,counts.length-1),"invalid bonus side");
    return counts.map((n,i)=>{
      let a=mode==="trick-bonus"?5*n+(i===bonusSide?5:0):mode==="tricks"?5*n:mode==="majority"?(n===5?10:n>=3?5:0):5*Math.max(0,n-counts[1-i]);
      if(doubleSweep&&n===5)a*=2;return a;
    });
  }
  function settleScores(finish,before,award){
    fail(profile.options.finish.includes(finish)&&Array.isArray(before)&&Array.isArray(award)&&before.length===award.length&&before.length>=2&&[...before,...award].every(x=>Number.isSafeInteger(x)&&x>=0),"invalid score inputs");
    const scores=before.map((b,i)=>finish==="exact"&&b+award[i]>45?b:b+award[i]);
    const max=Math.max(...scores);const winners=max>=45?scores.flatMap((v,i)=>v===max?[i]:[]):[];
    return {scores,winners};
  }
  function createGame(config={}){
    record(config,["seed","seats","preset","options"],["seed"]);
    const {seed,seats=4,preset="atlantic",options={}}=config;
    fail(integer(seed,0,0xffffffff),"explicit uint32 seed required");
    const teams=seating(seats),o=optionsFor(seats,options,preset),r=randomBelow(seed,seats);
    return seal({version:1,profile:profile.id,config:{seed,seats,preset,options:o},teams,scores:Array(new Set(teams).size).fill(0),winners:[],rng:r.state,dealer:r.value,handNo:0,phase:"setup",active:r.value,trump:null,turned:null,hands:Array.from({length:seats},()=>[]),stock:[...deck],dead:[],current:[],tricks:[],robbingSeat:null,robResolved:false,ledger:[],revision:0,history:[],events:[]});
  }
  function assertState(s){
    fail(s&&s.version===1&&s.profile===profile.id,"invalid state schema");
    const n=s.config.seats,teams=seating(n),o=optionsFor(n,s.config.options,s.config.preset);
    fail(same(s.teams,teams)&&same(s.config.options,o)&&integer(s.dealer,0,n-1)&&integer(s.rng,0,0xffffffff),"invalid state configuration");
    fail(["setup","deal","rob","trick","hand-settlement","complete"].includes(s.phase)&&integer(s.handNo,0,Number.MAX_SAFE_INTEGER),"invalid phase");
    fail(s.hands.length===n&&s.hands.every(h=>Array.isArray(h)&&h.length<=5)&&Array.isArray(s.stock)&&Array.isArray(s.dead)&&s.current.length<n&&s.tricks.length<=5,"invalid card zones");
    const cards=[...s.stock,...s.dead,...s.hands.flat(),...s.current.map(p=>p.card),...s.tricks.flatMap(t=>t.plays.map(p=>p.card))];
    distinctCards(cards);fail(cards.length===52,"card conservation violated");
    const validSeat=i=>integer(i,0,n-1);
    const order=(plays,leader)=>plays.every((p,i)=>p.seat===(leader+i)%n);
    if(s.handNo>0&&s.phase!=="deal"){
      trumpOK(s.trump);fail(suit(s.turned)===s.trump,"invalid reveal");
      let leader=(s.dealer+1)%n;
      for(const tr of s.tricks){fail(tr.plays.length===n&&order(tr.plays,leader)&&tr.winner===tr.plays[trickWinner(tr.plays.map(p=>p.card),s.trump,o.aceHigh)].seat,"invalid completed trick");leader=tr.winner;}
      fail(order(s.current,leader),"invalid current trick order");
      if(s.phase==="trick"){fail(s.robResolved&&s.active===(leader+s.current.length)%n&&s.tricks.length<5,"invalid turn");s.hands.forEach((h,i)=>fail(h.length===5-s.tricks.length-(s.current.some(p=>p.seat===i)?1:0),"invalid hand size"));}
    }
    if(s.phase==="setup"||s.phase==="deal")fail(s.active===s.dealer&&s.stock.length===52&&s.tricks.length===0&&s.hands.every(h=>h.length===0),"invalid predeal");
    if(s.phase==="rob")fail(validSeat(s.robbingSeat)&&s.active===s.robbingSeat&&!s.robResolved&&s.hands.every(h=>h.length===5)&&s.current.length===0&&s.tricks.length===0&&s.stock[0]===s.turned,"invalid rob state");
    if(s.phase==="hand-settlement")fail(s.tricks.length===5&&s.active===s.dealer&&s.winners.length===0,"invalid settlement");
    if(s.phase==="complete")fail(s.active===null&&s.current.length===0&&s.hands.every(h=>h.length===0)&&s.winners.length>0,"invalid terminal state");
    else fail(s.winners.length===0,"nonterminal winners");
    const sideCount=new Set(teams).size, sums=Array(sideCount).fill(0), keys=new Set();
    fail(Array.isArray(s.ledger)&&Array.isArray(s.history),"invalid ledger or history");
    const predeal=s.phase==="setup"||s.phase==="deal";
    fail((s.phase==="setup")=== (s.handNo===0),"invalid hand number");
    if(predeal)fail(s.trump===null&&s.turned===null&&s.dead.length===0&&s.current.length===0&&s.robbingSeat===null&&!s.robResolved,"invalid cleared hand");
    const handClosed=s.phase==="hand-settlement"||s.phase==="complete"||s.phase==="deal";
    const expectedEntries=o.finish==="immediate"
      ? (predeal?s.handNo*5:(s.handNo-1)*5+s.tricks.length)
      : (handClosed?s.handNo:Math.max(0,s.handNo-1));
    fail(s.ledger.length===expectedEntries,"missing or repeated score event");
    for(let index=0;index<s.ledger.length;index++){
      const e=s.ledger[index];
      const h=o.finish==="immediate"?Math.floor(index/5)+1:index+1;
      const t=o.finish==="immediate"?index%5+1:null;
      const key=t===null?h+":hand":h+":trick:"+t;
      fail(e.hand===h&&e.hand<=s.handNo&&e.key===key&&!keys.has(e.key)&&Array.isArray(e.award)&&Array.isArray(e.credited)&&e.award.length===sideCount&&e.credited.length===sideCount,"duplicate or malformed scoring event");keys.add(e.key);
      fail(Math.max(...sums)<45,"score applied after completion");
      if(t!==null){
        fail(e.award.filter(v=>v===5).length===1&&e.award.every(v=>v===0||v===5),"invalid immediate award");
        if(h===s.handNo&&!predeal)fail(e.award[teams[s.tricks[t-1].winner]]===5,"incorrect immediate winner award");
      }else if(h===s.handNo&&!predeal){
        const counts=Array(sideCount).fill(0);s.tricks.forEach(tr=>counts[teams[tr.winner]]++);
        const best=o.scoring==="trick-bonus"?highestTrump(s.tricks,s.trump,teams):null;
        fail(same(e.award,handAwards(o.scoring,counts,best?.side??null,o.doubleSweep)),"incorrect hand award");
      }
      const actual=settleScores(o.finish,sums,e.award).scores;
      fail(e.credited.every((v,i)=>Number.isInteger(v)&&v>=0&&v===actual[i]-sums[i]),"invalid scoring credit");
      sums.splice(0,sums.length,...actual);
    }
    fail(same(s.scores,sums)&&s.revision===s.history.length&&s.history.every((a,i)=>a.revision===i),"score or revision mismatch");
    const max=Math.max(...s.scores);
    fail(same(s.winners,s.phase==="complete"?s.scores.flatMap((v,i)=>v===max&&max>=45?[i]:[]):[]),"invalid winners");
    fail(s.phase==="complete"||max<45,"unsettled terminal score");
    return true;
  }
  function seal(s){assertState(s);freeze(s);trusted.add(s);return s;}
  function applyAward(s,key,award,events){
    fail(!s.ledger.some(e=>e.key===key),"repeated scoring event");
    const before=s.scores,result=settleScores(s.config.options.finish,before,award);
    const entry={key,hand:s.handNo,award:[...award],credited:result.scores.map((v,i)=>v-before[i])};
    s.ledger.push(entry);s.scores=result.scores;s.winners=result.winners;events.push({type:"score",...entry,scores:[...s.scores]});
  }
  function startDeal(s,events){
    const shuffled=shuffle(s.rng),d=dealOrdered(shuffled.cards,s.config.seats,s.dealer,s.config.options.dealPackets);
    s.rng=shuffled.state;s.handNo++;s.hands=d.hands;s.stock=d.stock;s.turned=d.turned;s.trump=d.trump;s.dead=[];s.tricks=[];s.current=[];
    s.robbingSeat=robber(d.hands,d.turned,s.dealer,s.config.options.robbing);s.robResolved=s.robbingSeat===null;
    s.phase=s.robResolved?"trick":"rob";s.active=s.robResolved?(s.dealer+1)%s.config.seats:s.robbingSeat;
    events.push({type:"dealt",hand:s.handNo,dealer:s.dealer,turned:s.turned,trump:s.trump,robbingSeat:s.robbingSeat});
  }
  function clearHand(s){
    s.hands=Array.from({length:s.config.seats},()=>[]);s.stock=[...deck];s.dead=[];s.current=[];s.tricks=[];s.trump=null;s.turned=null;s.robbingSeat=null;s.robResolved=false;
  }
  function finishMatch(s,events){
    s.dead.push(...s.hands.flat());s.hands=s.hands.map(()=>[]);s.phase="complete";s.active=null;
    events.push({type:"complete",winners:[...s.winners],scores:[...s.scores]});
  }
  function dispatch(state,action){
    fail(trusted.has(state),"state must originate from createGame or replay");
    record(action,["type","revision","seat","card","seed"],["type","revision","seat"]);
    const types={deal:[],rob:["card"],decline:[],play:["card"],"next-hand":[],rematch:["seed"]};
    fail(Object.hasOwn(types,action.type),"invalid command");
    const fields=["type","revision","seat",...types[action.type]];
    record(action,fields,fields);
    fail(action.revision===state.revision,"stale revision");
    fail(integer(action.seat,0,state.config.seats-1),"invalid seat");
    if(action.type==="rematch"){
      fail(state.phase==="complete"&&integer(action.seed,0,0xffffffff)&&action.seed!==state.config.seed,"invalid rematch");
      return createGame({...state.config,seed:action.seed});
    }
    fail(state.phase!=="complete"&&action.seat===state.active,"out of turn or terminal");
    const s=copy(state),a=copy(action),events=[],o=s.config.options,n=s.config.seats;
    if(a.type==="deal"){fail(s.phase==="setup"||s.phase==="deal","invalid deal phase");startDeal(s,events);}
    else if(a.type==="next-hand"){
      fail(s.phase==="hand-settlement","invalid next-hand phase");s.dealer=(s.dealer+1)%n;clearHand(s);s.phase="deal";s.active=s.dealer;events.push({type:"next-hand",dealer:s.dealer});
    }else if(a.type==="rob"||a.type==="decline"){
      fail(s.phase==="rob"&&!s.robResolved&&a.seat===s.robbingSeat,"invalid rob phase");
      if(a.type==="rob"){card(a.card);const h=s.hands[a.seat],i=h.indexOf(a.card);fail(i>=0&&s.stock[0]===s.turned,"invalid exchange");s.dead.push(h[i]);h[i]=s.stock.shift();}
      s.robResolved=true;s.phase="trick";s.active=(s.dealer+1)%n;events.push({type:a.type,seat:a.seat});
    }else if(a.type==="play"){
      fail(s.phase==="trick","invalid play phase");card(a.card);
      const h=s.hands[a.seat],lead=s.current.length?s.current[0].card:null;
      fail(legalCards(h,lead,s.trump,o).includes(a.card),"illegal play");
      h.splice(h.indexOf(a.card),1);s.current.push({seat:a.seat,card:a.card});events.push({type:"played",seat:a.seat,card:a.card});
      if(s.current.length<n)s.active=(a.seat+1)%n;
      else{
        const winner=s.current[trickWinner(s.current.map(p=>p.card),s.trump,o.aceHigh)].seat;
        const tr={plays:s.current,winner};s.tricks.push(tr);s.current=[];s.active=winner;
        events.push({type:"trick",number:s.tricks.length,winner,side:s.teams[winner]});
        if(o.finish==="immediate"){
          const award=s.scores.map((_,i)=>i===s.teams[winner]?5:0);applyAward(s,s.handNo+":trick:"+s.tricks.length,award,events);
        }
        if(s.tricks.length===5&&o.finish!=="immediate"){
          const counts=s.scores.map(()=>0);s.tricks.forEach(t=>counts[s.teams[t.winner]]++);
          const best=highestTrump(s.tricks,s.trump,s.teams);
          const bonus=o.scoring==="trick-bonus"?best:null;
          if(bonus)events.push({type:"highest-trump",...bonus});
          applyAward(s,s.handNo+":hand",handAwards(o.scoring,counts,bonus?.side??null,o.doubleSweep),events);
        }
        if(s.winners.length)finishMatch(s,events);
        else if(s.tricks.length===5){s.phase="hand-settlement";s.active=s.dealer;events.push({type:"hand-settlement",hand:s.handNo});}
      }
    }
    s.revision++;s.history.push(a);s.events=events;return seal(s);
  }
  function legalActions(s){
    fail(trusted.has(s),"untrusted state");
    const a=type=>({type,seat:s.active,revision:s.revision});
    if(s.phase==="complete")return [];
    if(s.phase==="setup"||s.phase==="deal")return [a("deal")];
    if(s.phase==="hand-settlement")return [a("next-hand")];
    if(s.phase==="rob")return [a("decline"),...s.hands[s.active].map(card=>({...a("rob"),card}))];
    return legalCards(s.hands[s.active],s.current[0]?.card??null,s.trump,s.config.options).map(card=>({...a("play"),card}));
  }
  function exportReplay(s){fail(trusted.has(s),"untrusted state");return copy({version:1,config:s.config,actions:s.history});}
  function replay(record){
    const envelope=record;
    // Validate own JSON fields before passing commands to the normal authority.
    fail(envelope&&typeof envelope==="object"&&Object.getPrototypeOf(envelope)===Object.prototype&&Object.keys(envelope).length===3&&["version","config","actions"].every(k=>Object.hasOwn(envelope,k))&&envelope.version===1&&Array.isArray(envelope.actions),"invalid replay");
    let s=createGame(envelope.config);
    for(const a of envelope.actions){fail(a&&a.type!=="rematch","rematch starts a separate replay");s=dispatch(s,a);}
    return s;
  }
  return {deck,seating,optionsFor,effectiveSuit,rankOrder,legalCards,trickWinner,robber,randomBelow,shuffle,dealOrdered,highestTrump,handAwards,settleScores,createGame,assertState,dispatch,legalActions,exportReplay,replay};
}

export const {deck,seating,optionsFor,effectiveSuit,rankOrder,legalCards,trickWinner,robber,randomBelow,shuffle,dealOrdered,highestTrump,handAwards,settleScores,createGame,assertState,dispatch,legalActions,exportReplay,replay}=buildEngine(profile);
