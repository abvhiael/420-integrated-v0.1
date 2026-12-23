import {nativeAvailable,pendingCommand,savePending,clearPending,loadComposer,storeComposer,clearComposer} from "./native-recovery.mjs";
import {mountRich,richPreview} from "./rich.mjs";
const ORIGIN="https://smokesignals.420integrated.org",ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const root=document.getElementById("publishing-content"),status=document.getElementById("publishing-status");
let epoch=0,busy=false,owner=false,offset=0;
const node=(tag,text,cls)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;if(cls)n.className=cls;return n;};
const link=(label,href)=>{const n=node("a",label);n.href=href;return n;};
const button=(label,fn)=>{const b=node("button",label);b.type="button";b.addEventListener("click",fn);return b;};
const message=t=>{status.textContent=t;};
async function request(path,method="GET",body){
 const response=await fetch(path,{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});
 if(!response.ok||!response.headers.get("content-type")?.startsWith("application/json"))throw Error("Request unavailable ("+response.status+")");
 return response.json();
}
const api=(p,m,b)=>request("/api/v1/"+p,m,b);
function validSession(s){return s?.authenticated===true&&s.app==="smoke-signals"&&s.financialAuthority===false&&Array.isArray(s.permissions)&&s.permissions.length===0&&ID.test(s.subject);}
function safeURL(value){try{const u=new URL(value);if(["http:","https:"].includes(u.protocol)&&u.hostname&&!u.username&&!u.password&&!value.includes("\\"))return u.href;}catch{}return null;}
function showText(parent,part){
 const p=node("p",undefined,"signal-text");
 // No innerHTML, third-party previews, scriptable URLs or remote fetches.
 const urls=new Set(part.urls||[]);let start=0;const matches=part.text.matchAll(/https?:\/\/[^\s<>"']+/g);
 for(const match of matches){const v=match[0].replace(/[.,;:!?\)\]\}]+$/,""),safe=urls.has(v)&&safeURL(v);if(!safe)continue;
  p.append(document.createTextNode(part.text.slice(start,match.index)));const a=link(v,safe);a.className="signal-link";a.rel="noopener noreferrer nofollow";a.target="_blank";p.append(a);start=match.index+v.length;
 }p.append(document.createTextNode(part.text.slice(start)));parent.append(p);
 const meta=node("div",undefined,"signal-links");
 for(const t of part.hashtags||[])meta.append(node("span","#"+t));
 for(const h of part.mentions||[])if(/^[a-z0-9_]{3,30}$/.test(h))meta.append(link("@"+h,"account.html#/profile/"+h));
 if(meta.childNodes.length)parent.append(meta);
}
function formatTime(t){return t?new Date(t).toLocaleString():"";}
function localDate(t){const d=new Date(t);if(!Number.isFinite(d.getTime()))return "";return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16);}
function route(){const parts=(location.hash.slice(2)||"public").split("/");return parts;}
function pathFor(s,part){return "#/signal/"+s.id+(part?"/"+part:"");}
function open(s,part){location.hash=pathFor(s,part);}
function card(s,detail=false,selected=0){
 const a=node("article",undefined,"signal-card");
 if(s.sponsored===true)a.append(node("p","Sponsored classification · no active campaign","signal-meta"));
 a.append(node("h2",s.displayName+" · @"+s.handle),node("p",[s.state,s.audience,"revision "+s.revision,s.publishedAt?formatTime(s.publishedAt):"Saved "+formatTime(s.updatedAt),s.scheduledAt?"Scheduled "+formatTime(s.scheduledAt):""].filter(Boolean).join(" · "),"signal-meta"));
 a.append(link("Social profile","social.html#/member/"+s.handle));
 if(s.quoteId&&ID.test(s.quoteId))a.append(link("Quoted signal","#/signal/"+s.quoteId));
 if(s.parentId&&ID.test(s.parentId))a.append(link("Parent signal","#/signal/"+s.parentId+"/"+s.parentPart));
 for(const part of s.parts){const section=node("section",undefined,"signal-part");section.id="part-"+part.number;
  if(selected===part.number)section.setAttribute("aria-current","true");
  section.append(link("Signal "+part.number+" of "+s.parts.length,pathFor(s,part.number)));showText(section,part);
  if(detail&&owner&&s.state==="published")section.append(link("Reply to part "+part.number,"#/reply/"+s.id+"/"+part.number));
  a.append(section);
 }
 if(!detail)richPreview(a,s);
 if(!detail)a.append(link(s.mine?"Open signal or draft":"Open conversation",pathFor(s)));
 return a;
}
function currentView(ticket,hash){return ticket===epoch&&location.hash===hash&&!document.hidden;}
function syncBusy(){for(const b of root.querySelectorAll("button"))b.disabled=busy;}
async function perform(fn,viewEpoch=epoch,viewHash=location.hash){
 if(busy||!currentView(viewEpoch,viewHash))return;
 busy=true;syncBusy();
 try{await fn(viewEpoch);}catch(e){if(currentView(viewEpoch,viewHash))message(e.message+" · Refresh to recover the server state before retrying.");}finally{busy=false;syncBusy();}
}
function editor(s,parentId="",parentPart=0,quoteId=""){
 const viewEpoch=epoch,viewHash=location.hash;
 const f=node("form",undefined,"signal-editor"),heading=node("h2",s?"Edit signal":"Compose signal");f.append(heading);
 const fields=node("div"),areas=[];let seq=0;
 function part(value){const field=node("fieldset"),label=node("label","Signal text"),ta=node("textarea");ta.id="text-"+(++seq);label.htmlFor=ta.id;ta.value=value||"";ta.rows=4;
  const count=node("output");const update=()=>{const n=Array.from(ta.value).length;count.textContent=n+" / 420";ta.setCustomValidity(n>420?"Maximum 420 Unicode characters per signal.":"");};
  ta.addEventListener("input",update);update();field.append(label,ta,count);
  if(!s||s.state!=="published"){field.append(button("Remove part",()=>{if(areas.length<=1)return;const i=areas.findIndex(x=>x.ta===ta);areas.splice(i,1);field.remove();}));}
  fields.append(field);areas.push({ta,field});
 }
 for(const value of s?s.parts.map(x=>x.text):[""])part(value);
 f.append(fields);
 if(!s||s.state!=="published")f.append(button("Add thread part",()=>{if(areas.length<12)part("");else message("A thread can contain up to 12 signals.");}));
 const label=node("label","Audience");label.htmlFor="audience";const audience=node("select");audience.id="audience";
 for(const [value,text] of [["public","Public"],["followers","Accepted followers"],["private","Only me"]]){const opt=node("option",text);opt.value=value;audience.append(opt);}
 audience.value=s?.audience||"private";f.append(label,audience,node("p","Public signals follow profile privacy. Accepted followers can see public signals from a private profile. Replies also inherit all ancestor visibility restrictions. Follower-only signals require an accepted relationship.","signal-meta"));
 const save=node("button",s?"Save changes":"Save draft");save.type="submit";f.append(save);
 const saveCommand=()=>({action:s?"edit":"create",...(s?{id:s.id,revision:s.revision}:parentId?{parentId,parentPart}:quoteId?{quoteId}:{}),parts:areas.map(x=>x.ta.value),audience:audience.value});
 const draftKey=viewHash+"|"+(s?s.id+":"+s.revision:"new");
 if(nativeAvailable()){
  const remember=()=>{const v=saveCommand();void storeComposer({route:draftKey,parts:v.parts,audience:v.audience}).catch(()=>{});};
  f.addEventListener("input",remember);f.addEventListener("change",remember);
  const controls=()=>{for(const b of f.querySelectorAll("button"))if(b.type==="button")b.addEventListener("click",()=>queueMicrotask(remember),{once:true});};controls();
  void loadComposer().then(v=>{if(!v||v.route!==draftKey||!currentView(viewEpoch,viewHash)||!f.isConnected)return;const restore=button("Restore local composer",()=>{while(areas.length){areas.pop().field.remove();}for(const text of v.parts)part(text);audience.value=v.audience;restore.remove();remember();});f.prepend(restore);}).catch(()=>{});
 }
 f.addEventListener("submit",e=>{
  e.preventDefault();
  // Snapshot the actual mounted form before any asynchronous work. A route
  // transition must never submit a prior signal's editor or its default audience.
  if(busy||!f.isConnected||!currentView(viewEpoch,viewHash)||!f.reportValidity())return;
  const requested=saveCommand();
  void perform(async ticket=>{
   const next=await command(requested);
   if(nativeAvailable())await clearComposer();
   if(!currentView(ticket,viewHash))return;
   if(next.audience!==requested.audience||s&&next.id!==s.id)throw Error("Server did not confirm the requested signal audience");
   message("Saved on server.");
   if(s&&next.id===s.id||location.hash===pathFor(next))await render();else open(next);
  },viewEpoch,viewHash);
 });
 root.append(f);syncBusy();
}
async function command(c){
 const requested={...c,commandId:crypto.randomUUID()};
 if(nativeAvailable()){if(await pendingCommand())throw Error("An interrupted command must be recovered or discarded first");await savePending(requested);}
 const result=await api("signals/commands","POST",requested);
 if(nativeAvailable())await clearPending();
 return result;
}
async function recoverPending(ticket,viewHash){
 if(!nativeAvailable()||!owner)return;
 let c;try{c=await pendingCommand();}catch{return;}
 if(!c||!currentView(ticket,viewHash))return;
 const box=node("section",undefined,"signal-actions");box.append(node("p","An interrupted "+c.action+" command is saved securely on this device. Check the server receipt before retrying."));
 async function receipt(){
  const r=await fetch("/api/v1/signals/commands/"+c.commandId,{credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json"}});
  if(r.status===404)return null;if(r.status!==200||!r.headers.get("content-type")?.startsWith("application/json"))throw Error("Server receipt unavailable");
  const v=await r.json();if(v.applied!==true||!ID.test(v.id))throw Error("Invalid server receipt");return v;
 }
 const finish=async(v)=>{await clearPending();if(c.action==="create"||c.action==="edit")await clearComposer();if(!currentView(ticket,viewHash))return;if(v.state==="deleted"){location.hash="#/mine";return;}open(v);if(location.hash===pathFor(v))await render();};
 box.append(button("Recover interrupted command",()=>void perform(async()=>{const v=await receipt();if(!currentView(ticket,viewHash))return;if(v){await finish(v);return;}if(!confirm("The server has no receipt. Retry this exact saved command?"))return;
  try{await finish(await api("signals/commands","POST",c));}catch(e){const v=await receipt();if(v){await finish(v);return;}throw e;}
 },ticket,viewHash)),button("Discard local pending command",()=>void perform(async()=>{if(!confirm("Discard the local retry record? Any already accepted server change remains."))return;await clearPending();await render();},ticket,viewHash)));
 root.append(box);
}
function actions(s){
 const viewEpoch=epoch,viewHash=location.hash;
 const box=node("section",undefined,"signal-actions");
 const apply=(action,extra={})=>void perform(async ticket=>{
  const next=await command({action,id:s.id,revision:s.revision,...extra});
  if(!currentView(ticket,viewHash))return;
  if(action==="delete"){location.hash="#/mine";return;}
  message("Server saved "+next.state+".");await render();
 },viewEpoch,viewHash);
 if(s.state==="draft"){
  box.append(button("Publish saved draft",()=>apply("publish")));
  const label=node("label","Schedule date and time (local)");label.htmlFor="scheduled-at";const date=node("input");date.id="scheduled-at";date.type="datetime-local";date.min=localDate(Date.now()+60000);
  box.append(label,date,button("Schedule saved draft",()=>{const d=new Date(date.value);if(!date.value||!Number.isFinite(d.getTime())){message("Choose a valid future date and time.");return;}apply("schedule",{scheduledAt:d.toISOString()});}));
 }
 if(s.state==="scheduled")box.append(button("Cancel schedule",()=>apply("unschedule")));
 box.append(button("Delete signal",()=>{if(confirm("Delete this entire signal or thread and erase its content history?"))apply("delete");}));
 box.append(button("Show edit history",()=>void perform(async ticket=>{const versions=await api("signals/"+s.id+"/history");if(!currentView(ticket,viewHash))return;const old=root.querySelector(".signal-history");if(old)old.remove();const section=node("section",undefined,"signal-history");section.append(node("h2","Edit history"));for(const v of versions){const a=node("article");a.append(node("h3","Revision "+v.revision+" · "+v.state+" · "+formatTime(v.recordedAt)));for(const p of v.parts||[])a.append(node("p",p,"signal-text"));section.append(a);}root.append(section);},viewEpoch,viewHash)));
 root.append(box);syncBusy();
}
async function socialActions(s,ticket,viewHash){
 try{
  const e=await api("social/engagement/"+s.id);if(!currentView(ticket,viewHash))return;
  const box=node("section",undefined,"signal-actions");box.append(node("p",e.likes+" likes · "+e.reposts+" reposts · "+e.quotes+" quotes · "+e.replies+" replies","signal-meta"));
  if(owner){
   const toggle=(label,act)=>button(label,()=>void perform(async()=>{const v=await api("social/commands","POST",{action:act,signalId:s.id,commandId:crypto.randomUUID()});if(v.applied!==true)throw Error("Interaction not confirmed");if(currentView(ticket,viewHash))await render();},ticket,viewHash));
   box.append(toggle(e.liked?"Unlike":"Like",e.liked?"unlike":"like"),toggle(e.reposted?"Undo repost":"Repost",e.reposted?"unrepost":"repost"),toggle(e.bookmarked?"Remove bookmark":"Bookmark",e.bookmarked?"unbookmark":"bookmark"),link("Quote signal","#/quote/"+s.id));
   if(s.mine)box.append(toggle(e.pinned?"Unpin":"Pin to profile",e.pinned?"unpin":"pin"));
  }root.append(box);syncBusy();
 }catch(e){if(currentView(ticket,viewHash))root.append(node("p","Engagement unavailable."));}
}
async function render(){
 const ticket=++epoch,viewHash=location.hash;root.replaceChildren();owner=false;
 if(location.origin!==ORIGIN){message("Publication services are not activated on this preview origin.");return;}
 if(!navigator.onLine){message("Offline · saved server content is hidden until reconnection.");return;}
 try{
  const s=await request("/420id-api/auth/session");if(!currentView(ticket,viewHash))return;
  if(s.authenticated===true&&!validSession(s))throw Error("Unverified 420ID session");
  if(validSession(s)){const p=await api("me");if(!currentView(ticket,viewHash))return;owner=p.profile?.status==="active";message(owner?"Signed in · server-backed publishing":"Create or reactivate your 420ID profile before publishing.");}
  else message("Guest browsing · sign in to publish.");
 }catch{if(!currentView(ticket,viewHash))return;message("420ID unavailable. Private drafts are hidden.");owner=false;return;}
 try{
  await recoverPending(ticket,viewHash);if(!currentView(ticket,viewHash))return;
  const [kind,id,part]=route();
  if(kind==="new"||kind==="reply"||kind==="quote"){
   if(!owner){root.append(link("Open 420ID account","account.html#/me"));return;}
   if(kind==="reply"){
    if(!ID.test(id||"")||!/^(?:[1-9]|1[0-2])$/.test(part||""))throw Error("Invalid reply link");
    const parent=await api("signals/"+id);if(!currentView(ticket,viewHash))return;if(parent.state!=="published"||!parent.parts.some(x=>x.number===Number(part)))throw Error("Parent signal unavailable");
    root.append(node("p","Replying to @"+parent.handle+" · part "+part));
   }else if(kind==="quote"){
    if(!ID.test(id||"")||part)throw Error("Invalid quote link");
    const quoted=await api("signals/"+id);if(!currentView(ticket,viewHash))return;if(quoted.state!=="published")throw Error("Quoted signal unavailable");
    root.append(node("p","Quoting @"+quoted.handle));
   }editor(null,kind==="reply"?id:"",kind==="reply"?Number(part):0,kind==="quote"?id:"");return;
  }
  if(kind==="signal"){
   if(!ID.test(id||"")||part&&!/^(?:[1-9]|1[0-2])$/.test(part))throw Error("Invalid signal link");
   const s=await api("signals/"+id);if(!currentView(ticket,viewHash))return;if(part&&!s.parts.some(x=>x.number===Number(part)))throw Error("Signal part unavailable");
   root.append(card(s,true,Number(part||0)));
   if(s.mine&&owner){editor(s);actions(s);}
   await mountRich(root,s,{owner,current:()=>currentView(ticket,viewHash),perform:fn=>void perform(fn,ticket,viewHash),render,message});if(!currentView(ticket,viewHash))return;syncBusy();
   if(s.state==="published")await socialActions(s,ticket,viewHash);if(!currentView(ticket,viewHash))return;
   if(s.state==="published"){
    try{const replies=await api("signals/"+id+"/replies?limit=30");if(!currentView(ticket,viewHash))return;const sec=node("section");sec.append(node("h2","Replies"));for(const r of replies)sec.append(card(r));if(!replies.length)sec.append(node("p","No visible replies yet."));root.append(sec);}
    catch{if(currentView(ticket,viewHash))root.append(node("p","Conversation unavailable."));}
   }return;
  }
  if(kind!=="public"&&kind!=="mine")throw Error("Unknown publishing page");
  if(kind==="mine"&&!owner){root.append(link("Open 420ID account","account.html#/me"));return;}
  const rows=await api((kind==="mine"?"me/signals":"signals")+"?limit=30&offset="+offset);if(!currentView(ticket,viewHash))return;
  root.append(node("h2",kind==="mine"?"Saved signals and drafts":"Published signals"));if(!rows.length)root.append(node("p","No visible signals."));
  for(const s of rows)root.append(card(s));
  if(offset>0)root.append(button("Previous page",()=>{offset=Math.max(0,offset-30);void render();}));
  if(rows.length===30)root.append(button("Next page",()=>{offset+=30;void render();}));
  syncBusy();
 }catch(e){if(currentView(ticket,viewHash)){root.replaceChildren();message(e.message);}}
}
document.getElementById("refresh-publishing").addEventListener("click",()=>void render());
// Clear the obsolete editor synchronously on internal navigation, before the
// queued hashchange handler. Submission guards also cover browser history.
root.addEventListener("click",e=>{const a=e.target.closest("a[href^='#/']");if(a&&a.hash!==location.hash&&!e.ctrlKey&&!e.metaKey&&!e.shiftKey&&!e.altKey&&e.button===0){++epoch;root.replaceChildren();owner=false;}});
window.addEventListener("hashchange",()=>{offset=0;void render();});
window.addEventListener("offline",()=>{++epoch;owner=false;root.replaceChildren();message("Offline · reconnect to recover saved drafts.");});
window.addEventListener("online",()=>void render());
window.addEventListener("pagehide",()=>{++epoch;owner=false;root.replaceChildren();});
window.addEventListener("pageshow",e=>{if(e.persisted)void render();});
document.addEventListener("visibilitychange",()=>{if(document.hidden){++epoch;owner=false;root.replaceChildren();}else void render();});
void render();
