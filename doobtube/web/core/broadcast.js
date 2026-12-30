// Independent, short WebM captures. The Media owner scans and normalizes
// every clip; the client never chooses a destination or persists a credential.
const UUID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const ADDRESS=/^0x[0-9a-f]{40}$/;
const REF=/^0x[0-9a-f]{64}$/;
export const CLIP_BYTES=48*1024;
export function validateBroadcast(v,wallet,id){
 if(!v||!UUID.test(v.id)||id&&v.id!==id||!ADDRESS.test(v.controller)||wallet&&v.controller!==wallet.toLowerCase()||!REF.test(v.stream_ref)||v.protocol!=='webm-clip-v1'||!['CREATED','WAITING','LIVE','INTERRUPTED','CLOSED','EXPIRED','UNAVAILABLE'].includes(v.status)||!Number.isSafeInteger(v.sequence)||v.sequence<0||v.sequence>900||typeof v.title!=='string'||new TextEncoder().encode(v.title).length>120)throw Error('Untrusted Media broadcast response');
 return v;
}
export function validateGrant(g,wallet,id,now=Date.now()){
 const session=validateBroadcast(g?.session,wallet,id),expiry=Date.parse(g.expires_at);
 if(!/^[A-Za-z0-9_-]{43}$/.test(g.credential)||!Number.isFinite(expiry)||expiry<=now||expiry>now+91000||!['WAITING','LIVE','INTERRUPTED'].includes(session.status)||Date.parse(session.expires_at)<expiry)throw Error('Untrusted or expired broadcast grant');
 return {session,credential:g.credential,expiry};
}
export function liveClipPath(view){
 validateBroadcast(view);if(view.status!=='LIVE'||view.sequence<1)throw Error('Broadcast not live');
 return '/native/media/v1/broadcast-viewers/'+view.id+'/'+view.sequence;
}
function abortError(){return Error('Capture stopped');}
const sleep=(ms,signal)=>new Promise((resolve,reject)=>{
 if(signal.aborted){reject(abortError());return;}
 const done=()=>{signal.removeEventListener('abort',abort);resolve();};
 const abort=()=>{clearTimeout(t);signal.removeEventListener('abort',abort);reject(abortError());};
 const t=setTimeout(done,ms);signal.addEventListener('abort',abort,{once:true});
});
export function captureMime(){
 if(typeof globalThis.MediaRecorder!=='function'||!navigator.mediaDevices?.getUserMedia)return '';
 return ['video/webm;codecs=vp8,opus','video/webm;codecs=vp8','video/webm'].find(x=>MediaRecorder.isTypeSupported(x))||'';
}
export async function openCapture(audio=true){
 if(!captureMime())throw Error('This browser does not support the qualified WebM capture protocol. Use a supported Chromium/Firefox browser.');
 return navigator.mediaDevices.getUserMedia({video:{width:{ideal:160,max:320},height:{ideal:120,max:180},frameRate:{ideal:10,max:15}},audio:audio?{channelCount:1,echoCancellation:true}:false});
}
export function recordClip(stream,signal,ms=2600){
 return new Promise((resolve,reject)=>{
  if(signal.aborted||!stream.active){reject(abortError());return;}
  let rec;try{rec=new MediaRecorder(stream,{mimeType:captureMime(),videoBitsPerSecond:64000,audioBitsPerSecond:16000});}catch(e){reject(e);return;}
  let chunks=[],size=0,done=false,timer;
  const clean=()=>{clearTimeout(timer);signal.removeEventListener('abort',abort);};
  const fail=e=>{if(done)return;done=true;clean();if(rec.state!=='inactive')rec.stop();reject(e);};
  const abort=()=>fail(abortError());
  signal.addEventListener('abort',abort,{once:true});
  rec.ondataavailable=e=>{if(done)return;size+=e.data.size;if(size>CLIP_BYTES){fail(Error('Capture exceeded Media bandwidth limit. Try lower motion or disable audio.'));return;}if(e.data.size)chunks.push(e.data);};
  rec.onerror=()=>fail(Error('Camera encoder interrupted'));
  rec.onstop=async()=>{if(done)return;done=true;clean();try{const bytes=new Uint8Array(await new Blob(chunks,{type:rec.mimeType}).arrayBuffer());if(bytes.length<32||bytes.length>CLIP_BYTES||signal.aborted)throw Error('Invalid or cancelled capture');let raw='';for(let i=0;i<bytes.length;i+=4096)raw+=String.fromCharCode(...bytes.subarray(i,i+4096));resolve(btoa(raw));}catch(e){reject(e);}};
  try{rec.start();timer=setTimeout(()=>{if(rec.state!=='inactive')rec.stop();},ms);}catch(e){fail(e);}
 });
}
export async function broadcastCapture({client,id,wallet,stream,signal,guard=()=>{},onState=()=>{},key}){
 let grant=null;
 const renew=async()=>{guard();const g=await client.broadcastAction(id,'grant',{},key('grant'));guard();if(signal.aborted)throw abortError();grant=validateGrant(g,wallet,id);onState(grant.session);};
 try{
  await renew();
  while(!signal.aborted){
   guard();if(grant.expiry-Date.now()<15000)await renew();
   const data=await recordClip(stream,signal);guard();
   const sequence=grant.session.sequence+1,payload={sequence,credential:grant.credential,data};let v;
   const requestKey=key('clip');
   try{v=await client.broadcastAction(id,'clip',payload,requestKey);}
   catch(e){
    // One bounded retry of the identical sequence handles lost acknowledgements.
    if(signal.aborted||!([429,502,503,504].includes(e.status)))throw e;
    await sleep(2200,signal);guard();v=await client.broadcastAction(id,'clip',payload,requestKey);
   }
   guard();if(signal.aborted)throw abortError();
   v=validateBroadcast(v,wallet,id);if(v.sequence!==sequence||v.status!=='LIVE')throw Error('Clip was not confirmed by Media');
   grant.session=v;onState(v);
  }
 }finally{grant=null;for(const track of stream.getTracks())track.stop();}
}
