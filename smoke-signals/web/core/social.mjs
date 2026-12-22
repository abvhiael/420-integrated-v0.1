const ORIGIN="https://smokesignals.420integrated.org",HANDLE=/^[a-z0-9_]{3,30}$/,ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const root=document.getElementById("social-content"),status=document.getElementById("social-status");
let epoch=0,active=false,myHandle="",busy=false,offset=0;
const el=(tag,text)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;};
const link=(text,url)=>{const a=el("a",text);a.href=url;return a;};
const message=t=>{status.textContent=t;};
const current=(ticket,hash)=>ticket===epoch&&location.hash===hash&&!document.hidden;
async function api(path,body){const r=await fetch(path,{method:body===undefined?"GET":"POST",credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});if(!r.ok||!r.headers.get("content-type")?.startsWith("application/json"))throw Error("Request unavailable ("+r.status+")");return r.json();}
const social=(p,b)=>api("/api/v1/social/"+p,b);
function sync(){for(const b of root.querySelectorAll("button"))b.disabled=busy;}
function commandButton(text,action,params){
 const ticket=epoch,hash=location.hash,b=el("button",text);b.type="button";b.disabled=busy;
 b.addEventListener("click",async()=>{if(busy||!b.isConnected||!active||!current(ticket,hash))return;if(action==="block"&&!confirm("Block this account and remove follow relationships?"))return;busy=true;sync();try{const v=await social("commands",{action,...params,commandId:crypto.randomUUID()});if(v.applied!==true)throw Error("Change not confirmed");if(current(ticket,hash)){if(action==="block"&&hash.startsWith("#/member/"))location.hash="#/blocks";else await render();}}catch(e){if(current(ticket,hash))message(e.message);}finally{busy=false;sync();}});return b;
}
function member(m,scope){
 const a=el("article");a.append(el("h2",m.displayName),el("p","@"+m.handle+(m.public?" · public":" · private")));
 if(scope!=="blocks")a.append(link("View connection","#/member/"+m.handle));
 if(active&&m.handle!==myHandle){
 if(scope==="requests")a.append(commandButton("Accept","accept",{handle:m.handle}),commandButton("Reject","reject",{handle:m.handle}));
 else if(scope==="blocks")a.append(commandButton("Unblock","unblock",{handle:m.handle}));
 else if(scope==="mutes")a.append(commandButton("Unmute","unmute",{handle:m.handle}));
 else if(scope==="following"||scope==="requested")a.append(commandButton(scope==="requested"?"Cancel request":"Unfollow","unfollow",{handle:m.handle}));
 else if(scope==="member")a.append(commandButton(m.following?"Unfollow":m.requested?"Cancel request":m.public?"Follow":"Request follow",m.following||m.requested?"unfollow":"follow",{handle:m.handle}),commandButton(m.muted?"Unmute":"Mute",m.muted?"unmute":"mute",{handle:m.handle}),commandButton("Block","block",{handle:m.handle}));
 }
 return a;
}
function signal(s,prefix){const a=el("article");a.append(el("h2",(prefix||"")+s.displayName+" · @"+s.handle));for(const p of s.parts)a.append(el("p",p.text));a.append(link("Open signal","signals.html#/signal/"+s.id));if(active&&prefix==="")a.append(commandButton("Remove bookmark","unbookmark",{signalId:s.id}));return a;}
function paging(rows){if(offset>0){const b=el("button","Previous page");b.addEventListener("click",()=>{offset=Math.max(0,offset-30);void render();});root.append(b);}if(rows.length===30){const b=el("button","Next page");b.addEventListener("click",()=>{offset+=30;void render();});root.append(b);}sync();}
function find(){const f=el("form"),l=el("label","Exact username"),i=el("input"),b=el("button","Find account");i.id="social-handle";i.required=true;i.maxLength=30;l.htmlFor=i.id;b.type="submit";f.append(l,i,b);f.addEventListener("submit",e=>{e.preventDefault();const h=i.value.toLowerCase().trim();if(HANDLE.test(h))location.hash="#/member/"+h;else message("Enter a valid username.");});root.append(f);}
function termForm(){const f=el("form"),l=el("label","Mute keyword or hashtag"),i=el("input"),k=el("select"),kl=el("label","Term type"),b=el("button","Add muted term");i.id="mute-term";i.maxLength=100;i.required=true;l.htmlFor=i.id;k.id="mute-kind";kl.htmlFor=k.id;for(const v of ["keyword","hashtag"]){const o=el("option",v);o.value=v;k.append(o);}b.type="submit";f.append(kl,k,l,i,b);const ticket=epoch,hash=location.hash;f.addEventListener("submit",async e=>{e.preventDefault();if(busy||!f.isConnected||!current(ticket,hash)||!active)return;const payload={action:"mute_"+k.value,term:i.value,commandId:crypto.randomUUID()};busy=true;sync();try{await social("commands",payload);if(current(ticket,hash))await render();}catch(e){if(current(ticket,hash))message(e.message);}finally{busy=false;sync();}});root.append(f);}
async function render(){
 const ticket=++epoch,hash=location.hash;root.replaceChildren();active=false;myHandle="";
 if(location.origin!==ORIGIN||!navigator.onLine||document.hidden){message("Social services unavailable on this origin or offline.");return;}
 try{
 const s=await api("/420id-api/auth/session");if(!current(ticket,hash))return;
 if(s.authenticated===true){if(s.app!=="smoke-signals"||s.financialAuthority!==false||!Array.isArray(s.permissions)||s.permissions.length||!ID.test(s.subject))throw Error("Unverified session");const m=await api("/api/v1/me");if(!current(ticket,hash))return;active=m.profile?.status==="active";myHandle=m.profile?.handle||"";}
 message(active?"Signed in · authoritative social connections":"Guest browsing · sign in to manage relationships.");
 const [scope,h,section]=hash.replace(/^#\/?/,"").split("/");const page=scope||"find",params="?limit=30&offset="+offset;
 if(page==="find"){find();return;}
 if(page==="member"&&HANDLE.test(h||"")){
 const m=await social("member/"+h);if(!current(ticket,hash))return;root.append(member(m,"member"));if(m.public||m.following||h===myHandle){root.append(link("Open profile","account.html#/profile/"+h));for(const v of ["followers","following","reposts","pinned"])root.append(link(v[0].toUpperCase()+v.slice(1),"#/profile/"+h+"/"+v));}sync();return;
 }
 if(page==="profile"&&HANDLE.test(h||"")&&["followers","following","reposts","pinned"].includes(section)){
 const rows=await social("profile/"+h+"/"+section+params);if(!current(ticket,hash))return;root.append(el("h2",section+" · @"+h));
 for(const r of rows)root.append(section==="reposts"?signal(r.signal,"Reposted by @"+r.handle+" · "):section==="pinned"?signal(r,"Pinned · "):member(r,section==="following"?"public":section));if(!rows.length)root.append(el("p","No visible entries."));paging(rows);return;
 }
 if(!active){root.append(link("Sign in or create profile","account.html#/me"));return;}
 if(!["followers","following","requests","requested","bookmarks","blocks","mutes","terms"].includes(page))throw Error("Unknown social page");
 const rows=await social("me/"+page+params);if(!current(ticket,hash))return;root.append(el("h2",page[0].toUpperCase()+page.slice(1)));
 if(page==="terms")termForm();
 for(const r of rows){if(page==="terms"){const a=el("article");a.append(el("p",r.kind+" · "+r.term),commandButton("Remove muted term","unmute_"+r.kind,{term:r.term}));root.append(a);}else root.append(page==="bookmarks"?signal(r,""):member(r,page));}
 if(!rows.length)root.append(el("p","No entries."));paging(rows);
 }catch(e){if(current(ticket,hash)){root.replaceChildren();message(e.message);}}
}
document.getElementById("social-refresh").addEventListener("click",()=>void render());
window.addEventListener("hashchange",()=>{offset=0;void render();});
for(const event of ["offline","pagehide"])window.addEventListener(event,()=>{++epoch;root.replaceChildren();active=false;message("Social data hidden.");});
window.addEventListener("online",()=>void render());window.addEventListener("pageshow",e=>{if(e.persisted)void render();});
document.addEventListener("visibilitychange",()=>{if(document.hidden){++epoch;root.replaceChildren();active=false;}else void render();});
void render();
