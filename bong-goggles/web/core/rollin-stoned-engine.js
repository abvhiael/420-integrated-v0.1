// RS-3 frozen v1. Random outcomes are supplied by the trusted caller; no future entropy in state.
export const FORMATS=Object.freeze({classic:1,double:2,triple:3,deluxe:6});
export const CATEGORIES=Object.freeze(['ones','twos','threes','fours','fives','sixes','three-kind','four-kind','full-house','small-straight','large-straight','chance','rollin-stoned']);
const need=(ok,msg)=>{if(!ok)throw Error(msg);};
const integer=(n,a,b)=>Number.isSafeInteger(n)&&n>=a&&n<=b;
const diceOK=d=>Array.isArray(d)&&d.length===5&&Array.from(d).every(n=>integer(n,1,6));
const counts=d=>Array.from({length:6},(_,i)=>d.filter(n=>n===i+1).length);
const sum=a=>a.reduce((n,x)=>n+x,0);
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o);}return o;};
export function rawScore(dice,category){
 need(diceOK(dice)&&CATEGORIES.includes(category),'Invalid score input');
 const c=counts(dice),i=CATEGORIES.indexOf(category),total=sum(dice),max=Math.max(...c);
 if(i<6)return c[i]*(i+1);
 if(i===6)return max>=3?total:0;
 if(i===7)return max>=4?total:0;
 if(i===8)return c.includes(3)&&c.includes(2)?25:0;
 if(i===9)return [0,1,2].some(j=>c.slice(j,j+4).every(Boolean))?30:0;
 if(i===10)return [0,1].some(j=>c.slice(j,j+5).every(Boolean))?40:0;
 if(i===11)return total;
 return max===5?50:0;
}
export function columnTotal(column,multiplier=1){
 const upper=sum(column.cells.slice(0,6)),upperBonus=upper>=63?35:0;
 const raw=sum(column.cells)+upperBonus+100*column.repeats;
 return {upper,upperBonus,repeatBonus:100*column.repeats,raw,weighted:raw*multiplier};
}
export function createMatch({variant,players}){
 need(Object.hasOwn(FORMATS,variant)&&integer(players,1,4),'Invalid match configuration');
 return freeze({version:1,variant,players,revision:0,turn:0,phase:'active',rolls:0,dice:null,held:[false,false,false,false,false],cards:Array.from({length:players},()=>Array.from({length:FORMATS[variant]},()=>({cells:Array(13).fill(null),repeats:0}))),outcome:null});
}
// An empty cell is null, never zero. Joker eligibility is column-local; repeat bonuses require every Rollin’ Stoned cell to be filled.
export function scoringOptions(state,seat){
 if(state.phase!=='active'||seat!==state.turn||!state.rolls)return [];
 const d=state.dice,face=d[0],five=d.every(n=>n===face);
 const bonusUnlocked=state.cards[seat].every(col=>col.cells[12]!==null);
 return state.cards[seat].flatMap((col,column)=>{
  const repeat=five&&col.cells[12]===50;
  let eligible=col.cells.map((v,i)=>v===null?i:-1).filter(i=>i>=0),forcedZero=false;
  if(repeat){
   if(col.cells[face-1]===null)eligible=[face-1];
   else if(eligible.some(i=>i>=6))eligible=eligible.filter(i=>i>=6);
   else forcedZero=true;
  }
  return eligible.map(i=>({column,category:CATEGORIES[i],score:forcedZero?0:repeat&&[8,9,10].includes(i)?[25,30,40][i-8]:rawScore(d,CATEGORIES[i]),repeatBonus:repeat&&bonusUnlocked?100:0}));
 });
}
export function standings(s){
 const totals=s.cards.map((cols,seat)=>({seat,total:sum(cols.map((col,i)=>columnTotal(col,i+1).weighted))})).sort((a,b)=>b.total-a.total||a.seat-b.seat);
 return totals.map(x=>({...x,rank:1+totals.filter(y=>y.total>x.total).length}));
}
const full=cols=>cols.every(c=>c.cells.every(v=>v!==null));
function exactKeys(a,keys){return Object.keys(a).length===keys.length&&keys.every(k=>Object.hasOwn(a,k));}
export function applyAction(state,seat,action){
 need(state.phase==='active'&&seat===state.turn,'Not active seat');
 need(action&&typeof action==='object'&&action.revision===state.revision,'Invalid or stale revision');
 const s=structuredClone(state);
 if(action.type==='roll'){
  need(exactKeys(action,['type','revision','values'])&&s.rolls<3,'Illegal roll');
  const indices=s.held.map((h,i)=>h?-1:i).filter(i=>i>=0);
  need(indices.length>0&&Array.isArray(action.values)&&action.values.length===indices.length&&Array.from(action.values).every(n=>integer(n,1,6)),'Invalid roll outcome');
  if(!s.dice)s.dice=Array(5).fill(0);
  indices.forEach((i,j)=>s.dice[i]=action.values[j]);s.rolls++;
 }else if(action.type==='hold'){
  need(exactKeys(action,['type','revision','index','held'])&&s.rolls>=1&&s.rolls<3&&integer(action.index,0,4)&&typeof action.held==='boolean'&&s.held[action.index]!==action.held,'Illegal hold');
  s.held[action.index]=action.held;
 }else if(action.type==='score'){
  need(exactKeys(action,['type','revision','column','category'])&&integer(action.column,0,FORMATS[s.variant]-1),'Invalid score action');
  const choice=scoringOptions(s,seat).find(x=>x.column===action.column&&x.category===action.category);
  need(choice,'Illegal score assignment');
  const col=s.cards[seat][choice.column];col.cells[CATEGORIES.indexOf(choice.category)]=choice.score;col.repeats+=choice.repeatBonus/100;
  s.rolls=0;s.dice=null;s.held=Array(5).fill(false);
  if(s.cards.every(full)){s.phase='finished';s.turn=null;const ranks=standings(s);s.outcome={standings:ranks,winners:ranks.filter(x=>x.rank===1).map(x=>x.seat)};}
  else {do{s.turn=(s.turn+1)%s.players;}while(full(s.cards[s.turn]));}
 }else throw Error('Unknown action');
 s.revision++;return freeze(s);
}
// Reconstruct from validated actions, never trust a client snapshot.
export function replay(config,journal){
 need(Array.isArray(journal)&&journal.length<=4096,'Invalid journal');
 return journal.reduce((s,e)=>{need(e&&exactKeys(e,['seat','action']),'Invalid journal entry');return applyAction(s,e.seat,e.action);},createMatch(config));
}
// Local trusted adapter: rejection sampling discards 252..255. Never use seeded replay as live entropy.
export function secureDice(count,cryptoProvider=globalThis.crypto){
 need(integer(count,1,5)&&cryptoProvider&&typeof cryptoProvider.getRandomValues==='function','Invalid entropy provider');
 const result=[],bytes=new Uint8Array(16);
 for(let attempt=0;attempt<128&&result.length<count;attempt++){cryptoProvider.getRandomValues(bytes);for(const b of bytes){if(b<252)result.push(b%6+1);if(result.length===count)break;}}
 need(result.length===count,'Entropy provider unavailable');return result;
}
