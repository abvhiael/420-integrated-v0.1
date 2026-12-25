import {el} from "./shell-components.mjs";
const base="/api/v1/communities";
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export const sources=Object.freeze(["bong-goggles","doobtube","reefer-review","events","announcements","shutterbud"]);
export function safeCommunityLink(raw){
 try{const u=new URL(raw);if(u.protocol!=="https:"||u.username||u.password||u.search||!/^\/(?:[A-Za-z0-9_-]+(?:\/[A-Za-z0-9_-]+)*)?$/.test(u.pathname)||u.hash&&!/^#\/?[A-Za-z0-9_-]+(?:\/[A-Za-z0-9_-]+)*$/.test(u.hash)&&!(u.origin==="https://shutterbud.420integrated.org"&&u.pathname==="/account"&&/^#post=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(u.hash)))return null;return u.href;}catch{return null;}
}
export function permissions(v){const member=v?.State==="active",moderator=member&&["owner","moderator"].includes(v.Role);return {member,moderator,owner:member&&v.Role==="owner"};}
async function api(path="",body,signal){const r=await fetch(base+path,{method:body===undefined?"GET":"POST",body:body===undefined?undefined:JSON.stringify(body),credentials:"same-origin",cache:"no-store",redirect:"error",signal,headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})}});if(!r.ok||!r.headers.get("content-type")?.startsWith("application/json"))throw Error("Community request rejected ("+r.status+")");return r.json();}
export function mountCommunities(root){
 const d=root.ownerDocument,area=el(d,"section","state-panel"),status=el(d,"p"),content=el(d,"div");area.append(status,content);root.append(area);
 let active=true,epoch=0,controller=null,selected=null;const current=()=>active&&navigator.onLine&&d.visibilityState==="visible"&&root.contains(area);
 const clear=()=>{epoch++;controller?.abort();content.replaceChildren();status.textContent="Community content unavailable.";};
 const button=(parent,label,fn)=>{const b=el(d,"button","ss-button",label);b.type="button";b.onclick=async()=>{b.disabled=true;try{if(!current())return;await fn();}catch(e){if(current()){status.textContent=String(e.message||"Request rejected");}}finally{b.disabled=false;}};parent.append(b);return b;};
 const field=(parent,label,opts)=>{const l=el(d,"label","",label+" "),n=el(d,Array.isArray(opts)?"select":opts==="textarea"?"textarea":"input");if(Array.isArray(opts))for(const v of opts){const o=el(d,"option","",v);o.value=v;n.append(o);}else if(opts==="textarea"){n.rows=3;n.maxLength=2000;}else n.maxLength=120;l.append(n);parent.append(l,el(d,"div"));return n;};
 const section=(title)=>{const n=el(d,"section","state-panel");n.append(el(d,"h2","",title));content.append(n);return n;};
 const mutate=async(body)=>{await api("",body,controller?.signal);if(current())await load();};
 const load=async()=>{
  clear();if(!current())return;const gen=epoch;controller=new AbortController();const signal=controller.signal;
  try{
   const list=await api("",undefined,signal);if(!current()||gen!==epoch)return;status.textContent="Communities · membership and source visibility are checked by the service.";
   const create=section("Create a community"),name=field(create,"Name"),rules=field(create,"Rules","textarea"),visibility=field(create,"Visibility",["public","restricted"]);button(create,"Create",async()=>{const v=await api("",{Action:"create",Name:name.value,Rules:rules.value,Visibility:visibility.value},signal);selected=v.id;await load();});
   const directory=section("Discover communities and invitations");
   for(const v of list){if(!uuid.test(v.ID))continue;const row=el(d,"article","post-card");row.append(el(d,"h3","",v.Name),el(d,"p","muted",v.Visibility+" · "+(v.State||"not joined")));directory.append(row);
    if(v.State==="invited"){button(row,"Accept invitation",()=>mutate({Action:"accept",Community:v.ID}));button(row,"Decline",()=>mutate({Action:"decline",Community:v.ID}));}
    if(v.Visibility==="public"||v.State==="active"){button(row,"Open community",()=>{selected=v.ID;return load();});}
    if(v.Visibility==="public"&&!["active","banned","invited"].includes(v.State))button(row,"Join",()=>mutate({Action:"join",Community:v.ID}));
    if(v.State==="active"&&v.Role!=="owner")button(row,"Leave",()=>{selected=null;return mutate({Action:"leave",Community:v.ID});});
   }
   const v=list.find(x=>x.ID===selected&&(x.Visibility==="public"||x.State==="active"));if(!v){selected=null;return;}
   const p=permissions(v),feed=await api("/"+v.ID,undefined,signal);if(!current()||gen!==epoch)return;
   const group=section(v.Name);group.append(el(d,"p","",v.Rules||"No rules published."));const report=el(d,"a","","Report community");report.href="#/safety?kind=community&target="+encodeURIComponent(v.ID);group.append(report);
   if(p.owner){const rules=field(group,"Edit rules","textarea");rules.value=v.Rules;button(group,"Save rules",()=>mutate({Action:"rules",Community:v.ID,Rules:rules.value}));}
   if(p.moderator){const members=await api("/"+v.ID+"/members",undefined,signal);if(!current()||gen!==epoch)return;const admin=el(d,"section","state-panel");admin.append(el(d,"h3","","Membership management"));group.append(admin);
    for(const m of members)admin.append(el(d,"p","",m.Handle+" · "+m.Role+" · "+m.State));
    const target=field(admin,"Account handle"),act=field(admin,"Action",p.owner?["invite","ban","unban","promote","demote"]:["invite","ban","unban"]);button(admin,"Apply",()=>mutate({Action:["promote","demote"].includes(act.value)?"role":act.value,Community:v.ID,Target:target.value,Role:act.value==="promote"?"moderator":"member"}));}
   if(p.member){const body=field(group,"Community publication","textarea"),kind=field(group,"Publication type",p.moderator?["post","announcement","share","event"]:["post","share","event"]),app=field(group,"Source application",sources),source=field(group,"Public source ID");button(group,"Publish",()=>mutate({Action:kind.value,Community:v.ID,Body:body.value,...(["event","share"].includes(kind.value)?{App:kind.value==="event"?"events":app.value,Source:source.value}:{})}));}
   for(const item of feed){if(!uuid.test(item.ID))continue;const card=el(d,"article","post-card");card.append(el(d,"p","post-meta",(item.Pinned?"Pinned · ":"")+item.Kind+" · @"+item.Author),el(d,"p","",item.Body));if(item.Parent)card.append(el(d,"p","muted","Reply to event "+item.Parent));
    if(item.preview){const href=safeCommunityLink(item.preview.link);if(href){card.append(el(d,"h3","",item.preview.Title),el(d,"p","",item.preview.Summary));const a=el(d,"a","primary-link","Open "+item.preview.App);a.href=href;a.rel="noopener noreferrer";card.append(a);}}
    if(p.moderator){button(card,item.Pinned?"Unpin":"Pin",()=>mutate({Action:item.Pinned?"unpin":"pin",Community:v.ID,Entry:item.ID}));button(card,"Hide",()=>mutate({Action:"hide",Community:v.ID,Entry:item.ID}));}
    if(p.member&&item.Kind==="event"){const reply=field(card,"Event reply","textarea");button(card,"Reply",()=>mutate({Action:"reply",Community:v.ID,Parent:item.ID,Body:reply.value}));}group.append(card);}
  }catch(e){if(current()&&gen===epoch){clear();status.textContent="Community request unavailable or denied.";}}
 };
 const visibility=()=>{if(current())load();else clear();};const timer=setInterval(()=>{if(current()&&selected)load();},30000);window.addEventListener("offline",clear);window.addEventListener("online",visibility);d.addEventListener("visibilitychange",visibility);load();return()=>{active=false;clearInterval(timer);clear();window.removeEventListener("offline",clear);window.removeEventListener("online",visibility);d.removeEventListener("visibilitychange",visibility);area.remove();};
}
