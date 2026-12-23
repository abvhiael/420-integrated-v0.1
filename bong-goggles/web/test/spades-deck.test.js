import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {canonicalDeck,isCardId,validateDeck,validateDeal,nextDealer,uniformIndex,secureShuffle,newSecureDeal,nextSecureDeal,seededFixtureDeck,newSeededFixture,nextSeededFixture,dealFromFixtureDeck,RULESET,REVISION,SUITS,RANKS} from '../core/spades-deck.js';
import {SPADES_SUITS,SPADES_RANKS,spadesCardPath} from '../core/spades-art.js';
const data=name=>JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/'+name,import.meta.url),'utf8'));
const r=data('partnership-spades-bonggoggles-v1.json'),v=data('spades-v1-deal-vectors.json');
test('canonical manifest, fixture inventory and all SP-1 artwork identities agree',()=>{
 assert.equal(RULESET,r.rulesetId);assert.equal(REVISION,r.version);assert.equal(v.ruleset,RULESET);assert.equal(v.revision,REVISION);
 assert.deepEqual(SUITS,r.deck.suits);assert.deepEqual(RANKS,r.deck.ranksAscending);
 assert.deepEqual(canonicalDeck(),v.inventory);assert.equal(new Set(canonicalDeck()).size,52);
 assert.deepEqual([...SUITS].sort(),[...SPADES_SUITS].sort());assert.deepEqual([...RANKS].sort(),[...SPADES_RANKS].sort());
 for(const id of canonicalDeck()){assert.equal(isCardId(id),true);assert.match(spadesCardPath(...id.split('-')),/\.png$/);}
 const copy=canonicalDeck();copy.pop();assert.equal(canonicalDeck().length,52);
});
test('one-card clockwise deal starts left of each of four dealers, no mutation',()=>{
 const deck=canonicalDeck(),snapshot=[...deck];
 for(const expected of v.ordered){const actual=dealFromFixtureDeck(deck,expected.dealer);assert.deepEqual(actual,expected);assert.equal(validateDeal(actual),true);assert.equal(nextDealer(expected.dealer),expected.firstSeat);}
 assert.deepEqual(deck,snapshot);const d=dealFromFixtureDeck(deck,3);d.hands[0][0]='joker';assert.deepEqual(deck,snapshot);
});
test('six seeded deck/deal fixtures and 24 dealer rotations match independent oracle',()=>{
 for(const f of v.seeded){assert.deepEqual(seededFixtureDeck(f.seed),f.deck);assert.deepEqual(newSeededFixture(f.seed),f.deal);for(const rot of f.rotations){assert.deepEqual(nextSeededFixture(f.seed,rot.previousDealer),rot.deal);}}
});
test('rejection sampling, invalid word/bounds and bounded entropy failure',()=>{
 for(const f of v.rejection){let i=0;assert.equal(uniformIndex(()=>f.words[i++],f.bound),f.expected);assert.equal(i,f.consumed);}
 for(const b of [0,-1,53,1.5,NaN])assert.throws(()=>uniformIndex(()=>0,b));
 for(const w of [-1,4294967296,0.5,NaN,undefined])assert.throws(()=>uniformIndex(()=>w,52));
 let count=0;assert.throws(()=>uniformIndex(()=>{count++;return 4294967295;},52),/rejection limit/);assert.equal(count,1024);
 assert.throws(()=>uniformIndex(()=>{throw Error('entropy failed');},4),/entropy failed/);
});
test('complete deck integrity rejects missing, duplicate, fabricated, sparse, invalid typed cards',()=>{
 const deck=canonicalDeck(),bad=[null,{},deck.slice(1),[...deck,deck[0]],[deck[1],...deck.slice(1)],['joker',...deck.slice(1)],['spade-a',...deck.slice(1)],['clubs-A',...deck.slice(1)],[1,...deck.slice(1)],Array(52)];
 for(const d of bad){assert.throws(()=>validateDeck(d));assert.throws(()=>dealFromFixtureDeck(d,0));}
 for(const s of [-1,4,NaN,0.5,'0',null]){assert.throws(()=>nextDealer(s));assert.throws(()=>dealFromFixtureDeck(deck,s));assert.throws(()=>nextSecureDeal(s));}
 for(const s of [-1,4294967296,NaN,0.5,'1',null])assert.throws(()=>newSeededFixture(s));
});
test('dealt-hand validation rejects cross-hand duplicates, malformed counts, metadata and first seat',()=>{
 const make=()=>dealFromFixtureDeck(canonicalDeck(),0);
 for(const mutate of [d=>{d.hands[1][0]=d.hands[0][0]},d=>{d.hands[0][0]='joker'},d=>{d.hands[1].pop()},d=>{delete d.hands[1][0]},d=>{d.hands.pop()},d=>{d.dealer=4},d=>{d.firstSeat=0},d=>{d.ruleset='foreign'},d=>{d.revision='2.0.0'}]){const d=make();mutate(d);assert.throws(()=>validateDeal(d));}
});
test('secure entropy path produces valid fresh decks, deals and rotating dealer cycle',()=>{
 for(let i=0;i<32;i++)assert.equal(validateDeck(secureShuffle()),true);
 let d=newSecureDeal();assert.equal(validateDeal(d),true);const first=d.dealer;
 for(let i=1;i<=8;i++){d=nextSecureDeal(d.dealer);assert.equal(validateDeal(d),true);assert.equal(d.dealer,(first+i)%4);}
});
