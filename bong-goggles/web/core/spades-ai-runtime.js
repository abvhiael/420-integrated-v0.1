// Only a whitelisted seat-local projection crosses the worker boundary.
import {spadesAIInput,decideSpadesAI,SPADES_DIFFICULTIES} from './spades-ai.js';
export function createSpadesAIWorker(w=window){
 let worker=null,pending=null,sequence=0;
 function cancel(){if(pending){const p=pending;pending=null;w.clearTimeout(p.timer);worker?.terminate();worker=null;p.reject(Error('Computer turn cancelled'));}}
 function dispose(){cancel();worker?.terminate();worker=null;}
 function decide(view,seat,level){
  if(pending)throw Error('Computer already thinking');
  if(!SPADES_DIFFICULTIES.includes(level))throw Error('Unknown computer difficulty');
  const input=spadesAIInput(view,seat);
  if(typeof w.Worker!=='function'){
   if(level==='hard')return Promise.reject(Error('Hard difficulty requires browser worker support'));
   return Promise.resolve(decideSpadesAI(input,level));
  }
  return new Promise((resolve,reject)=>{
   try{
    if(!worker)worker=new w.Worker(new URL('/games/spades/play/ai/spades-ai-worker.js',w.location.href),{type:'module'});
    const id=++sequence;
    const fail=message=>{const p=pending;if(!p||p.id!==id)return;pending=null;w.clearTimeout(p.timer);worker?.terminate();worker=null;reject(Error(message));};
    const timer=w.setTimeout(()=>fail('Computer decision exceeded 5-second limit'),5000);
    pending={id,timer,reject};
    worker.onerror=e=>fail('Computer worker unavailable: '+(e.message||'module load failed')+'; reload to resume');
    worker.onmessage=e=>{
     if(!pending||pending.id!==id||e.data?.id!==id)return;
     if(e.data.error){fail(e.data.error);return;}
     const result=e.data.result,c=result?.command;
     if(!c||c.seat!==seat||c.type!==(input.phase==='bidding'?'bid':'play')||!input.legal.includes(c.type==='bid'?c.bid:c.card)||result.diagnostics?.level!==level){fail('Invalid computer worker result');return;}
     w.clearTimeout(timer);pending=null;resolve(result);
    };
    worker.postMessage({id,input,level});
   }catch(e){cancel();reject(e);}
  });
 }
 return Object.freeze({decide,cancel,dispose});
}
