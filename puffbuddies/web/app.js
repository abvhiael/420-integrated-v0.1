import {clientState} from "./state.js";
import {createApiClient,ApiError} from "./api-client.js";
import {WalletLogin} from "./wallet-login.js";
import {mountMessenger} from "./messenger-panel.js";
import {createShell} from "./shell.js";

const $=(id)=>document.getElementById(id);
const shell=createShell();
let sessionLifecycle=null,entryLoaded=false,entryTicket=null,pendingRequests=0,previewRequest=0,profileRequest=0,routeRevision=0;
const empty=(root,message)=>{const p=document.createElement("p");p.className="empty-state";p.textContent=message;root.append(p)};
const profileName=id=>[...clientState.discovery,...clientState.matches].find(x=>x.profileId===id)?.displayName||"Selected member";
function syncAccess(){shell.setAccess({signedIn:clientState.status==="SIGNED_IN",eligible:clientState.eligibility?.state==="ELIGIBLE",active:sessionLifecycle==="ACTIVE"&&clientState.eligibility?.state==="ELIGIBLE"})}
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
  $("safety-form").reset();$("report-context").textContent="";$("safety-target").textContent="Choose a person from a profile card or conversation first."
}
function prepareReport(item){
  clearPrivateView();
  const form=$("safety-form");
  form.elements.namedItem("profileId").value=item.profileId;
  $("safety-target").textContent="Reporting: "+profileName(item.profileId);
  shell.clearOverlay();shell.go("safety",{load:false});
  form.elements.namedItem("action").value="REPORT";
  if(item.messageId){
    messageReport=item;
    $("report-context").textContent="Reporting this message. Only a reference and your statement are shared. The encrypted text stays private.";
  }
  form.elements.namedItem("category").focus();
}
function contextControls(root,profileId){
  addButton(root,"Block",()=>{if(confirm("Block this person? They will no longer be able to connect with you."))safety(profileId,"BLOCK",{})});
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
function clearMatchView(){matchRequest++;previewRequest++;shell.clearOverlay();clientState.matches=[];$("match-list")?.replaceChildren();$("messenger-panel")?.replaceChildren();$("conversation-title").textContent="Choose a mutual match to open a conversation.";$("conversation-safety").replaceChildren();}
function clearDiscoveryView(){
  discoveryRequest++;discoveryCursor=null;discoveryBusy=false;
  clientState.discovery=[];
  previewRequest++;shell.clearOverlay();$("discovery-cards")?.replaceChildren();
  if($("next-discovery"))$("next-discovery").disabled=true;
  if($("refresh-discovery"))$("refresh-discovery").disabled=false;
  if($("discovery-status"))$("discovery-status").textContent="Refresh recommendations to see current results.";
}
function populateDiscoveryPreferences(data){
  const form=$("discovery-preferences-form"),p=data.preferences;
  const areas=form.elements.namedItem("coarseArea");areas.replaceChildren();
  for(const area of ["",...(data.availableAreas||[])]){const opt=document.createElement("option");opt.value=area;opt.textContent=area||"Disable geographic discovery";areas.append(opt)}
  areas.value=p.coarseArea||"";
  const own=$("profile-form").elements.namedItem("coarseArea"),previous=own.value;own.replaceChildren(...Array.from(areas.options,x=>x.cloneNode(true)));own.value=previous||p.coarseArea||"";
  form.elements.namedItem("distanceBand").value=p.distanceBand;
  for(const [key,values] of [["discoveryModes",p.discoveryModes],["partnerCompatibility",p.cannabis?.partner_compatibility]]){
    for(const opt of form.elements.namedItem(key).options)opt.selected=(values||[]).includes(opt.value);
  }
}

const profileFields=["displayName","about","prompt","prompt2","prompt3","pronouns","relationshipIntent","lifestyle","interests"];
const cannabisFields=["use_status","methods","contexts","boundaries","partner_compatibility"];
function clearProfileMedia(){previewRequest++;profileRequest++;shell.clearOverlay();for(const id of ["profile-photo-list","profile-preview","profile-visibility-summary"])$(id)?.replaceChildren()}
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
  else {if(k==="coarseArea"&&profile[k]&&!Array.from(input.options).some(o=>o.value===profile[k])){const opt=document.createElement("option");opt.value=profile[k];opt.textContent=profile[k];input.append(opt)}input.value=profile[k]??"";}
 }
 for(const k of cannabisFields){
  const input=form.elements.namedItem(k),value=profile.cannabis?.[k];
  if(input.multiple){for(const opt of input.options)opt.selected=(value||[]).includes(opt.value)}
  else input.value=value||"PREFER_NOT_TO_SAY";
 }
}
async function photoElement(profileId,ref){
 const generation=clientState.authorityGeneration;
 const data=await api.readMedia(profileId,ref);
 if(generationOf(data)!==generation||clientState.authorityGeneration!==generation)throw new ApiError("Profile authority changed",409);
 if(data.mime!=="image/jpeg"||typeof data.data!=="string"||data.data.length>7000000||!/^[A-Za-z0-9+/]+={0,2}$/.test(data.data))throw Error("Invalid photo response");
 const img=document.createElement("img");img.alt="Authorized profile photograph";img.src="data:image/jpeg;base64,"+data.data;return img;
}
async function displayProfile(profile,{populate=true}={}){
 const epoch=authEpoch;clientState.profile=profile;clearProfileMedia();const serial=profileRequest;
 $("upload-media").disabled=!profile;$("preview-profile").disabled=!profile;$("activate-profile").disabled=true;
 $("field-visibility-form").querySelectorAll("input,select,button").forEach(el=>el.disabled=!profile);
 $("profile-progress").textContent=profile?(profile.state==="ACTIVE"?"Your profile is active. You can update it at any time.":profile.complete?"Your profile is ready. Activate when you want to meet people.":"Complete your profile, including a photo and the required details."):"Create your profile and choose what others can see.";
 if(!profile){empty($("profile-photo-list"),"No photos yet. Save your profile to add your first photo.");return;}
 sessionLifecycle=profile.state;syncAccess();
 if(populate)setProfileForm(profile);
 $("activate-profile").disabled=!profile.complete||!["PROFILE_INCOMPLETE","DEACTIVATED"].includes(profile.state);
 $("profile-visibility-summary").textContent=Object.entries(profile.visibility||{}).map(([k,v])=>k.replaceAll("_"," ")+": "+v).join(" · ");
 const refs=profile.mediaRefs||[],root=$("profile-photo-list");
 if(!refs.length)empty(root,"No photos yet. Add a photo to complete your profile.");
 for(const [i,ref] of refs.entries()){
  const card=document.createElement("article");const img=await photoElement(profile.profileId,ref);if(epoch!==authEpoch||serial!==profileRequest)return;
  const caption=document.createElement("p");caption.textContent=i===0?"First photo":"Photo "+(i+1);card.append(img,caption);
  for(const [label,action] of [["Earlier",()=>{const a=[...refs];[a[i-1],a[i]]=[a[i],a[i-1]];return a}],["Later",()=>{const a=[...refs];[a[i],a[i+1]]=[a[i+1],a[i]];return a}],["Remove",()=>refs.filter(x=>x!==ref)]]){
   const button=document.createElement("button");button.type="button";button.textContent=label;
   button.disabled=(label==="Earlier"&&i===0)||(label==="Later"&&i===refs.length-1)||(label==="Remove"&&refs.length===1&&profile.state==="ACTIVE");
   button.addEventListener("click",()=>guarded(async()=>{if(label==="Remove"&&!confirm("Remove this photo?"))return;button.disabled=true;try{const out=await api.manageMedia(action());clientState.applyAuthorityGeneration(generationOf(out));await displayProfile(out.profile);setOutput("profile-output","Photo gallery updated.");}finally{if(button.isConnected)button.disabled=false}},"profile-output"));card.append(button);
  }
  root.append(card);
 }
}
async function showPreview(profileId,audience,rootId){
 const epoch=authEpoch,serial=++previewRequest,root=$(rootId);root.replaceChildren();
 const current=()=>epoch===authEpoch&&serial===previewRequest;
 const generation=clientState.authorityGeneration;
 const out=await api.preview(profileId,audience);if(!current())return;
 if(generationOf(out)!==generation||clientState.authorityGeneration!==generation)throw new ApiError("Profile authority changed",409);
 const fields=out.fields||{};
 if(profileId){$("peer-dialog-title").textContent=safeText(fields.display_name||profileName(profileId));const dialog=$("peer-dialog");if(!dialog.open)dialog.showModal()}
 const indicators=document.createElement("div");indicators.className="chips";
 for(const label of out.indicators||[]){const item=document.createElement("span");item.className="chip";item.textContent=safeText(label).replaceAll("_"," ");indicators.append(item)}
 if(indicators.children.length)root.append(indicators);
 const photos=document.createElement("div");photos.className="preview-photos";root.append(photos);
 for(const ref of fields.media_refs||[]){const img=await photoElement(out.profileId,ref);if(!current())return;photos.append(img)}
 const labels={display_name:"Name",bio:"About",prompt_1:"A little more about me",prompt_2:"Another thing to know",prompt_3:"Something I enjoy",pronouns:"Pronouns",relationship_intent:"Looking for",lifestyle:"Lifestyle",interests:"Interests",mode:"Connection type"};
 for(const [key,value] of Object.entries(fields)){
  if(!labels[key]||typeof value!=="string"||!value)continue;
  const el=document.createElement("div"),label=document.createElement("strong"),body=document.createElement("p");
  el.className="preview-field";label.textContent=labels[key];body.textContent=key==="mode"?({DATING:"Dating",BUDDY:"Friendship",BOTH:"Dating and friendship"}[value]||value):value;el.append(label,body);root.append(el);
 }
 if(!Object.keys(fields).length)empty(root,"No profile fields are visible to this audience.");
 if(profileId){const actions=document.createElement("div");actions.className="toolbar context-actions";contextControls(actions,profileId);root.append(actions)}
}

