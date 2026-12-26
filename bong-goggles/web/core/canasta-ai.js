// CA-04 strategy layer. No import of the authority engine or local storage.
import {CANASTA_RULES as R,canastaDeck,canastaOpeningMinimum} from './canasta-rules.js';
const C=new Map(canastaDeck().map(c=>[c.id,c])), ranks=R.meld.naturalRanks;
const rank=id=>C.get(id)?.rank;
const wild=id=>R.meld.wildRanks.includes(rank(id));
const black=id=>rank(id)==='3'&&['clubs','spades'].includes(C.get(id)?.suit);
const value=id=>R.points[rank(id)]??0;
const sum=a=>a.reduce((n,c)=>n+value(c),0);
const count=(a,r)=>a.filter(c=>rank(c)===r).length;
const seats=p=>Array.from({length:p.players},(_,i)=>i);
const side=(p,i)=>p.players===4?i%2:p.players===3&&p.solo>=0&&i!==p.solo?seats(p).find(j=>j!==p.solo):i;
export const DIFFICULTIES=Object.freeze(['Easy','Medium','Hard']);
export const AI_BUDGETS=Object.freeze({Easy:32,Medium:72,Hard:128});
export const normalDifficulty=x=>DIFFICULTIES.includes(x)?x:'Medium';
const clamp=(x,l,h)=>Math.min(h,Math.max(l,x));
const key=c=>JSON.stringify(c);
const sortIds=a=>[...a].sort((x,y)=>value(x)-value(y)||x.localeCompare(y));
const command=(p,type,extra={})=>({type,seat:p.seat,version:p.version,...extra});
const ownMelds=p=>p.melds[side(p,p.seat)];
const enemies=p=>seats(p).filter(i=>side(p,i)!==side(p,p.seat));
const partners=p=>seats(p).filter(i=>i!==p.seat&&side(p,i)===side(p,p.seat));
const memo=new WeakMap();
function facts(p){let f=memo.get(p);if(f)return f;const seen=new Set([...p.handCards,...p.melds.flatMap(g=>g.flatMap(m=>m.cards)),...p.reds.flat(),...(p.discardTop?[p.discardTop]:[])]),remaining={};for(const id of C.keys())if(!seen.has(id))remaining[rank(id)]=(remaining[rank(id)]??0)+1;f={unknown:108-seen.size,remaining,prob:new Map(),risk:new Map()};memo.set(p,f);return f}
function stockProbability(p,r,draws){const f=facts(p),k0=r+':'+draws;if(f.prob.has(k0))return f.prob.get(k0);const unknown=f.unknown,available=f.remaining[r]??0;if(!unknown||!available||!p.stockCount)return 0;let none=1;for(let k=0;k<Math.min(draws,p.stockCount,unknown);k++)none*=Math.max(0,unknown-available-k)/Math.max(1,unknown-k);const probability=1-none;f.prob.set(k0,probability);return probability}
function completionProbability(p,r,draws,need){if(need<=0)return 1;const f=facts(p),available=f.remaining[r]??0,N=f.unknown,n=Math.min(draws,p.stockCount,N);if(need>available||need>n||!N)return 0;const k='complete:'+r+':'+n+':'+need;if(f.prob.has(k))return f.prob.get(k);let d=[1];for(let i=0;i<n;i++){const next=Array(Math.min(i+1,available)+1).fill(0);for(let j=0;j<d.length;j++){const hit=clamp((available-j)/(N-i),0,1);if(j<next.length)next[j]+=d[j]*(1-hit);if(j+1<next.length)next[j+1]+=d[j]*hit}d=next}const p0=d.slice(need).reduce((a,b)=>a+b,0);f.prob.set(k,p0);return p0}
function opponentRisk(p,r,level){if(!r||r==='3')return 0;const f=facts(p),cacheKey=level+':'+r;if(f.risk.has(cacheKey))return f.risk.get(cacheKey);const foe=enemies(p),next=(p.seat+1)%p.players;let risk=0;
 for(const i of foe){const g=p.melds[side(p,i)],m=g.find(x=>x.rank===r);if(m)risk+=i===next?26:12;if(level==='Easy')continue;const past=p.discardHistory.filter(x=>x.seat===i&&rank(x.card)===r).length;const take=p.discardHistory.filter(x=>x.kind==='capture'&&x.seat===i&&rank(x.card)===r).length;risk+=take*5-past*2;if(level==='Hard'){const remaining=f.remaining[r]??0,unknown=Math.max(1,f.unknown),h=p.handCounts[i];const expected=remaining*h/unknown;const pair=Math.min(1,expected*expected/2);risk+=(i===next?34:14)*pair;if(p.handCounts[i]<=4)risk+=6;if(m&&m.cards.length===6)risk+=22}}
 risk=Math.max(0,risk);f.risk.set(cacheKey,risk);return risk}
