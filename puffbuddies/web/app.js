import {clientState} from "./state.js";
import {createApiClient,ApiError} from "./api-client.js";
import {WalletLogin} from "./wallet-login.js";
import {mountMessenger} from "./messenger-panel.js";

const $=(id)=>document.getElementById(id);
let runtime;
let api;
let login;
let authEpoch=0;
let messageReport=null, reviewEpoch=0;
function addButton(parent,label,onClick){
  const b=document.createElement("button");b.type="button";b.textContent=label;
  b.addEventListener("click",onClick);parent.append(b);return b;
}
function clearPrivateView(){
  reviewEpoch++;$("reviews").replaceChildren();messageReport=null;
  $("safety-form").reset();$("report-context").textContent="";
}
function prepareReport(item){
  clearPrivateView();
  const form=$("safety-form");
  form.elements.namedItem("profileId").value=item.profileId;
  form.elements.namedItem("action").value="REPORT";
  if(item.messageId){
    messageReport=item;
    $("report-context").textContent="Reporting this message. Only a reference and your statement are shared. The encrypted text stays private.";
  }
  form.scrollIntoView({block:"center"});form.elements.namedItem("category").focus();
}
function contextControls(root,profileId){
  addButton(root,"Block",()=>safety(profileId,"BLOCK",{}));
  addButton(root,"Report",()=>prepareReport({profileId}));
}
document.addEventListener("pb-report",e=>prepareReport(e.detail));
$("safety-form").addEventListener("input",e=>{
  if(["profileId","action"].includes(e.target.name)){messageReport=null;$("report-context").textContent=""}
});
$("clear-reviews").addEventListener("click",clearPrivateView);
document.addEventListener("visibilitychange",()=>{if(document.hidden)clearPrivateView()});
window.addEventListener("pagehide",clearPrivateView);
$("queue").addEventListener("click",()=>showCases("QUEUE"));
$("mine").addEventListener("click",()=>showCases("MINE"));
async function showCases(operation,after=""){
  const root=$("reviews"),serial=++reviewEpoch;
  root.replaceChildren();
  const send=body=>guarded(()=>api.reviews(body),"safety-output");
  const page=await send({operation,after});
  if(!page||serial!==reviewEpoch)return;
  if(!page.items.length)root.textContent="No applicable decisions on this page.";
  for(const item of page.items){
    const card=document.createElement("article"),title=document.createElement("h3");
    title.textContent=[item.priority,item.category,item.state,item.action].join(" · ").replaceAll("_"," ");
    card.append(title);root.append(card);
    const {caseId,version}=item;
    const detail=document.createElement("p");card.append(detail);
    const reason=document.createElement("textarea");reason.maxLength=600;
    reason.placeholder=operation==="MINE"?"Why should this decision be reviewed?":"Record your reason";
    reason.setAttribute("aria-label",reason.placeholder);
    const actions=document.createElement("div");
    if(operation==="QUEUE"&&item.canOpen){
      addButton(card,"Review private statement",async()=>{
        const record=await send({operation:"OPEN",caseId,version,reason:""});
        if(!record||serial!==reviewEpoch)return;
        detail.textContent="Reporter statement (unverified) — "+record.statement;
        for(const [action,note,stamp] of record.history){
          const line=document.createElement("p");
          line.textContent=new Date(stamp*1000).toLocaleString()+" · "+action+" — "+note;
          detail.append(line);
        }
        actions.hidden=false;
      });
      actions.hidden=true;
    }
    if(item.operations.length)actions.append(reason);
    card.append(actions);
    for(const op of item.operations)addButton(actions,op.replaceAll("_"," "),async()=>{
      if(!reason.value.trim()){reason.focus();return}
      if(!confirm("Confirm "+op.toLowerCase().replaceAll("_"," ")+" for this case?"))return;
      const result=await send({operation:op,caseId,version,reason:reason.value});
      if(result&&serial===reviewEpoch){
        setOutput("safety-output","Case updated — "+result.state);
        await showCases(operation,after);
      }
    });
  }
  if(page.next)addButton(root,"Next cases",()=>showCases(operation,page.next));
  if(after)addButton(root,"First page",()=>showCases(operation));
}
let suppressResume=false;
let discoveryCursor=null;
let discoveryRequest=0;
let discoveryBusy=false;
let matchRequest=0;
let relationshipBusy=false;
function clearMatchView(){matchRequest++;clientState.matches=[];$("match-list")?.replaceChildren();$("messenger-panel")?.replaceChildren();}
function clearDiscoveryView(){
  discoveryRequest++;discoveryCursor=null;discoveryBusy=false;
  clientState.discovery=[];
  $("discovery-cards")?.replaceChildren();$("peer-preview")?.replaceChildren();
  if($("next-discovery"))$("next-discovery").disabled=true;
  if($("refresh-discovery"))$("refresh-discovery").disabled=false;
  if($("discovery-status"))$("discovery-status").textContent="Refresh recommendations to see current results.";
}
function populateDiscoveryPreferences(data){
  const form=$("discovery-preferences-form"),p=data.preferences;
  const areas=form.elements.namedItem("coarseArea");areas.replaceChildren();
  for(const area of ["",...(data.availableAreas||[])]){const opt=document.createElement("option");opt.value=area;opt.textContent=area||"Disable geographic discovery";areas.append(opt)}
  areas.value=p.coarseArea||"";
  form.elements.namedItem("distanceBand").value=p.distanceBand;
  for(const [key,values] of [["discoveryModes",p.discoveryModes],["partnerCompatibility",p.cannabis?.partner_compatibility]]){
    for(const opt of form.elements.namedItem(key).options)opt.selected=(values||[]).includes(opt.value);
  }
}

