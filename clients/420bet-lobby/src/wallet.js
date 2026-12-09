// EIP-1193 identity adapter. Never signs or broadcasts wagers.
export const addressPattern=/^0x[0-9a-fA-F]{40}$/;
export function normalizeAccount(value){return typeof value==='string'&&addressPattern.test(value)?value.toLowerCase():null;}
export function normalizeChain(value){if(typeof value!=='string'||!/^0x[0-9a-fA-F]+$/.test(value))return null;const n=Number.parseInt(value,16);return Number.isSafeInteger(n)&&n>0?n:null;}
export function validateHistoryEndpoint(value){if(typeof value!=='string'||!value.startsWith('/')||value.startsWith('//')||/[\\\r\n?#]/.test(value))return null;try{const u=new URL(value,'https://local.invalid');return u.origin==='https://local.invalid'&&u.pathname===value?value:null;}catch{return null}}
const historyHash = /^0x[0-9a-f]{64}$/;
const historyHeight = /^(0|[1-9][0-9]{0,77})$/;

export function parseHistory(payload, account, chainId, gameId) {
 if (!Array.isArray(payload) || payload.length > 100) throw Error('Invalid history response');
 let snapshot;
 const positions = new Set();
 return payload.map(item => {
  if (!item || normalizeAccount(item.account) !== account || item.chainId !== chainId || item.gameId !== gameId
      || item.status !== 'confirmed' || !['accepted', 'settled'].includes(item.event)
      || ![item.hash,item.wagerId,item.gameVersionId,item.blockHash,item.genesisHash,item.checkpoint?.hash]
        .every(value => typeof value === 'string' && historyHash.test(value))
      || !normalizeAccount(item.emitter) || !Number.isSafeInteger(item.logIndex) || item.logIndex < 0
      || !Number.isSafeInteger(item.timestamp) || item.timestamp < 0
      || typeof item.blockNumber !== 'string' || !historyHeight.test(item.blockNumber)
      || typeof item.checkpoint.number !== 'string' || !historyHeight.test(item.checkpoint.number)
      || BigInt(item.blockNumber) > BigInt(item.checkpoint.number)
      || (item.blockNumber === item.checkpoint.number && item.blockHash !== item.checkpoint.hash)) {
   throw Error('Invalid history record');
  }
  const key = [item.genesisHash,item.checkpoint.number,item.checkpoint.hash].join(':');
  const position = item.blockHash + ':' + item.hash + ':' + item.logIndex;
  if ((snapshot && snapshot !== key) || positions.has(position)) throw Error('Mixed or duplicate history provenance');
  snapshot = key;
  positions.add(position);
  return {hash:item.hash,status:item.status,game:gameId+' · '+item.event,gameId,timestamp:item.timestamp};
 });
}
export class WalletIdentity{
 constructor(provider,onChange=()=>{}){this.provider=provider;this.onChange=onChange;this.account=null;this.chainId=null;this.generation=0;this.disposed=false;this.connected=false;this.accountListener=()=>{if(this.connected)void this.refresh();};this.chainListener=()=>{if(this.connected)void this.refresh();};this.disconnectListener=()=>{this.generation++;this.connected=false;this.reset();};if(provider?.on){provider.on('accountsChanged',this.accountListener);provider.on('chainChanged',this.chainListener);provider.on('disconnect',this.disconnectListener);}}
 publish(){if(!this.disposed)this.onChange({account:this.account,chainId:this.chainId});}
 reset(){this.account=null;this.chainId=null;this.publish();}
 async refresh(){const generation=++this.generation;this.reset();if(!this.provider?.request)return;try{const [accounts,chain]=await Promise.all([this.provider.request({method:'eth_accounts'}),this.provider.request({method:'eth_chainId'})]);if(this.disposed||generation!==this.generation)return;this.account=Array.isArray(accounts)?normalizeAccount(accounts[0]):null;this.chainId=normalizeChain(chain);this.publish();}catch{if(!this.disposed&&generation===this.generation)this.reset();}}
 async connect(){if(!this.provider?.request)throw Error('No EIP-1193 wallet');const generation=++this.generation;this.reset();try{const accounts=await this.provider.request({method:'eth_requestAccounts'});if(this.disposed||generation!==this.generation)return;const chain=await this.provider.request({method:'eth_chainId'});if(this.disposed||generation!==this.generation)return;this.account=Array.isArray(accounts)?normalizeAccount(accounts[0]):null;this.chainId=normalizeChain(chain);this.connected=Boolean(this.account&&this.chainId);this.publish();}catch(e){this.connected=false;if(!this.disposed&&generation===this.generation)this.reset();throw e;}}
 dispose(){this.disposed=true;this.connected=false;this.generation++;for(const [event,fn] of [['accountsChanged',this.accountListener],['chainChanged',this.chainListener],['disconnect',this.disconnectListener]])this.provider?.removeListener?.(event,fn);}
}
export async function loadHistory(endpoint,account,chainId,gameId,fetcher=fetch){const path=validateHistoryEndpoint(endpoint);if(!path||!account||!chainId||typeof gameId!=='string'||!/[a-z]/.test(gameId)||!/^[a-z][a-z0-9-]{0,49}$/.test(gameId))return [];const url=path+'?account='+encodeURIComponent(account)+'&chainId='+encodeURIComponent(chainId)+'&gameId='+encodeURIComponent(gameId);const response=await fetcher(url,{method:'GET',credentials:'omit',cache:'no-store',redirect:'error',headers:{Accept:'application/json'}});if(!response.ok)throw Error('History unavailable');return parseHistory(await response.json(),account,chainId,gameId);}
