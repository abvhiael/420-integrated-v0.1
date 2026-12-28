import test from "node:test";
import assert from "node:assert/strict";
import {createHash,generateKeyPairSync,sign,verify,randomBytes} from "node:crypto";
import {createServer,request} from "node:https";
import {mkdtemp,readFile,writeFile,unlink,rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {execFileSync} from "node:child_process";
import {Readable} from "node:stream";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
import {createResourceReader420} from "../src/canonical-readers.mjs";
import {createResourcePrivateStorage420,createResourceStorageTransport420,bindResourcePrivateStorage420} from "../src/resource-private-storage.mjs";
const H=s=>"0x"+digest420(s),hash=b=>"sha256:"+createHash("sha256").update(b).digest("hex");
test("R10 actual HTTPS Resource private retrieval and approved v1 prepare/ingest/delete authority boundary",async()=>{
 const dir=await mkdtemp(join(tmpdir(),"hz-resource-"));
 const key=join(dir,"tls.key"),cert=join(dir,"tls.crt");
 execFileSync("openssl",["req","-x509","-newkey","rsa:2048","-nodes","-days","1","-subj","/CN=localhost","-addext","subjectAltName=DNS:localhost,IP:127.0.0.1","-keyout",key,"-out",cert],{stdio:"ignore"});
 const pem=await readFile(cert),keys=generateKeyPairSync("ed25519");
 const signed=r=>({...r,signature:sign(null,Buffer.from(canonicalJson420(r)),keys.privateKey).toString("base64")});
 const valid=r=>{if(!r)return false;const {signature,...data}=r;return typeof signature==="string"&&verify(null,Buffer.from(canonicalJson420(data)),keys.publicKey,Buffer.from(signature,"base64"))};
 const matches=(r,e)=>Object.entries(e).every(([k,v])=>r[k]===v);
 const config={chainId:420,networkId:"isolated",serviceId:H("hz"),production:true,dependencies:{resourceProtocol:{ref:"0x"+"12".repeat(20),commitment:H("resource")}}};
 const rows=new Map(),grants=new Map();let writes=0,reads=0,deletes=0,alter=null,now=Date.now();
 const body=Buffer.from("RIFF private resource qualification");
 const port={
  async preparePrivateArtifact(e){const storageRef="resource:"+digest420([e.accountRef,e.projectId,e.idempotencyKey]),object={object_id:H(storageRef),manifest_id:H(storageRef+"manifest"),shard_index:0,shard_root:e.integrity.slice(7),size_bytes:e.bytes,commitment_id:H(storageRef+"commitment")};const plan={version:"v1",upload_id:digest420([storageRef,object]),idempotency_key:e.idempotencyKey,object,preconditions:{agreement_id:H(storageRef+"agreement"),capacity_reservation_id:H(storageRef+"reservation"),commitment_id:object.commitment_id},provider_id:H("provider"),node_id:H("node"),service_id:"resource-store"};
   const receipt=signed({...e,storageRef,object,action:"PREPARE",planDigest:digest420(plan)});return {plan:alter==="plan"?{...plan,preconditions:{...plan.preconditions,agreement_id:H("other")}}:plan,receipt};
  },
  async ingestPrivateArtifact({plan,expected,content}){const p=await this.preparePrivateArtifact(expected),r=p.receipt;if(digest420(p.plan)!==digest420(plan))throw Error("wrong plan");const old=rows.get(r.storageRef);if(old?.deleted)throw Error("tombstoned");if(old&&old.integrity!==expected.integrity)throw Error("conflict");if(!old){await writeFile(join(dir,plan.object.commitment_id),content);rows.set(r.storageRef,{...expected,storageRef:r.storageRef,object:plan.object,deleted:false});writes++}
   const transfer={version:"v1",upload_id:plan.upload_id,provider_id:plan.provider_id,node_id:plan.node_id,service_id:plan.service_id,size_bytes:expected.bytes,shard_root:plan.object.shard_root,object:plan.object};
   return {receipt:signed({...expected,storageRef:r.storageRef,object:plan.object,action:"PUT"}),transfer:alter==="transfer"?{...transfer,size_bytes:expected.bytes+1}:transfer}
  },
  async issuePrivateRead(e){const row=rows.get(e.storageRef);if(!row||row.deleted||row.accountRef!==e.accountRef||row.projectId!==e.projectId)throw Error("access denied");const access={mode:alter==="public"?"public":"private",subject:row.accountRef,session_id:digest420([e.storageRef,now,reads]),capability:"read"},receipt=signed({...row,action:"GET"}),grant=signed({receipt,object:row.object,access,expiresAt:alter==="expired"?now-1:now+60000});grants.set(access.session_id,grant);return grant},
  async requestApplicationDeletion(e){const intent=e.intentIdempotencyKey,storageRef=intent?"resource:"+digest420([e.accountRef,e.projectId,intent]):e.storageRef;const row=rows.get(storageRef);if(row&&(row.accountRef!==e.accountRef||row.projectId!==e.projectId)||!row&&!intent)throw Error("access denied");if(!row){rows.set(storageRef,{...e,deleted:true});deletes++}else if(!row.deleted){row.deleted=true;await unlink(join(dir,row.object.commitment_id));deletes++}return signed({...e,storageRef,tombstoned:true,servingRevoked:true,action:intent?"DELETE_INTENT":"DELETE"})}
 };
 const authority={checkReady:async()=>true,verifyPrivateUploadPlan:async({plan,receipt,expected})=>valid(receipt)&&matches(receipt,expected)&&receipt.planDigest===digest420(plan),verifyPrivateReadGrant:async({grant,expected})=>valid(grant)&&valid(grant.receipt)&&matches(grant.receipt,expected)&&grant.expiresAt>now&&!rows.get(grant.receipt.storageRef)?.deleted,verifyPrivateArtifactReceipt:async({receipt,expected,action})=>valid(receipt)&&receipt.action===action&&matches(receipt,expected)};
 const server=createServer({key:await readFile(key),cert:pem},async(req,res)=>{try{
   const u=new URL(req.url,"https://127.0.0.1"),g=grants.get(req.headers["x-420-session-id"]);
   if(req.method!=="GET"||u.pathname!=="/v1/resources/retrieve"||req.headers["x-420-access-mode"]!=="private"||req.headers["x-420-capability"]!=="read"||!g||g.access.subject!==req.headers["x-420-subject"]||g.expiresAt<=now||rows.get(g.receipt.storageRef)?.deleted||Object.entries(g.object).some(([k,v])=>u.searchParams.get(k)!==String(v))){res.writeHead(403,{"Cache-Control":"private, no-store"});res.end();return}
   const data=await readFile(join(dir,g.object.commitment_id));reads++;res.writeHead(200,{"Cache-Control":"private, no-store","Content-Type":"application/octet-stream"});res.end(alter==="bytes"?Buffer.alloc(data.length,1):data)
 }catch{res.writeHead(503);res.end()}});
 try{
  await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));
  const origin="https://127.0.0.1:"+server.address().port;
  const fetcher=(url,init)=>new Promise((resolve,reject)=>{const req=request(url,{method:init.method,headers:init.headers,signal:init.signal,ca:pem},res=>resolve(new Response(Readable.toWeb(res),{status:res.statusCode,headers:res.headers})));req.on("error",reject);req.end()});
  const reader=createResourceReader420(origin,{fetcher});
  const transport=createResourceStorageTransport420({port,reader,authority,clock:()=>now});
  const storage=createResourcePrivateStorage420({config,transport,authority});
  const x={accountRef:"wallet:owner",projectId:"hzproject:private",kind:"MIX",label:"mix",content:body,idempotencyKey:"idem"};
  assert.throws(()=>bindResourcePrivateStorage420(config,{domainDependencies:{checkReady:async()=>true}},{}));
  alter="plan";await assert.rejects(storage.put(x));assert.equal(writes,0);
  alter=null;const receipt=await storage.put(x);assert.equal(writes,1);assert.equal(reads,1);assert.equal(receipt.integrity,hash(body));
  assert.equal((await storage.put(x)).storageRef,receipt.storageRef);assert.equal(writes,1);
  const read={accountRef:x.accountRef,projectId:x.projectId,...receipt};
  assert.deepEqual((await storage.get(read)).content,body);
  await assert.rejects(storage.get({...read,accountRef:"wallet:other"}));
  await assert.rejects(storage.get({...read,projectId:"other"}));
  for(const fault of ["public","expired","bytes"]){alter=fault;await assert.rejects(storage.get(read))}
  alter="transfer";await assert.rejects(storage.put(x));assert.equal(writes,1);alter=null;
  const binding={resourceStoragePort:port,resourceStorageAuthority:authority,domainDependencies:{checkReady:async()=>true}},secret=randomBytes(32);
  const bind=k=>bindResourcePrivateStorage420(config,binding,{storage:reader},k);
  const bound=bind(secret),encrypted=bound.domainDependencies.privateStorage;
  assert.equal(await bound.domainDependencies.checkReady(config),true);
  const encryptedInput={...x,idempotencyKey:"encrypted"},enc=await encrypted.put(encryptedInput);
  assert.equal(enc.integrity,hash(body));assert.equal(enc.ciphertext.bytes,body.length+28);
  const disk=await readFile(join(dir,rows.get(enc.storageRef).object.commitment_id));assert.equal(disk.includes(body),false);
  const er={accountRef:x.accountRef,projectId:x.projectId,...enc};
  assert.deepEqual((await bind(secret).domainDependencies.privateStorage.get(er)).content,body);
  assert.deepEqual(await bind(secret).domainDependencies.privateStorage.put(encryptedInput),enc);
  await assert.rejects(bind(randomBytes(32)).domainDependencies.privateStorage.get(er));
  await assert.rejects(encrypted.get({...er,integrity:hash(Buffer.from("wrong"))}));
  await encrypted.revokeIntent({...x,idempotencyKey:"future"});
  await assert.rejects(encrypted.put({...x,idempotencyKey:"future"}));
  assert.equal((await storage.delete(read)).servingRevoked,true);assert.equal(deletes,2);
  await assert.rejects(storage.get(read));await assert.rejects(storage.put(x));await storage.delete(read);assert.equal(deletes,2);
 }finally{await new Promise(resolve=>server.close(resolve));await rm(dir,{recursive:true,force:true})}
});
