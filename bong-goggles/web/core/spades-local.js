// SP-4: browser-local, replay-validated storage. No account, network, or wallet.
import {RULESET,REVISION,validateDeal,newSecureDeal,nextSecureDeal,isCardId} from './spades-deck.js';
import {newLocalReplayMatch} from './spades-match.js';
import {spadesAIInput,decideSpadesAI,SPADES_DIFFICULTIES} from './spades-ai.js';
export const SAVE_KEY='bonggoggles.spades.local.v1',PREF_KEY='bonggoggles.spades.preferences.v1';
const MAX_BYTES=1500000,MAX_HANDS=200,MAX_COMMANDS=MAX_HANDS*57;
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const avatars=['player-default','greenbuddy','cannaqueen','dankdoc'];
const defaults=()=>({avatar:'player-default',reduced:false,sort:'suit',manual:null,difficulty:'medium'});
function validPrefs(p){
 if(!p||!avatars.includes(p.avatar)||typeof p.reduced!=='boolean'||!['suit','rank','manual'].includes(p.sort))throw Error('Invalid table preferences');
 if(p.manual!==null&&(!p.manual||typeof p.manual.matchId!=='string'||!Number.isSafeInteger(p.manual.handNumber)||p.manual.handNumber<1||!Array.isArray(p.manual.cards)||p.manual.cards.length>13||new Set(p.manual.cards).size!==p.manual.cards.length||!p.manual.cards.every(isCardId)))throw Error('Invalid manual order');
 const difficulty=p.difficulty??'medium';if(!SPADES_DIFFICULTIES.includes(difficulty))throw Error('Invalid computer difficulty');
 return {...structuredClone(p),difficulty};
}
export function readSpadesPreferences(storage){const raw=storage.getItem(PREF_KEY);if(raw===null)return defaults();try{return validPrefs(JSON.parse(raw));}catch{return defaults();}}
export function saveSpadesPreferences(storage,p){const next=validPrefs(p);storage.setItem(PREF_KEY,JSON.stringify(next));return next;}
function apply(match,c){
 const v=match.project(0);
 if(c.type==='bid'&&Object.keys(c).length===3)match.bid(v.matchId,v.version,c.seat,c.bid);
 else if(c.type==='play'&&Object.keys(c).length===3)match.play(v.matchId,v.version,c.seat,c.card);
 else if(c.type==='advance'&&Object.keys(c).length===1)match.advance(v.matchId,v.version);
 else throw Error('Invalid saved command');
}
export function restoreSpadesLocal(raw){
 if(typeof raw!=='string'||raw.length>MAX_BYTES)throw Error('Invalid local save size');
 const j=JSON.parse(raw);
 if(!j||j.schema!==1||j.ruleset!==RULESET||j.revision!==REVISION||typeof j.id!=='string'||!Array.isArray(j.deals)||!j.deals.length||j.deals.length>MAX_HANDS||!Array.isArray(j.commands)||j.commands.length>MAX_COMMANDS)throw Error('Incompatible local save');
 // Reject unexpected fields rather than trusting derived or forged state.
 if(Object.keys(j).sort().join(',')!=='commands,deals,id,revision,ruleset,schema')throw Error('Unexpected local save fields');
 j.deals.forEach((d,i)=>{validateDeal(d);if(i&&d.dealer!==(j.deals[i-1].dealer+1)%4)throw Error('Invalid saved dealer rotation');});
 let replay=true,used=1;
 const match=newLocalReplayMatch(j.id,j.deals[0],(dealer,ordinal)=>{
  if(replay){if(ordinal!==used+1||used>=j.deals.length)throw Error('Missing saved deal');return j.deals[used++];}
  if(j.deals.length>=MAX_HANDS)throw Error('Local save hand limit reached');
  const d=nextSecureDeal(dealer);j.deals.push(d);return d;
 });
 for(const c of j.commands)apply(match,c);
 if(used!==j.deals.length)throw Error('Unused saved deals');
 replay=false;
 return {match,j};
}
const id=()=>Array.from(globalThis.crypto.getRandomValues(new Uint32Array(4)),x=>x.toString(16).padStart(8,'0')).join('');
export function openSpadesLocal(storage,{replace=false}={}){
 let raw=storage.getItem(SAVE_KEY);
 if(raw===null||replace){
  const next=JSON.stringify({schema:1,ruleset:RULESET,revision:REVISION,id:id(),deals:[newSecureDeal()],commands:[]});
  const candidate=restoreSpadesLocal(next);storage.setItem(SAVE_KEY,next);raw=next;
  return session(storage,raw,candidate);
 }
 return session(storage,raw,restoreSpadesLocal(raw));
}
function session(storage,raw,state){
 let broken=false;
 const assertCurrent=()=>{if(broken||storage.getItem(SAVE_KEY)!==raw)throw Error('Saved match changed in another tab. Reload to resume.');};
 function act(c){
  assertCurrent();if(state.j.commands.length>=MAX_COMMANDS)throw Error('Local save command limit reached');
  try{apply(state.match,c);state.j.commands.push(structuredClone(c));const next=JSON.stringify(state.j);if(next.length>MAX_BYTES)throw Error('Local save size limit reached');storage.setItem(SAVE_KEY,next);raw=next;}
  catch(e){try{state=restoreSpadesLocal(raw);}catch{broken=true;}throw e;}
  return state.match.project(0);
 }
 return Object.freeze({project:seat=>state.match.project(seat),act,assertCurrent});
}
// Compatibility entry point for local unit tests and synchronous callers.
export function spadesPracticeCommand(v,seat,level='medium'){
 if(seat===0)throw Error('Not a computer turn');
 return decideSpadesAI(spadesAIInput(v,seat),level).command;
}
const card=id=>{const [suit,rank]=id.split('-');return {id,suit,rank};};
const names=['You','DankDoc','GreenBuddy','CannaQueen'];
export function localSpadesView(session,prefs,event='none'){
 const v=session.project(0),a=v.active,r=v.lastReview,complete=v.phase==='hand-complete'||v.phase==='match-complete';
 const history=(a?.tricks??(complete?r?.tricks:[])??[]).map((t,i)=>({text:'Trick '+(i+1)+' — '+names[t.winner]+' won'}));
 return {local:true,preview:false,roomName:'Local practice',matchId:v.matchId,phase:v.phase,localSeat:0,turn:a?.turn??null,dealer:v.dealer,handNumber:v.handNumber,target:v.target,trumpBroken:a?.broken??complete,players:names.map((name,i)=>({seat:i,name,avatar:i===0?prefs.avatar:avatars[[0,3,1,2][i]],status:i===0?'online':'computer',bid:a?.bids[i]??(complete?r?.bids[i]:null),tricks:a?.taken?.[i]??(complete?r?.taken[i]:0),count:a?.handCounts[i]??0})),hand:(a?.hand??[]).map(card),trick:(a?.current??[]).map(p=>({seat:p.seat,card:card(p.card)})),winner:null,teams:v.scores.map((score,i)=>({score,bags:v.bags[i]})),history,chat:[],legalCards:a?.legalPlays??[],legalBids:a?.legalBids??[],capabilities:complete?(v.canAdvance?['advance']:['rematch']):[],review:complete?r:null,retainedReview:r,summary:v.summary,tiedAtTarget:v.tiedAtTarget,event,preferences:prefs,difficulty:prefs.difficulty??'medium'};
}
export function manualSpadesOrder(hand,stored){
 const byId=new Map(hand.map(c=>[c.id,c])),ordered=[];
 for(const id of stored??[]){if(byId.has(id)){ordered.push(byId.get(id));byId.delete(id);}}
 return [...ordered,...byId.values()];
}
