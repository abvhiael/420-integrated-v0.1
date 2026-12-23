// SP-3.2 — canonical partnership Spades deck/deal foundation.
// No room state or transport authority. Seeded entry points are fixtures only.
export const RULESET='partnership-spades-bonggoggles-v1';
export const REVISION='1.0.0';
export const SUITS=Object.freeze(['clubs','diamonds','hearts','spades']);
export const RANKS=Object.freeze(['2','3','4','5','6','7','8','9','10','j','q','k','a']);
const inventory=Object.freeze(SUITS.flatMap(s=>RANKS.map(r=>s+'-'+r)));
const identities=new Set(inventory);
const validSeat=s=>Number.isInteger(s)&&s>=0&&s<4;
export function canonicalDeck(){return [...inventory];}
export function isCardId(id){return typeof id==='string'&&identities.has(id);}
export function validateDeck(deck){
 if(!Array.isArray(deck)||deck.length!==52)throw Error('Expected exactly 52 canonical cards');
 const seen=new Set();
 for(let i=0;i<52;i++){const id=deck[i];if(!isCardId(id)||seen.has(id))throw Error('Invalid or duplicate card identity');seen.add(id);}
 return true;
}
export function nextDealer(dealer){if(!validSeat(dealer))throw Error('Invalid dealer seat');return (dealer+1)%4;}
export function validateDeal(deal){
 if(!deal||deal.ruleset!==RULESET||deal.revision!==REVISION||!validSeat(deal.dealer)||deal.firstSeat!==nextDealer(deal.dealer)||!Array.isArray(deal.hands)||deal.hands.length!==4)throw Error('Invalid deal metadata');
 const cards=[];
 for(const hand of deal.hands){if(!Array.isArray(hand)||hand.length!==13)throw Error('Invalid hand length');for(let i=0;i<13;i++)cards.push(hand[i]);}
 return validateDeck(cards);
}
// Uint32 rejection sampling removes modulo bias. Failure is closed, never Math.random.
export function uniformIndex(nextWord,bound){
 if(typeof nextWord!=='function'||!Number.isInteger(bound)||bound<1||bound>52)throw Error('Invalid random bound/source');
 const range=4294967296,limit=range-range%bound;
 for(let attempt=0;attempt<1024;attempt++){const x=nextWord();if(!Number.isInteger(x)||x<0||x>=range)throw Error('Invalid entropy word');if(x<limit)return x%bound;}
 throw Error('Entropy rejection limit exceeded');
}
function secureWord(){
 if(typeof globalThis.crypto?.getRandomValues!=='function')throw Error('Secure entropy unavailable');
 return globalThis.crypto.getRandomValues(new Uint32Array(1))[0];
}
function fixtureWord(seed){
 if(!Number.isInteger(seed)||seed<0||seed>0xffffffff)throw Error('Fixture seed must be uint32');
 let x=seed===0?0x6d2b79f5:seed;
 return ()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0;};
}
function shuffle(nextWord){
 const deck=canonicalDeck();
 for(let i=51;i>0;i--){const j=uniformIndex(nextWord,i+1);[deck[i],deck[j]]=[deck[j],deck[i]];}
 validateDeck(deck);return deck;
}
function dealDeck(deck,dealer){
 validateDeck(deck);const firstSeat=nextDealer(dealer),hands=[[],[],[],[]];
 for(let i=0;i<52;i++)hands[(firstSeat+i)%4].push(deck[i]);
 const result={ruleset:RULESET,revision:REVISION,dealer,firstSeat,hands};
 validateDeal(result);return result;
}
export function secureShuffle(){return shuffle(secureWord);}
export function newSecureDeal(){return dealDeck(secureShuffle(),uniformIndex(secureWord,4));}
export function nextSecureDeal(previousDealer){const dealer=nextDealer(previousDealer);return dealDeck(secureShuffle(),dealer);}
// Fixture entry points must never be bound to untrusted online match commands.
export function seededFixtureDeck(seed){return shuffle(fixtureWord(seed));}
export function newSeededFixture(seed){const next=fixtureWord(seed);return dealDeck(shuffle(next),uniformIndex(next,4));}
export function dealFromFixtureDeck(deck,dealer){return dealDeck(deck,dealer);}
export function nextSeededFixture(seed,previousDealer){return dealDeck(seededFixtureDeck(seed),nextDealer(previousDealer));}
