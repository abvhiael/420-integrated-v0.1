import {create,apply,replay,placement,confirmationPlacement,classifyTerritory} from './go-engine.js';
import {chooseGoPhase,GO_BOT_LEVELS} from './go-bot.js';
import {validateGoSetup,gameConfig} from './go-session.js';
// Every move, including scoring and hypothetical confirmation, is applied
// by the canonical engine in this dedicated worker. No UI-thread solver.
let state=null,level='easy',human=1,seed=0,anchor=null;
function elapsed(){return anchor===null?0:Math.max(0,Math.min(86400000,Date.now()-anchor))}
function expired(){return state.phase==='active'&&state.clock>0&&elapsed()>=state.remaining[state.turn-1]}
function commit(action){const active=state.phase==='active';if(active&&state.clock&&expired())action={type:'timeout',actor:state.turn,elapsed:elapsed()};else if(active&&state.clock&&['place','pass'].includes(action.type))action={...action,elapsed:elapsed()};state=apply(state,action);anchor=state.phase==='active'&&state.clock?Date.now():null;}
function tick(){if(expired())commit({type:'timeout',actor:state.turn,elapsed:elapsed()})}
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
 const humanCanAct=s.phase==='active'||s.phase==='confirmation'?turn===human:s.phase==='scoring'||s.phase==='cycle';
 if(humanCanAct&&(s.phase==='active'||s.phase==='confirmation'))for(let p=0;p<361;p++)if(!board[p])try{if(s.phase==='active')placement(s,p);else confirmationPlacement(board,human,p,s.confirmationBans[human-1]);legal.push(p)}catch{}
 let status=s.phase==='finished'?(s.winner?colors[s.winner]+' wins':'No winner')+' · '+s.reason:s.phase==='scoring'?'Scoring · agree on dead groups and seki':s.phase==='cycle'?'Repetition · agree no result or resume':s.phase==='confirmation'?'Hypothetical confirmation · '+colors[turn]:colors[turn]+' to place';
 const scoring=s.phase==='scoring'||s.phase==='finished'&&s.reason==='score',territory=scoring?classifyTerritory(s):null;
 return {territory:territory?.cells,removed:territory?.removed,stones:board.map(c=>colors[c]||null),turn:colors[turn]||'',phase:s.phase,status,captures:{Black:s.captures[0],White:s.captures[1]},move:s.history.length,last:s.history.at(-1)?.point??null,legal,clocks:{Black:'Untimed',White:'Untimed'},komi:String(s.komi/2),humanCanAct,botDue:nextBot(),accepted:s.accepted.slice(),dead:s.dead.slice(),seki:s.seki.slice(),scores:s.phase==='scoring'?classifyTerritory(s).scores:s.scores.slice(),history:s.history,confirmationBans:s.confirmationBans[human-1],anchor,remaining:s.remaining.slice(),activeColor:s.turn,clock:s.clock,winner:s.winner,reason:s.reason,handicap:s.handicap};
}
self.onmessage=e=>{const {id,type}=e.data??{};try{
 if(type==='start'){const config=validateGoSetup({...e.data,handicap:e.data.handicap??0,clock:e.data.clock??0,bestOf:e.data.bestOf??1});level=config.level;human=config.human;seed=config.seed;const past=e.data.priorResults??[];if(!Array.isArray(past)||past.length>=config.bestOf)throw Error('Invalid prior results');for(const r of past){const old=replay(gameConfig(config),r.history);if(old.phase!=='finished'||old.winner!==r.winner||old.reason!==r.reason||JSON.stringify(old.scores)!==JSON.stringify(r.scores))throw Error('Saved round result does not match canonical journal')}state=replay(gameConfig(config),e.data.history??[]);const a=e.data.anchor;anchor=state.phase==='active'&&state.clock?(Number.isSafeInteger(a)&&a>=0?Math.min(a,Date.now()):Date.now()):null;tick()}
 else if(type==='computer'){if(!nextBot())throw Error('No computer turn');if(expired())tick();else{const action=chooseGoPhase(state,3-human,level,seed);if(!action)throw Error('No computer decision');commit(action)}}
 else if(type==='human'){if(!state||state.phase==='finished'||e.data.action?.actor!==human)throw Error('Invalid human action');commit(e.data.action)}
 else if(type==='tick'){if(!state)throw Error('No game');tick()}
 else throw Error('Unknown request');
 self.postMessage({id,view:project()});
 }catch(err){self.postMessage({id,error:String(err?.message??err)})}};
