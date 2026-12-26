// One worker and one outstanding decision per local match. Never fall back to UI-thread AI.
export function createWorkerPolicy(win=globalThis){
 const worker=new win.Worker(new URL('./potopoly-policy-classic.js',import.meta.url),{name:'potopoly-policy'});
 let serial=0,pending=null,closed=false;
 function settle(error,value){
  if(!pending)return;const p=pending;pending=null;win.clearTimeout(p.timer);
  if(error)p.reject(error);else p.resolve(value);
 }
 function close(reason=Error('WORKER_CANCELLED')){if(closed)return;closed=true;worker.terminate();settle(reason);}
 worker.addEventListener('message',({data})=>{if(!pending||data?.id!==pending.id)return;if(data.error){close(Error(data.error));return;}settle(null,data.intent);});
 worker.addEventListener('error',e=>{e.preventDefault();close(Error('WORKER_FAILED'+(e.message?': '+e.message.slice(0,120):'')));});
 worker.addEventListener('messageerror',()=>close(Error('WORKER_MESSAGE')));
 function decide(view,level){
  if(closed||pending)return Promise.reject(Error('WORKER_BUSY'));
  return new Promise((resolve,reject)=>{const id=++serial,timer=win.setTimeout(()=>close(Error('WORKER_TIMEOUT')),5000);pending={id,timer,resolve,reject};try{worker.postMessage({id,view,level});}catch(e){close(e);}});
 }
 return Object.freeze({decide,close,get pending(){return !!pending;}});
}
