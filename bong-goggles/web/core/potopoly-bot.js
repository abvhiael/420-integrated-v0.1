// PT-09: bounded computer policy. Only an allowlisted public observation enters this module.
import {BOARD,RULES,rentDue} from './potopoly-engine.js';
export const DIFFICULTIES=Object.freeze(['Easy','Medium','Hard']);
const config=Object.freeze({Easy:{reserve:45,build:125,bid:.72,trade:1.32,bail:190},Medium:{reserve:95,build:170,bid:.93,trade:1.48,bail:150},Hard:{reserve:120,build:190,bid:1.1,trade:1.65,bail:130}});
const properties=BOARD.filter(b=>b.id>0),districts=new Map();
for(const b of properties){if(!districts.has(b.group))districts.set(b.group,[]);districts.get(b.group).push(b);}
const group=b=>districts.get(b.group),owned=(v,i,b)=>v.assets[b.index].owner===i;
const held=(v,i,b)=>group(b).filter(x=>owned(v,i,x)).length;
const clean=(v,b)=>b.kind!=='property'||group(b).every(x=>v.assets[x.index].level===0);
const complete=(v,i,b)=>b.kind==='property'&&group(b).every(x=>owned(v,i,x)&&!v.assets[x.index].mortgaged);
const maxLevel=(v,b)=>Math.max(...group(b).map(x=>v.assets[x.index].level));
const minLevel=(v,b)=>Math.min(...group(b).map(x=>v.assets[x.index].level));
const order=(a,b)=>b.score-a.score||a.space-b.space;
export function actingSeat(s){return s.phase==='complete'?-1:s.trade.from>=0?s.trade.to:s.phase==='auction'?s.auction.actor:s.phase==='debt'?s.debt.from:s.turn;}
export function publicBotView(s,actor=actingSeat(s)){
 if(actor<0||actor!==actingSeat(s)||!s.players[actor]||s.players[actor].bankrupt)throw Error('BOT_ACTOR');
 // Explicit projection: no deck order, seed, match ID, future dice, historical journal,
 // card queue, opponent-held release cards or arbitrary extra snapshot fields.
 const t=s.trade,a=s.auction,d=s.debt;
 return {actor,phase:s.phase,round:s.round,turn:s.turn,pot:s.pot,players:s.players.map(p=>({cash:p.cash,position:p.position,locked:p.locked,attempts:p.attempts,bankrupt:p.bankrupt})),assets:s.assets.map(a=>({owner:a.owner,mortgaged:a.mortgaged,level:a.level})),auction:{space:a.space,actor:a.actor,bid:a.bid,high:a.high,passed:[...a.passed]},debt:{amount:d.amount,from:d.from,to:d.to},trade:t.from>=0?{from:t.from,to:t.to,giveCash:t.giveCash,takeCash:t.takeCash,give:[...t.give],take:[...t.take],giveCards:[...t.giveCards],takeCards:[...t.takeCards]}:null,release:[5,22].filter((_,i)=>s.releaseOwners[i]===actor)};
}
function exposure(v,i){
 let risk=0,jackpot=0;const p=v.players[i];
 for(let n=2;n<=12;n++){const weight=6-Math.abs(7-n),k=(p.position+n)%BOARD.length,b=BOARD[k],a=v.assets[k];if(b.kind==='chill')jackpot+=weight*v.pot/36;else if(b.kind==='tax')risk+=weight*b.fee/36;else if(a.owner>=0&&a.owner!==i&&!a.mortgaged)risk+=weight*rentDue(v,k,n)/36;}
 return {risk,jackpot};
}
export function reserveFor(v,level){const c=config[level];if(!c)throw Error('BOT_LEVEL');const {risk,jackpot}=exposure(v,v.actor);return Math.max(25,Math.ceil(c.reserve+(level==='Easy'?0:Math.min(180,risk*(level==='Hard'?1.2:.7)))-Math.min(40,jackpot*(level==='Hard'?.35:.15))));}
function value(v,i,b,level){
 const a=v.assets[b.index],n=held(v,i,b),total=group(b).length,remaining=total-n;
 let factor=1;
 if(b.kind==='property'){if(remaining===1)factor+=level==='Hard'?.9:.55;else factor+=n*.18;}
 else factor+=n*.18;
 if(a.mortgaged)factor*=.52;
 return Math.ceil(b.price*factor);
}
function assetUtility(v,i,spaces,level){
 let sum=0;for(const k of spaces){const b=BOARD[k];sum+=value(v,i,b,level);}
 return sum;
}
// Decisions have bounded loops over 40 spaces, six seats and two dice; no search tree.
export function createPotopolyPolicy(level){
 const c=config[level];if(!c)throw Error('BOT_LEVEL');
 let lastRound=-1,management=0,offered=false;
 const attempted=new Map(); // one entry per board space, bounded at 29.
 const decide=v=>{
  const i=v.actor,p=v.players[i],cash=p.cash,reserve=reserveFor(v,level);
  if(v.round!==lastRound){lastRound=v.round;management=0;offered=false;}
  const command=(kind,fields={})=>({kind,...fields});
  if(v.trade){
   const t=v.trade;if(t.to!==i)throw Error('BOT_TRADE');
   // Incoming transfers of assets and cash only; explicitly value disclosed held cards.
   const income=t.giveCash+assetUtility(v,i,t.give,level)+t.giveCards.length*RULES.bail;
   const expense=t.takeCash+assetUtility(v,i,t.take,level)+t.takeCards.length*RULES.bail;
   // A completed district has a premium; a seller can still accept a sufficiently valuable swap.
   const sacrifices=t.take.some(k=>complete(v,i,BOARD[k]));
   return command(cash>=t.takeCash&&cash+t.giveCash-t.takeCash>=Math.min(cash,reserve)&&income>=expense*(sacrifices?1.65:1.04)?'accept-trade':'cancel-trade');
  }
  if(v.phase==='auction'){
   const a=v.auction,b=BOARD[a.space],limit=Math.min(cash-reserve,Math.floor(value(v,i,b,level)*c.bid));
   const minimum=a.bid+RULES.auctionIncrement;if(minimum>limit)return command('pass');
   // Jump bids avoid hundreds of one-dollar turns; never exceed a fixed valuation or cash.
   return command('bid',{amount:Math.min(limit,a.bid+Math.max(RULES.auctionIncrement,Math.ceil(b.price/12)))});
  }
  if(v.phase==='buy'){
   const b=BOARD[p.position],discount=level==='Easy'?20:0;
   return command(cash-b.price>=reserve-discount?'buy':'auction');
  }
  if(v.phase==='card')return command('draw-card');
  if(v.phase==='debt'){
   if(cash>=v.debt.amount)return command('settle');
   const sell=properties.filter(b=>owned(v,i,b)&&v.assets[b.index].level>0&&v.assets[b.index].level===maxLevel(v,b)).map(b=>({space:b.index,score:Math.floor(b.development/2)/(1+Math.max(0,b.rent[v.assets[b.index].level]-b.rent[v.assets[b.index].level-1]))})).sort(order);
   // Mortgage unused/low-value assets first, then liquidate improvements if necessary.
   const loans=properties.filter(b=>owned(v,i,b)&&!v.assets[b.index].mortgaged&&clean(v,b)).map(b=>({space:b.index,score:Math.floor(b.price/2)/(1+(complete(v,i,b)?500:b.kind==='property'?b.rent[0]:40))})).sort(order);
   if(loans.length)return command('mortgage',{space:loans[0].space});
   if(sell.length)return command('sell-development',{space:sell[0].space});
   return command('bankrupt');
  }
  if(v.phase==='end')return command('end');
  if(v.phase!=='roll')throw Error('BOT_PHASE');
  if(p.locked){
   if(v.release.length)return command('use-release',{card:v.release[0]});
   const {jackpot}=exposure(v,i);if(cash-RULES.bail>=reserve&&cash>=c.bail&&(p.attempts>0||jackpot>RULES.bail||level==='Easy'))return command('bail');
   return command('roll'); // caller generates fresh dice after selection
  }
  if(management<4){
   const build=properties.filter(b=>owned(v,i,b)&&complete(v,i,b)&&v.assets[b.index].level<RULES.maxDevelopment&&v.assets[b.index].level===minLevel(v,b)&&cash-b.development>=Math.max(c.build,reserve)).map(b=>({space:b.index,score:(b.rent[v.assets[b.index].level+1]-b.rent[v.assets[b.index].level])/b.development})).sort(order);
   if(build.length){management++;return command('develop',{space:build[0].space});}
   const unmortgage=properties.filter(b=>owned(v,i,b)&&v.assets[b.index].mortgaged&&cash-Math.ceil(Math.floor(b.price/2)*(100+RULES.mortgageInterestPercent)/100)>=reserve+100).map(b=>({space:b.index,score:held(v,i,b)/group(b).length+b.price/1000})).sort(order);
   if(unmortgage.length){management++;return command('unmortgage',{space:unmortgage[0].space});}
   // One non-countering proposal per public round, and a cooldown per asset.
   // Prefer consolidation by the holder with most of the group (seat tie break).
   if(!offered){
    const deals=[];
    for(const b of properties){const a=v.assets[b.index];if(b.kind!=='property'||a.owner<0||a.owner===i||a.mortgaged||!clean(v,b)||v.players[a.owner].bankrupt)continue;
     const n=held(v,i,b),seller=held(v,a.owner,b);
     if(!n||n<seller||n===seller&&i>a.owner||v.round-(attempted.get(b.index)??-100)<12)continue;
     const price=Math.ceil(b.price*c.trade+(group(b).length-n===1?b.price*.15:0));
     if(cash-price>=reserve+50)deals.push({space:b.index,other:a.owner,price,score:n/group(b).length*1000-price});
    }
    deals.sort(order);if(deals.length){const x=deals[0];offered=true;management++;attempted.set(x.space,v.round);return command('offer-trade',{other:x.other,giveCash:x.price,take:[x.space]});}
   }
  }
  return command('roll');
 };
 return Object.freeze({level,decide});
}
