const SECTIONS=Object.freeze(["overview","facilities","plants","genetics","lineage","plant_history","environment","equipment","cultivation","harvests","inventory","advice","notifications","administration"]);
const MAX=500;
const PAGE_SIZE=50;
const UUID=/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const ROLES=["OWNER","MANAGER","TECHNICIAN","REVIEWER","MAINTAINER"];
const ACTION_FIELDS=Object.freeze({
 "facilities.create":["kind","label","parentId","facilityId"],"facilities.rename":["kind","id","label","revision","facilityId"],
 "administration.rename_tenant":["label","revision"],"administration.invite":["subjectId","role","facilityId","zoneId"],
 "administration.delegate":["subjectId","role","facilityId","zoneId","revision"],"administration.activate":["subjectId","revision"],
 "administration.suspend":["subjectId","revision"],"administration.revoke":["subjectId","revision"],
 "plants.create":["facilityId","zoneId","label","state","cultivarId"],"plants.transition":["id","state","revision"],
 "plants.clone":["facilityId","zoneId","label","parentId"],"plants.link":["id","parentId","kind"],"genetics.register":["label","reason"],
 "environment.register":["facilityId","zoneId","sourceId","label","kind","unit","publicKey","reason","calibratedAt","calibrationDueAt","intervalSeconds"],"environment.revoke":["id"],"environment.record":["facilityId","zoneId","label","kind","unit","amount","occurredAt"],
 "cultivation.record":["facilityId","zoneId","kind","metric","unit","amount","occurredAt","reason"],
 "harvests.record":["facilityId","zoneId","sourceId","amount","occurredAt"],
 "harvests.plan":["facilityId","zoneId","sourceId","from","to"],"harvests.export":["facilityId","zoneId","from","to"],
 "inventory.create":["facilityId","zoneId","kind","unit","label","amount"],
 "inventory.adjust":["facilityId","zoneId","sourceId","kind","amount","reason","parentId"],
 "inventory.transfer":["facilityId","zoneId","sourceId","destinationFacilityId","destinationZoneId","destinationId","amount","reason"],
 "inventory.export":["facilityId","zoneId","sourceId","jurisdiction","from","to"],
 "advice.review":["facilityId","zoneId","sourceId","state","reason"],
 "advice.consent":["facilityId","zoneId"],"advice.withdraw":["facilityId","zoneId","sourceId"],"advice.submit":["facilityId","zoneId","kind","sourceId","parentId"],
 "notifications.opt_in":["facilityId","zoneId"],"notifications.opt_out":["facilityId","zoneId"],"notifications.queue":["facilityId","zoneId","kind","sourceId"]
});
const SELECT_VALUES=Object.freeze({
 "facilities.create.kind":["FACILITY","ROOM","ZONE"],"facilities.rename.kind":["FACILITY","ROOM","ZONE"],
 "administration.invite.role":["OWNER","MANAGER","TECHNICIAN","REVIEWER","MAINTAINER"],"administration.delegate.role":["OWNER","MANAGER","TECHNICIAN","REVIEWER","MAINTAINER"],
 "plants.link.kind":["CLONE_PARENT","SEED_PARENT"],"plants.create.state":["SEED","CLONE"],"plants.transition.state":["VEGETATIVE","FLOWERING","HARVESTED","RETIRED"],
 "environment.register.kind":["temperature","humidity","light","ph","conductivity","water_level"],"environment.record.kind":["temperature","humidity","light","ph","conductivity","water_level"],
 "environment.register.unit":["C","%","lux","pH","mS/cm","cm"],"environment.record.unit":["C","%","lux","pH","mS/cm","cm"],
 "cultivation.record.kind":["NUTRIENT","IRRIGATION","ENVIRONMENT"],
 "cultivation.record.metric":["NUTRIENT_EC","NUTRIENT_PH","NUTRIENT_VOLUME","IRRIGATION_VOLUME","ENV_TEMPERATURE","ENV_HUMIDITY"],
 "cultivation.record.unit":["mS/cm","pH","L","C","%"],
 "inventory.create.kind":["SEED","CLONE","INPUT","MATERIAL","EQUIPMENT"],
 "inventory.create.unit":["each","g","kg","L","mL"],
 "inventory.adjust.kind":["RECEIVE","ADJUST_IN","ISSUE","CONSUME","ADJUST_OUT"],
 "inventory.export.jurisdiction":["GENERIC","CA-SK","CA-AB","CA-NS","CA-ON"],
 "advice.review.state":["ACCEPTED_FOR_REVIEW","REJECTED"],
 "advice.submit.kind":["PLANT","OBSERVATION"],"notifications.queue.kind":["HARVEST_RECORDED","EQUIPMENT_ALERT","AI_REVIEW_READY"]
});

