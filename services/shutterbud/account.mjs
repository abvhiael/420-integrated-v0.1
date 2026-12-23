const app="shutterbud",origin="https://shutterbud.420integrated.org";
const $=id=>document.getElementById(id),form=$("profile"),status=$("status");
let generation=0,authenticated=false,profile=null,busy=false;
function clear(){authenticated=false;profile=null;form.reset();$("profile-panel").hidden=true;$("logout").hidden=true;$("wallet").hidden=true;$("wallet-state").hidden=true;$("login").hidden=false;}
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
 }catch{if(ticket===generation){clear();status.textContent="Session or profile unavailable. No prior identity is trusted.";}}
}
async function mutate(path,data,method){
 if(!authenticated||busy)return;busy=true;const ticket=generation;
 try{await api(path,method,data);if(ticket===generation)await refresh();}
 catch{if(ticket===generation)invalidate("Change not confirmed. Refresh your session before retrying.");}
 finally{busy=false;}
}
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
 void refresh();
}
boot();
