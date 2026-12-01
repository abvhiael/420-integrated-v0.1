import {normalizeCheckersState} from './checkers-protocol.js';
import {localActions} from './checkers-local.js';
export const PRACTICE_KEY='bg.checkers.practice.v1';
const defaults=()=>({mode:'computer',difficulty:'medium',selection:'black',color:'black'});
const colors=['black','red'], selections=[...colors,'random'], difficulties=['easy','medium','hard'];
export function normalizePracticeConfig(c){
 if(!c||!['computer','local'].includes(c.mode)||!difficulties.includes(c.difficulty)||!selections.includes(c.selection)||!colors.includes(c.color))return null;
 return {mode:c.mode,difficulty:c.difficulty,selection:c.selection,color:c.color};
}
export function decodePractice(raw){
 if(typeof raw!=='string'||raw.length>20000)return null;
 try{
  const x=JSON.parse(raw),config=normalizePracticeConfig(x.config);
  if(x.version!==1||!config||typeof x.sound!=='boolean')return null;
  let game=null;
  if(x.game!==null){
   const g=x.game,s=normalizeCheckersState(g?.state);
   if(!s||!Number.isInteger(g.quiet)||g.quiet<0||g.quiet>80||!Array.isArray(g.history)||g.history.length>81||g.history.some(k=>typeof k!=='string'||!/^([.brBR]{64})(black|red)$/.test(k))||g.offer!==null)return null;
   const reason=g.reason;
   if(s.phase==='active'&&(reason!==null||g.quiet>=80||!localActions({state:s}).length))return null;
   if(s.phase==='finished'&&(!['no-legal-moves','threefold','quiet-limit','resignation','agreement'].includes(reason)||(['no-legal-moves','resignation'].includes(reason)!==(s.winner!==null))))return null;
   if(s.phase==='active'&&s.continuation===null&&g.history.at(-1)!==s.board.map(p=>p||'.').join('')+s.turn)return null;
   if(s.continuation!==null&&(g.quiet!==0||g.history.length!==0))return null;
   game={state:s,quiet:g.quiet,history:[...g.history],reason,offer:null};
  }
  const progress=x.achievementProgress;
  const achievementProgress=progress&&Number.isInteger(progress.captures)&&progress.captures>=0&&progress.captures<=12&&typeof progress.behind==='boolean'?{captures:progress.captures,behind:progress.behind,ids:[]}:null;
  return {config,sound:x.sound,game,...(achievementProgress?{achievementProgress}:{})};
 }catch{return null;}
}
export function createPracticeStore(win){
 return {load(){try{return decodePractice(win.localStorage.getItem(PRACTICE_KEY))??{config:defaults(),sound:false,game:null};}catch{return {config:defaults(),sound:false,game:null};}},
 save(value){try{win.localStorage.setItem(PRACTICE_KEY,JSON.stringify({version:1,...value}));return true;}catch{return false;}}};
}
export function rematchConfig(config,reverse=false){
 const color=reverse?(config.color==='black'?'red':'black'):config.color;
 return {...config,color,selection:config.selection==='random'?'random':color};
}