const profileFields=["displayName","about","prompt","prompt2","prompt3","pronouns","relationshipIntent","lifestyle","interests"];
const cannabisFields=["use_status","methods","contexts","boundaries","partner_compatibility"];
function clearProfileMedia(){for(const id of ["profile-photo-list","profile-preview","peer-preview","profile-visibility-summary"])$(id)?.replaceChildren()}
function readProfileForm(form){
 const data=new FormData(form),out={};
 for(const k of [...profileFields,"intent","coarseArea","distanceBand"])out[k]=String(data.get(k)??"");
 out.discoveryModes=data.getAll("discoveryModes");if(!out.discoveryModes.length)out.discoveryModes=[out.intent];
 out.cannabis={use_status:String(data.get("use_status")||"PREFER_NOT_TO_SAY")};
 for(const k of cannabisFields.slice(1))out.cannabis[k]=data.getAll(k);
 return out;
}
function setProfileForm(profile){
 const form=$("profile-form");
 for(const k of [...profileFields,"intent","coarseArea","distanceBand","discoveryModes"]){
  const input=form.elements.namedItem(k);if(!input)continue;
  if(input.multiple){for(const opt of input.options)opt.selected=(profile[k]||[]).includes(opt.value)}
  else input.value=profile[k]??"";
 }
 for(const k of cannabisFields){
  const input=form.elements.namedItem(k),value=profile.cannabis?.[k];
  if(input.multiple){for(const opt of input.options)opt.selected=(value||[]).includes(opt.value)}
  else input.value=value||"PREFER_NOT_TO_SAY";
 }
}
async function photoElement(profileId,ref){
 const data=await api.readMedia(profileId,ref);clientState.applyAuthorityGeneration(generationOf(data));
 if(data.mime!=="image/jpeg"||typeof data.data!=="string"||data.data.length>7000000||!/^[A-Za-z0-9+/]+={0,2}$/.test(data.data))throw Error("Invalid photo response");
 const img=document.createElement("img");img.alt="Authorized profile photograph";img.src="data:image/jpeg;base64,"+data.data;return img;
}
async function displayProfile(profile,{populate=true}={}){
 const epoch=authEpoch;clientState.profile=profile;clearProfileMedia();
 if(!profile)return;
 if(populate)setProfileForm(profile);
 $("activate-profile").disabled=!profile.complete||!["PROFILE_INCOMPLETE","DEACTIVATED"].includes(profile.state);
 $("profile-visibility-summary").textContent=Object.entries(profile.visibility||{}).map(([k,v])=>k.replaceAll("_"," ")+": "+v).join(" · ");
 const refs=profile.mediaRefs||[],root=$("profile-photo-list");
 for(const [i,ref] of refs.entries()){
  const card=document.createElement("article");const img=await photoElement(profile.profileId,ref);if(epoch!==authEpoch)return;
  card.append(img);
  for(const [label,action] of [["Earlier",()=>{const a=[...refs];[a[i-1],a[i]]=[a[i],a[i-1]];return a}],["Later",()=>{const a=[...refs];[a[i],a[i+1]]=[a[i+1],a[i]];return a}],["Remove",()=>refs.filter(x=>x!==ref)]]){
   const button=document.createElement("button");button.type="button";button.textContent=label;
   button.disabled=(label==="Earlier"&&i===0)||(label==="Later"&&i===refs.length-1)||(label==="Remove"&&refs.length===1&&profile.state==="ACTIVE");
   button.addEventListener("click",()=>guarded(async()=>{const out=await api.manageMedia(action());clientState.applyAuthorityGeneration(generationOf(out));await displayProfile(out.profile);},"profile-output"));card.append(button);
  }
  root.append(card);
 }
}
async function showPreview(profileId,audience,rootId){
 const epoch=authEpoch,root=$(rootId);root.replaceChildren();
 const out=await api.preview(profileId,audience);clientState.applyAuthorityGeneration(generationOf(out));
 if(epoch!==authEpoch)return;
 if(profileId)contextControls(root,profileId);
 for(const label of out.indicators||[])root.append(document.createTextNode(label.replaceAll("_"," ")));
 const fields=out.fields||{};for(const [key,value] of Object.entries(fields)){
  if(key==="media_refs")continue;
  const el=document.createElement("p");el.textContent=key.replaceAll("_"," ")+": "+String(value);root.append(el);
 }
 for(const ref of fields.media_refs||[]){const img=await photoElement(out.profileId,ref);if(epoch!==authEpoch)return;root.append(img)}
 if(!root.children.length)root.textContent="No fields are visible to this audience.";
}