function resetPresentation(){
  clearPrivateView();++authEpoch; clientState.clearSession();sessionLifecycle=null;entryLoaded=false;clearProfileMedia();clearDiscoveryView();clearMatchView();clearNotices();relationshipBusy=false;
  shell.setAccess({signedIn:false,eligible:false,active:false});shell.go("entry",{focus:false,load:false,replace:true});shell.feedback("");
  $("notification-preferences").reset();$("visibility-form").reset();$("lifecycle-form").reset();$("field-visibility-form").reset();$("photo-selection").textContent="";$("entry-output").textContent="Connect your wallet to get started.";
  $("discovery-preferences-form")?.reset();
  for(const id of ["discovery-cards","match-list","verification-badges","premium-list","subscription-offers","subscription-actions","notification-list"]){$(id)?.replaceChildren()}
  $("profile-form")?.reset();
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=true);
}
function entryState(data){
  const prior=clientState.authorityGeneration;clientState.applyAuthorityGeneration(generationOf(data));
  if(prior!==clientState.authorityGeneration){clearDiscoveryView();clearMatchView();clearNotices();}
  clientState.eligibility=data;syncAccess();
  if(data.state!=="ELIGIBLE"){entryLoaded=false;clientState.profile=null;clearProfileMedia();clearDiscoveryView();clearMatchView();$("profile-form").reset();}
  $("profile-form")?.querySelectorAll("input,select,textarea,button").forEach(el=>el.disabled=data.state!=="ELIGIBLE");
  if(data.state==="ELIGIBLE")$("upload-media").disabled=!clientState.profile;
  setOutput("entry-output",data.state==="ELIGIBLE"?"Adult eligibility verified. You can create or update your profile.":"Adult eligibility is not established. Complete verification with the approved Identity authority and recheck.");
}
async function hydrateEntry(){
 if(entryLoaded||clientState.eligibility?.state!=="ELIGIBLE")return;
 const epoch=authEpoch;
 const data=await api.profile();if(epoch!==authEpoch)return;
 clientState.applyAuthorityGeneration(generationOf(data));await displayProfile(data.profile||null);
 if(epoch!==authEpoch)return;
 if(data.profile){const prefs=await api.discoveryPreferences();if(epoch!==authEpoch)return;populateDiscoveryPreferences(prefs)}
 entryLoaded=true;
 if(shell.route()==="entry")shell.go(sessionLifecycle==="ACTIVE"?"discovery":"profile",{focus:false,replace:true});
}
async function enter(){
  if(suppressResume||navigator.onLine===false)return;
  const epoch=authEpoch;if(entryTicket?.epoch===epoch)return;
  const ticket={epoch};entryTicket=ticket;
  try{
    const session=await api.session();if(epoch!==authEpoch)return;
    clientState.status="SIGNED_IN";sessionLifecycle=session.state;
    const previousGeneration=clientState.authorityGeneration;clientState.applyAuthorityGeneration(generationOf(session));
    if(previousGeneration!==clientState.authorityGeneration||session.state!=="ACTIVE"){clearDiscoveryView();clearMatchView();clearNotices();if(previousGeneration!==clientState.authorityGeneration){entryLoaded=false;clearProfileMedia();}}
    syncAccess();
    if(["DELETE_REQUESTED","DELETION_IN_PROGRESS","DELETION_COMPLETE"].includes(session.state)){
      clientState.eligibility=null;syncAccess();setOutput("entry-output",session.state==="DELETION_COMPLETE"?"Account deletion complete.":"Account deletion pending.");return;
    }
    const eligibility=await api.eligibility();if(epoch!==authEpoch)return;entryState(eligibility);
    if(["PROFILE_INCOMPLETE","ACTIVE","DEACTIVATED"].includes(session.state))await hydrateEntry();
    else if(clientState.eligibility?.state==="ELIGIBLE")await hydrateEntry();
  }finally{if(entryTicket===ticket)entryTicket=null}
}


