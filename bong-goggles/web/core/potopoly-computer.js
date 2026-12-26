// Trusted local controller boundary. The policy never receives the full snapshot or the dice source.
import {newGame,restoreGame,applyCommand} from './potopoly-engine.js';
import {actingSeat,publicBotView,createPotopolyPolicy,DIFFICULTIES} from './potopoly-bot.js';
export function createComputerDriver(levels,rollDice){
 if(!Array.isArray(levels)||levels.length<2||levels.length>6||levels.some(x=>x!==null&&!DIFFICULTIES.includes(x))||typeof rollDice!=='function')throw Error('COMPUTER_CONFIG');
 levels=[...levels];
 let matchId=null,policies=[],lastSeq=-1;
 const reset=id=>{matchId=id;policies=levels.map(x=>x===null?null:createPotopolyPolicy(x));lastSeq=-1;};
 function step(snapshot){
  const s=restoreGame(snapshot);if(s.players.length!==levels.length)throw Error('COMPUTER_SEATS');
  if(s.matchId!==matchId)reset(s.matchId);
  if(s.seq<=lastSeq)throw Error('COMPUTER_STALE');
  const actor=actingSeat(s);if(actor<0)return {status:'complete',winner:s.winner};
  const policy=policies[actor];if(!policy)return {status:'human',actor};
  const intent=policy.decide(publicBotView(s,actor));
  const command={...intent,actor,matchId:s.matchId,seq:s.seq};
  if(intent.kind==='roll'){const dice=rollDice();if(!Array.isArray(dice)||dice.length!==2||!dice.every(n=>Number.isInteger(n)&&n>=1&&n<=6))throw Error('COMPUTER_DICE');[command.d1,command.d2]=dice;}
  const next=applyCommand(s,command);lastSeq=s.seq;
  return {status:'committed',command,state:next};
 }
 return Object.freeze({step});
}
export function createLocalComputerMatch(levels,{seed,matchId,rollDice}){
 let state=newGame(levels.length,seed,matchId);
 const driver=createComputerDriver(levels,rollDice);
 return Object.freeze({get snapshot(){return structuredClone(state);},step(){const result=driver.step(state);if(result.status==='committed')state=result.state;return {...result,...(result.state?{state:structuredClone(state)}:{})};}});
}
