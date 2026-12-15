// GF-3 v1: authoritative, transport-independent state. Never expose the Pond or seed to clients.
export const VERSION=1;
export const SUITS=Object.freeze(['clubs','diamonds','hearts','spades']);
export const RANKS=Object.freeze(['ace','2','3','4','5','6','7','8','9','10','jack','queen','king']);
export const DECK=Object.freeze(SUITS.flatMap(s=>RANKS.map(r=>r+':'+s)));
export const FORMATS=Object.freeze([1,3,5]);
const need=(ok,msg)=>{if(!ok)throw Error(msg)};
const integer=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const rank=c=>c.split(':')[0];
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o)}return o};
const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
const seats=s=>s.hands.map((_,i)=>i);
const validSeed=seed=>integer(seed,0,0xffffffff);
export function shuffledDeck(seed){
 need(validSeed(seed),'Invalid seed');
 const deck=[...DECK];let rng=seed;
 for(let i=deck.length-1;i>0;i--){
  rng=(rng+0x6D2B79F5)>>>0;let t=rng;
  t=Math.imul(t^(t>>>15),t|1);t^=t+Math.imul(t^(t>>>7),t|61);
  const j=Math.floor(((t^(t>>>14))>>>0)/4294967296*(i+1));[deck[i],deck[j]]=[deck[j],deck[i]];
 }
 return deck;
}
export function standings(s){
 const entries=seats(s).map(seat=>({seat,books:s.books[seat].length,resigned:s.withdrawn[seat]}));
 entries.sort((a,b)=>Number(a.resigned)-Number(b.resigned)||b.books-a.books||a.seat-b.seat);
 return entries.map(e=>({...e,rank:1+entries.filter(x=>Number(x.resigned)<Number(e.resigned)||x.resigned===e.resigned&&x.books>e.books).length}));
}
export function assertInvariant(s){
 need(s&&s.version===VERSION&&integer(s.players,2,4)&&FORMATS.includes(s.bestOf)&&integer(s.revision,0,Number.MAX_SAFE_INTEGER),'Invalid state');
 need(Array.isArray(s.hands)&&s.hands.length===s.players&&Array.isArray(s.books)&&s.books.length===s.players&&Array.isArray(s.withdrawn)&&s.withdrawn.length===s.players&&s.withdrawn.every(x=>typeof x==='boolean')&&Array.isArray(s.pond),'Invalid locations');
 need(integer(s.dealer,0,s.players-1)&&integer(s.game,1,s.bestOf)&&Array.isArray(s.results)&&s.results.length===(s.phase==='active'?s.game-1:s.game),'Invalid game history');
 need(Array.isArray(s.wins)&&s.wins.length===s.players&&s.wins.every(x=>integer(x,0,s.bestOf)),'Invalid match wins');
 const bookRanks=s.books.flat();need(bookRanks.every(r=>RANKS.includes(r))&&new Set(bookRanks).size===bookRanks.length,'Invalid books');
 const cards=[...s.pond,...s.hands.flat(),...bookRanks.flatMap(r=>SUITS.map(suit=>r+':'+suit))];
 need(cards.length===52&&new Set(cards).size===52&&cards.every(c=>DECK.includes(c)),'Card conservation violation');
 for(const seat of seats(s)){
  need(Array.isArray(s.hands[seat])&&Array.isArray(s.books[seat]),'Invalid seat');
  need(!s.withdrawn[seat]||!s.hands[seat].length,'Withdrawn seat holds cards');
  need(RANKS.every(r=>s.hands[seat].filter(c=>rank(c)===r).length<4),'Uncollected book');
 }
 need(['active','between-games','complete'].includes(s.phase),'Invalid phase');
 if(s.phase==='active')need(integer(s.turn,0,s.players-1)&&!s.withdrawn[s.turn]&&s.hands[s.turn].length>0&&bookRanks.length<13&&s.outcome===null,'Invalid active turn');
 else need(s.turn===null&&s.outcome&&['books','forfeit'].includes(s.outcome.reason)&& (s.outcome.reason!=='books'||bookRanks.length===13),'Invalid terminal state');
 return true;
}
function collect(s,seat){
 for(const r of RANKS)if(s.hands[seat].filter(c=>rank(c)===r).length===4){
  s.hands[seat]=s.hands[seat].filter(c=>rank(c)!==r);s.books[seat].push(r);
 }
}
function replenish(s,seat){
 while(!s.hands[seat].length&&s.pond.length&&!s.withdrawn[seat]){s.hands[seat].push(s.pond.pop());collect(s,seat)}
}
function finish(s,reason){
 const table=standings(s),eligible=table.filter(x=>!x.resigned);
 const winners=eligible.filter(x=>x.rank===1).map(x=>x.seat);
 s.outcome={reason,standings:table,winners};
 s.results.push(structuredClone(s.outcome));
 if(winners.length===1)s.wins[winners[0]]++;
 const threshold=(s.bestOf+1)/2;
 const ended=reason==='forfeit'||s.game===s.bestOf||s.wins.some(n=>n>=threshold);
 s.phase=ended?'complete':'between-games';s.turn=null;
 if(ended){
  const active=seats(s).filter(i=>!s.withdrawn[i]),max=Math.max(...active.map(i=>s.wins[i]));
  const matchWinners=reason==='forfeit'?active:s.bestOf===1?winners:active.filter(i=>s.wins[i]===max);
  s.matchOutcome={winners:matchWinners,tied:matchWinners.length>1,wins:[...s.wins],reason};
 }
}
function selectTurn(s,start){
 if(seats(s).filter(i=>!s.withdrawn[i]).length===1){finish(s,'forfeit');return}
 if(s.books.flat().length===13){finish(s,'books');return}
 for(let offset=0;offset<s.players;offset++){
  const i=(start+offset)%s.players;if(s.withdrawn[i])continue;
  replenish(s,i);
  if(s.books.flat().length===13){finish(s,'books');return}
  if(s.hands[i].length){
   // An empty opponent may replenish before an ask; otherwise a lone hand
   // with an available Pond could leave the engine without a legal target.
   if(!seats(s).some(j=>j!==i&&!s.withdrawn[j]&&s.hands[j].length)){
    const other=seats(s).find(j=>j!==i&&!s.withdrawn[j]);replenish(s,other);
   }
   s.turn=i;return
  }
 }
 throw Error('No eligible turn despite incomplete books');
}
function startGame(s,seed){
 s.pond=shuffledDeck(seed);s.hands=seats(s).map(()=>[]);s.books=seats(s).map(()=>[]);s.phase='active';s.outcome=null;s.matchOutcome=null;
 const active=seats(s).filter(i=>!s.withdrawn[i]);const deal=active.length===2?7:5;
 for(let n=0;n<deal;n++)for(let i=1;i<=s.players;i++){const seat=(s.dealer+i)%s.players;if(!s.withdrawn[seat])s.hands[seat].push(s.pond.pop())}
 active.forEach(i=>collect(s,i));selectTurn(s,(s.dealer+1)%s.players);
}
export function createMatch({players,seed,bestOf=1,dealer=0}){
 need(integer(players,2,4)&&FORMATS.includes(bestOf)&&integer(dealer,0,players-1)&&validSeed(seed),'Invalid configuration');
 const s={version:VERSION,players,bestOf,dealer,revision:0,game:1,phase:'active',turn:null,hands:Array.from({length:players},()=>[]),books:[],pond:[],withdrawn:Array(players).fill(false),wins:Array(players).fill(0),results:[],outcome:null,matchOutcome:null};
 startGame(s,seed);assertInvariant(s);return freeze(s);
}
export function legalRequests(s,seat){
 if(s.phase!=='active'||s.turn!==seat)return [];
 return RANKS.filter(r=>s.hands[seat].some(c=>rank(c)===r)).flatMap(r=>seats(s).filter(i=>i!==seat&&!s.withdrawn[i]&&s.hands[i].length).map(target=>({target,rank:r})));
}
export function applyAction(state,seat,action){
 assertInvariant(state);need(integer(seat,0,state.players-1)&&action&&action.revision===state.revision,'Invalid seat or stale revision');
 const s=structuredClone(state);
 if(action.type==='ask'){
  need(exact(action,['type','revision','target','rank'])&&legalRequests(s,seat).some(a=>a.target===action.target&&a.rank===action.rank),'Illegal request');
  const cards=s.hands[action.target].filter(c=>rank(c)===action.rank);
  if(cards.length){
   s.hands[action.target]=s.hands[action.target].filter(c=>rank(c)!==action.rank);s.hands[seat].push(...cards);collect(s,seat);selectTurn(s,seat);
  }else{
   const card=s.pond.pop();if(card){s.hands[seat].push(card);collect(s,seat)}
   selectTurn(s,card&&rank(card)===action.rank?seat:(seat+1)%s.players);
  }
 }else if(action.type==='resign'||action.type==='forfeit'){
  need(exact(action,['type','revision'])&&s.phase==='active'&&!s.withdrawn[seat],'Illegal withdrawal');
  s.withdrawn[seat]=true;s.pond.unshift(...s.hands[seat]);s.hands[seat]=[];
  selectTurn(s,s.turn===seat?(seat+1)%s.players:s.turn);
 }else if(action.type==='next-game'){
  need(exact(action,['type','revision','seed'])&&s.phase==='between-games'&&!s.withdrawn[seat]&&validSeed(action.seed),'Illegal next game');
  s.game++;s.dealer=(s.dealer+1)%s.players;startGame(s,action.seed);
 }else if(action.type==='rematch'){
  need(exact(action,['type','revision','seed'])&&s.phase==='complete'&&validSeed(action.seed),'Illegal rematch');
  const next=structuredClone(createMatch({players:s.players,bestOf:s.bestOf,dealer:(s.dealer+1)%s.players,seed:action.seed}));
  next.revision=s.revision+1;return freeze(next);
 }else throw Error('Unknown action');
 s.revision++;assertInvariant(s);return freeze(s);
}
export function replay(config,journal){
 need(Array.isArray(journal)&&journal.length<=100000,'Invalid journal');
 return journal.reduce((s,e)=>{need(exact(e,['seat','action']),'Invalid journal entry');return applyAction(s,e.seat,e.action)},createMatch(config));
}
