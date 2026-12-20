import {create,apply,replay,placement,confirmationPlacement,classifyTerritory} from './go-engine.js';
import {chooseGoPhase,GO_BOT_LEVELS} from './go-bot.js';
// Every move, including scoring and hypothetical confirmation, is applied
// by the canonical engine in this dedicated worker. No UI-thread solver.
let state=null,level='easy',human=1,seed=0;
const colors=['','Black','White'];
function nextBot(){
 if(!state||state.phase==='finished')return false;const bot=3-human;
 if(state.phase==='active')return state.turn===bot;
 if(state.phase==='confirmation')return state.confirmationTurn===bot;
 return (state.phase==='scoring'||state.phase==='cycle')&&!state.accepted[bot-1];
}
function project(){
 const s=state,board=s.phase==='confirmation'?s.confirmation:s.board,legal=[];
 const turn=s.phase==='confirmation'?s.confirmationTurn:s.turn;
 const humanCanAct=s.phase==='active'||s.phase==='confirmation'?turn===human:s.phase==='scoring'||s.phase==='cycle'?!s.accepted[human-1]:false;
 if(humanCanAct&&(s.phase==='active'||s.phase==='confirmation'))for(let p=0;p<361;p++)if(!board[p])try{if(s.phase==='active')placement(s,p);else confirmationPlacement(board,human,p,s.confirmationBans[human-1]);legal.push(p)}catch{}
 let status=s.phase==='finished'?(s.winner?colors[s.winner]+' wins':'No winner')+' · '+s.reason:s.phase==='scoring'?'Scoring · agree on dead groups and seki':s.phase==='cycle'?'Repetition · agree no result or resume':s.phase==='confirmation'?'Hypothetical confirmation · '+colors[turn]:colors[turn]+' to place';
 return {stones:board.map(c=>colors[c]||null),turn:colors[turn]||'',phase:s.phase,status,captures:{Black:s.captures[0],White:s.captures[1]},move:s.history.length,last:s.history.at(-1)?.point??null,legal,clocks:{Black:'Untimed',White:'Untimed'},komi:String(s.komi/2),humanCanAct,botDue:nextBot(),accepted:s.accepted.slice(),dead:s.dead.slice(),seki:s.seki.slice(),scores:s.phase==='scoring'?classifyTerritory(s).scores:s.scores.slice(),history:s.history,confirmationBans:s.confirmationBans[human-1]};
}
self.onmessage=e=>{const {id,type}=e.data??{};try{
 if(type==='start'){const config=e.data;if(!Object.hasOwn(GO_BOT_LEVELS,config.level)||![1,2].includes(config.human)||!Number.isSafeInteger(config.seed))throw Error('Invalid configuration');level=config.level;human=config.human;seed=config.seed>>>0;state=config.history?replay({},config.history):create()}
 else if(type==='computer'){if(!nextBot())throw Error('No computer turn');const action=chooseGoPhase(state,3-human,level,seed);if(!action)throw Error('No computer decision');state=apply(state,action)}
 else if(type==='human'){if(!state||state.phase==='finished'||e.data.action?.actor!==human)throw Error('Invalid human action');state=apply(state,e.data.action)}
 else throw Error('Unknown request');
 self.postMessage({id,view:project()});
 }catch(err){self.postMessage({id,error:String(err?.message??err)})}};