function resetPresentation(){
  clearPrivateView();++authEpoch; clientState.clearSession();clearProfileMedia();clearDiscoveryView();clearMatchView();relationshipBusy=false;
  $("discovery-preferences-form")?.reset();
  for(const id of ["discovery-cards","match-list","verification-badges","premium-list","subscription-offers","subscription-actions","notification-list"]){$(id)?.replaceChildren()}
  $("profile-form")?.reset();
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=true);
}
function entryState(data){
  const prior=clientState.authorityGeneration;clientState.applyAuthorityGeneration(generationOf(data));
  if(prior!==clientState.authorityGeneration){clearDiscoveryView();clearMatchView();clearNotices();}
  clientState.eligibility=data;
  if(data.state!=="ELIGIBLE"){clearProfileMedia();clearDiscoveryView();clearMatchView();}
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=data.state!=="ELIGIBLE");
  setOutput("entry-output",data.state==="ELIGIBLE"?"Adult eligibility verified. You can create or update your profile.":"Adult eligibility is not established. Complete verification with the approved Identity authority and recheck.");
}
async function enter(){
  if(suppressResume)return;
  const epoch=authEpoch;
  const session=await api.session();if(epoch!==authEpoch)return;
  clientState.status="SIGNED_IN";const previousGeneration=clientState.authorityGeneration;clientState.applyAuthorityGeneration(generationOf(session));
  if(previousGeneration!==clientState.authorityGeneration||session.state!=="ACTIVE"){clearDiscoveryView();clearMatchView();clearNotices();}
  if(["DELETE_REQUESTED","DELETION_IN_PROGRESS","DELETION_COMPLETE"].includes(session.state)){setOutput("entry-output",session.state==="DELETION_COMPLETE"?"Account deletion complete.":"Account deletion pending.");return;}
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
      clearPrivateView();clientState.clearDerived();clearProfileMedia();clearDiscoveryView();clearMatchView();for(const id of ["discovery-cards","match-list","verification-badges","premium-list","subscription-offers","subscription-actions","notification-list"])$(id)?.replaceChildren();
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
    const preview=document.createElement("button");preview.type="button";preview.textContent="View profile";preview.addEventListener("click",()=>guarded(()=>showPreview(item.profileId,undefined,"peer-preview"),"profile-output"));card.append(preview);
    if(kind==="discovery"){

      for(const [key,val] of Object.entries(item.presentation||{})){if(typeof val!=="string"||!val)continue;const detail=document.createElement("p");detail.textContent=(key==="mode"?{DATING:"Dating",BUDDY:"Friendship",BOTH:"Dating and friendship"}[val]||val:val);card.append(detail)}
      for(const action of ["LIKE","PASS"]){
        const b=document.createElement("button");b.type="button";b.textContent=action==="LIKE"?"Like":"Pass";
        b.addEventListener("click",()=>relationship(item.profileId,action,item.consentEpoch));
        card.append(b);
      }
    }
    if(kind==="match"){
      const msg=document.createElement("button");msg.type="button";msg.textContent="Open messaging";
      msg.addEventListener("click",()=>openMessenger(item.profileId,item.consentEpoch));card.append(msg);
      const unmatch=document.createElement("button");unmatch.type="button";unmatch.textContent="Unmatch";
      unmatch.addEventListener("click",()=>safety(item.profileId,"UNMATCH",{},item.consentEpoch));card.append(unmatch);
    }
    if(kind==="match"||kind==="discovery"){
      contextControls(card,item.profileId);
    }
    root.append(card);
  }
  if(!root.children.length){const p=document.createElement("p");p.textContent="No current results.";root.append(p)}
}

