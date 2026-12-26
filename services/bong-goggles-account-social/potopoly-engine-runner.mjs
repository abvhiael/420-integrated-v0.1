// Trusted server bridge; deploy with the exact canonical engine and rules, never client-supplied source.
import {readFileSync} from 'node:fs';
import {randomInt} from 'node:crypto';
import {newGame,restoreGame,applyCommand} from '../../bong-goggles/web/core/potopoly-engine.js';
import {actingSeat,publicBotView,createPotopolyPolicy} from '../../bong-goggles/web/core/potopoly-bot.js';
import {outcome,roundsAfter,availableActions,managementOptions,tradeOptions} from '../../bong-goggles/web/core/potopoly-local.js';
const fields={bid:['amount'],mortgage:['space'],unmortgage:['space'],develop:['space'],'sell-development':['space'],'use-release':['card'],'offer-trade':['other','give','take','giveCash','takeCash','giveCards','takeCards']};
function project(s,mode,rounds){
 const result=outcome(s,mode,rounds),actor=result?-1:actingSeat(s);
 const {decks,releaseOwners,payments,...visible}=s;
 return {state:visible,actor,result,rounds,actions:actor<0?[]:availableActions(s),management:actor<0?[]:managementOptions(s,actor),tradeOptions:s.players.map((_,i)=>tradeOptions(s,i)),held:releaseOwners.map((owner,i)=>({owner,card:[5,22][i]}))};
}
function fallback(s){
 if(s.trade.from>=0)return {kind:'cancel-trade'};
 if(s.phase==='auction')return {kind:'pass'};
 if(s.phase==='buy')return {kind:'auction'};
 if(s.phase==='card')return {kind:'draw-card'};
 if(s.phase==='end')return {kind:'end'};
 if(s.phase==='debt'){const i=actingSeat(s);if(s.players[i].cash>=s.debt.amount)return {kind:'settle'};const a=managementOptions(s,i).find(a=>a.kind==='mortgage'||a.kind==='sell-development');return a?{kind:a.kind,space:a.space}:{kind:'bankrupt'};}
 return {kind:'roll'};
}
function run(x){
 if(x.op==='probe')return {ok:true};
 if(!['Classic','Quick Hit'].includes(x.mode))throw Error('MODE');
 let s,rounds=x.rounds??0,command=null,management=x.management??0,offered=x.offered??false;
 if(x.op==='new'){s=newGame(x.count,randomInt(1,0x100000000),x.matchId);rounds=0;management=0;offered=false;}
 else{
  const before=restoreGame(x.state);
  const actor=actingSeat(before);if(outcome(before,x.mode,rounds)||actor<0||actor!==x.actor)throw Error('ACTOR');
  let intent;
  if(x.op==='human'){
   intent=x.intent;if(!intent||typeof intent.kind!=='string'||!['roll','buy','auction','bid','pass','draw-card','end','settle','bankrupt','bail','use-release','mortgage','unmortgage','develop','sell-development','offer-trade','accept-trade','cancel-trade'].includes(intent.kind))throw Error('INTENT');
   if(Object.keys(intent).some(k=>k!=='kind'&&!(fields[intent.kind]??[]).includes(k)))throw Error('FIELDS');
  }else if(x.op==='worker'){
   intent=x.level?createPotopolyPolicy(x.level).decide(publicBotView(before)):fallback(before);
   if(before.phase==='roll'&&(['develop','unmortgage','offer-trade'].includes(intent.kind))&&(management>=4||intent.kind==='offer-trade'&&offered))intent={kind:'roll'};
   if(['develop','unmortgage','offer-trade'].includes(intent.kind))management++;
   if(intent.kind==='offer-trade')offered=true;
  }else throw Error('OP');
  command={kind:intent.kind,actor,matchId:before.matchId,seq:before.seq};
  for(const k of fields[intent.kind]??[])if(Object.hasOwn(intent,k))command[k]=intent[k];
  if(command.kind==='roll'){command.d1=randomInt(1,7);command.d2=randomInt(1,7);}
  s=applyCommand(before,command);rounds=roundsAfter(before,s,rounds);
  if(s.round!==before.round){management=0;offered=false;}
 }
 return {ok:true,state:s,command,management,offered,view:project(s,x.mode,rounds)};
}
try{const input=JSON.parse(readFileSync(0,'utf8'));process.stdout.write(JSON.stringify(run(input)));}catch(e){process.stdout.write(JSON.stringify({ok:false,error:String(e.message).slice(0,100)}));}
