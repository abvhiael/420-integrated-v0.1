import {O} from './ff04-oracle.mjs';
function qualify(E,O){
  const assert=(c,m)=>{if(!c)throw Error(m);};
  const same=(a,b,m)=>assert(JSON.stringify(a)===JSON.stringify(b),m+" "+JSON.stringify(a)+" vs "+JSON.stringify(b));
  const groups={};
  function group(name){let h=2166136261,g=0x9e3779b9,count=0;return {add(values){count++;for(const v of values){h=Math.imul(h^v,16777619)>>>0;g=(Math.imul(g^v,2246822519)+3266489917)>>>0;}h=Math.imul(h^255,16777619)>>>0;g=(Math.imul(g^255,2246822519)+3266489917)>>>0;},end(){groups[name]={count,digest:h.toString(16).padStart(8,"0")+g.toString(16).padStart(8,"0")};}};}
  const id=c=>O.deck.indexOf(c), mask=(hand,legal)=>hand.reduce((m,c,i)=>m|(legal.includes(c)?1<<i:0),0);
  same(E.deck,O.deck,"deck");
  let q=group("rank");
  for(const t of O.suits)for(const high of [false,true])for(const s of O.suits){
    const expected=O.order(s,t,high), actual=E.rankOrder(s,t,high);same(actual,expected,"rank "+s+t+high);q.add(actual.map(id));
  }q.end();
  q=group("effective");
  for(const t of O.suits)for(const c of O.deck){const actual=E.effectiveSuit(c,t);same(actual,O.effective(c,t),"effective "+c+t);q.add([O.suits.indexOf(actual)]);}q.end();
  q=group("pairWinners");
  for(const t of O.suits)for(const high of [false,true])for(const a of O.deck)for(const b of O.deck){if(a===b)continue;
    const cards=[a,b],actual=E.trickWinner(cards,t,high);assert(actual===O.winner(cards,t,high),"pair winner "+cards+t);q.add([actual]);
  }q.end();
  q=group("longWinners");
  for(const t of O.suits)for(const high of [false,true])for(let n=3;n<=10;n++)for(let i=0;i<52;i++)for(let j=1;j<52;j+=5){
    const cards=[];for(let k=0;k<52&&cards.length<n;k++){const c=O.deck[(i+k*j)%52];if(!cards.includes(c))cards.push(c);}if(cards.length!==n)continue;
    const actual=E.trickWinner(cards,t,high);assert(actual===O.winner(cards,t,high),"long winner "+cards+t);q.add([actual]);
  }q.end();
  q=group("legalSmall");
  function compare(hand,lead,t,r,v){const a=E.legalCards(hand,lead,t,{renege:r,voluntaryTrump:v}),b=O.legal(hand,lead,t,r,v);const am=mask(hand,a),bm=mask(hand,b);assert(am===bm&&a.length===b.length&&a.every((c,i)=>c===b[i]),"legal "+hand+" lead "+lead+" trump "+t+" "+r+v);q.add([am]);}
  for(const t of O.suits)for(const lead of O.deck)for(const r of [false,true])for(const v of [false,true]){
    const pool=O.deck.filter(c=>c!==lead);
    for(let i=0;i<pool.length;i++){compare([pool[i]],lead,t,r,v);for(let j=i+1;j<pool.length;j++)compare([pool[i],pool[j]],lead,t,r,v);}
  }q.end();
  q=group("legalLarge");
  for(const t of O.suits)for(const lead of O.deck)for(const r of [false,true])for(const v of [false,true]){
    const b=O.buckets(lead,t);
    for(let a=0;a<=5;a++)for(let c=0;c<=5-a;c++)for(let d=0;d<=5-a-c;d++)for(let f=0;f<=5-a-c-d;f++){
      const counts=[a,c,d,f],n=a+c+d+f;if(n<3||counts.some((x,i)=>x>b[i].length))continue;
      compare(counts.flatMap((x,i)=>b[i].slice(0,x)),lead,t,r,v);
    }
    for(let n=1;n<=5;n++)compare(O.deck.slice(0,n),null,t,r,v);
  }q.end();
  q=group("robEligibility");
  for(const n of [2,3,4,5,6,8,10])for(let dealer=0;dealer<n;dealer++)for(const turned of O.deck)for(let holder=-1;holder<n;holder++)for(const enabled of [false,true]){
    const natural="A"+turned.at(-1);if(turned===natural&&holder>=0)continue;
    const hands=Array.from({length:n},()=>[]);if(holder>=0)hands[holder].push(natural);
    const actual=E.robber(hands,turned,dealer,enabled),expected=O.robber(hands,turned,dealer,enabled);same(actual,expected,"rob eligibility");q.add([actual===null?254:actual]);
  }q.end();
  q=group("awards");
  function compositions(n,left,prefix=[]){if(n===1)return [[...prefix,left]];return Array.from({length:left+1},(_,i)=>compositions(n-1,left-i,[...prefix,i])).flat();}
  for(const sides of [2,3,5])for(const counts of compositions(sides,5))for(const mode of ["trick-bonus","tricks","majority","difference"]){
    if(sides!==2&&["majority","difference"].includes(mode))continue;
    for(let bonus=-1;bonus<sides;bonus++){if(bonus>=0&&!counts[bonus])continue;for(const double of [false,true]){
      const b=bonus<0?null:bonus,actual=E.handAwards(mode,counts,b,double);same(actual,O.award(mode,counts,b,double),"award");q.add(actual);
    }}
  }q.end();
  q=group("endings");
  for(const mode of ["hand-threshold","exact","immediate"])for(let x=0;x<=40;x+=5)for(let y=0;y<=40;y+=5)for(let a=0;a<=60;a+=5)for(let b=0;b<=60;b+=5){
    if(mode==="immediate"&&a+b!==5)continue;
    const actual=E.settleScores(mode,[x,y],[a,b]);same(actual,O.finish(mode,[x,y],[a,b]),"finish");q.add([...actual.scores,253,...actual.winners]);
  }q.end();
  return groups;
}
function stateScenarios(E,O){
  const same=(a,b,m)=>{if(JSON.stringify(a)!==JSON.stringify(b))throw Error(m+" "+JSON.stringify(a)+" != "+JSON.stringify(b));};
  const ok=(x,m)=>{if(!x)throw Error(m);};
  const reject=(fn,m)=>{let threw=false;try{fn()}catch{threw=true}ok(threw,m);};
  const seen=new Set(),fixtures=[],suits=O.suits;
  function deal(seed,n,options={}){
    const s=E.createGame({seed,seats:n,options});return E.dispatch(s,E.legalActions(s)[0]);
  }
  function step(s,type,card){const a={type,seat:s.active,revision:s.revision};if(card!==undefined)a.card=card;return E.dispatch(s,a);}
  for(const n of [2,3,4,5,6,8,10]){
    for(let seed=0;seed<12000;seed++){
      const s=deal(seed,n),t=s.trump,natural="A"+t,kind=s.turned===natural?"turned-ace":s.robbingSeat===null?"stock-ace":"held-ace";
      const key=n+"/"+t+"/"+kind;if(seen.has(key))continue;
      if(kind==="held-ace"&&s.robbingSeat===s.dealer){/* still valid; no privilege beyond holding natural ace */}
      seen.add(key);
      same(s.robbingSeat,O.robber(s.hands,s.turned,s.dealer,true),"state robber");
      const spec={id:key,seed,seats:n,options:{},dealer:s.dealer,trump:t,turned:s.turned,eligible:s.robbingSeat,hands:s.hands,stock:s.stock};
      if(s.phase==="rob"){
        const old=JSON.stringify(s),who=s.active;const choices=E.legalActions(s);
        same(choices.map(x=>[x.type,x.card??null]),[["decline",null],...s.hands[who].map(c=>["rob",c])],"rob actions");
        reject(()=>E.dispatch(s,{type:"rob",seat:(who+1)%n,revision:s.revision,card:s.hands[who][0]}),"other seat rob");
        reject(()=>step(s,"rob",s.turned),"revealed card not held");
        const declined=step(s,"decline");same(declined.hands,s.hands,"decline hands");same(declined.stock,s.stock,"decline stock");same(declined.dead,[],"decline discard");
        same(declined.active,(s.dealer+1)%n,"opening lead");reject(()=>step(declined,"decline"),"repeat decline");
        spec.exchanges=[];
        for(const c of s.hands[who]){
          const a=step(s,"rob",c);
          same(a.dead,[c],"discard");same(a.stock,s.stock.slice(1),"stock exchange");same(a.hands[who],s.hands[who].map(x=>x===c?s.turned:x),"exchange identity");
          for(let i=0;i<n;i++)if(i!==who)same(a.hands[i],s.hands[i],"other hand unchanged");
          same(a.turned,s.turned,"reveal metadata");same(a.active,(s.dealer+1)%n,"opening lead");ok(E.assertState(a),"conservation");reject(()=>step(a,"rob",a.hands[a.active][0]),"repeat exchange");
          spec.exchanges.push({discard:c,hands:a.hands,stock:a.stock,dead:a.dead,active:a.active});
        }
        same(JSON.stringify(s),old,"branch immutable");
      }else{
        same(s.phase,"trick","no eligible rob");reject(()=>step(s,"rob",s.hands[s.active][0]),"ineligible rob");
      }
      const disabled=deal(seed,n,{robbing:false});same(disabled.phase,"trick","disabled rob");same(disabled.robbingSeat,null,"disabled eligibility");
      fixtures.push(spec);
      if([...seen].filter(x=>x.startsWith(n+"/")).length===12)break;
    }
  }
  same(seen.size,84,"all seat/trump/eligibility combinations");
  let noTrump=null, discardedTrump=null, highest=null, interactions=0, actionChecks=0;
  const endings=["hand-threshold","exact","immediate"];
  for(let bits=0;bits<32;bits++){
    for(const mode of ["trick-bonus","tricks","majority","difference"])for(const finish of endings){
      const options={robbing:!!(bits&1),renege:!!(bits&2),voluntaryTrump:!!(bits&4),aceHigh:!!(bits&8),doubleSweep:!!(bits&16),scoring:mode,finish,dealPackets:bits%2?[2,3]:[3,2]};
      if(finish==="immediate"&&(mode!=="tricks"||options.doubleSweep))continue;
      let s=deal(8000+bits*13+endings.indexOf(finish),4,options);
      if(s.phase==="rob")s=step(s,"decline");
      while(s.phase==="trick"){
        const hand=s.hands[s.active],lead=s.current[0]?.card??null;
        const expected=O.legal(hand,lead,s.trump,options.renege,options.voluntaryTrump);
        same(E.legalActions(s).map(x=>x.card),expected,"state legal actions");
        for(const c of hand.filter(c=>!expected.includes(c))){const old=JSON.stringify(s);reject(()=>step(s,"play",c),"illegal state play");same(JSON.stringify(s),old,"rejected unchanged");actionChecks++;}
        const chosen=expected[(bits+s.revision)%expected.length];s=step(s,"play",chosen);
        if(s.events.some(x=>x.type==="trick")){
          const tr=s.tricks.at(-1);same(tr.winner,tr.plays[O.winner(tr.plays.map(x=>x.card),s.trump,options.aceHigh)].seat,"state trick winner");
        }
      }
      if(finish!=="immediate"){
        const counts=s.scores.map(()=>0);s.tricks.forEach(tr=>counts[s.teams[tr.winner]]++);
        const best=mode==="trick-bonus"?O.highest(s.tricks,s.trump,s.teams):null;
        same(s.ledger.at(-1).award,O.award(mode,counts,best?.side??null,options.doubleSweep),"state award");
      }else for(const tr of s.tricks){const i=s.tricks.indexOf(tr);same(s.ledger[i].award,s.scores.map((_,j)=>j===s.teams[tr.winner]?5:0),"immediate credit");}
      interactions++;
    }
  }
  for(let seed=0;seed<10000&&(!noTrump||!discardedTrump||!highest);seed++){
    let s=deal(seed,2,{robbing:true});
    const initial=s;let discarded=null;
    if(s.phase==="rob"){
      const candidates=s.hands[s.active].filter(c=>O.effective(c,s.trump)===s.trump);
      if(candidates.length){discarded=candidates[0];s=step(s,"rob",discarded);}else s=step(s,"decline");
    }
    while(s.phase==="trick")s=step(s,"play",E.legalActions(s)[0].card);
    const best=O.highest(s.tricks,s.trump,s.teams),actual=E.highestTrump(s.tricks,s.trump,s.teams);same(actual,best,"highest played trump");
    const counts=s.scores.map(()=>0);s.tricks.forEach(tr=>counts[s.teams[tr.winner]]++);
    same(s.ledger[0].award,O.award("trick-bonus",counts,best?.side??null,false),"highest bonus");
    const rec={id:"",record:E.exportReplay(s),expected:{scores:s.scores,award:s.ledger[0].award,highest:best,turned:s.turned,discarded}};
    if(!best&&!noTrump)noTrump={...rec,id:"no-trump-played"};
    if(discarded&&best&&O.strength(discarded,s.trump)<O.strength(best.card,s.trump)&&!discardedTrump)discardedTrump={...rec,id:"discarded-higher-trump-excluded"};
    if(best&&initial.turned!==best.card&&initial.stock.includes(initial.turned)&&O.strength(initial.turned,s.trump)<O.strength(best.card,s.trump)&&s.stock.includes(initial.turned)&&!highest)highest={...rec,id:"unplayed-higher-reveal-excluded"};
  }
  ok(noTrump&&discardedTrump&&highest,"all bonus exclusion scenarios");
  return {robCases:fixtures,bonusCases:[noTrump,discardedTrump,highest],interactions,actionChecks};
}
export function runMatrix(engine){return qualify(engine,O);}
export function runStateScenarios(engine){return stateScenarios(engine,O);}