async function relationship(profileId,action,consentEpoch){
  if(relationshipBusy)return;
  const epoch=authEpoch;relationshipBusy=true;
  $("discovery-cards")?.querySelectorAll("button").forEach(b=>b.disabled=true);
  try{
    const data=await guarded(()=>api.relationshipAction(profileId,action,consentEpoch),"entry-output");
    if(!data||epoch!==authEpoch)return;
    clientState.applyAuthorityGeneration(generationOf(data));
    setOutput("entry-output",safeText(data.message||action+" recorded."));
    clearDiscoveryView();clearMatchView();
    if(data.matched)await loadMatches();
    await loadDiscovery();
  }finally{if(epoch===authEpoch){relationshipBusy=false;$("discovery-cards")?.querySelectorAll("button").forEach(b=>b.disabled=false)}}
}

async function safety(profileId,action,details,consentEpoch){
  if(action==="UNMATCH"&&!Number.isSafeInteger(consentEpoch)){
    const current=clientState.matches.find(x=>x.profileId===profileId);
    if(!current){setOutput("safety-output","Refresh matches before unmatching; block and report remain available.",true);return;}
    consentEpoch=current.consentEpoch;
  }
  const data=await guarded(()=>api.safetyAction(profileId,action,details,consentEpoch),"safety-output");
  if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  clearDiscoveryView();clearMatchView();
  clearPrivateView();setOutput("safety-output",safeText(data.message||action+" accepted."));
}