const safeText=(value)=>String(value??"");
const setOutput=(id,message,error=false)=>{
  const el=$(id); if(!el)return;
  el.textContent=safeText(message);
  el.classList.toggle("error",Boolean(error));
  if(error)shell.feedback(message,true);
};
const generationOf=(data)=>Number.isSafeInteger(data?.authorityGeneration)?data.authorityGeneration:clientState.authorityGeneration;

async function guarded(action,outputId){
  if(navigator.onLine===false){shell.feedback("You are offline. Reconnect to refresh your account.",true);return null}
  pendingRequests++;shell.busy(true);
  try{return await action();}
  catch(error){
    if(error instanceof ApiError&&error.message==="Session changed")return null;
    if(error instanceof ApiError && error.status===401)resetPresentation();
    else if(error instanceof ApiError && [403,409,410,503].includes(error.status)){
      clearPrivateView();clientState.clearDerived();clearProfileMedia();clearDiscoveryView();clearMatchView();clearNotices();for(const id of ["discovery-cards","match-list","verification-badges","premium-list","subscription-offers","subscription-actions","notification-list"])$(id)?.replaceChildren();
    }
    const messages={401:"Sign in again to continue.",403:"This action is not currently available to your account.",409:"Your account or recommendations changed. Refresh and try again.",410:"This content is no longer available.",429:"Too many requests. Try again shortly.",503:"A required service is temporarily unavailable. Try again later.",0:"Unable to connect. Check your connection and try again."};
    const message=error instanceof ApiError?(messages[error.status]||"The request could not be completed."):(error?.message||"Request denied");
    if(!(error instanceof ApiError&&error.status===401&&outputId==="entry-output"))setOutput(outputId,message,true);
    else $("entry-output").textContent="Sign in to continue.";
    return null;
  }finally{pendingRequests=Math.max(0,pendingRequests-1);shell.busy(pendingRequests>0)}
}

