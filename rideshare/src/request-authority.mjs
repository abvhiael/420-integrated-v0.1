import {AsyncLocalStorage} from 'node:async_hooks';
import {AuthError,samePrincipal} from './auth.mjs';
const deny=()=>{throw new AuthError('SESSION_BINDING_MISMATCH',403)};
const identityKeys=['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'];
/** One protected request retains its exact authorization snapshots in memory.
 * Reauthorize through the real owners at every durable transaction boundary,
 * including direct pool writes; do not persist credentials or grant caches. */
export function createRequestAuthority(authenticator,pool){
 const context=new AsyncLocalStorage();
 async function verify(required=false){
  const state=context.getStore();if(!state)return;
  if(state.grants.size===0){if(required)deny();return}
  for(const {token,permission,principal} of state.grants.values()){
   const fresh=await authenticator.authorize(token,permission);
   if(!samePrincipal(fresh,principal))deny();
  }
 }
 const auth=Object.freeze({async authorize(token,permission){
  const principal=await authenticator.authorize(token,permission),state=context.getStore();
  if(state){
   if(state.principal&&identityKeys.some(k=>state.principal[k]!==principal[k]))deny();
   state.principal??=principal;
   const key=permission.action+'\x00'+permission.resource,prior=state.grants.get(key);
   if(prior&&(!samePrincipal(principal,prior.principal)||token!==prior.token))deny();
   if(!prior){if(state.grants.size>=32)deny();state.grants.set(key,{token,permission:Object.freeze({...permission}),principal})}
  }
  return principal;
 }});
 const wrapped=Object.freeze({
  async connect(){
   const client=await pool.connect();
   if(!context.getStore())return client;
   let active=false,readOnly=false;
   return Object.freeze({release:client.release.bind(client),async query(...args){
    const sql=typeof args[0]==='string'?args[0]:args[0]?.text;
    if(typeof sql!=='string')deny();
    const command=sql.trim().replace(/;$/,'').toUpperCase();
    if(/^BEGIN(?: |$)/.test(command)){active=true;readOnly=/\bREAD ONLY\b/.test(command)}
    if(command==='COMMIT'&&active){
     await verify(!readOnly);
     const result=await client.query(...args);active=false;return result;
    }
    if(command==='ROLLBACK')active=false;
    return client.query(...args);
   }});
  },
  async query(...args){
   const state=context.getStore();
   if(!state)return pool.query(...args);
   const db=await pool.connect();
   try{
    // Reads before the first permission check cannot produce durable writes.
    await db.query(state.grants.size?'BEGIN':'BEGIN READ ONLY');
    await verify();
    const result=await db.query(...args);
    await verify();
    await db.query('COMMIT');return result;
   }catch(e){try{await db.query('ROLLBACK')}catch{}throw e}finally{db.release()}
  }
 });
 return Object.freeze({authenticator:auth,pool:wrapped,verify,run:work=>context.run({principal:null,grants:new Map()},work)});
}
