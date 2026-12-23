// Native-only bridge: the OS vault binds each record to the verified
// SmokeSignals subject, not a subject supplied by JavaScript. No token API.
const ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function nativeAvailable(){return location.origin==="https://smokesignals.420integrated.org"&&Boolean(window.SmokeNative?.postMessage||window.webkit?.messageHandlers?.smokeNative);}
const pending=new Map();
let installed=false;
function install(){if(installed||!window.SmokeNative)return;installed=true;window.SmokeNative.onmessage=e=>{try{const r=JSON.parse(e.data);const fn=pending.get(r.id);if(fn){pending.delete(r.id);fn(r);}}catch{}};}
async function call(op,value){
 if(!nativeAvailable())throw Error("Native secure storage unavailable");
 const id=crypto.randomUUID(),payload={id,op,...(value===undefined?{}:{value})};
 let result;
 if(window.webkit?.messageHandlers?.smokeNative)result=await window.webkit.messageHandlers.smokeNative.postMessage(payload);
 else{install();result=await new Promise((resolve,reject)=>{const timeout=setTimeout(()=>{pending.delete(id);reject(Error("Native storage unavailable"));},4000);pending.set(id,r=>{clearTimeout(timeout);resolve(r);});window.SmokeNative.postMessage(JSON.stringify(payload));});}
 if(typeof result==="string")result=JSON.parse(result);if(!result||result.id!==id||result.ok!==true)throw Error("Native storage unavailable");return result.value;
}
export function parsePending(raw){
 if(typeof raw!=="string"||raw.length>24000)return null;try{const v=JSON.parse(raw);if(!v||!ID.test(v.commandId)||!["create","edit","publish","schedule","unschedule","delete"].includes(v.action))return null;return v;}catch{return null;}
}
export const pendingCommand=async()=>parsePending(await call("pending-get"));
export async function savePending(v){if(!parsePending(JSON.stringify(v)))throw Error("Invalid pending command");await call("pending-set",JSON.stringify(v));}
export async function clearPending(){await call("pending-clear");}
export async function loadComposer(){const raw=await call("draft-get");if(typeof raw!=="string"||raw.length>24000)return null;try{const v=JSON.parse(raw);if(!v||typeof v.route!=="string"||!Array.isArray(v.parts)||v.parts.length<1||v.parts.length>12||v.parts.some(x=>typeof x!=="string"||Array.from(x).length>420)||!["private","followers","public"].includes(v.audience))return null;return v;}catch{return null;}}
export async function storeComposer(v){await call("draft-set",JSON.stringify(v));}
export async function clearComposer(){await call("draft-clear");}
