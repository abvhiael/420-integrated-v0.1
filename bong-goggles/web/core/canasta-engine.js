// CA-02 Classic Canasta v1.0.0. Pure transitions; only constructors use entropy.
import {CANASTA_RULES as R,canastaDeck,canastaOpeningMinimum} from './canasta-rules.js';
const CARDS=new Map(canastaDeck().map(c=>[c.id,c]));
const ranks=R.meld.naturalRanks;
const rank=id=>CARDS.get(id)?.rank;
const wild=id=>R.meld.wildRanks.includes(rank(id));
const red=id=>rank(id)==='3'&&['diamonds','hearts'].includes(CARDS.get(id).suit);
const black=id=>rank(id)==='3'&&!red(id);
const value=id=>R.points[rank(id)];
const sum=a=>a.reduce((n,x)=>n+value(x),0);
const copy=x=>structuredClone(x);
const check=(ok,code)=>{if(!ok)throw Error(code)};
const seats=s=>Array.from({length:s.players},(_,i)=>i);
const owner=(s,i)=>s.players===4?i%2:s.players===3&&s.solo>=0&&i!==s.solo?seats(s).find(j=>j!==s.solo):i;
const members=(s,i)=>seats(s).filter(j=>owner(s,j)===owner(s,i));
const partner=(s,i)=>members(s,i).find(j=>j!==i)??-1;
const melds=(s,i)=>s.melds[owner(s,i)];
const opened=(s,i)=>melds(s,i).some(m=>m.rank!=='3');
const countCanastas=(s,i)=>melds(s,i).filter(m=>m.cards.length>=7&&m.rank!=='3').length;
const eligible=(s,i)=>countCanastas(s,i)>=R.profiles[s.players].canastasToGoOut&&s.permission!=='no';
const sortCards=a=>a.sort();
export function canonicalCanasta(x){if(Array.isArray(x))return '['+x.map(canonicalCanasta).join(',')+']';if(x!==null&&typeof x==='object')return '{'+Object.keys(x).sort().map(k=>JSON.stringify(k)+':'+canonicalCanasta(x[k])).join(',')+'}';return JSON.stringify(x);}
export async function canastaStateHash(s){const bytes=await globalThis.crypto.subtle.digest('SHA-256',new TextEncoder().encode(canonicalCanasta(s)));return [...new Uint8Array(bytes)].map(n=>n.toString(16).padStart(2,'0')).join('');}
function uniform(n){check(Number.isSafeInteger(n)&&n>0&&n<=108,'entropy-bound');const a=new Uint32Array(1),limit=4294967296-4294967296%n;do{globalThis.crypto.getRandomValues(a)}while(a[0]>=limit);return a[0]%n}
export function shuffleCanasta(){const a=[...CARDS.keys()];for(let i=a.length-1;i>0;i--){const j=uniform(i+1);[a[i],a[j]]=[a[j],a[i]]}return a}
function validDeck(d){check(Array.isArray(d)&&d.length===108&&new Set(d).size===108&&d.every(x=>CARDS.has(x)),'deck')}
function drawOne(s,i){while(s.stock.length){const c=s.stock.shift();if(red(c))s.reds[i].push(c);else{s.hands[i].push(c);return true}}return false}
function setup(s,d){validDeck(d);s.stock=[...d];s.hands=seats(s).map(()=>[]);s.reds=seats(s).map(()=>[]);s.melds=seats(s).map(()=>[]);s.discard=[];s.solo=-1;s.ever=seats(s).map(()=>false);s.turn=(s.dealer+1)%s.players;s.phase='draw';s.permission='none';s.drawn='none';s.prior=false;s.usedExisting=false;s.created=[];s.additional=false;s.out=-1;s.concealed=false;s.reason='';s.winners=[];
for(let j=0;j<R.profiles[s.players].hand;j++)for(let k=0;k<s.players;k++){const i=(s.turn+k)%s.players,c=s.stock.shift();(red(c)?s.reds:s.hands)[i].push(c)}
for(let k=0;k<s.players;k++){const i=(s.turn+k)%s.players;while(s.hands[i].length<R.profiles[s.players].hand&&drawOne(s,i)){}}
while(s.stock.length){const c=s.stock.shift();s.discard.push(c);if(!wild(c)&&!red(c))break}if(!s.stock.length&&(!s.discard.length||wild(s.discard.at(-1))||red(s.discard.at(-1))))settle(s,-1,false,'stock');}
export function newCanasta(players,{deck=shuffleCanasta(),dealer=uniform(players)}={}){check([2,3,4].includes(players)&&Number.isInteger(dealer)&&dealer>=0&&dealer<players,'profile');const s={rules:'1.0.0',players,version:0,hand:1,dealer,scores:Array(players).fill(0),history:[],events:[{type:'start',dealer,deck:[...deck]}]};setup(s,deck);validateCanasta(s);return s}
export function validateCanasta(s){check(s&&typeof s==='object','state');check(s.rules==='1.0.0'&&[2,3,4].includes(s.players)&&Number.isSafeInteger(s.version)&&s.version>=0&&seats(s).includes(s.turn)&&seats(s).includes(s.dealer),'state');check(['draw','meld','permission','hand','match'].includes(s.phase),'phase');check(Number.isInteger(s.solo)&&s.solo>=-1&&s.solo<s.players&&(s.players===3||s.solo===-1)&&['none','pending','yes','no'].includes(s.permission)&&(s.phase==='permission')===(s.permission==='pending'),'state-authority');check([s.hands,s.reds,s.melds,s.ever,s.scores].every(a=>Array.isArray(a)&&a.length===s.players),'state-shape');const all=[...s.stock,...s.discard,...s.hands.flat(),...s.reds.flat(),...s.melds.flat().flatMap(m=>m.cards)];validDeck(all);check(s.reds.flat().every(red)&&s.hands.flat().every(c=>!red(c))&&s.stock.every(c=>CARDS.has(c)),'red-zone');for(const g of s.melds){const rr=new Set();for(const m of g){check(!rr.has(m.rank)||s.phase==='hand'||s.phase==='match','duplicate-rank');rr.add(m.rank);validateMeld(m.rank,m.cards,m.rank==='3')}}return true}
function validateMeld(r,c,exit){check(new Set(c).size===c.length,'duplicate-card');if(r==='3'){check(exit&&c.length>=3&&c.length<=4&&c.every(black),'black-three');return}check(ranks.includes(r)&&c.length>=3&&c.every(x=>rank(x)===r||wild(x))&&c.filter(x=>rank(x)===r).length>=2&&c.filter(wild).length<=3,'invalid-meld')}
function takeOwned(s,i,ids){check(Array.isArray(ids)&&new Set(ids).size===ids.length&&ids.every(x=>s.hands[i].includes(x)),'ownership');s.hands[i]=s.hands[i].filter(x=>!ids.includes(x))}
function batches(s,i,bs,{exit=false,waive=false,top=''}={}){check(Array.isArray(bs)&&bs.length<=12,'batches');const seen=new Set(),group=melds(s,i),wasOpen=opened(s,i);let points=0,usedTop=false;for(const b of bs){check(b&&typeof b.rank==='string'&&Array.isArray(b.cards)&&b.cards.length>0&&!seen.has(b.rank),'batch');seen.add(b.rank);takeOwned(s,i,b.cards);let added=[...b.cards];if(top&&b.rank===rank(top)){added.push(top);usedTop=true}let m=group.find(x=>x.rank===b.rank);if(m){if(!s.created.includes(b.rank))s.usedExisting=true;validateMeld(b.rank,[...m.cards,...added],exit);m.cards=sortCards([...m.cards,...added])}else{validateMeld(b.rank,added,exit);group.push({rank:b.rank,cards:sortCards(added)});s.created.push(b.rank)}points+=sum(added.filter(c=>!red(c)));if(b.rank!=='3')s.ever[i]=true}
if(top&&!usedTop){const m=group.find(x=>x.rank===rank(top));check(m,'capture-meld');validateMeld(m.rank,[...m.cards,top],false);m.cards=sortCards([...m.cards,top]);s.usedExisting=true;points+=value(top)}
group.sort((a,b)=>a.rank<b.rank?-1:a.rank>b.rank?1:0);if(!wasOpen&&bs.length&&!waive)check(points>=canastaOpeningMinimum(s.scores[i]),'opening-minimum');return points}
function form(s,i,strict){if(s.players!==3||s.solo!==-1)return;s.solo=i;const a=seats(s).filter(j=>j!==i),dst=s.melds[a[0]],src=s.melds[a[1]];for(const m of src){const t=dst.find(x=>x.rank===m.rank);if(!t){dst.push(m);continue}const combined=[...t.cards,...m.cards];if(combined.filter(wild).length>3){check(!strict,'partnership-wild-cap');dst.push(m)}else t.cards=sortCards(combined)}s.melds[a[1]]=[];dst.sort((x,y)=>x.rank<y.rank?-1:x.rank>y.rank?1:0)}
function freeze(s,i){return !opened(s,i)||s.discard.some(c=>wild(c)||red(c))}
function capture(s,i,bs){const top=s.discard.at(-1),r=rank(top);check(ranks.includes(r)&&!(s.hands[i].length===1&&s.discard.length===1),'capture-blocked');const b=bs.find(x=>x.rank===r),ids=b?.cards??[],nat=ids.filter(x=>rank(x)===r).length,w=ids.filter(wild).length,existing=melds(s,i).some(m=>m.rank===r);if(freeze(s,i))check(nat>=2,'frozen-pair');else check(existing||nat>=2||nat>=1&&w>=1,'capture-pair');batches(s,i,bs,{top});form(s,i,true);s.discard.pop();for(const c of s.discard)(red(c)?s.reds:s.hands)[i].push(c);s.discard=[];s.phase='meld';s.drawn='pile';check(s.hands[i].length>=2||eligible(s,i)||!!exitWitness(s,i),'no-legal-exit')}
function capturePlan(s,i){const top=s.discard.at(-1),r=rank(top);if(!ranks.includes(r)||s.hands[i].length===1&&s.discard.length===1)return null;const h=s.hands[i],n=h.filter(c=>rank(c)===r),w=h.filter(wild).sort((a,b)=>value(b)-value(a)||a.localeCompare(b));if(opened(s,i)){const options=[];if(!freeze(s,i)&&melds(s,i).some(m=>m.rank===r))options.push([]);if(n.length>=2)options.push([{rank:r,cards:n.slice(0,2)}]);if(!freeze(s,i)&&n.length&&w.length)options.push([{rank:r,cards:[n[0],w[0]]}]);for(const plan of options){try{capture(copy(s),i,plan);return plan}catch{}}return null}
if(n.length<2)return null; // DP over available wild cards: maximal opening value with compulsory top rank.
let states=new Map([['0:0:0',{used:0,consumed:0,completed:0,points:0,plan:[]}]]);
for(const k of ranks){const natural=h.filter(c=>rank(c)===k),required=k===r;const next=new Map();for(const entry of states.values()){const choices=required?[]:[[0,-1]];for(let n=2;n<=natural.length;n++)for(let z=0;z<=3&&entry.used+z<=w.length;z++)if(n+z+(required?1:0)>=3)choices.push([n,z]);for(const [n,z] of choices){const used=entry.used+Math.max(0,z),cards=z<0?[]:[...natural.slice(0,n),...w.slice(entry.used,used)],points=entry.points+sum(cards)+(required?value(top):0),consumed=entry.consumed+cards.length,completed=entry.completed+(cards.length+(required?1:0)>=7?1:0),key=used+':'+consumed+':'+completed;const prev=next.get(key);if(!prev||points>prev.points)next.set(key,{used,consumed,completed,points,plan:z<0?entry.plan:[...entry.plan,{rank:k,cards}]})}}states=next}
for(const x of [...states.values()].sort((a,b)=>b.points-a.points)){if(x.points<canastaOpeningMinimum(s.scores[i]))continue;try{capture(copy(s),i,x.plan);return x.plan}catch{}}return null}
function mandatory(s,i){return !s.stock.length&&!freeze(s,i)&&melds(s,i).some(m=>m.rank===rank(s.discard.at(-1)))&&capturePlan(s,i)!==null}
function settle(s,i,concealed,reason){if(i>=0)form(s,i,false);const entries=seats(s).map(j=>{const group=members(s,j),m=melds(s,j),meld=sum(m.flatMap(x=>x.cards)),clean=m.filter(x=>x.rank!=='3'&&x.cards.length>=7&&!x.cards.some(wild)).length*500,mixed=m.filter(x=>x.rank!=='3'&&x.cards.length>=7&&x.cards.some(wild)).length*300,out=i>=0&&group.includes(i)?100:0,bonus=out&&concealed?100:0,reds=(s.players===3?s.reds[j]:group.flatMap(k=>s.reds[k])).length,redPoints=(reds===4?800:reds*100)*(opened(s,j)?1:-1),hand=-sum(group.flatMap(k=>s.hands[k])),delta=meld+clean+mixed+out+bonus+redPoints+hand;return {seat:j,meld,clean,mixed,out,concealed:bonus,red:redPoints,hand,delta,total:s.scores[j]+delta}});s.scores=entries.map(x=>x.total);s.history.push({hand:s.hand,dealer:s.dealer,solo:s.solo,out:i,reason,entries});s.out=i;s.concealed=concealed;s.reason=reason;s.permission='none';const high=Math.max(...s.scores);s.winners=high>=R.profiles[s.players].target?seats(s).filter(j=>s.scores[j]===high):[];s.phase=s.winners.length?'match':'hand'}
function goOut(s,i,c){check(s.permission!=='no','permission-denied');const concealed=c.concealed===true;check(!concealed||(!s.prior&&!s.usedExisting),'concealed');batches(s,i,c.melds??[],{exit:true,waive:concealed&&s.drawn==='stock'});if(c.discard){takeOwned(s,i,[c.discard]);s.discard.push(c.discard)}check(!s.hands[i].length&&eligible(s,i),'go-out');if(concealed)check(!s.usedExisting&&melds(s,i).some(m=>s.created.includes(m.rank)&&m.rank!=='3'&&m.cards.length>=7),'concealed');settle(s,i,concealed,'out')}
function advance(s,i){s.turn=(i+1)%s.players;s.phase='draw';s.permission='none';s.drawn='none';s.prior=s.ever[s.turn];s.usedExisting=false;s.created=[];s.additional=false}
function phaseActions(s,i){if(!Number.isInteger(i)||i<0||i>=s.players)return [];if(s.phase==='permission')return partner(s,s.turn)===i?['respond']:[];if(i!==s.turn)return [];if(s.phase==='match')return [];if(s.phase==='hand')return ['next'];if(s.phase==='draw'){const a=[];if(!mandatory(s,i))a.push('draw');if(capturePlan(s,i)!==null)a.push('capture');return a}if(s.permission==='yes')return ['out'];const a=['meld','discard'];if(s.permission!=='no')a.push('out');if(!s.additional&&s.permission==='none'&&partner(s,i)>=0&&s.hands[i].length>=2)a.push('ask');return a}
export function projectCanasta(s,i){check(Number.isInteger(i)&&i>=0&&i<s.players,'seat');return {rules:s.rules,players:s.players,version:s.version,hand:s.hand,dealer:s.dealer,turn:s.turn,phase:s.phase,solo:s.solo,scores:[...s.scores],handCards:[...s.hands[i]],handCounts:s.hands.map(a=>a.length),stockCount:s.stock.length,discardTop:s.discard.at(-1)??'',discardCount:s.discard.length,frozen:freeze(s,i),reds:copy(s.reds),melds:copy(s.melds),permission:s.permission,history:copy(s.history),winners:[...s.winners],actions:canastaActions(s,i)}}
export function applyCanasta(s,c,{nextDeck}={}){try{validateCanasta(s);check(c&&typeof c==='object'&&Number.isInteger(c.seat)&&c.seat>=0&&c.seat<s.players&&c.version===s.version,'command-version-seat');check(Object.keys(c).every(k=>['type','seat','version','melds','card','discard','concealed','accept'].includes(k))&&typeof c.type==='string'&&(c.melds===undefined||Array.isArray(c.melds)&&c.melds.length<=12&&c.melds.every(m=>m&&typeof m.rank==='string'&&Array.isArray(m.cards)&&m.cards.length<=108&&m.cards.every(id=>typeof id==='string')))&&(c.card===undefined||typeof c.card==='string')&&(c.discard===undefined||typeof c.discard==='string')&&(c.concealed===undefined||typeof c.concealed==='boolean')&&(c.accept===undefined||typeof c.accept==='boolean'),'command-shape');check(phaseActions(s,c.seat).includes(c.type),'action');const n=copy(s),i=c.seat;let nextDeckUsed;switch(c.type){case 'draw':{let got=0;for(let j=0;j<R.profiles[n.players].draw;j++){if(!drawOne(n,i))break;got++}if(!got)settle(n,-1,false,'stock');else{n.phase='meld';n.drawn='stock'}break}case 'capture':capture(n,i,c.melds??[]);break;case 'meld':batches(n,i,c.melds??[]);check((c.melds??[]).length>0&&n.hands[i].length>0&&(n.hands[i].length>=2||eligible(n,i)),'no-legal-discard');n.additional=true;break;case 'discard':takeOwned(n,i,[c.card]);n.discard.push(c.card);if(!n.hands[i].length){check(eligible(n,i),'go-out');settle(n,i,false,'out')}else advance(n,i);break;case 'out':goOut(n,i,c);break;case 'ask':goOut(copy(n),i,c);n.phase='permission';n.permission='pending';break;case 'respond':check(typeof c.accept==='boolean','response');n.permission=c.accept?'yes':'no';n.phase='meld';break;case 'next':n.hand++;n.dealer=(n.dealer+1)%n.players;nextDeckUsed=nextDeck??shuffleCanasta();setup(n,nextDeckUsed);break;default:throw Error('action')}n.version++;const event={type:c.type,seat:c.seat,version:c.version};if(c.melds?.length)event.melds=copy(c.melds);if(c.card)event.card=c.card;if(c.discard)event.discard=c.discard;if(c.concealed===true)event.concealed=true;if(typeof c.accept==='boolean')event.accept=c.accept;if(c.type==='next')event.deck=[...nextDeckUsed];n.events.push(event);validateCanasta(n);return {ok:true,state:n,error:''}}catch(e){return {ok:false,state:s,error:e.message}}}

 // Trusted authority calls this on its persisted deadline; no player command can impersonate it.