export function endpoint(config,pageOrigin){
 if(!config||config.enabled!==true||typeof config.privateApiBaseUrl!=="string")return null;
 try{
  const url=new URL(config.privateApiBaseUrl);
  if(url.protocol!=="https:"||url.username||url.password||url.search||url.hash||url.pathname!=="/")return null;
  if(url.origin!==pageOrigin)return null;
  return url.origin;
 }catch{return null;}
}
export const EXTERNAL_DEFERRED="DEFERRED_FAIL_CLOSED";
export function validateExternalFeatures(value){
 const keys=["ai","compute","privateMedia","storage"];
 if(value!==undefined&&(!value||typeof value!=="object"||Array.isArray(value)||Object.keys(value).length!==keys.length||!keys.every(k=>value[k]===EXTERNAL_DEFERRED)))throw Error("Unqualified external capability");
 return Object.freeze(Object.fromEntries(keys.map(k=>[k,EXTERNAL_DEFERRED])));
}
export function validateSession(session){
 if(!session||session.version!=="grow-private-v1"||session.authenticated!==true||
 typeof session.tenantId!=="string"||!session.tenantId||
 typeof session.subjectId!=="string"||!session.subjectId||
 !Array.isArray(session.sections)||!session.sections.every(x=>SECTIONS.includes(x))||
 new Set(session.sections).size!==session.sections.length||
 !session.expiresAt||!Number.isFinite(Date.parse(session.expiresAt))||Date.parse(session.expiresAt)<=Date.now()||
 typeof session.csrf!=="string"||!/^[a-f0-9]{64}$/.test(session.csrf)||
 !Array.isArray(session.actions)||!session.actions.every(v=>typeof v==="string"&&Object.hasOwn(ACTION_FIELDS,v)&&session.sections.includes(v.split(".")[0]))||
 new Set(session.actions).size!==session.actions.length||
 (session.role!==undefined&&session.role!==""&&!ROLES.includes(session.role))||
 (session.facilityId!==undefined&&session.facilityId!==""&&!UUID.test(session.facilityId))||
 (session.zoneId!==undefined&&session.zoneId!==""&&(!UUID.test(session.zoneId)||!UUID.test(session.facilityId))))throw Error("Session unavailable");
 return Object.freeze({tenantId:session.tenantId,subjectId:session.subjectId,sections:[...session.sections],actions:[...session.actions],csrf:session.csrf,expiresAt:session.expiresAt,role:session.role||"",facilityId:session.facilityId||"",zoneId:session.zoneId||"",externalFeatures:validateExternalFeatures(session.externalFeatures)});
}
export function validatePage(payload,section,session){
 if(!session?.sections.includes(section)||!payload||payload.version!=="grow-private-v1"||
 payload.tenantId!==session.tenantId||payload.section!==section||
 !Array.isArray(payload.items)||payload.items.length>MAX||
 !payload.items.every(x=>x&&typeof x.id==="string"&&x.id&&typeof x.title==="string"&&x.title.length<=160&&
 typeof x.summary==="string"&&x.summary.length<=(section==="advice"?3500:1000)&&x.tenantId===session.tenantId&&
 (x.state===undefined||typeof x.state==="string"&&x.state.length<=60)&&
 (x.detail===undefined||typeof x.detail==="string"&&x.detail.length<=(section==="advice"?8000:2000))&&
 (x.measurement===undefined||x.measurement&&Number.isFinite(x.measurement.value)&&typeof x.measurement.unit==="string"&&x.measurement.unit.length<=20&&Number.isFinite(Date.parse(x.measurement.at)))))throw Error("Private response rejected");
 if(new Set(payload.items.map(x=>x.id)).size!==payload.items.length)throw Error("Duplicate private records");
 return payload.items.map(x=>({id:x.id,title:x.title,summary:x.summary,state:x.state||"",detail:x.detail||"",measurement:x.measurement||null}));
}
export function validatePaged(payload,section,session){
 const items=validatePage(payload,section,session);
 const page=payload.page;
 if(!page||!Number.isInteger(page.size)||page.size<1||page.size>100||items.length>page.size||
    !["list","history","trace","monitor","analytics","production","calendar","plan_history"].includes(page.mode)||
    typeof page.next!=="string"||page.next.length>2048||page.next&&!/^[A-Za-z0-9_-]+$/.test(page.next)||
    page.next&&items.length!==page.size)throw Error("Private page metadata rejected");
 return {items,page};
}
function queryKeys(section){
 const keys=["pageSize","after","search","state"];
 if(!["administration","genetics"].includes(section))keys.push("facilityId","zoneId");
 if(["cultivation","environment","harvests"].includes(section))keys.push("kind","from","to");
 if(["lineage","plant_history"].includes(section))keys.push("plantId");
 if(section==="inventory")keys.push("lotId");
 if(section==="equipment")keys.push("deviceId");
 if(section==="advice")keys.push("recommendationId");
 return keys;
}
export function privatePageQuery(section,query="",after=""){
 const params=new URLSearchParams(query);
 params.delete("after");params.set("pageSize",String(PAGE_SIZE));
 if(after)params.set("after",after);
 if([...params].some(([key])=>!queryKeys(section).includes(key))||[...params.keys()].some(key=>params.getAll(key).length!==1))throw Error("Private query denied");
 return "?"+params.toString();
}
export async function fetchPrivate(config,pageOrigin,fetcher=fetch){
 const origin=endpoint(config,pageOrigin);
 if(!origin)throw Error("Private API not configured");
 const request=async path=>{
  const r=await fetcher(origin+path,{method:"GET",credentials:"same-origin",mode:"same-origin",redirect:"error",cache:"no-store",
   headers:{Accept:"application/json"},signal:AbortSignal.timeout(10000)});
  if(!r.ok||!r.headers.get("content-type")?.toLowerCase().startsWith("application/json")){
   const err=Error("Private API unavailable");err.status=r.status;throw err;
  }
  const text=await r.text();
  if(text.length>1048576)throw Error("Private response too large");
  return JSON.parse(text);
 };
 const session=validateSession(await request("/v1/private/session"));
 const post=async(path,payload)=>{
  const prefix="/v1/private/action/";
  if(typeof path!=="string"||!path.startsWith(prefix)||!payload||typeof payload!=="object"||Array.isArray(payload))throw Error("Private action denied");
  const section=path.slice(prefix.length), action=section+"."+payload.operation;
  if(!session.sections.includes(section)||!session.actions.includes(action)||!Object.hasOwn(ACTION_FIELDS,action)||
     Object.keys(payload).some(key=>key!=="operation"&&key!=="requestId"&&!ACTION_FIELDS[action].includes(key)))throw Error("Private action denied");
  const response=await fetcher(origin+path,{method:"POST",credentials:"same-origin",mode:"same-origin",redirect:"error",cache:"no-store",
   headers:{"Content-Type":"application/json","X-CSRF-Token":session.csrf,Accept:"text/csv, application/json"},
   body:JSON.stringify(payload),signal:AbortSignal.timeout(10000)});
  if(!response.ok)throw Error("Private action denied");
  if(response.status===204)return {success:true};
  if(response.headers.get("content-type")?.toLowerCase().startsWith("text/csv")){
   const csv=await response.text();
   if(csv.length>16777216)throw Error("Export exceeds limit");
   return {csv};
  }
  throw Error("Unexpected action result");
 };
 const logout=async()=>{
  let local=false, account=false;
  try{
   const result=await fetcher(origin+"/v1/private/logout",{method:"POST",credentials:"same-origin",
    mode:"same-origin",redirect:"error",cache:"no-store",headers:{"X-CSRF-Token":session.csrf},
    signal:AbortSignal.timeout(10000)});
   local=result.status===204;
  }catch{}
  // Revoke the independent app account session even when local revocation
  // cannot be confirmed. Never report successful revocation on error.
  try{
   const result=await fetcher(origin+"/420id-api/auth/logout",{method:"POST",credentials:"same-origin",
    mode:"same-origin",redirect:"error",cache:"no-store",headers:{Accept:"application/json"},
    signal:AbortSignal.timeout(10000)});
   account=result.status===200&&result.headers.get("content-type")?.startsWith("application/json")&&(await result.json()).signedOut===true;
  }catch{}
  return {ok:local&&account,local,account};
 };
 const read=async path=>{
  const prefix="/v1/private/dashboard/";
  if(typeof path!=="string"||!path.startsWith(prefix))throw Error("Private read denied");
  const url=new URL(path,origin),section=url.pathname.slice(prefix.length);
  if(url.origin!==origin||url.pathname!==path.split("?")[0]||path.includes("#")||!session.sections.includes(section)||[...url.searchParams].some(([key])=>!queryKeys(section).includes(key))||[...url.searchParams.keys()].some(key=>url.searchParams.getAll(key).length!==1))throw Error("Private read denied");
  return request(path);
 };
 return {session,request:read,post,logout};
}
export function boot(doc=globalThis.document,win=globalThis.window){
 if(!doc||!win)return;
 const root=doc.getElementById("workspace"),status=doc.getElementById("workspace-status"),
 nav=doc.getElementById("workspace-nav"),heading=doc.getElementById("section-heading"),
 refresh=doc.getElementById("workspace-refresh"),logoutButton=doc.getElementById("workspace-logout"),
 loginButton=doc.getElementById("workspace-login"),accountLogin=doc.getElementById("workspace-account-login");
 if(!root||!status||!nav||!heading||!refresh)return;
 let api=null,selected="",generation=0,signingOut=false,expiryTimer,selectedQuery="",selectedAfter="",previousPages=[];
 const report=text=>{status.textContent=text;};
 function lock(text){
  generation++;clearTimeout(expiryTimer);api=null;selected="";selectedQuery="";selectedAfter="";previousPages=[];root.removeAttribute("aria-busy");if(logoutButton)logoutButton.hidden=true;if(loginButton)loginButton.hidden=!endpoint(win.GROW420_PRIVATE_CONFIG,win.location.origin);if(accountLogin)accountLogin.hidden=!endpoint(win.GROW420_PRIVATE_CONFIG,win.location.origin);nav.replaceChildren();root.replaceChildren();heading.textContent="Private workspace";refresh.disabled=true;report(text);
 }

 function forms(section){
  if(!api)return;
  const allowed=api.session.actions.filter(v=>v.startsWith(section+"."));
  if(section==="advice"){
   const notice=doc.createElement("p");notice.className="workspace-provider-state";notice.setAttribute("role","status");notice.textContent="External 420AI, 420Compute, private photographic processing and Storage: deferred (fail closed). No data or photos are sent. Local consent, queued references and human review remain available according to your role.";root.append(notice);
  }
  if(!allowed.length)return;
  const group=doc.createElement("section");group.className="workspace-forms";
  const title=doc.createElement("h3");title.textContent="Authorized workflows";group.append(title);
  if(section==="advice"||section==="notifications"){
   const help=doc.createElement("p");help.textContent=section==="advice"?"Grant explicit consent for a scoped plant or observation reference. Submit a local request with that consent ID; withdrawal cancels queued jobs. External dispatch is disabled; a queued reference is not a submitted provider job. Review suggestions as advice only.":"Choose opt-in or opt-out for your own facility/zone. Queue only an existing authorized harvest, equipment or AI review reference. Accepted outbox state is not proof of delivery.";group.append(help);
  }
  if(section==="harvests"||section==="inventory"){
   const help=doc.createElement("p");help.textContent=section==="harvests"?"Record observed dry weight from a harvested plant; an origin inventory lot is created atomically. Plans and forecasts are estimates, never stock. Reports are internal and unverified.":"Use exact lot and scope IDs. Harvest stock cannot be manually created or mixed with other origins. A positive harvest correction requires the original adjustment-out event ID (parent ID). Paired transfers are for compatible non-harvest lots. Exports are complete for the selected interval; if the limit is exceeded, choose a narrower UTC date range.";group.append(help);
  }
  if(section==="environment"){
   const help=doc.createElement("p");help.textContent="Register a sensor with its public Ed25519 key and declared calibration reference. Source ID is an optional existing equipment ID. Record manual readings separately. Revocation is permanent; key replacement requires a new registration. No commands or physical controls are available.";group.append(help);
  }
  if(section==="plants"||section==="genetics"||section==="cultivation"){
   const help=doc.createElement("p");help.textContent=section==="plants"?"Register an initial record, link existing parent records, or register a clone with its inherited cultivar. Use the plant IDs and revisions displayed above.":section==="genetics"?"Register reported cultivar identity, not independently verified genetic traits. Catalogue entries are immutable.":"Record observed or manually reported values only. Optional occurrence time is interpreted in your browser’s local timezone and stored in UTC. Blank uses server time. No equipment commands are issued.";group.append(help);
  }
  if(section==="administration"||section==="facilities"){
   const help=doc.createElement("p");help.textContent=section==="administration"?"Invite creates a suspended membership. An authorized offline operator must enroll both identity bindings before activation. Copy the subject and revision from its record. Leave scope blank for tenant-wide delegation; a zone requires its facility. Revocation is permanent.":"Use the IDs and revision shown in the hierarchy. For rooms, parent ID is the facility; for zones, parent ID is the room and facility ID is required. Rename a zone with its facility ID.";group.append(help);
  }
  for(const action of allowed){
   const fields=ACTION_FIELDS[action];if(!fields)continue;
   const form=doc.createElement("form");form.className="workspace-action";
   const heading=doc.createElement("h4");heading.textContent=action.split(".")[1].replaceAll("_"," ");form.append(heading);
   for(const field of fields){
    const id="grow-"+action.replace(".","-")+"-"+field;
    const wrapper=doc.createElement("label");wrapper.textContent=field.replace(/([A-Z])/g," $1");
    let input;let values=SELECT_VALUES[action+"."+field];
    if(section==="facilities"&&field==="kind"&&api.session.facilityId){values=api.session.zoneId?["ZONE"]:action==="facilities.create"?["ROOM","ZONE"]:values;}
    if(values){
     input=doc.createElement("select");
     const placeholder=doc.createElement("option");placeholder.value="";placeholder.textContent="Select…";input.append(placeholder);
     for(const value of values){const opt=doc.createElement("option");opt.value=value;opt.textContent=value;input.append(opt);}
    }else{
     input=doc.createElement("input");
     input.type=["amount","revision","intervalSeconds"].includes(field)?"number":["occurredAt","calibratedAt","calibrationDueAt","from","to"].includes(field)?"datetime-local":"text";
     if(field==="amount"){if(section!=="cultivation"&&section!=="environment")input.min="0";input.step="any";}
     if(field==="revision"){input.min="1";input.step="1";}
     if(field==="intervalSeconds"){input.min="10";input.max="3600";input.step="1";}
     if(field==="publicKey"){input.pattern="[a-f0-9]{64}";input.autocomplete="off";}
     input.maxLength=field==="reason"?1000:field==="subjectId"?180:160;
    }
    input.id=id;input.name=field;
    const bound=field==="facilityId"||field==="destinationFacilityId"?api.session.facilityId:field==="zoneId"||field==="destinationZoneId"?api.session.zoneId:"";
    if(bound){input.value=bound;input.readOnly=true;}
    input.required=!(field==="reason"&&action!=="environment.register"&&section!=="inventory"&&section!=="advice"||field==="parentId"&&section==="inventory"||field==="sourceId"&&action==="environment.register"||field==="cultivarId"||field==="occurredAt"||action==="inventory.export"&&(field==="from"||field==="to")||field==="parentId"&&section==="facilities"||field==="facilityId"&&(section==="facilities"||section==="administration")||field==="zoneId"&&section==="administration");
    wrapper.append(input);form.append(wrapper);
   }
   if(section==="facilities"){
    const kind=form.elements.namedItem("kind"),parent=form.elements.namedItem("parentId"),facility=form.elements.namedItem("facilityId");
    const adjust=()=>{if(parent)parent.required=kind.value==="ROOM"||kind.value==="ZONE";if(facility)facility.required=kind.value==="ZONE";if(parent&&kind.value==="ROOM"&&api.session.facilityId){parent.value=api.session.facilityId;parent.readOnly=true;}else if(parent)parent.readOnly=false;};
    kind.addEventListener("change",adjust);adjust();
   }
   const button=doc.createElement("button");button.type="submit";
   button.textContent=action.endsWith(".export")?"Generate internal CSV":"Submit "+action.split(".")[1];
   form.append(button);
   form.addEventListener("submit",async event=>{
    event.preventDefault();
    if(action==="administration.revoke"&&!win.confirm("Permanently revoke this membership? This cannot be reversed."))return;
    if(action==="environment.revoke"&&!win.confirm("Permanently revoke this sensor registration? This cannot be reversed."))return;
    if(action==="advice.consent"&&!win.confirm("Record local consent for minimal cultivation-advice data in this zone? External transmission is disabled."))return;
    if(action==="advice.withdraw"&&!win.confirm("Withdraw consent and revoke pending advice requests?"))return;
    button.disabled=true;
    try{
    const data={operation:action.split(".")[1],requestId:win.crypto?.randomUUID?.()};
    for(const field of fields){
     const value=form.elements.namedItem(field)?.value??"";
     if(value!=="")data[field]=["amount","revision","intervalSeconds"].includes(field)?Number(value):["occurredAt","calibratedAt","calibrationDueAt","from","to"].includes(field)?new Date(value).toISOString():value;
    }
     if(!data.requestId)throw Error("Secure request identifier unavailable");
     const instance=api, current=generation;
     if(!instance)throw Error("Session unavailable");
     const result=await instance.post("/v1/private/action/"+section,data);
     if(current!==generation||api!==instance)return;
     if(result.csv){
      const blob=new Blob([result.csv],{type:"text/csv;charset=utf-8"});
      const href=URL.createObjectURL(blob);
      const link=doc.createElement("a");link.href=href;link.download=section==="harvests"?"grow-harvest-internal.csv":"grow-inventory-internal.csv";link.click();
      URL.revokeObjectURL(href);
     }
     report("Action accepted. Reloading authorized records…");
     await navigate(section,selectedQuery);
    }catch{report("Action denied or unavailable. No mutation was confirmed.");}
    finally{button.disabled=false;}
   });
   group.append(form);
  }
  root.append(group);
 }

 function historyFilter(section,query){
  if(!["cultivation","lineage","plant_history","environment","equipment","harvests","inventory","advice"].includes(section))return;
  const group=doc.createElement("section");group.className="workspace-forms";
  const form=doc.createElement("form");form.className="workspace-action";
  const title=doc.createElement("h3");title.textContent=["cultivation","environment"].includes(section)?"Filter recorded history":section==="equipment"?"Observe equipment by device ID":section==="harvests"?"Harvest analytics, production or calendar":section==="inventory"?"Trace inventory lot":section==="advice"?"Find recommendation by ID":"Filter by plant ID";form.append(title);
  const prior=new URLSearchParams(query);
  const fields=["cultivation","environment","harvests"].includes(section)?["facilityId","zoneId","kind","from","to"]:section==="equipment"?["deviceId"]:section==="inventory"?["facilityId","zoneId","lotId"]:section==="advice"?["recommendationId"]:["plantId"];
  for(const field of fields){
   const label=doc.createElement("label");label.textContent=field.replace(/([A-Z])/g," $1");
   let input;
   if(field==="kind"){
    input=doc.createElement("select");
    for(const value of section==="environment"?["temperature","humidity","light","ph","conductivity","water_level"]:section==="harvests"?["analytics","production","calendar","plan_history"]:["NUTRIENT","IRRIGATION","ENVIRONMENT"]){const option=doc.createElement("option");option.value=value;option.textContent=value;input.append(option);}
   }else{input=doc.createElement("input");input.type=field==="from"||field==="to"?"datetime-local":"text";}
   input.name=field;input.required=true;
   const bound=field==="facilityId"?api.session.facilityId:field==="zoneId"?api.session.zoneId:"";if(bound){input.value=bound;input.readOnly=true;}
   if(prior.has(field)){
    if(input.type==="datetime-local"){const date=new Date(prior.get(field));if(Number.isFinite(date.getTime()))input.value=new Date(date.getTime()-date.getTimezoneOffset()*60000).toISOString().slice(0,16);}
    else input.value=prior.get(field);
   }
   label.append(input);form.append(label);
  }
  const apply=doc.createElement("button");apply.type="submit";apply.textContent="Apply filter";form.append(apply);
  const clear=doc.createElement("button");clear.type="button";clear.textContent="Clear filter";clear.addEventListener("click",()=>navigate(section));form.append(clear);
  form.addEventListener("submit",event=>{
   event.preventDefault();const params=new URLSearchParams();
   try{for(const field of fields){let value=form.elements.namedItem(field).value;if(field==="from"||field==="to")value=new Date(value).toISOString();params.set(field,value);}
    void navigate(section,"?"+params.toString());
   }catch{report("Invalid history date or scope.");}
  });
  group.append(form);root.append(group);
 }
 function navigate(section,query=""){
  previousPages=[];return display(section,query,"");
 }
 function searchForm(section,query,mode){
  if(["analytics","monitor"].includes(mode))return;
  const prior=new URLSearchParams(query),form=doc.createElement("form");form.className="workspace-search";
  const title=doc.createElement("h3");title.textContent="Search and filter records";form.append(title);
  const fields=["search","state"];
  if(!["administration","genetics"].includes(section)&&!["history","trace","calendar","production","plan_history"].includes(mode))fields.push("facilityId","zoneId");
  for(const field of fields){
   const label=doc.createElement("label");label.textContent=field==="search"?"Search ID, name or record text":field==="state"?"Exact status or type":field==="facilityId"?"Facility ID":"Zone ID";
   const input=doc.createElement("input");input.name=field;input.type=field==="search"?"search":"text";input.maxLength=field==="search"?120:field==="state"?60:36;
   const bound=field==="facilityId"?api.session.facilityId:field==="zoneId"?api.session.zoneId:"";
   input.value=bound||prior.get(field)||"";if(bound)input.readOnly=true;
   label.append(input);form.append(label);
  }
  const apply=doc.createElement("button");apply.type="submit";apply.textContent="Search records";form.append(apply);
  const clear=doc.createElement("button");clear.type="button";clear.textContent="Clear search";clear.addEventListener("click",()=>{for(const field of fields)prior.delete(field);void navigate(section,"?"+prior.toString());});form.append(clear);
  form.addEventListener("submit",event=>{event.preventDefault();for(const field of fields){const v=form.elements.namedItem(field).value.trim();if(v)prior.set(field,v);else prior.delete(field);}void navigate(section,"?"+prior.toString());});
  root.append(form);
 }
 function pagination(section,query,page){
  const controls=doc.createElement("nav");controls.className="workspace-pagination";controls.setAttribute("aria-label","Record page navigation");
  const prev=doc.createElement("button");prev.type="button";prev.textContent="Previous page";prev.disabled=previousPages.length===0;
  prev.addEventListener("click",()=>{const token=previousPages.pop()??"";void display(section,query,token,true);});
  const count=doc.createElement("span");count.textContent="Page "+(previousPages.length+1);
  const next=doc.createElement("button");next.type="button";next.textContent="Next page";next.disabled=!page.next;
  next.addEventListener("click",()=>{previousPages.push(selectedAfter);void display(section,query,page.next,true);});
  controls.append(prev,count,next);root.append(controls);
 }
 function chart(records,page){
  const points=records.filter(r=>r.measurement).map(r=>r.measurement);
  if(!points.length||points.some(p=>p.unit!==points[0].unit))return;
  const figure=doc.createElement("figure");figure.className="workspace-chart";
  const caption=doc.createElement("figcaption");caption.textContent="Environmental observations on this page ("+points[0].unit+", UTC)"+(page.next?" — more readings available on the next page":"");
  const ns="http://www.w3.org/2000/svg",svg=doc.createElementNS(ns,"svg");svg.setAttribute("viewBox","0 0 640 180");svg.setAttribute("role","img");svg.setAttribute("aria-label","Page-only observation trend, from "+points[0].at+" to "+points.at(-1).at+". Individual readings listed below.");
  const low=Math.min(...points.map(p=>p.value)),high=Math.max(...points.map(p=>p.value));const start=Date.parse(points[0].at),end=Date.parse(points.at(-1).at);
  const path=doc.createElementNS(ns,"polyline");path.setAttribute("points",points.map(p=>(20+600*(Date.parse(p.at)-start)/(end-start||1))+","+(160-140*(p.value-low)/(high-low||1))).join(" "));path.setAttribute("fill","none");path.setAttribute("stroke","currentColor");path.setAttribute("stroke-width","3");svg.append(path);
  const stats=doc.createElement("p");stats.textContent="Page minimum "+low+" "+points[0].unit+"; maximum "+high+" "+points[0].unit+"; "+points.length+" readings.";
  figure.append(caption,svg,stats);root.append(figure);
 }
 function recordActions(card,section,record){
  const row=doc.createElement("div");row.className="workspace-record-actions";
  const id=doc.createElement("code");id.textContent=record.id;row.append(id);
  const add=(label,fn)=>{const b=doc.createElement("button");b.type="button";b.textContent=label;b.addEventListener("click",fn);row.append(b);};
  const facility=(record.summary+" "+record.detail).match(/Facility: ([0-9a-f-]{36})/i)?.[1]||api.session.facilityId;
  const zone=(record.summary+" "+record.detail).match(/Zone: ([0-9a-f-]{36})/i)?.[1]||api.session.zoneId;
  const plant=(record.summary+" "+record.detail).match(/Plant: ([0-9a-f-]{36})/i)?.[1];
  const lot=(record.summary+" "+record.detail).match(/Lot: ([0-9a-f-]{36})/i)?.[1];
  const jump=(target,params)=>{if(api.session.sections.includes(target))void navigate(target,"?"+new URLSearchParams(params).toString());};
   const fill=(action,values)=>{
   if(!api.session.actions.includes(action))return;
   for(const [field,value] of Object.entries(values)){
    if(value===undefined||value===null||value==="")continue;
    const input=doc.getElementById("grow-"+action.replace(".","-")+"-"+field);if(input&&!input.readOnly)input.value=String(value);
   }
   const first=doc.querySelector('[id^="grow-'+action.replace(".","-")+'-"]');first?.focus();first?.scrollIntoView({block:"center",behavior:"auto"});
  };
  const shortcut=(label,action,values)=>{if(api.session.actions.includes(action))add(label,()=>fill(action,values));};
  if(section==="plants"&&UUID.test(record.id)){
   if(api.session.sections.includes("plant_history"))add("Plant history",()=>jump("plant_history",{plantId:record.id}));
   if(api.session.sections.includes("lineage"))add("Plant lineage",()=>jump("lineage",{plantId:record.id}));
   const revision=record.summary.match(/Revision: (\d+)/)?.[1];
   if(record.state!=="RETIRED")shortcut("Prepare lifecycle change","plants.transition",{id:record.id,revision});
   shortcut("Prepare lineage link","plants.link",{id:record.id});
  }
  if(section==="harvests"&&UUID.test(plant||"")&&api.session.sections.includes("plant_history"))add("Plant history",()=>jump("plant_history",{plantId:plant}));
  if((section==="harvests"||section==="inventory")&&UUID.test(facility||"")&&UUID.test(zone||"")&&UUID.test(lot||"")&&api.session.sections.includes("inventory"))add("Trace lot",()=>jump("inventory",{facilityId:facility,zoneId:zone,lotId:lot}));
  if(section==="equipment"&&UUID.test(record.id))add("Observe device",()=>jump("equipment",{deviceId:record.id}));
  if(section==="inventory"&&UUID.test(record.id)&&record.state!=="LEDGER"){shortcut("Prepare adjustment","inventory.adjust",{facilityId:facility,zoneId:zone,sourceId:record.id});shortcut("Prepare export","inventory.export",{facilityId:facility,zoneId:zone,sourceId:record.id});}
  if(section==="advice"&&UUID.test(record.id)&&!["ACCEPTED_FOR_REVIEW","REJECTED"].includes(record.state))shortcut("Prepare review","advice.review",{facilityId:facility,zoneId:zone,sourceId:record.id});
  if(section==="advice"&&record.id.startsWith("consent:")&&record.state==="CONSENT_GRANTED"){shortcut("Prepare advice request","advice.submit",{facilityId:facility,zoneId:zone,parentId:record.id.slice(8)});shortcut("Prepare withdrawal","advice.withdraw",{facilityId:facility,zoneId:zone,sourceId:record.id.slice(8)});}
  if(win.navigator?.clipboard?.writeText)add("Copy record ID",async()=>{try{await win.navigator.clipboard.writeText(record.id);report("Record ID copied.");}catch{report("Copy unavailable; select the displayed ID.");}});
  card.append(row);
 }
 async function display(section,query="",after="",moveFocus=false){
  const current=++generation;selected=section;selectedQuery=query;selectedAfter=after;
  root.replaceChildren();root.setAttribute("aria-busy","true");heading.textContent=section.replaceAll("_"," ");report("Loading authorized records…");
  for(const button of nav.querySelectorAll("button"))button.setAttribute("aria-current",button.textContent===section?"page":"false");
  try{
   if(!api||!api.session.sections.includes(section))throw Error("Section not authorized");
   const instance=api;
   const payload=await instance.request("/v1/private/dashboard/"+encodeURIComponent(section)+privatePageQuery(section,query,after));
   const {items:records,page}=validatePaged(payload,section,instance.session);
   if(current!==generation)return;
   root.removeAttribute("aria-busy");
   searchForm(section,query,page.mode);historyFilter(section,query);chart(records,page);
   if(!records.length){const empty=doc.createElement("p");empty.className="workspace-empty";empty.textContent="No authorized records match this page and filter.";root.append(empty);}
   for(const record of records){
    const card=doc.createElement("article");card.className="workspace-card";
    const h=doc.createElement("h3");h.textContent=record.title;
    const p=doc.createElement("p");p.textContent=record.summary;card.append(h,p);
    if(record.detail){const detail=doc.createElement("p");detail.textContent=record.detail;card.append(detail);}
    if(record.state){const small=doc.createElement("small");small.textContent=record.state;card.append(small);}
    recordActions(card,section,record);root.append(card);
   }
   if(!["analytics","monitor"].includes(page.mode))pagination(section,query,page);
   forms(section);
   report(records.length+" authorized records on this page."+(page.next?" More records are available.":" End of results."));
   if(moveFocus)root.focus();
  }catch(err){
   if(current!==generation)return;
   root.removeAttribute("aria-busy");
   if(err.status===401){lock("Private session expired. Sign in again.");return;}
   // Do not retain stale records after a denied read. A 400/503/network error
   // is recoverable without asking the user to authenticate again.
   if(err.status===403){void connect();return;}
   root.replaceChildren();
   const message=doc.createElement("p");message.className="workspace-empty";message.setAttribute("role","alert");message.textContent=err.status===400?"The filter is invalid. Clear or correct the selected filters.":"Private records could not be loaded. No stale data is displayed.";
   const retry=doc.createElement("button");retry.type="button";retry.textContent="Retry this page";retry.addEventListener("click",()=>display(section,query,after,true));
   const clear=doc.createElement("button");clear.type="button";clear.textContent="Clear filters";clear.addEventListener("click",()=>navigate(section));
   root.append(message,retry,clear);report("Unable to load authorized records.");
  }
 }
 async function connect(){
  if(signingOut)return;
  lock("Checking private API and session…");
  const current=generation;
  try{
   const instance=await fetchPrivate(win.GROW420_PRIVATE_CONFIG,win.location.origin);
   if(current!==generation)return;
   api=instance;
   expiryTimer=setTimeout(()=>lock("Private session expired. Sign in again."),Math.max(0,Date.parse(api.session.expiresAt)-Date.now()));
   if(logoutButton)logoutButton.hidden=false;if(loginButton)loginButton.hidden=true;if(accountLogin)accountLogin.hidden=true;nav.replaceChildren();
   for(const section of api.session.sections){
    const button=doc.createElement("button");button.type="button";button.textContent=section;
    button.addEventListener("click",()=>navigate(section));nav.append(button);
   }
   refresh.disabled=false;
   if(api.session.sections.length)await navigate(api.session.sections[0]);
   else report("Your account has no authorized dashboard sections.");
  }catch{if(current===generation)lock("Private workspace unavailable. No public directory identity grants access to cultivation data.");}
 }
 refresh.addEventListener("click",()=>selected?display(selected,selectedQuery,selectedAfter):connect());
 if(loginButton)loginButton.addEventListener("click",async()=>{
  loginButton.disabled=true;
  try{
   const origin=endpoint(win.GROW420_PRIVATE_CONFIG,win.location.origin);
   if(!origin||origin!==win.location.origin)throw Error("Same-origin TLS required");
   const result=await win.fetch(origin+"/v1/private/login",{method:"POST",credentials:"same-origin",mode:"same-origin",redirect:"error",cache:"no-store"});
   if(!result.ok)throw Error("Certificate not approved");
   await connect();
  }catch{lock("Private sign-in unavailable. Sign in with 420ID first and use your enrolled client certificate.");}
  finally{loginButton.disabled=false;}
 });
 if(logoutButton)logoutButton.addEventListener("click",async()=>{
  if(signingOut)return;
  signingOut=true;const current=api;lock("Signing out…");
  try{if(!current)throw Error("No session");const response=await current.logout();
   if(!response.ok)throw Error("Logout not confirmed");report("Signed out. Both Grow sessions revoked.");
  }catch{report("Private workspace locked; one or both server-side revocations could not be confirmed.");}
  finally{signingOut=false;}
 });
 win.addEventListener?.("pagehide",()=>lock("Private workspace locked."));
 doc.addEventListener?.("visibilitychange",()=>{
  if(doc.visibilityState==="hidden")lock("Private workspace locked.");
  else void connect();
 });
 connect();
}
if(typeof window!=="undefined"&&typeof document!=="undefined")boot();
