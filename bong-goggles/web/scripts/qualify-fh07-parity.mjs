import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFileSync,writeFileSync} from 'node:fs';
import {CONTRACTS,legalCards,newFixtureMatch} from '../core/five-hundred-engine.js';
const stable=v=>Array.isArray(v)?'['+v.map(stable).join(',')+']':v&&typeof v==='object'?'{'+Object.keys(v).sort().map(k=>JSON.stringify(k)+':'+stable(v[k])).join(',')+'}':JSON.stringify(v);
const expected=JSON.parse(readFileSync(process.env.FH07_GO_RESULT)).parity;
assert.equal(Object.keys(expected).length,128);
let commands=0;const digest={};
for(let seed=1;seed<=128;seed++){
 let rng=(seed^0xa5a5a5a5)>>>0;const pick=n=>{rng^=rng<<13;rng^=rng>>>17;rng^=rng<<5;rng>>>=0;return rng%n;};
 const m=newFixtureMatch(seed,seed%4),h=createHash('sha256');let s=m.snapshot();h.update(stable(s)+'\n');
 for(let step=0;s.phase!=='match-complete'&&step<8192;step++){
  let c={version:s.version,seat:s.turn};
  switch(s.phase){
   case 'bidding':c.kind='bid';c.contract=s.auction.length===0&&!(s.dealNumber===1&&seed%17===0)?CONTRACTS[(seed+s.dealNumber)%26]:'pass';break;
   case 'kitty-discard':case 'nullo-discard':{c.kind='discard';const hand=[...s.hands[s.turn]],n=s.phase==='kitty-discard'?6:1;c.cards=[];for(let i=0;i<n;i++)c.cards.push(hand.splice(pick(hand.length),1)[0]);break;}
   case 'nullo-exchange':c.kind='exchange';c.card=s.hands[s.turn][pick(s.hands[s.turn].length)];break;
   case 'playing':{c.kind='play';const xs=legalCards(s);Object.assign(c,xs[pick(xs.length)]);break;}
   case 'hand-complete':c.kind='advance';break;default:throw Error(s.phase);
  }
  s=m.apply(c);h.update(stable(s)+'\n');commands++;
 }
 assert.equal(s.phase,'match-complete');digest[seed]=h.digest('hex');assert.equal(digest[seed],expected[seed],'state trace seed '+seed);
}
writeFileSync(process.env.FH07_PARITY_RESULT,JSON.stringify({matches:128,commands,digests:digest},null,2)+'\n');console.log('FH07 RANDOM PARITY PASS 128 complete matches, '+commands+' state transitions');