// Only the first four current recommendations request authorized photos, serially.
let photoQueue=Promise.resolve();
function queueCardPhoto(avatar,profileId,request){
 const epoch=authEpoch,generation=clientState.authorityGeneration;
 const current=()=>epoch===authEpoch&&generation===clientState.authorityGeneration&&request===discoveryRequest&&avatar.isConnected&&shell.route()==="discovery";
 photoQueue=photoQueue.catch(()=>{}).then(async()=>{
  if(!current())return;
  try{
   const result=await api.preview(profileId);
   if(!current()||result.profileId!==profileId)return;
   if(generationOf(result)!==generation)throw new ApiError("Profile authority changed",409);
   const ref=result.fields?.media_refs?.[0];if(!ref)return;
   const img=await photoElement(profileId,ref);
   if(current()){img.alt="";avatar.replaceChildren(img)}
  }catch(error){
   if(epoch!==authEpoch||request!==discoveryRequest)return;
   if(error instanceof ApiError&&error.status===401)resetPresentation();
   else if(error instanceof ApiError&&[403,409,410].includes(error.status)){clearDiscoveryView();shell.feedback("Recommendations changed. Refresh to continue.",true)}
   // Other photo errors leave the initials; the user can explicitly open the profile.
  }
 });
}
function renderCards(id,items,kind){
  const root=$(id);root.replaceChildren();
  for(const item of items||[]){
    const card=document.createElement("article");card.className="card";
    const name=safeText(item.displayName||item.label||"Profile");
    const avatar=document.createElement("div");avatar.className="card-avatar";avatar.setAttribute("aria-hidden","true");avatar.textContent=Array.from(name.trim())[0]?.toUpperCase()||"♡";card.append(avatar);
    const h=document.createElement("h3");h.textContent=name;card.append(h);
    if(item.summary){const p=document.createElement("p");p.textContent=safeText(item.summary);card.append(p)}
    const preview=addButton(card,"View profile",()=>guarded(()=>showPreview(item.profileId,undefined,"peer-preview"),kind==="discovery"?"discovery-status":"entry-output"));preview.className="view-profile secondary";
    const actions=document.createElement("div");actions.className="card-actions";card.append(actions);
    if(kind==="discovery"){
      for(const [key,val] of Object.entries(item.presentation||{})){if(typeof val!=="string"||!val)continue;const detail=document.createElement("p");detail.textContent=(key==="mode"?{DATING:"Dating",BUDDY:"Friendship",BOTH:"Dating and friendship"}[val]||val:val);card.insertBefore(detail,preview)}
      const pass=addButton(actions,"Pass",()=>relationship(item.profileId,"PASS",item.consentEpoch));pass.className="secondary";
      addButton(actions,"Like",()=>relationship(item.profileId,"LIKE",item.consentEpoch));
    }
    if(kind==="match"){
      addButton(actions,"Open messaging",()=>openMessenger(item.profileId,item.consentEpoch));
      const unmatch=addButton(actions,"Unmatch",()=>{if(confirm("Unmatch this person? A future connection requires new mutual consent."))safety(item.profileId,"UNMATCH",{},item.consentEpoch)});unmatch.className="secondary";
    }
    const controls=document.createElement("div");controls.className="context-actions";contextControls(controls,item.profileId);card.append(controls);root.append(card);
    if(kind==="discovery"&&root.children.length<=4)queueCardPhoto(avatar,item.profileId,discoveryRequest);
  }
  if(!root.children.length)empty(root,kind==="match"?"No matches yet. Mutual likes will appear here.":"No compatible profiles in this batch. Try refreshing or updating your preferences.");
}