async function openMessenger(profileId,consentEpoch){
  const epoch=authEpoch,revision=matchRequest;
  const data=await guarded(()=>api.messengerEntry(profileId,consentEpoch),"entry-output");
  if(!data||epoch!==authEpoch||revision!==matchRequest)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  if(data.allowed!==true||!data.context){setOutput("entry-output","Canonical Messenger entry unavailable.",true);return;}
  await guarded(()=>mountMessenger($("messenger-panel"),api,data.context,()=>epoch===authEpoch&&revision===matchRequest),"entry-output");
}
$("messenger-device").addEventListener("click",()=>guarded(async()=>{
  const epoch=authEpoch,revision=matchRequest;
  const ctx=await api.messengerContext({});
  if(epoch!==authEpoch||revision!==matchRequest)return;
  await mountMessenger($("messenger-panel"),api,ctx,()=>epoch===authEpoch&&revision===matchRequest);
},"entry-output"));

async function loadVerification(){
  const data=await guarded(()=>api.verification(),"profile-output");if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  const root=$("verification-badges");root.replaceChildren();
  for(const item of data.controls||[]){
    addButton(root,(item.visible?"Hide ":"Show ")+item.kind.replaceAll("_"," ").toLowerCase()+" on profile",async()=>{
      if(await guarded(()=>api.reviews({operation:"VISIBILITY",kind:item.kind,visible:!item.visible}),"profile-output"))await loadVerification();
    });
  }
  for(const label of data.indicators||[]){const span=document.createElement("span");span.className="chip";span.textContent=safeText(label);root.append(span)}
}

async function loadDiscovery({next=false}={}){
  if(discoveryBusy||(next&&!discoveryCursor))return;
  const cursor=next?discoveryCursor:null;
  const epoch=authEpoch,request=++discoveryRequest;
  discoveryBusy=true;
  $("refresh-discovery").disabled=true;$("next-discovery").disabled=true;
  $("peer-preview").replaceChildren();$("discovery-cards").replaceChildren();
  setOutput("discovery-status","Checking current recommendations…");
  try{
    const data=await guarded(()=>api.discoveryPage(cursor),"discovery-status");
    if(!data||epoch!==authEpoch||request!==discoveryRequest)return;
    clientState.cacheDiscovery(data.items||[],generationOf(data));
    discoveryCursor=typeof data.nextCursor==="string"?data.nextCursor:null;
    renderCards("discovery-cards",clientState.discovery,"discovery");
    const message=data.status==="REFRESH_REQUIRED"?"Preferences or recommendations changed. Refresh to continue.":data.status==="EXHAUSTED"?(clientState.discovery.length?"These are the final current recommendations.":"No more compatible profiles right now. Refresh later or review your preferences."):clientState.discovery.length?"More recommendations may be available.":"No compatible profiles in this batch. Continue checking.";
    setOutput("discovery-status",message);
  }finally{
    if(epoch===authEpoch&&request===discoveryRequest){discoveryBusy=false;$("refresh-discovery").disabled=false;$("next-discovery").disabled=!discoveryCursor}
  }
}
async function loadMatches(){
  const epoch=authEpoch,request=++matchRequest;
  $("match-list").replaceChildren();$("messenger-panel")?.replaceChildren();
  const data=await guarded(()=>api.matches(),"entry-output");if(!data||epoch!==authEpoch||request!==matchRequest)return;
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
  setInterval(()=>{if(clientState.status==="SIGNED_IN"&&!document.hidden)guarded(async()=>{await enter();await refreshNotices()},"notification-list")},30000);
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
  const data=await api.profile();clientState.applyAuthorityGeneration(generationOf(data));await displayProfile(data.profile||null);
  setOutput("profile-output",clientState.profile?"Profile loaded.":"No profile returned.");
  await loadVerification();
},"profile-output"));

$("profile-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const data=readProfileForm(ev.currentTarget);
  const out=await api.saveProfile(data);clientState.applyAuthorityGeneration(generationOf(out));
  clearDiscoveryView();await displayProfile(out.profile);setOutput("profile-output","Profile saved after server authorization.");
},"profile-output")});