export function expireCanastaPermission(s,expectedVersion){if(s.phase!=='permission'||s.version!==expectedVersion)return {ok:false,state:s,error:'permission-version'};return applyCanasta(s,{type:'respond',seat:partner(s,s.turn),version:expectedVersion,accept:false})}
export function replayCanasta(players,events){check(Array.isArray(events)&&events[0]?.type==='start','journal');let s=newCanasta(players,{deck:events[0].deck,dealer:events[0].dealer});for(const e of events.slice(1)){const {deck,...cmd}=e;check(cmd.type!=='next'||Array.isArray(deck),'journal-deck');const r=applyCanasta(s,cmd,{nextDeck:deck});check(r.ok,'journal:'+r.error);s=r.state}return s}

// Generate a legal witness for each available category. The authority still validates the
// actual selected command, not just the witness. Search is bounded by 11 ranks and 12 wilds.
function exitWitness(s,i){
 if(s.permission==='no')return null;
 const h=s.hands[i],discards=['',...h.filter((c,j)=>h.findIndex(x=>rank(x)===rank(c))===j)];
 for(const discard of discards){const keep=h.filter(x=>x!==discard),w=keep.filter(wild),b=keep.filter(black);if(b.length&&b.length<3)continue;
 const g=melds(s,i),initial=b.length?[{rank:'3',cards:b}]:[],memo=new Set();
 function search(k,u,plan,completed,own,existing){
  const key=[k,u,completed,own?1:0,existing?1:0].join(':');if(memo.has(key))return null;memo.add(key);
  if(k===ranks.length){if(u!==w.length||completed<R.profiles[s.players].canastasToGoOut)return null;
   for(const concealed of [false,true]){const cmd={type:'out',seat:i,version:s.version,melds:plan,discard,concealed};try{goOut(copy(s),i,cmd);return cmd}catch{}}return null}
  const r=ranks[k],n=keep.filter(c=>rank(c)===r),m=g.find(x=>x.rank===r),cap=3-(m?.cards.filter(wild).length??0);
  for(let z=0;z<=cap&&u+z<=w.length;z++){const ids=[...n,...w.slice(u,u+z)];if(ids.length&&(!m&&(n.length<2||ids.length<3)))continue;const size=(m?.cards.length??0)+ids.length,done=size>=7,created=!m||s.created.includes(r);const hit=search(k+1,u+z,ids.length?[...plan,{rank:r,cards:ids}]:plan,completed+(done?1:0),own||(done&&created),existing||(ids.length>0&&!!m&&!s.created.includes(r)));if(hit)return hit}
  return null
 }
 const hit=search(0,0,initial,0,false,s.usedExisting);if(hit)return hit
 }return null
}
function meldWitness(s,i){
 const h=s.hands[i],w=h.filter(wild).sort((a,b)=>value(b)-value(a)||a.localeCompare(b)),g=melds(s,i),open=opened(s,i),need=open?0:canastaOpeningMinimum(s.scores[i]);let states=new Map([['0:0:0',{used:0,consumed:0,completed:0,points:0,plan:[]}]]);
 for(const r of ranks){const n=h.filter(c=>rank(c)===r),m=g.find(x=>x.rank===r),cap=3-(m?.cards.filter(wild).length??0),next=new Map();
  for(const entry of states.values())for(let a=0;a<=n.length;a++)for(let z=0;z<=cap&&entry.used+z<=w.length;z++){
   const size=a+z;if(size&&!m&&(a<2||size<3))continue;if(!size&&a!==0)continue;
   const used=entry.used+z,consumed=entry.consumed+size;if(consumed>=h.length)continue;
   const completed=entry.completed+(((m?.cards.length??0)+size>=7)?1:0),ids=[...n.slice(0,a),...w.slice(entry.used,used)],points=entry.points+sum(ids),plan=size?[...entry.plan,{rank:r,cards:ids}]:entry.plan;
   const key=used+':'+consumed+':'+completed,prev=next.get(key);if(!prev||points>prev.points)next.set(key,{used,consumed,completed,points,plan});
  }states=next
 }
 for(const entry of states.values()){if(!entry.consumed||entry.points<need)continue;try{const n=copy(s);batches(n,i,entry.plan);if(n.hands[i].length>=2||n.hands[i].length===1&&eligible(n,i))return entry.plan}catch{}}return null
}
export function canastaLegalMoves(s,i){const raw=phaseActions(s,i),out=[];for(const type of raw){if(type==='capture'){const plan=capturePlan(s,i);if(plan!==null)out.push({type,seat:i,version:s.version,melds:plan});continue}
 if(type==='meld'){const plan=meldWitness(s,i);if(plan)out.push({type,seat:i,version:s.version,melds:plan});continue}
 if(type==='out'||type==='ask'){const cmd=exitWitness(s,i);if(cmd)out.push({...cmd,type});continue}
 if(type==='discard'){if(s.hands[i].length>=2||s.hands[i].length===1&&eligible(s,i))out.push({type,seat:i,version:s.version,card:s.hands[i][0]});continue}
 if(type==='respond'){out.push({type,seat:i,version:s.version,accept:false});continue}
 out.push({type,seat:i,version:s.version})
 }return out}
export function canastaActions(s,i){return canastaLegalMoves(s,i).map(c=>c.type)}
