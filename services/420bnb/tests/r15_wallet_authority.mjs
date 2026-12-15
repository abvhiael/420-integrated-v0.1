// Local qualification only. Never import into a deployed frontend.
import {createInterface} from 'node:readline';
import {webcrypto} from 'node:crypto';
import {createExtensionApprovalController420} from '../../../wallet/web/core/extension-approval-controller.js';
import {OriginPermissionStore420} from '../../../wallet/web/core/extension-permissions.js';
import {quoteExtensionEoa420} from '../../../wallet/web/core/extension-eoa-preflight.js';
import {encryptVault420} from '../../../wallet/extension/core/vault.js';
import {signExtensionEoa420,signExtensionEoaMessage420} from '../../../wallet/extension/core/eoa-local-signer.js';
if(process.env.R15_DISPOSABLE_DATABASE!=='yes'||process.env.BNB_ENV==='production')throw Error('Disposable qualification required');
if(!globalThis.crypto)Object.defineProperty(globalThis,'crypto',{value:webcrypto});
const lines=createInterface({input:process.stdin,crlfDelay:Infinity});
const iterator=lines[Symbol.asyncIterator]();
const emit=x=>process.stdout.write(JSON.stringify(x)+'\n');
const read=async()=>{const v=await iterator.next();if(v.done)throw Error('Qualification pipe closed');return JSON.parse(v.value);};
const init=await read();
const account=init.account.toLowerCase(),origin=init.origin,chainId=init.chainId;
const password='disposable-r15-wallet-authority-only';
const vaultRecord=await encryptVault420({schema:'420-wallet-secret-payload-v1',wallets:[{
 id:'1'.repeat(32),type:'private-key',privateKey:init.key,accounts:[{index:0,address:account,label:'Disposable EVM fixture'}]
}]},password);
delete init.key;
let rpcQueue=Promise.resolve();
const provider={request(method,params=[]){
 const task=rpcQueue.then(async()=>{emit({rpc:{method,params}});const r=await read();if(r.error)throw Error(r.error);return r.result;});
 rpcQueue=task.catch(()=>{});return task;
}};
let storage={};
const permissionStore=new OriginPermissionStore420({get:async k=>({[k]:storage[k]}),set:async values=>{Object.assign(storage,values);}});
const approve=createExtensionApprovalController420({
 permissionStore,getAvailableAccounts:async()=>[account],
 // Automate the explicit approval gesture only; actual review and signing modules run.
 promptApproval:async()=>({approved:true,accounts:[account]}),
 executeApprovedRequest:async(request,context)=>{
  if(context.accounts.length!==1||context.accounts[0]!==account)throw Error('Unapproved Wallet account');
  if(BigInt(await provider.request('eth_chainId'))!==BigInt(chainId))throw Error('Wallet chain changed');
  if(request.method==='personal_sign')return signExtensionEoaMessage420({
   vaultRecord,password,account,method:request.method,params:request.params,chainId
  });
  if(request.method!=='eth_sendTransaction')throw Error('Unsupported qualification operation');
  const tx=request.params[0];
  if(tx.from.toLowerCase()!==account||BigInt(tx.chainId)!==BigInt(chainId))throw Error('Wrong account or chain');
  const quote=await quoteExtensionEoa420(provider,{chainId,from:account,transaction:tx,choice:{level:'standard'}});
  const signed=await signExtensionEoa420({vaultRecord,password,account,chainId,transaction:{...tx,...quote}});
  const fresh=await quoteExtensionEoa420(provider,{chainId,from:account,transaction:tx,choice:{level:'standard'}});
  for(const key of ['blockHash','nonce','gasLimit','maxFeePerGas','maxPriorityFeePerGas'])
   if(quote[key]!==fresh[key])throw Error('Wallet preflight changed before broadcast');
  const hash=await provider.request('eth_sendRawTransaction',[signed.raw]);
  if(hash.toLowerCase()!==signed.hash)throw Error('Raw broadcast hash mismatch');
  return hash;
 }
});
emit({ready:true});
while(true){
 let request;try{request=await read();}catch{break;}
 try{
  const result=['eth_requestAccounts','eth_accounts','personal_sign','eth_sendTransaction'].includes(request.method)
   ?await approve(request,{origin,chainId}):await provider.request(request.method,request.params||[]);
  emit({result});
 }catch(e){emit({error:{code:Number.isInteger(e.code)?e.code:-32603,message:e.message}});}
}
