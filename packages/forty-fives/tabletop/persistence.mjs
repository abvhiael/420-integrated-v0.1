import * as E from '../engine.mjs';
import {difficulties} from '../bot.mjs';
export const SAVE_KEY='bonggoggles:45s:match:v1';
export const SAVE_VERSION=1;
const fields=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
const uint=n=>Number.isInteger(n)&&n>=0&&n<=0xffffffff;
const require=(x,m)=>{if(!x)throw Error(m);};
// Accidental corruption detection, not authentication. Replay is the rules authority.
export function checksum(value){let h=2166136261;for(const c of JSON.stringify(value)){h=Math.imul(h^c.charCodeAt(0),16777619)>>>0;}return h.toString(16).padStart(8,'0');}
export function summarize(state){
 const counts=state.scores.map(()=>0),credits=counts.slice(),awards=counts.slice();
 state.tricks.forEach(t=>counts[state.teams[t.winner]]++);
 for(const e of state.ledger.filter(e=>e.hand===state.handNo))e.credited.forEach((v,i)=>{credits[i]+=v;awards[i]+=e.award[i]});
 const bonus=state.config.options.scoring==='trick-bonus'?E.highestTrump(state.tricks,state.trump,state.teams):null;
 return {hand:state.handNo,counts,credits,awards,bonus,scores:[...state.scores],winners:[...state.winners]};
}
export function restoreReplay(record){
 let state=E.createGame(record.config),history=[];
 // Validate the complete versioned replay before extracting summaries.
 const expected=E.replay(record);
 for(const a of record.actions){state=E.dispatch(state,a);if(['hand-settlement','complete'].includes(state.phase))history.push(summarize(state));}
 require(JSON.stringify(state)===JSON.stringify(expected),'Replay mismatch');
 return {state,history};
}
function validStage(state,stage){
 if(stage==='dealing')return state.events.some(e=>e.type==='dealt');
 if(stage==='hold')return state.events.some(e=>e.type==='trick');
 if(stage==='human'||stage==='bot')return ['rob','trick'].includes(state.phase)&&((stage==='human')===(state.active===0));
 if(stage==='hand-summary')return state.phase==='hand-settlement';
 if(stage==='game-summary'||stage==='finished')return state.phase==='complete';
 return false;
}
export function encodeSave({state,stage,difficulty,botSeed,preferences}){
 require(validStage(state,stage),'Invalid saved stage');
 require(difficulties.includes(difficulty)&&uint(botSeed),'Invalid bot settings');
 const payload={version:1,profile:state.profile,replay:E.exportReplay(state),stage,difficulty,botSeed,preferences};
 return JSON.stringify({...payload,checksum:checksum(payload)});
}
export function decodeSave(raw){
 require(typeof raw==='string'&&raw.length<=4*1024*1024,'Invalid save size');
 let data=JSON.parse(raw);
 // Legacy portable version 0 was a replay-only envelope with presentation options.
 // It resumes at a stable boundary rather than repeating an animation.
 if(data?.version===0){
  require(fields(data,['version','replay','difficulty','botSeed','preferences']),'Invalid legacy save');
  let {state}=restoreReplay(data.replay);
  require(state.handNo>0,'No dealt match');
  if(state.phase==='deal')state=E.dispatch(state,E.legalActions(state)[0]);
  const stage=state.phase==='complete'?'game-summary':state.phase==='hand-settlement'?'hand-summary':state.events.some(e=>e.type==='dealt')?'dealing':state.active===0?'human':'bot';
  data=JSON.parse(encodeSave({...data,state,stage}));
 }
 require(fields(data,['version','profile','replay','stage','difficulty','botSeed','preferences','checksum'])&&data.version===1&&data.profile==='45s-atlantic-v1','Unsupported save schema');
 const {checksum:check,...payload}=data;
 require(check===checksum(payload),'Save checksum mismatch');
 require(difficulties.includes(data.difficulty)&&uint(data.botSeed),'Invalid saved bot settings');
 require(data.preferences&&typeof data.preferences==='object'&&!Array.isArray(data.preferences),'Invalid saved preferences');
 const {state,history}=restoreReplay(data.replay);
 require(validStage(state,data.stage),'Invalid saved stage');
 return {state,history,stage:data.stage,difficulty:data.difficulty,botSeed:data.botSeed,preferences:data.preferences};
}
export function readSave(storage){const raw=storage.getItem(SAVE_KEY);return raw===null?null:decodeSave(raw);}
export function writeSave(storage,checkpoint){storage.setItem(SAVE_KEY,encodeSave(checkpoint));}
export function clearSave(storage){storage.removeItem(SAVE_KEY);}
