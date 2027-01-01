import {clientState} from "./state.js";
import {createApiClient,ApiError} from "./api-client.js";
import {WalletLogin} from "./wallet-login.js";

const $=(id)=>document.getElementById(id);
let runtime;
let api;
let login;
let authEpoch=0;
let suppressResume=false;
function resetPresentation(){
  ++authEpoch; clientState.clearSession();
  for(const id of ["discovery-cards","match-list","verification-badges","premium-list","notification-list"]){$(id)?.replaceChildren()}
  $("profile-form")?.reset();
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=true);
}
function entryState(data){
  clientState.applyAuthorityGeneration(generationOf(data));
  clientState.eligibility=data;
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=data.state!=="ELIGIBLE");
  setOutput("entry-output",data.state==="ELIGIBLE"?"Adult eligibility verified. You can create or update your profile.":"Adult eligibility is not established. Complete verification with the approved Identity authority and recheck.");
}
async function enter(){
  if(suppressResume)return;
  const epoch=authEpoch;
  const session=await api.session();if(epoch!==authEpoch)return;
  clientState.status="SIGNED_IN";clientState.applyAuthorityGeneration(generationOf(session));
  if(session.state==="DELETION_COMPLETE"){setOutput("entry-output","Account deletion complete.");return;}
  const eligibility=await api.eligibility();if(epoch!==authEpoch)return;entryState(eligibility);
}


const safeText=(value)=>String(value??"");
const setOutput=(id,message,error=false)=>{
  const el=$(id); if(!el)return;
  el.textContent=safeText(message);
  el.classList.toggle("error",Boolean(error));
};
const generationOf=(data)=>Number.isSafeInteger(data?.authorityGeneration)?data.authorityGeneration:clientState.authorityGeneration;

async function guarded(action,outputId){
  try{return await action();}
  catch(error){
    if(error instanceof ApiError && error.status===401)resetPresentation();
    else if(error instanceof ApiError && [403,409,410,503].includes(error.status)){
      clientState.clearDerived();for(const id of ["discovery-cards","match-list","verification-badges","premium-list","notification-list"])$(id)?.replaceChildren();
    }
    setOutput(outputId,error?.message||"Request denied",true);
    return null;
  }
}

function renderCards(id,items,kind){
  const root=$(id);root.replaceChildren();
  for(const item of items||[]){
    const card=document.createElement("article");card.className="card";
    const h=document.createElement("h3");h.textContent=safeText(item.displayName||item.label||"Profile");
    card.append(h);
    if(item.summary){const p=document.createElement("p");p.textContent=safeText(item.summary);card.append(p)}
    if(kind==="discovery"){
      for(const action of ["LIKE","PASS"]){
        const b=document.createElement("button");b.type="button";b.textContent=action==="LIKE"?"Like":"Pass";
        b.addEventListener("click",()=>relationship(item.profileId,action));
        card.append(b);
      }
    }
    if(kind==="match"){
      const msg=document.createElement("button");msg.type="button";msg.textContent="Open messaging";
      msg.addEventListener("click",()=>openMessenger(item.profileId));card.append(msg);
      const unmatch=document.createElement("button");unmatch.type="button";unmatch.textContent="Unmatch";
      unmatch.addEventListener("click",()=>safety(item.profileId,"UNMATCH",{}));card.append(unmatch);
    }
    root.append(card);
  }
  if(!root.children.length){const p=document.createElement("p");p.textContent="No current results.";root.append(p)}
}

async function relationship(profileId,action){
  const data=await guarded(()=>api.relationshipAction(profileId,action),"entry-output");
  if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  setOutput("entry-output",safeText(data.message||`${action} recorded.`));
  await loadDiscovery();
}

async function safety(profileId,action,details){
  const data=await guarded(()=>api.safetyAction(profileId,action,details),"safety-output");
  if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  setOutput("safety-output",safeText(data.message||`${action} accepted.`));
}

async function openMessenger(profileId){
  const data=await guarded(()=>api.messengerEntry(profileId),"entry-output");
  if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  if(data.allowed!==true || typeof data.entryRef!=="string") {
    setOutput("entry-output","Messaging entry denied.",true);return;
  }
  const url=new URL(runtime.messengerEntry,location.origin);
  url.searchParams.set("entry",data.entryRef);
  location.assign(url.href);
}

async function loadVerification(){
  const data=await guarded(()=>api.verification(),"profile-output");if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  const root=$("verification-badges");root.replaceChildren();
  for(const label of data.indicators||[]){const span=document.createElement("span");span.className="chip";span.textContent=safeText(label);root.append(span)}
}

async function loadDiscovery(){
  const data=await guarded(()=>api.discovery(),"entry-output");if(!data)return;
  clientState.cacheDiscovery(data.items||[],generationOf(data));
  renderCards("discovery-cards",clientState.discovery,"discovery");
}
async function loadMatches(){
  const data=await guarded(()=>api.matches(),"entry-output");if(!data)return;
  clientState.cacheMatches(data.items||[],generationOf(data));
  renderCards("match-list",clientState.matches,"match");
}

