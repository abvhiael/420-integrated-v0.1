import assert from 'node:assert/strict';
import {readFile,writeFile,mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import * as canonical from '../core/potopoly-engine.js';
import {actingSeat,publicBotView,createPotopolyPolicy} from '../core/potopoly-bot.js';
import {netWorth} from '../core/potopoly-local.js';
const shard=Number(process.argv[2]),out=process.argv[3],limit=6000,levels=['Easy','Medium','Hard'];
assert.ok(Number.isInteger(shard)&&shard>=0&&shard<5&&out);
const core=new URL('../core/',import.meta.url),tmp=await mkdtemp(resolve(tmpdir(),'pt15-counterfactual-'));
const source=await readFile(new URL('potopoly-engine.js',core),'utf8');
const old='p.cash+=amount;s.ledger.push({id,seq:origin,origin,actor:i,reason:\'chill\'';
assert.equal(source.split(old).length,2,'counterfactual patch anchor');
const variant=source.replace(old,"/* PT15 study only: penalty currency exits circulation. */s.ledger.push({id,seq:origin,origin,actor:i,reason:'chill'");
await writeFile(resolve(tmp,'package.json'),'{"type":"module"}');
await writeFile(resolve(tmp,'engine.js'),variant);
for(const name of ['potopoly-rules.json','potopoly-cards.json'])await writeFile(resolve(tmp,name),await readFile(new URL(name,core)));
const sink=await import(pathToFileURL(resolve(tmp,'engine.js')).href);
const digest=x=>createHash('sha256').update(x).digest('hex');
const mix=x=>{x=(x^(x>>>16))>>>0;x=Math.imul(x,0x7feb352d)>>>0;x=(x^(x>>>15))>>>0;x=Math.imul(x,0x846ca68b)>>>0;return ((x^(x>>>16))>>>0)||1;};
const rng=seed=>()=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return seed>>>0;};
const die=next=>{let x;do{x=next();}while(x>=4294967292);return 1+x%6;};
const newMetrics=()=>({commands:{},properties:Object.fromEntries(canonical.BOARD.filter(b=>b.id).map(b=>[b.index,{buy:0,auction:0,auctionCash:0,maxBid:0,develop:0}])),maxAuctionCommands:0,maxTurnCommands:0});
const stats=[newMetrics(),newMetrics()],rows=[];
function simulate(engine,seed,n,seatLevels,mode,metrics){
 const policies=seatLevels.map(createPotopolyPolicy),dice=seatLevels.map((_,i)=>rng(mix(seed^Math.imul(i+1,0x9e3779b9))));
 let s=engine.newGame(n,seed,'pt15-'+seed),maxPot=0,contributions=0,collections=0,paidOut=0,auctionSteps=0,turnSteps=0,develop=0,acquired=0,bids=0,auctionCash=0;
 while(s.phase!=='complete'&&s.seq<limit){
  const actor=actingSeat(s),view=publicBotView(s,actor);
  if(mode===1)view.pot=0; // agents do not anticipate a jackpot that cannot be won
  const intent=policies[actor].decide(view),c={...intent,actor,matchId:s.matchId,seq:s.seq};
  if(c.kind==='roll'){c.d1=die(dice[actor]);c.d2=die(dice[actor]);}
  const before=s;s=engine.applyCommand(before,c);
  assert.equal(s.seq,before.seq+1);
  assert.ok(s.players.every(p=>Number.isSafeInteger(p.cash)&&p.cash>=0),'negative/unsafe balance');
  const k=c.kind;metrics.commands[k]=(metrics.commands[k]??0)+1;
  if(k==='buy'){metrics.properties[before.players[actor].position].buy++;acquired++;}
  if(k==='develop'){metrics.properties[c.space].develop++;develop++;}
  if(before.phase==='auction'){
   auctionSteps++;metrics.maxAuctionCommands=Math.max(metrics.maxAuctionCommands,auctionSteps);
   assert.ok(auctionSteps<=500,'auction stalled');
   if(s.phase!=='auction'&&s.assets[before.auction.space].owner>=0){
    const price=k==='bid'?c.amount:before.auction.bid,b=metrics.properties[before.auction.space];
    b.auction++;b.auctionCash+=price;b.maxBid=Math.max(b.maxBid,price);acquired++;bids++;auctionCash+=price;
   }
  }else auctionSteps=0;
  if(s.round===before.round)turnSteps++;else turnSteps=0;
  metrics.maxTurnCommands=Math.max(metrics.maxTurnCommands,turnSteps);assert.ok(turnSteps<=500,'turn stalled');
  for(let j=before.ledger.length;j<s.ledger.length;j++){
   const e=s.ledger[j];maxPot=Math.max(maxPot,e.balance,e.reason==='chill'?e.amount:0);
   if(e.reason==='chill'){if(e.amount>0)collections++;paidOut+=e.amount;}else contributions+=e.amount;
  }
  if(s.seq%250===0)engine.restoreGame(s);
 }
 engine.restoreGame(s);
 assert.equal(contributions-paidOut,s.pot);
 if(s.phase==='complete')assert.equal(s.players.filter(p=>!p.bankrupt).length,1);
 const wealth=s.players.map((_,i)=>netWorth(s,i));
 // Each row has a reproducible seed and per-seat final wealth, even at censoring.
 return [s.seq,s.round,s.phase==='complete'?s.winner:-1,maxPot,contributions,collections,mode===0?paidOut:0,paidOut,s.players.filter(p=>p.bankrupt).length,acquired,bids,auctionCash,develop,wealth,s.players.map(p=>p.cash)];
}
try{
 for(let i=0;i<1000;i++){
  const id=shard*1000+i,n=2+shard,seed=mix(0x42015000+id),v=i%6;
  const seatLevels=Array.from({length:n},(_,j)=>v<3?levels[v]:levels[(j+v-3)%3]);
  const a=simulate(canonical,seed,n,seatLevels,0,stats[0]),b=simulate(sink,seed,n,seatLevels,1,stats[1]);
  rows.push([id,seed,seatLevels.map(x=>levels.indexOf(x)),a,b]);
  if((i+1)%100===0)console.log('PT15 shard '+shard+' completed '+(i+1)+' pairs');
 }
 const data={schema:1,shard,seats:2+shard,limit,pairs:1000,columns:['commands','turns','winner','maxPot','contributions','positiveCollections','actualPayout','notionalCleared','bankruptcies','acquisitions','auctions','auctionCash','developments','wealthBySeat','cashBySeat'],sourceSha256:digest(source),counterfactualSha256:digest(variant),metrics:stats,rows};
 await writeFile(out,JSON.stringify(data)+'\n');
 console.log('PT15 SHARD PASS '+shard+' 2000 matches (completed or right-censored)');
}finally{await rm(tmp,{recursive:true,force:true});}