$("upload-media").addEventListener("click",()=>guarded(async()=>{
  const file=$("profile-media").files?.[0];
  if(!file) throw new Error("Choose a JPEG, PNG or WebP profile photo first.");
  const data=await api.uploadMedia(file);clientState.applyAuthorityGeneration(generationOf(data));
  $("profile-media").value="";const profile=await api.profile();clientState.applyAuthorityGeneration(generationOf(profile));await displayProfile(profile.profile);setOutput("profile-output","Profile photo uploaded after server authorization.");
},"profile-output"));

$("activate-profile").addEventListener("click",()=>guarded(async()=>{const out=await api.lifecycle("REACTIVATE");clientState.applyAuthorityGeneration(generationOf(out));const profile=await api.profile();clientState.applyAuthorityGeneration(generationOf(profile));await displayProfile(profile.profile);setOutput("profile-output","Profile activated.");},"profile-output"));
$("preview-profile").addEventListener("click",()=>guarded(()=>showPreview(undefined,$("preview-audience").value,"profile-preview"),"profile-output"));
$("field-visibility-form").addEventListener("submit",ev=>{ev.preventDefault();guarded(async()=>{const f=new FormData(ev.currentTarget);const out=await api.fieldVisibility(f.get("field"),f.get("visibility"));clientState.applyAuthorityGeneration(generationOf(out));await displayProfile(out.profile);},"profile-output")});
$("refresh-discovery").addEventListener("click",()=>loadDiscovery());
$("next-discovery").addEventListener("click",()=>loadDiscovery({next:true}));
$("load-discovery-preferences").addEventListener("click",()=>guarded(async()=>{const data=await api.discoveryPreferences();clientState.applyAuthorityGeneration(generationOf(data));populateDiscoveryPreferences(data);},"discovery-status"));
$("discovery-preferences-form").addEventListener("submit",ev=>{ev.preventDefault();guarded(async()=>{
  const f=new FormData(ev.currentTarget);const data=await api.saveDiscoveryPreferences({discoveryModes:f.getAll("discoveryModes"),coarseArea:f.get("coarseArea"),distanceBand:f.get("distanceBand"),partnerCompatibility:f.getAll("partnerCompatibility")});
  clientState.applyAuthorityGeneration(generationOf(data));populateDiscoveryPreferences(data);clearDiscoveryView();setOutput("discovery-status","Preferences saved. Refresh to see new recommendations.");
},"discovery-status")});
$("refresh-matches").addEventListener("click",loadMatches);

let notificationRequest=0;
function clearNotices(){notificationRequest++;clientState.notifications=[];$("notification-list")?.replaceChildren();if($("notification-unread"))$("notification-unread").textContent="";}
async function refreshNotices(){
  const epoch=authEpoch,serial=++notificationRequest;
  const data=await api.notifications();
  if(epoch!==authEpoch||serial!==notificationRequest)return;
  clientState.cacheNotifications(data.items||[],generationOf(data));
  const root=$("notification-list");root.replaceChildren();
  const allowed=new Set(["MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"]);
  for(const item of clientState.notifications){
    if(!allowed.has(item.kind)||item.authoritative!==false||!/^[0-9a-f]{64}$/.test(item.notificationId)||typeof item.read!=="boolean")continue;
    const b=document.createElement("button");b.type="button";b.textContent=(item.read?"":"Unread — ")+item.label;
    b.addEventListener("click",()=>guarded(async()=>{
      const prior=authEpoch;
      const result=await api.openNotification(item.notificationId);
      if(prior!==authEpoch||result.authoritative!==false||!["matches","settings","entry","safety"].includes(result.route))return;
      clientState.applyAuthorityGeneration(generationOf(result));
      clearNotices();
      document.getElementById(result.route)?.scrollIntoView({block:"start"});
      await refreshNotices();
    },"notification-list"));root.append(b);
  }
  $("notification-unread").textContent=String(data.unread??0)+" unread";
  if(!root.children.length)root.textContent="No current notifications.";
}
$("refresh-notifications").addEventListener("click",()=>guarded(refreshNotices,"notification-list"));
$("load-notification-preferences").addEventListener("click",()=>guarded(async()=>{
  const data=await api.notificationPreferences();
  clientState.applyAuthorityGeneration(generationOf(data));
  for(const k of ["matches","messages","account","safety"])$("notification-preferences").elements.namedItem(k).checked=data.preferences[k]===true;
},"notification-list"));
$("notification-preferences").addEventListener("submit",ev=>{
  ev.preventDefault();const values={};for(const k of ["matches","messages","account","safety"])values[k]=ev.currentTarget.elements.namedItem(k).checked;
  guarded(async()=>{await api.saveNotificationPreferences(values);clearNotices();await refreshNotices()},"notification-list");
});
document.addEventListener("visibilitychange",()=>{if(document.hidden)clearNotices();else if(clientState.status==="SIGNED_IN")guarded(refreshNotices,"notification-list")});