function urgency(p){const foe=enemies(p),near=Math.min(...foe.map(i=>p.handCounts[i])),lead=p.scores[p.seat]-Math.max(...foe.map(i=>p.scores[i]));return {near,lead,pressure:(p.stockCount<12?1.5:p.stockCount<24?.8:0)+(near<=4?1.5:near<=7?.6:0),target:R.profiles[p.players].target}}
function meldMetrics(p,bs,top=''){const g=ownMelds(p),t=new Map(g.map(m=>[m.rank,[...m.cards]])),used=bs.flatMap(b=>b.cards),before=g.filter(m=>m.cards.length>=7&&m.rank!=='3').length;for(const b of bs)t.set(b.rank,[...(t.get(b.rank)??[]),...b.cards]);if(top)t.set(rank(top),[...(t.get(rank(top))??[]),top]);const completed=[...t.values()].filter(a=>a.length>=7).length;let bonus=0,progress=0,spoiled=0;for(const [r,a] of t){const old=g.find(m=>m.rank===r)?.cards??[];if(r==='3')continue;if(a.length>=7&&old.length<7)bonus+=a.some(wild)?300:500;else if(old.length>=7&&!old.some(wild)&&a.some(wild))spoiled+=200;progress+=Math.max(0,Math.min(7,a.length)-Math.min(7,old.length));}
 return {used,points:sum(used)+(top?value(top):0),wilds:used.filter(wild).length,completed,before,bonus,progress,spoiled,remaining:p.handCards.length-used.length}}
function scoreMeld(p,bs,level,top=''){const m=meldMetrics(p,bs,top),u=urgency(p),g=ownMelds(p),unopened=!g.length;let score=m.points*.66+m.bonus*.29+m.progress*4-m.spoiled*.65-m.wilds*(level==='Easy'?5:level==='Medium'?16:27);
 if(unopened)score+=p.reds[p.seat].length*12+(level==='Easy'?12:level==='Medium'?22:28);
 if(level!=='Easy'){score+=u.pressure*(m.used.length*4+m.points*.25);for(const b of bs){const existing=g.find(x=>x.rank===b.rank),cards=[...(existing?.cards??[]),...b.cards];if(top&&rank(top)===b.rank)cards.push(top);const natural=cards.filter(c=>!wild(c)).length,need=Math.max(0,7-cards.length),left=count(p.handCards,b.rank)-count(b.cards,b.rank);if(need&&need<=left+2)score+=8+left*3;if(level==='Hard'){score+=need===0?0:completionProbability(p,b.rank,Math.min(8,p.stockCount),Math.max(1,need-left))*Math.max(0,24-need*2);if(cards.some(wild)&&natural<7&&need>1)score-=10;if(existing&&partners(p).length)score+=5}}}
 if(m.remaining<3&&m.completed<R.profiles[p.players].canastasToGoOut)score-=70;if(m.remaining===0&&!top)score-=200;
 return score}
