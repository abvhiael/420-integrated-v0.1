import test from "node:test";
import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import {execFile} from "node:child_process";
import {promisify} from "node:util";
import {createHash} from "node:crypto";
import {createPlaybackServer420} from "../src/server.mjs";
const exec=promisify(execFile);
const cast=async(...args)=>(await exec("cast",args,{timeout:30000,maxBuffer:1024*1024})).stdout.trim();
const h=x=>createHash("sha256").update(x).digest("hex");
const rpc=process.env.HZ_R04_RPC;
test("real local Creative release -> HTTP WAV -> attested event -> aggregate -> withdrawal", {skip:!rpc}, async t=>{
 const f=JSON.parse(await readFile(process.env.HZ_R04_FIXTURE,"utf8")), wav=await readFile(process.env.HZ_R04_AUDIO);
 const call=async(to,sig,...args)=>{const data=await cast("calldata",sig,...args);return request("eth_call",[{to,data},"latest"]);};
 const request=async(method,params=[])=>{
   const r=await fetch(rpc,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id:1,method,params})});
   const x=await r.json();if(x.error)throw Error(x.error.message);return x.result;
 };
 const tx=async(to,sig,...args)=>cast("send",to,sig,...args,"--rpc-url",rpc,"--unlocked","--from",f.operator,"--json");
 const words=x=>x.slice(2).match(/.{64}/g);
 const num=x=>Number(BigInt("0x"+x));
 const release=String(f.release),recording=String(f.recording);
 let now=0,corrupt=false;
 const server=createPlaybackServer420({
   clock:()=>now,authenticate:async token=>token==="local-listener"?{listenerCommitment:h("local-listener")} : null,
   resolvePublished:async({release,recording})=>{
     let w;
     try{w=words(await call(f.resolver,"resolvePublished(uint256,uint256)",release,recording));}
     catch{return null;}
     assert.equal(w.length,10);
     assert.equal(num(w[0]),Number(recording));
     return {entitled:true,revision:num(w[1]),sourceRef:w[6],sha256:w[4],durationMs:num(w[8]),state:({1:"ACTIVE",2:"DEGRADED"})[num(w[9])]};
   },
   loadSource:async()=>corrupt?Buffer.from("corrupted"):wav,
   openAttestation:async({id,listener,release,recording})=>tx(f.accounting,"openSession(bytes32,bytes32,uint256,uint256)","0x"+id,"0x"+listener,release,recording),
   closeAttestation:async({id,observedMs})=>tx(f.accounting,"closeSession(bytes32,uint64)","0x"+id,String(observedMs)),
   terminateAttestation:async id=>tx(f.accounting,"terminateSession(bytes32)","0x"+id)
 });
 await new Promise(r=>server.listen(0,"127.0.0.1",r));t.after(()=>server.close());
 const base="http://127.0.0.1:"+server.address().port;
 const req=(path,method="GET",token="local-listener",range)=>fetch(base+path,{method,headers:{Authorization:"Bearer "+token,...(range?{Range:range}:{})}});
 assert.equal((await req("/playback/"+release+"/"+recording,"POST","wrong")).status,401);
 corrupt=true;assert.equal((await req("/playback/"+release+"/"+recording,"POST")).status,422);corrupt=false;
 let r=await req("/playback/"+release+"/"+recording,"POST");assert.equal(r.status,201);const {id,media}=await r.json();
 const chunks=[];for(let i=0;i<wav.length;i+=256*1024){r=await req(media,"GET","local-listener","bytes="+i+"-"+Math.min(wav.length-1,i+256*1024-1));assert.equal(r.status,206);chunks.push(Buffer.from(await r.arrayBuffer()));}
 assert.equal(h(Buffer.concat(chunks)),h(wav));
 await request("evm_increaseTime",[30]);await request("evm_mine");now=30000;
 assert.equal((await req("/session/"+id+"/finish","POST")).status,204);
 const block=await request("eth_getBlockByNumber",["latest",false]);const epoch=String(BigInt(block.timestamp)/86400n+1n);
 const ids="[0x"+id+"]";
 const root=await cast("keccak",await cast("abi-encode","f(bytes32[])",ids));
 const batch="0x"+h("batch");
 await tx(f.accounting,"submitQualifiedEvents(bytes32,uint64,bytes32,bytes32[])",batch,epoch,root,ids);
 const agg=words(await call(f.accounting,"lifetimeAggregate(uint256)",recording));
 assert.equal(num(agg[0]),1);assert.equal(num(agg[1]),30000);
 await assert.rejects(tx(f.accounting,"submitQualifiedEvents(bytes32,uint64,bytes32,bytes32[])","0x"+h("duplicate"),epoch,root,ids));
 r=await req("/playback/"+release+"/"+recording,"POST");assert.equal(r.status,201);const second=await r.json();
 await tx(f.catalog,"withdrawRelease(uint256)",release);
 assert.equal((await req(second.media)).status,403);
 assert.equal((await req("/playback/"+release+"/"+recording,"POST")).status,403);
 assert.equal((await req("/session/"+second.id+"/finish","POST")).status,404);
});