$("safety-form").addEventListener("submit",(ev)=>{ev.preventDefault();const f=new FormData(ev.currentTarget);
  const details={note:f.get("details")||"",category:f.get("category")};
  if(messageReport&&f.get("profileId")===messageReport.profileId&&f.get("action")==="REPORT"){
    details.messageId=messageReport.messageId;details.consentEpoch=messageReport.consentEpoch;
  }
  safety(f.get("profileId"),f.get("action"),details);
});
$("visibility-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const f=new FormData(ev.currentTarget);const data=await api.visibility(f.get("visibility"));
  clientState.applyAuthorityGeneration(generationOf(data));clearDiscoveryView();clearMatchView();clearNotices();setOutput("settings-output","Visibility updated.");
},"settings-output")});
$("lifecycle-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const f=new FormData(ev.currentTarget);
  if(f.get("action")==="DELETE_REQUEST"&&!confirm("Permanently delete your account? Safety records may be retained for case review."))return;
  const data=await api.lifecycle(f.get("action"));
  clearPrivateView();clearMatchView();clearProfileMedia();clearNotices();clientState.clearDerived();
  clientState.applyAuthorityGeneration(generationOf(data));clearDiscoveryView();setOutput("settings-output",safeText(data.state||"Lifecycle updated."));
},"settings-output")});
$("check-deletion").addEventListener("click",()=>guarded(async()=>{
  const data=await api.deletionStatus();clientState.applyAuthorityGeneration(generationOf(data));
  setOutput("settings-output",safeText(data.state||"Deletion status unavailable."));
},"settings-output"));

