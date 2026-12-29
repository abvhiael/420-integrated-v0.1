// Decisions use only the active seat's hand, legal actions and public observations.
// Neither a private authority nor its stock order is accepted by this module.
import {deckFor} from './engine.mjs';
export const LEVELS=Object.freeze(['easy','medium','hard']);
export const PACING=Object.freeze([250,500,1000,1500]);
const ranks=['a','2','3','4','5','6','7','8','9','10','j','q','k'];
const suits=['clubs','diamonds','hearts','spades'];
const points=id=>id.startsWith('joker-')?25:Math.min(10,ranks.indexOf(id.split('-')[1])+1);
const joker=id=>id.startsWith('joker-');
const rank=id=>ranks.indexOf(id.split('-')[1]);
const suit=id=>id.split('-')[0];
const isRelated=(a,b)=>!joker(a)&&!joker(b)&&(rank(a)===rank(b)&&suit(a)!==suit(b)||suit(a)===suit(b)&&Math.abs(rank(a)-rank(b))<=2&&a!==b);
const stable=x=>JSON.stringify(x===null||typeof x!=='object'?x:Array.isArray(x)?x.map(v=>JSON.parse(stable(v))):Object.fromEntries(Object.keys(x).sort().map(k=>[k,JSON.parse(stable(x[k]))])));
export const legalChoice=(actions,action)=>action==null?null:actions.find(a=>stable(a)===stable(action))??null;
// A protected discard cannot be discarded this turn. Do not strand the
// computer with that single card after an otherwise legal meld or layoff.
export function viableActions(o){return o.legalActions.filter(a=>{if(!o.drawnDiscard||!a.cards)return true;const remaining=removed(o.hand,a);return !(remaining.length===1&&remaining[0]===o.drawnDiscard)})}
const rng=seed=>{let x=seed>>>0;return ()=>{x=(Math.imul(x,1664525)+1013904223)>>>0;return x/4294967296}};
const maxBy=(items,score)=>{let best=null,value=-Infinity;for(const a of items){const n=score(a);if(n>value){best=a;value=n}}return best};
const removed=(h,a)=>{const ids=new Set(a.cards?.map(c=>c.id)??[a.cardId]);return h.filter(x=>!ids.has(x))};
const sortedIds=a=>[...a].sort();
const patterns=[];
for(const r of ranks){const a=suits.map(s=>s+'-'+r);for(let i=0;i<4;i++)patterns.push(a.filter((_,j)=>i!==j));patterns.push(a)}
for(const s of suits)for(let a=0;a<13;a++)for(let b=a+3;b<=13;b++)patterns.push(ranks.slice(a,b).map(r=>s+'-'+r));
// Strict data boundary: copy only fields needed for a decision. In particular,
// no stock, other hands, ledger, seed, private events or authority references.
export function observation(view,history=[]){
 if(!view||view.status!=='active'||view.turn!==view.seat||!['draw','play'].includes(view.phase)||!Array.isArray(view.hand)||!Array.isArray(view.legalActions))throw Error('AI_REQUIRES_ACTIVE_SEAT');
 return {variant:view.variant,seat:view.seat,turn:view.turn,status:'active',phase:view.phase,revision:view.revision,drawnDiscard:view.drawnDiscard??null,hand:[...view.hand],handCounts:[...view.handCounts],stockCount:view.stockCount,discardTop:view.discardTop,discardCount:view.discardCount,recycles:view.recycles,turnsCompleted:view.turnsCompleted,melds:view.melds.map(m=>({id:m.id,owner:m.owner,kind:m.kind,cards:m.cards.map(c=>({id:c.id,as:c.as}))})),legalActions:view.legalActions.map(a=>a.type==='DISCARD'?{type:a.type,cardId:a.cardId}:a.type==='MELD'?{type:a.type,kind:a.kind,cards:a.cards.map(c=>({id:c.id,as:c.as}))}:a.type==='LAY_OFF'?{type:a.type,meldId:a.meldId,cards:a.cards.map(c=>({id:c.id,as:c.as}))}:{type:a.type}),history:history.slice(-640).filter(e=>['reveal','discard','take','meld','recycle'].includes(e.kind)).map(e=>({kind:e.kind,seat:e.seat,cards:[...(e.cards??[])]}))}
}
function knowledge(o,level){
 const dead=new Set(o.melds.flatMap(m=>m.cards.map(c=>c.id))),pile=new Set(o.discardTop?[o.discardTop]:[]),wanted=new Map(),discarded=new Map();
 const history=level==='easy'?[]:level==='medium'?o.history.slice(-12):o.history;
 for(const e of history){if(e.kind==='recycle'){pile.clear();continue}if(e.kind==='reveal'){pile.add(e.cards[0]);continue}if(e.kind==='discard'){pile.add(e.cards[0]);if(e.seat!==o.seat){if(!discarded.has(e.seat))discarded.set(e.seat,new Set());discarded.get(e.seat).add(e.cards[0]);wanted.get(e.seat)?.delete(e.cards[0])}}if(e.kind==='take'){pile.delete(e.cards[0]);if(e.seat!==o.seat){if(!wanted.has(e.seat))wanted.set(e.seat,new Set());wanted.get(e.seat).add(e.cards[0]);discarded.get(e.seat)?.delete(e.cards[0])}}if(e.kind==='meld')for(const id of e.cards){dead.add(id);wanted.get(e.seat)?.delete(id)}}
 if(o.discardTop)pile.add(o.discardTop);
 const knownOpponent=new Set([...wanted.values()].flatMap(s=>[...s]));
 const unseen=deckFor(o.variant).filter(id=>!o.hand.includes(id)&&!dead.has(id)&&!pile.has(id)&&!knownOpponent.has(id));
 return {dead,pile,wanted,discarded,unseen}
}
function potential(hand,k,advanced){
 let cost=0;const present=new Set(hand),j=hand.filter(joker).length,covered=new Map();
 for(const p of patterns){if(!advanced&&p.length!==3)continue;const have=p.filter(id=>present.has(id));if(have.length<2)continue;const missing=p.filter(id=>!present.has(id));const absent=missing.filter(id=>!k.dead.has(id)&&!k.pile.has(id));let quality=0;if(!missing.length)quality=1;if(missing.length===1&&j)quality=Math.max(quality,.93);if(missing.length===1&&absent.length)quality=Math.max(quality,advanced?.63:.42);if(advanced&&missing.length===2&&absent.length===2)quality=Math.max(quality,.21);for(const id of have)covered.set(id,Math.max(covered.get(id)??0,quality))}
 for(const id of hand)cost+=joker(id)?(advanced?2:5):points(id)*(1-(covered.get(id)??0)*.83)+.3;
 return cost
}
function risk(id,o,k,advanced){
 if(joker(id))return 12;
 let r=0;
 for(let s=0;s<o.handCounts.length;s++){if(s===o.seat)continue;const n=o.handCounts[s],known=k.wanted.get(s)??new Set(),passed=k.discarded.get(s)??new Set();let matches=0;for(const x of known)if(isRelated(id,x))matches+=1;
 const compatible=k.unseen.filter(x=>isRelated(id,x)).length;
 const population=Math.max(1,k.unseen.length),p=Math.min(1,n/population);
 let chance=advanced?Math.min(1,compatible*(compatible-1)*p*p/2+matches*compatible*p+Math.max(0,matches-1)*.8):Math.min(1,compatible*p*.3+matches*.4);
 if([...passed].some(x=>isRelated(x,id)))chance*=.72;
 r+=chance*(n<=3?9:4);
 }
 // A public meld is another immediate opportunity for an opponent.
 for(const m of o.melds){const ids=m.cards.map(c=>c.as??c.id);if(m.kind==='set'&&rank(id)===rank(ids[0])&&!ids.includes(id))r+=2;else if(m.kind==='run'&&suit(id)===suit(ids[0])&&(rank(id)===rank(ids[0])-1||rank(id)===rank(ids.at(-1))+1))r+=2}
 return r
}
function sample(pool,n,random){const a=[...pool];for(let i=0;i<Math.min(n,a.length);i++){const j=i+Math.floor(random()*(a.length-i));[a[i],a[j]]=[a[j],a[i]]}return a.slice(0,n)}
// Fixed work limits, independent of CPU speed. No sampling of the actual deck.
function bestAfterDraw(h,id,k,advanced,forbid){const a=[...h,id];let best=Infinity;for(const x of a){if(x===forbid)continue;const v=potential(a.filter(y=>y!==x),k,advanced);if(v<best)best=v}return best}
function lookahead(h,k,draws){if(!draws.length||h.length===0)return potential(h,k,true);let sum=0;for(const id of draws)sum+=bestAfterDraw(h,id,k,true,null);return sum/draws.length}
export function fallback(o){const a=viableActions(o);if(!a.length)return null;if(o.phase==='draw')return a.find(x=>x.type==='DRAW_STOCK')??a[0];const wins=a.filter(x=>x.cards?.length===o.hand.length);if(wins.length)return wins[0];const melds=a.filter(x=>x.cards?.length);if(melds.length)return maxBy(melds,x=>x.cards.length*100+x.cards.reduce((s,c)=>s+points(c.id),0));return maxBy(a,x=>points(x.cardId))}
export function decide(o,level='medium',seed=0){
 if(!LEVELS.includes(level))throw Error('INVALID_DIFFICULTY');
 const a=viableActions(o);if(!a.length)return null;const random=rng(seed),k=knowledge(o,level),advanced=level!=='easy';
 if(o.phase==='draw'){
 const stock=a.find(x=>x.type==='DRAW_STOCK'),discard=a.find(x=>x.type==='DRAW_DISCARD');if(!stock||!discard)return stock??discard;
 const top=o.discardTop;if(!top)return stock;
 if(level==='easy')return joker(top)||o.hand.filter(x=>isRelated(x,top)).length>=2||random()<.10?discard:stock;
 const draws=sample(k.unseen,level==='hard'?8:3,random),base=potential(o.hand,k,true);
 const score=bestAfterDraw(o.hand,top,k,true,top);
 const expected=draws.length?draws.reduce((s,id)=>s+bestAfterDraw(o.hand,id,k,true,null),0)/draws.length:base;
 return score<=expected+(joker(top)?2:level==='hard'?-.15:.4)?discard:stock;
 }
 const winning=a.filter(x=>x.cards?.length===o.hand.length||x.type==='DISCARD'&&o.hand.length===1);if(winning.length)return winning[0];
 const melds=a.filter(x=>x.cards?.length),discards=a.filter(x=>x.type==='DISCARD');
 if(level==='easy'){if(melds.length&&random()<.88)return maxBy(melds,x=>x.cards.length*10+x.cards.reduce((s,c)=>s+points(c.id),0)/20);return maxBy(discards.length?discards:melds,x=>x.cardId?points(x.cardId)-o.hand.filter(y=>isRelated(x.cardId,y)).length*2+random()*3:x.cards.length)}
 const alreadyPlayed=o.history.some(e=>e.kind==='meld'&&e.seat===o.seat);const now=potential(o.hand,k,true),opponentNear=o.handCounts.some((n,s)=>s!==o.seat&&n<=3);
 const score=a=>{
 const h=removed(o.hand,a);const improvement=now-potential(h,k,true);
 if(a.type==='DISCARD')return improvement-risk(a.cardId,o,k,level==='hard')*.75-(joker(a.cardId)?9:0);
 const usedJoker=a.cards.some(c=>joker(c.id));const deadwood=a.cards.reduce((s,c)=>s+points(c.id),0);
 const flex=usedJoker&&h.length>2?(level==='hard'?3.2:1.6):0;
 // Prefer holding a complete combination only when it is likely to enable
 // a larger combination or a near-term going-out; urgent hands shed risk.
 const retention=h.length>2&&!opponentNear&&o.stockCount>4?(level==='hard'?1.9:1.1):0;
 const rummyReserve=!alreadyPlayed&&!opponentNear&&h.length>=2&&h.length<=4&&potential(h,k,true)<7?(level==='hard'?7:3):0;
 let assignment=0;if(usedJoker){for(const c of a.cards.filter(c=>c.as!==null)){if(h.includes(c.as))assignment-=4;const represented=a.cards.map(x=>x.as??x.id);if(a.kind==='run'){const rr=represented.map(rank).sort((x,y)=>x-y),s=suit(c.as),ends=[rr[0]-1,rr.at(-1)+1].filter(r=>r>=0&&r<13).map(r=>s+'-'+ranks[r]);for(const id of ends)assignment+=h.includes(id)?2:level==='hard'&&k.unseen.includes(id)?.35:0}else if(a.kind==='set'){for(const s of suits){const id=s+'-'+c.as.split('-')[1];if(!represented.includes(id)&&h.includes(id))assignment+=2}}}}
 return improvement+deadwood*.25+a.cards.length*.9-flex-retention-rummyReserve+assignment;
 };
 if(level==='medium')return maxBy(a,score);
 // Hard: shortlist by heuristic, then evaluate bounded hypothetical unseen
 // draws. A single sample set is shared by candidates for fair comparisons.
 const ranked=a.map((x,i)=>({x,i,s:score(x)})).sort((a,b)=>b.s-a.s||a.i-b.i).slice(0,6);
 const draws=sample(k.unseen,4,random);
 return maxBy(ranked,r=>{const h=removed(o.hand,r.x);return r.s+(.45*(potential(h,k,true)-lookahead(h,k,draws)))})?.x??fallback(o)
}
