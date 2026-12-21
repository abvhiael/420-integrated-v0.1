// The sole operational mobile session. Credential never comes from a URL or UI.
import {validateStatus} from './session-controller.mjs';
const opaque=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{43}$/.test(x);
const roles=['rider','driver'];
const fields=['subject','accountId','sessionId','deviceId','recoveryEpoch','role'];
export function createOperationalSession({store,request,signIn,revoke,nonce,clock=()=>Math.floor(Date.now()/1000)}){
 if(!store?.read||!store?.write||!store?.clear||typeof request!=='function'||typeof signIn!=='function'||typeof revoke!=='function'||typeof nonce!=='function')throw Error('SESSION_CONFIGURATION');
 let generation=0,current=null,credential=null,active=false,inFlight=false;const listeners=new Set();
 const same=(a,b)=>!!a&&!!b&&fields.every(k=>a[k]===b[k]);
 const suspend=()=>{generation++;current=null;credential=null;active=false;for(const fn of listeners)fn()};
 const clear=async()=>{suspend();await store.clear()};
 async function verify(role,token,expected,epoch){
  const n=nonce();if(!opaque(token)||!roles.includes(role)||typeof n!=='string'||!n)throw Error('SESSION_UNAVAILABLE');
  const raw=await request({role,nonce:n},token);
  const s=validateStatus(raw,{now:clock(),expectedNonce:n,expectedAccount:expected?.accountId??raw?.accountId,expectedDevice:expected?.deviceId??raw?.deviceId});
  if(s.role!==role||expected&&!same(s,expected)||epoch!==generation)throw Error('SESSION_CHANGED');
  return s;
 }
 async function open(role,login){
  if(!roles.includes(role)||inFlight)throw Error('SESSION_UNAVAILABLE');inFlight=true;
  const epoch=++generation;current=null;credential=null;active=false;
  let token;
  try{
   const saved=login?null:await store.read();
   if(!login&&(!saved||saved.role!==role||!opaque(saved.token)))throw Error('REAUTHENTICATION_REQUIRED');
   token=login?await signIn():saved.token;
   const s=await verify(role,token,saved?.binding,epoch);
   await store.write({token,role,binding:Object.fromEntries(fields.map(k=>[k,s[k]]))});
   if(epoch!==generation){await store.clear();throw Error('SESSION_CHANGED')}
   current=s;credential=token;active=true;return s;
  }catch(e){if(epoch===generation){await clear();if(login&&opaque(token))try{await revoke(token)}catch{}}throw e}finally{inFlight=false}
 }
 return Object.freeze({
  signIn:role=>open(role,true),resume:role=>open(role,false),suspend,subscribeInvalidation(fn){listeners.add(fn);return ()=>listeners.delete(fn)},
  getStatus:()=>active&&current&&current.expiresAt>clock()?current:null,
  async accessToken(){if(!active||!credential)throw Error('SESSION_UNAVAILABLE');return credential},
  async withFreshRole(role,fn){
   if(inFlight||!active||current?.role!==role||typeof fn!=='function')throw Error('SESSION_UNAVAILABLE');
   inFlight=true;const epoch=generation,prior=current,token=credential;
   try{current=await verify(role,token,prior,epoch);const result=await fn(current);const after=await verify(role,token,prior,epoch);current=after;return result}
   catch(e){if(epoch===generation)suspend();throw e}finally{inFlight=false}
  },
  async logout(){const saved=await store.read().catch(()=>null);await clear();if(saved&&opaque(saved.token)){try{await revoke(saved.token)}catch{return {localErased:true,remoteRevoked:false}}}return {localErased:true,remoteRevoked:!!saved}},
  async recoverRole(){const saved=await store.read();return roles.includes(saved?.role)?saved.role:null}
 });
}
