import {createServer} from "node:http";
import {validatePcmWave420} from "../../generate/src/media-safety.js";
import {createHash,randomBytes} from "node:crypto";
const hash=b=>createHash("sha256").update(b).digest("hex");
const MAX_CHUNK=256*1024, MAX_MEDIA=32*1024*1024, MAX_SESSIONS=8;
const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
function reject(status,message){throw Object.assign(new Error(message),{status});}
function range(value,length){
  if(!value)return [0,Math.min(length-1,MAX_CHUNK-1)];
  const m=/^bytes=(\d+)-(\d*)$/.exec(value);
  if(!m)reject(416,"invalid range");
  const from=Number(m[1]),to=m[2]?Number(m[2]):Math.min(length-1,from+MAX_CHUNK-1);
  if(!Number.isSafeInteger(from)||!Number.isSafeInteger(to)||from<0||from>=length||to<from||to>=length||to-from+1>MAX_CHUNK)reject(416,"invalid range");
  return [from,to];
}
function bearer(req){const m=/^Bearer ([A-Za-z0-9._~-]{1,2048})$/.exec(req.headers.authorization||"");if(!m)reject(401,"authentication required");return m[1];}
function ref(x){if(!/^[1-9]\d{0,77}$/.test(x))reject(400,"invalid canonical ID");return x;}
export function createPlaybackServer420({authenticate,resolvePublished,loadSource,openAttestation,closeAttestation,terminateAttestation,recordQualifiedDelivery=null,admitListener=async()=>{},clock=Date.now}){
  for(const f of [authenticate,resolvePublished,loadSource,openAttestation,closeAttestation,terminateAttestation])if(typeof f!=="function")throw Error("canonical playback adapters required");
  const sessions=new Map(),active=new Set();
  const lock=new Set();
  async function terminate(id,s){sessions.delete(id);active.delete(s.listener);await terminateAttestation(id);}
  async function reapExpired(){
    for(const [id,s] of sessions){
      if(lock.has(id)||clock()-s.opened<7200000)continue;
      lock.add(id);
      try{await terminate(id,s);}finally{lock.delete(id);}
    }
  }
  async function resolve(release,recording,listener){
    const r=await resolvePublished({release,recording,listener});
    if(!r||r.entitled!==true||!["ACTIVE","DEGRADED"].includes(r.state)||!/^([0-9a-f]{64})$/.test(r.sha256)||!Number.isSafeInteger(r.durationMs)||r.durationMs<=0||typeof r.sourceRef!=="string"||!r.sourceRef||!r.revision)reject(403,"playback not authorized");
    return {release,recording,sourceRef:r.sourceRef,sha256:r.sha256,durationMs:r.durationMs,revision:r.revision,state:r.state};
  }
  return createServer(async(req,res)=>{
    res.setHeader("Cache-Control","no-store");res.setHeader("X-Content-Type-Options","nosniff");
    let id,s,held=false;
    try{
      const actor=await authenticate(bearer(req),{method:req.method,path:req.url,range:req.headers.range??null});
      if(!actor||typeof actor.listenerCommitment!=="string"||!/^[0-9a-f]{64}$/.test(actor.listenerCommitment))reject(401,"invalid session");
      const listener=actor.listenerCommitment;await admitListener(listener);
      const url=new URL(req.url,"http://localhost");
      const start=/^\/playback\/([1-9]\d*)\/([1-9]\d*)$/.exec(url.pathname);
      const action=/^\/session\/([0-9a-f]{64})\/(media|finish|terminate)$/.exec(url.pathname);
      if(req.method==="POST"&&start){
        await reapExpired();
        if(active.size>=MAX_SESSIONS||active.has(listener))reject(409,"session limit");
        active.add(listener);
        try{
          const release=ref(start[1]),recording=ref(start[2]),r=await resolve(release,recording,listener);
          const bytes=await loadSource(r.sourceRef,MAX_MEDIA);
          if(!Buffer.isBuffer(bytes)||!bytes.length||bytes.length>MAX_MEDIA||hash(bytes)!==r.sha256)reject(422,"media integrity mismatch");
          try{if(validatePcmWave420(bytes).durationMs!==r.durationMs)reject(422,"media duration mismatch")}catch{reject(422,"unsafe media structure")}
          if(!same(r,await resolve(release,recording,listener)))reject(403,"authority changed");
          id=randomBytes(32).toString("hex");
          await openAttestation({id,listener,release,recording});
          sessions.set(id,{listener,r,bytes,opened:clock(),delivered:0});
          res.writeHead(201,{"Content-Type":"application/json"});return res.end(JSON.stringify({id,media:"/session/"+id+"/media",length:bytes.length}));
        }catch(e){active.delete(listener);throw e;}
      }
      if(!action)reject(404,"not found");
      id=action[1];s=sessions.get(id);
      if(!s||s.listener!==listener)reject(404,"not found");
      if(lock.has(id))reject(409,"concurrent session operation");
      lock.add(id);held=true;
      if(req.method==="POST"&&action[2]==="terminate"){await terminate(id,s);res.writeHead(204);return res.end();}
      if(clock()-s.opened>=7200000||!same(s.r,await resolve(s.r.release,s.r.recording,listener)))reject(403,"session invalidated");
      if(req.method==="GET"&&action[2]==="media"){
        const [from,to]=range(req.headers.range,s.bytes.length);
        if(from!==s.delivered)reject(416,"sequential media required");
        const chunk=s.bytes.subarray(from,to+1);
        res.writeHead(206,{"Content-Type":"audio/wav","Accept-Ranges":"bytes","Content-Range":`bytes ${from}-${to}/${s.bytes.length}`,"Content-Length":chunk.length});
        // Count only successful delivery; an aborted transfer is not qualified.
        await new Promise((resolve,reject)=>{res.once("finish",resolve);res.once("close",()=>{if(!res.writableFinished)reject(Error("aborted media"));});res.end(chunk);});
        s.delivered=to+1;return;
      }
      if(req.method==="POST"&&action[2]==="finish"){
        if(s.delivered!==s.bytes.length||clock()-s.opened<s.r.durationMs)reject(409,"incomplete playback");
        // Persist delivery evidence before the irreversible native close. A lost
        // close response cannot invent a chart play, nor lose a finalized one.
        if(recordQualifiedDelivery)await recordQualifiedDelivery({sessionId:"0x"+id,listener:"0x"+listener,release:s.r.release,recording:s.r.recording,revision:String(s.r.revision),durationMs:s.r.durationMs,sourceRef:s.r.sourceRef,sha256:s.r.sha256,deliveredBytes:s.delivered,totalBytes:s.bytes.length});
        await closeAttestation({id,observedMs:s.r.durationMs});
        sessions.delete(id);active.delete(listener);res.writeHead(204);return res.end();
      }
      reject(405,"method not allowed");
    }catch(e){
      if(held&&s&&(!e.status||e.status===403||e.status===422)){try{await terminate(id,s);}catch{ /* local delivery already disabled; authority expiry remains fail closed */ }}
      if(!res.headersSent){res.writeHead(e.status||503,{"Content-Type":"application/json"});res.end(JSON.stringify({error:e.status&&e.status<500?(e.status===429?"rate limited":e.message):"authority unavailable"}));}
      else if(!res.writableEnded)res.destroy();
    }finally{if(held)lock.delete(id);}
  });
}