async function relationship(profileId,action,consentEpoch){
  if(relationshipBusy)return;
  const epoch=authEpoch;relationshipBusy=true;
  $("discovery-cards")?.querySelectorAll("button").forEach(b=>b.disabled=true);
  try{
    const data=await guarded(()=>api.relationshipAction(profileId,action,consentEpoch),"entry-output");
    if(!data||epoch!==authEpoch)return;
    clientState.applyAuthorityGeneration(generationOf(data));
    const message=data.matched?"It’s a match! You can now open a private conversation.":action==="LIKE"?"Like sent privately.":"Profile passed.";
    shell.feedback(message);setOutput("entry-output",message);
    clearDiscoveryView();clearMatchView();
    if(data.matched)await loadMatches();
    await loadDiscovery();
  }finally{if(epoch===authEpoch){relationshipBusy=false;$("discovery-cards")?.querySelectorAll("button").forEach(b=>b.disabled=false)}}
}

async function safety(profileId,action,details,consentEpoch){
  if(!profileId){shell.feedback("Choose a person from a profile card or conversation first.",true);return;}
  if(action==="UNMATCH"&&!Number.isSafeInteger(consentEpoch)){
    const current=clientState.matches.find(x=>x.profileId===profileId);
    if(!current){setOutput("safety-output","Refresh matches before unmatching; block and report remain available.",true);return;}
    consentEpoch=current.consentEpoch;
  }
  const data=await guarded(()=>api.safetyAction(profileId,action,details,consentEpoch),"safety-output");
  if(!data)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  clearDiscoveryView();clearMatchView();
  clearPrivateView();setOutput("safety-output",safeText(data.message||action+" accepted."));shell.feedback(action==="REPORT"?"Report submitted privately.":action==="BLOCK"?"Person blocked.":"Match ended.");
  if(shell.route()==="discovery")await loadDiscovery();else if(shell.route()==="matches")await loadMatches();
}

