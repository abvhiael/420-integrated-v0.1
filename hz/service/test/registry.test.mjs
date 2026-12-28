import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {keccak256,registryOptions,createRegistry420,bindProductionRegistry,canonicalRegistryAnchor} from "../src/registry.mjs";
import {dependencyIds} from "../src/config.mjs";
const hex=(n,c="a")=>"0x"+c.repeat(n),word=n=>BigInt(n).toString(16).padStart(64,"0"),addrWord=s=>s.slice(2).padStart(64,"0");
const code="0x6001600055",codeHash=keccak256(Buffer.from(code.slice(2),"hex"));
const registry=canonicalRegistryAnchor.address,serviceRef=hex(40,"c"),serviceId=hex(64,"d"),commitment=hex(64,"e"),genesisHash=hex(64,"f");
const config={production:true,chainId:420,networkId:"local-test",registry,serviceId,commitment,dependencies:Object.fromEntries(Object.entries(dependencyIds).map(([k,id])=>[k,{id,ref:k==="protocolRegistry"?registry:hex(40,"1"),version:1,commitment}]))};
const env={HZ_RPC_URL:"https://rpc.example.test",HZ_GENESIS_HASH:genesisHash,HZ_REGISTRY_CODE_HASH:canonicalRegistryAnchor.codeHash,HZ_SERVICE_REF:serviceRef,HZ_SERVICE_DESCRIPTOR_HASH:hex(64,"7")};
test("Ethereum hash and frozen Registry ABI selectors",()=>{
 const h=s=>keccak256(Buffer.from(s));assert.equal(h(""),"0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470");
 assert.equal(h("getService(bytes32)").slice(0,10),"0xda47d856");assert.equal(h("getRegistrationProfile(bytes32,uint32)").slice(0,10),"0xde8825ce");assert.equal(h("420/service/wallet/v1"),"0x2a018c7d44d4feee60ef33e9ba98d01546cf82b2e26ca996785d16612cae42f8");
});
test("production startup rejects incomplete authority and disallows supplied registry override",()=>{
 for(const k of Object.keys(env)){const e={...env};delete e[k];assert.throws(()=>registryOptions(config,e))}
 assert.throws(()=>registryOptions(config,{...env,HZ_RPC_URL:"http://rpc.example.test"}));
 assert.throws(()=>registryOptions(config,{...env,HZ_SERVICE_REF:hex(40,"0")}));
 assert.throws(()=>registryOptions({...config,registry:hex(40,"9")},env));
 assert.throws(()=>registryOptions(config,{...env,HZ_REGISTRY_CODE_HASH:codeHash}));
 const fake={registry:{resolve:()=>true}};assert.notEqual(bindProductionRegistry(config,fake,env).registry,fake.registry);
 assert.equal(bindProductionRegistry({...config,production:false},fake,{}),fake);
});
test("real JSON-RPC HTTP transport decodes Registry ABI and rejects incorrect authority",async()=>{
 const state={chain:"0x1a4",genesis:genesisHash,active:1,approved:1,genesisCanonical:0,iface:commitment,ref:serviceRef,descriptor:env.HZ_SERVICE_DESCRIPTOR_HASH,code,version:1,failRPC:false};
 const calls=[];const block={blockHash:hex(64,"2"),requireCanonical:true};
 const server=createServer(async(req,res)=>{
  const parts=[];for await(const c of req)parts.push(c);const q=JSON.parse(Buffer.concat(parts));calls.push(q);let result;
  if(q.method==="eth_chainId")result=state.chain;
  else if(q.method==="eth_getBlockByNumber")result=q.params[0]==="0x0"?{number:"0x0",hash:state.genesis}:{number:"0x10",hash:block.blockHash};
  else if(q.method==="eth_getCode"){assert.deepEqual(q.params[1],block);result=q.params[0]===registry?code:state.code}
  else if(q.method==="eth_call"){
   assert.equal(q.params[0].to,registry);assert.deepEqual(q.params[1],block);
   const d=q.params[0].data,own=d.slice(10,74)===serviceId.slice(2);
   if(d.startsWith("0xda47d856"))result="0x"+addrWord(own?state.ref:config.dependencies.wallet.ref)+codeHash.slice(2)+word(0)+word(state.version)+word(1)+word(state.active);
   else if(d.startsWith("0xde8825ce"))result="0x"+word(3)+word(1)+word(0)+state.iface.slice(2);
   else if(d.startsWith("0x3cc0fa62"))result="0x"+word(state.approved);
   else if(d.startsWith(keccak256(Buffer.from("serviceDescriptorHash(bytes32)")).slice(0,10)))result=state.descriptor;
   else if(d.startsWith("0xc0ac4b1a"))result="0x"+word(own?state.genesisCanonical:1);
   else throw Error("unexpected ABI");
  }else throw Error("unexpected method");
  res.setHeader("Content-Type","application/json");res.end(JSON.stringify({jsonrpc:"2.0",id:q.id,...(state.failRPC?{error:{code:-32000,message:"unavailable"}}:{result})}));
 });
 await new Promise(r=>server.listen(0,"127.0.0.1",r));
 try{
  const client=createRegistry420(config,{...registryOptions(config,env),registryCodeHash:codeHash},{fetcher:(_url,init)=>fetch("http://127.0.0.1:"+server.address().port,init)});
  const req={id:serviceId,commitment,version:1,registry,chainId:420,networkId:config.networkId};
  const resolved=await client.resolve(req);assert.equal(resolved.ref,serviceRef);assert.equal(resolved.sourceCheckpoint,block.blockHash);assert.equal(resolved.manifestHash,"0x"+word(1));assert.equal(resolved.runtimeCodeHash,codeHash);
  const dep={...req,...config.dependencies.wallet};assert.equal((await client.resolve(dep)).ref,dep.ref);
  assert.ok(calls.some(q=>q.method==="eth_call"&&q.params[0].data==="0xda47d856"+"2a018c7d44d4feee60ef33e9ba98d01546cf82b2e26ca996785d16612cae42f8"));
  for(const [k,v] of Object.entries({chain:"0x1a5",genesis:hex(64,"3"),active:0,approved:0,genesisCanonical:1,descriptor:hex(64,"8"),iface:hex(64,"3"),ref:hex(40,"3"),code:"0x6000",version:2,failRPC:true})){
   const old=state[k];state[k]=v;await assert.rejects(client.resolve(req),/REGISTRY_AUTHORITY_UNVERIFIED/,k);state[k]=old;
  }
  await assert.rejects(client.resolve({...req,networkId:"wrong"}),/REGISTRY_AUTHORITY_UNVERIFIED/);
  assert.equal((await client.resolve(req)).active,true);
 }finally{server.closeAllConnections();await new Promise(r=>server.close(r))}
});