function batchChoices(p,level,top=''){const g=ownMelds(p),h=p.handCards,w=sortIds(h.filter(wild)),unopened=!g.length,need=unopened?canastaOpeningMinimum(p.scores[p.seat]):0,tr=rank(top),groups=[];
 for(const r of ranks){const n=sortIds(h.filter(c=>rank(c)===r)),existing=g.find(m=>m.rank===r),old=existing?.cards??[],topCount=tr===r?1:0,cap=3-old.filter(wild).length,opts=[];if(topCount&&p.frozen&&n.length<2)return [];
 for(let a=0;a<=n.length;a++)for(let z=0;z<=Math.min(cap,w.length);z++){const size=a+z;if(!size&&!topCount)continue;if(!existing&&(a+topCount<2||size+topCount<3))continue;if(topCount&&(p.frozen?a<2:!existing&&a<2&&!(a>=1&&z>=1)))continue;if(!size&&topCount&&!existing)continue;if(!size&&!topCount)continue;const bs=size?[{rank:r,cards:[...n.slice(0,a),...w.slice(0,z)]}]:[];opts.push({r,n:a,z,bs,score:scoreMeld(p,bs,level,topCount?top:'')})}
 opts.sort((a,b)=>b.score-a.score||a.z-b.z||b.n-a.n);if(opts.length)groups.push({r,n,opts:opts.slice(0,level==='Easy'?2:level==='Medium'?4:6),required:!!topCount})}
 // Bounded beam over ranks. No hidden-state access, no unbounded search.
 const width=level==='Easy'?2:level==='Medium'?5:9;let beam=[{bs:[],used:0,score:0}];for(const group of groups){const next=[];for(const state of beam){if(!group.required)next.push(state);for(const o of group.opts){if(state.used+o.z>w.length)continue;const cards=[...group.n.slice(0,o.n),...w.slice(state.used,state.used+o.z)],bs=cards.length?[...state.bs,{rank:group.r,cards}]:state.bs;const points=sum(bs.flatMap(b=>b.cards))+(top?value(top):0);next.push({bs,used:state.used+o.z,score:state.score+o.score,points})}}next.sort((a,b)=>b.score-a.score||a.used-b.used||key(a.bs).localeCompare(key(b.bs)));beam=next.slice(0,width)}
 const plans=[];for(const b of beam){const m=meldMetrics(p,b.bs,top);if(m.points<need||!top&&!b.bs.length||!top&&m.remaining===0)continue;plans.push(b.bs)}return plans}
function discardScore(p,c,level){const r=rank(c),h=p.handCards,g=ownMelds(p),n=count(h,r),u=urgency(p);let score=value(c)*(.65+u.pressure*.24);
 if(wild(c)){score-=level==='Easy'?26:level==='Medium'?55:85;if(p.stockCount<12||u.near<=2)score+=22;if(level==='Hard'&&p.discardCount>=5)score+=18+opponentRisk(p,rank(p.discardTop),level)*.6;return score}
 if(black(c))return score+24+(level==='Hard'?p.discardCount*1.4:5);
 const m=g.find(x=>x.rank===r);score-=n>1?(n-1)*(level==='Easy'?5:level==='Medium'?11:17):0;if(m)score-=m.cards.length>=7?15:24;if(level!=='Easy')score-=opponentRisk(p,r,level);if(level==='Hard'){score-=stockProbability(p,r,4)*(n===1?7:19);if(partners(p).length&&m)score-=8;if(p.players===3&&p.solo===-1&&p.discardCount>=6)score-=opponentRisk(p,r,level)*.25}
 return score}
function scoreCapture(p,c,level){const m=meldMetrics(p,c.melds??[],p.discardTop),u=urgency(p),size=p.discardCount;let score=20+size*(level==='Easy'?3:level==='Medium'?6:7)+scoreMeld(p,c.melds??[],level,p.discardTop)*.45;
 if(m.remaining+size-1<=1&&m.completed<R.profiles[p.players].canastasToGoOut)score-=10000;if(level!=='Easy')score-=Math.max(0,m.remaining+size-1-18)*(2+u.pressure*2);if(level==='Hard'){score-=Math.max(0,size-4)*u.pressure*2;score+=stockProbability(p,rank(p.discardTop),3)*5;if(p.players===3&&p.solo===-1){const others=enemies(p);score+=u.lead>=500?12:-16;score-=others.some(i=>p.handCounts[i]<=4)?12:0;score+=m.completed?18:0}}
 return score}