async function openMessenger(profileId,consentEpoch){
  const epoch=authEpoch,revision=matchRequest,routeAt=routeRevision;
  const data=await guarded(()=>api.messengerEntry(profileId,consentEpoch),"entry-output");
  if(!data||epoch!==authEpoch||revision!==matchRequest||routeAt!==routeRevision)return;
  clientState.applyAuthorityGeneration(generationOf(data));
  if(data.allowed!==true||!data.context){setOutput("entry-output","Canonical Messenger entry unavailable.",true);return;}
  $("conversation-title").textContent="Conversation with "+profileName(profileId);
  shell.go("messages",{load:false});
  $("conversation-safety").replaceChildren();contextControls($("conversation-safety"),profileId);
  await guarded(()=>mountMessenger($("messenger-panel"),api,data.context,()=>epoch===authEpoch&&revision===matchRequest&&shell.route()==="messages"),"entry-output");
}
$("messenger-device").addEventListener("click",()=>guarded(async()=>{
  const epoch=authEpoch,revision=matchRequest;
  const ctx=await api.messengerContext({});
  if(epoch!==authEpoch||revision!==matchRequest)return;
  $("conversation-title").textContent="Manage your encrypted messaging device.";$("conversation-safety").replaceChildren();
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
  previewRequest++;shell.clearOverlay();$("discovery-cards").replaceChildren();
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
  $("match-list").replaceChildren();empty($("match-list"),"Loading your matches…");$("messenger-panel")?.replaceChildren();$("conversation-safety").replaceChildren();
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
  setOutput("runtime-status","");
}
boot().catch(e=>setOutput("runtime-status","PuffBuddies could not start. Reload to retry.",true));

$("connect-session").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");if(login.busy)return;const button=$("connect-session");button.disabled=true;resetPresentation();suppressResume=true;try{await login.signIn();suppressResume=false;await enter()}finally{suppressResume=false;button.disabled=false}},"entry-output"));
$("clear-session").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");suppressResume=true;await login.signOut(false);setOutput("entry-output","Signed out of this browser.");shell.feedback("Signed out of this browser.")},"entry-output"));
$("clear-all-sessions").addEventListener("click",()=>guarded(async()=>{if(!login)throw new Error("Sign-in unavailable.");suppressResume=true;await login.signOut(true);setOutput("entry-output","Signed out of all current PuffBuddies sessions.");shell.feedback("Signed out of all devices.")},"entry-output"));

$("check-session").addEventListener("click",()=>guarded(async()=>{
  const data=await api.session();clientState.applyAuthorityGeneration(generationOf(data));setOutput("entry-output",safeText(data.status||"Session current."));
},"entry-output"));

$("check-eligibility").addEventListener("click",()=>guarded(async()=>{
  const data=await api.eligibility();entryState(data);await hydrateEntry();
},"entry-output"));

$("load-profile").addEventListener("click",()=>guarded(async()=>{
  const data=await api.profile();clientState.applyAuthorityGeneration(generationOf(data));await displayProfile(data.profile||null);
  if(data.profile){const prefs=await api.discoveryPreferences();populateDiscoveryPreferences(prefs)}
  setOutput("profile-output",clientState.profile?"Profile loaded.":"Create your profile to get started.");
  await loadVerification();
},"profile-output"));

$("profile-form").addEventListener("submit",(ev)=>{ev.preventDefault();guarded(async()=>{
  const data=readProfileForm(ev.currentTarget);
  const out=await api.saveProfile(data);clientState.applyAuthorityGeneration(generationOf(out));
  clearDiscoveryView();await displayProfile(out.profile);const prefs=await api.discoveryPreferences();populateDiscoveryPreferences(prefs);setOutput("profile-output","Profile saved.");shell.feedback("Profile saved.");
},"profile-output")});

$("upload-media").addEventListener("click",()=>guarded(async()=>{
  const file=$("profile-media").files?.[0];
  if(!file) throw new Error("Choose a JPEG, PNG or WebP profile photo first.");
  const data=await api.uploadMedia(file);clientState.applyAuthorityGeneration(generationOf(data));
  $("profile-media").value="";$("photo-selection").textContent="";const profile=await api.profile();clientState.applyAuthorityGeneration(generationOf(profile));await displayProfile(profile.profile);setOutput("profile-output","Profile photo added.");shell.feedback("Profile photo added.");
},"profile-output"));

$("activate-profile").addEventListener("click",()=>guarded(async()=>{const out=await api.lifecycle("REACTIVATE");clientState.applyAuthorityGeneration(generationOf(out));const profile=await api.profile();clientState.applyAuthorityGeneration(generationOf(profile));await displayProfile(profile.profile);setOutput("profile-output","Profile activated.");shell.feedback("Your profile is active. You can now discover people.");shell.go("discovery");},"profile-output"));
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
function clearNotices(){notificationRequest++;clientState.notifications=[];$("notification-list")?.replaceChildren();shell.unread(0);if($("notification-unread"))$("notification-unread").textContent="";}
async function refreshNotices(){
  const epoch=authEpoch,serial=++notificationRequest;
  const data=await api.notifications();
  if(epoch!==authEpoch||serial!==notificationRequest)return;
  clientState.cacheNotifications(data.items||[],generationOf(data));
  const root=$("notification-list");root.replaceChildren();
  const allowed=new Set(["MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"]);
  for(const item of clientState.notifications){
    if(!allowed.has(item.kind)||item.authoritative!==false||!/^[0-9a-f]{64}$/.test(item.notificationId)||typeof item.read!=="boolean")continue;
    const b=document.createElement("button");b.type="button";b.textContent=(item.read?"":"Unread — ")+item.label;b.dataset.unread=String(!item.read);
    b.addEventListener("click",()=>guarded(async()=>{
      const prior=authEpoch;
      const result=await api.openNotification(item.notificationId);
      if(prior!==authEpoch||result.authoritative!==false||!["matches","settings","entry","safety"].includes(result.route))return;
      clientState.applyAuthorityGeneration(generationOf(result));
      clearNotices();
      shell.go(result.route);
      await refreshNotices();
    },"notification-list"));root.append(b);
  }
  $("notification-unread").textContent=String(data.unread??0)+" unread";shell.unread(Number.isSafeInteger(data.unread)?data.unread:0);
  if(!root.children.length)empty(root,"You’re all caught up. New activity will appear here.");
}
$("refresh-notifications").addEventListener("click",()=>guarded(refreshNotices,"notification-list"));
$("load-notification-preferences").addEventListener("click",()=>guarded(async()=>{
  const data=await api.notificationPreferences();
  clientState.applyAuthorityGeneration(generationOf(data));
  for(const k of ["matches","messages","account","safety"])$("notification-preferences").elements.namedItem("notify-"+k).checked=data.preferences[k]===true;
},"notification-list"));
$("notification-preferences").addEventListener("submit",ev=>{
  ev.preventDefault();const values={};for(const k of ["matches","messages","account","safety"])values[k]=ev.currentTarget.elements.namedItem("notify-"+k).checked;
  guarded(async()=>{await api.saveNotificationPreferences(values);clearNotices();await refreshNotices()},"notification-list");
});
document.addEventListener("visibilitychange",()=>{if(document.hidden)clearNotices();else if(clientState.status==="SIGNED_IN")guarded(refreshNotices,"notification-list")});

$("safety-form").addEventListener("submit",(ev)=>{ev.preventDefault();const f=new FormData(ev.currentTarget);
  const details={note:f.get("details")||"",category:f.get("category")};
  if(messageReport&&f.get("profileId")===messageReport.profileId&&f.get("action")==="REPORT"){
    details.messageId=messageReport.messageId;details.consentEpoch=messageReport.consentEpoch;
  }
  if(f.get("action")!=="REPORT"&&!confirm("Confirm this safety action?"))return;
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
  clientState.applyAuthorityGeneration(generationOf(data));sessionLifecycle=data.state||null;entryLoaded=false;syncAccess();clearDiscoveryView();setOutput("settings-output",safeText(data.state||"Lifecycle updated."));shell.feedback("Account participation updated.");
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
    card.dataset.tier=offer.tier;price.className="plan-price";
    name.textContent="PuffBuddies "+({FREE:"Free",PLUS:"Plus",PREMIUM:"Premium"})[offer.tier];
    const usd=(offer.usdCents/100).toFixed(2);
    const native=subscriptionNative(offer.nativeUnits);
    price.textContent="$"+usd+" USD / "+native+(offer.tier==="FREE"?"":" per month (estimate)");
    const names={ADVANCED_FILTERS:"Advanced filters",LIKED_YOU:"See who liked you",INCOGNITO:"Incognito mode",PROFILE_CUSTOMIZATION:"Profile customization",UNDO_REWIND:"Undo / rewind",COSMETIC:"Cosmetic items"};
    features.textContent=(offer.features||[]).map(x=>names[x]||safeText(x)).join(" · ")||"All core features and safety controls";
    card.append(name,price,features);
    if(data.checkoutAvailable===true&&offer.tier!=="FREE"){
      const button=document.createElement("button");button.type="button";button.textContent="Select "+name.textContent;
      button.addEventListener("click",()=>guarded(async()=>{await api.premiumAction({action:"select",tier:offer.tier});await refreshPremium()},"premium-checkout-status"));
      card.append(button);
    }
    offers.append(card);
  }
  if(!offers.children.length)empty(offers,"Membership offers are not currently available.");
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

$("profile-media").addEventListener("change",()=>{const file=$("profile-media").files?.[0];$("photo-selection").textContent=file?"Selected: "+file.name+" · "+Math.ceil(file.size/1024)+" KB":""});
$("peer-dialog").addEventListener("close",()=>{previewRequest++});
document.addEventListener("pb-route",event=>{
  if(!api||clientState.status!=="SIGNED_IN")return;
  const route=event.detail.route;routeRevision++;previewRequest++;shell.clearOverlay();
  if(event.detail.load){
    if(route==="discovery")loadDiscovery();
    if(route==="matches")loadMatches();
    if(route==="notifications")guarded(refreshNotices,"notification-list");
    if(route==="premium")guarded(refreshPremium,"premium-list");
    if(route==="profile"&&!entryLoaded)guarded(hydrateEntry,"profile-output");
  }
  if(route!=="messages"){$("messenger-panel").replaceChildren();$("conversation-safety").replaceChildren();$("conversation-title").textContent="Choose a mutual match to open a conversation."}
  if(route!=="safety")clearPrivateView();
});
window.addEventListener("offline",()=>{resetPresentation();shell.feedback("You’re offline. Private views are cleared until your session can be revalidated.",true)});
window.addEventListener("online",()=>{shell.feedback("Connection restored. Checking your session.");guarded(enter,"entry-output")});

document.addEventListener("click",event=>{if(event.target.closest?.("button,a,summary")){$("app-error").hidden=true;}} ,true);
