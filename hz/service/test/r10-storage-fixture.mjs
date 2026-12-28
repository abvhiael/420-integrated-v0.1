// Qualification-only durable Resource transport with independently verified signed
// receipts. It is not a deployed Resource Protocol service or storage agreement.
import {createHash,generateKeyPairSync,sign,verify,randomBytes} from "node:crypto";
import {readFile,writeFile,rename,mkdir} from "node:fs/promises";
import {join} from "node:path";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
import {createResourcePrivateStorage420,createEncryptedResourceStorage420} from "../src/resource-private-storage.mjs";
export function resourceFixture420(config,dir){
 const keys=generateKeyPairSync("ed25519"),key=randomBytes(32);
 let lost=false,tamper=false,deny=false,puts=0,deletes=0;
 const signature=r=>sign(null,Buffer.from(canonicalJson420(r)),keys.privateKey).toString("base64");
 const signed=r=>({...r,signature:signature(r)});
 const id=x=>"resource:"+digest420([x.accountRef,x.projectId,x.idempotencyKey]);
 const file=ref=>join(dir,digest420(ref)+".json");
 async function read(ref){try{return JSON.parse(await readFile(file(ref),"utf8"))}catch(e){if(e.code==="ENOENT")return null;throw e}}
 async function write(ref,x){await mkdir(dir,{recursive:true});await writeFile(file(ref)+".tmp",JSON.stringify(x));await rename(file(ref)+".tmp",file(ref))}
 function sameOwner(r,x){return r.accountRef===x.accountRef&&r.projectId===x.projectId&&r.chainId===x.chainId&&r.resourceRef===x.resourceRef}
 const transport={
  async putPrivateArtifact(x){const {content,...scope}=x,storageRef=id(x);let old=await read(storageRef);if(old){if(old.deleted||digest420(old.scope)!==digest420(scope))throw Error("REPLAY_CONFLICT");return signed({...old.scope,storageRef,action:"PUT"})}
   if("sha256:"+createHash("sha256").update(content).digest("hex")!==x.integrity)throw Error("INTEGRITY_MISMATCH");
   await write(storageRef,{scope,body:content.toString("base64"),deleted:false});puts++;if(lost){lost=false;throw Error("interrupted storage response")}return signed({...scope,storageRef,action:"PUT"});
  },
  async getArtifact(x){const old=await read(x.storageRef);if(!old||old.deleted||!sameOwner(old.scope,x))throw Error("NOT_FOUND");return {receipt:signed({...old.scope,storageRef:x.storageRef,action:"GET"}),content:Buffer.from(tamper?"corrupted":old.body,tamper?"utf8":"base64")}},
  async requestApplicationDeletion(x){const intent=x.intentIdempotencyKey,storageRef=intent?id({...x,idempotencyKey:intent}):x.storageRef;const old=await read(storageRef);if(old&&!sameOwner(old.scope,x)||!old&&!intent)throw Error("NOT_FOUND");if(!old?.deleted){await write(storageRef,{scope:old?.scope??{...x,idempotencyKey:intent},deleted:true});deletes++}return signed({...x,storageRef,tombstoned:true,servingRevoked:true,action:intent?"DELETE_INTENT":"DELETE"})}
 };
 const authority={checkReady:async()=>!deny,verifyPrivateArtifactReceipt:async({receipt,expected,action})=>{const {signature,...r}=receipt;return !deny&&r.action===action&&Object.entries(expected).every(([k,v])=>r[k]===v)&&verify(null,Buffer.from(canonicalJson420(r)),keys.publicKey,Buffer.from(signature,"base64"))}};
 return {storage:()=>createEncryptedResourceStorage420({storage:createResourcePrivateStorage420({config,transport,authority}),key}),lose:()=>{lost=true},tamper:v=>{tamper=v},deny:v=>{deny=v},get puts(){return puts},get deletes(){return deletes},transport,authority};
}