function scoreExit(p,c,level){const m=meldMetrics(p,c.melds??[]),u=urgency(p),g=ownMelds(p),team=partners(p),meldValue=sum(g.flatMap(x=>x.cards))+m.points,bonus=g.filter(x=>x.cards.length>=7&&x.rank!=='3').reduce((n,x)=>n+(x.cards.some(wild)?300:500),0)+m.bonus,penalty=team.reduce((n,i)=>n+p.handCounts[i]*12,0),estimated=meldValue+bonus+100+(c.concealed?100:0)+p.reds[p.seat].length*100-penalty;
 let score=level==='Easy'?1000:level==='Medium'?450:360;score+=estimated*.07+u.pressure*18+(p.scores[p.seat]+estimated>=u.target?300:0);if(level==='Hard'){score-=Math.max(0,penalty-180)*.28;if(p.players===3&&p.solo===-1)score+=u.lead>0?20:-20;score+=u.lead<0?Math.min(70,-u.lead/30):0}return score}
function scoreResponse(p,accept,level){if(level==='Easy')return accept?30:0;const u=urgency(p),penalty=sum(p.handCards),g=ownMelds(p),bonus=g.filter(x=>x.cards.length>=7&&x.rank!=='3').reduce((n,x)=>n+(x.cards.some(wild)?300:500),0);const benefit=sum(g.flatMap(m=>m.cards))+bonus+100-penalty;return accept?50+u.pressure*20-penalty*(level==='Hard'?.45:.3)+(p.scores[p.seat]+benefit>=u.target?150:0):30}
export function rankedCanastaActions(p,level='Medium'){level=normalDifficulty(level);memo.delete(p);const cap=AI_BUDGETS[level],candidates=[],seen=new Set(),legal=new Set(p.actions);let evaluated=0;
 const add=(c,score)=>{if(!c||!legal.has(c.type)||evaluated>=cap||seen.has(key(c)))return;seen.add(key(c));evaluated++;candidates.push({command:c,score})};
 for(const c of p.witnesses){if(c.type==='out'){add(c,scoreExit(p,c,level));if(level!=='Easy'&&!c.concealed)add({...c,concealed:true},scoreExit(p,{...c,concealed:true},level))}if(c.type==='ask')add(c,scoreExit(p,c,level)-(level==='Easy'?100:35));if(c.type==='draw')add(c,30);if(c.type==='next')add(c,100);if(c.type==='respond'){add({...c,accept:true},scoreResponse(p,true,level));add({...c,accept:false},scoreResponse(p,false,level))}}
 if(legal.has('capture')){const w=p.witnesses.find(c=>c.type==='capture');if(w)add(w,scoreCapture(p,w,level));for(const bs of batchChoices(p,level,p.discardTop)){const c=command(p,'capture',{melds:bs});add(c,scoreCapture(p,c,level))}}
 if(legal.has('meld')){const w=p.witnesses.find(c=>c.type==='meld');if(w)add(w,scoreMeld(p,w.melds,level));for(const bs of batchChoices(p,level)){const c=command(p,'meld',{melds:bs});add(c,scoreMeld(p,bs,level))}}
 if(legal.has('discard')){const cards=[...p.handCards].sort((a,b)=>discardScore(p,b,level)-discardScore(p,a,level)||a.localeCompare(b));for(const c of cards.slice(0,level==='Easy'?8:level==='Medium'?16:32))add(command(p,'discard',{card:c}),discardScore(p,c,level))}
 candidates.sort((a,b)=>b.score-a.score||key(a.command).localeCompare(key(b.command)));return {difficulty:level,evaluated,budget:cap,ranked:candidates.map(x=>x.command),scores:candidates.map(x=>x.score)}}
