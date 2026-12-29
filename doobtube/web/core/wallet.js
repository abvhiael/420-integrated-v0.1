const ADDRESS=/^0x[0-9a-fA-F]{40}$/;
function parsedChain(value){
  if(typeof value!=='string'||!/^0x[0-9a-fA-F]+$/.test(value))return null;
  try{const n=BigInt(value);return n>0n?n:null;}catch{return null;}
}
function expectedChain(value){return Number.isSafeInteger(value)&&value>0?BigInt(value):null;}
export async function connectWallet(ethereum,expectedChainId){
  if(!ethereum?.request)throw Error('injected wallet unavailable');
  const accounts=await ethereum.request({method:'eth_requestAccounts'});
  const account=accounts?.[0];
  if(!ADDRESS.test(account||'')||/^0x0{40}$/i.test(account))throw Error('wallet account unavailable');
  const chainId=await ethereum.request({method:'eth_chainId'});
  const chain=parsedChain(chainId);
  if(chain===null)throw Error('wallet chain unavailable');
  if(expectedChainId!==null&&expectedChainId!==undefined&&(expectedChain(expectedChainId)===null||chain!==expectedChain(expectedChainId)))throw Error('WRONG_NETWORK');
  return {account,chainId:chainId.toLowerCase()};
}
export function validNetwork(wallet,expected){
  const chain=parsedChain(wallet?.chainId), target=expectedChain(expected);
  return ADDRESS.test(wallet?.account||'')&&!/^0x0{40}$/i.test(wallet.account)&&chain!==null&&target!==null&&chain===target;
}
export function installInvalidation(ethereum,callback){
  if(!ethereum?.on)return ()=>{};
  const accounts=a=>callback(a?.length?'accountsChanged':'accountsDisconnected');
  const chain=()=>callback('chainChanged');
  ethereum.on('accountsChanged',accounts);ethereum.on('chainChanged',chain);
  return ()=>{ethereum.removeListener?.('accountsChanged',accounts);ethereum.removeListener?.('chainChanged',chain);};
}
