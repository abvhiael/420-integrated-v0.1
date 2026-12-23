export function verifySpecification(r,f){
 const ensure=(ok,label)=>{if(!ok)throw Error(label);};
 const eq=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
 ensure(r.rulesetId===f.rulesetId&&r.version===f.version,'identity');
 ensure(r.players===4&&eq(r.teams,[[0,2],[1,3]])&&r.deck.suits.length*r.deck.ranksAscending.length===52&&r.deck.cardsPerPlayer*4===52&&new Set(r.deck.suits).size===4&&new Set(r.deck.ranksAscending).size===13,'deck and teams');
 ensure(r.deck.ranksAscending.at(-1)==='a'&&r.deck.ranksAscending[0]==='2'&&r.deck.jokers===0&&r.play.trump==='spades'&&r.match.target===500&&r.bidding.min===0&&r.bidding.max===13&&r.bidding.blindNil===false&&r.economy.walletRequired===false&&r.economy.wagering===false&&r.deal.passing===false,'fixed rules');
 const s=r.scoring;
 for(const v of f.scoring){
  let b=0,t=0,nil=0,nilBags=0;
  ensure(v.bids.length===2&&v.tricks.length===2&&v.bids.every(x=>Number.isInteger(x)&&x>=0&&x<=13)&&v.tricks.every(x=>Number.isInteger(x)&&x>=0)&&v.tricks[0]+v.tricks[1]<=13&&v.priorBags>=0&&v.priorBags<10,v.id+' input');
  for(let i=0;i<2;i++)if(v.bids[i]===0){nil+=v.tricks[i]===0?s.nilSuccess:s.nilFailure;nilBags+=v.tricks[i];}else{b+=v.bids[i];t+=v.tricks[i];}
  const contract=b*(t>=b?s.contractMultiplier:s.failedContractMultiplier),bags=nilBags+Math.max(0,t-b),bagPoints=bags*s.overtrickPoints,total=v.priorBags+bags*s.overtrickBags,penalty=s.bagPenalty*Math.floor(total/s.bagThreshold),newBags=total%s.bagThreshold;
  ensure(eq({contract,nil,bagPoints,newBags,penalty,delta:contract+nil+bagPoints+penalty},v.expected),v.id);
 }
 for(const v of f.match){const [a,b]=v.scores;ensure((a===b||Math.max(a,b)<r.match.target?null:a>b?0:1)===v.winner,'match '+v.scores);}
 const suit=c=>c.split('-')[0],rank=c=>r.deck.ranksAscending.indexOf(c.split('-')[1]),valid=c=>r.deck.suits.includes(suit(c))&&rank(c)>=0;
 for(const v of f.legalPlay){ensure(v.hand.every(valid)&&new Set(v.hand).size===v.hand.length,v.id+' identities');const following=v.hand.filter(c=>suit(c)===v.ledSuit),other=v.hand.filter(c=>suit(c)!==r.play.trump);ensure(eq(v.ledSuit?(following.length?following:v.hand):(!v.broken&&other.length?other:v.hand),v.expected),v.id);}
 for(const v of f.trick){ensure(v.cards.length===4&&new Set(v.cards).size===4&&v.cards.every(valid),'trick identities');const target=v.cards.some(c=>suit(c)===r.play.trump)?r.play.trump:suit(v.cards[0]);const w=v.cards.reduce((best,c,i)=>suit(c)===target&&(best<0||rank(c)>rank(v.cards[best]))?i:best,-1);ensure(w===v.expectedWinnerOffset,'trick winner '+v.cards);}
 return {scoring:f.scoring.length,match:f.match.length,legalPlay:f.legalPlay.length,trick:f.trick.length,total:f.scoring.length+f.match.length+f.legalPlay.length+f.trick.length};
}

import {readFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
import {resolve} from 'node:path';
const root=resolve(fileURLToPath(new URL('.',import.meta.url)),'../../docs/games/classics/spades');
console.log(JSON.stringify(verifySpecification(JSON.parse(readFileSync(resolve(root,'partnership-spades-bonggoggles-v1.json'),'utf8')),JSON.parse(readFileSync(resolve(root,'spades-v1-vectors.json'),'utf8'))),null,2));
