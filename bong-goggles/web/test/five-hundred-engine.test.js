import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {SUITS,RANKS,RULESET,REVISION,CONTRACTS,canonicalDeck,validateDeck,contractPoints,fixtureDeck,secureDeck,dealDeck,effectiveSuit,trickWinner,legalBids,legalCards,newFixtureMatch,newMatch,newMatchFromDeck,uniformIndex} from '../core/five-hundred-engine.js';
const vectors=JSON.parse(readFileSync(new URL('../../../packages/fivehundred/testdata/fh02-vectors.json',import.meta.url)));
const profile=JSON.parse(readFileSync(new URL('../core/five-hundred-rules.json',import.meta.url)));
const command=(s,kind,extra={})=>({kind,version:s.version,seat:s.turn,...extra});
const clone=x=>structuredClone(x);
test('FH-02 frozen rules, complete deck, deterministic deal and secure entropy',()=>{
 assert.equal(RULESET,profile.id);assert.equal(REVISION,profile.version);
 assert.deepEqual(SUITS,profile.suits);assert.deepEqual(RANKS,profile.rankHighToLow);
 assert.equal(profile.activation,'planned');assert.equal(CONTRACTS.length,26);
 const d=canonicalDeck();assert.equal(d.length,46);assert.equal(new Set(d).size,46);assert.ok(d.every(c=>!/-[23]$/.test(c)));
 assert.deepEqual(fixtureDeck(0),fixtureDeck(0));assert.notDeepEqual(fixtureDeck(1),fixtureDeck(2));
 for(let dealer=0;dealer<4;dealer++){const x=dealDeck(d,dealer);assert.deepEqual(x.hands.map(h=>h.length),[10,10,10,10]);assert.equal(x.kitty.length,6);assert.equal(x.hands[(dealer+1)%4][0],d[0]);validateDeck([...x.hands.flat(),...x.kitty]);}
 const wrong=[...d];wrong[0]=wrong[1];assert.throws(()=>validateDeck(wrong));assert.throws(()=>dealDeck(d,4));assert.throws(()=>fixtureDeck(-1));
 let words=[0xffffffff,9];assert.equal(uniformIndex(()=>words.shift(),10),9);assert.throws(()=>uniformIndex(()=>-1,4));assert.throws(()=>uniformIndex(()=>0,0));
 validateDeck(secureDeck());const m=newMatch();assert.equal(m.snapshot().phase,'bidding');assert.equal(m.snapshot().scores[0],0);
 const s=m.snapshot();s.hands[0].pop();assert.equal(m.snapshot().hands[0].length,10);assert.throws(()=>m.project(-1));
});
test('FH-02 independent scoring, trump ordering and legal-choice vectors',()=>{
 for(let n=6;n<=10;n++)for(let i=0;i<5;i++)assert.equal(contractPoints(n+'-'+[...SUITS,'no-trump'][i]),vectors.scoring[n-6][i]);
 assert.equal(contractPoints('nullo'),500);for(const c of ['misere','open-misere','5-hearts','11-hearts','06-hearts','6-spades\n','pass',''])assert.throws(()=>contractPoints(c));
 assert.equal(effectiveSuit('diamonds-jack','hearts'),'hearts');assert.equal(effectiveSuit('clubs-jack','spades'),'spades');assert.equal(effectiveSuit('joker-black','no-trump'),'');
 for(const v of vectors.tricks)assert.equal(trickWinner(v.cards.map((card,seat)=>({card,seat})),v.trump,v.lead),v.winner);
 for(const v of vectors.legal){const s={phase:'playing',turn:0,hands:[v.hand,[],[],[]],lead:v.lead,trump:v.trump,leadSuits:v.leadSuits};assert.deepEqual(legalCards(s),v.choices,v.id);}
});
test('FH-02 failed deal provider is atomic',()=>{
 const m=newMatchFromDeck(0,canonicalDeck(),()=>{throw Error('entropy unavailable');});
 for(let i=0;i<3;i++)m.apply(command(m.snapshot(),'bid',{contract:'pass'}));
 const before=m.snapshot();assert.throws(()=>m.apply(command(before,'bid',{contract:'pass'})));assert.deepEqual(m.snapshot(),before);
});
test('FH-02 complete shared scenario replay, atomic illegal transitions and private projections',()=>{
 const traces=[];let accepted=0,rejected=0,nomination=0,completed=0,fullMatches=0,redeals=0;
 const phases=new Set();
 for(const v of vectors.cases){
  const m=newFixtureMatch(v.seed,v.dealer,v.deck??fixtureDeck(v.seed));
  let s=m.snapshot(),caseAccepted=0,caseRejected=0;
  const record=()=>{const projections=[0,1,2,3].map(seat=>{const p=m.project(seat);assert.deepEqual(p.hand,s.hands[seat]);assert.deepEqual(p.handCounts,s.hands.map(h=>h.length));for(const k of ['hands','kitty','discards'])assert.ok(!(k in p));if(seat!==s.turn){assert.deepEqual(p.legalCards,[]);assert.deepEqual(p.legalBids,[]);}return p;});traces.push({case:v.id,state:s,bids:legalBids(s),cards:legalCards(s),projections});};
  const reject=c=>{assert.throws(()=>m.apply(c),v.id+' '+JSON.stringify(c));assert.deepEqual(m.snapshot(),s);caseRejected++;};
  record();
  for(let step=0;step<6000;step++){
   phases.add(s.phase);
   if(s.phase==='match-complete'){reject({kind:'advance',seat:0,version:s.version});fullMatches++;break;}
   if(s.phase==='hand-complete'&&!v.match)break;
   let c;
   if(s.phase==='bidding'){
    const bid=v.allPass&&s.dealNumber===1?'pass':v.auction&&s.dealNumber===1?v.auction[s.auction.length]:s.auction.length===0?v.contract:'pass';
    c=command(s,'bid',{contract:bid});for(const b of [...CONTRACTS,'misere','5-hearts'])if(!legalBids(s).includes(b))reject(command(s,'bid',{contract:b}));
   }else if(s.phase==='kitty-discard'||s.phase==='nullo-discard'){
    const n=s.phase==='kitty-discard'?6:1,h=s.hands[s.turn];assert.equal(h.length,n+10);c=command(s,'discard',{cards:h.slice(-n)});
    reject(command(s,'discard',{cards:[]}));reject(command(s,'discard',{cards:Array(n).fill('not-a-card')}));if(n>1)reject(command(s,'discard',{cards:Array(n).fill(h[0])}));
   }else if(s.phase==='nullo-exchange'){
    assert.equal(s.turn,(s.bidder+2)%4);assert.equal(s.kitty.length,6);c=command(s,'exchange',{card:s.hands[s.turn].at(-1)});reject(command(s,'exchange',{card:'not-a-card'}));
   }else if(s.phase==='playing'){
    const choices=legalCards(s);assert.ok(choices.length,v.id);const choice=choices.find(x=>x.nominate)||(v.policy==='last'?choices.at(-1):choices[0]);c=command(s,'play',choice);
    for(const card of s.hands[s.turn])for(const nominate of ['',...SUITS])if(!choices.some(x=>x.card===card&&x.nominate===nominate))reject(command(s,'play',{card,nominate}));
    reject(command(s,'play',{card:canonicalDeck().find(x=>!s.hands[s.turn].includes(x)),nominate:''}));if(choice.nominate)nomination++;
   }else if(s.phase==='hand-complete'){c=command(s,'advance');}else assert.fail('unexpected phase '+s.phase);
   reject({...c,version:c.version+1});reject({...c,seat:(c.seat+1)%4});reject(command(s,s.phase==='hand-complete'?'bid':'advance',s.phase==='hand-complete'?{contract:'pass'}:{}));
   const before=s;s=m.apply(c);caseAccepted++;assert.equal(s.version,before.version+1);
   if(s.dealNumber!==before.dealNumber){assert.equal(s.dealer,(before.dealer+1)%4);assert.deepEqual(s.scores,before.scores);assert.equal(s.completedHands,before.completedHands);assert.equal(s.auction.length,0);if(before.phase==='bidding')redeals++;}
   if(s.completedHands!==before.completedHands){completed++;const x=s.lastSettlement,p=contractPoints(x.contract),team=x.bidder%2,success=x.contract==='nullo'?s.wins[x.bidder]===0:s.wins[team]+s.wins[team+2]>=Number(x.contract.split('-')[0]);assert.equal(x.success,success);assert.equal(x.points,p);assert.equal(x.awarded,success?team:1-team);const scores=[...before.scores];scores[x.awarded]+=p;assert.deepEqual(s.scores,scores);assert.equal(s.history.length,x.contract==='nullo'&&!success?s.history.length:10);if(x.contract==='nullo'&&!success)assert.equal(s.history.at(-1).winner,x.bidder);assert.equal(s.phase,Math.max(...scores)>=1000?'match-complete':'hand-complete');}
   record();
  }
  assert.ok(s.phase===(v.match?'match-complete':'hand-complete'),v.id+' did not finish');
  if(v.expectSuccess!==undefined)assert.equal(s.lastSettlement.success,v.expectSuccess,v.id);
  if(v.expectedScores)assert.deepEqual(s.scores,v.expectedScores,v.id);
  traces.push({case:v.id,accepted:caseAccepted,rejected:caseRejected});accepted+=caseAccepted;rejected+=caseRejected;
 }
 assert.ok(redeals>=1);assert.ok(nomination>=1);assert.ok(fullMatches>=2);assert.ok(completed>=vectors.cases.length);assert.ok(rejected>accepted);assert.equal(phases.size,7);
 if(process.env.FH02_JS_TRACE)writeFileSync(process.env.FH02_JS_TRACE,traces.map(x=>JSON.stringify(x)).join('\n')+'\n');
 console.log(JSON.stringify({cases:vectors.cases.length,accepted,rejected,nomination,completed,fullMatches,redeals,records:traces.length}));
});
