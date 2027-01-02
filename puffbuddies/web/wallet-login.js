// Only a user-approved wallet message; never a transaction or account-only passkey claim.
const ADDRESS=/^0x[0-9a-f]{40}$/;
const hex=s=>"0x"+Array.from(new TextEncoder().encode(s),x=>x.toString(16).padStart(2,"0")).join("");
export class WalletLogin{
 constructor({apiBase,fetchImpl=(...args)=>globalThis.fetch(...args),provider=globalThis.ethereum,onInvalidate=()=>{},origin=globalThis.location?.origin}){
  if(apiBase!=="/api/puffbuddies/v1")throw Error("Canonical same-origin API required");
  this.base=apiBase+"/auth/";this.fetch=fetchImpl;this.provider=provider;this.invalidate=onInvalidate;
  this.origin=origin;this.epoch=0;this.busy=false;
  this.channel=typeof BroadcastChannel==="function"?new BroadcastChannel("puffbuddies-auth-v1"):null;
  if(this.channel)this.channel.onmessage=()=>{++this.epoch;this.invalidate()};
  this.provider?.on?.("accountsChanged",()=>this.changed());
  this.provider?.on?.("chainChanged",()=>this.changed());
  this.provider?.on?.("disconnect",()=>this.changed());
 }
 async req(path,data){
  const res=await this.fetch(this.base+path,{method:data===undefined?"GET":"POST",credentials:"same-origin",
    cache:"no-store",redirect:"error",headers:{"Accept":"application/json","Content-Type":"application/json","X-PuffBuddies-Client":"web-v1"},
    body:data===undefined?undefined:JSON.stringify(data)});
  if(!res.ok)throw Error("Wallet authentication unavailable or denied.");
  const value=await res.json();if(!value||typeof value!=="object")throw Error("Invalid authentication response");
  return value;
 }
 async changed(){
  ++this.epoch;this.invalidate();
  try{await this.req("sign-out",{});this.channel?.postMessage("changed")}catch{}
 }
 async signOut(all=false){
  ++this.epoch;this.invalidate();
  const out=await this.req(all?"sign-out-all":"sign-out",{});
  if(out.signedOut!==true)throw Error("Sign-out could not be confirmed");
  this.channel?.postMessage("signed-out");
 }
 async signIn(){
  if(this.busy)throw Error("Wallet approval already in progress");
  if(!this.provider?.request)throw Error("Connect your 420Wallet-compatible browser wallet first.");
  if(this.origin!=="https://puffbuddies.420integrated.org"&&!/^https:\/\/127\.0\.0\.1:\d+$/.test(this.origin||""))throw Error("Untrusted application origin");
  this.busy=true;
  const ticket=++this.epoch;
  try{
   const cfg=await this.req("config");
   if(!Number.isSafeInteger(cfg.chainId)||cfg.chainId<1||cfg.walletProofRequired!==true||cfg.adultFloor!==18)throw Error("Invalid Wallet configuration");
   const accounts=await this.provider.request({method:"eth_requestAccounts"});
   const address=accounts?.[0]?.toLowerCase();
   if(!ADDRESS.test(address||"")||address==="0x"+"0".repeat(40))throw Error("Wallet account required");
   const current=async()=>{
    const a=await this.provider.request({method:"eth_accounts"}),chain=await this.provider.request({method:"eth_chainId"});
    if(ticket!==this.epoch||a?.[0]?.toLowerCase()!==address||typeof chain!=="string"||!/^0x[0-9a-fA-F]+$/.test(chain)||BigInt(chain)!==BigInt(cfg.chainId))throw Error("Wallet account or network changed.");
   };
   await current();
   const code=await this.provider.request({method:"eth_getCode",params:[address,"latest"]});
   if(typeof code!=="string"||!/^0x(?:[0-9a-fA-F]{2})*$/.test(code))throw Error("Wallet kind unresolved");
   const kind=code==="0x"?"eoa":"contract";
   const ch=await this.req("challenge",{address,kind,chainId:cfg.chainId});
   const prefix="420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: "+cfg.chainId+"\nWallet: "+address+"\nWallet Kind: "+kind+"\nNonce: ";
   const suffix="\nExpires (Unix): "+ch.expiresAt+"\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority.";
   if(typeof ch.message!=="string"||!ch.message.startsWith(prefix)||!ch.message.endsWith(suffix)||!/^[0-9a-f]{64}$/.test(ch.message.slice(prefix.length,-suffix.length))||!Number.isSafeInteger(ch.expiresAt)||ch.expiresAt<=Date.now()/1000||ch.expiresAt>Date.now()/1000+121)throw Error("Untrusted wallet challenge");
   await current();
   const signature=await this.provider.request({method:"personal_sign",params:[hex(ch.message),address]});
   await current();
   if(typeof signature!=="string"||!/^0x(?:[0-9a-fA-F]{2}){1,2048}$/.test(signature))throw Error("Wallet proof invalid");
   const session=await this.req("complete",{signature});
   try{await current()}catch(e){await this.changed();throw e}
   if(typeof session.profileId!=="string"||!/^pb-[0-9a-f]{48}$/.test(session.profileId)||!Number.isSafeInteger(session.expiresAt)||session.expiresAt<=Date.now()/1000||"token" in session){await this.changed();throw Error("Invalid session")}
   this.channel?.postMessage("signed-in");
   return session;
  }finally{this.busy=false}
 }
}
