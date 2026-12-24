const base="/api/v1/live";
const node=(tag,s)=>{const n=document.createElement(tag);if(s!==undefined)n.textContent=s;return n;};
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function initLive(api,valid){
 const el=k=>document.getElementById("live-"+k),panel=el("panel"),status=el("status"),video=el("video"),camera=el("camera");
 let active=false,epoch=0,room="",detail=null,timer=0,watch=false,playing=0,nextPlay=1,stream=null,recorder=null,captureEpoch=0,pending=null,recordTimer=0,busy=false,lastLease=0,lastChat="",createID="";
 const current=t=>active&&valid()&&t===epoch;
 const say=s=>{status.textContent=s;};
 async function command(action,fields={},grant=false,id=room){
  const data={action,room:id,...fields};
  if(!grant)return api(base+"/commands","POST",data);
  const r=await fetch(base+"/commands",{method:"POST",credentials:"same-origin",redirect:"error",cache:"no-store",headers:{"Content-Type":"application/json","X-Media-Session":el("token").value},body:JSON.stringify(data)});
  if(!r.ok){const e=Error();e.status=r.status;throw e;}return r.json();
 }
 function pauseCamera(clearPending=false){
  captureEpoch++;clearTimeout(recordTimer);if(recorder&&recorder.state!=="inactive"){recorder.onstop=null;recorder.stop();}recorder=null;
  if(stream){for(const track of stream.getTracks())track.stop();stream=null;}camera.pause();camera.srcObject=null;if(clearPending)pending=null;
 }
 function resetPlayer(){watch=false;playing=0;nextPlay=1;video.pause();video.removeAttribute("src");video.load();}
 function detach(){clearTimeout(timer);pauseCamera(true);resetPlayer();room="";detail=null;lastLease=0;lastChat="";el("room").hidden=true;el("chat").replaceChildren();}
 function clear(){epoch++;active=false;busy=false;detach();createID="";el("token").value="";el("directory").replaceChildren();el("name").value="";el("ref").value="";el("tip").value="";panel.hidden=true;say("");}
 async function act(fn){if(!active||!valid()||busy)return;const t=epoch;busy=true;try{await fn(t);}catch(e){if(current(t))say("Live operation unavailable or denied"+(e.status?" ("+e.status+")":"")+". Refresh or reconnect with a current grant.");}finally{if(current(t))busy=false;}}
 function button(parent,label,fn){const b=node("button",label);b.type="button";b.onclick=()=>void act(fn);parent.append(b);}
 async function directory(t){const d=await api(base);if(!current(t))return;el("active").hidden=!d.available;el("directory").replaceChildren();if(!d.available){say("Livestreaming awaits operational approval.");return;}for(const r of d.rooms){if(!uuid.test(r.id))continue;const b=node("div");b.append(node("h3",r.title),node("p",r.host+" · "+r.state));button(b,"Open "+r.title,async k=>open(k,r.id));el("directory").append(b);}if(!room)say("Live streaming available. Audience capacity "+d.maxAudience+".");}
 function controls(d){
  el("room").hidden=false;el("room-title").textContent=d.title||"Stream";el("metrics").textContent=d.available?d.state+" · "+d.online+" active viewers · peak "+d.peak+(d.distinctViewers===undefined?"":" · "+d.distinctViewers+" distinct viewers"):"Stream unavailable or interrupted";
  const host=d.role==="host",mod=host||d.role==="moderator";el("host").hidden=!host;el("moderation").hidden=!mod;
  el("capture").disabled=!host||!d.available||d.state!=="live";el("end").disabled=d.state!=="live";el("send").disabled=!d.available||d.state!=="live"||d.role==="muted";el("watch").disabled=!d.available;el("tip-order").hidden=!d.tip||host||d.state!=="live"||!d.available;
  el("score-result").textContent=d.recordingHash?"Recording "+d.recordingHash+(d.approvedScore===undefined?" · independent score not approved":" · approved score "+d.approvedScore+"/100"):"";
  el("report-count").textContent=(d.reports||[]).map(x=>x.reason+": "+x.count).join(" · ");
  const serialized=JSON.stringify(d.chat||[]);if(serialized!==lastChat){lastChat=serialized;el("chat").replaceChildren();for(const m of d.chat||[]){const line=node("p",m.handle+": "+m.message);if(mod)button(line,"Hide message",async t=>{await command("hide-chat",{chatID:m.id});await refresh(t);});el("chat").append(line);}}
  const buttons=el("moderation-buttons");buttons.replaceChildren();for(const action of (host?["moderator","remove-moderator","mute","unmute","ban","unban"]:["mute","unmute","ban","unban"]))button(buttons,action,async t=>{await command(action,{handle:el("target").value});await refresh(t);});
 }
 function playNext(){
  if(!watch||!detail?.available||!room||playing||nextPlay>=detail.next)return;
  playing=nextPlay;video.src=base+"/"+room+"/segments/"+playing;video.play().catch(()=>{say("Press play in the video controls to continue.");});
 }
 video.onended=()=>{if(playing){nextPlay=playing+1;playing=0;playNext();}};
 video.onerror=()=>{if(playing){playing=0;say("Playback interrupted. Reconnect or press Play to retry.");}};
 async function refresh(t){
  const id=room;if(!id)return;let d=await api(base+"/"+id);if(!current(t)||id!==room)return;
  if(d.available&&Date.now()-lastLease>5000){await command("join",{},false,id);if(!current(t)||id!==room)return;lastLease=Date.now();d=await api(base+"/"+id);}
  if(!current(t)||id!==room)return;detail=d;controls(d);
  if(!d.available||d.state!=="live"){pauseCamera();if(!d.available){resetPlayer();say("Stream unavailable; access may have been revoked.");}}
  playNext();
 }
 function tick(t){clearTimeout(timer);timer=setTimeout(async()=>{if(!current(t)||!room)return;try{await refresh(t);}catch{if(current(t)){pauseCamera();resetPlayer();say("Connection interrupted. Open the stream again to reconnect.");}}finally{if(current(t)&&room)tick(t);}},2000);}
 async function open(t,id){if(room&&room!==id)try{await command("leave");}catch{}if(!current(t))return;detach();room=id;try{await command("join");lastLease=Date.now();}catch(e){const d=await api(base+"/"+id);if(!current(t))return;if(d.role!=="host"){detach();throw e;}}await refresh(t);if(current(t))tick(t);}
 async function sendPending(t,c,id){
  if(!pending||!current(t)||c!==captureEpoch||room!==id)return;
  const q=pending;const r=await fetch(base+"/"+id+"/segments/"+q.seq,{method:"PUT",credentials:"same-origin",redirect:"error",cache:"no-store",headers:{"Content-Type":"video/webm","X-Media-Session":el("token").value},body:q.blob});
  if(!r.ok){const e=Error();e.status=r.status;throw e;}const data=await r.json();if(!current(t)||c!==captureEpoch||room!==id)return;pending=null;detail.next=data.next;say("Broadcasting · segment "+(data.next-1)+" accepted.");
 }
 function record(t,c,id){
  if(!current(t)||c!==captureEpoch||!stream||room!==id)return;
  const mime=["video/webm;codecs=vp8,opus","video/webm;codecs=vp8","video/webm"].find(m=>MediaRecorder.isTypeSupported(m));if(!mime){pauseCamera();say("This browser cannot encode supported WebM.");return;}
  const chunks=[];let bytes=0;recorder=new MediaRecorder(stream,{mimeType:mime,videoBitsPerSecond:350000,audioBitsPerSecond:48000});
  recorder.ondataavailable=e=>{if(e.data.size){bytes+=e.data.size;if(bytes<=1048576)chunks.push(e.data);}};
  recorder.onerror=()=>{pauseCamera();say("Camera encoding interrupted.");};
  recorder.onstop=async()=>{if(!current(t)||c!==captureEpoch||room!==id)return;if(!chunks.length||bytes>1048576){pauseCamera();say("Segment exceeds encoding limit.");return;}
   pending={seq:detail.next,blob:new Blob(chunks,{type:"video/webm"})};try{await sendPending(t,c,id);if(current(t)&&c===captureEpoch&&stream)record(t,c,id);}catch{if(current(t)){pauseCamera();say("Upload interrupted. Resume camera to retry the preserved segment with a current grant.");}}};
  recorder.start();recordTimer=setTimeout(()=>{if(recorder?.state==="recording")recorder.stop();},4000);
 }
 el("refresh").onclick=()=>void act(t=>directory(t));
 el("create").onclick=()=>void act(async t=>{if(!createID)createID=crypto.randomUUID();await command("start",{ref:el("ref").value,title:el("name").value,audience:el("audience").value,tip:el("tip").value,rights:el("rights").checked,recording:el("record").checked,scoring:el("score").checked},true,createID);const id=createID;createID="";if(current(t)){await directory(t);await open(t,id);}});
 el("capture").onclick=()=>void act(async t=>{if(!room||detail?.role!=="host"||!el("token").value||!navigator.mediaDevices?.getUserMedia||!window.MediaRecorder)throw Error();const id=room;pauseCamera();await command("heartbeat",{},true,id);if(!current(t)||room!==id)return;
  const c=captureEpoch;await sendPending(t,c,id);if(!current(t)||c!==captureEpoch)return;const media=await navigator.mediaDevices.getUserMedia({video:{width:{max:640},height:{max:480},frameRate:{max:24}},audio:true});if(!current(t)||c!==captureEpoch){media.getTracks().forEach(x=>x.stop());return;}stream=media;camera.srcObject=stream;await camera.play();record(t,c,id);});
 el("pause").onclick=()=>{pauseCamera();say("Camera paused. Resume within 60 seconds to preserve the live session.");};
 el("watch").onclick=()=>{watch=true;nextPlay=detail?.state==="live"?Math.max(1,(detail?.next||1)-1):1;playing=0;playNext();};
 el("leave").onclick=()=>void act(async t=>{await command("leave");if(current(t)){detach();await directory(t);}});
 el("send").onclick=()=>void act(async t=>{await command("chat",{message:el("message").value});el("message").value="";await refresh(t);});
 el("report").onclick=()=>void act(async t=>{await command("report",{reason:el("reason").value});if(current(t))say("Report recorded for moderation.");});
 el("end").onclick=()=>void act(async t=>{pauseCamera(true);await command("end");if(current(t)){resetPlayer();await refresh(t);await directory(t);}});
 el("terminate").onclick=()=>void act(async t=>{if(!el("confirm").checked)throw Error();pauseCamera(true);await command("terminate");if(current(t)){detach();await directory(t);say("Stream terminated. Further media access revoked.");}});
 el("tip-order").onclick=()=>void act(async t=>{const o=await api(base+"/tip","POST",{room});if(current(t))say("Tip order "+o.order+" created. Host issues the canonical invoice; complete it in Creator Studio with your own Wallet. No payment has occurred.");});
 function start(){if(!valid())return;active=true;epoch++;panel.hidden=false;void act(t=>directory(t));}
 return {start,clear};
}
