// PT-10 local match orchestration. Canonical rules and public-only AI remain authoritative.
import {BOARD,RULES,CARDS,newGame,restoreGame,applyCommand} from './potopoly-engine.js';
import {actingSeat,DIFFICULTIES,publicBotView} from './potopoly-bot.js';
import {createComputerDriver} from './potopoly-computer.js';
export const LOCAL_KEY='bonggoggles.potopoly.local.v1',QUICK_ROUNDS=20;
export const MODES=Object.freeze(['Classic','Quick Hit']);
export const DEFAULT_SETTINGS=Object.freeze({sound:false,motion:'system',speed:'normal'});
const int=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const fail=(ok,code)=>{if(!ok)throw Error(code);};
const clone=structuredClone;
const buyable=BOARD.filter(b=>b.id>0);
const group=b=>BOARD.filter(x=>x.kind==='property'&&x.group===b.group);
const clean=(s,b)=>b.kind!=='property'||group(b).every(x=>s.assets[x.index].level===0);
const complete=(s,i,b)=>b.kind==='property'&&group(b).every(x=>s.assets[x.index].owner===i&&!s.assets[x.index].mortgaged);
export function settings(value=DEFAULT_SETTINGS){fail(value&&typeof value.sound==='boolean'&&['system','reduce'].includes(value.motion)&&['normal','fast','step'].includes(value.speed),'LOCAL_SETTINGS');return {sound:value.sound,motion:value.motion,speed:value.speed};}
export function seats(value){fail(Array.isArray(value)&&int(value.length,2,6)&&value.every(x=>x&&typeof x.name==='string'&&x.name.trim().length>0&&x.name.length<=24&&int(x.token,0,15)&&(x.level===null||DIFFICULTIES.includes(x.level)))&&new Set(value.map(x=>x.token)).size===value.length,'LOCAL_SEATS');return value.map(({name,token,level})=>({name,token,level}));}
export function netWorth(s,i){if(s.players[i].bankrupt)return 0;let total=s.players[i].cash;for(const b of buyable){const a=s.assets[b.index];if(a.owner!==i)continue;total+=b.price-(a.mortgaged?Math.ceil(Math.floor(b.price/2)*(100+RULES.mortgageInterestPercent)/100):0)+a.level*Math.floor(b.development/2);}return total;}
export function outcome(s,mode,rounds){
 const worth=s.players.map((_,i)=>netWorth(s,i));
 if(s.phase==='complete')return {reason:'last-solvent',winners:[s.winner],worth};
 if(mode==='Quick Hit'&&rounds>=QUICK_ROUNDS&&s.phase==='roll'&&s.trade.from<0){const best=Math.max(...worth.filter((_,i)=>!s.players[i].bankrupt));return {reason:'round-limit',winners:worth.map((n,i)=>n===best&&!s.players[i].bankrupt?i:-1).filter(i=>i>=0),worth};}
 return null;
}
export function roundsAfter(before,after,rounds){
 // Engine round counts individual turns including skipped turns and card extras.
 // Count table circuits only on a genuine seat handoff crossing the end of the seat order.
 if(after.round>before.round&&after.phase==='roll'&&after.turn<=before.turn){
  if(after.turn!==before.turn||before.cardExtra===0||before.players[before.turn].bankrupt)return rounds+1;
 }return rounds;
}
const blankStats=()=>({completed:0,classic:0,quick:0,commands:0,humanWins:0,computerWins:0});
function validStats(s){fail(s&&Object.keys(blankStats()).every(k=>int(s[k],0,Number.MAX_SAFE_INTEGER))&&s.classic+s.quick===s.completed,'LOCAL_STATS');return Object.fromEntries(Object.keys(blankStats()).map(k=>[k,s[k]]));}
export function newEnvelope(config,{seed,matchId,priorStats=blankStats(),preferences=DEFAULT_SETTINGS}){
 const selected=seats(config.seats);fail(MODES.includes(config.mode),'LOCAL_MODE');
 return {version:1,mode:config.mode,seats:selected,state:newGame(selected.length,seed,matchId),rounds:0,reveal:0,result:null,preferences:settings(preferences),stats:validStats(priorStats)};
}
export function restoreEnvelope(raw){
 fail(raw&&raw.version===1&&MODES.includes(raw.mode)&&int(raw.rounds,0,Number.MAX_SAFE_INTEGER)&&int(raw.reveal,0,64),'LOCAL_SAVE');
 const selected=seats(raw.seats),s=restoreGame(raw.state),result=outcome(s,raw.mode,raw.rounds);
 fail(selected.length===s.players.length&&raw.rounds<=s.round&&(!raw.reveal||raw.reveal===s.lastCard)&&JSON.stringify(result)===JSON.stringify(raw.result),'LOCAL_SAVE');
 return {version:1,mode:raw.mode,seats:selected,state:s,rounds:raw.rounds,reveal:raw.reveal,result,preferences:settings(raw.preferences),stats:validStats(raw.stats)};
}
export function readLocal(storage){try{const raw=storage.getItem(LOCAL_KEY);return raw===null?{value:null,error:null}:{value:restoreEnvelope(JSON.parse(raw)),error:null};}catch{return {value:null,error:'Saved match is invalid or browser storage is unavailable.'};}}
export function writeLocal(storage,value){try{storage.setItem(LOCAL_KEY,JSON.stringify(value));return true;}catch{return false;}}
export function managementOptions(s,i){
 if(!['roll','end','debt'].includes(s.phase)||s.trade.from>=0)return [];
 const p=s.players[i],out=[];
 for(const b of buyable){const k=b.index,a=s.assets[k];if(a.owner!==i)continue;
  if(!a.mortgaged&&clean(s,b))out.push({kind:'mortgage',space:k,label:'Mortgage '+b.name+' (+$'+Math.floor(b.price/2)+')'});
  const cost=Math.ceil(Math.floor(b.price/2)*(100+RULES.mortgageInterestPercent)/100);
  if(s.phase!=='debt'&&a.mortgaged&&p.cash>=cost)out.push({kind:'unmortgage',space:k,label:'Redeem '+b.name+' ($'+cost+')'});
  if(complete(s,i,b)){const levels=group(b).map(x=>s.assets[x.index].level);
   if(s.phase!=='debt'&&a.level<RULES.maxDevelopment&&a.level===Math.min(...levels)&&p.cash>=b.development)out.push({kind:'develop',space:k,label:'Develop '+b.name+' ($'+b.development+')'});
   if(a.level>0&&a.level===Math.max(...levels))out.push({kind:'sell-development',space:k,label:'Sell improvement at '+b.name+' (+$'+Math.floor(b.development/2)+')'});
  }
 }return out;
}
export function tradeOptions(s,i){return buyable.filter(b=>s.assets[b.index].owner===i&&clean(s,b)).map(b=>b.index);}
export function availableActions(s){
 const i=actingSeat(s);if(i<0)return [];const p=s.players[i],cmd=(kind,label,fields={})=>({kind,label,...fields});
 if(s.trade.from>=0)return [cmd('accept-trade','Accept trade'),cmd('cancel-trade','Reject trade')];
 if(s.phase==='auction'){const min=s.auction.bid+RULES.auctionIncrement;return [...(p.cash>=min?[cmd('bid','Bid $'+min,{amount:min})]:[]),cmd('pass','Pass auction')];}
 if(s.phase==='buy'){const b=BOARD[p.position];return [...(p.cash>=b.price?[cmd('buy','Buy '+b.name+' ($'+b.price+')')]:[]),cmd('auction','Send to auction')];}
 if(s.phase==='card')return [cmd('draw-card','Draw '+(s.deck==='good-karma'?'Good Karma':'High Risk'))];
 if(s.phase==='end')return [cmd('end','End turn')];
 if(s.phase==='debt'){if(p.cash>=s.debt.amount)return [cmd('settle','Pay debt $'+s.debt.amount)];return managementOptions(s,i).some(x=>['mortgage','sell-development'].includes(x.kind))?[]:[cmd('bankrupt','Declare bankruptcy')];}
 if(s.phase==='roll')return [cmd('roll','Roll dice'),...(p.locked&&p.cash>=RULES.bail?[cmd('bail','Pay bail $'+RULES.bail)]:[]),...(p.locked?[5,22].filter((_,j)=>s.releaseOwners[j]===i).map(card=>cmd('use-release','Use release card',{card})):[])];
 return [];
}
export function createLocalSession(initial,{rollDice,storage}){
 let envelope=restoreEnvelope(initial),driver=createComputerDriver(envelope.seats.map(x=>x.level),rollDice),saved=true;
 function save(){saved=writeLocal(storage,envelope);return saved;}
 function install(before,command,state){
  const rounds=roundsAfter(before,state,envelope.rounds),result=outcome(state,envelope.mode,rounds),stats={...envelope.stats};
  stats.commands++;
  if(result&&!envelope.result){stats.completed++;stats[envelope.mode==='Classic'?'classic':'quick']++;if(result.winners.some(i=>envelope.seats[i].level===null))stats.humanWins++;if(result.winners.some(i=>envelope.seats[i].level!==null))stats.computerWins++;}
  envelope={...envelope,state,rounds,result,stats,reveal:command.kind==='draw-card'?state.lastCard:0};save();return {before,command,state:clone(state),result:clone(result),reveal:envelope.reveal};
 }
 function check(){fail(!envelope.result&&!envelope.reveal,'LOCAL_BLOCKED');return envelope.state;}
 function human(kind,fields={}){
  const s=check(),actor=actingSeat(s);fail(envelope.seats[actor]?.level===null,'LOCAL_ACTOR');
  // UI cannot supply its own sequence, actor, match ID or dice.
  const command={kind,actor,seq:s.seq,matchId:s.matchId};
  const permitted={bid:['amount'],mortgage:['space'],unmortgage:['space'],develop:['space'],'sell-development':['space'],'use-release':['card'],'offer-trade':['other','give','take','giveCash','takeCash','giveCards','takeCards']};
  for(const k of permitted[kind]||[])if(Object.hasOwn(fields,k))command[k]=clone(fields[k]);
  if(kind==='roll'){const dice=rollDice();fail(Array.isArray(dice)&&dice.length===2&&dice.every(n=>int(n,1,6)),'LOCAL_DICE');[command.d1,command.d2]=dice;}
  return install(s,command,applyCommand(s,command));
 }
 function computer(){const s=check();const x=driver.step(s);fail(x.status==='committed','LOCAL_ACTOR');return install(s,x.command,x.state);}
 // Worker receives the public projection only. The session retains command/dice authority.
 function computerObservation(){const s=check(),actor=actingSeat(s),level=envelope.seats[actor]?.level;fail(DIFFICULTIES.includes(level),'LOCAL_ACTOR');return {actor,seq:s.seq,level,view:publicBotView(s,actor)};}
 function computerFromIntent(observation,intent){
  const s=check(),actor=actingSeat(s);fail(observation.seq===s.seq&&observation.actor===actor&&observation.level===envelope.seats[actor]?.level&&DIFFICULTIES.includes(observation.level),'LOCAL_STALE');
  fail(intent&&typeof intent.kind==='string','LOCAL_INTENT');const command={...clone(intent),actor,matchId:s.matchId,seq:s.seq};
  if(intent.kind==='roll'){const dice=rollDice();fail(Array.isArray(dice)&&dice.length===2&&dice.every(n=>int(n,1,6)),'LOCAL_DICE');[command.d1,command.d2]=dice;}
  return install(s,command,applyCommand(s,command));
 }
 function acknowledge(){if(envelope.reveal){envelope={...envelope,reveal:0};save();}}
 function setPreferences(p){envelope={...envelope,preferences:settings(p)};save();}
 return Object.freeze({human,computer,computerObservation,computerFromIntent,acknowledge,setPreferences,save,get value(){return clone(envelope);},get saved(){return saved;}});
}
export function cardDescription(id){
 const c=CARDS[id-1];if(!c)throw Error('LOCAL_CARD');const n=c.amount;
 return ({collect:'Collect $'+n,'collect-property':'Collect $'+n+' per property','collect-development':'Collect $'+n+' per Grow Room and $'+c.complex+' per Cannabis Complex',pay:'Pay $'+n+' to the Chill Zone','pay-property':'Pay $'+n+' per property to the Chill Zone','pay-development':'Pay $'+n+' per Grow Room and $'+c.complex+' per Cannabis Complex to the Chill Zone','collect-each':'Collect $'+n+' from each opponent','pay-each':'Pay $'+n+' to each opponent',forward:'Advance '+n+' spaces',backward:'Move back '+n+' spaces','advance-to':'Advance to '+BOARD[n]?.name,'next-network':'Advance to the next distribution network',harvest:'Advance to Harvest Day and collect $'+RULES.harvestBonus,lock:'Go to Lockup',release:'Keep this release card until used or traded',skip:'Skip your next turn','extra-turn':'Take an extra turn'})[c.effect]||c.effect;
}
