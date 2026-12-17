// HR-3 v1: four-seat standard Hearts; trusted state, deterministic replay.
export const VERSION=1;
export const SUITS=Object.freeze(['clubs','diamonds','hearts','spades']);
export const RANKS=Object.freeze(['2','3','4','5','6','7','8','9','10','j','q','k','a']);
export const DECK=Object.freeze(SUITS.flatMap(s=>RANKS.map(r=>r+':'+s)));
export const PASS_DIRECTIONS=Object.freeze(['left','right','across','hold']);
const OFFSETS=[1,3,2,0], OPEN='2:clubs', QUEEN='q:spades';
const need=(ok,msg)=>{if(!ok)throw Error(msg)};
const int=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const seat=n=>int(n,0,3), seed=n=>int(n,0,0xffffffff);
const suit=c=>c.split(':')[1], rank=c=>RANKS.indexOf(c.split(':')[0]);
const points=c=>c===QUEEN?13:suit(c)==='hearts'?1:0;
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o)}return o};
const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
export function shuffledDeck(value){
 need(seed(value),'Invalid seed');const d=[...DECK];let rng=value;
 for(let i=d.length-1;i>0;i--){rng=(rng+0x6D2B79F5)>>>0;let t=rng;t=Math.imul(t^(t>>>15),t|1);t^=t+Math.imul(t^(t>>>7),t|61);const j=Math.floor(((t^(t>>>14))>>>0)/4294967296*(i+1));[d[i],d[j]]=[d[j],d[i]]}
 return d;
}
export function trickWinner(trick){
 need(Array.isArray(trick)&&trick.length===4&&new Set(trick.map(x=>x.seat)).size===4&&trick.every(x=>seat(x.seat)&&DECK.includes(x.card)),'Invalid trick');
 const lead=suit(trick[0].card);return trick.filter(x=>suit(x.card)===lead).reduce((a,b)=>rank(b.card)>rank(a.card)?b:a).seat;
}
export function scoreRound(raw){
 need(Array.isArray(raw)&&raw.length===4&&raw.every(n=>int(n,0,26))&&raw.reduce((a,b)=>a+b,0)===26,'Invalid round points');
 const moon=raw.indexOf(26);return moon<0?[...raw]:raw.map((_,i)=>i===moon?0:26);
}
function deal(s,value){
 const d=shuffledDeck(value);s.hands=Array.from({length:4},()=>[]);
 d.forEach((c,i)=>s.hands[(s.dealer+1+i)%4].push(c));
 s.passes=[null,null,null,null];s.trick=[];s.completed=[];s.broken=false;
 s.direction=PASS_DIRECTIONS[(s.round-1)%4];s.phase=s.direction==='hold'?'play':'pass';
 s.turn=s.phase==='play'?s.hands.findIndex(h=>h.includes(OPEN)):null;
}
export function createMatch({seed:value,target=100,dealer=0,players=4}={}){
 need(seed(value)&&int(target,1,1000)&&seat(dealer)&&players===4,'Invalid configuration');
 const s={version:VERSION,players,target,dealer,round:1,revision:0,scores:[0,0,0,0],history:[],winners:[],phase:null,turn:null};
 deal(s,value);assertInvariant(s);return freeze(s);
}
export function assertInvariant(s){
 need(s&&s.version===VERSION&&s.players===4&&int(s.target,1,1000)&&seat(s.dealer)&&int(s.round,1,Number.MAX_SAFE_INTEGER)&&int(s.revision,0,Number.MAX_SAFE_INTEGER),'Invalid state');
 need(['pass','play','between-rounds','complete'].includes(s.phase)&&s.direction===PASS_DIRECTIONS[(s.round-1)%4]&&typeof s.broken==='boolean','Invalid phase');
 need(Array.isArray(s.hands)&&s.hands.length===4&&s.hands.every(Array.isArray)&&Array.isArray(s.trick)&&s.trick.length<4&&Array.isArray(s.completed)&&s.completed.length<=13,'Invalid locations');
 need(Array.isArray(s.passes)&&s.passes.length===4&&s.passes.every((p,i)=>p===null||Array.isArray(p)&&p.length===3&&new Set(p).size===3&&p.every(c=>DECK.includes(c))&&(s.phase!=='pass'||p.every(c=>s.hands[i].includes(c)))),'Invalid passes');
 const all=[...s.hands.flat(),...s.trick.map(x=>x.card),...s.completed.flatMap(t=>t.cards.map(x=>x.card))];
 need(all.length===52&&new Set(all).size===52&&all.every(c=>DECK.includes(c)),'Card conservation');
 let leader=null;for(const t of s.completed){need(t.cards.length===4&&t.winner===trickWinner(t.cards),'Invalid completed trick');need(t.cards.every((x,i)=>x.seat===(t.cards[0].seat+i)%4)&&(leader===null?t.cards[0].card===OPEN:t.cards[0].seat===leader),'Invalid trick order');leader=t.winner}
 need(s.trick.every((x,i)=>seat(x.seat)&&x.seat===(s.trick[0].seat+i)%4)&&(!s.trick.length||(leader===null?s.trick[0].card===OPEN:s.trick[0].seat===leader)),'Invalid current trick');
 for(let i=0;i<4;i++)need(s.hands[i].length===13-s.completed.length-Number(s.trick.some(x=>x.seat===i)),'Invalid hand size');
 need(s.broken===[...s.trick,...s.completed.flatMap(t=>t.cards)].some(x=>suit(x.card)==='hearts'),'Invalid broken hearts');
 const ended=['between-rounds','complete'].includes(s.phase);
 need(Array.isArray(s.history)&&s.history.length===s.round-Number(!ended)&&Array.isArray(s.scores)&&s.scores.length===4,'Invalid history');
 const totals=[0,0,0,0];for(const h of s.history){const scored=scoreRound(h.raw);need(Array.isArray(h.points)&&scored.every((n,i)=>n===h.points[i]),'Invalid score history');scored.forEach((n,i)=>totals[i]+=n)}
 need(totals.every((n,i)=>n===s.scores[i]),'Invalid cumulative score');
 need(Array.isArray(s.winners),'Invalid winners');
 if(s.phase==='pass')need(s.direction!=='hold'&&s.turn===null&&s.completed.length===0&&!s.trick.length&&s.passes.some(p=>p===null),'Invalid pass phase');
 if(s.phase==='play'){need(seat(s.turn)&&s.hands[s.turn].length>0&&s.completed.length<13,'Invalid turn');need(s.turn===(s.trick.length?(s.trick.at(-1).seat+1)%4:leader??s.hands.findIndex(h=>h.includes(OPEN))),'Invalid turn order')}
 if(ended)need(s.completed.length===13&&s.turn===null&&s.history.at(-1).raw.every((n,i)=>n===roundPoints(s)[i]),'Invalid terminal round');
 need((s.phase==='complete')===s.scores.some(n=>n>=s.target),'Invalid target state');
 const winners=s.phase==='complete'?s.scores.flatMap((n,i)=>n===Math.min(...s.scores)?[i]:[]):[];
 need(JSON.stringify(winners)===JSON.stringify(s.winners),'Invalid winners');return true;
}
export function legalCards(s,i){
 if(s.phase!=='play'||s.turn!==i)return [];
 const hand=s.hands[i], first=s.completed.length===0;
 if(first&&!s.trick.length)return hand.includes(OPEN)?[OPEN]:[];
 if(s.trick.length){const following=hand.filter(c=>suit(c)===suit(s.trick[0].card));if(following.length)return following;if(first){const safe=hand.filter(c=>points(c)===0);if(safe.length)return safe}return [...hand]}
 if(!s.broken){const non=hand.filter(c=>suit(c)!=='hearts');if(non.length)return non}
 return [...hand];
}
function roundPoints(s){const raw=[0,0,0,0];for(const t of s.completed)raw[t.winner]+=t.cards.reduce((n,x)=>n+points(x.card),0);return raw}
export function applyAction(state,i,a){
 assertInvariant(state);need(seat(i)&&a&&a.revision===state.revision,'Invalid seat or stale revision');const s=structuredClone(state);
 if(a.type==='pass'){
  need(exact(a,['type','revision','cards'])&&s.phase==='pass'&&s.passes[i]===null&&Array.isArray(a.cards)&&a.cards.length===3&&new Set(a.cards).size===3&&a.cards.every(c=>s.hands[i].includes(c)),'Illegal pass');
  s.passes[i]=[...a.cards];
  if(s.passes.every(Boolean)){const offset=OFFSETS[(s.round-1)%4];s.hands=s.hands.map((h,j)=>h.filter(c=>!s.passes[j].includes(c)));s.passes.forEach((p,j)=>s.hands[(j+offset)%4].push(...p));s.phase='play';s.turn=s.hands.findIndex(h=>h.includes(OPEN))}
 }else if(a.type==='play'){
  need(exact(a,['type','revision','card'])&&legalCards(s,i).includes(a.card),'Illegal play');
  s.hands[i].splice(s.hands[i].indexOf(a.card),1);s.trick.push({seat:i,card:a.card});if(suit(a.card)==='hearts')s.broken=true;
  if(s.trick.length===4){const winner=trickWinner(s.trick);s.completed.push({winner,cards:s.trick});s.trick=[];s.turn=winner;
   if(s.completed.length===13){const raw=roundPoints(s),p=scoreRound(raw);s.history.push({raw,points:p});s.scores=s.scores.map((n,j)=>n+p[j]);s.turn=null;s.phase=s.scores.some(n=>n>=s.target)?'complete':'between-rounds';if(s.phase==='complete')s.winners=s.scores.flatMap((n,j)=>n===Math.min(...s.scores)?[j]:[])}
  }else s.turn=(i+1)%4;
 }else if(a.type==='next-round'){
  need(exact(a,['type','revision','seed'])&&s.phase==='between-rounds'&&seed(a.seed),'Illegal next round');s.round++;s.dealer=(s.dealer+1)%4;deal(s,a.seed);
 }else throw Error('Unknown action');
 s.revision++;assertInvariant(s);return freeze(s);
}
export function replay(config,journal){need(Array.isArray(journal)&&journal.length<=100000,'Invalid journal');return journal.reduce((s,e)=>{need(exact(e,['seat','action']),'Invalid journal entry');return applyAction(s,e.seat,e.action)},createMatch(config))}
export function projectForSeat(s,i){assertInvariant(s);need(seat(i),'Invalid seat');return freeze({version:s.version,players:4,target:s.target,round:s.round,revision:s.revision,dealer:s.dealer,phase:s.phase,turn:s.turn,direction:s.direction,broken:s.broken,scores:[...s.scores],winners:[...s.winners],hand:[...s.hands[i]],cardCounts:s.hands.map(h=>h.length),passSubmitted:s.passes.map(Boolean),trick:structuredClone(s.trick),completed:structuredClone(s.completed),history:structuredClone(s.history),legalCards:legalCards(s,i)})}
