// Test-only actual Solidity deployment and signed owner transactions on a
// disposable Anvil network. Never use this transport for a deployed service.
import assert from "node:assert/strict";
import {readFile,writeFile,mkdtemp,rm,readdir} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {createHash,generateKeyPairSync,sign,verify} from "node:crypto";
import {createServer,request} from "node:https";
import {execFileSync} from "node:child_process";
import {Readable} from "node:stream";
import {JsonRpcProvider,ContractFactory,Wallet,keccak256} from "ethers";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
import {createCreativePublicationReader420,encodeExecute420,calldata420,word420,hashWord420,verifySignedPublication420} from "../src/creative-publication-reader.mjs";
import {createCanonicalPublication420} from "../src/creative-publication.mjs";
import {createResourceReader420} from "../src/canonical-readers.mjs";
const hash=x=>"0x"+digest420(x),digest=b=>"0x"+createHash("sha256").update(b).digest("hex"),A=async c=>(await c.getAddress()).toLowerCase();
const url="http://127.0.0.1:8545";
export async function nativeCreative420(config){
 assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
 const provider=new JsonRpcProvider(url,31337,{staticNetwork:true,cacheTimeout:-1});
 assert.equal(Number((await provider.getNetwork()).chainId),31337);assert.equal(config.chainId,31337);
 const admin=await provider.getSigner(0),gov=(await admin.getAddress()).toLowerCase();
 async function deploy(name,args=[]){const a=JSON.parse(await readFile(new URL("../../../contracts/out/"+name+".sol/"+name+".json",import.meta.url),"utf8"));const c=await new ContractFactory(a.abi,a.bytecode.object,admin).deploy(...args);await c.waitForDeployment();return c}
 const caps=await deploy("CapabilityRegistry420"),owner=Wallet.createRandom().connect(provider),collaborator=Wallet.createRandom().connect(provider);
 for(const w of [owner,collaborator])await provider.send("anvil_setBalance",[w.address,"0x56bc75e2d63100000"]);
 const account=await deploy("SmartAccount420",[gov,await A(caps),owner.address,gov]),other=await deploy("SmartAccount420",[gov,await A(caps),collaborator.address,gov]),actorRef=await A(account),otherRef=await A(other);
 const profiles=await deploy("CreatorProfileRegistry420",[gov]),works=await deploy("WorkRegistry420",[gov,await A(profiles)]),recordings=await deploy("RecordingRegistry420",[gov,await A(profiles),await A(works)]);
 const contributors=await deploy("ContributorRegistry420",[await A(profiles),await A(works),await A(recordings)]),rights=await deploy("RightsRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]),authorization=await deploy("AuthorizationRegistry420",[gov,await A(profiles),await A(works),await A(recordings)]);
 const catalog=await deploy("CatalogRegistry420",[await A(profiles),await A(recordings)]),manifests=await deploy("MediaManifestRegistry420",[await A(recordings),await A(profiles)]),sources=await deploy("StorageSourceRegistry420",[await A(recordings),await A(profiles)]),resolver=await deploy("PlaybackResolver420",[await A(manifests),await A(sources),await A(catalog)]);
 await (await works.setRightsRegistry(await A(rights))).wait();await (await recordings.configureDependencies(await A(rights),await A(authorization))).wait();
 const tx=await collaborator.sendTransaction({to:otherRef,data:encodeExecute420(await A(profiles),calldata420("createProfile(uint8,bytes32)",word420(0)+hashWord420(hash("collaborator")))),gasLimit:500000});await tx.wait();
 async function finalize(){await provider.send("anvil_mine",["0x80","0x1"])}
 await finalize();
 const contracts={profiles,works,recordings,contributors,rights,authorization,catalog,manifests,sources,resolver},modules={};
 for(const [k,c] of Object.entries(contracts)){const address=await A(c);modules[k]={address,codeHash:keccak256(await provider.getCode(address))}}
 let serial=0,lost=false,lossArmed=false,signed=0,submitted=0;const history=new Map();
 async function rpc(method,params){
  if(method==="eth_getTransactionReceipt"&&lossArmed){lossArmed=false;throw Error("interrupted response after finalized native transaction")}
  const response=await fetch(url,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id:++serial,method,params})}),r=await response.json();if(r.error)throw Error(r.error.message);if(method==="eth_sendRawTransaction"){submitted++;await finalize();if(lost){lost=false;lossArmed=true}}
  return r.result;
 }
 // Isolated deployment manifest: verify actual finalized runtime code hashes.
 const snapshot=async()=>{const b=await rpc("eth_getBlockByNumber",["finalized",false]);const block={blockHash:b.hash,requireCanonical:true};for(const m of Object.values(modules))assert.equal(keccak256(await rpc("eth_getCode",[m.address,block])),m.codeHash);return {block,sourceCheckpoint:b.hash}};
 const reader=createCreativePublicationReader420({config,modules,rpc,snapshot});
 const wallet={checkReady:async()=>true,async signPublicationTransaction(intent,auth){
  assert.equal(intent.requestActor,actorRef);assert.equal(auth.authorizationRef,"wallet-proof");
  const signer=intent.actorRef===actorRef?owner:intent.actorRef===otherRef?collaborator:null;if(!signer)throw Error("unauthorized holder");
  if(history.has(intent.intentKey))return history.get(intent.intentKey);
  const nonce=Number(BigInt(await rpc("eth_getTransactionCount",[signer.address.toLowerCase(),"pending"])));
  const rawTransaction=await signer.signTransaction({type:2,chainId:31337,nonce,to:intent.to,data:intent.input,value:0,gasLimit:3000000,maxPriorityFeePerGas:1000000000,maxFeePerGas:3000000000,accessList:[]});
  const txHash=keccak256(rawTransaction);assert.equal(verifySignedPublication420(rawTransaction,intent),txHash);assert.throws(()=>verifySignedPublication420(rawTransaction,{...intent,chainId:420}));assert.throws(()=>verifySignedPublication420(rawTransaction,{...intent,input:"0xdeadbeef"}));
  signed++;const record={intentKey:intent.intentKey,rawTransaction,txHash};history.set(intent.intentKey,record);return record;
 }};
 const dir=await mkdtemp(join(tmpdir(),"hz-r11-media-")),key=join(dir,"tls.key"),cert=join(dir,"tls.crt"),keys=generateKeyPairSync("ed25519");
 execFileSync("openssl",["req","-x509","-newkey","rsa:2048","-nodes","-days","1","-subj","/CN=localhost","-addext","subjectAltName=DNS:localhost,IP:127.0.0.1","-keyout",key,"-out",cert],{stdio:"ignore"});
 const pem=await readFile(cert),rows=new Map();let placements=0,docs=0,reads=0,invalid=false;
 const signedObject=x=>({...x,signature:sign(null,Buffer.from(canonicalJson420(x)),keys.privateKey).toString("base64")});
 const valid=x=>{if(!x?.signature)return false;const {signature,...body}=x;return verify(null,Buffer.from(canonicalJson420(body)),keys.publicKey,Buffer.from(signature,"base64"))};
 const object=(key,h,bytes)=>({object_id:hash([key,"object"]),manifest_id:hash([key,"manifest"]),shard_index:0,shard_root:h.slice(2),size_bytes:bytes,commitment_id:hash([key,"commitment"])});
 const media={
  async preparePublicMaster(x){const o=object(x.requestId,x.masterHash,x.bytes);return signedObject({...x,visibility:"PUBLIC",object:o,locatorHash:hash(o),providerKey:hash("test Resource provider"),technicalMetadataHash:hash({format:"WAV",durationMs:x.durationMs})})},
  async placePublicMaster({plan,content,requestId,actorRef}){assert.ok(valid(plan));assert.equal(digest(content),plan.masterHash);const o=plan.object;if(!rows.has(o.object_id)){await writeFile(join(dir,o.object_id),content);rows.set(o.object_id,o);placements++}return signedObject({requestId,actorRef,locatorHash:plan.locatorHash,masterHash:plan.masterHash})},
  async commitPublicDocument({requestId,actorRef,integrity,content}){assert.equal(digest(content),integrity);const o=object(requestId+":document",integrity,content.length);if(!rows.has(o.object_id)){await writeFile(join(dir,o.object_id),content);rows.set(o.object_id,o);docs++}return signedObject({requestId,actorRef,integrity,visibility:"PUBLIC",object:o})}
 };
 const mediaAuthority={checkReady:async()=>true,verifyPublicationPlan:async({plan,requestId,actorRef})=>!invalid&&valid(plan)&&plan.requestId===requestId&&plan.actorRef===actorRef,verifyPublicationPlacement:async({plan,placement})=>valid(placement)&&placement.locatorHash===plan.locatorHash&&placement.masterHash===plan.masterHash,verifyPublicationDocument:async({receipt,integrity})=>valid(receipt)&&receipt.integrity===integrity};
 const server=createServer({key:await readFile(key),cert:pem},async(req,res)=>{try{const u=new URL(req.url,"https://localhost"),o=rows.get(u.searchParams.get("object_id"));if(req.method!=="GET"||u.pathname!=="/v1/resources/retrieve"||req.headers["x-420-access-mode"]!=="public"||!o||Object.entries(o).some(([k,v])=>u.searchParams.get(k)!==String(v))){res.writeHead(403);res.end();return}reads++;res.writeHead(200,{"Content-Type":"application/octet-stream","Cache-Control":"no-store"});res.end(await readFile(join(dir,o.object_id)))}catch{res.writeHead(503);res.end()}});
 await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));
 const fetcher=(u,init)=>new Promise((resolve,reject)=>{const req=request(u,{method:init.method,headers:init.headers,signal:init.signal,ca:pem},res=>resolve(new Response(Readable.toWeb(res),{status:res.statusCode,headers:res.headers})));req.on("error",reject);req.end()});
 const storage=createResourceReader420("https://127.0.0.1:"+server.address().port,{fetcher});
 const make=()=>createCanonicalPublication420({config,reader,wallet,media,mediaAuthority,storage});
 return {actorRef,otherRef,contracts,reader,make,lose:()=>{lost=true},deny:v=>{invalid=v},get signed(){return signed},get submitted(){return submitted},get placements(){return placements},get docs(){return docs},get reads(){return reads},async readDocument(integrity){for(const o of rows.values())if(o.shard_root===integrity.slice(2))return JSON.parse((await readFile(join(dir,o.object_id))).toString());throw Error("public document missing")},async close(){await new Promise(resolve=>server.close(resolve));await rm(dir,{recursive:true,force:true});provider.destroy()}};
}
