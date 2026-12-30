import {validNetwork} from './wallet.js';
export const AUTH_ORIGIN='https://doobtube.420integrated.org';
const ADDRESS=/^0x[0-9a-f]{40}$/;
const UUID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const hex=s=>'0x'+Array.from(new TextEncoder().encode(s),b=>b.toString(16).padStart(2,'0')).join('');
export function validateSession(value,expected){
 if(!value||value.financialAuthority!==false||value.chainId!==expected.chainId||value.network!==expected.network||typeof value.walletVerified!=='boolean'||typeof value.account!=='string'||value.account&&!UUID.test(value.account))throw Error('Untrusted DoobTube session');
 if(value.walletVerified){if(!ADDRESS.test(value.wallet||'')||value.wallet==='0x'+'0'.repeat(40)||!Number.isSafeInteger(value.expiresAt)||value.expiresAt<=Date.now()/1000||value.expiresAt>Date.now()/1000+901)throw Error('Invalid wallet session');}
 else if(value.wallet!==null)throw Error('Unverified wallet');
 return {account:value.account,wallet:value.wallet,walletVerified:value.walletVerified,moderator:value.walletVerified&&value.moderator===true,expiresAt:value.expiresAt||0};
}
export class SessionClient{
 constructor({expected,origin=globalThis.location?.origin,fetchImpl=(...args)=>globalThis.fetch(...args),onChange=()=>{}}){
  if(origin!==AUTH_ORIGIN||!Number.isSafeInteger(expected?.chainId)||expected.chainId<=0||typeof expected.network!=='string'||!expected.network)throw Error('Pinned DoobTube account origin and network required');
  this.expected=expected;this.fetch=fetchImpl;this.onChange=onChange;this.epoch=0;this.value=null;this.abort=null;this.proving=false;
 }
 invalidate(){++this.epoch;this.abort?.abort();this.abort=null;this.value=null;this.onChange(null);}
 async req(path,body,signal){
  const options={method:body===undefined?'GET':'POST',credentials:'same-origin',redirect:'error',cache:'no-store',signal,headers:{Accept:'application/json'}};
  if(body!==undefined){options.headers['Content-Type']='application/json';options.body=JSON.stringify(body);}
  const res=await this.fetch('/doobtube-auth/'+path,options);
  if(!res.ok||!String(res.headers?.get('content-type')||'').startsWith('application/json'))throw Error('DoobTube session unavailable');
  const text=await res.text();if(text.length>8192)throw Error('Oversized session response');
  return JSON.parse(text);
 }
 async refresh(){
  if(this.proving)throw Error('Wallet proof in progress');
  const ticket=++this.epoch;this.abort?.abort();const controller=new AbortController();this.abort=controller;
  try{const s=validateSession(await this.req('session',undefined,controller.signal),this.expected);if(ticket!==this.epoch)throw Error('Session changed');this.value=s;this.onChange(s);return s;}
  catch(e){if(ticket===this.epoch)this.invalidate();throw e;}
 }
 async prove(provider,wallet){
  if(!validNetwork(wallet,this.expected.chainId))throw Error('Wrong wallet network');
  this.invalidate();this.proving=true;const ticket=this.epoch,controller=new AbortController();this.abort=controller;
  const address=wallet.account.toLowerCase();
  const current=async()=>{
   const accounts=await provider.request({method:'eth_accounts'});
   const chain=await provider.request({method:'eth_chainId'});
   if(ticket!==this.epoch||!Array.isArray(accounts)||accounts[0]?.toLowerCase()!==address||!validNetwork({account:address,chainId:chain},this.expected.chainId))throw Error('Wallet changed');
  };
  try{
   await current();
   const code=await provider.request({method:'eth_getCode',params:[address,'latest']});
   if(typeof code!=='string'||!/^0x(?:[0-9a-fA-F]{2})*$/.test(code))throw Error('Wallet kind unresolved');
   const challenge=await this.req('challenge',{Wallet:address,Kind:code==='0x'?'eoa':'contract',ChainID:this.expected.chainId},controller.signal);
   const message=challenge.message;
   if(typeof message!=='string'||message.length>4096||!message.startsWith('DoobTube application session\nOrigin: '+AUTH_ORIGIN+'\nApplication: doobtube\n')||!message.includes('\nChain ID: '+this.expected.chainId+'\nNetwork: '+this.expected.network+'\nWallet: '+address+'\n')||!message.endsWith('No transaction, spending, contract execution or financial authority.')||!Number.isSafeInteger(challenge.expiresAt)||challenge.expiresAt<=Date.now()/1000)throw Error('Untrusted signing challenge');
   await current();
   const sig=await provider.request({method:'personal_sign',params:[hex(message),address]});
   await current();
   if(typeof sig!=='string'||!/^0x[0-9a-fA-F]{130,4096}$/.test(sig))throw Error('Invalid wallet proof');
   const s=validateSession(await this.req('verify',{Signature:sig},controller.signal),this.expected);
   await current();
   if(s.wallet!==address||!s.walletVerified)throw Error('Wallet session substitution');
   this.value=s;this.onChange(s);return s;
  }catch(e){if(ticket===this.epoch)this.invalidate();throw e;}finally{this.proving=false;}
 }
 async profile(id){
  const ticket=this.epoch,session=this.value;
  if(!session?.walletVerified||!/^0x[0-9a-f]{64}$/.test(id))throw Error('Verified wallet and selected profile required');
  const value=await this.req('profile?profile_id='+encodeURIComponent(id));
  if(ticket!==this.epoch||value.displayOnly!==true||value.profileId!==id||value.wallet!==session.wallet||value.chainId!==this.expected.chainId||!/^0x[0-9a-f]{64}$/.test(value.finalizedBlockHash))throw Error('Untrusted or stale Identity presentation');
  return value;
 }
 async logout(){this.invalidate();try{const v=await this.req('logout',{});if(v.signedOut!==true)throw Error('Logout not confirmed');}finally{this.invalidate();}}
}
