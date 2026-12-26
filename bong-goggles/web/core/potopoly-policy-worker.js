// PT-14: only public observations cross this boundary. No private snapshot, dice or persistence.
import {createPotopolyPolicy,DIFFICULTIES} from './potopoly-bot.js';
const policies=new Map();
self.addEventListener('message',({data:m})=>{
 try{
  if(!Number.isSafeInteger(m.id)||!DIFFICULTIES.includes(m.level)||!Number.isInteger(m.view?.actor)||m.view.actor<0||m.view.actor>5)throw Error('WORKER_OBSERVATION');
  const key=m.view.actor;let policy=policies.get(key);
  if(!policy){policy=createPotopolyPolicy(m.level);policies.set(key,policy);}
  if(policy.level!==m.level)throw Error('WORKER_LEVEL');
  self.postMessage({id:m.id,intent:policy.decide(m.view)});
 }catch(e){self.postMessage({id:m?.id,error:String(e.message).slice(0,120)});}
});
