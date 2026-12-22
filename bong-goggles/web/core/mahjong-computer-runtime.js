import {fallbackAction} from './mahjong-computer.js';
import {canonicalEngineJSON} from './mahjong-parity.js';
// One bounded request at a time. Timeout, crash, invalid response or unsupported
// workers select a legal fallback; cancellation never executes a stale command.
export function createComputerWorker({makeWorker=()=>new Worker(new URL('./mahjong-computer-worker.js',import.meta.url),{type:'module'}),timeout=1500}={}){
 let worker=null,seq=0,pending=null;
 function stop(){worker?.terminate();worker=null;}
 function cancel(){if(pending){const p=pending;pending=null;clearTimeout(p.timer);p.resolve(null);}stop();}
 function decide(observation,difficulty,seed){cancel();return new Promise(resolve=>{
  const id=++seq,legal=observation.actions.map(x=>x.command);
  function finish(command,failed=false){if(pending?.id!==id)return;clearTimeout(pending.timer);pending=null;let valid=false;try{valid=legal.some(x=>canonicalEngineJSON(x)===canonicalEngineJSON(command));}catch{}stop();resolve(valid&&!failed?command:fallbackAction(observation));}
  pending={id,resolve,timer:setTimeout(()=>finish(null,true),timeout)};
  try{worker=makeWorker();worker.onmessage=e=>{if(e.data?.id===id)finish(e.data.command);};worker.onerror=e=>{e.preventDefault?.();finish(null,true);};worker.onmessageerror=()=>finish(null,true);worker.postMessage({id,observation,difficulty,seed});}catch{finish(null,true);}
 });}
 return {decide,cancel};
}
