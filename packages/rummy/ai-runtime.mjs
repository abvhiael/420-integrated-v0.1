import {fallback,legalChoice,viableActions,LEVELS} from './ai.mjs';
// One isolated worker per decision, terminated on result, timeout or cancellation.
export class DecisionRunner{
 #active=null;#serial=0;#factory;#timeout;
 constructor({workerFactory=()=>new Worker(new URL('./ai-worker.mjs',import.meta.url),{type:'module'}),timeoutMs=900}={}){this.#factory=workerFactory;this.#timeout=Math.max(25,Math.min(3000,timeoutMs))}
 cancel(){this.#active?.finish(null,'cancelled')}
 run(observation,level,seed){
 this.cancel();if(!LEVELS.includes(level))throw Error('INVALID_DIFFICULTY');
 const id=++this.#serial;return new Promise(resolve=>{let worker,timer,settled=false;const finish=(action,reason)=>{if(settled)return;settled=true;clearTimeout(timer);worker?.terminate();if(this.#active?.id===id)this.#active=null;resolve({action:reason==='cancelled'?null:legalChoice(viableActions(observation),action)??fallback(observation),reason})};this.#active={id,finish};try{worker=this.#factory();worker.onmessage=e=>{if(e.data?.id!==id)return;const action=legalChoice(viableActions(observation),e.data.action);finish(action,action?'worker':'invalid-worker')};worker.onerror=()=>finish(null,'worker-error');worker.onmessageerror=()=>finish(null,'worker-error');timer=setTimeout(()=>finish(null,'timeout'),this.#timeout);worker.postMessage({id,observation,level,seed})}catch{finish(null,'unavailable')}})
 }
}
