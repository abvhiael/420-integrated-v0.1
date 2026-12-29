import {createServer} from "node:http";
import {boundedJson420} from "../../generate/src/media-safety.js";
import {authorizationMaterial,authorizationDigest} from "./domains.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {createPlaybackServer420} from "../../playback/src/server.mjs";
const required=(v,k)=>{if(typeof v!=="function")throw Error("MISSING_BINDING:"+k);return v};
const failure=(status,code)=>Object.assign(Error(code),{status,code});
const token=s=>typeof s==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(s);
const own=(o,k)=>Object.hasOwn(o,k);
const routes=Object.freeze([
 ["generation","getStatus",false,false],["generation","models",false,false],["generation","create",false,true],["generation","quote",false,true],["generation","submit",false,true],["generation","cancel",false,true],
 ["workspace","list",false,false],["workspace","get",false,false],["workspace","create",false,true],["workspace","update",false,true],
 ...["jobs","artifact","readExport"].map(o=>["workspace",o,false,false]),
 ...["ingest","select","favorite","save","restoreVersion","export","archive","restore","delete"].map(o=>["workspace",o,false,true]),
 ["publication","publish",false,true],["publication","status",false,false],...["readPlaylist","discover","activity","readShare"].map(o=>["community",o,true,false]),
 ...["accountState","notifications","readReport","reviewReport"].map(o=>["community",o,false,false]),
 ...["follow","favorite","createPlaylist","updatePlaylist","addItem","removeItem","reorderPlaylist","deletePlaylist","share","setPreferences","block","mute","report","moderate","appeal"].map(o=>["community",o,false,true]),
 ["charts","discover",true,false],["charts","snapshot",true,false],["awards","nominate",false,true],["awards","vote",false,true],["awards","manage",false,true],["awards","read",true,false],["awards","settlePrize",false,true]
].map(Object.freeze));
export const presentationRoutes=Object.freeze([["presentation","catalog",true,false],["presentation","detail",true,false],["presentation","offer",true,false],["presentation","royalties",false,false]].map(Object.freeze));
export const routeTable=routes;
const workerNames=Object.freeze(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"]);
const sleepLimit=5000;
// Timed-out upstream work owns a slot until it settles; a stalled adapter
// cannot create an unbounded detached background queue.
let outstanding=0;
async function deadline(fn){if(outstanding>=64)throw failure(503,"CAPACITY_EXCEEDED");outstanding++;let timer;const work=Promise.resolve().then(fn).finally(()=>{outstanding--});try{return await Promise.race([work,new Promise((_,reject)=>{timer=setTimeout(()=>reject(Error("DEPENDENCY_TIMEOUT")),sleepLimit)})])}finally{clearTimeout(timer)}}
async function verifyDiscovery(config,b){
 const resolve=required(b.registry?.resolve,"registry.resolve");
 const expected=[{id:config.serviceId,commitment:config.commitment,version:1},...Object.values(config.dependencies)];
 await Promise.all(expected.map(async entry=>{
  const x=await deadline(()=>resolve({...entry,registry:config.registry,chainId:config.chainId,networkId:config.networkId}));
  if(!x||x.id!==entry.id||x.commitment!==entry.commitment||x.version!==entry.version||x.active!==true||x.chainId!==config.chainId||x.networkId!==config.networkId||!token(x.ref)||(entry.ref&&x.ref!==entry.ref))throw Error("REGISTRY_BINDING_MISMATCH");
 }));
}
function json(res,status,body){res.writeHead(status,{"Content-Type":"application/json","Cache-Control":"no-store","X-Content-Type-Options":"nosniff"});res.end(JSON.stringify(body))}
async function body(req){
 if(!/^application\/json(?:\s*;\s*charset=utf-8)?$/i.test(req.headers["content-type"]??""))throw failure(415,"INVALID_ARGUMENT");
 let size=0,parts=[];for await(const chunk of req){size+=chunk.length;if(size>65536)throw failure(413,"INVALID_ARGUMENT");parts.push(chunk)}
 let value;try{value=JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(Buffer.concat(parts)))}catch{throw failure(400,"INVALID_ARGUMENT")}
 if(!value||typeof value!=="object"||Array.isArray(value))throw failure(400,"INVALID_ARGUMENT");try{boundedJson420(value)}catch{throw failure(400,"INVALID_ARGUMENT")}return value;
}
function bearer(req){const m=/^Bearer ([A-Za-z0-9._~-]{1,2048})$/.exec(req.headers.authorization??"");if(!m)throw failure(401,"UNAUTHORIZED");return m[1]}
function envelope(input,domain,operation,mutation,config){
 const allowed=new Set(["schemaVersion","requestId","domain","operation","resourceRef","payload","actorRef","idempotencyKey","chainId","networkId","deadline","capabilityRef","expectedRevision","sourceCheckpoint"]);
 if(Object.keys(input).some(k=>!allowed.has(k)))throw failure(400,"INVALID_ARGUMENT");
 if(input.schemaVersion!==1||!token(input.requestId)||input.domain!==domain||input.operation!==operation||!token(input.resourceRef)||!input.payload||typeof input.payload!=="object"||Array.isArray(input.payload))throw failure(400,"INVALID_ARGUMENT");
 if(mutation&&(!token(input.actorRef)||!token(input.idempotencyKey)||input.chainId!==config.chainId||input.networkId!==config.networkId))throw failure(400,"INVALID_ARGUMENT");
 if(own(input,"chainId")&&input.chainId!==config.chainId||own(input,"networkId")&&input.networkId!==config.networkId)throw failure(400,"WRONG_NETWORK");
 if(own(input,"deadline")&&(!Number.isSafeInteger(input.deadline)||input.deadline<=Date.now()))throw failure(400,"EXPIRED");
 if(own(input,"capabilityRef")&&!token(input.capabilityRef))throw failure(400,"INVALID_ARGUMENT");
}
export async function createHost420(config,bindings,{workerIntervalMs=30000}={}){
 if(!bindings||bindings.mode!==config.mode)throw Error("BINDING_MODE_MISMATCH");
 if(!Number.isSafeInteger(workerIntervalMs)||workerIntervalMs<100)throw Error("INVALID_WORKER_INTERVAL");
 const authenticate=required(bindings.authenticate,"authenticate");
 const check=required(bindings.checkDependencies,"checkDependencies");
 const close=required(bindings.close,"close");
 // Production must supply canonical, durable domain adapters; never construct default
 // in-memory stores. The existing security factories are provided to the composer.
 const surfaces=createProductionSurfaces420(bindings.authorities);
 const domains=await required(bindings.composeDomains,"composeDomains")({config,surfaces});
 for(const [domain,operation] of routes)required(domains?.[domain]?.[operation],domain+"."+operation);
 const admission=bindings.admission;
 const admit=async(scope,id)=>{if(admission&&await admission[scope](id)!==true)throw failure(429,"RATE_LIMITED")};
 const playback=createPlaybackServer420({...bindings.playback,admitListener:id=>admit("actor",id)});
 const playbackHandler=playback.listeners("request")[0];
 const workers=workerNames.map(name=>({name,run:required(bindings.workers?.[name],name),running:false,healthy:true}));
 let closing=false,ready=false,checking=null,timer;
 async function probe(){
  if(closing)return false;
  if(!checking)checking=(async()=>{try{await verifyDiscovery(config,bindings);const result=await deadline(()=>check(config));ready=result===true;return ready}catch{ready=false;return false}finally{checking=null}})();
  return checking;
 }
 if(!await probe()){await close();throw Error("DEPENDENCIES_NOT_READY")}
 async function runWorkers(){
  if(closing||!await probe())return;
  await Promise.all(workers.map(async w=>{
   if(w.running||closing)return;w.running=true;
   try{await w.run({config,domains,surfaces});w.healthy=true}catch{w.healthy=false}finally{w.running=false}
  }));
 }
 const available=async()=>!closing&&workers.every(w=>w.healthy)&&await probe();
 let inflight=0;
 const server=createServer(async(req,res)=>{
  res.setHeader("Cache-Control","no-store");res.setHeader("X-Content-Type-Options","nosniff");
  let requestId=null,held=false;
  try{
   const path=req.url??"";
   if(path.length>512)throw failure(414,"INVALID_ARGUMENT");
   if(path!=="/healthz"){if(inflight>=32)throw failure(503,"CAPACITY_EXCEEDED");inflight++;held=true;await admit("peer",req.socket.remoteAddress??"unknown");}
   if(req.method==="GET"&&/^\/internal\/420hz\/projection\/(public|notifications)$/.test(path)&&bindings.crossServiceRead){if(req.headers.origin||req.headers.cookie)throw failure(403,"FORBIDDEN");if(!await probe())throw failure(503,"DEPENDENCY_UNAVAILABLE");return json(res,200,await bindings.crossServiceRead(path.split("/").at(-1),req.headers.authorization))}
   if(req.method==="GET"&&path==="/healthz")return json(res,closing?503:200,{status:closing?"stopping":"alive"});
   if(req.method==="GET"&&path==="/readyz"){const ok=await available();return json(res,ok?200:503,{status:ok?"ready":"not_ready"})}
   if(/^\/(playback|session)\//.test(path)){
    if(req.headers.origin===config.webOrigin&&config.webOrigin){
     res.setHeader("Access-Control-Allow-Origin",config.webOrigin);res.setHeader("Vary","Origin");
     res.setHeader("Access-Control-Expose-Headers","Content-Range, Content-Length");
     if(req.method==="OPTIONS"){res.writeHead(204,{"Access-Control-Allow-Methods":"GET, POST","Access-Control-Allow-Headers":"Authorization, Range","Cache-Control":"no-store"});return res.end()}
    }else if(req.headers.origin||req.method==="OPTIONS")throw failure(403,"FORBIDDEN");
    if(!await available())throw failure(503,"DEPENDENCY_UNAVAILABLE");
    return await playbackHandler(req,res);
   }
   const route=[...routes,...(bindings.webPresentation?presentationRoutes:[])].find(([d,o])=>path==="/v1/"+d+"/"+o);
   if(!route)throw failure(404,"NOT_FOUND");
   if(req.headers.origin&&config.webOrigin===req.headers.origin){
    res.setHeader("Access-Control-Allow-Origin",config.webOrigin);res.setHeader("Vary","Origin");
    if(req.method==="OPTIONS"){res.writeHead(204,{"Access-Control-Allow-Methods":"POST","Access-Control-Allow-Headers":"Authorization, Content-Type","Cache-Control":"no-store"});return res.end()}
   }else if(req.headers.origin||req.method==="OPTIONS")throw failure(403,"FORBIDDEN");
   if(req.method!=="POST")throw failure(405,"NOT_SUPPORTED");
   const [domain,operation,publicRead,mutation]=route;
   const input=await body(req);requestId=token(input.requestId)?input.requestId:null;
   envelope(input,domain,operation,mutation,config);
   let actor=null;
   if(!publicRead||req.headers.authorization){
    actor=await deadline(()=>authenticate({token:bearer(req),...authorizationMaterial(input,config),materialDigest:authorizationDigest(input,config)}));
    if(!actor||!token(actor.actorRef)||actor.authorized!==true||actor.audience!==config.serviceId||!Number.isSafeInteger(actor.expiresAt)||actor.expiresAt<=Date.now()||(input.actorRef!==undefined&&input.actorRef!==actor.actorRef))throw failure(403,"FORBIDDEN");
    await admit("actor",actor.actorRef);
   }else if(input.actorRef!==undefined)throw failure(403,"FORBIDDEN");
   // Adapters receive the authenticated actor separately and must implement domain
   // authorization, idempotency and canonical persistence; no client-provided role is trusted.
   if(!await available())throw failure(503,"DEPENDENCY_UNAVAILABLE");
   const result=domain==="presentation"?{status:"OK",source:"420hz:presentation",sourceVersion:"1",...await bindings.webPresentation({operation,resourceRef:input.resourceRef,payload:input.payload,actor})}:await domains[domain][operation]({input,actor,config});
   if(!result||!["OK","ACCEPTED","PENDING","PARTIAL","REJECTED","FAILED"].includes(result.status)||!token(result.source)||!token(result.sourceVersion))throw failure(503,"DEPENDENCY_MISMATCH");
   const status={OK:200,ACCEPTED:202,PENDING:202,PARTIAL:200,REJECTED:403,FAILED:503}[result.status];
   return json(res,status,{...result,schemaVersion:1,requestId});
  }catch(e){if(!res.headersSent)json(res,e.status??503,{schemaVersion:1,requestId,status:"FAILED",error:typeof e.code==="string"&&/^[A-Z][A-Z0-9_]{0,63}$/.test(e.code)&&e.status&&e.status<500?e.code:["CAPACITY_EXCEEDED","DEPENDENCY_MISMATCH","STALE_STATE","INTEGRITY_MISMATCH","MALFORMED_RESULT","CREATIVE_PUBLICATION_UNVERIFIED"].includes(e.code)?e.code:"DEPENDENCY_UNAVAILABLE",source:"420hz-host",sourceVersion:"1"});else res.destroy()}finally{if(held)inflight--;}
 });
 server.maxConnections=128;server.setTimeout(30000,socket=>socket.destroy());
 server.requestTimeout=15000;server.headersTimeout=10000;server.keepAliveTimeout=5000;server.maxRequestsPerSocket=100;
 return Object.freeze({server,async start(){if(closing)throw Error("HOST_CLOSED");await new Promise((resolve,reject)=>{server.once("error",reject);server.listen(config.port,config.host,()=>{server.off("error",reject);resolve()})});timer=setInterval(()=>{void runWorkers()},workerIntervalMs);timer.unref();return server.address()},async stop(){if(closing)return;closing=true;clearInterval(timer);if(server.listening)await new Promise(resolve=>server.close(resolve));while(workers.some(w=>w.running))await new Promise(resolve=>setTimeout(resolve,25));await close()},probe});
}
