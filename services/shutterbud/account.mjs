import {initEcosystem} from "/ecosystem.mjs";
import {initSafety} from "/safety.mjs";
import {initLive} from "/live.mjs";
import {initCommunities} from "/communities.mjs";
import {initDarkroom} from "/darkroom.mjs";
import {initStudio} from "/studio.mjs";
import {initSponsored} from "/sponsored.mjs";
import {initRewards} from "/rewards.mjs";
import {initExperience} from "/feed.mjs";
import {initCanonical} from "/canonical.mjs";
import {initVisual} from "/visual.mjs";
import {initPublishing} from "/publishing.mjs";
const app="shutterbud",origin="https://shutterbud.420integrated.org";
const $=id=>document.getElementById(id),form=$("profile"),status=$("status");
let generation=0,authenticated=false,profile=null,busy=false;
const publishing=initPublishing(api,()=>authenticated&&profile?.status==="active");
const visual=initVisual(api,()=>authenticated&&profile?.status==="active");
const canonical=initCanonical(api,()=>authenticated&&profile?.status==="active");
const experience=initExperience(api,()=>authenticated&&profile?.status==="active");
const rewards=initRewards(api,()=>authenticated&&profile?.status==="active");
const ecosystem=initEcosystem(api,()=>authenticated&&profile?.status==="active");
const safety=initSafety(api,()=>authenticated&&profile?.status==="active");
const live=initLive(api,()=>authenticated&&profile?.status==="active");
const communities=initCommunities(api,()=>authenticated&&profile?.status==="active");
const darkroom=initDarkroom(api,()=>authenticated&&profile?.status==="active");
const studio=initStudio(api,()=>authenticated&&profile?.status==="active");
const sponsored=initSponsored(api,()=>authenticated&&profile?.status==="active");
function clearSocial(){const p=$("social-panel");p.hidden=true;$("network-lists").replaceChildren();$("discover-results").replaceChildren();$("social-status").textContent="";$("relationship-form").reset();$("discover-form").reset();for(const k of ["avatar","banner"]){$(k+"-file").value="";const im=$(k+"-preview");im.hidden=true;im.removeAttribute("src");}}
function clear(){ecosystem.clear();safety.clear();live.clear();communities.clear();darkroom.clear();studio.clear();sponsored.clear();rewards.clear();experience.clear();canonical.clear();visual.clear();publishing.clear();clearSocial();authenticated=false;profile=null;form.reset();$("profile-panel").hidden=true;$("logout").hidden=true;$("wallet").hidden=true;$("wallet-state").hidden=true;$("login").hidden=false;}
function invalidate(message){++generation;clear();status.textContent=message;}
async function api(path,method="GET",data){
 const r=await fetch(path,{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(data===undefined?{}:{"Content-Type":"application/json"})},...(data===undefined?{}:{body:JSON.stringify(data)})});
 if(r.status!==200||!/^application\/json(?:;|$)/i.test(r.headers.get("content-type")||"")){const e=Error("Request unavailable ("+r.status+")");e.status=r.status;throw e;}
 return r.json();
}
export function validSession(s){
 return s?.authenticated===true&&s.app===app&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(s.subject)&&s.financialAuthority===false&&Array.isArray(s.permissions)&&s.permissions.length===0&&(!Object.hasOwn(s,"walletLinked")||typeof s.walletLinked==="boolean");
}
function showProfile(p){
 profile=p;form.reset();
 if(p){for(const k of ["handle","displayName","bio","classification"])form.elements[k].value=p[k];for(const k of ["public","discoverable"])form.elements[k].checked=p[k];}
 $("profile-state").textContent=p?"Profile: "+p.status:"Create a private-by-default ShutterBud profile.";
 const active=!p||p.status==="active";for(const el of form.elements)el.disabled=!active;
 $("deactivate").hidden=!p||p.status!=="active";$("reactivate").hidden=!p||p.status!=="deactivated";$("delete").hidden=!p;
 $("profile-panel").hidden=false;
}
async function refresh(){
 const ticket=++generation;clear();status.textContent="Verifying your 420ID session…";
 try{const s=await api("/420id-api/auth/session");if(ticket!==generation)return;
  if(s?.authenticated===false){status.textContent="Not signed in. Use 420ID to create, recover or sign in to your account.";return;}
  if(!validSession(s))throw Error("Untrusted session");
  authenticated=true;$("login").hidden=true;$("logout").hidden=false;$("wallet").hidden=false;$("wallet-state").hidden=false;
  $("wallet-state").textContent=Object.hasOwn(s,"walletLinked")?(s.walletLinked?"Verified wallet associated. No financial authority.":"No verified wallet associated. Optional."):"Wallet status not shared for this session.";
  let me;try{me=await api("/api/v1/me");}catch(e){if(ticket!==generation)return;if(e.status===403){status.textContent="Signed in to 420ID; this ShutterBud profile is unavailable or deleted. You can still sign out.";return;}throw e;}
  if(ticket!==generation)return;if(me.walletRequired!==false)throw Error("Unexpected authority");
  showProfile(me.profile);status.textContent="Signed in to ShutterBud.";
  if(me.profile?.status==="active"){$("social-panel").hidden=false;refreshImages();void network();publishing.start();visual.start();canonical.start();experience.start();rewards.start();sponsored.start();studio.start();darkroom.start();communities.start();live.start();safety.start();ecosystem.start();}
 }catch{if(ticket===generation){clear();status.textContent="Session or profile unavailable. No prior identity is trusted.";}}
}
async function mutate(path,data,method){
 if(!authenticated||busy)return;busy=true;const ticket=generation;
 try{await api(path,method,data);if(ticket===generation)await refresh();}
 catch{if(ticket===generation)invalidate("Change not confirmed. Refresh your session before retrying.");}
 finally{busy=false;}
}
const kinds=["followers","following","requests","outgoing","blocks","restrictions","mutes"];
function refreshImages(){for(const k of ["avatar","banner"]){const im=$(k+"-preview");im.hidden=true;im.src="/api/v1/me/"+k;}}
function renderCards(root,list,actions=[]){
 root.replaceChildren();if(!Array.isArray(list))throw Error("Invalid list");
 if(!list.length){const p=document.createElement("p");p.textContent="None";root.append(p);return;}
 for(const p of list){if(!/^[a-z0-9_]{3,30}$/.test(p.handle))throw Error("Invalid handle");const row=document.createElement("div");row.className="network-row";const text=document.createElement("span");text.textContent="@"+p.handle+(p.displayName?" — "+p.displayName:"");row.append(text);for(const a of actions){const b=document.createElement("button");b.type="button";b.textContent=a;b.addEventListener("click",()=>void relationship(a,p.handle));row.append(b);}root.append(row);}
}
async function network(){if(!authenticated||profile?.status!=="active")return;const ticket=generation;
 try{const lists=await Promise.all(kinds.map(k=>api("/api/v1/social/"+k)));if(ticket!==generation)return;const root=$("network-lists");root.replaceChildren();for(let i=0;i<kinds.length;i++){const h=document.createElement("h4");h.textContent=kinds[i];const div=document.createElement("div");const a={followers:["block","restrict","mute"],following:["unfollow","mute"],requests:["accept","reject"],outgoing:["unfollow"],blocks:["unblock"],restrictions:["unrestrict"],mutes:["unmute"]}[kinds[i]];renderCards(div,lists[i],a);root.append(h,div);}}
 catch{if(ticket===generation)invalidate("Network unavailable. Refresh your session.");}}