async function boot(){
  runtime=await fetch("./runtime-config.json",{cache:"no-store"}).then(r=>r.ok?r.json():Promise.reject(new Error("runtime config unavailable")));
  if(runtime.deploymentStatus!=="repository-qualified-not-deployed") throw new Error("unexpected deployment status");
  api=createApiClient({apiBase:runtime.apiBase,epochProvider:()=>authEpoch});
  login=new WalletLogin({apiBase:runtime.apiBase,onInvalidate:resetPresentation});
  resetPresentation();
  await guarded(enter,"entry-output");
  window.addEventListener("focus",()=>guarded(enter,"entry-output"));
  setInterval(()=>{if(clientState.status==="SIGNED_IN")guarded(enter,"entry-output")},30000);
  setOutput("runtime-status","Repository-qualified client loaded. No live deployment is claimed.");
}
boot().catch(e=>setOutput("runtime-status",e.message,true));

$("connect-session").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");resetPresentation();suppressResume=true;await login.signIn();suppressResume=false;await enter()},"entry-output"));
$("clear-session").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");suppressResume=true;await login.signOut(false);setOutput("entry-output","Signed out of this browser.")},"entry-output"));
$("clear-all-sessions").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");suppressResume=true;await login.signOut(true);setOutput("entry-output","Signed out of all current PuffBuddies sessions.")},"entry-output"));

$("check-session").addEventListener("click",()=>guarded(async()=>{
  const data=await api.session();clientState.applyAuthorityGeneration(generationOf(data));setOutput("entry-output",safeText(data.status||"Session current."));
},"entry-output"));

$("check-eligibility").addEventListener("click",()=>guarded(async()=>{
  const data=await api.eligibility();entryState(data);
},"entry-output"));

$("load-profile").addEventListener("click",()=>guarded(async()=>{
  const data=await api.profile();clientState.applyAuthorityGeneration(generationOf(data));clientState.profile=data.profile||null;
  setOutput("profile-output",clientState.profile?"Profile loaded.":"No profile returned.");
  await loadVerification();
},"profile-output"));

$("profile-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const data=Object.fromEntries(new FormData(ev.currentTarget));
  const out=await api.saveProfile(data);clientState.applyAuthorityGeneration(generationOf(out));
  setOutput("profile-output","Profile saved after server authorization.");
},"profile-output")});

$("upload-media").addEventListener("click",()=>guarded(async()=>{
  const file=$("profile-media").files?.[0];
  if(!file) throw new Error("Choose a JPEG, PNG or WebP profile photo first.");
  const data=await api.uploadMedia(file);clientState.applyAuthorityGeneration(generationOf(data));
  $("profile-media").value="";setOutput("profile-output","Profile photo uploaded after server authorization.");
},"profile-output"));

$("refresh-discovery").addEventListener("click",loadDiscovery);
$("refresh-matches").addEventListener("click",loadMatches);

$("refresh-notifications").addEventListener("click",()=>guarded(async()=>{
  const data=await api.notifications();clientState.cacheNotifications(data.items||[],generationOf(data));
  setOutput("notification-list",clientState.notifications.map(x=>safeText(x.label||x.kind)).join("\n")||"No current notifications.");
},"notification-list"));

$("safety-form").addEventListener("submit",(ev)=>{ev.preventDefault();const f=new FormData(ev.currentTarget);
  safety(f.get("profileId"),f.get("action"),{note:f.get("details")||""});
});
$("visibility-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const f=new FormData(ev.currentTarget);const data=await api.visibility(f.get("visibility"));
  clientState.applyAuthorityGeneration(generationOf(data));setOutput("settings-output","Visibility updated.");
},"settings-output")});
$("lifecycle-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const f=new FormData(ev.currentTarget);const data=await api.lifecycle(f.get("action"));
  clientState.applyAuthorityGeneration(generationOf(data));setOutput("settings-output",safeText(data.state||"Lifecycle updated."));
},"settings-output")});
$("check-deletion").addEventListener("click",()=>guarded(async()=>{
  const data=await api.deletionStatus();clientState.applyAuthorityGeneration(generationOf(data));
  setOutput("settings-output",safeText(data.state||"Deletion status unavailable."));
},"settings-output"));

$("refresh-premium").addEventListener("click",()=>guarded(async()=>{
  const data=await api.premium();clientState.applyAuthorityGeneration(generationOf(data));clientState.premium=data.features||[];
  const root=$("premium-list");root.replaceChildren();
  for(const feature of clientState.premium){const span=document.createElement("span");span.className="chip";span.textContent=safeText(feature);root.append(span)}
  if(!root.children.length)root.textContent="No active premium features.";
},"premium-list"));

