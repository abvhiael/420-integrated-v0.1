// FH-02: pure trusted rules engine. Never expose snapshots or deal providers to remote clients.
export const SUITS=Object.freeze(['spades','clubs','diamonds','hearts']);
export const RANKS=Object.freeze(['ace','king','queen','jack','10','9','8','7','6','5','4']);
export const RULESET='canadian-500', REVISION='1.0.0';
const deck=Object.freeze([...SUITS.flatMap(s=>RANKS.map(r=>s+'-'+r)),'joker-black','joker-red']);
const ids=new Set(deck), assert=(v,msg='invalid command')=>{if(!v)throw Error(msg);};
const seatOK=s=>Number.isInteger(s)&&s>=0&&s<4;
const next=s=>(s+1)%4, partner=s=>(s+2)%4;
export const canonicalDeck=()=>[...deck];
export function validateDeck(d){assert(Array.isArray(d)&&d.length===46&&new Set(d).size===46&&d.every(c=>ids.has(c)),'invalid deck');return true;}
export function contractPoints(c){if(c==='nullo')return 500;const m=typeof c==='string'&&/^(6|7|8|9|10)-(spades|clubs|diamonds|hearts|no-trump)$/.exec(c);assert(m&&m[0]===c,'invalid contract');return 40+100*(Number(m[1])-6)+20*[...SUITS,'no-trump'].indexOf(m[2]);}
export const CONTRACTS=Object.freeze([...Array.from({length:5},(_,i)=>[...SUITS,'no-trump'].map(s=>(i+6)+'-'+s)).flat(),'nullo'].sort((a,b)=>contractPoints(a)-contractPoints(b)));
export function uniformIndex(word,n){assert(Number.isInteger(n)&&n>=1&&n<=46,'invalid entropy bound');const limit=4294967296-4294967296%n;for(let i=0;i<1024;i++){const x=word();assert(Number.isInteger(x)&&x>=0&&x<=0xffffffff,'invalid entropy');if(x<limit)return x%n;}throw Error('entropy rejection limit');}
function fixtureWord(seed){assert(Number.isInteger(seed)&&seed>=0&&seed<=0xffffffff,'invalid seed');let x=seed||0x6d2b79f5;return()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0;};}
function secureWord(){assert(typeof globalThis.crypto?.getRandomValues==='function','secure entropy unavailable');return globalThis.crypto.getRandomValues(new Uint32Array(1))[0];}
function shuffle(word){const d=canonicalDeck();for(let i=d.length-1;i>0;i--){const j=uniformIndex(word,i+1);[d[i],d[j]]=[d[j],d[i]];}return d;}
export const fixtureDeck=seed=>shuffle(fixtureWord(seed));
export const secureDeck=()=>shuffle(secureWord);
export function dealDeck(d,dealer){validateDeck(d);assert(seatOK(dealer),'invalid dealer');const hands=[[],[],[],[]],kitty=[];let i=0;for(const [n,k] of [[3,3],[4,0],[3,3]]){for(let j=1;j<=4;j++)hands[(dealer+j)%4].push(...d.slice(i,i+=n));kitty.push(...d.slice(i,i+=k));}return {hands,kitty};}
const joker=c=>c.startsWith('joker-');
const sameColor=(a,b)=>(['spades','clubs'].includes(a)===['spades','clubs'].includes(b));
export function effectiveSuit(c,trump){assert(ids.has(c),'invalid card');assert([...SUITS,'no-trump'].includes(trump),'invalid trump');if(joker(c))return trump==='no-trump'?'':trump;const [s,r]=c.split('-');return trump!=='no-trump'&&r==='jack'&&sameColor(s,trump)?trump:s;}
function strength(c,trump){if(c==='joker-black')return 100;if(c==='joker-red')return 99;const [s,r]=c.split('-');if(trump!=='no-trump'&&r==='jack'&&sameColor(s,trump))return s===trump?98:97;return 20-RANKS.indexOf(r);}
const trumpOf=c=>c==='nullo'?'no-trump':c.slice(c.indexOf('-')+1);
export function trickWinner(plays,trump,lead){assert(Array.isArray(plays)&&plays.length>0&&SUITS.includes(lead),'invalid trick');let best=plays[0];const val=c=>{const s=effectiveSuit(c,trump);return (trump==='no-trump'&&joker(c)||trump!=='no-trump'&&s===trump)?1000+strength(c,trump):s===lead?strength(c,trump):0;};for(const p of plays.slice(1))if(val(p.card)>val(best.card))best=p;return best.seat;}
function fresh(dealer,d,n,scores,completed,version,last){const {hands,kitty}=dealDeck(d,dealer);return {ruleset:RULESET,revision:REVISION,version,phase:'bidding',dealNumber:n,completedHands:completed,dealer,turn:next(dealer),scores:[...scores],hands,kitty,discards:[],auction:[],contract:'',bidder:-1,trump:'',inactive:-1,lead:'',leadSuits:[],trick:[],history:[],wins:[0,0,0,0],lastSettlement:last,winner:-1};}
export function legalBids(s){if(s.phase!=='bidding')return [];return ['pass',...CONTRACTS.filter(c=>!s.contract||contractPoints(c)>contractPoints(s.contract))];}
export function legalCards(s){if(s.phase!=='playing')return [];const hand=s.hands[s.turn],follow=s.lead!==''&&hand.some(c=>effectiveSuit(c,s.trump)===s.lead),out=[];for(const card of hand){if(follow&&effectiveSuit(card,s.trump)!==s.lead)continue;if(!s.lead&&s.trump==='no-trump'&&joker(card)){for(const nominate of s.leadSuits)out.push({card,nominate});}else out.push({card,nominate:''});}return out;}
function remove(hand,card){const i=hand.indexOf(card);assert(i>=0,'card not held');hand.splice(i,1);}
function settle(s){const points=contractPoints(s.contract),team=s.bidder%2,success=s.contract==='nullo'?s.wins[s.bidder]===0:s.wins[team]+s.wins[team+2]>=Number(s.contract.split('-')[0]);const awarded=success?team:1-team;s.scores[awarded]+=points;s.completedHands++;s.lastSettlement={contract:s.contract,bidder:s.bidder,success,awarded,points,wins:[...s.wins]};s.winner=s.scores[awarded]>=1000?awarded:-1;s.phase=s.winner>=0?'match-complete':'hand-complete';s.turn=s.winner>=0?-1:s.dealer;}
function playing(s){s.phase='playing';s.turn=s.bidder;}
function verify(s){const cards=[...s.hands.flat(),...s.kitty,...s.discards,...s.trick.map(p=>p.card),...s.history.flatMap(t=>t.plays.map(p=>p.card))];validateDeck(cards);assert(s.scores.every(x=>Number.isSafeInteger(x)&&x>=0),'invalid score');assert(s.wins.reduce((a,b)=>a+b,0)===s.history.length,'invalid trick count');}
const keys={bid:['contract'],exchange:['card'],discard:['cards'],play:['card','nominate'],advance:[]};
function checkCommand(s,c){assert(c&&typeof c==='object'&&!Array.isArray(c)&&Object.hasOwn(keys,c.kind),'invalid command');assert(Object.keys(c).every(k=>['kind','version','seat',...keys[c.kind]].includes(k)),'unexpected command field');assert(Number.isSafeInteger(c.version)&&c.version===s.version&&s.version<Number.MAX_SAFE_INTEGER,'stale version');assert(s.phase!=='match-complete'&&seatOK(c.seat)&&c.seat===s.turn,'wrong seat or terminal');}
export function newMatchFromDeck(dealer,initial,provider){assert(typeof provider==='function','missing trusted deal provider');let state=fresh(dealer,initial,1,[0,0],0,0,null);verify(state);
 function apply(c){checkCommand(state,c);let s=structuredClone(state);const redeal=()=>{s=fresh(next(s.dealer),provider(s.dealNumber+1),s.dealNumber+1,s.scores,s.completedHands,s.version,s.lastSettlement);};
  switch(c.kind){
  case 'bid':assert(s.phase==='bidding'&&legalBids(s).includes(c.contract),'invalid bid');s.auction.push({seat:c.seat,contract:c.contract});if(c.contract!=='pass'){s.contract=c.contract;s.bidder=c.seat;}if(s.auction.length<4)s.turn=next(s.turn);else if(!s.contract)redeal();else{s.trump=trumpOf(s.contract);if(s.contract==='nullo'){s.inactive=partner(s.bidder);s.phase='nullo-exchange';s.turn=s.inactive;}else{s.hands[s.bidder].push(...s.kitty);s.kitty=[];s.phase='kitty-discard';s.turn=s.bidder;}}break;
  case 'exchange':assert(s.phase==='nullo-exchange'&&typeof c.card==='string','invalid exchange');remove(s.hands[c.seat],c.card);s.hands[s.bidder].push(c.card);s.phase='nullo-discard';s.turn=s.bidder;break;
  case 'discard':{const n=s.phase==='kitty-discard'?6:s.phase==='nullo-discard'?1:0;assert(n&&Array.isArray(c.cards)&&c.cards.length===n&&new Set(c.cards).size===n,'invalid discard');for(const card of c.cards){remove(s.hands[c.seat],card);s.discards.push(card);}playing(s);break;}
  case 'play':{assert(s.phase==='playing'&&typeof c.card==='string'&&(c.nominate===undefined||typeof c.nominate==='string'),'invalid play');const nominate=c.nominate??'';assert(legalCards(s).some(x=>x.card===c.card&&x.nominate===nominate),'illegal card or nomination');if(!s.lead){s.lead=nominate||effectiveSuit(c.card,s.trump);if(s.trump==='no-trump'&&c.seat===s.bidder&&!joker(c.card)&&!s.leadSuits.includes(s.lead))s.leadSuits.push(s.lead);}remove(s.hands[c.seat],c.card);s.trick.push({seat:c.seat,card:c.card,nominate});if(s.trick.length===(s.inactive<0?4:3)){const winner=trickWinner(s.trick,s.trump,s.lead);s.wins[winner]++;s.history.push({lead:s.lead,plays:s.trick,winner});s.trick=[];s.lead='';s.turn=winner;if(s.history.length===10||(s.contract==='nullo'&&winner===s.bidder))settle(s);}else{s.turn=next(s.turn);if(s.turn===s.inactive)s.turn=next(s.turn);}break;}
  case 'advance':assert(s.phase==='hand-complete','invalid advance');redeal();break;
  }
  s.version++;verify(s);state=s;return snapshot();}
 function snapshot(){return structuredClone(state);}
 // Seat view excludes other private hands, kitty before collection and discarded identities.
 function project(seat){assert(seatOK(seat),'invalid seat');const s=snapshot();const hand=s.hands[seat];s.handCounts=s.hands.map(h=>h.length);delete s.hands;delete s.kitty;delete s.discards;s.hand=hand;s.legalBids=seat===s.turn?legalBids(state):[];s.legalCards=seat===s.turn?legalCards(state):[];return s;}
 return Object.freeze({apply,snapshot,project});}
export const newFixtureMatch=(seed,dealer=0,initial=fixtureDeck(seed))=>newMatchFromDeck(dealer,initial,n=>fixtureDeck((seed+n-1)>>>0));
export const newMatch=()=>newMatchFromDeck(uniformIndex(secureWord,4),secureDeck(),()=>secureDeck());