async function relationship(action,handle){if(!authenticated||busy||profile?.status!=="active")return;busy=true;const ticket=generation;
 try{await api("/api/v1/social/commands","POST",{action,handle});if(ticket!==generation)return;$("discover-results").replaceChildren();$("social-status").textContent="Relationship updated.";await network();}
 catch{if(ticket===generation)invalidate("Relationship change not confirmed. Refresh your session.");}finally{busy=false;}}
async function imageChange(kind,remove){if(!authenticated||busy||profile?.status!=="active")return;const file=$(kind+"-file").files[0];if(!remove&&(!file||!["image/png","image/jpeg"].includes(file.type)||file.size>2097152)){$("social-status").textContent="Choose a PNG or JPEG under 2 MiB.";return;}busy=true;const ticket=generation;
 try{const r=await fetch("/api/v1/me/"+kind,{method:remove?"DELETE":"PUT",credentials:"same-origin",cache:"no-store",redirect:"error",...(remove?{}:{headers:{"Content-Type":file.type},body:file})});if(r.status!==200)throw Error();if(ticket!==generation)return;$(kind+"-file").value="";$("social-status").textContent="Image updated.";refreshImages();}
 catch{if(ticket===generation)invalidate("Image change not confirmed. Refresh your session.");}finally{busy=false;}}
function boot(){
 if(location.origin!==origin){invalidate("Account origin is not approved.");$("login").hidden=true;$("refresh").disabled=true;return;}
 $("refresh").addEventListener("click",()=>void refresh());
 $("logout").addEventListener("click",async()=>{if(busy)return;busy=true;invalidate("Signing out…");try{const r=await api("/420id-api/auth/logout","POST");if(r.signedOut!==true)throw Error();status.textContent="Signed out of ShutterBud.";}catch{status.textContent="Sign-out not confirmed; refresh session.";}finally{busy=false;}});
 form.addEventListener("submit",e=>{e.preventDefault();const v=form.elements;void mutate("/api/v1/me",{handle:v.handle.value,displayName:v.displayName.value,bio:v.bio.value,classification:v.classification.value,public:v.public.checked,discoverable:v.discoverable.checked},"PUT");});
 form.elements.public.addEventListener("change",()=>{if(!form.elements.public.checked)form.elements.discoverable.checked=false;});
 form.elements.discoverable.addEventListener("change",()=>{if(form.elements.discoverable.checked)form.elements.public.checked=true;});
 for(const action of ["deactivate","reactivate","delete"])$(action).addEventListener("click",()=>{if(action==="delete"&&!confirm("Permanently delete this ShutterBud profile?"))return;void mutate("/api/v1/me/lifecycle",{action},"POST");});
 document.addEventListener("visibilitychange",()=>{if(document.visibilityState==="hidden")invalidate("Session not verified.");else if(!busy)void refresh();});
 window.addEventListener("pagehide",()=>invalidate("Session not verified."));
 $("network-refresh").addEventListener("click",()=>void network());
 $("relationship-form").addEventListener("submit",e=>{e.preventDefault();void relationship($("relationship-action").value,$("relationship-handle").value);});
 $("discover-form").addEventListener("submit",async e=>{e.preventDefault();if(!authenticated||profile?.status!=="active")return;const ticket=generation;try{const list=await api("/api/v1/discover?q="+encodeURIComponent($("discover-query").value));if(ticket===generation)renderCards($("discover-results"),list,["follow","block","restrict","mute"]);}catch{if(ticket===generation)invalidate("Discovery unavailable. Refresh your session.");}});
 for(const k of ["avatar","banner"]){const im=$(k+"-preview");im.addEventListener("load",()=>{if(authenticated&&profile?.status==="active"&&im.hasAttribute("src"))im.hidden=false;});im.addEventListener("error",()=>{im.hidden=true;});$(k+"-upload").addEventListener("click",()=>void imageChange(k,false));$(k+"-remove").addEventListener("click",()=>void imageChange(k,true));}
 void refresh();
}
boot();