function subscriptionNative(value){
  if(typeof value!=="string"||!/^(0|[1-9][0-9]{0,77})$/.test(value))return "Unavailable";
  const units=BigInt(value),scale=10n**18n,part=(units%scale).toString().padStart(18,"0").replace(/0+$/,"");
  return (units/scale).toString()+(part?"."+part:"")+" $420";
}
async function refreshPremium(){
  const data=await api.premium();clientState.applyAuthorityGeneration(generationOf(data));clientState.premium=data.features||[];
  const root=$("premium-list");root.replaceChildren();
  for(const feature of clientState.premium){const span=document.createElement("span");span.className="chip";span.textContent=safeText(feature);root.append(span)}
  if(!root.children.length)root.textContent="No active premium features.";
  const offers=$("subscription-offers");offers.replaceChildren();
  for(const offer of data.offers||[]){
    if(!["FREE","PLUS","PREMIUM"].includes(offer.tier)||!Number.isSafeInteger(offer.usdCents)||offer.usdCents<0)continue;
    const card=document.createElement("article"),name=document.createElement("h3"),price=document.createElement("p"),features=document.createElement("p");
    name.textContent="PuffBuddies "+({FREE:"Free",PLUS:"Plus",PREMIUM:"Premium"})[offer.tier];
    const usd=(offer.usdCents/100).toFixed(2);
    const native=subscriptionNative(offer.nativeUnits);
    price.textContent="$"+usd+" USD / "+native+(offer.tier==="FREE"?"":" per month (estimate)");
    features.textContent=(offer.features||[]).map(safeText).join(" · ")||"All core features and safety controls";
    card.append(name,price,features);
    if(data.checkoutAvailable===true&&offer.tier!=="FREE"){
      const button=document.createElement("button");button.type="button";button.textContent="Select "+name.textContent;
      button.addEventListener("click",()=>guarded(async()=>{await api.premiumAction({action:"select",tier:offer.tier});await refreshPremium()},"premium-checkout-status"));
      card.append(button);
    }
    offers.append(card);
  }
  $("premium-checkout-status").textContent=data.checkoutAvailable===true
    ? "Review the current 420Pay quote before approving payment. Renewal is manual; no automatic charges."
    : "Checkout is unavailable until current pricing and 420Pay are verified. Core safety and consent controls remain free.";
  const actions=$("subscription-actions");actions.replaceChildren();
  const subscription=data.subscription;
  if(subscription){
    const summary=document.createElement("p");
    summary.textContent="Current: "+safeText(subscription.activeTier)+" · Next: "+safeText(subscription.nextTier);
    if(Number.isSafeInteger(subscription.activeUntil))summary.textContent+=" · Paid until "+new Date(subscription.activeUntil*1000).toLocaleString();
    actions.append(summary);
    if(subscription.nextTier!=="FREE"){
      const cancel=document.createElement("button");cancel.type="button";cancel.textContent="Cancel future subscription";
      cancel.addEventListener("click",()=>guarded(async()=>{await api.premiumAction({action:"cancel"});await refreshPremium()},"premium-checkout-status"));
      actions.append(cancel);
    }
    const pending=subscription.pending;
    if(pending){
      const message=document.createElement("p");message.textContent="Pending "+safeText(pending.tier)+": $"+(pending.usdCents/100).toFixed(2)+" USD / "+subscriptionNative(pending.nativeUnits)+" (locked until "+new Date(pending.expiresAt*1000).toLocaleTimeString()+"). Refresh to recover a submitted payment.";
      if(pending.cancelled)message.textContent+=" No new checkout will be opened; existing payments are still reconciled.";
      actions.append(message);
      if(!pending.cancelled&&data.checkoutAvailable===true){
        const checkout=document.createElement("button");checkout.type="button";checkout.textContent="Prepare / recover 420Pay checkout";
        checkout.addEventListener("click",()=>guarded(async()=>{
          const result=await api.premiumAction({action:"checkout"});
          if(result.checkoutUrl){
            const url=new URL(result.checkoutUrl);
            const p=new URLSearchParams(url.hash.slice(5));
            if(url.protocol!=="https:"||url.username||url.password||url.pathname!=="/"||url.search||
               !url.hash.startsWith("#pay?")||p.size!==4||p.get("v")!=="1"||p.get("kind")!=="invoice"||
               !/^[1-9][0-9]*$/.test(p.get("chain")||"")||!/^0x[0-9a-f]{64}$/.test(p.get("id")||""))throw Error("Invalid 420Pay checkout");
            const a=document.createElement("a");a.href=url.href;a.rel="noopener noreferrer";a.target="_blank";
            const q=result.pending;
            a.textContent="Open 420Pay: $"+(q.usdCents/100).toFixed(2)+" USD / "+subscriptionNative(q.nativeUnits);
            checkout.replaceWith(a);
          }else{await refreshPremium();$("premium-checkout-status").textContent="Invoice is not yet finalized. Recover the same checkout after refreshing.";}
        },"premium-checkout-status"));
        actions.append(checkout);
      }
    }
  }
}
$("refresh-premium").addEventListener("click",()=>guarded(refreshPremium,"premium-list"));
