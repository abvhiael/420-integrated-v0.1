import {createWorkspaceClient420,createEip1193OwnerWallet420} from "./workspace-client.mjs";
const el=(doc,tag,text)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=text;return n};
export function mountPrivateStudio420(doc=document,{config=globalThis.HZ420_CONFIG,wallet=globalThis.HZ420_WALLET,fetcher=fetch}={}){
 const root=doc.querySelector("#generateStudio");if(!root)return null;
 const q=id=>root.querySelector("#"+id),status=q("studioStatus");
 wallet??=createEip1193OwnerWallet420(globalThis.ethereum,()=>({account:q("workspaceAccount").value.trim().toLowerCase(),initialOwner:q("workspaceInitialOwner").value.trim().toLowerCase(),recoveryAuthority:q("workspaceRecoveryAuthority").value.trim().toLowerCase(),salt:q("workspaceSalt").value.trim().toLowerCase(),epoch:Number(q("workspaceEpoch").value)}));
 let api=null,p=null,job=null,busy=false,urls=[],pending=new Map(),epoch=0,publication=null,publicationTake=null;
 const say=s=>{status.textContent=s};
 const revoke=()=>{for(const u of urls)URL.revokeObjectURL(u);urls=[]};
 const clearPublication=()=>{publication=null;publicationTake=null;q("registerPublishPanel").hidden=true;q("publicationMetadata").value="";q("publicationMetadata").readOnly=false;q("publicationConsent").checked=false;q("publicationStages").replaceChildren();q("publicationRefs").textContent="";q("publishHandoffStatus").textContent="Registration and publication remain separately authorized."};
 const clear=()=>{epoch++;revoke();p=null;job=null;clearPublication();pending.clear();for(const id of ["takeCards","workspaceVersions","workspaceJobs","workspaceProjects","workspaceExportResult","workspaceModel"])q(id).replaceChildren();for(const id of ["studioComparison","studioProgress","studioComposer","workspacePanel","studioFailure"])q(id).hidden=true;for(const id of ["songPrompt","songLyrics","workspaceTitle","workspaceNewTitle","songGenres","songStyles","songMoods","songInstrumentation"])q(id).value="";q("workspaceMetadata").value="{}";for(const id of ["quotePrice","quoteCapacity","quoteModel","workspaceSettlement"])q(id).textContent="—";q("studioLanding").hidden=false};
 const reset=()=>{api?.disconnect?.();api=null;clear();say("Wallet disconnected. Private workspace locked.")};
 wallet?.on?.("accountsChanged",reset);wallet?.on?.("chainChanged",reset);wallet?.on?.("disconnect",reset);
 globalThis.addEventListener?.("pagehide",reset,{once:true});globalThis.addEventListener?.("hz:disconnect",reset);
 const run=fn=>async()=>{if(busy)return;busy=true;renderButtons();try{await fn()}catch(e){say(e.message)}finally{busy=false;renderButtons()}};
 const bind=(id,fn)=>q(id)?.addEventListener("click",run(fn));
 const call=async(domain,op,id,data={},options={})=>{if(!api)throw Error("Connect the verified Wallet first");const activeEpoch=epoch,value=await api.call(domain,op,id,data,options);if(activeEpoch!==epoch)throw Error("Wallet context changed");return value};
 const mutate=async(domain,op,id,data={},rev=null)=>{
  const k=JSON.stringify([domain,op,id,data,rev]);if(!pending.has(k))pending.set(k,crypto.randomUUID());
  const value=await call(domain,op,id,data,{mutation:true,idempotencyKey:pending.get(k),expectedRevision:rev});pending.delete(k);return value;
 };
 const w=(op,data={},mutation=false)=>mutation?mutate("workspace",op,p.projectId,data,p.versionHeadId):call("workspace",op,p.projectId,data);
 const controls=["Genres","Styles","Moods","Instrumentation"];
 const fields=()=>({title:q("workspaceTitle").value,promptDraft:q("songPrompt").value,lyricsDraft:q("songLyrics").value,metadataDraft:{...JSON.parse(q("workspaceMetadata").value||"{}"),mode:q("songMode").value,durationSec:Number(q("songDuration").value),controls:Object.fromEntries(controls.map(x=>[x.toLowerCase(),q("song"+x).value.split(",").map(y=>y.trim()).filter(Boolean)]))}});
 function fill(){const m=p.metadataDraft??{};q("workspaceTitle").value=p.title;q("songPrompt").value=p.promptDraft??"";q("songLyrics").value=p.lyricsDraft??"";q("workspaceMetadata").value=JSON.stringify(m);q("songMode").value=m.mode??"VOCAL";q("songDuration").value=String(m.durationSec??180);for(const k of controls)q("song"+k).value=(m.controls?.[k.toLowerCase()]??[]).join(", ")}
 function renderButtons(){const active=p?.status==="ACTIVE",selected=p?.takes?.some(t=>t.takeId===p.selectedTakeId&&t.status==="COMPLETE");for(const id of ["workspaceSaveDraft","generateSongButton","regenerateButton","workspaceArchive"])q(id).disabled=busy||!active;q("saveTakeButton").disabled=busy||!active||!selected;q("remixTakeButton").disabled=busy||!active||!selected;q("workspaceRestore").disabled=busy||p?.status!=="ARCHIVED";q("workspaceDelete").disabled=busy||!p;q("workspaceExport").disabled=busy||!p;q("workspaceSubmit").disabled=busy||job?.state!=="QUOTED";q("workspaceQuote").disabled=busy||!["DRAFT","QUOTED"].includes(job?.state)||!q("workspaceModel").options.length;q("cancelGenerationButton").disabled=busy||!job||!["DRAFT","QUOTED","SUBMITTED","RUNNING"].includes(job.state);const eligible=active&&p?.takes?.some(t=>t.takeId===p.selectedTakeId&&t.status==="COMPLETE"&&t.saved===true);q("registerPublishButton").disabled=busy||!eligible||!q("publicationConsent").checked||["PUBLISHED","REVERTED","REVOKED"].includes(publication?.status);q("publicationStatusButton").disabled=busy||!eligible;q("workspaceRefresh").disabled=busy||!job}
 async function projects(){const list=await call("workspace","list",api.account);q("workspaceProjects").replaceChildren(...list.map(x=>{const b=el(doc,"button",x.title+" ("+x.status.toLowerCase()+")");b.type="button";b.addEventListener("click",run(async()=>open(x.projectId)));return b}));q("workspacePanel").hidden=false;q("studioLanding").hidden=true}
 async function refresh(fillDraft=false){p=await w("get");if(fillDraft)fill();q("studioComposer").hidden=false;q("studioComparison").hidden=false;q("studioLanding").hidden=true;revoke();q("workspaceExportResult").replaceChildren();
  const takes=p.takes??[];q("takeCards").replaceChildren(...takes.map((t,i)=>{
   const card=el(doc,"article");card.className="take-card";card.append(el(doc,"h4","Take "+(i+1)+" — "+t.status.toLowerCase()+(t.saved?" • saved":"")));
   if(t.status==="COMPLETE"){const select=el(doc,"button",p.selectedTakeId===t.takeId?"Selected":"Select");select.type="button";select.disabled=p.status!=="ACTIVE";select.setAttribute("aria-pressed",String(p.selectedTakeId===t.takeId));select.addEventListener("click",run(async()=>{await w("select",{takeId:t.takeId},true);await refresh()}));const fav=el(doc,"button",t.favorite?"Remove favourite":"Favourite");fav.type="button";fav.disabled=p.status!=="ACTIVE";fav.addEventListener("click",run(async()=>{await w("favorite",{takeId:t.takeId,enabled:!t.favorite},true);await refresh()}));card.append(select,fav)}
   for(const [index,a] of t.artifacts.entries()){const btn=el(doc,"button",(a.kind==="MIX"?"Preview ":"Download ")+a.kind+" "+(a.label??""));btn.type="button";btn.addEventListener("click",run(async()=>{const data=await w("artifact",{takeId:t.takeId,index});const bytes=Uint8Array.from(atob(data.contentBase64),x=>x.charCodeAt(0));const isAudio=data.kind==="MIX"||data.kind==="STEM";const url=URL.createObjectURL(new Blob([bytes],{type:isAudio?"audio/wav":"application/octet-stream"}));urls.push(url);if(data.kind==="MIX"){const audio=el(doc,"audio");audio.controls=true;audio.src=url;audio.setAttribute("aria-label","Private take preview");card.append(audio)}else{const link=el(doc,"a","Download verified artifact");link.href=url;link.download=data.kind.toLowerCase()+(isAudio?".wav":".bin");card.append(link)}}));card.append(btn)}
   return card;
  }));
  q("workspaceVersions").replaceChildren(...p.versions.filter(v=>["PROJECT_CREATED","DRAFT_UPDATED"].includes(v.kind)).map(v=>{const b=el(doc,"button","Restore draft version "+v.versionNo);b.type="button";b.disabled=p.status!=="ACTIVE";b.addEventListener("click",run(async()=>{await w("restoreVersion",{versionId:v.versionId},true);await refresh(true)}));return b}));
  const jobs=await w("jobs");q("workspaceJobs").replaceChildren(...jobs.map(j=>{const b=el(doc,"button",j.state+" • "+new Date(j.createdAt).toLocaleString());b.type="button";b.addEventListener("click",run(async()=>{job=j;showJob();await refreshJob();if(["DRAFT","QUOTED"].includes(job.state))await models()}));return b}));await loadPublication();say("Private project • "+p.status.toLowerCase());renderButtons();
 }
 async function open(id){revoke();clearPublication();job=null;q("studioProgress").hidden=true;q("workspaceModel").replaceChildren();p=await call("workspace","get",id);await refresh(true)}
 function showJob(){if(!job)return;q("studioProgress").hidden=false;q("generationProgress").removeAttribute("value");q("generationProgressText").textContent=job.state;q("quotePrice").textContent=job.quote?job.quote.amount+" "+job.quote.asset:"—";q("quoteCapacity").textContent=job.quote?JSON.stringify(job.quote.capacity):"—";q("quoteModel").textContent=job.provider?job.provider.modelId+" @ "+job.provider.modelVersion:"—";q("workspaceSettlement").textContent=job.executionEvidence?.status??"No canonical settlement observed";say("Generation: "+job.state)}
 async function refreshJob(){if(!job)return;job=await call("generation","getStatus",job.jobId);showJob();if(p.status==="ACTIVE"&&["SUCCEEDED","FAILED","CANCELLED"].includes(job.state)){if(!p.takes.some(t=>t.jobId===job.jobId&&t.status!=="INCOMPLETE")){await w("ingest",{jobId:job.jobId},true);await refresh()}showJob()}}
 async function draft(){const data=fields();await w("update",data,true);await refresh()}
 async function models(){const descriptor=await call("generation","models",p.projectId);q("workspaceModel").replaceChildren(...descriptor.models.map(v=>{const o=el(doc,"option",v.modelId+" @ "+v.modelVersion);o.value=JSON.stringify([v.modelId,v.modelVersion]);return o}));say("Choose model and request authoritative quote.")}
 async function createJob(){const data=fields(),m=data.metadataDraft;await draft();job=await mutate("generation","create",p.projectId,{request:{prompt:data.promptDraft,lyrics:m.mode==="INSTRUMENTAL"?"":data.lyricsDraft,mode:m.mode,durationSec:m.durationSec,controls:m.controls}});showJob();await models()}
 bind("startGenerateButton",async()=>{const at=epoch;const connected=await createWorkspaceClient420({config,wallet,fetcher});if(epoch!==at){connected.disconnect();throw Error("Wallet context changed")}api=connected;try{await projects()}catch(e){reset();throw e}say("Verified Wallet connected. Create or open a private project.")});
 bind("workspaceCreate",async()=>{p=await mutate("workspace","create",api.account,{title:q("workspaceNewTitle").value||"Untitled project"});await projects();await refresh(true)});
 bind("workspaceSaveDraft",draft);bind("generateSongButton",createJob);bind("regenerateButton",createJob);bind("retryGenerationButton",createJob);
 bind("workspaceQuote",async()=>{if(job?.state!=="DRAFT"&&job?.state!=="QUOTED")throw Error("Create a draft job first");const [modelId,modelVersion]=JSON.parse(q("workspaceModel").value);job=await mutate("generation","quote",job.jobId,{modelId,modelVersion});showJob()});
 bind("workspaceSubmit",async()=>{if(job?.state!=="QUOTED")throw Error("Quote required");job=await mutate("generation","submit",job.jobId);showJob()});
 bind("workspaceRefresh",refreshJob);bind("cancelGenerationButton",async()=>{job=await mutate("generation","cancel",job.jobId);showJob();await refreshJob()});
 bind("saveTakeButton",async()=>{await w("save",{takeId:p.selectedTakeId},true);await refresh()});
 bind("remixTakeButton",async()=>{q("songPrompt").value="Reinterpret the selected take's musical direction: "+q("songPrompt").value;await draft();q("songPrompt").focus();say("Remix prompt saved. Reference-audio remix requires separately authorized recording consent.")});
 bind("workspaceArchive",async()=>{await w("archive",{},true);await projects();await refresh(true)});bind("workspaceRestore",async()=>{await w("restore",{},true);await projects();await refresh(true)});
 bind("workspaceDelete",async()=>{if(!globalThis.confirm("Delete this private project and revoke its access?"))return;await w("delete",{},true);clear();await projects();say("Project access revoked; storage cleanup queued.")});
 bind("workspaceExport",async()=>{const e=await w("export",{},true),data=await w("readExport",{exportId:e.exportId});const u=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:"application/json"}));urls.push(u);const a=el(doc,"a","Download private project export");a.href=u;a.download="420hz-project.json";q("workspaceExportResult").replaceChildren(a);say("Private export expires within 24 hours.")});
 function selectedSavedTake(){return p?.status==="ACTIVE"?p.takes?.find(t=>t.takeId===p.selectedTakeId&&t.status==="COMPLETE"&&t.saved===true):null}
 function publicationTemplate(t){
  const art=t.artifacts.find(x=>x.kind==="ARTWORK");
  return {title:p.title,existingCreatorId:null,creatorMetadataHash:"",compositionHash:"",workMetadataHash:"",recordingMetadataHash:"",artworkHash:art?.integrity??"",royaltyScheduleVersion:null,declarationCommitment:"",workCredits:[{profileRef:"SELF",roleSchemaVersion:null,roleCode:null}],workRightsSplit:[{profileRef:"SELF",bps:10000}],recordingCredits:[{profileRef:"SELF",roleSchemaVersion:null,roleCode:null}],recordingRightsSplit:[{profileRef:"SELF",bps:10000}]};
 }
 function displayPublication(value){
  publication=value;
  if(value?.metadata){q("publicationMetadata").value=JSON.stringify(value.metadata,null,2);q("publicationMetadata").readOnly=true}
  q("publicationStages").replaceChildren(...(value?.completedStages??[]).map(x=>el(doc,"li",x.replaceAll("_"," "))));
  q("publicationRefs").textContent=JSON.stringify(value?.refs??{},null,2);
  q("publishHandoffStatus").textContent=value?.status==="PUBLISHED"?"Release published; finalized canonical IDs verified.":value?.status==="REVERTED"?"A native transaction reverted. Registration stopped.":value?.status==="REVOKED"?"Publication access revoked.":value?.pendingStage?"Awaiting finalized transaction: "+value.pendingStage:value?"Publication in progress. Advance the next separately authorized stage.":"No publication started.";
  q("registerPublishButton").textContent=value?.status==="RUNNING"?"Advance publication":"Register & Publish";
 }
 async function loadPublication(){
  const t=selectedSavedTake();
  if(!t){clearPublication();return}
  const id=p.projectId+":"+t.takeId;
  if(publicationTake!==id){clearPublication();publicationTake=id;q("publicationMetadata").value=JSON.stringify(publicationTemplate(t),null,2)}
  q("registerPublishPanel").hidden=false;
  displayPublication(await call("publication","status",p.projectId,{takeId:t.takeId}));
 }
 bind("publicationStatusButton",loadPublication);
 q("publicationConsent").addEventListener("change",renderButtons);
 bind("registerPublishButton",async()=>{
  const t=selectedSavedTake();if(!t||!q("publicationConsent").checked)throw Error("Select and save an original take, then confirm the rights declaration.");
  const metadata=publication?.metadata??JSON.parse(q("publicationMetadata").value);
  if(!publication&&!globalThis.confirm("Begin canonical registration and publication? The master and public provenance may become public. Each transaction requires separate Wallet authorization."))return;
  const value=await mutate("publication","publish",p.projectId,{takeId:t.takeId,publication:metadata},publication?.projectRevision??p.versionHeadId);
  displayPublication(value);q("publicationMetadata").readOnly=true;
  await loadPublication();
 });
 q("workspaceDisconnect").addEventListener("click",()=>globalThis.dispatchEvent(new Event("hz:disconnect")));
 renderButtons();say("Connect verified Wallet to access private projects.");
 return {disconnect:reset};
}
if(typeof document!=="undefined"){if(document.readyState==="loading")document.addEventListener("DOMContentLoaded",()=>mountPrivateStudio420(),{once:true});else mountPrivateStudio420()}
