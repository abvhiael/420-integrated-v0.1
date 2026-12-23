import {el} from "./shell-components.mjs";
const names={follow:"followed you",mention:"mentioned you",like:"liked your signal",reply:"replied to your signal",repost:"reposted your signal",quote:"quoted your signal"};
const id=/^[0-9a-f-]{36}$/;
const linkOK=/^(?:signals\.html#\/signal\/[0-9a-f-]{36}|account\.html#\/profile\/[a-z0-9_]{3,30})$/;
async function api(path,method="GET",body,signal){const r=await fetch("/api/v1/notifications"+path,{method,signal,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});if(!r.ok)throw Error("Unavailable ("+r.status+")");return r.json();}
export function mountNotifications(root){
 const doc=root.ownerDocument,section=el(doc,"section","state-panel"),status=el(doc,"p","","Loading notifications…"),list=el(doc,"div"),prefs=el(doc,"div");
 status.setAttribute("role","status");section.append(status,list,prefs);root.append(section);
 let active=true,epoch=0,loading=false,pending=false,full=true,mutation=false,settingsKnown=false,lastEvents="",controller=null;
 const current=()=>active&&!doc.hidden&&navigator.onLine&&root.contains(section);
 function hide(){epoch++;controller?.abort();lastEvents="";settingsKnown=false;list.replaceChildren();prefs.replaceChildren();status.textContent="Notifications hidden until reconnection.";}
 async function change(path,method,body,control){
  if(!current()||mutation)return;mutation=true;control.disabled=true;epoch++;controller?.abort();
  const abort=new AbortController();controller=abort;const deadline=setTimeout(()=>abort.abort(),8000);
  try{await api(path,method,body,abort.signal);}
  catch{if(current())status.textContent="Notification change unavailable; refreshing authoritative state.";}
  finally{clearTimeout(deadline);if(controller===abort)controller=null;mutation=false;full=true;pending=true;if(current())void load(true);}
 }
 function renderEvents(events){const fingerprint=JSON.stringify(events);if(fingerprint===lastEvents)return;lastEvents=fingerprint;
  list.replaceChildren(...events.filter(n=>id.test(n.id)&&Object.hasOwn(names,n.kind)&&linkOK.test(n.url)).map(n=>{const item=el(doc,"article","post-card"),a=el(doc,"a","",n.handle+" "+names[n.kind]);a.href=n.url;item.append(a,el(doc,"p","muted",new Date(n.createdAt).toLocaleString()));if(!n.read){const b=el(doc,"button","ss-button","Mark read");b.type="button";b.onclick=()=>void change("/"+n.id+"/read","POST",undefined,b);item.append(b);}return item;}));
 }
 function renderPrefs(settings){prefs.replaceChildren(el(doc,"h2","","Notification preferences"));for(const p of settings){if(!Object.hasOwn(names,p.kind)||!["in_app","email","push"].includes(p.channel))continue;const label=el(doc,"label",""),box=el(doc,"input");box.type="checkbox";box.checked=p.enabled;label.append(box,doc.createTextNode(" "+p.kind+" / "+p.channel+(p.channel!=="in_app"?" (requires connected delivery provider)":"")));box.onchange=()=>void change("/preferences","PUT",{kind:p.kind,channel:p.channel,enabled:box.checked},box);prefs.append(label,el(doc,"div"));}settingsKnown=true;}
 async function load(withSettings=false){
  if(!current())return;full=full||withSettings;if(loading||mutation){pending=true;return;}
  loading=true;pending=false;const include=full||!settingsKnown;full=false;const seq=++epoch;
  const abort=new AbortController();controller=abort;const deadline=setTimeout(()=>abort.abort(),8000);
  try{const [events,settings]=await Promise.all([api("","GET",undefined,abort.signal),include?api("/preferences","GET",undefined,abort.signal):Promise.resolve(null)]);if(!current()||seq!==epoch)return;renderEvents(events);if(settings!==null)renderPrefs(settings);status.textContent=events.length?"Your private notifications · live refresh":"No notifications. Enable the topics you want below.";}
  catch{if(current()&&seq===epoch){hide();status.textContent="Sign in to view notifications, or retry when the service is available.";const a=el(doc,"a","","Open account");a.href="account.html";list.append(a);}}
  finally{clearTimeout(deadline);if(controller===abort)controller=null;loading=false;if(pending&&current()&&!mutation){pending=false;void load();}}
 }
 function visibility(){if(!current())hide();else void load(true);}
 const refresh=el(doc,"button","ss-button","Refresh");refresh.type="button";refresh.onclick=()=>void load(true);section.prepend(refresh);
 doc.addEventListener("visibilitychange",visibility);window.addEventListener("offline",visibility);window.addEventListener("online",visibility);
 const timer=setInterval(()=>void load(),5000);void load(true);
 return()=>{active=false;epoch++;clearInterval(timer);controller?.abort();doc.removeEventListener("visibilitychange",visibility);window.removeEventListener("offline",visibility);window.removeEventListener("online",visibility);list.replaceChildren();prefs.replaceChildren();};
}
