import test from "node:test";
import assert from "node:assert/strict";
import {WalletLogin} from "../wallet-login.js";
import {createApiClient} from "../api-client.js";

const address="0x"+"ab".repeat(20);
const base="/api/puffbuddies/v1";
const origin="https://puffbuddies.420integrated.org";
function fixture({wrong=false,alter=false}={}){
 const calls=[],methods=[];
 const provider={request:async({method,params})=>{
   methods.push(method);
   if(method==="eth_requestAccounts"||method==="eth_accounts")return [address];
   if(method==="eth_chainId")return wrong?"0x1":"0x1a4";
   if(method==="eth_getCode")return "0x";
   if(method==="personal_sign"){assert.equal(params[1],address);return "0x"+"ab".repeat(65)}
   throw Error("unexpected wallet method");
 }};
 const fetchImpl=async(url,opts)=>{
  calls.push({url,opts});
  assert.equal(opts.credentials,"same-origin");
  assert.equal(opts.redirect,"error");
  assert.equal(opts.headers["X-PuffBuddies-Client"],"web-v1");
  const expiresAt=Math.floor(Date.now()/1000)+100;
  let value;
  if(url.endsWith("/config"))value={chainId:420,adultFloor:18,walletProofRequired:true};
  else if(url.endsWith("/challenge"))value={expiresAt,message:"420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: "+origin+"\nApplication: puffbuddies\nChain ID: 420\nWallet: "+address+"\nWallet Kind: eoa\nNonce: "+"a".repeat(64)+"\nExpires (Unix): "+expiresAt+"\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority."+(alter?" extra":"")};
  else if(url.endsWith("/complete"))value={profileId:"pb-"+"a".repeat(48),expiresAt};
  else value={signedOut:true};
  return {ok:true,json:async()=>value};
 };
 const login=new WalletLogin({apiBase:base,provider,fetchImpl,origin});
 return {login,calls,methods};
}

test("wallet login signs only canonical application message; no token entry",async()=>{
 const {login,calls,methods}=fixture();
 try{
  const data=await login.signIn();assert.match(data.profileId,/^pb-/);
  assert.deepEqual(calls.map(c=>c.url.split("/").at(-1)),["config","challenge","complete"]);
  assert.equal(methods.filter(x=>x==="personal_sign").length,1);
  assert.ok(!methods.some(x=>/transaction|send/i.test(x)));
  await login.signOut(true);assert.ok(calls.at(-1).url.endsWith("/sign-out-all"));
 }finally{login.channel?.close()}
});

test("wrong chain and altered challenge never reach signing",async()=>{
 for(const opts of [{wrong:true},{alter:true}]){
  const {login,methods}=fixture(opts);
  try{await assert.rejects(()=>login.signIn());assert.ok(!methods.includes("personal_sign"))}finally{login.channel?.close()}
 }
});

test("browser API uses cookie session without Authorization and drops stale response",async()=>{
 let epoch=1;let release;
 const api=createApiClient({apiBase:base,epochProvider:()=>epoch,fetchImpl:async(_,opts)=>{
  assert.equal(opts.headers.Authorization,undefined);
  assert.equal(opts.headers["X-PuffBuddies-Client"],"web-v1");
  return {ok:true,status:200,json:()=>new Promise(resolve=>{release=resolve})}
 }});
 const pending=api.session();await new Promise(resolve=>setImmediate(resolve));epoch++;release({state:"ACTIVE"});
 await assert.rejects(pending,/Session changed/);
});

test("default Wallet transport retains browser fetch receiver",async()=>{
 const original=globalThis.fetch;
 const {login:fixtureLogin}=fixture();
 const mock=fixtureLogin.fetch;fixtureLogin.channel?.close();
 globalThis.fetch=function(...args){assert.equal(this,globalThis,"fetch must retain its global receiver");return mock(...args)};
 const login=new WalletLogin({apiBase:base,provider:fixtureLogin.provider,origin});
 try{assert.match((await login.signIn()).profileId,/^pb-/)}finally{login.channel?.close();globalThis.fetch=original}
});
